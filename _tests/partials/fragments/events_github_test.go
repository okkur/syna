package fragments

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEventsGitHubFragmentAttributesAndAssets(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/repo_events.md": "+++\nfragment = \"events_github\"\nweight = 10\nbackground = \"dark\"\n" +
			"title = \"Repo Activity\"\nrepo = \"okkur/syna\"\ncount = 3\ncache_ttl = 120\n" +
			"allowlist = [\"PushEvent\", \"ReleaseEvent\"]\n+++\n",
		"content/user/index.md":  "+++\ntitle = \"User\"\n+++\n",
		"content/user/events.md": "+++\nfragment = \"events_github\"\nweight = 10\nuser = \"octocat\"\napi_url = \"https://gh.example/api\"\n+++\n",
		"content/nojs/index.md":  "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/events.md": "+++\nfragment = \"events_github\"\nweight = 10\nuser = \"octocat\"\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	dom := testkit.ParseHTML(homeHTML)

	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repo_events"}, "#repo_events")
	evDiv := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "github-events"}, ".github-events")
	if evDiv.Attr("data-repo") != "okkur/syna" || evDiv.Attr("data-count") != "3" ||
		evDiv.Attr("data-cache-ttl") != "120" || evDiv.Attr("data-allowlist") != "PushEvent,ReleaseEvent" ||
		evDiv.Attr("data-api-url") != "https://api.github.com" {
		t.Fatalf("unexpected events_github data attributes: %+v", evDiv.Attrs)
	}
	var i18nMap map[string]string
	if err := json.Unmarshal([]byte(evDiv.Attr("data-i18n-events")), &i18nMap); err != nil || len(i18nMap) == 0 {
		t.Fatalf("invalid or empty data-i18n-events JSON %q: %v", evDiv.Attr("data-i18n-events"), err)
	}
	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
	var hasCSS, hasJS bool
	for _, l := range head.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "/styles/syna/events-github") {
			hasCSS = true
		}
	}
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "scripts/syna-events-github") {
			hasJS = true
		}
	}
	if !hasCSS || !hasJS {
		t.Fatalf("expected events-github CSS (%v) and JS (%v)", hasCSS, hasJS)
	}

	userHTML := testkit.ReadPublicFile(t, pub, "user/index.html")
	testkit.AssertBalancedHTML(t, userHTML, "user/index.html")
	userDOM := testkit.ParseHTML(userHTML)
	uDiv := testkit.MustFindOne(t, userDOM, testkit.Query{Tag: "div", Class: "github-events"}, "user .github-events")
	if uDiv.Attr("data-user") != "octocat" || uDiv.Attr("data-api-url") != "https://gh.example/api" ||
		uDiv.Attr("data-count") != "5" || uDiv.Attr("data-cache-ttl") != "300" {
		t.Fatalf("unexpected user events_github attrs: %+v", uDiv.Attrs)
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	for _, s := range nojsDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("disable_js = true unexpectedly emitted <script>: %+v", s.Attrs)
		}
	}
	nojsSec := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "section", ID: "events"}, "nojs #events")
	if nojsSec.FindOne(testkit.Query{Class: "github-events__loading"}) != nil {
		t.Fatal("disable_js = true must not render .github-events__loading spinner")
	}
	status := testkit.MustFindOne(t, nojsSec, testkit.Query{Class: "github-events__status"}, "nojs status")
	fbLink := testkit.MustFindOne(t, status, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/octocat"}}, "nojs fallback link")
	if fbLink.Attr("target") != "_blank" || fbLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected fallback GitHub link attrs: %+v", fbLink.Attrs)
	}

	missingFiles := map[string]string{
		"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/events.md":    "+++\nfragment = \"events_github\"\nweight = 10\n+++\n",
	}
	errOut := testkit.BuildSiteExpectError(t, missingFiles)
	if !strings.Contains(errOut, "requires either 'user' or 'repo'") {
		t.Fatalf("expected missing user/repo error, got:\n%s", errOut)
	}
	demoPub := testkit.BuildSite(t, missingFiles, testkit.WithExtraConfig("\n[params]\n  debug = true\n"), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
	demoHTML := testkit.ReadPublicFile(t, demoPub, "index.html")
	alert := testkit.MustFindOne(t, testkit.ParseHTML(demoHTML), testkit.Query{Tag: "div", Class: "alert-danger"}, "demo alert")
	if !strings.Contains(alert.Text(), "requires either") {
		t.Fatalf("unexpected demo-mode warning alert text: %q", alert.Text())
	}
}

func TestEventsGitHubCacheTTLZero(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/events.md": "+++\nfragment = \"events_github\"\nweight = 10\nuser = \"octocat\"\ncache_ttl = 0\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	div := testkit.MustFindOne(t, dom, testkit.Query{Tag: "div", Class: "github-events"}, ".github-events")
	if div.Attr("data-cache-ttl") != "0" {
		t.Fatalf("expected data-cache-ttl=\"0\", got %+v", div.Attrs)
	}
}
