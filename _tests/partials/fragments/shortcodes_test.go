package fragments

import (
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
	for _, want := range []string{
		`<div class="table-responsive">`,
		`<table class="table table-bordered"`,
		"text-left",
		"text-center",
		"text-right",
		"align-middle",
		"btn btn-success ignore-color-change anchor",
		`href="#target"`,
		"PairedBtn",
		"btn btn-danger ignore-color-change",
		`href="/go"`,
		"SelfBtn",
		"fas fa-download fa-2x",
		`<div class="text-center"><i class="fas fa-check"></i></div>`,
		`<span class="hide-on-mobile">Col2</span>`,
		`{{&lt; button text=&#34;LiteralBtn&#34; url=&#34;#&#34; /&gt;}}`,
		`<th scope="col" class="text-left">Col1</th>`,
		"ItemH1",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in markdown table/shortcode output", want)
		}
	}
	if strings.Contains(html, "LiteralBtn</a>") || strings.Contains(html, "Syna deprecation warning:") {
		t.Fatal("unexpected rendered literal shortcode or deprecation warning")
	}

	// 2) target="_blank", align "end", and linked icon title (.sr-only)
	extraPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/tbl_extra.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EXTRA\"\n+++\n" +
			"| A | B | C |\n| --- | --- | --- |\n" +
			`| {{< button text="T" url="https://x.test" target="_blank" />}} ` +
			`| {{< align "end" >}}x{{< /align >}} ` +
			`| {{< icon title="Download" icon="fas fa-download" url="/dl" >}} |` + "\n",
	})
	extraHTML := testkit.ReadPublicFile(t, extraPub, "index.html")
	for _, want := range []string{
		`target="_blank" rel="noopener noreferrer"`,
		`<div class="text-right">x</div>`,
		`<span class="sr-only">Download</span>`,
	} {
		if !strings.Contains(extraHTML, want) {
			t.Fatalf("missing %q in extra shortcode output", want)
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
	if !strings.Contains(attrHTML, `data-info="a &amp; b \ c"`) || strings.Contains(attrHTML, `\\`) {
		t.Fatalf("expected HTML-escaped table attribute without Go %%q escaping, got:\n%s", attrHTML)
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
	safePub := testkit.BuildSite(t, files, testkit.WithAllowWarnings())
	safeHTML := testkit.ReadPublicFile(t, safePub, "index.html")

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
		`<div class="text-right"><span class="hide-on-mobile"><i class="fas fa-star"></i> <strong>Star</strong></span></div>`,
		`<a class="btn btn-primary ignore-color-change anchor" href="#ic"><i class="fas fa-download"></i> <strong>DL</strong></a>`,
		`<i class="fas fa-check"></i>`,
	} {
		if !strings.Contains(safeHTML, want) {
			t.Fatalf("missing %q in safe shortcode output:\n%s", want, safeHTML)
		}
	}

	// 2) Goldmark unsafe = true: raw HTML is allowed, and `<` text is still rendered as Markdown.
	unsafePub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"))
	unsafeHTML := testkit.ReadPublicFile(t, unsafePub, "index.html")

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
			"{{< button url=\"#lt\" >}}a < b and *go*{{< /button >}}\n\n" +
			"{{< hide-on-mobile >}}x < y and **bold**{{< /hide-on-mobile >}}\n\n" +
			"{{< align \"center\" >}}{{< button url=\"#nested\" >}}{{< icon \"fas fa-check\" >}} **OK**{{< /button >}}{{< /align >}}\n",
	})
	cleanHTML := testkit.ReadPublicFile(t, cleanPub, "index.html")
	for _, want := range []string{
		`<div class="text-left"><strong>a</strong> &lt; <strong>b</strong></div>`,
		`a &lt; b and <em>go</em></a>`,
		`<span class="hide-on-mobile">x &lt; y and <strong>bold</strong></span>`,
		`<div class="text-center"><a class="btn btn-primary ignore-color-change anchor" href="#nested"><i class="fas fa-check"></i> <strong>OK</strong></a></div>`,
	} {
		if !strings.Contains(cleanHTML, want) {
			t.Fatalf("missing %q in clean shortcode output", want)
		}
	}
}
