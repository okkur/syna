package helpers

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestTableCellSmartWrapping(t *testing.T) {
	t.Parallel()

	hex64 := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	plainLong := "abcdefghijklmnopqrstuvwxyz012345" // 32 ASCII runes, no delimiters
	cyrillic24 := "абвгдеёжзийклмнопрстуфхц"        // 24 Cyrillic runes (48 UTF-8 bytes)
	autoURL := "https://very-long-subdomain.example.org/docs/path?a=1&b=2"

	mdContent := "| Case | Value | {{< hide-on-mobile >}}Short{{< /hide-on-mobile >}} |\n" +
		"| --- | --- | --- |\n" +
		"| short | `github` `comment` `pull_request` `user_notes_count` `type=issues` `layout = \"list\"` | ok |\n" +
		"| api | `<api_url>/repos/<owner>/<name>/issues?state=<opened\\|closed>&sort=updated&per_page=50` | ok |\n" +
		"| ops | `https://example.org/a/b/c::d&&e\\|\\|f===g...h,i` | ok |\n" +
		"| camel | `PullRequestReviewCommentEvent` | ok |\n" +
		"| snake | `very_long_snake_case_configuration_variable` | ok |\n" +
		"| hash | `" + hex64 + "` | ok |\n" +
		"| autolink | " + autoURL + " | ok |\n" +
		"| plain | " + plainLong + " | ok |\n" +
		"| utf8 | " + cyrillic24 + " | ok |\n" +
		"| sc | {{< button text=\"Go\" url=\"#go\" color=\"primary\" />}} | ok |\n" +
		"| align_sc | {{< align \"center\" >}}{{< icon icon=\"fas fa-download\" url=\"#dl\" >}}{{< /align >}} | ok |\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/md_tbl.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"MD_TBL\"\n+++\n" +
			mdContent,
		"content/_index/legacy_tbl.md": "+++\nfragment = \"table\"\nweight = 20\ntitle = \"LEGACY_TBL\"\n" +
			"[header]\n" +
			"  [[header.values]]\n    text = \"Col\"\n" +
			"  [[header.values]]\n    text = \"Val\"\n" +
			"[[rows]]\n" +
			"  [[rows.values]]\n    header = \"`PullRequestReviewCommentEvent`\"\n" +
			"  [[rows.values]]\n    text = \"`" + hex64 + "`\"\n" +
			"[[rows]]\n" +
			"  [[rows.values]]\n    text = \"`github`\"\n" +
			"  [[rows.values]]\n    text = \"" + plainLong + "\"\n" +
			"+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "table-cell/index.html")
	dom := testkit.ParseHTML(html)

	mdSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "md_tbl"}, "#md_tbl")
	rows := mdSec.FindAll(testkit.Query{Tag: "tr"})
	rowByCase := make(map[string]*testkit.HTMLNode)
	for _, tr := range rows[1:] {
		tds := tr.FindAll(testkit.Query{Tag: "td"})
		if len(tds) >= 2 {
			rowByCase[strings.TrimSpace(tds[0].Text())] = tds[1]
		}
	}

	// Short code tokens must remain completely untouched (zero <wbr>, zero syna-code-wrap).
	shortCell := rowByCase["short"]
	if shortCell == nil {
		t.Fatal("missing short row")
	}
	if len(shortCell.FindAll(testkit.Query{Tag: "wbr"})) != 0 {
		t.Fatalf("short code row unexpectedly received <wbr>: %s", shortCell.Text())
	}
	for _, c := range shortCell.FindAll(testkit.Query{Tag: "code"}) {
		if c.HasClass("syna-code-wrap") {
			t.Fatalf("short code %q unexpectedly got syna-code-wrap", c.Text())
		}
	}

	// Check raw HTML for specific patterns inside #md_tbl.
	mdStart := strings.Index(html, `id="md_tbl"`)
	mdEnd := strings.Index(html, `id="legacy_tbl"`)
	if mdStart < 0 || mdEnd <= mdStart {
		t.Fatalf("could not slice #md_tbl raw HTML (start=%d end=%d)", mdStart, mdEnd)
	}
	mdRaw := html[mdStart:mdEnd]

	for _, want := range []string{
		`<code>&lt;api_url&gt;/<wbr>repos/<wbr>&lt;owner&gt;/<wbr>&lt;name&gt;/<wbr>issues?<wbr>state=<wbr>&lt;opened|<wbr>closed&gt;&amp;<wbr>sort=<wbr>updated&amp;<wbr>per_page=<wbr>50</code>`,
		`<code>https://<wbr>example.<wbr>org/<wbr>a/<wbr>b/<wbr>c::<wbr>d&amp;&amp;<wbr>e||<wbr>f===<wbr>g...<wbr>h,<wbr>i</code>`,
		`<code>Pull<wbr>Request<wbr>Review<wbr>Comment<wbr>Event</code>`,
		`<code>very_<wbr>long_<wbr>snake_<wbr>case_<wbr>configuration_<wbr>variable</code>`,
		`<code class="syna-code-wrap">` + hex64 + `</code>`,
		`<a href="https://very-long-subdomain.example.org/docs/path?a=1&amp;b=2">https://<wbr>very-long-subdomain.<wbr>example.<wbr>org/<wbr>docs/<wbr>path?<wbr>a=<wbr>1&b=<wbr>2</a>`,
		`<span class="syna-wrap-anywhere">` + plainLong + `</span>`,
		`<td class="align-middle">` + cyrillic24 + `</td>`,
		`<th scope="col"><span class="hide-on-mobile">Short</span></th>`,
		`<td class="align-middle"><a class="btn btn-primary ignore-color-change anchor" href="#go">Go</a></td>`,
		`<td class="align-middle"><div class="text-center"><a href="#dl"`,
	} {
		if !strings.Contains(mdRaw, want) {
			t.Errorf("#md_tbl missing expected HTML %q\nraw slice:\n%s", want, mdRaw)
		}
	}

	// Ensure entities were never split and no trailing <wbr> before </code> or whitespace.
	// Also ensure shortcode HTML was never wrapped in syna-wrap-anywhere.
	for _, bad := range []string{
		`&amp<wbr>;`,
		`&lt<wbr>;`,
		`&gt<wbr>;`,
		`<wbr></code>`,
		`<wbr> `,
		`<wbr><wbr>`,
		`<span class="syna-wrap-anywhere"><span class="hide-on-mobile">`,
		`<span class="syna-wrap-anywhere"><a class="btn`,
		`<span class="syna-wrap-anywhere"><div class="text-center">`,
	} {
		if strings.Contains(mdRaw, bad) {
			t.Errorf("#md_tbl contains malformed sequence %q", bad)
		}
	}

	// Ensure href attributes never contain <wbr>.
	reHrefWbr := regexp.MustCompile(`href="[^"]*<wbr>`)
	if reHrefWbr.MatchString(mdRaw) {
		t.Errorf("#md_tbl injected <wbr> into an href attribute")
	}

	// Legacy table fragment (helpers/table.html) also wires helpers/table-cell.html.
	legStart := mdEnd
	legRaw := html[legStart:]
	for _, want := range []string{
		`Pull<wbr>Request<wbr>Review<wbr>Comment<wbr>Event`,
		`<code class="syna-code-wrap">` + hex64 + `</code>`,
		`<code>github</code>`,
		`<span class="syna-wrap-anywhere">` + plainLong + `</span>`,
	} {
		if !strings.Contains(legRaw, want) {
			t.Errorf("#legacy_tbl missing expected HTML %q", want)
		}
	}
}
