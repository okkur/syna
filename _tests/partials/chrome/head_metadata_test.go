package chrome

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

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

func TestUntitledPageTitleSkipsHiddenAndDisabledContentFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/sec/_index.md":    "+++\n+++\n",
		"content/sec/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/sec/_index/a.md":  "+++\nfragment = \"content\"\nweight = 10\nhide = true\ntitle = \"HIDDEN_T\"\n+++\nhidden\n",
		"content/sec/_index/b.md":  "+++\nfragment = \"content\"\nweight = 15\ndisabled = true\ntitle = \"DIS_T\"\n+++\ndisabled\n",
		"content/sec/_index/c.md":  "+++\nfragment = \"content\"\nweight = 20\ntitle = \"VISIBLE_T\"\n+++\nvisible\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	secHTML := testkit.ReadPublicFile(t, pub, "sec/index.html")
	secDOM := testkit.ParseHTML(secHTML)
	titleText := secDOM.FindOne(testkit.Query{Tag: "title"}).Text()
	if !strings.Contains(titleText, "VISIBLE_T") || strings.Contains(titleText, "HIDDEN_T") || strings.Contains(titleText, "DIS_T") {
		t.Fatalf("unexpected <title>: %q", titleText)
	}
	twTitle := secDOM.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "twitter:title"}}).Attr("content")
	if !strings.Contains(twTitle, "VISIBLE_T") || strings.Contains(twTitle, "HIDDEN_T") || strings.Contains(twTitle, "DIS_T") {
		t.Fatalf("unexpected twitter:title: %q", twTitle)
	}
	ldJSON := secDOM.FindOne(testkit.Query{Tag: "script", Attrs: map[string]string{"type": "application/ld+json"}}).Text()
	if !strings.Contains(ldJSON, "VISIBLE_T") || strings.Contains(ldJSON, "HIDDEN_T") || strings.Contains(ldJSON, "DIS_T") {
		t.Fatalf("unexpected JSON-LD: %q", ldJSON)
	}
	idxRaw := testkit.ReadPublicFile(t, pub, "index.json")
	if !strings.Contains(idxRaw, `"title":"VISIBLE_T"`) || strings.Contains(idxRaw, "HIDDEN_T") || strings.Contains(idxRaw, "DIS_T") {
		t.Fatalf("unexpected index.json: %s", idxRaw)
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

func TestHeadSEOCanonicalHreflangNoindexAndJSONLD(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n" +
		"[params]\n  name = \"Okkur Labs\"\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n" +
			"[asset]\n  text = \"Brand\"\n[breadcrumb]\n  display = true\n  level = 1\n+++\n",
		"content/_index.md":         "+++\ntitle = \"Home\"\ndescription = \"Home desc\"\n+++\n",
		"content/_index.de.md":      "+++\ntitle = \"Start\"\ndescription = \"Start desc\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":    "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":    "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/post/index.md": "+++\ntitle = \"Post Title\"\ndate = \"2025-06-01\"\n+++\n",
		"content/blog/post/content.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"[asset]\n  image = \"hero.png\"\n+++\nPost summary text.\n",
	}, testkit.WithExtraConfig(langCfg), testkit.WithBinaryFiles(map[string][]byte{
		"content/blog/post/hero.png": testkit.PNG1x1,
	}))

	parseLD := func(dom *testkit.HTMLNode) []map[string]any {
		t.Helper()
		var out []map[string]any
		for _, s := range dom.FindAll(testkit.Query{Tag: "script", Attrs: map[string]string{"type": "application/ld+json"}}) {
			var m map[string]any
			if err := json.Unmarshal([]byte(s.Text()), &m); err != nil {
				t.Fatalf("invalid JSON-LD %q: %v", s.Text(), err)
			}
			out = append(out, m)
		}
		return out
	}

	// 1. Home page: canonical, hreflang en-US/de-DE/x-default, WebSite + SearchAction JSON-LD
	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	canon := homeDOM.FindOne(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "canonical"}})
	if canon == nil || canon.Attr("href") != "https://example.test/" {
		t.Fatalf("home canonical = %+v", canon)
	}
	hreflangs := make(map[string]string)
	for _, l := range homeDOM.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "alternate"}}) {
		hreflangs[l.Attr("hreflang")] = l.Attr("href")
	}
	if hreflangs["en-US"] != "https://example.test/" || hreflangs["de-DE"] != "https://example.test/de/" || hreflangs["x-default"] != "https://example.test/" {
		t.Fatalf("unexpected home hreflang map: %v", hreflangs)
	}
	homeLD := parseLD(homeDOM)
	if len(homeLD) != 1 || homeLD[0]["@type"] != "WebSite" || homeLD[0]["potentialAction"] == nil {
		t.Fatalf("unexpected home JSON-LD: %v", homeLD)
	}

	// 2. Article page: canonical, Article + BreadcrumbList JSON-LD
	postDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/post/index.html"))
	postCanon := postDOM.FindOne(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "canonical"}})
	if postCanon == nil || postCanon.Attr("href") != "https://example.test/blog/post/" {
		t.Fatalf("post canonical = %+v", postCanon)
	}
	postLD := parseLD(postDOM)
	if len(postLD) != 2 || postLD[0]["@type"] != "Article" || postLD[0]["headline"] != "Post Title" ||
		postLD[0]["datePublished"] == nil || postLD[0]["image"] != "https://example.test/blog/post/hero.png" ||
		postLD[1]["@type"] != "BreadcrumbList" {
		t.Fatalf("unexpected post JSON-LD: %v", postLD)
	}

	// 3. Section page: WebPage JSON-LD
	blogLD := parseLD(testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/index.html")))
	if len(blogLD) < 1 || blogLD[0]["@type"] != "WebPage" {
		t.Fatalf("unexpected blog section JSON-LD: %v", blogLD)
	}

	// 4. 404 page: noindex, no canonical, no JSON-LD
	dom404 := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "404.html"))
	robots := dom404.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "robots"}})
	if robots == nil || robots.Attr("content") != "noindex" {
		t.Fatalf("404 missing robots noindex: %+v", robots)
	}
	if dom404.FindOne(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "canonical"}}) != nil {
		t.Fatal("404 must not emit canonical link")
	}
	if len(parseLD(dom404)) != 0 {
		t.Fatal("404 must not emit JSON-LD")
	}
}

func TestHeadHiddenFragmentsMonolingualGlobalImageAndUntitledSectionTitle(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":        "+++\nheadless = true\n+++\n",
		"content/_global/hero.md":         "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"GLOBAL_HERO\"\n[asset]\n  image = \"global.png\"\n+++\n",
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/hidden_auth.md":   "+++\nfragment = \"author\"\nweight = 15\nhide = true\nname = \"SECRET_AUTHOR\"\n+++\n",
		"content/_index/hidden_body.md":   "+++\nfragment = \"content\"\nweight = 20\nhide = true\ntitle = \"HIDDEN\"\n+++\nHIDDEN_DESC_SECRET\n",
		"content/sec/_index.md":           "+++\n+++\n",
		"content/sec/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/sec/_index/content.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"SEC_INDEX_TITLE\"\n+++\nVisible body\n",
		"content/sub/index.md":            "+++\ntitle = \"Sub\"\n+++\n",
		"content/sub/hidden_author.md":    "+++\nfragment = \"author\"\nweight = 10\nhide = true\nname = \"HIDDEN_AUTHOR\"\n+++\n",
		"content/sub/body.md":             "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Sub\"\n+++\nSub body\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"content/_global/global.png": testkit.PNG1x1,
	}))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	if strings.Contains(homeHTML, "HIDDEN_DESC_SECRET") || strings.Contains(homeHTML, "SECRET_AUTHOR") {
		t.Fatal("hide=true fragments must not leak into <head> meta tags or JSON-LD")
	}
	if !strings.Contains(homeHTML, "/_global/global.png") {
		t.Fatal("monolingual site should resolve co-located content/_global/global.png")
	}
	secHTML := testkit.ReadPublicFile(t, pub, "sec/index.html")
	secTitle := testkit.ParseHTML(secHTML).FindOne(testkit.Query{Tag: "title"})
	if secTitle == nil || !strings.Contains(secTitle.Text(), "SEC_INDEX_TITLE") {
		t.Fatalf("expected untitled section to pick title from _index/content.md, got %q", secTitle.Text())
	}
	subHTML := testkit.ReadPublicFile(t, pub, "sub/index.html")
	if strings.Contains(subHTML, "HIDDEN_AUTHOR") {
		t.Fatal("hide=true author fragment must not leak into JSON-LD")
	}
}

func TestHeadEmptyTitlesAndRelativeSiteImage(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":   "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"H\"\n+++\n",
		"content/blank/index.md":   "+++\n+++\n",
		"content/blank/body.md":    "+++\nfragment = \"content\"\nweight = 10\n+++\nBody only\n",
	}, testkit.WithExtraConfig("\n[params]\n  image = \"/images/og.png\"\n"))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	homeTitle := homeDOM.FindOne(testkit.Query{Tag: "title"}).Text()
	if homeTitle != "Syna Test" {
		t.Fatalf("expected empty home title to fall back to Site.Title, got %q", homeTitle)
	}
	ogImg := homeDOM.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"property": "og:image"}})
	if ogImg == nil || ogImg.Attr("content") != "https://example.test/images/og.png" {
		t.Fatalf("expected relative Site.Params.image normalized via absURL, got %v", ogImg)
	}

	blankDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blank/index.html"))
	blankTitle := blankDOM.FindOne(testkit.Query{Tag: "title"}).Text()
	if strings.Contains(blankTitle, "·") || blankTitle != "Syna Test" {
		t.Fatalf("expected no stray middot when page title empty, got %q", blankTitle)
	}
}

func TestHeadMultilingualOGImageLangFallbackAndTaxonomySEO(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    weight = 1\n" +
		"  [languages.de]\n    contentDir = \"content/de\"\n    weight = 2\n" +
		"[taxonomies]\n  category = \"categories\"\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":        "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"EN\"\n+++\n",
		"content/de/_index.md":          "+++\ntitle = \"Start\"\n+++\n",
		"content/de/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/de/_index/content.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DE\"\n[asset]\n  image = \"de-card.png\"\n+++\nBody\n",
		"content/articles/p1.md":        "+++\nfragment = \"content\"\ntitle = \"One\"\ncategories = [\"guides\"]\n+++\nBody\n",
	}, testkit.WithExtraConfig(langCfg), testkit.WithBinaryFiles(map[string][]byte{
		"static/images/de-card.png": testkit.PNG1x1,
	}))

	deDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "de/index.html"))
	deHTML := deDOM.FindOne(testkit.Query{Tag: "html"})
	if deHTML == nil || deHTML.Attr("lang") != "de" {
		t.Fatalf("expected <html lang=\"de\"> fallback when locale omitted, got %+v", deHTML)
	}
	ogDe := deDOM.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"property": "og:image"}})
	if ogDe == nil || !strings.Contains(ogDe.Attr("content"), "/images/de-card.png") {
		t.Fatalf("expected multilingual DE og:image containing /images/de-card.png, got %+v", ogDe)
	}

	termDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "categories/guides/index.html"))
	canon := termDOM.FindOne(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "canonical"}})
	if canon == nil || !strings.HasSuffix(canon.Attr("href"), "/categories/guides/") {
		t.Fatalf("expected taxonomy term canonical URL, got %+v", canon)
	}
	ld := termDOM.FindOne(testkit.Query{Tag: "script", Attrs: map[string]string{"type": "application/ld+json"}})
	if ld == nil || !strings.Contains(ld.Text(), `"WebPage"`) {
		t.Fatalf("expected taxonomy term WebPage JSON-LD, got %+v", ld)
	}
	artDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "articles/index.html"))
	artTitle := artDOM.FindOne(testkit.Query{Tag: "title"})
	if artTitle == nil || strings.TrimSpace(artTitle.Text()) == "" {
		t.Fatal("expected auto-section articles/index.html to have a non-empty <title>")
	}
}
