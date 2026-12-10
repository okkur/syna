package tests

import (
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
