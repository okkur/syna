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

	metaMaps := func(htmlText, label string) ([]*testkit.HTMLNode, map[string]string, map[string]string) {
		t.Helper()
		dom := testkit.ParseHTML(htmlText)
		head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, label+" <head>")
		metas := head.FindAll(testkit.Query{Tag: "meta"})
		byName := make(map[string]string)
		byProp := make(map[string]string)
		for _, m := range metas {
			if m.HasAttr("name") {
				k := m.Attr("name")
				if prev, dup := byName[k]; dup {
					t.Fatalf("%s: duplicate <meta name=%q> (%q and %q)", label, k, prev, m.Attr("content"))
				}
				byName[k] = m.Attr("content")
			}
			if m.HasAttr("property") {
				k := m.Attr("property")
				if prev, dup := byProp[k]; dup {
					t.Fatalf("%s: duplicate <meta property=%q> (%q and %q)", label, k, prev, m.Attr("content"))
				}
				byProp[k] = m.Attr("content")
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
		metas, byName, byProp := metaMaps(testkit.ReadPublicFile(t, unsetPub, rel), "unset/"+rel)
		assertNoEmptyMeta(metas, rel)
		for _, k := range []string{"description", "twitter:description", "twitter:image", "author"} {
			if _, ok := byName[k]; ok {
				t.Fatalf("%s unexpectedly has meta name=%q", rel, k)
			}
		}
		for _, k := range []string{"og:image", "og:description"} {
			if _, ok := byProp[k]; ok {
				t.Fatalf("%s unexpectedly has meta property=%q", rel, k)
			}
		}
		if byName["twitter:card"] != "summary" {
			t.Fatalf("%s twitter:card = %q, want summary", rel, byName["twitter:card"])
		}
		if byName["twitter:url"] == "" {
			t.Fatalf("%s missing twitter:url", rel)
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
	metas, byName, byProp := metaMaps(testkit.ReadPublicFile(t, siteMetaPub, "index.html"), "site-meta/index.html")
	assertNoEmptyMeta(metas, "site-meta/index.html")
	if byName["description"] != "SITE_SOCIAL_DESC" || byName["twitter:description"] != "SITE_SOCIAL_DESC" || byProp["og:description"] != "SITE_SOCIAL_DESC" {
		t.Fatalf("unexpected site descriptions: name=%v prop=%v", byName, byProp)
	}
	if byProp["og:image"] != "https://example.test/images/site-card.png" || byName["twitter:image"] != "https://example.test/images/site-card.png" {
		t.Fatalf("unexpected site social images: og=%q tw=%q", byProp["og:image"], byName["twitter:image"])
	}
	if byName["twitter:card"] != "summary_large_image" {
		t.Fatalf("twitter:card = %q, want summary_large_image", byName["twitter:card"])
	}
	if byName["twitter:url"] != "https://example.test/" {
		t.Fatalf("twitter:url = %q, want https://example.test/", byName["twitter:url"])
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
	metas, byName, byProp = metaMaps(testkit.ReadPublicFile(t, contentMetaPub, "index.html"), "content-meta/index.html")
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
		head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
		byName := make(map[string]string)
		byProp := make(map[string]string)
		for _, m := range head.FindAll(testkit.Query{Tag: "meta"}) {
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
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/sec/_index.md":       "+++\n+++\n",
		"content/sec/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/sec/_index/a.md":     "+++\nfragment = \"content\"\nweight = 10\nhide = true\ntitle = \"HIDDEN_T\"\n+++\nhidden\n",
		"content/sec/_index/b.md":     "+++\nfragment = \"content\"\nweight = 15\ndisabled = true\ntitle = \"DIS_T\"\n+++\ndisabled\n",
		"content/sec/_index/c.md":     "+++\nfragment = \"content\"\nweight = 20\ntitle = \"VISIBLE_T\"\n+++\nvisible\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	secHTML := testkit.ReadPublicFile(t, pub, "sec/index.html")
	secDOM := testkit.ParseHTML(secHTML)
	wantTitle := "VISIBLE_T \u00b7 Syna Test"
	titleEl := testkit.MustFindOne(t, secDOM, testkit.Query{Tag: "title"}, "sec <title>")
	if titleEl.Text() != wantTitle {
		t.Fatalf("<title> = %q, want %q", titleEl.Text(), wantTitle)
	}
	twTitle := testkit.MustFindOne(t, secDOM, testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "twitter:title"}}, "sec twitter:title").Attr("content")
	if twTitle != wantTitle {
		t.Fatalf("twitter:title = %q, want %q", twTitle, wantTitle)
	}
	ldEl := testkit.MustFindOne(t, secDOM, testkit.Query{Tag: "script", Attrs: map[string]string{"type": "application/ld+json"}}, "sec JSON-LD")
	var ldObj map[string]any
	if err := json.Unmarshal([]byte(ldEl.Text()), &ldObj); err != nil {
		t.Fatalf("invalid sec JSON-LD: %v", err)
	}
	if ldObj["name"] != "VISIBLE_T" {
		t.Fatalf("JSON-LD name = %v, want VISIBLE_T", ldObj["name"])
	}
	if strings.Contains(ldEl.Text(), "HIDDEN_T") || strings.Contains(ldEl.Text(), "DIS_T") {
		t.Fatalf("hidden/disabled title leaked into JSON-LD: %s", ldEl.Text())
	}

	idxRaw := testkit.ReadPublicFile(t, pub, "index.json")
	var idxEntries []struct {
		Title     string `json:"title"`
		Permalink string `json:"permalink"`
	}
	if err := json.Unmarshal([]byte(idxRaw), &idxEntries); err != nil {
		t.Fatalf("invalid index.json: %v\n%s", err, idxRaw)
	}
	foundSec := false
	for _, e := range idxEntries {
		if strings.Contains(e.Title, "HIDDEN_T") || strings.Contains(e.Title, "DIS_T") {
			t.Fatalf("hidden/disabled title leaked into index.json entry: %+v", e)
		}
		if strings.HasSuffix(e.Permalink, "/sec/") && e.Title == "VISIBLE_T" {
			foundSec = true
		}
	}
	if !foundSec {
		t.Fatalf("index.json missing /sec/ entry with title VISIBLE_T: %+v", idxEntries)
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
	head := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, customPub, "index.html")), testkit.Query{Tag: "head"}, "custom <head>")
	links := head.FindAll(testkit.Query{Tag: "link"})

	hasExactLink := func(rel, href, typ, sizes string) bool {
		for _, l := range links {
			if l.Attr("rel") != rel || l.Attr("href") != href {
				continue
			}
			if typ == "" {
				if l.HasAttr("type") {
					continue
				}
			} else if l.Attr("type") != typ {
				continue
			}
			if sizes == "" {
				if l.HasAttr("sizes") {
					continue
				}
			} else if l.Attr("sizes") != sizes {
				continue
			}
			return true
		}
		return false
	}

	if !hasExactLink("shortcut icon", "/custom.ico", "image/x-icon", "") {
		t.Fatalf("missing custom shortcut icon link")
	}
	if !hasExactLink("icon", "/custom.ico", "image/x-icon", "16x16 32x32") {
		t.Fatalf("missing sized ico icon link")
	}
	if !hasExactLink("icon", "/custom.png", "", "") {
		t.Fatalf("missing custom png icon link")
	}
	if !hasExactLink("apple-touch-icon-precomposed", "/custom.png", "", "") {
		t.Fatalf("missing custom apple-touch-icon-precomposed link")
	}
	if !hasExactLink("icon", "/custom.svg", "image/svg+xml", "") {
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
	head = testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, fallbackPub, "index.html")), testkit.Query{Tag: "head"}, "fallback <head>")
	links = head.FindAll(testkit.Query{Tag: "link"})
	if !hasExactLink("icon", "/favicon.png", "", "") ||
		!hasExactLink("apple-touch-icon-precomposed", "/favicon.png", "", "") ||
		!hasExactLink("icon", "/favicon.svg", "image/svg+xml", "") {
		t.Fatalf("missing default fallback favicon links")
	}
	if hasScriptText(head, "enabledUnsafeEvents") {
		t.Fatalf("did not expect enabledUnsafeEvents in fallback <head> script")
	}
	if hasScriptText(head, "disableUrlEvents") {
		t.Fatalf("did not expect disableUrlEvents in fallback <head> script")
	}

	// urlEvents = false emits disableUrlEvents: true,
	noURLPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"NOURL\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params]\n  urlEvents = false\n"))
	noURLHead := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, noURLPub, "index.html")), testkit.Query{Tag: "head"}, "noURL <head>")
	if !hasScriptText(noURLHead, "disableUrlEvents: true,") {
		t.Fatalf("expected disableUrlEvents: true, in <head> script when urlEvents = false")
	}

	// Single-variant favicon configs suppress default /favicon.png + /favicon.svg fallback
	onlySVG := strings.ReplaceAll(testkit.BaseConfig("", ""), "  favicon = \"favicon.ico\"\n", "  favicon_svg = \"only.svg\"\n")
	onlySVGPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               onlySVG,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FAV\"\n+++\n",
	})
	links = testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, onlySVGPub, "index.html")), testkit.Query{Tag: "head"}, "onlySVG <head>").FindAll(testkit.Query{Tag: "link"})
	if !hasExactLink("icon", "/only.svg", "image/svg+xml", "") ||
		hasExactLink("icon", "/favicon.png", "", "") ||
		hasExactLink("shortcut icon", "/favicon.ico", "image/x-icon", "") {
		t.Fatalf("only favicon_svg should emit /only.svg and omit default fallback links")
	}

	onlyICO := strings.ReplaceAll(testkit.BaseConfig("", ""), "  favicon = \"favicon.ico\"\n", "  favicon = \"only.ico\"\n")
	onlyICOPub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":               onlyICO,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FAV\"\n+++\n",
	})
	links = testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, onlyICOPub, "index.html")), testkit.Query{Tag: "head"}, "onlyICO <head>").FindAll(testkit.Query{Tag: "link"})
	if !hasExactLink("shortcut icon", "/only.ico", "image/x-icon", "") ||
		!hasExactLink("icon", "/only.ico", "image/x-icon", "") ||
		hasExactLink("icon", "/favicon.png", "", "") ||
		hasExactLink("icon", "/favicon.svg", "image/svg+xml", "") {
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
	testkit.AssertBalancedHTML(t, homeHTML, "hidden/index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	if strings.Contains(homeHTML, "HIDDEN_DESC_SECRET") || strings.Contains(homeHTML, "SECRET_AUTHOR") {
		t.Fatal("hide=true fragments must not leak into <head> meta tags or JSON-LD")
	}
	heroImg := testkit.MustFindOne(t, testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "header", ID: "hero"}, "home #hero"), testkit.Query{Tag: "img"}, "home #hero img")
	if heroImg.Attr("src") != "/_global/global.png" {
		t.Fatalf("monolingual site hero img src = %q, want /_global/global.png", heroImg.Attr("src"))
	}
	secHTML := testkit.ReadPublicFile(t, pub, "sec/index.html")
	secTitle := testkit.MustFindOne(t, testkit.ParseHTML(secHTML), testkit.Query{Tag: "title"}, "sec <title>")
	if secTitle.Text() != "SEC_INDEX_TITLE \u00b7 Syna Test" {
		t.Fatalf("expected untitled section <title> = 'SEC_INDEX_TITLE · Syna Test', got %q", secTitle.Text())
	}
	subHTML := testkit.ReadPublicFile(t, pub, "sub/index.html")
	if strings.Contains(subHTML, "HIDDEN_AUTHOR") {
		t.Fatal("hide=true author fragment must not leak into JSON-LD")
	}
}

func TestHeadEmptyTitlesAndRelativeSiteImage(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"H\"\n+++\n",
		"content/blank/index.md":  "+++\n+++\n",
		"content/blank/body.md":   "+++\nfragment = \"content\"\nweight = 10\n+++\nBody only\n",
	}, testkit.WithExtraConfig("\n[params]\n  image = \"/images/og.png\"\n"))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	homeTitle := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "title"}, "home <title>").Text()
	if homeTitle != "Syna Test" {
		t.Fatalf("expected empty home title to fall back to Site.Title, got %q", homeTitle)
	}
	ogImg := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "meta", Attrs: map[string]string{"property": "og:image"}}, "home og:image")
	if ogImg.Attr("content") != "https://example.test/images/og.png" {
		t.Fatalf("expected relative Site.Params.image normalized via absURL, got %q", ogImg.Attr("content"))
	}

	blankDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blank/index.html"))
	blankTitle := testkit.MustFindOne(t, blankDOM, testkit.Query{Tag: "title"}, "blank <title>").Text()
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
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":       "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"EN\"\n+++\n",
		"content/de/_index.md":         "+++\ntitle = \"Start\"\n+++\n",
		"content/de/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/de/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DE\"\n[asset]\n  image = \"de-card.png\"\n+++\nBody\n",
		"content/articles/p1.md":       "+++\nfragment = \"content\"\ntitle = \"One\"\ncategories = [\"guides\"]\n+++\nBody\n",
	}, testkit.WithExtraConfig(langCfg), testkit.WithBinaryFiles(map[string][]byte{
		"static/images/de-card.png": testkit.PNG1x1,
	}))

	deDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "de/index.html"))
	deHTML := testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "html"}, "de <html>")
	if deHTML.Attr("lang") != "de" {
		t.Fatalf("expected <html lang=\"de\"> fallback when locale omitted, got %q", deHTML.Attr("lang"))
	}
	ogDe := testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "meta", Attrs: map[string]string{"property": "og:image"}}, "de og:image")
	if ogDe.Attr("content") != "https://example.test/images/de-card.png" {
		t.Fatalf("expected multilingual DE og:image https://example.test/images/de-card.png, got %q", ogDe.Attr("content"))
	}

	termDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "categories/guides/index.html"))
	canon := testkit.MustFindOne(t, termDOM, testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "canonical"}}, "term canonical")
	if canon.Attr("href") != "https://example.test/categories/guides/" {
		t.Fatalf("expected taxonomy term canonical https://example.test/categories/guides/, got %q", canon.Attr("href"))
	}
	ld := testkit.MustFindOne(t, termDOM, testkit.Query{Tag: "script", Attrs: map[string]string{"type": "application/ld+json"}}, "term JSON-LD")
	var ldObj map[string]any
	if err := json.Unmarshal([]byte(ld.Text()), &ldObj); err != nil {
		t.Fatalf("invalid term JSON-LD: %v", err)
	}
	if ldObj["@type"] != "WebPage" || ldObj["url"] != "https://example.test/categories/guides/" {
		t.Fatalf("unexpected taxonomy term JSON-LD: %+v", ldObj)
	}
	artDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "articles/index.html"))
	artTitle := testkit.MustFindOne(t, artDOM, testkit.Query{Tag: "title"}, "articles <title>")
	if strings.TrimSpace(artTitle.Text()) != "Articles \u00b7 Syna Test" {
		t.Fatalf("auto-section articles/index.html <title> = %q, want 'Articles · Syna Test'", artTitle.Text())
	}
}

func TestHeadRSSAutodiscovery(t *testing.T) {
	t.Parallel()

	rssLinks := func(pubDir, rel string) []*testkit.HTMLNode {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, rel))
		head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, rel+" <head>")
		var out []*testkit.HTMLNode
		for _, ln := range head.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "alternate"}}) {
			if ln.Attr("type") == "application/json" {
				t.Fatalf("%s unexpectedly emitted JSON alternate link: %+v", rel, ln.Attrs)
			}
			if ln.Attr("type") == "application/rss+xml" {
				out = append(out, ln)
			}
		}
		return out
	}

	// 1. No RSS links when disableKinds includes "rss" (without explicit frontmatter outputs override)
	disabledPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":   "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/p1/index.md": "+++\ntitle = \"Post\"\ndate = \"2026-03-10\"\n+++\nBody\n",
	})
	for _, rel := range []string{"index.html", "blog/index.html", "blog/p1/index.html", "404.html"} {
		if links := rssLinks(disabledPub, rel); len(links) != 0 {
			t.Fatalf("disabled RSS site %s emitted unexpected RSS links: %+v", rel, links)
		}
	}

	// 2. Active RSS site with home JSON+RSS, opt-in blog section, non-RSS docs section, nested post, rss=false opt-out
	cfg := strings.Replace(
		testkit.BaseConfig("", ""),
		`disableKinds = ["rss", "taxonomy"]`,
		"[outputs]\n  home = [\"HTML\", \"JSON\", \"RSS\"]\n  section = [\"HTML\"]\n  taxonomy = [\"HTML\"]\n  term = [\"HTML\", \"RSS\"]\n",
		1,
	)
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                            cfg,
		"content/_index.md":                    "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":               "+++\ntitle = \"Blog\"\noutputs = [\"HTML\", \"RSS\"]\n+++\n",
		"content/blog/post/index.md":           "+++\ntitle = \"Post\"\ndate = \"2026-03-10\"\ncategories = [\"Guides\"]\n+++\nBody\n",
		"content/blog/sub/_index.md":           "+++\ntitle = \"Sub\"\n+++\n",
		"content/blog/sub/nested/index.md":     "+++\ntitle = \"Nested\"\ndate = \"2026-03-09\"\n+++\nBody\n",
		"content/blog/optout/index.md":         "+++\ntitle = \"Opt Out\"\ndate = \"2026-03-08\"\nrss = false\n+++\nBody\n",
		"content/blog/private/_index.md":       "+++\ntitle = \"Private\"\nrss = false\n+++\n",
		"content/blog/private/secret/index.md": "+++\ntitle = \"Secret\"\ndate = \"2026-03-07\"\n+++\nBody\n",
		"content/docs/_index.md":               "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/guide/index.md":          "+++\ntitle = \"Guide\"\ndate = \"2026-03-06\"\n+++\nBody\n",
	})

	cases := []struct {
		rel       string
		wantHref  string
		wantTitle string
	}{
		{"index.html", "https://example.test/index.xml", "Syna Test"},
		{"blog/index.html", "https://example.test/blog/index.xml", "Blog \u00b7 Syna Test"},
		{"blog/post/index.html", "https://example.test/blog/index.xml", "Blog \u00b7 Syna Test"},
		{"blog/sub/nested/index.html", "https://example.test/blog/index.xml", "Blog \u00b7 Syna Test"},
		{"categories/guides/index.html", "https://example.test/categories/guides/index.xml", "Guides \u00b7 Syna Test"},
		{"docs/index.html", "https://example.test/index.xml", "Syna Test"},
		{"docs/guide/index.html", "https://example.test/index.xml", "Syna Test"},
	}
	for _, tc := range cases {
		links := rssLinks(pub, tc.rel)
		if len(links) != 1 {
			t.Fatalf("%s: expected 1 RSS link, got %d", tc.rel, len(links))
		}
		if got := links[0].Attr("href"); got != tc.wantHref {
			t.Fatalf("%s: RSS href = %q, want %q", tc.rel, got, tc.wantHref)
		}
		if got := links[0].Attr("title"); got != tc.wantTitle {
			t.Fatalf("%s: RSS title = %q, want %q", tc.rel, got, tc.wantTitle)
		}
	}

	for _, rel := range []string{"blog/optout/index.html", "blog/private/secret/index.html", "404.html"} {
		if links := rssLinks(pub, rel); len(links) != 0 {
			t.Fatalf("%s unexpectedly emitted RSS links: %+v", rel, links)
		}
	}
}
