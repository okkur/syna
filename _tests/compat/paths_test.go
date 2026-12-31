package compat

import (
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestGlobalFallback(t *testing.T) {
	t.Parallel()

	siteDir := setupLanguageFixture(t, true)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	de := readJSONStrings(t, filepath.Join(siteDir, "public", "de", "page", "index.html"))
	en := readJSONStrings(t, filepath.Join(siteDir, "public", "en", "page", "index.html"))
	if !slices.Equal(de, []string{"local-de", "global-fallback", "global-de"}) ||
		!slices.Equal(en, []string{"local-en", "global-en", "global-fallback"}) {
		t.Fatalf("global fallback de=%v en=%v", de, en)
	}
}

func TestHomeFragmentBundle(t *testing.T) {
	t.Parallel()

	siteDir := setupLanguageFixture(t, false)
	singleTpl, err := os.ReadFile(filepath.Join(siteDir, "layouts", "_default", "single.html"))
	if err != nil {
		t.Fatal(err)
	}
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"layouts/index.html":          string(singleTpl),
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/index.en.md":  "+++\nheadless = true\n+++\n",
		"content/_index/home.md":      "+++\nfragment = \"content\"\nmarker = \"home-de\"\n+++\n",
		"content/_index/home.en.md":   "+++\nfragment = \"content\"\nmarker = \"home-en\"\n+++\n",
	}, nil)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	de := readJSONStrings(t, filepath.Join(siteDir, "public", "de", "index.html"))
	en := readJSONStrings(t, filepath.Join(siteDir, "public", "en", "index.html"))
	if !slices.Equal(de, []string{"home-de"}) || !slices.Equal(en, []string{"home-en"}) {
		t.Fatalf("home fragment bundle de=%v en=%v", de, en)
	}
}

func TestLocalPrecedence(t *testing.T) {
	t.Parallel()

	siteDir := setupLanguageFixture(t, true)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"content/_global/override.md": "+++\nfragment = \"content\"\nmarker = \"global\"\n+++\n",
		"content/page/override.md":    "+++\nfragment = \"content\"\nmarker = \"local\"\n+++\n",
	}, nil)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	de := readJSONStrings(t, filepath.Join(siteDir, "public", "de", "page", "index.html"))
	en := readJSONStrings(t, filepath.Join(siteDir, "public", "en", "page", "index.html"))
	if !slices.Equal(de, []string{"local-de", "local", "global-fallback", "global-de"}) ||
		!slices.Equal(en, []string{"local-en", "local", "global-en", "global-fallback"}) ||
		slices.Contains(de, "global") || slices.Contains(en, "global") {
		t.Fatalf("local precedence de=%v en=%v", de, en)
	}
}

func TestNotFoundFragments(t *testing.T) {
	t.Parallel()

	siteDir := setupLanguageFixture(t, true)
	singleTpl, err := os.ReadFile(filepath.Join(siteDir, "layouts", "_default", "single.html"))
	if err != nil {
		t.Fatal(err)
	}
	tpl404 := strings.ReplaceAll(string(singleTpl), `(dict "root" .`, `(dict "is_404" true "root" .`)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{"layouts/404.html": tpl404}, nil)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	de := readJSONStrings(t, filepath.Join(siteDir, "public", "de", "404.html"))
	en := readJSONStrings(t, filepath.Join(siteDir, "public", "en", "404.html"))
	if !slices.Equal(de, []string{"global-fallback", "global-de"}) ||
		!slices.Equal(en, []string{"global-en", "global-fallback"}) {
		t.Fatalf("404 fragments de=%v en=%v", de, en)
	}
}

func TestWindowsBackslashPathsImageFallthroughAndFilter(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.CopyThemePartial(t, siteDir, "helpers/image.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/safe-str.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/filter-special-pages.html")

	tpl := `{{- $p := site.GetPage "/sec/p1" -}}
{{- $fragRoot := dict "page" $p "file_path" "sec\\p1\\from_frag\\index.md" "page_scratch" $.Store "Site" site -}}
{{- $pageRoot := dict "page" $p "file_path" "sec\\p1\\other" "page_scratch" $.Store "Site" site -}}
{{- $subThis := dict "File" (dict "Dir" "sec\\_index\\portfolio\\" "Path" "sec\\_index\\portfolio\\proj1.md") -}}
{{- $subRoot := dict "page" $p "file_path" "" "page_scratch" $.Store "Site" site -}}
{{- $filtered := partial "helpers/filter-special-pages.html" (dict "page_scratch" $.Store "pages" (slice
  (dict "Name" "keep" "File" (dict "Dir" "sec\\post\\"))
  (dict "Name" "skip-index" "File" (dict "Dir" "sec\\_index\\"))
  (dict "Name" "skip-global" "File" (dict "Dir" "sec\\_global\\"))
)) -}}
frag={{ partial "helpers/image.html" (dict "root" $fragRoot "asset" (dict "image" "shared.png")) }}
page={{ partial "helpers/image.html" (dict "root" $pageRoot "asset" (dict "image" "shared.png")) }}
sub={{ partial "helpers/image.html" (dict "root" $subRoot "this" $subThis "asset" (dict "image" "shot.png")) }}
static={{ partial "helpers/image.html" (dict "root" $pageRoot "asset" (dict "image" "static-only.png")) }}
filtered={{ range $i, $e := $filtered }}{{ if $i }},{{ end }}{{ $e.Name }}{{ end }}`

	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.toml":                         "baseURL = \"https://example.test/\"\ndisableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n",
		"layouts/index.html":                  tpl,
		"layouts/_default/list.html":          "list",
		"layouts/_default/single.html":        "single",
		"content/_index.md":                   "+++\ntitle = \"Home\"\n+++\n",
		"content/sec/_index.md":               "+++\ntitle = \"Sec\"\n+++\n",
		"content/sec/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/sec/_index/portfolio.md":     "+++\nfragment = \"portfolio\"\n+++\n",
		"content/sec/p1/index.md":             "+++\ntitle = \"P1\"\n+++\n",
		"content/sec/p1/from_frag/index.md":   "+++\nfragment = \"content\"\n+++\n",
	}, map[string][]byte{
		"static/images/static-only.png":       testkit.PNG1x1,
		"content/sec/p1/shared.png":           testkit.PNG1x1,
		"content/sec/p1/from_frag/shared.png": testkit.PNG1x1,
		"content/sec/_index/portfolio/shot.png": testkit.PNG1x1,
	})

	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}

	got := testkit.ReadPublicFile(t, filepath.Join(siteDir, "public"), "index.html")
	kv := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(got), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			kv[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	want := map[string]string{
		"frag":     "/sec/p1/from_frag/shared.png",
		"page":     "/sec/p1/shared.png",
		"sub":      "/sec/_index/portfolio/shot.png",
		"static":   "/images/static-only.png",
		"filtered": "keep",
	}
	for k, w := range want {
		if kv[k] != w {
			t.Fatalf("%s = %q, want %q (output:\n%s)", k, kv[k], w, got)
		}
	}
}

func TestExampleSiteFragmentDemosSubpathEmbedNoAmbiguousOrRootRefs(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	files := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Host Home\"\n+++\n",
		"content/about/index.md":        "+++\ntitle = \"Host About\"\n+++\n",
		"content/docs/index.md":         "+++\ntitle = \"Host Docs\"\n+++\n",
		"content/fragments/index.md":    "+++\ntitle = \"Host Fragments\"\n+++\n",
		"content/syna/blog/_index.md":   "+++\ntitle = \"Embedded Blog\"\n+++\n",
	}
	binFiles := map[string][]byte{}

	copyTree := func(srcRel, dstRel string) {
		t.Helper()
		srcDir := filepath.Join(root, srcRel)
		err := filepath.Walk(srcDir, func(p string, info os.FileInfo, walkErr error) error {
			if walkErr != nil || info.IsDir() {
				return walkErr
			}
			rel, _ := filepath.Rel(srcDir, p)
			dst := filepath.ToSlash(filepath.Join(dstRel, rel))
			raw, readErr := os.ReadFile(p)
			if readErr != nil {
				return readErr
			}
			switch strings.ToLower(filepath.Ext(p)) {
			case ".md", ".txt", ".json", ".toml", ".svg":
				files[dst] = string(raw)
			default:
				binFiles[dst] = raw
			}
			return nil
		})
		if err != nil {
			t.Fatalf("copy %s -> %s: %v", srcRel, dstRel, err)
		}
	}

	copyFile := func(srcRel, dstRel string) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(root, srcRel))
		if err != nil {
			t.Fatalf("read %s: %v", srcRel, err)
		}
		files[dstRel] = string(raw)
	}
	copyFile("exampleSite/content/fragments/_index.md", "content/syna/fragments/_index.md")
	copyFile("exampleSite/content/docs/_index.md", "content/syna/docs/_index.md")
	copyFile("exampleSite/layouts/shortcodes/md.html", "layouts/shortcodes/md.html")
	copyFile("exampleSite/layouts/partials/fragments/custom-callout.html", "layouts/partials/fragments/custom-callout.html")

	listSubdirs := func(relDir string) []string {
		t.Helper()
		entries, err := os.ReadDir(filepath.Join(root, relDir))
		if err != nil {
			t.Fatalf("readdir %s: %v", relDir, err)
		}
		var out []string
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), "_") {
				continue
			}
			out = append(out, e.Name())
		}
		slices.Sort(out)
		if len(out) == 0 {
			t.Fatalf("expected subdirectories in %s", relDir)
		}
		return out
	}

	allDemoFrags := listSubdirs("exampleSite/content/fragments")
	allDocs := listSubdirs("exampleSite/content/docs")
	for _, frag := range allDemoFrags {
		copyTree("exampleSite/content/fragments/"+frag, "content/syna/fragments/"+frag)
	}
	for _, doc := range allDocs {
		copyTree("exampleSite/content/docs/"+doc, "content/syna/docs/"+doc)
	}

	backendBytes, err := os.ReadFile(filepath.Join(root, "layouts", "partials", "helpers", "codehosting", "backend.html"))
	if err != nil {
		t.Fatalf("read codehosting/backend.html: %v", err)
	}
	backendOrig := string(backendBytes)
	mockBase := testkit.StartMockHTTPServer(t, http.StatusOK, "application/json", testkit.DefaultMockGitHubReposJSON())
	backendPatched := strings.ReplaceAll(backendOrig, "https://api.github.com", mockBase)
	backendPatched = strings.ReplaceAll(backendPatched, "https://gitlab.com/api/v4", mockBase)
	backendPatched = strings.ReplaceAll(backendPatched, "https://codeberg.org/api/v1", mockBase)
	if backendPatched == backendOrig {
		t.Fatal("failed to patch codehosting API URLs in helpers/codehosting/backend.html")
	}
	files["layouts/partials/helpers/codehosting/backend.html"] = backendPatched

	files["hugo.toml"] = "ignoreLogs = [\"syna-external-media-fetch\"]\n" +
		testkit.BaseConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n", "")
	pub := testkit.BuildSite(t, files, testkit.WithBinaryFiles(binFiles))
	forbiddenHrefs := map[string]bool{
		"/blog": true, "/blog/": true,
		"/about": true, "/about/": true,
		"/docs": true, "/docs/": true,
		"/fragments": true, "/fragments/": true,
	}
	var pagesToCheck []string
	for _, frag := range allDemoFrags {
		pagesToCheck = append(pagesToCheck, "syna/fragments/"+frag+"/index.html")
	}
	for _, doc := range allDocs {
		pagesToCheck = append(pagesToCheck, "syna/docs/"+doc+"/index.html")
	}
	for _, page := range pagesToCheck {
		html := testkit.ReadPublicFile(t, pub, page)
		dom := testkit.ParseHTML(html)
		for _, a := range dom.FindAll(testkit.Query{Tag: "a"}) {
			href := a.Attr("href")
			baseHref, _, _ := strings.Cut(href, "#")
			baseHref, _, _ = strings.Cut(baseHref, "?")
			if forbiddenHrefs[baseHref] ||
				strings.HasPrefix(baseHref, "/blog/") ||
				strings.HasPrefix(baseHref, "/about/") ||
				strings.HasPrefix(baseHref, "/docs/") ||
				strings.HasPrefix(baseHref, "/fragments/") {
				t.Errorf("%s leaked root-relative link href=%q", page, href)
			}
		}
	}

	wantSubpathRefs := []struct {
		page string
		want []string
	}{
		{"syna/docs/global-variables/index.html", []string{"/syna/docs/fragments/#global-fragments"}},
		{"syna/docs/fragments/index.html", []string{"/syna/fragments/"}},
		{"syna/fragments/config/index.html", []string{"/syna/docs/fragments/#global-fragments"}},
		{"syna/fragments/stats/index.html", []string{"/syna/fragments/graph/"}},
		{"syna/fragments/table/index.html", []string{"/syna/fragments/content/#markdown-tables--shortcodes", "/syna/fragments/item/"}},
		{"syna/fragments/contact/index.html", []string{"/syna/docs/events/"}},
		{"syna/fragments/nav/index.html", []string{"/syna/docs/multilingual/"}},
	}
	for _, tc := range wantSubpathRefs {
		html := testkit.ReadPublicFile(t, pub, tc.page)
		for _, w := range tc.want {
			if !strings.Contains(html, w) {
				t.Errorf("%s missing expected subpath ref %q", tc.page, w)
			}
		}
	}
}

func TestRelativeURLsSearchIndexDataAttribute(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                "relativeURLs = true\n" + testkit.BaseConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n", "/"),
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":   "+++\nfragment = \"nav\"\nweight = 10\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/search/index.md":  "+++\nfragment = \"search\"\nweight = 10\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "rel-search/index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	homeNav := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "nav"}, "home nav")
	homeNavSearch := testkit.MustFindOne(t, homeNav, testkit.Query{HasAttrs: []string{"data-rel-index-url"}}, "home nav data-rel-index-url")
	if homeNavSearch.Attr("data-rel-index-url") != "./index.json" {
		t.Fatalf("home nav data-rel-index-url = %q, want ./index.json", homeNavSearch.Attr("data-rel-index-url"))
	}

	searchHTML := testkit.ReadPublicFile(t, pub, "search/index.html")
	testkit.AssertBalancedHTML(t, searchHTML, "rel-search/search/index.html")
	searchDOM := testkit.ParseHTML(searchHTML)
	searchNav := testkit.MustFindOne(t, searchDOM, testkit.Query{Tag: "nav"}, "search page nav")
	if got := testkit.MustFindOne(t, searchNav, testkit.Query{HasAttrs: []string{"data-rel-index-url"}}, "search nav data-rel-index-url").Attr("data-rel-index-url"); got != "../index.json" {
		t.Fatalf("search page nav data-rel-index-url = %q, want ../index.json", got)
	}
	searchSec := testkit.MustFindOne(t, searchDOM, testkit.Query{Tag: "section", ID: "index"}, "search fragment section")
	if got := testkit.MustFindOne(t, searchSec, testkit.Query{HasAttrs: []string{"data-rel-index-url"}}, "search section data-rel-index-url").Attr("data-rel-index-url"); got != "../index.json" {
		t.Fatalf("search section data-rel-index-url = %q, want ../index.json", got)
	}

	var cssCount, scriptCount int
	for _, l := range searchDOM.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		cssCount++
		if !strings.HasPrefix(l.Attr("href"), "../") {
			t.Fatalf("nested /search/ stylesheet href = %q, want ../ prefix", l.Attr("href"))
		}
	}
	for _, s := range searchDOM.FindAll(testkit.Query{Tag: "script"}) {
		if src := s.Attr("src"); src != "" {
			scriptCount++
			if !strings.HasPrefix(src, "../") {
				t.Fatalf("nested /search/ script src = %q, want ../ prefix", src)
			}
		}
	}
	if cssCount == 0 || scriptCount == 0 {
		t.Fatalf("expected positive stylesheet (%d) and script (%d) counts on /search/", cssCount, scriptCount)
	}
}
