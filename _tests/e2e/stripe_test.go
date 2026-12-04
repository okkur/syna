package e2e

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestStripePaymentEventsAjaxAndCustomPriceToggle(t *testing.T) {
	t.Run("PaymentURLEventAjaxErrorSuccessAndPlanSelectCascade", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/?event=pricing:change&product=Starting%20plan&price=$9.99/mo&currency=usd")

		type stripeCall struct {
			Type     string `json:"type"`
			Token    string `json:"token"`
			Kind     string `json:"kind"`
			Selector string `json:"selector"`
		}
		b.WaitUntil("window.__stripeCalls initialized and mounted", 0, func() (bool, string) {
			var calls []stripeCall
			b.Eval("Array.isArray(window.__stripeCalls) ? window.__stripeCalls : []", &calls)
			hasInit := false
			hasMount := false
			for _, c := range calls {
				if c.Type == "init" && c.Token == "pk_test_36PckiAlsGm9KmHj9b034GAW" {
					hasInit = true
				}
				if c.Type == "mount" && c.Kind == "card" && c.Selector == "#payment-form-stripe #card-element" {
					hasMount = true
				}
			}
			return hasInit && hasMount, fmt.Sprintf("stripeCalls=%+v", calls)
		})
		b.WaitTextContains("#stripe .price-display", "$9.99/mo")
		b.WaitTextEquals(`#stripe [data-render="price-value"]`, "$9.99/mo")
		b.WaitTextEquals(`#stripe [data-render="product"]`, "Starting plan")
		b.WaitFocused(`#stripe input[name="email"]`)

		b.Eval(`(() => {
			const form = document.querySelector('#stripe form');
			const email = form.querySelector('input[name="email"]');
			email.value = 'buyer@example.test';
			email.dispatchEvent(new Event('input', { bubbles: true }));
			email.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitDisabled("#stripe form button.submit-btn", false)

		// HTTP 500 error path
		b.Eval(`document.querySelector('#stripe form').setAttribute('action', '/__submit__/stripe/fail')`, nil)
		b.Click("#stripe form button.submit-btn")
		b.WaitHasClass("#stripe form", "error")
		b.WaitNotHasClass("#stripe #generic-error", "d-none")

		// HTTP 200 success path + JSON payload + return-form reset
		b.Eval(`document.querySelector('#stripe form').setAttribute('action', '/__submit__/stripe')`, nil)
		b.Click("#stripe form button.submit-btn")
		b.WaitHasClass("#stripe form", "success")

		posts := sharedServer.Posts()
		last := posts[len(posts)-1]
		if last.Path != "/__submit__/stripe" {
			t.Fatalf("last stripe post path = %q", last.Path)
		}
		var payload struct {
			StripeToken string            `json:"stripeToken"`
			Email       string            `json:"email"`
			Currency    string            `json:"currency"`
			Price       int               `json:"price"`
			Metadata    map[string]string `json:"metadata"`
		}
		if err := json.Unmarshal([]byte(last.Body), &payload); err != nil {
			t.Fatalf("unmarshal stripe payload %q: %v", last.Body, err)
		}
		if payload.StripeToken != "tok_test_mock" || payload.Email != "buyer@example.test" ||
			payload.Currency != "usd" || payload.Price != 999 || payload.Metadata["product"] != "Starting plan" {
			t.Fatalf("unexpected stripe payload: %+v", payload)
		}

		b.Click(`#stripe #generic-success [data-action="return-form"]`)
		b.WaitHasClass("#stripe #generic-success", "hidden")
		b.WaitNotHasClass("#stripe form", "success")

		// plan:select event selects pricing card AND cascades to #stripe
		var planInfo struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		}
		b.Eval(`(() => {
			const card = document.querySelectorAll('[data-pricing-plan]')[1] || document.querySelector('[data-pricing-plan]');
			return {
				id: card?.getAttribute('data-pricing-plan') || '',
				title: card?.querySelector('h4')?.textContent?.trim() || '',
			};
		})()`, &planInfo)
		if planInfo.ID == "" || planInfo.Title == "" {
			t.Fatalf("missing pricing plan card: %+v", planInfo)
		}
		b.Eval(fmt.Sprintf("window.syna.stream.publish('plan:select', { plan: %q })", planInfo.ID), nil)
		b.WaitHasClass(fmt.Sprintf(`[data-pricing-plan="%s"]`, planInfo.ID), "selected")
		b.WaitTextEquals(`#stripe [data-render="product"]`, planInfo.Title)
	})

	t.Run("CustomPriceToggleOnAndOff", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/stripe/")
		b.WaitCount(`#payment-form-stripe-multi-price [data-action="toggle-price-change"]`, 1)

		b.Click(`#payment-form-stripe-multi-price [data-action="toggle-price-change"]`)
		b.WaitValue(`#payment-form-stripe-multi-price input[name="custom_value"]`, "true")

		b.Eval(`(() => {
			const inp = document.querySelector('#payment-form-stripe-multi-price input[name="custom_price_text"]');
			inp.value = '42.50';
			inp.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitTextEquals(`#payment-form-stripe-multi-price [data-render="price-value"]`, "42.50$")

		b.Click(`#payment-form-stripe-multi-price [data-action="toggle-price-change"]`)
		b.WaitValue(`#payment-form-stripe-multi-price input[name="custom_value"]`, "false")
		b.WaitNotHasClass("#payment-form-stripe-multi-price .price-display", "hidden")
		b.WaitHasClass("#payment-form-stripe-multi-price .price-input", "hidden")
	})
}
