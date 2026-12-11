package fragments

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestStripeFragmentMultiSingleCustomModesAndValidationError(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stripe_multi.md": "+++\nfragment = \"stripe\"\nweight = 60\nbackground = \"secondary\"\ntitle = \"CHECKOUT_MULTI\"\n" +
			"post_url = \"/charge\"\nstripe_token = \"pk_test_123\"\nproduct = \"Widget\"\n" +
			"[user_input]\n  default = \"15.00\"\n  currencies = [\"usd\", \"eur\"]\n" +
			"[[prices]]\n  text = \"15.00$\"\n  currency = \"usd\"\n" +
			"[[prices]]\n  text = \"30.00$\"\n  currency = \"usd\"\n" +
			"[fields.email]\n  text = \"Billing Email\"\n+++\n",
		"content/_index/stripe_single.md": "+++\nfragment = \"stripe\"\nweight = 62\ntitle = \"CHECKOUT_SINGLE\"\n" +
			"post_url = \"/charge-single\"\nstripe_token = \"pk_test_456\"\nproduct = \"Single\"\n" +
			"[[prices]]\n  text = \"9.99$\"\n  currency = \"usd\"\n+++\n",
		"content/_index/stripe_custom_only.md": "+++\nfragment = \"stripe\"\nweight = 64\ntitle = \"CHECKOUT_CUSTOM\"\n" +
			"post_url = \"/charge-custom\"\nstripe_token = \"pk_test_789\"\nproduct = \"Donation\"\n" +
			"[user_input]\n  default = \"25.00\"\n  currencies = [\"eur\", \"usd\"]\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "stripe/index.html")
	dom := testkit.ParseHTML(html)

	// Multi-price + user_input
	sMulti := dom.FindOne(testkit.Query{Tag: "section", ID: "stripe_multi"}).FindOne(testkit.Query{Tag: "form", ID: "payment-form-stripe_multi"})
	if sMulti.Attr("action") != "/charge" ||
		sMulti.FindOne(testkit.Query{Tag: "input", ID: "email"}).Attr("placeholder") != "Billing Email" ||
		sMulti.FindOne(testkit.Query{Tag: "div", ID: "card-element"}) == nil {
		t.Fatal("unexpected stripe_multi form")
	}
	var priceVals []string
	for _, inp := range sMulti.FindAll(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "price_text"}}) {
		priceVals = append(priceVals, inp.Attr("value"))
	}
	if !slices.Equal(priceVals, []string{"15.00$", "30.00$"}) {
		t.Fatalf("stripe_multi prices = %v", priceVals)
	}
	for _, lbl := range sMulti.FindAll(testkit.Query{Tag: "label"}) {
		if !lbl.HasClass("btn-primary") {
			t.Fatalf("expected btn-primary on stripe_multi label")
		}
	}
	var currVals []string
	for _, d := range sMulti.FindAll(testkit.Query{Tag: "div", Class: "dropdown-item"}) {
		currVals = append(currVals, d.Attr("data-value"))
	}
	if !slices.Equal(currVals, []string{"usd", "eur"}) {
		t.Fatalf("stripe_multi currencies = %v", currVals)
	}
	if !sMulti.FindOne(testkit.Query{Tag: "div", Class: "price-input"}).HasClass("hidden") ||
		sMulti.FindOne(testkit.Query{Attrs: map[string]string{"data-action": "toggle-price-change"}}) == nil ||
		sMulti.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_value"}}).Attr("value") != "false" ||
		!strings.Contains(html, "pk_test_123") {
		t.Fatal("unexpected stripe_multi custom toggle / token")
	}

	// Single-price only
	sSingle := dom.FindOne(testkit.Query{Tag: "section", ID: "stripe_single"}).FindOne(testkit.Query{Tag: "form", ID: "payment-form-stripe_single"})
	if sSingle.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_value"}}).Attr("value") != "false" ||
		sSingle.FindOne(testkit.Query{Tag: "div", Class: "hidden"}) == nil ||
		sSingle.FindOne(testkit.Query{Attrs: map[string]string{"data-action": "toggle-price-change"}}) != nil {
		t.Fatal("unexpected stripe_single mode")
	}

	// User-input only
	sCustom := dom.FindOne(testkit.Query{Tag: "section", ID: "stripe_custom_only"}).FindOne(testkit.Query{Tag: "form", ID: "payment-form-stripe_custom_only"})
	priceIn := sCustom.FindOne(testkit.Query{Tag: "div", Class: "price-input"})
	currToggle := sCustom.FindOne(testkit.Query{Tag: "div", Class: "currency-change"})
	if sCustom.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_value"}}).Attr("value") != "true" ||
		priceIn == nil || priceIn.HasClass("hidden") ||
		currToggle.Attr("data-value") != "eur" || strings.TrimSpace(currToggle.Text()) != "€" {
		t.Fatal("unexpected stripe_custom_only mode")
	}
	customPriceInput := sCustom.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "custom_price_text"}})
	customPriceErr := sCustom.FindOne(testkit.Query{Tag: "div", ID: "custom-price-error"})
	if customPriceInput == nil || customPriceInput.Attr("data-validation") != "price" ||
		strings.TrimSpace(customPriceInput.Attr("data-validation-error-msg")) == "" ||
		customPriceErr == nil || !customPriceErr.HasAttr("data-error") {
		t.Fatal("stripe_custom_only missing custom price validation attributes or #custom-price-error")
	}

	// Invalid single-price + user_input must fail build
	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 10\n" +
			"post_url = \"/charge\"\nstripe_token = \"pk_test_123\"\nproduct = \"Widget\"\n" +
			"[user_input]\n  default = \"15.00\"\n  currencies = [\"usd\"]\n" +
			"[[prices]]\n  text = \"15.00$\"\n  currency = \"usd\"\n+++\n",
	})
	if !strings.Contains(errOut, "You have configured both") {
		t.Fatalf("expected invalid stripe config error, got:\n%s", errOut)
	}

	// Author-controlled quotes in placeholder and JS config are safely escaped
	escPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 10\n" +
			"post_url = \"/charge\"\nstripe_token = \"pk_test_123\"\nproduct = 'Pro \"Edition\"'\n" +
			"[[prices]]\n  text = \"10$\"\n  currency = \"usd\"\n" +
			"[fields.email]\n  text = 'Email \"here\"'\n+++\n",
	})
	escHTML := testkit.ReadPublicFile(t, escPub, "index.html")
	testkit.AssertBalancedHTML(t, escHTML, "stripe/esc.html")
	escDom := testkit.ParseHTML(escHTML)
	if escDom.FindOne(testkit.Query{Tag: "input", ID: "email"}).Attr("placeholder") != `Email "here"` {
		t.Fatalf("unexpected escaped email placeholder")
	}
	if !strings.Contains(escHTML, `product: "Pro \u0022Edition\u0022"`) {
		t.Fatalf("expected JS-escaped product string in stripe config:\n%s", escHTML)
	}
}
