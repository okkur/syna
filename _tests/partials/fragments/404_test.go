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
	dom404 := testkit.ParseHTML(html404)
	sec := dom404.FindOne(testkit.Query{Tag: "section", ID: "404"})
	jumbo := sec.FindOne(testkit.Query{Tag: "div", Class: "jumbotron"})
	if !jumbo.HasClass("bg-light") || jumbo.FindOne(testkit.Query{Tag: "img"}).Attr("src") != "/images/logo.svg" {
		t.Fatal("unexpected light 404 jumbotron/img")
	}
	if strings.TrimSpace(jumbo.FindOne(testkit.Query{Tag: "h1"}).Text()) != "NOT_FOUND_TITLE" ||
		strings.TrimSpace(jumbo.FindOne(testkit.Query{Tag: "h2", Class: "h3"}).Text()) != "NOT_FOUND_SUB" ||
		strings.TrimSpace(jumbo.FindOne(testkit.Query{Tag: "p", Class: "h5"}).Text()) != "GO_HOME" {
		t.Fatal("unexpected light 404 headings")
	}
	if jumbo.FindOne(testkit.Query{Tag: "h3"}) != nil || jumbo.FindOne(testkit.Query{Tag: "h5"}) != nil {
		t.Fatal("404 heading outline must not skip levels")
	}
	btn := jumbo.FindOne(testkit.Query{Tag: "a", Class: "btn"})
	if btn == nil || btn.Attr("href") != "/" || strings.TrimSpace(btn.Text()) != "Main page" {
		t.Fatal("unexpected 404 button")
	}
	for _, tag := range []string{"h1", "h2", "p"} {
		h := jumbo.FindOne(testkit.Query{Tag: tag})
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
	if strings.Contains(darkHTML, "</img>") ||
		!strings.Contains(darkHTML, `alt="Syna Test" height="120" width="240">`) ||
		strings.Contains(darkHTML, `"height="`) || strings.Contains(darkHTML, `"width="`) {
		t.Fatalf("unexpected dark 404 img tag markup")
	}
	darkJumbo := testkit.ParseHTML(darkHTML).FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "div", Class: "jumbotron"})
	if !darkJumbo.HasClass("bg-dark") || strings.TrimSpace(darkJumbo.FindOne(testkit.Query{Tag: "h1"}).Text()) != "Page not found" {
		t.Fatal("unexpected dark 404 jumbotron/default title")
	}
	for _, tag := range []string{"h1", "h2", "p"} {
		h := darkJumbo.FindOne(testkit.Query{Tag: tag})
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
	_, afterImg, ok := strings.Cut(html404, "<img")
	if !ok {
		t.Fatal("missing <img in 404.html")
	}
	imgTag, _, _ := strings.Cut(afterImg, ">")
	if !strings.Contains(imgTag, `width="500"`) || strings.Contains(imgTag, "500px") ||
		strings.Contains(imgTag, `height="50%"`) || !strings.Contains(imgTag, `style="height: 50%;"`) {
		t.Fatalf("unexpected normalized <img> tag: %s", imgTag)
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
	dom := testkit.ParseHTML(de404)
	btn := dom.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "a", Class: "btn"})
	if btn == nil || btn.Attr("href") != "/de/" {
		t.Fatalf("expected /de/ redirect link on de/404.html, got %+v", btn)
	}
	if img := dom.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "img"}); img == nil || img.Attr("src") != "/images/logo.svg" {
		t.Fatalf("expected default /images/logo.svg fallback img, got %+v", img)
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
	if strings.Contains(html404, "url(evil)") || !strings.Contains(html404, `style="height: auto;"`) {
		t.Fatalf("unexpected 404 style attribute:\n%s", html404)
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
	navIdx := strings.Index(en404, `id="nav"`)
	nfIdx := strings.Index(en404, `id="404"`)
	footerIdx := strings.Index(en404, `id="footer"`)
	if navIdx < 0 || nfIdx < 0 || footerIdx < 0 || !(navIdx < nfIdx && nfIdx < footerIdx) {
		t.Fatalf("expected nav -> 404 -> footer order, got nav=%d 404=%d footer=%d", navIdx, nfIdx, footerIdx)
	}
	enDOM := testkit.ParseHTML(en404)
	if strings.TrimSpace(enDOM.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "h1"}).Text()) != "Page not found" {
		t.Fatal("default 404 missing localized EN heading")
	}

	de404 := testkit.ReadPublicFile(t, pub, "de/404.html")
	testkit.AssertBalancedHTML(t, de404, "de/404.html")
	deDOM := testkit.ParseHTML(de404)
	if deDOM.FindOne(testkit.Query{Tag: "section", ID: "404"}) == nil ||
		deDOM.FindOne(testkit.Query{Tag: "section", ID: "404"}).FindOne(testkit.Query{Tag: "a", Class: "btn"}).Attr("href") != "/de/" {
		t.Fatal("default de/404.html missing 404 section or /de/ redirect link")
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
	dom := testkit.ParseHTML(html404)
	if dom.FindOne(testkit.Query{Tag: "section", ID: "notfound"}) == nil {
		t.Fatal("expected 404 fragment to honor section id=\"notfound\"")
	}
	seenIDs := map[string]bool{}
	for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
		id := el.ID()
		if seenIDs[id] {
			t.Fatalf("duplicate HTML id %q on 404.html", id)
		}
		seenIDs[id] = true
	}
}
