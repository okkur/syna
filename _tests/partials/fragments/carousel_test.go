package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCarouselFragmentSlidesControlsIndicatorsAndAssets(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/carousel.md": "+++\nfragment = \"carousel\"\nweight = 10\nbackground = \"dark\"\n" +
			"title = \"Slides\"\ninterval = 4000\nfade = true\nminHeight = \"400px\"\n+++\n",
		"content/_index/carousel/s2.md": "+++\nweight = 20\ntitle = \"Second Slide\"\nalign = \"right\"\n" +
			"[[buttons]]\n  text = \"Docs\"\n  url_ref = \"docs\"\n  target = \"_blank\"\n  color = \"secondary\"\n+++\nSecond body.\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"First Slide\"\nsubtitle = \"Lead\"\nalign = \"left\"\n" +
			"button_text = \"Go\"\nbutton_url = \"/about/\"\ntarget = \"_blank\"\n" +
			"[asset]\n  image = \"slide.png\"\n  text = \"Slide Alt\"\n+++\nFirst body.\n",
		"content/docs/index.md":  "+++\ntitle = \"Docs\"\n+++\n",
		"content/about/index.md": "+++\ntitle = \"About\"\n+++\n",
		"content/single/index.md": "+++\ntitle = \"Single\"\n+++\n",
		"content/single/carousel.md": "+++\nfragment = \"carousel\"\nweight = 10\nfull_width = true\ninterval = false\n+++\n",
		"content/single/carousel/s1.md": "+++\nweight = 10\ntitle = \"Solo Slide\"\n+++\n",
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/carousel.md": "+++\nfragment = \"carousel\"\nweight = 10\n+++\n",
		"content/nojs/carousel/s1.md": "+++\nweight = 10\ntitle = \"Only Slide\"\n+++\n",
		"content/nojs/carousel/s2.md": "+++\nweight = 20\ntitle = \"Second Slide\"\n+++\n",
		"static/images/slide.png":     string(testkit.PNG1x1),
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)

	car := dom.FindOne(testkit.Query{Tag: "div", ID: "carousel-carousel"})
	if car == nil || !car.HasClass("carousel-fade") || car.Attr("data-interval") != "4000" {
		t.Fatalf("unexpected carousel root: %+v", car)
	}
	slides := car.FindAll(testkit.Query{Tag: "div", Class: "carousel-item"})
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides, got %d", len(slides))
	}
	if !slides[0].HasClass("active") || !strings.Contains(slides[0].Text(), "First Slide") {
		t.Fatalf("expected weight=10 First Slide to be active first, got %q", slides[0].Text())
	}
	if slides[0].FindOne(testkit.Query{Tag: "div", Class: "text-left"}) == nil ||
		slides[1].FindOne(testkit.Query{Tag: "div", Class: "text-right"}) == nil {
		t.Fatal("expected text-left and text-right alignment classes on slides")
	}
	if img := slides[0].FindOne(testkit.Query{Tag: "img"}); img == nil || img.Attr("alt") != "Slide Alt" || !strings.Contains(img.Attr("src"), "slide.png") {
		t.Fatalf("unexpected slide 0 image: %+v", img)
	}
	if b0 := slides[0].FindOne(testkit.Query{Tag: "a", Class: "btn"}); b0 == nil || b0.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("expected rel=noopener noreferrer on slide 0 target=_blank button: %+v", b0)
	}
	if btn := slides[1].FindOne(testkit.Query{Tag: "a", Class: "btn"}); btn == nil || btn.Attr("href") != "/docs/" || btn.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("expected relref /docs/ button on slide 1: %+v", btn)
	}
	indList := testkit.MustFindOne(t, car, testkit.Query{Tag: "ol", Class: "carousel-indicators"}, "carousel indicators")
	if len(indList.FindAll(testkit.Query{Tag: "li"})) != 2 {
		t.Fatal("expected 2 carousel indicators inside ol.carousel-indicators")
	}
	testkit.MustFindOne(t, car, testkit.Query{Tag: "button", Class: "carousel-control-prev"}, "prev btn")
	testkit.MustFindOne(t, car, testkit.Query{Tag: "button", Class: "carousel-control-next"}, "next btn")
	if !strings.Contains(html, "/styles/syna/carousel") || !strings.Contains(html, "scripts/syna-carousel") {
		t.Fatal("expected carousel.css and syna-carousel.js on page")
	}

	singleHTML := testkit.ReadPublicFile(t, pub, "single/index.html")
	testkit.AssertBalancedHTML(t, singleHTML, "single/index.html")
	singleDOM := testkit.ParseHTML(singleHTML)
	singleSec := testkit.MustFindOne(t, singleDOM, testkit.Query{Tag: "section", ID: "carousel"}, "single #carousel")
	testkit.MustFindOne(t, singleSec, testkit.Query{Tag: "div", Class: "w-100"}, "full_width div.w-100")
	singleCar := testkit.MustFindOne(t, singleSec, testkit.Query{Tag: "div", ID: "carousel-carousel"}, "single carousel root")
	if singleCar.Attr("data-interval") != "0" {
		t.Fatalf("expected interval=false -> data-interval=0, got %+v", singleCar.Attrs)
	}
	if singleCar.FindOne(testkit.Query{Tag: "button", Class: "carousel-control-prev"}) != nil ||
		singleCar.FindOne(testkit.Query{Tag: "ol", Class: "carousel-indicators"}) != nil {
		t.Fatal("single-slide carousel should hide controls and indicators")
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "carousel-nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	for _, s := range nojsDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("disable_js = true unexpectedly emitted <script>: %+v", s.Attrs)
		}
	}
	nojsCar := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "div", ID: "carousel-carousel"}, "nojs carousel")
	nojsSlides := nojsCar.FindAll(testkit.Query{Tag: "div", Class: "carousel-item"})
	if len(nojsSlides) != 2 {
		t.Fatalf("disable_js = true carousel expected 2 rendered slides, got %d", len(nojsSlides))
	}
	if nojsCar.FindOne(testkit.Query{Tag: "button", Class: "carousel-control-prev"}) != nil ||
		nojsCar.FindOne(testkit.Query{Tag: "ol", Class: "carousel-indicators"}) != nil {
		t.Fatal("disable_js = true multi-slide carousel should omit controls and indicators")
	}
}

func TestCarouselExplicitFalseControlsZeroIntervalSlotAndSafeMinHeight(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/carousel.md":    "+++\nfragment = \"carousel\"\nweight = 10\ncontrols = false\nindicators = false\ninterval = 0\nminHeight = \"10px; background:url(x)\"\n+++\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
		"content/_index/carousel/s2.md": "+++\nweight = 20\ntitle = \"S2\"\n+++\n",
		"content/_index/carousel2.md":   "+++\nfragment = \"carousel\"\nweight = 20\n+++\n",
		"content/_index/carousel2/s1.md": "+++\nweight = 10\ntitle = \"C2S1\"\n+++\n",
		"content/_index/content.md":     "+++\nfragment = \"content\"\nweight = 30\ntitle = \"Host\"\n+++\nBody\n",
		"content/_index/cslot.md":       "+++\nfragment = \"carousel\"\nslot = \"content/after-content\"\nweight = 10\nfull_width = true\n+++\n",
		"content/_index/cslot/s1.md":    "+++\nweight = 10\ntitle = \"Slotted\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "carousel-edge/index.html")
	if strings.Contains(html, "url(x)") {
		t.Fatal("unsafe carousel minHeight CSS was not rejected")
	}
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "carousel-edge/index.html")

	c1 := dom.FindOne(testkit.Query{Tag: "div", ID: "carousel-carousel"})
	if c1 == nil || c1.Attr("data-interval") != "0" {
		t.Fatalf("unexpected #carousel-carousel: %+v", c1)
	}
	if c1.FindOne(testkit.Query{Tag: "ol", Class: "carousel-indicators"}) != nil ||
		c1.FindOne(testkit.Query{Tag: "button", Class: "carousel-control-prev"}) != nil {
		t.Fatal("controls=false and indicators=false should suppress controls and indicators")
	}
	if !strings.Contains(c1.FindOne(testkit.Query{Tag: "div", Class: "carousel-item"}).Attr("style"), "min-height: 360px;") {
		t.Fatal("invalid minHeight should fall back to 360px")
	}
	if dom.FindOne(testkit.Query{Tag: "div", ID: "carousel2-carousel"}) == nil {
		t.Fatal("missing #carousel2-carousel")
	}
	cslot := dom.FindOne(testkit.Query{Tag: "section", ID: "cslot"})
	if cslot == nil || cslot.FindOne(testkit.Query{Tag: "div", Class: "w-100"}) != nil {
		t.Fatal("slotted carousel should ignore full_width and omit div.w-100")
	}
}

func TestCarouselMultiParagraphSubtitleAndPlainTextAttrs(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/car.md":         "+++\nfragment = \"carousel\"\nweight = 10\ntitle = \"**Hero** [Show](https://example.test)\"\n+++\n",
		"content/_index/car/s1.md":      "+++\nweight = 10\ntitle = \"**Slide** [One](https://example.test)\"\nsubtitle = \"Para 1\\n\\nPara 2\"\n[asset]\n  image = \"s.png\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{"static/images/s.png": testkit.PNG1x1}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "carousel-multip/index.html")
	dom := testkit.ParseHTML(html)
	lead := dom.FindOne(testkit.Query{Tag: "div", Class: "lead"})
	if lead == nil || !lead.HasClass("mb-2") || len(lead.FindAll(testkit.Query{Tag: "p"})) != 2 {
		t.Fatalf("expected <div class=\"lead mb-2\"> with 2 <p> paragraphs, got %+v", lead)
	}
	if region := dom.FindOne(testkit.Query{Tag: "div", Attrs: map[string]string{"role": "region"}}); region == nil || region.Attr("aria-label") != "Hero Show" {
		t.Fatalf("carousel aria-label should strip markdown, got %+v", region)
	}
	if img := dom.FindOne(testkit.Query{Tag: "img", Class: "syna-carousel__img"}); img == nil || img.Attr("alt") != "Slide One" {
		t.Fatalf("carousel img alt should strip markdown, got %+v", img)
	}
}
