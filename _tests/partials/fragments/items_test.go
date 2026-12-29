package fragments

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reItemPicResized = regexp.MustCompile(`^/_index/items/item_pic_hu_.*\.png$`)

func TestItemsFragmentGridIconsAndRasterResize(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/items.md": "+++\nfragment = \"items\"\nweight = 20\ntitle = \"ITEMS_GRID\"\nbackground = \"primary\"\n+++\n",
		"content/_index/items/c1.md": "+++\nweight = 10\ntitle = \"COL_ICON\"\n" +
			"[asset]\n  icon = \"fas fa-bolt\"\n  url = \"/fast\"\n+++\nFast\n",
		"content/_index/items/c2.md": "+++\nweight = 20\ntitle = \"COL_RASTER\"\n" +
			"[asset]\n  image = \"item_pic.png\"\n  text = \"ItemPic\"\n+++\nPic\n",
		"content/_index/items/c3.md": "+++\nweight = 30\ntitle = \"COL_NO_ASSET_EMPTY\"\n+++\n",
		"content/_index/items/c4.md": "+++\nweight = 40\ntitle = \"COL_LINK_ONLY\"\n" +
			"[asset]\n  url = \"/only-link\"\n+++\nPara A\n\nPara B\n",
	}, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"), testkit.WithBinaryFiles(map[string][]byte{
		"content/_index/items/item_pic.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "items/index.html")
	testkit.AssertNoBadArtifacts(t, html, "items/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "items/index.html")

	items := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "items"}, "#items")
	if got := strings.TrimSpace(testkit.MustFindOne(t, items, testkit.Query{Tag: "h1"}, "#items h1").Text()); got != "ITEMS_GRID" {
		t.Fatalf("#items h1 = %q, want ITEMS_GRID", got)
	}
	cols := items.FindAll(testkit.Query{Tag: "div", Class: "items-column"})
	if len(cols) != 4 {
		t.Fatalf("expected 4 items columns, got %d", len(cols))
	}
	if strings.TrimSpace(testkit.MustFindOne(t, cols[0], testkit.Query{Tag: "h2", Class: "h4"}, "col 0 h2").Text()) != "COL_ICON" ||
		len(cols[0].FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/fast"}})) != 2 ||
		cols[0].FindOne(testkit.Query{Tag: "i", Class: "fa-bolt"}) == nil ||
		cols[0].FindOne(testkit.Query{Tag: "i", Class: "text-dark"}) == nil {
		t.Fatal("unexpected first items column")
	}
	for _, ic := range cols[0].FindAll(testkit.Query{Tag: "i"}) {
		if ic.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=true on items icon, got %+v", ic.Attrs)
		}
	}

	col1Img := testkit.MustFindOne(t, cols[1], testkit.Query{Tag: "img"}, "col 1 img")
	if strings.TrimSpace(testkit.MustFindOne(t, cols[1], testkit.Query{Tag: "h2", Class: "h4"}, "col 1 h2").Text()) != "COL_RASTER" ||
		items.FindOne(testkit.Query{Tag: "h4"}) != nil ||
		len(cols[1].FindAll(testkit.Query{Tag: "a"})) != 0 ||
		!reItemPicResized.MatchString(col1Img.Attr("src")) ||
		col1Img.Attr("alt") != "ItemPic" {
		t.Fatalf("unexpected second items column: img=%+v", col1Img.Attrs)
	}
	if cols[2].FindOne(testkit.Query{Tag: "span", Class: "fa-stack"}) != nil ||
		cols[2].FindOne(testkit.Query{Tag: "i"}) != nil ||
		cols[2].FindOne(testkit.Query{Tag: "img"}) != nil ||
		len(cols[2].FindAll(testkit.Query{Tag: "div", Class: "row"})) != 2 {
		t.Fatalf("empty no-asset column should omit icon stack, img, and description row")
	}
	testkit.MustFindOne(t, cols[3], testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/only-link"}}, "col 3 link")
	if cols[3].FindOne(testkit.Query{Tag: "span", Class: "fa-stack"}) != nil ||
		cols[3].FindOne(testkit.Query{Tag: "i"}) != nil ||
		cols[3].FindOne(testkit.Query{Tag: "img"}) != nil ||
		len(cols[3].FindAll(testkit.Query{Tag: "p"})) != 2 {
		t.Fatalf("link-only multi-paragraph column should omit icon stack and keep 2 <p>")
	}
}

func TestItemsSubitemNamedDashIndexIsRendered(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                   "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":             "+++\nheadless = true\n+++\n",
		"content/_index/items.md":             "+++\nfragment = \"items\"\nweight = 10\n+++\n",
		"content/_index/items/search-index.md": "+++\nweight = 10\ntitle = \"SEARCH_IDX\"\n+++\nDesc\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "items-dash-index/index.html")
	testkit.AssertNoBadArtifacts(t, html, "items-dash-index/index.html")
	dom := testkit.ParseHTML(html)
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "items"}, "#items")
	grid := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "items-grid"}, "items-grid")
	if !grid.HasClass("items-cols-1") {
		t.Fatalf("expected items-cols-1, got %v", grid.Classes())
	}
	h2 := testkit.MustFindOne(t, grid, testkit.Query{Tag: "h2", Class: "h4"}, "search-index h2")
	if strings.TrimSpace(h2.Text()) != "SEARCH_IDX" {
		t.Fatalf("expected h2.h4 SEARCH_IDX for search-index.md subitem, got %q", strings.TrimSpace(h2.Text()))
	}
}
