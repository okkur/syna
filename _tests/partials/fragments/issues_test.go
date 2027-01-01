package fragments

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestIssuesFragmentDialectsSSRAndValidation(t *testing.T) {
	t.Parallel()

	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

	ghBody, _ := json.Marshal([]map[string]any{
		{
			"number":       100,
			"title":        "PR disguised as issue",
			"html_url":     "https://example.test/pull/100",
			"state":        "open",
			"pull_request": map[string]any{"url": "https://example.test/pulls/100"},
			"labels":       []map[string]any{{"name": "bug", "color": "d73a4a"}},
			"comments":     1,
			"user":         map[string]any{"login": "prbot"},
			"updated_at":   "2026-12-12T10:00:00Z",
		},
		{
			"number":   101,
			"title":    "Fix color sanitization",
			"html_url": "HTTPS://example.test/issues/101",
			"state":    "open",
			"labels": []map[string]any{
				{"name": "bug", "color": "d73a4a"},
				{"name": "short", "color": "#abc"},
				{"name": "badlen", "color": "12345"},
				{"name": "evil", "color": "red;background:url(evil)"},
			},
			"comments":   1,
			"user":       map[string]any{"login": "alice"},
			"updated_at": "2026-12-11T09:00:00Z",
		},
		{
			"number":     102,
			"title":      "Closed roadmap item",
			"html_url":   "javascript:alert(1)",
			"state":      "closed",
			"labels":     []map[string]any{},
			"comments":   3,
			"user":       map[string]any{"login": "bob"},
			"updated_at": "2026-12-10T08:00:00Z",
		},
		{
			"number":     103,
			"title":      "Sliced out issue",
			"html_url":   "https://example.test/issues/103",
			"state":      "open",
			"labels":     []map[string]any{},
			"comments":   0,
			"user":       map[string]any{"login": "carol"},
			"updated_at": "2026-12-09T07:00:00Z",
		},
	})
	glBody, _ := json.Marshal([]map[string]any{
		{
			"id":               99999,
			"iid":              42,
			"title":            "GitLab nested issue",
			"web_url":          "https://gitlab.example.test/acme/team/app/-/issues/42",
			"state":            "opened",
			"labels":           []any{map[string]any{"name": "help wanted", "color": "#428bca"}, "bare-label"},
			"user_notes_count": 5,
			"author":           map[string]any{"username": "gluser"},
			"updated_at":       "2026-12-11T12:00:00Z",
		},
	})
	fjBody, _ := json.Marshal([]map[string]any{
		{
			"number":     7,
			"title":      "Missing second label",
			"html_url":   "https://git.example.test/forge/tool/issues/7",
			"state":      "open",
			"labels":     []map[string]any{{"name": "good first issue", "color": "7057ff"}},
			"comments":   0,
			"user":       map[string]any{"login": "dana"},
			"updated_at": "2026-12-12T00:00:00Z",
		},
		{
			"number":     8,
			"title":      "Has both labels",
			"html_url":   "https://git.example.test/forge/tool/issues/8",
			"state":      "open",
			"labels":     []map[string]any{{"name": "Good First Issue", "color": "7057ff"}, {"name": "DOCS", "color": "0075ca"}},
			"comments":   2,
			"user":       map[string]any{"login": "erin"},
			"updated_at": "2026-12-11T00:00:00Z",
		},
	})

	ghBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", ghBody)
	glBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", glBody)
	fjBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", fjBody)
	emptyBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", []byte(`[]`))
	errBase := testkit.StartMockHTTPServer(t, http.StatusNotFound, "text/plain", []byte("not found"))

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/gh.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 10\nbackground = \"dark\"\ntitle = \"GH Issues\"\nrepo = \"okkur/syna\"\napi_url = %q\nstate = \"opened\"\nlabels = [\"good first issue\", \"Good First Issue\", \"bug\"]\ncount = 2\ncache_ttl = 120\nnew_issue_template = \"bug report.yml\"\nnew_issue_text = \"Report Bug\"\nconsent = false\n+++\n",
			ghBase,
		),
		"content/_index/prim_cta.md": "+++\nfragment = \"issues\"\nweight = 20\nbackground = \"primary\"\nrepo = \"okkur/syna\"\nprepopulate = false\nconsent = false\n+++\n",
		"content/_index/gated.md": "+++\nfragment = \"issues\"\nweight = 30\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
		"content/_index/gated_prepop.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 35\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 2\n+++\n",
			ghBase,
		),
		"content/_index/gated_fail.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 36\nrepo = \"okkur/syna\"\napi_url = %q\n+++\n",
			errBase,
		),
		"content/_index/gated_empty.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 37\nrepo = \"okkur/syna\"\napi_url = %q\n+++\n",
			emptyBase,
		),
		"content/backends/index.md":  "+++\ntitle = \"Backends\"\n+++\n",
		"content/backends/gl.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gitlab.example.test\"\napi_url = %q\nrepo = \"acme/team/app\"\nlabels = [\"help wanted\"]\nnew_issue_template = \"Bug Report\"\nnew_issue_button = false\nconsent = false\n+++\n",
			glBase,
		),
		"content/backends/fj.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://git.example.test\"\napi_url = %q\nrepo = \"forge/tool\"\nlabels = [\"good first issue\", \"docs\"]\nicon = \"fas fa-code\"\nnew_issue_template = \".forgejo/issue_template/bug.yaml\"\nconsent = false\n+++\n",
			fjBase,
		),
		"content/backends/cb.md": "+++\nfragment = \"issues\"\nweight = 30\nbackend = \"codeberg\"\nrepo = \"forge/lib\"\nstate = \"closed\"\nprepopulate = false\n+++\n",
		"content/backends/gt.md": "+++\nfragment = \"issues\"\nweight = 40\nbackend = \"gitea\"\nbase_url = \"https://gitea.example.test\"\nrepo = \"org/proj\"\nstate = \"all\"\nprepopulate = false\n+++\n",
		"content/static/index.md": "+++\ntitle = \"Static\"\n+++\n",
		"content/static/ok.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 2\nlive = false\n+++\n",
			ghBase,
		),
		"content/static/empty.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\n+++\n",
			emptyBase,
		),
		"content/static/fail.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 30\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\n+++\n",
			errBase,
		),
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/iss.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 2\n+++\n",
			ghBase,
		),
		"content/zero/index.md": "+++\ntitle = \"Zero\"\n+++\n",
		"content/zero/iss.md":   "+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\ncount = 0\n+++\n",
	}, testkit.WithExtraConfig(httpAllowCfg))

	// Home: GitHub SSR, PR exclusion, color sanitization, inline script absence, CTA template URL, button contrast
	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)

	ghSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "gh"}, "#gh")
	ghDiv := testkit.MustFindOne(t, ghSec, testkit.Query{Class: "codehosting-issues"}, "#gh .codehosting-issues")
	if ghDiv.Attr("data-backend") != "github" ||
		ghDiv.Attr("data-state") != "open" ||
		ghDiv.Attr("data-count") != "2" ||
		ghDiv.Attr("data-cache-ttl") != "120" ||
		ghDiv.Attr("data-live") != "true" ||
		ghDiv.Attr("data-prepopulated") != "true" ||
		ghDiv.Attr("data-prepopulate-date") == "" ||
		ghDiv.Attr("data-endpoint") != ghBase+"/repos/okkur/syna/issues?state=open&sort=updated&direction=desc&per_page=50&labels=good%20first%20issue,bug" {
		t.Fatalf("unexpected GitHub issues data attrs: %+v", ghDiv.Attrs)
	}
	var parsedLabels []string
	if err := json.Unmarshal([]byte(ghDiv.Attr("data-labels")), &parsedLabels); err != nil || len(parsedLabels) != 2 {
		t.Fatalf("expected deduplicated 2-item JSON data-labels, got %q (err=%v)", ghDiv.Attr("data-labels"), err)
	}
	if ghSec.FindOne(testkit.Query{Tag: "script"}) != nil {
		t.Fatal("Option B issues fragment must not emit inline <script> inside section")
	}

	ghCards := ghSec.FindAll(testkit.Query{Class: "codehosting-issue-card"})
	if len(ghCards) != 2 {
		t.Fatalf("expected 2 SSR cards (PR excluded, sliced to count=2), got %d", len(ghCards))
	}
	ghText := ghSec.Text()
	if strings.Contains(ghText, "PR disguised as issue") || strings.Contains(ghText, "Sliced out issue") {
		t.Fatalf("PR or sliced-out issue leaked into SSR output: %s", ghText)
	}
	if !strings.Contains(ghText, "Fix color sanitization") || !strings.Contains(ghText, "Closed roadmap item") {
		t.Fatalf("missing expected SSR issue titles: %s", ghText)
	}
	if strings.Contains(homeHTML, "javascript:alert(1)") || strings.Contains(homeHTML, "url(evil)") || strings.Contains(homeHTML, "#12345") {
		t.Fatalf("unsafe URL or invalid color leaked into SSR HTML")
	}
	if !strings.Contains(homeHTML, "background-color: #d73a4a;") || !strings.Contains(homeHTML, "background-color: #abc;") {
		t.Fatalf("expected normalized hex swatch colors #d73a4a and #abc in SSR HTML")
	}
	// 1 comment singular, 3 comments plural + exact metadata separator spacing matching JS
	if !strings.Contains(ghText, "1 comment") || !strings.Contains(ghText, "3 comments") {
		t.Fatalf("expected singular/plural comment labels, got: %s", ghText)
	}
	if !strings.Contains(homeHTML, `<span>#101</span> · <span>@alice</span> · <span class="codehosting-issue-card__comments"`) {
		t.Fatalf("expected SSR issue metadata to keep spaces on both sides of middle dot separator")
	}
	if !strings.Contains(homeHTML, `href="HTTPS://example.test/issues/101"`) {
		t.Fatalf("expected uppercase HTTPS:// issue URL to be preserved as a link in SSR HTML")
	}
	// CTA button with template URL & custom text
	cta := testkit.MustFindOne(t, ghSec, testkit.Query{Class: "codehosting-issues__cta"}, "#gh CTA")
	if cta.Attr("href") != "https://github.com/okkur/syna/issues/new?template=bug%20report.yml" ||
		!strings.Contains(cta.Text(), "Report Bug") ||
		cta.Attr("target") != "_blank" || cta.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected CTA attrs/text: %+v %q", cta.Attrs, cta.Text())
	}
	// Primary bg auto-contrasts CTA button to btn-light (not btn-primary)
	primCTA := testkit.MustFindOne(t, testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "prim_cta"}), testkit.Query{Class: "codehosting-issues__cta"})
	if !primCTA.HasClass("btn-light") || primCTA.HasClass("btn-primary") {
		t.Fatalf("expected CTA on bg=primary to flip to btn-light, got classes=%v", primCTA.Classes())
	}

	// Ungated prepopulated #gh shows initial snapshot notice
	if ghSec.FindOne(testkit.Query{Class: "codehosting-issues__snapshot"}) == nil {
		t.Fatal("ungated prepopulated #gh should include .codehosting-issues__snapshot in initial SSR HTML")
	}

	// Default external live issues fragment with prepopulate=false is wrapped in a full consent facade; consent = false opts out
	gatedSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "gated"}, "#gated")
	gatedFacade := testkit.MustFindOne(t, gatedSec, testkit.Query{Attrs: map[string]string{"data-consent-service": "github"}}, "#gated facade")
	if gatedFacade.HasAttr("data-issues-live-facade") {
		t.Fatal("prepopulate=false must use full consent facade, not data-issues-live-facade")
	}
	if ghSec.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("consent = false must omit consent facade on #gh")
	}

	// Gated prepopulated live issues show SSR cards + static CTA/all-link + compact live-updates consent bar (zero <script>, no duplicate snapshot notice)
	gpSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "gated_prepop"}, "#gated_prepop")
	gpDiv := testkit.MustFindOne(t, gpSec, testkit.Query{Class: "codehosting-issues"}, "#gated_prepop .codehosting-issues")
	if gpDiv.Attr("data-consent-defer") != "true" {
		t.Fatalf("expected #gated_prepop data-consent-defer=true, got %+v", gpDiv.Attrs)
	}
	gpFacade := testkit.MustFindOne(t, gpDiv, testkit.Query{Attrs: map[string]string{"data-consent-facade": "", "data-issues-live-facade": "true", "data-consent-service": "github"}}, "#gated_prepop live facade")
	if !strings.Contains(gpFacade.Text(), gpDiv.Attr("data-prepopulate-date")) || !strings.Contains(gpFacade.Text(), "Load live updates") {
		t.Fatalf("#gated_prepop live facade missing snapshot date or Load live updates: %q", gpFacade.Text())
	}
	if gpSec.FindOne(testkit.Query{Tag: "script"}) != nil {
		t.Fatal("Option B gated prepopulated issues fragment must not emit inline <script>")
	}
	if gpSec.FindOne(testkit.Query{Class: "codehosting-issues__snapshot"}) != nil {
		t.Fatal("#gated_prepop must not duplicate .codehosting-issues__snapshot alongside live-updates consent bar")
	}
	if len(gpSec.FindAll(testkit.Query{Class: "codehosting-issue-card"})) != 2 ||
		gpSec.FindOne(testkit.Query{Class: "codehosting-issues__cta"}) == nil ||
		gpSec.FindOne(testkit.Query{Class: "codehosting-issues__all-link"}) == nil {
		t.Fatal("#gated_prepop must render 2 SSR cards, CTA button, and View all issues link directly outside <template>")
	}

	// Gated failed prepopulation falls back to full consent facade wrapping <template>
	gfSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "gated_fail"}, "#gated_fail")
	gfFacade := testkit.MustFindOne(t, gfSec, testkit.Query{HasAttrs: []string{"data-consent-facade"}}, "#gated_fail facade")
	if gfFacade.HasAttr("data-issues-live-facade") {
		t.Fatal("failed prepopulation must use full consent facade, not data-issues-live-facade")
	}
	testkit.MustFindOne(t, gfFacade, testkit.Query{Tag: "template", HasAttrs: []string{"data-consent-template"}}, "#gated_fail consent template")
	if len(gfSec.FindAll(testkit.Query{Class: "codehosting-issue-card"})) != 0 {
		t.Fatal("failed prepopulation must not render SSR cards")
	}

	// Gated empty [] snapshot shows live-updates bar + empty state + CTA directly
	geSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "gated_empty"}, "#gated_empty")
	testkit.MustFindOne(t, geSec, testkit.Query{Attrs: map[string]string{"data-consent-facade": "", "data-issues-live-facade": "true"}}, "#gated_empty live facade")
	testkit.MustFindOne(t, geSec, testkit.Query{Class: "codehosting-issues__empty"}, "#gated_empty empty state")
	testkit.MustFindOne(t, geSec, testkit.Query{Class: "codehosting-issues__cta"}, "#gated_empty CTA")

	// provider = "custom" with prepopulate = true renders SSR cards + snapshot notice + data-consent-defer + gated reveal script
	customPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Custom CMP\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/iss.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 2\n+++\n",
			ghBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg+"\n[params.privacy]\n  provider = \"custom\"\n[params.privacy.external]\n  script_attr = \"data-cmp\"\n"))
	customDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, customPub, "index.html"))
	customSec := testkit.MustFindOne(t, customDOM, testkit.Query{Tag: "section", ID: "iss"}, "custom #iss")
	customDiv := testkit.MustFindOne(t, customSec, testkit.Query{Class: "codehosting-issues"}, "custom .codehosting-issues")
	if customDiv.Attr("data-consent-defer") != "true" {
		t.Fatalf("expected provider=custom prepopulated issues data-consent-defer=true, got %+v", customDiv.Attrs)
	}
	if customSec.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("provider=custom must not emit built-in consent facade")
	}
	testkit.MustFindOne(t, customDiv, testkit.Query{Class: "codehosting-issues__snapshot"}, "custom snapshot notice")
	if len(customDiv.FindAll(testkit.Query{Class: "codehosting-issue-card"})) != 2 {
		t.Fatalf("expected 2 SSR cards under provider=custom, got %d", len(customDiv.FindAll(testkit.Query{Class: "codehosting-issue-card"})))
	}
	testkit.MustFindOne(t, customSec, testkit.Query{Tag: "script", Attrs: map[string]string{"type": "text/plain", "data-cmp": "github"}}, "custom gated reveal script")

	// Head CSS & syna-issues JS emitted on live page
	var hasCSS, hasJS bool
	for _, l := range testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "/styles/syna/codehosting") {
			hasCSS = true
		}
	}
	for _, s := range homeDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "scripts/syna-issues") {
			hasJS = true
		}
	}
	if !hasCSS || !hasJS {
		t.Fatalf("expected codehosting CSS (%v) and syna-issues JS (%v)", hasCSS, hasJS)
	}

	// Backends: GitLab, Forgejo, Codeberg, Gitea
	bDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "backends/index.html"))
	glSec := testkit.MustFindOne(t, bDOM, testkit.Query{Tag: "section", ID: "gl"})
	glDiv := testkit.MustFindOne(t, glSec, testkit.Query{Class: "codehosting-issues"})
	if glDiv.Attr("data-endpoint") != glBase+"/projects/acme%2Fteam%2Fapp/issues?state=opened&order_by=updated_at&sort=desc&with_labels_details=true&per_page=50&labels=help%20wanted" ||
		glDiv.Attr("data-fallback-url") != "https://gitlab.example.test/acme/team/app/-/issues" {
		t.Fatalf("unexpected GitLab issues attrs: %+v", glDiv.Attrs)
	}
	if glSec.FindOne(testkit.Query{Class: "codehosting-issues__cta"}) != nil {
		t.Fatal("new_issue_button=false must omit CTA button")
	}
	glAll := testkit.MustFindOne(t, glSec, testkit.Query{Class: "codehosting-issues__all-link"})
	if glAll.Attr("href") != "https://gitlab.example.test/acme/team/app/-/issues" {
		t.Fatalf("unexpected GitLab fallback link: %+v", glAll.Attrs)
	}
	if !strings.Contains(glSec.Text(), "#42") || !strings.Contains(glSec.Text(), "@gluser") ||
		!strings.Contains(glSec.Text(), "help wanted") || !strings.Contains(glSec.Text(), "bare-label") ||
		!strings.Contains(glSec.Text(), "5 comments") {
		t.Fatalf("unexpected GitLab normalized card text: %s", glSec.Text())
	}

	fjSec := testkit.MustFindOne(t, bDOM, testkit.Query{Tag: "section", ID: "fj"})
	fjDiv := testkit.MustFindOne(t, fjSec, testkit.Query{Class: "codehosting-issues"})
	if fjDiv.Attr("data-endpoint") != fjBase+"/repos/forge/tool/issues?state=open&type=issues&sort=recentupdate&limit=50" ||
		fjDiv.Attr("data-icon-class") != "fas fa-code" {
		t.Fatalf("unexpected Forgejo issues attrs: %+v", fjDiv.Attrs)
	}
	fjCTA := testkit.MustFindOne(t, fjSec, testkit.Query{Class: "codehosting-issues__cta"})
	if fjCTA.Attr("href") != "https://git.example.test/forge/tool/issues/new?template=.forgejo%2Fissue_template%2Fbug.yaml" {
		t.Fatalf("unexpected Forgejo template CTA href: %q", fjCTA.Attr("href"))
	}
	fjCards := fjSec.FindAll(testkit.Query{Class: "codehosting-issue-card"})
	if len(fjCards) != 1 || !strings.Contains(fjSec.Text(), "Has both labels") || strings.Contains(fjSec.Text(), "Missing second label") {
		t.Fatalf("expected Forgejo AND filter to keep only #8, got %d cards: %s", len(fjCards), fjSec.Text())
	}

	cbSec := testkit.MustFindOne(t, bDOM, testkit.Query{Tag: "section", ID: "cb"})
	cbFacade := testkit.MustFindOne(t, cbSec, testkit.Query{Attrs: map[string]string{"data-consent-service": "codeberg"}}, "#cb facade")
	cbDiv := testkit.MustFindOne(t, cbFacade, testkit.Query{Class: "codehosting-issues"}, "#cb .codehosting-issues")
	if cbDiv.Attr("data-endpoint") != "https://codeberg.org/api/v1/repos/forge/lib/issues?state=closed&type=issues&sort=recentupdate&limit=50" {
		t.Fatalf("unexpected Codeberg endpoint inside facade: %q", cbDiv.Attr("data-endpoint"))
	}
	gtSec := testkit.MustFindOne(t, bDOM, testkit.Query{Tag: "section", ID: "gt"})
	gtFacade := testkit.MustFindOne(t, gtSec, testkit.Query{Attrs: map[string]string{"data-consent-service": "gitea"}}, "#gt facade")
	gtDiv := testkit.MustFindOne(t, gtFacade, testkit.Query{Class: "codehosting-issues"}, "#gt .codehosting-issues")
	if gtDiv.Attr("data-endpoint") != "https://gitea.example.test/api/v1/repos/org/proj/issues?state=all&type=issues&sort=recentupdate&limit=50" {
		t.Fatalf("unexpected Gitea endpoint inside facade: %q", gtDiv.Attr("data-endpoint"))
	}

	// live = false: zero syna-issues.js, zero consent facade, SSR cards + snapshot banner, empty [] -> empty state, fetch error -> error state
	stHTML := testkit.ReadPublicFile(t, pub, "static/index.html")
	stDOM := testkit.ParseHTML(stHTML)
	if stDOM.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("live=false must not emit consent facade")
	}
	for _, s := range stDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-issues") {
			t.Fatalf("live=false must not load syna-issues.js, got %q", s.Attr("src"))
		}
	}
	okSec := testkit.MustFindOne(t, stDOM, testkit.Query{Tag: "section", ID: "ok"})
	if okSec.FindOne(testkit.Query{Class: "codehosting-issues__snapshot"}) == nil || len(okSec.FindAll(testkit.Query{Class: "codehosting-issue-card"})) != 2 {
		t.Fatalf("live=false ok section expected snapshot notice + 2 SSR cards")
	}
	emptySec := testkit.MustFindOne(t, stDOM, testkit.Query{Tag: "section", ID: "empty"})
	if emptySec.FindOne(testkit.Query{Class: "codehosting-issues__empty"}) == nil || emptySec.FindOne(testkit.Query{Class: "codehosting-issues__error"}) != nil {
		t.Fatalf("live=false empty [] snapshot must render empty state, not error")
	}
	failSec := testkit.MustFindOne(t, stDOM, testkit.Query{Tag: "section", ID: "fail"})
	if failSec.FindOne(testkit.Query{Class: "codehosting-issues__error"}) == nil {
		t.Fatalf("live=false failed prepopulation must render error state")
	}

	// disable_js = true: zero non-ld+json scripts, STILL renders SSR cards + snapshot notice
	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	for _, s := range nojsDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("disable_js=true emitted <script>: %+v", s.Attrs)
		}
	}
	nojsSec := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "section", ID: "iss"})
	if nojsSec.FindOne(testkit.Query{Class: "codehosting-issues__snapshot"}) == nil ||
		len(nojsSec.FindAll(testkit.Query{Class: "codehosting-issue-card"})) != 2 ||
		nojsSec.FindOne(testkit.Query{Class: "codehosting-issues__cta"}) == nil {
		t.Fatalf("disable_js=true must render SSR snapshot notice, 2 cards, and CTA button")
	}

	// count = 0: empty state, zero syna-issues.js, zero consent facade
	zeroDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "zero/index.html"))
	for _, s := range zeroDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-issues") {
			t.Fatalf("count=0 must not load syna-issues.js")
		}
	}
	if zeroDOM.FindOne(testkit.Query{HasAttrs: []string{"data-consent-facade"}}) != nil {
		t.Fatal("count=0 must not emit consent facade")
	}
	if testkit.MustFindOne(t, zeroDOM, testkit.Query{Tag: "section", ID: "iss"}).FindOne(testkit.Query{Class: "codehosting-issues__empty"}) == nil {
		t.Fatal("count=0 must render .codehosting-issues__empty")
	}

	// Validation errors
	for name, tc := range map[string]struct {
		fm   string
		want string
	}{
		"missing_repo":        {"fragment = \"issues\"\nweight = 10\n", "requires 'repo'"},
		"invalid_repo":        {"fragment = \"issues\"\nweight = 10\nrepo = \"onlyowner\"\n", "invalid 'repo'"},
		"gitlab_bad_repo":     {"fragment = \"issues\"\nweight = 10\nbackend = \"gitlab\"\nrepo = \"acme/\"\n", "invalid 'repo'"},
		"forgejo_no_base_url": {"fragment = \"issues\"\nweight = 10\nbackend = \"forgejo\"\nrepo = \"a/b\"\n", "requires 'base_url'"},
		"gitea_no_base_url":   {"fragment = \"issues\"\nweight = 10\nbackend = \"gitea\"\nrepo = \"a/b\"\n", "requires 'base_url'"},
		"invalid_state":       {"fragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\nstate = \"opne\"\n", "invalid 'state'"},
		"unsupported_backend": {"fragment = \"issues\"\nweight = 10\nbackend = \"svn\"\nrepo = \"a/b\"\n", "unsupported backend"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			files := map[string]string{
				"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
				"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md":     "+++\nheadless = true\n+++\n",
				"content/_index/issues.md":    "+++\n" + tc.fm + "+++\n",
			}
			errOut := testkit.BuildSiteExpectError(t, files)
			if !strings.Contains(errOut, tc.want) {
				t.Fatalf("%s: expected error containing %q, got:\n%s", name, tc.want, errOut)
			}
		})
	}

	// Demo-mode alert + CSS gating
	demoPub := testkit.BuildSite(t, map[string]string{
		"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/issues.md":    "+++\nfragment = \"issues\"\nweight = 10\n+++\n",
	}, testkit.WithExtraConfig("\n[params]\n  debug = true\n"), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
	demoHTML := testkit.ReadPublicFile(t, demoPub, "index.html")
	if !strings.Contains(demoHTML, "alert-danger") || !strings.Contains(demoHTML, "requires") || !strings.Contains(demoHTML, "repo") {
		t.Fatal("expected demo-mode warning alert when repo is missing")
	}
	if strings.Contains(demoHTML, "/styles/syna/codehosting") {
		t.Fatal("invalid issues config must not load codehosting.css")
	}
}

func TestIssuesFragmentPrepopulateBypassesStaleBuildCache(t *testing.T) {
	t.Parallel()

	var (
		mu         sync.Mutex
		statusCode = http.StatusOK
		etag       = `"iss-v1"`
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
	mux.HandleFunc("/repos/okkur/syna/issues", func(w http.ResponseWriter, r *http.Request) {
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
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Header().Set("ETag", tag)
		_, _ = w.Write(body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	cacheDir := t.TempDir()
	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
	siteFiles := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/iss1.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			srv.URL,
		),
		"content/other/index.md": "+++\ntitle = \"Other\"\n+++\n",
		"content/other/iss2.md": fmt.Sprintf(
			"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncount = 1\n+++\n",
			srv.URL,
		),
	}

	makeIssue := func(num int, title string) []map[string]any {
		return []map[string]any{
			{
				"number":     num,
				"title":      title,
				"html_url":   fmt.Sprintf("https://example.test/issues/%d", num),
				"state":      "open",
				"labels":     []map[string]any{{"name": "bug", "color": "d73a4a"}},
				"comments":   1,
				"user":       map[string]any{"login": "alice"},
				"updated_at": "2026-12-10T00:00:00Z",
			},
		}
	}

	// Build 1: 2 fragments hitting same endpoint -> single request with Cache-Control: no-cache, no-store
	setResp(http.StatusOK, `"iss-v1"`, makeIssue(1, "Issue snapshot v1"))
	pub1 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	h1, cc1 := getStats()
	if h1 != 1 {
		t.Fatalf("expected 1 deduplicated HTTP request in build 1, got %d", h1)
	}
	if !strings.Contains(strings.ToLower(cc1), "no-cache") || !strings.Contains(strings.ToLower(cc1), "no-store") {
		t.Fatalf("expected Cache-Control containing no-cache and no-store, got %q", cc1)
	}
	if html1 := testkit.ReadPublicFile(t, pub1, "index.html"); !strings.Contains(html1, "Issue snapshot v1") {
		t.Fatalf("build 1 missing Issue snapshot v1")
	}

	// Build 2: same cacheDir (no --ignoreCache) -> must fetch v2 instead of serving stale v1
	setResp(http.StatusOK, `"iss-v2"`, makeIssue(2, "Issue snapshot v2"))
	pub2 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	h2, _ := getStats()
	if h2 != 2 {
		t.Fatalf("expected build 2 to bypass persistent cache and fetch v2 (total hits=2), got %d", h2)
	}
	if html2 := testkit.ReadPublicFile(t, pub2, "index.html"); !strings.Contains(html2, "Issue snapshot v2") || strings.Contains(html2, "Issue snapshot v1") {
		t.Fatalf("build 2 served stale issue instead of v2")
	}

	// Build 3: with [httpcache.cache.for] includes = ["**"] -> still fetches fresh v3
	setResp(http.StatusOK, `"iss-v3"`, makeIssue(3, "Issue snapshot v3"))
	httpCacheCfg := httpAllowCfg + "\n[httpcache.cache.for]\n  includes = [\"**\"]\n"
	pub3 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpCacheCfg), testkit.WithArgs("--cacheDir", cacheDir))
	h3, _ := getStats()
	if h3 != 3 {
		t.Fatalf("expected build 3 with httpcache enabled to fetch v3 (total hits=3), got %d", h3)
	}
	if html3 := testkit.ReadPublicFile(t, pub3, "index.html"); !strings.Contains(html3, "Issue snapshot v3") {
		t.Fatalf("build 3 with httpcache enabled served stale issue instead of v3")
	}

	// Build 4: 403 rate limit fails non-fatally (full consent facade, zero cards) and does not poison cache
	setResp(http.StatusForbidden, "", nil)
	pub4 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	dom4 := testkit.ParseHTML(testkit.ReadPublicFile(t, pub4, "index.html"))
	iss4Facade := testkit.MustFindOne(t, dom4, testkit.Query{HasAttrs: []string{"data-consent-facade"}}, "403 full facade")
	if iss4Facade.HasAttr("data-issues-live-facade") || len(dom4.FindAll(testkit.Query{Class: "codehosting-issue-card"})) != 0 {
		t.Fatal("403 rate limit build should fall back to full consent facade with zero issue cards")
	}

	// Build 5: recovery to v4 immediately renders v4 with same cacheDir
	setResp(http.StatusOK, `"iss-v4"`, makeIssue(4, "Issue snapshot v4"))
	pub5 := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
	if html5 := testkit.ReadPublicFile(t, pub5, "index.html"); !strings.Contains(html5, "Issue snapshot v4") {
		t.Fatalf("build 5 did not recover from prior 403 with Issue snapshot v4")
	}
}
