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
