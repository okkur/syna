package fragments

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestTableFragmentAlignmentsMobileHidingEmptyAndDeprecation(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/table.md": "+++\nfragment = \"table\"\nweight = 70\ntitle = \"DATA_TABLE\"\n" +
			"[header]\n" +
			"  [[header.values]]\n    text = \"Col A\"\n    align = \"left\"\n" +
			"  [[header.values]]\n    text = \"Col B\"\n    align = \"center\"\n    hide_on_mobile = true\n" +
			"  [[header.values]]\n    text = \"Col C\"\n    align = \"right\"\n" +
			"[[rows]]\n" +
			"  [[rows.values]]\n    header = \"RowHead\"\n" +
			"  [[rows.values]]\n    button = \"RowBtn\"\n    url = \"#row\"\n    color = \"success\"\n    align = \"center\"\n" +
			"  [[rows.values]]\n    icon = \"fas fa-star\"\n    url = \"https://example.test/star\"\n    align = \"right\"\n" +
			"+++\n",
		"content/_index/table_empty.md": "+++\nfragment = \"table\"\nweight = 72\ntitle = \"EMPTY_TABLE\"\n+++\n",
		"content/_index/table_md.md":    "+++\nfragment = \"table\"\nweight = 74\ntitle = \"LEGACY_MD_TBL\"\n+++\n| MdH |\n| --- |\n| MdCell |\n",
	}, testkit.WithExtraConfig("\n[params]\n  debug = true\n"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "table/index.html")
	dom := testkit.ParseHTML(html)

	tableSec := dom.FindOne(testkit.Query{Tag: "section", ID: "table"})
	theadTHs := tableSec.FindOne(testkit.Query{Tag: "thead"}).FindAll(testkit.Query{Tag: "th"})
	var thTexts []string
	for _, th := range theadTHs {
		thTexts = append(thTexts, strings.TrimSpace(th.Text()))
	}
	if !slices.Equal(thTexts, []string{"Col A", "Col B", "Col C"}) {
		t.Fatalf("thead th texts = %v", thTexts)
	}
	if !theadTHs[0].HasClass("text-left") || !theadTHs[1].HasClass("text-center") ||
		!theadTHs[1].HasClass("hide-on-mobile") || !theadTHs[2].HasClass("text-right") {
		t.Fatal("unexpected thead th alignment/mobile classes")
	}

	tbodyRow := tableSec.FindOne(testkit.Query{Tag: "tbody"}).FindOne(testkit.Query{Tag: "tr"})
	rowTH := tbodyRow.FindOne(testkit.Query{Tag: "th"})
	if rowTH == nil || strings.TrimSpace(rowTH.Text()) != "RowHead" {
		t.Fatal("missing tbody RowHead <th>")
	}
	tds := tbodyRow.FindAll(testkit.Query{Tag: "td"})
	if len(tds) != 2 || !tds[0].HasClass("hide-on-mobile") || !tds[0].HasClass("text-center") {
		t.Fatal("unexpected tbody td[0]")
	}
	rowBtn := tds[0].FindOne(testkit.Query{Tag: "a", Class: "btn-success"})
	if rowBtn == nil || !rowBtn.HasClass("anchor") || rowBtn.Attr("href") != "/#row" {
		t.Fatal("unexpected tbody row button")
	}
	if !tds[1].HasClass("text-right") || tds[1].FindOne(testkit.Query{Tag: "i", Class: "fa-2x"}) == nil {
		t.Fatal("unexpected tbody td[1] icon")
	}

	emptyTbl := dom.FindOne(testkit.Query{Tag: "section", ID: "table_empty"})
	if emptyTbl == nil || emptyTbl.FindOne(testkit.Query{Tag: "table"}) != nil {
		t.Fatal("empty table fragment should omit <table>")
	}

	if !strings.Contains(html, "LEGACY_MD_TBL") || !strings.Contains(html, "MdCell") {
		t.Fatal("legacy markdown table inside table fragment failed to render")
	}
	if !strings.Contains(html, "Syna deprecation warning:") || !strings.Contains(html, "Fragment 'table' is deprecated") {
		t.Fatal("expected table fragment deprecation warning in debug mode")
	}
}
