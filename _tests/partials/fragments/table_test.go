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
			"[[rows]]\n" +
			"  [[rows.values]]\n    text = \"PlainLeft\"\n    align = \"left\"\n" +
			"  [[rows.values]]\n    text = \"PlainCenter\"\n    align = \"center\"\n" +
			"  [[rows.values]]\n    text = \"PlainRight\"\n    align = \"right\"\n" +
			"+++\n",
		"content/_index/table_dark.md": "+++\nfragment = \"table\"\nweight = 71\nbackground = \"dark\"\ntitle = \"DARK_TABLE\"\n" +
			"[header]\n  [[header.values]]\n    text = \"DarkCol\"\n" +
			"[[rows]]\n  [[rows.values]]\n    text = \"DarkCell\"\n+++\n",
		"content/_index/table_empty.md": "+++\nfragment = \"table\"\nweight = 72\ntitle = \"EMPTY_TABLE\"\n+++\n",
		"content/_index/table_no_header.md": "+++\nfragment = \"table\"\nweight = 73\ntitle = \"NO_HEADER_TABLE\"\n" +
			"[[rows]]\n  [[rows.values]]\n    text = \"Cell1\"\n  [[rows.values]]\n    icon = \"fas fa-star\"\n+++\n",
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
	if rowBtn == nil || !rowBtn.HasClass("anchor") || rowBtn.Attr("href") != "#row" {
		t.Fatal("unexpected tbody row button")
	}
	if !tds[1].HasClass("text-right") || tds[1].FindOne(testkit.Query{Tag: "i", Class: "fa-2x"}) == nil {
		t.Fatal("unexpected tbody td[1] icon")
	}
	starLink := tds[1].FindOne(testkit.Query{Tag: "a"})
	if starLink == nil || starLink.Attr("href") != "https://example.test/star" {
		t.Fatalf("unexpected icon link href: %+v", starLink)
	}

	rows := tableSec.FindOne(testkit.Query{Tag: "tbody"}).FindAll(testkit.Query{Tag: "tr"})
	if len(rows) != 2 {
		t.Fatalf("expected 2 tbody rows, got %d", len(rows))
	}
	plainTDs := rows[1].FindAll(testkit.Query{Tag: "td"})
	if len(plainTDs) != 3 || !plainTDs[0].HasClass("text-left") ||
		!plainTDs[1].HasClass("text-center") || !plainTDs[1].HasClass("hide-on-mobile") ||
		!plainTDs[2].HasClass("text-right") {
		t.Fatalf("unexpected plain text cell classes")
	}

	darkTbl := dom.FindOne(testkit.Query{Tag: "section", ID: "table_dark"}).FindOne(testkit.Query{Tag: "table"})
	if darkTbl == nil || !darkTbl.HasClass("text-white") || darkTbl.HasClass("text-body") || darkTbl.HasClass("table-inverse") {
		t.Fatalf("unexpected dark table classes: %+v", darkTbl)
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

	noHdr := dom.FindOne(testkit.Query{Tag: "section", ID: "table_no_header"})
	if noHdr == nil || noHdr.FindOne(testkit.Query{Tag: "thead"}) != nil || noHdr.FindOne(testkit.Query{Tag: "a"}) != nil {
		t.Fatalf("table without header or icon url should omit thead and empty <a>: %+v", noHdr)
	}
	if iconEl := noHdr.FindOne(testkit.Query{Tag: "i", Class: "fa-star"}); iconEl == nil || iconEl.Attr("aria-label") != "Star" {
		t.Fatalf("expected accessible aria-label on unlinked table icon, got %+v", iconEl)
	}
}
