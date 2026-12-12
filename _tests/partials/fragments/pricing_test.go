package fragments

import (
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
			"button_text = \"Buy Enterprise\"\nbuy_button_id = \"buy_btn_ent\"\nclient_reference_id = \"ref_ent\"\n" +
			"[[features]]\n  text = \"All\"\n  icon = \"fas fa-check\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "pricing/index.html")
	dom := testkit.ParseHTML(html)

	pricing := dom.FindOne(testkit.Query{Tag: "section", ID: "pricing"})
	if pricing == nil || pricing.FindOne(testkit.Query{Tag: "div", Class: "pt-4"}) == nil {
		t.Fatal("missing #pricing or intro .pt-4")
	}
	plans := pricing.FindAll(testkit.Query{Tag: "div", Class: "pricing-plan"})
	if len(plans) != 3 {
		t.Fatalf("expected 3 pricing plans, got %d", len(plans))
	}
	titles := []string{
		strings.TrimSpace(plans[0].FindOne(testkit.Query{Tag: "h4"}).Text()),
		strings.TrimSpace(plans[1].FindOne(testkit.Query{Tag: "h4"}).Text()),
		strings.TrimSpace(plans[2].FindOne(testkit.Query{Tag: "h4"}).Text()),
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
		strings.TrimSpace(plans[1].FindOne(testkit.Query{Tag: "h2", Class: "pricing-card-title"}).Text()) != "$19/mo" {
		t.Fatal("unexpected pro plan card styling/title")
	}
	proBtn := plans[1].FindOne(testkit.Query{Tag: "a", Class: "btn"})
	wantArgs := "title:Pro Plan,price:$19,currency:,product:Pro Plan,description:Best"
	if proBtn.Attr("data-event-args") != wantArgs {
		t.Fatalf("pro button data-event-args = %q, want %q", proBtn.Attr("data-event-args"), wantArgs)
	}
	if plans[1].FindOne(testkit.Query{Tag: "i", Class: "red"}) == nil {
		t.Fatal("expected .red feature icon in pro plan")
	}

	entBtn := plans[2].FindOne(testkit.Query{Tag: "a", Class: "btn"})
	wantEntArgs := "title:Enterprise Plan,price:$99,currency:,product:Enterprise Plan,description:Custom,buy_button_id:buy_btn_ent,client_reference_id:ref_ent"
	if entBtn.Attr("data-event-args") != wantEntArgs {
		t.Fatalf("enterprise button data-event-args = %q, want %q", entBtn.Attr("data-event-args"), wantEntArgs)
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
