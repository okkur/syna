package fragments

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func startMockJSONRouter(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func badgeTexts(node *testkit.HTMLNode) []string {
	var out []string
	for _, b := range node.FindAll(testkit.Query{Tag: "span", Class: "repository-language"}) {
		out = append(out, strings.TrimSpace(b.Text()))
	}
	return out
}

func TestRepositoriesFragmentBackendsFilteringAndSorting(t *testing.T) {
	t.Parallel()

	httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

	// GitHub mock server supporting both /users/ and /orgs/ paths plus /languages endpoints
	ghBody, _ := json.Marshal([]map[string]any{
		{
			"name":             "syna-core",
			"full_name":        "okkur/syna-core",
			"fork":             false,
			"archived":         false,
			"html_url":         "https://example.test/okkur/syna-core",
			"stargazers_count": 42,
			"updated_at":       "2026-01-15T12:00:00Z",
			"language":         "Go",
			"description":      "Primary non-fork repo",
		},
		{
			"name":             "alpha-archived",
			"full_name":        "okkur/alpha-archived",
			"fork":             false,
			"archived":         true,
			"html_url":         "https://example.test/okkur/alpha-archived",
			"stargazers_count": 99,
			"updated_at":       "2026-03-01T12:00:00Z",
			"language":         "CSS",
			"description":      "Archived repo",
		},
		{
			"name":             "forked-repo",
			"full_name":        "okkur/forked-repo",
			"fork":             true,
			"archived":         false,
			"html_url":         "https://example.test/okkur/forked-repo",
			"stargazers_count": 100,
			"updated_at":       "2026-02-01T12:00:00Z",
			"language":         "JS",
			"description":      "Forked repo",
		},
	})
	ghBase := startMockJSONRouter(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/okkur/syna-core/languages":
			_, _ = w.Write([]byte(`{"Go":50000,"CSS":20000,"HTML":15000,"JavaScript":8000,"Shell":500}`))
		case "/repos/okkur/alpha-archived/languages":
			_, _ = w.Write([]byte(`{"CSS":30000}`))
		case "/repos/okkur/forked-repo/languages":
			_, _ = w.Write([]byte(`{"JS":40000}`))
		default:
			_, _ = w.Write(ghBody)
		}
	})

	// GitLab mock server (subgroups encoded as %2F)
	glBody, _ := json.Marshal([]map[string]any{
		{
			"name":                "gl-app",
			"path_with_namespace": "acme/team/gl-app",
			"description":         "GitLab project",
			"web_url":             "https://gl.example.test/acme/team/gl-app",
			"star_count":          17,
			"last_activity_at":    "2026-04-10T09:00:00Z",
			"forked_from_project": nil,
			"archived":            false,
		},
		{
			"name":                "gl-fork",
			"path_with_namespace": "acme/team/gl-fork",
			"description":         "GitLab fork",
			"web_url":             "https://gl.example.test/acme/team/gl-fork",
			"star_count":          80,
			"last_activity_at":    "2026-05-01T09:00:00Z",
			"forked_from_project": map[string]any{"id": 123},
			"archived":            false,
		},
	})
	glBase := startMockJSONRouter(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.EscapedPath() == "/projects/acme%2Fteam%2Fgl-app/languages" {
			_, _ = w.Write([]byte(`{"Python":61.2,"Go":25.5,"HTML":10.1,"Shell":3.2}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/languages") {
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_, _ = w.Write(glBody)
	})

	// Forgejo / Gitea / Codeberg mock server
	fjBody, _ := json.Marshal([]map[string]any{
		{
			"name":        "fj-tool",
			"full_name":   "forge/fj-tool",
			"description": "Forgejo utility",
			"html_url":    "https://fj.example.test/forge/fj-tool",
			"stars_count": 23,
			"updated_at":  "2026-06-20T14:00:00Z",
			"language":    "Rust",
			"fork":        false,
			"archived":    false,
		},
	})
	fjBase := startMockJSONRouter(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/repos/forge/fj-tool/languages" {
			_, _ = w.Write([]byte(`{"Rust":90000,"Makefile":0,"CSS":5000}`))
			return
		}
		_, _ = w.Write(fjBody)
	})

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 10\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = false\n+++\n",
			ghBase,
		),
		"content/doc/repos_all.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 20\norg = \"okkur\"\napi_url = %q\ndisplay_forks = true\ndisplay_archived = true\nsort = \"name\"\ncount = 10\n+++\n",
			ghBase,
		),
		"content/doc/repos_updated.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 30\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = true\ndisplay_archived = true\nsort = \"updated\"\ncount = 2\n+++\n",
			ghBase,
		),
		"content/doc/repos_allow.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 40\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = true\nallowlist = [\"okkur/forked-repo\"]\n+++\n",
			ghBase,
		),
		"content/doc/repos_gl.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 50\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\norg = \"acme/team\"\n+++\n",
			glBase,
		),
		"content/doc/repos_fj.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 60\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nuser = \"forge\"\nicon = \"fas fa-code\"\n+++\n",
			fjBase,
		),
		"content/doc/repos_cb.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 70\nbackend = \"codeberg\"\napi_url = %q\norg = \"forge\"\n+++\n",
			fjBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg))

	html := testkit.ReadPublicFile(t, pub, "doc/index.html")
	testkit.AssertBalancedHTML(t, html, "doc/index.html")
	dom := testkit.ParseHTML(html)

	// Default filters exclude both forks and archived repos
	reposSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos"}, "#repos")
	cards := reposSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(cards) != 1 {
		t.Fatalf("expected 1 repository card, got %d", len(cards))
	}
	card := cards[0]
	titleEl := testkit.MustFindOne(t, card, testkit.Query{Tag: "h2", Class: "card-title"}, "card title")
	if strings.TrimSpace(titleEl.Text()) != "syna-core" {
		t.Fatal("unexpected card title")
	}
	titleLink := testkit.MustFindOne(t, titleEl, testkit.Query{Tag: "a", Class: "repository-title-link"}, "title link")
	if titleLink.Attr("href") != "https://example.test/okkur/syna-core" || titleLink.Attr("target") != "_blank" ||
		titleLink.Attr("rel") != "noopener noreferrer" || strings.TrimSpace(titleLink.Text()) != "syna-core" {
		t.Fatalf("unexpected title link: %+v text=%q", titleLink.Attrs, titleLink.Text())
	}
	starLink := testkit.MustFindOne(t, card, testkit.Query{Tag: "a", Class: "repository-stars"}, "star link")
	if starLink.Attr("href") != "https://example.test/okkur/syna-core" || starLink.Attr("target") != "_blank" ||
		starLink.Attr("rel") != "noopener noreferrer" || starLink.Attr("title") != "syna-core" ||
		!strings.Contains(starLink.Text(), "42") || !strings.Contains(starLink.Text(), "Stars") {
		t.Fatalf("unexpected star link: %+v", starLink.Attrs)
	}
	if icon := testkit.MustFindOne(t, starLink, testkit.Query{Tag: "i"}, "icon"); icon.Attr("aria-hidden") != "true" || !strings.Contains(icon.Attr("class"), "fa-github") {
		t.Fatalf("unexpected GitHub icon: %+v", icon.Attrs)
	}
	heading := testkit.MustFindOne(t, card, testkit.Query{Tag: "div", Class: "repository-heading"}, "repository heading")
	langsWrap := testkit.MustFindOne(t, heading, testkit.Query{Tag: "div", Class: "repository-languages"}, "languages container")
	langBadges := langsWrap.FindAll(testkit.Query{Tag: "span", Class: "repository-language"})
	if got := badgeTexts(langsWrap); !slices.Equal(got, []string{"Go", "CSS", "HTML"}) {
		t.Fatalf("expected top 3 language badges [Go CSS HTML], got %v", got)
	}
	for _, b := range langBadges {
		if !strings.Contains(b.Attr("class"), "badge") || !strings.Contains(b.Attr("class"), "badge-primary") {
			t.Fatalf("expected badge badge-primary classes on language badge, got %q", b.Attr("class"))
		}
	}
	updatedEl := testkit.MustFindOne(t, card, testkit.Query{Tag: "div", Class: "repository-updated"}, "updated metadata")
	if !strings.Contains(updatedEl.Text(), "Last updated on: 2026-01-15") || strings.Contains(updatedEl.Text(), "Go") {
		t.Fatalf("unexpected updated metadata text: %q", updatedEl.Text())
	}
	if strings.TrimSpace(testkit.MustFindOne(t, card, testkit.Query{Tag: "p", Class: "card-text"}, "card text").Text()) != "Primary non-fork repo" {
		t.Fatal("unexpected card description")
	}

	// sort="name" is ascending: alpha-archived, forked-repo, syna-core
	allSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_all"}, "#repos_all")
	allCards := allSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(allCards) != 3 ||
		!strings.Contains(allCards[0].Text(), "alpha-archived") ||
		!strings.Contains(allCards[1].Text(), "forked-repo") ||
		!strings.Contains(allCards[2].Text(), "syna-core") {
		t.Fatalf("expected ascending name sort [alpha-archived, forked-repo, syna-core], got %d cards", len(allCards))
	}

	// sort="updated" desc: alpha-archived (2026-03-01), forked-repo (2026-02-01)
	updSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_updated"}, "#repos_updated")
	updCards := updSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(updCards) != 2 ||
		!strings.Contains(updCards[0].Text(), "alpha-archived") ||
		!strings.Contains(updCards[1].Text(), "forked-repo") {
		t.Fatalf("expected updated desc sort [alpha-archived, forked-repo], got %d cards", len(updCards))
	}

	// allowlist matches full_name
	allowSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_allow"}, "#repos_allow")
	allowCards := allowSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(allowCards) != 1 || !strings.Contains(allowCards[0].Text(), "forked-repo") {
		t.Fatalf("expected allowlist full_name match for forked-repo, got %d cards", len(allowCards))
	}

	// GitLab normalizes star_count, web_url, last_activity_at, forked_from_project and fetches top 3 /languages
	glSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_gl"}, "#repos_gl")
	glCards := glSec.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(glCards) != 1 || !strings.Contains(glCards[0].Text(), "gl-app") || !strings.Contains(glCards[0].Text(), "17 Stars") ||
		!strings.Contains(glCards[0].Text(), "2026-04-10") || strings.Contains(glSec.Text(), "gl-fork") {
		t.Fatalf("unexpected GitLab repository card output: %q", glSec.Text())
	}
	if got := badgeTexts(glCards[0]); !slices.Equal(got, []string{"Python", "Go", "HTML"}) {
		t.Fatalf("expected GitLab top 3 language badges [Python Go HTML], got %v", got)
	}
	if icon := testkit.MustFindOne(t, glCards[0], testkit.Query{Tag: "i"}, "gitlab icon"); !strings.Contains(icon.Attr("class"), "fa-gitlab") {
		t.Fatalf("expected fa-gitlab icon, got %+v", icon.Attrs)
	}

	// Forgejo with custom icon override + Codeberg preset (skips zero-byte language entries)
	fjSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_fj"}, "#repos_fj")
	fjCard := testkit.MustFindOne(t, fjSec, testkit.Query{Tag: "div", Class: "repository"}, "forgejo card")
	if !strings.Contains(fjCard.Text(), "fj-tool") || !strings.Contains(fjCard.Text(), "23 Stars") || !strings.Contains(fjCard.Text(), "Rust") {
		t.Fatalf("unexpected Forgejo card output: %q", fjCard.Text())
	}
	if got := badgeTexts(fjCard); !slices.Equal(got, []string{"Rust", "CSS"}) {
		t.Fatalf("expected Forgejo language badges [Rust CSS] (zero-byte Makefile skipped), got %v", got)
	}
	if icon := testkit.MustFindOne(t, fjCard, testkit.Query{Tag: "i"}, "custom icon"); !strings.Contains(icon.Attr("class"), "fa-code") {
		t.Fatalf("expected custom fa-code icon override, got %+v", icon.Attrs)
	}
	cbSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "repos_cb"}, "#repos_cb")
	cbCard := testkit.MustFindOne(t, cbSec, testkit.Query{Tag: "div", Class: "repository"}, "codeberg card")
	if icon := testkit.MustFindOne(t, cbCard, testkit.Query{Tag: "i"}, "codeberg icon"); !strings.Contains(icon.Attr("class"), "fa-git-alt") {
		t.Fatalf("expected fa-git-alt default icon for codeberg, got %+v", icon.Attrs)
	}

	// Custom Site.Params.date_format
	pubFmt := testkit.BuildSite(t, map[string]string{
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 30\nuser = \"okkur\"\napi_url = %q\ndisplay_forks = false\n+++\n",
			ghBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg+"\n[params]\n  date_format = \"02.01.2006\"\n"))
	fmtHTML := testkit.ReadPublicFile(t, pubFmt, "doc/index.html")
	if !strings.Contains(fmtHTML, "Last updated on: 15.01.2026") {
		t.Fatal("expected custom Site.Params.date_format to format repositories date as 15.01.2026")
	}

	// Edge cases: post-slice /languages fetching, tie-breaking, empty {}, HTTP 403 fallback,
	// list languages dedupe+cap fallback, invalid updated_at omitted, non-http URL fallback
	var mu sync.Mutex
	var requestedPaths []string
	edgeBody, _ := json.Marshal([]map[string]any{
		{
			"name":             "edge-repo",
			"full_name":        "okkur/edge-repo",
			"fork":             false,
			"archived":         false,
			"html_url":         "javascript:alert(1)",
			"stargazers_count": 50,
			"updated_at":       "not-a-timestamp",
			"languages":        []string{"Go", "CSS", "Go", "HTML", "Rust", ""},
			"description":      "Fallback dedupe + cap repo",
		},
		{
			"name":             "tie-repo",
			"full_name":        "okkur/tie-repo",
			"fork":             false,
			"archived":         false,
			"html_url":         "https://example.test/okkur/tie-repo",
			"stargazers_count": 40,
			"updated_at":       "2026-01-02T00:00:00Z",
			"description":      "Tie breaking repo",
		},
		{
			"name":             "empty-lang-repo",
			"full_name":        "okkur/empty-lang-repo",
			"fork":             false,
			"archived":         false,
			"html_url":         "https://example.test/okkur/empty-lang-repo",
			"stargazers_count": 30,
			"updated_at":       "2026-01-02T00:00:00Z",
			"description":      "Empty languages repo",
		},
		{
			"name":             "ratelimit-repo",
			"full_name":        "okkur/ratelimit-repo",
			"fork":             false,
			"archived":         false,
			"html_url":         "https://example.test/okkur/ratelimit-repo",
			"stargazers_count": 20,
			"updated_at":       "2026-01-02T00:00:00Z",
			"language":         "Go",
			"description":      "Rate-limited languages repo",
		},
		{
			"name":             "sliced-out-repo",
			"full_name":        "okkur/sliced-out-repo",
			"fork":             false,
			"archived":         false,
			"html_url":         "https://example.test/okkur/sliced-out-repo",
			"stargazers_count": 5,
			"updated_at":       "2026-01-02T00:00:00Z",
			"description":      "Should not trigger /languages request",
		},
		{
			"name":             "filtered-fork-repo",
			"full_name":        "okkur/filtered-fork-repo",
			"fork":             true,
			"archived":         false,
			"html_url":         "https://example.test/okkur/filtered-fork-repo",
			"stargazers_count": 999,
			"updated_at":       "2026-01-02T00:00:00Z",
			"description":      "Should not trigger /languages request",
		},
	})
	edgeBase := startMockJSONRouter(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requestedPaths = append(requestedPaths, r.URL.Path)
		mu.Unlock()
		switch r.URL.Path {
		case "/repos/okkur/edge-repo/languages":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`[]`))
		case "/repos/okkur/tie-repo/languages":
			_, _ = w.Write([]byte(`{"Shell":500,"CSS":500,"HTML":500,"Go":1000}`))
		case "/repos/okkur/empty-lang-repo/languages":
			_, _ = w.Write([]byte(`{}`))
		case "/repos/okkur/ratelimit-repo/languages":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"rate limit exceeded"}`))
		default:
			_, _ = w.Write(edgeBody)
		}
	})
	pubEdge := testkit.BuildSite(t, map[string]string{
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/repos_edge.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 10\nuser = \"okkur\"\nbase_url = \"https://forge.example.test\"\napi_url = %q\ncount = 4\n+++\n",
			edgeBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg))
	edgeHTML := testkit.ReadPublicFile(t, pubEdge, "doc/index.html")
	testkit.AssertBalancedHTML(t, edgeHTML, "doc/index.html")
	edgeDOM := testkit.ParseHTML(edgeHTML)
	edgeCards := edgeDOM.FindAll(testkit.Query{Tag: "div", Class: "repository"})
	if len(edgeCards) != 4 {
		t.Fatalf("expected 4 edge cards, got %d", len(edgeCards))
	}

	// Card 0: edge-repo (404 non-map /languages -> deduped & capped list languages, invalid updated_at omitted, non-http URL fallback)
	if got := badgeTexts(edgeCards[0]); !slices.Equal(got, []string{"Go", "CSS", "HTML"}) {
		t.Fatalf("edge-repo expected fallback deduped top-3 [Go CSS HTML], got %v", got)
	}
	for _, b := range edgeCards[0].FindAll(testkit.Query{Tag: "span", Class: "repository-language"}) {
		if !strings.Contains(b.Attr("class"), "badge-primary") {
			t.Fatalf("expected badge-primary class, got %q", b.Attr("class"))
		}
	}
	if upd := edgeCards[0].FindAll(testkit.Query{Tag: "div", Class: "repository-updated"}); len(upd) != 0 {
		t.Fatalf("expected invalid updated_at to omit .repository-updated, got %d", len(upd))
	}
	edgeTitleLink := testkit.MustFindOne(t, edgeCards[0], testkit.Query{Tag: "a", Class: "repository-title-link"}, "edge title link")
	edgeStarLink := testkit.MustFindOne(t, edgeCards[0], testkit.Query{Tag: "a", Class: "repository-stars"}, "edge star link")
	if edgeTitleLink.Attr("href") != "https://forge.example.test" || edgeStarLink.Attr("href") != "https://forge.example.test" {
		t.Fatalf("expected non-http URL fallback to https://forge.example.test, got title=%q star=%q", edgeTitleLink.Attr("href"), edgeStarLink.Attr("href"))
	}

	// Card 1: tie-repo (deterministic alphabetical tie-breaking after descending score)
	if got := badgeTexts(edgeCards[1]); !slices.Equal(got, []string{"Go", "CSS", "HTML"}) {
		t.Fatalf("tie-repo expected deterministic tie-break [Go CSS HTML], got %v", got)
	}

	// Card 2: empty-lang-repo ({} with no primary language omits .repository-languages)
	if langs := edgeCards[2].FindAll(testkit.Query{Tag: "div", Class: "repository-languages"}); len(langs) != 0 {
		t.Fatalf("empty-lang-repo expected 0 .repository-languages, got %d", len(langs))
	}

	// Card 3: ratelimit-repo (HTTP 403 falls back cleanly to primary language "Go")
	if got := badgeTexts(edgeCards[3]); !slices.Equal(got, []string{"Go"}) {
		t.Fatalf("ratelimit-repo expected 403 fallback [Go], got %v", got)
	}

	// Verify filtered-out and sliced-out repos never triggered /languages HTTP requests
	mu.Lock()
	defer mu.Unlock()
	for _, p := range requestedPaths {
		if strings.Contains(p, "sliced-out-repo") || strings.Contains(p, "filtered-fork-repo") {
			t.Fatalf("expected filtered/sliced-out repo not to trigger /languages fetch, got request %q (all: %v)", p, requestedPaths)
		}
	}

	// Validation errors: missing user/org, unsupported backend, forgejo missing url
	for name, fm := range map[string]struct {
		content string
		want    string
	}{
		"missing_target":      {"fragment = \"repositories\"\nweight = 10\n", "requires 'user' or 'org'"},
		"unsupported_backend": {"fragment = \"repositories\"\nweight = 10\nbackend = \"svn\"\nuser = \"okkur\"\n", "unsupported backend"},
		"forgejo_missing_url": {"fragment = \"repositories\"\nweight = 10\nbackend = \"forgejo\"\nuser = \"okkur\"\n", "requires 'base_url'"},
		"gitea_missing_url":   {"fragment = \"repositories\"\nweight = 10\nbackend = \"gitea\"\nuser = \"okkur\"\n", "requires 'base_url'"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			out := testkit.BuildSiteExpectError(t, map[string]string{
				"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md": "+++\nheadless = true\n+++\n",
				"content/_index/repos.md": "+++\n" + fm.content + "+++\n",
			})
			if !strings.Contains(out, fm.want) {
				t.Fatalf("%s: expected error containing %q, got:\n%s", name, fm.want, out)
			}
		})
	}

	// Error path: HTTP 404 fails build cleanly with backend label
	errBase := testkit.StartMockHTTPServer(t, http.StatusNotFound, "text/plain", []byte("not found"))
	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/repos.md": fmt.Sprintf(
			"+++\nfragment = \"repositories\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\norg = \"acme\"\n+++\n",
			errBase,
		),
	}, testkit.WithExtraConfig(httpAllowCfg))
	if !strings.Contains(errOut, "Unable to load GitLab repositories") {
		t.Fatalf("expected GitLab error message, got:\n%s", errOut)
	}
}
