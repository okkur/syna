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
