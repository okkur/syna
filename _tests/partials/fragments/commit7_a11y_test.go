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
	testkit.AssertBalancedHTML(t, html, "commit7-a11y/index.html")
	dom := testkit.ParseHTML(html)
	if body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}); body.Attr("data-i18n-modal-close") != "Close" {
		t.Fatalf("body data-i18n-modal-close = %q, want Close", body.Attr("data-i18n-modal-close"))
	}
	if ifr := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "embed"}).FindOne(testkit.Query{Tag: "iframe"}); ifr == nil || ifr.Attr("title") != "Embedded content" {
		t.Fatalf("embed iframe title = %+v, want Embedded content", ifr)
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
	tblSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "tbl"})
	if thCol := tblSec.FindOne(testkit.Query{Tag: "thead"}).FindOne(testkit.Query{Tag: "th"}); thCol == nil || thCol.Attr("scope") != "col" {
		t.Fatalf("table helper missing thead th scope=col: %+v", thCol)
	}
	if thRow := tblSec.FindOne(testkit.Query{Tag: "tbody"}).FindOne(testkit.Query{Tag: "th"}); thRow == nil || thRow.Attr("scope") != "row" {
		t.Fatalf("table helper missing tbody th scope=row: %+v", thRow)
	}
	if star := dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://example.org/star"}}); star == nil || star.Attr("aria-label") != "Star" {
		t.Fatalf("FA6 modifier skiplist failed for fa-star fa-solid: %+v", star)
	}
	if c := dom.FindOne(testkit.Query{Tag: "canvas"}); c == nil || c.Attr("role") != "img" || c.Attr("aria-label") != "Sales Chart" {
		t.Fatalf("graph canvas missing role=img / aria-label: %+v", c)
	}
	if mem := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "member"}); mem.FindOne(testkit.Query{Tag: "h2"}) != nil {
		t.Fatal("member without title must not emit empty heading")
	}
}

func TestDisableJSGracefulDegradationAcrossFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":         "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n+++\n",
		"content/_index/hero.md":        "+++\nfragment = \"hero\"\nweight = 5\n[background_asset]\n  image = \"bg.png\"\n  parallax = 0\n+++\n",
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
	testkit.AssertBalancedHTML(t, html, "disable-js/index.html")
	dom := testkit.ParseHTML(html)
	nav := testkit.MustFindOne(t, dom, testkit.Query{Tag: "nav", ID: "nav"})
	if nav.FindOne(testkit.Query{Tag: "button", Class: "navbar-toggler"}) != nil {
		t.Fatal("disable_js nav should omit .navbar-toggler")
	}
	if nc := nav.FindOne(testkit.Query{Tag: "div", Class: "navbar-collapse"}); nc == nil || !nc.HasClass("show") {
		t.Fatal("disable_js nav should expand .navbar-collapse.show")
	}
	if jumbo := testkit.MustFindOne(t, dom, testkit.Query{Tag: "header", ID: "hero"}).FindOne(testkit.Query{Tag: "div", Class: "jumbotron"}); jumbo == nil || !jumbo.HasClass("parallax") {
		t.Fatal("disable_js hero with parallax=0 should fall back to CSS .parallax")
	}
	if listCol := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "list"}).FindOne(testkit.Query{Tag: "div", Class: "collapse"}); listCol == nil || !listCol.HasClass("show") {
		t.Fatal("disable_js collapsible list should render .collapse.show")
	}
	if testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "port"}).FindOne(testkit.Query{Class: "has-modal"}) != nil {
		t.Fatal("disable_js portfolio must suppress .has-modal")
	}
	ck := testkit.MustFindOne(t, dom, testkit.Query{Tag: "aside", ID: "cookie"})
	if ck.FindOne(testkit.Query{Tag: "button"}) != nil || ck.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/policy"}}) == nil {
		t.Fatal("disable_js cookie should keep real link and omit dead Accept button")
	}
	if testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "pricing"}).FindOne(testkit.Query{Tag: "button"}) != nil {
		t.Fatal("disable_js pricing should omit dead event button")
	}
	if graphSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "graph"}); !strings.Contains(graphSec.Text(), "JavaScript is required to display this chart.") {
		t.Fatal("disable_js graph should render fallback message inside #graph")
	}
}

func TestCrossFragmentHTML5AriaIDsAltAndShortcodeFixes(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":         "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[[prepend]]\n  name = \"NoURL\"\n  url = \"\"\n+++\n",
		"content/_index/item.md":        "+++\nfragment = \"item\"\nweight = 5\ntitle = \"Item\"\npre = \"Para 1\\n\\nPara 2 <span id=\\\"dup-pre\\\">X</span>\"\npost = \"Post 1\\n\\nPost 2 <span id=\\\"dup-post\\\">P</span>\"\n[[buttons]]\n  text = \"\"\n  url = \"https://example.org/empty\"\n+++\nBody\n",
		"content/_index/item2.md":       "+++\nfragment = \"item\"\nweight = 6\ntitle = \"Item2\"\nalign = \"left evil\\\"onclick=1\"\npre = \"<span id=\\\"dup-pre\\\">Y</span>\"\npost = \"<span id=\\\"dup-post\\\">Q</span>\"\n+++\nBody2\n",
		"content/_index/body.md":        "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Doc\"\ntitle_align = \"left bad\\\"onclick=x\"\n+++\n" +
			"{{< hide-on-mobile >}}\nFirst para\n\nSecond para\n{{< /hide-on-mobile >}}\n\n" +
			"{{< button text=\"RefBtn\" url_ref=\"target\" />}}\n\n" +
			"{{< icon icon=\"fas fa-link\" title=\"RefIcon\" url_ref=\"target\" >}}\n\n" +
			"## name-contact\n\n## ln-form-ln\n",
		"content/_index/pricing.md":     "+++\nfragment = \"pricing\"\nweight = 15\n+++\n",
		"content/_index/pricing/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/pricing/p1.md":  "+++\nweight = 10\ntitle = \"Plan\"\nprice = \"$5\"\nbutton_text = \"\"\nbutton_url = \"https://example.org/buy\"\n[[features]]\n  text = \"Feat A\\n\\nFeat B\"\n+++\n",
		"content/_index/member.md":      "+++\nfragment = \"member\"\nweight = 20\n+++\n",
		"content/_index/member/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/member/m1.md":   "+++\nweight = 10\ntitle = \"Alice\"\n[asset]\n  image = \"sample.png\"\n  text = \"Portrait of Alice\"\n+++\n",
		"content/_index/list.md":        "+++\nfragment = \"list\"\nweight = 25\nsection = \"posts\"\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"Post\"\n[asset]\n  image = \"sample.png\"\n  text = \"Cover alt\"\n+++\n<h2 id=\"search-result-template-search\">Heading</h2>\n",
		"content/posts/p2/index.md":     "+++\ntitle = \"Bundle Post\"\n+++\n",
		"content/posts/p2/content.md":   "+++\nfragment = \"content\"\nweight = 10\n+++\n<h2 id=\"search-empty-template-search\">Bundle Heading</h2>\n",
		"content/_index/contact.md":     "+++\nfragment = \"contact\"\nweight = 30\n[fields.name]\n  error = \"Required\"\n[fields.email]\n  error = \"Required\"\n[fields.phone]\n  error = \"Required\"\n[fields.message]\n  error = \"Required\"\n+++\n",
		"content/_index/ln.md":          "+++\nfragment = \"bitcoin-lightning\"\nweight = 35\naddress = \"satoshi@example.test\"\n+++\n",
		"content/_index/search.md":      "+++\nfragment = \"search\"\nweight = 40\n+++\n",
		"content/target.md":             "+++\ntitle = \"Target Page\"\n+++\nHi\n",
	}, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"), testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "commit7-cross-frag/index.html")
	dom := testkit.ParseHTML(html)

	// Zero duplicate IDs across entire rendered page (including item pre/post, contact, ln, search)
	seenIDs := map[string]string{}
	for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
		id := el.ID()
		if prev, dup := seenIDs[id]; dup {
			t.Fatalf("duplicate HTML id %q on <%s> and <%s>", id, prev, el.Tag)
		}
		seenIDs[id] = el.Tag
	}

	// nav empty prepend URL renders disabled span instead of <a href="">
	if dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": ""}}) != nil {
		t.Fatal("must not emit empty <a href=\"\">")
	}

	// item pre/post use div.mb-0 (no nested <p>), and empty button gets aria-label
	itemSec := dom.FindOne(testkit.Query{Tag: "section", ID: "item"})
	if itemSec.FindOne(testkit.Query{Tag: "p", Class: "mb-0"}) != nil {
		t.Fatal("item pre/post must use <div class=\"mb-0\"> instead of <p class=\"mb-0\">")
	}
	if emptyBtn := itemSec.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://example.org/empty"}}); emptyBtn == nil || emptyBtn.Attr("aria-label") == "" {
		t.Fatalf("empty item button missing aria-label: %+v", emptyBtn)
	}
	if strings.Contains(html, "onclick=1") {
		t.Fatal("item align attribute injection leaked into HTML")
	}

	// title_align injection rejected -> defaults to text-center
	docSec := dom.FindOne(testkit.Query{Tag: "section", ID: "body"})
	if strings.Contains(html, "onclick=x") {
		t.Fatal("title_align attribute injection leaked into HTML")
	}
	if docSec.FindOne(testkit.Query{Tag: "div", Class: "hide-on-mobile"}) == nil {
		t.Fatal("block content inside hide-on-mobile should emit <div class=\"hide-on-mobile\">")
	}
	if btn := docSec.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/target/"}}); btn == nil {
		t.Fatal("button/icon shortcode url_ref should resolve to /target/")
	}

	// pricing multi-paragraph feature uses div.feature-item; empty button gets aria-label
	priceSec := dom.FindOne(testkit.Query{Tag: "section", ID: "pricing"})
	if priceSec.FindOne(testkit.Query{Tag: "div", Class: "feature-item"}) == nil {
		t.Fatal("pricing multi-paragraph feature should emit <div class=\"feature-item\">")
	}
	if buyBtn := priceSec.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://example.org/buy"}}); buyBtn == nil || buyBtn.Attr("aria-label") != "Plan" {
		t.Fatalf("empty pricing button missing aria-label=Plan: %+v", buyBtn)
	}

	// member & list prioritize [asset] text for alt
	if img := dom.FindOne(testkit.Query{Tag: "section", ID: "member"}).FindOne(testkit.Query{Tag: "img"}); img == nil || img.Attr("alt") != "Portrait of Alice" {
		t.Fatalf("member image alt should prioritize asset.text, got %+v", img)
	}
	if img := dom.FindOne(testkit.Query{Tag: "section", ID: "list"}).FindOne(testkit.Query{Tag: "img"}); img == nil || img.Attr("alt") != "Cover alt" {
		t.Fatalf("list image alt should prioritize asset.text, got %+v", img)
	}

	// nav search template emits role="option"
	if !strings.Contains(html, `role="option" aria-disabled="true" class="p-2"`) || !strings.Contains(html, `role="option" class="result ignore-color-change"`) {
		t.Fatal("nav listbox search template missing role=\"option\"")
	}
	// heading ID collision disambiguated for contact and bitcoin-lightning
	if dom.FindOne(testkit.Query{Tag: "input", ID: "name-contact"}) != nil {
		t.Fatal("expected contact input ID to disambiguate when heading ## name-contact exists")
	}
	if dom.FindOne(testkit.Query{Tag: "form", ID: "ln-form-ln"}) != nil {
		t.Fatal("expected bitcoin-lightning form ID to disambiguate when heading ## ln-form-ln exists")
	}
}

func TestPlainTextAttributesStripMarkdown(t *testing.T) {
	t.Parallel()

	mdLabel := "**Bold** [Link](https://example.test)"
	want := "Bold Link"
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/auth.md":        "+++\nfragment = \"author\"\nweight = 10\nname = \"" + mdLabel + "\"\n[asset]\n  image = \"s.png\"\n+++\n",
		"content/_index/items.md":       "+++\nfragment = \"items\"\nweight = 20\n+++\n",
		"content/_index/items/i1.md":    "+++\nweight = 10\ntitle = \"" + mdLabel + "\"\n[asset]\n  image = \"s.png\"\n+++\n",
		"content/_index/items/i2.md":    "+++\nweight = 20\ntitle = \"" + mdLabel + "\"\n[asset]\n  icon = \"fas fa-star\"\n+++\n",
		"content/_index/list.md":        "+++\nfragment = \"list\"\nweight = 30\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"" + mdLabel + "\"\n[asset]\n  image = \"s.png\"\n+++\nBody\n",
		"content/_index/stats.md":       "+++\nfragment = \"stats\"\nweight = 40\n[[metrics]]\n  label = \"" + mdLabel + "\"\n  url = \"/go\"\n+++\n",
		"content/_index/graph.md":       "+++\nfragment = \"graph\"\nweight = 50\naria_label = \"" + mdLabel + "\"\n+++\n",
		"content/_index/embed.md":       "+++\nfragment = \"embed\"\nweight = 60\ntitle = \"" + mdLabel + "\"\nmedia_source = \"https://example.test/e\"\n+++\n",
		"content/_index/cookie.md":      "+++\nfragment = \"cookie\"\nweight = 70\nposition = \"static\"\ntitle = \"" + mdLabel + "\"\n[[buttons]]\n  text = \"\"\n  title = \"" + mdLabel + "\"\n  url = \"/policy\"\n+++\n",
		"content/_index/pricing.md":     "+++\nfragment = \"pricing\"\nweight = 80\n+++\n",
		"content/_index/pricing/p1.md":  "+++\nweight = 10\ntitle = \"" + mdLabel + "\"\nprice = \"$5\"\nbutton_text = \"\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{"static/images/s.png": testkit.PNG1x1}))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	checks := []struct {
		name string
		el   *testkit.HTMLNode
		attr string
		want string
	}{
		{"author img", dom.FindOne(testkit.Query{Tag: "section", ID: "auth"}).FindOne(testkit.Query{Tag: "img"}), "alt", want},
		{"items img", dom.FindOne(testkit.Query{Tag: "section", ID: "items"}).FindOne(testkit.Query{Tag: "img"}), "alt", want},
		{"items icon", dom.FindOne(testkit.Query{Tag: "section", ID: "items"}).FindOne(testkit.Query{Tag: "span", Class: "fa-stack"}), "title", want},
		{"list img", dom.FindOne(testkit.Query{Tag: "section", ID: "list"}).FindOne(testkit.Query{Tag: "img"}), "alt", want},
		{"list toggle", dom.FindOne(testkit.Query{Tag: "section", ID: "list"}).FindOne(testkit.Query{Tag: "button", Class: "collapse-toggle"}), "aria-label", "Toggle " + want},
		{"stats link", dom.FindOne(testkit.Query{Tag: "section", ID: "stats"}).FindOne(testkit.Query{Tag: "a", Class: "syna-stat__link"}), "aria-label", want},
		{"graph canvas", dom.FindOne(testkit.Query{Tag: "canvas"}), "aria-label", want},
		{"embed iframe", dom.FindOne(testkit.Query{Tag: "iframe"}), "title", want},
		{"cookie aside", dom.FindOne(testkit.Query{Tag: "aside", ID: "cookie"}), "aria-label", want},
		{"cookie btn", dom.FindOne(testkit.Query{Tag: "aside", ID: "cookie"}).FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/policy"}}), "aria-label", want},
		{"pricing btn", dom.FindOne(testkit.Query{Tag: "section", ID: "pricing"}).FindOne(testkit.Query{Tag: "button", Class: "btn"}), "aria-label", want},
	}
	for _, c := range checks {
		if c.el == nil || c.el.Attr(c.attr) != c.want {
			got := "<nil>"
			if c.el != nil {
				got = c.el.Attr(c.attr)
			}
			t.Errorf("%s %s = %q, want %q", c.name, c.attr, got, c.want)
		}
	}
}
