package helpers

import (
	"fmt"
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
	dom := testkit.ParseHTML(html)
	hostSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "host"}, "#host")
	if strings.Contains(hostSec.Text(), "HIDDEN_SLOT") || !strings.Contains(hostSec.Text(), "VISIBLE_SLOT") {
		t.Fatal("expected hidden slot omitted and visible slot rendered inside #host")
	}
	itemsSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "items"}, "#items")
	if strings.Contains(itemsSec.Text(), "DISABLED_ITEM") || !strings.Contains(itemsSec.Text(), "ACTIVE_ITEM") {
		t.Fatal("expected disabled subitem filtered and active subitem rendered inside #items")
	}
}

func TestHideAndDisabledSubitemsFilteredAcrossAllSubitemFragments(t *testing.T) {
	t.Parallel()

	// Dynamically discover every fragment calling helpers/subitems.html so future
	// collection fragments are automatically tested for hide=true & disabled=true filtering.
	consumers := testkit.DiscoverFragmentsMatching(t, "helpers/subitems.html")
	if len(consumers) == 0 {
		t.Fatal("discovered 0 fragments calling helpers/subitems.html")
	}

	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
	}

	for i, frag := range consumers {
		id := "sub_" + strings.ReplaceAll(frag, "-", "_")
		extra := ""
		switch frag {
		case "portfolio":
			extra = "modal = false\n"
		case "pricing":
			extra = "price = \"$9\"\n"
		case "stats":
			extra = "value = \"1\"\n"
		}
		hidExtra := extra
		if frag == "portfolio" {
			hidExtra = "modal = true\n"
		}
		files["content/_index/"+id+".md"] = fmt.Sprintf("+++\nfragment = %q\nweight = %d\n+++\n", frag, (i+1)*10)
		files["content/_index/"+id+"/index.md"] = "+++\nheadless = true\n+++\n"
		files["content/_index/"+id+"/vis.md"] = fmt.Sprintf("+++\nweight = 10\ntitle = \"VIS_%s\"\n%s+++\nVisible body\n", frag, extra)
		files["content/_index/"+id+"/hid.md"] = fmt.Sprintf("+++\nweight = 20\ntitle = \"HID_%s\"\nhide = true\n%s+++\nHidden body\n", frag, hidExtra)
		files["content/_index/"+id+"/dis.md"] = fmt.Sprintf("+++\nweight = 30\ntitle = \"DIS_%s\"\ndisabled = true\n%s+++\nDisabled body\n", frag, hidExtra)
	}

	pub := testkit.BuildSite(t, files)
	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "hide-disabled-subitems/index.html")
	dom := testkit.ParseHTML(html)

	for _, frag := range consumers {
		id := "sub_" + strings.ReplaceAll(frag, "-", "_")
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: id}, "#"+id)
		txt := sec.Text()
		if !strings.Contains(txt, "VIS_"+frag) {
			t.Errorf("%s (#%s): expected visible subitem VIS_%s to render", frag, id, frag)
		}
		if strings.Contains(txt, "HID_"+frag) {
			t.Errorf("%s (#%s): expected hide=true subitem HID_%s to be filtered out", frag, id, frag)
		}
		if strings.Contains(txt, "DIS_"+frag) {
			t.Errorf("%s (#%s): expected disabled=true subitem DIS_%s to be filtered out", frag, id, frag)
		}
	}

	// Hidden/disabled portfolio items with modal=true must not trigger syna-portfolio.js (nor a separate modal.css link).
	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
	for _, l := range head.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
		if strings.Contains(l.Attr("href"), "/styles/syna/modal") {
			t.Fatalf("did not expect separate styles/syna/modal link (bundled in base style.css), got %q", l.Attr("href"))
		}
	}
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-portfolio") {
			t.Fatalf("hidden/disabled portfolio modal subitems must not load syna-portfolio.js, got %q", s.Attr("src"))
		}
	}
}
