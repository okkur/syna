package chrome

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func headStylesheetHrefs(t *testing.T, pubDir, relPage string) []string {
	t.Helper()
	html := testkit.ReadPublicFile(t, pubDir, relPage)
	testkit.AssertBalancedHTML(t, html, relPage)
	dom := testkit.ParseHTML(html)
	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, relPage+" <head>")
	var out []string
	for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
		if l.Attr("rel") == "stylesheet" {
			out = append(out, l.Attr("href"))
		}
	}
	return out
}

func headFragmentCSSHrefs(t *testing.T, pubDir, relPage string) []string {
	t.Helper()
	var out []string
	for _, href := range headStylesheetHrefs(t, pubDir, relPage) {
		if strings.Contains(href, "/styles/syna/") {
			out = append(out, href)
		}
	}
	return out
}

func TestHeadDevAndProdCSSAndMetadata(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	cfg := testkit.BaseConfig(
		"\n[params]\n"+
			"  description = \"SITE_DESC\"\n"+
			"  name = \"Syna Author\"\n"+
			"  [params.style]\n"+
			"    background = \"primary\"\n",
		"",
	)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                      cfg,
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":         "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"CSS\"\n+++\n",
		"content/sticky/index.md":        "+++\ntitle = \"Sticky\"\n+++\n",
		"content/sticky/nav1.md":         "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n[asset]\n  text = \"N1\"\n+++\n",
		"content/sticky/nav2.md":         "+++\nfragment = \"nav\"\nweight = 2\nsticky = true\n[asset]\n  text = \"N2\"\n+++\n",
		"content/sticky/nav_hid.md":      "+++\nfragment = \"nav\"\nweight = 3\nsticky = true\nhide = true\n[asset]\n  text = \"NH\"\n+++\n",
		"content/sticky/nav_dis.md":      "+++\nfragment = \"nav\"\nweight = 4\nsticky = true\ndisabled = true\n[asset]\n  text = \"ND\"\n+++\n",
		"content/sticky/host.md":         "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Host\"\n+++\nBody\n",
		"content/sticky/nav_slotted.md":  "+++\nfragment = \"nav\"\nweight = 5\nsticky = true\nslot = \"host/after-content\"\n[asset]\n  text = \"NS\"\n+++\n",
	}, nil)

	pubDev := filepath.Join(siteDir, "pub-dev")
	if _, err := testkit.RunHugo(
		siteDir,
		[]string{"--environment", "development", "--destination", pubDev},
		map[string]string{"PATH": ""},
	); err != nil {
		t.Fatalf("dev hugo build failed: %v", err)
	}

	devCSS := testkit.ReadPublicFile(t, pubDev, "style.css")
	if matches, _ := filepath.Glob(filepath.Join(pubDev, "*.map")); len(matches) != 0 {
		t.Fatalf("expected no source maps in pub-dev, got %v", matches)
	}
	if !strings.Contains(devCSS, ".scroll-to-top") {
		t.Fatalf("expected .scroll-to-top in dev style.css")
	}
	if !strings.Contains(devCSS, "scroll-padding-top: var(--header-height)") {
		t.Fatalf("expected scroll-padding-top: var(--header-height) in dev style.css")
	}
	if !strings.Contains(devCSS, "scroll-margin-top: 1rem") {
		t.Fatalf("expected scroll-margin-top: 1rem in dev style.css")
	}
	if !strings.Contains(devCSS, ".modal-background") || !strings.Contains(devCSS, ".modal-dialog.lg") {
		t.Fatalf("expected modal.css rules (.modal-background, .modal-dialog.lg) in dev style.css")
	}

	devHTML := testkit.ReadPublicFile(t, pubDev, "index.html")
	devDOM := testkit.ParseHTML(devHTML)
	devHead := testkit.MustFindOne(t, devDOM, testkit.Query{Tag: "head"}, "dev <head>")
	descMeta := testkit.MustFindOne(t, devHead, testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "description"}}, "dev description meta")
	if descMeta.Attr("content") != "SITE_DESC" {
		t.Fatalf("expected <meta name=\"description\" content=\"SITE_DESC\">, got %q", descMeta.Attr("content"))
	}
	devCSSLinks := headStylesheetHrefs(t, pubDev, "index.html")
	if !slices.Contains(devCSSLinks, "/style.css") {
		t.Fatalf("expected dev <head> stylesheet /style.css, got %v", devCSSLinks)
	}
	reHeadJS := regexp.MustCompile(`^/scripts/syna-head\.[0-9a-f]{64}\.js$`)
	var hasSynaScript bool
	var headJSSrc string
	for _, s := range devHead.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Text(), "window.syna") {
			hasSynaScript = true
		}
		if src := s.Attr("src"); reHeadJS.MatchString(src) {
			headJSSrc = src
		}
	}
	if !hasSynaScript {
		t.Fatal("expected <head> <script> initializing window.syna")
	}
	if headJSSrc == "" {
		t.Fatal("expected fingerprinted /scripts/syna-head.<sha256>.js in dev <head>")
	}
	if _, err := os.Stat(filepath.Join(pubDev, filepath.FromSlash(strings.TrimPrefix(headJSSrc, "/")))); err != nil {
		t.Fatalf("linked dev head script %q missing on disk: %v", headJSSrc, err)
	}
	hasGridStyle := false
	for _, st := range devHead.FindAll(testkit.Query{Tag: "style"}) {
		if strings.Contains(st.Text(), ".container-fluid") {
			hasGridStyle = true
		}
		if strings.Contains(st.Text(), "--header-height") {
			t.Fatalf("home page without sticky nav must not emit --header-height: %s", st.Text())
		}
	}
	if !hasGridStyle {
		t.Fatal("expected <head> <style> containing .container-fluid grid CSS")
	}

	// Verify --header-height counts only top-level visible sticky navs (2 * 56px = 112px).
	stickyHead := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pubDev, "sticky/index.html")), testkit.Query{Tag: "head"}, "sticky <head>")
	hasHeaderHeight := false
	for _, st := range stickyHead.FindAll(testkit.Query{Tag: "style"}) {
		if strings.Contains(st.Text(), "--header-height: 112px;") {
			hasHeaderHeight = true
			break
		}
	}
	if !hasHeaderHeight {
		t.Fatal("sticky page with 2 active top-level sticky navs (plus hidden/disabled/slotted) must emit --header-height: 112px;")
	}

	pubProd := filepath.Join(siteDir, "pub-prod")
	if _, err := testkit.RunHugo(
		siteDir,
		[]string{"--minify", "--destination", pubProd},
		map[string]string{"PATH": ""},
	); err != nil {
		t.Fatalf("prod hugo build failed: %v", err)
	}

	prodCSSFiles, _ := filepath.Glob(filepath.Join(pubProd, "style.min.*.css"))
	if len(prodCSSFiles) != 1 {
		t.Fatalf("expected 1 fingerprinted prod CSS file, got %v", prodCSSFiles)
	}
	if matches, _ := filepath.Glob(filepath.Join(pubProd, "*.map")); len(matches) != 0 {
		t.Fatalf("expected no source maps in pub-prod, got %v", matches)
	}
	prodCSSBytes, err := os.ReadFile(prodCSSFiles[0])
	if err != nil {
		t.Fatalf("read %s: %v", prodCSSFiles[0], err)
	}
	if !strings.Contains(string(prodCSSBytes), ".scroll-to-top") {
		t.Fatalf("expected .scroll-to-top in prod CSS")
	}
	if !strings.Contains(string(prodCSSBytes), "scroll-padding-top:var(--header-height)") {
		t.Fatalf("expected scroll-padding-top:var(--header-height) in prod CSS")
	}
	if !strings.Contains(string(prodCSSBytes), "scroll-margin-top:1rem") {
		t.Fatalf("expected scroll-margin-top:1rem in prod CSS")
	}
	if !strings.Contains(string(prodCSSBytes), ".modal-background") || !strings.Contains(string(prodCSSBytes), ".modal-dialog.lg") {
		t.Fatalf("expected modal.css rules (.modal-background, .modal-dialog.lg) in prod CSS")
	}
	wantProdHref := "/" + filepath.Base(prodCSSFiles[0])
	prodCSSLinks := headStylesheetHrefs(t, pubProd, "index.html")
	if !slices.Contains(prodCSSLinks, wantProdHref) {
		t.Fatalf("expected prod <head> stylesheet %q, got %v", wantProdHref, prodCSSLinks)
	}

	prodHTML := testkit.ReadPublicFile(t, pubProd, "index.html")
	prod404HTML := testkit.ReadPublicFile(t, pubProd, "404.html")
	for _, tc := range []struct {
		label string
		doc   string
	}{
		{"dev/index.html", devHTML},
		{"prod/index.html", prodHTML},
		{"prod/404.html", prod404HTML},
	} {
		testkit.AssertBalancedHTML(t, tc.doc, tc.label)
		testkit.AssertNoBadArtifacts(t, tc.doc, tc.label)
		dom := testkit.ParseHTML(tc.doc)
		body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}, tc.label+" <body>")
		if !body.HasClass("bg-primary") {
			t.Fatalf("%s: expected body.bg-primary, got class=%q", tc.label, body.Attr("class"))
		}
		head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, tc.label+" <head>")
		metas := head.FindAll(testkit.Query{Tag: "meta"})
		var mobileCaps, appleCaps, authors []string
		for _, m := range metas {
			switch m.Attr("name") {
			case "mobile-web-app-capable":
				mobileCaps = append(mobileCaps, m.Attr("content"))
			case "apple-mobile-web-app-capable":
				appleCaps = append(appleCaps, m.Attr("content"))
			case "author":
				authors = append(authors, m.Attr("content"))
			}
		}
		if !slices.Equal(mobileCaps, []string{"yes"}) {
			t.Fatalf("%s: mobile-web-app-capable = %v, want [yes]", tc.label, mobileCaps)
		}
		if len(appleCaps) != 0 {
			t.Fatalf("%s: expected no apple-mobile-web-app-capable meta, got %v", tc.label, appleCaps)
		}
		if !slices.Equal(authors, []string{"Syna Author"}) {
			t.Fatalf("%s: author = %v, want [Syna Author]", tc.label, authors)
		}
		googleMeta := testkit.MustFindOne(t, head, testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "google"}}, tc.label+" google meta")
		if googleMeta.Attr("content") != "notranslate" || googleMeta.HasAttr("value") {
			t.Fatalf("%s: unexpected google notranslate meta: %+v", tc.label, googleMeta.Attrs)
		}
		if head.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"http-equiv": "Content-Language"}}) != nil {
			t.Fatalf("%s: unexpected http-equiv=Content-Language meta tag", tc.label)
		}
	}
}

func TestConditionalFragmentCSSAndNoPostCSS(t *testing.T) {
	t.Parallel()

	// Discover every conditional fragment stylesheet in assets/styles/syna/*.css
	// so newly added fragment stylesheets are never silently omitted from coverage.
	discoveredCSS := testkit.DiscoverConditionalFragmentCSS(t)

	// Fixed emission order defined in layouts/partials/head.html.
	orderedCSSNames := []string{
		"faq", "form", "portfolio", "pricing", "stripe", "search",
		"toc", "consent", "codehosting", "carousel", "bitcoin-lightning", "stats", "list",
	}
	wantDiscovered := make([]string, len(orderedCSSNames))
	for i, n := range orderedCSSNames {
		wantDiscovered[i] = "styles/syna/" + n + ".css"
	}
	slices.Sort(wantDiscovered)
	if !slices.Equal(discoveredCSS, wantDiscovered) {
		t.Fatalf("assets/styles/syna conditional CSS files changed!\ndiscovered: %v\ntested:     %v\nUpdate head.html and TestConditionalFragmentCSSAndNoPostCSS to cover every conditional stylesheet.", discoveredCSS, wantDiscovered)
	}

	siteDir := testkit.NewSiteDir(t)
	cfg := testkit.BaseConfig("\n[params]\n  postcss = true\n", "")
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                        cfg,
		"assets/styles/custom.css":         ".custom-override-marker { color: red; }\n",
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":            "+++\nfragment = \"nav\"\nweight = 0\nsearch = false\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_index/hero.md":           "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/faq/index.md":             "+++\nheadless = false\n+++\n",
		"content/faq/faq.md":               "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/faq/faq/q1.md":            "+++\ntitle = \"Question 1\"\nweight = 10\n+++\nAnswer 1\n",
		"content/forms/index.md":           "+++\nheadless = false\n+++\n",
		"content/forms/contact.md":         "+++\nfragment = \"contact\"\nweight = 10\npost_url = \"/send\"\n+++\n",
		"content/forms/stripe.md":          "+++\nfragment = \"stripe\"\nweight = 20\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/stripe/index.md":          "+++\nheadless = false\n+++\n",
		"content/stripe/stripe.md":         "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/portfolio/index.md":       "+++\nheadless = false\n+++\n",
		"content/portfolio/portfolio.md":   "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/portfolio/portfolio/i.md": "+++\ntitle = \"Item 1\"\nweight = 10\n+++\n",
		"content/pricing/index.md":         "+++\nheadless = false\n+++\n",
		"content/pricing/pricing.md":       "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
		"content/pricing/pricing/p1.md":    "+++\ntitle = \"Plan 1\"\nprice = \"$10\"\nweight = 10\n+++\n",
		"content/nav-search/index.md":      "+++\nheadless = false\n+++\n",
		"content/nav-search/nav.md":        "+++\nfragment = \"nav\"\nweight = 0\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/search/index.md":          "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/doc/index.md":             "+++\nheadless = false\n+++\n",
		"content/doc/content.md":           "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Doc\"\n[sidebar]\n  align = \"left\"\n+++\n## One\n\nText\n\n## Two\n\nMore\n",
		"content/doc/toc.md":               "+++\nfragment = \"toc\"\nslot = \"content/sidebar\"\nweight = 10\n+++\n",
		"content/consent/index.md":         "+++\nheadless = false\n+++\n",
		"content/consent/embed.md":         "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/abc\"\n+++\n",
		"content/events/index.md":          "+++\nheadless = false\n+++\n",
		"content/events/events.md":         "+++\nfragment = \"events\"\nweight = 10\nuser = \"octocat\"\nprepopulate = false\n+++\n",
		"content/issues/index.md":          "+++\nheadless = false\n+++\n",
		"content/issues/issues.md":         "+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
		"content/carousel/index.md":        "+++\nheadless = false\n+++\n",
		"content/carousel/carousel.md":     "+++\nfragment = \"carousel\"\nweight = 10\n+++\n",
		"content/carousel/carousel/s1.md":  "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
		"content/ln/index.md":              "+++\nheadless = false\n+++\n",
		"content/ln/ln.md":                 "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
		"content/stats/index.md":           "+++\nheadless = false\n+++\n",
		"content/stats/stats.md":           "+++\nfragment = \"stats\"\nweight = 10\n+++\n",
		"content/stats/stats/s1.md":        "+++\nweight = 10\ntitle = \"Users\"\nvalue = \"42\"\n+++\n",
		"content/autolist/_index.md":       "+++\ntitle = \"Auto List\"\n+++\n",
		"content/autolist/p1.md":           "+++\nfragment = \"content\"\ntitle = \"Auto P1\"\ndate = \"2025-01-01\"\n+++\nSummary\n",
		"content/list/index.md":            "+++\nheadless = false\n+++\n",
		"content/list/list.md":             "+++\nfragment = \"list\"\nweight = 10\nsection = \"autolist\"\n+++\n",
		// Combined page with reverse fragment weights to prove fixed stylesheet emission order.
		"content/all/index.md":             "+++\nheadless = false\n+++\n",
		"content/all/list.md":              "+++\nfragment = \"list\"\nweight = 5\nsection = \"autolist\"\n+++\n",
		"content/all/stats.md":             "+++\nfragment = \"stats\"\nweight = 10\n+++\n",
		"content/all/stats/s1.md":          "+++\nweight = 10\ntitle = \"Users\"\nvalue = \"42\"\n+++\n",
		"content/all/ln.md":                "+++\nfragment = \"bitcoin-lightning\"\nweight = 20\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
		"content/all/carousel.md":          "+++\nfragment = \"carousel\"\nweight = 30\n+++\n",
		"content/all/carousel/s1.md":       "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
		"content/all/events.md":            "+++\nfragment = \"events\"\nweight = 40\nuser = \"octocat\"\nprepopulate = false\n+++\n",
		"content/all/embed.md":             "+++\nfragment = \"embed\"\nweight = 50\nmedia_source = \"https://www.youtube.com/embed/abc\"\n+++\n",
		"content/all/content.md":           "+++\nfragment = \"content\"\nweight = 60\ntitle = \"All\"\n[sidebar]\n  align = \"left\"\n+++\n## One\n\nText\n",
		"content/all/toc.md":               "+++\nfragment = \"toc\"\nslot = \"content/sidebar\"\nweight = 10\n+++\n",
		"content/all/search.md":            "+++\nfragment = \"search\"\nweight = 70\n+++\n",
		"content/all/stripe.md":            "+++\nfragment = \"stripe\"\nweight = 80\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/all/pricing.md":           "+++\nfragment = \"pricing\"\nweight = 90\n+++\n",
		"content/all/pricing/p1.md":        "+++\ntitle = \"Plan 1\"\nprice = \"$10\"\nweight = 10\n+++\n",
		"content/all/portfolio.md":         "+++\nfragment = \"portfolio\"\nweight = 100\n+++\n",
		"content/all/portfolio/i.md":       "+++\ntitle = \"Item 1\"\nweight = 10\n+++\n",
		"content/all/contact.md":           "+++\nfragment = \"contact\"\nweight = 110\npost_url = \"/send\"\n+++\n",
		"content/all/faq.md":               "+++\nfragment = \"faq\"\nweight = 120\n+++\n",
		"content/all/faq/q1.md":            "+++\ntitle = \"Q1\"\nweight = 10\n+++\nA1\n",
		// disable_js=true page suppresses search.css while keeping non-JS fragment CSS.
		"content/nojs/index.md":            "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/nav.md":              "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/nojs/search.md":           "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/nojs/portfolio.md":        "+++\nfragment = \"portfolio\"\nweight = 20\n+++\n",
		"content/nojs/portfolio/i.md":      "+++\ntitle = \"Item 1\"\nweight = 10\n+++\n",
		"content/nojs/faq.md":              "+++\nfragment = \"faq\"\nweight = 30\n+++\n",
		"content/nojs/faq/q1.md":           "+++\ntitle = \"Q1\"\nweight = 10\n+++\nA1\n",
		"content/nojs/list.md":             "+++\nfragment = \"list\"\nweight = 40\nsection = \"autolist\"\n+++\n",
	}, nil)

	pubDev := filepath.Join(siteDir, "pub-dev")
	pubProd := filepath.Join(siteDir, "pub-prod")
	if _, err := testkit.RunHugo(siteDir, []string{"--environment", "development", "--destination", pubDev}, map[string]string{"PATH": ""}); err != nil {
		t.Fatalf("dev build failed: %v", err)
	}
	if _, err := testkit.RunHugo(siteDir, []string{"--minify", "--destination", pubProd}, map[string]string{"PATH": ""}); err != nil {
		t.Fatalf("prod build failed: %v", err)
	}

	devBundle := testkit.ReadPublicFile(t, pubDev, "style.css")
	prodBundles, _ := filepath.Glob(filepath.Join(pubProd, "style.min.*.css"))
	if len(prodBundles) != 1 {
		t.Fatalf("expected 1 prod style bundle, got %v", prodBundles)
	}
	prodBundleBytes, err := os.ReadFile(prodBundles[0])
	if err != nil {
		t.Fatal(err)
	}
	prodBundle := string(prodBundleBytes)

	excludedSelectors := []string{
		".faq .card",
		".pricing-plan",
		".portfolio-item",
		".search-results-full-container",
		".syna-stripe--buy-button",
		".syna-stripe--pricing-table",
		".toc",
		".syna-consent-banner",
		".codehosting-event-card",
		".codehosting-issue-card",
		".syna-carousel",
		".bitcoin-lightning-card",
		".syna-stats-grid",
		".list-tiled-grid",
		".list-layout-list",
	}
	for _, bundle := range []string{devBundle, prodBundle} {
		if strings.Contains(bundle, ".custom-override-marker") {
			t.Fatalf("main style bundle should not contain custom.css")
		}
		if !strings.Contains(bundle, ".modal-background") {
			t.Fatalf("main style bundle should contain site-wide .modal-background rules")
		}
		for _, sel := range excludedSelectors {
			if strings.Contains(bundle, sel) {
				t.Fatalf("main style bundle should not contain fragment selector %q", sel)
			}
		}
	}

	if got := headFragmentCSSHrefs(t, pubDev, "index.html"); len(got) != 1 || !strings.HasSuffix(got[0], "/styles/syna/consent.css") {
		t.Fatalf("dev home should load only site-wide consent.css, got %v", got)
	}
	if got := headFragmentCSSHrefs(t, pubProd, "index.html"); len(got) != 1 || !strings.Contains(got[0], "/styles/syna/consent.min.") || !strings.HasSuffix(got[0], ".css") {
		t.Fatalf("prod home should load only fingerprinted site-wide consent.css, got %v", got)
	}

	expectedNames := map[string][]string{
		"faq/index.html":        {"faq", "consent"},
		"forms/index.html":      {"form", "stripe", "consent"},
		"stripe/index.html":     {"stripe", "consent"},
		"portfolio/index.html":  {"portfolio", "consent"},
		"pricing/index.html":    {"pricing", "consent"},
		"nav-search/index.html": {"search", "consent"},
		"search/index.html":     {"search", "consent"},
		"doc/index.html":        {"toc", "consent"},
		"consent/index.html":    {"consent"},
		"events/index.html":     {"consent", "codehosting"},
		"issues/index.html":     {"consent", "codehosting"},
		"carousel/index.html":   {"consent", "carousel"},
		"ln/index.html":         {"consent", "bitcoin-lightning"},
		"stats/index.html":      {"consent", "stats"},
		"list/index.html":       {"consent", "list"},
		"autolist/index.html":   {"consent", "list"},
		"all/index.html":        orderedCSSNames,
		"nojs/index.html":       {"faq", "portfolio", "list"},
	}
	for relPage, wantNames := range expectedNames {
		devHrefs := headFragmentCSSHrefs(t, pubDev, relPage)
		if len(devHrefs) != len(wantNames) {
			t.Fatalf("dev %s fragment CSS = %v, want %v", relPage, devHrefs, wantNames)
		}
		for i, name := range wantNames {
			wantSuffix := "/styles/syna/" + name + ".css"
			if !strings.HasSuffix(devHrefs[i], wantSuffix) {
				t.Fatalf("dev %s fragment CSS[%d] = %q, want suffix %q (all: %v)", relPage, i, devHrefs[i], wantSuffix, devHrefs)
			}
		}

		prodHrefs := headFragmentCSSHrefs(t, pubProd, relPage)
		if len(prodHrefs) != len(wantNames) {
			t.Fatalf("prod %s fragment CSS = %v, want %v", relPage, prodHrefs, wantNames)
		}
		for i, name := range wantNames {
			if !strings.Contains(prodHrefs[i], "/styles/syna/"+name+".min.") || !strings.HasSuffix(prodHrefs[i], ".css") {
				t.Fatalf("prod %s fragment CSS[%d] = %q, want fingerprinted %q (all: %v)", relPage, i, prodHrefs[i], name, prodHrefs)
			}
		}
	}

	customRe := map[string]*regexp.Regexp{
		"dev":  regexp.MustCompile(`/custom\.css$`),
		"prod": regexp.MustCompile(`/custom\.min\.[0-9a-f]+\.css$`),
	}
	pages := []string{"index.html"}
	for p := range expectedNames {
		pages = append(pages, p)
	}
	for env, pubDir := range map[string]string{"dev": pubDev, "prod": pubProd} {
		styleSub := "/style.css"
		if env == "prod" {
			styleSub = "/style.min."
		}
		for _, relPage := range pages {
			hrefs := headStylesheetHrefs(t, pubDir, relPage)
			if len(hrefs) < 2 {
				t.Fatalf("%s %s stylesheets = %v", env, relPage, hrefs)
			}
			if !strings.Contains(hrefs[0], styleSub) {
				t.Fatalf("%s %s first stylesheet = %q, want style bundle", env, relPage, hrefs[0])
			}
			if !customRe[env].MatchString(hrefs[len(hrefs)-1]) {
				t.Fatalf("%s %s last stylesheet = %q, want custom.css", env, relPage, hrefs[len(hrefs)-1])
			}
			for i, h := range hrefs[1 : len(hrefs)-1] {
				if !strings.Contains(h, "/styles/syna/") {
					t.Fatalf("%s %s unexpected stylesheet at %d: %q", env, relPage, i+1, h)
				}
			}
			// Verify every emitted stylesheet actually exists on disk.
			for _, h := range hrefs {
				rel := strings.TrimPrefix(h, "/")
				info, err := os.Stat(filepath.Join(pubDir, filepath.FromSlash(rel)))
				if err != nil || info.Size() == 0 {
					t.Fatalf("%s %s linked stylesheet %q missing or empty: err=%v", env, relPage, h, err)
				}
			}
		}
	}
	cleanPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Clean\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nClean.\n",
	})
	if got := headFragmentCSSHrefs(t, cleanPub, "index.html"); len(got) != 0 {
		t.Fatalf("site with zero gated services must load 0 fragment CSS files, got %v", got)
	}
}

func TestConditionalFragmentCSSSuppressedByHide(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/content.md":       "+++\nfragment = \"content\"\nweight = 10\n+++\nHome\n",
		"content/_global/index.md":        "+++\nheadless = true\n+++\n",
		"content/_global/global_faq.md":   "+++\nfragment = \"faq\"\nweight = 50\n+++\n",
		"content/_global/global_faq/q.md": "+++\ntitle = \"Global Q\"\nweight = 10\n+++\nGlobal A\n",
		"content/quiet/index.md":          "+++\ntitle = \"Quiet\"\n+++\n",
		"content/quiet/global_faq.md":     "+++\nfragment = \"faq\"\nhide = true\nweight = 50\n+++\n",
	})

	if got := headFragmentCSSHrefs(t, pub, "index.html"); len(got) != 1 || !strings.Contains(got[0], "/styles/syna/faq") {
		t.Fatalf("index.html fragment CSS = %v, want [faq]", got)
	}
	if got := headFragmentCSSHrefs(t, pub, "quiet/index.html"); len(got) != 0 {
		t.Fatalf("quiet/index.html with hide=true should not load fragment CSS, got %v", got)
	}
}

func TestInvalidStripeFragmentDoesNotLoadStripeCSSInDemoMode(t *testing.T) {
	t.Parallel()

	// Covers all three invalid-configuration CSS guards in layouts/partials/head.html:
	// stripe (missing key / missing IDs / both IDs), events (missing target),
	// and bitcoin-lightning (missing source / conflicting user_input + 1-item prices).
	siteDir := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                     testkit.BaseConfig("", ""),
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/stripe.md":      "+++\nfragment = \"stripe\"\nweight = 10\npost_url = \"/legacy\"\n+++\n",
		"content/no-ids/index.md":       "+++\ntitle = \"No IDs\"\n+++\n",
		"content/no-ids/stripe.md":      "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\n+++\n",
		"content/both/index.md":         "+++\ntitle = \"Both\"\n+++\n",
		"content/both/stripe.md":        "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"b1\"\npricing_table_id = \"p1\"\n+++\n",
		"content/valid/index.md":        "+++\ntitle = \"Valid\"\n+++\n",
		"content/valid/stripe.md":       "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"b1\"\n+++\n",
		"content/ev-bad/index.md":       "+++\ntitle = \"Events Bad\"\n+++\n",
		"content/ev-bad/events.md":      "+++\nfragment = \"events\"\nweight = 10\nprepopulate = false\n+++\n",
		"content/ev-ok/index.md":        "+++\ntitle = \"Events OK\"\n+++\n",
		"content/ev-ok/events.md":       "+++\nfragment = \"events\"\nweight = 10\nuser = \"octocat\"\nprepopulate = false\n+++\n",
		"content/issues-bad/index.md":   "+++\ntitle = \"Issues Bad\"\n+++\n",
		"content/issues-bad/issues.md":  "+++\nfragment = \"issues\"\nweight = 10\nprepopulate = false\n+++\n",
		"content/issues-ok/index.md":    "+++\ntitle = \"Issues OK\"\n+++\n",
		"content/issues-ok/issues.md":   "+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
		"content/ln-empty/index.md":     "+++\ntitle = \"LN Empty\"\n+++\n",
		"content/ln-empty/ln.md":        "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\n+++\n",
		"content/ln-conflict/index.md":  "+++\ntitle = \"LN Conflict\"\n+++\n",
		"content/ln-conflict/ln.md":     "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\naddress = \"tips@example.test\"\nprices = [100]\n[user_input]\n  min = 10\n+++\n",
		"content/ln-ok/index.md":        "+++\ntitle = \"LN OK\"\n+++\n",
		"content/ln-ok/ln.md":           "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
	}, nil)

	pubDev := filepath.Join(siteDir, "pub-dev")
	pubProd := filepath.Join(siteDir, "pub-prod")
	if _, err := testkit.RunHugo(siteDir, []string{"--environment", "development", "--destination", pubDev}, map[string]string{"PATH": "", "HUGO_DEMO_MODE": "true"}); err != nil {
		t.Fatalf("dev demo mode build failed: %v", err)
	}
	if _, err := testkit.RunHugo(siteDir, []string{"--minify", "--destination", pubProd}, map[string]string{"PATH": "", "HUGO_DEMO_MODE": "true"}); err != nil {
		t.Fatalf("prod demo mode build failed: %v", err)
	}

	cases := []struct {
		page    string
		wantCSS []string
	}{
		{"index.html", []string{"consent"}},
		{"no-ids/index.html", []string{"consent"}},
		{"both/index.html", []string{"consent"}},
		{"valid/index.html", []string{"stripe", "consent"}},
		{"ev-bad/index.html", []string{"consent"}},
		{"ev-ok/index.html", []string{"consent", "codehosting"}},
		{"issues-bad/index.html", []string{"consent"}},
		{"issues-ok/index.html", []string{"consent", "codehosting"}},
		{"ln-empty/index.html", []string{"consent"}},
		{"ln-conflict/index.html", []string{"consent"}},
		{"ln-ok/index.html", []string{"consent", "bitcoin-lightning"}},
	}
	for env, pubDir := range map[string]string{"dev": pubDev, "prod": pubProd} {
		for _, tc := range cases {
			got := headFragmentCSSHrefs(t, pubDir, tc.page)
			if len(tc.wantCSS) == 0 {
				if len(got) != 0 {
					t.Errorf("%s %s: invalid fragment unexpectedly loaded CSS %v", env, tc.page, got)
				}
			} else {
				if len(got) != len(tc.wantCSS) {
					t.Errorf("%s %s: fragment CSS = %v, want %v", env, tc.page, got, tc.wantCSS)
					continue
				}
				for i, want := range tc.wantCSS {
					if !strings.Contains(got[i], "/styles/syna/"+want) {
						t.Errorf("%s %s: fragment CSS[%d] = %q, want %q", env, tc.page, i, got[i], want)
					}
				}
			}
		}
	}
}

func TestPortfolioModalScriptAndSiteWideModalCSS(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                        testkit.BaseConfig("", ""),
		"content/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/_global/gport.md":         "+++\nfragment = \"portfolio\"\nweight = 50\n+++\n",
		"content/_global/gport/i.md":       "+++\nweight = 10\ntitle = \"Global Link\"\nitem_url = \"/target/\"\n+++\n",
		"content/target/index.md":          "+++\ntitle = \"Target\"\n+++\n",
		"content/target/content.md":        "+++\nfragment = \"content\"\nweight = 10\n+++\nTarget\n",
		"content/linked/index.md":          "+++\ntitle = \"Linked\"\n+++\n",
		"content/linked/gport.md":          "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/linked/p.md":              "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/linked/p/a.md":            "+++\nweight = 10\ntitle = \"A\"\nitem_url = \"/target/\"\n+++\n",
		"content/linked/p/b.md":            "+++\nweight = 20\ntitle = \"B\"\nitem_url_ref = \"target\"\n+++\n",
		"content/linked/p/c.md":            "+++\nweight = 30\ntitle = \"C\"\nurl_ref = \"target\"\n+++\n",
		"content/static/index.md":          "+++\ntitle = \"Static\"\n+++\n",
		"content/static/gport.md":          "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/static/p.md":              "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/static/p/a.md":            "+++\nweight = 10\ntitle = \"Static\"\n+++\n",
		"content/static-override/index.md": "+++\ntitle = \"Override\"\n+++\n",
		"content/static-override/gport.md": "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/static-override/p.md":     "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/static-override/p/a.md":   "+++\nweight = 10\ntitle = \"Static\"\n+++\n",
		"content/static-override/p/b.md":   "+++\nweight = 20\ntitle = \"Modal\"\nmodal = true\n+++\n",
		"content/all-item-optout/index.md": "+++\ntitle = \"All Opt Out\"\n+++\n",
		"content/all-item-optout/gport.md": "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/all-item-optout/p.md":     "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/all-item-optout/p/a.md":   "+++\nweight = 10\ntitle = \"No Modal\"\nmodal = false\n+++\n",
		"content/empty/index.md":           "+++\ntitle = \"Empty\"\n+++\n",
		"content/empty/gport.md":           "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/empty/p.md":               "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/empty/p/disabled.md":      "+++\nweight = 10\ntitle = \"Disabled\"\ndisabled = true\n+++\n",
		"content/mixed-frags/index.md":     "+++\ntitle = \"Mixed Frags\"\n+++\n",
		"content/mixed-frags/gport.md":     "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/mixed-frags/p1.md":        "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/mixed-frags/p1/a.md":      "+++\nweight = 10\ntitle = \"Static\"\n+++\n",
		"content/mixed-frags/p2.md":        "+++\nfragment = \"portfolio\"\nweight = 20\n+++\n",
		"content/mixed-frags/p2/a.md":      "+++\nweight = 10\ntitle = \"Modal\"\n+++\n",
		"content/nojs-modal/index.md":      "+++\ntitle = \"NoJS Modal\"\ndisable_js = true\n+++\n",
		"content/nojs-modal/gport.md":      "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/nojs-modal/p.md":          "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/nojs-modal/p/a.md":        "+++\nweight = 10\ntitle = \"NoJS Item\"\n+++\n",
	}, nil)

	pubDev := filepath.Join(siteDir, "pub-dev")
	pubProd := filepath.Join(siteDir, "pub-prod")
	if _, err := testkit.RunHugo(siteDir, []string{"--environment", "development", "--destination", pubDev}, map[string]string{"PATH": "", "HUGO_DEMO_MODE": "true"}); err != nil {
		t.Fatalf("dev build failed: %v", err)
	}
	if _, err := testkit.RunHugo(siteDir, []string{"--minify", "--destination", pubProd}, map[string]string{"PATH": "", "HUGO_DEMO_MODE": "true"}); err != nil {
		t.Fatalf("prod build failed: %v", err)
	}

	devBaseCSS := testkit.ReadPublicFile(t, pubDev, "style.css")
	prodBundles, _ := filepath.Glob(filepath.Join(pubProd, "style.min.*.css"))
	if len(prodBundles) != 1 {
		t.Fatalf("expected 1 prod style bundle, got %v", prodBundles)
	}
	prodBaseCSSBytes, err := os.ReadFile(prodBundles[0])
	if err != nil {
		t.Fatal(err)
	}
	for env, css := range map[string]string{"dev": devBaseCSS, "prod": string(prodBaseCSSBytes)} {
		if !strings.Contains(css, ".modal-background") {
			t.Errorf("%s base stylesheet missing site-wide .modal-background rules", env)
		}
	}

	cases := []struct {
		page        string
		expectModal bool
		minItems    int
	}{
		{"target/index.html", false, 1}, // inherited _global/gport linked item
		{"linked/index.html", false, 3},
		{"static/index.html", false, 1},
		{"static-override/index.html", true, 2},
		{"all-item-optout/index.html", false, 1},
		{"empty/index.html", false, 0},
		{"mixed-frags/index.html", true, 2},
		{"nojs-modal/index.html", false, 1},
	}

	for env, pubDir := range map[string]string{"dev": pubDev, "prod": pubProd} {
		for _, tc := range cases {
			html := testkit.ReadPublicFile(t, pubDir, tc.page)
			dom := testkit.ParseHTML(html)
			items := dom.FindAll(testkit.Query{Class: "portfolio-item"})
			if len(items) != tc.minItems {
				t.Errorf("%s %s: rendered .portfolio-item count = %d, want %d", env, tc.page, len(items), tc.minItems)
			}
			hrefs := headFragmentCSSHrefs(t, pubDir, tc.page)
			var hasPortfolio, hasModal bool
			for _, href := range hrefs {
				if strings.Contains(href, "/styles/syna/portfolio") {
					hasPortfolio = true
				}
				if strings.Contains(href, "/styles/syna/modal") {
					hasModal = true
				}
			}
			if !hasPortfolio {
				t.Errorf("%s %s: expected styles/syna/portfolio stylesheet in %v", env, tc.page, hrefs)
			}
			if hasModal {
				t.Errorf("%s %s: did not expect separate styles/syna/modal link (now bundled in base style.css), got %v", env, tc.page, hrefs)
			}
			var hasPortfolioJS bool
			for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
				if strings.Contains(s.Attr("src"), "syna-portfolio") {
					hasPortfolioJS = true
				}
			}
			if hasPortfolioJS != tc.expectModal {
				t.Errorf("%s %s: hasPortfolioJS = %v, want %v", env, tc.page, hasPortfolioJS, tc.expectModal)
			}
		}
	}
}

func TestLegacyFontAwesomeSCSSWarns(t *testing.T) {
	t.Parallel()

	baseFiles := map[string]string{
		"content/_index.md":                     "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":               "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":                "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/other/index.md":                "+++\ntitle = \"Other\"\n+++\n",
		"content/other/content.md":              "+++\nfragment = \"content\"\nweight = 10\n+++\nOther\n",
		"assets/styles/fontawesome/solid.scss":  "$fa: true;\n",
		"assets/styles/fontawesome/_icons.scss": ".fa-custom:before { content: \"\\f000\"; }\n",
	}

	// 1. Default build emits a single deduplicated warning listing both SCSS files and includes FA CSS.
	warnDir := testkit.NewSiteDir(t)
	warnFiles := make(map[string]string, len(baseFiles)+1)
	for k, v := range baseFiles {
		warnFiles[k] = v
	}
	warnFiles["hugo.toml"] = testkit.BaseConfig("", "")
	testkit.WriteSiteFiles(t, warnDir, warnFiles, nil)
	warnPub := filepath.Join(warnDir, "public")
	out, _, err := testkit.RunHugoOpts(warnDir, testkit.RunOptions{
		Args:             []string{"--environment", "development", "--destination", warnPub},
		ExpectedWarnings: []*regexp.Regexp{regexp.MustCompile(`Legacy FontAwesome SCSS files`)},
		ExtraEnv:         map[string]string{"PATH": ""},
	})
	if err != nil {
		t.Fatalf("expected build with legacy FA SCSS to succeed with warning, got: %v\n%s", err, out)
	}
	for _, want := range []string{"WARN", "syna-legacy-fa-scss", "styles/fontawesome/solid.scss", "styles/fontawesome/_icons.scss"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected warning output containing %q, got:\n%s", want, out)
		}
	}
	if count := strings.Count(out, "syna-legacy-fa-scss"); count != 1 {
		t.Fatalf("expected deduplicated syna-legacy-fa-scss warning (count=1), got %d:\n%s", count, out)
	}
	defaultCSS := testkit.ReadPublicFile(t, warnPub, "style.css")
	if !strings.Contains(defaultCSS, "Font Awesome") {
		t.Fatal("default build style.css should include FontAwesome CSS")
	}

	// 2. Disabled FontAwesome emits no warning AND omits FontAwesome CSS from style.css.
	disabledDir := testkit.NewSiteDir(t)
	disabledFiles := make(map[string]string, len(baseFiles)+1)
	for k, v := range baseFiles {
		disabledFiles[k] = v
	}
	disabledFiles["hugo.toml"] = testkit.BaseConfig("\n[params.fontawesome]\n  disabled = true\n", "")
	testkit.WriteSiteFiles(t, disabledDir, disabledFiles, nil)
	disabledPub := filepath.Join(disabledDir, "public")
	if _, err := testkit.RunHugo(disabledDir, []string{"--environment", "development", "--destination", disabledPub}, map[string]string{"PATH": ""}); err != nil {
		t.Fatalf("disabled FA build failed: %v", err)
	}
	disabledCSS := testkit.ReadPublicFile(t, disabledPub, "style.css")
	if strings.Contains(disabledCSS, "Font Awesome") || strings.Contains(disabledCSS, ".fa-solid") {
		t.Fatal("style.css with fontawesome.disabled=true must omit FontAwesome CSS")
	}

	// 3. Warning can be suppressed via top-level ignoreLogs.
	ignoreFiles := make(map[string]string, len(baseFiles)+1)
	for k, v := range baseFiles {
		ignoreFiles[k] = v
	}
	ignoreFiles["hugo.toml"] = "ignoreLogs = [\"syna-legacy-fa-scss\"]\n" + testkit.BaseConfig("", "")
	testkit.BuildSite(t, ignoreFiles)
}

func TestMissingFontAwesomeSubsetErrors(t *testing.T) {
	t.Parallel()

	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FA\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params.fontawesome]\n  subsets = [\"nonexistent\"]\n"))
	want := `FontAwesome stylesheet "styles/fontawesome/nonexistent.css" not found in assets/`
	if !strings.Contains(errOut, want) {
		t.Fatalf("expected error containing %q, got:\n%s", want, errOut)
	}
}

func TestOrphanedHiddenHostAndNestedSlotCSS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                  "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":            "+++\nheadless = true\n+++\n",
		"content/_index/orphan_faq.md":       "+++\nfragment = \"faq\"\nslot = \"missing_host/after-content\"\nweight = 10\n+++\n",
		"content/_index/hidden_host.md":      "+++\nfragment = \"content\"\nhide = true\nweight = 20\ntitle = \"H\"\n+++\n",
		"content/_index/hidden_stat.md":      "+++\nfragment = \"stats\"\nslot = \"hidden_host/after-content\"\nweight = 25\n+++\n",
		"content/_index/nosb_host.md":        "+++\nfragment = \"content\"\nweight = 28\ntitle = \"NoSidebar\"\n+++\n## Heading\n\nBody\n",
		"content/_index/nosb_toc.md":         "+++\nfragment = \"toc\"\nslot = \"nosb_host/sidebar\"\nweight = 10\n+++\n",
		"content/_index/host.md":             "+++\nfragment = \"content\"\nweight = 30\ntitle = \"HOST\"\n+++\nHost\n",
		"content/_index/l1.md":               "+++\nfragment = \"content\"\nslot = \"host/after-content\"\nweight = 10\ntitle = \"L1\"\n+++\nL1\n",
		"content/_index/l2_pricing.md":       "+++\nfragment = \"pricing\"\nslot = \"l1/after-content\"\nweight = 10\n+++\n",
		"content/_index/l2_pricing/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/l2_pricing/p1.md":    "+++\nweight = 10\ntitle = \"P1\"\nprice = \"$5\"\n+++\n",
		"content/_index/l2_host.md":          "+++\nfragment = \"content\"\nslot = \"l1/after-content\"\nweight = 20\ntitle = \"L2\"\n+++\nL2\n",
	})

	hrefs := headFragmentCSSHrefs(t, pub, "index.html")
	if len(hrefs) != 1 || !strings.Contains(hrefs[0], "/styles/syna/pricing") {
		t.Fatalf("expected ONLY pricing stylesheet (suppressing orphan faq, hidden-host stats, and no-sidebar toc), got %v", hrefs)
	}
}

func TestConditionalFragmentCSSDisabledAndSlottedMatrix(t *testing.T) {
	t.Parallel()

	// Dynamically verify EVERY conditional fragment stylesheet is:
	// 1. Suppressed when all conditional-CSS fragments have disabled = true (isolated page).
	// 2. Suppressed when inherited from _global and overridden with hide = true (isolated page).
	// 3. Loaded when every conditional-CSS fragment is active inside a slot (isolated page).
	discoveredCSS := testkit.DiscoverConditionalFragmentCSS(t)

	type fragSpec struct {
		name      string
		extraHead string
		extraTail string
		subitems  map[string]string
		slotLeaf  string // defaults to "after-content"
	}
	specs := []fragSpec{
		{name: "faq", subitems: map[string]string{"q1.md": "+++\ntitle = \"Q1\"\nweight = 10\n+++\nA1\n"}},
		{name: "contact", extraHead: "post_url = \"/send\"\n"},
		{name: "portfolio", subitems: map[string]string{"i1.md": "+++\ntitle = \"P1\"\nweight = 10\n+++\n"}},
		{name: "pricing", subitems: map[string]string{"p1.md": "+++\ntitle = \"Plan\"\nprice = \"$9\"\nweight = 10\n+++\n"}},
		{name: "stripe", extraHead: "publishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n"},
		{name: "search"},
		{name: "toc", slotLeaf: "sidebar"},
		{name: "events", extraHead: "user = \"octocat\"\nprepopulate = false\n"},
		{name: "carousel", subitems: map[string]string{"s1.md": "+++\ntitle = \"S1\"\nweight = 10\n+++\n"}},
		{name: "bitcoin-lightning", extraHead: "offer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n"},
		{name: "stats", extraTail: "[[metrics]]\n  value = \"1\"\n  label = \"M\"\n"},
		{name: "list"},
	}

	files := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/host.md":        "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Home\"\n[sidebar]\n  align = \"left\"\n+++\n## Heading\n\nBody\n",
		"content/_global/index.md":      "+++\nheadless = true\n+++\n",
		"content/disabled-all/index.md": "+++\ntitle = \"Disabled\"\n+++\n",
		"content/disabled-all/host.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Disabled\"\n+++\nBody\n",
		"content/hidden-all/index.md":   "+++\ntitle = \"Hidden\"\n+++\n",
		"content/hidden-all/host.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Hidden\"\n+++\nBody\n",
		"content/slotted-all/index.md":  "+++\ntitle = \"Slotted\"\n+++\n",
		"content/slotted-all/host.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Slotted\"\n[sidebar]\n  align = \"left\"\n+++\n## Heading\n\nBody\n",
	}

	for i, sp := range specs {
		w := 100 + i*10
		key := strings.ReplaceAll(sp.name, "-", "_")
		gName := "g_" + key
		// Global active fragment (used to verify hide=true suppression on hidden-all, and hidden on disabled-all/slotted-all).
		gSlot := ""
		if sp.slotLeaf == "sidebar" {
			gSlot = "slot = \"host/sidebar\"\n"
		}
		files["content/_global/"+gName+".md"] = "+++\nfragment = \"" + sp.name + "\"\nweight = " + itoa(w) + "\n" + gSlot + sp.extraHead + sp.extraTail + "+++\nBody\n"
		for subName, subBody := range sp.subitems {
			files["content/_global/"+gName+"/"+subName] = subBody
		}
		// Hide global fragment on all 3 test pages so only page-local behavior is measured.
		hideFM := "+++\nfragment = \"" + sp.name + "\"\nhide = true\nweight = " + itoa(w) + "\n+++\n"
		files["content/hidden-all/"+gName+".md"] = hideFM
		files["content/disabled-all/"+gName+".md"] = hideFM
		files["content/slotted-all/"+gName+".md"] = hideFM

		// Disabled-all page: local disabled=true instance of every fragment.
		dName := "dis_" + key
		files["content/disabled-all/"+dName+".md"] = "+++\nfragment = \"" + sp.name + "\"\ndisabled = true\nweight = " + itoa(w+1) + "\n" + sp.extraHead + sp.extraTail + "+++\nBody\n"
		for subName, subBody := range sp.subitems {
			files["content/disabled-all/"+dName+"/"+subName] = subBody
		}

		// Slotted-all page: active slotted instance of every fragment.
		slotLeaf := sp.slotLeaf
		if slotLeaf == "" {
			slotLeaf = "after-content"
		}
		sName := "slot_" + key
		files["content/slotted-all/"+sName+".md"] = "+++\nfragment = \"" + sp.name + "\"\nslot = \"host/" + slotLeaf + "\"\nweight = " + itoa(w+1) + "\n" + sp.extraHead + sp.extraTail + "+++\nBody\n"
		for subName, subBody := range sp.subitems {
			files["content/slotted-all/"+sName+"/"+subName] = subBody
		}
	}

	pub := testkit.BuildSite(t, files)

	// Home inherits all global fragments -> loads every discovered conditional CSS file.
	homeCSS := headFragmentCSSHrefs(t, pub, "index.html")
	if len(homeCSS) != len(discoveredCSS) {
		t.Fatalf("index.html (all global fragments active) loaded %d CSS files (%v), want all %d (%v)", len(homeCSS), homeCSS, len(discoveredCSS), discoveredCSS)
	}
	// Disabled-all and hidden-all suppress every fragment CSS file except site-wide consent.css (triggered by home's active global events fragment).
	if got := headFragmentCSSHrefs(t, pub, "disabled-all/index.html"); len(got) != 1 || !strings.Contains(got[0], "/styles/syna/consent") {
		t.Fatalf("disabled-all/index.html must load only site-wide consent.css, got %v", got)
	}
	if got := headFragmentCSSHrefs(t, pub, "hidden-all/index.html"); len(got) != 1 || !strings.Contains(got[0], "/styles/syna/consent") {
		t.Fatalf("hidden-all/index.html must load only site-wide consent.css, got %v", got)
	}
	// Slotted-all loads every discovered conditional CSS file.
	slottedCSS := headFragmentCSSHrefs(t, pub, "slotted-all/index.html")
	if len(slottedCSS) != len(discoveredCSS) {
		t.Fatalf("slotted-all/index.html loaded %d CSS files (%v), want all %d (%v)", len(slottedCSS), slottedCSS, len(discoveredCSS), discoveredCSS)
	}
	for _, cssFile := range discoveredCSS {
		stem := strings.TrimSuffix(strings.TrimPrefix(cssFile, "styles/syna/"), ".css")
		found := false
		for _, href := range slottedCSS {
			if strings.Contains(href, "/styles/syna/"+stem) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("slotted-all/index.html missing stylesheet for %q in %v", cssFile, slottedCSS)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
