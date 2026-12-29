package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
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
		b.WaitHasClass("#contact #name-error-contact", "has-error")
		b.Blur("#contact .form-group input[name=name]")

		b.WaitHasClass("#contact #name-error-contact", "has-error")
		b.WaitCount("#contact .form-group .has-error", 1)
		b.WaitDisabled("#contact form button.submit-btn", true)

		var errContrast struct {
			Color string  `json:"color"`
			Ratio float64 `json:"ratio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const el = document.querySelector('#contact #name-error-contact .form-error');
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
			return { color: getComputedStyle(el).color, ratio: ratio(fg, bg) };
		})()`, &errContrast)
		if errContrast.Color != "rgb(138, 46, 44)" || errContrast.Ratio < 4.5 {
			t.Fatalf("#contact (light bg-secondary #868e96) .form-error contrast check failed: %+v", errContrast)
		}
	})

	t.Run("TouchedFieldWithValidInputClearsError", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.Type("#contact .form-group input[name=name]", fixture.Name)

		b.WaitNotHasClass("#contact #name-error-contact", "has-error")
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
			{"#contact .form-group input[name=name]", "#contact #name-error-contact"},
			{"#contact .form-group input[name=email]", "#contact #email-error-contact"},
			{"#contact .form-group input[name=phone]", "#contact #phone-error-contact"},
			{"#contact .form-group textarea[name=message]", "#contact #message-error-contact"},
		}
		for _, f := range fields {
			b.Focus(f.inputSel)
			b.WaitHasClass(f.errorSel, "has-error")
			b.Blur(f.inputSel)
		}

		b.WaitHasClass("#contact #name-error-contact", "has-error")
		b.WaitHasClass("#contact #email-error-contact", "has-error")
		b.WaitHasClass("#contact #phone-error-contact", "has-error")
		b.WaitHasClass("#contact #message-error-contact", "has-error")
		b.WaitTextContains("#contact #message-error-contact", "Please enter a message")
		b.WaitCount("#contact .form-group .has-error", 4)
		b.WaitDisabled("#contact form button.submit-btn", true)
	})

	t.Run("NoRecaptchaElementSkipsPolling", func(t *testing.T) {
		resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": `(() => {
				if (location.pathname !== '/fragments/contact/') return;
				window.addEventListener('DOMContentLoaded', () => {
					if (!document.querySelector('.g-recaptcha-container')) {
						const c = document.createElement('div');
						c.className = 'g-recaptcha-container';
						const e = document.createElement('div');
						e.id = 'probe-captcha-error';
						e.className = 'captcha-error d-none';
						document.body.appendChild(c);
						document.body.appendChild(e);
					}
				}, { once: true });
			})();`,
		})
		if err != nil {
			t.Fatalf("addScriptToEvaluateOnNewDocument: %v", err)
		}
		var reg struct {
			Identifier string `json:"identifier"`
		}
		if err := json.Unmarshal(resBytes, &reg); err != nil {
			t.Fatalf("unmarshal script identifier: %v", err)
		}
		t.Cleanup(func() {
			_, _ = sharedDriver.SendCmd("Page.removeScriptToEvaluateOnNewDocument", map[string]any{"identifier": reg.Identifier})
		})

		b := newBrowser(t)
		b.Visit("/fragments/contact/")
		b.WaitCount("#probe-captcha-error", 1)
		b.Eval("new Promise(r => setTimeout(r, 350))", nil)
		b.WaitHasClass("#probe-captcha-error", "d-none")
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

		b.WaitHasClass("#contact #email-error-contact", "has-error")
		b.WaitHasClass("#contact .form-group input[name=email]", "error")
		b.WaitNotHasClass("#contact .form-group input[name=email]", "valid")
		b.WaitCount("#contact .form-group .has-error", 1)
		b.WaitDisabled("#contact form button.submit-btn", true)

		b.Clear("#contact .form-group input[name=email]")
		b.Type("#contact .form-group input[name=email]", fixture.Email)

		b.WaitNotHasClass("#contact #email-error-contact", "has-error")
		b.WaitHasClass("#contact .form-group input[name=email]", "valid")
		b.WaitCount("#contact .form-group .has-error", 0)
		b.WaitDisabled("#contact form button.submit-btn", false)
	})

	t.Run("PlusEmailAndModernTLDPassAndContactUpdateTriggersValidation", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.Eval(`window.syna.stream.publish('contact:update', {
			name: 'Ada Lovelace',
			email: 'ada+tag@sub.example.museum',
			phone: '+4912345',
			message: 'Hello via stream'
		})`, nil)
		b.WaitValue("#contact input[name=email]", "ada+tag@sub.example.museum")
		b.WaitDisabled("#contact form button.submit-btn", false)

		// Verify live .value is overwritten even after user types
		b.Clear("#contact input[name=name]")
		b.Type("#contact input[name=name]", "Typed Name")
		b.Eval(`window.syna.stream.publish('contact:update', { name: 'Overwritten' })`, nil)
		b.WaitValue("#contact input[name=name]", "Overwritten")
	})

	t.Run("FormErrorContrastAcrossBackgroundsWithoutBodyLeak", func(t *testing.T) {
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
		}
		weight := 10
		for _, bg := range []string{"white", "light", "secondary", "dark", "primary"} {
			files[fmt.Sprintf("content/_index/contact-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"contact\"\nweight = %d\nbackground = %q\npost_url = \"https://example.com/submit\"\n[fields.name]\n  text = \"Name\"\n  error = \"Name required\"\n+++\n",
				weight, bg,
			)
			weight += 10
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		for _, bg := range []string{"white", "light", "secondary", "dark", "primary"} {
			secSel := "#contact-" + bg
			b.Focus(secSel + " input[name=name]")
			b.WaitHasClass(secSel+" [data-error]", "has-error")
			b.Blur(secSel + " input[name=name]")
			b.WaitCount(secSel+" .form-error", 1)

			var res struct {
				Color string  `json:"color"`
				BgCol string  `json:"bgCol"`
				Ratio float64 `json:"ratio"`
			}
			b.Eval(fmt.Sprintf(`(() => {`+contrastHelpersJS+`
				const el = document.querySelector('%s .form-error');
				const cs = getComputedStyle(el);
				const ebg = effectiveBg(el);
				const fg = blend(parseRGBA(cs.color), ebg);
				return { color: cs.color, bgCol: cs.backgroundColor, ratio: ratio(fg, ebg) };
			})()`, secSel), &res)
			if res.Ratio < 4.5 {
				t.Errorf("%s .form-error contrast = %.2f (%+v), want >= 4.5", secSel, res.Ratio, res)
			}
			switch bg {
			case "white", "light":
				if res.Color == "rgb(254, 202, 202)" || res.BgCol != "rgba(0, 0, 0, 0)" {
					t.Errorf("%s .form-error leaked dark-surface style from body.bg-secondary: %+v", secSel, res)
				}
			case "secondary", "dark", "primary":
				if res.Color != "rgb(254, 202, 202)" || res.BgCol != "rgba(0, 0, 0, 0.35)" {
					t.Errorf("%s .form-error unexpected dark-surface style: %+v", secSel, res)
				}
			}
		}
	})
}
