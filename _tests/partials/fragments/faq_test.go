package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestFAQFragmentCollapseAttributesAndMarkdown(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/faq.md":    "+++\nfragment = \"faq\"\nweight = 60\ntitle = \"FAQ_BLOCK\"\n+++\n",
		"content/_index/faq/q1.md": "+++\nweight = 10\ntitle = \"Question One?\"\n+++\nAnswer **One**\n",
		"content/_index/faq/q2.md": "+++\nweight = 20\ntitle = \"Question Two?\"\n+++\nAnswer Two\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "faq/index.html")
	dom := testkit.ParseHTML(html)

	faq := dom.FindOne(testkit.Query{Tag: "section", ID: "faq"})
	if faq == nil || faq.FindOne(testkit.Query{Tag: "div", Class: "bg-white"}) == nil {
		t.Fatal("missing #faq or default bg-white")
	}
	cards := faq.FindAll(testkit.Query{Tag: "div", Class: "card"})
	if len(cards) != 2 {
		t.Fatalf("expected 2 FAQ cards, got %d", len(cards))
	}
	hdr1 := cards[0].FindOne(testkit.Query{Tag: "div", Class: "card-header"})
	controlsID := hdr1.Attr("aria-controls")
	if hdr1.Attr("data-toggle") != "collapse" || hdr1.Attr("aria-expanded") != "false" || hdr1.Attr("data-target") != "#"+controlsID {
		t.Fatalf("unexpected FAQ card-header attrs: %+v", hdr1.Attrs)
	}
	collapse1 := cards[0].FindOne(testkit.Query{Tag: "div", ID: controlsID})
	if collapse1 == nil || collapse1.Attr("aria-labelledby") != hdr1.ID() || collapse1.Attr("data-parent") != "faq" {
		t.Fatalf("unexpected FAQ collapse panel: %+v", collapse1)
	}
	if strings.TrimSpace(collapse1.FindOne(testkit.Query{Tag: "strong"}).Text()) != "One" {
		t.Fatal("expected markdown <strong>One</strong> in FAQ body")
	}

	hasCollapseJS := false
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-collapse") {
			hasCollapseJS = true
			break
		}
	}
	if !hasCollapseJS {
		t.Fatal("missing syna-collapse script")
	}
}
