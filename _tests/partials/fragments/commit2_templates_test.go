package fragments

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCommit2TemplateGuardsAndConditionalAssets(t *testing.T) {
	t.Parallel()

	t.Run("raw html icon and css stay in head by default", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nBody\n",
			"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
				"[[config]]\n  type = \"icon\"\n  html = \"<link rel=\\\"icon\\\" href=\\\"/raw.ico\\\">\"\n" +
				"[[config]]\n  type = \"css\"\n  html = \"<style>.raw-head{color:green}</style>\"\n" +
				"+++\n",
		})
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
		head, body := dom.FindOne(testkit.Query{Tag: "head"}), dom.FindOne(testkit.Query{Tag: "body"})
		if !strings.Contains(head.Text(), ".raw-head") && !func() bool {
			for _, s := range head.FindAll(testkit.Query{Tag: "style"}) {
				if strings.Contains(s.Text(), ".raw-head") {
					return true
				}
			}
			return false
		}() {
			t.Fatal("expected raw html type=css without block in <head>")
		}
		for _, s := range body.FindAll(testkit.Query{Tag: "style"}) {
			if strings.Contains(s.Text(), ".raw-head") {
				t.Fatal("raw html type=css without block must not leak into <body>")
			}
		}
		hasRawIcon := func(n *testkit.HTMLNode) bool {
			for _, l := range n.FindAll(testkit.Query{Tag: "link"}) {
				if l.Attr("rel") == "icon" && l.Attr("href") == "/raw.ico" {
					return true
				}
			}
			return false
		}
		if !hasRawIcon(head) || hasRawIcon(body) {
			t.Fatal("raw html type=icon must appear only in <head>")
		}
	})

	t.Run("non-fa legacy scss warns even when fontawesome disabled", func(t *testing.T) {
		t.Parallel()
		siteDir := testkit.NewSiteDir(t)
		testkit.WriteSiteFiles(t, siteDir, map[string]string{
			"hugo.toml":                 testkit.BaseConfig("", "") + "\n[params.fontawesome]\n  disabled = true\n",
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nBody\n",
			"assets/styles/custom.scss": ".legacy { color: red; }\n",
		}, nil)
		out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
			ExpectedWarnings: []*regexp.Regexp{regexp.MustCompile(`Legacy SCSS files`)},
			ExtraEnv:         map[string]string{"PATH": ""},
		})
		if err != nil {
			t.Fatalf("unexpected build error: %v\n%s", err, out)
		}
		if !strings.Contains(out, "syna-legacy-scss") || !strings.Contains(out, "styles/custom.scss") {
			t.Fatalf("expected syna-legacy-scss warning, got:\n%s", out)
		}
	})

	t.Run("default-lang suffix stripped on secondary locale fallthrough", func(t *testing.T) {
		t.Parallel()
		cfg := `
defaultContentLanguage = "en"
[languages.en]
  weight = 1
  locale = "en-US"
[languages.de]
  weight = 2
  locale = "de-DE"
`
		pub := testkit.BuildSite(t, map[string]string{
			"hugo.toml":                     testkit.BaseConfig("", "") + cfg,
			"content/_index.en.md":          "+++\ntitle = \"Home\"\n+++\n",
			"content/_index.de.md":          "+++\ntitle = \"Start\"\n+++\n",
			"content/_global/index.en.md":   "+++\nheadless = true\n+++\n",
			"content/_global/index.de.md":   "+++\nheadless = true\n+++\n",
			"content/_global/hero.en.md":    "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"EN HERO\"\n+++\n",
			"content/_global/hero.de.md":    "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"DE HERO\"\n+++\n",
			"content/_global/fallback.en.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"FALLBACK\"\n+++\n",
		})
		deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
		if strings.Contains(deHTML, "EN HERO") || !strings.Contains(deHTML, "DE HERO") {
			t.Fatalf("expected DE hero to override EN hero with .en.md suffix stripped:\n%s", deHTML)
		}
		if strings.Contains(deHTML, `id="hero-en"`) || strings.Contains(deHTML, `id="fallback-en"`) {
			t.Fatal("expected normalized fragment id without -en suffix")
		}
		if !strings.Contains(deHTML, `id="fallback"`) {
			t.Fatal("expected default-lang fallback fragment to use normalized id=\"fallback\"")
		}
	})

	t.Run("section_nav explicit root section empty string", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/alpha/index.md":        "+++\ntitle = \"Alpha\"\nweight = 10\n+++\n",
			"content/alpha/content.md":      "+++\nfragment = \"content\"\nweight = 10\n+++\nAlpha\n",
			"content/alpha/nav_sec.md":      "+++\nfragment = \"section_nav\"\nweight = 20\nsection = \"\"\n+++\n",
			"content/beta/index.md":         "+++\ntitle = \"Beta\"\nweight = 20\n+++\n",
			"content/beta/content.md":       "+++\nfragment = \"content\"\nweight = 10\n+++\nBeta\n",
		})
		html := testkit.ReadPublicFile(t, pub, "alpha/index.html")
		if !strings.Contains(html, "Beta") {
			t.Fatalf("expected section_nav with section = \"\" to link sibling root page Beta:\n%s", html)
		}
	})

	t.Run("stats price-index subitem not dropped", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":                   "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":             "+++\nheadless = true\n+++\n",
			"content/_index/stats.md":             "+++\nfragment = \"stats\"\nweight = 10\n+++\n",
			"content/_index/stats/price-index.md": "+++\nweight = 10\nvalue = \"142\"\nlabel = \"Price Index\"\n+++\n",
		})
		html := testkit.ReadPublicFile(t, pub, "index.html")
		if !strings.Contains(html, "Price Index") || !strings.Contains(html, "142") {
			t.Fatalf("expected stats price-index.md subitem to render:\n%s", html)
		}
	})

	t.Run("events count zero and invalid config css gating", func(t *testing.T) {
		t.Parallel()
		siteDir := testkit.NewSiteDir(t)
		testkit.WriteSiteFiles(t, siteDir, map[string]string{
			"hugo.toml":                testkit.BaseConfig("", ""),
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/ev.md":     "+++\nfragment = \"events\"\nweight = 10\nuser = \"okkur\"\ncount = 0\nprepopulate = false\n+++\n",
			"content/_index/iss.md":    "+++\nfragment = \"issues\"\nweight = 15\nrepo = \"okkur/syna\"\ncount = 0\nprepopulate = false\n+++\n",
			"content/bad/index.md":     "+++\ntitle = \"Bad\"\n+++\n",
			"content/bad/ev.md":        "+++\nfragment = \"events\"\nweight = 10\nprepopulate = false\n+++\n",
			"content/bad/iss.md":       "+++\nfragment = \"issues\"\nweight = 15\nprepopulate = false\n+++\n",
			"content/bad/ln.md":        "+++\nfragment = \"bitcoin-lightning\"\nweight = 20\n+++\n",
		}, nil)
		if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{ExtraEnv: map[string]string{"HUGO_DEMO_MODE": "true"}}); err != nil {
			t.Fatalf("BuildSite failed: %v\n%s", err, out)
		}
		pub := filepath.Join(siteDir, "public")
		homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, homeHTML, "events/index.html")
		homeDOM := testkit.ParseHTML(homeHTML)
		evDiv := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "ev"}).FindOne(testkit.Query{Tag: "div", Class: "codehosting-events"})
		if evDiv == nil || evDiv.Attr("data-count") != "0" {
			t.Fatalf("expected data-count=\"0\" on #ev .codehosting-events, got %+v", evDiv)
		}
		issDiv := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "iss"}).FindOne(testkit.Query{Tag: "div", Class: "codehosting-issues"})
		if issDiv == nil || issDiv.Attr("data-count") != "0" {
			t.Fatalf("expected data-count=\"0\" on #iss .codehosting-issues, got %+v", issDiv)
		}
		for _, s := range homeDOM.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Attr("src"), "syna-issues") {
				t.Fatalf("issues count=0 must not load syna-issues.js, got %q", s.Attr("src"))
			}
		}
		badHTML := testkit.ReadPublicFile(t, pub, "bad/index.html")
		testkit.AssertBalancedHTML(t, badHTML, "bad/index.html")
		badHead := testkit.MustFindOne(t, testkit.ParseHTML(badHTML), testkit.Query{Tag: "head"})
		for _, lnk := range badHead.FindAll(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "stylesheet"}}) {
			href := lnk.Attr("href")
			if strings.Contains(href, "codehosting") || strings.Contains(href, "bitcoin-lightning") {
				t.Fatalf("expected invalid events/issues/bitcoin-lightning configs to skip CSS, got %q", href)
			}
		}
	})

	t.Run("empty faq and link-only pricing skip js", func(t *testing.T) {
		t.Parallel()
		siteDir := testkit.NewSiteDir(t)
		testkit.WriteSiteFiles(t, siteDir, map[string]string{
			"hugo.toml":                     testkit.BaseConfig("", ""),
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/faq.md":         "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
			"content/_index/pricing.md":     "+++\nfragment = \"pricing\"\nweight = 20\n+++\n",
			"content/_index/pricing/p1.md":  "+++\ntitle = \"Link Plan\"\nprice = \"$9\"\nbutton_text = \"Go\"\nbutton_url = \"https://example.org\"\nweight = 10\n+++\n",
		}, nil)
		if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{ExtraEnv: map[string]string{"HUGO_DEMO_MODE": "true"}}); err != nil {
			t.Fatalf("BuildSite failed: %v\n%s", err, out)
		}
		pub := filepath.Join(siteDir, "public")
		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "empty-faq-link-pricing/index.html")
		dom := testkit.ParseHTML(html)
		testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "faq"})
		pricingSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "pricing"})
		if !strings.Contains(pricingSec.Text(), "Link Plan") {
			t.Fatal("expected Link Plan to render in #pricing")
		}
		if strings.Contains(html, "syna-collapse") || strings.Contains(html, "syna-pricing") || strings.Contains(html, "pricing:change") {
			t.Fatalf("expected empty faq and link-only pricing to skip JS and inline script:\n%s", html)
		}
	})
}
