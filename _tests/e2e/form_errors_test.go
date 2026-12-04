package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type contactFixture struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
	Phone   string `json:"phone"`
}

func loadContactFixture(t *testing.T) contactFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "contact.json"))
	if err != nil {
		t.Fatalf("read testdata/contact.json: %v", err)
	}
	var f contactFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("unmarshal contact.json: %v", err)
	}
	return f
}

func TestFormErrors(t *testing.T) {
	fixture := loadContactFixture(t)

	t.Run("DefaultStateNoErrorsSubmitDisabled", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.WaitCount("#contact .form-group .has-error", 0)
		b.WaitDisabled("#contact form button.submit-btn", true)
	})

	t.Run("TouchedFieldWithoutInputShowsError", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.Focus("#contact .form-group input[name=name]")
		// form-validator-simple validates focused fields on a 200ms interval that blur clears.
		b.WaitHasClass("#contact #name-error", "has-error")
		b.Blur("#contact .form-group input[name=name]")

		b.WaitHasClass("#contact #name-error", "has-error")
		b.WaitCount("#contact .form-group .has-error", 1)
		b.WaitDisabled("#contact form button.submit-btn", true)
	})

	t.Run("TouchedFieldWithValidInputClearsError", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.Type("#contact .form-group input[name=name]", fixture.Name)

		b.WaitNotHasClass("#contact #name-error", "has-error")
		b.WaitHasClass("#contact .form-group input[name=name]", "valid")
		b.WaitCount("#contact .form-group .has-error", 0)
	})

	t.Run("AllInputsTouchedWithoutInputShowAllErrors", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		fields := []struct {
			inputSel string
			errorSel string
		}{
			{"#contact .form-group input[name=name]", "#contact #name-error"},
			{"#contact .form-group input[name=email]", "#contact #email-error"},
			{"#contact .form-group input[name=phone]", "#contact #phone-error"},
			{"#contact .form-group textarea[name=message]", "#contact #message-error"},
		}
		for _, f := range fields {
			b.Focus(f.inputSel)
			b.WaitHasClass(f.errorSel, "has-error")
			b.Blur(f.inputSel)
		}

		b.WaitHasClass("#contact #name-error", "has-error")
		b.WaitHasClass("#contact #email-error", "has-error")
		b.WaitHasClass("#contact #phone-error", "has-error")
		b.WaitHasClass("#contact #message-error", "has-error")
		b.WaitCount("#contact .form-group .has-error", 4)
		b.WaitDisabled("#contact form button.submit-btn", true)
	})

	t.Run("AllInputsValidClearsErrorsAndEnablesSubmit", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.Type("#contact .form-group input[name=name]", fixture.Name)
		b.Type("#contact .form-group input[name=email]", fixture.Email)
		b.Type("#contact .form-group input[name=phone]", fixture.Phone)
		b.Type("#contact .form-group textarea[name=message]", fixture.Message)

		b.WaitCount("#contact .form-group .has-error", 0)
		b.WaitDisabled("#contact form button.submit-btn", false)
	})

	t.Run("InvalidEmailShowsErrorAndKeepsSubmitDisabled", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.Type("#contact .form-group input[name=name]", fixture.Name)
		b.Type("#contact .form-group input[name=phone]", fixture.Phone)
		b.Type("#contact .form-group textarea[name=message]", fixture.Message)
		b.Type("#contact .form-group input[name=email]", "not-an-email")
		b.Blur("#contact .form-group input[name=email]")

		b.WaitHasClass("#contact #email-error", "has-error")
		b.WaitHasClass("#contact .form-group input[name=email]", "error")
		b.WaitNotHasClass("#contact .form-group input[name=email]", "valid")
		b.WaitCount("#contact .form-group .has-error", 1)
		b.WaitDisabled("#contact form button.submit-btn", true)

		b.Clear("#contact .form-group input[name=email]")
		b.Type("#contact .form-group input[name=email]", fixture.Email)

		b.WaitNotHasClass("#contact #email-error", "has-error")
		b.WaitHasClass("#contact .form-group input[name=email]", "valid")
		b.WaitCount("#contact .form-group .has-error", 0)
		b.WaitDisabled("#contact form button.submit-btn", false)
	})
}
