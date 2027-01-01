package compat

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func runFullThemeSmoke(t *testing.T, generatedTerms bool) {
	t.Helper()
	disableKinds := `["rss", "sitemap", "taxonomy", "term"]`
	pageIndex := "+++\ntitle = 'Synthetic page'\n+++\n"
	if generatedTerms {
		disableKinds = `["rss", "sitemap", "taxonomy"]`
		pageIndex = "+++\ntitle = 'Synthetic page'\ncategories = ['synthetic']\ntags = ['release']\n+++\n"
	}

	pub := testkit.BuildSite(t, map[string]string{
		"config.toml": fmt.Sprintf(
			"baseURL = \"https://example.invalid/\"\ntitle = \"Synthetic Syna\"\ndisableKinds = %s\n[outputs]\nhome = [\"HTML\", \"JSON\"]\n",
			disableKinds,
		),
		"content/_index.md":                 "+++\ntitle = 'Synthetic home'\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/content.md":         "+++\nfragment = 'content'\nweight = 10\n+++\nSYNTHETIC_HOME_MARKER\n",
		"content/_global/index.md":          "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":            "+++\nfragment = 'nav'\nweight = 0\n[asset]\ntext = 'NAV_OK'\n+++\n",
		"content/_global/hero.md":           "+++\nfragment = 'hero'\ntitle = 'SYNTHETIC_GLOBAL_HERO_MARKER'\nweight = 5\nparticles = true\n[background_asset]\nimage = 'synthetic-hero.svg'\n+++\n",
		"content/_global/editor.md":         "+++\nfragment = 'editor'\nweight = 20\n+++\n",
		"content/_global/graph.md":          "+++\nfragment = 'graph'\nweight = 25\n+++\n",
		"content/_global/list.md":           "+++\nfragment = 'list'\nweight = 30\ncollapsible = true\n+++\n",
		"static/images/synthetic-hero.svg":  `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><rect width="2" height="2" fill="red"/></svg>`,
		"content/_global/not-found.md":      "+++\nfragment = '404'\ntitle = 'SYNTHETIC_NOT_FOUND_MARKER'\n+++\n",
		"content/page/index.md":             pageIndex,
		"content/page/content.md":           "+++\nfragment = 'content'\n+++\nSYNTHETIC_PAGE_MARKER\n",
		"content/section/_index.md":         "+++\ntitle = 'Synthetic section'\n+++\n",
		"content/section/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/section/_index/content.md": "+++\nfragment = 'content'\n+++\nSYNTHETIC_SECTION_MARKER\n",
	}, testkit.WithArgs("--theme", filepath.Base(testkit.RepoRoot()), "--minify"))

	home := testkit.ReadPublicFile(t, pub, "index.html")
	page := testkit.ReadPublicFile(t, pub, "page/index.html")
	section := testkit.ReadPublicFile(t, pub, "section/index.html")
	testkit.AssertBalancedHTML(t, home, "index.html")
	testkit.AssertBalancedHTML(t, page, "page/index.html")
	testkit.AssertBalancedHTML(t, section, "section/index.html")

	if !strings.Contains(home, "SYNTHETIC_HOME_MARKER") || !strings.Contains(home, "navbar-toggler") ||
		!strings.Contains(page, "SYNTHETIC_PAGE_MARKER") || !strings.Contains(page, "navbar-toggler") ||
		!strings.Contains(section, "SYNTHETIC_SECTION_MARKER") {
		t.Fatal("missing synthetic markers in full theme smoke pages")
	}

	var entries []struct {
		Permalink string `json:"permalink"`
		Title     string `json:"title"`
		Contents  string `json:"contents"`
	}
	if err := json.Unmarshal([]byte(testkit.ReadPublicFile(t, pub, "index.json")), &entries); err != nil {
		t.Fatalf("unmarshal index.json: %v", err)
	}
	foundPage := false
	for _, e := range entries {
		if e.Permalink == "https://example.invalid/page/" {
			foundPage = true
			if e.Title != "Synthetic page" || !strings.Contains(e.Contents, "SYNTHETIC_PAGE_MARKER") {
				t.Fatalf("unexpected page index.json entry: %+v", e)
			}
		}
	}
	if !foundPage {
		t.Fatal("missing /page/ in index.json")
	}

	notFound := testkit.ReadPublicFile(t, pub, "404.html")
	if !strings.HasPrefix(strings.ToLower(strings.TrimLeft(notFound, " \t\r\n")), "<!doctype html>") ||
		strings.Contains(notFound, "modal-dialog") {
		t.Fatal("unexpected 404.html doctype or modal-dialog")
	}
	testkit.AssertBalancedHTML(t, notFound, "404.html")
	for _, want := range []string{"navbar-toggler", "NAV_OK", "SYNTHETIC_GLOBAL_HERO_MARKER", "SYNTHETIC_NOT_FOUND_MARKER", "images/synthetic-hero.svg", "hero-particles particles-js"} {
		if !strings.Contains(notFound, want) {
			t.Fatalf("404.html missing %q", want)
		}
	}
	if !strings.Contains(home, `window.syna.api.register("hero"`) ||
		strings.Contains(home, "SYNTHETIC_NOT_FOUND_MARKER") ||
		strings.Contains(notFound, "SYNTHETIC_HOME_MARKER") {
		t.Fatal("unexpected hero registration or marker leakage between home and 404")
	}
	if cssFiles, _ := filepath.Glob(filepath.Join(pub, "style*.css")); len(cssFiles) == 0 {
		t.Fatal("expected style*.css in public/")
	}

	if generatedTerms {
		for _, tc := range []struct{ rel, wantTitle string }{
			{"categories/synthetic/index.html", "Synthetic \u00b7 Synthetic Syna"},
			{"tags/release/index.html", "Release \u00b7 Synthetic Syna"},
		} {
			fullPath := filepath.Join(pub, filepath.FromSlash(tc.rel))
			if _, err := os.Stat(fullPath); err != nil {
				t.Fatalf("missing term page %s: %v", tc.rel, err)
			}
			termHTML := testkit.ReadPublicFile(t, pub, tc.rel)
			testkit.AssertBalancedHTML(t, termHTML, tc.rel)
			dom := testkit.ParseHTML(termHTML)
			if got := strings.TrimSpace(dom.FindOne(testkit.Query{Tag: "title"}).Text()); got != tc.wantTitle {
				t.Fatalf("%s title = %q, want %q", tc.rel, got, tc.wantTitle)
			}
			body := dom.FindOne(testkit.Query{Tag: "body"})
			if body == nil || !body.HasClass("bg-secondary") || body.FindOne(testkit.Query{Tag: "div", ID: "react"}) != nil ||
				body.FindOne(testkit.Query{Tag: "div", ID: "syna-react-root"}) == nil ||
				!strings.Contains(termHTML, "NAV_OK") || strings.Contains(termHTML, "SYNTHETIC_HOME_MARKER") {
				t.Fatalf("unexpected term page %s structure", tc.rel)
			}
		}
	}

	if err := filepath.WalkDir(pub, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".html" {
			return err
		}
		b, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(b), "<no value>") {
			t.Errorf("%s contains literal <no value>", path)
		}
		return nil
	}); err != nil {
		t.Fatalf("walk smoke output: %v", err)
	}
}

func TestFullTheme(t *testing.T) {
	t.Parallel()
	runFullThemeSmoke(t, false)
}

func TestGeneratedTermAnd404WithoutFile(t *testing.T) {
	t.Parallel()
	runFullThemeSmoke(t, true)
}

func TestExampleSiteDefaultConfigBaseURLAndCleanBuild(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	cfgBytes, err := os.ReadFile(filepath.Join(root, "exampleSite", "config.toml"))
	if err != nil {
		t.Fatalf("read exampleSite/config.toml: %v", err)
	}
	cfg := string(cfgBytes)
	if !regexp.MustCompile(`(?m)^\s*baseURL\s*=\s*"https://example\.org/"`).MatchString(cfg) {
		t.Fatalf("exampleSite/config.toml must set baseURL = \"https://example.org/\"")
	}
	if regexp.MustCompile(`(?mi)^\s*baseurl\s*=\s*"/"`).MatchString(cfg) {
		t.Fatalf("exampleSite/config.toml must not set baseurl = \"/\"")
	}
	if strings.Contains(cfg, "taxonomyTerm") {
		t.Fatalf("exampleSite/config.toml must not contain deprecated taxonomyTerm")
	}
	if regexp.MustCompile(`(?m)^\s*enableGitInfo\s*=\s*true\b`).MatchString(cfg) {
		t.Fatalf("exampleSite/config.toml must not set enableGitInfo = true")
	}
	devCfgBytes, err := os.ReadFile(filepath.Join(root, "exampleSite", "config-dev.toml"))
	if err != nil {
		t.Fatalf("read exampleSite/config-dev.toml: %v", err)
	}
	devCfg := string(devCfgBytes)
	if !regexp.MustCompile(`(?m)^\s*baseURL\s*=\s*"https://example\.org/"`).MatchString(devCfg) {
		t.Fatalf("exampleSite/config-dev.toml must set baseURL = \"https://example.org/\"")
	}
	if regexp.MustCompile(`(?mi)^\s*baseurl\s*=\s*"/"`).MatchString(devCfg) {
		t.Fatalf("exampleSite/config-dev.toml must not set baseurl = \"/\"")
	}
	if regexp.MustCompile(`(?mi)^\s*relativeURLs\s*=\s*true\b`).MatchString(devCfg) {
		t.Fatalf("exampleSite/config-dev.toml must not set RelativeURLs = true")
	}
	if regexp.MustCompile(`(?mi)^\s*canonifyURLs\s*=\s*true\b`).MatchString(devCfg) {
		t.Fatalf("exampleSite/config-dev.toml must not set CanonifyURLs = true")
	}
	if regexp.MustCompile(`(?m)^\s*enableGitInfo\s*=\s*true\b`).MatchString(devCfg) {
		t.Fatalf("exampleSite/config-dev.toml must not set enableGitInfo = true")
	}

	pubDir, srv, err := testkit.BuildOfflineExampleSiteOpts(t.TempDir(), root, testkit.ExampleSiteOptions{
		ConfigFile:  "config.toml",
		KeepBaseURL: true,
	})
	if err != nil {
		t.Fatalf("exampleSite config.toml build failed: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	indexHTML := testkit.ReadPublicFile(t, pubDir, "index.html")
	testkit.AssertBalancedHTML(t, indexHTML, "exampleSite/index.html")
	dom := testkit.ParseHTML(indexHTML)
	ogURL := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"property": "og:url"}})
	if ogURL == nil || ogURL.Attr("content") != "https://example.org/" {
		t.Fatalf("expected <meta property=\"og:url\" content=\"https://example.org/\">, got %+v", ogURL)
	}

	blogHTML := testkit.ReadPublicFile(t, pubDir, "blog/index.html")
	testkit.AssertBalancedHTML(t, blogHTML, "exampleSite/blog/index.html")
	if !strings.Contains(blogHTML, "Composing Modular Pages with Fragments") {
		t.Fatal("exampleSite/blog/index.html missing expected blog article")
	}

	listHTML := testkit.ReadPublicFile(t, pubDir, "fragments/list/index.html")
	testkit.AssertBalancedHTML(t, listHTML, "exampleSite/fragments/list/index.html")
	for _, want := range []string{
		"Composing Modular Pages with Fragments",
		"Architecture",
		"2026",
		"card w-100 bg-light",
		`id="list-collapsible"`,
	} {
		if !strings.Contains(listHTML, want) {
			t.Fatalf("exampleSite/fragments/list/index.html missing %q", want)
		}
	}

	// Verify every discovered fragment (except navigation alias) has a rendered demo page in exampleSite.
	for _, frag := range testkit.DiscoverFragments(t) {
		if frag == "navigation" {
			continue
		}
		rel := filepath.Join("fragments", frag, "index.html")
		if _, statErr := os.Stat(filepath.Join(pubDir, rel)); statErr != nil {
			t.Errorf("exampleSite missing rendered demo page %s for fragment %q: %v", filepath.ToSlash(rel), frag, statErr)
		}
	}

	// Walk every generated HTML file in exampleSite and assert balanced HTML + zero bad template artifacts.
	htmlCount := 0
	if walkErr := filepath.WalkDir(pubDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".html" {
			return err
		}
		htmlCount++
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		rel, _ := filepath.Rel(pubDir, path)
		label := "exampleSite/" + filepath.ToSlash(rel)
		testkit.AssertBalancedHTML(t, string(raw), label)
		testkit.AssertNoBadArtifacts(t, string(raw), label)
		return nil
	}); walkErr != nil {
		t.Fatalf("walk exampleSite output: %v", walkErr)
	}
	if htmlCount < 30 {
		t.Fatalf("expected >= 30 generated HTML pages in exampleSite, got %d", htmlCount)
	}
}
