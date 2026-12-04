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
