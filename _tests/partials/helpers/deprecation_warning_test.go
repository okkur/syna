package helpers

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reDeprecationMessages = regexp.MustCompile(`var messages = (\[.*?\]);`)

func TestDeprecationWarningAndContainerCustomPadding(t *testing.T) {
	t.Parallel()

	baseFiles := map[string]string{
		"assets/scripts/syna-head.js":  "window.syna=window.syna||{};\n",
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/body.md":       "+++\nfragment = \"content\"\nweight = 10\npadding = \"py-2\"\ntitle = \"PAD\"\n+++\nText\n",
		"content/_index/hidden_pad.md": "+++\nfragment = \"content\"\nweight = 20\npadding = \"py-3\"\nhide = true\ntitle = \"HIDDEN_PAD\"\n+++\nHidden\n",
		"content/_index/legacy_tbl.md": "+++\nfragment = \"table\"\nweight = 30\n[header]\n  [[header.values]]\n    text = \"Col\"\n+++\n",
		"content/_index/legacy_itm.md": "+++\nfragment = \"item\"\nweight = 40\ntitle = \"Item\"\n[header]\n  [[header.values]]\n    text = \"H\"\n+++\n",
	}

	pubDebug := testkit.BuildSite(t, baseFiles, testkit.WithExtraConfig("\n[params]\n  debug = true\n"))
	html := testkit.ReadPublicFile(t, pubDebug, "index.html")
	testkit.AssertBalancedHTML(t, html, "deprecation/debug.html")
	dom := testkit.ParseHTML(html)
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "body"}, "#body")
	container := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "container"}, "#body .container")
	if !container.HasClass("py-2") || container.HasClass("py-5") {
		t.Fatalf("unexpected container classes: %q", container.Attr("class"))
	}

	body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}, "<body>")
	var warnScripts []*testkit.HTMLNode
	for _, s := range body.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Text(), "Syna deprecation warning:") {
			warnScripts = append(warnScripts, s)
		}
	}
	if len(warnScripts) != 1 {
		t.Fatalf("expected exactly 1 deprecation warning <script> in <body>, got %d", len(warnScripts))
	}
	m := reDeprecationMessages.FindStringSubmatch(warnScripts[0].Text())
	if len(m) < 2 {
		t.Fatal("expected var messages = [...] in deprecation-warning script")
	}
	var messages []string
	if err := json.Unmarshal([]byte(m[1]), &messages); err != nil {
		t.Fatalf("unmarshal messages %q: %v", m[1], err)
	}
	want := []string{
		"FrontMatter variable 'padding' is experimental and may get removed without notice",
		"Fragment 'table' is deprecated and may get removed in a future release. Please use Markdown tables in 'content' or 'item' fragments instead.",
		"FrontMatter variables 'header' and 'rows' in 'item' fragment are deprecated and may get removed in a future release. Please use Markdown tables in the fragment content instead.",
	}
	if !slices.Equal(messages, want) {
		t.Fatalf("messages = %v, want %v", messages, want)
	}
	if !strings.Contains(warnScripts[0].Text(), "console.warn('Syna deprecation warning:', message);") {
		t.Fatal("missing console.warn call in deprecation-warning script")
	}

	// debug=false suppresses deprecation warnings
	pubNoDebug := testkit.BuildSite(t, baseFiles, testkit.WithExtraConfig("\n[params]\n  debug = false\n"))
	noDebugHTML := testkit.ReadPublicFile(t, pubNoDebug, "index.html")
	if strings.Contains(noDebugHTML, "Syna deprecation warning:") || strings.Contains(noDebugHTML, "var messages =") {
		t.Fatal("deprecation warning should be omitted when debug=false")
	}

	// debug=true + disable_js=true also suppresses deprecation warning <script>
	pubNoJS := testkit.BuildSite(t, baseFiles, testkit.WithExtraConfig("\n[params]\n  debug = true\n  disable_js = true\n"))
	noJSHTML := testkit.ReadPublicFile(t, pubNoJS, "index.html")
	if strings.Contains(noJSHTML, "Syna deprecation warning:") || strings.Contains(noJSHTML, "var messages =") {
		t.Fatal("deprecation warning script must be omitted when disable_js=true")
	}
}
