package fragments

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEventsFragmentBackendsPrepopulateAndAssets(t *testing.T) {
	t.Parallel()

	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

	ghEventsBody, _ := json.Marshal([]map[string]any{
		{
			"id":         "1",
			"type":       "WatchEvent",
			"actor":      map[string]any{"login": "stargazer"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"action": "started"},
			"created_at": "2026-12-11T00:00:00Z",
		},
		{
			"id":         "2",
			"type":       "PullRequestEvent",
			"actor":      map[string]any{"login": "alice", "email": "alice@example.test", "avatar_url": "https://avatars.example.net/alice.png"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"action": "opened", "pull_request": map[string]any{"number": 902, "title": "Unified codehosting", "html_url": "https://example.test/pr/902", "body": strings.Repeat("huge body ", 200)}},
			"created_at": "2026-12-10T00:00:00Z",
		},
		{
			"id":         "3",
			"type":       "PushEvent",
			"actor":      map[string]any{"login": "bob"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"ref": "refs/heads/main", "commits": []map[string]any{{"sha": "a"}, {"sha": "b"}}},
			"created_at": "2026-12-09T00:00:00Z",
		},
	})
	ghBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", ghEventsBody)
	errBase := testkit.StartMockHTTPServer(t, http.StatusNotFound, "text/plain", []byte("not found"))

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/repo_events.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nbackground = \"dark\"\ntitle = \"Repo Activity\"\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 2\ncache_ttl = 120\nallowlist = [\"push\", \"mr\"]\n+++\n",
			ghBase,
		),
		"content/offline/index.md": "+++\ntitle = \"Offline\"\n+++\n",
		"content/offline/events.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\n+++\n",
			errBase,
		),
		"content/backends/index.md": "+++\ntitle = \"Backends\"\n+++\n",
		"content/backends/gl_repo.md": "+++\nfragment = \"events\"\nweight = 10\nbackend = \"gitlab\"\nrepo = \"acme/team/app\"\nprepopulate = false\n+++\n",
		"content/backends/fj_repo.md": "+++\nfragment = \"events\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://git.example.test\"\nrepo = \"forge/tool\"\nprepopulate = false\nicon = \"fas fa-code\"\n+++\n",
		"content/backends/cb_org.md":  "+++\nfragment = \"events\"\nweight = 30\nbackend = \"codeberg\"\norg = \"forge\"\nprepopulate = false\n+++\n",
		"content/nojs/index.md":       "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/events.md":      fmt.Sprintf("+++\nfragment = \"events\"\nweight = 10\nuser = \"octocat\"\napi_url = %q\n+++\n", ghBase),
		"content/static/index.md":     "+++\ntitle = \"Static\"\n+++\n",
		"content/static/events.md":    fmt.Sprintf("+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\n+++\n", ghBase),
		"content/sameorig/index.md":   "+++\ntitle = \"SameOrigin\"\n+++\n",
		"content/sameorig/events.md":  "+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = \"https://example.test/api\"\nprepopulate = false\n+++\n",
		"content/optout/index.md":     "+++\ntitle = \"OptOut\"\n+++\n",
		"content/optout/events.md":    "+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\nprepopulate = false\nconsent = false\n+++\n",
	}, testkit.WithExtraConfig(httpAllowCfg))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	dom := testkit.ParseHTML(homeHTML)

	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repo_events"}, "#repo_events")
	evDiv := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "codehosting-events"}, ".codehosting-events")
	if evDiv.Attr("data-backend") != "github" || evDiv.Attr("data-dialect") != "github" ||
		evDiv.Attr("data-repo") != "okkur/syna" || evDiv.Attr("data-count") != "2" ||
		evDiv.Attr("data-cache-ttl") != "120" || evDiv.Attr("data-allowlist") != "push,pr" ||
		evDiv.Attr("data-live") != "true" || evDiv.Attr("data-prepopulate-date") == "" ||
		!strings.HasPrefix(evDiv.Attr("data-endpoint"), ghBase+"/repos/okkur/syna/events") {
		t.Fatalf("unexpected events data attributes: %+v", evDiv.Attrs)
	}
	var i18nMap map[string]string
	if err := json.Unmarshal([]byte(evDiv.Attr("data-i18n-events")), &i18nMap); err != nil || len(i18nMap) == 0 {
		t.Fatalf("invalid or empty data-i18n-events JSON %q: %v", evDiv.Attr("data-i18n-events"), err)
	}

	// Prepopulated JSON is filtered to allowlist ["push","pr"] and slimmed (no huge PR body or email)
	prepopEl := testkit.MustFindOne(t, evDiv, testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}, "prepopulate script")
	prepopRaw := prepopEl.Text()
	if strings.Contains(prepopRaw, "huge body") || strings.Contains(prepopRaw, "alice@example.test") || strings.Contains(prepopRaw, "WatchEvent") {
		t.Fatalf("prepopulated JSON was not slimmed/filtered: %s", prepopRaw)
	}
	var prepopItems []map[string]any
	if err := json.Unmarshal([]byte(prepopRaw), &prepopItems); err != nil || len(prepopItems) != 2 {
		t.Fatalf("expected 2 prepopulated items, got len=%d err=%v raw=%s", len(prepopItems), err, prepopRaw)
	}

	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
	var hasCSS, hasJS bool
	for _, l := range head.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "/styles/syna/codehosting") {
			hasCSS = true
		}
	}
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "scripts/syna-events") {
			hasJS = true
		}
	}
	if !hasCSS || !hasJS {
		t.Fatalf("expected codehosting CSS (%v) and syna-events JS (%v)", hasCSS, hasJS)
	}

	// Non-fatal prepopulation failure skips <script data-events-prepopulate> without build warning/error
	offDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "offline/index.html"))
	offDiv := testkit.MustFindOne(t, offDOM, testkit.Query{Class: "codehosting-events"}, "offline .codehosting-events")
	if offDiv.FindOne(testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}) != nil {
		t.Fatal("failed build-time prepopulation should omit data-events-prepopulate script")
	}

	// Multi-backend endpoint derivation checks
	bDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "backends/index.html"))
	glDiv := testkit.MustFindOne(t, testkit.MustFindOne(t, bDOM, testkit.Query{Tag: "section", ID: "gl_repo"}), testkit.Query{Class: "codehosting-events"})
	if glDiv.Attr("data-endpoint") != "https://gitlab.com/api/v4/projects/acme%2Fteam%2Fapp/events?per_page=30" ||
		glDiv.Attr("data-fallback-url") != "https://gitlab.com/acme/team/app/-/activity" {
		t.Fatalf("unexpected GitLab repo attrs: %+v", glDiv.Attrs)
	}
	fjDiv := testkit.MustFindOne(t, testkit.MustFindOne(t, bDOM, testkit.Query{Tag: "section", ID: "fj_repo"}), testkit.Query{Class: "codehosting-events"})
	if fjDiv.Attr("data-endpoint") != "https://git.example.test/api/v1/users/forge/activities/feeds?limit=50" ||
		fjDiv.Attr("data-icon-class") != "fas fa-code" || fjDiv.Attr("data-repo") != "forge/tool" {
		t.Fatalf("unexpected Forgejo repo attrs: %+v", fjDiv.Attrs)
	}
	cbDiv := testkit.MustFindOne(t, testkit.MustFindOne(t, bDOM, testkit.Query{Tag: "section", ID: "cb_org"}), testkit.Query{Class: "codehosting-events"})
	if cbDiv.Attr("data-endpoint") != "https://codeberg.org/api/v1/orgs/forge/activities/feeds?limit=30" {
		t.Fatalf("unexpected Codeberg org attrs: %+v", cbDiv.Attrs)
	}

	// live = false renders directly WITHOUT facade and strips external avatar_url from prepopulated JSON.
	stDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "static/index.html"))
	if stDOM.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("live=false events must not emit consent facade")
	}
	stDiv := testkit.MustFindOne(t, stDOM, testkit.Query{Class: "codehosting-events"})
	if stDiv.Attr("data-live") != "false" || stDiv.Attr("data-strip-external-avatars") != "true" {
		t.Fatalf("expected data-live=false and data-strip-external-avatars=true, got %+v", stDiv.Attrs)
	}
	stPrepop := testkit.MustFindOne(t, stDiv, testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}, "static prepopulate script")
	if strings.Contains(stPrepop.Text(), "avatars.example.net") {
		t.Fatalf("live=false must strip external avatar_url from prepopulated JSON, got %s", stPrepop.Text())
	}

	// Same-origin api_url and consent = false emit no facade.
	for _, pg := range []string{"sameorig/index.html", "optout/index.html"} {
		pgDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, pg))
		if pgDOM.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
			t.Fatalf("%s must not emit consent facade", pg)
		}
	}

	// Live external events on home and backends are wrapped in consent facades.
	for _, tc := range []struct {
		doc, secID, svc string
	}{
		{"index.html", "repo_events", "github"},
		{"backends/index.html", "gl_repo", "gitlab"},
		{"backends/index.html", "fj_repo", "forgejo"},
		{"backends/index.html", "cb_org", "codeberg"},
	} {
		d := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, tc.doc))
		s := testkit.MustFindOne(t, d, testkit.Query{Tag: "section", ID: tc.secID})
		testkit.MustFindOne(t, s, testkit.Query{Attrs: map[string]string{"data-consent-service": tc.svc}}, tc.secID+" facade")
	}

	// disable_js = true emits zero non-ld+json <script> tags and renders fallback link
	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	for _, s := range nojsDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("disable_js = true unexpectedly emitted <script>: %+v", s.Attrs)
		}
	}
	nojsSec := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "section", ID: "events"}, "nojs #events")
	if nojsSec.FindOne(testkit.Query{Class: "codehosting-events__loading"}) != nil {
		t.Fatal("disable_js = true must not render .codehosting-events__loading")
	}
	status := testkit.MustFindOne(t, nojsSec, testkit.Query{Class: "codehosting-events__status"}, "nojs status")
	fbLink := testkit.MustFindOne(t, status, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/octocat"}}, "nojs fallback link")
	if fbLink.Attr("target") != "_blank" || fbLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected fallback link attrs: %+v", fbLink.Attrs)
	}

	// Validation errors
	for name, tc := range map[string]struct {
		fm   string
		want string
	}{
		"missing_target": {"fragment = \"events\"\nweight = 10\n", "requires 'repo', 'user', or 'org'"},
		"gitlab_org":     {"fragment = \"events\"\nweight = 10\nbackend = \"gitlab\"\norg = \"acme\"\n", "does not support 'org'"},
		"forgejo_no_url": {"fragment = \"events\"\nweight = 10\nbackend = \"forgejo\"\nuser = \"alice\"\n", "requires 'base_url'"},
		"bad_repo":       {"fragment = \"events\"\nweight = 10\nrepo = \"onlyowner\"\n", "invalid 'repo'"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{
				"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
				"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md":     "+++\nheadless = true\n+++\n",
				"content/_index/events.md":    "+++\n" + tc.fm + "+++\n",
			}
			errOut := testkit.BuildSiteExpectError(t, files)
			if !strings.Contains(errOut, tc.want) {
				t.Fatalf("%s: expected error containing %q, got:\n%s", name, tc.want, errOut)
			}
		})
	}
	demoPub := testkit.BuildSite(t, map[string]string{
		"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/events.md":    "+++\nfragment = \"events\"\nweight = 10\n+++\n",
	}, testkit.WithExtraConfig("\n[params]\n  debug = true\n"), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
	demoHTML := testkit.ReadPublicFile(t, demoPub, "index.html")
	if !strings.Contains(demoHTML, "alert-danger") || !strings.Contains(demoHTML, "requires") || !strings.Contains(demoHTML, "repo") {
		t.Fatal("expected demo-mode warning alert when target is missing")
	}
}
