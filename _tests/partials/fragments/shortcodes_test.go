package fragments

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestMarkdownTablesAndInlineShortcodes(t *testing.T) {
	t.Parallel()

	// 1) Markdown tables + shortcodes with Goldmark unsafe = false and debug = true (zero deprecation warnings)
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/tbl_content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"MD_TABLE_CONTENT\"\n+++\n" +
			"| Col1 | {{< hide-on-mobile >}}Col2{{< /hide-on-mobile >}} | Col3 | Col4 |\n" +
			"| :--- | :---: | ---: | --- |\n" +
			"| **R1** | Val | {{< button url=\"#target\" color=\"success\" >}}PairedBtn{{< /button >}} | {{< button text=\"SelfBtn\" url=\"/go\" color=\"danger\" />}} |\n" +
			"| **R2** | Val2 | {{< icon icon=\"fas fa-download\" size=\"2x\" url=\"#dl\" >}} | {{< align \"center\" >}}{{< icon \"fas fa-check\" >}}{{< /align >}} |\n\n" +
			"```markdown\n" +
			"{{</* button text=\"LiteralBtn\" url=\"#\" /*/>}}\n" +
			"```\n",
		"content/_index/tbl_item.md": "+++\nfragment = \"item\"\nweight = 20\nbackground = \"dark\"\ntitle = \"MD_TABLE_ITEM\"\n+++\n" +
			"| ItemH1 | ItemH2 |\n" +
			"| :--- | ---: |\n" +
			"| Alpha | Beta |\n",
	}, testkit.WithExtraConfig("\n[params]\n  debug = true\n"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "shortcodes/tables.html")
	dom := testkit.ParseHTML(html)

	contentSec := dom.FindOne(testkit.Query{Tag: "section", ID: "tbl_content"})
	if contentSec == nil || contentSec.FindOne(testkit.Query{Tag: "div", Class: "table-responsive"}) == nil {
		t.Fatal("missing #tbl_content .table-responsive")
	}
	contentTbl := contentSec.FindOne(testkit.Query{Tag: "table", Class: "table"})
	if contentTbl == nil || !contentTbl.HasClass("table-bordered") {
		t.Fatal("missing #tbl_content table.table.table-bordered")
	}
	ths := contentTbl.FindAll(testkit.Query{Tag: "th"})
	if len(ths) != 4 || !ths[0].HasClass("text-left") ||
		!ths[1].HasClass("text-center") || !ths[2].HasClass("text-right") {
		t.Fatalf("unexpected #tbl_content th elements: count=%d", len(ths))
	}
	for i, th := range ths {
		if th.Attr("scope") != "col" {
			t.Fatalf("#tbl_content th[%d] missing scope=\"col\": %+v", i, th.Attrs)
		}
	}
	if ths[1].FindOne(testkit.Query{Tag: "span", Class: "hide-on-mobile"}) == nil {
		t.Fatal("expected span.hide-on-mobile in Col2 header")
	}

	itemSec := dom.FindOne(testkit.Query{Tag: "section", ID: "tbl_item"})
	itemTbl := itemSec.FindOne(testkit.Query{Tag: "table", Class: "table"})
	if itemTbl == nil || !itemTbl.HasClass("table-bordered") {
		t.Fatal("missing #tbl_item table.table.table-bordered")
	}
	itemTHs := itemTbl.FindAll(testkit.Query{Tag: "th"})
	if len(itemTHs) != 2 || strings.TrimSpace(itemTHs[0].Text()) != "ItemH1" || !itemTHs[0].HasClass("text-left") ||
		strings.TrimSpace(itemTHs[1].Text()) != "ItemH2" || !itemTHs[1].HasClass("text-right") {
		t.Fatalf("unexpected #tbl_item headers: %d", len(itemTHs))
	}
	itemTDs := itemTbl.FindAll(testkit.Query{Tag: "td"})
	if len(itemTDs) != 2 || strings.TrimSpace(itemTDs[0].Text()) != "Alpha" || strings.TrimSpace(itemTDs[1].Text()) != "Beta" {
		t.Fatalf("unexpected #tbl_item cells: %d", len(itemTDs))
	}

	for _, want := range []string{
		"align-middle",
		"btn btn-success ignore-color-change anchor",
		`href="#target"`,
		"PairedBtn",
		"btn btn-danger ignore-color-change",
		`href="/go"`,
		"SelfBtn",
		"fas fa-download fa-2x",
		`<div class="text-center"><i class="fas fa-check" aria-hidden="true"></i></div>`,
		`<span class="hide-on-mobile">Col2</span>`,
		`{{&lt; button text=&#34;LiteralBtn&#34; url=&#34;#&#34; /&gt;}}`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in markdown table/shortcode output", want)
		}
	}
	if strings.Contains(html, "LiteralBtn</a>") || strings.Contains(html, "Syna deprecation warning:") {
		t.Fatal("unexpected rendered literal shortcode or deprecation warning")
	}

	// 2) target="_blank", align "end", linked icon title (.sr-only), and same-site vs external hash anchor classes
	extraPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/tbl_extra.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EXTRA\"\n+++\n" +
			"| A | B | C |\n| --- | --- | --- |\n" +
			`| {{< button text="T" url="https://x.test" target="_blank" />}} ` +
			`| {{< align "end" >}}x{{< /align >}} ` +
			`| {{< icon title="Download" icon="fas fa-download" url="/dl" >}} |` + "\n\n" +
			`{{< button text="HomeBtn" url="/#home" />}} ` +
			`{{< button text="ExtBtn" url="https://other.example/#ext" />}} ` +
			`{{< icon title="HomeIcon" icon="fas fa-link" url="/#home" >}} ` +
			`{{< icon title="ExtIcon" icon="fas fa-link" url="https://other.example/#ext" >}}` + "\n",
	})
	extraHTML := testkit.ReadPublicFile(t, extraPub, "index.html")
	testkit.AssertBalancedHTML(t, extraHTML, "shortcodes/extra.html")
	for _, want := range []string{
		`target="_blank" rel="noopener noreferrer"`,
		`<div class="text-right">x</div>`,
		`<span class="sr-only">Download</span>`,
	} {
		if !strings.Contains(extraHTML, want) {
			t.Fatalf("missing %q in extra shortcode output", want)
		}
	}
	extraDOM := testkit.ParseHTML(extraHTML)
	homeLinks := extraDOM.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/#home"}})
	if len(homeLinks) != 2 {
		t.Fatalf("expected 2 /#home shortcode links, got %d", len(homeLinks))
	}
	for _, a := range homeLinks {
		if !a.HasClass("anchor") {
			t.Fatalf("expected anchor class on /#home shortcode link: %+v", a.Attrs)
		}
	}
	extLinks := extraDOM.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://other.example/#ext"}})
	if len(extLinks) != 2 {
		t.Fatalf("expected 2 external hash shortcode links, got %d", len(extLinks))
	}
	for _, a := range extLinks {
		if a.HasClass("anchor") {
			t.Fatalf("external shortcode hash link should not have anchor class: %+v", a.Attrs)
		}
	}

	// 3) Table block attributes use HTML escaping (not Go %q escaping)
	attrPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/tbl_attr.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ATTRS\"\n+++\n" +
			"| H1 | H2 |\n| --- | --- |\n| A | B |\n" +
			"{data-info=\"a & b \\\\ c\"}\n",
	}, testkit.WithExtraConfig("\n[markup.goldmark.parser.attribute]\n  block = true\n"))
	attrHTML := testkit.ReadPublicFile(t, attrPub, "index.html")
	testkit.AssertBalancedHTML(t, attrHTML, "shortcodes/table-attrs.html")
	attrDOM := testkit.ParseHTML(attrHTML)
	attrTable := attrDOM.FindOne(testkit.Query{Tag: "section", ID: "tbl_attr"}).FindOne(testkit.Query{Tag: "table"})
	if attrTable == nil || attrTable.Attr("data-info") != `a & b \ c` {
		t.Fatalf("expected table data-info = %q, got %+v", `a & b \ c`, attrTable)
	}
}

func TestShortcodesRespectUnsafeHTMLAndRenderMarkdownWithLessThan(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"SHORTCODE_SAFETY\"\n+++\n" +
			"{{< align \"center\" >}}<script>alert(1)</script><b>raw-align</b>{{< /align >}}\n\n" +
			"{{< button url=\"#b\" >}}<script>alert(2)</script><b>raw-btn</b>{{< /button >}}\n\n" +
			"{{< hide-on-mobile >}}<script>alert(3)</script><b>raw-mob</b>{{< /hide-on-mobile >}}\n\n" +
			"{{< align \"left\" >}}**a** < **b**{{< /align >}}\n\n" +
			"{{< button url=\"#lt\" >}}a < b and *go*{{< /button >}}\n\n" +
			"{{< hide-on-mobile >}}x < y and **bold**{{< /hide-on-mobile >}}\n\n" +
			"{{< align \"center\" >}}{{< button url=\"#nested\" >}}**Nested** a < b{{< /button >}}{{< /align >}}\n\n" +
			"{{< align \"right\" >}}{{< hide-on-mobile >}}{{< icon \"fas fa-star\" >}} **Star**{{< /hide-on-mobile >}}{{< /align >}}\n\n" +
			"{{< button url=\"#ic\" >}}{{< icon \"fas fa-download\" >}} **DL**{{< /button >}}\n\n" +
			"{{< align \"center\" >}}{{< icon \"fas fa-check\" >}} <b>mixed-raw</b> a < b{{< /align >}}\n",
	}

	// 1) Default Goldmark config (unsafe = false): raw HTML must be omitted, `<` text rendered as Markdown, nested Syna shortcodes still work.
	safePub := testkit.BuildSite(t, files, testkit.WithExpectedWarnings(regexp.MustCompile("Raw HTML omitted")))
	safeHTML := testkit.ReadPublicFile(t, safePub, "index.html")
	testkit.AssertBalancedHTML(t, safeHTML, "shortcodes/safe.html")
	safeDOM := testkit.ParseHTML(safeHTML)
	safeBody := testkit.MustFindOne(t, safeDOM, testkit.Query{Tag: "section", ID: "body"})
	for _, s := range safeBody.FindAll(testkit.Query{Tag: "script"}) {
		t.Fatalf("unsafe raw <script> leaked into #body when Goldmark unsafe = false: %q", s.Text())
	}
	if len(safeBody.FindAll(testkit.Query{Tag: "b"})) != 0 {
		t.Fatal("unsafe raw <b> tags leaked into #body when Goldmark unsafe = false")
	}

	for _, forbidden := range []string{
		"<script>alert(1)</script>",
		"<script>alert(2)</script>",
		"<script>alert(3)</script>",
		"<b>raw-align</b>",
		"<b>raw-btn</b>",
		"<b>raw-mob</b>",
		"<b>mixed-raw</b>",
	} {
		if strings.Contains(safeHTML, forbidden) {
			t.Fatalf("unsafe raw HTML %q leaked when Goldmark unsafe = false", forbidden)
		}
	}

	for _, want := range []string{
		`<div class="text-left"><strong>a</strong> &lt; <strong>b</strong></div>`,
		`a &lt; b and <em>go</em></a>`,
		`<span class="hide-on-mobile">x &lt; y and <strong>bold</strong></span>`,
		`<div class="text-center"><a class="btn btn-primary ignore-color-change anchor" href="#nested"><strong>Nested</strong> a &lt; b</a></div>`,
		`<div class="text-right"><span class="hide-on-mobile"><i class="fas fa-star" aria-hidden="true"></i> <strong>Star</strong></span></div>`,
		`<a class="btn btn-primary ignore-color-change anchor" href="#ic"><i class="fas fa-download" aria-hidden="true"></i> <strong>DL</strong></a>`,
		`<i class="fas fa-check" aria-hidden="true"></i>`,
	} {
		if !strings.Contains(safeHTML, want) {
			t.Fatalf("missing %q in safe shortcode output:\n%s", want, safeHTML)
		}
	}
	safeIcons := safeBody.FindAll(testkit.Query{Tag: "i"})
	if len(safeIcons) != 3 {
		t.Fatalf("expected 3 shortcode <i> icons in #body, got %d", len(safeIcons))
	}
	for _, ic := range safeIcons {
		if ic.Attr("aria-hidden") != "true" && !(ic.Attr("role") == "img" && ic.Attr("aria-label") != "") {
			t.Fatalf("shortcode icon missing aria-hidden or role=img+aria-label: %+v", ic.Attrs)
		}
	}

	// 2) Goldmark unsafe = true: raw HTML is allowed, and `<` text is still rendered as Markdown.
	unsafePub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"))
	unsafeHTML := testkit.ReadPublicFile(t, unsafePub, "index.html")
	testkit.AssertBalancedHTML(t, unsafeHTML, "shortcodes/unsafe.html")
	unsafeDOM := testkit.ParseHTML(unsafeHTML)
	unsafeBody := unsafeDOM.FindOne(testkit.Query{Tag: "section", ID: "body"})
	if len(unsafeBody.FindAll(testkit.Query{Tag: "b"})) != 4 {
		t.Fatalf("expected 4 raw <b> elements in #body when unsafe = true, got %d", len(unsafeBody.FindAll(testkit.Query{Tag: "b"})))
	}

	for _, want := range []string{
		"<b>raw-align</b>",
		"<b>raw-btn</b>",
		"<b>raw-mob</b>",
		"<b>mixed-raw</b>",
		`<div class="text-left"><strong>a</strong> &lt; <strong>b</strong></div>`,
		`a &lt; b and <em>go</em></a>`,
		`<span class="hide-on-mobile">x &lt; y and <strong>bold</strong></span>`,
	} {
		if !strings.Contains(unsafeHTML, want) {
			t.Fatalf("missing %q in unsafe=true shortcode output", want)
		}
	}

	// 3) Markdown with `<` and nested Syna shortcodes (no raw HTML) must build with zero warnings under unsafe = false.
	cleanPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/clean.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"CLEAN\"\n+++\n" +
			"{{< align \"left\" >}}**a** < **b**{{< /align >}}\n\n" +
			"{{< align >}}no-arg-align{{< /align >}}\n\n" +
			"{{< button url=\"#lt\" >}}a < b and *go*{{< /button >}}\n\n" +
			"{{< button \"PosBtn\" \"#pos\" />}}\n\n" +
			"{{< icon >}}\n\n" +
			"{{< hide-on-mobile >}}x < y and **bold**{{< /hide-on-mobile >}}\n\n" +
			"{{< align \"center\" >}}{{< button url=\"#nested\" >}}{{< icon \"fas fa-check\" >}} **OK**{{< /button >}}{{< /align >}}\n",
	})
	cleanHTML := testkit.ReadPublicFile(t, cleanPub, "index.html")
	testkit.AssertBalancedHTML(t, cleanHTML, "shortcodes/clean.html")
	cleanSec := testkit.MustFindOne(t, testkit.ParseHTML(cleanHTML), testkit.Query{Tag: "section", ID: "clean"}, "#clean")
	if gotIcons := len(cleanSec.FindAll(testkit.Query{Tag: "i"})); gotIcons != 1 {
		t.Fatalf("empty {{< icon >}} must not emit empty <i>: expected 1 icon total, got %d", gotIcons)
	}
	for _, want := range []string{
		`<div class="text-left"><strong>a</strong> &lt; <strong>b</strong></div>`,
		`<div>no-arg-align</div>`,
		`a &lt; b and <em>go</em></a>`,
		`href="#pos">PosBtn</a>`,
		`<span class="hide-on-mobile">x &lt; y and <strong>bold</strong></span>`,
		`<div class="text-center"><a class="btn btn-primary ignore-color-change anchor" href="#nested"><i class="fas fa-check" aria-hidden="true"></i> <strong>OK</strong></a></div>`,
	} {
		if !strings.Contains(cleanHTML, want) {
			t.Fatalf("missing %q in clean shortcode output", want)
		}
	}
}

func TestShortcodePlaceholdersNeverLeak(t *testing.T) {
	t.Parallel()

	var icons strings.Builder
	for i := 0; i < 12; i++ {
		icons.WriteString(`{{< icon "fas fa-check" >}} `)
	}
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"PLACEHOLDERS\"\n+++\n" +
			"{{< align \"center\" >}}" + icons.String() + "{{< /align >}}\n\n" +
			"| Action |\n| :--- |\n| {{< align \"center\" >}}{{< button url=\"#t\" >}}{{< icon \"fas fa-star\" >}} Go{{< /button >}}{{< /align >}} |\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "shortcodes/placeholders.html")
	if strings.Contains(html, "SYNAINTERNALSC") {
		t.Fatal("shortcode placeholder token SYNAINTERNALSC leaked into rendered HTML")
	}
	dom := testkit.ParseHTML(html)
	contentBody := dom.FindOne(testkit.Query{Tag: "section", ID: "body"}).FindOne(testkit.Query{Tag: "div", Class: "content-body"})
	firstCenter := contentBody.FindOne(testkit.Query{Tag: "div", Class: "text-center"})
	if firstCenter == nil {
		t.Fatal("missing first div.text-center")
	}
	if got := len(firstCenter.FindAll(testkit.Query{Tag: "i"})); got != 12 {
		t.Fatalf("expected 12 <i> icons inside first div.text-center, got %d", got)
	}
	tblCell := testkit.MustFindOne(t, contentBody, testkit.Query{Tag: "td"}, "table cell")
	tblBtn := testkit.MustFindOne(t, tblCell, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#t"}}, "table cell button")
	if !strings.Contains(tblBtn.Text(), "Go") || tblBtn.FindOne(testkit.Query{Tag: "i", Class: "fa-star"}) == nil {
		t.Fatalf("unexpected table cell nested shortcode button: %+v", tblBtn)
	}
}

func TestIconShortcodeAccessibleName(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n" +
			"{{< icon icon=\"fas fa-download\" url=\"/dl\" >}}\n\n" +
			"{{< icon \"fas fa-check\" >}}\n\n" +
			"{{< icon icon=\"fas fa-info\" title=\"More info\" >}}\n\n" +
			"{{< icon icon=\"fas fa-fw\" url=\"https://docs.example.org/p\" >}}\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "shortcodes/icon-a11y.html")
	dom := testkit.ParseHTML(html)
	dl := testkit.MustFindOne(t, dom, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/dl"}}, "/dl link")
	if dl.Attr("aria-label") != "Download" {
		t.Fatalf("expected linked icon <a> to have aria-label=\"Download\", got %+v", dl.Attrs)
	}
	if sr := testkit.MustFindOne(t, dl, testkit.Query{Tag: "span", Class: "sr-only"}, "dl sr-only"); strings.TrimSpace(sr.Text()) != "Download" {
		t.Fatalf("expected .sr-only Download inside linked icon, got %q", sr.Text())
	}
	if icon := testkit.MustFindOne(t, dl, testkit.Query{Tag: "i"}, "dl icon"); icon.Attr("aria-hidden") != "true" {
		t.Fatalf("expected linked icon <i> to have aria-hidden=\"true\", got %+v", icon.Attrs)
	}
	if dec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "i", Class: "fa-check"}, "decorative icon"); dec.Attr("aria-hidden") != "true" {
		t.Fatalf("expected decorative icon <i> to have aria-hidden=\"true\", got %+v", dec.Attrs)
	}
	if info := testkit.MustFindOne(t, dom, testkit.Query{Tag: "i", Class: "fa-info"}, "titled icon"); info.Attr("role") != "img" || info.Attr("aria-label") != "More info" {
		t.Fatalf("expected titled icon <i> to have role=\"img\" aria-label=\"More info\", got %+v", info.Attrs)
	}
	tier3 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://docs.example.org/p"}}, "tier3 link")
	if tier3.Attr("aria-label") != "docs.example.org" {
		t.Fatalf("expected Tier 3 host fallback aria-label=\"docs.example.org\", got %+v", tier3.Attrs)
	}
}
