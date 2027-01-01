package fragments

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestPortfolioFragmentSortingBackgroundsAndLabels(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 40\ntitle = \"PORTFOLIO\"\nheight = \"260px\"\n+++\n",
		"content/_index/portfolio/proj2.md": "+++\nweight = 20\ntitle = \"Project Beta\"\nsubtitle = \"IconWork\"\n" +
			"[background_asset]\n  image = \"sample.png\"\n  text = \"BgImg\"\n" +
			"[asset]\n  icon = \"fab fa-github\"\n  text = \"IconAlt\"\n" +
			"[[labels]]\n  title = \"OSS\"\n  icon = \"fas fa-tag\"\n+++\nBeta study\n",
		"content/_index/portfolio/proj1.md": "+++\nweight = 10\ntitle = \"Project Alpha\"\nsubtitle = \"Work\"\n" +
			"[asset]\n  image = \"sample.png\"\n+++\nCase study\n",
		"content/_index/portfolio/proj3.md": "+++\nweight = 30\ntitle = \"Project Gamma\"\n+++\nText only modal\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "portfolio/index.html")
	dom := testkit.ParseHTML(html)

	portfolio := dom.FindOne(testkit.Query{Tag: "section", ID: "portfolio"})
	items := portfolio.FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(items) != 3 {
		t.Fatalf("expected 3 portfolio items, got %d", len(items))
	}
	titles := []string{
		strings.TrimSpace(items[0].FindOne(testkit.Query{Tag: "h2", Class: "h5"}).Text()),
		strings.TrimSpace(items[1].FindOne(testkit.Query{Tag: "h2", Class: "h5"}).Text()),
		strings.TrimSpace(items[2].FindOne(testkit.Query{Tag: "h2", Class: "h5"}).Text()),
	}
	if portfolio.FindOne(testkit.Query{Tag: "h5"}) != nil || portfolio.FindOne(testkit.Query{Tag: "h6"}) != nil {
		t.Fatal("portfolio items should use h2.h5 title and div.h6 subtitle (no raw h5/h6)")
	}
	if sub := items[0].FindOne(testkit.Query{Tag: "div", Class: "subtitle"}); sub == nil || !sub.HasClass("h6") {
		t.Fatal("expected <div class=\"h6 subtitle\"> on portfolio item")
	}
	if !slices.Equal(titles, []string{"Project Alpha", "Project Beta", "Project Gamma"}) {
		t.Fatalf("portfolio item order = %v", titles)
	}
	if !strings.Contains(items[0].Attr("style"), "min-height:260px") ||
		!items[0].HasClass("has-modal") ||
		!items[0].HasClass("has-image") ||
		items[0].HasClass("has-icon") ||
		items[0].FindOne(testkit.Query{Tag: "button", Class: "portfolio-trigger"}) == nil ||
		items[0].Attr("role") != "" ||
		items[0].FindOne(testkit.Query{Tag: "img", Class: "portfolio-image"}).Attr("alt") != "Project Alpha" ||
		items[0].FindOne(testkit.Query{Tag: "template", Class: "content"}) == nil {
		t.Fatal("unexpected first portfolio item")
	}
	if !items[1].HasClass("has-background") ||
		items[1].HasClass("has-image") ||
		!items[1].HasClass("has-icon") ||
		items[1].FindOne(testkit.Query{Tag: "img", Class: "portfolio-background"}).Attr("alt") != "BgImg" ||
		items[1].FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}) == nil {
		t.Fatal("unexpected second portfolio item")
	}
	if !items[2].HasClass("has-modal") ||
		items[2].HasClass("has-image") ||
		items[2].HasClass("has-icon") ||
		len(items[2].FindAll(testkit.Query{Tag: "img"})) != 0 ||
		items[2].FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}) != nil {
		t.Fatal("unexpected no-asset third portfolio item")
	}
	badge := items[1].FindOne(testkit.Query{Tag: "span", Class: "badge-dark"})
	if badge == nil || !strings.Contains(badge.Text(), "OSS") {
		t.Fatal("missing OSS badge-dark label")
	}
}

func TestPortfolioHasImageClassVariants(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md":   "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/_index/portfolio/a.md": "+++\nweight = 10\ntitle = \"FgOnly\"\n[asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/portfolio/b.md": "+++\nweight = 20\ntitle = \"BgAndFg\"\n[background_asset]\n  image = \"sample.png\"\n[asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/portfolio/c.md": "+++\nweight = 30\ntitle = \"BgOnly\"\n[background_asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/portfolio/d.md": "+++\nweight = 40\ntitle = \"IconOnly\"\n[asset]\n  icon = \"fas fa-cubes\"\n+++\n",
		"content/_index/portfolio/e.md": "+++\nweight = 50\ntitle = \"NoAsset\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	items := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html")).
		FindOne(testkit.Query{Tag: "section", ID: "portfolio"}).
		FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(items) != 5 {
		t.Fatalf("expected 5 portfolio items, got %d", len(items))
	}
	want := []struct {
		name     string
		hasImage bool
		hasBg    bool
		hasIcon  bool
	}{
		{"FgOnly", true, false, false},
		{"BgAndFg", true, true, false},
		{"BgOnly", false, true, false},
		{"IconOnly", false, false, true},
		{"NoAsset", false, false, false},
	}
	for i, w := range want {
		if !strings.Contains(items[i].Text(), w.name) {
			t.Errorf("item %d missing title %q (got %q)", i, w.name, items[i].Text())
		}
		if items[i].HasClass("has-image") != w.hasImage ||
			items[i].HasClass("has-background") != w.hasBg ||
			items[i].HasClass("has-icon") != w.hasIcon {
			t.Errorf("%s: classes=%q, want has-image=%v has-background=%v has-icon=%v",
				w.name, items[i].Attr("class"), w.hasImage, w.hasBg, w.hasIcon)
		}
		if (items[i].FindOne(testkit.Query{Tag: "img", Class: "portfolio-image"}) != nil) != w.hasImage {
			t.Errorf("%s: img.portfolio-image presence mismatch (want %v)", w.name, w.hasImage)
		}
		if (items[i].FindOne(testkit.Query{Tag: "img", Class: "portfolio-background"}) != nil) != w.hasBg {
			t.Errorf("%s: img.portfolio-background presence mismatch (want %v)", w.name, w.hasBg)
		}
		if (items[i].FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}) != nil) != w.hasIcon {
			t.Errorf("%s: span.portfolio-icon presence mismatch (want %v)", w.name, w.hasIcon)
		}
	}
}

func TestPortfolioSkipsModalJSWhenAllItemsHaveItemURL(t *testing.T) {
	t.Parallel()

	linkedFiles := map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/portfolio/index.md": "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"PORTFOLIO_LINKED\"\n+++\n",
		"content/_index/portfolio/item1.md": "+++\nweight = 10\ntitle = \"Linked Item\"\nitem_url = \"/project-1/\"\n+++\n",
	}
	hasPortfolioJS := func(pubDir string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, "index.html"))
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Attr("src"), "syna-portfolio") {
				return true
			}
		}
		return false
	}
	hasPortfolioCSS := func(pubDir, name string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, "index.html"))
		for _, l := range dom.FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" && strings.Contains(l.Attr("href"), "/styles/syna/"+name) {
				return true
			}
		}
		return false
	}

	linkedPub := testkit.BuildSite(t, linkedFiles)
	linkedDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, linkedPub, "index.html"))
	testkit.MustFindOne(t, linkedDOM, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/project-1/"}}, "linked portfolio item anchor")
	if hasPortfolioJS(linkedPub) {
		t.Fatal("did not expect syna-portfolio script when all items have item_url")
	}
	if !hasPortfolioCSS(linkedPub, "portfolio") || hasPortfolioCSS(linkedPub, "modal") {
		t.Fatal("expected portfolio.css without separate modal.css link when all items have item_url")
	}

	withModal := make(map[string]string, len(linkedFiles)+1)
	for k, v := range linkedFiles {
		withModal[k] = v
	}
	withModal["content/_index/portfolio/item2.md"] = "+++\nweight = 20\ntitle = \"Modal Item\"\n+++\nModal body\n"
	modalPub := testkit.BuildSite(t, withModal)
	if !hasPortfolioJS(modalPub) {
		t.Fatal("expected syna-portfolio script when modal item is present")
	}
	if !hasPortfolioCSS(modalPub, "portfolio") || hasPortfolioCSS(modalPub, "modal") {
		t.Fatal("expected portfolio.css without separate modal.css link (bundled in base style.css)")
	}
}

func TestPortfolioIconContrastAndLayoutClasses(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/p_white.md":     "+++\nfragment = \"portfolio\"\nweight = 10\nbackground = \"white\"\n+++\n",
		"content/_index/p_white/a.md":   "+++\nweight = 10\ntitle = \"White Icon\"\nsubtitle = \"Sub\"\n[asset]\n  icon = \"fas fa-cubes\"\n[[labels]]\n  title = \"Tag\"\n  icon = \"fas fa-tag\"\n+++\nBody\n",
		"content/_index/p_white/b.md":   "+++\nweight = 20\ntitle = \"White BgImg Icon\"\n[background_asset]\n  image = \"sample.png\"\n[asset]\n  icon = \"fas fa-cubes\"\n+++\nBody\n",
		"content/_index/p_light.md":     "+++\nfragment = \"portfolio\"\nweight = 20\nbackground = \"light\"\n+++\n",
		"content/_index/p_light/a.md":   "+++\nweight = 10\n[asset]\n  icon = \"fas fa-book\"\n+++\nBody\n",
		"content/_index/p_dark.md":      "+++\nfragment = \"portfolio\"\nweight = 30\nbackground = \"dark\"\n+++\n",
		"content/_index/p_dark/a.md":    "+++\nweight = 10\ntitle = \"Dark Icon\"\n[asset]\n  icon = \"fas fa-briefcase\"\n+++\nBody\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	// White background without background image: text-primary icon + has-icon, has-description, has-labels
	whiteItems := dom.FindOne(testkit.Query{Tag: "section", ID: "p_white"}).FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(whiteItems) != 2 {
		t.Fatalf("expected 2 white portfolio items, got %d", len(whiteItems))
	}
	if !whiteItems[0].HasClass("has-icon") || !whiteItems[0].HasClass("has-description") || !whiteItems[0].HasClass("has-labels") {
		t.Fatalf("expected has-icon has-description has-labels on white icon card, got %q", whiteItems[0].Attr("class"))
	}
	whiteIcon := whiteItems[0].FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}).FindOne(testkit.Query{Tag: "i"})
	if !whiteIcon.HasClass("text-primary") || whiteIcon.HasClass("fa-inverse") {
		t.Fatalf("expected text-primary (not fa-inverse) on white bg icon, got %q", whiteIcon.Attr("class"))
	}

	// White background WITH background image: keeps fa-inverse over the image
	whiteBgIcon := whiteItems[1].FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}).FindOne(testkit.Query{Tag: "i"})
	if !whiteBgIcon.HasClass("fa-inverse") {
		t.Fatalf("expected fa-inverse when item has background image, got %q", whiteBgIcon.Attr("class"))
	}

	// Light background without background image: text-primary icon, no has-description/has-labels
	lightItem := dom.FindOne(testkit.Query{Tag: "section", ID: "p_light"}).FindOne(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if !lightItem.HasClass("has-icon") || lightItem.HasClass("has-description") || lightItem.HasClass("has-labels") {
		t.Fatalf("unexpected classes on icon-only light card: %q", lightItem.Attr("class"))
	}
	lightIcon := lightItem.FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}).FindOne(testkit.Query{Tag: "i"})
	if !lightIcon.HasClass("text-primary") || lightIcon.HasClass("fa-inverse") {
		t.Fatalf("expected text-primary on light bg icon, got %q", lightIcon.Attr("class"))
	}

	// Dark background: keeps fa-inverse
	darkIcon := dom.FindOne(testkit.Query{Tag: "section", ID: "p_dark"}).FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}).FindOne(testkit.Query{Tag: "i"})
	if !darkIcon.HasClass("fa-inverse") {
		t.Fatalf("expected fa-inverse on dark bg icon, got %q", darkIcon.Attr("class"))
	}
}

func TestPortfolioImageFitOption(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/p_default.md":   "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/_index/p_default/a.md": "+++\nweight = 10\ntitle = \"Default\"\n[asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/p_default/b.md": "+++\nweight = 20\ntitle = \"Item Cover\"\nimage_fit = \"cover\"\n[asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/p_cover.md":     "+++\nfragment = \"portfolio\"\nweight = 20\nimage_fit = \"cover\"\n+++\n",
		"content/_index/p_cover/a.md":   "+++\nweight = 10\ntitle = \"Inherited Cover\"\n[asset]\n  image = \"sample.png\"\n+++\n",
		"content/_index/p_cover/b.md":   "+++\nweight = 20\ntitle = \"Override Contain\"\nimage_fit = \"contain\"\n[asset]\n  image = \"sample.png\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	defItems := dom.FindOne(testkit.Query{Tag: "section", ID: "p_default"}).FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(defItems) != 2 {
		t.Fatalf("expected 2 items in #p_default, got %d", len(defItems))
	}
	if defItems[0].HasClass("image-fit-cover") {
		t.Fatalf("default portfolio item should not have image-fit-cover: %q", defItems[0].Attr("class"))
	}
	if !defItems[1].HasClass("image-fit-cover") {
		t.Fatalf("item with image_fit=\"cover\" should have image-fit-cover: %q", defItems[1].Attr("class"))
	}

	covItems := dom.FindOne(testkit.Query{Tag: "section", ID: "p_cover"}).FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(covItems) != 2 {
		t.Fatalf("expected 2 items in #p_cover, got %d", len(covItems))
	}
	if !covItems[0].HasClass("image-fit-cover") {
		t.Fatalf("item inheriting fragment image_fit=\"cover\" should have image-fit-cover: %q", covItems[0].Attr("class"))
	}
	if covItems[1].HasClass("image-fit-cover") {
		t.Fatalf("item overriding image_fit=\"contain\" should not have image-fit-cover: %q", covItems[1].Attr("class"))
	}
}

func TestPortfolioModalOptOut(t *testing.T) {
	t.Parallel()

	hasPortfolioJS := func(pubDir string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, "index.html"))
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Attr("src"), "syna-portfolio") {
				return true
			}
		}
		return false
	}
	hasPortfolioCSS := func(pubDir, name string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, "index.html"))
		for _, l := range dom.FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" && strings.Contains(l.Attr("href"), "/styles/syna/"+name) {
				return true
			}
		}
		return false
	}

	// 1. Fragment with modal = false and only unlinked items skips syna-portfolio.js and emits static cards.
	staticPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/p_static.md":    "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/_index/p_static/a.md":  "+++\nweight = 10\ntitle = \"Static Card\"\n+++\nStatic body\n",
	})
	if hasPortfolioJS(staticPub) {
		t.Fatal("did not expect syna-portfolio script when fragment has modal = false")
	}
	if !hasPortfolioCSS(staticPub, "portfolio") || hasPortfolioCSS(staticPub, "modal") {
		t.Fatal("expected portfolio.css without separate modal.css link when fragment has modal = false")
	}
	assertStaticCard := func(label string, item *testkit.HTMLNode) {
		t.Helper()
		if item == nil || !item.HasClass("portfolio-static") || item.HasClass("has-modal") ||
			item.Attr("role") != "" || item.Attr("tabindex") != "" ||
			item.FindOne(testkit.Query{Tag: "button", Class: "portfolio-trigger"}) != nil ||
			item.FindOne(testkit.Query{Tag: "div", Class: "hover-overlay"}) != nil ||
			item.FindOne(testkit.Query{Tag: "template", Class: "content"}) != nil {
			t.Fatalf("%s: unexpected static portfolio card markup: %+v", label, item)
		}
	}

	staticItem := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, staticPub, "index.html")), testkit.Query{Tag: "div", Class: "portfolio-item"}, "static portfolio item")
	assertStaticCard("staticPub", staticItem)

	// 2. Fragment with modal = false and one item overriding modal = true loads syna-portfolio.js only for that item.
	overridePub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/p_override.md":   "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/_index/p_override/a.md": "+++\nweight = 10\ntitle = \"Still Static\"\n+++\n",
		"content/_index/p_override/b.md": "+++\nweight = 20\ntitle = \"Enabled Modal\"\nmodal = true\n+++\nModal body\n",
	})
	if !hasPortfolioJS(overridePub) {
		t.Fatal("expected syna-portfolio script when an item overrides modal = true")
	}
	if !hasPortfolioCSS(overridePub, "portfolio") || hasPortfolioCSS(overridePub, "modal") {
		t.Fatal("expected portfolio.css without separate modal.css link (bundled in base style.css) when an item overrides modal = true")
	}
	overrideItems := testkit.ParseHTML(testkit.ReadPublicFile(t, overridePub, "index.html")).
		FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(overrideItems) != 2 {
		t.Fatalf("expected 2 items, got %d", len(overrideItems))
	}
	assertStaticCard("overrideItems[0]", overrideItems[0])
	if overrideItems[1].HasClass("portfolio-static") || !overrideItems[1].HasClass("has-modal") ||
		overrideItems[1].Attr("role") != "" ||
		overrideItems[1].FindOne(testkit.Query{Tag: "button", Class: "portfolio-trigger"}) == nil ||
		overrideItems[1].FindOne(testkit.Query{Tag: "div", Class: "hover-overlay"}) == nil ||
		overrideItems[1].FindOne(testkit.Query{Tag: "template", Class: "content"}) == nil {
		t.Fatalf("expected second item to keep modal behavior: %+v", overrideItems[1])
	}

	// 3. Default fragment (modal unset) with one item setting modal = false.
	mixedPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/p_mixed.md":   "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/_index/p_mixed/a.md": "+++\nweight = 10\ntitle = \"Opted Out\"\nmodal = false\n+++\n",
		"content/_index/p_mixed/b.md": "+++\nweight = 20\ntitle = \"Default Modal\"\n+++\nBody\n",
	})
	if !hasPortfolioJS(mixedPub) {
		t.Fatal("expected syna-portfolio script when default modal item is present")
	}
	if !hasPortfolioCSS(mixedPub, "portfolio") || hasPortfolioCSS(mixedPub, "modal") {
		t.Fatal("expected portfolio.css without separate modal.css link (bundled in base style.css) when mixed modal item is present")
	}
	mixedItems := testkit.ParseHTML(testkit.ReadPublicFile(t, mixedPub, "index.html")).
		FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(mixedItems) != 2 {
		t.Fatalf("expected 2 items, got %d", len(mixedItems))
	}
	assertStaticCard("mixedItems[0]", mixedItems[0])
	if mixedItems[1].HasClass("portfolio-static") || !mixedItems[1].HasClass("has-modal") ||
		mixedItems[1].Attr("role") != "" || mixedItems[1].FindOne(testkit.Query{Tag: "button", Class: "portfolio-trigger"}) == nil {
		t.Fatalf("expected default item to have modal trigger button: %+v", mixedItems[1])
	}
}

func TestPortfolioHeightParamIsEscapedAndOptionalLabelIcon(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/port.md":    "+++\nfragment = \"portfolio\"\nweight = 10\nheight = \"10px' onmouseover='x\"\n+++\n",
		"content/_index/port/p1.md": "+++\nweight = 10\ntitle = \"Item\"\n[[labels]]\n  title = \"NoIcon\"\n[[labels]]\n  title = \"WithIcon\"\n  icon = \"fas fa-tag\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "portfolio-escaped/index.html")
	if strings.Contains(html, "onmouseover=") || strings.Contains(strings.ToLower(html), "zgotmplz") {
		t.Fatalf("portfolio height param leaked onmouseover or ZgotmplZ:\n%s", html)
	}
	dom := testkit.ParseHTML(html)
	item := testkit.MustFindOne(t, dom, testkit.Query{Tag: "div", Class: "portfolio-item"}, "portfolio item")
	if item.HasAttr("onmouseover") || item.HasAttr("style") {
		t.Fatalf("invalid height must not emit onmouseover or style attr, got: %+v", item.Attrs)
	}
	badges := item.FindAll(testkit.Query{Tag: "span", Class: "badge"})
	if len(badges) != 2 {
		t.Fatalf("expected 2 label badges, got %d", len(badges))
	}
	if len(badges[0].FindAll(testkit.Query{Tag: "i"})) != 0 {
		t.Fatal("label without icon should not emit empty <i>")
	}
	icon := badges[1].FindOne(testkit.Query{Tag: "i"})
	if icon == nil || icon.Attr("aria-hidden") != "true" {
		t.Fatalf("label icon should have aria-hidden=true: %+v", icon)
	}
}

func TestPortfolioHeadingLevelsUntitledAndTitlePage(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/p/index.md":            "+++\ntitle = \"Work\"\n+++\n",
		"content/p/untitled.md":         "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/p/untitled/a.md":       "+++\nweight = 10\ntitle = \"Item U\"\nsubtitle = \"Sub U\"\n+++\n",
		"content/p/tp.md":               "+++\nfragment = \"portfolio\"\nweight = 20\ntitle_page = true\n+++\n",
		"content/p/tp/a.md":             "+++\nweight = 10\ntitle = \"Item TP\"\nsubtitle = \"Sub TP\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "p/index.html"))
	u := dom.FindOne(testkit.Query{Tag: "section", ID: "untitled"})
	if u.FindOne(testkit.Query{Tag: "h2", Class: "h5"}) == nil || u.FindOne(testkit.Query{Tag: "div", Class: "h6"}) == nil {
		t.Fatal("untitled portfolio should emit h2.h5 title and div.h6 subtitle")
	}
	tp := dom.FindOne(testkit.Query{Tag: "section", ID: "tp"})
	if tp.FindOne(testkit.Query{Tag: "h1"}) == nil || tp.FindOne(testkit.Query{Tag: "h2", Class: "h5"}) == nil {
		t.Fatal("title_page portfolio should emit h1 header and h2.h5 item title")
	}
}

func TestPortfolioLegacyBackgroundAliasAndPrecedence(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"Legacy Portfolio\"\n+++\n",
		"content/_index/portfolio/legacy.md": "+++\nweight = 10\ntitle = \"LegacyOnly\"\n" +
			"[background]\n  image = \"legacy.png\"\n  text = \"Legacy Alt\"\n+++\n",
		"content/_index/portfolio/both.md": "+++\nweight = 20\ntitle = \"BothWins\"\n" +
			"[background_asset]\n  image = \"preferred.png\"\n  text = \"Preferred Alt\"\n" +
			"[background]\n  image = \"legacy.png\"\n  text = \"Legacy Alt\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/legacy.png":    testkit.PNG1x1,
		"static/images/preferred.png": testkit.PNG1x1,
	}), testkit.WithExpectedWarnings(
		regexp.MustCompile(`uses legacy '\[background\]' syntax`),
	))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	items := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "portfolio"}, "#portfolio").
		FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(items) != 2 {
		t.Fatalf("expected 2 portfolio items, got %d", len(items))
	}

	legacyImg := testkit.MustFindOne(t, items[0], testkit.Query{Tag: "img", Class: "portfolio-background"}, "legacy portfolio-background")
	if !items[0].HasClass("has-background") || !strings.Contains(legacyImg.Attr("src"), "legacy.png") || legacyImg.Attr("alt") != "Legacy Alt" {
		t.Fatalf("unexpected legacy portfolio background: classes=%q attrs=%+v", items[0].Attr("class"), legacyImg.Attrs)
	}

	bothImg := testkit.MustFindOne(t, items[1], testkit.Query{Tag: "img", Class: "portfolio-background"}, "both portfolio-background")
	if !items[1].HasClass("has-background") || !strings.Contains(bothImg.Attr("src"), "preferred.png") || bothImg.Attr("alt") != "Preferred Alt" {
		t.Fatalf("expected [background_asset] to take precedence over [background], got attrs=%+v", bothImg.Attrs)
	}
}
