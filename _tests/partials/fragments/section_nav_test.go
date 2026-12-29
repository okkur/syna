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

	// Slotted "navigation" alias sorted by date inside #content: p1 (Jan) -> p3 (Feb) -> p2 (Mar) -> explicit (Apr)
	p2Content := testkit.MustFindOne(t, p2DOM, testkit.Query{Tag: "section", ID: "content"}, "p2 #content")
	p2SlotNav := testkit.MustFindOne(t, p2Content, testkit.Query{Tag: "section", ID: "nav_slot"}, "slotted #nav_slot inside #content")
	slotPrev := testkit.MustFindOne(t, p2SlotNav, testkit.Query{Tag: "a", Class: "section-nav-prev"}, "#nav_slot prev")
	slotNext := testkit.MustFindOne(t, p2SlotNav, testkit.Query{Tag: "a", Class: "section-nav-next"}, "#nav_slot next")
	if slotPrev.Attr("href") != "/docs/p3/" || slotPrev.Attr("rel") != "prev" ||
		slotNext.Attr("href") != "/docs/explicit/" || slotNext.Attr("rel") != "next" {
		t.Fatalf("unexpected date-sorted slotted navigation links in #nav_slot: prev=%+v next=%+v", slotPrev.Attrs, slotNext.Attrs)
	}

	// Last page (explicit): prev -> Step Three, no next
	expHTML := testkit.ReadPublicFile(t, pub, "docs/explicit/index.html")
	testkit.AssertBalancedHTML(t, expHTML, "docs/explicit/index.html")
	expDOM := testkit.ParseHTML(expHTML)
	expNav := testkit.MustFindOne(t, expDOM, testkit.Query{Tag: "section", ID: "nav"}, "explicit #nav")
	expPrev := testkit.MustFindOne(t, expNav, testkit.Query{Tag: "a", Class: "section-nav-prev"}, "explicit prev")
	if expPrev.Attr("href") != "/docs/p3/" || expPrev.Attr("rel") != "prev" ||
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
		"content/guide/gamma/nav_subs.md":    "+++\nfragment = \"section_nav\"\nweight = 50\nsort = \"title\"\nsort_order = \"desc\"\nsubsections = true\n+++\n",
		"content/guide/gamma/nav_nosubs.md":  "+++\nfragment = \"section_nav\"\nweight = 60\nsort = \"title\"\nsort_order = \"desc\"\nsubsections = false\n+++\n",
		"content/guide/sub/_index.md":        "+++\ntitle = \"Sub Section\"\n+++\n",
		"content/guide/sub/leaf.md":          "+++\ntitle = \"Leaf\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "guide/beta/index.html")
	testkit.AssertBalancedHTML(t, html, "guide/beta/index.html")
	sec := testkit.MustFindOne(t, testkit.ParseHTML(html), testkit.Query{Tag: "section", ID: "nav"}, "beta #nav")
	navEl := testkit.MustFindOne(t, sec, testkit.Query{Tag: "nav"}, "beta nav")
	if navEl.Attr("aria-label") != "Guide steps" {
		t.Fatalf("expected nav aria-label=\"Guide steps\", got %q", navEl.Attr("aria-label"))
	}
	prev := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Class: "section-nav-prev"}, "beta prev")
	next := testkit.MustFindOne(t, sec, testkit.Query{Tag: "a", Class: "section-nav-next"}, "beta next")
	if !prev.HasClass("btn-light") || !strings.Contains(prev.Text(), "BackLabel") || prev.Attr("rel") != "prev" {
		t.Fatalf("unexpected prev link on primary bg: %+v", prev.Attrs)
	}
	if !next.HasClass("btn-light") || !strings.Contains(next.Text(), "FwdLabel") || next.Attr("rel") != "next" {
		t.Fatalf("unexpected next link on primary bg: %+v", next.Attrs)
	}
	// Desc by title: Sub Section -> Gamma -> Beta -> Alpha
	if prev.Attr("href") != "/guide/gamma/" || next.Attr("href") != "/guide/alpha/" {
		t.Fatalf("beta desc order prev=%q next=%q, want /guide/gamma/ and /guide/alpha/", prev.Attr("href"), next.Attr("href"))
	}

	// Verify subsections=true includes /guide/sub/ before Gamma while subsections=false omits it.
	gammaHTML := testkit.ReadPublicFile(t, pub, "guide/gamma/index.html")
	testkit.AssertBalancedHTML(t, gammaHTML, "guide/gamma/index.html")
	gammaDOM := testkit.ParseHTML(gammaHTML)
	withSubs := testkit.MustFindOne(t, gammaDOM, testkit.Query{Tag: "section", ID: "nav_subs"}, "gamma #nav_subs")
	if got := testkit.MustFindOne(t, withSubs, testkit.Query{Tag: "a", Class: "section-nav-prev"}, "gamma subs prev").Attr("href"); got != "/guide/sub/" {
		t.Fatalf("subsections=true gamma prev = %q, want /guide/sub/", got)
	}
	if got := testkit.MustFindOne(t, withSubs, testkit.Query{Tag: "a", Class: "section-nav-next"}, "gamma subs next").Attr("href"); got != "/guide/beta/" {
		t.Fatalf("subsections=true gamma next = %q, want /guide/beta/", got)
	}
	noSubs := testkit.MustFindOne(t, gammaDOM, testkit.Query{Tag: "section", ID: "nav_nosubs"}, "gamma #nav_nosubs")
	if noSubs.FindOne(testkit.Query{Tag: "a", Class: "section-nav-prev"}) != nil {
		t.Fatal("subsections=false gamma should have no prev link (sub excluded)")
	}
	if got := testkit.MustFindOne(t, noSubs, testkit.Query{Tag: "a", Class: "section-nav-next"}, "gamma nosubs next").Attr("href"); got != "/guide/beta/" {
		t.Fatalf("subsections=false gamma next = %q, want /guide/beta/", got)
	}

	alphaPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/g/_index.md":     "+++\ntitle = \"G\"\n+++\n",
		"content/g/a/index.md":    "+++\ntitle = \"A\"\nweight = 1\n+++\n",
		"content/g/a/nav.md":      "+++\nfragment = \"section_nav\"\nweight = 50\n+++\n",
		"content/g/b/index.md":    "+++\nweight = 2\n+++\n",
		"content/g/b/c_hidden.md": "+++\nfragment = \"content\"\nweight = 5\nhide = true\ntitle = \"HIDDEN_NB\"\n+++\n",
		"content/g/b/c_vis.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"VISIBLE_NB\"\n+++\n",
	})
	aNav := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, alphaPub, "g/a/index.html")), testkit.Query{Tag: "a", Class: "section-nav-next"}, "g/a next")
	if !strings.Contains(aNav.Text(), "VISIBLE_NB") || strings.Contains(aNav.Text(), "HIDDEN_NB") {
		t.Fatalf("expected untitled neighbor label VISIBLE_NB without HIDDEN_NB, got %q", aNav.Text())
	}
}
