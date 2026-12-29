package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestHeadingHierarchySingleH1AndContentDOMOrder(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/hero1.md":       "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"First Hero\"\n+++\n",
		"content/_index/hero2.md":       "+++\nfragment = \"hero\"\nweight = 20\nsubtitle = \"Para one\\n\\nPara two\"\n+++\n",
		"content/lb/index.md":           "+++\ntitle = \"LB\"\n+++\n",
		"content/lb/c.md":               "+++\nfragment = \"content\"\nweight = 10\ntitle = \"LB\"\n[sidebar]\n  align = \"left\"\n  title = \"SB\"\n+++\nMain\n",
		"content/lt/index.md":           "+++\ntitle = \"LT\"\n+++\n",
		"content/lt/c.md":               "+++\nfragment = \"content\"\nweight = 10\ntitle = \"LT\"\n[sidebar]\n  align = \"left\"\n  mobile_order = \"top\"\n  title = \"SB\"\n+++\nMain\n",
		"content/rb/index.md":           "+++\ntitle = \"RB\"\n+++\n",
		"content/rb/c.md":               "+++\nfragment = \"content\"\nweight = 10\ntitle = \"RB\"\n[sidebar]\n  align = \"right\"\n  title = \"SB\"\n+++\nMain\n",
		"content/rt/index.md":           "+++\ntitle = \"RT\"\n+++\n",
		"content/rt/c.md":               "+++\nfragment = \"content\"\nweight = 10\ntitle = \"RT\"\n[sidebar]\n  align = \"right\"\n  mobile_order = \"top\"\n  title = \"SB\"\n+++\nMain\n",
		"content/faqtp/index.md":        "+++\ntitle = \"FAQ Page\"\n+++\n",
		"content/faqtp/faq.md":          "+++\nfragment = \"faq\"\nweight = 10\ntitle_page = true\n+++\n",
		"content/faqtp/faq/q1.md":       "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
		"content/pricetp/index.md":      "+++\ntitle = \"Pricing Page\"\n+++\n",
		"content/pricetp/pricing.md":    "+++\nfragment = \"pricing\"\nweight = 10\ntitle_page = true\n+++\n",
		"content/pricetp/pricing/p1.md": "+++\nweight = 10\ntitle = \"Plan One\"\nprice = \"$9\"\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	if h1s := homeDOM.FindAll(testkit.Query{Tag: "h1"}); len(h1s) != 1 || strings.TrimSpace(h1s[0].Text()) != "First Hero" {
		t.Fatalf("expected exactly 1 h1 'First Hero' across two heroes, got %d", len(h1s))
	}
	hero2Sub := homeDOM.FindOne(testkit.Query{Tag: "header", ID: "hero2"}).FindOne(testkit.Query{Tag: "h2", Class: "hero-subtitle"})
	if hero2Sub == nil || hero2Sub.FindOne(testkit.Query{Tag: "p"}) != nil {
		t.Fatal("second hero multi-paragraph subtitle must be h2 without nested <p>")
	}

	orders := []struct {
		page        string
		articleCls  []string
		sidebarCls  []string
	}{
		{"lb/index.html", []string{"order-0", "order-md-1"}, []string{"order-1", "order-md-0"}},
		{"lt/index.html", []string{"order-1", "order-md-1"}, []string{"order-0", "order-md-0"}},
		{"rb/index.html", []string{"order-0", "order-md-0"}, []string{"order-1", "order-md-1"}},
		{"rt/index.html", []string{"order-1", "order-md-0"}, []string{"order-0", "order-md-1"}},
	}
	for _, tc := range orders {
		raw := testkit.ReadPublicFile(t, pub, tc.page)
		if strings.Index(raw, "<article") >= strings.Index(raw, "content-sidebar") {
			t.Fatalf("%s: expected <article> before .content-sidebar in DOM", tc.page)
		}
		dom := testkit.ParseHTML(raw)
		art := dom.FindOne(testkit.Query{Tag: "article"})
		sb := dom.FindOne(testkit.Query{Tag: "div", Class: "content-sidebar"})
		for _, c := range tc.articleCls {
			if !art.HasClass(c) {
				t.Fatalf("%s: article missing %s (got %v)", tc.page, c, art.Classes())
			}
		}
		for _, c := range tc.sidebarCls {
			if !sb.HasClass(c) {
				t.Fatalf("%s: sidebar missing %s (got %v)", tc.page, c, sb.Classes())
			}
		}
	}

	faqDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "faqtp/index.html"))
	if h1 := faqDOM.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "FAQ Page" {
		t.Fatalf("faq title_page=true should emit h1 'FAQ Page', got %+v", h1)
	}
	priceDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "pricetp/index.html"))
	if h1 := priceDOM.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "Pricing Page" {
		t.Fatalf("pricing title_page=true should emit h1 'Pricing Page', got %+v", h1)
	}
}

func TestCrossFragmentHeadingHierarchyAndTitlePageFixes(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/ucontent/index.md":     "+++\ntitle = \"Untitled Content Slot\"\n+++\n",
		"content/ucontent/c.md":         "+++\nfragment = \"content\"\nweight = 10\ntitle = \"\"\n+++\nBody\n",
		"content/ucontent/slot_item.md": "+++\nfragment = \"item\"\nweight = 20\nslot = \"c/before-content\"\ntitle = \"SLOT_H2\"\n+++\nSlot\n",
		"content/ulist/index.md":        "+++\ntitle = \"Untitled List Slot\"\n+++\n",
		"content/ulist/l.md":            "+++\nfragment = \"list\"\nweight = 10\nsection = \"posts\"\n+++\n",
		"content/ulist/slot_item.md":    "+++\nfragment = \"item\"\nweight = 20\nslot = \"l/before-item\"\ntitle = \"LIST_SLOT_H2\"\n+++\nSlot\n",
		"content/posts/p1.md":           "+++\ntitle = \"Post One\"\n+++\nSummary\n",
		"content/rp/index.md":           "+++\ntitle = \"Portal Page\"\n+++\n",
		"content/rp/portal.md":          "+++\nfragment = \"react-portal\"\nweight = 10\ntitle = \"PORTAL_TITLE\"\n+++\n",
		"content/ed/index.md":           "+++\ntitle = \"Editor Title Page\"\n+++\n",
		"content/ed/editor.md":          "+++\nfragment = \"editor\"\nweight = 10\ntitle_page = true\n+++\n",
		"content/toctp/index.md":        "+++\ntitle = \"TOC Title Page\"\n+++\n",
		"content/toctp/body.md":         "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Body\"\n+++\n## A\n\n## B\n",
		"content/toctp/toc.md":          "+++\nfragment = \"toc\"\nweight = 10\ntitle_page = true\ncontent = \"body.md\"\n+++\n",
		"content/fslot/index.md":        "+++\ntitle = \"Footer Slot\"\n+++\n",
		"content/fslot/host.md":         "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Host\"\n+++\nBody\n",
		"content/fslot/ft.md":           "+++\nfragment = \"footer\"\nweight = 20\nslot = \"host/after-content\"\ntitle = \"FOOT_COL\"\nmenu_title = \"FOOT_MENU\"\n+++\n",
		"content/mem/index.md":          "+++\ntitle = \"Member\"\n+++\n",
		"content/mem/member.md":         "+++\nfragment = \"member\"\nweight = 10\nheading = \"h3\"\n+++\n",
		"content/mem/member/index.md":   "+++\nheadless = true\n+++\n",
		"content/mem/member/m1.md":      "+++\nweight = 10\ntitle = \"Solo Member\"\n+++\nBio\n",
	})

	// Untitled content before-content slot renders h2
	ucDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "ucontent/index.html"))
	if h2 := ucDOM.FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "SLOT_H2" {
		t.Fatalf("untitled content before-content slot should render <h2>, got %+v", h2)
	}

	// Untitled list before-item slot renders h2
	ulDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "ulist/index.html"))
	if h2 := ulDOM.FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "LIST_SLOT_H2" {
		t.Fatalf("untitled list before-item slot should render <h2>, got %+v", h2)
	}

	// react-portal emits section header (promoted to <h1> when no other h1 exists on the page)
	rpDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "rp/index.html"))
	if h1 := rpDOM.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "PORTAL_TITLE" {
		t.Fatalf("react-portal should render section header <h1>, got %+v", h1)
	}

	// editor and toc title_page = true emit h1
	edDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "ed/index.html"))
	if h1 := edDOM.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "Editor Title Page" {
		t.Fatalf("editor title_page=true should emit <h1>, got %+v", h1)
	}
	tocDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "toctp/index.html"))
	if h1 := tocDOM.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "TOC Title Page" {
		t.Fatalf("toc title_page=true should emit <h1>, got %+v", h1)
	}

	// slotted footer adapts heading level to h2 under promoted h1 host
	fsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "fslot/index.html"))
	h2s := fsDOM.FindAll(testkit.Query{Tag: "h2"})
	if len(h2s) != 2 || strings.TrimSpace(h2s[0].Text()) != "FOOT_COL" || strings.TrimSpace(h2s[1].Text()) != "FOOT_MENU" {
		t.Fatalf("slotted footer should render two <h2> headings, got %d", len(h2s))
	}

	// 404 fragment after hero on actual 404.html (via _global) renders #err with <h2> and does not emit a second <h1>
	nfPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hero H1\"\n+++\n",
		"content/_global/err.md":   "+++\nfragment = \"404\"\nweight = 20\n+++\n",
	})
	nfHTML := testkit.ReadPublicFile(t, nfPub, "404.html")
	testkit.AssertBalancedHTML(t, nfHTML, "nf/404.html")
	nfDOM := testkit.ParseHTML(nfHTML)
	if h1s := nfDOM.FindAll(testkit.Query{Tag: "h1"}); len(h1s) != 1 || strings.TrimSpace(h1s[0].Text()) != "Hero H1" {
		t.Fatalf("expected exactly one h1 'Hero H1' when 404 follows hero on 404.html, got %d", len(h1s))
	}
	errSec := testkit.MustFindOne(t, nfDOM, testkit.Query{Tag: "section", ID: "err"})
	if errSec.FindOne(testkit.Query{Tag: "h2"}) == nil || errSec.FindOne(testkit.Query{Tag: "h1"}) != nil {
		t.Fatalf("expected #err after hero on 404.html to emit <h2> and no <h1>")
	}

	// single-member respects explicit heading = "h3"
	memDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "mem/index.html"))
	if h3 := memDOM.FindOne(testkit.Query{Tag: "h3"}); h3 == nil || strings.TrimSpace(h3.Text()) != "Solo Member" {
		t.Fatalf("single-member with heading=h3 should emit <h3>, got %+v", h3)
	}
	if h1 := memDOM.FindOne(testkit.Query{Tag: "h1"}); h1 != nil {
		t.Fatalf("single-member with explicit heading=h3 must not auto-promote to <h1>")
	}
}

func TestGlobalTitledFragmentDoesNotStealSynthetic404OrTaxonomyH1(t *testing.T) {
	t.Parallel()

	hugoCfg := strings.Replace(
		testkit.BaseConfig("", "https://example.test/"),
		`disableKinds = ["rss", "taxonomy"]`,
		`disableKinds = ["rss"]`,
		1,
	)
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                 hugoCfg,
		"content/_global/index.md":  "+++\nheadless = true\n+++\n",
		"content/_global/banner.md": "+++\nfragment = \"content\"\nweight = 50\ntitle = \"GLOBAL_BANNER\"\n+++\nBanner body\n",
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/posts/p1.md":       "+++\ntitle = \"Post One\"\ncategories = [\"news\"]\n+++\nBody\n",
	})

	for _, page := range []string{"404.html", "categories/index.html", "categories/news/index.html"} {
		html := testkit.ReadPublicFile(t, pub, page)
		dom := testkit.ParseHTML(html)
		bannerSec := dom.FindOne(testkit.Query{Tag: "section", ID: "banner"})
		if bannerSec == nil || bannerSec.FindOne(testkit.Query{Tag: "h2"}) == nil || bannerSec.FindOne(testkit.Query{Tag: "h1"}) != nil {
			t.Errorf("%s: expected _global/banner to stay <h2> (not steal <h1>)", page)
		}
		h1s := dom.FindAll(testkit.Query{Tag: "h1"})
		if len(h1s) != 1 {
			t.Errorf("%s: expected exactly 1 <h1>, got %d", page, len(h1s))
		}
	}
}

func TestNonContainerFragmentsInSlots(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/host.md":       "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Host Title\"\n+++\nHost body\n",
		"content/_index/slot_hero.md":  "+++\nfragment = \"hero\"\nslot = \"host/after-content\"\nweight = 20\ntitle = \"Slotted Hero\"\n+++\n",
		"content/_index/slot_ck.md":    "+++\nfragment = \"cookie\"\nslot = \"host/after-content\"\nweight = 30\nposition = \"bottom\"\ntitle = \"Slotted Cookie\"\n+++\nNotice\n",
		"content/_index/slot_copy.md":  "+++\nfragment = \"copyright\"\nslot = \"host/after-content\"\nweight = 40\ncopyright = \"Slotted Copy\"\n+++\n",
		"content/_index/slot_nav.md":   "+++\nfragment = \"nav\"\nslot = \"host/after-content\"\nweight = 50\nsticky = true\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "slots-non-container/index.html")
	dom := testkit.ParseHTML(html)

	host := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "host"})
	if h1s := host.FindAll(testkit.Query{Tag: "h1"}); len(h1s) != 1 || strings.TrimSpace(h1s[0].Text()) != "Host Title" {
		t.Fatalf("expected only host <h1>, got %d", len(h1s))
	}
	if ck := host.FindOne(testkit.Query{Tag: "aside", ID: "slot_ck"}); ck == nil || !ck.HasClass("cookie-banner--static") || ck.HasClass("d-none") {
		t.Fatalf("slotted cookie should be forced static without d-none: %+v", ck)
	}
	if cp := host.FindOne(testkit.Query{ID: "slot_copy"}); cp == nil || cp.Tag == "footer" || cp.HasClass("container-fluid") {
		t.Fatalf("slotted copyright should render as non-footer without container-fluid: %+v", cp)
	}
	if sh := host.FindOne(testkit.Query{ID: "slot_hero"}); sh == nil || sh.Tag == "header" || sh.FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatalf("slotted hero should render as non-header with <h2>: %+v", sh)
	}
	if sn := host.FindOne(testkit.Query{Tag: "nav", ID: "slot_nav"}); sn == nil || sn.HasAttr("data-sticky-nav") {
		t.Fatalf("slotted nav should disable sticky: %+v", sn)
	}
	if dom.FindOne(testkit.Query{Tag: "div", Class: "scroll-to-top"}) != nil {
		t.Fatal("slotted nav must not render .scroll-to-top")
	}

	// Verify slotted 404 on 404.html renders inside #host without nested .container-fluid or second <h1>
	errPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_global/index.md":    "+++\nheadless = true\n+++\n",
		"content/_global/host.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Host Title\"\n+++\nHost body\n",
		"content/_global/slot_404.md": "+++\nfragment = \"404\"\nslot = \"host/after-content\"\nweight = 10\n+++\n",
	})
	errHTML := testkit.ReadPublicFile(t, errPub, "404.html")
	testkit.AssertBalancedHTML(t, errHTML, "slots-non-container/404.html")
	errDOM := testkit.ParseHTML(errHTML)
	errHost := testkit.MustFindOne(t, errDOM, testkit.Query{Tag: "section", ID: "host"})
	s404 := errHost.FindOne(testkit.Query{Tag: "section", ID: "slot_404"})
	if s404 == nil || s404.FindOne(testkit.Query{Tag: "h1"}) != nil || s404.FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatalf("slotted 404 on 404.html should render inside #host with <h2> and no <h1>: %+v", s404)
	}
}
