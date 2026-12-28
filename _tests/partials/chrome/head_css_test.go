package chrome

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestHeadDevAndProdCSSAndMetadata(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	cfg := testkit.BaseConfig(
		"\n[params]\n"+
			"  description = \"SITE_DESC\"\n"+
			"  name = \"Syna Author\"\n"+
			"  [params.style]\n"+
			"    background = \"primary\"\n",
		"",
	)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":               cfg,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"CSS\"\n+++\n",
	}, nil)

	pubDev := filepath.Join(siteDir, "pub-dev")
	if _, err := testkit.RunHugo(
		siteDir,
		[]string{"--environment", "development", "--destination", pubDev},
		map[string]string{"PATH": ""},
	); err != nil {
		t.Fatalf("dev hugo build failed: %v", err)
	}

	devCSS := testkit.ReadPublicFile(t, pubDev, "style.css")
	if matches, _ := filepath.Glob(filepath.Join(pubDev, "*.map")); len(matches) != 0 {
		t.Fatalf("expected no source maps in pub-dev, got %v", matches)
	}
	if !strings.Contains(devCSS, ".scroll-to-top") {
		t.Fatalf("expected .scroll-to-top in dev style.css")
	}

	devHTML := testkit.ReadPublicFile(t, pubDev, "index.html")
	devDOM := testkit.ParseHTML(devHTML)
	devHead := devDOM.FindOne(testkit.Query{Tag: "head"})
	if devHead == nil {
		t.Fatal("missing <head> in dev index.html")
	}
	descMeta := devHead.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "description"}})
	if descMeta == nil || descMeta.Attr("content") != "SITE_DESC" {
		t.Fatalf("expected <meta name=\"description\" content=\"SITE_DESC\">, got %+v", descMeta)
	}
	hasSynaScript := false
	for _, s := range devHead.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Text(), "window.syna") {
			hasSynaScript = true
			break
		}
	}
	if !hasSynaScript {
		t.Fatal("expected <head> <script> initializing window.syna")
	}
	hasGridStyle := false
	for _, st := range devHead.FindAll(testkit.Query{Tag: "style"}) {
		if strings.Contains(st.Text(), ".container-fluid") {
			hasGridStyle = true
			break
		}
	}
	if !hasGridStyle {
		t.Fatal("expected <head> <style> containing .container-fluid grid CSS")
	}

	pubProd := filepath.Join(siteDir, "pub-prod")
	if _, err := testkit.RunHugo(
		siteDir,
		[]string{"--minify", "--destination", pubProd},
		map[string]string{"PATH": ""},
	); err != nil {
		t.Fatalf("prod hugo build failed: %v", err)
	}

	prodCSSFiles, _ := filepath.Glob(filepath.Join(pubProd, "style.min.*.css"))
	if len(prodCSSFiles) != 1 {
		t.Fatalf("expected 1 fingerprinted prod CSS file, got %v", prodCSSFiles)
	}
	if matches, _ := filepath.Glob(filepath.Join(pubProd, "*.map")); len(matches) != 0 {
		t.Fatalf("expected no source maps in pub-prod, got %v", matches)
	}
	prodCSSBytes, err := os.ReadFile(prodCSSFiles[0])
	if err != nil {
		t.Fatalf("read %s: %v", prodCSSFiles[0], err)
	}
	if !strings.Contains(string(prodCSSBytes), ".scroll-to-top") {
		t.Fatalf("expected .scroll-to-top in prod CSS")
	}

	prodHTML := testkit.ReadPublicFile(t, pubProd, "index.html")
	prod404HTML := testkit.ReadPublicFile(t, pubProd, "404.html")
	for _, htmlDoc := range []string{devHTML, prodHTML, prod404HTML} {
		dom := testkit.ParseHTML(htmlDoc)
		body := dom.FindOne(testkit.Query{Tag: "body"})
		if body == nil || !body.HasClass("bg-primary") {
			t.Fatalf("expected body.bg-primary")
		}
		metas := dom.FindAll(testkit.Query{Tag: "meta"})
		var mobileCaps, appleCaps, authors []string
		for _, m := range metas {
			switch m.Attr("name") {
			case "mobile-web-app-capable":
				mobileCaps = append(mobileCaps, m.Attr("content"))
			case "apple-mobile-web-app-capable":
				appleCaps = append(appleCaps, m.Attr("content"))
			case "author":
				authors = append(authors, m.Attr("content"))
			}
		}
		if !slices.Equal(mobileCaps, []string{"yes"}) {
			t.Fatalf("mobile-web-app-capable = %v, want [yes]", mobileCaps)
		}
		if len(appleCaps) != 0 {
			t.Fatalf("expected no apple-mobile-web-app-capable meta, got %v", appleCaps)
		}
		if !slices.Equal(authors, []string{"Syna Author"}) {
			t.Fatalf("author = %v, want [Syna Author]", authors)
		}
		googleMeta := dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "google"}})
		if googleMeta == nil || googleMeta.Attr("content") != "notranslate" || googleMeta.HasAttr("value") {
			t.Fatalf("unexpected google notranslate meta: %+v", googleMeta)
		}
		if dom.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"http-equiv": "Content-Language"}}) != nil {
			t.Fatalf("unexpected http-equiv=Content-Language meta tag")
		}
	}
}

func TestConditionalFragmentCSSAndNoPostCSS(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	cfg := testkit.BaseConfig("\n[params]\n  postcss = true\n", "")
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                       cfg,
		"assets/styles/custom.css":        ".custom-override-marker { color: red; }\n",
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":           "+++\nfragment = \"nav\"\nweight = 0\nsearch = false\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_index/hero.md":          "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/faq/index.md":            "+++\nheadless = false\n+++\n",
		"content/faq/faq.md":              "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/faq/faq/q1.md":           "+++\ntitle = \"Question 1\"\nweight = 10\n+++\nAnswer 1\n",
		"content/forms/index.md":          "+++\nheadless = false\n+++\n",
		"content/forms/contact.md":        "+++\nfragment = \"contact\"\nweight = 10\npost_url = \"/send\"\n+++\n",
		"content/forms/stripe.md":         "+++\nfragment = \"stripe\"\nweight = 20\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/stripe/index.md":         "+++\nheadless = false\n+++\n",
		"content/stripe/stripe.md":        "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/portfolio/index.md":      "+++\nheadless = false\n+++\n",
		"content/portfolio/portfolio.md":  "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/portfolio/portfolio/i.md": "+++\ntitle = \"Item 1\"\nweight = 10\n+++\n",
		"content/pricing/index.md":        "+++\nheadless = false\n+++\n",
		"content/pricing/pricing.md":      "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
		"content/pricing/pricing/p1.md":   "+++\ntitle = \"Plan 1\"\nprice = \"$10\"\nweight = 10\n+++\n",
		"content/nav-search/index.md":     "+++\nheadless = false\n+++\n",
		"content/nav-search/nav.md":       "+++\nfragment = \"nav\"\nweight = 0\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/search/index.md":         "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/doc/index.md":            "+++\nheadless = false\n+++\n",
		"content/doc/content.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Doc\"\n[sidebar]\n  align = \"left\"\n+++\n## One\n\nText\n\n## Two\n\nMore\n",
		"content/doc/toc.md":              "+++\nfragment = \"toc\"\nslot = \"content/sidebar\"\nweight = 10\n+++\n",
		"content/cookie/index.md":         "+++\nheadless = false\n+++\n",
		"content/cookie/cookie.md":        "+++\nfragment = \"cookie\"\nweight = 10\n+++\nNotice.\n",
		"content/events/index.md":         "+++\nheadless = false\n+++\n",
		"content/events/events.md":        "+++\nfragment = \"events_github\"\nweight = 10\nuser = \"octocat\"\n+++\n",
		"content/carousel/index.md":       "+++\nheadless = false\n+++\n",
		"content/carousel/carousel.md":    "+++\nfragment = \"carousel\"\nweight = 10\n+++\n",
		"content/carousel/carousel/s1.md": "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
		"content/ln/index.md":             "+++\nheadless = false\n+++\n",
		"content/ln/ln.md":                "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
		"content/stats/index.md":          "+++\nheadless = false\n+++\n",
		"content/stats/stats.md":          "+++\nfragment = \"stats\"\nweight = 10\n+++\n",
		"content/stats/stats/s1.md":       "+++\nweight = 10\ntitle = \"Users\"\nvalue = \"42\"\n+++\n",
	}, nil)

	pubDev := filepath.Join(siteDir, "pub-dev")
	pubProd := filepath.Join(siteDir, "pub-prod")
	if _, err := testkit.RunHugo(siteDir, []string{"--environment", "development", "--destination", pubDev}, map[string]string{"PATH": ""}); err != nil {
		t.Fatalf("dev build failed: %v", err)
	}
	if _, err := testkit.RunHugo(siteDir, []string{"--minify", "--destination", pubProd}, map[string]string{"PATH": ""}); err != nil {
		t.Fatalf("prod build failed: %v", err)
	}

	devBundle := testkit.ReadPublicFile(t, pubDev, "style.css")
	prodBundles, _ := filepath.Glob(filepath.Join(pubProd, "style.min.*.css"))
	if len(prodBundles) != 1 {
		t.Fatalf("expected 1 prod style bundle, got %v", prodBundles)
	}
	prodBundleBytes, err := os.ReadFile(prodBundles[0])
	if err != nil {
		t.Fatal(err)
	}
	prodBundle := string(prodBundleBytes)

	excludedSelectors := []string{
		".faq .card",
		".pricing-plan",
		".portfolio-item",
		".modal-background",
		".search-results-full-container",
		".syna-stripe--buy-button",
		".syna-stripe--pricing-table",
		".toc",
		".cookie-banner",
		".github-event-card",
		".syna-carousel",
		".bitcoin-lightning-card",
		".syna-stats-grid",
	}
	for _, bundle := range []string{devBundle, prodBundle} {
		if strings.Contains(bundle, ".custom-override-marker") {
			t.Fatalf("main style bundle should not contain custom.css")
		}
		for _, sel := range excludedSelectors {
			if strings.Contains(bundle, sel) {
				t.Fatalf("main style bundle should not contain fragment selector %q", sel)
			}
		}
	}

	synaFragmentCSSHrefs := func(pubDir, relPage string) []string {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, relPage))
		head := dom.FindOne(testkit.Query{Tag: "head"})
		var out []string
		for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" && strings.Contains(l.Attr("href"), "/styles/syna/") {
				out = append(out, l.Attr("href"))
			}
		}
		return out
	}

	if got := synaFragmentCSSHrefs(pubDev, "index.html"); len(got) != 0 {
		t.Fatalf("dev home should have no fragment CSS, got %v", got)
	}
	if got := synaFragmentCSSHrefs(pubProd, "index.html"); len(got) != 0 {
		t.Fatalf("prod home should have no fragment CSS, got %v", got)
	}

	devExpected := map[string][]string{
		"faq/index.html":        {"/styles/syna/faq.css"},
		"forms/index.html":      {"/styles/syna/form.css", "/styles/syna/stripe.css"},
		"stripe/index.html":     {"/styles/syna/stripe.css"},
		"portfolio/index.html":  {"/styles/syna/portfolio.css", "/styles/syna/modal.css"},
		"pricing/index.html":    {"/styles/syna/pricing.css"},
		"nav-search/index.html": {"/styles/syna/search.css"},
		"search/index.html":     {"/styles/syna/search.css"},
		"doc/index.html":        {"/styles/syna/toc.css"},
		"cookie/index.html":     {"/styles/syna/cookie.css"},
		"events/index.html":     {"/styles/syna/events-github.css"},
		"carousel/index.html":   {"/styles/syna/carousel.css"},
		"ln/index.html":         {"/styles/syna/bitcoin-lightning.css"},
		"stats/index.html":      {"/styles/syna/stats.css"},
	}
	for relPage, wantSuffixes := range devExpected {
		hrefs := synaFragmentCSSHrefs(pubDev, relPage)
		if len(hrefs) != len(wantSuffixes) {
			t.Fatalf("dev %s fragment CSS = %v, want %v", relPage, hrefs, wantSuffixes)
		}
		for _, suf := range wantSuffixes {
			found := false
			for _, h := range hrefs {
				if strings.HasSuffix(h, suf) {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("dev %s missing suffix %q in %v", relPage, suf, hrefs)
			}
		}
	}

	prodExpected := map[string][]string{
		"faq/index.html":        {"faq"},
		"forms/index.html":      {"form", "stripe"},
		"stripe/index.html":     {"stripe"},
		"portfolio/index.html":  {"portfolio", "modal"},
		"pricing/index.html":    {"pricing"},
		"nav-search/index.html": {"search"},
		"search/index.html":     {"search"},
		"doc/index.html":        {"toc"},
		"cookie/index.html":     {"cookie"},
		"events/index.html":     {"events-github"},
		"carousel/index.html":   {"carousel"},
		"ln/index.html":         {"bitcoin-lightning"},
		"stats/index.html":      {"stats"},
	}
	for relPage, wantNames := range prodExpected {
		hrefs := synaFragmentCSSHrefs(pubProd, relPage)
		if len(hrefs) != len(wantNames) {
			t.Fatalf("prod %s fragment CSS = %v, want %v", relPage, hrefs, wantNames)
		}
		for _, name := range wantNames {
			found := false
			for _, h := range hrefs {
				if strings.Contains(h, "/styles/syna/"+name+".min.") && strings.HasSuffix(h, ".css") {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("prod %s missing fingerprinted %q in %v", relPage, name, hrefs)
			}
		}
	}

	allStylesheetHrefs := func(pubDir, relPage string) []string {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, relPage))
		head := dom.FindOne(testkit.Query{Tag: "head"})
		var out []string
		for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" {
				out = append(out, l.Attr("href"))
			}
		}
		return out
	}
	indexOf := func(hrefs []string, sub string) int {
		for i, h := range hrefs {
			if strings.Contains(h, sub) {
				return i
			}
		}
		return -1
	}
	customRe := map[string]*regexp.Regexp{
		"dev":  regexp.MustCompile(`/custom\.css$`),
		"prod": regexp.MustCompile(`/custom\.min\.[0-9a-f]+\.css$`),
	}
	pages := []string{"index.html"}
	for p := range devExpected {
		pages = append(pages, p)
	}
	for env, pubDir := range map[string]string{"dev": pubDev, "prod": pubProd} {
		styleSub := "/style.css"
		if env == "prod" {
			styleSub = "/style.min."
		}
		for _, relPage := range pages {
			hrefs := allStylesheetHrefs(pubDir, relPage)
			if len(hrefs) < 2 {
				t.Fatalf("%s %s stylesheets = %v", env, relPage, hrefs)
			}
			if !strings.Contains(hrefs[0], styleSub) {
				t.Fatalf("%s %s first stylesheet = %q, want style bundle", env, relPage, hrefs[0])
			}
			if !customRe[env].MatchString(hrefs[len(hrefs)-1]) {
				t.Fatalf("%s %s last stylesheet = %q, want custom.css", env, relPage, hrefs[len(hrefs)-1])
			}
			for i, h := range hrefs[1 : len(hrefs)-1] {
				if !strings.Contains(h, "/styles/syna/") {
					t.Fatalf("%s %s unexpected stylesheet at %d: %q", env, relPage, i+1, h)
				}
			}
			for _, pair := range [][2]string{{"portfolio", "modal"}, {"form", "stripe"}} {
				a, b := indexOf(hrefs, "/styles/syna/"+pair[0]), indexOf(hrefs, "/styles/syna/"+pair[1])
				if a >= 0 && b >= 0 && a > b {
					t.Fatalf("%s %s: %s must precede %s in %v", env, relPage, pair[0], pair[1], hrefs)
				}
			}
		}
	}
}

func TestConditionalFragmentCSSSuppressedByHide(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/content.md":       "+++\nfragment = \"content\"\nweight = 10\n+++\nHome\n",
		"content/_global/index.md":        "+++\nheadless = true\n+++\n",
		"content/_global/global_faq.md":   "+++\nfragment = \"faq\"\nweight = 50\n+++\n",
		"content/_global/global_faq/q.md": "+++\ntitle = \"Global Q\"\nweight = 10\n+++\nGlobal A\n",
		"content/quiet/index.md":          "+++\ntitle = \"Quiet\"\n+++\n",
		"content/quiet/global_faq.md":     "+++\nfragment = \"faq\"\nhide = true\nweight = 50\n+++\n",
	})

	hasFAQCSS := func(relPage string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, relPage))
		for _, l := range dom.FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" && strings.Contains(l.Attr("href"), "/styles/syna/faq") {
				return true
			}
		}
		return false
	}
	if !hasFAQCSS("index.html") {
		t.Fatalf("index.html should load faq.css for _global/global_faq.md")
	}
	if hasFAQCSS("quiet/index.html") {
		t.Fatalf("quiet/index.html with hide=true should not load faq.css")
	}
}

func TestInvalidStripeFragmentDoesNotLoadStripeCSSInDemoMode(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                 testkit.BaseConfig("", ""),
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/stripe.md":  "+++\nfragment = \"stripe\"\nweight = 10\npost_url = \"/legacy\"\n+++\n",
		"content/both/index.md":     "+++\ntitle = \"Both\"\n+++\n",
		"content/both/stripe.md":    "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"b1\"\npricing_table_id = \"p1\"\n+++\n",
		"content/valid/index.md":    "+++\ntitle = \"Valid\"\n+++\n",
		"content/valid/stripe.md":   "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"b1\"\n+++\n",
	}, nil)

	pubDir := filepath.Join(siteDir, "pub")
	if _, err := testkit.RunHugo(siteDir, []string{"--destination", pubDir}, map[string]string{"PATH": "", "HUGO_DEMO_MODE": "true"}); err != nil {
		t.Fatalf("demo mode build failed: %v", err)
	}

	hasStripeCSS := func(relPage string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, relPage))
		for _, l := range dom.FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"}) {
			if l.Attr("rel") == "stylesheet" && strings.Contains(l.Attr("href"), "/styles/syna/stripe") {
				return true
			}
		}
		return false
	}
	if hasStripeCSS("index.html") {
		t.Fatalf("index.html with invalid stripe fragment (missing publishable_key) should not load stripe.css")
	}
	if hasStripeCSS("both/index.html") {
		t.Fatalf("both/index.html with invalid stripe fragment (both IDs set) should not load stripe.css")
	}
	if !hasStripeCSS("valid/index.html") {
		t.Fatalf("valid/index.html with valid stripe fragment should load stripe.css")
	}
}

func TestPortfolioModalCSSConditionalLoading(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                               testkit.BaseConfig("", ""),
		"content/_global/index.md":                "+++\nheadless = true\n+++\n",
		"content/_global/gport.md":                "+++\nfragment = \"portfolio\"\nweight = 50\n+++\n",
		"content/_global/gport/i.md":              "+++\nweight = 10\ntitle = \"Global Link\"\nitem_url = \"/target/\"\n+++\n",
		"content/target/index.md":                 "+++\ntitle = \"Target\"\n+++\n",
		"content/target/content.md":               "+++\nfragment = \"content\"\nweight = 10\n+++\nTarget\n",
		"content/linked/index.md":                 "+++\ntitle = \"Linked\"\n+++\n",
		"content/linked/gport.md":                 "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/linked/p.md":                     "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/linked/p/a.md":                   "+++\nweight = 10\ntitle = \"A\"\nitem_url = \"/target/\"\n+++\n",
		"content/linked/p/b.md":                   "+++\nweight = 20\ntitle = \"B\"\nitem_url_ref = \"target\"\n+++\n",
		"content/linked/p/c.md":                   "+++\nweight = 30\ntitle = \"C\"\nurl_ref = \"target\"\n+++\n",
		"content/static/index.md":                 "+++\ntitle = \"Static\"\n+++\n",
		"content/static/gport.md":                 "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/static/p.md":                     "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/static/p/a.md":                   "+++\nweight = 10\ntitle = \"Static\"\n+++\n",
		"content/static-override/index.md":        "+++\ntitle = \"Override\"\n+++\n",
		"content/static-override/gport.md":        "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/static-override/p.md":            "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/static-override/p/a.md":          "+++\nweight = 10\ntitle = \"Static\"\n+++\n",
		"content/static-override/p/b.md":          "+++\nweight = 20\ntitle = \"Modal\"\nmodal = true\n+++\n",
		"content/all-item-optout/index.md":        "+++\ntitle = \"All Opt Out\"\n+++\n",
		"content/all-item-optout/gport.md":        "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/all-item-optout/p.md":            "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/all-item-optout/p/a.md":          "+++\nweight = 10\ntitle = \"No Modal\"\nmodal = false\n+++\n",
		"content/empty/index.md":                  "+++\ntitle = \"Empty\"\n+++\n",
		"content/empty/gport.md":                  "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/empty/p.md":                      "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
		"content/empty/p/disabled.md":             "+++\nweight = 10\ntitle = \"Disabled\"\ndisabled = true\n+++\n",
		"content/mixed-frags/index.md":            "+++\ntitle = \"Mixed Frags\"\n+++\n",
		"content/mixed-frags/gport.md":            "+++\nfragment = \"portfolio\"\nhide = true\nweight = 50\n+++\n",
		"content/mixed-frags/p1.md":               "+++\nfragment = \"portfolio\"\nweight = 10\nmodal = false\n+++\n",
		"content/mixed-frags/p1/a.md":             "+++\nweight = 10\ntitle = \"Static\"\n+++\n",
		"content/mixed-frags/p2.md":               "+++\nfragment = \"portfolio\"\nweight = 20\n+++\n",
		"content/mixed-frags/p2/a.md":             "+++\nweight = 10\ntitle = \"Modal\"\n+++\n",
	}, nil)

	pubDev := filepath.Join(siteDir, "pub-dev")
	pubProd := filepath.Join(siteDir, "pub-prod")
	if _, err := testkit.RunHugo(siteDir, []string{"--environment", "development", "--destination", pubDev}, map[string]string{"PATH": "", "HUGO_DEMO_MODE": "true"}); err != nil {
		t.Fatalf("dev build failed: %v", err)
	}
	if _, err := testkit.RunHugo(siteDir, []string{"--minify", "--destination", pubProd}, map[string]string{"PATH": "", "HUGO_DEMO_MODE": "true"}); err != nil {
		t.Fatalf("prod build failed: %v", err)
	}

	wantModal := map[string]bool{
		"target/index.html":          false, // inherited _global/gport linked item
		"linked/index.html":          false,
		"static/index.html":          false,
		"static-override/index.html": true,
		"all-item-optout/index.html": false,
		"empty/index.html":           false,
		"mixed-frags/index.html":     true,
	}

	for env, pubDir := range map[string]string{"dev": pubDev, "prod": pubProd} {
		for relPage, expectModal := range wantModal {
			dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, relPage))
			head := dom.FindOne(testkit.Query{Tag: "head"})
			var hasPortfolio, hasModal bool
			for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
				if l.Attr("rel") != "stylesheet" {
					continue
				}
				href := l.Attr("href")
				if strings.Contains(href, "/styles/syna/portfolio") {
					hasPortfolio = true
				}
				if strings.Contains(href, "/styles/syna/modal") {
					hasModal = true
				}
			}
			if !hasPortfolio {
				t.Errorf("%s %s: expected styles/syna/portfolio stylesheet", env, relPage)
			}
			if hasModal != expectModal {
				t.Errorf("%s %s: hasModalCSS = %v, want %v", env, relPage, hasModal, expectModal)
			}
		}
	}
}

func TestLegacyFontAwesomeSCSSWarns(t *testing.T) {
	t.Parallel()

	baseFiles := map[string]string{
		"content/_index.md":                     "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":               "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":                "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Home\"\n+++\n",
		"content/other/index.md":                "+++\ntitle = \"Other\"\n+++\n",
		"content/other/content.md":              "+++\nfragment = \"content\"\nweight = 10\n+++\nOther\n",
		"assets/styles/fontawesome/solid.scss":  "$fa: true;\n",
		"assets/styles/fontawesome/_icons.scss": ".fa-custom:before { content: \"\\f000\"; }\n",
	}

	// 1. Default build emits a single deduplicated warning listing both SCSS files.
	warnDir := testkit.NewSiteDir(t)
	warnFiles := make(map[string]string, len(baseFiles)+1)
	for k, v := range baseFiles {
		warnFiles[k] = v
	}
	warnFiles["hugo.toml"] = testkit.BaseConfig("", "")
	testkit.WriteSiteFiles(t, warnDir, warnFiles, nil)
	out, _, err := testkit.RunHugoOpts(warnDir, testkit.RunOptions{
		ExpectedWarnings: []*regexp.Regexp{regexp.MustCompile(`Legacy FontAwesome SCSS files`)},
		ExtraEnv:         map[string]string{"PATH": ""},
	})
	if err != nil {
		t.Fatalf("expected build with legacy FA SCSS to succeed with warning, got: %v\n%s", err, out)
	}
	for _, want := range []string{"WARN", "syna-legacy-fa-scss", "styles/fontawesome/solid.scss", "styles/fontawesome/_icons.scss"} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected warning output containing %q, got:\n%s", want, out)
		}
	}
	if count := strings.Count(out, "syna-legacy-fa-scss"); count != 1 {
		t.Fatalf("expected deduplicated syna-legacy-fa-scss warning (count=1), got %d:\n%s", count, out)
	}

	// 2. Disabled FontAwesome emits no warning.
	testkit.BuildSite(t, baseFiles,
		testkit.WithExtraConfig("\n[params.fontawesome]\n  disabled = true\n"),
	)

	// 3. Warning can be suppressed via top-level ignoreLogs.
	ignoreFiles := make(map[string]string, len(baseFiles)+1)
	for k, v := range baseFiles {
		ignoreFiles[k] = v
	}
	ignoreFiles["hugo.toml"] = "ignoreLogs = [\"syna-legacy-fa-scss\"]\n" + testkit.BaseConfig("", "")
	testkit.BuildSite(t, ignoreFiles)
}

func TestMissingFontAwesomeSubsetErrors(t *testing.T) {
	t.Parallel()

	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"FA\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params.fontawesome]\n  subsets = [\"nonexistent\"]\n"))
	want := `FontAwesome stylesheet "styles/fontawesome/nonexistent.css" not found in assets/`
	if !strings.Contains(errOut, want) {
		t.Fatalf("expected error containing %q, got:\n%s", want, errOut)
	}
}

func TestOrphanedHiddenHostAndNestedSlotCSS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/orphan_faq.md":  "+++\nfragment = \"faq\"\nslot = \"missing_host/after-content\"\nweight = 10\n+++\n",
		"content/_index/hidden_host.md": "+++\nfragment = \"content\"\nhide = true\nweight = 20\ntitle = \"H\"\n+++\n",
		"content/_index/hidden_stat.md": "+++\nfragment = \"stats\"\nslot = \"hidden_host/after-content\"\nweight = 25\n+++\n",
		"content/_index/host.md":        "+++\nfragment = \"content\"\nweight = 30\ntitle = \"HOST\"\n+++\nHost\n",
		"content/_index/l1.md":          "+++\nfragment = \"content\"\nslot = \"host/after-content\"\nweight = 10\ntitle = \"L1\"\n+++\nL1\n",
		"content/_index/l2_pricing.md":    "+++\nfragment = \"pricing\"\nslot = \"l1/after-content\"\nweight = 10\n+++\n",
		"content/_index/l2_pricing/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/l2_pricing/p1.md": "+++\nweight = 10\ntitle = \"P1\"\nprice = \"$5\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	if strings.Contains(html, "faq.css") || strings.Contains(html, "faq.min.") {
		t.Fatal("orphaned slot must not load faq.css")
	}
	if strings.Contains(html, "stats.css") || strings.Contains(html, "stats.min.") {
		t.Fatal("slot under hide=true host must not load stats.css")
	}
	if !strings.Contains(html, "pricing.css") && !strings.Contains(html, "pricing.min.") {
		t.Fatal("active 2-level nested slot must load pricing.css")
	}
}

func TestConditionalFragmentCSSDisabledAndSlottedMatrix(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/host.md":        "+++\nfragment = \"content\"\nweight = 10\ntitle = \"HOST\"\n+++\nHost\n",
		"content/_index/dis_car.md":     "+++\nfragment = \"carousel\"\ndisabled = true\nweight = 20\n+++\n",
		"content/_index/dis_cookie.md":  "+++\nfragment = \"cookie\"\ndisabled = true\nweight = 30\n+++\nNotice\n",
		"content/_index/dis_events.md":  "+++\nfragment = \"events_github\"\ndisabled = true\nweight = 40\nuser = \"octocat\"\n+++\n",
		"content/_index/dis_ln.md":      "+++\nfragment = \"bitcoin-lightning\"\ndisabled = true\nweight = 50\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n",
		"content/_index/slot_stats.md":  "+++\nfragment = \"stats\"\nslot = \"host/after-content\"\nweight = 10\n[[metrics]]\n  value = \"1\"\n  label = \"M\"\n+++\n",
		"content/_index/slot_cookie.md": "+++\nfragment = \"cookie\"\nslot = \"host/after-content\"\nposition = \"static\"\nweight = 20\n+++\nCookie\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	for _, absent := range []string{"carousel.css", "carousel.min.", "events-github.css", "events-github.min.", "bitcoin-lightning.css", "bitcoin-lightning.min."} {
		if strings.Contains(html, absent) {
			t.Fatalf("disabled fragment must not load %s", absent)
		}
	}
	if !strings.Contains(html, "stats.css") && !strings.Contains(html, "stats.min.") {
		t.Fatal("slotted stats fragment must load stats.css")
	}
	if !strings.Contains(html, "cookie.css") && !strings.Contains(html, "cookie.min.") {
		t.Fatal("slotted cookie fragment must load cookie.css")
	}
}
