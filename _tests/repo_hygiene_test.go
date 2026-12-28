package tests

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
	deprecatedAPIs := []struct {
		re  *regexp.Regexp
		msg string
	}{
		{regexp.MustCompile(`\.Site\.Author\b`), "deprecated .Site.Author"},
		{regexp.MustCompile(`\.Site\.Social\b`), "deprecated .Site.Social"},
		{regexp.MustCompile(`\.Site\.IsMultiLingual\b`), "deprecated .Site.IsMultiLingual"},
		{regexp.MustCompile(`\bgetJSON\b`), "removed getJSON"},
		{regexp.MustCompile(`\bgetCSV\b`), "removed getCSV"},
		{regexp.MustCompile(`resources\.ToCSS\b`), "deprecated resources.ToCSS"},
		{regexp.MustCompile(`\.Site\.GoogleAnalytics\b`), "deprecated .Site.GoogleAnalytics"},
		{regexp.MustCompile(`\.Site\.DisqusShortname\b`), "deprecated .Site.DisqusShortname"},
	}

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
		if reScratch.MatchString(stripped) {
			t.Errorf("layouts/%s uses soft-deprecated .Scratch; use .Store", rel)
		}
		for _, dep := range deprecatedAPIs {
			if dep.re.MatchString(stripped) {
				t.Errorf("layouts/%s uses %s", rel, dep.msg)
			}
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
			if !d.IsDir() {
				ext := strings.ToLower(filepath.Ext(d.Name()))
				if ext == ".md" || ext == ".yml" || ext == ".yaml" || ext == ".json" || ext == ".toml" || ext == ".html" {
					files = append(files, path)
				}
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

func TestEveryFragmentHasExampleSiteDocsAndDevShowcase(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	fragFiles, err := filepath.Glob(filepath.Join(root, "layouts", "partials", "fragments", "*.html"))
	if err != nil || len(fragFiles) == 0 {
		t.Fatalf("glob fragments: %v (count=%d)", err, len(fragFiles))
	}

	// navigation is a documented alias of section_nav.
	noDocsAllow := map[string]bool{"navigation": true}
	// 404 and config are excluded by devgen; navigation aliases section_nav.
	noDevAllow := map[string]bool{"404": true, "config": true, "navigation": true}

	for _, f := range fragFiles {
		name := strings.TrimSuffix(filepath.Base(f), ".html")
		if !noDocsAllow[name] {
			docsDir := filepath.Join(root, "exampleSite", "content", "fragments", name)
			info, statErr := os.Stat(docsDir)
			if statErr != nil || !info.IsDir() {
				t.Errorf("fragment %q missing exampleSite/content/fragments/%s/ directory", name, name)
			} else {
				_, idxErr := os.Stat(filepath.Join(docsDir, "index.md"))
				_, uidxErr := os.Stat(filepath.Join(docsDir, "_index.md"))
				if idxErr != nil && uidxErr != nil {
					t.Errorf("fragment %q docs dir missing index.md or _index.md", name)
				}
				reDecl := regexp.MustCompile(`(?m)^\s*fragment\s*=\s*"` + regexp.QuoteMeta(name) + `"\s*$`)
				hasDecl := false
				_ = filepath.WalkDir(docsDir, func(p string, d fs.DirEntry, wErr error) error {
					if wErr != nil || d.IsDir() || filepath.Ext(p) != ".md" {
						return wErr
					}
					if b, rErr := os.ReadFile(p); rErr == nil && reDecl.Match(b) {
						hasDecl = true
					}
					return nil
				})
				if !hasDecl {
					t.Errorf("fragment %q docs dir contains no example declaring fragment = %q", name, name)
				}
			}
		}
		if !noDevAllow[name] {
			devDir := filepath.Join(root, "exampleSite", "content", "dev", "colors", "dev-"+name)
			if info, statErr := os.Stat(devDir); statErr != nil || !info.IsDir() {
				t.Errorf("fragment %q missing dev showcase exampleSite/content/dev/colors/dev-%s/", name, name)
			}
		}
	}
}

func TestFragmentCSSWiredConditionally(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	cssFiles, err := filepath.Glob(filepath.Join(root, "assets", "styles", "syna", "*.css"))
	if err != nil || len(cssFiles) == 0 {
		t.Fatalf("glob syna css: %v (count=%d)", err, len(cssFiles))
	}
	allCSS := make(map[string]bool, len(cssFiles))
	for _, f := range cssFiles {
		allCSS["styles/syna/"+filepath.Base(f)] = true
	}

	headBytes, err := os.ReadFile(filepath.Join(root, "layouts", "partials", "head.html"))
	if err != nil {
		t.Fatalf("read head.html: %v", err)
	}
	headStr := string(headBytes)

	baseSet := map[string]bool{
		"styles/syna/helpers.css": true,
		"styles/syna/header.css":  true,
		"styles/syna/table.css":   true,
		"styles/syna/syna.css":    true,
	}
	reBaseBlock := regexp.MustCompile(`(?s)range\s*\(slice\s*("styles/bootstrap/bootstrap\.css".*?)\)`)
	baseMatch := reBaseBlock.FindStringSubmatch(headStr)
	if len(baseMatch) < 2 {
		t.Fatal("could not locate base CSS slice in layouts/partials/head.html")
	}
	reSynaCSS := regexp.MustCompile(`"styles/syna/[a-z0-9-]+\.css"`)
	foundBase := make(map[string]bool)
	for _, m := range reSynaCSS.FindAllString(baseMatch[1], -1) {
		foundBase[strings.Trim(m, `"`)] = true
	}
	for k := range baseSet {
		if !foundBase[k] {
			t.Errorf("base CSS slice in head.html missing %q", k)
		}
	}
	for k := range foundBase {
		if !baseSet[k] {
			t.Errorf("unexpected CSS %q in head.html base bundle slice", k)
		}
	}

	reNeeded := regexp.MustCompile(`\$needed\s*=\s*(?:slice|\$needed\s*\|\s*append)\s*"(styles/syna/[a-z0-9-]+\.css)"`)
	neededSet := make(map[string]bool)
	for _, m := range reNeeded.FindAllStringSubmatch(headStr, -1) {
		neededSet[m[1]] = true
	}

	reEmitBlock := regexp.MustCompile(`(?s)range\s*\(slice\s*("styles/syna/faq\.css".*?)\)\s*-\}\}`)
	emitMatch := reEmitBlock.FindStringSubmatch(headStr)
	if len(emitMatch) < 2 {
		t.Fatal("could not locate ordered fragment CSS emission slice in layouts/partials/head.html")
	}
	emitSet := make(map[string]bool)
	for _, m := range reSynaCSS.FindAllString(emitMatch[1], -1) {
		emitSet[strings.Trim(m, `"`)] = true
	}

	for css := range allCSS {
		if baseSet[css] {
			continue
		}
		if !neededSet[css] {
			t.Errorf("%s is not wired in any $needed conditional branch in head.html", css)
		}
		if !emitSet[css] {
			t.Errorf("%s is missing from the ordered emission slice in head.html", css)
		}
	}
	for css := range neededSet {
		if !allCSS[css] {
			t.Errorf("head.html $needed references nonexistent %s", css)
		}
		if !emitSet[css] {
			t.Errorf("head.html $needed references %s which is missing from ordered emission slice", css)
		}
	}
	for css := range emitSet {
		if !allCSS[css] {
			t.Errorf("head.html ordered emission slice references nonexistent %s", css)
		}
		if !neededSet[css] {
			t.Errorf("head.html ordered emission slice lists %s which is never added to $needed", css)
		}
	}
}

func parseSemverTriple(s string) ([3]int, error) {
	var out [3]int
	core := strings.TrimPrefix(strings.TrimSpace(s), "v")
	if idx := strings.IndexAny(core, "-+"); idx >= 0 {
		core = core[:idx]
	}
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return out, fmt.Errorf("invalid semver %q", s)
	}
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return out, fmt.Errorf("invalid semver %q: %w", s, err)
		}
		out[i] = n
	}
	return out, nil
}

func TestChangelogTopSection(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	verRaw, err := os.ReadFile(filepath.Join(root, "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	verTri, err := parseSemverTriple(string(verRaw))
	if err != nil {
		t.Fatalf("parse VERSION: %v", err)
	}

	clRaw, err := os.ReadFile(filepath.Join(root, "CHANGELOG.md"))
	if err != nil {
		t.Fatalf("read CHANGELOG.md: %v", err)
	}
	lines := strings.Split(string(clRaw), "\n")
	reRel := regexp.MustCompile(`^# (v\d+\.\d+\.\d+)$`)
	var headingIdxs []int
	var headingVers []string
	for i, l := range lines {
		if m := reRel.FindStringSubmatch(strings.TrimRight(l, "\r")); len(m) == 2 {
			headingIdxs = append(headingIdxs, i)
			headingVers = append(headingVers, m[1])
		}
	}
	if len(headingIdxs) < 2 || headingIdxs[0] != 0 {
		t.Fatalf("CHANGELOG.md must start with # v<semver> followed by previous release heading; found %v", headingVers)
	}
	topTri, err := parseSemverTriple(headingVers[0])
	if err != nil {
		t.Fatalf("parse top changelog heading: %v", err)
	}
	if topTri[0] < verTri[0] || (topTri[0] == verTri[0] && topTri[1] < verTri[1]) || (topTri[0] == verTri[0] && topTri[1] == verTri[1] && topTri[2] < verTri[2]) {
		t.Fatalf("CHANGELOG.md top heading %s is older than VERSION %s", headingVers[0], strings.TrimSpace(string(verRaw)))
	}

	topLines := lines[headingIdxs[0]:headingIdxs[1]]
	wantChangesHeading := "## Changes since " + headingVers[1]
	foundChanges := false
	reLink := regexp.MustCompile(`\[(\d+)\]\(https://github\.com/okkur/syna/(?:issues|pull)/(\d+)\)`)
	for i, raw := range topLines {
		l := strings.TrimRight(raw, "\r")
		if l == wantChangesHeading {
			foundChanges = true
		}
		if strings.HasPrefix(l, "- BREAKING:") {
			if i+1 >= len(topLines) || !strings.HasPrefix(strings.TrimRight(topLines[i+1], "\r"), "  - ") {
				t.Errorf("CHANGELOG.md line %d: BREAKING bullet missing indented migration sub-bullet: %s", i+1, l)
			}
		}
		for _, m := range reLink.FindAllStringSubmatch(l, -1) {
			if m[1] != m[2] {
				t.Errorf("CHANGELOG.md line %d: mismatched link label %s vs target %s", i+1, m[1], m[2])
			}
		}
	}
	if !foundChanges {
		t.Errorf("CHANGELOG.md top section missing %q", wantChangesHeading)
	}
}

func TestFragmentTemplateContracts(t *testing.T) {
	t.Parallel()

	fragsDir := filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments")
	entries, err := filepath.Glob(filepath.Join(fragsDir, "*.html"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("glob fragments: %v (count=%d)", err, len(entries))
	}
	reContainer := regexp.MustCompile(`(?s)partial\s+"helpers/container\.html"\s*\(dict\s+(.*?)\)\s*-?\}\}`)
	reHeader := regexp.MustCompile(`(?s)partial\s+"helpers/section-header\.html"\s*\(dict\s+(.*?)\)\s*-?\}\}`)
	reJSAdd := regexp.MustCompile(`(?s)\.(?:page_scratch|Store)\.Add\s+"js"\s*\(dict\s+(.*?)\)\s*-?\}\}`)

	for _, f := range entries {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("read %s: %v", f, err)
		}
		name := filepath.Base(f)
		src := string(raw)
		for _, m := range reContainer.FindAllStringSubmatch(src, -1) {
			args := m[1]
			if strings.Contains(args, `"start" true`) {
				for _, key := range []string{`"id"`, `"Params"`} {
					if !strings.Contains(args, key) {
						t.Errorf("fragments/%s: container.html start call missing %s (args: %s)", name, key, args)
					}
				}
			}
		}
		for _, m := range reHeader.FindAllStringSubmatch(src, -1) {
			args := m[1]
			for _, key := range []string{`"self"`, `"root"`, `"bg"`, `"params"`, `"in_slot"`, `"data"`, `"page_scratch"`} {
				if !strings.Contains(args, key) {
					t.Errorf("fragments/%s: section-header.html call missing %s (args: %s)", name, key, args)
				}
			}
		}
		for _, m := range reJSAdd.FindAllStringSubmatch(src, -1) {
			args := m[1]
			if !strings.Contains(args, `"name"`) {
				t.Errorf("fragments/%s: .Add \"js\" dict missing \"name\" (args: %s)", name, args)
			}
		}
	}
}

func TestNoVendorDirectoriesInTheme(t *testing.T) {
	t.Parallel()
	root := testkit.RepoRoot()
	for _, rel := range []string{"vendor", "node_modules", "exampleSite/node_modules", "exampleSite/public"} {
		if rel == "exampleSite/public" {
			continue // generated by make build
		}
		if info, err := os.Stat(filepath.Join(root, rel)); err == nil && info.IsDir() {
			t.Errorf("unexpected directory %q in repository; keep dependencies out of theme tree", rel)
		}
	}
}

func TestNoGOOSGOARCHTestFilenames(t *testing.T) {
	t.Parallel()
	testsDir := filepath.Join(testkit.RepoRoot(), "_tests")
	rePlat := regexp.MustCompile(`_(?:linux|darwin|windows|freebsd|openbsd|netbsd|amd64|arm64|arm|386)_test\.go$`)
	if err := filepath.WalkDir(testsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if rePlat.MatchString(d.Name()) {
			rel, _ := filepath.Rel(testsDir, p)
			t.Errorf("_tests/%s has a GOOS/GOARCH suffix that Go treats as an implicit build constraint", filepath.ToSlash(rel))
		}
		return nil
	}); err != nil {
		t.Fatalf("walk _tests: %v", err)
	}
}

func TestAssetsJSWiringParity(t *testing.T) {
	t.Parallel()
	root := testkit.RepoRoot()
	jsDir := filepath.Join(root, "assets", "js")
	entries, err := os.ReadDir(jsDir)
	if err != nil {
		t.Fatalf("read assets/js: %v", err)
	}
	var allRefs strings.Builder
	for _, dir := range []string{filepath.Join(root, "layouts"), filepath.Join(root, "assets", "js")} {
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			ext := filepath.Ext(p)
			if ext == ".html" || ext == ".js" || ext == ".jsx" {
				if b, rErr := os.ReadFile(p); rErr == nil {
					allRefs.Write(b)
					allRefs.WriteByte('\n')
				}
			}
			return nil
		})
	}
	haystack := allRefs.String()
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if filepath.Ext(name) != ".js" && filepath.Ext(name) != ".jsx" {
			continue
		}
		base := strings.TrimSuffix(name, filepath.Ext(name))
		if !strings.Contains(haystack, name) && !strings.Contains(haystack, "syna-"+base+".js") && !strings.Contains(haystack, "./"+base) {
			t.Errorf("assets/js/%s appears unreferenced by layouts/ or assets/js/", name)
		}
	}
}

func TestTemplateLintBans(t *testing.T) {
	t.Parallel()
	root := testkit.RepoRoot()
	reComment := regexp.MustCompile(`(?s)\{\{-?\s*/\*.*?\*/\s*-?\}\}`)
	bans := []struct {
		re      *regexp.Regexp
		frags   bool
		message string
	}{
		{regexp.MustCompile(`\bjustify-content-left\b`), false, "invalid Bootstrap class justify-content-left; use justify-content-start"},
		{regexp.MustCompile(`\bfa fa-`), false, "legacy Font Awesome 4 class 'fa fa-'; use 'fas fa-' or inline SVG"},
		{regexp.MustCompile(`\babsLangURL\b`), true, "fragment uses absLangURL; use helpers/url.html or helpers/menu-url.html"},
		{regexp.MustCompile(`safeHTMLAttr\s*\(\s*printf`), false, "unsafe safeHTMLAttr(printf ...); use contextual template attributes"},
	}
	layoutsDir := filepath.Join(root, "layouts")
	if err := filepath.WalkDir(layoutsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".html" {
			return err
		}
		raw, rErr := os.ReadFile(p)
		if rErr != nil {
			return rErr
		}
		stripped := reComment.ReplaceAllString(string(raw), "")
		rel, _ := filepath.Rel(layoutsDir, p)
		rel = filepath.ToSlash(rel)
		isFrag := strings.HasPrefix(rel, "partials/fragments/")
		for _, b := range bans {
			if b.frags && !isFrag {
				continue
			}
			if b.re.MatchString(stripped) {
				t.Errorf("layouts/%s: %s", rel, b.message)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walk layouts: %v", err)
	}

	// Ban raw AllowWarnings: true outside _tests/internal/testkit/
	testsDir := filepath.Join(root, "_tests")
	reAllow := regexp.MustCompile(`AllowWarnings\s*:\s*true`)
	if err := filepath.WalkDir(testsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".go" {
			return err
		}
		rel, _ := filepath.Rel(testsDir, p)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "internal/testkit/") || rel == "repo_hygiene_test.go" {
			return nil
		}
		raw, rErr := os.ReadFile(p)
		if rErr != nil {
			return rErr
		}
		if reAllow.Match(raw) {
			t.Errorf("_tests/%s uses raw AllowWarnings: true; use ExpectedWarnings instead", rel)
		}
		return nil
	}); err != nil {
		t.Fatalf("walk _tests: %v", err)
	}
}

func TestNetlifyMakefileConfigParity(t *testing.T) {
	t.Parallel()
	root := testkit.RepoRoot()
	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		return string(b)
	}
	netlify := read("netlify.toml")
	makefile := read("Makefile")
	if !strings.Contains(netlify, "--config config-dev.toml") || !strings.Contains(makefile, "--config config-dev.toml") {
		t.Error("expected both netlify.toml and Makefile to build with --config config-dev.toml")
	}
	if !strings.Contains(netlify, "DEMO_MODE=true") || !strings.Contains(makefile, "DEMO_MODE=true") {
		t.Error("expected both netlify.toml and Makefile to set DEMO_MODE=true")
	}
	if !strings.Contains(netlify, "--minify") || !strings.Contains(makefile, "--minify") {
		t.Error("expected both netlify.toml and Makefile to pass --minify")
	}
	if _, err := os.Stat(filepath.Join(root, "exampleSite", "config-dev.toml")); err != nil {
		t.Errorf("missing exampleSite/config-dev.toml: %v", err)
	}
}
