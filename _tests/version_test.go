package tests

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var (
	reSemverWithV  = regexp.MustCompile(`^v\d+\.\d+\.\d+`)
	reTomlVersion  = regexp.MustCompile(`(?m)^\s*version\s*=\s*"([^"]+)"`)
	reSeedVersion  = regexp.MustCompile(`(?m)^\s*version:\s*['"]?([^'"\s]+)['"]?`)
	reHardcodedVer = regexp.MustCompile(`theme-version"\s+content="v?\d+\.`)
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
