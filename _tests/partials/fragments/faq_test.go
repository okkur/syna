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
	hdr1 := cards[0].FindOne(testkit.Query{Tag: "button", Class: "card-header"})
	if hdr1 == nil {
		t.Fatal("expected <button class=\"card-header\"> in FAQ card")
	}
	controlsID := hdr1.Attr("aria-controls")
	if hdr1.Attr("type") != "button" || hdr1.Attr("data-toggle") != "collapse" || hdr1.Attr("aria-expanded") != "false" || hdr1.Attr("data-target") != "#"+controlsID {
		t.Fatalf("unexpected FAQ card-header attrs: %+v", hdr1.Attrs)
	}
	collapse1 := cards[0].FindOne(testkit.Query{Tag: "div", ID: controlsID})
	if collapse1 == nil || collapse1.Attr("aria-labelledby") != hdr1.ID() || collapse1.Attr("data-parent") != "#faq" {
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

func TestMultipleFAQFragmentsDistinctIDsAndTargets(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/faq_one.md": "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/_index/faq_one/q1.md": "+++\nweight = 10\ntitle = \"One Q1\"\n+++\nOne A1\n",
		"content/_index/faq_two.md": "+++\nfragment = \"faq\"\nweight = 20\n+++\n",
		"content/_index/faq_two/q1.md": "+++\nweight = 10\ntitle = \"Two Q1\"\n+++\nTwo A1\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)

	hdr1 := dom.FindOne(testkit.Query{Tag: "section", ID: "faq_one"}).FindOne(testkit.Query{Tag: "button", Class: "card-header"})
	hdr2 := dom.FindOne(testkit.Query{Tag: "section", ID: "faq_two"}).FindOne(testkit.Query{Tag: "button", Class: "card-header"})
	c1 := hdr1.Attr("aria-controls")
	c2 := hdr2.Attr("aria-controls")
	if c1 == "" || c2 == "" || c1 == c2 || hdr1.Attr("data-target") != "#"+c1 || hdr2.Attr("data-target") != "#"+c2 {
		t.Fatalf("FAQ collapse targets collided: c1=%q c2=%q", c1, c2)
	}
	if dom.FindOne(testkit.Query{Tag: "section", ID: "faq_one"}).FindOne(testkit.Query{Tag: "div", ID: c1}) == nil ||
		dom.FindOne(testkit.Query{Tag: "section", ID: "faq_two"}).FindOne(testkit.Query{Tag: "div", ID: c2}) == nil {
		t.Fatalf("FAQ collapse panels missing for %q / %q", c1, c2)
	}
}

func TestFAQNoJSExpandsPanelsAndOmitsCollapseScript(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/faq.md":    "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/_index/faq/q1.md": "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
	})
	html := testkit.ReadPublicFile(t, pub, "index.html")
	if strings.Contains(html, "syna-collapse") {
		t.Fatal("disable_js = true should not load syna-collapse script")
	}
	dom := testkit.ParseHTML(html)
	hdr := dom.FindOne(testkit.Query{Tag: "h2", Class: "card-header"})
	panel := dom.FindOne(testkit.Query{Tag: "div", Class: "collapse"})
	if hdr == nil || panel == nil || !panel.HasClass("show") {
		t.Fatalf("expected expanded FAQ panel under disable_js = true: hdr=%+v panel=%+v", hdr, panel)
	}
}

func TestFAQSubitemNamedDashIndexIsRendered(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/faq.md":             "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/_index/faq/search-index.md": "+++\nweight = 10\ntitle = \"How does search-index work?\"\n+++\nAnswer\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "faq-dash-index/index.html")
	dom := testkit.ParseHTML(html)
	hdr := dom.FindOne(testkit.Query{Tag: "section", ID: "faq"}).FindOne(testkit.Query{Tag: "button", Class: "card-header"})
	if hdr == nil || !strings.Contains(hdr.Text(), "How does search-index work?") {
		t.Fatalf("expected search-index.md FAQ item to render, got %+v", hdr)
	}
	targetID := strings.TrimPrefix(hdr.Attr("data-target"), "#")
	panel := dom.FindOne(testkit.Query{Tag: "div", ID: targetID})
	if targetID == "" || panel == nil || !strings.Contains(panel.Text(), "Answer") {
		t.Fatalf("expected matching collapse panel #%s for search-index.md FAQ item", targetID)
	}
}
