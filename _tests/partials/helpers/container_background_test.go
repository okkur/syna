package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestContainerBackgroundImageAndParallax(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/bundle.png": string(testkit.PNG1x1),
		"content/_index/content_bg.md": "+++\nfragment = \"content\"\nweight = 10\nbackground = \"dark\"\n" +
			"[asset]\n  image = \"bundle.png\"\n  use_as_background = true\n  parallax = 50\n+++\nContent body\n",
		"content/_index/slot_child.md": "+++\nfragment = \"content\"\nslot = \"content_bg/after-content\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n+++\nSlot child.\n",
		"content/_index/item_bg.md": "+++\nfragment = \"item\"\nweight = 20\nbackground = \"light\"\n" +
			"title = \"Item\"\n" +
			"[asset]\n  image = \"fg.png\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = true\n+++\nItem body\n",
		"content/_index/items_static.md": "+++\nfragment = \"items\"\nweight = 30\nbackground = \"secondary\"\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = 100\n+++\n",
		"content/_index/items_static/col.md": "+++\nweight = 10\ntitle = \"Col\"\n+++\nCol body\n",
		"content/_index/author_bg.md": "+++\nfragment = \"author\"\nweight = 40\nname = \"Ada\"\n" +
			"[asset]\n  image = \"bg.png\"\n  use_as_background = true\n+++\nBio\n",
		"content/_index/footer_bg.md": "+++\nfragment = \"footer\"\nweight = 50\n" +
			"[asset]\n  image = \"bg.png\"\n  use_as_background = true\n+++\nFooter\n",
		"content/hero/index.md": "+++\ntitle = \"Hero\"\n+++\n",
		"content/hero/hero_num.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Num\"\n" +
			"[header]\n  image = \"bg.png\"\n  parallax = 40\n+++\n",
		"content/hero/hero_bool.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"Bool\"\nparallax = true\n" +
			"[header]\n  image = \"bg.png\"\n+++\n",
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/p0.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"[background_asset]\n  image = \"bg.png\"\n  parallax = 0\n+++\nNoJS fixed.\n",
		"static/images/bg.png": string(testkit.PNG1x1),
		"static/images/fg.png": string(testkit.PNG1x1),
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)

	cSec := dom.FindOne(testkit.Query{Tag: "section", ID: "content_bg"})
	if cSec == nil {
		t.Fatal("missing #content_bg")
	}
	if img := cSec.FindOne(testkit.Query{Tag: "img"}); img != nil {
		t.Fatalf("expected no foreground <img> when asset.use_as_background=true, got %+v", img)
	}
	cWrap := cSec.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-parallax"})
	if cWrap == nil || cWrap.Attr("data-parallax") != "50" {
		t.Fatalf("expected data-parallax=\"50\" wrapper on #content_bg: %+v", cWrap)
	}
	cLayer := cWrap.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-layer"})
	if cLayer == nil || !strings.Contains(cLayer.Attr("style"), "bundle.png") {
		t.Fatalf("expected .fragment-bg-layer with page-bundle bundle.png on #content_bg: %+v", cLayer)
	}
	if slots := cSec.FindAll(testkit.Query{Tag: "section", ID: "slot_child"}); len(slots) != 1 ||
		slots[0].FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-image"}) != nil {
		t.Fatal("slot child with in_slot=true should not render .container-fluid/.fragment-bg-image")
	}

	iSec := dom.FindOne(testkit.Query{Tag: "section", ID: "item_bg"})
	if iSec == nil {
		t.Fatal("missing #item_bg")
	}
	if fgImg := iSec.FindOne(testkit.Query{Tag: "img"}); fgImg == nil || !strings.Contains(fgImg.Attr("src"), "fg.png") {
		t.Fatalf("expected foreground fg.png on #item_bg, got %+v", fgImg)
	}
	iWrap := iSec.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-parallax-fixed"})
	if iWrap == nil || !strings.Contains(iWrap.Attr("style"), "/images/bg.png") {
		t.Fatalf("expected fixed parallax wrapper with bg.png on #item_bg: %+v", iWrap)
	}

	sSec := dom.FindOne(testkit.Query{Tag: "section", ID: "items_static"})
	if sSec == nil {
		t.Fatal("missing #items_static")
	}
	sWrap := sSec.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-image"})
	if sWrap == nil || sWrap.HasClass("fragment-bg-parallax") || !strings.Contains(sWrap.Attr("style"), "/images/bg.png") {
		t.Fatalf("expected static background wrapper for parallax=100: %+v", sWrap)
	}

	for _, id := range []string{"author_bg", "footer_bg"} {
		sec := dom.FindOne(testkit.Query{Tag: "section", ID: id})
		if sec == nil || sec.FindOne(testkit.Query{Tag: "img"}) != nil ||
			sec.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-image"}) == nil {
			t.Fatalf("expected %s to use asset as background without foreground <img>", id)
		}
	}

	heroDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "hero/index.html"))
	hNum := heroDOM.FindOne(testkit.Query{Tag: "header", ID: "hero_num"})
	if hNum == nil || hNum.FindOne(testkit.Query{Tag: "div", Attrs: map[string]string{"data-parallax": "40"}}) == nil ||
		hNum.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-layer"}) == nil {
		t.Fatal("expected hero_num to render numeric data-parallax=40 and .fragment-bg-layer")
	}
	hBool := heroDOM.FindOne(testkit.Query{Tag: "header", ID: "hero_bool"})
	if hBool == nil || hBool.FindOne(testkit.Query{Tag: "div", Class: "parallax"}) == nil {
		t.Fatal("expected hero_bool to keep .parallax fixed class")
	}

	nojsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "nojs/index.html"))
	if nojsDOM.FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-parallax-fixed"}) == nil {
		t.Fatal("expected parallax=0 with disable_js=true to fall back to fragment-bg-parallax-fixed")
	}

	specialPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/sp.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"[background_asset]\n  image = \"my bg's (1).png\"\n+++\nBody\n",
		"static/images/my bg's (1).png": string(testkit.PNG1x1),
	})
	specialHTML := testkit.ReadPublicFile(t, specialPub, "index.html")
	if strings.Contains(strings.ToLower(specialHTML), "zgotmplz") {
		t.Fatal("background image with special chars emitted ZgotmplZ")
	}
	spWrap := testkit.ParseHTML(specialHTML).FindOne(testkit.Query{Tag: "section", ID: "sp"}).FindOne(testkit.Query{Tag: "div", Class: "fragment-bg-image"})
	styleAttr := spWrap.Attr("style")
	if !strings.Contains(styleAttr, "url('") || !strings.Contains(styleAttr, "%27") || !strings.Contains(styleAttr, "%28") || !strings.Contains(styleAttr, "%29") {
		t.Fatalf("expected quoted CSS url() with encoded special chars, got style=%q", styleAttr)
	}
}
