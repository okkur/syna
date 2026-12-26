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

func TestNoSoftDeprecatedHugoAPIsInLayouts(t *testing.T) {
	t.Parallel()

	layoutsDir := filepath.Join(testkit.RepoRoot(), "layouts")
	reComment := regexp.MustCompile(`(?s)\{\{-?\s*/\*.*?\*/\s*-?\}\}`)
	reLang := regexp.MustCompile(`\.Language\.Lang\b`)
	reScratch := regexp.MustCompile(`\.Scratch\b`)

	err := filepath.WalkDir(layoutsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		ext := filepath.Ext(path)
		if d.IsDir() || (ext != ".html" && ext != ".json" && ext != ".xml") {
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

	reLegacyGitHubURL := regexp.MustCompile(`(?i)https?://github\.com/okkur/syna`)
	vanityCount := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		text := string(data)
		if reLegacyGitHubURL.MatchString(text) {
			rel, _ := filepath.Rel(root, f)
			t.Errorf("%s still contains legacy github.com/okkur/syna URL; use syna.okkur.org vanity URL instead", rel)
		}
		if strings.Contains(text, "syna.okkur.org") {
			vanityCount++
		}
	}
	if vanityCount == 0 {
		t.Fatalf("expected syna.okkur.org vanity URLs in scanned docs/examples (%d files), found none", len(files))
	}
}

func TestExampleSiteContainsNoZgotmplZ(t *testing.T) {
	t.Parallel()

	pubDir := filepath.Join(testkit.RepoRoot(), "exampleSite", "public")
	if info, err := os.Stat(pubDir); err != nil || !info.IsDir() {
		t.Skip("exampleSite/public not built")
	}

	var checked int
	err := filepath.WalkDir(pubDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".html" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		checked++
		if strings.Contains(strings.ToLower(string(data)), "zgotmplz") {
			rel, _ := filepath.Rel(pubDir, path)
			t.Errorf("exampleSite/public/%s contains ZgotmplZ", filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk exampleSite/public: %v", err)
	}
	if checked == 0 {
		t.Fatal("expected at least one HTML file in exampleSite/public")
	}
}
