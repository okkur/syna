package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func Test404LightDarkContrastAndDefaultFallbacks(t *testing.T) {
	t.Parallel()

	lightPub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
			"title = \"NOT_FOUND_TITLE\"\nsubtitle = \"NOT_FOUND_SUB\"\n" +
			"redirect_text = \"GO_HOME\"\nredirect_url = \"/\"\n" +
			"[asset]\n  image = \"logo.svg\"\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	html404 := testkit.ReadPublicFile(t, lightPub, "404.html")
	testkit.AssertBalancedHTML(t, html404, "404/light")
	testkit.AssertNoBadArtifacts(t, html404, "404/light")
	dom404 := testkit.ParseHTML(html404)
	testkit.AssertUniqueIDs(t, dom404, "404/light")
	sec := testkit.MustFindOne(t, dom404, testkit.Query{Tag: "section", ID: "404"}, "light 404 section")
	jumbo := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "jumbotron"}, "light 404 jumbotron")
	if !jumbo.HasClass("bg-light") || testkit.MustFindOne(t, jumbo, testkit.Query{Tag: "img"}, "light 404 img").Attr("src") != "/images/logo.svg" {
		t.Fatal("unexpected light 404 jumbotron/img")
	}
	if strings.TrimSpace(testkit.MustFindOne(t, jumbo, testkit.Query{Tag: "h1"}, "light 404 h1").Text()) != "NOT_FOUND_TITLE" ||
		strings.TrimSpace(testkit.MustFindOne(t, jumbo, testkit.Query{Tag: "h2", Class: "h3"}, "light 404 h2").Text()) != "NOT_FOUND_SUB" ||
		strings.TrimSpace(testkit.MustFindOne(t, jumbo, testkit.Query{Tag: "p", Class: "h5"}, "light 404 p").Text()) != "GO_HOME" {
		t.Fatal("unexpected light 404 headings")
	}
	if jumbo.FindOne(testkit.Query{Tag: "h3"}) != nil || jumbo.FindOne(testkit.Query{Tag: "h5"}) != nil {
		t.Fatal("404 heading outline must not skip levels")
	}
	btn := testkit.MustFindOne(t, jumbo, testkit.Query{Tag: "a", Class: "btn"}, "light 404 btn")
	if btn.Attr("href") != "/" || strings.TrimSpace(btn.Text()) != "Main page" {
		t.Fatalf("unexpected 404 button: href=%q text=%q", btn.Attr("href"), strings.TrimSpace(btn.Text()))
	}
	for _, tag := range []string{"h1", "h2", "p"} {
		h := testkit.MustFindOne(t, jumbo, testkit.Query{Tag: tag}, "light 404 "+tag)
		if !h.HasClass("text-body") || h.HasClass("text-white") {
			t.Fatalf("expected text-body on light 404 <%s>", tag)
		}
	}

	// Dark background + default i18n texts + explicit height/width attribute spacing
	darkPub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\nbackground = \"dark\"\n" +
			"[asset]\n  image = \"logo.svg\"\n  height = \"120\"\n  width = \"240\"\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	darkHTML := testkit.ReadPublicFile(t, darkPub, "404.html")
	testkit.AssertBalancedHTML(t, darkHTML, "404/dark")
	testkit.AssertNoBadArtifacts(t, darkHTML, "404/dark")
	if strings.Contains(darkHTML, "</img>") ||
		!strings.Contains(darkHTML, `alt="Syna Test" height="120" width="240">`) ||
		strings.Contains(darkHTML, `"height="`) || strings.Contains(darkHTML, `"width="`) {
		t.Fatalf("unexpected dark 404 img tag markup")
	}
	darkDOM := testkit.ParseHTML(darkHTML)
	testkit.AssertUniqueIDs(t, darkDOM, "404/dark")
	darkJumbo := testkit.MustFindOne(t, testkit.MustFindOne(t, darkDOM, testkit.Query{Tag: "section", ID: "404"}, "dark 404 section"), testkit.Query{Tag: "div", Class: "jumbotron"}, "dark 404 jumbotron")
	if !darkJumbo.HasClass("bg-dark") || strings.TrimSpace(testkit.MustFindOne(t, darkJumbo, testkit.Query{Tag: "h1"}, "dark 404 h1").Text()) != "Page not found" {
		t.Fatal("unexpected dark 404 jumbotron/default title")
	}
	for _, tag := range []string{"h1", "h2", "p"} {
		h := testkit.MustFindOne(t, darkJumbo, testkit.Query{Tag: tag}, "dark 404 "+tag)
		if !h.HasClass("text-white") || h.HasClass("text-body") {
			t.Fatalf("expected text-white on dark 404 <%s>", tag)
		}
	}
}

func Test404ImageDimensionsValidHTML(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
			"[asset]\n  image = \"logo.svg\"\n  width = \"500px\"\n  height = \"50%\"\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	html404 := testkit.ReadPublicFile(t, pub, "404.html")
	testkit.AssertBalancedHTML(t, html404, "404-dims/404.html")
	testkit.AssertNoBadArtifacts(t, html404, "404-dims/404.html")
	dom := testkit.ParseHTML(html404)
	img := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "404"}, "404 section"), testkit.Query{Tag: "img"}, "404 img")
	if img.Attr("width") != "500" || strings.Contains(html404, "500px") ||
		img.HasAttr("height") || img.Attr("style") != "height: 50%;" {
		t.Fatalf("unexpected normalized <img> attrs: %+v", img.Attrs)
	}
}

func Test404MultilingualRedirectURL(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"
	pub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md":   "+++\nfragment = \"404\"\nweight = 10\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":     "+++\ntitle = \"Start\"\n+++\n",
	}, testkit.WithExtraConfig(langCfg))

	de404 := testkit.ReadPublicFile(t, pub, "de/404.html")
	testkit.AssertBalancedHTML(t, de404, "404-i18n/de/404.html")
	testkit.AssertNoBadArtifacts(t, de404, "404-i18n/de/404.html")
	dom := testkit.ParseHTML(de404)
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "404"}, "de 404 section")
	btn := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Class: "btn"}, "de 404 btn")
	if btn.Attr("href") != "/de/" {
		t.Fatalf("expected /de/ redirect link on de/404.html, got %q", btn.Attr("href"))
	}
	img := testkit.MustFindOne(t, sec, testkit.Query{Tag: "img"}, "de 404 img")
	if img.Attr("src") != "/images/logo.svg" {
		t.Fatalf("expected default /images/logo.svg fallback img, got %q", img.Attr("src"))
	}
}

func Test404RejectsInvalidDimensionCSS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
			"[asset]\n  image = \"logo.svg\"\n  width = \"100px; background: url(evil)\"\n  height = \"auto\"\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	html404 := testkit.ReadPublicFile(t, pub, "404.html")
	testkit.AssertBalancedHTML(t, html404, "404-css-guard/404.html")
	testkit.AssertNoBadArtifacts(t, html404, "404-css-guard/404.html")
	dom := testkit.ParseHTML(html404)
	img := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "404"}, "404 section"), testkit.Query{Tag: "img"}, "404 img")
	if strings.Contains(html404, "url(evil)") || img.HasAttr("width") || img.HasAttr("height") || img.Attr("style") != "height: auto;" {
		t.Fatalf("unexpected 404 img attrs after invalid width: %+v", img.Attrs)
	}
}

func Test404DefaultFragmentWithoutDeclaration(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

	pub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":  testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":   "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_global/footer.md": "+++\nfragment = \"footer\"\nweight = 1000\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":     "+++\ntitle = \"Start\"\n+++\n",
	}, testkit.WithExtraConfig(langCfg))

	en404 := testkit.ReadPublicFile(t, pub, "404.html")
	testkit.AssertBalancedHTML(t, en404, "404.html")
	testkit.AssertNoBadArtifacts(t, en404, "404.html")
	navIdx := strings.Index(en404, `id="nav"`)
	nfIdx := strings.Index(en404, `id="404"`)
	footerIdx := strings.Index(en404, `id="footer"`)
	if navIdx < 0 || nfIdx < 0 || footerIdx < 0 || !(navIdx < nfIdx && nfIdx < footerIdx) {
		t.Fatalf("expected nav -> 404 -> footer order, got nav=%d 404=%d footer=%d", navIdx, nfIdx, footerIdx)
	}
	enDOM := testkit.ParseHTML(en404)
	enSec := testkit.MustFindOne(t, enDOM, testkit.Query{Tag: "section", ID: "404"}, "en 404 section")
	if strings.TrimSpace(testkit.MustFindOne(t, enSec, testkit.Query{Tag: "h1"}, "en 404 h1").Text()) != "Page not found" {
		t.Fatal("default 404 missing localized EN heading")
	}

	de404 := testkit.ReadPublicFile(t, pub, "de/404.html")
	testkit.AssertBalancedHTML(t, de404, "de/404.html")
	testkit.AssertNoBadArtifacts(t, de404, "de/404.html")
	deDOM := testkit.ParseHTML(de404)
	deSec := testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "section", ID: "404"}, "de 404 section")
	if testkit.MustFindOne(t, deSec, testkit.Query{Tag: "a", Class: "btn"}, "de 404 btn").Attr("href") != "/de/" {
		t.Fatal("default de/404.html missing /de/ redirect link")
	}
	deH1 := strings.TrimSpace(testkit.MustFindOne(t, deSec, testkit.Query{Tag: "h1"}, "de 404 h1").Text())
	if deH1 == "" || deH1 == "Page not found" {
		t.Fatalf("expected localized DE 404 heading, got %q", deH1)
	}
}

func Test404HonorsFragmentID(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/notfound.md": "+++\nfragment = \"404\"\nweight = 10\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
	})
	html404 := testkit.ReadPublicFile(t, pub, "404.html")
	testkit.AssertBalancedHTML(t, html404, "404-custom-id/404.html")
	testkit.AssertNoBadArtifacts(t, html404, "404-custom-id/404.html")
	dom := testkit.ParseHTML(html404)
	testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "notfound"}, "custom #notfound section")
	if dom.FindOne(testkit.Query{Tag: "section", ID: "404"}) != nil {
		t.Fatal("did not expect default section#404 when custom fragment id is set")
	}
	testkit.AssertUniqueIDs(t, dom, "404-custom-id/404.html")
}

func Test404BackgroundAssetAndParallax(t *testing.T) {
	t.Parallel()

	// 1. Static background_asset alongside foreground asset preserves root-relative URL on 404.
	staticPub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"static/images/bg.png":     string(testkit.PNG1x1),
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\nbackground = \"dark\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n" +
			"[asset]\n  image = \"logo.svg\"\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	staticHTML := testkit.ReadPublicFile(t, staticPub, "404.html")
	testkit.AssertBalancedHTML(t, staticHTML, "404-bg-static/404.html")
	testkit.AssertNoBadArtifacts(t, staticHTML, "404-bg-static/404.html")
	staticSec := testkit.MustFindOne(t, testkit.ParseHTML(staticHTML), testkit.Query{Tag: "section", ID: "404"}, "static 404 section")
	staticJumbo := testkit.MustFindOne(t, staticSec, testkit.Query{Tag: "div", Class: "jumbotron"}, "static 404 jumbotron")
	if !staticJumbo.HasClass("fragment-bg-image") || !strings.Contains(staticJumbo.Attr("style"), "background-image: url('/images/bg.png');") {
		t.Fatalf("expected static background-image on 404 jumbotron, got classes=%q style=%q", staticJumbo.Attr("class"), staticJumbo.Attr("style"))
	}
	if fg := staticJumbo.FindOne(testkit.Query{Tag: "img"}); fg == nil || fg.Attr("src") != "/images/logo.svg" {
		t.Fatalf("expected foreground logo.svg on 404 alongside background_asset, got %+v", fg)
	}

	// 2. Fixed parallax = true
	fixedPub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"static/images/bg.png":     string(testkit.PNG1x1),
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = true\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	fixedJumbo := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, fixedPub, "404.html")), testkit.Query{Tag: "div", Class: "jumbotron"}, "fixed 404 jumbotron")
	if !fixedJumbo.HasClass("fragment-bg-parallax-fixed") || !strings.Contains(fixedJumbo.Attr("style"), "/images/bg.png") {
		t.Fatalf("expected fragment-bg-parallax-fixed on 404, got classes=%q style=%q", fixedJumbo.Attr("class"), fixedJumbo.Attr("style"))
	}

	// 3. Numeric parallax = 50
	numPub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"static/images/bg.png":     string(testkit.PNG1x1),
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = 50\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	numHTML := testkit.ReadPublicFile(t, numPub, "404.html")
	testkit.AssertBalancedHTML(t, numHTML, "404-bg-parallax/404.html")
	numJumbo := testkit.MustFindOne(t, testkit.ParseHTML(numHTML), testkit.Query{Tag: "div", Class: "jumbotron"}, "numeric 404 jumbotron")
	if !numJumbo.HasClass("fragment-bg-parallax") || numJumbo.Attr("data-parallax") != "50" {
		t.Fatalf("expected data-parallax=\"50\" and .fragment-bg-parallax on 404, got attrs=%+v", numJumbo.Attrs)
	}
	layer := testkit.MustFindOne(t, numJumbo, testkit.Query{Tag: "div", Class: "fragment-bg-layer"}, "404 .fragment-bg-layer")
	if !strings.Contains(layer.Attr("style"), "/images/bg.png") || layer.Attr("aria-hidden") != "true" {
		t.Fatalf("unexpected 404 .fragment-bg-layer attrs=%+v", layer.Attrs)
	}

	// 4. disable_js = true + parallax = 0 falls back to fixed CSS parallax
	nojsPub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"static/images/bg.png":     string(testkit.PNG1x1),
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = 0\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params]\n  disable_js = true\n"))
	nojsJumbo := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, nojsPub, "404.html")), testkit.Query{Tag: "div", Class: "jumbotron"}, "nojs 404 jumbotron")
	if !nojsJumbo.HasClass("fragment-bg-parallax-fixed") {
		t.Fatalf("expected disable_js 404 parallax=0 to use .fragment-bg-parallax-fixed, got class=%q", nojsJumbo.Attr("class"))
	}

	// 5. in_slot = true suppresses background_asset and background_asset = false does not panic
	slotPub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":      testkit.SVGSample,
		"static/images/bg.png":        string(testkit.PNG1x1),
		"content/_global/index.md":    "+++\nheadless = true\n+++\n",
		"content/_global/err_host.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Host\"\n+++\nBody\n",
		"content/_global/slot_404.md": "+++\nfragment = \"404\"\nslot = \"err_host/after-content\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n+++\n",
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	slotSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, slotPub, "404.html")), testkit.Query{Tag: "section", ID: "slot_404"}, "slotted 404")
	if slotSec.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-image"}) != nil {
		t.Fatal("slotted 404 must suppress background_asset")
	}

	boolFalsePub := testkit.BuildSite(t, map[string]string{
		"static/images/logo.svg":   testkit.SVGSample,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md":   "+++\nfragment = \"404\"\nweight = 10\nbackground_asset = false\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
	})
	bfHTML := testkit.ReadPublicFile(t, boolFalsePub, "404.html")
	testkit.AssertBalancedHTML(t, bfHTML, "404-bg-false/404.html")
}
