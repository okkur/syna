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

	t.Run("PreventDoubleChargeInFlightAndHandleTokenError", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/?event=pricing:change&product=Starting%20plan&price=$9.99/mo&currency=usd")
		b.WaitTextEquals(`#stripe [data-render="product"]`, "Starting plan")

		b.Eval(`(() => {
			const email = document.querySelector('#stripe input[name="email"]');
			email.value = 'inflight@example.test';
			email.dispatchEvent(new Event('input', { bubbles: true }));
			email.dispatchEvent(new Event('input', { bubbles: true }));
			document.querySelector('#stripe form').setAttribute('action', '/__submit__/stripe/inflight');
			window.__stripeCreateTokenHook = () => new Promise((resolve) => {
				window.__resolveToken = () => {
					window.__stripeCreateTokenHook = null;
					resolve({ token: { id: 'tok_single' } });
				};
			});
		})()`, nil)
		b.WaitDisabled("#stripe form button.submit-btn", false)
		before := len(sharedServer.Posts())

		b.Click("#stripe form button.submit-btn")
		b.WaitDisabled("#stripe form button.submit-btn", true)
		b.WaitHasClass("#stripe form button.submit-btn", "disabled")
		b.Eval(`document.querySelector('#stripe form button.submit-btn').click()`, nil)
		b.Eval(`window.__resolveToken()`, nil)
		b.WaitHasClass("#stripe form", "success")

		posts := sharedServer.Posts()
		if len(posts) != before+1 || posts[len(posts)-1].Path != "/__submit__/stripe/inflight" {
			t.Fatalf("expected 1 in-flight stripe POST, got %d new", len(posts)-before)
		}

		b.Click(`#stripe #generic-success [data-action="return-form"]`)
		b.WaitNotHasClass("#stripe form", "success")

		b.Eval(`window.__stripeCreateTokenHook = () => {
			window.__stripeCreateTokenHook = null;
			return Promise.resolve({ error: { message: "Your card was declined." } });
		};`, nil)
		b.Click("#stripe form button.submit-btn")
		b.WaitTextEquals("#stripe .invalid-feedback", "Your card was declined.")
		b.WaitHasClass("#stripe form", "error")
		b.WaitDisabled("#stripe form button.submit-btn", false)
		b.WaitNotHasClass("#stripe form button.submit-btn", "disabled")

		var hasClearFocus bool
		b.Eval(`window.__stripeCalls.some(c => c.type === 'clear') && window.__stripeCalls.some(c => c.type === 'focus')`, &hasClearFocus)
		if !hasClearFocus {
			t.Fatalf("expected card.clear() and card.focus() calls on createToken error")
		}
		if len(sharedServer.Posts()) != before+1 {
			t.Fatalf("createToken error must not send HTTP POST")
		}
	})

	t.Run("MultipleStripeFragmentsRadiosCommaPriceAndCurrencies", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/stripe/")
		b.WaitCount(`#payment-form-stripe-only-editable`, 1)

		var mountCount int
		b.Eval(`(() => {
			const sels = window.__stripeCalls.filter(c => c.type === 'mount').map(c => c.selector);
			return ['#payment-form-stripe #card-element', '#payment-form-stripe-multi-price #card-element', '#payment-form-stripe-only-editable #card-element']
				.filter(s => sels.includes(s)).length;
		})()`, &mountCount)
		if mountCount != 3 {
			t.Fatalf("mounted stripe forms = %d, want 3", mountCount)
		}

		// Select middle radio (30.00$) on multi-price form
		b.Eval(`(() => {
			const form = document.querySelector('#payment-form-stripe-multi-price');
			const radios = form.querySelectorAll('input[name="price_text"]');
			radios[1].checked = true;
			radios[1].dispatchEvent(new Event('input', { bubbles: true }));
			radios[1].dispatchEvent(new Event('change', { bubbles: true }));
			const email = form.querySelector('input[name="email"]');
			email.value = 'multi@example.test';
			email.dispatchEvent(new Event('input', { bubbles: true }));
			email.dispatchEvent(new Event('input', { bubbles: true }));
			form.setAttribute('action', '/__submit__/stripe/multi');
		})()`, nil)
		b.WaitTextEquals(`#payment-form-stripe-multi-price [data-render="price-value"]`, "30.00$")
		b.WaitDisabled("#payment-form-stripe-multi-price button.submit-btn", false)
		b.Click("#payment-form-stripe-multi-price button.submit-btn")
		b.WaitHasClass("#payment-form-stripe-multi-price", "success")

		var pMulti struct {
			Price int `json:"price"`
		}
		if err := json.Unmarshal([]byte(sharedServer.Posts()[len(sharedServer.Posts())-1].Body), &pMulti); err != nil {
			t.Fatal(err)
		}
		if pMulti.Price != 3000 {
			t.Fatalf("multi-radio price = %d, want 3000", pMulti.Price)
		}

		// Comma-decimal and currency multipliers on only-editable form
		b.Eval(`(() => {
			const form = document.querySelector('#payment-form-stripe-only-editable');
			form.querySelector('.dropdown-toggle').click();
			const eur = Array.from(form.querySelectorAll('.dropdown-item')).find(a => a.getAttribute('data-value') === 'eur');
			eur.click();
			const inp = form.querySelector('input[name="custom_price_text"]');
			inp.value = '20,50';
			inp.dispatchEvent(new Event('input', { bubbles: true }));
			const email = form.querySelector('input[name="email"]');
			email.value = 'comma@example.test';
			email.dispatchEvent(new Event('input', { bubbles: true }));
			email.dispatchEvent(new Event('input', { bubbles: true }));
			form.setAttribute('action', '/__submit__/stripe/custom');
		})()`, nil)
		b.WaitTextEquals(`#payment-form-stripe-only-editable [data-render="price-value"]`, "20,50€")
		b.WaitDisabled("#payment-form-stripe-only-editable button.submit-btn", false)
		b.Click("#payment-form-stripe-only-editable button.submit-btn")
		b.WaitHasClass("#payment-form-stripe-only-editable", "success")

		var pComma struct {
			Currency string `json:"currency"`
			Price    int    `json:"price"`
		}
		if err := json.Unmarshal([]byte(sharedServer.Posts()[len(sharedServer.Posts())-1].Body), &pComma); err != nil {
			t.Fatal(err)
		}
		if pComma.Currency != "eur" || pComma.Price != 2050 {
			t.Fatalf("comma-decimal payload = %+v, want eur/2050", pComma)
		}

		for _, tc := range []struct {
			cur, raw string
			want     int
		}{
			{"jpy", "500", 500},
			{"bhd", "2.50", 2500},
			{"xyz", "15", 15},
		} {
			b.Click(`#payment-form-stripe-only-editable #generic-success [data-action="return-form"]`)
			b.WaitNotHasClass("#payment-form-stripe-only-editable", "success")
			b.Eval(fmt.Sprintf(`(() => {
				const form = document.querySelector('#payment-form-stripe-only-editable');
				form.querySelector('[data-input="currency"]').setAttribute('data-value', %q);
				const inp = form.querySelector('input[name="custom_price_text"]');
				inp.value = %q;
				inp.dispatchEvent(new Event('input', { bubbles: true }));
			})()`, tc.cur, tc.raw), nil)
			b.Click("#payment-form-stripe-only-editable button.submit-btn")
			b.WaitHasClass("#payment-form-stripe-only-editable", "success")
			var got struct {
				Price int `json:"price"`
			}
			if err := json.Unmarshal([]byte(sharedServer.Posts()[len(sharedServer.Posts())-1].Body), &got); err != nil {
				t.Fatal(err)
			}
			if got.Price != tc.want {
				t.Fatalf("currency %s raw %q price = %d, want %d", tc.cur, tc.raw, got.Price, tc.want)
			}
		}

		b.Eval(`window.syna.stream.publish('pricing:change', { product: 'Synced Plan', description: 'Synced Desc', price: '77.00$', currency: 'usd' })`, nil)
		b.WaitTextEquals(`#payment-form-stripe [data-render="price-value"]`, "77.00$")
		b.WaitTextEquals(`#payment-form-stripe-multi-price [data-render="price-value"]`, "77.00$")
		b.WaitValue(`#payment-form-stripe-only-editable input[data-value="price"]`, "77.00$")
	})

	t.Run("CustomPriceValidationPreventsInvalidSubmitAndTogglesCleanly", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/stripe/")
		b.WaitCount(`#payment-form-stripe-only-editable`, 1)

		// Enter valid email on only-editable form
		b.Eval(`(() => {
			const form = document.querySelector('#payment-form-stripe-only-editable');
			const email = form.querySelector('input[name="email"]');
			email.value = 'valid@example.test';
			email.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitDisabled("#payment-form-stripe-only-editable button.submit-btn", false)

		// Invalid custom prices disable submit and show #custom-price-error
		for _, bad := range []string{"abc", "0", "", "-5", "12.345"} {
			b.Eval(fmt.Sprintf(`(() => {
				const inp = document.querySelector('#payment-form-stripe-only-editable input[name="custom_price_text"]');
				inp.value = %q;
				inp.dispatchEvent(new Event('input', { bubbles: true }));
			})()`, bad), nil)
			b.WaitHasClass(`#payment-form-stripe-only-editable input[name="custom_price_text"]`, "error")
			b.WaitHasClass(`#payment-form-stripe-only-editable #custom-price-error`, "has-error")
			b.WaitDisabled("#payment-form-stripe-only-editable button.submit-btn", true)
		}

		// Valid custom price clears error and enables submit
		b.Eval(`(() => {
			const inp = document.querySelector('#payment-form-stripe-only-editable input[name="custom_price_text"]');
			inp.value = '25.00';
			inp.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitNotHasClass(`#payment-form-stripe-only-editable #custom-price-error`, "has-error")
		b.WaitHasClass(`#payment-form-stripe-only-editable input[name="custom_price_text"]`, "valid")
		b.WaitDisabled("#payment-form-stripe-only-editable button.submit-btn", false)

		// Multi-price form: switching to custom price with invalid value disables submit; toggling back clears error & re-enables
		b.Eval(`(() => {
			const form = document.querySelector('#payment-form-stripe-multi-price');
			const email = form.querySelector('input[name="email"]');
			email.value = 'multi-val@example.test';
			email.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitDisabled("#payment-form-stripe-multi-price button.submit-btn", false)

		b.Click(`#payment-form-stripe-multi-price [data-action="toggle-price-change"]`)
		b.Eval(`(() => {
			const inp = document.querySelector('#payment-form-stripe-multi-price input[name="custom_price_text"]');
			inp.value = 'bad';
			inp.dispatchEvent(new Event('input', { bubbles: true }));
		})()`, nil)
		b.WaitHasClass(`#payment-form-stripe-multi-price #custom-price-error`, "has-error")
		b.WaitDisabled("#payment-form-stripe-multi-price button.submit-btn", true)

		b.Click(`#payment-form-stripe-multi-price [data-action="toggle-price-change"]`)
		b.WaitNotHasClass(`#payment-form-stripe-multi-price #custom-price-error`, "has-error")
		b.WaitDisabled("#payment-form-stripe-multi-price button.submit-btn", false)
	})
}
