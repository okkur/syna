package fragments

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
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

func TestEventsFragmentPrepopulatedAvatarSelfHosting(t *testing.T) {
	t.Parallel()

	var avatarHits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/avatar", func(w http.ResponseWriter, r *http.Request) {
		avatarHits.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(testkit.PNG1x1)
	})
	mux.HandleFunc("/not-an-image.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>nope</html>"))
	})
	mux.HandleFunc("/missing.png", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	var mockURL string
	mux.HandleFunc("/gh/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body, _ := json.Marshal([]map[string]any{
			{
				"id":         "1",
				"type":       "PushEvent",
				"actor":      map[string]any{"login": "alice", "avatar_url": mockURL + "/avatar?v=4"},
				"repo":       map[string]any{"name": "okkur/syna"},
				"payload":    map[string]any{"ref": "refs/heads/main", "size": 1},
				"created_at": "2026-12-10T00:00:00Z",
			},
			{
				"id":         "2",
				"type":       "WatchEvent",
				"actor":      map[string]any{"login": "htmlbot", "avatar_url": mockURL + "/not-an-image.png"},
				"repo":       map[string]any{"name": "okkur/syna"},
				"payload":    map[string]any{"action": "started"},
				"created_at": "2026-12-09T00:00:00Z",
			},
			{
				"id":         "3",
				"type":       "ForkEvent",
				"actor":      map[string]any{"login": "ghost", "avatar_url": mockURL + "/missing.png"},
				"repo":       map[string]any{"name": "okkur/syna"},
				"payload":    map[string]any{"forkee": map[string]any{"html_url": "https://example.test/fork"}},
				"created_at": "2026-12-08T00:00:00Z",
			},
		})
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/gl/projects/acme%2Fapp/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body, _ := json.Marshal([]map[string]any{
			{
				"id":          1,
				"action_name": "pushed to",
				"author":      map[string]any{"username": "glalice", "avatar_url": mockURL + "/avatar?v=4"},
				"push_data":   map[string]any{"commit_count": 2, "ref": "main", "ref_type": "branch", "action": "pushed"},
				"created_at":  "2026-12-10T00:00:00Z",
			},
		})
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/fj/users/forge/activities/feeds", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body, _ := json.Marshal([]map[string]any{
			{
				"id":       1,
				"op_type":  "star_repo",
				"act_user": map[string]any{"login": "fjalice", "avatar_url": mockURL + "/avatar?v=4"},
				"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
				"created":  "2026-12-10T00:00:00Z",
			},
		})
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/local/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body, _ := json.Marshal([]map[string]any{
			{
				"id":         "1",
				"type":       "WatchEvent",
				"actor":      map[string]any{"login": "localuser", "avatar_url": "/images/local-avatar.png"},
				"repo":       map[string]any{"name": "okkur/syna"},
				"payload":    map[string]any{"action": "started"},
				"created_at": "2026-12-10T00:00:00Z",
			},
		})
		_, _ = w.Write(body)
	})
	mux.HandleFunc("/bad/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		body, _ := json.Marshal([]map[string]any{
			{
				"id":         "1",
				"type":       "WatchEvent",
				"actor":      map[string]any{"login": "jsuser", "avatar_url": "javascript:alert(1)"},
				"repo":       map[string]any{"name": "okkur/syna"},
				"payload":    map[string]any{"action": "started"},
				"created_at": "2026-12-10T00:00:00Z",
			},
			{
				"id":         "2",
				"type":       "WatchEvent",
				"actor":      map[string]any{"login": "datauser", "avatar_url": "data:image/png;base64,AAAA"},
				"repo":       map[string]any{"name": "okkur/syna"},
				"payload":    map[string]any{"action": "started"},
				"created_at": "2026-12-09T00:00:00Z",
			},
		})
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mockURL = srv.URL

	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

	// 1. Default self_host_media = true: self-hosts extensionless query avatar across GitHub, GitLab, Forgejo, live=false, disable_js=true;
	//    silently strips non-image and 404 avatars with zero warnings.
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Avatars\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/gh.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 3\n+++\n",
			mockURL+"/gh",
		),
		"content/_index/gl.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 20\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\ncount = 1\n+++\n",
			mockURL+"/gl",
		),
		"content/_index/fj.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 30\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"forge/tool\"\ncount = 1\n+++\n",
			mockURL+"/fj",
		),
		"content/_index/static.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 40\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\nlive = false\n+++\n",
			mockURL+"/gh",
		),
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/ev.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			mockURL+"/gh",
		),
	}, testkit.WithExtraConfig(httpAllowCfg))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	checkSelfHostedSection := func(docDOM *testkit.HTMLNode, secID, wantAlt string, wantCards int, expectJSON bool) {
		t.Helper()
		sec := testkit.MustFindOne(t, docDOM, testkit.Query{Tag: "section", ID: secID}, "#"+secID)
		cards := sec.FindAll(testkit.Query{Class: "codehosting-event-card"})
		if len(cards) != wantCards {
			t.Fatalf("#%s expected %d cards, got %d", secID, wantCards, len(cards))
		}
		imgs := sec.FindAll(testkit.Query{Tag: "img", Class: "codehosting-event-card__avatar"})
		if len(imgs) != 1 {
			t.Fatalf("#%s expected exactly 1 self-hosted avatar <img> (non-image/404 stripped), got %d", secID, len(imgs))
		}
		img := imgs[0]
		src := img.Attr("src")
		if src == "" || strings.Contains(src, mockURL) || !strings.HasPrefix(src, "/") {
			t.Fatalf("#%s expected same-origin self-hosted src, got %q", secID, src)
		}
		if img.Attr("alt") != wantAlt || img.Attr("width") != "32" || img.Attr("height") != "32" ||
			img.Attr("loading") != "lazy" || img.Attr("decoding") != "async" {
			t.Fatalf("#%s unexpected avatar img attrs: %+v", secID, img.Attrs)
		}
		diskPath := filepath.Join(pub, filepath.FromSlash(strings.TrimPrefix(src, "/")))
		if _, err := os.Stat(diskPath); err != nil {
			t.Fatalf("#%s self-hosted avatar file missing at %s: %v", secID, diskPath, err)
		}
		if expectJSON {
			prepopRaw := testkit.MustFindOne(t, sec, testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}, "#"+secID+" prepop JSON").Text()
			if !strings.Contains(prepopRaw, src) || strings.Contains(prepopRaw, mockURL) {
				t.Fatalf("#%s prepopulated JSON expected self-hosted src %q without mock origin, got %s", secID, src, prepopRaw)
			}
		}
	}
	checkSelfHostedSection(dom, "gh", "alice", 3, true)
	checkSelfHostedSection(dom, "gl", "glalice", 1, true)
	checkSelfHostedSection(dom, "fj", "fjalice", 1, true)
	checkSelfHostedSection(dom, "static", "alice", 1, true)
	nojsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "nojs/index.html"))
	checkSelfHostedSection(nojsDOM, "ev", "alice", 1, false)
	if avatarHits.Load() < 1 {
		t.Fatalf("expected build-time avatar fetches when self_host_media=true, got %d", avatarHits.Load())
	}

	// 2. self_host_media = false:
	//    - gated live=true, live=false, disable_js=true -> 0 remote avatar hits, 0 <img>, stripped from JSON.
	//    - consent=false -> external http(s) passes through, javascript:/data: rejected.
	//    - same-origin /images/local-avatar.png -> preserved even when gated and self_host_media=false.
	avatarHits.Store(0)
	offPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"NoSelfHost\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/gated.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			mockURL+"/gh",
		),
		"content/_index/static.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\nlive = false\n+++\n",
			mockURL+"/gh",
		),
		"content/_index/optout.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 30\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\nconsent = false\n+++\n",
			mockURL+"/gh",
		),
		"content/_index/bad_scheme.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 40\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 2\nconsent = false\n+++\n",
			mockURL+"/bad",
		),
		"content/_index/local.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 50\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			mockURL+"/local",
		),
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/ev.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			mockURL+"/gh",
		),
	}, testkit.WithExtraConfig(httpAllowCfg+"\n[params.privacy]\n  self_host_media = false\n"))

	if avatarHits.Load() != 0 {
		t.Fatalf("expected 0 avatar fetches when self_host_media=false, got %d", avatarHits.Load())
	}
	offDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, offPub, "index.html"))
	for _, id := range []string{"gated", "static"} {
		s := testkit.MustFindOne(t, offDOM, testkit.Query{Tag: "section", ID: id}, "#"+id)
		if len(s.FindAll(testkit.Query{Tag: "img"})) != 0 {
			t.Fatalf("#%s must strip external avatars when self_host_media=false and gated", id)
		}
		prepopRaw := testkit.MustFindOne(t, s, testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}).Text()
		if strings.Contains(prepopRaw, "avatar_url") {
			t.Fatalf("#%s prepopulated JSON must omit avatar_url when self_host_media=false and gated: %s", id, prepopRaw)
		}
	}
	offNojsSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, offPub, "nojs/index.html")), testkit.Query{Tag: "section", ID: "ev"})
	if len(offNojsSec.FindAll(testkit.Query{Tag: "img"})) != 0 {
		t.Fatal("disable_js=true must strip external avatars when self_host_media=false and gated")
	}

	optoutSec := testkit.MustFindOne(t, offDOM, testkit.Query{Tag: "section", ID: "optout"})
	optoutImg := testkit.MustFindOne(t, optoutSec, testkit.Query{Tag: "img", Class: "codehosting-event-card__avatar"}, "#optout avatar img")
	if optoutImg.Attr("src") != mockURL+"/avatar?v=4" {
		t.Fatalf("consent=false + self_host_media=false expected passthrough avatar src %q, got %q", mockURL+"/avatar?v=4", optoutImg.Attr("src"))
	}
	optoutJSON := testkit.MustFindOne(t, optoutSec, testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}).Text()
	if !strings.Contains(optoutJSON, mockURL+"/avatar?v=4") {
		t.Fatalf("consent=false + self_host_media=false expected passthrough avatar_url in JSON, got %s", optoutJSON)
	}

	badSec := testkit.MustFindOne(t, offDOM, testkit.Query{Tag: "section", ID: "bad_scheme"})
	if len(badSec.FindAll(testkit.Query{Tag: "img"})) != 0 {
		t.Fatal("javascript: and data: avatar URLs must be rejected")
	}

	localSec := testkit.MustFindOne(t, offDOM, testkit.Query{Tag: "section", ID: "local"})
	localImg := testkit.MustFindOne(t, localSec, testkit.Query{Tag: "img", Class: "codehosting-event-card__avatar"}, "#local avatar img")
	if localImg.Attr("src") != "/images/local-avatar.png" {
		t.Fatalf("expected same-origin avatar to be preserved, got %q", localImg.Attr("src"))
	}
}

func TestEventsFragmentPrepopulateBypassesStaleBuildCacheAndMatchesNormalization(t *testing.T) {
	t.Parallel()

	var (
		mu         sync.Mutex
		statusCode = http.StatusOK
		etag       = `"ev-v1"`
		payload    []byte
		hits       int
		lastCC     string
	)
	setResp := func(code int, tag string, items []map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		statusCode = code
		etag = tag
		if items == nil {
			payload = []byte(`{"message":"rate limit"}`)
			return
		}
		payload, _ = json.Marshal(items)
	}
	getStats := func() (int, string) {
		mu.Lock()
		defer mu.Unlock()
		return hits, lastCC
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/gh/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		lastCC = r.Header.Get("Cache-Control")
		code, tag, body := statusCode, etag, payload
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		if code != http.StatusOK {
			w.WriteHeader(code)
			_, _ = w.Write(body)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=300")
		w.Header().Set("ETag", tag)
		_, _ = w.Write(body)
	})
	glEventsBody, _ := json.Marshal([]map[string]any{
		{
			"id":          1,
			"action_name": "pushed to",
			"author":      map[string]any{"username": "glbot"},
			"push_data":   map[string]any{"commit_count": 2, "ref": "main"},
			"created_at":  "2026-12-10T00:00:00Z",
		},
		{
			"id":          2,
			"action_name": "pushed new",
			"author":      map[string]any{"username": "glbot"},
			"push_data":   map[string]any{"ref_type": "tag", "ref": "v1.0.0"},
			"created_at":  "2026-12-09T00:00:00Z",
		},
	})
	mux.HandleFunc("/gl/projects/acme%2Fapp/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(glEventsBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	cacheDir := t.TempDir()
	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
	siteFiles := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ev1.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			srv.URL+"/gh",
		),
		"content/other/index.md": "+++\ntitle = \"Other\"\n+++\n",
		"content/other/ev2.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			srv.URL+"/gh",
		),
		"content/gitlab/index.md": "+++\ntitle = \"GitLab\"\n+++\n",
		"content/gitlab/gl.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\nallowlist = [\"push\", \"release\"]\n+++\n",
			srv.URL+"/gl",
		),
	}

	makeEvent := func(tag string) []map[string]any {
		return []map[string]any{
			{
				"id":         tag,
				"type":       "ReleaseEvent",
				"actor":      map[string]any{"login": "alice"},
				"repo":       map[string]any{"name": "okkur/syna"},
				"payload":    map[string]any{"release": map[string]any{"tag_name": tag, "html_url": "https://example.test/r/" + tag}},
				"created_at": "2026-12-10T00:00:00Z",
			},
		}
	}

	// Build 1: 2 pages hitting same endpoint -> single HTTP request with Cache-Control: no-cache, no-store
	setResp(http.StatusOK, `"ev-v1"`, makeEvent("v1.0.0"))
	pub1 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	h1, cc1 := getStats()
	if h1 != 1 {
		t.Fatalf("expected 1 deduplicated HTTP request in build 1, got %d", h1)
	}
	if !strings.Contains(strings.ToLower(cc1), "no-cache") || !strings.Contains(strings.ToLower(cc1), "no-store") {
		t.Fatalf("expected Cache-Control containing no-cache and no-store, got %q", cc1)
	}
	if html1 := testkit.ReadPublicFile(t, pub1, "index.html"); !strings.Contains(html1, "Published release v1.0.0") {
		t.Fatalf("build 1 missing v1.0.0 release card")
	}

	// Verify GitLab push_data omitting ref_type/action defaults to push/pushed and survives allowlist ["push","release"].
	glHTML := testkit.ReadPublicFile(t, pub1, "gitlab/index.html")
	if !strings.Contains(glHTML, "Pushed 2 commits to main") || !strings.Contains(glHTML, "Published release v1.0.0") {
		t.Fatalf("expected GitLab push_data defaults to match push and release allowlist, got: %s", glHTML)
	}

	// Build 2: same cacheDir (no --ignoreCache) -> must fetch v2.0.0 instead of serving stale v1.0.0
	setResp(http.StatusOK, `"ev-v2"`, makeEvent("v2.0.0"))
	pub2 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	h2, _ := getStats()
	if h2 != 2 {
		t.Fatalf("expected build 2 to bypass persistent cache and fetch v2 (total hits=2), got %d", h2)
	}
	if html2 := testkit.ReadPublicFile(t, pub2, "index.html"); !strings.Contains(html2, "Published release v2.0.0") || strings.Contains(html2, "Published release v1.0.0") {
		t.Fatalf("build 2 served stale event instead of v2.0.0")
	}

	// Build 3: with [httpcache.cache.for] includes = ["**"] -> still fetches fresh v3.0.0
	setResp(http.StatusOK, `"ev-v3"`, makeEvent("v3.0.0"))
	httpCacheCfg := httpAllowCfg + "\n[httpcache.cache.for]\n  includes = [\"**\"]\n"
	pub3 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpCacheCfg), testkit.WithArgs("--cacheDir", cacheDir))
	h3, _ := getStats()
	if h3 != 3 {
		t.Fatalf("expected build 3 with httpcache enabled to fetch v3 (total hits=3), got %d", h3)
	}
	if html3 := testkit.ReadPublicFile(t, pub3, "index.html"); !strings.Contains(html3, "Published release v3.0.0") {
		t.Fatalf("build 3 with httpcache enabled served stale event instead of v3.0.0")
	}

	// Build 4: 403 rate limit fails non-fatally (full consent facade, zero cards) and does not poison cache
	setResp(http.StatusForbidden, "", nil)
	pub4 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	dom4 := testkit.ParseHTML(testkit.ReadPublicFile(t, pub4, "index.html"))
	ev4Facade := testkit.MustFindOne(t, dom4, testkit.Query{HasAttrs: []string{"data-consent-facade"}}, "403 full facade")
	if ev4Facade.HasAttr("data-events-live-facade") || len(dom4.FindAll(testkit.Query{Class: "codehosting-event-card"})) != 0 {
		t.Fatal("403 rate limit build should fall back to full consent facade with zero event cards")
	}

	// Build 5: recovery to v4.0.0 immediately renders v4.0.0 with same cacheDir
	setResp(http.StatusOK, `"ev-v4"`, makeEvent("v4.0.0"))
	pub5 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	if html5 := testkit.ReadPublicFile(t, pub5, "index.html"); !strings.Contains(html5, "Published release v4.0.0") {
		t.Fatalf("build 5 did not recover from prior 403 with v4.0.0")
	}
}

func TestEventsFragmentSortsByTimestampDescendingBeforeSlicing(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	// Out-of-order GitHub events mirroring real API ID-vs-created_at inversion:
	// an older PushEvent appears first, and a newer IssuesEvent appears past count=3.
	ghBody, _ := json.Marshal([]map[string]any{
		{
			"id":         "10",
			"type":       "PushEvent",
			"actor":      map[string]any{"login": "oldpush"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"ref": "refs/heads/old", "size": 1},
			"created_at": "2027-01-01T12:41:07Z",
		},
		{
			"id":         "20",
			"type":       "PushEvent",
			"actor":      map[string]any{"login": "newest"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"ref": "refs/heads/newest", "size": 1},
			"created_at": "2027-01-01T13:53:51Z",
		},
		{
			"id":         "30",
			"type":       "PushEvent",
			"actor":      map[string]any{"login": "yesterday"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"ref": "refs/heads/yesterday", "size": 1},
			"created_at": "2026-12-31T19:20:49Z",
		},
		{
			"id":         "40",
			"type":       "IssuesEvent",
			"actor":      map[string]any{"login": "issueauthor"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"action": "opened", "issue": map[string]any{"number": 99, "title": "Newer issue past count", "html_url": "https://example.test/issues/99"}},
			"created_at": "2027-01-01T12:49:59Z",
		},
		{
			"id":         "50",
			"type":       "PushEvent",
			"actor":      map[string]any{"login": "second"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"ref": "refs/heads/second", "size": 1},
			"created_at": "2027-01-01T12:50:05Z",
		},
	})
	mux.HandleFunc("/gh/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(ghBody)
	})

	// Forgejo cross-timezone + tie + invalid/missing timestamp sorting:
	// 14:09:04+01:00 == 13:09:04Z, which is OLDER than 13:53:51Z.
	// Two equal-timestamp events preserve original API order (tie-first before tie-second).
	// Invalid (Feb 31) and missing timestamps sort last in original API order.
	fjBody, _ := json.Marshal([]map[string]any{
		{
			"id":       1,
			"op_type":  "create_issue",
			"act_user": map[string]any{"login": "invalid"},
			"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
			"content":  "1|Invalid date",
			"created":  "2027-02-31T10:00:00Z",
		},
		{
			"id":       2,
			"op_type":  "create_issue",
			"act_user": map[string]any{"login": "tzplus"},
			"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
			"content":  "2|TZ plus one",
			"created":  "2027-01-01T14:09:04+01:00",
		},
		{
			"id":       3,
			"op_type":  "create_issue",
			"act_user": map[string]any{"login": "tiefirst"},
			"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
			"content":  "3|Tie first",
			"created":  "2027-01-01T13:53:51Z",
		},
		{
			"id":       4,
			"op_type":  "create_issue",
			"act_user": map[string]any{"login": "tiesecond"},
			"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
			"content":  "4|Tie second",
			"created":  "2027-01-01T13:53:51Z",
		},
		{
			"id":       5,
			"op_type":  "create_issue",
			"act_user": map[string]any{"login": "missing"},
			"repo":     map[string]any{"full_name": "forge/tool", "html_url": "https://fj.example.test/forge/tool"},
			"content":  "5|Missing date",
			"created":  "",
		},
	})
	mux.HandleFunc("/fj/users/forge/activities/feeds", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fjBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Sort\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/gh.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 3\n+++\n",
			srv.URL+"/gh",
		),
		"content/_index/fj.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"forge/tool\"\ncount = 5\n+++\n",
			srv.URL+"/fj",
		),
	}, testkit.WithExtraConfig(httpAllowCfg))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	ghCards := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "gh"}, "#gh").FindAll(testkit.Query{Class: "codehosting-event-card"})
	if len(ghCards) != 3 {
		t.Fatalf("expected 3 sorted GitHub cards, got %d", len(ghCards))
	}
	wantGH := []string{"newest", "second", "Newer issue past count"}
	for i, want := range wantGH {
		if got := ghCards[i].Text(); !strings.Contains(got, want) {
			t.Fatalf("gh card[%d] = %q, want substring %q", i, got, want)
		}
	}

	fjCards := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "fj"}, "#fj").FindAll(testkit.Query{Class: "codehosting-event-card"})
	if len(fjCards) != 5 {
		t.Fatalf("expected 5 sorted Forgejo cards, got %d", len(fjCards))
	}
	wantFJ := []string{"Tie first", "Tie second", "TZ plus one", "Invalid date", "Missing date"}
	for i, want := range wantFJ {
		if got := fjCards[i].Text(); !strings.Contains(got, want) {
			t.Fatalf("fj card[%d] = %q, want substring %q", i, got, want)
		}
	}
}

func TestEventsFragmentPushDetailsAndTimestamps(t *testing.T) {
	t.Parallel()

	const (
		ghBefore = "01cb6040da34b2b7ac6426ee8cd9282ef169f54f"
		ghHead   = "e45242617d318a2601cdc27124a051a80edab555"
		ghZero   = "0000000000000000000000000000000000000000"
		glFrom   = "50d4420237a9de7be1304607147aec22e4a14af7"
		glTo     = "c5feabde2d8cd023215af4d2ceeb7a64839fc428"
		fjBefore = "9cbfd5d54d8d012e4c6775cfea56973d7c1bbd9c"
		fjHead   = "38126a73f8d3effdcd7229321e9cd832268f81ba"
	)

	mux := http.NewServeMux()
	ghBody, _ := json.Marshal([]map[string]any{
		{
			"id":         "1",
			"type":       "PushEvent",
			"actor":      map[string]any{"login": "stp-ip"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"ref": "refs/heads/master", "before": ghBefore, "head": ghHead},
			"created_at": "2027-01-01T13:53:51Z",
		},
		{
			"id":         "2",
			"type":       "PushEvent",
			"actor":      map[string]any{"login": "init"},
			"repo":       map[string]any{"name": "okkur/syna"},
			"payload":    map[string]any{"ref": "refs/heads/feature", "before": ghZero, "head": ghHead},
			"created_at": "2027-01-01T12:10:00Z",
		},
		{
			"id":    "3",
			"type":  "PushEvent",
			"actor": map[string]any{"login": "legacy"},
			"repo":  map[string]any{"name": "okkur/syna"},
			"payload": map[string]any{
				"ref":    "refs/heads/legacy",
				"before": ghBefore,
				"head":   ghHead,
				"commits": []map[string]any{
					{"sha": ghBefore, "message": "First commit\n\nBody"},
					{"sha": ghHead, "message": "\n  Second commit subject\n\nMore details"},
				},
			},
			"created_at": "2026-12-10",
		},
	})
	mux.HandleFunc("/gh/repos/okkur/syna/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(ghBody)
	})

	glBody, _ := json.Marshal([]map[string]any{
		{
			"id":          1,
			"action_name": "pushed to",
			"author":      map[string]any{"username": "glalice"},
			"push_data": map[string]any{
				"commit_count": 2,
				"action":       "pushed",
				"ref_type":     "branch",
				"ref":          "main",
				"commit_from":  glFrom,
				"commit_to":    glTo,
				"commit_title": "Add unified compare link\nsecond line",
			},
			"created_at": "2027-01-01T10:20:30Z",
		},
		{
			"id":          2,
			"action_name": "pushed to",
			"author":      map[string]any{"username": "glbulk"},
			"push_data": map[string]any{
				"commit_count": 0,
				"action":       "pushed",
				"ref_type":     "branch",
				"ref":          nil,
				"commit_from":  nil,
				"commit_to":    nil,
				"commit_title": nil,
			},
			"created_at": "2027-01-01T09:15:00Z",
		},
	})
	mux.HandleFunc("/gl/projects/acme%2Fapp/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(glBody)
	})

	fjContentSafe, _ := json.Marshal(map[string]any{
		"Len":        1,
		"CompareURL": fmt.Sprintf("forgejo/forgejo/compare/%s...%s", fjBefore, fjHead),
		"HeadCommit": map[string]any{
			"Sha1":        fjHead,
			"Message":     "Update renovate Docker tag\n\nSigned-off-by: bot",
			"AuthorEmail": "secret@example.test",
			"Signature":   map[string]any{"Signature": "-----BEGIN PGP SIGNATURE-----SECRET-----"},
		},
	})
	fjContentEvil, _ := json.Marshal(map[string]any{
		"Len":        1,
		"CompareURL": "javascript:alert(1)/compare/" + fjBefore + "..." + fjHead,
		"HeadCommit": map[string]any{
			"Sha1":    fjHead,
			"Message": "Safe fallback commit link",
		},
	})
	fjBody, _ := json.Marshal([]map[string]any{
		{
			"id":       1,
			"op_type":  "commit_repo",
			"act_user": map[string]any{"login": "renovate"},
			"repo":     map[string]any{"full_name": "forgejo/forgejo", "html_url": "https://codeberg.org/forgejo/forgejo"},
			"ref_name": "refs/heads/main",
			"content":  string(fjContentSafe),
			"created":  "2027-01-01T14:09:04+01:00",
		},
		{
			"id":       2,
			"op_type":  "commit_repo",
			"act_user": map[string]any{"login": "mallory"},
			"repo":     map[string]any{"full_name": "forgejo/forgejo", "html_url": "https://codeberg.org/forgejo/forgejo"},
			"ref_name": "refs/heads/evil",
			"content":  string(fjContentEvil),
			"created":  "2027-01-01T11:00:00Z",
		},
	})
	mux.HandleFunc("/fj/users/forgejo/activities/feeds", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fjBody)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Push\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/gh.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 3\n+++\n",
			srv.URL+"/gh",
		),
		"content/_index/gl.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 20\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\ncount = 2\n+++\n",
			srv.URL+"/gl",
		),
		"content/_index/fj.md": fmt.Sprintf(
			"+++\nfragment = \"events\"\nweight = 30\nbackend = \"codeberg\"\napi_url = %q\nrepo = \"forgejo/forgejo\"\ncount = 2\n+++\n",
			srv.URL+"/fj",
		),
	}, testkit.WithExtraConfig(httpAllowCfg))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	// GitHub assertions
	ghCards := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "gh"}).FindAll(testkit.Query{Class: "codehosting-event-card"})
	if len(ghCards) != 3 {
		t.Fatalf("expected 3 gh cards, got %d", len(ghCards))
	}
	// Card 0: slim PushEvent -> "Pushed to master", compare URL, range badge, UTC HH:MM time
	gh0Link := testkit.MustFindOne(t, ghCards[0], testkit.Query{Tag: "a", Class: "font-weight-bold"}, "gh0 link")
	if gh0Link.Text() != "Pushed to master" || gh0Link.Attr("href") != fmt.Sprintf("https://github.com/okkur/syna/compare/%s...%s", ghBefore, ghHead) {
		t.Fatalf("unexpected gh0 link: text=%q href=%q", gh0Link.Text(), gh0Link.Attr("href"))
	}
	if sha := testkit.MustFindOne(t, ghCards[0], testkit.Query{Class: "codehosting-event-card__sha"}).Text(); sha != "01cb604…e452426" {
		t.Fatalf("unexpected gh0 sha badge: %q", sha)
	}
	gh0Time := testkit.MustFindOne(t, ghCards[0], testkit.Query{Tag: "time"}, "gh0 time")
	if gh0Time.Text() != "2027-01-01 13:53" || gh0Time.Attr("datetime") != "2027-01-01T13:53:51Z" || gh0Time.Attr("title") != "2027-01-01 13:53 UTC" {
		t.Fatalf("unexpected gh0 time: text=%q attrs=%+v", gh0Time.Text(), gh0Time.Attrs)
	}
	// Card 1: initial push (zero before) -> single short SHA + /commit/<head>
	gh1Link := testkit.MustFindOne(t, ghCards[1], testkit.Query{Tag: "a", Class: "font-weight-bold"}, "gh1 link")
	if gh1Link.Text() != "Pushed to feature" || gh1Link.Attr("href") != fmt.Sprintf("https://github.com/okkur/syna/commit/%s", ghHead) {
		t.Fatalf("unexpected gh1 link: text=%q href=%q", gh1Link.Text(), gh1Link.Attr("href"))
	}
	if sha := testkit.MustFindOne(t, ghCards[1], testkit.Query{Class: "codehosting-event-card__sha"}).Text(); sha != "e452426" {
		t.Fatalf("unexpected gh1 sha badge: %q", sha)
	}
	// Card 2: legacy commits payload + date-only timestamp (no 00:00, no title)
	gh2Link := testkit.MustFindOne(t, ghCards[2], testkit.Query{Tag: "a", Class: "font-weight-bold"}, "gh2 link")
	if gh2Link.Text() != "Pushed 2 commits to legacy" {
		t.Fatalf("unexpected gh2 link text: %q", gh2Link.Text())
	}
	if det := testkit.MustFindOne(t, ghCards[2], testkit.Query{Class: "codehosting-event-card__detail"}).Text(); det != "Second commit subject" {
		t.Fatalf("unexpected gh2 detail: %q", det)
	}
	gh2Time := testkit.MustFindOne(t, ghCards[2], testkit.Query{Tag: "time"}, "gh2 time")
	if gh2Time.Text() != "2026-12-10" || gh2Time.Attr("datetime") != "2026-12-10" || gh2Time.HasAttr("title") {
		t.Fatalf("date-only timestamp should omit 00:00 and title: text=%q attrs=%+v", gh2Time.Text(), gh2Time.Attrs)
	}

	// GitLab assertions
	glCards := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "gl"}).FindAll(testkit.Query{Class: "codehosting-event-card"})
	if len(glCards) != 2 {
		t.Fatalf("expected 2 gl cards, got %d", len(glCards))
	}
	gl0Link := testkit.MustFindOne(t, glCards[0], testkit.Query{Tag: "a", Class: "font-weight-bold"}, "gl0 link")
	if gl0Link.Text() != "Pushed 2 commits to main" || gl0Link.Attr("href") != fmt.Sprintf("https://gl.example.test/acme/app/-/compare/%s...%s", glFrom, glTo) {
		t.Fatalf("unexpected gl0 link: text=%q href=%q", gl0Link.Text(), gl0Link.Attr("href"))
	}
	if sha := testkit.MustFindOne(t, glCards[0], testkit.Query{Class: "codehosting-event-card__sha"}).Text(); sha != "50d4420…c5feabd" {
		t.Fatalf("unexpected gl0 sha badge: %q", sha)
	}
	if det := testkit.MustFindOne(t, glCards[0], testkit.Query{Class: "codehosting-event-card__detail"}).Text(); det != "Add unified compare link" {
		t.Fatalf("unexpected gl0 detail: %q", det)
	}
	if gl1Text := testkit.MustFindOne(t, glCards[1], testkit.Query{Tag: "a", Class: "font-weight-bold"}).Text(); gl1Text != "Pushed changes" {
		t.Fatalf("expected GitLab bulk push fallback 'Pushed changes', got %q", gl1Text)
	}

	// Forgejo assertions (relative CompareURL, +01:00 -> UTC 13:09, javascript: rejected, PGP/email stripped)
	fjSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "fj"})
	fjCards := fjSec.FindAll(testkit.Query{Class: "codehosting-event-card"})
	if len(fjCards) != 2 {
		t.Fatalf("expected 2 fj cards, got %d", len(fjCards))
	}
	fj0Link := testkit.MustFindOne(t, fjCards[0], testkit.Query{Tag: "a", Class: "font-weight-bold"}, "fj0 link")
	if fj0Link.Attr("href") != fmt.Sprintf("https://codeberg.org/forgejo/forgejo/compare/%s...%s", fjBefore, fjHead) {
		t.Fatalf("unexpected fj0 compare href: %q", fj0Link.Attr("href"))
	}
	if sha := testkit.MustFindOne(t, fjCards[0], testkit.Query{Class: "codehosting-event-card__sha"}).Text(); sha != "9cbfd5d…38126a7" {
		t.Fatalf("unexpected fj0 sha badge: %q", sha)
	}
	if det := testkit.MustFindOne(t, fjCards[0], testkit.Query{Class: "codehosting-event-card__detail"}).Text(); det != "Update renovate Docker tag" {
		t.Fatalf("unexpected fj0 detail: %q", det)
	}
	fj0Time := testkit.MustFindOne(t, fjCards[0], testkit.Query{Tag: "time"}, "fj0 time")
	if fj0Time.Text() != "2027-01-01 13:09" || fj0Time.Attr("datetime") != "2027-01-01T13:09:04Z" || fj0Time.Attr("title") != "2027-01-01 13:09 UTC" {
		t.Fatalf("unexpected fj0 UTC time conversion: text=%q attrs=%+v", fj0Time.Text(), fj0Time.Attrs)
	}
	fj1Link := testkit.MustFindOne(t, fjCards[1], testkit.Query{Tag: "a", Class: "font-weight-bold"}, "fj1 link")
	if fj1Link.Attr("href") != fmt.Sprintf("https://codeberg.org/forgejo/forgejo/commit/%s", fjHead) {
		t.Fatalf("expected malicious javascript: CompareURL to fall back to /commit/<head>, got %q", fj1Link.Attr("href"))
	}
	fjPrepop := testkit.MustFindOne(t, fjSec, testkit.Query{Tag: "script", Attrs: map[string]string{"data-events-prepopulate": ""}}).Text()
	if strings.Contains(fjPrepop, "secret@example.test") || strings.Contains(fjPrepop, "PGP SIGNATURE") || strings.Contains(fjPrepop, "javascript:") {
		t.Fatalf("Forgejo prepopulated JSON leaked email, PGP signature, or javascript: URL: %s", fjPrepop)
	}
}
