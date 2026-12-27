package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestSectionNavFragmentWeightDateAliasAndSlot(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/docs/_index.md":    "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/docs/_global/secnav.md": "+++\nfragment = \"section_nav\"\nweight = 200\n+++\n",
		"content/docs/p1/index.md":  "+++\ntitle = \"Step One\"\nweight = 10\ndate = \"2025-01-01\"\n+++\n",
		"content/docs/p1/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nOne\n",
		"content/docs/p2/index.md":  "+++\ntitle = \"Step Two\"\nweight = 20\ndate = \"2025-03-01\"\n+++\n",
		"content/docs/p2/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nTwo\n",
		"content/docs/p2/nav_slot.md": "+++\nfragment = \"navigation\"\nslot = \"content/after-content\"\nweight = 10\nsort = \"date\"\n+++\n",
		"content/docs/p3/index.md":  "+++\ntitle = \"Step Three\"\nweight = 30\ndate = \"2025-02-01\"\n+++\n",
		"content/docs/p3/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nThree\n",
		"content/docs/explicit/index.md": "+++\ntitle = \"Explicit\"\nweight = 40\ndate = \"2025-04-01\"\n+++\n",
		"content/docs/explicit/nav.md": "+++\nfragment = \"section_nav\"\nweight = 50\nsection = \"docs\"\n+++\n",
	})

	// First page: no prev, next -> Step Two
	p1HTML := testkit.ReadPublicFile(t, pub, "docs/p1/index.html")
	testkit.AssertBalancedHTML(t, p1HTML, "docs/p1/index.html")
	p1Nav := testkit.ParseHTML(p1HTML).FindOne(testkit.Query{Tag: "section", ID: "secnav"})
	if p1Nav == nil || p1Nav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-prev"}) != nil {
		t.Fatal("p1 should not have section-nav-prev")
	}
	p1Next := p1Nav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-next"})
	if p1Next == nil || p1Next.Attr("href") != "/docs/p2/" || p1Next.Attr("rel") != "next" || !strings.Contains(p1Next.Text(), "Step Two") {
		t.Fatalf("unexpected p1 next link: %+v", p1Next)
	}

	// Middle page (weight order): prev -> Step One, next -> Step Three
	p2HTML := testkit.ReadPublicFile(t, pub, "docs/p2/index.html")
	testkit.AssertBalancedHTML(t, p2HTML, "docs/p2/index.html")
	p2DOM := testkit.ParseHTML(p2HTML)
	p2WeightNav := p2DOM.FindOne(testkit.Query{Tag: "section", ID: "secnav"})
	if p2WeightNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-prev"}).Attr("href") != "/docs/p1/" ||
		p2WeightNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-next"}).Attr("href") != "/docs/p3/" {
		t.Fatal("unexpected p2 weight-ordered prev/next")
	}

	// Slotted "navigation" alias sorted by date: p1 (Jan) -> p3 (Feb) -> p2 (Mar) -> explicit (Apr)
	p2SlotNav := p2DOM.FindOne(testkit.Query{Tag: "section", ID: "nav_slot"})
	if p2SlotNav == nil {
		t.Fatal("missing slotted navigation fragment #nav_slot")
	}
	if p2SlotNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-prev"}).Attr("href") != "/docs/p3/" ||
		p2SlotNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-next"}).Attr("href") != "/docs/explicit/" {
		t.Fatalf("unexpected date-sorted slotted navigation links in #nav_slot")
	}

	// Last page (explicit): prev -> Step Three, no next
	expDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/explicit/index.html"))
	expNav := expDOM.FindOne(testkit.Query{Tag: "section", ID: "nav"})
	if expNav == nil ||
		expNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-prev"}).Attr("href") != "/docs/p3/" ||
		expNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-next"}) != nil {
		t.Fatal("unexpected last page section_nav")
	}
}

func TestSectionNavTitleDescSubsectionsLabelsAndUntitledNeighbor(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/guide/_index.md":       "+++\ntitle = \"Guide\"\n+++\n",
		"content/guide/alpha/index.md":  "+++\ntitle = \"Alpha\"\n+++\n",
		"content/guide/beta/index.md":   "+++\ntitle = \"Beta\"\n+++\n",
		"content/guide/beta/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Beta Visible\"\n+++\nBody\n",
		"content/guide/beta/nav.md": "+++\nfragment = \"section_nav\"\nweight = 50\nbackground = \"primary\"\n" +
			"sort = \"title\"\nsort_order = \"desc\"\nsubsections = true\n" +
			"prev_text = \"BackLabel\"\nnext_text = \"FwdLabel\"\naria_label = \"Guide steps\"\n+++\n",
		"content/guide/gamma/index.md":       "+++\ntitle = \"Gamma\"\n+++\n",
		"content/guide/sub/_index.md":        "+++\ntitle = \"Sub Section\"\n+++\n",
		"content/guide/sub/leaf.md":          "+++\ntitle = \"Leaf\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "guide/beta/index.html")
	testkit.AssertBalancedHTML(t, html, "guide/beta/index.html")
	sec := testkit.ParseHTML(html).FindOne(testkit.Query{Tag: "section", ID: "nav"})
	navEl := sec.FindOne(testkit.Query{Tag: "nav"})
	if navEl == nil || navEl.Attr("aria-label") != "Guide steps" {
		t.Fatalf("expected nav aria-label=\"Guide steps\", got %+v", navEl)
	}
	prev := sec.FindOne(testkit.Query{Tag: "a", Class: "section-nav-prev"})
	next := sec.FindOne(testkit.Query{Tag: "a", Class: "section-nav-next"})
	if prev == nil || !prev.HasClass("btn-light") || !strings.Contains(prev.Text(), "BackLabel") {
		t.Fatalf("unexpected prev link on primary bg: %+v", prev)
	}
	if next == nil || !next.HasClass("btn-light") || !strings.Contains(next.Text(), "FwdLabel") {
		t.Fatalf("unexpected next link on primary bg: %+v", next)
	}
	// Desc by title: Sub Section, Gamma, Alpha (Beta is empty title so falls back to content fragment title)
	if prev.Attr("href") != "/guide/sub/" && prev.Attr("href") != "/guide/gamma/" {
		t.Fatalf("expected desc/subsections neighbor for prev, got %q", prev.Attr("href"))
	}
	alphaPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/g/_index.md":           "+++\ntitle = \"G\"\n+++\n",
		"content/g/a/index.md":          "+++\ntitle = \"A\"\nweight = 1\n+++\n",
		"content/g/a/nav.md":            "+++\nfragment = \"section_nav\"\nweight = 50\n+++\n",
		"content/g/b/index.md":          "+++\nweight = 2\n+++\n",
		"content/g/b/c_hidden.md":       "+++\nfragment = \"content\"\nweight = 5\nhide = true\ntitle = \"HIDDEN_NB\"\n+++\n",
		"content/g/b/c_vis.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"VISIBLE_NB\"\n+++\n",
	})
	aNav := testkit.ParseHTML(testkit.ReadPublicFile(t, alphaPub, "g/a/index.html")).FindOne(testkit.Query{Tag: "a", Class: "section-nav-next"})
	if aNav == nil || !strings.Contains(aNav.Text(), "VISIBLE_NB") || strings.Contains(aNav.Text(), "HIDDEN_NB") {
		t.Fatalf("expected untitled neighbor label VISIBLE_NB without HIDDEN_NB, got %+v", aNav)
	}
}
