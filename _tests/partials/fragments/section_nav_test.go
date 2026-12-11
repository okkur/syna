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
