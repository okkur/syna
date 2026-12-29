package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestStripeFragmentBuyButtonPricingTableValidationAndDisableJS(t *testing.T) {
	t.Parallel()

	// Buy Button + Pricing Table on one page
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stripe_buy.md": "+++\nfragment = \"stripe\"\nweight = 60\nbackground = \"secondary\"\ntitle = \"CHECKOUT_BUY\"\n" +
			"publishable_key = \"pk_test_buy\"\nbuy_button_id = \"buy_btn_123\"\n" +
			"product = \"Starter Plan\"\nprice = \"$9.99/mo\"\n" +
			"customer_email = \"buyer@example.test\"\nclient_reference_id = \"ref_buy_1\"\n+++\nBuy intro.\n",
		"content/_index/stripe_buy_minimal.md": "+++\nfragment = \"stripe\"\nweight = 62\ntitle = \"CHECKOUT_MIN\"\n" +
			"publishable_key = \"pk_test_min\"\nbuy_button_id = \"buy_btn_min\"\n+++\n",
		"content/_index/stripe_table.md": "+++\nfragment = \"stripe\"\nweight = 64\ntitle = \"CHECKOUT_TABLE\"\n" +
			"publishable_key = \"pk_test_tbl\"\npricing_table_id = \"prctbl_456\"\n" +
			"customer_email = \"table@example.test\"\nclient_reference_id = \"ref_tbl_1\"\n+++\nTable intro.\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "stripe/index.html")
	dom := testkit.ParseHTML(html)

	// Buy Button with product + price + optional attributes + bg-secondary + intro markdown
	buySec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "stripe_buy"}, "#stripe_buy")
	testkit.MustFindOne(t, buySec, testkit.Query{Tag: "div", Class: "bg-secondary"}, "#stripe_buy bg-secondary")
	if !strings.Contains(buySec.Text(), "Buy intro.") {
		t.Fatal("#stripe_buy missing rendered markdown intro 'Buy intro.'")
	}
	buyWrap := testkit.MustFindOne(t, buySec, testkit.Query{Tag: "div", Class: "syna-stripe--buy-button"}, "buyWrap")
	if !buyWrap.HasClass("col-lg-6") ||
		buyWrap.Attr("data-stripe-fragment") != "stripe_buy" ||
		buyWrap.Attr("data-stripe-mode") != "buy-button" ||
		buyWrap.Attr("data-publishable-key") != "pk_test_buy" ||
		buyWrap.Attr("data-buy-button-id") != "buy_btn_123" ||
		buyWrap.Attr("data-customer-email") != "buyer@example.test" ||
		buyWrap.Attr("data-client-reference-id") != "ref_buy_1" {
		t.Fatalf("unexpected stripe_buy wrapper: %+v", buyWrap.Attrs)
	}
	buySummary := testkit.MustFindOne(t, buyWrap, testkit.Query{Attrs: map[string]string{"data-stripe-summary": ""}}, "buySummary")
	if buySummary.HasClass("d-none") {
		t.Fatalf("expected visible summary for stripe_buy")
	}
	prodHeading := testkit.MustFindOne(t, buySummary, testkit.Query{Tag: "h2", Class: "syna-stripe-product"}, "prodHeading")
	priceVal := testkit.MustFindOne(t, buySummary, testkit.Query{Attrs: map[string]string{"data-render": "price-value"}}, "priceVal")
	if !prodHeading.HasClass("h5") || prodHeading.HasClass("d-none") ||
		strings.TrimSpace(prodHeading.Text()) != "Starter Plan" ||
		priceVal.HasClass("d-none") || strings.TrimSpace(priceVal.Text()) != "$9.99/mo" {
		t.Fatalf("unexpected stripe_buy summary headings")
	}
	buyEl := testkit.MustFindOne(t, buyWrap, testkit.Query{Tag: "stripe-buy-button"}, "stripe-buy-button")
	if buyEl.Attr("buy-button-id") != "buy_btn_123" ||
		buyEl.Attr("publishable-key") != "pk_test_buy" ||
		buyEl.Attr("customer-email") != "buyer@example.test" ||
		buyEl.Attr("client-reference-id") != "ref_buy_1" {
		t.Fatalf("unexpected <stripe-buy-button> element: %+v", buyEl.Attrs)
	}
	if ns := testkit.MustFindOne(t, buySec, testkit.Query{Tag: "noscript"}, "buy noscript"); !strings.Contains(ns.Text(), "JavaScript") {
		t.Fatalf("stripe_buy <noscript> missing JavaScript notice: %q", ns.Text())
	}

	// Minimal Buy Button hides summary when product and price are omitted
	minWrap := dom.FindOne(testkit.Query{Tag: "section", ID: "stripe_buy_minimal"}).FindOne(testkit.Query{Tag: "div", Class: "syna-stripe--buy-button"})
	minSummary := minWrap.FindOne(testkit.Query{Attrs: map[string]string{"data-stripe-summary": ""}})
	if minSummary == nil || !minSummary.HasClass("d-none") {
		t.Fatalf("expected hidden summary when product and price are omitted")
	}
	minEl := minWrap.FindOne(testkit.Query{Tag: "stripe-buy-button"})
	if minEl == nil || minEl.HasAttr("customer-email") || minEl.HasAttr("client-reference-id") {
		t.Fatalf("unexpected optional attrs on minimal <stripe-buy-button>: %+v", minEl)
	}

	// Pricing Table full-width layout and attributes
	tblSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "stripe_table"}, "#stripe_table")
	if !strings.Contains(tblSec.Text(), "Table intro.") {
		t.Fatal("#stripe_table missing rendered markdown intro 'Table intro.'")
	}
	tblWrap := testkit.MustFindOne(t, tblSec, testkit.Query{Tag: "div", Class: "syna-stripe--pricing-table"}, "tblWrap")
	if !tblWrap.HasClass("col-12") ||
		tblWrap.Attr("data-stripe-fragment") != "stripe_table" ||
		tblWrap.Attr("data-stripe-mode") != "pricing-table" {
		t.Fatalf("unexpected stripe_table wrapper: %+v", tblWrap.Attrs)
	}
	tblEl := testkit.MustFindOne(t, tblWrap, testkit.Query{Tag: "stripe-pricing-table"}, "stripe-pricing-table")
	if tblEl.Attr("pricing-table-id") != "prctbl_456" ||
		tblEl.Attr("publishable-key") != "pk_test_tbl" ||
		tblEl.Attr("customer-email") != "table@example.test" ||
		tblEl.Attr("client-reference-id") != "ref_tbl_1" {
		t.Fatalf("unexpected <stripe-pricing-table> element: %+v", tblEl.Attrs)
	}
	if ns := testkit.MustFindOne(t, tblSec, testkit.Query{Tag: "noscript"}, "tbl noscript"); !strings.Contains(ns.Text(), "JavaScript") {
		t.Fatalf("stripe_table <noscript> missing JavaScript notice: %q", ns.Text())
	}
	// Combined page must deduplicate buy-button.js, pricing-table.js, and syna-stripe.js (1 each).
	var combinedBuyJS, combinedTableJS, combinedSynaJS int
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		switch src := s.Attr("src"); {
		case src == "https://js.stripe.com/v3/buy-button.js":
			combinedBuyJS++
		case src == "https://js.stripe.com/v3/pricing-table.js":
			combinedTableJS++
		case strings.Contains(src, "syna-stripe"):
			combinedSynaJS++
		}
	}
	if combinedBuyJS != 1 || combinedTableJS != 1 || combinedSynaJS != 1 {
		t.Fatalf("combined stripe script counts: buy=%d table=%d syna=%d, want 1 each", combinedBuyJS, combinedTableJS, combinedSynaJS)
	}

	// Pricing-table-only page loads pricing-table.js and NOT buy-button.js or syna-stripe.js
	tblOnlyPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 10\n" +
			"publishable_key = \"pk_test_tbl\"\npricing_table_id = \"prctbl_only\"\n+++\n",
	})
	tblOnlyHTML := testkit.ReadPublicFile(t, tblOnlyPub, "index.html")
	tblOnlyDom := testkit.ParseHTML(tblOnlyHTML)
	var hasTableJS bool
	for _, s := range tblOnlyDom.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if src == "https://js.stripe.com/v3/pricing-table.js" {
			hasTableJS = true
			if !s.HasAttr("async") || s.HasAttr("defer") {
				t.Fatalf("pricing-table.js must have async and no defer: %+v", s.Attrs)
			}
		}
		if src == "https://js.stripe.com/v3/buy-button.js" || strings.Contains(src, "syna-stripe") {
			t.Fatalf("pricing-table-only page must not load buy-button.js or syna-stripe.js: %s", src)
		}
	}
	if !hasTableJS {
		t.Fatal("pricing-table-only page missing pricing-table.js")
	}

	// Buy-button-only page loads buy-button.js + syna-stripe.js and NOT pricing-table.js
	buyOnlyPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 10\n" +
			"publishable_key = \"pk_test_buy\"\nbuy_button_id = \"buy_btn_only\"\n+++\n",
	})
	buyOnlyDom := testkit.ParseHTML(testkit.ReadPublicFile(t, buyOnlyPub, "index.html"))
	var hasBuyJS, hasSynaStripeJS bool
	for _, s := range buyOnlyDom.FindAll(testkit.Query{Tag: "script"}) {
		src := s.Attr("src")
		if src == "https://js.stripe.com/v3/buy-button.js" {
			hasBuyJS = true
			if !s.HasAttr("async") || s.HasAttr("defer") {
				t.Fatalf("buy-button.js must have async and no defer: %+v", s.Attrs)
			}
		}
		if strings.Contains(src, "syna-stripe") {
			hasSynaStripeJS = true
		}
		if src == "https://js.stripe.com/v3/pricing-table.js" {
			t.Fatalf("buy-button-only page must not load pricing-table.js")
		}
	}
	if !hasBuyJS || !hasSynaStripeJS {
		t.Fatalf("buy-button-only page missing scripts (buyJS=%v, synaStripeJS=%v)", hasBuyJS, hasSynaStripeJS)
	}

	// Invalid configurations must fail build
	for _, tc := range []struct {
		name, fm, wantErr string
	}{
		{
			name:    "missing_publishable_key",
			fm:      "buy_button_id = \"buy_btn_1\"\n",
			wantErr: "requires 'publishable_key'",
		},
		{
			name:    "missing_both_ids",
			fm:      "publishable_key = \"pk_test_1\"\n",
			wantErr: "requires either 'buy_button_id' or 'pricing_table_id'",
		},
		{
			name:    "both_ids_configured",
			fm:      "publishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\npricing_table_id = \"prctbl_1\"\n",
			wantErr: "cannot configure both 'buy_button_id' and 'pricing_table_id'",
		},
		{
			name:    "legacy_post_url_hint",
			fm:      "post_url = \"/charge\"\nstripe_token = \"pk_old\"\n",
			wantErr: "removed in v0.19.0",
		},
		{
			name:    "legacy_keys_with_publishable_key_hint",
			fm:      "publishable_key = \"pk_test_1\"\npost_url = \"/charge\"\n",
			wantErr: "removed in v0.19.0",
		},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			errOut := testkit.BuildSiteExpectError(t, map[string]string{
				"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md":  "+++\nheadless = true\n+++\n",
				"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 10\n" + tc.fm + "+++\n",
			})
			if !strings.Contains(errOut, tc.wantErr) {
				t.Fatalf("%s: expected %q in error, got:\n%s", tc.name, tc.wantErr, errOut)
			}
		})
	}

	// Author-controlled quotes in attributes are safely escaped
	escPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 10\n" +
			"publishable_key = \"pk_test_esc\"\nbuy_button_id = \"buy_btn_esc\"\n" +
			"product = 'Pro \"Edition\"'\nprice = '$19 \"USD\"'\n" +
			"customer_email = 'a\"b@example.test'\nclient_reference_id = 'ref\"1'\n+++\n",
	})
	escHTML := testkit.ReadPublicFile(t, escPub, "index.html")
	testkit.AssertBalancedHTML(t, escHTML, "stripe/esc.html")
	escDom := testkit.ParseHTML(escHTML)
	escBtn := escDom.FindOne(testkit.Query{Tag: "stripe-buy-button"})
	if escBtn.Attr("customer-email") != `a"b@example.test` ||
		escBtn.Attr("client-reference-id") != `ref"1` {
		t.Fatalf("unexpected escaped attributes on <stripe-buy-button>: %+v", escBtn.Attrs)
	}
	if strings.TrimSpace(escDom.FindOne(testkit.Query{Attrs: map[string]string{"data-render": "product"}}).Text()) != `Pro "Edition"` {
		t.Fatalf("unexpected escaped product heading")
	}

	// disable_js = true omits <script> and web components and renders localized noscript message
	noJSPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\ndisable_js = true\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/buy.md": "+++\nfragment = \"stripe\"\nweight = 10\n" +
			"publishable_key = \"pk_test_nojs\"\nbuy_button_id = \"buy_btn_nojs\"\n+++\n",
		"content/_index/tbl.md": "+++\nfragment = \"stripe\"\nweight = 20\n" +
			"publishable_key = \"pk_test_nojs\"\npricing_table_id = \"prctbl_nojs\"\n+++\n",
	})
	noJSHTML := testkit.ReadPublicFile(t, noJSPub, "index.html")
	testkit.AssertBalancedHTML(t, noJSHTML, "stripe/nojs.html")
	noJSDom := testkit.ParseHTML(noJSHTML)
	if len(noJSDom.FindAll(testkit.Query{Tag: "stripe-buy-button"})) != 0 ||
		len(noJSDom.FindAll(testkit.Query{Tag: "stripe-pricing-table"})) != 0 {
		t.Fatal("disable_js=true must not render stripe web components")
	}
	for _, s := range noJSDom.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("type") != "application/ld+json" {
			t.Fatalf("disable_js=true emitted unexpected <script>: %+v", s.Attrs)
		}
	}
	notices := noJSDom.FindAll(testkit.Query{Tag: "p", Class: "syna-stripe-noscript"})
	if len(notices) != 2 {
		t.Fatalf("disable_js=true expected 2 .syna-stripe-noscript notices, got %d", len(notices))
	}
	for i, n := range notices {
		if !strings.Contains(n.Text(), "JavaScript") {
			t.Fatalf("disable_js=true notice[%d] missing JavaScript text: %q", i, n.Text())
		}
	}
}
