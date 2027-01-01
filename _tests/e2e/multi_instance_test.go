package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestMultiInstanceInteractiveIsolation(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":              "+++\ntitle = \"Multi\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/nav1.md":         "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"Nav1\"\n+++\n",
		"content/_index/nav2.md":         "+++\nfragment = \"nav\"\nweight = 2\n[asset]\n  text = \"Nav2\"\n+++\n",
		"content/_index/content_doc.md":  "+++\nfragment = \"content\"\nweight = 5\ntitle = \"Doc\"\n+++\n## Section One\n\nAlpha\n\n## Section Two\n\nBeta\n",
		"content/_index/faq1.md":         "+++\nfragment = \"faq\"\nweight = 10\ntitle = \"FAQ 1\"\n+++\n",
		"content/_index/faq1/q1.md":      "+++\ntitle = \"Q1\"\nweight = 10\n+++\nAnswer 1\n",
		"content/_index/faq2.md":         "+++\nfragment = \"faq\"\nweight = 20\ntitle = \"FAQ 2\"\n+++\n",
		"content/_index/faq2/q1.md":      "+++\ntitle = \"Q2\"\nweight = 10\n+++\nAnswer 2\n",
		"content/_index/carousel1.md":    "+++\nfragment = \"carousel\"\nweight = 30\nautoplay = false\n+++\n",
		"content/_index/carousel1/s1.md": "+++\ntitle = \"C1S1\"\nweight = 10\n+++\n",
		"content/_index/carousel1/s2.md": "+++\ntitle = \"C1S2\"\nweight = 20\n+++\n",
		"content/_index/carousel2.md":    "+++\nfragment = \"carousel\"\nweight = 40\nautoplay = false\n+++\n",
		"content/_index/carousel2/s1.md": "+++\ntitle = \"C2S1\"\nweight = 10\n+++\n",
		"content/_index/carousel2/s2.md": "+++\ntitle = \"C2S2\"\nweight = 20\n+++\n",
		"content/_index/contact1.md":     "+++\nfragment = \"contact\"\nweight = 50\ntitle = \"Contact 1\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/contact2.md":     "+++\nfragment = \"contact\"\nweight = 60\ntitle = \"Contact 2\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/toc1.md":         "+++\nfragment = \"toc\"\nweight = 70\ntitle = \"TOC 1\"\ncontent = \"content_doc.md\"\n+++\n",
		"content/_index/toc2.md":         "+++\nfragment = \"toc\"\nweight = 75\ntitle = \"TOC 2\"\ncontent = \"content_doc.md\"\n+++\n",
		"content/_index/editor1/index.md":    "+++\nfragment = \"editor\"\nweight = 80\ntitle = \"Editor 1\"\n+++\n",
		"content/_index/editor1/schema.json": `{"type":"object","properties":{"name":{"type":"string"}}}`,
		"content/_index/editor1/ui.json":     `{}`,
		"content/_index/editor2/index.md":    "+++\nfragment = \"editor\"\nweight = 85\ntitle = \"Editor 2\"\n+++\n",
		"content/_index/editor2/schema.json": `{"type":"object","properties":{"name":{"type":"string"}}}`,
		"content/_index/editor2/ui.json":     `{}`,
		"content/_index/list1.md":        "+++\nfragment = \"list\"\nweight = 90\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/_index/list2.md":        "+++\nfragment = \"list\"\nweight = 95\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/posts/_index.md":        "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":            "+++\nfragment = \"content\"\ntitle = \"Post One\"\ndate = \"2025-01-01\"\n+++\nSummary one.\n",
	}, "")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")

	// Wait for both React JSONSchema editors to mount so their generated field IDs are included in the duplicate-ID check.
	b.WaitCount("#editor1 [data-portal] form", 1)
	b.WaitCount("#editor2 [data-portal] form", 1)

	// Verify unique IDs across all multi-instance fragments (including TOCs and mounted editors).
	var dupIDs []string
	b.Eval(`(() => {
		const seen = new Set();
		const dups = [];
		for (const el of document.querySelectorAll('[id]')) {
			if (seen.has(el.id)) dups.push(el.id);
			seen.add(el.id);
		}
		return dups;
	})()`, &dupIDs)
	if len(dupIDs) > 0 {
		t.Fatalf("duplicate IDs on multi-instance page: %v", dupIDs)
	}

	// Both standalone TOC instances must render nav elements with distinct IDs and valid links.
	var tocState struct {
		ID1    string `json:"id1"`
		ID2    string `json:"id2"`
		Links1 int    `json:"links1"`
		Links2 int    `json:"links2"`
	}
	b.Eval(`(() => {
		const n1 = document.querySelector('#toc1 .toc nav');
		const n2 = document.querySelector('#toc2 .toc nav');
		return {
			id1: n1 ? n1.id : '',
			id2: n2 ? n2.id : '',
			links1: n1 ? n1.querySelectorAll('a[href="/#section-one"], a[href="/#section-two"]').length : 0,
			links2: n2 ? n2.querySelectorAll('a[href="/#section-one"], a[href="/#section-two"]').length : 0,
		};
	})()`, &tocState)
	if tocState.ID1 == "" || tocState.ID2 == "" || tocState.ID1 == tocState.ID2 || tocState.Links1 != 2 || tocState.Links2 != 2 {
		t.Fatalf("unexpected multi-instance TOC state: %+v", tocState)
	}

	// Both editors mounted distinct input IDs.
	var editorState struct {
		Input1 string `json:"input1"`
		Input2 string `json:"input2"`
	}
	b.Eval(`(() => {
		const i1 = document.querySelector('#editor1 [data-portal] input');
		const i2 = document.querySelector('#editor2 [data-portal] input');
		return { input1: i1 ? i1.id : '', input2: i2 ? i2.id : '' };
	})()`, &editorState)
	if editorState.Input1 == "" || editorState.Input2 == "" || editorState.Input1 == editorState.Input2 {
		t.Fatalf("expected distinct mounted editor input IDs, got %+v", editorState)
	}

	// Expanding FAQ 1 must not expand FAQ 2.
	b.Click(`#faq1 [data-toggle="collapse"]`)
	b.WaitAttr(`#faq1 [data-toggle="collapse"]`, "aria-expanded", "true")
	b.WaitAttr(`#faq2 [data-toggle="collapse"]`, "aria-expanded", "false")

	// Advancing carousel 1 must not advance carousel 2.
	b.Click(`#carousel1 .carousel-control-next`)
	b.WaitHasClass(`#carousel1 .carousel-item:nth-child(2)`, "active")
	b.WaitHasClass(`#carousel2 .carousel-item:nth-child(1)`, "active")

	// Contact forms have distinct form IDs and distinct email field IDs.
	var contactDistinct bool
	b.Eval(`(() => {
		const f1 = document.querySelector('#contact1 form');
		const f2 = document.querySelector('#contact2 form');
		const e1 = f1 && f1.querySelector('input[name="email"]');
		const e2 = f2 && f2.querySelector('input[name="email"]');
		return Boolean(f1 && f2 && e1 && e2 && f1.id !== f2.id && e1.id !== e2.id);
	})()`, &contactDistinct)
	if !contactDistinct {
		t.Fatal("expected distinct form and email input IDs across two contact fragments")
	}

	// Nav collapse targets are distinct.
	var navDistinct bool
	b.Eval(`(() => {
		const t1 = document.querySelector('#nav1 .navbar-toggler');
		const t2 = document.querySelector('#nav2 .navbar-toggler');
		return Boolean(t1 && t2 && t1.getAttribute('data-target') !== t2.getAttribute('data-target'));
	})()`, &navDistinct)
	if !navDistinct {
		t.Fatal("expected distinct collapse data-target across two nav fragments")
	}

	// Collapsible lists have distinct collapse controls and expand independently.
	b.Click(`#list1 .collapse-toggle`)
	b.WaitAttr(`#list1 .collapse-toggle`, "aria-expanded", "true")
	b.WaitAttr(`#list2 .collapse-toggle`, "aria-expanded", "false")
}

// TestDigitLeadingIDsAllJSFragmentsE2E dynamically discovers every JS-bearing
// fragment (anything calling `.Add "js"` in layouts/partials/fragments/*.html)
// and verifies that rendering each one under a digit-leading HTML5 ID (`01-<frag>`)
// initializes cleanly in Chromium with zero JS/selector errors and working interactivity.
func TestDigitLeadingIDsAllJSFragmentsE2E(t *testing.T) {
	jsFrags := testkit.DiscoverFragmentsMatchingRegex(t, regexp.MustCompile(`\.Add\s+"js"`))
	if len(jsFrags) == 0 {
		t.Fatal("expected at least one JS-bearing fragment")
	}

	ghMockURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
		{"id":"1","type":"PushEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","commits":[{"sha":"abc"}]},"created_at":"2026-12-11T00:00:00Z"}
	]`))
	ghIssuesMockURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
		{"number":91,"title":"Digit ID issue","html_url":"https://example.test/issues/91","state":"open","labels":[{"name":"bug","color":"d73a4a"}],"comments":2,"user":{"login":"alice"},"updated_at":"2026-12-11T00:00:00Z"}
	]`))
	stripeSrc, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", "stripe.html"))
	if err != nil {
		t.Fatalf("read stripe.html: %v", err)
	}
	stripePatched := strings.ReplaceAll(string(stripeSrc), "https://js.stripe.com/v3/buy-button.js", "/__mock__/stripe-buy-button.js")

	files := map[string]string{
		"layouts/partials/fragments/stripe.html": stripePatched,
		"static/images/bg.png":                   string(testkit.PNG1x1),
		"content/_index.md":                      "+++\ntitle = \"DigitIDs\"\n+++\n",
		"content/_index/index.md":                "+++\nheadless = true\n+++\n",
		"content/posts/_index.md":                "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":                    "+++\nfragment = \"content\"\ntitle = \"SearchableAlpha\"\ndate = \"2025-01-01\"\n+++\nDigitIDToken summary.\n",
	}

	// Register every JS-bearing fragment with a digit-leading filename so its HTML id starts with `01-`.
	registered := map[string]func(){
		"bitcoin-lightning": func() {
			files["content/_index/01-bitcoin-lightning.md"] = "+++\nfragment = \"bitcoin-lightning\"\nweight = 10\ntitle = \"LN\"\noffer = \"lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9\"\n+++\n"
		},
		"carousel": func() {
			files["content/_index/01-carousel.md"] = "+++\nfragment = \"carousel\"\nweight = 20\nautoplay = false\n+++\n"
			files["content/_index/01-carousel/s1.md"] = "+++\ntitle = \"S1\"\nweight = 10\n+++\n"
			files["content/_index/01-carousel/s2.md"] = "+++\ntitle = \"S2\"\nweight = 20\n+++\n"
		},
		"contact": func() {
			files["content/_index/01-contact.md"] = "+++\nfragment = \"contact\"\nweight = 30\ntitle = \"Contact\"\n[fields.email]\n  text = \"Email\"\n+++\n"
		},
		"content": func() {
			files["content/_index/01-content.md"] = "+++\nfragment = \"content\"\nweight = 40\ntitle = \"Content\"\n[sidebar]\n  sticky = true\n  title = \"Side\"\n  content = \"Sidebar\"\n[background_asset]\n  image = \"bg.png\"\n  parallax = 50\n+++\n" + strings.Repeat("Paragraph for scroll depth.\n\n", 10)
		},
		"editor": func() {
			files["content/_index/01-editor/index.md"] = "+++\nfragment = \"editor\"\nweight = 60\ntitle = \"Editor\"\n+++\n"
			files["content/_index/01-editor/schema.json"] = `{"type":"object","properties":{"field":{"type":"string"}}}`
			files["content/_index/01-editor/ui.json"] = `{}`
		},
		"events": func() {
			files["content/_index/01-events.md"] = fmt.Sprintf("+++\nfragment = \"events\"\nweight = 70\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n", ghMockURL)
		},
		"issues": func() {
			files["content/_index/01-issues.md"] = fmt.Sprintf("+++\nfragment = \"issues\"\nweight = 75\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n", ghIssuesMockURL)
		},
		"faq": func() {
			files["content/_index/01-faq.md"] = "+++\nfragment = \"faq\"\nweight = 80\ntitle = \"FAQ\"\n+++\n"
			files["content/_index/01-faq/q1.md"] = "+++\ntitle = \"Question\"\nweight = 10\n+++\nAnswer text.\n"
		},
		"graph": func() {
			files["content/_index/01-graph/index.md"] = "+++\nfragment = \"graph\"\nweight = 90\ntitle = \"Graph\"\n+++\n"
			files["content/_index/01-graph/config.json"] = `{"type":"line","data":{"labels":["A","B"],"datasets":[{"label":"S","data":[1,2]}]}}`
		},
		"hero": func() {
			files["content/_index/01-hero.md"] = "+++\nfragment = \"hero\"\nweight = 5\ntitle = \"Hero\"\nparticles = true\nminHeight = \"260px\"\n+++\n"
		},
		"list": func() {
			files["content/_index/01-list.md"] = "+++\nfragment = \"list\"\nweight = 100\nsection = \"posts\"\ncollapsible = true\n+++\n"
		},
		"nav": func() {
			files["content/_index/01-nav.md"] = "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n"
		},
		"portfolio": func() {
			files["content/_index/01-portfolio.md"] = "+++\nfragment = \"portfolio\"\nweight = 110\ntitle = \"Portfolio\"\n+++\n"
			files["content/_index/01-portfolio/p1.md"] = "+++\ntitle = \"Project\"\nweight = 10\nmodal = true\n+++\nProject details.\n"
		},
		"pricing": func() {
			files["content/_index/01-pricing.md"] = "+++\nfragment = \"pricing\"\nweight = 120\ntitle = \"Pricing\"\n+++\n"
			files["content/_index/01-pricing/p1.md"] = "+++\ntitle = \"Plan One\"\nweight = 10\nprice = \"$9\"\nbutton_text = \"Select\"\n+++\n"
		},
		"react-portal": func() {
			files["content/_index/01-react-portal.md"] = "+++\nfragment = \"react-portal\"\nweight = 130\ntitle = \"Portal\"\n+++\n"
		},
		"search": func() {
			files["content/_index/01-search.md"] = "+++\nfragment = \"search\"\nweight = 140\ntitle = \"Search\"\n+++\n"
		},
		"stripe": func() {
			files["content/_index/01-stripe.md"] = "+++\nfragment = \"stripe\"\nweight = 150\npublishable_key = \"pk_test_digit\"\nbuy_button_id = \"buy_btn_digit\"\nproduct = \"Starter\"\nprice = \"$9\"\n+++\n"
		},
	}

	for _, frag := range jsFrags {
		setup, ok := registered[frag]
		if !ok {
			t.Fatalf("JS-bearing fragment %q is not registered in TestDigitLeadingIDsAllJSFragmentsE2E; add digit-leading ID coverage for it", frag)
		}
		setup()
	}

	srv := buildAndServeE2ESite(t, "", files, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")
	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")

	// Verify all digit-leading fragment IDs exist and are unique.
	var dupIDs []string
	b.Eval(`(() => {
		const seen = new Set();
		const dups = [];
		for (const el of document.querySelectorAll('[id]')) {
			if (seen.has(el.id)) dups.push(el.id);
			seen.add(el.id);
		}
		return dups;
	})()`, &dupIDs)
	if len(dupIDs) > 0 {
		t.Fatalf("duplicate IDs on digit-leading page: %v", dupIDs)
	}

	// Verify each JS-bearing fragment initialized and responds to interaction without CSS selector errors.
	b.WaitCount(`[id="01-bitcoin-lightning"] [data-ln-bolt12-qr] svg`, 1)
	b.WaitCount(`[id="01-editor"] [data-portal] form`, 1)
	b.Click(`[id="01-events"] [data-consent-load-once]`)
	b.WaitCount(`[id="01-events"] .codehosting-event-card`, 1)
	b.Click(`[id="01-issues"] [data-consent-load-once]`)
	b.WaitCount(`[id="01-issues"] .codehosting-issue-card`, 1)
	b.WaitCount(`[id="01-hero-particles-js"] canvas.particles-js-canvas-el`, 1)
	b.Click(`[id="01-stripe"] [data-consent-load-once]`)
	b.WaitCount(`[id="01-stripe"] stripe-buy-button`, 1)
	b.WaitCount(`[id="01-react-portal"] [data-portal]`, 1)
	b.WaitUntil("digit-leading graph canvas rendered", 0, func() (bool, string) {
		var w int
		b.Eval(`(() => { const c = document.getElementById('chart-01-graph'); return c ? c.width : 0; })()`, &w)
		return w > 0, fmt.Sprintf("width=%d", w)
	})

	// Carousel next advances slide 1 -> slide 2
	b.Click(`[id="01-carousel"] .carousel-control-next`)
	b.WaitHasClass(`[id="01-carousel"] .carousel-item:nth-child(2)`, "active")

	// FAQ & List collapse toggles expand cleanly
	b.Click(`[id="01-faq"] [data-toggle="collapse"]`)
	b.WaitAttr(`[id="01-faq"] [data-toggle="collapse"]`, "aria-expanded", "true")
	b.Click(`[id="01-list"] .collapse-toggle`)
	b.WaitAttr(`[id="01-list"] .collapse-toggle`, "aria-expanded", "true")

	// Contact validation works on digit-leading ID
	b.Eval(`(() => {
		const inp = document.querySelector('[id="01-contact"] input[name="email"]');
		inp.value = 'bad-email';
		inp.dispatchEvent(new Event('blur', { bubbles: true }));
	})()`, nil)
	b.WaitCountGreaterThan(`[id="01-contact"] .form-error`, 0)

	// Nav search & standalone search both return matches
	b.Type(`[id="search-query-01-nav"]`, "DigitIDToken")
	b.WaitCount(`[id="search-results-01-nav"] .result`, 1)
	b.Type(`[id="search-query-01-search"]`, "DigitIDToken")
	b.WaitCount(`[id="search-results-01-search"] .result`, 1)

	// Portfolio modal opens & closes cleanly
	b.Click(`[id="01-portfolio"] .portfolio-trigger`)
	b.WaitVisible(".modal.show")
	b.PressKey("Escape", false)
	b.WaitHidden(".modal")

	// Pricing plan click targets digit-leading stripe fragment cleanly
	b.Eval(`window.syna.stream.publish('pricing:change', { fragment: '01-stripe', product: 'Pro Digit', price: '$19' })`, nil)
	b.WaitTextEquals(`[id="01-stripe"] [data-render="product"]`, "Pro Digit")

	// Parallax layer updates on scroll
	b.ScrollTo(0, 400)
	b.WaitUntil("digit-leading parallax updated transform", 0, func() (bool, string) {
		var tr string
		b.Eval(`document.querySelector('[id="01-content"] .fragment-bg-layer').style.transform`, &tr)
		return tr != "", fmt.Sprintf("transform=%q", tr)
	})
}
