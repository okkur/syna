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
	if len(car.FindAll(testkit.Query{Tag: "li"})) != 2 {
		t.Fatal("expected 2 carousel indicators")
	}
	if car.FindOne(testkit.Query{Tag: "button", Class: "carousel-control-prev"}) == nil ||
		car.FindOne(testkit.Query{Tag: "button", Class: "carousel-control-next"}) == nil {
		t.Fatal("expected prev and next <button> controls")
	}
	if !strings.Contains(html, "/styles/syna/carousel") || !strings.Contains(html, "scripts/syna-carousel") {
		t.Fatal("expected carousel.css and syna-carousel.js on page")
	}

	singleHTML := testkit.ReadPublicFile(t, pub, "single/index.html")
	testkit.AssertBalancedHTML(t, singleHTML, "single/index.html")
	singleDOM := testkit.ParseHTML(singleHTML)
	singleCar := singleDOM.FindOne(testkit.Query{Tag: "div", ID: "carousel-carousel"})
	if singleCar == nil || singleCar.Attr("data-interval") != "0" {
		t.Fatalf("expected interval=false -> data-interval=0, got %+v", singleCar)
	}
	if singleCar.FindOne(testkit.Query{Tag: "button", Class: "carousel-control-prev"}) != nil ||
		singleCar.FindOne(testkit.Query{Tag: "ol", Class: "carousel-indicators"}) != nil {
		t.Fatal("single-slide carousel should hide controls and indicators")
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	if strings.Contains(nojsHTML, "scripts/syna-carousel") {
		t.Fatal("disable_js = true should suppress syna-carousel.js")
	}
	nojsDOM := testkit.ParseHTML(nojsHTML)
	if nojsDOM.FindOne(testkit.Query{Tag: "button", Class: "carousel-control-prev"}) != nil ||
		nojsDOM.FindOne(testkit.Query{Tag: "ol", Class: "carousel-indicators"}) != nil {
		t.Fatal("disable_js = true multi-slide carousel should omit controls and indicators")
	}
}
