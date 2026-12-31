package fragments

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

const mockGitHubHTTPAllowCfg = "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"

func allFragmentNames(t *testing.T) []string {
	t.Helper()
	return testkit.DiscoverFragments(t)
}

func assertNoBadArtifacts(t *testing.T, html, label string) {
	t.Helper()
	testkit.AssertNoBadArtifacts(t, html, label)
}

// withMockCodehosting patches layouts/partials/helpers/codehosting/backend.html inside the
// synthetic site to talk to a local offline mock server instead of live codehosting APIs.
func withMockCodehosting(t *testing.T, files map[string]string) string {
	t.Helper()
	origBytes, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "helpers", "codehosting", "backend.html"))
	if err != nil {
		t.Fatalf("read codehosting/backend.html: %v", err)
	}
	origTpl := string(origBytes)
	mockBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", testkit.DefaultMockGitHubReposJSON())
	patched := strings.ReplaceAll(origTpl, "https://api.github.com", mockBase)
	patched = strings.ReplaceAll(patched, "https://gitlab.com/api/v4", mockBase)
	patched = strings.ReplaceAll(patched, "https://codeberg.org/api/v1", mockBase)
	if patched == origTpl {
		t.Fatal("failed to patch codehosting API URLs in helpers/codehosting/backend.html")
	}
	files["layouts/partials/helpers/codehosting/backend.html"] = patched
	return mockGitHubHTTPAllowCfg
}

// splitExtraFM separates top-level TOML key/value lines from [table]/[[array]] sections so
// top-level keys in extraFM are never accidentally placed underneath a fragment's [table] header.
func splitExtraFM(extraFM string) (topLevel, tables string) {
	lines := strings.Split(extraFM, "\n")
	var top, tbl []string
	inTable := false
	for _, l := range lines {
		trim := strings.TrimSpace(l)
		if strings.HasPrefix(trim, "[") {
			inTable = true
		}
		if inTable {
			tbl = append(tbl, l)
		} else if l != "" {
			top = append(top, l)
		}
	}
	if len(top) > 0 {
		topLevel = strings.Join(top, "\n") + "\n"
	}
	if len(tbl) > 0 {
		tables = strings.Join(tbl, "\n") + "\n"
	}
	return topLevel, tables
}

// fragmentFixtureAt writes a minimal valid fragment file (plus any required subitems/assets)
// into files/binFiles under dirPrefix (e.g. "content/posts/mid" or "content/_global").
func fragmentFixtureAt(files map[string]string, binFiles map[string][]byte, dirPrefix, frag, fileBase string, weight int, extraFM string) {
	dir := strings.TrimSuffix(dirPrefix, "/") + "/" + fileBase
	topExtra, tblExtra := splitExtraFM(extraFM)
	switch frag {
	case "config":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\n%s%s+++\n", frag, weight, topExtra, tblExtra)
	case "404":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Not Found %s\"\n%s[asset]\n  image = \"logo.svg\"\n  text = \"Logo\"\n%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "nav":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Nav %s\"\nsearch = true\n%s[asset]\n  text = \"Brand\"\n%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "navigation", "section_nav":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"SecNav %s\"\nsection = \"posts\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "carousel", "faq", "items", "member", "portfolio", "pricing", "stats":
		files[dir+"/index.md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Title %s\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
		subExtra := ""
		switch frag {
		case "portfolio":
			subExtra = "modal = true\n[asset]\n  image = \"sample.png\"\n  text = \"Sample\"\n"
			binFiles[dir+"/sample.png"] = testkit.PNG1x1
		case "stats":
			subExtra = "value = \"42\"\nlabel = \"Metric\"\n"
		case "pricing":
			subExtra = "price = \"$10\"\nbutton_text = \"Buy\"\n"
		case "member":
			subExtra = "position = \"Role\"\n"
		}
		files[dir+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = \"Sub One %s\"\n%s+++\nSub body one with **bold**.\n", fileBase, subExtra)
		files[dir+"/item2.md"] = fmt.Sprintf("+++\nweight = 20\ntitle = \"Sub Two %s\"\n%s+++\nSub body two.\n", fileBase, subExtra)
	case "embed":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Embed %s\"\nmedia_source = \"embeds/test.html\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "events":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Events %s\"\nrepo = \"okkur/syna\"\nprepopulate = false\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "repositories":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Repos %s\"\nuser = \"okkur\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "bitcoin-lightning":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"LN %s\"\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "stripe":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Stripe %s\"\nbuy_button_id = \"buy_btn_test\"\npublishable_key = \"pk_test_123\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "contact":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Contact %s\"\npost_url = \"https://example.test/submit\"\n%s[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Message\"\n%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "buttons":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Buttons %s\"\n%s[[buttons]]\n  text = \"Go\"\n  url = \"#top\"\n%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "table":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Table %s\"\n%s[header]\n  [[header.values]]\n    text = \"Col\"\n[[rows]]\n  [[rows.values]]\n    text = \"Val\"\n%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "cookie":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Cookie %s\"\nposition = \"static\"\n%s%s+++\nCookie notice.\n", frag, weight, fileBase, topExtra, tblExtra)
	case "list":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"List %s\"\nsection = \"articles\"\ncollapsible = true\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "editor":
		files[dir+"/index.md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Editor %s\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
		files[dir+"/schema.json"] = `{"type":"object","properties":{"name":{"type":"string"}}}`
		files[dir+"/ui.json"] = `{}`
	case "graph":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Graph %s\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "toc":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"TOC %s\"\ncontent = \"toc_target.md\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	case "author":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\nname = \"Author %s\"\n%s%s+++\nBio text.\n", frag, weight, fileBase, topExtra, tblExtra)
	case "hero":
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Hero %s\"\n%s%s+++\n", frag, weight, fileBase, topExtra, tblExtra)
	default:
		files[dir+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\ntitle = \"Title %s\"\n%s%s+++\nBody %s.\n", frag, weight, fileBase, topExtra, tblExtra, fileBase)
	}
}

func basePostsForMatrix(files map[string]string) {
	files["content/_index.md"] = "+++\ntitle = \"Matrix Home\"\n+++\n"
	files["content/_index/index.md"] = "+++\nheadless = true\n+++\n"
	files["content/_index/toc_target.md"] = "+++\nfragment = \"content\"\nweight = 2\ntitle = \"TOC Target\"\n+++\n## Alpha Section\n\nText.\n\n### Beta Sub\n\nMore.\n"
	// Separate articles section so list fragments do not self-list /posts/mid/
	files["content/articles/_index.md"] = "+++\ntitle = \"Articles\"\n+++\n"
	files["content/articles/a1.md"] = "+++\nfragment = \"content\"\ntitle = \"Article One\"\nweight = 10\ndate = \"2025-01-01\"\n+++\nArticle body one.\n"
	files["content/articles/a2.md"] = "+++\nfragment = \"content\"\ntitle = \"Article Two\"\nweight = 20\ndate = \"2025-01-02\"\n+++\nArticle body two.\n"
	// Posts section provides prev/next siblings for section_nav & navigation on /posts/mid/
	files["content/posts/_index.md"] = "+++\ntitle = \"Posts\"\n+++\n"
	files["content/posts/p1.md"] = "+++\nfragment = \"content\"\ntitle = \"Post One\"\nweight = 10\ndate = \"2025-01-01\"\n+++\nBody one.\n"
	files["content/posts/mid/index.md"] = "+++\ntitle = \"Matrix Mid\"\nweight = 20\ndate = \"2025-01-02\"\n+++\n"
	files["content/posts/mid/toc_target.md"] = "+++\nfragment = \"content\"\nweight = 2\ntitle = \"Mid TOC Target\"\n+++\n## Mid Alpha\n\nText.\n\n### Mid Beta\n\nMore.\n"
	files["content/posts/p2.md"] = "+++\nfragment = \"content\"\ntitle = \"Post Two\"\nweight = 30\ndate = \"2025-01-03\"\n+++\nBody two.\n"
	files["static/embeds/test.html"] = "<!doctype html><html><title>Embed</title><body>ok</body></html>"
	files["static/images/logo.svg"] = `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16"></svg>`
}

func sanitizeExpectedID(name string) string {
	re := regexp.MustCompile(`[^a-zA-Z0-9_-]+`)
	out := strings.Trim(re.ReplaceAllString(name, "-"), "-")
	if out == "" {
		return "fragment"
	}
	return out
}

func assertHeadingOutline(t *testing.T, dom *testkit.HTMLNode, label string, wantH1 int) {
	t.Helper()
	h1s := 0
	prev := 0
	var walk func(*testkit.HTMLNode, bool)
	walk = func(n *testkit.HTMLNode, inBody bool) {
		if n == nil || n.IsText {
			return
		}
		nb := inBody || n.Tag == "body"
		if nb && len(n.Tag) == 2 && n.Tag[0] == 'h' && n.Tag[1] >= '1' && n.Tag[1] <= '6' {
			lvl := int(n.Tag[1] - '0')
			if lvl == 1 {
				h1s++
			}
			if prev > 0 && lvl > prev+1 {
				t.Errorf("%s: heading skip h%d -> h%d (%q)", label, prev, lvl, strings.TrimSpace(n.Text()))
			}
			prev = lvl
		}
		for _, ch := range n.Children {
			walk(ch, nb)
		}
	}
	walk(dom, false)
	if h1s != wantH1 {
		t.Errorf("%s: expected %d <h1>, got %d", label, wantH1, h1s)
	}
}

func assertNoNonLDJSONScripts(t *testing.T, dom *testkit.HTMLNode, label string) {
	t.Helper()
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.EqualFold(strings.TrimSpace(s.Attr("type")), "application/ld+json") {
			continue
		}
		t.Errorf("%s: disable_js emitted non-JSON-LD <script type=%q src=%q>", label, s.Attr("type"), s.Attr("src"))
	}
}

func TestAllFragmentsMatrix(t *testing.T) {
	t.Parallel()
	frags := allFragmentNames(t)

	t.Run("HeadingsAndTitlePage", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)
		// 404 fragments render only on 404.html (fragments.html:255), so also test 404 after hero on 404.html via _global
		files["content/_global/index.md"] = "+++\nheadless = true\n+++\n"
		fragmentFixtureAt(files, binFiles, "content/_global", "hero", "g-hero", 1, "")
		fragmentFixtureAt(files, binFiles, "content/_global", "404", "g-404", 20, "")

		for i, f := range frags {
			if f == "404" {
				continue
			}
			extra := ""
			w := (i + 1) * 10
			if f == "hero" {
				extra = "title_page = true\n"
				w = 1
			}
			fragmentFixtureAt(files, binFiles, "content/posts/mid", f, "h-"+f, w, extra)
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(httpCfg+"\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

		html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
		testkit.AssertBalancedHTML(t, html, "headings matrix")
		assertNoBadArtifacts(t, html, "headings matrix")
		dom := testkit.ParseHTML(html)
		assertHeadingOutline(t, dom, "headings matrix", 1)
		seen := testkit.AssertUniqueIDs(t, dom, "headings matrix")
		testkit.AssertNoNestedRow(t, dom, "headings matrix")
		testkit.AssertNoBodyNoscriptStyle(t, dom, "headings matrix")
		for _, f := range frags {
			if f == "config" || f == "404" {
				continue
			}
			wantID := sanitizeExpectedID("h-" + f)
			if _, ok := seen[wantID]; !ok {
				t.Errorf("headings matrix: fragment %q failed to render element with id=%q", f, wantID)
			}
		}

		// Verify 404.html with hero + 404 keeps single <h1> and valid outline, and #g-404 actually rendered
		errHTML := testkit.ReadPublicFile(t, pub, "404.html")
		testkit.AssertBalancedHTML(t, errHTML, "404.html")
		assertNoBadArtifacts(t, errHTML, "404.html")
		errDOM := testkit.ParseHTML(errHTML)
		assertHeadingOutline(t, errDOM, "404.html", 1)
		errSeen := testkit.AssertUniqueIDs(t, errDOM, "404.html")
		if _, ok := errSeen["g-404"]; !ok {
			t.Error("404.html: expected #g-404 to render after #g-hero")
		}
	})

	t.Run("AllFragmentsTitlePageAndStandaloneOutline", func(t *testing.T) {
		t.Parallel()
		headerFrags := testkit.DiscoverFragmentsMatchingRegex(t, regexp.MustCompile(`helpers/section-(?:header|heading-level)\.html`))
		if len(headerFrags) < 25 {
			t.Fatalf("expected >= 25 section-header/heading-level fragments, got %d: %v", len(headerFrags), headerFrags)
		}
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)
		for _, f := range headerFrags {
			if f == "404" {
				continue // tested on 404.html below
			}
			pageDir := "content/posts/tp-" + f
			files[pageDir+"/index.md"] = fmt.Sprintf("+++\ntitle = \"Page Title %s\"\nweight = 25\n+++\n", f)
			if f == "toc" {
				files[pageDir+"/toc_target.md"] = "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Target\"\n+++\n## A\n\n### B\n"
			}
			extra := "title_page = true\n"
			fragmentFixtureAt(files, binFiles, pageDir, f, "solo", 10, extra)
			// Strip explicit title for fragments supporting title_page fallback (all section-header callers + hero + item);
			// cookie/footer/author require an explicit title/name to render a heading.
			if f != "author" && f != "cookie" && f != "footer" {
				for k, v := range files {
					if strings.HasPrefix(k, pageDir+"/solo") && strings.HasSuffix(k, ".md") && !strings.Contains(k, "/item") {
						reTitle := regexp.MustCompile(`(?m)^title\s*=\s*"[^"]*"\n`)
						files[k] = reTitle.ReplaceAllString(v, "")
					}
				}
			}
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(httpCfg))
		for _, f := range headerFrags {
			if f == "404" {
				continue
			}
			rel := "posts/tp-" + f + "/index.html"
			html := testkit.ReadPublicFile(t, pub, rel)
			testkit.AssertBalancedHTML(t, html, rel)
			assertNoBadArtifacts(t, html, rel)
			dom := testkit.ParseHTML(html)
			if f == "footer" {
				// footer intentionally does not accept title_page (never steals page H1 unless explicit heading="h1")
				assertHeadingOutline(t, dom, rel, 0)
				if dom.FindOne(testkit.Query{Tag: "h2"}) == nil {
					t.Errorf("%s: footer expected <h2> heading", rel)
				}
				continue
			}
			assertHeadingOutline(t, dom, rel, 1)
			h1 := dom.FindOne(testkit.Query{Tag: "h1"})
			if h1 == nil {
				t.Errorf("%s: missing <h1>", rel)
				continue
			}
			wantTitle := "Page Title " + f
			if f != "author" && f != "cookie" && strings.TrimSpace(h1.Text()) != wantTitle {
				t.Errorf("%s: title_page=true <h1> = %q, want %q", rel, strings.TrimSpace(h1.Text()), wantTitle)
			}
		}
		// Standalone 404.html outline check
		errHTML := testkit.ReadPublicFile(t, pub, "404.html")
		testkit.AssertBalancedHTML(t, errHTML, "404.html standalone")
		assertHeadingOutline(t, testkit.ParseHTML(errHTML), "404.html standalone", 1)
	})

	t.Run("DisableJS", func(t *testing.T) {
		t.Parallel()
		for _, scope := range []string{"site", "page"} {
			scope := scope
			t.Run(scope, func(t *testing.T) {
				t.Parallel()
				files := map[string]string{}
				binFiles := map[string][]byte{}
				basePostsForMatrix(files)
				httpCfg := withMockCodehosting(t, files)
				if scope == "page" {
					files["content/posts/mid/index.md"] = "+++\ntitle = \"Matrix Mid\"\nweight = 20\ndate = \"2025-01-02\"\ndisable_js = true\n+++\n"
				}
				for i, f := range frags {
					if f == "404" {
						continue
					}
					fragmentFixtureAt(files, binFiles, "content/posts/mid", f, "nojs-"+f, (i+1)*10, "")
				}
				cfg := httpCfg + "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"
				if scope == "site" {
					cfg += "[params]\n  disable_js = true\n"
				}
				pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(cfg))
				html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
				testkit.AssertBalancedHTML(t, html, "disable_js/"+scope)
				assertNoBadArtifacts(t, html, "disable_js/"+scope)
				dom := testkit.ParseHTML(html)
				assertNoNonLDJSONScripts(t, dom, "disable_js/"+scope)
				if dom.FindOne(testkit.Query{ID: "syna-react-root"}) != nil {
					t.Errorf("disable_js/%s emitted #syna-react-root", scope)
				}
				for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"data-toggle"}}) {
					t.Errorf("disable_js/%s left data-toggle=%q on <%s id=%q>", scope, el.Attr("data-toggle"), el.Tag, el.ID())
				}
				seen := testkit.AssertUniqueIDs(t, dom, "disable_js/"+scope)
				for _, f := range frags {
					if f == "config" || f == "404" {
						continue
					}
					wantID := sanitizeExpectedID("nojs-" + f)
					if _, ok := seen[wantID]; !ok {
						t.Errorf("disable_js/%s: fragment %q failed to render id=%q", scope, f, wantID)
					}
				}
				if scope == "site" {
					errHTML := testkit.ReadPublicFile(t, pub, "404.html")
					assertNoNonLDJSONScripts(t, testkit.ParseHTML(errHTML), "disable_js/site/404.html")
				}
			})
		}
	})

	t.Run("SubpathAndRelativeURLs", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)
		for i, f := range frags {
			if f == "404" {
				continue
			}
			fragmentFixtureAt(files, binFiles, "content/posts/mid", f, "rel-"+f, (i+1)*10, "")
		}
		cfg := httpCfg + "\nrelativeURLs = true\ncanonifyURLs = false\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n" +
			"\n[[menu.main]]\n  name = \"Posts\"\n  url = \"/posts/\"\n  weight = 10\n" +
			"\n[[menu.footer]]\n  name = \"Posts\"\n  url = \"/posts/\"\n  weight = 10\n" +
			"\n[[menu.footer_social]]\n  name = \"Home\"\n  pre = \"fas fa-home\"\n  url = \"/\"\n  weight = 10\n"
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithBaseURL("https://example.test/sub/"), testkit.WithExtraConfig(cfg))
		html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
		testkit.AssertBalancedHTML(t, html, "subpath+relativeURLs matrix")
		assertNoBadArtifacts(t, html, "subpath+relativeURLs matrix")
		dom := testkit.ParseHTML(html)
		hrefs := dom.FindAll(testkit.Query{HasAttrs: []string{"href"}})
		srcs := dom.FindAll(testkit.Query{HasAttrs: []string{"src"}})
		if len(hrefs) < 10 || len(srcs) < 5 {
			t.Fatalf("expected substantial href/src attributes in matrix page, got hrefs=%d srcs=%d", len(hrefs), len(srcs))
		}
		for _, el := range hrefs {
			if u := el.Attr("href"); strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") && !strings.HasPrefix(u, "/sub/") && u != "/sub" {
				t.Errorf("subpath/relativeURLs leaked unprefixed root-relative href=%q on <%s>", u, el.Tag)
			}
		}
		for _, el := range srcs {
			if u := el.Attr("src"); strings.HasPrefix(u, "/") && !strings.HasPrefix(u, "//") && !strings.HasPrefix(u, "/sub/") && u != "/sub" {
				t.Errorf("subpath/relativeURLs leaked unprefixed root-relative src=%q on <%s>", u, el.Tag)
			}
		}
	})

	t.Run("MultiInstanceUniqueIDsIDREFsA11yAndSafeGoldmark", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)
		files["content/_global/index.md"] = "+++\nheadless = true\n+++\n"
		fragmentFixtureAt(files, binFiles, "content/_global", "404", "m1-404", 10, "")
		fragmentFixtureAt(files, binFiles, "content/_global", "404", "m2-404", 20, "")
		for i, f := range frags {
			if f == "404" {
				continue
			}
			fragmentFixtureAt(files, binFiles, "content/posts/mid", f, "m1-"+f, (i+1)*10, "")
			fragmentFixtureAt(files, binFiles, "content/posts/mid", f, "m2-"+f, 1000+(i+1)*10, "")
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(httpCfg+"\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))
		html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
		testkit.AssertBalancedHTML(t, html, "multi-instance matrix")
		assertNoBadArtifacts(t, html, "multi-instance matrix")
		if strings.Contains(html, "raw HTML omitted") {
			t.Error("multi-instance matrix under default safe Goldmark emitted 'raw HTML omitted'")
		}
		dom := testkit.ParseHTML(html)
		seen := testkit.AssertUniqueIDs(t, dom, "multi-instance matrix")
		testkit.AssertNoNestedRow(t, dom, "multi-instance matrix")
		testkit.AssertNoBodyNoscriptStyle(t, dom, "multi-instance matrix")

		for _, f := range frags {
			if f == "config" || f == "404" {
				continue
			}
			for _, pfx := range []string{"m1-", "m2-"} {
				wantID := sanitizeExpectedID(pfx + f)
				if _, ok := seen[wantID]; !ok {
					t.Errorf("multi-instance matrix: missing rendered instance id=%q for fragment %q", wantID, f)
				}
			}
		}
		// Verify both 404 instances on 404.html
		errDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
		errSeen := testkit.AssertUniqueIDs(t, errDOM, "multi-instance 404.html")
		for _, id := range []string{"m1-404", "m2-404"} {
			if _, ok := errSeen[id]; !ok {
				t.Errorf("multi-instance 404.html: missing id=%q", id)
			}
		}

		var refs [][3]string
		var walk func(*testkit.HTMLNode)
		walk = func(n *testkit.HTMLNode) {
			if n == nil || n.IsText {
				return
			}
			for _, a := range []string{"aria-controls", "aria-labelledby", "aria-describedby"} {
				for _, tok := range strings.Fields(n.Attr(a)) {
					refs = append(refs, [3]string{n.Tag, a, tok})
				}
			}
			if n.Tag == "label" && n.Attr("for") != "" {
				refs = append(refs, [3]string{n.Tag, "for", n.Attr("for")})
			}
			for _, a := range []string{"data-target", "data-parent"} {
				if v := strings.TrimSpace(n.Attr(a)); strings.HasPrefix(v, "#") {
					firstTok := strings.Fields(v)[0]
					if targetID := strings.TrimPrefix(firstTok, "#"); targetID != "" && !strings.ContainsAny(targetID, ".>[]:") {
						refs = append(refs, [3]string{n.Tag, a, targetID})
					}
				}
			}
			if n.Tag == "a" && n.Attr("target") == "_blank" {
				relToks := strings.Fields(strings.ToLower(n.Attr("rel")))
				hasNoop, hasNoref := false, false
				for _, tok := range relToks {
					if tok == "noopener" {
						hasNoop = true
					} else if tok == "noreferrer" {
						hasNoref = true
					}
				}
				if !hasNoop || !hasNoref {
					t.Errorf("<a target=\"_blank\" href=%q> missing rel=\"noopener noreferrer\" (rel=%q)", n.Attr("href"), n.Attr("rel"))
				}
			}
			if n.Tag == "i" {
				for _, fa := range []string{"fa", "fas", "far", "fab", "fal", "fad", "fa-solid", "fa-regular", "fa-brands"} {
					if n.HasClass(fa) {
						if n.Attr("aria-hidden") != "true" && !(n.Attr("role") == "img" && strings.TrimSpace(n.Attr("aria-label")) != "") {
							t.Errorf("Font Awesome <i class=%q> missing aria-hidden=\"true\" or role=\"img\" aria-label", n.Attr("class"))
						}
						break
					}
				}
			}
			for _, ch := range n.Children {
				walk(ch)
			}
		}
		walk(dom)
		if len(refs) < 10 {
			t.Fatalf("expected >= 10 IDREF references in multi-instance matrix, got %d", len(refs))
		}
		for _, r := range refs {
			if _, ok := seen[r[2]]; !ok {
				t.Errorf("<%s %s=%q> references missing ID", r[0], r[1], r[2])
			}
		}
	})

	t.Run("SpecialCharDigitLeadingAndNestedBundleIDs", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)
		for i, f := range frags {
			if f == "404" {
				continue
			}
			fragmentFixtureAt(files, binFiles, "content/posts/mid", f, fmt.Sprintf("%d.%s item", i+1, f), (i+1)*10, "")
		}
		files["content/posts/nested/index.md"] = "+++\ntitle = \"Nested\"\nweight = 25\n+++\n"
		files["content/posts/nested/toc_target.md"] = "+++\nfragment = \"content\"\nweight = 1\ntitle = \"Target\"\n+++\n## A\n\n### B\n"
		for i, f := range frags {
			if f == "config" || f == "404" {
				continue
			}
			fragmentFixtureAt(files, binFiles, "content/posts/nested", f, "sub/"+f, (i+1)*10, "")
		}

		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(httpCfg+"\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))
		reBadID := regexp.MustCompile(`[\s+:()@\[\]./]`)
		for _, page := range []string{"posts/mid/index.html", "posts/nested/index.html"} {
			html := testkit.ReadPublicFile(t, pub, page)
			testkit.AssertBalancedHTML(t, html, page)
			assertNoBadArtifacts(t, html, page)
			dom := testkit.ParseHTML(html)
			seen := testkit.AssertUniqueIDs(t, dom, page)
			if len(seen) < len(frags)-2 {
				t.Errorf("%s: expected >= %d unique rendered IDs, got %d", page, len(frags)-2, len(seen))
			}
			for id, tag := range seen {
				if reBadID.MatchString(id) {
					t.Errorf("%s: unsanitized id %q on <%s>", page, id, tag)
				}
			}
		}
	})

	t.Run("HeadingIDCollisionDisambiguation", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)

		var headings strings.Builder
		for i, f := range frags {
			if f == "config" || f == "404" {
				continue
			}
			baseName := fmt.Sprintf("col-%02d-%s", i, strings.ReplaceAll(f, "_", "-"))
			headings.WriteString(fmt.Sprintf("## Heading %d {#%s}\n\n", i, baseName))
			fragmentFixtureAt(files, binFiles, "content/posts/mid", f, baseName, (i+1)*10, "")
		}
		files["content/posts/mid/headings_host.md"] = "+++\nfragment = \"content\"\nweight = 1\ntitle = \"Headings Host\"\n+++\n" + headings.String()
		// Also test 404 heading collision on 404.html via _global
		files["content/_global/index.md"] = "+++\nheadless = true\n+++\n"
		files["content/_global/h404.md"] = "+++\nfragment = \"content\"\nweight = 1\ntitle = \"Global\"\n+++\n## Collision {#col-404}\n"
		fragmentFixtureAt(files, binFiles, "content/_global", "404", "col-404", 10, "")

		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(httpCfg))
		html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
		testkit.AssertBalancedHTML(t, html, "heading-collision")
		assertNoBadArtifacts(t, html, "heading-collision")
		dom := testkit.ParseHTML(html)
		seen := testkit.AssertUniqueIDs(t, dom, "heading-collision")

		for i, f := range frags {
			if f == "config" || f == "404" {
				continue
			}
			baseName := fmt.Sprintf("col-%02d-%s", i, strings.ReplaceAll(f, "_", "-"))
			if tag, ok := seen[baseName]; !ok || tag != "h2" {
				t.Errorf("heading #%s should remain owned by <h2>, got tag=%q ok=%v", baseName, tag, ok)
			}
			disambig := baseName + "-fragment"
			if _, ok := seen[disambig]; !ok {
				t.Errorf("fragment %q did not honor disambiguated id=%q", f, disambig)
			}
		}

		errDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
		errSeen := testkit.AssertUniqueIDs(t, errDOM, "heading-collision/404.html")
		if errSeen["col-404"] != "h2" || errSeen["col-404-fragment"] != "section" {
			t.Errorf("404.html heading collision failed: col-404=%q col-404-fragment=%q", errSeen["col-404"], errSeen["col-404-fragment"])
		}
	})

	t.Run("AllFragmentsInSlot", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)
		// Host content fragment lives on /posts/mid/ and exposes slot "host/after-content" (and 2 headings for slotted toc)
		files["content/posts/mid/host.md"] = "+++\nfragment = \"content\"\nweight = 100\nbackground = \"dark\"\ntitle = \"Host Page\"\n+++\n## Host Alpha\n\nHost body.\n\n### Host Beta\n\nMore body.\n"
		delete(files, "content/posts/mid/toc_target.md")

		idx := 0
		var expectedSlotIDs []string
		for _, f := range frags {
			if f == "config" || f == "404" {
				continue
			}
			idx++
			extra := "slot = \"host/after-content\"\n"
			if f == "nav" {
				extra += "sticky = true\n[breadcrumb]\n  display = true\n"
			} else if f == "hero" {
				extra += "[background_asset]\n  image = \"logo.svg\"\n"
			}
			fileBase := fmt.Sprintf("slot_%02d_%s", idx, strings.ReplaceAll(f, "-", "_"))
			expectedSlotIDs = append(expectedSlotIDs, fileBase)
			if f == "cookie" {
				files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"cookie\"\nslot = \"host/after-content\"\nweight = %d\ntitle = \"Cookie %s\"\nposition = \"bottom\"\n+++\nCookie notice.\n", idx, fileBase)
				continue
			}
			if f == "toc" {
				files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"toc\"\nslot = \"host/after-content\"\nweight = %d\ntitle = \"TOC %s\"\n+++\n", idx, fileBase)
				continue
			}
			fragmentFixtureAt(files, binFiles, "content/posts/mid", f, fileBase, idx, extra)
		}
		// Also test 404 slotted inside a _global host on 404.html in its own site so _global does not interfere with /posts/mid/ H1
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(httpCfg), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
		html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
		testkit.AssertBalancedHTML(t, html, "all-fragments-in-slot")
		assertNoBadArtifacts(t, html, "all-fragments-in-slot")

		dom := testkit.ParseHTML(html)
		host := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "host"})
		assertHeadingOutline(t, dom, "all-fragments-in-slot", 1)
		if h1 := host.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "Host Page" {
			t.Errorf("expected single <h1> 'Host Page' on host, got %+v", h1)
		}
		if strings.Contains(html, "scroll-to-top") {
			t.Error("slotted nav must not emit .scroll-to-top")
		}
		if strings.Contains(html, "data-sticky-nav") {
			t.Error("slotted nav must not emit data-sticky-nav")
		}
		if strings.Contains(html, "cookie-banner--bottom") || strings.Contains(html, "cookie-banner--top") {
			t.Error("slotted cookie must render static, not fixed bottom/top")
		}
		testkit.AssertUniqueIDs(t, dom, "all-fragments-in-slot")

		for _, id := range expectedSlotIDs {
			slotted := host.FindOne(testkit.Query{ID: id})
			if slotted == nil {
				t.Errorf("all-fragments-in-slot: expected slotted fragment #%s to render inside #host", id)
				continue
			}
			if slotted.HasClass("container-fluid") || slotted.FindOne(testkit.Query{Class: "container-fluid"}) != nil {
				t.Errorf("slotted fragment #%s must not emit nested .container-fluid", id)
			}
		}

		// Verify slotted 404 on 404.html renders inside #err_host without nested .container-fluid or second <h1>
		errFiles := map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_global/index.md":  "+++\nheadless = true\n+++\n",
			"content/_global/err_host.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Error Host\"\n+++\nHost.\n",
			"static/images/logo.svg":    `<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16"></svg>`,
		}
		fragmentFixtureAt(errFiles, nil, "content/_global", "404", "slot_404", 10, "slot = \"err_host/after-content\"\n")
		errPub := testkit.BuildSite(t, errFiles)
		errHTML := testkit.ReadPublicFile(t, errPub, "404.html")
		testkit.AssertBalancedHTML(t, errHTML, "404.html slotted")
		errDOM := testkit.ParseHTML(errHTML)
		assertHeadingOutline(t, errDOM, "404.html slotted", 1)
		errHost := testkit.MustFindOne(t, errDOM, testkit.Query{Tag: "section", ID: "err_host"})
		s404 := errHost.FindOne(testkit.Query{Tag: "section", ID: "slot_404"})
		if s404 == nil || s404.FindOne(testkit.Query{Tag: "h1"}) != nil || s404.FindOne(testkit.Query{Tag: "h2"}) == nil {
			t.Errorf("404.html: expected slotted #slot_404 inside #err_host with <h2> (no <h1>), got %+v", s404)
		}
	})

	t.Run("AllFragmentsAdversarialTypeAndInjectionFuzz", func(t *testing.T) {
		t.Parallel()
		fuzzCases := []struct {
			label string
			val   string
		}{
			{"slice", `["a", "b"]`},
			{"map", `{ k = "v" }`},
			{"bool", `true`},
			{"bool_false", `false`},
			{"int", `42`},
			{"inject", `"dark injected-cls"`},
			{"css_inject", `"10px;background:url(evil)"`},
		}
		for _, fc := range fuzzCases {
			fc := fc
			t.Run(fc.label, func(t *testing.T) {
				t.Parallel()
				files := map[string]string{}
				binFiles := map[string][]byte{}
				basePostsForMatrix(files)
				httpCfg := withMockCodehosting(t, files)
				for i, f := range frags {
					if f == "config" || f == "404" {
						continue
					}
					extra := fmt.Sprintf("subtitle = %s\nalign = %s\ntitle_align = %s\nbackground = %s\npadding = %s\nbutton_color = %s\ntile_background = %s\naria_label = %s\n",
						fc.val, fc.val, fc.val, fc.val, fc.val, fc.val, fc.val, fc.val)
					if fc.label == "bool_false" {
						if f != "nav" {
							extra += "asset = false\n"
						}
						if f == "content" {
							extra += "sidebar = false\nbackground_asset = false\n"
						}
						if f == "hero" {
							extra += "header = false\n"
						}
						if f == "cookie" {
							extra += "link = false\n"
						}
						if f == "table" {
							extra += "header = false\n"
						}
						if f == "contact" {
							extra += "message = false\n"
						}
						if f == "nav" {
							extra += "repo_button = false\nbreadcrumb = false\n"
						}
					}
					if fc.label == "inject" && f == "content" {
						extra += "[sidebar]\n  title = \"SB\"\n  title_align = \"left injected-cls\"\n  content_align = \"right injected-cls\"\n"
					}
					switch f {
					case "cookie":
						extra += fmt.Sprintf("position = %s\nstorage_key = %s\ndescription = %s\n", fc.val, fc.val, fc.val)
					case "embed":
						extra += fmt.Sprintf("size = %s\nratio = %s\n", fc.val, fc.val)
					case "section_nav", "navigation":
						extra += fmt.Sprintf("sort = %s\nsort_order = %s\ncount = %s\n", fc.val, fc.val, fc.val)
					case "list":
						extra += fmt.Sprintf("sort = %s\nsort_order = %s\ncount = %s\nlayout = %s\n", fc.val, fc.val, fc.val, fc.val)
					case "nav", "footer":
						extra += fmt.Sprintf("menu = %s\nsocial_menu = %s\n", fc.val, fc.val)
					case "copyright":
						extra += fmt.Sprintf("menu = %s\n", fc.val)
					case "item":
						extra += fmt.Sprintf("pre = %s\npost = %s\n", fc.val, fc.val)
					case "author":
						extra += fmt.Sprintf("name = %s\nposition = %s\n", fc.val, fc.val)
					case "bitcoin-lightning":
						extra += fmt.Sprintf("product = %s\n", fc.val)
					case "events":
						extra += fmt.Sprintf("count = %s\ncache_ttl = %s\n", fc.val, fc.val)
					case "repositories":
						extra += fmt.Sprintf("count = %s\nsort = %s\n", fc.val, fc.val)
					case "carousel":
						extra += fmt.Sprintf("interval = %s\nminHeight = %s\n", fc.val, fc.val)
					case "graph":
						extra += fmt.Sprintf("height = %s\nwidth = %s\n", fc.val, fc.val)
					case "hero":
						extra += fmt.Sprintf("minHeight = %s\n", fc.val)
					case "portfolio":
						extra += fmt.Sprintf("height = %s\n", fc.val)
					case "stats":
						extra += fmt.Sprintf("style = %s\ncolumns = %s\n", fc.val, fc.val)
					}
					fileBase := fmt.Sprintf("fz_%02d_%s", i, strings.ReplaceAll(f, "-", "_"))
					if f == "cookie" {
						files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"cookie\"\nweight = %d\n%s+++\nNotice.\n", (i+1)*10, extra)
						continue
					}
					if f == "author" {
						files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"author\"\nweight = %d\n%s+++\nBio.\n", (i+1)*10, extra)
						continue
					}
					if f == "table" && fc.label == "bool_false" {
						files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"table\"\nweight = %d\n%s+++\n", (i+1)*10, extra)
						continue
					}
					fragmentFixtureAt(files, binFiles, "content/posts/mid", f, fileBase, (i+1)*10, extra)
					if f == "pricing" {
						files["content/posts/mid/"+fileBase+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = \"P1\"\nheader_bg = %s\nbg = %s\nheader_text_color = %s\nsubtitle = %s\n+++\n", fc.val, fc.val, fc.val, fc.val)
					}
					if f == "buttons" {
						iconVal := fc.val
						if fc.label == "inject" || fc.label == "css_inject" {
							iconVal = `"fas fa-check"`
						}
						files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"buttons\"\nweight = %d\n%s[[buttons]]\n  text = \"Go\"\n  url = \"/x\"\n  color = %s\n  icon = %s\n+++\n", (i+1)*10, extra, fc.val, iconVal)
					}
				}
				pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(httpCfg), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
				html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
				testkit.AssertBalancedHTML(t, html, fc.label+"/posts/mid/index.html")
				assertNoBadArtifacts(t, html, fc.label+"/posts/mid/index.html")
				dom := testkit.ParseHTML(html)
				seen := testkit.AssertUniqueIDs(t, dom, fc.label)
				if len(seen) < len(frags)-3 {
					t.Errorf("%s: expected fragments to render (got only %d IDs)", fc.label, len(seen))
				}
				for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"class"}}) {
					if strings.Contains(el.Attr("class"), "injected-cls") {
						t.Errorf("%s: unvalidated class injection 'injected-cls' on <%s class=%q>", fc.label, el.Tag, el.Attr("class"))
					}
				}
				for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"style"}}) {
					if strings.Contains(el.Attr("style"), "url(evil)") {
						t.Errorf("%s: CSS style injection 'url(evil)' on <%s style=%q>", fc.label, el.Tag, el.Attr("style"))
					}
				}
			})
		}
	})

	t.Run("AllFragmentsMarkdownAttributesStripped", func(t *testing.T) {
		t.Parallel()
		md := `**Bold** [Link](https://example.test)`
		wantPlain := "Bold Link"
		files := map[string]string{}
		binFiles := map[string][]byte{}
		basePostsForMatrix(files)
		httpCfg := withMockCodehosting(t, files)
		files["hugo.toml"] = testkit.BaseConfig(httpCfg, "https://example.test/") + "\n"
		files["hugo.toml"] = strings.Replace(files["hugo.toml"], `title = "Syna Test"`, `title = "`+md+`"`, 1)
		files["content/posts/leafmd/index.md"] = fmt.Sprintf("+++\ntitle = %q\nweight = 25\n+++\n", md)
		files["content/posts/leafmd/content.md"] = "+++\nfragment = \"content\"\nweight = 10\n[asset]\n  image = \"logo.svg\"\n+++\nBody\n"
		files["content/_global/index.md"] = "+++\nheadless = true\n+++\n"
		files["content/_global/md_404.md"] = fmt.Sprintf("+++\nfragment = \"404\"\nweight = 10\ntitle = %q\n[asset]\n  image = \"logo.svg\"\n  text = %q\n+++\n", md, md)

		for i, f := range frags {
			if f == "config" || f == "404" {
				continue
			}
			fileBase := fmt.Sprintf("md_%02d_%s", i, strings.ReplaceAll(f, "-", "_"))
			extra := fmt.Sprintf("aria_label = %q\n", md)
			switch f {
			case "hero":
				fragmentFixtureAt(files, binFiles, "content/posts/mid", f, fileBase, (i+1)*10, fmt.Sprintf("[asset]\n  image = \"logo.svg\"\n  text = %q\n[[buttons]]\n  title = %q\n  url = \"/x\"\n", md, md))
			case "footer":
				fragmentFixtureAt(files, binFiles, "content/posts/mid", f, fileBase, (i+1)*10, fmt.Sprintf("[asset]\n  image = \"logo.svg\"\n  text = %q\n", md))
			case "nav":
				fragmentFixtureAt(files, binFiles, "content/posts/mid", f, fileBase, (i+1)*10, fmt.Sprintf("[[buttons]]\n  title = %q\n  text = \"\"\n  url = \"/x\"\n", md))
			case "author":
				files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"author\"\nweight = %d\nname = %q\n[[icons]]\n  icon = \"fab fa-github\"\n  text = %q\n  url = \"/x\"\n+++\nBio.\n", (i+1)*10, md, md)
			case "table":
				files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"table\"\nweight = %d\n[[rows]]\n  [[rows.values]]\n    button = \"\"\n    title = %q\n    url = \"/x\"\n  [[rows.values]]\n    icon = \"fas fa-star\"\n    text = %q\n    url = \"/y\"\n+++\n", (i+1)*10, md, md)
			case "carousel":
				files["content/posts/mid/"+fileBase+"/index.md"] = fmt.Sprintf("+++\nfragment = \"carousel\"\nweight = %d\ntitle = %q\n+++\n", (i+1)*10, md)
				files["content/posts/mid/"+fileBase+"/s1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = %q\nsubtitle = \"P1\\n\\nP2\"\n[asset]\n  image = \"logo.svg\"\n  text = %q\n+++\n", md, md)
			case "contact":
				files["content/posts/mid/"+fileBase+".md"] = fmt.Sprintf("+++\nfragment = \"contact\"\nweight = %d\npost_url = \"https://example.test/submit\"\n[fields.name]\n  text = %q\n+++\n", (i+1)*10, md)
			default:
				fragmentFixtureAt(files, binFiles, "content/posts/mid", f, fileBase, (i+1)*10, extra)
			}
			if f == "portfolio" {
				files["content/posts/mid/"+fileBase+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = %q\n[asset]\n  image = \"sample.png\"\n  text = %q\n[background_asset]\n  image = \"sample.png\"\n  text = %q\n+++\n", md, md, md)
			}
			if f == "member" {
				files["content/posts/mid/"+fileBase+"/item1.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = %q\n[[icons]]\n  icon = \"fab fa-github\"\n  text = %q\n  url = \"/x\"\n+++\n", md, md)
			}
		}
		pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
		plainAttrMatches := 0
		for _, page := range []string{"posts/mid/index.html", "posts/leafmd/index.html", "404.html"} {
			html := testkit.ReadPublicFile(t, pub, page)
			testkit.AssertBalancedHTML(t, html, page)
			dom := testkit.ParseHTML(html)
			var walk func(*testkit.HTMLNode)
			walk = func(n *testkit.HTMLNode) {
				if n == nil || n.IsText {
					return
				}
				for _, attr := range []string{"alt", "title", "aria-label", "placeholder"} {
					if v := n.Attr(attr); v != "" {
						if strings.Contains(v, "**") || strings.Contains(v, "](") || strings.Contains(strings.ToLower(v), "<p>") {
							t.Errorf("%s <%s %s=%q> leaked raw Markdown/HTML", page, n.Tag, attr, v)
						}
						if strings.Contains(v, wantPlain) {
							plainAttrMatches++
						}
					}
				}
				for _, ch := range n.Children {
					walk(ch)
				}
			}
			walk(dom)
		}
		if plainAttrMatches < 12 {
			t.Fatalf("expected >= 12 attributes containing stripped plain text %q across fragments, got %d", wantPlain, plainAttrMatches)
		}
	})

	t.Run("AllCollectionFragmentsSubitemsContract", func(t *testing.T) {
		t.Parallel()
		collections := testkit.DiscoverFragmentsMatching(t, "helpers/subitems.html")
		if len(collections) < 7 {
			t.Fatalf("expected at least 7 collection fragments, found %v", collections)
		}
		langCfg := "\n[languages]\n" +
			"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
			"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"
		files := map[string]string{
			"content/_index.md":          "+++\ntitle = \"EN\"\n+++\n",
			"content/_index.de.md":       "+++\ntitle = \"DE\"\n+++\n",
			"content/_index/index.md":    "+++\nheadless = true\n+++\n",
			"content/_index/index.de.md": "+++\nheadless = true\n+++\n",
		}
		for i, c := range collections {
			dir := fmt.Sprintf("content/_index/col_%02d_%s", i, c)
			files[dir+"/index.md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\n+++\n", c, (i+1)*10)
			extra := ""
			if c == "stats" {
				extra = "value = \"1\"\n"
			} else if c == "pricing" {
				extra = "price = \"$1\"\n"
			}
			files[dir+"/a_heavy.md"] = fmt.Sprintf("+++\nweight = 30\ntitle = \"COL_%s_A30\"\n%s+++\nBody\n", c, extra)
			files[dir+"/b_mid.md"] = fmt.Sprintf("+++\nweight = 20\ntitle = \"COL_%s_B20\"\n%s+++\nBody\n", c, extra)
			files[dir+"/b_mid.de.md"] = fmt.Sprintf("+++\nweight = 5\ntitle = \"COL_%s_BDE05\"\n%s+++\nBody\n", c, extra)
			files[dir+"/c_noweight.md"] = fmt.Sprintf("+++\ntitle = \"COL_%s_CNW\"\n%s+++\nBody\n", c, extra)
			files[dir+"/search-index.md"] = fmt.Sprintf("+++\nweight = 40\ntitle = \"COL_%s_DASHIDX\"\n%s+++\nBody\n", c, extra)
			files[dir+"/hidden.md"] = fmt.Sprintf("+++\nweight = 1\nhide = true\ntitle = \"COL_%s_HIDDEN\"\n%s+++\nBody\n", c, extra)
			files[dir+"/disabled.md"] = fmt.Sprintf("+++\nweight = 2\ndisabled = true\ntitle = \"COL_%s_DISABLED\"\n%s+++\nBody\n", c, extra)
		}
		pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(langCfg))
		enHTML := testkit.ReadPublicFile(t, pub, "index.html")
		deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
		testkit.AssertBalancedHTML(t, enHTML, "collections/en")
		testkit.AssertBalancedHTML(t, deHTML, "collections/de")
		for _, c := range collections {
			i05 := strings.Index(deHTML, fmt.Sprintf("COL_%s_BDE05", c))
			i30 := strings.Index(deHTML, fmt.Sprintf("COL_%s_A30", c))
			i40 := strings.Index(deHTML, fmt.Sprintf("COL_%s_DASHIDX", c))
			iNW := strings.Index(deHTML, fmt.Sprintf("COL_%s_CNW", c))
			if i05 < 0 || i30 < 0 || i40 < 0 || iNW < 0 || !(i05 < i30 && i30 < i40 && i40 < iNW) {
				t.Errorf("collection %s DE order wrong: B_DE(5)=%d A(30)=%d DASHIDX(40)=%d NW=%d", c, i05, i30, i40, iNW)
			}
			e20 := strings.Index(enHTML, fmt.Sprintf("COL_%s_B20", c))
			e30 := strings.Index(enHTML, fmt.Sprintf("COL_%s_A30", c))
			e40 := strings.Index(enHTML, fmt.Sprintf("COL_%s_DASHIDX", c))
			eNW := strings.Index(enHTML, fmt.Sprintf("COL_%s_CNW", c))
			if e20 < 0 || e30 < 0 || e40 < 0 || eNW < 0 || !(e20 < e30 && e30 < e40 && e40 < eNW) {
				t.Errorf("collection %s EN order wrong: B(20)=%d A(30)=%d DASHIDX(40)=%d NW=%d", c, e20, e30, e40, eNW)
			}
			if strings.Contains(enHTML, fmt.Sprintf("COL_%s_BDE05", c)) {
				t.Errorf("collection %s EN leaked DE translation", c)
			}
			for _, bad := range []string{fmt.Sprintf("COL_%s_HIDDEN", c), fmt.Sprintf("COL_%s_DISABLED", c)} {
				if strings.Contains(enHTML, bad) || strings.Contains(deHTML, bad) {
					t.Errorf("collection %s failed to filter %s", c, bad)
				}
			}
		}
	})

	t.Run("AllFragmentsDirectPartialOmittedID", func(t *testing.T) {
		t.Parallel()
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Direct\"\n+++\n",
			"content/posts/_index.md": "+++\ntitle = \"Posts\"\n+++\n",
			"content/posts/p1.md":     "+++\nfragment = \"content\"\ntitle = \"P1\"\nweight = 10\n+++\n## H1\n\n### H2\n",
			"content/posts/mid.md":    "+++\nfragment = \"content\"\ntitle = \"Mid\"\nweight = 20\n+++\n## A\n\n### B\n",
			"content/posts/p2.md":     "+++\nfragment = \"content\"\ntitle = \"P2\"\nweight = 30\n+++\nBody\n",
		}
		httpCfg := withMockCodehosting(t, files)
		var tpl strings.Builder
		tpl.WriteString("<!doctype html><html><body>\n")
		var expectedIDs []string
		for _, f := range frags {
			if f == "config" {
				continue
			}
			pdict := fmt.Sprintf(`dict "fragment" %q "title" "T %s"`, f, f)
			switch f {
			case "list":
				pdict = `dict "fragment" "list" "title" "T list" "section" "posts" "collapsible" true`
			case "section_nav", "navigation":
				pdict = fmt.Sprintf(`dict "fragment" %q "section" "posts"`, f)
			case "bitcoin-lightning":
				pdict = `dict "fragment" "bitcoin-lightning" "address" "a@b.test"`
			case "stripe":
				pdict = `dict "fragment" "stripe" "publishable_key" "pk_1" "pricing_table_id" "pt_1"`
			case "embed":
				pdict = `dict "fragment" "embed" "media_source" "https://example.test"`
			case "contact":
				pdict = `dict "fragment" "contact" "post_url" "https://example.test"`
			case "events":
				pdict = `dict "fragment" "events" "repo" "okkur/syna" "prepopulate" false`
			case "repositories":
				pdict = `dict "fragment" "repositories" "user" "okkur"`
			case "toc":
				pdict = `dict "fragment" "toc" "content" "/posts/mid.md"`
			}
			name := "direct-" + strings.ReplaceAll(f, "_", "-")
			expectedIDs = append(expectedIDs, name)
			tpl.WriteString(fmt.Sprintf(
				`{{- $ps := newScratch -}}{{- $s := newScratch -}}{{- $s.Set "bg" "light" -}}{{- $self := dict "Name" %q "Title" "T %s" "Content" "" "Params" (%s) "Store" $s "Site" .Site "Language" .Language "File" nil "Resources" (slice) -}}{{ partial "fragments/%s.html" (dict "Name" %q "self" $self "Params" $self.Params "page_scratch" $ps "root" . "page" . "Site" .Site "resources" .Resources) }}`+"\n",
				name, f, pdict, f, name,
			))
		}
		tpl.WriteString("</body></html>\n")
		files["layouts/_default/single.html"] = tpl.String()

		pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(httpCfg), testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
		html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
		testkit.AssertBalancedHTML(t, html, "direct-partial omitted-id")
		assertNoBadArtifacts(t, html, "direct-partial omitted-id")
		dom := testkit.ParseHTML(html)
		seen := testkit.AssertUniqueIDs(t, dom, "direct-partial omitted-id")
		for _, wantID := range expectedIDs {
			if _, ok := seen[wantID]; !ok {
				t.Errorf("direct partial render missing expected fallback id=%q", wantID)
			}
		}
	})

	t.Run("AllFragmentJSONConsumersGlobalDottedRootIsolationAndNilFile", func(t *testing.T) {
		t.Parallel()
		jsonFrags := testkit.DiscoverFragmentsMatching(t, "helpers/fragment-json.html")
		if len(jsonFrags) < 3 {
			t.Fatalf("expected >= 3 fragment-json consumers, found %v", jsonFrags)
		}
		files := map[string]string{
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		}
		for i, f := range jsonFrags {
			switch f {
			case "hero":
				files["content/_global/h.v1.md"] = fmt.Sprintf("+++\nfragment = \"hero\"\nweight = %d\nparticles = true\n+++\n", (i+1)*10)
				files["content/_global/h.v1/config.json"] = `{"particles":{"number":{"value":77}}}`
			case "graph":
				files["content/_global/g.v1.md"] = fmt.Sprintf("+++\nfragment = \"graph\"\nweight = %d\n+++\n", (i+1)*10)
				files["content/_global/g.v1/config.json"] = `{"type":"bar","data":{"labels":["GLOBAL_BAR"]}}`
			case "editor":
				files["content/_global/e.v1.md"] = fmt.Sprintf("+++\nfragment = \"editor\"\nweight = %d\n+++\n", (i+1)*10)
				files["content/_global/e.v1/schema.json"] = `{"title":"GLOBAL_SCHEMA","type":"object"}`
				files["content/_global/e.v1/ui.json"] = `{"ui:title":"GLOBAL_UI"}`
			default:
				t.Fatalf("unhandled fragment-json consumer %q; add coverage here", f)
			}
		}
		pub := testkit.BuildSite(t, files)
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "fragment-json global dotted")
		assertNoBadArtifacts(t, html, "fragment-json global dotted")
		for _, want := range []string{"77", "GLOBAL_BAR", "GLOBAL_SCHEMA", "GLOBAL_UI"} {
			if !strings.Contains(html, want) {
				t.Errorf("fragment-json global dotted output missing %q", want)
			}
		}

		siteDir := testkit.NewSiteDir(t)
		themeName := filepath.Base(testkit.RepoRoot())
		rootFiles := map[string]string{
			"config.json":      fmt.Sprintf(`{"baseURL":"https://example.test/","title":"RootCfg","theme":%q,"params":{"secret":"TOP_SECRET_ROOT_CFG"}}`, themeName),
			"content/index.md": "+++\ntitle = \"Home\"\n+++\n",
		}
		for i, f := range jsonFrags {
			extra := ""
			if f == "hero" {
				extra = "particles = true\n"
			}
			rootFiles[fmt.Sprintf("content/root_%s.md", f)] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\n%s+++\n", f, (i+1)*10, extra)
		}
		testkit.WriteSiteFiles(t, siteDir, rootFiles, nil)
		if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
			ExpectedWarnings: []*regexp.Regexp{regexp.MustCompile(`Using index\.md in your content's root directory`)},
		}); err != nil {
			t.Fatalf("root config.json build failed: %v\n%s", err, out)
		}
		rootHTML := testkit.ReadPublicFile(t, filepath.Join(siteDir, "public"), "index.html")
		testkit.AssertBalancedHTML(t, rootHTML, "root config.json isolation")
		assertNoBadArtifacts(t, rootHTML, "root config.json isolation")
		if strings.Contains(rootHTML, "TOP_SECRET_ROOT_CFG") {
			t.Fatal("root-level fragment leaked site root config.json into public HTML")
		}
		rootDOM := testkit.ParseHTML(rootHTML)
		for _, f := range jsonFrags {
			if rootDOM.FindOne(testkit.Query{ID: "root_" + f}) == nil {
				t.Errorf("root-level fragment #root_%s failed to render", f)
			}
		}
	})

	t.Run("AllFAStackAndButtonColorContrastCallers", func(t *testing.T) {
		t.Parallel()
		faFrags := testkit.DiscoverFragmentsMatching(t, "helpers/fa-stack-colors.html")
		if len(faFrags) < 5 {
			t.Fatalf("expected >= 5 fa-stack-colors fragments, found %v", faFrags)
		}
		bgs := []string{"white", "light", "secondary", "dark", "primary", "black"}
		palettes := []struct {
			name    string
			cfg     string
			priDark bool
			secDark bool
		}{
			{"default", "", false, false},
			{"lightCustom", "\n[params.colors]\n  primary = \"#ffe066\"\n  secondary = \"#e2e8f0\"\n", true, true},
		}
		for _, pal := range palettes {
			pal := pal
			t.Run("faStack/"+pal.name, func(t *testing.T) {
				t.Parallel()
				files := map[string]string{
					"content/_index.md":       "+++\ntitle = \"FA Stack\"\n+++\n",
					"content/_index/index.md": "+++\nheadless = true\n+++\n",
				}
				w := 10
				for _, f := range faFrags {
					for _, bg := range bgs {
						id := fmt.Sprintf("fa_%s_%s", f, bg)
						switch f {
						case "author":
							files["content/_index/"+id+".md"] = fmt.Sprintf("+++\nfragment = \"author\"\nweight = %d\nbackground = %q\nname = \"A\"\n[[icons]]\n  icon = \"fas fa-star\"\n  url = \"/x\"\n+++\n", w, bg)
						case "footer":
							files["content/_index/"+id+".md"] = fmt.Sprintf("+++\nfragment = \"footer\"\nweight = %d\nbackground = %q\n+++\n", w, bg)
						case "item":
							files["content/_index/"+id+".md"] = fmt.Sprintf("+++\nfragment = \"item\"\nweight = %d\nbackground = %q\ntitle = \"I\"\n[asset]\n  icon = \"fas fa-star\"\n+++\n", w, bg)
						case "items":
							files["content/_index/"+id+"/index.md"] = fmt.Sprintf("+++\nfragment = \"items\"\nweight = %d\nbackground = %q\n+++\n", w, bg)
							files["content/_index/"+id+"/c1.md"] = "+++\nweight = 10\ntitle = \"C\"\n[asset]\n  icon = \"fas fa-star\"\n+++\n"
						case "member":
							files["content/_index/"+id+"/index.md"] = fmt.Sprintf("+++\nfragment = \"member\"\nweight = %d\nbackground = %q\n+++\n", w, bg)
							files["content/_index/"+id+"/m1.md"] = "+++\nweight = 10\ntitle = \"M1\"\n[[icons]]\n  icon = \"fas fa-star\"\n  url = \"/x\"\n+++\n"
							files["content/_index/"+id+"/m2.md"] = "+++\nweight = 20\ntitle = \"M2\"\n[[icons]]\n  icon = \"fas fa-star\"\n  url = \"/x\"\n+++\n"
						default:
							t.Fatalf("unhandled fa-stack-colors consumer %q; add fixture case here", f)
						}
						w += 10
					}
				}
				cfg := pal.cfg + "\n[[menu.footer_social]]\n  name = \"Star\"\n  pre = \"fas fa-star\"\n  url = \"/x\"\n  weight = 10\n"
				pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(cfg))
				html := testkit.ReadPublicFile(t, pub, "index.html")
				testkit.AssertBalancedHTML(t, html, "faStack/"+pal.name)
				dom := testkit.ParseHTML(html)
				for _, f := range faFrags {
					for _, bg := range bgs {
						id := fmt.Sprintf("fa_%s_%s", f, bg)
						sec := testkit.MustFindOne(t, dom, testkit.Query{ID: id})
						outer := sec.FindOne(testkit.Query{Tag: "i", Class: "fa-circle"})
						inner := sec.FindOne(testkit.Query{Tag: "i", Class: "fa-stack-1x"})
						if outer == nil || inner == nil {
							t.Fatalf("%s #%s missing fa-circle/fa-stack-1x", pal.name, id)
						}
						wantOuter, wantInner := "text-light", "text-dark"
						if bg == "white" || bg == "light" {
							wantOuter, wantInner = "text-primary", "text-on-primary"
						} else if (bg == "primary" && pal.priDark) || (bg == "secondary" && pal.secDark) {
							wantOuter, wantInner = "text-dark", "fa-inverse"
						}
						if !outer.HasClass(wantOuter) || !inner.HasClass(wantInner) {
							t.Errorf("%s #%s (bg=%s): outer=%v (want %s) inner=%v (want %s)", pal.name, id, bg, outer.Classes(), wantOuter, inner.Classes(), wantInner)
						}
					}
				}
			})
		}

		// Dynamically discover all fragments calling safe-btn-color.html or bg-is-light.html
		btnFrags := testkit.DiscoverFragmentsMatchingRegex(t, regexp.MustCompile(`helpers/(?:safe-btn-color|bg-is-light)\.html`))
		if len(btnFrags) < 10 {
			t.Fatalf("expected >= 10 button-contrast fragments, found %d: %v", len(btnFrags), btnFrags)
		}
		for _, tc := range []struct {
			name    string
			primary string
			wantBtn string
		}{
			{"darkPrimary", "#00838f", "btn-light"},
			{"lightPrimary", "#ffe066", "btn-dark"},
		} {
			tc := tc
			t.Run("btnContrast/"+tc.name, func(t *testing.T) {
				t.Parallel()
				files := map[string]string{}
				binFiles := map[string][]byte{}
				basePostsForMatrix(files)
				files["content/_global/index.md"] = "+++\nheadless = true\n+++\n"
				for i, f := range btnFrags {
					if f == "404" {
						fragmentFixtureAt(files, binFiles, "content/_global", "404", "btn_404", 10, "background = \"primary\"\n")
						continue
					}
					// author/member/list/portfolio/stats/bitcoin-lightning use bg-is-light for borders/badges/icons rather than primary-bg CTA buttons
					if f == "author" || f == "member" || f == "list" || f == "portfolio" || f == "stats" || f == "bitcoin-lightning" {
						continue
					}
					id := fmt.Sprintf("btn_%s", strings.ReplaceAll(f, "-", "_"))
					extra := "background = \"primary\"\n"
					if f == "carousel" {
						files["content/posts/mid/"+id+"/index.md"] = fmt.Sprintf("+++\nfragment = \"carousel\"\nweight = %d\nbackground = \"primary\"\n+++\n", (i+1)*10)
						files["content/posts/mid/"+id+"/s1.md"] = "+++\nweight = 10\ntitle = \"S\"\nbutton_text = \"Go\"\nbutton_url = \"/x\"\n+++\n"
						continue
					}
					if f == "pricing" {
						files["content/posts/mid/"+id+"/index.md"] = fmt.Sprintf("+++\nfragment = \"pricing\"\nweight = %d\nbackground = \"primary\"\n+++\n", (i+1)*10)
						files["content/posts/mid/"+id+"/p1.md"] = "+++\nweight = 10\ntitle = \"P\"\nprice = \"$10\"\nbg = \"primary\"\nbutton_text = \"Buy\"\n+++\n"
						continue
					}
					if f == "item" {
						files["content/posts/mid/"+id+".md"] = fmt.Sprintf("+++\nfragment = \"item\"\nweight = %d\nbackground = \"primary\"\ntitle = \"I\"\n[[buttons]]\n  text = \"Go\"\n  url = \"/x\"\n+++\n", (i+1)*10)
						continue
					}
					if f == "hero" {
						files["content/posts/mid/"+id+".md"] = fmt.Sprintf("+++\nfragment = \"hero\"\nweight = %d\nbackground = \"primary\"\ntitle = \"H\"\n[[buttons]]\n  text = \"Go\"\n  url = \"/x\"\n+++\n", (i+1)*10)
						continue
					}
					if f == "nav" {
						files["content/posts/mid/"+id+".md"] = fmt.Sprintf("+++\nfragment = \"nav\"\nweight = %d\nbackground = \"primary\"\nsearch = true\n[asset]\n  text = \"B\"\n+++\n", (i+1)*10)
						continue
					}
					fragmentFixtureAt(files, binFiles, "content/posts/mid", f, id, (i+1)*10, extra)
				}
				cfg := fmt.Sprintf("\n[params.colors]\n  primary = %q\n", tc.primary)
				pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles), testkit.WithExtraConfig(cfg))
				html := testkit.ReadPublicFile(t, pub, "posts/mid/index.html")
				testkit.AssertBalancedHTML(t, html, "btnContrast/"+tc.name)
				dom := testkit.ParseHTML(html)
				for _, f := range btnFrags {
					if f == "404" || f == "author" || f == "member" || f == "list" || f == "portfolio" || f == "stats" || f == "bitcoin-lightning" {
						continue
					}
					id := fmt.Sprintf("btn_%s", strings.ReplaceAll(f, "-", "_"))
					sec := testkit.MustFindOne(t, dom, testkit.Query{ID: id})
					btns := sec.FindAll(testkit.Query{Class: "btn"})
					if len(btns) == 0 {
						t.Errorf("%s #%s emitted 0 .btn elements", tc.name, id)
						continue
					}
					matched := false
					for _, b := range btns {
						if b.HasClass(tc.wantBtn) && !b.HasClass("btn-primary") {
							matched = true
							break
						}
					}
					if !matched {
						t.Errorf("%s #%s expected a .btn with %s (and without btn-primary)", tc.name, id, tc.wantBtn)
					}
				}
				// Verify 404.html button flip too
				errDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
				b404 := testkit.MustFindOne(t, errDOM, testkit.Query{Tag: "section", ID: "btn_404"}).FindOne(testkit.Query{Class: "btn"})
				if b404 == nil || !b404.HasClass(tc.wantBtn) || b404.HasClass("btn-primary") {
					t.Errorf("%s #btn_404 expected %s without btn-primary, got %+v", tc.name, tc.wantBtn, b404)
				}
			})
		}
	})
}
