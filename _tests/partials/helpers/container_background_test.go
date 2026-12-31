package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestContainerBackgroundImageAndParallax(t *testing.T) {
	t.Parallel()

	// Ensure use_as_background has been removed from all fragment templates.
	if bgAssetFrags := testkit.DiscoverFragmentsMatching(t, "use_as_background"); len(bgAssetFrags) != 0 {
		t.Fatalf("expected no fragments referencing use_as_background, found: %v", bgAssetFrags)
	}

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/bundle.png": string(testkit.PNG1x1),
		"content/_index/content_bg.md": "+++\nfragment = \"content\"\nweight = 10\nbackground = \"dark\"\n" +
			"padding = \"py-2 bad-class;color:red\"\n" +
			"[background_asset]\n  image = \"bundle.png\"\n  parallax = 50\n+++\nContent body\n",
		"content/_index/slot_child.md": "+++\nfragment = \"content\"\nslot = \"content_bg/after-content\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n+++\nSlot child.\n",
		"content/_index/item_bg.md": "+++\nfragment = \"item\"\nweight = 20\nbackground = \"light\"\n" +
			"title = \"Item\"\n" +
			"[asset]\n  image = \"fg.png\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = true\n+++\nItem body\n",
		"content/_index/items_static.md": "+++\nfragment = \"items\"\nweight = 30\nbackground = \"secondary\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = 100\n+++\n",
		"content/_index/items_static/col.md": "+++\nweight = 10\ntitle = \"Col\"\n+++\nCol body\n",
		"content/_index/content_uab.md": "+++\nfragment = \"content\"\nweight = 35\nbackground = \"dark\"\n" +
			"[asset]\n  image = \"fg.png\"\n  use_as_background = true\n+++\nContent UAB body\n",
		"content/_index/item_uab.md": "+++\nfragment = \"item\"\nweight = 37\nbackground = \"dark\"\n" +
			"title = \"ItemUAB\"\n" +
			"[asset]\n  image = \"fg.png\"\n  use_as_background = true\n+++\nItem UAB body\n",
		"content/_index/author_uab.md": "+++\nfragment = \"author\"\nweight = 40\nname = \"Ada\"\n" +
			"[asset]\n  image = \"fg.png\"\n  use_as_background = true\n+++\nBio\n",
		"content/_index/footer_uab.md": "+++\nfragment = \"footer\"\nweight = 50\n" +
			"[asset]\n  image = \"fg.png\"\n  use_as_background = true\n+++\nFooter\n",
		"content/_index/list_bg.md": "+++\nfragment = \"list\"\nweight = 60\nsection = \"posts\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n+++\n",
		"content/posts/_index.md": "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1/index.md": "+++\ntitle = \"P1\"\n+++\n",
		"content/posts/p1/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"P1\"\n" +
			"[asset]\n  image = \"fg.png\"\n  use_as_background = true\n+++\nPost body\n",
		"content/hero/index.md": "+++\ntitle = \"Hero\"\n+++\n",
		"content/hero/hero_num.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Num\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = 40\n+++\n",
		"content/hero/hero_bool.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"Bool\"\nparallax = true\n" +
			"[background_asset]\n  image = \"bg.png\"\n+++\n",
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/p0.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = 0\n+++\nNoJS fixed.\n",
		"static/images/bg.png": string(testkit.PNG1x1),
		"static/images/fg.png": string(testkit.PNG1x1),
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)

	cSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "content_bg"}, "#content_bg")
	if img := cSec.FindOne(testkit.Query{Tag: "img"}); img != nil {
		t.Fatalf("expected no foreground <img> when only [background_asset] is set, got %+v", img)
	}
	// Invalid padding token must be rejected, falling back to py-5.
	cInner := testkit.MustFindOne(t, cSec, testkit.Query{Tag: "div", Class: "container"}, "#content_bg .container")
	if !cInner.HasClass("py-5") || strings.Contains(cInner.Attr("class"), "bad-class") {
		t.Fatalf("invalid padding must fall back to py-5, got class=%q", cInner.Attr("class"))
	}
	cWrap := testkit.MustFindOne(t, cSec, testkit.Query{Tag: "div", Class: "fragment-bg-parallax"}, "#content_bg parallax wrapper")
	if cWrap.Attr("data-parallax") != "50" {
		t.Fatalf("expected data-parallax=\"50\" wrapper on #content_bg: %+v", cWrap.Attrs)
	}
	cLayer := testkit.MustFindOne(t, cWrap, testkit.Query{Tag: "div", Class: "fragment-bg-layer"}, "#content_bg .fragment-bg-layer")
	if !strings.Contains(cLayer.Attr("style"), "bundle.png") || cLayer.Attr("aria-hidden") != "true" {
		t.Fatalf("expected .fragment-bg-layer with bundle.png and aria-hidden=\"true\", got attrs=%v", cLayer.Attrs)
	}
	if slots := cSec.FindAll(testkit.Query{Tag: "section", ID: "slot_child"}); len(slots) != 1 ||
		slots[0].FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-image"}) != nil {
		t.Fatal("slot child with in_slot=true should not render .container-fluid/.fragment-bg-image")
	}

	iSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "item_bg"}, "#item_bg")
	if fgImg := iSec.FindOne(testkit.Query{Tag: "img"}); fgImg == nil || !strings.Contains(fgImg.Attr("src"), "fg.png") {
		t.Fatalf("expected foreground fg.png on #item_bg, got %+v", fgImg)
	}
	iWrap := testkit.MustFindOne(t, iSec, testkit.Query{Tag: "div", Class: "fragment-bg-parallax-fixed"}, "#item_bg fixed parallax")
	if !strings.Contains(iWrap.Attr("style"), "/images/bg.png") {
		t.Fatalf("expected fixed parallax wrapper with bg.png on #item_bg: %+v", iWrap.Attrs)
	}

	sSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "items_static"}, "#items_static")
	sWrap := testkit.MustFindOne(t, sSec, testkit.Query{Tag: "div", Class: "fragment-bg-image"}, "#items_static bg")
	if sWrap.HasClass("fragment-bg-parallax") || !strings.Contains(sWrap.Attr("style"), "/images/bg.png") {
		t.Fatalf("expected static background wrapper for parallax=100: %+v", sWrap.Attrs)
	}

	// [asset] is pure foreground: use_as_background=true is ignored everywhere (no .fragment-bg-image, still renders foreground <img>).
	for _, id := range []string{"content_uab", "item_uab", "author_uab", "footer_uab"} {
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: id}, "#"+id)
		if fg := sec.FindOne(testkit.Query{Tag: "img"}); fg == nil || !strings.Contains(fg.Attr("src"), "fg.png") {
			t.Fatalf("#%s must render foreground fg.png when asset.use_as_background=true is ignored, got %+v", id, fg)
		}
		if sec.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-image"}) != nil {
			t.Fatalf("#%s must not emit .fragment-bg-image from [asset]", id)
		}
	}
	listSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "list_bg"}, "#list_bg")
	testkit.MustFindOne(t, listSec, testkit.Query{Tag: "div", Class: "fragment-bg-image"}, "#list_bg .fragment-bg-image")
	if thumb := listSec.FindOne(testkit.Query{Tag: "img"}); thumb == nil || !strings.Contains(thumb.Attr("src"), "fg.png") {
		t.Fatalf("#list_bg must still emit post foreground thumbnail when post [asset] has use_as_background=true, got %+v", thumb)
	}

	heroDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "hero/index.html"))
	hNum := testkit.MustFindOne(t, heroDOM, testkit.Query{Tag: "header", ID: "hero_num"}, "#hero_num")
	testkit.MustFindOne(t, hNum, testkit.Query{Tag: "div", Attrs: map[string]string{"data-parallax": "40"}}, "#hero_num data-parallax")
	hLayer := testkit.MustFindOne(t, hNum, testkit.Query{Tag: "div", Class: "fragment-bg-layer"}, "#hero_num .fragment-bg-layer")
	if hLayer.Attr("aria-hidden") != "true" {
		t.Fatalf("hero .fragment-bg-layer missing aria-hidden=\"true\": %+v", hLayer.Attrs)
	}
	hBool := testkit.MustFindOne(t, heroDOM, testkit.Query{Tag: "header", ID: "hero_bool"}, "#hero_bool")
	testkit.MustFindOne(t, hBool, testkit.Query{Tag: "div", Class: "parallax"}, "#hero_bool .parallax")

	nojsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "nojs/index.html"))
	testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "div", Class: "fragment-bg-parallax-fixed"}, "nojs fixed parallax")

	specialPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/sp.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"[background_asset]\n  image = \"my bg's (1).png\"\n+++\nBody\n",
		"static/images/my bg's (1).png": string(testkit.PNG1x1),
	})
	specialHTML := testkit.ReadPublicFile(t, specialPub, "index.html")
	testkit.AssertNoBadArtifacts(t, specialHTML, "special/index.html")
	spWrap := testkit.MustFindOne(t, testkit.MustFindOne(t, testkit.ParseHTML(specialHTML), testkit.Query{Tag: "section", ID: "sp"}, "#sp"), testkit.Query{Tag: "div", Class: "fragment-bg-image"}, "#sp bg")
	styleAttr := spWrap.Attr("style")
	if !strings.Contains(styleAttr, "url('") || !strings.Contains(styleAttr, "%27") || !strings.Contains(styleAttr, "%28") || !strings.Contains(styleAttr, "%29") {
		t.Fatalf("expected quoted CSS url() with encoded special chars, got style=%q", styleAttr)
	}
}
