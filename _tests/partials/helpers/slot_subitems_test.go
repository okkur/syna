package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestSlotAndSubitemsEdgeCases(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/host.md":        "+++\nfragment = \"content\"\nweight = 10\ntitle = \"HOST\"\n[sidebar]\n  align = \"left\"\n+++\nMain\n",
		"content/_index/slot_hidden.md": "+++\nfragment = \"content\"\nslot = \"host/sidebar\"\nweight = 10\ntitle = \"HIDDEN_SLOT\"\nhide = true\n+++\nShould not appear\n",
		"content/_index/slot_vis.md":    "+++\nfragment = \"content\"\nslot = \"host/sidebar\"\nweight = 20\ntitle = \"VISIBLE_SLOT\"\n+++\nVisible slot body\n",
		"content/_index/items.md":       "+++\nfragment = \"items\"\nweight = 20\n+++\n",
		"content/_index/items/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/items/one.md":   "+++\nweight = 10\ntitle = \"ACTIVE_ITEM\"\n+++\nBody\n",
		"content/_index/items/two.md":   "+++\nweight = 20\ntitle = \"DISABLED_ITEM\"\ndisabled = true\n+++\nSkip\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "slot-subitems/index.html")
	if strings.Contains(html, "HIDDEN_SLOT") || !strings.Contains(html, "VISIBLE_SLOT") {
		t.Fatal("expected hidden slot omitted and visible slot rendered")
	}
	if strings.Contains(html, "DISABLED_ITEM") || !strings.Contains(html, "ACTIVE_ITEM") {
		t.Fatal("expected disabled subitem filtered and active subitem rendered")
	}
}

func TestHideSubitemsFilteredAcrossAllSubitemFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/carousel.md":        "+++\nfragment = \"carousel\"\nweight = 10\n+++\n",
		"content/_index/carousel/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/carousel/vis.md":    "+++\nweight = 10\ntitle = \"VIS_CAR\"\n+++\n",
		"content/_index/carousel/hid.md":    "+++\nweight = 20\ntitle = \"HID_CAR\"\nhide = true\n+++\n",
		"content/_index/faq.md":             "+++\nfragment = \"faq\"\nweight = 20\n+++\n",
		"content/_index/faq/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/faq/vis.md":         "+++\nweight = 10\ntitle = \"VIS_FAQ\"\n+++\n",
		"content/_index/faq/hid.md":         "+++\nweight = 20\ntitle = \"HID_FAQ\"\nhide = true\n+++\n",
		"content/_index/items.md":           "+++\nfragment = \"items\"\nweight = 30\n+++\n",
		"content/_index/items/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/items/vis.md":       "+++\nweight = 10\ntitle = \"VIS_ITEM\"\n+++\n",
		"content/_index/items/hid.md":       "+++\nweight = 20\ntitle = \"HID_ITEM\"\nhide = true\n+++\n",
		"content/_index/member.md":          "+++\nfragment = \"member\"\nweight = 40\n+++\n",
		"content/_index/member/index.md":    "+++\nheadless = true\n+++\n",
		"content/_index/member/vis.md":      "+++\nweight = 10\ntitle = \"VIS_MEM\"\n+++\n",
		"content/_index/member/hid.md":      "+++\nweight = 20\ntitle = \"HID_MEM\"\nhide = true\n+++\n",
		"content/_index/portfolio.md":       "+++\nfragment = \"portfolio\"\nweight = 50\n+++\n",
		"content/_index/portfolio/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/portfolio/vis.md":   "+++\nweight = 5\ntitle = \"VIS_PORT\"\nmodal = false\n+++\n",
		"content/_index/portfolio/hid.md":   "+++\nweight = 10\ntitle = \"HID_PORT\"\nhide = true\nmodal = true\n+++\n",
		"content/_index/pricing.md":         "+++\nfragment = \"pricing\"\nweight = 60\n+++\n",
		"content/_index/pricing/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/pricing/vis.md":     "+++\nweight = 10\ntitle = \"VIS_PRICE\"\nprice = \"$9\"\n+++\n",
		"content/_index/pricing/hid.md":     "+++\nweight = 20\ntitle = \"HID_PRICE\"\nprice = \"$99\"\nhide = true\n+++\n",
		"content/_index/stats.md":           "+++\nfragment = \"stats\"\nweight = 70\n+++\n",
		"content/_index/stats/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/stats/vis.md":       "+++\nweight = 10\ntitle = \"VIS_STAT\"\nvalue = \"1\"\n+++\n",
		"content/_index/stats/hid.md":       "+++\nweight = 20\ntitle = \"HID_STAT\"\nvalue = \"2\"\nhide = true\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	for _, vis := range []string{"VIS_CAR", "VIS_FAQ", "VIS_ITEM", "VIS_MEM", "VIS_PRICE", "VIS_STAT"} {
		if !strings.Contains(html, vis) {
			t.Fatalf("expected visible subitem %q to render", vis)
		}
	}
	for _, hid := range []string{"HID_CAR", "HID_FAQ", "HID_ITEM", "HID_MEM", "HID_PORT", "HID_PRICE", "HID_STAT"} {
		if strings.Contains(html, hid) {
			t.Fatalf("expected hidden subitem %q to be filtered out", hid)
		}
	}
	// Hidden portfolio item with modal=true must not trigger modal.css.
	if strings.Contains(html, "modal.css") || strings.Contains(html, "modal.min.") {
		t.Fatal("hidden portfolio modal subitem must not load modal.css")
	}
}
