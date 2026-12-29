package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestButtonsFragment(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 15\ntitle = \"BTN_SECTION\"\n" +
			"[[buttons]]\n  text = \"BTN_ONE\"\n  url = \"/go\"\n  color = \"primary\"\n" +
			"[[buttons]]\n  text = \"BTN_TWO\"\n  url = \"#alt\"\n  color = \"secondary\"\n  icon = \"fas fa-rocket\"\n" +
			"[[buttons]]\n  url = \"/icon-only\"\n  icon = \"\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "buttons/index.html")
	dom := testkit.ParseHTML(html)

	btnSec := dom.FindOne(testkit.Query{Tag: "section", ID: "buttons"})
	if btnSec == nil {
		t.Fatal("missing section #buttons")
	}
	if got := strings.TrimSpace(btnSec.FindOne(testkit.Query{Tag: "h1"}).Text()); got != "BTN_SECTION" {
		t.Fatalf("h1 = %q, want BTN_SECTION", got)
	}
	links := btnSec.FindAll(testkit.Query{Tag: "a", Class: "btn"})
	if len(links) != 3 {
		t.Fatalf("expected 3 buttons, got %d", len(links))
	}

	if links[0].Attr("href") != "/go" || !links[0].HasClass("btn-primary") || links[0].HasClass("anchor") || strings.TrimSpace(links[0].Text()) != "BTN_ONE" {
		t.Fatalf("unexpected button 0: %+v", links[0].Attrs)
	}

	if links[1].Attr("href") != "#alt" || !links[1].HasClass("btn-secondary") || !links[1].HasClass("anchor") {
		t.Fatalf("unexpected button 1: %+v", links[1].Attrs)
	}
	icon2 := links[1].FindOne(testkit.Query{Tag: "i"})
	if icon2 == nil || !icon2.HasClass("fa-rocket") || !icon2.HasClass("mr-2") {
		t.Fatalf("unexpected button 1 icon: %+v", icon2)
	}

	if links[2].Attr("href") != "/icon-only" || !links[2].HasClass("btn-primary") {
		t.Fatalf("unexpected button 2: %+v", links[2].Attrs)
	}
	icon3 := links[2].FindOne(testkit.Query{Tag: "i"})
	if icon3 == nil || !icon3.HasClass("fa-check") || icon3.HasClass("mr-2") {
		t.Fatalf("unexpected button 2 icon: %+v", icon3)
	}
}

func TestButtonsIconOnlyHasAccessibleName(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 10\n" +
			"[[buttons]]\n  url = \"/rocket\"\n  icon = \"fas fa-rocket\"\n" +
			"[[buttons]]\n  url = \"/default\"\n  icon = \"\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	links := dom.FindOne(testkit.Query{Tag: "section", ID: "buttons"}).FindAll(testkit.Query{Tag: "a", Class: "btn"})
	if len(links) != 2 {
		t.Fatalf("expected 2 buttons, got %d", len(links))
	}
	if links[0].Attr("aria-label") != "Rocket" || links[0].FindOne(testkit.Query{Tag: "i"}).Attr("aria-hidden") != "true" {
		t.Fatalf("expected aria-label=Rocket and aria-hidden icon on button 0, got %+v", links[0].Attrs)
	}
	if links[1].Attr("aria-label") != "Check" || links[1].FindOne(testkit.Query{Tag: "i"}).Attr("aria-hidden") != "true" {
		t.Fatalf("expected aria-label=Check and aria-hidden icon on button 1, got %+v", links[1].Attrs)
	}
}

func TestButtonsDisambiguatesHeadingIDCollision(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Buttons\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/buttons.md": "+++\nfragment = \"buttons\"\nweight = 10\n" +
			"[[buttons]]\n  text = \"Go\"\n  url = \"#buttons\"\n+++\n",
		"content/_index/docs.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Docs\"\n+++\n#### buttons\n\nVariable docs.\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	seen := map[string]string{}
	for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
		if prev, exists := seen[el.ID()]; exists {
			t.Fatalf("duplicate id %q on <%s> and <%s>", el.ID(), prev, el.Tag)
		}
		seen[el.ID()] = el.Tag
	}
	if dom.FindOne(testkit.Query{Tag: "h4", ID: "buttons"}) == nil {
		t.Fatal("expected <h4 id=\"buttons\"> heading to keep its ID")
	}
	if dom.FindOne(testkit.Query{Tag: "section", ID: "buttons-fragment"}) == nil {
		t.Fatal("expected <section id=\"buttons-fragment\"> when #### buttons heading exists")
	}
}
