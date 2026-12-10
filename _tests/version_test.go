package tests

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var (
	reSemverWithV     = regexp.MustCompile(`^v\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$`)
	reTomlVersion     = regexp.MustCompile(`(?m)^\s*version\s*=\s*"([^"]+)"`)
	reSeedVersion     = regexp.MustCompile(`(?m)^\s*version:\s*['"]?([^'"\s]+)['"]?`)
	reHardcodedVer    = regexp.MustCompile(`theme-version"\s+content="v?\d+\.`)
	reHugoModuleMin   = regexp.MustCompile(`(?ms)\[module\.hugoVersion\]\s*\n\s*min\s*=\s*"([^"]+)"`)
	reThemeMinVersion = regexp.MustCompile(`(?m)^\s*min_version\s*=\s*"([^"]+)"`)
)

// TestVersionParity ensures VERSION is the single source of truth across configs and templates.
func TestVersionParity(t *testing.T) {
	root := testkit.RepoRoot()

	versionBytes, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	fullVersion := strings.TrimSpace(string(versionBytes))
	if !reSemverWithV.MatchString(fullVersion) {
		t.Fatalf("VERSION = %q, want format matching ^v\\d+\\.\\d+\\.\\d+", fullVersion)
	}
	bareVersion := strings.TrimPrefix(fullVersion, "v")

	for _, rel := range []string{"exampleSite/config.toml", "exampleSite/config-dev.toml"} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		m := reTomlVersion.FindStringSubmatch(string(data))
		if len(m) < 2 {
			t.Fatalf("%s: missing version field", rel)
		}
		if m[1] != bareVersion {
			t.Fatalf("%s: version = %q, want %q", rel, m[1], bareVersion)
		}
	}

	seedData, err := os.ReadFile(filepath.Join(root, ".seed-config.yaml"))
	if err != nil {
		t.Fatalf("read .seed-config.yaml: %v", err)
	}
	seedMatch := reSeedVersion.FindStringSubmatch(string(seedData))
	if len(seedMatch) < 2 {
		t.Fatalf(".seed-config.yaml: missing version field")
	}
	if seedMatch[1] != fullVersion {
		t.Fatalf(".seed-config.yaml: version = %q, want %q", seedMatch[1], fullVersion)
	}

	hugoToml, err := os.ReadFile(filepath.Join(root, "hugo.toml"))
	if err != nil {
		t.Fatalf("read hugo.toml: %v", err)
	}
	hugoStr := string(hugoToml)
	if !strings.Contains(hugoStr, `source = "VERSION"`) || !strings.Contains(hugoStr, `target = "assets/syna-version"`) {
		t.Fatalf("hugo.toml: missing VERSION mount to assets/syna-version")
	}

	headHTML, err := os.ReadFile(filepath.Join(root, "layouts/partials/head.html"))
	if err != nil {
		t.Fatalf("read layouts/partials/head.html: %v", err)
	}
	headStr := string(headHTML)
	if !strings.Contains(headStr, `resources.Get "syna-version"`) {
		t.Fatalf("layouts/partials/head.html: must read version via resources.Get \"syna-version\"")
	}
	if reHardcodedVer.MatchString(headStr) {
		t.Fatalf("layouts/partials/head.html: contains hardcoded theme-version meta content")
	}
}

// TestHugoMinVersionParity ensures hugo.toml, theme.toml, and CI agree on the minimum Hugo version.
func TestHugoMinVersionParity(t *testing.T) {
	root := testkit.RepoRoot()

	hugoToml, err := os.ReadFile(filepath.Join(root, "hugo.toml"))
	if err != nil {
		t.Fatalf("read hugo.toml: %v", err)
	}
	minMatch := reHugoModuleMin.FindStringSubmatch(string(hugoToml))
	if len(minMatch) < 2 {
		t.Fatalf("hugo.toml: missing [module.hugoVersion] min")
	}
	minVersion := minMatch[1]

	themeToml, err := os.ReadFile(filepath.Join(root, "theme.toml"))
	if err != nil {
		t.Fatalf("read theme.toml: %v", err)
	}
	themeMatch := reThemeMinVersion.FindStringSubmatch(string(themeToml))
	if len(themeMatch) < 2 {
		t.Fatalf("theme.toml: missing min_version")
	}
	if themeMatch[1] != minVersion {
		t.Fatalf("theme.toml: min_version = %q, want %q (from hugo.toml)", themeMatch[1], minVersion)
	}

	workflow, err := os.ReadFile(filepath.Join(root, ".github/workflows/e2e.yml"))
	if err != nil {
		t.Fatalf("read .github/workflows/e2e.yml: %v", err)
	}
	if !strings.Contains(string(workflow), `"`+minVersion+`"`) {
		t.Fatalf(".github/workflows/e2e.yml: CI matrix does not test minimum Hugo version %q", minVersion)
	}
}

func TestVersionSemverRegex(t *testing.T) {
	for _, valid := range []string{"v0.17.4", "v1.2.3-rc.1", "v1.2.3+build.1", "v2.0.0-alpha.1+exp.sha"} {
		if !reSemverWithV.MatchString(valid) {
			t.Errorf("reSemverWithV should match %q", valid)
		}
	}
	for _, invalid := range []string{"1.2.3", "v1.2.3foo", "v1.2.3 extra", "v1.2", "v1.2.3-"} {
		if reSemverWithV.MatchString(invalid) {
			t.Errorf("reSemverWithV should not match %q", invalid)
		}
	}
}

func TestNoSoftDeprecatedHugoAPIsInLayouts(t *testing.T) {
	t.Parallel()

	layoutsDir := filepath.Join(testkit.RepoRoot(), "layouts")
	reComment := regexp.MustCompile(`(?s)\{\{/\*.*?\*/\}\}`)
	reLang := regexp.MustCompile(`\.Language\.Lang\b`)
	reScratch := regexp.MustCompile(`\.Scratch\b`)

	err := filepath.WalkDir(layoutsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".html" {
			return nil
		}
		rel, err := filepath.Rel(layoutsDir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		stripped := reComment.ReplaceAllString(string(raw), "")
		if reLang.MatchString(stripped) {
			t.Errorf("layouts/%s uses soft-deprecated .Language.Lang; use .Language.Name", rel)
		}
		isShortcodeHelper := strings.HasPrefix(rel, "shortcodes/") || strings.HasPrefix(rel, "partials/helpers/shortcode-")
		if !isShortcodeHelper && reScratch.MatchString(stripped) {
			t.Errorf("layouts/%s uses soft-deprecated .Scratch; use .Store", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk layouts: %v", err)
	}
}

func copyTreeForTest(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		linfo, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if linfo.Mode()&os.ModeSymlink != 0 {
			linkTarget, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(linkTarget, target)
		}
		if linfo.IsDir() {
			return os.MkdirAll(target, linfo.Mode().Perm())
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, linfo.Mode().Perm())
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			_ = out.Close()
			return err
		}
		return out.Close()
	})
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

	workDir := t.TempDir()
	pubDir := filepath.Join(workDir, "public")
	if err := os.MkdirAll(pubDir, 0o755); err != nil {
		t.Fatal(err)
	}
	srv := testkit.NewLocalServer(pubDir)
	port, err := srv.Start()
	if err != nil {
		t.Fatalf("start mock server: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	siteDir := filepath.Join(workDir, "exampleSite")
	if err := copyTreeForTest(filepath.Join(root, "exampleSite"), siteDir); err != nil {
		t.Fatalf("copy exampleSite: %v", err)
	}

	goModPath := filepath.Join(siteDir, "go.mod")
	goModBytes, err := os.ReadFile(goModPath)
	if err != nil {
		t.Fatalf("read exampleSite/go.mod: %v", err)
	}
	patchedGoMod := strings.Replace(
		string(goModBytes),
		"replace github.com/okkur/syna => ..",
		"replace github.com/okkur/syna => "+`"`+root+`"`,
		1,
	)
	if err := os.WriteFile(goModPath, []byte(patchedGoMod), 0o644); err != nil {
		t.Fatalf("write exampleSite/go.mod: %v", err)
	}

	ghBytes, err := os.ReadFile(filepath.Join(root, "layouts", "partials", "fragments", "repositories_github.html"))
	if err != nil {
		t.Fatal(err)
	}
	ghPatched := strings.ReplaceAll(
		string(ghBytes),
		"https://api.github.com/users/%s/repos",
		"http://127.0.0.1:"+strings.TrimPrefix(strings.TrimPrefix(srv.BaseURL(), "http://127.0.0.1:"), "")+"/__mock__/github/users/%s/repos",
	)
	_ = port
	stripeBytes, err := os.ReadFile(filepath.Join(root, "layouts", "partials", "fragments", "stripe.html"))
	if err != nil {
		t.Fatal(err)
	}
	stripePatched := strings.ReplaceAll(string(stripeBytes), "https://js.stripe.com/v3/", "/__mock__/stripe.js")
	stripePatched = strings.ReplaceAll(stripePatched, "https://js.stripe.com/v3", "/__mock__/stripe.js")

	fragDir := filepath.Join(siteDir, "layouts", "partials", "fragments")
	if err := os.MkdirAll(fragDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fragDir, "repositories_github.html"), []byte(ghPatched), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fragDir, "stripe.html"), []byte(stripePatched), 0o644); err != nil {
		t.Fatal(err)
	}

	overrideCfg := filepath.Join(workDir, "override.toml")
	overrideContent := "enableGitInfo = false\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
	if err := os.WriteFile(overrideCfg, []byte(overrideContent), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
		Args:      []string{"--config", filepath.Join(siteDir, "config.toml") + "," + overrideCfg, "--destination", pubDir},
		ExtraEnv:  map[string]string{"HUGO_DEMO_MODE": "true", "GOPROXY": "off"},
		SkipTheme: true,
	}); err != nil {
		t.Fatalf("exampleSite config.toml build failed: %v", err)
	}

	indexHTML := testkit.ReadPublicFile(t, pubDir, "index.html")
	if !strings.Contains(indexHTML, `<meta property="og:url" content="https://example.org/">`) {
		t.Fatalf("expected og:url https://example.org/ in index.html")
	}
}

func TestDocumentationUsesVanityURLs(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	var files []string
	for _, rel := range []string{"README.md", "CONTRIBUTING.md", "SUPPORT.md", ".seed-config.yaml"} {
		files = append(files, filepath.Join(root, rel))
	}
	for _, dir := range []string{
		filepath.Join(root, ".github", "ISSUE_TEMPLATE"),
		filepath.Join(root, "exampleSite", "content"),
	} {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && (strings.HasSuffix(d.Name(), ".md") || strings.HasSuffix(d.Name(), ".yml") || strings.HasSuffix(d.Name(), ".yaml")) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", dir, err)
		}
	}

	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		if strings.Contains(string(data), "https://github.com/okkur/syna") {
			rel, _ := filepath.Rel(root, f)
			t.Errorf("%s still contains https://github.com/okkur/syna; use syna.okkur.org vanity URL instead", rel)
		}
	}
}
