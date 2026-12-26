package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestTableHelperShortHeaderAndTargetBlank(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/tbl.md": "+++\nfragment = \"table\"\nweight = 10\n" +
			"[header]\n  [[header.values]]\n    text = \"H1\"\n    hide_on_mobile = true\n" +
			"[[rows]]\n" +
			"  [[rows.values]]\n    text = \"R1C1\"\n" +
			"  [[rows.values]]\n    button = \"ExtBtn\"\n    url = \"https://external.example/ext\"\n    target = \"_blank\"\n" +
			"  [[rows.values]]\n    icon = \"fas fa-link\"\n    url = \"https://external.example/icon\"\n    target = \"_blank\"\n" +
			"+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "table-helper/index.html")
	dom := testkit.ParseHTML(html)
	tds := dom.FindAll(testkit.Query{Tag: "td"})
	if len(tds) != 3 || !tds[0].HasClass("hide-on-mobile") {
		t.Fatalf("expected 3 tds with first hidden on mobile, got %d", len(tds))
	}
	btn := dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://external.example/ext"}})
	if btn == nil || btn.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("expected rel=noopener noreferrer on external table button: %+v", btn)
	}
	ic := dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://external.example/icon"}})
	if ic == nil || ic.Attr("rel") != "noopener noreferrer" || strings.TrimSpace(ic.Attr("aria-label")) == "" {
		t.Fatalf("expected rel and aria-label on external table icon link: %+v", ic)
	}
}
