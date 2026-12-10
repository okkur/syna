package chrome

import (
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

	plainBody := testkit.ParseHTML(testkit.ReadPublicFile(t, plainPub, "index.html")).FindOne(testkit.Query{Tag: "body"})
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

	// Rich page with react-portal + stripe: window.synaPortals, syna-react, non-async/non-defer Stripe v3 URL
	richPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/portal.md": "+++\nfragment = \"react-portal\"\nweight = 10\ncomponent = \"counter\"\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 20\npost_url = \"/charge\"\n" +
			"stripe_token = \"pk_test_1\"\nproduct = \"W\"\n" +
			"[[prices]]\n  text = \"10$\"\n  currency = \"usd\"\n+++\n",
	})
	richBody := testkit.ParseHTML(testkit.ReadPublicFile(t, richPub, "index.html")).FindOne(testkit.Query{Tag: "body"})
	if !hasScriptText(richBody, "window.synaPortals = {};") {
		t.Fatalf("rich page missing window.synaPortals = {};")
	}
	reactCount := 0
	var stripeV3 []*testkit.HTMLNode
	for _, s := range richBody.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if strings.Contains(src, "syna-react") {
			reactCount++
		}
		if src == "https://js.stripe.com/v3/" {
			stripeV3 = append(stripeV3, s)
		}
	}
	if reactCount != 1 {
		t.Fatalf("rich page syna-react script count = %d, want 1", reactCount)
	}
	if len(stripeV3) != 1 || stripeV3[0].HasAttr("async") || stripeV3[0].HasAttr("defer") {
		t.Fatalf("expected 1 Stripe v3 script without async/defer, got %d", len(stripeV3))
	}
}

func TestJSPartialScriptDeduplication(t *testing.T) {
	t.Parallel()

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
		"content/_index/stripe1.md":      "+++\nfragment = \"stripe\"\nweight = 60\npost_url = \"/charge1\"\nstripe_token = \"pk_test_1\"\nproduct = \"W1\"\n[[prices]]\n  text = \"10$\"\n  currency = \"usd\"\n+++\n",
		"content/_index/stripe2.md":      "+++\nfragment = \"stripe\"\nweight = 61\npost_url = \"/charge2\"\nstripe_token = \"pk_test_2\"\nproduct = \"W2\"\n[[prices]]\n  text = \"20$\"\n  currency = \"usd\"\n+++\n",
		"content/_index/contact1.md":     "+++\nfragment = \"contact\"\nweight = 70\npost_url = \"/send1\"\n[recaptcha]\n  sitekey = \"k1\"\n+++\n",
		"content/_index/contact2.md":     "+++\nfragment = \"contact\"\nweight = 71\npost_url = \"/send2\"\n[recaptcha]\n  sitekey = \"k2\"\n+++\n",
		"content/_index/content1.md":     "+++\nfragment = \"content\"\nweight = 80\ntitle = \"C1\"\n+++\nBody 1\n",
		"content/_index/content2.md":     "+++\nfragment = \"content\"\nweight = 81\ntitle = \"C2\"\n+++\nBody 2\n",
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
	})

	body := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html")).FindOne(testkit.Query{Tag: "body"})
	counts := map[string]int{
		"syna-main":      0,
		"syna-react":     0,
		"syna-editor":    0,
		"syna-stripe":    0,
		"https://js.stripe.com/v3/":                 0,
		"syna-search":                               0,
		"syna-collapse":                             0,
		"syna-contact":                              0,
		"https://www.google.com/recaptcha/api.js":   0,
		"syna-content":                              0,
		"syna-graph":                                0,
		"syna-hero":                                 0,
		"syna-portfolio":                            0,
		"syna-pricing":                              0,
	}
	var srcs []string
	for _, s := range body.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if src == "" {
			continue
		}
		srcs = append(srcs, src)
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
}

func TestSectionListLayoutLoadsFragmentJS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/content.md":     "+++\nfragment = \"content\"\nweight = 10\n+++\nHome\n",
		"content/docs/_index.md":        "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/docs/_index/hero.md":   "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Docs Hero\"\nparticles = true\n+++\n",
		"content/docs/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 20\npost_url = \"/send\"\n+++\n",
	})

	body := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/index.html")).FindOne(testkit.Query{Tag: "body"})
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
