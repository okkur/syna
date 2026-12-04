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
	}, testkit.WithBinaryFiles(map[string][]byte{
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
	if len(cols) != 2 {
		t.Fatalf("expected 2 items columns, got %d", len(cols))
	}
	if strings.TrimSpace(cols[0].FindOne(testkit.Query{Tag: "h3", Class: "h4"}).Text()) != "COL_ICON" ||
		len(cols[0].FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/fast"}})) != 2 ||
		cols[0].FindOne(testkit.Query{Tag: "i", Class: "fa-bolt"}) == nil ||
		cols[0].FindOne(testkit.Query{Tag: "i", Class: "text-dark"}) == nil {
		t.Fatal("unexpected first items column")
	}

	if strings.TrimSpace(cols[1].FindOne(testkit.Query{Tag: "h3", Class: "h4"}).Text()) != "COL_RASTER" ||
		items.FindOne(testkit.Query{Tag: "h4"}) != nil ||
		len(cols[1].FindAll(testkit.Query{Tag: "a"})) != 0 ||
		!reItemPicResized.MatchString(cols[1].FindOne(testkit.Query{Tag: "img"}).Attr("src")) {
		t.Fatal("unexpected second items column")
	}
}
