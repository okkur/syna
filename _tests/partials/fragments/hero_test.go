package fragments

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var (
	reHeroParticlesCfg   = regexp.MustCompile(`(?s)selector:\s*"hero-particles-js",\s*config:\s*JSON\.parse\((.*?)\)`)
	reParallaxAttachment = regexp.MustCompile(`\.header-image\.parallax\s*\{[^}]*background-attachment:\s*fixed`)
	reParallaxPosition   = regexp.MustCompile(`\.header-image\.parallax\s*\{[^}]*background-position:\s*center`)
)

func TestHeroFragmentAssetTextOnlyTitlePageAndParticles(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\n" +
			"title = \"HERO_TITLE\"\nsubtitle = \"HERO_SUB\"\nparticles = true\nminHeight = \"420px\"\n" +
			"[background_asset]\n  image = \"hero-bg.png\"\n" +
			"[asset]\n  image = \"hero-bg.png\"\n  width = \"120px\"\n  height = \"80px\"\n" +
			"[[buttons]]\n  text = \"HERO_CTA\"\n  url = \"#contact\"\n  color = \"primary\"\n" +
			"[[buttons]]\n  text = \"HERO_ABOUT\"\n  url = \"/about\"\n  color = \"secondary\"\n+++\n",
		"content/_index/hero/config.json": `{"particles": {"number": {"value": 42}}}`,
		"content/_index/hero_text_only.md": "+++\nfragment = \"hero\"\nweight = 12\n" +
			"title = \"TEXT_HERO_TITLE\"\nsubtitle = \"TEXT_HERO_SUB\"\nparticles = false\n+++\n",
		"content/_index/hero_dark_text.md": "+++\nfragment = \"hero\"\nweight = 14\nbackground = \"dark\"\n" +
			"title = \"DARK_HERO\"\nsubtitle = \"Line one\\n\\nLine two\"\n+++\n",
		"content/_index/hero_dark_width.md": "+++\nfragment = \"hero\"\nweight = 15\nbackground = \"dark\"\n" +
			"title = \"DARK_WIDTH_HERO\"\n" +
			"[asset]\n  image = \"hero-bg.png\"\n  text = \"CUSTOM_HERO_ALT\"\n  width = \"150px\"\n+++\n",
		"content/docs/_index.md":         "+++\ntitle = \"Docs Section\"\n+++\n",
		"content/docs/guide/index.md":    "+++\ntitle = \"Guide Page\"\n+++\n",
		"content/docs/guide/hero_page.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle_page = true\nsubtitle = \"PAGE_SUB\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/hero-bg.png": testkit.PNG1x1,
	}))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "hero/index.html")
	dom := testkit.ParseHTML(homeHTML)

	// Strict <header id="hero">
	hero := dom.FindOne(testkit.Query{Tag: "header", ID: "hero"})
	if hero == nil || !hero.HasClass("hero") {
		t.Fatal("missing <header id=\"hero\" class=\"hero\">")
	}
	jumbo := hero.FindOne(testkit.Query{Tag: "div", Class: "jumbotron"})
	if jumbo == nil || !jumbo.HasClass("header-image") ||
		!strings.Contains(jumbo.Attr("style"), "min-height: 420px;") ||
		!strings.Contains(jumbo.Attr("style"), "background-image: url('./images/hero-bg.png')") {
		t.Fatalf("unexpected hero jumbotron: %+v", jumbo)
	}
	if hero.FindOne(testkit.Query{Tag: "div", ID: "hero-particles-js"}) == nil {
		t.Fatal("missing #hero-particles-js")
	}

	heroImg := hero.FindOne(testkit.Query{Tag: "img", Class: "hero-image"})
	if heroImg == nil || !strings.Contains(heroImg.Attr("style"), "width: 120px !important;") ||
		!strings.Contains(heroImg.Attr("style"), "height: 80px !important;") ||
		heroImg.HasAttr("width") || heroImg.HasAttr("height") ||
		heroImg.Attr("alt") != "HERO_TITLE" {
		t.Fatalf("unexpected hero image: %+v", heroImg)
	}
	if strings.Count(homeHTML, `window.syna.api.register("hero"`) != 1 {
		t.Fatalf("expected exactly 1 inline hero particle registration on homeHTML")
	}

	var heroScriptSrc string
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if src := s.Attr("src"); strings.Contains(src, "syna-hero") {
			heroScriptSrc = src
			break
		}
	}
	if heroScriptSrc == "" {
		t.Fatal("expected syna-hero script tag when particles=true")
	}
	heroBundle := testkit.ReadPublicFile(t, pub, strings.TrimLeft(heroScriptSrc, "./"))
	if len(heroBundle) == 0 {
		t.Fatal("expected non-empty syna-hero bundle")
	}
	for _, want := range []string{"tsParticles", "line_linked", "prefers-reduced-motion"} {
		if !strings.Contains(heroBundle, want) {
			t.Fatalf("expected %q in built syna-hero bundle", want)
		}
	}
	if strings.Contains(heroBundle, "vincentgarreau.com") {
		t.Fatal("did not expect legacy particles.js header in built syna-hero bundle")
	}
	if got := strings.TrimSpace(hero.FindOne(testkit.Query{Tag: "h1", Class: "hero-subtitle"}).Text()); got != "HERO_SUB" {
		t.Fatalf("hero-subtitle = %q, want HERO_SUB", got)
	}

	cta := hero.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#contact"}})
	aboutBtn := hero.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/about"}})
	if cta == nil || !cta.HasClass("anchor") || aboutBtn == nil || aboutBtn.HasClass("anchor") {
		t.Fatal("unexpected hero button anchor classes")
	}

	// Verify embedded hero/config.json parses properly
	m := reHeroParticlesCfg.FindStringSubmatch(homeHTML)
	if len(m) < 2 {
		t.Fatal("expected hero particles config JSON.parse call")
	}
	var innerJSON string
	if err := json.Unmarshal([]byte(m[1]), &innerJSON); err != nil {
		t.Fatalf("unmarshal outer JSON string %q: %v", m[1], err)
	}
	var parsedCfg map[string]any
	if err := json.Unmarshal([]byte(innerJSON), &parsedCfg); err != nil {
		t.Fatalf("unmarshal inner JSON %q: %v", innerJSON, err)
	}
	wantCfg := map[string]any{"particles": map[string]any{"number": map[string]any{"value": float64(42)}}}
	if !reflect.DeepEqual(parsedCfg, wantCfg) {
		t.Fatalf("parsed hero config = %#v, want %#v", parsedCfg, wantCfg)
	}

	// Text-only hero
	textHero := dom.FindOne(testkit.Query{Tag: "header", ID: "hero_text_only"})
	if textHero == nil || strings.Contains(homeHTML, `"class="jumbotron`) ||
		textHero.FindOne(testkit.Query{Tag: "div", Class: "particles-js"}) != nil {
		t.Fatal("unexpected text-only hero")
	}
	// Second hero on the same page downgrades its heading from h1 to h2 (single-h1 invariant)
	if got := strings.TrimSpace(textHero.FindOne(testkit.Query{Tag: "h2", Class: "hero-title"}).Text()); got != "TEXT_HERO_TITLE" {
		t.Fatalf("second hero title (expected h2) = %q", got)
	}
	if textHero.FindOne(testkit.Query{Tag: "h1"}) != nil {
		t.Fatal("second hero on same page must not emit a second h1")
	}
	if got := strings.TrimSpace(textHero.FindOne(testkit.Query{Tag: "div", Class: "hero-subtitle"}).Text()); got != "TEXT_HERO_SUB" {
		t.Fatalf("text hero subtitle = %q", got)
	}

	// title_page=true and particles=false omits syna-hero.js
	guideDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/guide/index.html"))
	pageHero := guideDOM.FindOne(testkit.Query{Tag: "header", ID: "hero_page"})
	if pageHero == nil ||
		strings.TrimSpace(pageHero.FindOne(testkit.Query{Tag: "h1", Class: "hero-page-title"}).Text()) != "Guide Page" ||
		strings.TrimSpace(pageHero.FindOne(testkit.Query{Tag: "div", Class: "hero-subtitle"}).Text()) != "PAGE_SUB" {
		t.Fatal("unexpected title_page hero")
	}
	for _, s := range guideDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-hero") {
			t.Fatalf("did not expect syna-hero script when particles=false: %s", s.Attr("src"))
		}
	}
	if strings.Contains(testkit.ReadPublicFile(t, pub, "docs/guide/index.html"), `window.syna.api.register("hero"`) {
		t.Fatalf("did not expect inline hero register() when particles=false")
	}

	darkTextHero := dom.FindOne(testkit.Query{Tag: "header", ID: "hero_dark_text"})
	darkJumbo := darkTextHero.FindOne(testkit.Query{Tag: "div", Class: "jumbotron"})
	if !darkJumbo.HasClass("bg-dark") || !darkJumbo.HasClass("mb-0") {
		t.Fatalf("expected bg-dark and mb-0 on dark hero jumbotron")
	}
	if !darkTextHero.FindOne(testkit.Query{Tag: "h2", Class: "hero-title"}).HasClass("text-white") {
		t.Fatalf("expected text-white on dark hero h2 title")
	}
	darkSub := darkTextHero.FindOne(testkit.Query{Tag: "div", Class: "hero-subtitle"})
	if darkSub == nil || !darkSub.HasClass("text-white") || len(darkSub.FindAll(testkit.Query{Tag: "p"})) != 2 {
		t.Fatalf("expected dark hero .hero-subtitle.text-white with 2 <p> paragraphs")
	}
	darkWidthHero := dom.FindOne(testkit.Query{Tag: "header", ID: "hero_dark_width"})
	darkImg := darkWidthHero.FindOne(testkit.Query{Tag: "img", Class: "hero-image"})
	if darkImg == nil || darkImg.Attr("alt") != "CUSTOM_HERO_ALT" ||
		!strings.Contains(darkImg.Attr("style"), "width: 150px !important;") ||
		strings.Contains(darkImg.Attr("style"), "height:") {
		t.Fatalf("unexpected width-only dark hero img: %+v", darkImg)
	}
	if srH1 := darkWidthHero.FindOne(testkit.Query{Tag: "h1", Class: "sr-only"}); srH1 != nil {
		t.Fatalf("subsequent image-only hero on same page must skip sr-only h1, got %+v", srH1)
	}
}

func TestHeroParallaxEnabledDisabledAndWithoutHeader(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero_default.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HERO_DEFAULT\"\n" +
			"[background_asset]\n  image = \"hero-bg.png\"\n+++\n",
		"content/_index/hero_false.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"HERO_FALSE\"\nparallax = false\n" +
			"[background_asset]\n  image = \"hero-bg.png\"\n+++\n",
		"content/_index/hero_parallax.md": "+++\nfragment = \"hero\"\nweight = 30\ntitle = \"HERO_PARALLAX\"\nparallax = true\nminHeight = \"360px\"\n" +
			"[background_asset]\n  image = \"hero-bg.png\"\n+++\n",
		"content/_index/hero_no_header.md": "+++\nfragment = \"hero\"\nweight = 40\ntitle = \"HERO_NO_HEADER\"\nparallax = true\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/hero-bg.png": testkit.PNG1x1,
	}), testkit.WithArgs("--environment", "development"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	if strings.Contains(html, "ZgotmplZ") {
		t.Fatal("found ZgotmplZ in hero parallax HTML")
	}
	dom := testkit.ParseHTML(html)

	heroJumbotron := func(id string) *testkit.HTMLNode {
		t.Helper()
		hdr := dom.FindOne(testkit.Query{Tag: "header", ID: id})
		if hdr == nil {
			t.Fatalf("missing header #%s", id)
		}
		for _, ch := range hdr.ElementChildren() {
			if ch.HasClass("jumbotron") {
				return ch
			}
		}
		t.Fatalf("missing jumbotron in #%s", id)
		return nil
	}

	defDiv := heroJumbotron("hero_default")
	if !defDiv.HasClass("header-image") || defDiv.HasClass("parallax") || strings.Contains(defDiv.Attr("style"), "background-attachment: fixed") {
		t.Fatal("unexpected hero_default jumbotron")
	}

	falseDiv := heroJumbotron("hero_false")
	if !falseDiv.HasClass("header-image") || falseDiv.HasClass("parallax") || strings.Contains(falseDiv.Attr("style"), "background-attachment: fixed") {
		t.Fatal("unexpected hero_false jumbotron")
	}

	parDiv := heroJumbotron("hero_parallax")
	parStyle := parDiv.Attr("style")
	if !parDiv.HasClass("header-image") || !parDiv.HasClass("parallax") ||
		!strings.Contains(parStyle, "min-height: 360px;") ||
		strings.Contains(parStyle, "background-attachment: fixed;") ||
		!strings.Contains(parStyle, "background-image: url(") {
		t.Fatalf("unexpected hero_parallax jumbotron: classes=%v style=%q", parDiv.Classes(), parStyle)
	}

	noHdrDiv := heroJumbotron("hero_no_header")
	if noHdrDiv.HasClass("header-image") || noHdrDiv.HasClass("parallax") || strings.Contains(noHdrDiv.Attr("style"), "background-attachment: fixed") {
		t.Fatal("unexpected hero_no_header jumbotron")
	}

	cssText := testkit.ReadPublicFile(t, pub, "style.css")
	if !reParallaxAttachment.MatchString(cssText) || !reParallaxPosition.MatchString(cssText) {
		t.Fatal("missing .header-image.parallax CSS rules in style.css")
	}
}

func TestHeroGlobalParticlesConfigSanitizedIDAndEmptyAlt(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":             "+++\nheadless = true\n+++\n",
		"content/_global/hero.v1.md":           "+++\nfragment = \"hero\"\nweight = 10\nparticles = true\n[asset]\n  image = \"hero-bg.png\"\n+++\n",
		"content/_global/hero.v1/config.json":  `{"particles":{"number":{"value":17}}}`,
		"content/_index.md":                    "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":              "+++\nheadless = true\n+++\n",
		"content/_index/content.md":            "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Body\"\n+++\nHi\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/hero-bg.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "hero-global/index.html")
	if strings.Contains(html, "<nil>") {
		t.Fatal("hero emitted <nil> in HTML")
	}
	dom := testkit.ParseHTML(html)
	hdr := dom.FindOne(testkit.Query{Tag: "header", ID: "hero-v1"})
	if hdr == nil {
		t.Fatal("missing sanitized <header id=\"hero-v1\">")
	}
	if hdr.FindOne(testkit.Query{Tag: "div", ID: "hero-v1-particles-js"}) == nil {
		t.Fatal("missing #hero-v1-particles-js")
	}
	img := testkit.MustFindOne(t, hdr, testkit.Query{Tag: "img", Class: "hero-image"}, "hero-image")
	if !img.HasAttr("alt") || img.Attr("alt") != "" {
		t.Fatalf("expected explicit empty alt=\"\" attribute without <nil>, got %+v", img.Attrs)
	}
	if srH1 := hdr.FindOne(testkit.Query{Tag: "h1", Class: "sr-only"}); srH1 == nil || strings.TrimSpace(srH1.Text()) != "Home" {
		t.Fatalf("expected <h1 class=\"sr-only\">Home</h1> on untitled image-only hero, got %+v", srH1)
	}
	if !strings.Contains(html, `selector: "hero-v1-particles-js"`) || (!strings.Contains(html, `\"value\":17`) && !strings.Contains(html, `"value":17`)) {
		t.Fatal("expected _global/hero.v1/config.json with \"value\":17 to be loaded")
	}
}

func TestHeroAlwaysEmitsAccessibleH1(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":      "+++\ntitle = \"Home\"\n+++\n",
		"content/img-text/index.md": "+++\ntitle = \"ImgText Page\"\n+++\n",
		"content/img-text/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\n[asset]\n  image = \"logo.png\"\n  text = \"Brand Wordmark\"\n+++\n",
		"content/img-titlepage/index.md": "+++\ntitle = \"TitlePage Hero\"\n+++\n",
		"content/img-titlepage/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle_page = true\n[asset]\n  image = \"logo.png\"\n  text = \"Ignored Alt\"\n+++\n",
		"content/img-sub/index.md": "+++\ntitle = \"ImgSub Page\"\n+++\n",
		"content/img-sub/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\nsubtitle = \"Visible Sub\"\n[asset]\n  image = \"logo.png\"\n+++\n",
		"content/sub-only/index.md": "+++\ntitle = \"SubOnly Page\"\n+++\n",
		"content/sub-only/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\nsubtitle = \"Only Subtitle\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/logo.png": testkit.PNG1x1,
	}))

	cases := []struct {
		page  string
		want  string
		srOnly bool
	}{
		{"img-text/index.html", "Brand Wordmark", true},
		{"img-titlepage/index.html", "TitlePage Hero", true},
		{"img-sub/index.html", "Visible Sub", false},
		{"sub-only/index.html", "Only Subtitle", false},
	}
	for _, tc := range cases {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, tc.page))
		h1s := dom.FindAll(testkit.Query{Tag: "h1"})
		if len(h1s) != 1 {
			t.Fatalf("%s: got %d <h1> elements, want 1", tc.page, len(h1s))
		}
		if got := strings.TrimSpace(h1s[0].Text()); got != tc.want {
			t.Fatalf("%s: <h1> = %q, want %q", tc.page, got, tc.want)
		}
		if h1s[0].HasClass("sr-only") != tc.srOnly {
			t.Fatalf("%s: h1 sr-only = %v, want %v", tc.page, h1s[0].HasClass("sr-only"), tc.srOnly)
		}
	}
}

func TestHeroHeadingStringDimensionsParticlesIDNoJSButtonSpanAndRootConfigLeak(t *testing.T) {
	t.Parallel()

	// 1. heading = "h2"/"H3", minHeight = 0 / bare int 320, asset bare int width/height,
	//    particles ID collision with page heading, particles + disable_js, button <span> not <div>.
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\nheading = \"h2\"\n" +
			"title = \"HERO_H2\"\nsubtitle = \"HERO_SUB_H2\"\nparticles = true\nminHeight = 320\n" +
			"[asset]\n  image = \"hero-bg.png\"\n  width = 120\n  height = 0\n" +
			"[[buttons]]\n  text = \"CTA\"\n  url = \"#contact\"\n" +
			"[[buttons]]\n  text = \"DISABLED\"\n+++\n",
		"content/_index/hero2.md": "+++\nfragment = \"hero\"\nweight = 15\nheading = \"H3\"\n" +
			"title = \"HERO_H3\"\nminHeight = 0\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 20\n+++\n## Collide {#hero-particles-js}\n",
		"content/nojs/index.md":     "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/hero.md":      "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"NOJS_HERO\"\nparticles = true\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/hero-bg.png": testkit.PNG1x1,
	}))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "hero-regression/index.html")
	dom := testkit.ParseHTML(homeHTML)

	h1 := dom.FindOne(testkit.Query{Tag: "header", ID: "hero"})
	if h1 == nil || h1.FindOne(testkit.Query{Tag: "h2", Class: "hero-subtitle"}) == nil {
		t.Fatal("expected hero with heading = \"h2\" to render <h2 class=\"hero-subtitle\">")
	}
	jumbo := h1.FindOne(testkit.Query{Tag: "div", Class: "jumbotron"})
	if jumbo == nil || !strings.Contains(jumbo.Attr("style"), "min-height: 320px;") {
		t.Fatalf("expected bare integer minHeight=320 to render min-height: 320px;, got %+v", jumbo)
	}
	img := h1.FindOne(testkit.Query{Tag: "img", Class: "hero-image"})
	if img == nil || !strings.Contains(img.Attr("style"), "width: 120px !important;") || !strings.Contains(img.Attr("style"), "height: 0 !important;") {
		t.Fatalf("expected bare int width=120 and falsy height=0 in hero img style, got %+v", img)
	}
	particlesDiv := h1.FindOne(testkit.Query{Tag: "div", Class: "hero-particles"})
	if particlesDiv == nil || particlesDiv.ID() == "hero-particles-js" {
		t.Fatalf("expected deduplicated particles div ID (not colliding hero-particles-js), got %+v", particlesDiv)
	}
	wantSelector := `selector: "` + particlesDiv.ID() + `"`
	if !strings.Contains(homeHTML, wantSelector) {
		t.Fatalf("expected hero JS registration to use deduplicated %s", wantSelector)
	}
	heroBtns := h1.FindAll(testkit.Query{Class: "btn"})
	if len(heroBtns) != 2 {
		t.Fatalf("expected 2 buttons in #hero, got %d", len(heroBtns))
	}
	for _, btn := range heroBtns {
		if btn.FindOne(testkit.Query{Tag: "div"}) != nil {
			t.Fatalf("hero button must not nest block <div> inside phrasing <%s>", btn.Tag)
		}
	}

	h2 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "hero2"}, "#hero2")
	testkit.MustFindOne(t, h2, testkit.Query{Tag: "h3", Class: "hero-title"}, "#hero2 h3.hero-title")
	jumbo2 := testkit.MustFindOne(t, h2, testkit.Query{Tag: "div", Class: "jumbotron"}, "#hero2 jumbotron")
	if !strings.Contains(jumbo2.Attr("style"), "min-height: 0;") {
		t.Fatalf("expected minHeight=0 to render min-height: 0;, got %+v", jumbo2.Attrs)
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "hero-nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	nojsHero := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "header", ID: "hero"}, "nojs #hero")
	if !strings.Contains(nojsHero.Text(), "NOJS_HERO") {
		t.Fatal("disable_js = true hero missing NOJS_HERO heading")
	}
	if strings.Contains(nojsHTML, "syna-hero") {
		t.Fatal("disable_js = true hero with particles = true must not load syna-hero.js")
	}

	// 2. Root-level content/hero.md must NOT leak root site config.json.
	siteDir := testkit.NewSiteDir(t)
	themeName := strings.TrimSpace(testkit.RepoRoot()[strings.LastIndex(testkit.RepoRoot(), "/")+1:])
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.json":      `{"baseURL":"https://example.test/","title":"SecretRoot","theme":"` + themeName + `","params":{"secret_marker":"TOP_SECRET_SITE_CFG"}}`,
		"content/index.md": "+++\ntitle = \"Home\"\n+++\n",
		"content/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\nparticles = true\n+++\n",
	}, nil)
	if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
		ExpectedWarnings: []*regexp.Regexp{regexp.MustCompile(`Using index\.md in your content's root directory`)},
	}); err != nil {
		t.Fatalf("root config.json hero build failed: %v\n%s", err, out)
	}
	rootHTML := testkit.ReadPublicFile(t, siteDir+"/public", "index.html")
	testkit.AssertBalancedHTML(t, rootHTML, "hero-root/index.html")
	testkit.MustFindOne(t, testkit.ParseHTML(rootHTML), testkit.Query{Tag: "header", ID: "hero"}, "root #hero")
	if !strings.Contains(rootHTML, "config: null") {
		t.Fatal("root-level hero.md without fragment config.json should emit config: null")
	}
	if strings.Contains(rootHTML, "TOP_SECRET_SITE_CFG") {
		t.Fatal("root-level hero.md leaked root site config.json into public HTML")
	}
}

func TestHeroParticlesRegistersWithoutFile(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	themeName := strings.TrimSpace(testkit.RepoRoot()[strings.LastIndex(testkit.RepoRoot(), "/")+1:])
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":         testkit.BaseConfig("", "https://example.test/") + "\ntheme = \"" + themeName + "\"\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		"layouts/index.html": `{{- $s := newScratch -}}{{- $s.Set "bg" "dark" -}}` +
			`{{- $ctx := dict "id" "syn-hero" "Name" "syn-hero" "Params" (dict "fragment" "hero" "title" "Syn" "particles" true) "self" (dict "Store" $s "File" nil) "root" . "Site" .Site "page" . "page_scratch" .Store -}}` +
			`{{- partial "fragments/hero.html" $ctx -}}`,
	}, nil)
	if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{}); err != nil {
		t.Fatalf("synthetic hero particles build failed: %v\n%s", err, out)
	}
	html := testkit.ReadPublicFile(t, siteDir+"/public", "index.html")
	if !strings.Contains(html, `window.syna.api.register("hero", "hero-" + fragmentName`) {
		t.Fatalf("expected nil-.File hero with particles=true to register hero JS, got:\n%s", html)
	}
	if !strings.Contains(html, `config: null`) {
		t.Fatalf("expected nil-.File hero with particles=true to emit config: null, got:\n%s", html)
	}
}

func TestHeroLegacyHeaderAliasAndPrecedence(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/legacy_static.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"LegacyStatic\"\n" +
			"[header]\n  image = \"legacy.png\"\n+++\n",
		"content/_index/legacy_fixed.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"LegacyFixed\"\nparallax = true\n" +
			"[header]\n  image = \"legacy.png\"\n+++\n",
		"content/_index/legacy_num.md": "+++\nfragment = \"hero\"\nweight = 30\ntitle = \"LegacyNum\"\n" +
			"[header]\n  image = \"legacy.png\"\n  parallax = 40\n+++\n",
		"content/_index/both_wins.md": "+++\nfragment = \"hero\"\nweight = 40\ntitle = \"BothWins\"\n" +
			"[background_asset]\n  image = \"preferred.png\"\n" +
			"[header]\n  image = \"legacy.png\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/legacy.png":    testkit.PNG1x1,
		"static/images/preferred.png": testkit.PNG1x1,
	}), testkit.WithExpectedWarnings(
		regexp.MustCompile(`uses legacy '\[header\]' background syntax`),
	))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	ls := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "legacy_static"}, "#legacy_static")
	lsJumbo := testkit.MustFindOne(t, ls, testkit.Query{Tag: "div", Class: "header-image"}, "#legacy_static .header-image")
	if !strings.Contains(lsJumbo.Attr("style"), "legacy.png") {
		t.Fatalf("legacy static hero missing legacy.png: %q", lsJumbo.Attr("style"))
	}

	lf := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "legacy_fixed"}, "#legacy_fixed")
	lfJumbo := testkit.MustFindOne(t, lf, testkit.Query{Tag: "div", Class: "parallax"}, "#legacy_fixed .parallax")
	if !strings.Contains(lfJumbo.Attr("style"), "legacy.png") {
		t.Fatalf("legacy fixed hero missing legacy.png: %q", lfJumbo.Attr("style"))
	}

	ln := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "legacy_num"}, "#legacy_num")
	lnWrap := testkit.MustFindOne(t, ln, testkit.Query{Tag: "div", Attrs: map[string]string{"data-parallax": "40"}}, "#legacy_num data-parallax")
	lnLayer := testkit.MustFindOne(t, lnWrap, testkit.Query{Tag: "div", Class: "fragment-bg-layer"}, "#legacy_num .fragment-bg-layer")
	if !strings.Contains(lnLayer.Attr("style"), "legacy.png") || lnLayer.Attr("aria-hidden") != "true" {
		t.Fatalf("legacy numeric hero layer unexpected: %+v", lnLayer.Attrs)
	}

	bw := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "both_wins"}, "#both_wins")
	bwJumbo := testkit.MustFindOne(t, bw, testkit.Query{Tag: "div", Class: "header-image"}, "#both_wins .header-image")
	if !strings.Contains(bwJumbo.Attr("style"), "preferred.png") || strings.Contains(bwJumbo.Attr("style"), "legacy.png") {
		t.Fatalf("expected [background_asset] to take precedence over [header], got style=%q", bwJumbo.Attr("style"))
	}
}

func TestHeroTitleAlignVariants(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/h_left.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle_align = \"left\"\n" +
			"title = \"Left Hero\"\nsubtitle = \"Left sub\"\n[asset]\n  image = \"logo.png\"\n+++\n",
		"content/_index/h_right.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle_align = \"right\"\n" +
			"title = \"Right Hero\"\nsubtitle = \"Right sub\"\n+++\n",
		"content/_index/h_invalid.md": "+++\nfragment = \"hero\"\nweight = 30\ntitle_align = \"bogus\"\n" +
			"title = \"Fallback Hero\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/logo.png": testkit.PNG1x1,
	}))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	hLeft := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "h_left"}, "#h_left")
	leftJumbo := testkit.MustFindOne(t, hLeft, testkit.Query{Tag: "div", Class: "jumbotron"}, "#h_left .jumbotron")
	if !leftJumbo.HasClass("text-left") || leftJumbo.HasClass("text-center") {
		t.Fatalf("expected #h_left .jumbotron to have text-left, got %q", leftJumbo.Attr("class"))
	}
	leftImgRow := testkit.MustFindOne(t, hLeft, testkit.Query{Tag: "div", Class: "hero-image-container"}, "#h_left .hero-image-container")
	leftSubRow := testkit.MustFindOne(t, hLeft, testkit.Query{Tag: "div", Class: "hero-subtitle-container"}, "#h_left .hero-subtitle-container")
	if !leftImgRow.HasClass("justify-content-start") || !leftSubRow.HasClass("justify-content-start") {
		t.Fatalf("expected #h_left rows to have justify-content-start, got img=%q sub=%q", leftImgRow.Attr("class"), leftSubRow.Attr("class"))
	}

	hRight := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "h_right"}, "#h_right")
	rightJumbo := testkit.MustFindOne(t, hRight, testkit.Query{Tag: "div", Class: "jumbotron"}, "#h_right .jumbotron")
	if !rightJumbo.HasClass("text-right") || rightJumbo.HasClass("text-center") {
		t.Fatalf("expected #h_right .jumbotron to have text-right, got %q", rightJumbo.Attr("class"))
	}
	rightTitleRow := testkit.MustFindOne(t, hRight, testkit.Query{Tag: "div", Class: "hero-title-container"}, "#h_right .hero-title-container")
	rightSubRow := testkit.MustFindOne(t, hRight, testkit.Query{Tag: "div", Class: "hero-subtitle-container"}, "#h_right .hero-subtitle-container")
	if !rightTitleRow.HasClass("justify-content-end") || !rightSubRow.HasClass("justify-content-end") {
		t.Fatalf("expected #h_right rows to have justify-content-end, got title=%q sub=%q", rightTitleRow.Attr("class"), rightSubRow.Attr("class"))
	}

	hInv := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "h_invalid"}, "#h_invalid")
	invJumbo := testkit.MustFindOne(t, hInv, testkit.Query{Tag: "div", Class: "jumbotron"}, "#h_invalid .jumbotron")
	invTitleRow := testkit.MustFindOne(t, hInv, testkit.Query{Tag: "div", Class: "hero-title-container"}, "#h_invalid .hero-title-container")
	if !invJumbo.HasClass("text-center") || !invTitleRow.HasClass("justify-content-center") {
		t.Fatalf("expected invalid title_align to fall back to center, got jumbo=%q row=%q", invJumbo.Attr("class"), invTitleRow.Attr("class"))
	}
}
