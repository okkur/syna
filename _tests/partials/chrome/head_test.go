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
		"hugo.toml":               cfg,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"CSS\"\n+++\n",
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

	devHTML := testkit.ReadPublicFile(t, pubDev, "index.html")
	for _, want := range []string{"SITE_DESC", "window.syna", ".container-fluid"} {
		if !strings.Contains(devHTML, want) {
			t.Fatalf("dev index.html missing %q", want)
		}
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

	prodHTML := testkit.ReadPublicFile(t, pubProd, "index.html")
	prod404HTML := testkit.ReadPublicFile(t, pubProd, "404.html")
	for _, htmlDoc := range []string{devHTML, prodHTML, prod404HTML} {
		dom := testkit.ParseHTML(htmlDoc)
		body := dom.FindOne(testkit.Query{Tag: "body"})
		if body == nil || !body.HasClass("bg-primary") {
			t.Fatalf("expected body.bg-primary")
		}
		metas := dom.FindAll(testkit.Query{Tag: "meta"})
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
			t.Fatalf("mobile-web-app-capable = %v, want [yes]", mobileCaps)
		}
		if len(appleCaps) != 0 {
			t.Fatalf("expected no apple-mobile-web-app-capable meta, got %v", appleCaps)
		}
		if !slices.Equal(authors, []string{"Syna Author"}) {
			t.Fatalf("author = %v, want [Syna Author]", authors)
		}
		googleMeta := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "google"}})
		if googleMeta == nil || googleMeta.Attr("content") != "notranslate" || googleMeta.HasAttr("value") {
			t.Fatalf("unexpected google notranslate meta: %+v", googleMeta)
		}
		if dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"http-equiv": "Content-Language"}}) != nil {
			t.Fatalf("unexpected http-equiv=Content-Language meta tag")
		}
	}
}

func TestHeadTitleAndTwitterTitleMiddotSeparator(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                  strings.ReplaceAll(testkit.BaseConfig("", ""), `title = "Syna Test"`, `title = "nzt.ventures"`),
		"content/_index.md":          "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":     "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HOME\"\n+++\n",
		"content/imprint/index.md":   "+++\ntitle = \"Imprint\"\n+++\n",
		"content/imprint/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Imprint\"\n+++\nLegal\n",
		"content/terms/index.md":     "+++\ntitle = \"Terms & Conditions\"\n+++\n",
		"content/terms/content.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Terms\"\n+++\nTerms body\n",
	})

	getTitles := func(htmlText string) (string, string) {
		t.Helper()
		dom := testkit.ParseHTML(htmlText)
		titles := dom.FindAll(testkit.Query{Tag: "title"})
		if len(titles) != 1 {
			t.Fatalf("expected 1 <title>, got %d", len(titles))
		}
		tw := dom.FindAll(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "twitter:title"}})
		if len(tw) != 1 {
			t.Fatalf("expected 1 twitter:title meta, got %d", len(tw))
		}
		return titles[0].Text(), tw[0].Attr("content")
	}

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	if gotTitle, gotTw := getTitles(homeHTML); gotTitle != "Home" || gotTw != "Home" {
		t.Fatalf("home titles = (%q, %q), want (Home, Home)", gotTitle, gotTw)
	}
	if strings.Contains(homeHTML, "&middot;") || strings.Contains(homeHTML, "&amp;middot;") {
		t.Fatalf("home HTML should not contain &middot; entity")
	}

	imprintHTML := testkit.ReadPublicFile(t, pub, "imprint/index.html")
	if !strings.Contains(imprintHTML, "<title>Imprint \u00b7 nzt.ventures</title>") {
		t.Fatalf("imprint title missing literal middot")
	}
	if !strings.Contains(imprintHTML, `<meta name="twitter:title" content="Imprint `+"\u00b7"+` nzt.ventures" />`) {
		t.Fatalf("imprint twitter:title missing literal middot")
	}
	if strings.Contains(imprintHTML, "&middot;") || strings.Contains(imprintHTML, "&amp;middot;") {
		t.Fatalf("imprint HTML should not contain &middot; entity")
	}
	if gotTitle, gotTw := getTitles(imprintHTML); gotTitle != "Imprint \u00b7 nzt.ventures" || gotTw != "Imprint \u00b7 nzt.ventures" {
		t.Fatalf("imprint titles = (%q, %q)", gotTitle, gotTw)
	}

	termsHTML := testkit.ReadPublicFile(t, pub, "terms/index.html")
	if !strings.Contains(termsHTML, "<title>Terms &amp; Conditions \u00b7 nzt.ventures</title>") {
		t.Fatalf("terms title mismatch")
	}
	if !strings.Contains(termsHTML, `<meta name="twitter:title" content="Terms &amp; Conditions `+"\u00b7"+` nzt.ventures" />`) {
		t.Fatalf("terms twitter:title mismatch")
	}
	if strings.Contains(termsHTML, "&amp;middot;") {
		t.Fatalf("terms HTML contains double-escaped middot")
	}
	if gotTitle, gotTw := getTitles(termsHTML); gotTitle != "Terms & Conditions \u00b7 nzt.ventures" || gotTw != "Terms & Conditions \u00b7 nzt.ventures" {
		t.Fatalf("terms titles = (%q, %q)", gotTitle, gotTw)
	}
}

func TestHeadSocialAndDescriptionMetaGuards(t *testing.T) {
	t.Parallel()

	metaMaps := func(htmlText string) ([]*testkit.HTMLNode, map[string]string, map[string]string) {
		dom := testkit.ParseHTML(htmlText)
		metas := dom.FindAll(testkit.Query{Tag: "meta"})
		byName := make(map[string]string)
		byProp := make(map[string]string)
		for _, m := range metas {
			if m.HasAttr("name") {
				byName[m.Attr("name")] = m.Attr("content")
			}
			if m.HasAttr("property") {
				byProp[m.Attr("property")] = m.Attr("content")
			}
		}
		return metas, byName, byProp
	}

	assertNoEmptyMeta := func(metas []*testkit.HTMLNode, label string) {
		t.Helper()
		for _, m := range metas {
			if m.HasAttr("content") && m.Attr("content") == "" {
				t.Fatalf("found empty meta content in %s: %+v", label, m.Attrs)
			}
		}
	}

	// 1. Unset site description and image
	unsetPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HERO\"\n+++\n",
	})
	for _, rel := range []string{"index.html", "404.html"} {
		metas, byName, byProp := metaMaps(testkit.ReadPublicFile(t, unsetPub, rel))
		assertNoEmptyMeta(metas, rel)
		for _, k := range []string{"description", "twitter:description", "twitter:image", "author"} {
			if _, ok := byName[k]; ok {
				t.Fatalf("%s unexpectedly has meta name=%q", rel, k)
			}
		}
		if _, ok := byProp["og:image"]; ok {
			t.Fatalf("%s unexpectedly has meta property=og:image", rel)
		}
		if byName["twitter:card"] != "summary" {
			t.Fatalf("%s twitter:card = %q, want summary", rel, byName["twitter:card"])
		}
	}

	// 2. Site-level description and image with empty-body content fragment
	siteMetaPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/empty.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EMPTY_BODY\"\n+++\n",
	}, testkit.WithExtraConfig(
		"\n[params]\n"+
			"  description = \"SITE_SOCIAL_DESC\"\n"+
			"  image = \"https://example.test/images/site-card.png\"\n",
	))
	metas, byName, byProp := metaMaps(testkit.ReadPublicFile(t, siteMetaPub, "index.html"))
	assertNoEmptyMeta(metas, "site-meta/index.html")
	if byName["description"] != "SITE_SOCIAL_DESC" || byName["twitter:description"] != "SITE_SOCIAL_DESC" {
		t.Fatalf("unexpected site descriptions: %v", byName)
	}
	if byProp["og:image"] != "https://example.test/images/site-card.png" || byName["twitter:image"] != "https://example.test/images/site-card.png" {
		t.Fatalf("unexpected site social images: og=%q tw=%q", byProp["og:image"], byName["twitter:image"])
	}
	if byName["twitter:card"] != "summary_large_image" {
		t.Fatalf("twitter:card = %q, want summary_large_image", byName["twitter:card"])
	}

	// 3. Content fragment with markdown summary and [asset] image
	contentMetaPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/article.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ARTICLE\"\n" +
			"[asset]\n  image = \"card.png\"\n+++\n" +
			"Fragment summary description.\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/card.png": testkit.PNG1x1,
	}))
	metas, byName, byProp = metaMaps(testkit.ReadPublicFile(t, contentMetaPub, "index.html"))
	assertNoEmptyMeta(metas, "content-meta/index.html")
	if byName["description"] != "Fragment summary description." || byName["twitter:description"] != "Fragment summary description." {
		t.Fatalf("unexpected fragment descriptions: %v", byName)
	}
	if byProp["og:image"] != "https://example.test/images/card.png" || byName["twitter:image"] != "https://example.test/images/card.png" {
		t.Fatalf("unexpected fragment social images: og=%q tw=%q", byProp["og:image"], byName["twitter:image"])
	}
	if byName["twitter:card"] != "summary_large_image" {
		t.Fatalf("twitter:card = %q, want summary_large_image", byName["twitter:card"])
	}
}

func TestHeadPageDescriptionPrecedenceAndWhitespace(t *testing.T) {
	t.Parallel()

	descs := func(htmlText string) (map[string]string, map[string]string) {
		dom := testkit.ParseHTML(htmlText)
		byName := make(map[string]string)
		byProp := make(map[string]string)
		for _, m := range dom.FindAll(testkit.Query{Tag: "meta"}) {
			if m.HasAttr("name") {
				byName[m.Attr("name")] = m.Attr("content")
			}
			if m.HasAttr("property") {
				byProp[m.Attr("property")] = m.Attr("content")
			}
		}
		return byName, byProp
	}

	fragment := "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ARTICLE\"\n+++\n" +
		"Line one of summary\nline two   of summary.\n"

	withDescPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\ndescription = \"PAGE_DESC\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/article.md": fragment,
	})
	byName, byProp := descs(testkit.ReadPublicFile(t, withDescPub, "index.html"))
	if byName["description"] != "PAGE_DESC" || byName["twitter:description"] != "PAGE_DESC" || byProp["og:description"] != "PAGE_DESC" {
		t.Fatalf("expected PAGE_DESC across meta tags, got name=%v prop=%v", byName, byProp)
	}

	withoutDescPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/article.md": fragment,
	})
	byName, _ = descs(testkit.ReadPublicFile(t, withoutDescPub, "index.html"))
	want := "Line one of summary line two of summary."
	if byName["description"] != want || byName["twitter:description"] != want {
		t.Fatalf("collapsed descriptions = (%q, %q), want %q", byName["description"], byName["twitter:description"], want)
	}
}

func TestHeadFaviconsVariantsAndUnsafeEventsFlag(t *testing.T) {
	t.Parallel()

	customCfg := strings.ReplaceAll(
		testkit.BaseConfig("", ""),
		"  favicon = \"favicon.ico\"\n",
		"  favicon = \"custom.ico\"\n"+
			"  favicon_ico_sizes = \"16x16 32x32\"\n"+
			"  favicon_png = \"custom.png\"\n"+
			"  favicon_svg = \"custom.svg\"\n"+
			"[params]\n"+
			"  unsafeEvents = true\n",
	)
	customPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               customCfg,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FAV\"\n+++\n",
	})
	head := testkit.ParseHTML(testkit.ReadPublicFile(t, customPub, "index.html")).FindOne(testkit.Query{Tag: "head"})
	links := head.FindAll(testkit.Query{Tag: "link"})

	hasLink := func(rel, href, typ, sizes string) bool {
		for _, l := range links {
			if l.Attr("rel") == rel && l.Attr("href") == href &&
				(typ == "" || l.Attr("type") == typ) &&
				(sizes == "" || l.Attr("sizes") == sizes) {
				return true
			}
		}
		return false
	}

	if !hasLink("shortcut icon", "/custom.ico", "image/x-icon", "") {
		t.Fatalf("missing custom shortcut icon link")
	}
	if !hasLink("icon", "/custom.ico", "image/x-icon", "16x16 32x32") {
		t.Fatalf("missing sized ico icon link")
	}
	if !hasLink("icon", "/custom.png", "", "") {
		t.Fatalf("missing custom png icon link")
	}
	if !hasLink("apple-touch-icon-precomposed", "/custom.png", "", "") {
		t.Fatalf("missing custom apple-touch-icon-precomposed link")
	}
	if !hasLink("icon", "/custom.svg", "image/svg+xml", "") {
		t.Fatalf("missing custom svg icon link")
	}
	hasScriptText := func(node *testkit.HTMLNode, substr string) bool {
		for _, s := range node.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Text(), substr) {
				return true
			}
		}
		return false
	}
	if !hasScriptText(head, "enabledUnsafeEvents: true,") {
		t.Fatalf("expected enabledUnsafeEvents: true in <head> script")
	}

	// Empty favicon params fall back to /favicon.png, apple-touch-icon-precomposed, /favicon.svg; unsafeEvents absent
	fallbackCfg := strings.ReplaceAll(testkit.BaseConfig("", ""), "  favicon = \"favicon.ico\"\n", "  favicon = \"\"\n")
	fallbackPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               fallbackCfg,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FAV\"\n+++\n",
	})
	head = testkit.ParseHTML(testkit.ReadPublicFile(t, fallbackPub, "index.html")).FindOne(testkit.Query{Tag: "head"})
	links = head.FindAll(testkit.Query{Tag: "link"})
	if !hasLink("icon", "/favicon.png", "", "") ||
		!hasLink("apple-touch-icon-precomposed", "/favicon.png", "", "") ||
		!hasLink("icon", "/favicon.svg", "image/svg+xml", "") {
		t.Fatalf("missing default fallback favicon links")
	}
	if hasScriptText(head, "enabledUnsafeEvents") {
		t.Fatalf("did not expect enabledUnsafeEvents in fallback <head> script")
	}

	// Single-variant favicon configs suppress default /favicon.png + /favicon.svg fallback
	onlySVG := strings.ReplaceAll(testkit.BaseConfig("", ""), "  favicon = \"favicon.ico\"\n", "  favicon_svg = \"only.svg\"\n")
	onlySVGPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               onlySVG,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FAV\"\n+++\n",
	})
	links = testkit.ParseHTML(testkit.ReadPublicFile(t, onlySVGPub, "index.html")).FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"})
	if !hasLink("icon", "/only.svg", "image/svg+xml", "") ||
		hasLink("icon", "/favicon.png", "", "") ||
		hasLink("shortcut icon", "/favicon.ico", "", "") {
		t.Fatalf("only favicon_svg should emit /only.svg and omit default fallback links")
	}

	onlyICO := strings.ReplaceAll(testkit.BaseConfig("", ""), "  favicon = \"favicon.ico\"\n", "  favicon = \"only.ico\"\n")
	onlyICOPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               onlyICO,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FAV\"\n+++\n",
	})
	links = testkit.ParseHTML(testkit.ReadPublicFile(t, onlyICOPub, "index.html")).FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"})
	if !hasLink("shortcut icon", "/only.ico", "image/x-icon", "") ||
		!hasLink("icon", "/only.ico", "image/x-icon", "") ||
		hasLink("icon", "/favicon.png", "", "") ||
		hasLink("icon", "/favicon.svg", "image/svg+xml", "") {
		t.Fatalf("only favicon should emit /only.ico and omit default fallback links")
	}
	for _, l := range links {
		if l.Attr("href") == "/only.ico" && l.HasAttr("sizes") {
			t.Fatalf("ico link without favicon_ico_sizes should not emit sizes attribute")
		}
	}
}

func TestConditionalFragmentCSSAndNoPostCSS(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	cfg := testkit.BaseConfig("\n[params]\n  postcss = true\n", "")
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                       cfg,
		"assets/styles/custom.css":        ".custom-override-marker { color: red; }\n",
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":           "+++\nfragment = \"nav\"\nweight = 0\nsearch = false\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_index/hero.md":          "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/faq/index.md":            "+++\nheadless = false\n+++\n",
		"content/faq/faq.md":              "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/faq/faq/q1.md":           "+++\ntitle = \"Question 1\"\nweight = 10\n+++\nAnswer 1\n",
		"content/forms/index.md":          "+++\nheadless = false\n+++\n",
		"content/forms/contact.md":        "+++\nfragment = \"contact\"\nweight = 10\npost_url = \"/send\"\n+++\n",
		"content/forms/stripe.md":         "+++\nfragment = \"stripe\"\nweight = 20\npost_url = \"/charge\"\nstripe_token = \"pk_test_1\"\nproduct = \"W\"\n[[prices]]\n  text = \"10$\"\n  currency = \"usd\"\n+++\n",
		"content/portfolio/index.md":      "+++\nheadless = false\n+++\n",
		"content/portfolio/portfolio.md":  "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/portfolio/portfolio/i.md": "+++\ntitle = \"Item 1\"\nweight = 10\n+++\n",
		"content/pricing/index.md":        "+++\nheadless = false\n+++\n",
		"content/pricing/pricing.md":      "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
		"content/pricing/pricing/p1.md":   "+++\ntitle = \"Plan 1\"\nprice = \"$10\"\nweight = 10\n+++\n",
		"content/nav-search/index.md":     "+++\nheadless = false\n+++\n",
		"content/nav-search/nav.md":       "+++\nfragment = \"nav\"\nweight = 0\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/search/index.md":         "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/doc/index.md":            "+++\nheadless = false\n+++\n",
		"content/doc/content.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Doc\"\n[sidebar]\n  align = \"left\"\n+++\n## One\n\nText\n\n## Two\n\nMore\n",
		"content/doc/toc.md":              "+++\nfragment = \"toc\"\nslot = \"content/sidebar\"\nweight = 10\n+++\n",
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
		".modal-background",
		".search-results-full-container",
		".submit-price-display",
		".toc",
		"#generic-success",
	}
	for _, bundle := range []string{devBundle, prodBundle} {
		if strings.Contains(bundle, ".custom-override-marker") {
			t.Fatalf("main style bundle should not contain custom.css")
		}
		for _, sel := range excludedSelectors {
			if strings.Contains(bundle, sel) {
				t.Fatalf("main style bundle should not contain fragment selector %q", sel)
			}
		}
	}

	synaFragmentCSSHrefs := func(pubDir, relPage string) []string {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, relPage))
		head := dom.FindOne(testkit.Query{Tag: "head"})
		var out []string
		for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" && strings.Contains(l.Attr("href"), "/styles/syna/") {
				out = append(out, l.Attr("href"))
			}
		}
		return out
	}

	if got := synaFragmentCSSHrefs(pubDev, "index.html"); len(got) != 0 {
		t.Fatalf("dev home should have no fragment CSS, got %v", got)
	}
	if got := synaFragmentCSSHrefs(pubProd, "index.html"); len(got) != 0 {
		t.Fatalf("prod home should have no fragment CSS, got %v", got)
	}

	devExpected := map[string][]string{
		"faq/index.html":        {"/styles/syna/faq.css"},
		"forms/index.html":      {"/styles/syna/form.css", "/styles/syna/stripe.css"},
		"portfolio/index.html":  {"/styles/syna/portfolio.css", "/styles/syna/modal.css"},
		"pricing/index.html":    {"/styles/syna/pricing.css"},
		"nav-search/index.html": {"/styles/syna/search.css"},
		"search/index.html":     {"/styles/syna/search.css"},
		"doc/index.html":        {"/styles/syna/toc.css"},
	}
	for relPage, wantSuffixes := range devExpected {
		hrefs := synaFragmentCSSHrefs(pubDev, relPage)
		if len(hrefs) != len(wantSuffixes) {
			t.Fatalf("dev %s fragment CSS = %v, want %v", relPage, hrefs, wantSuffixes)
		}
		for _, suf := range wantSuffixes {
			found := false
			for _, h := range hrefs {
				if strings.HasSuffix(h, suf) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("dev %s missing suffix %q in %v", relPage, suf, hrefs)
			}
		}
	}

	prodExpected := map[string][]string{
		"faq/index.html":        {"faq"},
		"forms/index.html":      {"form", "stripe"},
		"portfolio/index.html":  {"portfolio", "modal"},
		"pricing/index.html":    {"pricing"},
		"nav-search/index.html": {"search"},
		"search/index.html":     {"search"},
		"doc/index.html":        {"toc"},
	}
	for relPage, wantNames := range prodExpected {
		hrefs := synaFragmentCSSHrefs(pubProd, relPage)
		if len(hrefs) != len(wantNames) {
			t.Fatalf("prod %s fragment CSS = %v, want %v", relPage, hrefs, wantNames)
		}
		for _, name := range wantNames {
			found := false
			for _, h := range hrefs {
				if strings.Contains(h, "/styles/syna/"+name+".min.") && strings.HasSuffix(h, ".css") {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("prod %s missing fingerprinted %q in %v", relPage, name, hrefs)
			}
		}
	}

	allStylesheetHrefs := func(pubDir, relPage string) []string {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, relPage))
		head := dom.FindOne(testkit.Query{Tag: "head"})
		var out []string
		for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" {
				out = append(out, l.Attr("href"))
			}
		}
		return out
	}
	indexOf := func(hrefs []string, sub string) int {
		for i, h := range hrefs {
			if strings.Contains(h, sub) {
				return i
			}
		}
		return -1
	}
	customRe := map[string]*regexp.Regexp{
		"dev":  regexp.MustCompile(`/custom\.css$`),
		"prod": regexp.MustCompile(`/custom\.min\.[0-9a-f]+\.css$`),
	}
	pages := []string{"index.html"}
	for p := range devExpected {
		pages = append(pages, p)
	}
	for env, pubDir := range map[string]string{"dev": pubDev, "prod": pubProd} {
		styleSub := "/style.css"
		if env == "prod" {
			styleSub = "/style.min."
		}
		for _, relPage := range pages {
			hrefs := allStylesheetHrefs(pubDir, relPage)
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
			for _, pair := range [][2]string{{"portfolio", "modal"}, {"form", "stripe"}} {
				a, b := indexOf(hrefs, "/styles/syna/"+pair[0]), indexOf(hrefs, "/styles/syna/"+pair[1])
				if a >= 0 && b >= 0 && a > b {
					t.Fatalf("%s %s: %s must precede %s in %v", env, relPage, pair[0], pair[1], hrefs)
				}
			}
		}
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

	hasFAQCSS := func(relPage string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, relPage))
		for _, l := range dom.FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" && strings.Contains(l.Attr("href"), "/styles/syna/faq") {
				return true
			}
		}
		return false
	}
	if !hasFAQCSS("index.html") {
		t.Fatalf("index.html should load faq.css for _global/global_faq.md")
	}
	if hasFAQCSS("quiet/index.html") {
		t.Fatalf("quiet/index.html with hide=true should not load faq.css")
	}
}

func TestHeadFragmentLocalOGImage(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/flat/index.md":         "+++\ntitle = \"Flat\"\n+++\n",
		"content/flat/body.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"FLAT\"\n[asset]\n  image = \"local.png\"\n+++\n",
		"content/bundle/index.md":       "+++\ntitle = \"Bundle\"\n+++\n",
		"content/bundle/body/index.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BUNDLE\"\n[asset]\n  image = \"frag.png\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"content/flat/local.png":       testkit.PNG1x1,
		"content/bundle/body/frag.png": testkit.PNG1x1,
	}))

	cases := []struct {
		page    string
		wantImg string
	}{
		{"flat/index.html", "https://example.test/flat/local.png"},
		{"bundle/index.html", "https://example.test/bundle/body/frag.png"},
	}
	for _, tc := range cases {
		html := testkit.ReadPublicFile(t, pub, tc.page)
		if strings.Contains(html, "%!s(<nil>)") {
			t.Fatalf("%s contains %%!s(<nil>)", tc.page)
		}
		dom := testkit.ParseHTML(html)
		var ogImg, twImg string
		for _, m := range dom.FindAll(testkit.Query{Tag: "meta"}) {
			if m.Attr("property") == "og:image" {
				ogImg = m.Attr("content")
			}
			if m.Attr("name") == "twitter:image" {
				twImg = m.Attr("content")
			}
		}
		if ogImg != tc.wantImg || twImg != tc.wantImg {
			t.Fatalf("%s og:image=%q twitter:image=%q, want %q", tc.page, ogImg, twImg, tc.wantImg)
		}
	}
}
