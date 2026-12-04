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
			"title = \"ITEM_RIGHT\"\n" +
			"[asset]\n  icon = \"fas fa-cog\"\n  text = \"GearIcon\"\n+++\nRight body\n",
		"content/_index/item_center.md": "+++\nfragment = \"item\"\nweight = 14\nalign = \"center\"\ntitle = \"ITEM_CENTER\"\n+++\nCenter body\n",
	}, testkit.WithExtraConfig("\n[params]\n  debug = true\n"), testkit.WithBinaryFiles(map[string][]byte{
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
		strings.TrimSpace(left.FindOne(testkit.Query{Tag: "h5"}).Text()) != "ITEM_SUB" {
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
	if !left.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/#go"}}).HasClass("anchor") {
		t.Fatal("expected anchor class on /#go")
	}
	if strings.TrimSpace(left.FindOne(testkit.Query{Tag: "td"}).Text()) != "EmbeddedCell" {
		t.Fatal("missing EmbeddedCell in item_left")
	}

	// item right with icon on primary bg -> text-dark
	right := dom.FindOne(testkit.Query{Tag: "section", ID: "item_right_icon"})
	if right == nil || right.FindOne(testkit.Query{Tag: "div", Class: "pl-lg-5"}) == nil ||
		right.FindOne(testkit.Query{Tag: "i", Class: "fa-cog"}) == nil ||
		right.FindOne(testkit.Query{Tag: "i", Class: "text-dark"}) == nil {
		t.Fatal("unexpected #item_right_icon")
	}

	// item center
	center := dom.FindOne(testkit.Query{Tag: "section", ID: "item_center"})
	if center == nil || center.FindOne(testkit.Query{Tag: "div", Class: "justify-content-end"}) == nil {
		t.Fatal("unexpected #item_center")
	}

	// Legacy header/rows deprecation warning in debug mode
	if !strings.Contains(html, "Syna deprecation warning:") ||
		!strings.Contains(html, "FrontMatter variables 'header' and 'rows' in 'item' fragment are deprecated") {
		t.Fatal("expected deprecation warning for item fragment header/rows")
	}
}
