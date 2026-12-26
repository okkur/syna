package compat

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func minimalModuleTestFiles() map[string]string {
	return map[string]string{
		"content/_index.md":         "+++\ntitle = 'Module Loading Test'\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = 'content'\nweight = 10\n+++\nMODULE_LOADING_MARKER\n",
	}
}

func readExpectedThemeVersion(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	return strings.TrimSpace(string(b))
}

func assertThemeLoaded(t *testing.T, pubDir, expectedVersion string) {
	t.Helper()
	indexHTML := testkit.ReadPublicFile(t, pubDir, "index.html")
	if !strings.Contains(indexHTML, "MODULE_LOADING_MARKER") {
		t.Fatal("index.html missing MODULE_LOADING_MARKER")
	}
	wantMeta := fmt.Sprintf(`<meta name="theme-version" content="%s">`, expectedVersion)
	if !strings.Contains(indexHTML, wantMeta) {
		t.Fatalf("index.html missing %q", wantMeta)
	}
	if cssFiles, _ := filepath.Glob(filepath.Join(pubDir, "style*.css")); len(cssFiles) == 0 {
		t.Fatal("expected style*.css in public/")
	}
	if _, err := os.Stat(filepath.Join(pubDir, "fonts", "fa-solid-900.woff2")); err != nil {
		t.Fatalf("expected public/fonts/fa-solid-900.woff2 to be published: %v", err)
	}
}

func TestHugoModuleLoading(t *testing.T) {
	t.Parallel()
	version := readExpectedThemeVersion(t)
	files := minimalModuleTestFiles()
	files["go.mod"] = fmt.Sprintf(
		"module example.test/site\n\ngo 1.23\n\nrequire github.com/okkur/syna v0.0.0\n\nreplace github.com/okkur/syna => %q\n",
		testkit.RepoRoot(),
	)
	files["hugo.toml"] = "baseURL = \"https://example.test/\"\n" +
		"title = \"Syna Module Test\"\n" +
		"locale = \"en-us\"\n" +
		"defaultContentLanguage = \"en\"\n" +
		"disableKinds = [\"rss\", \"taxonomy\"]\n" +
		"[params.custom]\n" +
		"  favicon = \"favicon.ico\"\n" +
		"[module]\n" +
		"  [[module.imports]]\n" +
		"    path = \"github.com/okkur/syna\"\n"

	pub := testkit.BuildSite(
		t,
		files,
		testkit.WithoutTheme(),
		testkit.WithEnv(map[string]string{"GOPROXY": "off"}),
	)
	assertThemeLoaded(t, pub, version)
}

func TestLegacyThemesDirLoading(t *testing.T) {
	t.Parallel()
	version := readExpectedThemeVersion(t)
	pub := testkit.BuildSite(t, minimalModuleTestFiles())
	assertThemeLoaded(t, pub, version)
}
