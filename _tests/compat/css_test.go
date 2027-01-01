package compat

import (
	"bytes"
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
	for _, p := range []string{"head.html", "extra/grid-css.html"} {
		testkit.CopyThemePartial(t, siteDir, p)
	}
	helperEntries, err := os.ReadDir(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "helpers"))
	if err != nil {
		t.Fatalf("read helpers dir: %v", err)
	}
	for _, e := range helperEntries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".html") {
			testkit.CopyThemePartial(t, siteDir, "helpers/"+e.Name())
		}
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
	dom := testkit.ParseHTML(html)
	var styleIdx, customIdx = -1, -1
	var hrefs []string
	for _, l := range dom.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		h := l.Attr("href")
		hrefs = append(hrefs, h)
		if strings.HasSuffix(h, "/"+name) || h == name {
			styleIdx = len(hrefs) - 1
		}
		if strings.HasSuffix(h, "/"+customName) || h == customName {
			customIdx = len(hrefs) - 1
		}
	}
	if styleIdx < 0 {
		t.Fatalf("index.html does not reference %s in stylesheets %v", name, hrefs)
	}
	if customIdx < 0 || customIdx <= styleIdx {
		t.Fatalf("index.html must reference %s after %s in stylesheets %v", customName, name, hrefs)
	}
}

func TestCSSProduction(t *testing.T) {
	t.Parallel()
	runIsolatedCSSBuild(t, false)
}

func TestFAQCollapseRulesAreConditional(t *testing.T) {
	t.Parallel()

	pubNoFAQ := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"No FAQ\"\n+++\nBody\n",
	})
	noFAQHTML := testkit.ReadPublicFile(t, pubNoFAQ, "index.html")
	noFAQDOM := testkit.ParseHTML(noFAQHTML)
	for _, condCSS := range testkit.DiscoverConditionalFragmentCSS(t) {
		prefix := "/" + strings.TrimSuffix(condCSS, ".css")
		if strings.Contains(noFAQHTML, prefix) {
			t.Fatalf("content-only page unexpectedly linked conditional stylesheet %s", condCSS)
		}
	}
	var styleHref string
	for _, l := range testkit.MustFindOne(t, noFAQDOM, testkit.Query{Tag: "head"}, "<head>").FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "style") {
			styleHref = strings.TrimPrefix(l.Attr("href"), "/")
		}
	}
	if styleHref == "" {
		t.Fatal("expected style stylesheet link on non-FAQ page")
	}
	styleCSS := testkit.ReadPublicFile(t, pubNoFAQ, styleHref)
	if strings.Contains(styleCSS, ".faq .collapse") {
		t.Fatal("base style.css must not include conditional .faq .collapse rules")
	}

	pubFAQ := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/faq.md":   "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/_index/faq/q1.md": "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
	})
	faqHTML := testkit.ReadPublicFile(t, pubFAQ, "index.html")
	reFAQLink := regexp.MustCompile(`href="/([^"]*faq[^"]*\.css)"`)
	m := reFAQLink.FindStringSubmatch(faqHTML)
	if len(m) < 2 {
		t.Fatalf("expected conditional faq.css link on FAQ page")
	}
	faqCSS := testkit.ReadPublicFile(t, pubFAQ, m[1])
	if !strings.Contains(faqCSS, ".faq .collapse") || !strings.Contains(faqCSS, ".faq .collapse.show") {
		t.Fatal("conditional faq.css missing .faq .collapse / .faq .collapse.show rules")
	}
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

	midCSS := buildDevThemeCSS(t,
		"\n[params.fontawesome]\n  disabled = true\n"+
			"[params.colors]\n"+
			"  primary = \"#0095b6\"\n",
		nil,
	)
	for _, pat := range []string{
		`--syna-on-primary:\s*#000000;`,
		`--syna-primary-code-bg:\s*rgba\(255,\s*255,\s*255,\s*0\.55\);`,
	} {
		if !regexp.MustCompile(pat).MatchString(midCSS) {
			t.Fatalf("missing mid-luminance pattern %s in compiled CSS", pat)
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

func TestFontAwesomeFontsPublishedOnDemand(t *testing.T) {
	t.Parallel()

	baseFiles := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Fonts\"\n+++\n",
	}
	assertFonts := func(t *testing.T, pubDir string, want []string, absent []string) {
		t.Helper()
		for _, f := range want {
			p := filepath.Join(pubDir, "fonts", f)
			if _, err := os.Stat(p); err != nil {
				t.Errorf("expected public/fonts/%s to exist: %v", f, err)
			}
		}
		for _, f := range absent {
			p := filepath.Join(pubDir, "fonts", f)
			if _, err := os.Stat(p); err == nil {
				t.Errorf("did not expect public/fonts/%s to exist", f)
			}
		}
	}
	assertFontBytes := func(t *testing.T, pubDir, name string, want []byte) {
		t.Helper()
		got, err := os.ReadFile(filepath.Join(pubDir, "fonts", name))
		if err != nil {
			t.Fatalf("read public/fonts/%s: %v", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("public/fonts/%s bytes = %q, want %q", name, got, want)
		}
	}

	// 1. Default FA Free publishes all 3 subset font files.
	defPub := testkit.BuildSite(t, baseFiles)
	assertFonts(t, defPub, []string{"fa-brands-400.woff2", "fa-regular-400.woff2", "fa-solid-900.woff2"}, nil)

	// 2. subsets = ["solid"] publishes only fa-solid-900.woff2.
	solidPub := testkit.BuildSite(t, baseFiles,
		testkit.WithExtraConfig("\n[params.fontawesome]\n  subsets = [\"solid\"]\n"),
	)
	assertFonts(t, solidPub, []string{"fa-solid-900.woff2"}, []string{"fa-brands-400.woff2", "fa-regular-400.woff2"})

	// 3. disabled = true publishes none of the theme FA font files.
	disabledPub := testkit.BuildSite(t, baseFiles,
		testkit.WithExtraConfig("\n[params.fontawesome]\n  disabled = true\n"),
	)
	assertFonts(t, disabledPub, nil, []string{"fa-brands-400.woff2", "fa-regular-400.woff2", "fa-solid-900.woff2"})

	// 4. Site override in static/fonts/fa-solid-900.woff2 is preserved and not overwritten by theme assets/.
	staticSentinel := []byte("CUSTOM-STATIC-SOLID-FONT")
	staticOverridePub := testkit.BuildSite(t, baseFiles,
		testkit.WithExtraConfig("\n[params.fontawesome]\n  subsets = [\"solid\"]\n"),
		testkit.WithBinaryFiles(map[string][]byte{
			"static/fonts/fa-solid-900.woff2": staticSentinel,
		}),
	)
	assertFonts(t, staticOverridePub, []string{"fa-solid-900.woff2"}, []string{"fa-brands-400.woff2", "fa-regular-400.woff2"})
	assertFontBytes(t, staticOverridePub, "fa-solid-900.woff2", staticSentinel)

	// 5. Site override in assets/fonts/fa-solid-900.woff2 takes precedence in Hugo's union assets FS.
	assetsSentinel := []byte("CUSTOM-ASSETS-SOLID-FONT")
	assetsOverridePub := testkit.BuildSite(t, baseFiles,
		testkit.WithExtraConfig("\n[params.fontawesome]\n  subsets = [\"solid\"]\n"),
		testkit.WithBinaryFiles(map[string][]byte{
			"assets/fonts/fa-solid-900.woff2": assetsSentinel,
		}),
	)
	assertFonts(t, assetsOverridePub, []string{"fa-solid-900.woff2"}, []string{"fa-brands-400.woff2", "fa-regular-400.woff2"})
	assertFontBytes(t, assetsOverridePub, "fa-solid-900.woff2", assetsSentinel)

	// 6. Custom/Pro subset in assets/fonts/ referenced via ../webfonts/ is published.
	lightSentinel := []byte("CUSTOM-LIGHT-FONT")
	lightFiles := map[string]string{
		"content/_index.md":                     baseFiles["content/_index.md"],
		"content/_index/index.md":               baseFiles["content/_index/index.md"],
		"content/_index/hero.md":                baseFiles["content/_index/hero.md"],
		"assets/styles/fontawesome/light.css":   "@font-face {\n  font-family: 'Font Awesome 5 Pro';\n  src: url('../webfonts/fa-light-300.woff2') format('woff2');\n}\n",
	}
	lightPub := testkit.BuildSite(t, lightFiles,
		testkit.WithExtraConfig("\n[params.fontawesome]\n  subsets = [\"light\"]\n"),
		testkit.WithBinaryFiles(map[string][]byte{
			"assets/fonts/fa-light-300.woff2": lightSentinel,
		}),
	)
	assertFonts(t, lightPub, []string{"fa-light-300.woff2"}, []string{"fa-brands-400.woff2", "fa-regular-400.woff2", "fa-solid-900.woff2"})
	assertFontBytes(t, lightPub, "fa-light-300.woff2", lightSentinel)

	// 7. Subpath baseURL still publishes only the requested subset under public/fonts/.
	subpathPub := testkit.BuildSite(t, baseFiles,
		testkit.WithBaseURL("https://example.test/subpath/"),
		testkit.WithExtraConfig("\n[params.fontawesome]\n  subsets = [\"brands\"]\n"),
	)
	assertFonts(t, subpathPub, []string{"fa-brands-400.woff2"}, []string{"fa-solid-900.woff2", "fa-regular-400.woff2"})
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

func TestCSSIssueRegressionsCodeBlocksFAQAndPricing(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/content.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Code\"\n+++\nInline `x` and block:\n\n```txt\nhi\n```\n",
		"content/_index/faq.md":         "+++\nfragment = \"faq\"\nweight = 20\n+++\n",
		"content/_index/faq/q1.md":      "+++\ntitle = \"Q1\"\nweight = 10\n+++\nA1\n",
		"content/_index/pricing.md":     "+++\nfragment = \"pricing\"\nweight = 30\n+++\n",
		"content/_index/pricing/p1.md":     "+++\ntitle = \"P1\"\nprice = \"$10\"\nweight = 10\n+++\n",
		"content/_index/portfolio.md":      "+++\nfragment = \"portfolio\"\nweight = 40\n+++\n",
		"content/_index/portfolio/i1.md":   "+++\ntitle = \"I1\"\nweight = 10\n+++\n",
		"content/_index/list.md":           "+++\nfragment = \"list\"\nweight = 50\nsection = \"/\"\n+++\n",
	}, testkit.WithArgs("--environment", "development"), testkit.WithEnv(map[string]string{"PATH": ""}), testkit.WithExtraConfig("\n[params.privacy]\n  notice = true\n"))

	styleCSS := testkit.ReadPublicFile(t, pub, "style.css")
	for _, pat := range []string{
		`--syna-code-bg:\s*rgba\(0,\s*0,\s*0,\s*0\.06\)`,
		`--syna-pre-bg:\s*var\(--syna-dark\)`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\s*:is\(\.bg-dark,\s*\.bg-black\)\s*\{[^}]*--syna-pre-bg:\s*var\(--syna-light\)`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\s*\.bg-secondary\s*\{[^}]*--syna-code-bg:\s*var\(--syna-secondary-code-bg\)`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\s*\.bg-primary[^{]*\{[^}]*--syna-code-bg:\s*var\(--syna-primary-code-bg\)`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\.bg-warning[^{]*\{[^}]*--syna-code-color:\s*var\(--syna-on-warning\)`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\s+pre[^{]*\{[^}]*border-radius:\s*0\.375rem[^}]*background-color:\s*var\(--syna-pre-bg\)`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\s+:not\(pre\)\s*>\s*code[^{]*\{[^}]*border-radius:\s*0\.25rem[^}]*padding:\s*0\.15em\s+0\.4em[^}]*box-decoration-break:\s*clone`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\s+a:not\(\.btn\):not\(\.badge\)\s*>\s*code\s*\{[^}]*color:\s*var\(--syna-code-link-color\)[^}]*text-decoration:\s*underline`,
		`(?s):is\(section,\s*\.fragment,\s*\.modal\)\s+:is\(pre\s+code,[^{]*\)\s*\{[^}]*background-color:\s*transparent[^}]*border:\s*0[^}]*border-radius:\s*0[^}]*padding:\s*0`,
		`(?s)@media\s*\(prefers-reduced-motion:\s*reduce\)[^{]*\{[^}]*transition:\s*none`,
		`(?s)@media\s*\(forced-colors:\s*active\)[^{]*\{[^}]*border:\s*1px\s+solid\s+CanvasText`,
	} {
		if !regexp.MustCompile(pat).MatchString(styleCSS) {
			t.Fatalf("style.css missing pattern %s", pat)
		}
	}
	if !regexp.MustCompile(`(?s)\.fragment\.footer\s+h5,\s*\.fragment\.footer\s+\.h5\s*\{[^}]*filter:\s*brightness\(110%\)`).MatchString(styleCSS) {
		t.Fatal("style.css missing .fragment.footer h5, .fragment.footer .h5 brightness(110%) rule")
	}
	if !regexp.MustCompile(`(?s)\.fragment\s+\.fas[^}]*\{[^}]*filter:\s*brightness\(110%\)`).MatchString(styleCSS) {
		t.Fatal("style.css missing FontAwesome icon brightness(110%) rule")
	}
	if !regexp.MustCompile(`(?s)table\s*\{[^}]*font-feature-settings:\s*"tnum"[^}]*font-variant-numeric:\s*tabular-nums`).MatchString(styleCSS) {
		t.Fatal("style.css missing tnum / tabular-nums rule on table")
	}
	for _, pat := range []string{
		`(?s)\.table-responsive\s*\{[^}]*margin-bottom:\s*1rem`,
		`(?s)\.table-responsive\s*\{[^}]*scrollbar-width:\s*thin`,
		`(?s)\.table-responsive\s*\{[^}]*background-attachment:\s*local,\s*local,\s*scroll,\s*scroll`,
		`(?s)\.table-responsive\s*>\s*table\s*\{[^}]*margin-bottom:\s*0`,
		`(?s)code\.syna-code-wrap[^{]*\{[^}]*overflow-wrap:\s*anywhere`,
		`(?s)\.syna-wrap-anywhere[^{]*\{[^}]*overflow-wrap:\s*anywhere`,
	} {
		if !regexp.MustCompile(pat).MatchString(styleCSS) {
			t.Fatalf("style.css missing table overflow pattern %s", pat)
		}
	}
	if !regexp.MustCompile(`(?s)\.fragment\s+img\.rounded-circle\s*\{[^}]*object-fit:\s*cover`).MatchString(styleCSS) {
		t.Fatal("style.css missing .fragment img.rounded-circle object-fit: cover rule")
	}
	if !regexp.MustCompile(`(?s)\.fragment\s+img,\s*\.modal\s+\.content\s+img\s*\{[^}]*max-width:\s*100%`).MatchString(styleCSS) {
		t.Fatal("style.css missing .fragment img, .modal .content img max-width: 100% rule")
	}
	if !regexp.MustCompile(`(?s):where\(\.fragment\s+img\[width\]\[height\],\s*\.modal\s+\.content\s+img\[width\]\[height\]\)\s*\{[^}]*height:\s*auto`).MatchString(styleCSS) {
		t.Fatal("style.css missing :where(.fragment img[width][height], .modal .content img[width][height]) height: auto rule")
	}
	if !regexp.MustCompile(`(?s)\.badge-container\s*\{[^}]*flex-wrap:\s*wrap[^}]*gap:\s*4px\s+8px`).MatchString(styleCSS) {
		t.Fatal("style.css .badge-container missing flex-wrap: wrap and gap: 4px 8px")
	}
	if regexp.MustCompile(`(?s)\.badge-container\s+\.badge\s*\{[^}]*margin-right:`).MatchString(styleCSS) {
		t.Fatal("style.css .badge-container .badge must not set margin-right")
	}
	for _, pat := range []string{
		`(?s)\.content-body,\s*\.fragment\s+:is\(p,\s*li,[^{]*\{[^}]*overflow-wrap:\s*break-word`,
		`(?s)\.items-column\s*\{[^}]*grid-template-columns:\s*minmax\(0,\s*1fr\)`,
		`(?s)\.items-column\s*>\s*\.items-description\s*>\s*div\s*\{[^}]*min-width:\s*0[^}]*max-width:\s*100%`,
		`(?s)\.author-body,\s*\.fragment\.footer\s+\.col-md\s*\{[^}]*min-width:\s*0[^}]*max-width:\s*100%[^}]*overflow-wrap:\s*break-word`,
	} {
		if !regexp.MustCompile(pat).MatchString(styleCSS) {
			t.Fatalf("style.css missing pattern %s", pat)
		}
	}

	faqCSS := testkit.ReadPublicFile(t, pub, "styles/syna/faq.css")
	if !regexp.MustCompile(`(?s)\.faq\s+\.card\s+\.card-header\s*\{[^}]*color:\s*var\(--syna-accent-on-light\)`).MatchString(faqCSS) {
		t.Fatalf("faq.css .card-header missing var(--syna-accent-on-light)")
	}
	if !regexp.MustCompile(`(?s)\.faq\s*\{[^}]*min-width:\s*0[^}]*max-width:\s*100%`).MatchString(faqCSS) {
		t.Fatalf("faq.css .faq missing min-width: 0 and max-width: 100%%")
	}
	if strings.Contains(strings.ToLower(faqCSS), "#00838f") {
		t.Fatalf("faq.css should not hardcode #00838f")
	}
	if regexp.MustCompile(`(?s)\.faq\s+\.card\s+\.card-header\s*\{[^}]*white-space:\s*nowrap`).MatchString(faqCSS) {
		t.Fatalf("faq.css .card-header must not set white-space: nowrap")
	}

	consentCSS := testkit.ReadPublicFile(t, pub, "styles/syna/consent.css")
	if !regexp.MustCompile(`(?s)\.syna-consent-banner__body\s*\{[^}]*min-width:\s*0[^}]*max-width:\s*100%`).MatchString(consentCSS) {
		t.Fatalf("consent.css .syna-consent-banner__body missing min-width: 0 and max-width: 100%%")
	}

	pricingCSS := testkit.ReadPublicFile(t, pub, "styles/syna/pricing.css")
	for _, pat := range []string{
		`(?s)\.pricing-plan\s+\.card\s*\{[^}]*max-width:\s*100%`,
		`(?s)\.pricing-plan\s+\.card\s*\{[^}]*overflow:\s*hidden`,
		`(?s)\.pricing-plan\s+\.card-body\s+\.red\s*\{[^}]*color:\s*color-mix\([^;]*var\(--syna-danger\)[^;]*\)`,
	} {
		if !regexp.MustCompile(pat).MatchString(pricingCSS) {
			t.Fatalf("pricing.css missing pattern %s", pat)
		}
	}

	portfolioCSS := testkit.ReadPublicFile(t, pub, "styles/syna/portfolio.css")
	if !regexp.MustCompile(`(?s)\.portfolio-item\s+\.portfolio-background\s*\{[^}]*object-fit:\s*cover`).MatchString(portfolioCSS) {
		t.Fatal("portfolio.css missing dedicated .portfolio-item .portfolio-background object-fit: cover rule")
	}
	if !regexp.MustCompile(`(?s)\.portfolio-item:not\(\.has-background\)\s+\.portfolio-image\s*\{[^}]*width:\s*auto[^}]*height:\s*auto[^}]*max-width:\s*100%[^}]*max-height:\s*100%[^}]*object-fit:\s*contain`).MatchString(portfolioCSS) {
		t.Fatal("portfolio.css missing contain rule for foreground .portfolio-image")
	}
	if !regexp.MustCompile(`(?s)\.portfolio-item\.image-fit-cover:not\(\.has-background\)\s+\.portfolio-image\s*\{[^}]*object-fit:\s*cover`).MatchString(portfolioCSS) {
		t.Fatal("portfolio.css missing opt-in .image-fit-cover foreground object-fit: cover rule")
	}
	if !regexp.MustCompile(`(?s)\.portfolio-item\.has-image\.has-labels:not\(\.has-background\):not\(\.image-fit-cover\)[^{]*\{[^}]*display:\s*grid`).MatchString(portfolioCSS) {
		t.Fatal("portfolio.css missing CSS Grid flow rule for labeled contained foreground .portfolio-image cards")
	}
	if !regexp.MustCompile(`(?s)\.portfolio-item\.has-background\.has-labels\.has-image[^{]*\{[^}]*display:\s*grid`).MatchString(portfolioCSS) {
		t.Fatal("portfolio.css missing CSS Grid flow rule for labeled .has-background .has-image cards")
	}

	if strings.Contains(styleCSS, ".list-tiled-grid") || strings.Contains(styleCSS, ".list-layout-list") {
		t.Fatal("base style.css must not include conditional list fragment rules")
	}
	listCSS := testkit.ReadPublicFile(t, pub, "styles/syna/list.css")
	for _, want := range []string{
		".list-layout-list > .list-item:not(:last-of-type)",
		"color-mix(in srgb, currentColor 18%, transparent)",
		".title-container + .list-items",
		".list-item-summary",
		"@media (forced-colors: active)",
	} {
		if !strings.Contains(listCSS, want) {
			t.Fatalf("list.css missing %q", want)
		}
	}
}

func TestDefaultPaletteWCAGOnColors(t *testing.T) {
	t.Parallel()

	css := buildDevThemeCSS(t, "\n[params.fontawesome]\n  disabled = true\n", nil)
	for _, pat := range []string{
		`--syna-on-primary:\s*#ffffff;`,
		`--syna-secondary:\s*#5a626a;`,
		`--syna-on-secondary:\s*#ffffff;`,
		`--syna-on-success:\s*#ffffff;`,
		`--syna-on-info:\s*#212529;`,
		`--syna-on-warning:\s*#212529;`,
		`--syna-on-danger:\s*#ffffff;`,
		`--syna-on-light:\s*#212529;`,
		`--syna-on-dark:\s*#ffffff;`,
		`--syna-black:\s*#000000;`,
		`--syna-on-black:\s*#ffffff;`,
		`\.bg-black\s*\{\s*background-color:\s*var\(--syna-black\)\s*!important;`,
		`\.text-on-secondary\s*\{\s*color:\s*var\(--syna-on-secondary\)\s*!important;`,
		`\.text-on-success\s*\{\s*color:\s*var\(--syna-on-success\)\s*!important;`,
		`\.text-on-info\s*\{\s*color:\s*var\(--syna-on-info\)\s*!important;`,
		`\.text-on-warning\s*\{\s*color:\s*var\(--syna-on-warning\)\s*!important;`,
		`\.text-on-danger\s*\{\s*color:\s*var\(--syna-on-danger\)\s*!important;`,
		`(?s)\.fragment\.bg-secondary\s+:is\(a:[^{]+\{\s*color:\s*var\(--syna-on-secondary\);`,
		`--syna-btn-outline-secondary:\s*color-mix\(in srgb,\s*var\(--syna-secondary\)\s*28%,\s*var\(--syna-on-dark\)\);`,
		`--syna-btn-outline-secondary:\s*var\(--syna-on-secondary\);`,
		`--syna-btn-outline-primary:\s*var\(--syna-on-primary\);`,
	} {
		if !regexp.MustCompile(pat).MatchString(css) {
			t.Fatalf("missing WCAG on-color token %s in compiled CSS", pat)
		}
	}
}

func TestFragmentCSSNoBareBodyMatchingBgSelectors(t *testing.T) {
	t.Parallel()

	reComment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	reBareBg := regexp.MustCompile(`^(?:body)?(?:\.bg-[a-z-]+(?:$|\.|\[|\s|:|>)|:(?:is|where)\([^)]*\.bg-[a-z-]+)`)
	reBootstrapBgDesc := regexp.MustCompile(`^(?:body)?(?:\.bg-[a-z-]+\s+|:(?:is|where)\([^)]*\.bg-[a-z-][^)]*\)\s+)`)
	synaCSSDir := filepath.Join(testkit.RepoRoot(), "assets", "styles", "syna")
	entries, err := os.ReadDir(synaCSSDir)
	if err != nil {
		t.Fatalf("read %s: %v", synaCSSDir, err)
	}

	extractSelectors := func(css string) []string {
		cleaned := reComment.ReplaceAllString(css, "")
		var selectors []string
		var buf strings.Builder
		var blockIsAtRule []bool
		var quote byte
		for i := 0; i < len(cleaned); i++ {
			ch := cleaned[i]
			if quote != 0 {
				if ch == '\\' && i+1 < len(cleaned) {
					if len(blockIsAtRule) == 0 || blockIsAtRule[len(blockIsAtRule)-1] {
						buf.WriteByte(ch)
						buf.WriteByte(cleaned[i+1])
					}
					i++
					continue
				}
				if ch == quote {
					quote = 0
				}
				if len(blockIsAtRule) == 0 || blockIsAtRule[len(blockIsAtRule)-1] {
					buf.WriteByte(ch)
				}
				continue
			}
			if ch == '"' || ch == '\'' {
				quote = ch
				if len(blockIsAtRule) == 0 || blockIsAtRule[len(blockIsAtRule)-1] {
					buf.WriteByte(ch)
				}
				continue
			}
			switch ch {
			case '{':
				prelude := strings.TrimSpace(buf.String())
				buf.Reset()
				isAt := strings.HasPrefix(prelude, "@")
				parentIsAt := len(blockIsAtRule) == 0 || blockIsAtRule[len(blockIsAtRule)-1]
				blockIsAtRule = append(blockIsAtRule, isAt)
				if !isAt && parentIsAt && prelude != "" {
					var part strings.Builder
					paren := 0
					for j := 0; j <= len(prelude); j++ {
						if j == len(prelude) || (prelude[j] == ',' && paren == 0) {
							if s := strings.TrimSpace(part.String()); s != "" {
								selectors = append(selectors, s)
							}
							part.Reset()
							continue
						}
						if prelude[j] == '(' {
							paren++
						} else if prelude[j] == ')' && paren > 0 {
							paren--
						}
						part.WriteByte(prelude[j])
					}
				}
			case '}':
				buf.Reset()
				if len(blockIsAtRule) > 0 {
					blockIsAtRule = blockIsAtRule[:len(blockIsAtRule)-1]
				}
			case ';':
				if len(blockIsAtRule) == 0 || blockIsAtRule[len(blockIsAtRule)-1] {
					buf.Reset()
				}
			default:
				if len(blockIsAtRule) == 0 || blockIsAtRule[len(blockIsAtRule)-1] {
					buf.WriteByte(ch)
				}
			}
		}
		return selectors
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".css" {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(synaCSSDir, entry.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", entry.Name(), err)
		}
		for _, sel := range extractSelectors(string(raw)) {
			if reBareBg.MatchString(sel) {
				t.Errorf("assets/styles/syna/%s contains bare body-matching selector %q; scope it to .fragment", entry.Name(), sel)
			}
		}
	}

	btRaw, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "assets", "styles", "bootstrap-theme.css"))
	if err != nil {
		t.Fatalf("read bootstrap-theme.css: %v", err)
	}
	for _, sel := range extractSelectors(string(btRaw)) {
		if reBootstrapBgDesc.MatchString(sel) {
			t.Errorf("assets/styles/bootstrap-theme.css contains bare descendant bg selector %q; scope it to .fragment", sel)
		}
	}

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/search.md":      "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/_index/events.md":      "+++\nfragment = \"events\"\nweight = 20\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
		"content/_index/issues.md":      "+++\nfragment = \"issues\"\nweight = 25\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
		"content/_index/stats.md":       "+++\nfragment = \"stats\"\nweight = 30\nstyle = \"flat\"\n[[metrics]]\n  value = \"1\"\n  label = \"M\"\n+++\n",
		"content/_index/contact.md":     "+++\nfragment = \"contact\"\nweight = 40\n+++\n",
		"content/_index/carousel.md":    "+++\nfragment = \"carousel\"\nweight = 50\n+++\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
	}, testkit.WithArgs("--environment", "development"), testkit.WithEnv(map[string]string{"PATH": ""}))

	compiledChecks := map[string][]string{
		"styles/syna/search.css": {
			".fragment .bg-secondary .search-results-full-container .result .h5:not(:hover):not(:active)",
			".fragment .bg-secondary .search-results-full-container a.result",
			".fragment:is(.bg-dark, .bg-black) .search-results-container .text-secondary",
			".fragment :is(.bg-dark, .bg-black) .search-results-container .text-secondary",
		},
		"styles/syna/codehosting.css": {
			".fragment .bg-secondary .codehosting-event-card",
			".fragment .bg-secondary .codehosting-events__empty",
			".fragment .bg-secondary .codehosting-events__error",
			".fragment .bg-secondary .codehosting-events__stale",
			".fragment .bg-secondary .codehosting-issue-card",
			".fragment .bg-secondary .codehosting-issues__all-link",
			".fragment .bg-secondary .codehosting-issues__stale",
		},
		"styles/syna/stats.css": {
			".fragment .bg-primary .syna-stat-card--link:focus-visible",
			".fragment :is(.bg-dark, .bg-black) .syna-stats--flat .syna-stat__trend--positive",
			".fragment .bg-primary .syna-stats--flat .syna-stat__trend--positive",
			".fragment .bg-secondary .syna-stats--flat .syna-stat__trend--positive",
		},
		"styles/syna/form.css": {
			".fragment .bg-secondary .form-error",
		},
		"styles/syna/carousel.css": {
			".fragment .bg-primary .syna-carousel .carousel-indicators li.active",
		},
	}
	for relPath, wantSubstrs := range compiledChecks {
		css := testkit.ReadPublicFile(t, pub, relPath)
		for _, want := range wantSubstrs {
			if !strings.Contains(css, want) {
				t.Errorf("%s missing scoped selector %q", relPath, want)
			}
		}
		for _, sel := range extractSelectors(css) {
			if reBareBg.MatchString(sel) {
				t.Errorf("%s still contains bare body-matching selector %q", relPath, sel)
			}
		}
	}
}
