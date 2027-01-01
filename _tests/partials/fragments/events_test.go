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
	glEventsBody, _ := json.Marshal([]map[string]any{
		{
			"id":           1,
			"action_name":  "accepted",
			"target_type":  "MergeRequest",
			"target_iid":   12,
			"target_title": "Ship unified events",
			"author":       map[string]any{"username": "glbot", "avatar_url": "https://avatars.example.net/glbot.png"},
			"created_at":   "2026-12-10T00:00:00Z",
		},
		{
			"id":          2,
			"action_name": "pushed to",
			"author":      map[string]any{"username": "glbot"},
			"push_data":   map[string]any{"commit_count": 3, "ref": "main", "ref_type": "branch", "action": "pushed"},
			"created_at":  "2026-12-09T00:00:00Z",
		},
	})
	fjEventsBody, _ := json.Marshal([]map[string]any{
		{
			"id":       1,
			"op_type":  "commit_repo",
			"act_user": map[string]any{"login": "other"},
			"repo":     map[string]any{"full_name": "acme/other", "html_url": "https://fj.example.test/acme/other"},
			"ref_name": "refs/heads/main",
			"content":  `{"Len":1}`,
			"created":  "2026-12-11T00:00:00Z",
		},
		{
			"id":       2,
			"op_type":  "create_pull_request",
			"act_user": map[string]any{"login": "alice", "avatar_url": "https://avatars.example.net/fj.png"},
			"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
			"content":  "55|Add Forgejo support",
			"created":  "2026-12-10T00:00:00Z",
		},
		{
			"id":       3,
			"op_type":  "commit_repo",
			"act_user": map[string]any{"login": "bob"},
			"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
			"ref_name": "refs/heads/dev",
			"content":  `{"Commits":[{"Message":"a"},{"Message":"b"}]}`,
			"created":  "2026-12-09T00:00:00Z",
		},
	})
	ghBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", ghEventsBody)
	glBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", glEventsBody)
	fjBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", fjEventsBody)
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
		"content/prepop_backends/index.md": "+++\ntitle = \"Prepop Backends\"\n+++\n",
		"content/prepop_backends/gl.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\nallowlist = [\"mr\", \"push\"]\n+++\n",
			glBase,
		),
		"content/prepop_backends/fj.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"forge/tool\"\nallowlist = [\"pr\", \"push\"]\n+++\n",
			fjBase,
		),
		"content/nojs/index.md":          "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/events.md":         fmt.Sprintf("+++\nfragment = \"events\"\nweight = 10\nuser = \"octocat\"\napi_url = %q\n+++\n", ghBase),
		"content/nojs/events_noprepop.md": fmt.Sprintf("+++\nfragment = \"events\"\nweight = 20\nuser = \"octocat\"\napi_url = %q\nprepopulate = false\n+++\n", ghBase),
		"content/static/index.md":        "+++\ntitle = \"Static\"\n+++\n",
		"content/static/events.md":       fmt.Sprintf("+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\n+++\n", ghBase),
		"content/sameorig/index.md":      "+++\ntitle = \"SameOrigin\"\n+++\n",
		"content/sameorig/events.md":     "+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = \"https://example.test/api\"\nprepopulate = false\n+++\n",
		"content/optout/index.md":        "+++\ntitle = \"OptOut\"\n+++\n",
		"content/optout/events.md":       "+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\nprepopulate = false\nconsent = false\n+++\n",
	}, testkit.WithExtraConfig(httpAllowCfg))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	dom := testkit.ParseHTML(homeHTML)

	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repo_events"}, "#repo_events")
	evDiv := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "codehosting-events"}, ".codehosting-events")
	prepopDate := evDiv.Attr("data-prepopulate-date")
	if evDiv.Attr("data-backend") != "github" || evDiv.Attr("data-dialect") != "github" ||
		evDiv.Attr("data-repo") != "okkur/syna" || evDiv.Attr("data-count") != "2" ||
		evDiv.Attr("data-cache-ttl") != "120" || evDiv.Attr("data-allowlist") != "push,pr" ||
		evDiv.Attr("data-live") != "true" || evDiv.Attr("data-consent-defer") != "true" ||
		prepopDate == "" || evDiv.Attr("data-i18n-cached") == "" ||
		!strings.HasPrefix(evDiv.Attr("data-endpoint"), ghBase+"/repos/okkur/syna/events") {
		t.Fatalf("unexpected events data attributes: %+v", evDiv.Attrs)
	}
	var i18nMap map[string]string
	if err := json.Unmarshal([]byte(evDiv.Attr("data-i18n-events")), &i18nMap); err != nil || len(i18nMap) == 0 {
		t.Fatalf("invalid or empty data-i18n-events JSON %q: %v", evDiv.Attr("data-i18n-events"), err)
	}

	// Prepopulated live-gated events show compact live-update consent bar + build-time SSR cards immediately.
	liveFacade := testkit.MustFindOne(t, evDiv, testkit.Query{Attrs: map[string]string{"data-consent-facade": "", "data-events-live-facade": "true", "data-consent-service": "github"}}, "live updates facade")
	if !strings.Contains(liveFacade.Text(), prepopDate) || !strings.Contains(liveFacade.Text(), "Load live updates") {
		t.Fatalf("live updates facade missing staleness date (%q) or button label: %q", prepopDate, liveFacade.Text())
	}
	evContent := testkit.MustFindOne(t, evDiv, testkit.Query{Tag: "div", Class: "codehosting-events__content"}, ".codehosting-events__content")
	ssrCards := evContent.FindAll(testkit.Query{Class: "codehosting-event-card"})
	if len(ssrCards) != 2 {
		t.Fatalf("expected 2 build-time rendered .codehosting-event-card elements, got %d", len(ssrCards))
	}
	if !strings.Contains(evContent.Text(), "Opened pull request #902: Unified codehosting") ||
		!strings.Contains(evContent.Text(), "Pushed 2 commits to main") ||
		strings.Contains(evContent.Text(), "Starred") {
		t.Fatalf("unexpected build-time rendered cards text: %q", evContent.Text())
	}
	if len(sec.FindAll(testkit.Query{Tag: "img"})) != 0 {
		t.Fatal("build-time gated events section must not emit any <img> tags")
	}

	// Prepopulated JSON is filtered to allowlist ["push","pr"], slimmed, and strips external avatars when gated.
	prepopEl := testkit.MustFindOne(t, evDiv, testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}, "prepopulate script")
	prepopRaw := prepopEl.Text()
	if strings.Contains(prepopRaw, "huge body") || strings.Contains(prepopRaw, "alice@example.test") || strings.Contains(prepopRaw, "WatchEvent") || strings.Contains(prepopRaw, "avatars.example.net") {
		t.Fatalf("prepopulated JSON was not slimmed/filtered/avatar-stripped: %s", prepopRaw)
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

	// Non-fatal prepopulation failure skips <script data-events-prepopulate> and falls back to full consent facade.
	offDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "offline/index.html"))
	offFacade := testkit.MustFindOne(t, offDOM, testkit.Query{HasAttrs: []string{"data-consent-facade"}}, "offline full facade")
	if offFacade.HasAttr("data-events-live-facade") {
		t.Fatal("failed prepopulation must use full consent facade, not data-events-live-facade")
	}
	testkit.MustFindOne(t, offFacade, testkit.Query{Tag: "template", HasAttrs: []string{"data-consent-template"}}, "offline consent template")
	offDiv := testkit.MustFindOne(t, offDOM, testkit.Query{Class: "codehosting-events"}, "offline .codehosting-events")
	if offDiv.FindOne(testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}) != nil {
		t.Fatal("failed build-time prepopulation should omit data-events-prepopulate script")
	}
	if len(offDOM.FindAll(testkit.Query{Class: "codehosting-event-card"})) != 0 {
		t.Fatal("failed build-time prepopulation must not render .codehosting-event-card")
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

	// GitLab & Forgejo build-time prepopulated SSR normalization checks
	pbDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "prepop_backends/index.html"))
	glPrepopSec := testkit.MustFindOne(t, pbDOM, testkit.Query{Tag: "section", ID: "gl"}, "prepop #gl")
	glContent := testkit.MustFindOne(t, glPrepopSec, testkit.Query{Class: "codehosting-events__content"}, "#gl content")
	if !strings.Contains(glContent.Text(), "Merged pull request #12: Ship unified events") ||
		!strings.Contains(glContent.Text(), "Pushed 3 commits to main") {
		t.Fatalf("unexpected GitLab build-time cards: %q", glContent.Text())
	}
	if strings.Contains(glPrepopSec.FindOne(testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}).Text(), "avatars.example.net") {
		t.Fatal("gated GitLab prepopulated JSON must strip external avatars")
	}
	fjPrepopSec := testkit.MustFindOne(t, pbDOM, testkit.Query{Tag: "section", ID: "fj"}, "prepop #fj")
	fjContent := testkit.MustFindOne(t, fjPrepopSec, testkit.Query{Class: "codehosting-events__content"}, "#fj content")
	if !strings.Contains(fjContent.Text(), "Opened pull request #55: Add Forgejo support") ||
		!strings.Contains(fjContent.Text(), "Pushed 2 commits to dev") ||
		strings.Contains(fjContent.Text(), "acme/other") {
		t.Fatalf("unexpected Forgejo build-time cards: %q", fjContent.Text())
	}
	if strings.Contains(fjPrepopSec.FindOne(testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}).Text(), "avatars.example.net") {
		t.Fatal("gated Forgejo prepopulated JSON must strip external avatars")
	}

	// live = false renders build-time cards + cached stale banner directly WITHOUT facade and strips external avatar_url.
	stDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "static/index.html"))
	if stDOM.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("live=false events must not emit consent facade")
	}
	stDiv := testkit.MustFindOne(t, stDOM, testkit.Query{Class: "codehosting-events"})
	if stDiv.Attr("data-live") != "false" || stDiv.Attr("data-strip-external-avatars") != "true" {
		t.Fatalf("expected data-live=false and data-strip-external-avatars=true, got %+v", stDiv.Attrs)
	}
	stStale := testkit.MustFindOne(t, stDiv, testkit.Query{Class: "codehosting-events__stale"}, "static stale banner")
	if !strings.Contains(stStale.Text(), stDiv.Attr("data-prepopulate-date")) || !strings.Contains(stStale.Text(), "GitHub") {
		t.Fatalf("unexpected static stale banner text: %q", stStale.Text())
	}
	if len(stDiv.FindAll(testkit.Query{Class: "codehosting-event-card"})) != 3 {
		t.Fatalf("expected 3 build-time cards for live=false, got %d", len(stDiv.FindAll(testkit.Query{Class: "codehosting-event-card"})))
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

	// Live external events on backends (prepopulate = false) are wrapped in full consent facades.
	for _, tc := range []struct {
		doc, secID, svc string
	}{
		{"backends/index.html", "gl_repo", "gitlab"},
		{"backends/index.html", "fj_repo", "forgejo"},
		{"backends/index.html", "cb_org", "codeberg"},
	} {
		d := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, tc.doc))
		s := testkit.MustFindOne(t, d, testkit.Query{Tag: "section", ID: tc.secID})
		testkit.MustFindOne(t, s, testkit.Query{Attrs: map[string]string{"data-consent-service": tc.svc}}, tc.secID+" facade")
	}

	// disable_js = true emits zero non-ld+json <script> tags, renders prepopulated cards + stale banner when prepopulate=true, and fallback link when prepopulate=false.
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
	if len(nojsSec.FindAll(testkit.Query{Tag: "img"})) != 0 {
		t.Fatal("disable_js = true prepopulated events must not emit <img> tags")
	}
	if len(nojsSec.FindAll(testkit.Query{Class: "codehosting-event-card"})) != 3 {
		t.Fatalf("expected 3 build-time cards on nojs prepopulated events, got %d", len(nojsSec.FindAll(testkit.Query{Class: "codehosting-event-card"})))
	}
	nojsStale := testkit.MustFindOne(t, nojsSec, testkit.Query{Class: "codehosting-events__stale"}, "nojs stale banner")
	nojsStaleLink := testkit.MustFindOne(t, nojsStale, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/octocat"}}, "nojs stale fallback link")
	if nojsStaleLink.Attr("target") != "_blank" || nojsStaleLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected nojs stale fallback link attrs: %+v", nojsStaleLink.Attrs)
	}

	nojsNoPrepop := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "section", ID: "events_noprepop"}, "nojs #events_noprepop")
	if nojsNoPrepop.FindOne(testkit.Query{Class: "codehosting-events__loading"}) != nil {
		t.Fatal("disable_js = true prepopulate=false must not render .codehosting-events__loading")
	}
	status := testkit.MustFindOne(t, nojsNoPrepop, testkit.Query{Class: "codehosting-events__status"}, "nojs status")
	fbLink := testkit.MustFindOne(t, status, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/octocat"}}, "nojs fallback link")
	if fbLink.Attr("target") != "_blank" || fbLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected fallback link attrs: %+v", fbLink.Attrs)
	}

	// provider = "custom" with prepopulate = true renders build-time cards + cached stale banner + data-consent-defer + gated reveal script.
	customPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Custom CMP\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ev.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\n+++\n",
			ghBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg+"\n[params.privacy]\n  provider = \"custom\"\n[params.privacy.external]\n  script_attr = \"data-cmp\"\n"))
	customDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, customPub, "index.html"))
	customSec := testkit.MustFindOne(t, customDOM, testkit.Query{Tag: "section", ID: "ev"}, "custom #ev")
	customDiv := testkit.MustFindOne(t, customSec, testkit.Query{Class: "codehosting-events"}, "custom .codehosting-events")
	if customDiv.Attr("data-consent-defer") != "true" {
		t.Fatalf("expected provider=custom prepopulated events to have data-consent-defer=true, got %+v", customDiv.Attrs)
	}
	if customSec.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("provider=custom must not emit built-in consent facade")
	}
	testkit.MustFindOne(t, customDiv, testkit.Query{Class: "codehosting-events__stale"}, "custom stale banner")
	if len(customDiv.FindAll(testkit.Query{Class: "codehosting-event-card"})) != 3 {
		t.Fatalf("expected 3 build-time cards under provider=custom, got %d", len(customDiv.FindAll(testkit.Query{Class: "codehosting-event-card"})))
	}
	testkit.MustFindOne(t, customSec, testkit.Query{Tag: "script", Attrs: map[string]string{"type": "text/plain", "data-cmp": "github"}}, "custom gated reveal script")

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
