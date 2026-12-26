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
		"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/body.md":      "+++\nfragment = \"content\"\nweight = 10\npadding = \"py-2\"\ntitle = \"PAD\"\n+++\nText\n",
		"content/_index/hidden_pad.md": "+++\nfragment = \"content\"\nweight = 20\npadding = \"py-3\"\nhide = true\ntitle = \"HIDDEN_PAD\"\n+++\nHidden\n",
	}

	pubDebug := testkit.BuildSite(t, baseFiles, testkit.WithExtraConfig("\n[params]\n  debug = true\n"))
	html := testkit.ReadPublicFile(t, pubDebug, "index.html")
	dom := testkit.ParseHTML(html)
	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "body"})
	if sec == nil {
		t.Fatal("missing section #body")
	}
	container := sec.FindOne(testkit.Query{Tag: "div", Class: "container"})
	if container == nil || !container.HasClass("py-2") || container.HasClass("py-5") {
		t.Fatalf("unexpected container classes: %v", container)
	}

	m := reDeprecationMessages.FindStringSubmatch(html)
	if len(m) < 2 {
		t.Fatal("expected var messages = [...] in deprecation-warning script")
	}
	var messages []string
	if err := json.Unmarshal([]byte(m[1]), &messages); err != nil {
		t.Fatalf("unmarshal messages %q: %v", m[1], err)
	}
	want := []string{"FrontMatter variable 'padding' is experimental and may get removed without notice"}
	if !slices.Equal(messages, want) {
		t.Fatalf("messages = %v, want %v", messages, want)
	}
	if !strings.Contains(html, "console.warn('Syna deprecation warning:', message);") {
		t.Fatal("missing console.warn call in deprecation-warning script")
	}
	headIdx := strings.Index(html, "<head>")
	bodyIdx := strings.Index(html, "<body")
	warnIdx := strings.Index(html, "Syna deprecation warning:")
	if headIdx < 0 || bodyIdx < 0 || warnIdx < bodyIdx {
		t.Fatalf("deprecation warning script must be emitted inside <body> (head=%d body=%d warn=%d)", headIdx, bodyIdx, warnIdx)
	}

	pubNoDebug := testkit.BuildSite(t, baseFiles, testkit.WithExtraConfig("\n[params]\n  debug = false\n"))
	noDebugHTML := testkit.ReadPublicFile(t, pubNoDebug, "index.html")
	if strings.Contains(noDebugHTML, "Syna deprecation warning:") || strings.Contains(noDebugHTML, "var messages =") {
		t.Fatal("deprecation warning should be omitted when debug=false")
	}
}
