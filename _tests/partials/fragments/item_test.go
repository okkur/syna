package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestItemFragmentAlignmentsButtonsAndEmbeddedTable(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/item_left.md": "+++\nfragment = \"item\"\nweight = 10\nalign = \"left\"\n" +
			"title = \"ITEM_LEFT\"\nsubtitle = \"ITEM_SUB\"\npre = \"Pre *text*\"\npost = \"Post *text*\"\n" +
			"[asset]\n  image = \"sample.png\"\n" +
			"[[buttons]]\n  text = \"ItemCTA\"\n  url = \"#go\"\n" +
			"[header]\n  [[header.values]]\n    text = \"H1\"\n" +
			"[[rows]]\n  [[rows.values]]\n    text = \"EmbeddedCell\"\n" +
			"+++\nItem markdown body\n",
		"content/_index/item_right_icon.md": "+++\nfragment = \"item\"\nweight = 12\nalign = \"right\"\nbackground = \"primary\"\n" +
			"title = \"ITEM_RIGHT\"\npre = \"PRE_RIGHT\"\npost = \"POST_RIGHT\"\n" +
			"[asset]\n  icon = \"fas fa-cog\"\n  text = \"GearIcon\"\n" +
			"[[buttons]]\n  text = \"RightCTA\"\n  url = \"/right\"\n+++\nRight body\n",
		"content/_index/item_center.md": "+++\nfragment = \"item\"\nweight = 14\nalign = \"center\"\ntitle = \"ITEM_CENTER\"\n" +
			"[asset]\n  image = \"sample.png\"\n  url = \"/linked-asset\"\n" +
			"[[buttons]]\n  text = \"CenterCTA\"\n  url = \"/center\"\n+++\nFirst **bold**\n\nSecond para\n",
	}, testkit.WithExtraConfig("\n[params]\n  debug = true\n[markup.goldmark.renderer]\n  unsafe = true\n"), testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "item/index.html")
	dom := testkit.ParseHTML(html)

	// item left
	left := dom.FindOne(testkit.Query{Tag: "section", ID: "item_left"})
	if left == nil || left.FindOne(testkit.Query{Tag: "div", Class: "pr-lg-5"}) == nil {
		t.Fatal("missing #item_left or .pr-lg-5")
	}
	if strings.TrimSpace(left.FindOne(testkit.Query{Tag: "h2"}).Text()) != "ITEM_LEFT" ||
		strings.TrimSpace(left.FindOne(testkit.Query{Tag: "div", Class: "h5"}).Text()) != "ITEM_SUB" ||
		left.FindOne(testkit.Query{Tag: "h5"}) != nil {
		t.Fatal("unexpected item_left title/subtitle")
	}
	for _, want := range []string{"Pre text", "Post text", "Item markdown body"} {
		if !strings.Contains(left.Text(), want) {
			t.Fatalf("item_left missing %q", want)
		}
	}
	if left.FindOne(testkit.Query{Tag: "img"}).Attr("src") != "/images/sample.png" {
		t.Fatal("unexpected item_left img src")
	}
	if !left.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#go"}}).HasClass("anchor") {
		t.Fatal("expected anchor class on #go")
	}
	if strings.TrimSpace(left.FindOne(testkit.Query{Tag: "td"}).Text()) != "EmbeddedCell" {
		t.Fatal("missing EmbeddedCell in item_left")
	}
	if left.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#go"}}) == nil ||
		!left.FindOne(testkit.Query{Tag: "div", Class: "text-lg-left"}).HasClass("text-center") {
		t.Fatal("expected text-lg-left on item_left button wrapper")
	}

	// item right with icon on primary bg -> text-dark
	right := dom.FindOne(testkit.Query{Tag: "section", ID: "item_right_icon"})
	if right == nil || right.FindOne(testkit.Query{Tag: "div", Class: "pl-lg-5"}) == nil ||
		right.FindOne(testkit.Query{Tag: "i", Class: "fa-cog"}) == nil ||
		right.FindOne(testkit.Query{Tag: "i", Class: "text-dark"}) == nil {
		t.Fatal("unexpected #item_right_icon")
	}
	for _, ic := range right.FindAll(testkit.Query{Tag: "i"}) {
		if ic.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=true on item icon, got %+v", ic.Attrs)
		}
	}
	if right.FindOne(testkit.Query{Tag: "div", Class: "text-lg-right"}) == nil {
		t.Fatal("expected text-lg-right on item_right_icon button wrapper")
	}
	mobileBlock := right.FindOne(testkit.Query{Tag: "div", Class: "d-lg-none"})
	if mobileBlock == nil || !strings.Contains(mobileBlock.Text(), "PRE_RIGHT") || !strings.Contains(mobileBlock.Text(), "POST_RIGHT") {
		t.Fatal("missing mobile pre/post in #item_right_icon")
	}
	desktopRow := right.FindOne(testkit.Query{Tag: "div", Class: "justify-content-center"})
	if desktopRow == nil || !desktopRow.HasClass("row") || !desktopRow.HasClass("text-center") {
		t.Fatalf("expected desktop media .row.justify-content-center.text-center in #item_right_icon: %+v", desktopRow)
	}
	if desktopRow.FindOne(testkit.Query{Tag: "div", Class: "row"}) != nil {
		t.Fatal("desktop media .row must not contain invalid nested .row wrappers around pre/post")
	}
	var desktopPrePost int
	for _, d := range desktopRow.FindAll(testkit.Query{Tag: "div", Class: "d-none"}) {
		if d.HasClass("d-lg-block") && (strings.Contains(d.Text(), "PRE_RIGHT") || strings.Contains(d.Text(), "POST_RIGHT")) {
			desktopPrePost++
		}
	}
	if desktopPrePost != 2 {
		t.Fatalf("expected 2 d-none d-lg-block desktop pre/post wrappers, got %d", desktopPrePost)
	}

	// item center
	center := dom.FindOne(testkit.Query{Tag: "section", ID: "item_center"})
	if center == nil || center.FindOne(testkit.Query{Tag: "div", Class: "justify-content-end"}) == nil ||
		center.FindOne(testkit.Query{Tag: "div", Class: "text-lg-center"}) == nil {
		t.Fatal("unexpected #item_center")
	}
	centerBody := center.FindOne(testkit.Query{Tag: "div", Class: "text-left"})
	if centerBody == nil || !centerBody.HasClass("text-lg-center") ||
		centerBody.FindOne(testkit.Query{Tag: "strong"}) == nil ||
		len(centerBody.FindAll(testkit.Query{Tag: "p"})) != 2 {
		t.Fatal("unexpected centered multi-paragraph body in #item_center")
	}
	if got := len(center.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/linked-asset"}})); got != 2 {
		t.Fatalf("expected both mobile and desktop asset links in #item_center, got %d", got)
	}

	// Legacy header/rows deprecation warning in debug mode
	if !strings.Contains(html, "Syna deprecation warning:") ||
		!strings.Contains(html, "FrontMatter variables 'header' and 'rows' in 'item' fragment are deprecated") {
		t.Fatal("expected deprecation warning for item fragment header/rows")
	}
}

func TestItemTitlePageAndHeadingOverride(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":   "+++\ntitle = \"Home\"\n+++\n",
		"content/i/index.md":  "+++\ntitle = \"Item Page\"\n+++\n",
		"content/i/tp.md":     "+++\nfragment = \"item\"\nweight = 10\ntitle_page = true\nsubtitle = \"Lead\"\n+++\nBody\n",
		"content/i/h1.md":     "+++\nfragment = \"item\"\nweight = 20\ntitle = \"Custom H1\"\nheading = \"h1\"\nsubtitle = \"Sub\"\n+++\nBody\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "i/index.html"))
	if h1 := dom.FindOne(testkit.Query{Tag: "section", ID: "tp"}).FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "Item Page" {
		t.Fatal("title_page item should emit <h1> with page title")
	}
	if h1 := dom.FindOne(testkit.Query{Tag: "section", ID: "h1"}).FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "Custom H1" {
		t.Fatal("heading=h1 item should emit <h1>")
	}
	if dom.FindOne(testkit.Query{Tag: "h5"}) != nil {
		t.Fatal("item subtitle should use div.h5 instead of <h5>")
	}
}
