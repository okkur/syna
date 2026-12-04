package e2e

import (
	"net/url"
	"slices"
	"testing"
)

func TestContactOfflineAjaxSubmission(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/contact/")
	b.WaitDisabled("#contact form button.submit-btn", true)

	b.Eval(`(() => {
		const setVal = (sel, val) => {
			const el = document.querySelector(sel);
			el.value = val;
			el.dispatchEvent(new Event('input', { bubbles: true }));
			el.dispatchEvent(new Event('input', { bubbles: true }));
		};
		setVal('#contact input[name="name"]', 'Alice Tester');
		setVal('#contact input[name="email"]', 'alice@example.test');
		setVal('#contact input[name="phone"]', '1234567');
		setVal('#contact textarea[name="message"]', 'Hello from E2E');
	})()`, nil)

	b.WaitDisabled("#contact form button.submit-btn", false)
	b.WaitCount("#contact .has-error", 0)

	// HTTP 500 error path (.catch())
	b.Eval(`document.querySelector('#contact form').setAttribute('action', '/__submit__/contact/fail')`, nil)
	b.Click("#contact form button.submit-btn")
	b.WaitHasClass("#contact form", "error")
	b.WaitNotHasClass("#contact #generic-error", "d-none")

	posts := sharedServer.Posts()
	if len(posts) == 0 || posts[len(posts)-1].Path != "/__submit__/contact/fail" {
		t.Fatalf("expected failed POST capture, got %+v", posts)
	}

	// HTTP 200 success path + return-form reset
	b.Eval(`document.querySelector('#contact form').setAttribute('action', '/__submit__/contact')`, nil)
	b.Click("#contact form button.submit-btn")
	b.WaitHasClass("#contact form", "success")
	b.WaitNotHasClass("#contact #generic-success", "hidden")

	posts = sharedServer.Posts()
	last := posts[len(posts)-1]
	if last.Path != "/__submit__/contact" {
		t.Fatalf("last post path = %q, want /__submit__/contact", last.Path)
	}
	parsed, err := url.ParseQuery(last.Body)
	if err != nil {
		t.Fatalf("parse form body %q: %v", last.Body, err)
	}
	if !slices.Equal(parsed["name"], []string{"Alice Tester"}) ||
		!slices.Equal(parsed["email"], []string{"alice@example.test"}) ||
		!slices.Equal(parsed["someID"], []string{"example.com"}) {
		t.Fatalf("unexpected submitted form values: %v", parsed)
	}

	b.Click(`#contact #generic-success [data-action="return-form"]`)
	b.WaitHasClass("#contact #generic-success", "hidden")
	b.WaitNotHasClass("#contact form", "success")
}
