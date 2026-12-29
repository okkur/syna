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

	faq := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "faq"}, "section#faq")
	testkit.MustFindOne(t, faq, testkit.Query{Tag: "div", Class: "bg-white"}, "#faq default bg-white")
	cards := faq.FindAll(testkit.Query{Tag: "div", Class: "card"})
	if len(cards) != 2 {
		t.Fatalf("expected 2 FAQ cards, got %d", len(cards))
	}
	seenTargets := make(map[string]bool)
	for i, card := range cards {
		hdr := testkit.MustFindOne(t, card, testkit.Query{Tag: "button", Class: "card-header"}, "card-header")
		controlsID := hdr.Attr("aria-controls")
		if controlsID == "" || hdr.ID() == "" {
			t.Fatalf("card %d: missing non-empty aria-controls (%q) or header id (%q)", i, controlsID, hdr.ID())
		}
		if seenTargets[controlsID] {
			t.Fatalf("card %d: duplicate aria-controls %q", i, controlsID)
		}
		seenTargets[controlsID] = true
		if hdr.Attr("type") != "button" || hdr.Attr("data-toggle") != "collapse" || hdr.Attr("aria-expanded") != "false" || hdr.Attr("data-target") != "#"+controlsID {
			t.Fatalf("card %d: unexpected FAQ card-header attrs: %+v", i, hdr.Attrs)
		}
		collapse := testkit.MustFindOne(t, card, testkit.Query{Tag: "div", ID: controlsID}, "collapse panel")
		if collapse.Attr("aria-labelledby") != hdr.ID() || collapse.Attr("data-parent") != "#faq" {
			t.Fatalf("card %d: unexpected FAQ collapse panel attrs: %+v", i, collapse.Attrs)
		}
	}
	if strings.TrimSpace(testkit.MustFindOne(t, cards[0], testkit.Query{Tag: "strong"}, "card0 strong").Text()) != "One" {
		t.Fatal("expected markdown <strong>One</strong> in FAQ body")
	}
	if !strings.Contains(cards[1].Text(), "Question Two?") || !strings.Contains(cards[1].Text(), "Answer Two") {
		t.Fatalf("card 1 missing Question Two? / Answer Two: %q", cards[1].Text())
	}

	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
	var hasFAQCSS, hasCollapseJS bool
	for _, l := range head.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "/styles/syna/faq") {
			hasFAQCSS = true
			break
		}
	}
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-collapse") {
			hasCollapseJS = true
			break
		}
	}
	if !hasFAQCSS || !hasCollapseJS {
		t.Fatalf("expected faq.css (%v) and syna-collapse.js (%v)", hasFAQCSS, hasCollapseJS)
	}
}

func TestMultipleFAQFragmentsDistinctIDsAndTargets(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/faq_one.md":    "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/_index/faq_one/q1.md": "+++\nweight = 10\ntitle = \"One Q1\"\n+++\nOne A1\n",
		"content/_index/faq_two.md":    "+++\nfragment = \"faq\"\nweight = 20\n+++\n",
		"content/_index/faq_two/q1.md": "+++\nweight = 10\ntitle = \"Two Q1\"\n+++\nTwo A1\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "faq-multi/index.html")

	sec1 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "faq_one"}, "#faq_one")
	sec2 := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "faq_two"}, "#faq_two")
	hdr1 := testkit.MustFindOne(t, sec1, testkit.Query{Tag: "button", Class: "card-header"}, "faq_one hdr")
	hdr2 := testkit.MustFindOne(t, sec2, testkit.Query{Tag: "button", Class: "card-header"}, "faq_two hdr")
	c1 := hdr1.Attr("aria-controls")
	c2 := hdr2.Attr("aria-controls")
	if c1 == "" || c2 == "" || c1 == c2 || hdr1.Attr("data-target") != "#"+c1 || hdr2.Attr("data-target") != "#"+c2 {
		t.Fatalf("FAQ collapse targets collided: c1=%q c2=%q", c1, c2)
	}
	testkit.MustFindOne(t, sec1, testkit.Query{Tag: "div", ID: c1}, "faq_one panel")
	testkit.MustFindOne(t, sec2, testkit.Query{Tag: "div", ID: c2}, "faq_two panel")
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
	testkit.AssertBalancedHTML(t, html, "faq-nojs/index.html")
	dom := testkit.ParseHTML(html)
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("disable_js = true unexpectedly emitted <script>: %+v", s.Attrs)
		}
	}
	faq := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "faq"}, "nojs #faq")
	if faq.FindOne(testkit.Query{Tag: "button", Class: "card-header"}) != nil ||
		faq.FindOne(testkit.Query{Attrs: map[string]string{"data-toggle": "collapse"}}) != nil {
		t.Fatal("disable_js = true FAQ must not emit interactive collapse button/data-toggle")
	}
	hdr := testkit.MustFindOne(t, faq, testkit.Query{Tag: "h2", Class: "card-header"}, "nojs h2.card-header")
	panel := testkit.MustFindOne(t, faq, testkit.Query{Tag: "div", Class: "collapse"}, "nojs collapse panel")
	if !panel.HasClass("show") || !strings.Contains(hdr.Text(), "Q1") || !strings.Contains(panel.Text(), "A1") {
		t.Fatalf("expected expanded FAQ panel with Q1/A1 under disable_js = true: hdr=%q panel=%q class=%q", hdr.Text(), panel.Text(), panel.Attr("class"))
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
