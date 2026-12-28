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
	dom := testkit.ParseHTML(html)

	items := dom.FindOne(testkit.Query{Tag: "section", ID: "items"})
	if items == nil {
		t.Fatal("missing #items")
	}
	cols := items.FindAll(testkit.Query{Tag: "div", Class: "items-column"})
	if len(cols) != 4 {
		t.Fatalf("expected 4 items columns, got %d", len(cols))
	}
	if strings.TrimSpace(cols[0].FindOne(testkit.Query{Tag: "h3", Class: "h4"}).Text()) != "COL_ICON" ||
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

	if strings.TrimSpace(cols[1].FindOne(testkit.Query{Tag: "h3", Class: "h4"}).Text()) != "COL_RASTER" ||
		items.FindOne(testkit.Query{Tag: "h4"}) != nil ||
		len(cols[1].FindAll(testkit.Query{Tag: "a"})) != 0 ||
		!reItemPicResized.MatchString(cols[1].FindOne(testkit.Query{Tag: "img"}).Attr("src")) {
		t.Fatal("unexpected second items column")
	}
	if cols[2].FindOne(testkit.Query{Tag: "span", Class: "fa-stack"}) != nil ||
		cols[2].FindOne(testkit.Query{Tag: "i"}) != nil ||
		cols[2].FindOne(testkit.Query{Tag: "img"}) != nil ||
		len(cols[2].FindAll(testkit.Query{Tag: "div", Class: "row"})) != 2 {
		t.Fatalf("empty no-asset column should omit icon stack, img, and description row")
	}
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
	dom := testkit.ParseHTML(html)
	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "items"})
	grid := sec.FindOne(testkit.Query{Tag: "div", Class: "items-grid"})
	if grid == nil || !grid.HasClass("items-cols-1") {
		t.Fatalf("expected items-cols-1, got %+v", grid)
	}
	h2 := grid.FindOne(testkit.Query{Tag: "h2", Class: "h4"})
	if h2 == nil || strings.TrimSpace(h2.Text()) != "SEARCH_IDX" {
		t.Fatalf("expected h2.h4 SEARCH_IDX for search-index.md subitem, got %+v", h2)
	}
}
