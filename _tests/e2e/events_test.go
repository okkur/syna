package e2e

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEvents(t *testing.T) {
	t.Run("FocusStripeFormAndUpdateProductPrice", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/events/payment/")
		b.Click("a[href$='/dev/events/payment?event=pricing:change&product=Starting%20plan&price=$9.99/mo&currency=usd']")

		b.WaitFocused("#stripe input[name=email]")
		b.WaitTextEquals("#stripe [data-render='product']", "Starting plan")
		b.WaitCount("#stripe .price-display .btn-group label", 1)
		b.WaitTextEquals("#stripe .price-display .btn-group label", "$9.99/mo")
		b.WaitTextEquals("#stripe [data-render='price-value']", "$9.99/mo")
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

		b.Eval(`(() => {
			const email = document.querySelector('#stripe input[name="email"]');
			email.value = 'plan2@example.test';
			email.dispatchEvent(new Event('input', { bubbles: true }));
			email.dispatchEvent(new Event('input', { bubbles: true }));
			document.querySelector('#stripe form').setAttribute('action', '/__submit__/stripe/plan2');
		})()`, nil)
		b.WaitDisabled("#stripe form button.submit-btn", false)
		b.Click("#stripe form button.submit-btn")
		b.WaitHasClass("#stripe form", "success")

		posts := sharedServer.Posts()
		var payload struct {
			Metadata map[string]string `json:"metadata"`
		}
		if err := json.Unmarshal([]byte(posts[len(posts)-1].Body), &payload); err != nil {
			t.Fatal(err)
		}
		if payload.Metadata["description"] != "Working with automatic event publisher" {
			t.Fatalf("metadata.description = %q", payload.Metadata["description"])
		}
	})

	t.Run("UnsafeEventsDisabledBlocksRawQueryAllowsBase64OnLoad", func(t *testing.T) {
		tmpDir := t.TempDir()
		pubDir := filepath.Join(tmpDir, "public")
		if err := os.MkdirAll(pubDir, 0o755); err != nil {
			t.Fatal(err)
		}
		srv := testkit.NewLocalServer(pubDir)
		port, err := srv.Start()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		siteDir := filepath.Join(tmpDir, "site")
		testkit.WriteSiteFiles(t, siteDir, map[string]string{
			"hugo.toml":               testkit.BaseConfig("", fmt.Sprintf("http://127.0.0.1:%d/", port)),
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 10\npost_url = \"/send\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		}, nil)
		if _, err := testkit.RunHugo(siteDir, []string{"--destination", pubDir}, nil); err != nil {
			t.Fatal(err)
		}

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/?event=contact:update&message=Blocked")
		b.Eval("new Promise(r => setTimeout(r, 100))", nil)
		b.WaitValue("textarea[name=message]", "")

		b64 := base64.StdEncoding.EncodeToString([]byte("?event=contact:update&message=Allowed"))
		b.Visit("/?e=" + b64)
		b.WaitValue("textarea[name=message]", "Allowed")
	})
}
