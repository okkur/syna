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
		b.WaitVisible("#contact #name-error-contact .form-error")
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
		if errContrast.Ratio < 4.5 {
			t.Fatalf("#contact .form-error contrast below WCAG AA 4.5: %+v", errContrast)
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
		installProbe := func(t *testing.T, withRecaptchaBtn bool) {
			t.Helper()
			src := fmt.Sprintf(`(() => {
				if (location.pathname !== '/fragments/contact/') return;
				const inject = () => {
					const form = document.querySelector('#contact form.contact');
					if (!form || form.querySelector('#probe-recaptcha-container')) return false;
					if (%t) {
						const btn = document.createElement('div');
						btn.className = 'g-recaptcha';
						form.appendChild(btn);
					}
					const c = document.createElement('div');
					c.id = 'probe-recaptcha-container';
					c.className = 'g-recaptcha-container';
					form.appendChild(c);
					return true;
				};
				const obs = new MutationObserver(() => {
					if (inject()) obs.disconnect();
				});
				obs.observe(document, { childList: true, subtree: true });
			})();`, withRecaptchaBtn)
			resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": src})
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
		}

		// Negative case: form has .g-recaptcha-container and .captcha-error, but NO .g-recaptcha element -> checkReCaptcha must NOT run.
		t.Run("WithoutRecaptchaSkips", func(t *testing.T) {
			installProbe(t, false)
			b := newBrowser(t)
			b.Visit("/fragments/contact/")
			b.WaitCount("#contact form.contact #probe-recaptcha-container", 1)
			b.Eval("new Promise(r => setTimeout(r, 350))", nil)
			b.WaitHasClass("#contact form.contact .captcha-error", "d-none")
		})

		// Positive control: same injection point WITH .g-recaptcha element -> checkReCaptcha runs and unhides .captcha-error when grecaptcha is undefined.
		t.Run("WithRecaptchaPollsAndShowsError", func(t *testing.T) {
			installProbe(t, true)
			b := newBrowser(t)
			b.Visit("/fragments/contact/")
			b.WaitCount("#contact form.contact #probe-recaptcha-container", 1)
			b.WaitNotHasClass("#contact form.contact .captcha-error", "d-none")
		})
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
		bgs := []string{"white", "light", "secondary", "dark", "black", "primary"}
		for _, pal := range []struct {
			name string
			cfg  string
		}{
			{"default_palette", ""},
			{"light_custom_palette", "\n[params.colors]\n  primary = \"#ffd54f\"\n  secondary = \"#adb5bd\"\n"},
		} {
			t.Run(pal.name, func(t *testing.T) {
				files := map[string]string{
					"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
					"content/_index/index.md": "+++\nheadless = true\n+++\n",
				}
				weight := 10
				for _, bg := range bgs {
					files[fmt.Sprintf("content/_index/contact-%s.md", bg)] = fmt.Sprintf(
						"+++\nfragment = \"contact\"\nweight = %d\nbackground = %q\npost_url = \"https://example.com/submit\"\n[fields.name]\n  text = \"Name\"\n  error = \"Name required\"\n+++\n",
						weight, bg,
					)
					weight += 10
				}

				srv := buildAndServeE2ESite(t, "", files, pal.cfg)
				b := testkit.NewSession(t, sharedDriver, srv)
				b.Visit("/")

				for _, bg := range bgs {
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
					b.Eval(`(() => {`+contrastHelpersJS+fmt.Sprintf(`
						const el = document.querySelector('%s .form-error');
						const cs = getComputedStyle(el);
						const ebg = effectiveBg(el);
						const fg = blend(parseRGBA(cs.color), ebg);
						return { color: cs.color, bgCol: cs.backgroundColor, ratio: ratio(fg, ebg) };
					})()`, secSel), &res)
					if res.Ratio < 4.5 {
						t.Errorf("%s (%s) .form-error contrast = %.2f (%+v), want >= 4.5", pal.name, secSel, res.Ratio, res)
					}
					if bg == "white" || bg == "light" {
						if res.BgCol != "rgba(0, 0, 0, 0)" {
							t.Errorf("%s %s .form-error leaked dark-surface pill bg from body.bg-secondary: %+v", pal.name, secSel, res)
						}
					}
				}
			})
		}
	})
}
