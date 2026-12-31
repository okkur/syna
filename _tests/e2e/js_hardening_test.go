package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestJSHardeningRuntimeEdgeCases(t *testing.T) {
	t.Run("HeadAPIUpdateFalsyAndJQEmptySerialize", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")
		var res struct {
			Zero  int    `json:"zero"`
			False bool   `json:"falseVal"`
			Empty string `json:"empty"`
			Ser   string `json:"ser"`
		}
		b.Eval(`(() => {
			window.syna.api.register('test', 'k0', 42);
			window.syna.api.register('test', 'kb', true);
			window.syna.api.register('test', 'ks', 'hi');
			window.syna.api.update('test', 'k0', 0);
			window.syna.api.update('test', 'kb', false);
			window.syna.api.update('test', 'ks', '');
			const f = document.createElement('form');
			const ser = window.jqHelpers(f).serialize(true);
			return {
				zero: window.syna.api.get('test', 'k0'),
				falseVal: window.syna.api.get('test', 'kb'),
				empty: window.syna.api.get('test', 'ks'),
				ser,
			};
		})()`, &res)
		if res.Zero != 0 || res.False != false || res.Empty != "" || res.Ser != "{}" {
			t.Fatalf("unexpected SynaAPI/serialize result: %+v", res)
		}
	})

	t.Run("BootstrapHelperDynamicButtonsToggle", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/bitcoin-lightning/")
		var activeAfter bool
		b.Eval(`(() => {
			const wrap = document.createElement('div');
			wrap.className = 'btn-group btn-group-toggle';
			wrap.setAttribute('data-toggle', 'buttons');
			wrap.innerHTML = '<label class="btn btn-secondary"><input id="dyn-r1" type="radio" name="dyn" value="1">One</label>';
			document.body.appendChild(wrap);
			wrap.querySelector('label').click();
			const isActive = wrap.querySelector('label').classList.contains('active');
			wrap.remove();
			return isActive;
		})()`, &activeAfter)
		if !activeAfter {
			t.Fatal("expected bootstrap-helper.js to toggle dynamically appended [data-toggle=\"buttons\"] label")
		}
	})

	t.Run("SearchBlocksProtocolRelativeDedupFetchAndQueryParam", func(t *testing.T) {
		var indexHits atomic.Int32
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":        "+++\ntitle = \"Search\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/nav.md":    "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
			"content/_index/search.md": "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

		// Wrap server to count /index.json hits and inject unsafe // and /\ URLs both with and without relative_permalink.
		origBase := srv.BaseURL()
		var proxy *httptest.Server
		proxy = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/index.json" {
				indexHits.Add(1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[
					{"title":"EvilDoubleRel","permalink":"//evil.example/p","relative_permalink":"//evil.example/p","contents":"safeprobe"},
					{"title":"EvilBackRel","permalink":"/\\evil.example/p","relative_permalink":"/\\evil.example/p","contents":"safeprobe"},
					{"title":"EvilDoubleOnly","permalink":"//evil.example/only","contents":"safeprobe"},
					{"title":"EvilBackOnly","permalink":"/\\evil.example/only","contents":"safeprobe"},
					{"title":"SafeItem","permalink":"` + proxy.URL + `/","relative_permalink":"/","contents":"safeprobe"}
				]`))
				return
			}
			resp, err := http.Get(origBase + r.URL.RequestURI())
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			for k, vs := range resp.Header {
				for _, v := range vs {
					w.Header().Add(k, v)
				}
			}
			w.WriteHeader(resp.StatusCode)
			buf := make([]byte, 32*1024)
			for {
				n, rErr := resp.Body.Read(buf)
				if n > 0 {
					_, _ = w.Write(buf[:n])
				}
				if rErr != nil {
					break
				}
			}
		}))
		defer proxy.Close()

		b := testkit.NewSession(t, sharedDriver, srv)
		// Navigate to ?s=safeprobe so the search fragment initializes via query param, then trigger nav search too.
		if _, err := sharedDriver.SendCmd("Page.navigate", map[string]any{"url": proxy.URL + "/?s=safeprobe"}); err != nil {
			t.Fatalf("navigate proxy: %v", err)
		}
		b.WaitUntil("search inputs and query-param results loaded", 0, func() (bool, string) {
			raw, err := sharedDriver.EvalRaw(`({
				qVal: (document.getElementById('search-query-search') || {}).value || '',
				count: document.querySelectorAll('#search-results-search a.result').length,
			})`)
			if err != nil {
				return false, err.Error()
			}
			var st struct {
				QVal  string `json:"qVal"`
				Count int    `json:"count"`
			}
			_ = json.Unmarshal(raw, &st)
			return st.QVal == "safeprobe" && st.Count == 5, string(raw)
		})
		if _, err := sharedDriver.EvalRaw(`(() => {
			const el = document.getElementById('search-query-nav');
			el.value = 'safeprobe';
			el.dispatchEvent(new Event('input', { bubbles: true }));
		})()`); err != nil {
			t.Fatalf("trigger nav search input: %v", err)
		}

		var out struct {
			Nav    map[string]string `json:"nav"`
			Search map[string]string `json:"search"`
		}
		b.WaitUntil("both nav and search results rendered", 0, func() (bool, string) {
			raw, err := sharedDriver.EvalRaw(`(() => {
				const collect = (sel) => {
					const m = {};
					for (const a of document.querySelectorAll(sel)) {
						const title = (a.querySelector('.h5') || a).textContent.trim();
						m[title] = a.getAttribute('href') || '';
					}
					return m;
				};
				return {
					nav: collect('#search-results-nav a.result'),
					search: collect('#search-results-search a.result'),
				};
			})()`)
			if err != nil {
				return false, err.Error()
			}
			_ = json.Unmarshal(raw, &out)
			return len(out.Nav) == 5 && len(out.Search) == 5, string(raw)
		})
		for label, m := range map[string]map[string]string{"nav": out.Nav, "search": out.Search} {
			for _, evil := range []string{"EvilDoubleRel", "EvilBackRel", "EvilDoubleOnly", "EvilBackOnly"} {
				if m[evil] != "#" {
					t.Errorf("%s %s href = %q, want sanitized \"#\"", label, evil, m[evil])
				}
			}
			if m["SafeItem"] != proxy.URL+"/" && m["SafeItem"] != "/" {
				t.Errorf("%s SafeItem href = %q, want %q or \"/\"", label, m["SafeItem"], proxy.URL+"/")
			}
		}
		if hits := indexHits.Load(); hits != 1 {
			t.Fatalf("expected index.json fetch coalescing to 1 request across nav+search, got %d", hits)
		}
	})

	t.Run("EventsGitHubCoalescingAndLocalizedStrings", func(t *testing.T) {
		var apiHits atomic.Int32
		apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiHits.Add(1)
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"type":"PushEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"created_at":"2026-01-01T00:00:00Z","payload":{"ref":"refs/heads/main","size":1}}]`))
		}))
		defer apiSrv.Close()

		deCfg := "\n[languages.en]\n  locale = \"en-US\"\n  weight = 1\n  contentDir = \"content/en\"\n[languages.de]\n  locale = \"de-DE\"\n  weight = 2\n  contentDir = \"content/de\"\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/en/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/de/_index.md":       "+++\ntitle = \"Events\"\n+++\n",
			"content/de/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/de/_index/ev1.md":   "+++\nfragment = \"events\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = \"" + apiSrv.URL + "\"\nprepopulate = false\n+++\n",
			"content/de/_index/ev2.md":   "+++\nfragment = \"events\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = \"" + apiSrv.URL + "\"\nprepopulate = false\n+++\n",
		}, deCfg)
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/de/")
		b.Click(`#ev1 [data-consent-allow-service="github"]`)
		b.WaitCount("#ev1 .codehosting-event-card", 1)
		b.WaitCount("#ev2 .codehosting-event-card", 1)
		b.WaitTextContains("#ev1 .codehosting-event-card", "1 Commit")
		b.WaitTextContains("#ev2 .codehosting-event-card", "1 Commit")
		b.WaitTextNotContains("#ev1 .codehosting-event-card", "Pushed")
		if hits := apiHits.Load(); hits != 1 {
			t.Fatalf("expected concurrent events fetches to coalesce to 1 request, got %d", hits)
		}
	})

	t.Run("StripeTargetFragmentTrimAndFormValidatorMultiListener", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/stripe/")
		b.Eval(`window.syna.stream.publish('pricing:change', { fragment: '  stripe  ', product: 'TrimmedPlan', price: '$5' })`, nil)
		b.WaitUntil("stripe trims targetFragment", 0, func() (bool, string) {
			var txt string
			b.Eval(`(document.querySelector('#stripe [data-render="product"]') || {}).textContent || ''`, &txt)
			return txt == "TrimmedPlan", txt
		})

		// Attach pre-existing onsubmit AND addEventListener('submit') BEFORE contact.js / form-validator.js initializes.
		resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": `(() => {
				if (location.pathname !== '/fragments/contact/') return;
				window.__preLog = [];
				const hook = () => {
					const form = document.querySelector('#contact form.contact');
					if (!form || form.__preHooked) return false;
					form.__preHooked = true;
					form.onsubmit = (e) => { e.preventDefault(); window.__preLog.push('onsubmit'); return false; };
					form.addEventListener('submit', (e) => { e.preventDefault(); window.__preLog.push('listener'); });
					return true;
				};
				const obs = new MutationObserver(() => {
					if (hook()) obs.disconnect();
				});
				obs.observe(document, { childList: true, subtree: true });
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

		b.Visit("/fragments/contact/")
		var preLog []string
		b.Eval(`(() => {
			const form = document.querySelector('#contact form.contact');
			form.dispatchEvent(new Event('submit', { cancelable: true, bubbles: true }));
			return window.__preLog;
		})()`, &preLog)
		if !slices.Contains(preLog, "onsubmit") || !slices.Contains(preLog, "listener") {
			t.Fatalf("form-validator.js overwrote pre-existing submit handlers: preLog=%v", preLog)
		}
		// Validator itself must also have run and shown the generic error on invalid empty submit.
		b.WaitNotHasClass("#contact form.contact .generic-error", "d-none")
	})

	t.Run("FocusRestorationScrollAndContactReturn", func(t *testing.T) {
		submitSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		}))
		defer submitSrv.Close()

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Focus\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nscroll_to_top = true\n[asset]\n  text = \"Brand\"\n+++\n",
			"content/_index/spacer.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Spacer\"\n+++\n" +
				strings.Repeat("Line\n\n", 25),
			"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 20\npost_url = \"" + submitSrv.URL + "/submit\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 600)
		b.Visit("/")
		b.ScrollTo(0, 600)
		b.WaitVisible(".scroll-to-top")
		b.Focus(".scroll-to-top")
		b.PressKey("Enter", false)
		var activeAfterScroll string
		b.WaitUntil("scroll-to-top moves focus away from hidden button", 0, func() (bool, string) {
			b.Eval(`document.activeElement ? document.activeElement.tagName + ':' + (document.activeElement.className || '') : ''`, &activeAfterScroll)
			return activeAfterScroll != "" && activeAfterScroll != "BODY:" && !strings.Contains(activeAfterScroll, "scroll-to-top"), activeAfterScroll
		})

		// Submit contact form, verify .should-fade becomes inert, then click return-form and verify focus returns to email input.
		b.Type(`#contact input[name="email"]`, "ada@example.test")
		b.WaitDisabled("#contact form button.submit-btn", false)
		b.Click("#contact form button.submit-btn")
		b.WaitNotHasClass("#contact .generic-success", "hidden")
		var inertBefore bool
		b.Eval(`Boolean(document.querySelector('#contact .should-fade').inert)`, &inertBefore)
		if !inertBefore {
			t.Fatal("expected .should-fade to become inert after contact form success")
		}
		b.Click(`#contact [data-action="return-form"]`)
		b.WaitHasClass("#contact .generic-success", "hidden")
		b.WaitFocused(`#contact input[name="email"]`)
		var inertAfter bool
		b.Eval(`Boolean(document.querySelector('#contact .should-fade').inert)`, &inertAfter)
		if inertAfter {
			t.Fatal("expected .should-fade inert to be cleared after clicking return-form")
		}
	})
}
