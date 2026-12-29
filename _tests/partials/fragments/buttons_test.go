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
	testkit.AssertNoBadArtifacts(t, html, "buttons/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "buttons/index.html")

	btnSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "buttons"}, "#buttons")
	if got := strings.TrimSpace(testkit.MustFindOne(t, btnSec, testkit.Query{Tag: "h1"}, "#buttons h1").Text()); got != "BTN_SECTION" {
		t.Fatalf("h1 = %q, want BTN_SECTION", got)
	}
	links := btnSec.FindAll(testkit.Query{Tag: "a", Class: "btn"})
	if len(links) != 3 {
		t.Fatalf("expected 3 buttons, got %d", len(links))
	}

	if links[0].Attr("href") != "/go" || !links[0].HasClass("btn-primary") || links[0].HasClass("anchor") || links[0].HasAttr("rel") || strings.TrimSpace(links[0].Text()) != "BTN_ONE" {
		t.Fatalf("unexpected button 0: %+v", links[0].Attrs)
	}

	if links[1].Attr("href") != "#alt" || !links[1].HasClass("btn-secondary") || !links[1].HasClass("anchor") || links[1].HasAttr("rel") {
		t.Fatalf("unexpected button 1: %+v", links[1].Attrs)
	}
	icon2 := testkit.MustFindOne(t, links[1], testkit.Query{Tag: "i"}, "button 1 icon")
	if !icon2.HasClass("fa-rocket") || !icon2.HasClass("mr-2") || icon2.Attr("aria-hidden") != "true" {
		t.Fatalf("unexpected button 1 icon: %+v", icon2.Attrs)
	}

	if links[2].Attr("href") != "/icon-only" || !links[2].HasClass("btn-primary") || links[2].Attr("aria-label") != "Check" || links[2].HasAttr("rel") {
		t.Fatalf("unexpected button 2: %+v", links[2].Attrs)
	}
	icon3 := testkit.MustFindOne(t, links[2], testkit.Query{Tag: "i"}, "button 2 icon")
	if !icon3.HasClass("fa-check") || icon3.HasClass("mr-2") || icon3.Attr("aria-hidden") != "true" {
		t.Fatalf("unexpected button 2 icon: %+v", icon3.Attrs)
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

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "buttons-icon-only/index.html")
	testkit.AssertNoBadArtifacts(t, html, "buttons-icon-only/index.html")
	dom := testkit.ParseHTML(html)
	links := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "buttons"}, "#buttons").FindAll(testkit.Query{Tag: "a", Class: "btn"})
	if len(links) != 2 {
		t.Fatalf("expected 2 buttons, got %d", len(links))
	}
	if links[0].Attr("aria-label") != "Rocket" || testkit.MustFindOne(t, links[0], testkit.Query{Tag: "i"}, "btn 0 icon").Attr("aria-hidden") != "true" {
		t.Fatalf("expected aria-label=Rocket and aria-hidden icon on button 0, got %+v", links[0].Attrs)
	}
	if links[1].Attr("aria-label") != "Check" || testkit.MustFindOne(t, links[1], testkit.Query{Tag: "i"}, "btn 1 icon").Attr("aria-hidden") != "true" {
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

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "buttons-id-collision/index.html")
	testkit.AssertNoBadArtifacts(t, html, "buttons-id-collision/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "buttons-id-collision/index.html")
	testkit.MustFindOne(t, dom, testkit.Query{Tag: "h4", ID: "buttons"}, "heading #buttons")
	testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "buttons-fragment"}, "disambiguated #buttons-fragment")
}
