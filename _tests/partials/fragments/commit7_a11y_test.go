package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestA11yLabelsARIAAndFA6Modifiers(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":         "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[repo_button]\n  url = \"https://example.org/repo\"\n  title = \"CustomRepo\"\n  no_text = true\n+++\n",
		"content/_index/embed.md":       "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://example.org/e\"\n+++\n",
		"content/_index/search.md":      "+++\nfragment = \"search\"\nweight = 20\n+++\n",
		"content/_index/contact.md":     "+++\nfragment = \"contact\"\nweight = 30\n[fields.name]\n  text = \"Your Name\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		"content/_index/body.md":        "+++\nfragment = \"content\"\nweight = 40\ntitle = \"Doc\"\n+++\n## Alpha\n\n{{< icon icon=\"fa-star fa-solid\" url=\"https://example.org/star\" >}}\n\n## Beta\n\nText\n",
		"content/_index/toc.md":         "+++\nfragment = \"toc\"\nweight = 45\ncontent = \"body.md\"\n+++\n",
		"content/_index/tbl.md":         "+++\nfragment = \"table\"\nweight = 50\n[header]\n  [[header.values]]\n    text = \"Col\"\n[[rows]]\n  [[rows.values]]\n    header = \"Row\"\n+++\n",
		"content/_index/graph.md":       "+++\nfragment = \"graph\"\nweight = 60\naria_label = \"Sales Chart\"\n+++\n",
		"content/_index/member.md":      "+++\nfragment = \"member\"\nweight = 70\n+++\n",
		"content/_index/member/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/member/m1.md":   "+++\nweight = 10\n+++\nBio only\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	dom := testkit.ParseHTML(html)
	if !strings.Contains(html, `data-i18n-modal-close="Close"`) {
		t.Fatal("missing data-i18n-modal-close on body")
	}
	if !strings.Contains(html, `title="Embedded content"`) {
		t.Fatal("embed missing localized default title")
	}
	navSearch := dom.FindOne(testkit.Query{Tag: "input", ID: "search-query-nav"})
	if navSearch == nil || navSearch.Attr("role") != "combobox" || navSearch.Attr("aria-autocomplete") != "list" || navSearch.Attr("aria-label") == "" {
		t.Fatalf("nav search input missing combobox/ARIA attrs: %+v", navSearch)
	}
	if dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"aria-label": "CustomRepo"}}) == nil {
		t.Fatal("nav repo_button custom title not used as aria-label")
	}
	if sr := dom.FindOne(testkit.Query{Tag: "div", ID: "search-results-search"}); sr == nil || sr.Attr("aria-live") != "polite" {
		t.Fatalf("search results missing aria-live=polite: %+v", sr)
	}
	if nm := dom.FindOne(testkit.Query{Tag: "input", ID: "name-contact"}); nm == nil || nm.Attr("aria-label") != "Your Name" {
		t.Fatalf("contact input missing aria-label: %+v", nm)
	}
	if tocNav := dom.FindOne(testkit.Query{Tag: "nav", ID: "TableOfContents"}); tocNav == nil || tocNav.Attr("aria-label") != "Table of contents" {
		t.Fatalf("toc nav missing aria-label: %+v", tocNav)
	}
	if !strings.Contains(html, `<th scope="col"`) || !strings.Contains(html, `<th scope="row"`) {
		t.Fatal("table helper missing scope=col / scope=row")
	}
	if star := dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://example.org/star"}}); star == nil || star.Attr("aria-label") != "Star" {
		t.Fatalf("FA6 modifier skiplist failed for fa-star fa-solid: %+v", star)
	}
	if c := dom.FindOne(testkit.Query{Tag: "canvas"}); c == nil || c.Attr("role") != "img" || c.Attr("aria-label") != "Sales Chart" {
		t.Fatalf("graph canvas missing role=img / aria-label: %+v", c)
	}
	if mem := dom.FindOne(testkit.Query{Tag: "section", ID: "member"}); mem.FindOne(testkit.Query{Tag: "h2"}) != nil {
		t.Fatal("member without title must not emit empty heading")
	}
}

func TestDisableJSGracefulDegradationAcrossFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":         "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n+++\n",
		"content/_index/hero.md":        "+++\nfragment = \"hero\"\nweight = 5\n[header]\n  image = \"bg.png\"\n  parallax = 0\n+++\n",
		"content/_index/list.md":        "+++\nfragment = \"list\"\nsection = \"posts\"\nweight = 10\ncollapsible = true\n+++\n",
		"content/posts/p1.md":           "+++\ntitle = \"P1\"\n+++\nBody1\n",
		"content/_index/port.md":        "+++\nfragment = \"portfolio\"\nweight = 20\n+++\n",
		"content/_index/port/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/port/i1.md":     "+++\nweight = 10\ntitle = \"Item\"\nmodal = true\n+++\n",
		"content/_index/cookie.md":      "+++\nfragment = \"cookie\"\nweight = 30\nposition = \"static\"\n" +
			"[[buttons]]\n  text = \"Policy\"\n  url = \"/policy\"\n" +
			"[[buttons]]\n  text = \"Accept\"\n  dismiss = true\n+++\nNotice\n",
		"content/_index/pricing.md":     "+++\nfragment = \"pricing\"\nweight = 40\n+++\n",
		"content/_index/pricing/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/pricing/p1.md":  "+++\nweight = 10\ntitle = \"Plan\"\nprice = \"$5\"\nbutton_text = \"EventBtn\"\n+++\n",
		"content/_index/graph.md":       "+++\nfragment = \"graph\"\nweight = 50\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{"static/images/bg.png": testkit.PNG1x1}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	dom := testkit.ParseHTML(html)
	if dom.FindOne(testkit.Query{Tag: "button", Class: "navbar-toggler"}) != nil {
		t.Fatal("disable_js nav should omit .navbar-toggler")
	}
	if nc := dom.FindOne(testkit.Query{Tag: "div", Class: "navbar-collapse"}); nc == nil || !nc.HasClass("show") {
		t.Fatal("disable_js nav should expand .navbar-collapse.show")
	}
	if jumbo := dom.FindOne(testkit.Query{Tag: "header", ID: "hero"}).FindOne(testkit.Query{Tag: "div", Class: "jumbotron"}); !jumbo.HasClass("parallax") {
		t.Fatal("disable_js hero with parallax=0 should fall back to CSS .parallax")
	}
	if listCol := dom.FindOne(testkit.Query{Tag: "section", ID: "list"}).FindOne(testkit.Query{Tag: "div", Class: "collapse"}); listCol == nil || !listCol.HasClass("show") {
		t.Fatal("disable_js collapsible list should render .collapse.show")
	}
	if dom.FindOne(testkit.Query{Tag: "section", ID: "port"}).FindOne(testkit.Query{Class: "has-modal"}) != nil {
		t.Fatal("disable_js portfolio must suppress .has-modal")
	}
	ck := dom.FindOne(testkit.Query{Tag: "aside", ID: "cookie"})
	if ck.FindOne(testkit.Query{Tag: "button"}) != nil || ck.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/policy"}}) == nil {
		t.Fatal("disable_js cookie should keep real link and omit dead Accept button")
	}
	if dom.FindOne(testkit.Query{Tag: "section", ID: "pricing"}).FindOne(testkit.Query{Tag: "button"}) != nil {
		t.Fatal("disable_js pricing should omit dead event button")
	}
	if !strings.Contains(html, "JavaScript is required to display this chart.") {
		t.Fatal("disable_js graph should render fallback message")
	}
}
