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
}
