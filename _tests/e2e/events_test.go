package e2e

import "testing"

func TestEvents(t *testing.T) {
	t.Run("FocusStripeFormAndUpdateProductPrice", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/")
		b.Click("a[href$='/dev/events/payment?event=pricing:change&product=Starting%20plan&price=$9.99/mo&currency=usd']")

		b.WaitFocused("#stripe input[name=email]")
		b.WaitTextContains("#stripe [data-render='product']", "Starting plan")
		b.WaitCount("#stripe .price-display .btn-group label", 1)
		b.WaitTextContains("#stripe .price-display .btn-group label", "$9.99/mo")
		b.WaitTextContains("#stripe [data-render='price-value']", "$9.99/mo")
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
}
