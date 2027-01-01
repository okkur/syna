package tests

import (
	"cmp"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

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
		{regexp.MustCompile(`\.Params\.weight\b`), "soft-deprecated .Params.weight; use .Weight or helpers/subitems.html"},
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

func TestFragmentOverviewDescriptions(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	reInsecureHTTP := regexp.MustCompile(`(?i)\bhttp://`)
	reSubtitle := regexp.MustCompile(`(?m)^\s*subtitle\s*=`)
	reBackgroundLight := regexp.MustCompile(`(?m)^\s*background\s*=\s*"light"\s*$`)
	forbiddenSummaryTokens := []string{`](`, `{{`, `**`, "`", `<`}

	for _, name := range testkit.DiscoverFragments(t) {
		if name == "navigation" {
			continue
		}
		path := filepath.Join(root, "exampleSite", "content", "fragments", name, "index.md")
		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("fragment %q read %s: %v", name, path, err)
			continue
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		if reInsecureHTTP.MatchString(text) {
			t.Errorf("fragment %q overview contains insecure http:// URL", name)
		}
		if !strings.HasPrefix(text, "+++\n") {
			t.Errorf("fragment %q overview missing TOML frontmatter opening delimiter", name)
			continue
		}
		fmEnd := strings.Index(text[4:], "\n+++")
		if fmEnd < 0 {
			t.Errorf("fragment %q overview missing TOML frontmatter closing delimiter", name)
			continue
		}
		fm := text[4 : 4+fmEnd]
		body := strings.TrimSpace(text[4+fmEnd+4:])
		if !reBackgroundLight.MatchString(fm) {
			t.Errorf("fragment %q overview frontmatter must set background = \"light\"", name)
		}
		if reSubtitle.MatchString(fm) {
			t.Errorf("fragment %q overview frontmatter must not set subtitle", name)
		}
		summaryPart, detailPart, hasMore := strings.Cut(body, "<!--more-->")
		if !hasMore {
			t.Errorf("fragment %q overview missing <!--more--> separator", name)
			continue
		}
		summary := strings.TrimSpace(summaryPart)
		detail := strings.TrimSpace(detailPart)
		if summary == "" {
			t.Errorf("fragment %q overview summary above <!--more--> is empty", name)
		}
		if detail == "" {
			t.Errorf("fragment %q overview detail below <!--more--> is empty", name)
		}
		if strings.Contains(summary, "\n") {
			t.Errorf("fragment %q overview summary must be a single line, got %q", name, summary)
		}
		if n := utf8.RuneCountInString(summary); n < 80 || n > 155 {
			t.Errorf("fragment %q overview summary rune length = %d, want 80..155 (%q)", name, n, summary)
		}
		if !strings.HasSuffix(summary, ".") {
			t.Errorf("fragment %q overview summary must end with '.', got %q", name, summary)
		}
		for _, tok := range forbiddenSummaryTokens {
			if strings.Contains(summary, tok) {
				t.Errorf("fragment %q overview summary contains forbidden token %q: %q", name, tok, summary)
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
		"styles/syna/modal.css":   true,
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

	reEmitBlock := regexp.MustCompile(`(?s)range\s*\(slice\s*("styles/syna/[a-z0-9-]+\.css".*?)\)\s*-\}\}`)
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
	reJSAdd := regexp.MustCompile(`(?s)(?:\.page_scratch|\$page_scratch|\.Store)\.Add\s+"js"\s*\(slice\s+\(dict\s+(.*?)\)\s*\)\s*-?\}\}`)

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

func TestAssetObjectTemplateContracts(t *testing.T) {
	t.Parallel()

	layoutsDir := filepath.Join(testkit.RepoRoot(), "layouts")
	reComment := regexp.MustCompile(`(?s)\{\{-?\s*/\*.*?\*/\s*-?\}\}`)
	reImgTag := regexp.MustCompile(`(?i)<img\b`)
	reBgImageCSS := regexp.MustCompile(`(?i)\bbackground-image\s*:`)
	reAnyImageCall := regexp.MustCompile(`partial\s+"helpers/image\.html"`)
	reDictImageCall := regexp.MustCompile(`(?s)partial\s+"helpers/image\.html"\s*\(dict\s+([^}]*)\)`)

	totalImageCalls := 0
	sawConsentPreviewHelper := false
	sawCodehostingAvatarHelper := false
	err := filepath.WalkDir(layoutsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".html" {
			return err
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

		if rel == "partials/helpers/consent-preview.html" && reAnyImageCall.MatchString(stripped) {
			sawConsentPreviewHelper = true
		}

		if rel == "partials/helpers/codehosting/resolve-avatar.html" &&
			strings.Contains(stripped, "resources.GetRemote") &&
			strings.Contains(stripped, "helpers/consent-url-info.html") {
			sawCodehostingAvatarHelper = true
		}

		if (strings.HasPrefix(rel, "partials/fragments/") || strings.HasPrefix(rel, "partials/helpers/")) &&
			rel != "partials/helpers/consent-facade.html" &&
			rel != "partials/helpers/codehosting/events-body.html" &&
			reImgTag.MatchString(stripped) && !reAnyImageCall.MatchString(stripped) {
			t.Errorf("layouts/%s renders <img> without calling partial \"helpers/image.html\"", rel)
		}

		if reBgImageCSS.MatchString(stripped) && rel != "partials/helpers/background-asset.html" {
			t.Errorf("layouts/%s emits background-image CSS outside partials/helpers/background-asset.html", rel)
		}

		anyCalls := len(reAnyImageCall.FindAllString(stripped, -1))
		dictMatches := reDictImageCall.FindAllStringSubmatch(stripped, -1)
		if anyCalls != len(dictMatches) {
			t.Errorf("layouts/%s has %d helpers/image.html calls but only %d pass (dict ...); all asset lookups must use the asset-object dict contract", rel, anyCalls, len(dictMatches))
		}
		for _, m := range dictMatches {
			args := m[1]
			if !strings.Contains(args, `"root"`) || !strings.Contains(args, `"asset"`) {
				t.Errorf("layouts/%s: helpers/image.html call must pass both \"root\" and \"asset\" (got args: %s)", rel, args)
			}
		}
		totalImageCalls += anyCalls

		if strings.Contains(stripped, "use_as_background") {
			t.Errorf("layouts/%s still references removed use_as_background; keep [asset] pure foreground and use [background_asset]", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk layouts: %v", err)
	}
	if totalImageCalls < 10 {
		t.Fatalf("expected >= 10 helpers/image.html calls across layouts/, found %d", totalImageCalls)
	}
	if !sawConsentPreviewHelper {
		t.Fatalf("expected partials/helpers/consent-preview.html to exist and call partial \"helpers/image.html\"")
	}
	if !sawCodehostingAvatarHelper {
		t.Fatalf("expected partials/helpers/codehosting/resolve-avatar.html to exist and call resources.GetRemote and helpers/consent-url-info.html")
	}
}

func TestNoVendorDirectoriesInTheme(t *testing.T) {
	t.Parallel()
	root := testkit.RepoRoot()
	for _, rel := range []string{"vendor", "node_modules", "exampleSite/node_modules"} {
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
	if !strings.Contains(netlify, "[context.production]") ||
		!strings.Contains(netlify, "-b") ||
		!strings.Contains(netlify, "${URL") ||
		!strings.Contains(netlify, "${DEPLOY_PRIME_URL") {
		t.Error("expected netlify.toml to override baseURL with -b using ${URL} in [context.production] and ${DEPLOY_PRIME_URL} in [build]")
	}
	if _, err := os.Stat(filepath.Join(root, "exampleSite", "config-dev.toml")); err != nil {
		t.Errorf("missing exampleSite/config-dev.toml: %v", err)
	}
}

func TestTemplateAndAssetContractInvariants(t *testing.T) {
	t.Parallel()
	root := testkit.RepoRoot()
	reGoComment := regexp.MustCompile(`(?s)\{\{-?\s*/\*.*?\*/\s*-?\}\}`)
	reCSSComment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	reJSComment := regexp.MustCompile(`(?s)/\*.*?\*/|//[^\n]*`)

	reTryURLParse := regexp.MustCompile(`try\s*\(\s*urls\.Parse\b`)
	reRawURLParse := regexp.MustCompile(`urls\.Parse\b`)
	reFragFS := regexp.MustCompile(`\b(?:fileExists|readFile)\b`)
	reSubitemsAssign := regexp.MustCompile(`\$([A-Za-z0-9_]+)\s*:?=\s*partial\s+"helpers/subitems\.html"`)
	reSortItems := regexp.MustCompile(`\bsort\s+\$(?:items|subitems)\b`)
	rePNestedMD := regexp.MustCompile(`(?is)<p\b[^>]*>[^<]*\{\{-?[^}]*(?:markdownify|\.Content)`)
	reInlineScript := regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script>`)
	reTopLevelVar := regexp.MustCompile(`(?m)^\s*var\s+[A-Za-z_$]`)
	reDictJSAdd := regexp.MustCompile(`(?:\.page_scratch|\$page_scratch|\.Store)\.Add\s+"js"\s*\(\s*dict\b`)
	reHardcodedDate := regexp.MustCompile(`\bdateFormat\s+"[^"]+"`)
	reHrefHash := regexp.MustCompile(`href="#"`)
	reRawPlainifyAttr := regexp.MustCompile(`(?is)\b(?:alt|title|aria-label)="[^"]*\|[^"]*plainify`)
	reWithPartialAttrName := regexp.MustCompile(`(?i)<[a-z][a-z0-9-]*\b[^>]*\{\{-?\s*with\s*\(\s*partial\b`)
	reQuotedWithPartial := regexp.MustCompile(`(?i)[a-z-]+="\s*\{\{-?\s*with\s*\(\s*partial\b`)
	reCSSOutlinePrimary := regexp.MustCompile(`outline\s*:[^;]*var\(--syna-primary\)`)
	reEagerCondTrim := regexp.MustCompile(`cond\s+\([^)]*printf\s+"%T"[^)]*"string"[^)]*\)\s*\(strings\.TrimSpace\b`)
	reJSClosestBg := regexp.MustCompile(`\.closest\(\s*['"][^'"]*\.bg-(?:primary|secondary|dark|black)`)

	layoutsDir := filepath.Join(root, "layouts")
	if err := filepath.WalkDir(layoutsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".html" {
			return err
		}
		raw, rErr := os.ReadFile(p)
		if rErr != nil {
			return rErr
		}
		stripped := reGoComment.ReplaceAllString(string(raw), "")
		rel, _ := filepath.Rel(layoutsDir, p)
		rel = filepath.ToSlash(rel)
		isFrag := strings.HasPrefix(rel, "partials/fragments/")
		baseName := filepath.Base(rel)

		// 1. No unguarded urls.Parse outside try (...)
		if reRawURLParse.MatchString(stripped) {
			withoutTry := reTryURLParse.ReplaceAllString(stripped, "")
			if reRawURLParse.MatchString(withoutTry) {
				t.Errorf("layouts/%s: unguarded urls.Parse; wrap with try (...) or use helpers/url-label.html", rel)
			}
		}

		// 2. No fileExists/readFile in fragments
		if isFrag && reFragFS.MatchString(stripped) {
			t.Errorf("layouts/%s: fragment uses fileExists/readFile; use helpers/fragment-json.html for multilingual safety", rel)
		}

		// 3. No redundant sort on subitems already ordered by helpers/subitems.html (regardless of variable name)
		if isFrag {
			if reSortItems.MatchString(stripped) {
				t.Errorf("layouts/%s: re-sorts subitems already ordered by helpers/subitems.html", rel)
			}
			for _, m := range reSubitemsAssign.FindAllStringSubmatch(stripped, -1) {
				varName := m[1]
				reSortVar := regexp.MustCompile(`\bsort\s+\$` + regexp.QuoteMeta(varName) + `\b`)
				if reSortVar.MatchString(stripped) {
					t.Errorf("layouts/%s: re-sorts $%s already ordered by helpers/subitems.html", rel, varName)
				}
			}
		}

		// 4. No <p> directly wrapping markdownify or .Content
		if rePNestedMD.MatchString(stripped) {
			t.Errorf("layouts/%s: <p> directly wraps markdownify or .Content (produces invalid nested <p>)", rel)
		}

		// 5. Executable inline <script> blocks must not leak top-level var declarations
		for _, m := range reInlineScript.FindAllStringSubmatch(stripped, -1) {
			attrs := strings.ToLower(m[1])
			body := strings.TrimSpace(m[2])
			if body == "" || strings.Contains(attrs, "src=") || strings.Contains(attrs, "application/ld+json") || strings.Contains(attrs, "text/x-js-template") {
				continue
			}
			// Strip leading/trailing whitespace & check if wrapped in an IIFE
			if reTopLevelVar.MatchString(body) && !(strings.HasPrefix(body, "(function") && strings.HasSuffix(body, ")();")) {
				t.Errorf("layouts/%s: inline <script> declares var outside an IIFE (leaks window globals)", rel)
			}
		}

		// 6. .Add "js" must wrap dict in (slice (dict ...)) for direct-partial safety in Hugo 0.173+
		if reDictJSAdd.MatchString(stripped) {
			t.Errorf("layouts/%s: .Add \"js\" passes bare dict instead of (slice (dict ...))", rel)
		}

		// 7. No dateFormat with hardcoded layout string
		if reHardcodedDate.MatchString(stripped) {
			t.Errorf("layouts/%s: dateFormat uses hardcoded layout string; respect Site.Params.date_format", rel)
		}

		// 8. No href="#" in fragments except dropdown toggles
		if isFrag {
			for _, line := range strings.Split(stripped, "\n") {
				if reHrefHash.MatchString(line) && !strings.Contains(stripped, `data-toggle="dropdown"`) {
					t.Errorf("layouts/%s: contains placeholder href=\"#\" outside dropdown toggle", rel)
					break
				}
			}
			// Also disallow href="#" on non-dropdown-toggle elements even if the file has a dropdown
			if strings.Contains(stripped, `data-toggle="dropdown"`) {
				for _, m := range regexp.MustCompile(`(?is)<a\b[^>]*href="#"[^>]*>`).FindAllString(stripped, -1) {
					if !strings.Contains(m, `data-toggle="dropdown"`) {
						t.Errorf("layouts/%s: non-dropdown anchor uses href=\"#\": %s", rel, m)
					}
				}
			}
		}

		// 9. No raw | plainify inside alt/title/aria-label without markdownify or plain-text.html
		for _, attr := range reRawPlainifyAttr.FindAllString(stripped, -1) {
			if !strings.Contains(attr, "markdownify") && !strings.Contains(attr, "plain-text.html") {
				t.Errorf("layouts/%s: raw | plainify in attribute without markdownify/plain-text.html: %s", rel, attr)
			}
		}

		// 10. No unquoted {{- with (partial ...) }} directly in HTML opening tags (triggers ZgotmplZ)
		for _, m := range reWithPartialAttrName.FindAllString(stripped, -1) {
			if !reQuotedWithPartial.MatchString(m) {
				t.Errorf("layouts/%s: with (partial ...) in HTML opening tag attribute position triggers ZgotmplZ; assign to variable first: %s", rel, m)
			}
		}

		// 11. No eager cond (...) (strings.TrimSpace x) — Hugo evaluates both branches of cond
		if reEagerCondTrim.MatchString(stripped) {
			t.Errorf("layouts/%s: eager cond with strings.TrimSpace crashes on slice/map; use helpers/safe-str.html", rel)
		}

		// 12. Every fragment (except config/navigation) must use container.html or explicitly handle .in_slot
		if isFrag && baseName != "config.html" && baseName != "navigation.html" {
			if !strings.Contains(stripped, "helpers/container.html") && !strings.Contains(stripped, ".in_slot") {
				t.Errorf("layouts/%s: fragment neither uses helpers/container.html nor handles .in_slot", rel)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walk layouts: %v", err)
	}

	// 13. Conditional CSS: no outline: ... var(--syna-primary) in assets/styles/syna/*.css
	synaCSSDir := filepath.Join(root, "assets", "styles", "syna")
	cssEntries, err := os.ReadDir(synaCSSDir)
	if err != nil {
		t.Fatalf("read assets/styles/syna: %v", err)
	}
	var condFragNames []string
	for _, e := range cssEntries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".css" {
			continue
		}
		raw, rErr := os.ReadFile(filepath.Join(synaCSSDir, e.Name()))
		if rErr != nil {
			t.Fatalf("read %s: %v", e.Name(), rErr)
		}
		cleaned := reCSSComment.ReplaceAllString(string(raw), "")
		if reCSSOutlinePrimary.MatchString(cleaned) {
			t.Errorf("assets/styles/syna/%s: uses outline with var(--syna-primary); use var(--syna-focus-ring)", e.Name())
		}
		stem := strings.TrimSuffix(e.Name(), ".css")
		if stem != "syna" && stem != "helpers" && stem != "modal" {
			condFragNames = append(condFragNames, stem)
		}
	}

	// 14. JS: no .closest() matching .bg-primary/.bg-secondary/.bg-dark/.bg-black (matches body.bg-*)
	jsDir := filepath.Join(root, "assets", "js")
	if err := filepath.WalkDir(jsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ext := filepath.Ext(p)
		if ext != ".js" && ext != ".jsx" {
			return nil
		}
		raw, rErr := os.ReadFile(p)
		if rErr != nil {
			return rErr
		}
		cleaned := reJSComment.ReplaceAllString(string(raw), "")
		if reJSClosestBg.MatchString(cleaned) {
			rel, _ := filepath.Rel(root, p)
			t.Errorf("%s: calls .closest() on .bg-* which can leak from <body class=\"bg-...\">", filepath.ToSlash(rel))
		}
		return nil
	}); err != nil {
		t.Fatalf("walk assets/js: %v", err)
	}

	// 15. Conditional CSS isolation: syna.css must not contain fragment-specific rules for conditional stylesheets
	baseCSSRaw, err := os.ReadFile(filepath.Join(synaCSSDir, "syna.css"))
	if err != nil {
		t.Fatalf("read syna.css: %v", err)
	}
	baseCSS := reCSSComment.ReplaceAllString(string(baseCSSRaw), "")
	for _, stem := range condFragNames {
		reLeak := regexp.MustCompile(`(?m)^\.` + regexp.QuoteMeta(stem) + `\s+[^{]*\{`)
		if reLeak.MatchString(baseCSS) {
			t.Errorf("assets/styles/syna/syna.css contains rule prefixed with .%s which has conditional stylesheet %s.css", stem, stem)
		}
	}
}

func TestGitHubWorkflowHygiene(t *testing.T) {
	t.Parallel()

	wfDir := filepath.Join(testkit.RepoRoot(), ".github", "workflows")
	files, err := filepath.Glob(filepath.Join(wfDir, "*.yml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("glob .github/workflows/*.yml: %v (count=%d)", err, len(files))
	}

	deprecatedNode20Actions := []*regexp.Regexp{
		regexp.MustCompile(`\bactions/checkout@v[1-4]\b`),
		regexp.MustCompile(`\bactions/setup-go@v[1-5]\b`),
		regexp.MustCompile(`\bbrowser-actions/setup-chrome@v1\b`),
		regexp.MustCompile(`\bpeaceiris/actions-hugo@v[1-2]\b`),
	}
	rePermissions := regexp.MustCompile(`(?m)^permissions:\s*$`)
	reTimeout := regexp.MustCompile(`(?m)^\s+timeout-minutes:\s*\d+\s*$`)

	for _, f := range files {
		raw, rErr := os.ReadFile(f)
		if rErr != nil {
			t.Fatalf("read %s: %v", f, rErr)
		}
		src := string(raw)
		name := filepath.Base(f)
		for _, dep := range deprecatedNode20Actions {
			if m := dep.FindString(src); m != "" {
				t.Errorf(".github/workflows/%s uses deprecated Node 20 action %q; upgrade to Node 24 major release", name, m)
			}
		}
		if !rePermissions.MatchString(src) {
			t.Errorf(".github/workflows/%s missing top-level permissions block", name)
		}
		if !reTimeout.MatchString(src) {
			t.Errorf(".github/workflows/%s missing job timeout-minutes", name)
		}
	}
}

func TestE2EServerCleanupAndNavigationHygiene(t *testing.T) {
	t.Parallel()

	e2eDir := filepath.Join(testkit.RepoRoot(), "_tests", "e2e")
	files, err := filepath.Glob(filepath.Join(e2eDir, "*_test.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("glob _tests/e2e/*_test.go: %v (count=%d)", err, len(files))
	}

	reDeferStop := regexp.MustCompile(`defer\s+(?:func\s*\(\)\s*\{[^}]*\.Stop\(\)[^}]*\}\(\)|[A-Za-z_][A-Za-z0-9_]*\.Stop\(\))`)
	reHTTPTestSrv := regexp.MustCompile(`([A-Za-z_][A-Za-z0-9_]*)\s*:?=\s*httptest\.New(?:TLS|Unstarted)?Server\(`)
	reRawNavigate := regexp.MustCompile(`SendCmd\(\s*"Page\.navigate"`)

	for _, f := range files {
		raw, rErr := os.ReadFile(f)
		if rErr != nil {
			t.Fatalf("read %s: %v", f, rErr)
		}
		src := string(raw)
		name := filepath.Base(f)

		if m := reDeferStop.FindString(src); m != "" {
			t.Errorf("_tests/e2e/%s uses %q; use t.Cleanup before NewSession so servers stay alive during teardown", name, m)
		}
		seenVars := make(map[string]bool)
		for _, match := range reHTTPTestSrv.FindAllStringSubmatch(src, -1) {
			v := match[1]
			if seenVars[v] {
				continue
			}
			seenVars[v] = true
			reDeferClose := regexp.MustCompile(`\bdefer\s+` + regexp.QuoteMeta(v) + `\.Close\(\)`)
			if m := reDeferClose.FindString(src); m != "" {
				t.Errorf("_tests/e2e/%s uses %q; use t.Cleanup(%s.Close) before NewSession so server stays alive during teardown", name, m, v)
			}
		}
		if reRawNavigate.MatchString(src) {
			t.Errorf("_tests/e2e/%s calls raw SendCmd(\"Page.navigate\", ...); use BrowserSession.Visit / VisitURL instead", name)
		}
	}
}

func TestFragmentShowcaseUniqueWeights(t *testing.T) {
	t.Parallel()

	fragmentsDir := filepath.Join(testkit.RepoRoot(), "exampleSite", "content", "fragments")
	entries, err := os.ReadDir(fragmentsDir)
	if err != nil {
		t.Fatalf("read fragments dir: %v", err)
	}

	reFrontmatter := regexp.MustCompile(`(?s)^\s*\+\+\+\r?\n(.*?)\r?\n\+\+\+`)
	reKV := regexp.MustCompile(`^([A-Za-z0-9_]+)\s*=\s*(.+)$`)

	type fragEntry struct {
		name   string
		weight int
	}

	stripTOMLComment := func(s string) string {
		inQuote := byte(0)
		for i := 0; i < len(s); i++ {
			c := s[i]
			if inQuote != 0 {
				if c == '\\' && inQuote == '"' && i+1 < len(s) {
					i++
					continue
				}
				if c == inQuote {
					inQuote = 0
				}
				continue
			}
			if c == '"' || c == '\'' {
				inQuote = c
			} else if c == '#' {
				return strings.TrimSpace(s[:i])
			}
		}
		return strings.TrimSpace(s)
	}

	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
			continue
		}
		dir := filepath.Join(fragmentsDir, entry.Name())
		subEntries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}

		var candidates [][2]string // [relName, fullPath]
		for _, sub := range subEntries {
			subPath := filepath.Join(dir, sub.Name())
			if !sub.IsDir() {
				if filepath.Ext(sub.Name()) == ".md" && sub.Name() != "_index.md" {
					candidates = append(candidates, [2]string{sub.Name(), subPath})
				}
				continue
			}
			idxPath := filepath.Join(subPath, "index.md")
			if info, statErr := os.Stat(idxPath); statErr == nil && !info.IsDir() {
				candidates = append(candidates, [2]string{sub.Name() + "/index.md", idxPath})
			}
		}

		var active []fragEntry
		byWeight := make(map[int][]string)
		for _, cand := range candidates {
			relName, fullPath := cand[0], cand[1]
			raw, rErr := os.ReadFile(fullPath)
			if rErr != nil {
				t.Fatalf("read %s: %v", fullPath, rErr)
			}
			m := reFrontmatter.FindSubmatch(raw)
			if m == nil {
				continue
			}
			var fragment, slot, weightStr string
			var disabled, hasWeight bool
			for _, line := range strings.Split(string(m[1]), "\n") {
				s := strings.TrimSpace(line)
				if s == "" || strings.HasPrefix(s, "#") {
					continue
				}
				if strings.HasPrefix(s, "[") {
					break
				}
				kv := reKV.FindStringSubmatch(s)
				if kv == nil {
					continue
				}
				key := kv[1]
				val := stripTOMLComment(kv[2])
				unquoted := strings.Trim(val, `"'`)
				switch key {
				case "fragment":
					fragment = unquoted
				case "slot":
					slot = unquoted
				case "disabled":
					disabled = strings.EqualFold(val, "true")
				case "weight":
					weightStr = unquoted
					hasWeight = true
				}
			}
			if disabled || fragment == "" || fragment == "config" || slot != "" {
				continue
			}
			if !hasWeight {
				t.Errorf("fragments/%s/%s: missing top-level weight", entry.Name(), relName)
				continue
			}
			w, convErr := strconv.Atoi(weightStr)
			if convErr != nil {
				t.Errorf("fragments/%s/%s: non-numeric weight %q", entry.Name(), relName, weightStr)
				continue
			}
			active = append(active, fragEntry{name: relName, weight: w})
			byWeight[w] = append(byWeight[w], relName)
		}

		for w, names := range byWeight {
			if len(names) > 1 {
				slices.Sort(names)
				t.Errorf("fragments/%s: duplicate weight %d shared by %v", entry.Name(), w, names)
			}
		}

		slices.SortFunc(active, func(a, b fragEntry) int {
			return cmp.Or(cmp.Compare(a.weight, b.weight), cmp.Compare(a.name, b.name))
		})
		for i := 1; i < len(active); i++ {
			prevIsCode := strings.HasPrefix(filepath.Base(active[i-1].name), "code-")
			curIsCode := strings.HasPrefix(filepath.Base(active[i].name), "code-")
			if prevIsCode && curIsCode {
				t.Errorf("fragments/%s: consecutive code-* sections %s (weight %d) and %s (weight %d)",
					entry.Name(), active[i-1].name, active[i-1].weight, active[i].name, active[i].weight)
			}
		}
	}
}

func TestMarkdownNoInlineSummaryDivider(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	contentDir := filepath.Join(root, "exampleSite", "content")
	reMoreDivider := regexp.MustCompile(`(?i)<!--\s*more\s*-->`)
	reStandaloneMore := regexp.MustCompile(`(?i)^<!--\s*more\s*-->$`)
	reOpenFence := regexp.MustCompile(`^ {0,3}(` + "`" + `{3,}|~{3,})(.*)$`)

	err := filepath.WalkDir(contentDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.ToLower(filepath.Ext(d.Name())) != ".md" {
			return nil
		}
		raw, rErr := os.ReadFile(path)
		if rErr != nil {
			return rErr
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)

		var fenceChar byte
		var fenceLen int
		lines := strings.Split(string(raw), "\n")
		for idx, rawLine := range lines {
			line := strings.TrimRight(rawLine, "\r")
			lineNum := idx + 1

			if fenceChar != 0 {
				if reMoreDivider.MatchString(line) {
					t.Errorf("%s:%d: <!--more--> inside fenced code block still triggers Hugo's manual summary divider", rel, lineNum)
				}
				trimmedLeft := strings.TrimLeft(line, " ")
				leadingSpaces := len(line) - len(trimmedLeft)
				if leadingSpaces <= 3 {
					count := 0
					for count < len(trimmedLeft) && trimmedLeft[count] == fenceChar {
						count++
					}
					if count >= fenceLen && strings.Trim(trimmedLeft[count:], " \t") == "" {
						fenceChar = 0
						fenceLen = 0
					}
				}
				continue
			}

			if m := reOpenFence.FindStringSubmatch(line); m != nil {
				marker := m[1]
				info := m[2]
				if marker[0] != '`' || !strings.ContainsRune(info, '`') {
					fenceChar = marker[0]
					fenceLen = len(marker)
					continue
				}
			}

			if reMoreDivider.MatchString(line) && !reStandaloneMore.MatchString(strings.TrimSpace(line)) {
				t.Errorf("%s:%d: inline <!--more--> triggers Hugo's manual summary divider and splits Markdown; escape inline code as <code>&lt;!&#45;&#45;more&#45;&#45;&gt;</code>", rel, lineNum)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk exampleSite/content: %v", err)
	}
}

func TestDocsHierarchyWeightsAndSidebarSort(t *testing.T) {
	t.Parallel()

	docsDir := filepath.Join(testkit.RepoRoot(), "exampleSite", "content", "docs")
	reFrontmatter := regexp.MustCompile(`(?s)^\s*\+\+\+\r?\n(.*?)\r?\n\+\+\+`)
	reKV := regexp.MustCompile(`^([A-Za-z0-9_]+)\s*=\s*(.+)$`)

	parseTopLevelTOML := func(path string) map[string]string {
		t.Helper()
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		m := reFrontmatter.FindSubmatch(raw)
		if m == nil {
			t.Fatalf("%s: missing TOML frontmatter", path)
		}
		vals := make(map[string]string)
		for _, line := range strings.Split(string(m[1]), "\n") {
			s := strings.TrimSpace(line)
			if s == "" || strings.HasPrefix(s, "#") {
				continue
			}
			if strings.HasPrefix(s, "[") {
				break
			}
			kv := reKV.FindStringSubmatch(s)
			if kv == nil {
				continue
			}
			val := strings.TrimSpace(kv[2])
			if idx := strings.Index(val, "#"); idx >= 0 && !strings.HasPrefix(val, `"`) && !strings.HasPrefix(val, `'`) {
				val = strings.TrimSpace(val[:idx])
			}
			vals[kv[1]] = strings.Trim(val, `"'`)
		}
		return vals
	}

	sidebarVals := parseTopLevelTOML(filepath.Join(docsDir, "_global", "sidebar.md"))
	if got := sidebarVals["sort"]; got != "Weight" {
		t.Errorf("docs/_global/sidebar.md sort = %q, want %q", got, "Weight")
	}
	if got := sidebarVals["sort_order"]; got != "asc" {
		t.Errorf("docs/_global/sidebar.md sort_order = %q, want %q", got, "asc")
	}

	entries, err := os.ReadDir(docsDir)
	if err != nil {
		t.Fatalf("read docs dir: %v", err)
	}

	byWeight := make(map[int][]string)
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), "_") {
			continue
		}
		dir := filepath.Join(docsDir, entry.Name())
		var fmPath string
		for _, candidate := range []string{"index.md", "_index.md"} {
			p := filepath.Join(dir, candidate)
			if info, statErr := os.Stat(p); statErr == nil && !info.IsDir() {
				fmPath = p
				break
			}
		}
		if fmPath == "" {
			t.Errorf("docs/%s: missing index.md or _index.md", entry.Name())
			continue
		}
		vals := parseTopLevelTOML(fmPath)
		weightStr, ok := vals["weight"]
		if !ok || weightStr == "" {
			t.Errorf("docs/%s: missing top-level weight in %s", entry.Name(), filepath.Base(fmPath))
			continue
		}
		w, convErr := strconv.Atoi(weightStr)
		if convErr != nil || w <= 0 {
			t.Errorf("docs/%s: weight = %q, want positive integer", entry.Name(), weightStr)
			continue
		}
		byWeight[w] = append(byWeight[w], entry.Name())
	}

	if len(byWeight) == 0 {
		t.Fatal("expected at least one docs page under exampleSite/content/docs/")
	}
	for w, names := range byWeight {
		if len(names) > 1 {
			slices.Sort(names)
			t.Errorf("docs: duplicate weight %d shared by %v", w, names)
		}
	}
}
