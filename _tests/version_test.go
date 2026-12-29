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
	reMatrix := regexp.MustCompile(`(?m)^\s*hugo-version:\s*\[([^\]]+)\]`)
	mm := reMatrix.FindStringSubmatch(string(workflow))
	if len(mm) < 2 {
		t.Fatalf(".github/workflows/e2e.yml: missing hugo-version matrix array")
	}
	foundMin := false
	for _, item := range strings.Split(mm[1], ",") {
		if strings.Trim(strings.TrimSpace(item), `"'`) == minVersion {
			foundMin = true
			break
		}
	}
	if !foundMin {
		t.Fatalf(".github/workflows/e2e.yml: hugo-version matrix [%s] does not include minimum Hugo version %q", mm[1], minVersion)
	}

	reDocMin := regexp.MustCompile(">=[[:space:]]*`?([0-9]+\\.[0-9]+\\.[0-9]+)")
	for _, rel := range []string{
		"README.md",
		"_tests/README.md",
		"exampleSite/content/_index/overview.md",
		"exampleSite/content/docs/deployment/content.md",
		"exampleSite/content/docs/development/content.md",
		"exampleSite/content/docs/installation/content.md",
	} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		matches := reDocMin.FindAllStringSubmatch(string(data), -1)
		if len(matches) == 0 {
			t.Errorf("%s: missing documented >= <hugo-version>", rel)
			continue
		}
		for _, m := range matches {
			if m[1] != minVersion {
				t.Errorf("%s: documented minimum Hugo version %q != hugo.toml min %q", rel, m[1], minVersion)
			}
		}
	}

	// Dynamically scan all docs markdown files so future docs with Hugo version requirements stay in sync.
	reHugoDocMin := regexp.MustCompile(`(?i)Hugo[^\n]*>=\s*` + "`?" + `([0-9]+\.[0-9]+\.[0-9]+)`)
	for _, docDir := range []string{filepath.Join(root, "docs"), filepath.Join(root, "exampleSite", "content", "docs")} {
		if _, err := os.Stat(docDir); err != nil {
			continue
		}
		if err := filepath.WalkDir(docDir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(p) != ".md" {
				return err
			}
			data, rErr := os.ReadFile(p)
			if rErr != nil {
				return rErr
			}
			rel, _ := filepath.Rel(root, p)
			for _, m := range reHugoDocMin.FindAllStringSubmatch(string(data), -1) {
				if m[1] != minVersion {
					t.Errorf("%s: documented Hugo >= %q != hugo.toml min %q", filepath.ToSlash(rel), m[1], minVersion)
				}
			}
			return nil
		}); err != nil {
			t.Fatalf("walk %s: %v", docDir, err)
		}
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
