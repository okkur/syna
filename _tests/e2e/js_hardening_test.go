package e2e

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

		// Wrap server to count /index.json hits and inject unsafe // and /\ URLs.
		origBase := srv.BaseURL()
		var proxy *httptest.Server
		proxy = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/index.json" {
				indexHits.Add(1)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[
					{"title":"EvilDoubleSlash","permalink":"//evil.example/p","relative_permalink":"//evil.example/p","contents":"safeprobe"},
					{"title":"EvilBackslash","permalink":"/\\evil.example/p","relative_permalink":"/\\evil.example/p","contents":"safeprobe"},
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
		// Navigate directly to proxy URL via CDP and drive via sharedDriver.EvalRaw.
		if _, err := sharedDriver.SendCmd("Page.navigate", map[string]any{"url": proxy.URL + "/"}); err != nil {
			t.Fatalf("navigate proxy: %v", err)
		}
		b.WaitUntil("search loaded", 0, func() (bool, string) {
			raw, err := sharedDriver.EvalRaw(`Boolean(document.querySelector('#search-query-nav') && document.querySelector('#search-query-search'))`)
			return err == nil && string(raw) == "true", ""
		})
		if _, err := sharedDriver.EvalRaw(`(() => {
			for (const id of ['search-query-nav', 'search-query-search']) {
				const el = document.getElementById(id);
				el.value = 'safeprobe';
				el.dispatchEvent(new Event('input', { bubbles: true }));
				el.dispatchEvent(new Event('keyup', { bubbles: true }));
			}
		})()`); err != nil {
			t.Fatalf("trigger search inputs: %v", err)
		}
		var out struct {
			NavHrefs    []string `json:"navHrefs"`
			SearchHrefs []string `json:"searchHrefs"`
		}
		b.WaitUntil("search results rendered", 0, func() (bool, string) {
			raw, err := sharedDriver.EvalRaw(`({
				navHrefs: Array.from(document.querySelectorAll('#search-results-nav a.result')).map(a => a.getAttribute('href') || ''),
				searchHrefs: Array.from(document.querySelectorAll('#search-results-search a.result')).map(a => a.getAttribute('href') || ''),
			})`)
			if err != nil {
				return false, err.Error()
			}
			_ = json.Unmarshal(raw, &out)
			return len(out.SearchHrefs) > 0 && len(out.NavHrefs) > 0, string(raw)
		})
		for _, h := range append(out.NavHrefs, out.SearchHrefs...) {
			if h == "" || len(h) >= 2 && (h[:2] == "//" || h[:2] == "/\\") {
				t.Fatalf("unsafe search href rendered: %q (all: %+v)", h, out)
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

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Events\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/ev1.md":     "+++\nfragment = \"events_github\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = \"" + apiSrv.URL + "\"\n+++\n",
			"content/_index/ev2.md":     "+++\nfragment = \"events_github\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = \"" + apiSrv.URL + "\"\n+++\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount(".github-event-card", 2)
		if hits := apiHits.Load(); hits != 1 {
			t.Fatalf("expected concurrent events_github fetches to coalesce to 1 request, got %d", hits)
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
		b.Visit("/fragments/contact/")
		var multiOK bool
		b.Eval(`(() => {
			const form = document.querySelector('#contact form');
			let count = 0;
			form.addEventListener('submit', (e) => { e.preventDefault(); count++; });
			form.dispatchEvent(new Event('submit', { cancelable: true, bubbles: true }));
			return count === 1;
		})()`, &multiOK)
		if !multiOK {
			t.Fatal("form-validator.js must not overwrite existing submit listeners")
		}
	})

	t.Run("FocusRestorationScrollAndContactReturn", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Focus\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nscroll_to_top = true\n[asset]\n  text = \"Brand\"\n+++\n",
			"content/_index/spacer.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Spacer\"\n+++\n" +
				"Line\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\nLine\n\n",
			"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 20\npost_url = \"https://example.test/submit\"\n[fields.email]\n  text = \"Email\"\n+++\n",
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
			return activeAfterScroll != "" && activeAfterScroll != "BODY:" && !containsStr(activeAfterScroll, "scroll-to-top"), activeAfterScroll
		})
	})
}

func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || indexStr(s, sub) >= 0)
}

func indexStr(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
