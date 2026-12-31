package e2e

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEvents(t *testing.T) {
	t.Run("FocusStripeFormAndUpdateProductPrice", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/")
		b.Click("a[href$='/dev/events/payment?event=pricing:change&product=Starting%20plan&price=$9.99/mo&buy_button_id=buy_btn_starter']")

		b.WaitTextEquals("#stripe [data-render='product']", "Starting plan")
		b.WaitTextEquals("#stripe [data-render='price-value']", "$9.99/mo")
		b.Click("#stripe [data-consent-load-once]")
		b.WaitAttr("#stripe stripe-buy-button", "buy-button-id", "buy_btn_starter")
	})

	t.Run("FocusContactFormAndPopulateMessage", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/")
		b.Click("a[href$='/dev/events/payment?e=P2V2ZW50PWNvbnRhY3Q6dXBkYXRlJm1lc3NhZ2U9VGl0bGU6IExldCdzIG5lZ290aWF0ZQpQbGFuOiBFbnRlcnByaXNlIHBsYW4KWW91ciBtZXNzYWdlOgo=']")

		b.WaitFocused("#contact input[name=name]")
		b.WaitValue(
			"#contact textarea[name=message]",
			"Title: Let's negotiate\nPlan: Enterprise plan\nYour message:\n",
		)
	})

	t.Run("RetriggerContactUpdateOverwritesWithoutDuplicatingTextarea", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/")

		b.Eval(`window.syna.stream.publish('contact:update', { name: 'Alice', email: 'a@b.test', phone: '111', message: 'First\nMsg' })`, nil)
		b.WaitValue("#contact input[name=name]", "Alice")
		b.WaitValue("#contact textarea[name=message]", "First\nMsg")

		b.Eval(`window.syna.stream.publish('contact:update', { name: 'Bob', email: 'b@c.test', phone: '222', message: 'Second Msg' })`, nil)
		b.WaitValue("#contact input[name=name]", "Bob")
		b.WaitValue("#contact input[name=email]", "b@c.test")
		b.WaitValue("#contact input[name=phone]", "222")
		b.WaitValue("#contact textarea[name=message]", "Second Msg")

		b.Eval(`window.syna.stream.publish('contact:update', { message: 'Third Only' })`, nil)
		b.WaitValue("#contact textarea[name=message]", "Third Only")
	})

	t.Run("ColdNavigationBase64ReplayAndDirectDataEventArgsClick", func(t *testing.T) {
		b := newBrowser(t)
		b64 := base64.StdEncoding.EncodeToString([]byte("?event=contact:update&message=Can we talk? Yes"))
		b.Visit("/dev/events/payment/?e=" + b64)
		b.WaitValue("#contact textarea[name=message]", "Can we talk? Yes")

		b.Click(`[data-pricing-plan] .btn[data-event-args]`)
		b.WaitTextEquals(`#stripe [data-render="product"]`, "Premium plan")
		b.WaitTextEquals(`#stripe [data-render="price-value"]`, "$19.99/mo")
		b.Click(`#stripe [data-consent-load-once]`)
		b.WaitAttr(`#stripe stripe-buy-button`, "buy-button-id", "buy_btn_premium")
	})

	t.Run("UnsafeEventsDisabledBlocksRawQueryAllowsBase64OnLoad", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 10\npost_url = \"/send\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/?event=contact:update&message=Blocked")
		b.Eval("new Promise(r => setTimeout(r, 100))", nil)
		b.WaitValue("textarea[name=message]", "")

		b64 := base64.StdEncoding.EncodeToString([]byte("?event=contact:update&message=Allowed"))
		b.Visit("/?e=" + b64)
		b.WaitValue("textarea[name=message]", "Allowed")
	})

	t.Run("PlanSelectUnknownPlanDoesNotThrowAndDelimitersPreserved", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/pricing.md": "+++\nfragment = \"pricing\"\nweight = 10\ntitle = \"Plans\"\n+++\n",
			"content/_index/pricing/pro.md": "+++\nweight = 10\ntitle = 'Pro: \"Annual\"'\nsubtitle = \"Best, value\"\nprice = \"1,000 sats\"\nbutton_text = \"Select\"\n+++\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Eval(`(() => {
			window.__lastPricing = null;
			window.syna.stream.subscribe('pricing:change', (args) => { window.__lastPricing = args; });
			window.syna.stream.publish('plan:select', { plan: 'does-not-exist' });
		})()`, nil)
		b.Click(`#pricing .btn[data-event-args]`)
		var got map[string]string
		b.WaitUntil("pricing:change received structured payload", 0, func() (bool, string) {
			b.Eval(`window.__lastPricing`, &got)
			return got != nil && got["price"] == "1,000 sats", ""
		})
		if got["title"] != `Pro: "Annual"` || got["description"] != "Best, value" || got["price"] != "1,000 sats" {
			t.Fatalf("unexpected pricing:change payload: %#v", got)
		}
	})

	t.Run("CrossPageEventLinkNavigatesNormally", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Home\"\n+++\n[Go](/other/?event=contact:update&message=hi)\n",
			"content/other/index.md":    "+++\ntitle = \"Other\"\n+++\n",
			"content/other/content.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"OtherPage\"\n+++\nArrived\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Click(`a[href*="/other/?event="]`)
		b.WaitTextContains("#content", "Arrived")
	})

	t.Run("ContactUpdateSupportsFragmentAndTargetKeys", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/contact_a.md": "+++\nfragment = \"contact\"\nweight = 10\npost_url = \"/__test__/echo\"\n[fields.name]\n  text = \"Name\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
			"content/_index/contact_b.md": "+++\nfragment = \"contact\"\nweight = 20\npost_url = \"/__test__/echo\"\n[fields.name]\n  text = \"Name\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		b.Eval(`window.syna.stream.publish('contact:update', { fragment: 'contact_b', message: 'ViaFragment' })`, nil)
		b.WaitValue("#contact_b textarea[name=message]", "ViaFragment")
		b.WaitValue("#contact_a textarea[name=message]", "")

		b.Eval(`window.syna.stream.publish('contact:update', { target: '#contact_a', message: 'ViaTarget' })`, nil)
		b.WaitValue("#contact_a textarea[name=message]", "ViaTarget")
		b.WaitValue("#contact_b textarea[name=message]", "ViaFragment")

		b.Eval(`window.syna.stream.publish('contact:update', { fragment: 'nonexistent', message: 'Nope' })`, nil)
		b.WaitValue("#contact_a textarea[name=message]", "ViaTarget")
		b.WaitValue("#contact_b textarea[name=message]", "ViaFragment")
	})

	t.Run("ContactUpdateAfterSubmitClearsInertAndFocuses", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 10\npost_url = \"/__test__/echo\"\n[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		b.Eval(`(() => {
			document.querySelector('#contact input[name=name]').value = 'First';
			document.querySelector('#contact input[name=email]').value = 'first@example.test';
			document.querySelector('#contact textarea[name=message]').value = 'Hello';
			document.querySelector('#contact input[name=name]').dispatchEvent(new Event('input', { bubbles: true }));
			document.querySelector('#contact input[name=email]').dispatchEvent(new Event('input', { bubbles: true }));
			document.querySelector('#contact textarea[name=message]').dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.Click("#contact button.submit-btn")
		b.WaitHasClass("#contact form.contact", "success")

		var inertBefore bool
		b.Eval(`Boolean(document.querySelector('#contact .should-fade').inert)`, &inertBefore)
		if !inertBefore {
			t.Fatal("expected .should-fade inert=true after submit success")
		}

		b.Eval(`window.syna.stream.publish('contact:update', { name: 'Retry', message: 'Second try' })`, nil)
		b.WaitValue("#contact input[name=name]", "Retry")
		b.WaitValue("#contact textarea[name=message]", "Second try")
		b.WaitNotHasClass("#contact form.contact", "success")
		b.WaitHasClass("#contact .generic-success", "hidden")
		b.WaitFocused("#contact input[name=name]")
		var inertAfter bool
		b.Eval(`Boolean(document.querySelector('#contact .should-fade').inert)`, &inertAfter)
		if inertAfter {
			t.Fatal("expected contact:update to clear .should-fade inert=false")
		}
	})

	t.Run("PlanSelectCascadeSurvivesLateStripeBundle", func(t *testing.T) {
		sharedServer.SetPathDelay("syna-stripe", 350*time.Millisecond)
		t.Cleanup(func() {
			sharedServer.SetPathDelay("syna-stripe", 0)
		})

		b := newBrowser(t)
		b.Visit("/dev/events/payment/")
		var planInfo struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		}
		b.Eval(`(() => {
			const btn = document.querySelector('[data-pricing-plan] button[data-event-args]');
			const el = btn ? btn.closest('[data-pricing-plan]') : null;
			const h = el ? el.querySelector('.card-header .h4, .card-header h2, .card-header h3, .card-header h4') : null;
			return { id: el ? (el.getAttribute('data-pricing-plan') || '') : '', title: (h ? h.textContent : '').trim() };
		})()`, &planInfo)
		if planInfo.ID == "" || planInfo.Title == "" {
			t.Fatalf("missing pricing plan metadata: %+v", planInfo)
		}

		b64 := base64.StdEncoding.EncodeToString([]byte("?event=plan:select&plan=" + planInfo.ID))
		b.Visit("/dev/events/payment/?e=" + b64)
		b.WaitTextContains(`#stripe [data-render="product"]`, planInfo.Title)
	})

	t.Run("MultiplePricingFragmentsScopedPayloads", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/pricing_a.md":   "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
			"content/_index/pricing_a/a.md": "+++\nweight = 10\ntitle = \"PlanA\"\nprice = \"$10\"\nbutton_text = \"PickA\"\n+++\n",
			"content/_index/pricing_b.md":   "+++\nfragment = \"pricing\"\nweight = 20\n+++\n",
			"content/_index/pricing_b/b.md": "+++\nweight = 10\ntitle = \"PlanB\"\nprice = \"$25\"\nbutton_text = \"PickB\"\n+++\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Eval(`window.__pricingEvents = []; window.syna.stream.subscribe('pricing:change', (p) => window.__pricingEvents.push(p));`, nil)
		b.Click("#pricing_b .btn[data-event-args]")
		var events []map[string]string
		b.WaitUntil("pricing_b publishes single payload", 0, func() (bool, string) {
			b.Eval(`window.__pricingEvents`, &events)
			return len(events) >= 1, ""
		})
		if len(events) != 1 || events[0]["title"] != "PlanB" || events[0]["price"] != "$25" {
			t.Fatalf("unexpected pricing:change events: %#v", events)
		}
	})
}
