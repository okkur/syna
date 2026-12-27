package fragments

import (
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
		"content/user/index.md": "+++\ntitle = \"User\"\n+++\n",
		"content/user/events.md": "+++\nfragment = \"events_github\"\nweight = 10\nuser = \"octocat\"\napi_url = \"https://gh.example/api\"\n+++\n",
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/events.md": "+++\nfragment = \"events_github\"\nweight = 10\nuser = \"octocat\"\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	dom := testkit.ParseHTML(homeHTML)

	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "repo_events"})
	if sec == nil {
		t.Fatal("missing #repo_events section")
	}
	evDiv := sec.FindOne(testkit.Query{Tag: "div", Class: "github-events"})
	if evDiv == nil || evDiv.Attr("data-repo") != "okkur/syna" || evDiv.Attr("data-count") != "3" ||
		evDiv.Attr("data-cache-ttl") != "120" || evDiv.Attr("data-allowlist") != "PushEvent,ReleaseEvent" {
		t.Fatalf("unexpected events_github data attributes: %+v", evDiv)
	}
	if !strings.Contains(homeHTML, "/styles/syna/events-github") {
		t.Fatal("expected conditional events-github.css on page")
	}
	if !strings.Contains(homeHTML, "scripts/syna-events-github") {
		t.Fatal("expected syna-events-github.js script on page")
	}

	userDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "user/index.html"))
	uDiv := userDOM.FindOne(testkit.Query{Tag: "div", Class: "github-events"})
	if uDiv == nil || uDiv.Attr("data-user") != "octocat" || uDiv.Attr("data-api-url") != "https://gh.example/api" {
		t.Fatalf("unexpected user events_github attrs: %+v", uDiv)
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	if strings.Contains(nojsHTML, "scripts/syna-events-github") {
		t.Fatal("disable_js = true should suppress syna-events-github.js")
	}
	if !strings.Contains(nojsHTML, "https://github.com/octocat") {
		t.Fatal("expected fallback GitHub profile link when JS is disabled")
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
	if !strings.Contains(demoHTML, "alert-danger") || !strings.Contains(demoHTML, "requires either") {
		t.Fatal("expected demo-mode warning alert when both user and repo are missing")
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
	div := dom.FindOne(testkit.Query{Tag: "div", Class: "github-events"})
	if div == nil || div.Attr("data-cache-ttl") != "0" {
		t.Fatalf("expected data-cache-ttl=\"0\", got %+v", div)
	}
}
