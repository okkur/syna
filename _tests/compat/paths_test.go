package compat

import (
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
		!slices.Equal(en, []string{"global-fallback", "global-en"}) {
		t.Fatalf("404 fragments de=%v en=%v", de, en)
	}
}

func TestWindowsBackslashPathsImageFallthroughAndFilter(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.CopyThemePartial(t, siteDir, "helpers/image.html")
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
