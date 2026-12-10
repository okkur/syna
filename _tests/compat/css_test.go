package compat

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func runIsolatedCSSBuild(t *testing.T, development bool) {
	t.Helper()
	siteDir := testkit.NewSiteDir(t)
	for _, p := range []string{"head.html", "helpers/page-title.html", "helpers/color-yiq.html", "extra/grid-css.html"} {
		testkit.CopyThemePartial(t, siteDir, p)
	}
	tokensBytes, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "assets", "styles", "tokens.css"))
	if err != nil {
		t.Fatal(err)
	}
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.toml": "baseURL = \"https://example.invalid/\"\n" +
			"disableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n" +
			"[params.fontawesome]\n  disabled = true\n" +
			"[params.colors]\n  primary = \"#112233\"\n  warning = \"#fdf314\"\n",
		"assets/styles/tokens.css":    string(tokensBytes),
		"assets/styles/custom.css":    ".synthetic { color: var(--syna-primary); }\n",
		"layouts/index.html":          `{{ partial "head.html" . }}`,
		"content/_index.md":           "+++\ntitle = 'Synthetic'\n+++\n",
		"assets/scripts/syna-head.js": "window.synthetic = true;",
	}, nil)

	env := "production"
	if development {
		env = "development"
	}
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
		SkipTheme: true,
		Args:      []string{"--environment", env, "--minify"},
		ExtraEnv:  map[string]string{"PATH": ""},
	}); err != nil {
		t.Fatalf("css build failed: %v", err)
	}

	pub := filepath.Join(siteDir, "public")
	cssFiles, _ := filepath.Glob(filepath.Join(pub, "style*.css"))
	if len(cssFiles) != 1 {
		t.Fatalf("expected 1 style*.css, got %v", cssFiles)
	}
	if maps, _ := filepath.Glob(filepath.Join(pub, "*.map")); len(maps) != 0 {
		t.Fatalf("expected no source maps, got %v", maps)
	}
	name := filepath.Base(cssFiles[0])
	if development {
		if name != "style.css" {
			t.Fatalf("dev CSS name = %q, want style.css", name)
		}
	} else {
		if !regexp.MustCompile(`^style\.min\.[0-9a-f]+\.css$`).MatchString(name) {
			t.Fatalf("prod CSS name = %q", name)
		}
	}
	cssBytes, err := os.ReadFile(cssFiles[0])
	if err != nil {
		t.Fatal(err)
	}
	cssText := string(cssBytes)
	if strings.Contains(cssText, ".synthetic") {
		t.Fatalf("custom.css must not be part of the main style bundle")
	}
	if !regexp.MustCompile(`--syna-primary:\s*(#112233|#123)\b`).MatchString(cssText) ||
		!regexp.MustCompile(`--syna-on-primary:\s*(#ffffff|#fff)\b`).MatchString(cssText) ||
		!regexp.MustCompile(`--syna-on-warning:\s*#212529\b`).MatchString(cssText) {
		t.Fatalf("unexpected compiled CSS tokens")
	}
	var customName string
	if development {
		customName = "custom.css"
	} else {
		customFiles, _ := filepath.Glob(filepath.Join(pub, "custom*.css"))
		if len(customFiles) != 1 || !regexp.MustCompile(`^custom\.min\.[0-9a-f]+\.css$`).MatchString(filepath.Base(customFiles[0])) {
			t.Fatalf("unexpected prod custom CSS files: %v", customFiles)
		}
		customName = filepath.Base(customFiles[0])
	}
	customBytes, err := os.ReadFile(filepath.Join(pub, customName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(customBytes), ".synthetic") {
		t.Fatalf("%s missing .synthetic rule", customName)
	}
	html := testkit.ReadPublicFile(t, pub, "index.html")
	styleIdx, customIdx := strings.Index(html, name), strings.Index(html, customName)
	if styleIdx < 0 {
		t.Fatalf("index.html does not reference %s", name)
	}
	if customIdx < 0 || customIdx < styleIdx {
		t.Fatalf("index.html must reference %s after %s", customName, name)
	}
}

func TestCSSProduction(t *testing.T) {
	t.Parallel()
	runIsolatedCSSBuild(t, false)
}

func TestCSSDevelopment(t *testing.T) {
	t.Parallel()
	runIsolatedCSSBuild(t, true)
}

func buildDevThemeCSS(t *testing.T, extraCfg string, extraFiles map[string]string) string {
	t.Helper()
	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"CSS\"\n+++\n",
	}
	for k, v := range extraFiles {
		files[k] = v
	}
	pub := testkit.BuildSite(
		t,
		files,
		testkit.WithExtraConfig(extraCfg),
		testkit.WithArgs("--environment", "development"),
		testkit.WithEnv(map[string]string{"PATH": ""}),
	)
	return testkit.ReadPublicFile(t, pub, "style.css")
}

func TestColorYIQContrastAndFallbacks(t *testing.T) {
	t.Parallel()

	css := buildDevThemeCSS(t,
		"\n[params.fontawesome]\n  disabled = true\n"+
			"[params.colors]\n"+
			"  primary = \"#fff\"\n"+
			"  secondary = \"#123\"\n"+
			"  success = \"oklch(0.6 0.15 200)\"\n"+
			"  info = \"#000000\"\n"+
			"  on_info = \"#ff00ff\"\n"+
			"  light = \"oklch(0.95 0.01 200)\"\n",
		nil,
	)
	for _, pat := range []string{
		`--syna-on-primary:\s*#212529;`,
		`--syna-on-secondary:\s*#ffffff;`,
		`--syna-on-success:\s*#ffffff;`,
		`--syna-on-info:\s*#ff00ff;`,
		`--syna-on-light:\s*#212529;`,
	} {
		if !regexp.MustCompile(pat).MatchString(css) {
			t.Fatalf("missing pattern %s in compiled CSS", pat)
		}
	}
}

func TestFontAwesomeSubsetsBuiltinStyles(t *testing.T) {
	t.Parallel()

	defaultCSS := buildDevThemeCSS(t, "", nil)
	for _, tok := range []string{"fa-regular-400", "fa-solid-900", "fa-brands-400", ".fa-github"} {
		if !strings.Contains(defaultCSS, tok) {
			t.Fatalf("default CSS missing %q", tok)
		}
	}
	for _, pat := range []string{`\.far\s*\{`, `\.fas\s*\{`, `\.fab\s*\{`} {
		if !regexp.MustCompile(pat).MatchString(defaultCSS) {
			t.Fatalf("default CSS missing %s", pat)
		}
	}

	subsetCSS := buildDevThemeCSS(t, "\n[params.fontawesome]\n  subsets = [\"solid\", \"brands\"]\n", nil)
	for _, tok := range []string{"fa-solid-900", "fa-brands-400", ".fa-github"} {
		if !strings.Contains(subsetCSS, tok) {
			t.Fatalf("subset CSS missing %q", tok)
		}
	}
	if strings.Contains(subsetCSS, "fa-regular-400") || regexp.MustCompile(`\.far\s*\{`).MatchString(subsetCSS) {
		t.Fatal("subset CSS should exclude regular subset")
	}

	emptySubsetCSS := buildDevThemeCSS(t, "\n[params.fontawesome]\n  subsets = []\n", nil)
	for _, tok := range []string{"fa-regular-400", "fa-solid-900", "fa-brands-400"} {
		if !strings.Contains(emptySubsetCSS, tok) {
			t.Fatalf("empty subsets CSS missing %q", tok)
		}
	}
}

func TestFontAwesomeCustomSubsetProAndDisabled(t *testing.T) {
	t.Parallel()

	customCSS := buildDevThemeCSS(t, "\n[params.fontawesome]\n  subsets = [\"solid\", \"brands\"]\n", map[string]string{
		"assets/styles/fontawesome/fontawesome.css": `.fa-custom-subset-only:before { content: "\f000"; }` + "\n",
		"assets/styles/fontawesome/solid.css": "@font-face {\n  font-family: 'Font Awesome 5 Pro';\n  font-style: normal;\n  font-weight: 900;\n" +
			"  src: url('../webfonts/fa-solid-900.woff2') format('woff2');\n}\n.fa, .fas { font-family: 'Font Awesome 5 Pro'; font-weight: 900; }\n",
		"assets/styles/fontawesome/brands.css": "@font-face {\n  font-family: 'Font Awesome 5 Brands';\n  font-style: normal;\n  font-weight: 400;\n" +
			"  src: url('../webfonts/fa-brands-400.woff2') format('woff2');\n}\n.fab { font-family: 'Font Awesome 5 Brands'; font-weight: 400; }\n",
	})
	for _, tok := range []string{".fa-custom-subset-only", "Font Awesome 5 Pro", "fonts/fa-solid-900.woff2", "fonts/fa-brands-400.woff2"} {
		if !strings.Contains(customCSS, tok) {
			t.Fatalf("custom subset CSS missing %q", tok)
		}
	}
	for _, absent := range []string{".fa-github", "fa-regular-400", "../webfonts/"} {
		if strings.Contains(customCSS, absent) {
			t.Fatalf("custom subset CSS unexpectedly contains %q", absent)
		}
	}

	lightCSS := "@font-face {\n  font-family: 'Font Awesome 5 Pro';\n  font-style: normal;\n  font-weight: 300;\n" +
		"  src: url(\"../webfonts/fa-light-300.woff2\") format(\"woff2\");\n}\n.fal { font-family: 'Font Awesome 5 Pro'; font-weight: 300; }\n"
	duotoneCSS := "@font-face {\n  font-family: 'Font Awesome 5 Duotone';\n  font-style: normal;\n  font-weight: 900;\n" +
		"  src: url(\"../webfonts/fa-duotone-900.woff2\") format(\"woff2\");\n}\n.fad { font-family: 'Font Awesome 5 Duotone'; font-weight: 900; }\n"

	proCSS := buildDevThemeCSS(t, "\n[params.fontawesome]\n  pro = true\n", map[string]string{
		"assets/styles/fontawesome/light.css":   lightCSS,
		"assets/styles/fontawesome/duotone.css": duotoneCSS,
	})
	for _, tok := range []string{"fa-regular-400", "fa-solid-900", "fa-brands-400", "fonts/fa-light-300.woff2", "fonts/fa-duotone-900.woff2"} {
		if !strings.Contains(proCSS, tok) {
			t.Fatalf("pro CSS missing %q", tok)
		}
	}
	if strings.Contains(proCSS, "../webfonts/") {
		t.Fatal("pro CSS should normalize ../webfonts/")
	}

	proSubsetCSS := buildDevThemeCSS(t, "\n[params.fontawesome]\n  pro = true\n  subsets = [\"solid\", \"light\"]\n", map[string]string{
		"assets/styles/fontawesome/light.css": lightCSS,
	})
	for _, tok := range []string{"fa-solid-900", "fonts/fa-light-300.woff2"} {
		if !strings.Contains(proSubsetCSS, tok) {
			t.Fatalf("pro subset CSS missing %q", tok)
		}
	}
	for _, absent := range []string{"fa-regular-400", "fa-brands-400", "fa-duotone-900", "../webfonts/"} {
		if strings.Contains(proSubsetCSS, absent) {
			t.Fatalf("pro subset CSS unexpectedly contains %q", absent)
		}
	}

	disabledCSS := buildDevThemeCSS(t, "\n[params.fontawesome]\n  disabled = true\n  subsets = [\"solid\", \"brands\"]\n", nil)
	for _, absent := range []string{"fa-regular-400", "fa-solid-900", "fa-brands-400", ".fa-github"} {
		if strings.Contains(disabledCSS, absent) {
			t.Fatalf("disabled FontAwesome CSS unexpectedly contains %q", absent)
		}
	}
}

func TestCustomThemeColorsCompileIntoCSS(t *testing.T) {
	t.Parallel()

	css := buildDevThemeCSS(t,
		"\n[params.fontawesome]\n  disabled = true\n"+
			"[params.colors]\n  primary = \"#123456\"\n  secondary = \"#654321\"\n",
		nil,
	)
	for _, pat := range []string{
		`--syna-primary:\s*#123456;`,
		`--syna-secondary:\s*#654321;`,
		`--syna-on-primary:\s*#ffffff;`,
		`--syna-on-secondary:\s*#ffffff;`,
		`\.bg-primary\s*\{\s*background-color:\s*var\(--syna-primary\)\s*!important;`,
		`\.bg-secondary\s*\{\s*background-color:\s*var\(--syna-secondary\)\s*!important;`,
	} {
		if !regexp.MustCompile(pat).MatchString(css) {
			t.Fatalf("missing pattern %s", pat)
		}
	}
}

func TestDefaultPaletteWCAGOnColors(t *testing.T) {
	t.Parallel()

	css := buildDevThemeCSS(t, "\n[params.fontawesome]\n  disabled = true\n", nil)
	for _, pat := range []string{
		`--syna-on-primary:\s*#ffffff;`,
		`--syna-on-secondary:\s*#212529;`,
		`--syna-on-success:\s*#ffffff;`,
		`--syna-on-info:\s*#212529;`,
		`--syna-on-warning:\s*#212529;`,
		`--syna-on-danger:\s*#ffffff;`,
		`--syna-on-light:\s*#212529;`,
		`--syna-on-dark:\s*#ffffff;`,
	} {
		if !regexp.MustCompile(pat).MatchString(css) {
			t.Fatalf("missing WCAG on-color token %s in compiled CSS", pat)
		}
	}
}
