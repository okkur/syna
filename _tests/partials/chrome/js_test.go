package chrome

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestJSPartialSynaPortalsGuardScriptAttrsAndDeduplication(t *testing.T) {
	t.Parallel()

	// Plain page without react/editor: no window.synaPortals, no syna-react, default async+defer on syna-main.js
	plainPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"PLAIN\"\n+++\nBody\n",
	})
	hasScriptText := func(node *testkit.HTMLNode, substr string) bool {
		for _, s := range node.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Text(), substr) {
				return true
			}
		}
		return false
	}

	plainHTML := testkit.ReadPublicFile(t, plainPub, "index.html")
	testkit.AssertBalancedHTML(t, plainHTML, "plain/index.html")
	plainBody := testkit.MustFindOne(t, testkit.ParseHTML(plainHTML), testkit.Query{Tag: "body"}, "plain <body>")
	if hasScriptText(plainBody, "window.synaPortals") {
		t.Fatalf("plain page should not emit window.synaPortals")
	}
	var mainScripts []*testkit.HTMLNode
	for _, s := range plainBody.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if strings.Contains(src, "syna-main") {
			mainScripts = append(mainScripts, s)
		}
		if strings.Contains(src, "syna-react") {
			t.Fatalf("plain page should not load syna-react: %s", src)
		}
	}
	if len(mainScripts) != 1 || !mainScripts[0].HasAttr("async") || !mainScripts[0].HasAttr("defer") {
		t.Fatalf("expected 1 syna-main script with async and defer, got %d", len(mainScripts))
	}

	// Rich page with react-portal + stripe: window.synaPortals before syna-react (defer, no async), async/non-defer Stripe buy-button URL
	richPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/portal.md": "+++\nfragment = \"react-portal\"\nweight = 10\ncomponent = \"counter\"\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 20\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
	})
	richHTML := testkit.ReadPublicFile(t, richPub, "index.html")
	testkit.AssertBalancedHTML(t, richHTML, "rich/index.html")
	richBody := testkit.MustFindOne(t, testkit.ParseHTML(richHTML), testkit.Query{Tag: "body"}, "rich <body>")
	portalsIdx := -1
	reactIdx := -1
	var reactScripts, stripeBuyJS []*testkit.HTMLNode
	for i, s := range richBody.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Text(), "window.synaPortals = {};") && portalsIdx < 0 {
			portalsIdx = i
		}
		src := s.Attr("src")
		if strings.Contains(src, "syna-react") {
			reactScripts = append(reactScripts, s)
			if reactIdx < 0 {
				reactIdx = i
			}
		}
		if src == "https://js.stripe.com/v3/buy-button.js" || s.Attr("data-consent-src") == "https://js.stripe.com/v3/buy-button.js" {
			stripeBuyJS = append(stripeBuyJS, s)
		}
	}
	if portalsIdx < 0 {
		t.Fatalf("rich page missing window.synaPortals = {};")
	}
	if len(reactScripts) != 1 {
		t.Fatalf("rich page syna-react script count = %d, want 1", len(reactScripts))
	}
	if !reactScripts[0].HasAttr("defer") || reactScripts[0].HasAttr("async") {
		t.Fatalf("syna-react script must have defer and no async, got attrs=%v", reactScripts[0].Attrs)
	}
	if portalsIdx >= reactIdx {
		t.Fatalf("window.synaPortals init (script %d) must precede syna-react (script %d)", portalsIdx, reactIdx)
	}
	if len(stripeBuyJS) != 1 || stripeBuyJS[0].Attr("data-consent-async") != "true" || stripeBuyJS[0].HasAttr("data-consent-defer") || stripeBuyJS[0].Attr("type") != "text/plain" {
		t.Fatalf("expected 1 gated Stripe buy-button.js script with data-consent-async=\"true\" and no defer, got %d (%+v)", len(stripeBuyJS), stripeBuyJS)
	}
}

func TestJSPartialScriptDeduplication(t *testing.T) {
	t.Parallel()

	// Dynamically discover every fragment that calls `.Add "js"` so any future
	// JS-registering fragment is guaranteed to be covered by deduplication testing.
	jsFragments := testkit.DiscoverFragmentsMatchingRegex(t, regexp.MustCompile(`\.Add\s+"js"`))
	coveredJSFragments := []string{
		"bitcoin-lightning", "carousel", "contact", "content", "editor",
		"events", "faq", "graph", "hero", "issues", "list", "nav", "portfolio",
		"pricing", "react-portal", "search", "stripe",
	}
	slices.Sort(coveredJSFragments)
	if !slices.Equal(jsFragments, coveredJSFragments) {
		t.Fatalf("JS-registering fragments changed!\ndiscovered: %v\ncovered:    %v\nAdd duplicate instances for new fragments in TestJSPartialScriptDeduplication.", jsFragments, coveredJSFragments)
	}

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/nav1.md":         "+++\nfragment = \"nav\"\nweight = 0\nsearch = true\n[asset]\n  text = \"Brand1\"\n+++\n",
		"content/_index/nav2.md":         "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"Brand2\"\n+++\n",
		"content/_index/search1.md":      "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/_index/search2.md":      "+++\nfragment = \"search\"\nweight = 11\n+++\n",
		"content/_index/portal1.md":      "+++\nfragment = \"react-portal\"\nweight = 20\ncomponent = \"counter\"\n+++\n",
		"content/_index/portal2.md":      "+++\nfragment = \"react-portal\"\nweight = 21\ncomponent = \"counter\"\n+++\n",
		"content/_index/editor1.md":      "+++\nfragment = \"editor\"\nweight = 30\n+++\n",
		"content/_index/editor2.md":      "+++\nfragment = \"editor\"\nweight = 31\n+++\n",
		"content/_index/faq1.md":         "+++\nfragment = \"faq\"\nweight = 40\n+++\n",
		"content/_index/faq1/q1.md":      "+++\ntitle = \"Q1\"\nweight = 10\n+++\nA1\n",
		"content/_index/faq2.md":         "+++\nfragment = \"faq\"\nweight = 41\n+++\n",
		"content/_index/faq2/q1.md":      "+++\ntitle = \"Q2\"\nweight = 10\n+++\nA2\n",
		"content/_index/list1.md":        "+++\nfragment = \"list\"\nweight = 50\n+++\n",
		"content/_index/list2.md":        "+++\nfragment = \"list\"\nweight = 51\n+++\n",
		"content/_index/stripe1.md":      "+++\nfragment = \"stripe\"\nweight = 60\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/_index/stripe2.md":      "+++\nfragment = \"stripe\"\nweight = 61\npublishable_key = \"pk_test_2\"\nbuy_button_id = \"buy_btn_2\"\n+++\n",
		"content/_index/stripe3.md":      "+++\nfragment = \"stripe\"\nweight = 62\npublishable_key = \"pk_test_3\"\npricing_table_id = \"prctbl_1\"\n+++\n",
		"content/_index/stripe4.md":      "+++\nfragment = \"stripe\"\nweight = 63\npublishable_key = \"pk_test_4\"\npricing_table_id = \"prctbl_2\"\n+++\n",
		"content/_index/contact1.md":     "+++\nfragment = \"contact\"\nweight = 70\npost_url = \"/send1\"\n[recaptcha]\n  sitekey = \"k1\"\n+++\n",
		"content/_index/contact2.md":     "+++\nfragment = \"contact\"\nweight = 71\npost_url = \"/send2\"\n[recaptcha]\n  sitekey = \"k2\"\n+++\n",
		"content/_index/content1.md":     "+++\nfragment = \"content\"\nweight = 80\ntitle = \"C1\"\n[sidebar]\n  sticky = true\n+++\nBody 1\n",
		"content/_index/content2.md":     "+++\nfragment = \"content\"\nweight = 81\ntitle = \"C2\"\n[sidebar]\n  sticky = true\n+++\nBody 2\n",
		"content/_index/graph1.md":       "+++\nfragment = \"graph\"\nweight = 90\n+++\n",
		"content/_index/graph2.md":       "+++\nfragment = \"graph\"\nweight = 91\n+++\n",
		"content/_index/hero1.md":        "+++\nfragment = \"hero\"\nweight = 100\ntitle = \"H1\"\nparticles = true\n+++\n",
		"content/_index/hero2.md":        "+++\nfragment = \"hero\"\nweight = 101\ntitle = \"H2\"\nparticles = true\n+++\n",
		"content/_index/portfolio1.md":   "+++\nfragment = \"portfolio\"\nweight = 110\n+++\n",
		"content/_index/portfolio1/p.md": "+++\ntitle = \"P1\"\nweight = 10\n+++\n",
		"content/_index/portfolio2.md":   "+++\nfragment = \"portfolio\"\nweight = 111\n+++\n",
		"content/_index/portfolio2/p.md": "+++\ntitle = \"P2\"\nweight = 10\n+++\n",
		"content/_index/pricing1.md":     "+++\nfragment = \"pricing\"\nweight = 120\n+++\n",
		"content/_index/pricing1/p.md":   "+++\ntitle = \"Plan1\"\nprice = \"$10\"\nweight = 10\n+++\n",
		"content/_index/pricing2.md":     "+++\nfragment = \"pricing\"\nweight = 121\n+++\n",
		"content/_index/pricing2/p.md":   "+++\ntitle = \"Plan2\"\nprice = \"$20\"\nweight = 10\n+++\n",
		"content/_index/ln_dyn.md":       "+++\nfragment = \"bitcoin-lightning\"\nweight = 130\naddress = \"tips@example.test\"\n+++\n",
		"content/_index/ln_dyn2.md":      "+++\nfragment = \"bitcoin-lightning\"\nweight = 131\naddress = \"tips2@example.test\"\n+++\n",
		"content/_index/carousel1.md":    "+++\nfragment = \"carousel\"\nweight = 140\n+++\n",
		"content/_index/carousel1/s1.md": "+++\ntitle = \"S1\"\nweight = 10\n+++\n",
		"content/_index/carousel2.md":    "+++\nfragment = \"carousel\"\nweight = 141\n+++\n",
		"content/_index/carousel2/s1.md": "+++\ntitle = \"S2\"\nweight = 10\n+++\n",
		"content/_index/events1.md":      "+++\nfragment = \"events\"\nweight = 160\nuser = \"octocat\"\nprepopulate = false\n+++\n",
		"content/_index/events2.md":      "+++\nfragment = \"events\"\nweight = 161\nuser = \"octocat\"\nprepopulate = false\n+++\n",
		"content/_index/issues1.md":      "+++\nfragment = \"issues\"\nweight = 162\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
		"content/_index/issues2.md":      "+++\nfragment = \"issues\"\nweight = 163\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
	})

	body := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html")), testkit.Query{Tag: "body"}, "dedup <body>")
	counts := map[string]int{
		"syna-main":                                 0,
		"syna-react":                                0,
		"syna-editor":                               0,
		"syna-stripe":                               0,
		"https://js.stripe.com/v3/buy-button.js":    0,
		"https://js.stripe.com/v3/pricing-table.js": 0,
		"syna-search":                               0,
		"syna-collapse":                             0,
		"syna-contact":                              0,
		"https://www.google.com/recaptcha/api.js":   0,
		"syna-content":                              0,
		"syna-graph":                                0,
		"syna-hero":                                 0,
		"syna-portfolio":                            0,
		"syna-pricing":                              0,
		"syna-bitcoin-lightning":                    0,
		"syna-carousel":                             0,
		"syna-events":                               0,
		"syna-issues":                               0,
	}
	seenSrc := make(map[string]int)
	var srcs []string
	for _, s := range body.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if src == "" {
			src = s.Attr("data-consent-src")
		}
		if src == "" {
			continue
		}
		srcs = append(srcs, src)
		seenSrc[src]++
		if seenSrc[src] > 1 {
			t.Fatalf("duplicate script src %q in %v", src, srcs)
		}
		for key := range counts {
			if src == key || strings.Contains(src, key) {
				counts[key]++
			}
		}
	}
	for key, got := range counts {
		if got != 1 {
			t.Fatalf("script %q count = %d, want 1 (all srcs: %v)", key, got, srcs)
		}
	}

	// Verify BOLT12-only page with 2 BOLT12 fragments loads syna-bitcoin-lightning-bolt12 once and NOT the full bundle.
	bolt12Pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Bolt12\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/ln1.md":   "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
		"content/_index/ln2.md":   "+++\nfragment = \"bitcoin-lightning\"\nweight = 20\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
	})
	bolt12Body := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, bolt12Pub, "index.html")), testkit.Query{Tag: "body"}, "bolt12 <body>")
	reBolt12 := regexp.MustCompile(`^/scripts/syna-bitcoin-lightning-bolt12\.[0-9a-f]{64}\.js$`)
	reFullLN := regexp.MustCompile(`^/scripts/syna-bitcoin-lightning\.[0-9a-f]{64}\.js$`)
	var bolt12Count, fullLNCount int
	var bolt12Srcs []string
	for _, s := range bolt12Body.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if src == "" {
			continue
		}
		bolt12Srcs = append(bolt12Srcs, src)
		if reBolt12.MatchString(src) {
			bolt12Count++
		}
		if reFullLN.MatchString(src) {
			fullLNCount++
		}
	}
	if bolt12Count != 1 || fullLNCount != 0 {
		t.Fatalf("BOLT12-only page: bolt12=%d full=%d, want 1 and 0 (srcs=%v)", bolt12Count, fullLNCount, bolt12Srcs)
	}
}

func TestSectionListLayoutLoadsFragmentJS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/content.md":      "+++\nfragment = \"content\"\nweight = 10\n+++\nHome\n",
		"content/docs/_index.md":         "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/docs/_index/hero.md":    "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Docs Hero\"\nparticles = true\n+++\n",
		"content/docs/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 20\npost_url = \"/send\"\n+++\n",
	})

	body := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/index.html")), testkit.Query{Tag: "body"}, "docs <body>")
	var srcs []string
	for _, s := range body.FindAll(testkit.Query{Tag: "script"}) {
		if src := s.Attr("src"); src != "" {
			srcs = append(srcs, src)
		}
	}
	for _, want := range []string{"syna-main", "syna-hero", "syna-contact"} {
		found := false
		for _, src := range srcs {
			if strings.Contains(src, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("docs/index.html missing script %q (got %v)", want, srcs)
		}
	}
}

func TestDisableJSSiteAndPageOption(t *testing.T) {
	t.Parallel()

	siteFiles := map[string]string{
		"static/scripts/app.js":            "console.log('static');\n",
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":            "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_index/hero.md":           "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HERO\"\nparticles = true\n+++\n",
		"content/_index/search.md":         "+++\nfragment = \"search\"\nweight = 20\n+++\n",
		"content/_index/pricing.md":        "+++\nfragment = \"pricing\"\nweight = 30\n+++\n",
		"content/_index/pricing/p1.md":     "+++\ntitle = \"Plan\"\nprice = \"$9\"\nweight = 10\n+++\n",
		"content/_index/graph.md":          "+++\nfragment = \"graph\"\nweight = 40\n+++\n",
		"content/_index/graph/config.json": `{"type":"bar","data":{"labels":["A"],"datasets":[{"data":[1]}]}}`,
		"content/_index/editor.md":         "+++\nfragment = \"editor\"\nweight = 50\n+++\n",
		"content/_index/editor/ui.json":    `{}`,
		"content/_index/editor/schema.json": `{"type":"object"}`,
		"content/_index/portal.md":         "+++\nfragment = \"react-portal\"\nweight = 60\ncomponent = \"counter\"\n+++\n",
		"content/_index/stripe.md":         "+++\nfragment = \"stripe\"\nweight = 70\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/_index/contact.md":        "+++\nfragment = \"contact\"\nweight = 72\npost_url = \"/send\"\n+++\n",
		"content/_index/content_sticky.md": "+++\nfragment = \"content\"\nweight = 73\ntitle = \"Sticky\"\n[sidebar]\n  sticky = true\n+++\nBody\n",
		"content/_index/list_col.md":       "+++\nfragment = \"list\"\nweight = 74\ncollapsible = true\n+++\n",
		"content/_index/faq.md":            "+++\nfragment = \"faq\"\nweight = 75\n+++\n",
		"content/_index/faq/q1.md":         "+++\ntitle = \"Q1\"\nweight = 10\n+++\nA1\n",
		"content/_index/portfolio.md":      "+++\nfragment = \"portfolio\"\nweight = 76\n+++\n",
		"content/_index/portfolio/p1.md":   "+++\ntitle = \"P1\"\nweight = 10\n+++\n",
		"content/_index/ln.md":             "+++\nfragment = \"bitcoin-lightning\"\nweight = 77\naddress = \"tips@example.test\"\n+++\n",
		"content/_index/carousel.md":       "+++\nfragment = \"carousel\"\nweight = 78\n+++\n",
		"content/_index/carousel/s1.md":    "+++\ntitle = \"S1\"\nweight = 10\n+++\n",
		"content/_index/events.md":         "+++\nfragment = \"events\"\nweight = 79\nuser = \"octocat\"\nprepopulate = false\n+++\n",
		"content/_index/issues.md":         "+++\nfragment = \"issues\"\nweight = 79\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n",
		"content/_index/tbl.md":            "+++\nfragment = \"table\"\nweight = 80\n[header]\n  [[header.values]]\n    text = \"Col\"\n+++\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 90\n" +
			"[[config]]\n  type = \"js\"\n  resource = \"scripts/app.js\"\n" +
			"[[config]]\n  type = \"js\"\n  block = false\n  html = \"<script>window.__BODY=1;</script>\"\n" +
			"[[config]]\n  type = \"css\"\n  block = false\n  html = \"<style>.keep-me{color:red}</style>\"\n" +
			"+++\n",
	}

	extraCfg := "\n[services.googleAnalytics]\n  id = \"G-TEST1234\"\n[params]\n  disable_js = true\n  debug = true\n[params.analytics.matomo]\n  url = \"https://matomo.example.test\"\n  id = \"1\"\n"
	sitePub := testkit.BuildSite(t, siteFiles, testkit.WithExtraConfig(extraCfg))
	for _, rel := range []string{"index.html", "404.html"} {
		docHTML := testkit.ReadPublicFile(t, sitePub, rel)
		testkit.AssertBalancedHTML(t, docHTML, "disable_js/site/"+rel)
		docDOM := testkit.ParseHTML(docHTML)
		for _, s := range docDOM.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("type") != "application/ld+json" {
				t.Fatalf("site disable_js=true %s unexpectedly emitted <script>: attrs=%v text=%q", rel, s.Attrs, s.Text())
			}
		}
		if docDOM.FindOne(testkit.Query{ID: "syna-react-root"}) != nil {
			t.Fatalf("site disable_js=true %s unexpectedly emitted #syna-react-root", rel)
		}
	}
	siteHTML := testkit.ReadPublicFile(t, sitePub, "index.html")
	siteDOM := testkit.ParseHTML(siteHTML)
	if !strings.Contains(siteHTML, ".keep-me{color:red}") {
		t.Fatal("disable_js=true should still emit config CSS <style>")
	}
	if len(siteDOM.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}})) == 0 {
		t.Fatal("disable_js=true should still emit theme stylesheets")
	}
	for _, href := range headFragmentCSSHrefs(t, sitePub, "index.html") {
		if strings.Contains(href, "/styles/syna/search") || strings.Contains(href, "/styles/syna/modal") {
			t.Fatalf("site disable_js=true must suppress JS-only CSS, got %q", href)
		}
	}

	// Per-page disable_js = true leaves other pages untouched
	pageFiles := map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHome\n",
		"content/clean/index.md":    "+++\ntitle = \"Clean\"\ndisable_js = true\n+++\n",
		"content/clean/content.md":  "+++\nfragment = \"content\"\nweight = 10\n+++\nClean\n",
	}
	pagePub := testkit.BuildSite(t, pageFiles)
	cleanDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pagePub, "clean/index.html"))
	for _, s := range cleanDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("clean/index.html with disable_js=true unexpectedly emitted <script>: attrs=%v", s.Attrs)
		}
	}
	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pagePub, "index.html"))
	var foundHeadJS, foundMainJS bool
	for _, s := range homeDOM.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") == "application/ld+json" {
			continue
		}
		src := s.Attr("src")
		if strings.Contains(src, "syna-head") {
			foundHeadJS = true
		}
		if strings.Contains(src, "syna-main") {
			foundMainJS = true
		}
	}
	if !foundHeadJS || !foundMainJS {
		t.Fatalf("index.html without disable_js must emit both syna-head (%v) and syna-main (%v)", foundHeadJS, foundMainJS)
	}
}

func TestJSBuildProductionMinifyAndNodeEnv(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":               testkit.BaseConfig("", ""),
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/react.md": "+++\nfragment = \"react-portal\"\nweight = 10\ncomponent = \"counter\"\n+++\n",
	}, nil)

	pub := filepath.Join(t.TempDir(), "public")
	if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
		Args:     []string{"--minify", "--destination", pub},
		ExtraEnv: map[string]string{"PATH": ""},
	}); err != nil {
		t.Fatalf("production hugo build failed: %v\n%s", err, out)
	}

	reMain := regexp.MustCompile(`^/scripts/syna-main\.[0-9a-f]{64}\.js$`)
	reReact := regexp.MustCompile(`^/scripts/syna-react\.[0-9a-f]{64}\.js$`)
	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	var foundMain bool
	var reactSrc string
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if reMain.MatchString(src) {
			foundMain = true
		}
		if reReact.MatchString(src) {
			reactSrc = src
		}
	}
	if !foundMain {
		t.Fatal("missing fingerprinted production syna-main.<sha256>.js script")
	}
	if reactSrc == "" {
		t.Fatal("missing fingerprinted production syna-react.<sha256>.js script")
	}
	reactJS := testkit.ReadPublicFile(t, pub, strings.TrimPrefix(reactSrc, "/"))
	if strings.Contains(reactJS, "process.env.NODE_ENV") {
		t.Fatal("production syna-react bundle still contains process.env.NODE_ENV")
	}
}

func TestJSHelperEscapesExternalURLAndHandlesMissingSource(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"layouts/index.html": `{{ .Store.Set "js" (slice (dict "url" "https://cdn.example.org/x.js?a=1&b=\"2" "name" "ext") (dict "file" "syna-does-not-exist.js" "name" "missing")) }}{{ partial "js.html" . }}`,
		"content/_index.md":  "+++\ntitle = \"Home\"\n+++\n",
	}

	// Demo mode warns/skips missing script source and escapes external URL.
	pub := testkit.BuildSite(t, files, testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}))
	got := testkit.ReadPublicFile(t, pub, "index.html")
	if !strings.Contains(got, `src="https://cdn.example.org/x.js?a=1&amp;b=%222"`) {
		t.Fatalf("expected HTML/URL-escaped external script src, got:\n%s", got)
	}
	dom := testkit.ParseHTML(got)
	scripts := dom.FindAll(testkit.Query{Tag: "script"})
	if len(scripts) != 1 || scripts[0].Attr("src") != `https://cdn.example.org/x.js?a=1&b=%222` {
		t.Fatalf("expected exactly 1 parsed <script> with escaped external src, got %d (%+v)", len(scripts), scripts)
	}
	if strings.Contains(got, "syna-does-not-exist") {
		t.Fatalf("missing script source must not emit <script>:\n%s", got)
	}

	// Strict (non-demo) mode fails build with informative error for missing script source.
	errOut := testkit.BuildSiteExpectError(t, files)
	if !strings.Contains(errOut, `Script source for "syna-does-not-exist.js" not found in assets/js/`) {
		t.Fatalf("expected strict-mode missing script error, got:\n%s", errOut)
	}
}
