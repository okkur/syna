package architecture

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestSlotInjectionAndContextInFlatHostFragment(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"HOST_BODY\"\n" +
			"[sidebar]\n  title = \"SIDEBAR_TITLE\"\n+++\n" +
			"## First Heading\n\nHost content\n\n## Second Heading\n\nMore text\n",
		"content/_index/injected_before.md": "+++\nfragment = \"content\"\nweight = 10\nslot = \"body/before-content\"\ntitle = \"BEFORE_SLOT_TITLE\"\n+++\n",
		"content/_index/injected_after.md":  "+++\nfragment = \"content\"\nweight = 10\nslot = \"body/after-content\"\ntitle = \"AFTER_SLOT_TITLE\"\n+++\n",
		"content/_index/injected_disabled.md": "+++\nfragment = \"content\"\nweight = 15\nslot = \"body/after-content\"\ndisabled = true\ntitle = \"DISABLED_SLOT_TITLE\"\n+++\n",
		"content/_index/injected_sidebar.md": "+++\nfragment = \"buttons\"\nweight = 10\nslot = \"body/sidebar\"\n" +
			"[[buttons]]\n  text = \"SIDEBAR_SLOT_BTN\"\n  url = \"#slot\"\n+++\n",
		"content/_index/sidebar_toc.md": "+++\nfragment = \"toc\"\nweight = 20\nslot = \"body/sidebar\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "slot host page")
	dom := testkit.ParseHTML(html)

	body := dom.FindOne(testkit.Query{Tag: "body"})
	var topSections []*testkit.HTMLNode
	for _, ch := range body.ElementChildren() {
		if ch.Tag == "section" && ch.HasClass("fragment") {
			topSections = append(topSections, ch)
		}
	}
	if len(topSections) != 1 || topSections[0].ID() != "body" {
		t.Fatalf("expected single top section #body, got %d", len(topSections))
	}

	host := topSections[0]
	contentBody := host.FindOne(testkit.Query{Tag: "div", Class: "content-body"})
	slotSecs := contentBody.FindAll(testkit.Query{Tag: "section", Class: "fragment"})
	if len(slotSecs) != 2 || slotSecs[0].ID() != "injected_before" || slotSecs[1].ID() != "injected_after" {
		t.Fatalf("unexpected body slot sections: %d", len(slotSecs))
	}
	for _, s := range slotSecs {
		if len(s.FindAll(testkit.Query{Tag: "div", Class: "container-fluid"})) != 0 ||
			!s.FindOne(testkit.Query{Tag: "div", Class: "container"}).HasClass("p-0") {
			t.Fatalf("slot section #%s should have .container.p-0 and no .container-fluid", s.ID())
		}
	}
	bodyText := contentBody.Text()
	beforeIdx := strings.Index(bodyText, "BEFORE_SLOT_TITLE")
	hostIdx := strings.Index(bodyText, "Host content")
	afterIdx := strings.Index(bodyText, "AFTER_SLOT_TITLE")
	if beforeIdx < 0 || hostIdx < 0 || afterIdx < 0 || !(beforeIdx < hostIdx && hostIdx < afterIdx) {
		t.Fatalf("slot content missing or out of order: before=%d host=%d after=%d", beforeIdx, hostIdx, afterIdx)
	}
	metaDesc := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "description"}})
	if metaDesc == nil || !strings.Contains(metaDesc.Attr("content"), "Host content") {
		t.Fatalf("expected meta description from top-level content fragment, got %v", metaDesc)
	}
	if strings.Contains(html, "DISABLED_SLOT_TITLE") {
		t.Fatal("disabled slot should not render")
	}

	sidebar := testkit.MustFindOne(t, host, testkit.Query{Tag: "div", Class: "content-sidebar"}, "content-sidebar")
	var slotBtns []*testkit.HTMLNode
	for _, a := range sidebar.FindAll(testkit.Query{Tag: "a"}) {
		if a.Attr("href") == "#slot" && a.HasClass("anchor") && strings.Contains(a.Text(), "SIDEBAR_SLOT_BTN") {
			slotBtns = append(slotBtns, a)
		}
	}
	sideText := sidebar.Text()
	sideTitleIdx := strings.Index(sideText, "SIDEBAR_TITLE")
	sideBtnIdx := strings.Index(sideText, "SIDEBAR_SLOT_BTN")
	if len(slotBtns) != 1 || sideTitleIdx < 0 || sideBtnIdx < 0 || sideTitleIdx >= sideBtnIdx {
		t.Fatalf("unexpected sidebar slot button: count=%d titleIdx=%d btnIdx=%d", len(slotBtns), sideTitleIdx, sideBtnIdx)
	}

	tocNav := sidebar.FindOne(testkit.Query{Tag: "section", ID: "sidebar_toc"}).FindOne(testkit.Query{Tag: "nav", ID: "TableOfContents"})
	var tocLinks []string
	for _, a := range tocNav.FindAll(testkit.Query{Tag: "a"}) {
		tocLinks = append(tocLinks, a.Attr("href"))
	}
	if !slices.Equal(tocLinks, []string{"#first-heading", "#second-heading"}) {
		t.Fatalf("sidebar toc links = %v", tocLinks)
	}
	if strings.Count(html, "BEFORE_SLOT_TITLE") != 1 || strings.Count(html, "AFTER_SLOT_TITLE") != 1 || strings.Count(html, "SIDEBAR_SLOT_BTN") != 1 {
		t.Fatal("slot content rendered more than once")
	}
}

func TestSlotWithHostDirectoryBundle(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/body/index.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BUNDLE_HOST\"\n+++\nBundle host body\n",
		"content/_index/injected.md":   "+++\nfragment = \"content\"\nweight = 10\nslot = \"body/before-content\"\ntitle = \"BUNDLE_SLOT_CHILD\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "bundle slot host page")
	dom := testkit.ParseHTML(html)
	body := dom.FindOne(testkit.Query{Tag: "body"})
	var topSections []*testkit.HTMLNode
	for _, ch := range body.ElementChildren() {
		if ch.Tag == "section" && ch.HasClass("fragment") {
			topSections = append(topSections, ch)
		}
	}
	if len(topSections) != 1 || topSections[0].ID() != "body" {
		t.Fatalf("expected single top section #body, got %d", len(topSections))
	}
	nested := topSections[0].FindOne(testkit.Query{Tag: "div", Class: "content-body"}).FindOne(testkit.Query{Tag: "section", ID: "injected"})
	if nested == nil || !strings.Contains(nested.Text(), "BUNDLE_SLOT_CHILD") ||
		len(nested.FindAll(testkit.Query{Tag: "div", Class: "container-fluid"})) != 0 ||
		!nested.FindOne(testkit.Query{Tag: "div", Class: "container"}).HasClass("p-0") ||
		strings.Count(html, "BUNDLE_SLOT_CHILD") != 1 {
		t.Fatal("unexpected bundle host slot rendering")
	}
}

func TestListItemSlotsAndNestedSlotDepthLimit(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":        "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/blog/_index/list.md":   "+++\nfragment = \"list\"\nweight = 10\ncollapsible = false\nsort = \"Title\"\nsort_order = \"asc\"\n+++\n",
		"content/blog/_index/pre_item.md": "+++\nfragment = \"header\"\nweight = 10\nslot = \"list/before-item\"\ntitle = \"BEFORE_LIST_ITEM\"\n+++\n",
		"content/blog/_index/hidden_slot.md": "+++\nfragment = \"header\"\nweight = 12\nslot = \"list/before-item\"\nhide = true\ntitle = \"HIDDEN_SLOT_ITEM\"\n+++\n",
		"content/blog/_index/empty_slot.md": "+++\nfragment = \"header\"\nweight = 5\nslot = \"\"\ntitle = \"EMPTY_SLOT_TOP_LEVEL\"\n+++\n",
		"content/blog/_index/post_item.md": "+++\nfragment = \"header\"\nweight = 10\nslot = \"list/after-item\"\ntitle = \"AFTER_LIST_ITEM\"\n+++\n",
		"content/blog/p1.md":            "+++\nfragment = \"content\"\ntitle = \"Post One\"\n+++\nBody 1\n",
		"content/blog/p2.md":            "+++\nfragment = \"content\"\ntitle = \"Post Two\"\n+++\nBody 2\n",
		"content/nest/index.md":         "+++\ntitle = \"Nest\"\n+++\n",
		"content/nest/host.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"NEST_HOST\"\n+++\nHost\n",
		"content/nest/level1.md":        "+++\nfragment = \"content\"\nweight = 10\nslot = \"host/after-content\"\ntitle = \"NEST_L1\"\n+++\nL1\n",
		"content/nest/level2.md":        "+++\nfragment = \"content\"\nweight = 10\nslot = \"level1/after-content\"\ntitle = \"NEST_L2\"\n+++\nL2\n",
		"content/nest/level3.md":        "+++\nfragment = \"content\"\nweight = 10\nslot = \"level2/after-content\"\ntitle = \"NEST_L3_BLOCKED\"\n+++\nL3\n",
	})

	blogHTML := testkit.ReadPublicFile(t, pub, "blog/index.html")
	testkit.AssertBalancedHTML(t, blogHTML, "blog/index.html")
	firstBefore := strings.Index(blogHTML, "BEFORE_LIST_ITEM")
	lastBefore := strings.LastIndex(blogHTML, "BEFORE_LIST_ITEM")
	postOneIdx := strings.Index(blogHTML, "Post One")
	postTwoIdx := strings.Index(blogHTML, "Post Two")
	firstAfter := strings.Index(blogHTML, "AFTER_LIST_ITEM")
	lastAfter := strings.LastIndex(blogHTML, "AFTER_LIST_ITEM")
	if strings.Count(blogHTML, "BEFORE_LIST_ITEM") != 2 || strings.Count(blogHTML, "AFTER_LIST_ITEM") != 2 ||
		firstBefore < 0 || postOneIdx < 0 || firstAfter < 0 || lastBefore < 0 || postTwoIdx < 0 || lastAfter < 0 ||
		!(firstBefore < postOneIdx && postOneIdx < firstAfter && firstAfter < lastBefore && lastBefore < postTwoIdx && postTwoIdx < lastAfter) {
		t.Fatalf("unexpected list item slot ordering/counts: before=[%d,%d] posts=[%d,%d] after=[%d,%d]",
			firstBefore, lastBefore, postOneIdx, postTwoIdx, firstAfter, lastAfter)
	}
	if strings.Contains(blogHTML, "HIDDEN_SLOT_ITEM") {
		t.Fatal("hide=true slotted fragment should not render")
	}
	if !strings.Contains(blogHTML, "EMPTY_SLOT_TOP_LEVEL") {
		t.Fatal("fragment with slot=\"\" should render at top level")
	}
	blogDOM := testkit.ParseHTML(blogHTML)
	if blogDOM.FindOne(testkit.Query{ID: "pre_item"}) == nil || blogDOM.FindOne(testkit.Query{ID: "pre_item-2"}) == nil {
		t.Fatal("expected repeated list item slots to produce unique IDs pre_item and pre_item-2")
	}

	nestHTML := testkit.ReadPublicFile(t, pub, "nest/index.html")
	testkit.AssertBalancedHTML(t, nestHTML, "nest/index.html")
	if !strings.Contains(nestHTML, "NEST_HOST") || !strings.Contains(nestHTML, "NEST_L1") ||
		!strings.Contains(nestHTML, "NEST_L2") || strings.Contains(nestHTML, "NEST_L3_BLOCKED") {
		t.Fatal("nested slot depth limit failed")
	}
}

func TestSlotIDCollisionsAndOverHundredRepeats(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/host.md":        "+++\nfragment = \"content\"\nweight = 5\ntitle = \"HOST\"\n+++\nHost\n",
		"content/_index/item.md":        "+++\nfragment = \"content\"\nweight = 20\ntitle = \"TOP_ITEM\"\n+++\nTop item\n",
		"content/_index/items.md":       "+++\nfragment = \"items\"\nweight = 30\n+++\n",
		"content/_index/items/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/items/a.md":     "+++\nweight = 10\ntitle = \"SubA\"\n+++\n## SubHeading\n\nBody\n",
		"content/_index/subheading.md":  "+++\nfragment = \"content\"\nweight = 40\ntitle = \"COLLIDE\"\n+++\nCollide\n",
	}
	// Create 105 slotted items all named "item" or repeated via a list with 105 pages.
	files["content/_index/list.md"] = "+++\nfragment = \"list\"\nsection = \"many\"\nweight = 10\ncount = 0\ncollapsible = false\n+++\n"
	files["content/_index/slot_item.md"] = "+++\nfragment = \"header\"\nweight = 1\nslot = \"list/before-item\"\ntitle = \"REP\"\n+++\n"
	files["content/many/_index.md"] = "+++\ntitle = \"Many\"\n+++\n"
	files["content/_index/slot_collide.md"] = "+++\nfragment = \"header\"\nweight = 1\nslot = \"host/before-content\"\ntitle = \"EARLY_SLOT\"\n+++\n"
	// Use a dedicated page with 105 pages in a section to exercise slot ID dedup > 100 without pagination.
	files["content/bulk/index.md"] = "+++\ntitle = \"Bulk\"\n+++\n"
	files["content/bulk/list.md"] = "+++\nfragment = \"list\"\nsection = \"many\"\nweight = 10\ncount = 105\ncollapsible = false\n+++\n"
	files["content/bulk/badge.md"] = "+++\nfragment = \"header\"\nweight = 1\nslot = \"list/before-item\"\ntitle = \"B\"\n+++\n"
	for i := 1; i <= 105; i++ {
		name := "p" + strings.Repeat("0", 3-len(itoa(i))) + itoa(i)
		files["content/many/"+name+".md"] = "+++\ntitle = \"" + name + "\"\n+++\nBody\n"
	}

	pub := testkit.BuildSite(t, files)

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	testkit.AssertUniqueIDs(t, homeDOM, "slots-collision/index.html")
	if subSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "subheading"}); subSec != nil {
		t.Fatal("expected fragment colliding with subitem markdown heading #subheading to be renamed")
	}
	testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "subheading-fragment"}, "#subheading-fragment")

	bulkHTML := testkit.ReadPublicFile(t, pub, "bulk/index.html")
	bulkDOM := testkit.ParseHTML(bulkHTML)
	testkit.AssertUniqueIDs(t, bulkDOM, "slots-collision/bulk/index.html")
	badgeCount := 0
	for _, sec := range bulkDOM.FindAll(testkit.Query{Tag: "section", Class: "fragment"}) {
		id := sec.ID()
		if id == "badge" || strings.HasPrefix(id, "badge-") {
			badgeCount++
		}
	}
	if badgeCount != 105 {
		t.Fatalf("expected 105 unique badge slot IDs, got %d", badgeCount)
	}
}

func TestSlotInheritsHostSurfaceBackgroundAndListTileBg(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/dark_host.md":   "+++\nfragment = \"content\"\nweight = 10\nbackground = \"dark\"\ntitle = \"DARK\"\n+++\nBody\n",
		"content/_index/dark_author.md": "+++\nfragment = \"author\"\nslot = \"dark_host/after-content\"\nweight = 10\nname = \"Jane\"\n+++\nBio\n",
		"content/_index/dark_faq/index.md": "+++\nfragment = \"faq\"\nslot = \"dark_host/after-content\"\nweight = 20\n+++\n",
		"content/_index/dark_faq/q1.md": "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
		"content/_index/prim_host.md":   "+++\nfragment = \"content\"\nweight = 20\nbackground = \"primary\"\ntitle = \"PRIM\"\n+++\nBody\n",
		"content/_index/prim_stats.md":  "+++\nfragment = \"stats\"\nslot = \"prim_host/after-content\"\nweight = 10\nstyle = \"flat\"\n[[metrics]]\n  value = \"99\"\n  label = \"Uptime\"\n+++\n",
		"content/_index/light_host.md":  "+++\nfragment = \"content\"\nweight = 30\nbackground = \"light\"\ntitle = \"LIGHT\"\n+++\nBody\n",
		"content/_index/wrong_bg.md":    "+++\nfragment = \"author\"\nslot = \"light_host/after-content\"\nweight = 10\nbackground = \"dark\"\nname = \"Override\"\n+++\nBio\n",
		"content/items/_index.md":       "+++\ntitle = \"Items\"\n+++\n",
		"content/items/p1.md":           "+++\nfragment = \"content\"\ntitle = \"P1\"\n+++\nSummary\n",
		"content/_index/dark_list.md":   "+++\nfragment = \"list\"\nweight = 40\nsection = \"items\"\nbackground = \"dark\"\nlayout = \"tiles\"\ntile_background = \"white\"\n+++\n",
		"content/_index/before_hdr.md":  "+++\nfragment = \"header\"\nslot = \"dark_list/before-item\"\nweight = 10\ntitle = \"BEFORE\"\n+++\n",
		"content/_index/after_hdr.md":   "+++\nfragment = \"header\"\nslot = \"dark_list/after-item\"\nweight = 10\ntitle = \"AFTER\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "slot-surface/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "slot-surface/index.html")

	darkAuthor := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "dark_author"}, "#dark_author")
	if darkAuthor.FindOne(testkit.Query{Tag: "h2", Class: "text-white"}) == nil || darkAuthor.FindOne(testkit.Query{Class: "text-body"}) != nil {
		t.Fatalf("expected slotted author in dark host to inherit text-white without text-body")
	}
	darkFAQ := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "dark_faq"}, "#dark_faq")
	if darkFAQ.FindOne(testkit.Query{Class: "text-body"}) != nil || darkFAQ.FindOne(testkit.Query{Class: "bg-dark"}) != nil {
		t.Fatalf("expected slotted faq in dark host not to emit text-body or nested bg-dark")
	}
	primStats := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "prim_stats"}, "#prim_stats")
	if primStats.FindOne(testkit.Query{Class: "text-on-primary"}) == nil || primStats.FindOne(testkit.Query{Class: "text-body"}) != nil {
		t.Fatalf("expected slotted stats in primary host to inherit text-on-primary without text-body")
	}
	wrongBg := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "wrong_bg"}, "#wrong_bg")
	if wrongBg.FindOne(testkit.Query{Class: "text-body"}) == nil || wrongBg.FindOne(testkit.Query{Class: "text-white"}) != nil || wrongBg.FindOne(testkit.Query{Class: "bg-dark"}) != nil {
		t.Fatalf("expected slotted author in light host to ignore own background=dark and emit text-body without text-white")
	}
	beforeHdr := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "before_hdr"}, "#before_hdr")
	if beforeHdr.FindOne(testkit.Query{Class: "text-white"}) == nil || beforeHdr.FindOne(testkit.Query{Class: "text-body"}) != nil {
		t.Fatalf("expected before-item slot outside white tile on dark list to inherit text-white without text-body")
	}
	afterHdr := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "after_hdr"}, "#after_hdr")
	if afterHdr.FindOne(testkit.Query{Class: "text-body"}) == nil || afterHdr.FindOne(testkit.Query{Class: "text-white"}) != nil {
		t.Fatalf("expected after-item slot inside white tile on dark list to inherit text-body without text-white")
	}

	// Dynamic contract: every slottable container-based fragment discovered in layouts/partials/fragments/
	// must inherit host surface background (suppressing .container-fluid and ignoring its own background=dark on a light host).
	t.Run("AllSlottableFragmentsInheritHostSurface", func(t *testing.T) {
		t.Parallel()
		nonSlottable := map[string]bool{
			"404":                 true,
			"config":              true,
			"copyright":           true,
			"footer":              true,
			"hero":                true, // renders its own jumbotron surface
			"nav":                 true,
			"navigation":          true,
			"repositories": true, // fetches remote codehosting API
			"section_nav":         true,
			"toc":                 true,
		}
		fixtures := map[string]func(prefix, slot, bg string) map[string]string{
			"author": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"author\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\nname = \"SlotAuthor\"\n+++\nBio\n"}
			},
			"bitcoin-lightning": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"bitcoin-lightning\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotLN\"\naddress = \"tips@example.com\"\n+++\n"}
			},
			"buttons": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"buttons\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotBtns\"\n[[buttons]]\n  text = \"Go\"\n  url = \"#go\"\n+++\n"}
			},
			"carousel": func(p, slot, bg string) map[string]string {
				return map[string]string{
					p + "/index.md": "+++\nfragment = \"carousel\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotCar\"\n+++\n",
					p + "/s1.md":    "+++\nweight = 10\ntitle = \"Slide1\"\n+++\n",
				}
			},
			"contact": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"contact\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotContact\"\n+++\n"}
			},
			"content": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"content\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotContent\"\n+++\nBody\n"}
			},
			"editor": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"editor\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotEditor\"\n+++\n"}
			},
			"embed": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"embed\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotEmbed\"\nmedia = \"<div>E</div>\"\n+++\n"}
			},
			"events": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"events\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotEv\"\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n"}
			},
			"issues": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"issues\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotIssues\"\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n"}
			},
			"faq": func(p, slot, bg string) map[string]string {
				return map[string]string{
					p + "/index.md": "+++\nfragment = \"faq\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotFAQ\"\n+++\n",
					p + "/q1.md":    "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
				}
			},
			"graph": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"graph\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotGraph\"\n+++\n"}
			},
			"header": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"header\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotHdr\"\n+++\n"}
			},
			"item": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"item\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotItem\"\n+++\nBody\n"}
			},
			"items": func(p, slot, bg string) map[string]string {
				return map[string]string{
					p + "/index.md": "+++\nfragment = \"items\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotItems\"\n+++\n",
					p + "/i1.md":    "+++\nweight = 10\ntitle = \"I1\"\n+++\nDesc\n",
				}
			},
			"list": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"list\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotList\"\nsection = \"docs\"\n+++\n"}
			},
			"member": func(p, slot, bg string) map[string]string {
				return map[string]string{
					p + "/index.md": "+++\nfragment = \"member\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotMem\"\n+++\n",
					p + "/m1.md":    "+++\nweight = 10\ntitle = \"M1\"\n+++\nBio\n",
				}
			},
			"portfolio": func(p, slot, bg string) map[string]string {
				return map[string]string{
					p + "/index.md": "+++\nfragment = \"portfolio\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotPort\"\n+++\n",
					p + "/p1.md":    "+++\nweight = 10\ntitle = \"P1\"\n+++\n",
				}
			},
			"pricing": func(p, slot, bg string) map[string]string {
				return map[string]string{
					p + "/index.md": "+++\nfragment = \"pricing\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotPrice\"\n+++\n",
					p + "/p1.md":    "+++\nweight = 10\ntitle = \"Plan1\"\nprice = \"$10\"\n+++\n",
				}
			},
			"react-portal": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"react-portal\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotRP\"\n+++\n"}
			},
			"search": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"search\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotSearch\"\n+++\n"}
			},
			"stats": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"stats\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotStats\"\nstyle = \"flat\"\n[[metrics]]\n  value = \"1\"\n  label = \"M\"\n+++\n"}
			},
			"stripe": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"stripe\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotStripe\"\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n"}
			},
			"table": func(p, slot, bg string) map[string]string {
				return map[string]string{p + ".md": "+++\nfragment = \"table\"\nslot = \"" + slot + "\"\nbackground = \"" + bg + "\"\nweight = 10\ntitle = \"SlotTable\"\n[[rows]]\n  [[rows.values]]\n    text = \"C\"\n+++\n"}
			},
		}

		files := map[string]string{
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/dark.md":   "+++\nfragment = \"content\"\nweight = 10\nbackground = \"dark\"\ntitle = \"DARK\"\n+++\nDark host\n",
			"content/_index/light.md":  "+++\nfragment = \"content\"\nweight = 20\nbackground = \"light\"\ntitle = \"LIGHT\"\n+++\nLight host\n",
			"content/docs/_index.md":   "+++\ntitle = \"Docs\"\n+++\n",
			"content/docs/d1.md":       "+++\ntitle = \"Doc1\"\n+++\nBody\n",
		}
		var slottable []string
		for _, frag := range testkit.DiscoverFragments(t) {
			if nonSlottable[frag] {
				continue
			}
			fn, ok := fixtures[frag]
			if !ok {
				t.Fatalf("fragment %q not registered in AllSlottableFragmentsInheritHostSurface fixture table (add fixture or classify as nonSlottable)", frag)
			}
			slottable = append(slottable, frag)
			safe := strings.ReplaceAll(frag, "-", "_")
			for k, v := range fn("content/_index/d_"+safe, "dark/after-content", "light") {
				files[k] = v
			}
			for k, v := range fn("content/_index/l_"+safe, "light/after-content", "dark") {
				files[k] = v
			}
		}

		slotPub := testkit.BuildSite(t, files)
		slotHTML := testkit.ReadPublicFile(t, slotPub, "index.html")
		testkit.AssertBalancedHTML(t, slotHTML, "all-slotted/index.html")
		testkit.AssertNoBadArtifacts(t, slotHTML, "all-slotted/index.html")
		slotDOM := testkit.ParseHTML(slotHTML)
		testkit.AssertUniqueIDs(t, slotDOM, "all-slotted/index.html")

		for _, frag := range slottable {
			safe := strings.ReplaceAll(frag, "-", "_")
			dSec := testkit.MustFindOne(t, slotDOM, testkit.Query{Tag: "section", ID: "d_" + safe}, "dark slotted "+frag)
			if dSec.FindOne(testkit.Query{Tag: "div", Class: "container-fluid"}) != nil {
				t.Errorf("slotted %s in dark host must not emit .container-fluid", frag)
			}
			if dTitle := dSec.FindOne(testkit.Query{Tag: "div", Class: "title"}); dTitle != nil && !dTitle.HasClass("text-white") {
				t.Errorf("slotted %s in dark host title classes = %v, want text-white", frag, dTitle.Classes())
			}
			lSec := testkit.MustFindOne(t, slotDOM, testkit.Query{Tag: "section", ID: "l_" + safe}, "light slotted "+frag)
			if lSec.FindOne(testkit.Query{Tag: "div", Class: "container-fluid"}) != nil {
				t.Errorf("slotted %s in light host must not emit .container-fluid", frag)
			}
			if lTitle := lSec.FindOne(testkit.Query{Tag: "div", Class: "title"}); lTitle != nil && (!lTitle.HasClass("text-body") || lTitle.HasClass("text-white")) {
				t.Errorf("slotted %s in light host (own bg=dark) title classes = %v, want text-body without text-white", frag, lTitle.Classes())
			}
		}
	})
}

func TestGlobalTocSlotStandaloneTocSubdirHostCSSAndOrphanSidebar(t *testing.T) {
	t.Parallel()

	// Map every conditional fragment CSS file (discovered dynamically) to a minimal fragment fixture.
	condCSS := testkit.DiscoverConditionalFragmentCSS(t)
	cssFixtures := map[string]func(prefix, slot string) map[string]string{
		"styles/syna/bitcoin-lightning.css": func(p, slot string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"bitcoin-lightning\"\nslot = \"" + slot + "\"\nweight = 10\naddress = \"tips@example.com\"\n+++\n"}
		},
		"styles/syna/carousel.css": func(p, slot string) map[string]string {
			return map[string]string{
				p + "/index.md": "+++\nfragment = \"carousel\"\nslot = \"" + slot + "\"\nweight = 10\n+++\n",
				p + "/s1.md":    "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
			}
		},
		"styles/syna/consent.css": nil, // covered via gated embed/stripe/events below
		"styles/syna/codehosting.css": func(p, slot string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"events\"\nslot = \"" + slot + "\"\nweight = 10\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n"}
		},
		"styles/syna/faq.css": func(p, slot string) map[string]string {
			return map[string]string{
				p + "/index.md": "+++\nfragment = \"faq\"\nslot = \"" + slot + "\"\nweight = 10\n+++\n",
				p + "/q1.md":    "+++\nweight = 10\ntitle = \"Q\"\n+++\nA\n",
			}
		},
		"styles/syna/form.css": func(p, slot string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"contact\"\nslot = \"" + slot + "\"\nweight = 10\n+++\n"}
		},
		"styles/syna/modal.css": nil, // covered via portfolio below
		"styles/syna/portfolio.css": func(p, slot string) map[string]string {
			return map[string]string{
				p + "/index.md": "+++\nfragment = \"portfolio\"\nslot = \"" + slot + "\"\nweight = 10\n+++\n",
				p + "/p1.md":    "+++\nweight = 10\ntitle = \"P\"\n+++\n",
			}
		},
		"styles/syna/pricing.css": func(p, slot string) map[string]string {
			return map[string]string{
				p + "/index.md": "+++\nfragment = \"pricing\"\nslot = \"" + slot + "\"\nweight = 10\n+++\n",
				p + "/p1.md":    "+++\nweight = 10\ntitle = \"Plan\"\nprice = \"$5\"\n+++\n",
			}
		},
		"styles/syna/search.css": func(p, slot string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"search\"\nslot = \"" + slot + "\"\nweight = 10\n+++\n"}
		},
		"styles/syna/stats.css": func(p, slot string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"stats\"\nslot = \"" + slot + "\"\nweight = 10\n[[metrics]]\n  value = \"7\"\n  label = \"M\"\n+++\n"}
		},
		"styles/syna/stripe.css": func(p, slot string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"stripe\"\nslot = \"" + slot + "\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n"}
		},
		"styles/syna/toc.css": func(p, slot string) map[string]string {
			target := "sub/host.md"
			if strings.HasPrefix(slot, "content/") {
				target = "content.md"
			}
			return map[string]string{p + ".md": "+++\nfragment = \"toc\"\nslot = \"" + slot + "\"\nweight = 10\ncontent = \"" + target + "\"\n+++\n"}
		},
	}

	files := map[string]string{
		"content/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/_global/gcontent.md":      "+++\nfragment = \"content\"\nweight = 10\ntitle = \"GLOBAL_DOC\"\n[sidebar]\n  align = \"left\"\n+++\n## Alpha\n\nText\n\n## Beta\n\nMore\n",
		"content/_global/gtoc.md":          "+++\nfragment = \"toc\"\nslot = \"gcontent/sidebar\"\nweight = 10\n+++\n",
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/standalone_toc.md": "+++\nfragment = \"toc\"\nweight = 5\ncontent = \"gcontent.md\"\n+++\n",
		"content/sec/_index.md":            "+++\ntitle = \"Sec\"\n+++\n",
		"content/subdir/index.md":          "+++\ntitle = \"Subdir\"\n+++\n",
		"content/subdir/sub/host.md":       "+++\nfragment = \"content\"\nweight = 10\ntitle = \"SUB_HOST\"\n+++\n## Sub One\n\nBody\n\n## Sub Two\n\nMore\n",
		"content/nosidebar/index.md":       "+++\ntitle = \"NoSidebar\"\n+++\n",
		"content/nosidebar/gcontent.md":    "+++\nfragment = \"content\"\nhide = true\n+++\n",
		"content/nosidebar/content.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"NO_SIDE\"\n+++\n## NS One\n\nBody\n\n## NS Two\n\nMore\n",
	}
	for _, cssRel := range condCSS {
		fn, known := cssFixtures[cssRel]
		if !known {
			t.Fatalf("conditional stylesheet %q not registered in cssFixtures map", cssRel)
		}
		if fn == nil {
			continue
		}
		stem := strings.TrimSuffix(strings.TrimPrefix(cssRel, "styles/syna/"), ".css")
		safe := strings.ReplaceAll(stem, "-", "_")
		for k, v := range fn("content/subdir/c_"+safe, "sub/host/after-content") {
			files[k] = v
		}
		for k, v := range fn("content/nosidebar/o_"+safe, "content/sidebar") {
			files[k] = v
		}
	}

	pub := testkit.BuildSite(t, files)

	secDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "sec/index.html"))
	gtocNav := testkit.MustFindOne(t, testkit.MustFindOne(t, secDOM, testkit.Query{Tag: "section", ID: "gtoc"}, "sec #gtoc"), testkit.Query{Tag: "nav", ID: "TableOfContents"}, "sec #gtoc TableOfContents")
	var gtocHrefs []string
	for _, a := range gtocNav.FindAll(testkit.Query{Tag: "a"}) {
		gtocHrefs = append(gtocHrefs, a.Attr("href"))
	}
	if !slices.Equal(gtocHrefs, []string{"/sec/#alpha", "/sec/#beta"}) {
		t.Fatalf("sec #gtoc links = %v, want [/sec/#alpha /sec/#beta]", gtocHrefs)
	}

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	standaloneTOC := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "standalone_toc"}, "home #standalone_toc")
	standaloneNav := testkit.MustFindOne(t, standaloneTOC, testkit.Query{Tag: "nav"}, "home #standalone_toc nav")
	var standaloneHrefs []string
	for _, a := range standaloneNav.FindAll(testkit.Query{Tag: "a"}) {
		standaloneHrefs = append(standaloneHrefs, a.Attr("href"))
	}
	if !slices.Equal(standaloneHrefs, []string{"/#alpha", "/#beta"}) {
		t.Fatalf("standalone_toc links = %v, want [/#alpha /#beta]", standaloneHrefs)
	}

	subHTML := testkit.ReadPublicFile(t, pub, "subdir/index.html")
	nsHTML := testkit.ReadPublicFile(t, pub, "nosidebar/index.html")
	for _, cssRel := range condCSS {
		prefix := "/" + strings.TrimSuffix(cssRel, ".css")
		if !strings.Contains(subHTML, prefix) {
			t.Errorf("expected subdir host fragment (sub/host) to load slotted %s in <head>", cssRel)
		}
		if cssRel == "styles/syna/consent.css" {
			// Site-wide consent dialog CSS is loaded on all pages when any page (e.g. subdir/) has active gated fragments.
			continue
		}
		if strings.Contains(nsHTML, prefix) {
			t.Errorf("expected sidebar-less content host not to load orphaned content/sidebar %s", cssRel)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
