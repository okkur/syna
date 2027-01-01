package fragments

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestItemFragmentAlignmentsButtonsAndMarkdownTable(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/item_left.md": "+++\nfragment = \"item\"\nweight = 10\nalign = \"left\"\n" +
			"title = \"ITEM_LEFT\"\nsubtitle = \"ITEM_SUB\"\npre = \"Pre *text*\"\npost = \"Post *text*\"\n" +
			"[asset]\n  image = \"sample.png\"\n" +
			"[[buttons]]\n  text = \"ItemCTA\"\n  url = \"#go\"\n" +
			"+++\nItem markdown body\n\n| H1 |\n| --- |\n| EmbeddedCell |\n",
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
	testkit.AssertNoBadArtifacts(t, html, "item/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "item/index.html")

	// item left
	left := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "item_left"}, "#item_left")
	testkit.MustFindOne(t, left, testkit.Query{Tag: "div", Class: "pr-lg-5"}, "#item_left .pr-lg-5")
	if strings.TrimSpace(testkit.MustFindOne(t, left, testkit.Query{Tag: "h1"}, "#item_left h1").Text()) != "ITEM_LEFT" ||
		strings.TrimSpace(testkit.MustFindOne(t, left, testkit.Query{Tag: "div", Class: "h5"}, "#item_left subtitle").Text()) != "ITEM_SUB" ||
		left.FindOne(testkit.Query{Tag: "h5"}) != nil {
		t.Fatal("unexpected item_left title/subtitle")
	}
	for _, want := range []string{"Pre text", "Post text", "Item markdown body"} {
		if !strings.Contains(left.Text(), want) {
			t.Fatalf("item_left missing %q", want)
		}
	}
	if len(left.FindAll(testkit.Query{Tag: "em"})) < 2 {
		t.Fatal("expected markdown <em> elements for item_left pre/post")
	}
	if testkit.MustFindOne(t, left, testkit.Query{Tag: "img"}, "item_left img").Attr("src") != "/images/sample.png" {
		t.Fatal("unexpected item_left img src")
	}
	if !testkit.MustFindOne(t, left, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#go"}}, "#go cta").HasClass("anchor") {
		t.Fatal("expected anchor class on #go")
	}
	leftWrap := testkit.MustFindOne(t, left, testkit.Query{Tag: "div", Class: "table-responsive"}, "markdown table wrapper")
	leftTbl := testkit.MustFindOne(t, leftWrap, testkit.Query{Tag: "table", Class: "table"}, "markdown table")
	if !leftTbl.HasClass("table-bordered") {
		t.Fatalf("expected table.table.table-bordered on item_left markdown table: %v", leftTbl.Classes())
	}
	if th := testkit.MustFindOne(t, leftTbl, testkit.Query{Tag: "th"}, "markdown table th"); th.Attr("scope") != "col" || strings.TrimSpace(th.Text()) != "H1" {
		t.Fatalf("unexpected markdown table th: %+v", th.Attrs)
	}
	if strings.TrimSpace(testkit.MustFindOne(t, leftTbl, testkit.Query{Tag: "td"}, "markdown table td").Text()) != "EmbeddedCell" {
		t.Fatal("missing EmbeddedCell in item_left")
	}
	if !testkit.MustFindOne(t, left, testkit.Query{Tag: "div", Class: "text-lg-left"}, "item_left btn wrapper").HasClass("text-center") {
		t.Fatal("expected text-lg-left text-center on item_left button wrapper")
	}

	// item right with icon on primary bg -> text-dark
	right := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "item_right_icon"}, "#item_right_icon")
	testkit.MustFindOne(t, right, testkit.Query{Tag: "div", Class: "pl-lg-5"}, "#item_right_icon .pl-lg-5")
	testkit.MustFindOne(t, right, testkit.Query{Tag: "i", Class: "fa-cog"}, "#item_right_icon fa-cog")
	testkit.MustFindOne(t, right, testkit.Query{Tag: "i", Class: "text-dark"}, "#item_right_icon text-dark")
	for _, ic := range right.FindAll(testkit.Query{Tag: "i"}) {
		if ic.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=true on item icon, got %+v", ic.Attrs)
		}
	}
	if testkit.MustFindOne(t, right, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/right"}}, "RightCTA").HasClass("anchor") {
		t.Fatal("non-hash /right button should not have anchor class")
	}
	testkit.MustFindOne(t, right, testkit.Query{Tag: "div", Class: "text-lg-right"}, "#item_right_icon btn wrapper")
	mobileBlock := testkit.MustFindOne(t, right, testkit.Query{Tag: "div", Class: "d-lg-none"}, "mobile block")
	if !strings.Contains(mobileBlock.Text(), "PRE_RIGHT") || !strings.Contains(mobileBlock.Text(), "POST_RIGHT") {
		t.Fatal("missing mobile pre/post in #item_right_icon")
	}
	desktopRow := testkit.MustFindOne(t, right, testkit.Query{Tag: "div", Class: "justify-content-center"}, "desktop media row")
	if !desktopRow.HasClass("row") || !desktopRow.HasClass("text-center") {
		t.Fatalf("expected desktop media .row.justify-content-center.text-center in #item_right_icon: %v", desktopRow.Classes())
	}
	testkit.AssertNoNestedRow(t, desktopRow, "item_right_icon desktop media")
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
	center := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "item_center"}, "#item_center")
	testkit.MustFindOne(t, center, testkit.Query{Tag: "div", Class: "justify-content-end"}, "#item_center justify-content-end")
	testkit.MustFindOne(t, center, testkit.Query{Tag: "div", Class: "text-lg-center"}, "#item_center text-lg-center")
	centerBody := testkit.MustFindOne(t, center, testkit.Query{Tag: "div", Class: "text-left"}, "#item_center body")
	if !centerBody.HasClass("text-lg-center") ||
		centerBody.FindOne(testkit.Query{Tag: "strong"}) == nil ||
		len(centerBody.FindAll(testkit.Query{Tag: "p"})) != 2 {
		t.Fatal("unexpected centered multi-paragraph body in #item_center")
	}
	if got := len(center.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/linked-asset"}})); got != 2 {
		t.Fatalf("expected both mobile and desktop asset links in #item_center, got %d", got)
	}

	// Markdown tables in item fragments must not trigger any legacy deprecation warning
	if strings.Contains(html, "Syna deprecation warning:") {
		t.Fatal("unexpected Syna deprecation warning for item fragment with Markdown table")
	}
}

func TestItemRemovedHeaderRowsEmitsWarning(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/both.md": "+++\nfragment = \"item\"\nweight = 10\ntitle = \"BOTH\"\n" +
			"[header]\n  [[header.values]]\n    text = \"H1\"\n" +
			"[[rows]]\n  [[rows.values]]\n    text = \"LegacyCell\"\n" +
			"+++\nBoth body.\n",
		"content/_index/hdr_only.md": "+++\nfragment = \"item\"\nweight = 20\ntitle = \"HDR_ONLY\"\n" +
			"[header]\n  [[header.values]]\n    text = \"H2\"\n" +
			"+++\nHeader only body.\n",
		"content/_index/rows_only.md": "+++\nfragment = \"item\"\nweight = 30\ntitle = \"ROWS_ONLY\"\n" +
			"[[rows]]\n  [[rows.values]]\n    text = \"RowsOnlyCell\"\n" +
			"+++\nRows only body.\n",
	}, testkit.WithExpectedWarnings(
		regexp.MustCompile(`item fragment "both" uses removed 'header'/'rows' frontmatter table parameters`),
		regexp.MustCompile(`item fragment "hdr_only" uses removed 'header'/'rows' frontmatter table parameters`),
		regexp.MustCompile(`item fragment "rows_only" uses removed 'header'/'rows' frontmatter table parameters`),
	))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "item-removed-table/index.html")
	testkit.AssertNoBadArtifacts(t, html, "item-removed-table/index.html")
	dom := testkit.ParseHTML(html)
	if len(dom.FindAll(testkit.Query{Tag: "table"})) != 0 {
		t.Fatal("removed item header/rows frontmatter must not render any <table>")
	}
	for _, want := range []string{"Both body.", "Header only body.", "Rows only body."} {
		if !strings.Contains(html, want) {
			t.Fatalf("expected item body %q to still render", want)
		}
	}
	for _, forbidden := range []string{"LegacyCell", "RowsOnlyCell"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("removed item table cell %q must not render", forbidden)
		}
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

	html := testkit.ReadPublicFile(t, pub, "i/index.html")
	testkit.AssertBalancedHTML(t, html, "item-title-page/index.html")
	testkit.AssertNoBadArtifacts(t, html, "item-title-page/index.html")
	dom := testkit.ParseHTML(html)
	if h1 := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "tp"}, "#tp"), testkit.Query{Tag: "h1"}, "#tp h1"); strings.TrimSpace(h1.Text()) != "Item Page" {
		t.Fatalf("title_page item h1 = %q, want Item Page", strings.TrimSpace(h1.Text()))
	}
	if h1 := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "h1"}, "#h1"), testkit.Query{Tag: "h1"}, "#h1 h1"); strings.TrimSpace(h1.Text()) != "Custom H1" {
		t.Fatalf("heading=h1 item h1 = %q, want Custom H1", strings.TrimSpace(h1.Text()))
	}
	if dom.FindOne(testkit.Query{Tag: "h5"}) != nil {
		t.Fatal("item subtitle should use div.h5 instead of <h5>")
	}
}
