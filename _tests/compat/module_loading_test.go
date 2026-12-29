package compat

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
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
		"content/_index/nav.md":     "+++\nfragment = 'nav'\nweight = 1\nsearch = true\n[asset]\n  text = 'ModBrand'\n+++\n",
		"content/_index/content.md": "+++\nfragment = 'content'\nweight = 10\n+++\nMODULE_LOADING_MARKER\n",
		"content/_index/faq.md":     "+++\nfragment = 'faq'\nweight = 20\ntitle = 'ModFAQ'\n+++\n",
		"content/_index/faq/q1.md":  "+++\nweight = 10\ntitle = 'ModQ1'\n+++\nModA1\n",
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
	testkit.AssertBalancedHTML(t, indexHTML, "module/index.html")
	testkit.AssertNoBadArtifacts(t, indexHTML, "module/index.html")
	if !strings.Contains(indexHTML, "MODULE_LOADING_MARKER") || !strings.Contains(indexHTML, "ModQ1") {
		t.Fatal("index.html missing MODULE_LOADING_MARKER or ModQ1")
	}
	wantMeta := fmt.Sprintf(`<meta name="theme-version" content="%s">`, expectedVersion)
	if !strings.Contains(indexHTML, wantMeta) {
		t.Fatalf("index.html missing %q", wantMeta)
	}
	if cssFiles, _ := filepath.Glob(filepath.Join(pubDir, "style*.css")); len(cssFiles) == 0 {
		t.Fatal("expected style*.css in public/")
	}
	for _, glob := range []string{
		filepath.Join(pubDir, "styles", "syna", "faq*.css"),
		filepath.Join(pubDir, "styles", "syna", "search*.css"),
		filepath.Join(pubDir, "scripts", "syna-main*.js"),
		filepath.Join(pubDir, "scripts", "syna-collapse*.js"),
		filepath.Join(pubDir, "scripts", "syna-search*.js"),
	} {
		if matches, _ := filepath.Glob(glob); len(matches) == 0 {
			t.Fatalf("expected module asset matching %s", glob)
		}
	}
	if _, err := os.Stat(filepath.Join(pubDir, "fonts", "fa-solid-900.woff2")); err != nil {
		t.Fatalf("expected public/fonts/fa-solid-900.woff2 to be published: %v", err)
	}
	for _, fav := range []string{"favicon.ico", "favicon.png", "favicon.svg"} {
		if _, err := os.Stat(filepath.Join(pubDir, fav)); !os.IsNotExist(err) {
			t.Fatalf("theme unexpectedly published default %s into site public/ (err=%v)", fav, err)
		}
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
		testkit.WithArgs("--printI18nWarnings"),
		testkit.WithEnv(map[string]string{"GOPROXY": "off"}),
	)
	assertThemeLoaded(t, pub, version)
}

func TestLegacyThemesDirLoading(t *testing.T) {
	t.Parallel()
	version := readExpectedThemeVersion(t)
	pub := testkit.BuildSite(t, minimalModuleTestFiles(), testkit.WithArgs("--printI18nWarnings"))
	assertThemeLoaded(t, pub, version)
}

func TestHugoModuleZipArchiveLoading(t *testing.T) {
	t.Parallel()
	root := testkit.RepoRoot()
	version := readExpectedThemeVersion(t)
	modVer := "v0.19.0"
	modPath := "github.com/okkur/syna"
	prefix := modPath + "@" + modVer + "/"

	// Build a minimal local Go module proxy directory containing a zip archive of the theme (excluding _tests/, exampleSite/, .git/).
	proxyDir := t.TempDir()
	verDir := filepath.Join(proxyDir, filepath.FromSlash(modPath), "@v")
	if err := os.MkdirAll(verDir, 0o755); err != nil {
		t.Fatalf("mkdir proxy dir: %v", err)
	}
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	goModBytes, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if rel == ".git" || rel == "_tests" || rel == "exampleSite" || strings.HasPrefix(rel, "exampleSite/") || strings.HasPrefix(rel, "_tests/") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(rel, "_tests/") || strings.HasPrefix(rel, "exampleSite/") {
			return nil
		}
		data, rErr := os.ReadFile(p)
		if rErr != nil {
			return rErr
		}
		fw, cErr := zw.Create(prefix + rel)
		if cErr != nil {
			return cErr
		}
		_, cErr = fw.Write(data)
		return cErr
	}); err != nil {
		t.Fatalf("walk theme for zip: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close module zip: %v", err)
	}
	if err := os.WriteFile(filepath.Join(verDir, modVer+".zip"), zipBuf.Bytes(), 0o644); err != nil {
		t.Fatalf("write zip: %v", err)
	}
	if err := os.WriteFile(filepath.Join(verDir, modVer+".mod"), goModBytes, 0o644); err != nil {
		t.Fatalf("write mod: %v", err)
	}
	if err := os.WriteFile(filepath.Join(verDir, modVer+".info"), []byte(`{"Version":"`+modVer+`","Time":"2026-01-01T00:00:00Z"}`), 0o644); err != nil {
		t.Fatalf("write info: %v", err)
	}
	if err := os.WriteFile(filepath.Join(verDir, "list"), []byte(modVer+"\n"), 0o644); err != nil {
		t.Fatalf("write list: %v", err)
	}

	proxyURL := "file://" + filepath.ToSlash(proxyDir)
	files := minimalModuleTestFiles()
	files["go.mod"] = fmt.Sprintf("module example.test/zip-site\n\ngo 1.23\n\nrequire %s %s\n", modPath, modVer)
	files["hugo.toml"] = "baseURL = \"https://example.test/\"\n" +
		"title = \"Syna Module Zip Test\"\n" +
		"locale = \"en-us\"\n" +
		"defaultContentLanguage = \"en\"\n" +
		"disableKinds = [\"rss\", \"taxonomy\"]\n" +
		"[params.custom]\n" +
		"  favicon = \"favicon.ico\"\n" +
		"[module]\n" +
		"  proxy = \"" + proxyURL + "\"\n" +
		"  [[module.imports]]\n" +
		"    path = \"github.com/okkur/syna\"\n"

	modCache := t.TempDir()
	pub := testkit.BuildSite(
		t,
		files,
		testkit.WithoutTheme(),
		testkit.WithArgs("--printI18nWarnings"),
		testkit.WithEnv(map[string]string{
			"GOPROXY":    proxyURL,
			"GOSUMDB":    "off",
			"GOMODCACHE": modCache,
		}),
	)
	assertThemeLoaded(t, pub, version)
}
