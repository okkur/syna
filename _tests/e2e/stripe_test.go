package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestStripeEmbedsAndPricingEvents(t *testing.T) {
	t.Run("ShowcaseMountsBuyButtonAndPricingTableWithZeroOverflow", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/stripe/")

		// Pre-consent: both Stripe fragments show facades, zero mounted web components, zero overflow.
		b.WaitCount(`[data-consent-facade][data-consent-service="stripe"]`, 2)
		b.WaitCount(`stripe-buy-button`, 0)
		b.WaitCount(`stripe-pricing-table`, 0)
		var preMounts int
		b.Eval(`Array.isArray(window.__stripeMounts) ? window.__stripeMounts.length : 0`, &preMounts)
		if preMounts != 0 {
			t.Fatalf("expected 0 pre-consent Stripe mounts, got %d", preMounts)
		}
		for _, vp := range [][2]int{{1280, 900}, {375, 667}} {
			b.SetViewport(vp[0], vp[1])
			var overflow bool
			b.Eval("document.documentElement.scrollWidth > window.innerWidth", &overflow)
			if overflow {
				t.Fatalf("pre-consent horizontal overflow on /fragments/stripe/ at %dx%d", vp[0], vp[1])
			}
		}

		// Allow Stripe via inline facade -> unlocks both fragments.
		b.Click(`#stripe [data-consent-allow-service="stripe"]`)

		type stripeMount struct {
			Type              string `json:"type"`
			BuyButtonID       string `json:"buyButtonId"`
			PricingTableID    string `json:"pricingTableId"`
			PublishableKey    string `json:"publishableKey"`
			ClientReferenceID string `json:"clientReferenceId"`
			Fragment          string `json:"fragment"`
		}

		b.WaitUntil("both stripe web components mounted with shadow roots", 0, func() (bool, string) {
			var res struct {
				Mounts     []stripeMount `json:"mounts"`
				BuyShadow  bool          `json:"buyShadow"`
				TblShadow  bool          `json:"tblShadow"`
			}
			b.Eval(`(() => {
				const buy = document.querySelector('#stripe stripe-buy-button');
				const tbl = document.querySelector('#stripe-pricing-table stripe-pricing-table');
				return {
					mounts: Array.isArray(window.__stripeMounts) ? window.__stripeMounts : [],
					buyShadow: Boolean(buy && buy.shadowRoot && buy.shadowRoot.querySelector('[data-mock-buy-button]')),
					tblShadow: Boolean(tbl && tbl.shadowRoot && tbl.shadowRoot.querySelector('[data-mock-pricing-table]')),
				};
			})()`, &res)
			return res.BuyShadow && res.TblShadow && len(res.Mounts) >= 2, fmt.Sprintf("res=%+v", res)
		})

		b.WaitTextEquals(`#stripe [data-render="product"]`, "Starter Plan")
		b.WaitTextEquals(`#stripe [data-render="price-value"]`, "$9.99/mo")

		for _, vp := range [][2]int{{1280, 900}, {375, 667}} {
			b.SetViewport(vp[0], vp[1])
			var overflow bool
			b.Eval("document.documentElement.scrollWidth > window.innerWidth", &overflow)
			if overflow {
				t.Fatalf("horizontal overflow on /fragments/stripe/ at %dx%d", vp[0], vp[1])
			}
		}
	})

	t.Run("PaymentURLEventAndPlanSelectCascadeRemountBuyButton", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/?event=pricing:change&product=Starting%20plan&price=$9.99/mo&buy_button_id=buy_btn_starter")

		// Summary updates immediately even BEFORE consent.
		b.WaitTextEquals(`#stripe [data-render="product"]`, "Starting plan")
		b.WaitTextEquals(`#stripe [data-render="price-value"]`, "$9.99/mo")
		b.WaitCount(`#stripe [data-consent-facade][data-consent-service="stripe"]`, 1)
		b.Click(`#stripe [data-consent-allow-service="stripe"]`)
		b.WaitUntil("buy-button remounted with buy_btn_starter", 0, func() (bool, string) {
			var info struct {
				Attr      string `json:"attr"`
				ShadowBtn string `json:"shadowBtn"`
				Mounts    int    `json:"mounts"`
			}
			b.Eval(`(() => {
				const el = document.querySelector('#stripe stripe-buy-button');
				const btn = el && el.shadowRoot ? el.shadowRoot.querySelector('[data-mock-buy-button]') : null;
				const mounts = (window.__stripeMounts || []).filter(m => m.buyButtonId === 'buy_btn_starter').length;
				return {
					attr: el ? el.getAttribute('buy-button-id') || '' : '',
					shadowBtn: btn ? btn.getAttribute('data-mock-buy-button') || '' : '',
					mounts,
				};
			})()`, &info)
			return info.Attr == "buy_btn_starter" && info.ShadowBtn == "buy_btn_starter" && info.Mounts == 1, fmt.Sprintf("%+v", info)
		})

		// plan:select selects pricing card AND cascades pricing:change to #stripe
		var planInfo struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		}
		b.Eval(`(() => {
			const card = document.querySelectorAll('[data-pricing-plan]')[1] || document.querySelector('[data-pricing-plan]');
			return {
				id: card?.getAttribute('data-pricing-plan') || '',
				title: card?.querySelector('h4, .h4')?.textContent?.trim() || '',
			};
		})()`, &planInfo)
		if planInfo.ID == "" || planInfo.Title == "" {
			t.Fatalf("missing pricing plan card: %+v", planInfo)
		}

		b.Eval(fmt.Sprintf("window.syna.stream.publish('plan:select', { plan: %q })", planInfo.ID), nil)
		b.WaitHasClass(fmt.Sprintf(`[data-pricing-plan="%s"]`, planInfo.ID), "selected")
		b.WaitTextEquals(`#stripe [data-render="product"]`, planInfo.Title)
		b.WaitTextEquals(`#stripe [data-render="price-value"]`, "$19.99/mo")
		b.WaitUntil("buy-button remounted with buy_btn_premium", 0, func() (bool, string) {
			var got string
			b.Eval(`(() => {
				const el = document.querySelector('#stripe stripe-buy-button');
				const btn = el && el.shadowRoot ? el.shadowRoot.querySelector('[data-mock-buy-button]') : null;
				return btn ? btn.getAttribute('data-mock-buy-button') || '' : '';
			})()`, &got)
			return got == "buy_btn_premium", fmt.Sprintf("shadow buy_button_id=%q", got)
		})
	})

	t.Run("TargetedFragmentRefAttrSummaryHidingAndReducedMotion", func(t *testing.T) {
		stripeSrc, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", "stripe.html"))
		if err != nil {
			t.Fatal(err)
		}
		stripePatched := strings.ReplaceAll(string(stripeSrc), "https://js.stripe.com/v3/buy-button.js", "/__mock__/stripe-buy-button.js")
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"layouts/partials/fragments/stripe.html": stripePatched,
			"content/_index.md":                     "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":               "+++\nheadless = true\n+++\n",
			"content/_index/stripe_a.md": "+++\nfragment = \"stripe\"\nweight = 10\n" +
				"publishable_key = \"pk_test_multi\"\nbuy_button_id = \"buy_btn_a\"\n" +
				"product = \"Plan A\"\nprice = \"$10\"\n+++\n",
			"content/_index/stripe_b.md": "+++\nfragment = \"stripe\"\nweight = 20\n" +
				"publishable_key = \"pk_test_multi\"\nbuy_button_id = \"buy_btn_b\"\n" +
				"product = \"Plan B\"\nprice = \"$20\"\n+++\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount(`[data-consent-facade][data-consent-service="stripe"]`, 2)
		b.Click(`#stripe_a [data-consent-allow-service="stripe"]`)
		b.WaitCount(`stripe-buy-button`, 2)

		// Target only stripe_b with client_reference_id (and confirm customer_email is ignored)
		b.Eval(`window.syna.stream.publish('pricing:change', {
			fragment: 'stripe_b',
			product: 'Plan B Pro',
			price: '$29',
			buy_button_id: 'buy_btn_b2',
			customer_email: 'ignored@example.test',
			client_reference_id: 'ref_vip_42'
		})`, nil)

		b.WaitTextEquals(`#stripe_b [data-render="product"]`, "Plan B Pro")
		b.WaitTextEquals(`#stripe_b [data-render="price-value"]`, "$29")
		b.WaitTextEquals(`#stripe_a [data-render="product"]`, "Plan A")
		b.WaitAttr(`#stripe_a stripe-buy-button`, "buy-button-id", "buy_btn_a")
		b.WaitAttr(`#stripe_b stripe-buy-button`, "buy-button-id", "buy_btn_b2")
		b.WaitAttr(`#stripe_b stripe-buy-button`, "client-reference-id", "ref_vip_42")
		var hasEmailAttr bool
		b.Eval(`(() => {
			const wrap = document.querySelector('#stripe_b .syna-stripe');
			const btn = document.querySelector('#stripe_b stripe-buy-button');
			return Boolean((wrap && wrap.hasAttribute('data-customer-email')) || (btn && btn.hasAttribute('customer-email')));
		})()`, &hasEmailAttr)
		if hasEmailAttr {
			t.Fatal("stripe_b must not set data-customer-email or customer-email")
		}

		// Clearing product & price hides summary cleanly
		b.Eval(`window.syna.stream.publish('pricing:change', {
			fragment: 'stripe_a',
			product: '',
			price: ''
		})`, nil)
		b.WaitHasClass(`#stripe_a [data-stripe-summary]`, "d-none")

		// Explicit empty buy_button_id unmounts stale <stripe-buy-button>
		b.Eval(`window.syna.stream.publish('pricing:change', {
			fragment: 'stripe_b',
			product: 'Custom Quote',
			price: 'Contact us',
			buy_button_id: ''
		})`, nil)
		b.WaitTextEquals(`#stripe_b [data-render="product"]`, "Custom Quote")
		b.WaitCount(`#stripe_b stripe-buy-button`, 0)

		// Real prefers-reduced-motion: reduce uses 'auto' scroll behavior
		b.SetReducedMotion(true)
		t.Cleanup(func() { b.SetReducedMotion(false) })
		b.Eval(`(() => {
			window.__scrollCalls = [];
			const el = document.querySelector('#stripe_b .syna-stripe');
			const origScroll = el.scrollIntoView;
			el.scrollIntoView = function(opts) {
				window.__scrollCalls.push(opts);
				return origScroll.call(this, opts);
			};
			window.syna.stream.publish('pricing:change', { fragment: 'stripe_b', price: '$30' });
		})()`, nil)
		b.WaitTextEquals(`#stripe_b [data-render="price-value"]`, "$30")
		var scrollBehavior string
		b.Eval(`(window.__scrollCalls && window.__scrollCalls[0] && window.__scrollCalls[0].behavior) || ''`, &scrollBehavior)
		if scrollBehavior != "auto" {
			t.Fatalf("reduced-motion scrollIntoView behavior = %q, want auto", scrollBehavior)
		}
	})

	t.Run("UrlEventOptOutBuyButtonAllowlistAndStaticClientRef", func(t *testing.T) {
		stripeSrc, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", "stripe.html"))
		if err != nil {
			t.Fatal(err)
		}
		stripePatched := strings.ReplaceAll(string(stripeSrc), "https://js.stripe.com/v3/buy-button.js", "/__mock__/stripe-buy-button.js")
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"layouts/partials/fragments/stripe.html": stripePatched,
			"content/_index.md":                     "+++\ntitle = \"StripeGuards\"\n+++\n",
			"content/_index/index.md":               "+++\nheadless = true\n+++\n",
			"content/_index/s_guarded.md": "+++\nfragment = \"stripe\"\nweight = 10\nconsent = false\n" +
				"publishable_key = \"pk_test_g\"\n" +
				"buy_button_id = \"buy_btn_orig\"\n" +
				"client_reference_id = \"ref_static\"\n" +
				"allowed_buy_button_ids = [\"buy_btn_allowed\"]\n" +
				"product = \"Original\"\nprice = \"$10\"\n+++\n",
			"content/_index/s_nourl.md": "+++\nfragment = \"stripe\"\nweight = 20\nconsent = false\n" +
				"allow_url_events = false\n" +
				"publishable_key = \"pk_test_n\"\n" +
				"buy_button_id = \"buy_btn_locked\"\n" +
				"product = \"Locked\"\nprice = \"$20\"\n+++\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		// Base64 of "?event=pricing:change&product=Spoof&buy_button_id=buy_btn_evil&client_reference_id=ref_evil"
		b.Visit("/?e=P2V2ZW50PXByaWNpbmc6Y2hhbmdlJnByb2R1Y3Q9U3Bvb2YmYnV5X2J1dHRvbl9pZD1idXlfYnRuX2V2aWwmY2xpZW50X3JlZmVyZW5jZV9pZD1yZWZfZXZpbA==")

		b.WaitAttr("#s_guarded stripe-buy-button", "buy-button-id", "buy_btn_orig")
		b.WaitAttr("#s_guarded stripe-buy-button", "client-reference-id", "ref_static")
		b.WaitTextEquals(`#s_nourl [data-render="product"]`, "Locked")
		b.WaitAttr("#s_nourl stripe-buy-button", "buy-button-id", "buy_btn_locked")

		// Allowlisted buy_button_id via in-page publish works; non-allowlisted stays blocked.
		b.Eval(`window.syna.stream.publish('pricing:change', { fragment: 's_guarded', buy_button_id: 'buy_btn_allowed', client_reference_id: 'ref_inpage' })`, nil)
		b.WaitAttr("#s_guarded stripe-buy-button", "buy-button-id", "buy_btn_allowed")
		b.WaitAttr("#s_guarded stripe-buy-button", "client-reference-id", "ref_inpage")
		b.Eval(`window.syna.stream.publish('pricing:change', { fragment: 's_guarded', buy_button_id: 'buy_btn_evil' })`, nil)
		b.WaitAttr("#s_guarded stripe-buy-button", "buy-button-id", "buy_btn_allowed")
	})
}
