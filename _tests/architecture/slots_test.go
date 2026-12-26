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
	if !(strings.Index(html, "BEFORE_SLOT_TITLE") < strings.Index(html, "Host content") &&
		strings.Index(html, "Host content") < strings.Index(html, "AFTER_SLOT_TITLE")) {
		t.Fatal("slot content out of order")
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
