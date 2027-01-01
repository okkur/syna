package e2e

import (
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestContactOfflineAjaxSubmission(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/contact/")
	b.WaitDisabled("#contact form button.submit-btn", true)

	b.Type(`#contact input[name="name"]`, "Alice Tester")
	b.Type(`#contact input[name="email"]`, "alice@example.test")
	b.Type(`#contact input[name="phone"]`, "1234567")
	b.Type(`#contact textarea[name="message"]`, "Hello from E2E")

	b.WaitDisabled("#contact form button.submit-btn", false)
	b.WaitCount("#contact .has-error", 0)

	// HTTP 500 error path (.catch())
	b.Eval(`document.querySelector('#contact form').setAttribute('action', '/__submit__/contact/fail')`, nil)
	b.Click("#contact form button.submit-btn")
	b.WaitHasClass("#contact form", "error")
	b.WaitNotHasClass("#contact #generic-error-contact", "d-none")

	posts := sharedServer.Posts()
	if len(posts) == 0 || posts[len(posts)-1].Path != "/__submit__/contact/fail" {
		t.Fatalf("expected failed POST capture, got %+v", posts)
	}

	// HTTP 200 success path + return-form reset
	b.Eval(`document.querySelector('#contact form').setAttribute('action', '/__submit__/contact')`, nil)
	b.Click("#contact form button.submit-btn")
	b.WaitHasClass("#contact form", "success")
	b.WaitNotHasClass("#contact #generic-success-contact", "hidden")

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
		!slices.Equal(parsed["phone"], []string{"1234567"}) ||
		!slices.Equal(parsed["message"], []string{"Hello from E2E"}) ||
		!slices.Equal(parsed["someID"], []string{"example.com"}) {
		t.Fatalf("unexpected submitted form values: %v", parsed)
	}

	b.Click(`#contact #generic-success-contact [data-action="return-form"]`)
	b.WaitHasClass("#contact #generic-success-contact", "hidden")
	b.WaitNotHasClass("#contact form", "success")
}

func TestContactInFlightDisableMultiFormIsolationAndNetlify(t *testing.T) {
	t.Run("DisableSubmitWhileInFlight", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/contact/")

		b.Eval(`(() => {
			const setVal = (sel, val) => {
				const el = document.querySelector(sel);
				el.value = val;
				el.dispatchEvent(new Event('input', { bubbles: true }));
				el.dispatchEvent(new Event('input', { bubbles: true }));
			};
			setVal('#contact input[name="name"]', 'Alice');
			setVal('#contact input[name="email"]', 'alice@example.test');
			setVal('#contact input[name="phone"]', '1234567');
			setVal('#contact textarea[name="message"]', 'InFlight');
			document.querySelector('#contact form').setAttribute('action', '/__submit__/contact/inflight');
			const origFetch = window.fetch;
			window.fetch = function(input, init) {
				return new Promise((resolve) => {
					window.__releaseContactFetch = () => resolve(origFetch.call(this, input, init));
				});
			};
		})()`, nil)
		b.WaitDisabled("#contact form button.submit-btn", false)
		before := len(sharedServer.Posts())

		b.Click("#contact form button.submit-btn")
		b.WaitDisabled("#contact form button.submit-btn", true)
		b.WaitHasClass("#contact form button.submit-btn", "disabled")
		b.Eval(`document.querySelector('#contact form button.submit-btn').click()`, nil)
		b.Eval(`window.__releaseContactFetch()`, nil)
		b.WaitNotHasClass("#contact #generic-success-contact", "hidden")

		posts := sharedServer.Posts()
		if len(posts) != before+1 {
			t.Fatalf("expected exactly 1 in-flight POST, got %d new posts", len(posts)-before)
		}
	})

	t.Run("MultiFormIsolationAndNetlifyBypass", func(t *testing.T) {
		b := newBrowser(t)
		b.ExpectResourceError(regexp.MustCompile(`recaptcha/api\.js`))
		b.Visit("/dev/contact/")
		b.Click("#contact-recaptcha [data-consent-load-once]")

		b.Eval(`(() => {
			const setVal = (sel, val) => {
				const el = document.querySelector(sel);
				el.value = val;
				el.dispatchEvent(new Event('input', { bubbles: true }));
				el.dispatchEvent(new Event('input', { bubbles: true }));
			};
			setVal('#contact-form input[name="name"]', 'Alice');
			setVal('#contact-form input[name="email"]', 'alice@example.test');
			setVal('#contact-form input[name="phone"]', '1234567');
			setVal('#contact-form textarea[name="message"]', 'Isolated');
		})()`, nil)
		b.WaitDisabled("#contact-form button.submit-btn", false)
		b.WaitDisabled("#contact-form-netlify button.submit-btn", true)

		b.Eval(`(() => {
			const setVal = (sel, val) => {
				const el = document.querySelector(sel);
				el.value = val;
				el.dispatchEvent(new Event('input', { bubbles: true }));
				el.dispatchEvent(new Event('input', { bubbles: true }));
			};
			setVal('#contact-form-netlify input[name="name"]', 'Bob');
			setVal('#contact-form-netlify input[name="email"]', 'bob@example.test');
			setVal('#contact-form-netlify input[name="phone"]', '7654321');
			setVal('#contact-form-netlify textarea[name="message"]', 'Netlify');
			window.__netlifyFetchCount = 0;
			const origFetch = window.fetch;
			window.fetch = function() {
				window.__netlifyFetchCount++;
				return origFetch.apply(this, arguments);
			};
			document.addEventListener('submit', (e) => {
				if (e.target && e.target.id === 'contact-form-netlify') {
					window.__netlifyDefaultPrevented = e.defaultPrevented;
					e.preventDefault();
				}
			});
		})()`, nil)
		b.WaitDisabled("#contact-form-netlify button.submit-btn", false)
		b.Click("#contact-form-netlify button.submit-btn")

		var res struct {
			DefaultPrevented bool `json:"defaultPrevented"`
			FetchCount       int  `json:"fetchCount"`
		}
		b.WaitUntil("netlify submit event observed", 0, func() (bool, string) {
			b.Eval(`({ defaultPrevented: window.__netlifyDefaultPrevented, fetchCount: window.__netlifyFetchCount })`, &res)
			var seen bool
			b.Eval(`typeof window.__netlifyDefaultPrevented === 'boolean'`, &seen)
			return seen, "waiting for submit listener"
		})
		if res.DefaultPrevented || res.FetchCount != 0 {
			t.Fatalf("netlify form should not call preventDefault or fetch: %+v", res)
		}
	})
}

func TestContactRecaptchaPollingFillerCSSAndCancelableSubmit(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Recaptcha\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 10\nconsent = false\n" +
			"post_url = \"/__submit__/recaptcha-contact\"\n" +
			"[recaptcha]\n  sitekey = \"test-key\"\n" +
			"[fields.name]\n  text = \"Name\"\n" +
			"[fields.email]\n  text = \"Email\"\n" +
			"[fields.message]\n  text = \"Msg\"\n+++\n",
	}, "")

	t.Run("RecaptchaLifecycle", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, srv)
		b.ExpectResourceError(regexp.MustCompile(`recaptcha/api\.js`))
		b.Visit("/")

		b.SetViewport(375, 800)
		var mob struct {
			Dir    string `json:"dir"`
			Filler string `json:"filler"`
		}
		b.Eval(`({
			dir: getComputedStyle(document.querySelector('.g-recaptcha-container')).flexDirection,
			filler: getComputedStyle(document.querySelector('.filler')).display
		})`, &mob)
		if mob.Dir != "column" || mob.Filler != "none" {
			t.Fatalf("unexpected mobile recaptcha CSS: %+v", mob)
		}

		b.SetViewport(1280, 900)
		var desk struct {
			Dir         string `json:"dir"`
			Justify     string `json:"justify"`
			BtnHeight   string `json:"btnHeight"`
			FillerWidth string `json:"fillerWidth"`
		}
		b.Eval(`({
			dir: getComputedStyle(document.querySelector('.g-recaptcha-container')).flexDirection,
			justify: getComputedStyle(document.querySelector('.g-recaptcha-container')).justifyContent,
			btnHeight: getComputedStyle(document.querySelector('.g-recaptcha.btn')).height,
			fillerWidth: getComputedStyle(document.querySelector('.filler')).width
		})`, &desk)
		if desk.Dir != "row" || desk.Justify != "space-between" || desk.BtnHeight != "38px" || desk.FillerWidth != "256px" {
			t.Fatalf("unexpected desktop recaptcha CSS: %+v", desk)
		}

		b.WaitNotHasClass(".captcha-error", "d-none")
		b.WaitNotHasClass(".g-recaptcha-filler", "d-none")

		b.Eval(`window.grecaptcha = {
			_resp: '',
			getResponse() { return this._resp; },
			execute() { this._resp = 'tok_ok'; window.onContactCaptcha(); }
		};`, nil)
		b.Eval("new Promise(r => setTimeout(r, 300))", nil)
		b.WaitNotHasClass(".g-recaptcha-filler", "d-none")
	})

	t.Run("RecaptchaReadyHidesFillerAndDispatchesCancelableSubmit", func(t *testing.T) {
		resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": `(() => {
				window.grecaptcha = {
					_resp: '',
					getResponse() { return this._resp; },
					execute() { this._resp = 'tok_ok'; window.onContactCaptcha(); }
				};
				window.addEventListener('DOMContentLoaded', () => {
					const c = document.querySelector('.g-recaptcha-container');
					if (c) c.insertAdjacentHTML('beforeend', '<div><div>widget</div></div>');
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

		b := testkit.NewSession(t, sharedDriver, srv)
		b.ExpectResourceError(regexp.MustCompile(`recaptcha/api\.js`))
		b.Visit("/")
		b.WaitHasClass(".captcha-error", "d-none")
		b.WaitHasClass(".g-recaptcha-filler", "d-none")

		b.Eval(`(() => {
			const setVal = (sel, val) => {
				const el = document.querySelector(sel);
				el.value = val;
				el.dispatchEvent(new Event('input', { bubbles: true }));
				el.dispatchEvent(new Event('input', { bubbles: true }));
			};
			setVal('input[name="name"]', 'Alice');
			setVal('input[name="email"]', 'alice@example.test');
			setVal('textarea[name="message"]', 'Captcha msg');
			const form = document.querySelector('form.contact');
			window.__capSubmit = null;
			form.addEventListener('submit', (e) => {
				if (window.grecaptcha.getResponse() === 'tok_ok') {
					window.__capSubmit = { bubbles: e.bubbles, cancelable: e.cancelable };
				}
			}, true);
			document.addEventListener('submit', (e) => {
				if (window.__capSubmit) {
					window.__capSubmit.defaultPrevented = e.defaultPrevented;
				}
			});
		})()`, nil)
		b.WaitDisabled("button.submit-btn", false)
		b.Click("button.submit-btn")
		b.WaitNotHasClass("#generic-success-contact", "hidden")

		var cap struct {
			Bubbles          bool `json:"bubbles"`
			Cancelable       bool `json:"cancelable"`
			DefaultPrevented bool `json:"defaultPrevented"`
		}
		b.Eval(`window.__capSubmit`, &cap)
		if !cap.Bubbles || !cap.Cancelable || !cap.DefaultPrevented {
			t.Fatalf("unexpected onContactCaptcha submit event: %+v", cap)
		}
		posts := srv.Posts()
		if len(posts) != 1 || posts[0].Path != "/__submit__/recaptcha-contact" {
			t.Fatalf("unexpected recaptcha posts: %+v", posts)
		}
		parsed, err := url.ParseQuery(posts[0].Body)
		if err != nil {
			t.Fatalf("parse recaptcha post body %q: %v", posts[0].Body, err)
		}
		if !slices.Equal(parsed["name"], []string{"Alice"}) ||
			!slices.Equal(parsed["email"], []string{"alice@example.test"}) ||
			!slices.Equal(parsed["message"], []string{"Captcha msg"}) {
			t.Fatalf("unexpected recaptcha submitted form values: %v", parsed)
		}
	})

	t.Run("RecaptchaResetAfterSuccessAndWidgetScoped", func(t *testing.T) {
		multiSrv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"MultiRecaptcha\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/contact1.md": "+++\nfragment = \"contact\"\nweight = 10\nconsent = false\n" +
				"post_url = \"/__submit__/cap1\"\n[recaptcha]\n  sitekey = \"key-1\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
			"content/_index/contact2.md": "+++\nfragment = \"contact\"\nweight = 20\nconsent = false\n" +
				"post_url = \"/__submit__/cap2\"\n[recaptcha]\n  sitekey = \"key-2\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		}, "")

		resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": `(() => {
				window.__capCalls = { getResponse: [], execute: [], reset: [] };
				const tokens = {};
				window.grecaptcha = {
					getResponse(id) {
						window.__capCalls.getResponse.push(id);
						return tokens[id] || '';
					},
					execute(id) {
						window.__capCalls.execute.push(id);
						tokens[id] = 'tok_' + id;
						window.onContactCaptcha();
					},
					reset(id) {
						window.__capCalls.reset.push(id);
						tokens[id] = '';
					}
				};
				window.addEventListener('DOMContentLoaded', () => {
					document.querySelectorAll('.g-recaptcha-container').forEach((c) => {
						c.insertAdjacentHTML('beforeend', '<div><div>widget</div></div>');
					});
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
			t.Fatalf("unmarshal script id: %v", err)
		}
		t.Cleanup(func() {
			_, _ = sharedDriver.SendCmd("Page.removeScriptToEvaluateOnNewDocument", map[string]any{"identifier": reg.Identifier})
		})

		b := testkit.NewSession(t, sharedDriver, multiSrv)
		b.ExpectResourceError(regexp.MustCompile(`recaptcha/api\.js`))
		b.Visit("/")
		b.WaitHasClass("#contact2 .captcha-error", "d-none")

		b.Eval(`(() => {
			const f = document.querySelector('#contact2 form.contact');
			const setVal = (sel, val) => {
				const el = f.querySelector(sel);
				el.value = val;
				el.dispatchEvent(new Event('input', { bubbles: true }));
			};
			setVal('input[name="name"]', 'Bob');
			setVal('input[name="email"]', 'bob@example.test');
			setVal('textarea[name="message"]', 'Second form');
		})()`, nil)
		b.WaitDisabled("#contact2 button.submit-btn", false)
		b.Click("#contact2 button.submit-btn")
		b.WaitNotHasClass("#contact2 .generic-success", "hidden")

		var calls struct {
			GetResponse []int `json:"getResponse"`
			Execute     []int `json:"execute"`
			Reset       []int `json:"reset"`
		}
		b.Eval(`window.__capCalls`, &calls)
		if !slices.Equal(calls.Execute, []int{1}) || !slices.Equal(calls.Reset, []int{1}) {
			t.Fatalf("expected execute=[1] reset=[1] for second reCAPTCHA form, got %+v", calls)
		}
		if !slices.Contains(calls.GetResponse, 1) || slices.Contains(calls.GetResponse, 0) {
			t.Fatalf("expected getResponse scoped to widget 1 only, got %+v", calls.GetResponse)
		}
	})
}

func TestContactUpdateLeadingDigitFormIDAndValidateFormAria(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Contact\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/sales.md": "+++\nfragment = \"contact\"\nweight = 10\nform_name = \"10-sales\"\n[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Message\"\n+++\n",
	}, "")
	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")

	var got struct {
		EmailVal    string `json:"emailVal"`
		AriaInvalid string `json:"ariaInvalid"`
		HasValid    bool   `json:"hasValid"`
	}
	b.Eval(`(async () => {
		window.syna.stream.publish('contact:update', { form: '#10-sales', email: 'not-an-email' });
		await new Promise(r => setTimeout(r, 40));
		const inp = document.querySelector('#sales input[name="email"]');
		return {
			emailVal: inp ? inp.value : '',
			ariaInvalid: inp ? (inp.getAttribute('aria-invalid') || '') : '',
			hasValid: inp ? inp.classList.contains('valid') : true,
		};
	})()`, &got)
	if got.EmailVal != "not-an-email" || got.AriaInvalid != "true" || got.HasValid {
		t.Fatalf("leading-digit form contact:update / validateForm failed: %+v", got)
	}
}

func TestContactRecaptchaExplicitRenderOutOfOrderAndAsyncReady(t *testing.T) {
	t.Run("OutOfOrderMultiFormFacadeRevealTracksExactWidgetIDs", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"MultiContact\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/form_a.md": "+++\nfragment = \"contact\"\nweight = 10\n" +
				"post_url = \"/__submit__/form-a\"\n" +
				"[recaptcha]\n  sitekey = \"sitekey-a\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
			"content/_index/form_b.md": "+++\nfragment = \"contact\"\nweight = 20\n" +
				"post_url = \"/__submit__/form-b\"\n" +
				"[recaptcha]\n  sitekey = \"sitekey-b\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		}, "\n[params.privacy]\n  storage_key = \"e2e-recaptcha-ooo\"\n")

		resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": `window.addEventListener('DOMContentLoaded', () => {
				let nextWid = 0;
				const widgets = new Map();
				window.__executedWidgetIds = [];
				const obs = new MutationObserver((records) => {
					for (const rec of records) {
						for (const n of rec.addedNodes) {
							if (n.tagName === 'SCRIPT' && n.src && n.src.includes('recaptcha/api.js?render=explicit') && !window.grecaptcha) {
								window.grecaptcha = {
									ready(cb) { cb(); },
									render(el) {
										const wid = nextWid++;
										const container = el.closest('.g-recaptcha-container');
										const badge = document.createElement('div');
										badge.appendChild(document.createElement('div'));
										const ta = document.createElement('textarea');
										ta.name = 'g-recaptcha-response';
										ta.style.display = 'none';
										badge.appendChild(ta);
										container.appendChild(badge);
										widgets.set(wid, { ta, resp: '' });
										return wid;
									},
									getResponse(wid = 0) { const w = widgets.get(Number(wid)); return w ? w.resp : ''; },
									execute(wid = 0) {
										const id = Number(wid);
										window.__executedWidgetIds.push(id);
										const w = widgets.get(id);
										if (w) {
											w.resp = 'token_for_widget_' + id;
											w.ta.value = w.resp;
										}
										window.onContactCaptcha();
									},
									reset(wid = 0) {
										const w = widgets.get(Number(wid));
										if (w) { w.resp = ''; w.ta.value = ''; }
									},
								};
							}
						}
					}
				});
				obs.observe(document.documentElement, { childList: true, subtree: true });
			}, { once: true });`,
		})
		if err != nil {
			t.Fatalf("addScriptToEvaluateOnNewDocument: %v", err)
		}
		var reg struct {
			Identifier string `json:"identifier"`
		}
		_ = json.Unmarshal(resBytes, &reg)
		t.Cleanup(func() {
			_, _ = sharedDriver.SendCmd("Page.removeScriptToEvaluateOnNewDocument", map[string]any{"identifier": reg.Identifier})
		})

		b := testkit.NewSession(t, sharedDriver, srv)
		b.ExpectResourceError(regexp.MustCompile(`recaptcha/api\.js`))
		b.Visit("/")

		// Reveal Form B FIRST (widget 0), then Form A SECOND (widget 1).
		b.Click("#form_b [data-consent-load-once]")
		b.WaitHasClass("#form_b .g-recaptcha-filler", "d-none")
		b.Click("#form_a [data-consent-load-once]")
		b.WaitHasClass("#form_a .g-recaptcha-filler", "d-none")

		b.WaitAttr("#form_b .g-recaptcha", "data-recaptcha-widget-id", "0")
		b.WaitAttr("#form_a .g-recaptcha", "data-recaptcha-widget-id", "1")

		b.Eval(`(() => {
			const setVal = (sel, val) => {
				const el = document.querySelector(sel);
				el.value = val;
				el.dispatchEvent(new Event('input', { bubbles: true }));
				el.dispatchEvent(new Event('input', { bubbles: true }));
			};
			setVal('#form_b input[name="name"]', 'Bob');
			setVal('#form_b input[name="email"]', 'bob@example.test');
			setVal('#form_b textarea[name="message"]', 'Submitting Form B');
		})()`, nil)
		b.WaitDisabled("#form_b button.submit-btn", false)
		b.Click("#form_b button.submit-btn")
		b.WaitHasClass("#form_b form", "success")

		var executed []int
		b.Eval(`window.__executedWidgetIds`, &executed)
		posts := srv.Posts()
		last := posts[len(posts)-1]
		parsed, _ := url.ParseQuery(last.Body)
		if !slices.Equal(executed, []int{0}) || parsed.Get("g-recaptcha-response") != "token_for_widget_0" {
			t.Fatalf("expected Form B to execute widget 0 and post its token, got executed=%v token=%q",
				executed, parsed.Get("g-recaptcha-response"))
		}
	})

	t.Run("AsyncGrecaptchaReadyRendersBothFacadeAndUngatedForms", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"AsyncReady\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ungated.md": "+++\nfragment = \"contact\"\nweight = 10\nconsent = false\n" +
				"post_url = \"/__submit__/ungated\"\n[recaptcha]\n  sitekey = \"key-ungated\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
			"content/_index/gated.md": "+++\nfragment = \"contact\"\nweight = 20\n" +
				"post_url = \"/__submit__/gated\"\n[recaptcha]\n  sitekey = \"key-gated\"\n" +
				"[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Msg\"\n+++\n",
		}, "\n[params.privacy]\n  storage_key = \"e2e-recaptcha-ready\"\n")

		resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": `(() => {
				const queue = [];
				let nextWid = 0;
				window.grecaptcha = {
					ready(cb) { queue.push(cb); },
				};
				window.__flushRecaptchaReady = () => {
					window.grecaptcha.render = (el) => {
						const wid = nextWid++;
						const c = el.closest('.g-recaptcha-container');
						c.insertAdjacentHTML('beforeend', '<div><div>widget</div></div>');
						return wid;
					};
					window.grecaptcha.getResponse = () => '';
					window.grecaptcha.execute = () => {};
					window.grecaptcha.reset = () => {};
					const pending = queue.splice(0, queue.length);
					pending.forEach((fn) => fn());
				};
			})();`,
		})
		if err != nil {
			t.Fatalf("addScriptToEvaluateOnNewDocument: %v", err)
		}
		var reg struct {
			Identifier string `json:"identifier"`
		}
		_ = json.Unmarshal(resBytes, &reg)
		t.Cleanup(func() {
			_, _ = sharedDriver.SendCmd("Page.removeScriptToEvaluateOnNewDocument", map[string]any{"identifier": reg.Identifier})
		})

		b := testkit.NewSession(t, sharedDriver, srv)
		b.ExpectResourceError(regexp.MustCompile(`recaptcha/api\.js`))
		b.Visit("/")
		b.Click("#gated [data-consent-load-once]")
		// Neither widget rendered yet because grecaptcha.ready callbacks haven't flushed.
		b.WaitNotHasClass("#ungated .g-recaptcha-filler", "d-none")
		b.WaitNotHasClass("#gated .g-recaptcha-filler", "d-none")

		b.Eval(`window.__flushRecaptchaReady()`, nil)
		b.WaitHasClass("#ungated .g-recaptcha-filler", "d-none")
		b.WaitHasClass("#gated .g-recaptcha-filler", "d-none")
		b.WaitAttr("#ungated .g-recaptcha", "data-recaptcha-widget-id", "0")
		b.WaitAttr("#gated .g-recaptcha", "data-recaptcha-widget-id", "1")
	})
}
