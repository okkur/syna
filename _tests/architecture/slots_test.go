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
	if !(strings.Index(bodyText, "BEFORE_SLOT_TITLE") < strings.Index(bodyText, "Host content") &&
		strings.Index(bodyText, "Host content") < strings.Index(bodyText, "AFTER_SLOT_TITLE")) {
		t.Fatal("slot content out of order")
	}
	metaDesc := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "description"}})
	if metaDesc == nil || !strings.Contains(metaDesc.Attr("content"), "Host content") {
		t.Fatalf("expected meta description from top-level content fragment, got %v", metaDesc)
	}
	if strings.Contains(html, "DISABLED_SLOT_TITLE") {
		t.Fatal("disabled slot should not render")
	}

	sidebar := host.FindOne(testkit.Query{Tag: "div", Class: "content-sidebar"})
	var slotBtns []*testkit.HTMLNode
	for _, a := range sidebar.FindAll(testkit.Query{Tag: "a"}) {
		if a.Attr("href") == "#slot" && a.HasClass("anchor") && strings.Contains(a.Text(), "SIDEBAR_SLOT_BTN") {
			slotBtns = append(slotBtns, a)
		}
	}
	if len(slotBtns) != 1 || strings.Index(sidebar.Text(), "SIDEBAR_TITLE") >= strings.Index(sidebar.Text(), "SIDEBAR_SLOT_BTN") {
		t.Fatal("unexpected sidebar slot button")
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
	if strings.Count(blogHTML, "BEFORE_LIST_ITEM") != 2 || strings.Count(blogHTML, "AFTER_LIST_ITEM") != 2 ||
		!(strings.Index(blogHTML, "BEFORE_LIST_ITEM") < strings.Index(blogHTML, "Post One") &&
			strings.Index(blogHTML, "Post One") < strings.Index(blogHTML, "AFTER_LIST_ITEM")) {
		t.Fatal("unexpected list item slot ordering/counts")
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
	if subSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "subheading"}); subSec != nil {
		t.Fatal("expected fragment colliding with subitem markdown heading #subheading to be renamed")
	}
	if homeDOM.FindOne(testkit.Query{Tag: "section", ID: "subheading-fragment"}) == nil {
		t.Fatal("expected renamed #subheading-fragment")
	}

	bulkHTML := testkit.ReadPublicFile(t, pub, "bulk/index.html")
	bulkDOM := testkit.ParseHTML(bulkHTML)
	seen := map[string]bool{}
	badgeCount := 0
	for _, sec := range bulkDOM.FindAll(testkit.Query{Tag: "section", Class: "fragment"}) {
		id := sec.ID()
		if id == "" {
			continue
		}
		if seen[id] {
			t.Fatalf("duplicate fragment ID %q in bulk/index.html", id)
		}
		seen[id] = true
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
		"content/_index/dark_list.md":   "+++\nfragment = \"list\"\nweight = 40\nsection = \"items\"\nbackground = \"dark\"\ntiled = true\ntile_background = \"white\"\n+++\n",
		"content/_index/before_hdr.md":  "+++\nfragment = \"header\"\nslot = \"dark_list/before-item\"\nweight = 10\ntitle = \"BEFORE\"\n+++\n",
		"content/_index/after_hdr.md":   "+++\nfragment = \"header\"\nslot = \"dark_list/after-item\"\nweight = 10\ntitle = \"AFTER\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	darkAuthor := dom.FindOne(testkit.Query{Tag: "section", ID: "dark_author"})
	if darkAuthor == nil || darkAuthor.FindOne(testkit.Query{Tag: "h3", Class: "text-white"}) == nil {
		t.Fatalf("expected slotted author in dark host to inherit text-white, got %+v", darkAuthor)
	}
	darkFAQ := dom.FindOne(testkit.Query{Tag: "section", ID: "dark_faq"})
	if darkFAQ == nil || darkFAQ.FindOne(testkit.Query{Class: "text-body"}) != nil {
		t.Fatalf("expected slotted faq in dark host not to emit text-body")
	}
	primStats := dom.FindOne(testkit.Query{Tag: "section", ID: "prim_stats"})
	if primStats == nil || primStats.FindOne(testkit.Query{Class: "text-on-primary"}) == nil {
		t.Fatalf("expected slotted stats in primary host to inherit text-on-primary")
	}
	wrongBg := dom.FindOne(testkit.Query{Tag: "section", ID: "wrong_bg"})
	if wrongBg == nil || wrongBg.FindOne(testkit.Query{Class: "text-white"}) != nil {
		t.Fatalf("expected slotted author in light host to ignore own background=dark and stay readable on light surface")
	}
	beforeHdr := dom.FindOne(testkit.Query{Tag: "section", ID: "before_hdr"})
	if beforeHdr == nil || beforeHdr.FindOne(testkit.Query{Class: "text-white"}) == nil {
		t.Fatalf("expected before-item slot outside white tile on dark list to inherit text-white")
	}
	afterHdr := dom.FindOne(testkit.Query{Tag: "section", ID: "after_hdr"})
	if afterHdr == nil || afterHdr.FindOne(testkit.Query{Class: "text-body"}) == nil {
		t.Fatalf("expected after-item slot inside white tile on dark list to inherit text-body")
	}
}

func TestGlobalTocSlotStandaloneTocSubdirHostCSSAndOrphanSidebar(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":             "+++\nheadless = true\n+++\n",
		"content/_global/gcontent.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"GLOBAL_DOC\"\n[sidebar]\n  align = \"left\"\n+++\n## Alpha\n\nText\n\n## Beta\n\nMore\n",
		"content/_global/gtoc.md":              "+++\nfragment = \"toc\"\nslot = \"gcontent/sidebar\"\nweight = 10\n+++\n",
		"content/_index.md":                    "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":              "+++\nheadless = true\n+++\n",
		"content/_index/standalone_toc.md":     "+++\nfragment = \"toc\"\nweight = 5\ncontent = \"gcontent.md\"\n+++\n",
		"content/sec/_index.md":                "+++\ntitle = \"Sec\"\n+++\n",
		"content/subdir/index.md":              "+++\ntitle = \"Subdir\"\n+++\n",
		"content/subdir/sub/host.md":           "+++\nfragment = \"content\"\nweight = 10\ntitle = \"SUB_HOST\"\n+++\nBody\n",
		"content/subdir/child_stats.md":        "+++\nfragment = \"stats\"\nslot = \"sub/host/after-content\"\nweight = 10\n[[metrics]]\n  value = \"7\"\n  label = \"M\"\n+++\n",
		"content/nosidebar/index.md":           "+++\ntitle = \"NoSidebar\"\n+++\n",
		"content/nosidebar/content.md":         "+++\nfragment = \"content\"\nweight = 10\ntitle = \"NO_SIDE\"\n+++\nBody\n",
		"content/nosidebar/orphan_faq/index.md": "+++\nfragment = \"faq\"\nslot = \"content/sidebar\"\nweight = 10\n+++\n",
		"content/nosidebar/orphan_faq/q1.md":   "+++\nweight = 10\ntitle = \"Q\"\n+++\nA\n",
	})

	secDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "sec/index.html"))
	if secDOM.FindOne(testkit.Query{Tag: "section", ID: "gtoc"}).FindOne(testkit.Query{Tag: "nav", ID: "TableOfContents"}) == nil {
		t.Fatal("expected _global content + toc slot to render TableOfContents on section without _index bundle")
	}
	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	if !strings.Contains(homeHTML, `id="standalone_toc"`) || !strings.Contains(homeHTML, "#alpha") {
		t.Fatal("expected standalone toc to resolve content fragment from _global/ via fragment_directories")
	}
	subHTML := testkit.ReadPublicFile(t, pub, "subdir/index.html")
	if !strings.Contains(subHTML, "/styles/syna/stats") {
		t.Fatal("expected subdir host fragment (sub/host) to load slotted stats.css in <head>")
	}
	nsHTML := testkit.ReadPublicFile(t, pub, "nosidebar/index.html")
	if strings.Contains(nsHTML, "/styles/syna/faq") {
		t.Fatal("expected sidebar-less content host not to load orphaned content/sidebar faq.css")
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
