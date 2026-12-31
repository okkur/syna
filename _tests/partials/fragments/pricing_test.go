package fragments

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestPricingFragmentSortingHighlightAndEvents(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/pricing.md": "+++\nfragment = \"pricing\"\nweight = 50\ntitle = \"PRICING\"\n+++\nPricing intro text\n",
		"content/_index/pricing/b_pro.md": "+++\nweight = 20\ntitle = \"Pro Plan\"\nsubtitle = \"Best\"\nprice = \"$19\"\nprice_text = \"$19/mo\"\n" +
			"highlight = true\nheader_bg = \"dark\"\nheader_text_color = \"warning\"\nbg = \"white\"\n" +
			"button_text = \"Buy Pro\"\n" +
			"[[features]]\n  text = \"Unlimited\"\n  icon = \"fas fa-check\"\n" +
			"[[features]]\n  text = \"No Ads\"\n  icon = \"fas fa-times red\"\n+++\n",
		"content/_index/pricing/a_starter.md": "+++\nweight = 10\ntitle = \"Starter Plan\"\nprice = \"$5\"\n" +
			"button_text = \"Go Starter\"\nbutton_url = \"/signup\"\n" +
			"[[features]]\n  text = \"Basic\"\n  icon = \"fas fa-check\"\n+++\n",
		"content/_index/pricing/c_enterprise.md": "+++\nweight = 30\ntitle = \"Enterprise Plan\"\nsubtitle = \"Custom\"\nprice = \"$99\"\n" +
			"button_text = \"Buy Enterprise\"\nbuy_button_id = \"buy_btn_ent\"\nclient_reference_id = \"ref_ent\"\ncustomer_email = \"ignored@example.test\"\n" +
			"[[features]]\n  text = \"All\"\n  icon = \"fas fa-check\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "pricing/index.html")
	dom := testkit.ParseHTML(html)

	pricing := dom.FindOne(testkit.Query{Tag: "section", ID: "pricing"})
	if pricing == nil || pricing.FindOne(testkit.Query{Tag: "div", Class: "pt-4"}) == nil {
		t.Fatal("missing #pricing or intro .pt-4")
	}
	if !strings.Contains(pricing.Text(), "Pricing intro text") {
		t.Fatal("expected pricing fragment markdown body 'Pricing intro text' to render")
	}
	plans := pricing.FindAll(testkit.Query{Tag: "div", Class: "pricing-plan"})
	if len(plans) != 3 {
		t.Fatalf("expected 3 pricing plans, got %d", len(plans))
	}
	titles := []string{
		strings.TrimSpace(plans[0].FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text()),
		strings.TrimSpace(plans[1].FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text()),
		strings.TrimSpace(plans[2].FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text()),
	}
	if !slices.Equal(titles, []string{"Starter Plan", "Pro Plan", "Enterprise Plan"}) {
		t.Fatalf("pricing plan order = %v", titles)
	}

	starterBtn := plans[0].FindOne(testkit.Query{Tag: "a", Class: "btn"})
	if starterBtn.Attr("href") != "/signup" || starterBtn.HasAttr("data-event-args") {
		t.Fatalf("unexpected starter button: %+v", starterBtn.Attrs)
	}

	if !plans[1].HasClass("pricing-plan-highlight") ||
		!plans[1].FindOne(testkit.Query{Tag: "div", Class: "card-header"}).HasClass("bg-dark") ||
		!plans[1].FindOne(testkit.Query{Tag: "div", Class: "card-header"}).HasClass("text-warning") ||
		!plans[1].FindOne(testkit.Query{Tag: "div", Class: "card-body"}).HasClass("bg-white") ||
		strings.TrimSpace(plans[1].FindOne(testkit.Query{Tag: "div", Class: "pricing-card-title"}).Text()) != "$19/mo" {
		t.Fatal("unexpected pro plan card styling/title")
	}
	proBtn := plans[1].FindOne(testkit.Query{Tag: "button", Class: "btn"})
	if proBtn == nil || proBtn.Attr("type") != "button" || proBtn.HasAttr("href") {
		t.Fatalf("pro event-only button should be <button type=\"button\"> without href: %+v", proBtn)
	}
	if plans[1].FindOne(testkit.Query{Tag: "a", Class: "btn"}) != nil {
		t.Fatal("pro event-only plan must not emit <a class=\"btn\">")
	}
	wantArgs := "title:Pro Plan,price:$19,currency:,product:Pro Plan,description:Best"
	if proBtn.Attr("data-event-args") != wantArgs {
		t.Fatalf("pro button data-event-args = %q, want %q", proBtn.Attr("data-event-args"), wantArgs)
	}
	var proPayload map[string]string
	if err := json.Unmarshal([]byte(proBtn.Attr("data-event-payload")), &proPayload); err != nil {
		t.Fatalf("invalid pro data-event-payload JSON: %v", err)
	}
	if proPayload["title"] != "Pro Plan" || proPayload["price"] != "$19" || proPayload["description"] != "Best" {
		t.Fatalf("unexpected pro data-event-payload: %#v", proPayload)
	}
	proIcons := plans[1].FindAll(testkit.Query{Tag: "i"})
	if len(proIcons) != 2 {
		t.Fatalf("expected 2 feature icons in pro plan, got %d", len(proIcons))
	}
	if plans[1].FindOne(testkit.Query{Tag: "i", Class: "red"}) == nil {
		t.Fatal("expected .red feature icon in pro plan")
	}
	for _, ic := range proIcons {
		if ic.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=true on pricing feature icon, got %+v", ic.Attrs)
		}
	}

	entBtn := plans[2].FindOne(testkit.Query{Tag: "button", Class: "btn"})
	if entBtn == nil || entBtn.Attr("type") != "button" || entBtn.HasAttr("href") {
		t.Fatalf("enterprise event-only button should be <button type=\"button\"> without href: %+v", entBtn)
	}
	wantEntArgs := "title:Enterprise Plan,price:$99,currency:,product:Enterprise Plan,description:Custom,buy_button_id:buy_btn_ent,client_reference_id:ref_ent"
	if entBtn.Attr("data-event-args") != wantEntArgs {
		t.Fatalf("enterprise button data-event-args = %q, want %q", entBtn.Attr("data-event-args"), wantEntArgs)
	}
	var entPayload map[string]string
	if err := json.Unmarshal([]byte(entBtn.Attr("data-event-payload")), &entPayload); err != nil {
		t.Fatalf("invalid enterprise data-event-payload JSON: %v", err)
	}
	if entPayload["buy_button_id"] != "buy_btn_ent" || entPayload["client_reference_id"] != "ref_ent" {
		t.Fatalf("unexpected enterprise data-event-payload: %#v", entPayload)
	}
	if _, hasEmail := entPayload["customer_email"]; hasEmail {
		t.Fatalf("enterprise data-event-payload must not include customer_email: %#v", entPayload)
	}

	hasPricingJS := false
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-pricing") {
			hasPricingJS = true
			break
		}
	}
	if !hasPricingJS {
		t.Fatal("missing syna-pricing script")
	}
}

func TestPricingEscapesQuotesCommasColonsAndNumericPrice(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/p.v1.md":    "+++\nfragment = \"pricing\"\nweight = 10\ntitle = \"SPECIAL\"\n+++\nIntro markdown.\n",
		"content/_index/p.v1/a.md": "+++\nweight = 10\ntitle = 'Pro: \"Annual\"'\nsubtitle = \"Best, value\"\nprice = 42\nbutton_text = \"Buy\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "pricing-special/index.html")
	if strings.Contains(html, "%!s(") {
		t.Fatal("pricing emitted Go %!s format error for numeric price")
	}
	dom := testkit.ParseHTML(html)
	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "p-v1"})
	if sec == nil || !strings.Contains(sec.Text(), "Intro markdown.") {
		t.Fatal("missing sanitized #p-v1 section or intro markdown")
	}
	btn := sec.FindOne(testkit.Query{Tag: "button", Class: "btn"})
	if btn == nil || btn.Attr("type") != "button" || btn.HasAttr("annual") {
		t.Fatalf("data-event-args attribute breakout or missing button: %+v", btn)
	}
	rawPayload := btn.Attr("data-event-payload")
	var payload map[string]string
	if err := json.Unmarshal([]byte(rawPayload), &payload); err != nil {
		t.Fatalf("invalid data-event-payload JSON %q: %v", rawPayload, err)
	}
	if payload["title"] != `Pro: "Annual"` || payload["price"] != "42" || payload["description"] != "Best, value" {
		t.Fatalf("unexpected data-event-payload: %#v", payload)
	}
	if !strings.Contains(html, `document.getElementById("p-v1")`) {
		t.Fatal("expected sanitized getElementById(\"p-v1\") in pricing click script")
	}
}

func TestPricingZeroPriceScopedMultipleInstancesDigitIDAndDisableJS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/1-pricing.md":    "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
		"content/_index/1-pricing/free.md": "+++\nweight = 10\ntitle = \"Free\"\nprice = 0\nbutton_text = \"Start\"\n+++\n",
		"content/_index/pricing_b.md":    "+++\nfragment = \"pricing\"\nweight = 20\n+++\n",
		"content/_index/pricing_b/pro.md": "+++\nweight = 10\ntitle = \"Pro\"\nprice = 10\nbutton_text = \"Buy\"\n+++\n",
		"content/nojs/index.md":          "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/pricing.md":        "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
		"content/nojs/pricing/p1.md":     "+++\nweight = 10\ntitle = \"Plan\"\nprice = 5\nbutton_text = \"Select\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "pricing-edge/index.html")
	dom := testkit.ParseHTML(html)
	freeSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "1-pricing"}, "#1-pricing")
	if gotPrice := strings.TrimSpace(testkit.MustFindOne(t, freeSec, testkit.Query{Tag: "div", Class: "pricing-card-title"}, "free price title").Text()); gotPrice != "0" {
		t.Fatalf("zero-price .pricing-card-title = %q, want \"0\"", gotPrice)
	}
	freeBtn := testkit.MustFindOne(t, freeSec, testkit.Query{Tag: "button", Attrs: map[string]string{"type": "button"}}, "free btn")
	if !strings.Contains(freeBtn.Attr("data-event-args"), "price:0") {
		t.Fatalf("expected price:0 in data-event-args, got %+v", freeBtn.Attrs)
	}
	var payload map[string]string
	if err := json.Unmarshal([]byte(freeBtn.Attr("data-event-payload")), &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if payload["price"] != "0" {
		t.Fatalf("expected price=\"0\" in JSON payload, got %#v", payload)
	}
	if !strings.Contains(html, `document.getElementById("1-pricing")`) || !strings.Contains(html, `document.getElementById("pricing_b")`) {
		t.Fatal("expected scoped getElementById scripts for both pricing fragments")
	}
	pricingScripts := 0
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-pricing") {
			pricingScripts++
		}
	}
	if pricingScripts != 1 {
		t.Fatalf("expected 1 syna-pricing script, got %d", pricingScripts)
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "pricing-nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	nojsSec := testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "section", ID: "pricing"}, "nojs #pricing")
	if !strings.Contains(nojsSec.Text(), "Plan") {
		t.Fatal("disable_js = true pricing section should still render plan content")
	}
	if nojsSec.FindOne(testkit.Query{Tag: "button"}) != nil {
		t.Fatal("disable_js = true event-only pricing plan must not emit dead <button>")
	}
	if strings.Contains(nojsHTML, "pricing:change") || strings.Contains(nojsHTML, "syna-pricing") {
		t.Fatal("disable_js = true page should omit pricing inline script and syna-pricing bundle")
	}
}

func TestPricingTargetFallbackAndAnchorClass(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/pricing.md":     "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
		"content/_index/pricing/p1.md":  "+++\nweight = 10\ntitle = \"P1\"\nprice = \"$5\"\nbutton_text = \"Go\"\nbutton_url = \"#signup\"\ntarget = \"_blank\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	a := dom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#signup"}})
	if a == nil || !a.HasClass("anchor") || a.Attr("target") != "_blank" || a.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("expected #signup link with .anchor and target=_blank rel=noopener noreferrer, got %+v", a)
	}
}

func TestPricingSelectPlanLocalizedFallback(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"
	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.de.md":            "+++\ntitle = \"Start\"\n+++\n",
		"content/_index/index.de.md":      "+++\nheadless = true\n+++\n",
		"content/_index/pricing.de.md":    "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
		"content/_index/pricing/p1.de.md": "+++\nweight = 10\nprice = \"€9\"\nbutton_text = \"\"\n+++\n",
	}, testkit.WithExtraConfig(langCfg))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "de/index.html"))
	btn := dom.FindOne(testkit.Query{Tag: "section", ID: "pricing"}).FindOne(testkit.Query{Tag: "button", Class: "btn"})
	if btn == nil || btn.Attr("aria-label") != "Tarif auswählen" {
		t.Fatalf("expected DE pricing select_plan aria-label='Tarif auswählen', got %+v", btn)
	}
}
