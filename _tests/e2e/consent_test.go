package e2e

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestConsentUIFlowsAcrossTiers(t *testing.T) {
	t.Run("Tier0CleanPageHasZeroBannerAndAssets", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Static\"\n+++\nClean.\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		var present bool
		b.Eval(`Boolean(document.getElementById('syna-consent-banner') || document.getElementById('syna-consent-dialog') || (window.syna && window.syna.consent))`, &present)
		if present {
			t.Fatal("Tier 0 page must not render consent UI or register window.syna.consent")
		}
	})

	t.Run("Tier1NoticeBottomAndTopPersistAcrossReload", func(t *testing.T) {
		for _, pos := range []string{"bottom", "top"} {
			pos := pos
			t.Run(pos, func(t *testing.T) {
				key := "e2e-t1-" + pos
				srv := buildAndServeE2ESite(t, "", map[string]string{
					"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
					"content/_index/index.md":   "+++\nheadless = true\n+++\n",
					"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"T1\"\n+++\nBody.\n",
				}, fmt.Sprintf("\n[params.privacy]\n  notice = true\n  position = %q\n  storage_key = %q\n", pos, key))

				b := testkit.NewSession(t, sharedDriver, srv)
				b.Visit("/")
				b.WaitVisible("#syna-consent-banner")
				b.WaitUntil("tier1 banner positioned at viewport edge", 0, func() (bool, string) {
					var diff float64
					if pos == "bottom" {
						b.Eval(`Math.abs(document.getElementById('syna-consent-banner').getBoundingClientRect().bottom - window.innerHeight)`, &diff)
					} else {
						b.Eval(`Math.abs(document.getElementById('syna-consent-banner').getBoundingClientRect().top)`, &diff)
					}
					return diff <= 2, fmt.Sprintf("edge diff=%.2f", diff)
				})
				b.Click("#syna-consent-banner [data-consent-acknowledge]")
				b.WaitHasClass("#syna-consent-banner", "d-none")
				b.Visit("/")
				b.WaitHasClass("#syna-consent-banner", "d-none")
			})
		}
	})

	t.Run("Tier2RejectDialogSaveChangeDiffAndKeyboard", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"T2\"\n+++\n<a id=\"open-prefs-link\" href=\"#consent-settings\">Manage Privacy</a>\n",
		}, `
[markup.goldmark.renderer]
  unsafe = true

[params.privacy]
  storage_key = "e2e-t2"
  background = "dark"
  privacy_policy_url = "/privacy/"

  [params.privacy.services.demo-svc]
    category = "analytics"
    label = "Demo Analytics"
    provider = "Example Org"
    description = "Measures page views."
`)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitVisible("#syna-consent-banner")
		b.WaitNotHasClass("#syna-consent-banner", "d-none")

		// Reject all hides banner, stores analytics=false, shows revoke button.
		b.Click("#syna-consent-banner [data-consent-reject]")
		b.WaitHasClass("#syna-consent-banner", "d-none")
		b.WaitVisible("#syna-consent-revoke")

		var stored string
		b.Eval(`window.localStorage.getItem('e2e-t2') || ''`, &stored)
		if !strings.Contains(stored, `"analytics":false`) || !strings.Contains(stored, `"demo-svc"`) {
			t.Fatalf("unexpected stored consent after reject: %s", stored)
		}

		// Open dialog via revoke button, toggle analytics on, save, verify event & persistence.
		b.Eval(`window.__consentEvents = []; window.addEventListener('syna:consent:change', (e) => window.__consentEvents.push(e.detail));`, nil)
		b.Click("#syna-consent-revoke")
		b.WaitUntil("dialog opens", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.Click("#syna-consent-cat-analytics")
		b.Click("#syna-consent-dialog [data-consent-save]")
		b.WaitUntil("dialog closes and event fired", 0, func() (bool, string) {
			var res struct {
				Open      bool `json:"open"`
				Analytics bool `json:"analytics"`
				Events    int  `json:"events"`
			}
			b.Eval(`(() => ({
				open: Boolean(document.getElementById('syna-consent-dialog').open),
				analytics: Boolean(window.syna.consent.has('analytics')),
				events: (window.__consentEvents || []).length,
			}))()`, &res)
			return !res.Open && res.Analytics && res.Events == 1, fmt.Sprintf("%+v", res)
		})

		// Open dialog via #consent-settings link and close with Escape.
		b.Click("#open-prefs-link")
		b.WaitUntil("dialog opens from hash link", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.PressKey("Escape", false)
		b.WaitUntil("dialog closes on Escape", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return !open, fmt.Sprintf("open=%v", open)
		})

		// Change-diff reconfirmation: seed older knownGlobalServices and reload.
		b.Eval(`window.localStorage.setItem('e2e-t2', JSON.stringify({
			v: 2, tier: 2, policyVersion: 1, hash: '00000000',
			categories: { necessary: true, analytics: true, external: false },
			services: {},
			knownGlobalServices: ['old-svc']
		}));`, nil)
		b.Visit("/")
		b.WaitVisible("#syna-consent-banner")
		b.WaitNotHasClass("#syna-consent-banner [data-consent-diff]", "d-none")
		b.WaitTextContains("#syna-consent-banner [data-consent-diff]", "Demo Analytics")
	})

	t.Run("BannerContrastAcrossBackgroundPalettes", func(t *testing.T) {
		const contrastCheckJS = `((selectors) => {` + contrastHelpersJS + `
			let checked = 0;
			const failures = [];
			for (const el of document.querySelectorAll(selectors)) {
				const cs = getComputedStyle(el);
				if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
				const rect = el.getBoundingClientRect();
				if (rect.width === 0 && rect.height === 0) continue;
				const txt = (el.textContent || '').trim();
				if (!txt) continue;
				checked++;
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(cs.color), bg);
				const r = ratio(fg, bg);
				const fs = parseFloat(cs.fontSize) || 16;
				const fw = parseInt(cs.fontWeight, 10) || 400;
				const minRatio = (fs >= 24 || (fw >= 700 && fs >= 18.66)) ? 3.0 : 4.5;
				if (r < minRatio) {
					failures.push(el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2) + ' min=' + minRatio.toFixed(1) + ' text=' + txt.slice(0, 20));
				}
			}
			return { checked, failures };
		})`
		type contrastResult struct {
			Checked  int      `json:"checked"`
			Failures []string `json:"failures"`
		}
		for _, bg := range []string{"dark", "light", "primary", "secondary"} {
			bg := bg
			t.Run(bg, func(t *testing.T) {
				srv := buildAndServeE2ESite(t, "", map[string]string{
					"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
					"content/_index/index.md":   "+++\nheadless = true\n+++\n",
					"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"C\"\n+++\nBody.\n",
				}, fmt.Sprintf("\n[params.privacy]\n  background = %q\n  privacy_policy_url = \"/privacy/\"\n  [params.privacy.services.demo]\n    category = \"analytics\"\n    label = \"Demo\"\n", bg))

				b := testkit.NewSession(t, sharedDriver, srv)
				b.Visit("/")
				b.WaitVisible("#syna-consent-banner")
				var res contrastResult
				b.Eval(contrastCheckJS+`("#syna-consent-banner .btn, #syna-consent-banner .syna-consent-link")`, &res)
				if res.Checked == 0 || len(res.Failures) > 0 {
					t.Fatalf("consent banner bg-%s contrast check failed (checked=%d): %v", bg, res.Checked, res.Failures)
				}
			})
		}
	})
}

func TestConsentZeroPreConsentRequestsForAnalyticsAndConfig(t *testing.T) {
	var matomoJS, matomoPHP, extJS, extCSS, cmpLoader atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("/matomo.js", func(w http.ResponseWriter, r *http.Request) {
		matomoJS.Add(1)
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte("window.__matomoLoaded = true;"))
	})
	mux.HandleFunc("/matomo.php", func(w http.ResponseWriter, r *http.Request) {
		matomoPHP.Add(1)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/ext-widget.js", func(w http.ResponseWriter, r *http.Request) {
		extJS.Add(1)
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte("window.__extWidgetLoaded = true;"))
	})
	mux.HandleFunc("/ext-font.css", func(w http.ResponseWriter, r *http.Request) {
		extCSS.Add(1)
		w.Header().Set("Content-Type", "text/css")
		_, _ = w.Write([]byte("#font-probe { color: rgb(255, 0, 0); }"))
	})
	mux.HandleFunc("/cmp-loader.js", func(w http.ResponseWriter, r *http.Request) {
		cmpLoader.Add(1)
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte("window.__cmpLoaderLoaded = true;"))
	})
	mock := httptest.NewServer(mux)
	t.Cleanup(mock.Close)

	cfg := fmt.Sprintf(`
[markup.goldmark.renderer]
  unsafe = true

[params.privacy]
  storage_key = "e2e-zero-req"

[params.analytics.matomo]
  url = %q
  id = 42
  disable_cookies = false
`, mock.URL)

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": fmt.Sprintf("+++\nfragment = \"config\"\nweight = 1\n"+
			"[[config]]\n  type = \"js\"\n  resource = \"%s/ext-widget.js\"\n"+
			"[[config]]\n  type = \"css\"\n  resource = \"%s/ext-font.css\"\n"+
			"[[config]]\n  type = \"js\"\n  consent = false\n  html = '<script src=\"%s/cmp-loader.js\"></script>'\n+++\n",
			mock.URL, mock.URL, mock.URL),
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ZeroReq\"\n+++\n<p id=\"font-probe\">Probe</p>\n",
	}, cfg)

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")
	b.WaitVisible("#syna-consent-banner")

	// Wait until the exempt CMP loader script runs so we know page load completed.
	b.WaitUntil("ungated cmp-loader runs", 0, func() (bool, string) {
		var loaded bool
		b.Eval(`Boolean(window.__cmpLoaderLoaded)`, &loaded)
		return loaded, fmt.Sprintf("cmpLoaderLoaded=%v", loaded)
	})
	if matomoJS.Load() != 0 || matomoPHP.Load() != 0 || extJS.Load() != 0 || extCSS.Load() != 0 {
		t.Fatalf("expected 0 pre-consent hits, got matomoJS=%d matomoPHP=%d extJS=%d extCSS=%d",
			matomoJS.Load(), matomoPHP.Load(), extJS.Load(), extCSS.Load())
	}

	// Reject all keeps all gated requests at zero.
	b.Click("#syna-consent-banner [data-consent-reject]")
	b.WaitHasClass("#syna-consent-banner", "d-none")
	b.WaitVisible("#syna-consent-revoke")
	if matomoJS.Load() != 0 || matomoPHP.Load() != 0 || extJS.Load() != 0 || extCSS.Load() != 0 {
		t.Fatalf("expected 0 hits after Reject all, got matomoJS=%d matomoPHP=%d extJS=%d extCSS=%d",
			matomoJS.Load(), matomoPHP.Load(), extJS.Load(), extCSS.Load())
	}

	// Enable Analytics only -> Matomo loads, external config stays blocked.
	b.Click("#syna-consent-revoke")
	b.WaitUntil("dialog open", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	b.Click("#syna-consent-cat-analytics")
	b.Click("#syna-consent-dialog [data-consent-save]")
	b.WaitUntil("matomo loaded after analytics consent", 0, func() (bool, string) {
		var loaded bool
		b.Eval(`Boolean(window.__matomoLoaded)`, &loaded)
		return loaded && matomoJS.Load() >= 1, fmt.Sprintf("loaded=%v matomoJS=%d", loaded, matomoJS.Load())
	})
	if extJS.Load() != 0 || extCSS.Load() != 0 {
		t.Fatalf("external resources must stay blocked with Analytics-only consent: extJS=%d extCSS=%d", extJS.Load(), extCSS.Load())
	}

	// Enable External -> ext-widget.js executes and ext-font.css applies style.
	b.Click("#syna-consent-revoke")
	b.WaitUntil("dialog open for external", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	b.Click("#syna-consent-cat-external")
	b.Click("#syna-consent-dialog [data-consent-save]")
	b.WaitUntil("external js and css active", 0, func() (bool, string) {
		var res struct {
			JS    bool   `json:"js"`
			Color string `json:"color"`
		}
		b.Eval(`(() => ({
			js: Boolean(window.__extWidgetLoaded),
			color: getComputedStyle(document.getElementById('font-probe')).color,
		}))()`, &res)
		return res.JS && res.Color == "rgb(255, 0, 0)" && extJS.Load() >= 1 && extCSS.Load() >= 1, fmt.Sprintf("%+v extJS=%d extCSS=%d", res, extJS.Load(), extCSS.Load())
	})

	// Revoke Analytics -> reload prompt becomes visible.
	b.Click("#syna-consent-revoke")
	b.WaitUntil("dialog open for revoke", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	b.Click("#syna-consent-cat-analytics")
	b.Click("#syna-consent-dialog [data-consent-save]")
	b.WaitNotHasClass("[data-consent-reload-banner]", "d-none")
}

func TestConsentFacadesZeroPreConsentRequestsAndLifecycle(t *testing.T) {
	var embedHits, eventsHits, avatarHits, recaptchaHits, stripeHits atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("/embed.html", func(w http.ResponseWriter, r *http.Request) {
		embedHits.Add(1)
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>Ext</title><body><p id='ext-embed-ok'>OK</p></body>"))
	})
	var mockURL string
	mux.HandleFunc("/events/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		eventsHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fmt.Sprintf(`[{"id":"1","type":"PushEvent","actor":{"login":"alice","avatar_url":"%s/avatar.png"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","size":1},"created_at":"2026-12-11T00:00:00Z"}]`, mockURL)))
	})
	mux.HandleFunc("/avatar.png", func(w http.ResponseWriter, r *http.Request) {
		avatarHits.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(testkit.PNG1x1)
	})
	mux.HandleFunc("/recaptcha.js", func(w http.ResponseWriter, r *http.Request) {
		recaptchaHits.Add(1)
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte(`window.grecaptcha = {
			render: function(el) {
				var d = document.createElement('div');
				d.appendChild(document.createElement('div'));
				el.parentNode.appendChild(d);
				return 0;
			},
			getResponse: function() { return 'mock-token'; },
			execute: function() {},
			reset: function() {}
		};`))
	})
	mux.HandleFunc("/stripe-buy.js", func(w http.ResponseWriter, r *http.Request) {
		stripeHits.Add(1)
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte(`if (!customElements.get('stripe-buy-button')) {
			customElements.define('stripe-buy-button', class extends HTMLElement {
				connectedCallback() { this.dataset.mounted = 'true'; }
			});
		}`))
	})
	mock := httptest.NewServer(mux)
	mockURL = mock.URL
	t.Cleanup(mock.Close)

	contactSrc, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", "contact.html"))
	if err != nil {
		t.Fatal(err)
	}
	contactPatched := strings.ReplaceAll(string(contactSrc), "https://www.google.com/recaptcha/api.js", mock.URL+"/recaptcha.js")

	stripeSrc, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "layouts", "partials", "fragments", "stripe.html"))
	if err != nil {
		t.Fatal(err)
	}
	stripePatched := strings.ReplaceAll(string(stripeSrc), "https://js.stripe.com/v3/buy-button.js", mock.URL+"/stripe-buy.js")

	cfg := `
[markup.goldmark.renderer]
  unsafe = true

[security.http]
  urls = ["^http://127\\.0\\.0\\.1:[0-9]+/"]

[params.privacy]
  storage_key = "e2e-facades"
`

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"layouts/partials/fragments/contact.html": contactPatched,
		"layouts/partials/fragments/stripe.html":  stripePatched,
		"content/_index.md":                       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":                 "+++\nheadless = true\n+++\n",
		"content/_index/intro.md":                 "+++\nfragment = \"content\"\nweight = 1\ntitle = \"Facades\"\n+++\n<a id=\"open-prefs\" href=\"#consent-settings\">Privacy</a>\n",
		"content/_index/ext_embed.md":             fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 10\nmedia_source = %q\n+++\n", mock.URL+"/embed.html"),
		"content/_index/ev_live.md":               fmt.Sprintf("+++\nfragment = \"events\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = %q\nprepopulate = false\ncache_ttl = 0\n+++\n", mock.URL+"/events"),
		"content/_index/ev_static.md":             fmt.Sprintf("+++\nfragment = \"events\"\nweight = 25\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\ncache_ttl = 0\n+++\n", mock.URL+"/events"),
		"content/_index/cap_contact.md":           "+++\nfragment = \"contact\"\nweight = 30\npost_url = \"/__test__/echo\"\n[fields.name]\n  text = \"Name\"\n[fields.email]\n  text = \"Email\"\n[fields.message]\n  text = \"Message\"\n[recaptcha]\n  sitekey = \"mock-key\"\n+++\n",
		"content/_index/s_buy.md":                 "+++\nfragment = \"stripe\"\nweight = 40\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\nproduct = \"Widget\"\nprice = \"$5\"\n+++\n",
	}, cfg)

	// Build-time prepopulation hit /events and /avatar.png once for ev_static; reset counters before browser visits.
	if avatarHits.Load() < 1 {
		t.Fatalf("expected build-time avatar self-hosting hit for ev_static, got %d", avatarHits.Load())
	}
	eventsHits.Store(0)
	avatarHits.Store(0)

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")

	// Tier 0: no global banner; all 5 external endpoints have 0 browser hits.
	b.WaitCount("#syna-consent-banner", 0)
	b.WaitCount("#ev_static .codehosting-event-card", 1)
	b.WaitCount("#ev_static img.codehosting-event-card__avatar", 1)
	var staticAvatar struct {
		OK         bool `json:"ok"`
		SameOrigin bool `json:"sameOrigin"`
	}
	b.Eval(`(() => {
		const img = document.querySelector('#ev_static img.codehosting-event-card__avatar');
		if (!img) return { ok: false, sameOrigin: false };
		const sameOrigin = new URL(img.src, window.location.href).origin === window.location.origin;
		return { ok: Boolean(img.complete && img.naturalWidth > 0), sameOrigin };
	})()`, &staticAvatar)
	if !staticAvatar.OK || !staticAvatar.SameOrigin {
		t.Fatalf("expected ev_static avatar to be loaded and same-origin, got %+v", staticAvatar)
	}
	if embedHits.Load() != 0 || eventsHits.Load() != 0 || avatarHits.Load() != 0 || recaptchaHits.Load() != 0 || stripeHits.Load() != 0 {
		t.Fatalf("expected 0 pre-consent hits, got embed=%d events=%d avatar=%d recaptcha=%d stripe=%d",
			embedHits.Load(), eventsHits.Load(), avatarHits.Load(), recaptchaHits.Load(), stripeHits.Load())
	}

	// Embed: Load once loads iframe without persisting across reload.
	b.Click("#ext_embed [data-consent-load-once]")
	b.WaitUntil("embed iframe loaded", 0, func() (bool, string) {
		return embedHits.Load() == 1, fmt.Sprintf("embedHits=%d", embedHits.Load())
	})
	b.Visit("/")
	b.WaitCount("#ext_embed [data-consent-facade]:not([data-consent-revealed])", 1)

	// Live events: Always allow persists across reload.
	b.Click("#ev_live [data-consent-allow-service=\"github\"]")
	b.WaitCount("#ev_live .codehosting-event-card", 1)
	if eventsHits.Load() < 1 {
		t.Fatalf("expected eventsHits >= 1 after Always allow, got %d", eventsHits.Load())
	}
	b.Visit("/")
	b.WaitCount("#ev_live .codehosting-event-card", 1)

	// Revoke github in dialog -> re-locks live events facade immediately in DOM.
	b.Click("#open-prefs")
	b.WaitUntil("dialog opens", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	b.Click(`#syna-consent-dialog [data-consent-service-toggle="github"]`)
	b.Click(`#syna-consent-dialog [data-consent-save]`)
	b.WaitCount("#ev_live [data-consent-facade]:not([data-consent-revealed])", 1)

	// Contact reCAPTCHA: locked submit does NOT post; Load once loads api.js and enables submit.
	b.Eval(`(() => {
		document.querySelector('#cap_contact input[name=name]').value = 'Alice';
		document.querySelector('#cap_contact input[name=email]').value = 'alice@example.test';
		document.querySelector('#cap_contact textarea[name=message]').value = 'Hello';
		document.querySelector('#cap_contact input[name=name]').dispatchEvent(new Event('input', { bubbles: true }));
		document.querySelector('#cap_contact input[name=email]').dispatchEvent(new Event('input', { bubbles: true }));
		document.querySelector('#cap_contact textarea[name=message]').dispatchEvent(new Event('input', { bubbles: true }));
		document.querySelector('#cap_contact form.contact').dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
	})()`, nil)
	if recaptchaHits.Load() != 0 {
		t.Fatalf("submit while locked must not load recaptcha, got hits=%d", recaptchaHits.Load())
	}
	b.WaitHasClass("#cap_contact .generic-success", "hidden")
	b.Click("#cap_contact [data-consent-load-once]")
	b.WaitUntil("recaptcha loaded and widget rendered", 0, func() (bool, string) {
		var ok bool
		b.Eval(`(() => {
			const btn = document.querySelector('#cap_contact button.g-recaptcha');
			return Boolean(btn && !btn.disabled && window.grecaptcha);
		})()`, &ok)
		return ok && recaptchaHits.Load() >= 1, fmt.Sprintf("ok=%v hits=%d", ok, recaptchaHits.Load())
	})

	// Stripe: Load once loads buy-button script and mounts custom element.
	b.Click("#s_buy [data-consent-load-once]")
	b.WaitUntil("stripe buy-button mounted", 0, func() (bool, string) {
		var mounted bool
		b.Eval(`Boolean(document.querySelector('#s_buy stripe-buy-button[data-mounted="true"]'))`, &mounted)
		return mounted && stripeHits.Load() >= 1, fmt.Sprintf("mounted=%v hits=%d", mounted, stripeHits.Load())
	})
}

func TestConsentFacadeContrastAcrossAllSurfaces(t *testing.T) {
	const contrastCheckJS = `((selectors) => {` + contrastHelpersJS + `
		let checked = 0;
		const failures = [];
		for (const el of document.querySelectorAll(selectors)) {
			const cs = getComputedStyle(el);
			if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
			const rect = el.getBoundingClientRect();
			if (rect.width === 0 && rect.height === 0) continue;
			const txt = (el.textContent || '').trim();
			if (!txt) continue;
			checked++;
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(cs.color), bg);
			const r = ratio(fg, bg);
			const fs = parseFloat(cs.fontSize) || 16;
			const fw = parseInt(cs.fontWeight, 10) || 400;
			const minRatio = (fs >= 24 || (fw >= 700 && fs >= 18.66)) ? 3.0 : 4.5;
			if (r < minRatio) {
				failures.push(el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2) + ' min=' + minRatio.toFixed(1) + ' text=' + txt.slice(0, 24));
			}
		}
		return { checked, failures };
	})`
	type contrastResult struct {
		Checked  int      `json:"checked"`
		Failures []string `json:"failures"`
	}

	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Facade Contrast\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
	}
	surfaces := []string{"white", "light", "secondary", "primary", "dark", "black"}
	for i, bg := range surfaces {
		files[fmt.Sprintf("content/_index/f_%s.md", bg)] = fmt.Sprintf(
			"+++\nfragment = \"embed\"\nweight = %d\nbackground = %q\nratio = \"16by9\"\nmedia_source = \"https://www.youtube-nocookie.com/embed/abc\"\n+++\n",
			(i+1)*10, bg,
		)
	}

	srv := buildAndServeE2ESite(t, "", files, "\nignoreLogs = [\"syna-external-media-fetch\"]\n[params.privacy]\n  privacy_policy_url = \"/privacy/\"\n")
	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 900)
	b.Visit("/")

	for _, bg := range surfaces {
		sel := fmt.Sprintf("#f_%s", bg)
		var res contrastResult
		b.Eval(contrastCheckJS+fmt.Sprintf(`("%s .syna-consent-facade__title, %s .syna-consent-facade__notice, %s .syna-consent-link, %s .syna-consent-facade .btn")`, sel, sel, sel, sel), &res)
		if res.Checked == 0 || len(res.Failures) > 0 {
			t.Errorf("facade bg-%s contrast check failed (checked=%d): %v", bg, res.Checked, res.Failures)
		}
	}

	// Verify mobile viewport has zero horizontal overflow and zero button clipping inside facade.
	b.SetViewport(375, 667)
	var clipReport struct {
		Overflow bool     `json:"overflow"`
		Clipped  []string `json:"clipped"`
	}
	b.Eval(`(() => {
		const clipped = [];
		for (const f of document.querySelectorAll('.syna-consent-facade')) {
			const fr = f.getBoundingClientRect();
			for (const btn of f.querySelectorAll('.btn')) {
				const br = btn.getBoundingClientRect();
				if (br.bottom > fr.bottom + 2) {
					clipped.push(btn.textContent.trim() + ' btnBottom=' + br.bottom.toFixed(1) + ' facadeBottom=' + fr.bottom.toFixed(1));
				}
			}
		}
		return { overflow: document.documentElement.scrollWidth > window.innerWidth, clipped };
	})()`, &clipReport)
	if clipReport.Overflow || len(clipReport.Clipped) > 0 {
		t.Fatalf("mobile facade layout check failed: %+v", clipReport)
	}
}

func makeWhitePNG(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, white)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode white png: %v", err)
	}
	return buf.String()
}

func TestConsentPreviewEnforceAndContrastOverBrightImage(t *testing.T) {
	whitePNG := makeWhitePNG(t, 160, 90)

	var enforceHits atomic.Int64
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/embed.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<!doctype html><title>Ext</title><body><p id='ext-ok'>OK</p></body>"))
		case "/enforce.html":
			enforceHits.Add(1)
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<!doctype html><title>Enforce</title><body><p id='enf-ok'>OK</p></body>"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(mock.Close)

	// Part A: Contrast over pure-white image on light and custom light-primary surfaces + mobile layout.
	// Part B: Gated enforce=true lifecycle.
	cfg := `
[params.colors]
  primary = "#ffeb3b"
  secondary = "#868e96"
  success = "#008f54"
  info = "#00c9dc"
  warning = "#fdf314"
  danger = "#dc1200"
  light = "#f8f9fa"
  dark = "#343a40"

[params.privacy]
  storage_key = "e2e-preview-enforce"
  privacy_policy_url = "/privacy/"
`
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"assets/images/white.png": whitePNG,
		"content/_index.md":       "+++\ntitle = \"Preview Test\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/p_light.md": fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 10\nbackground = \"light\"\nratio = \"16by9\"\n"+
			"media_source = %q\n[consent.preview]\n  image = \"white.png\"\n  text = \"White preview\"\n+++\n", mock.URL+"/embed.html"),
		"content/_index/p_primary.md": fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 20\nbackground = \"primary\"\nratio = \"16by9\"\n"+
			"media_source = %q\n[consent.preview]\n  image = \"white.png\"\n  text = \"Primary white preview\"\n+++\n", mock.URL+"/embed.html"),
		"content/_index/p_enforce.md": fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 30\nbackground = \"light\"\nratio = \"16by9\"\n"+
			"media_source = %q\n[consent]\n  provider = \"ExampleVideo\"\n[consent.preview]\n  image = \"white.png\"\n  enforce = true\n+++\n", mock.URL+"/enforce.html"),
	}, cfg)

	t.Run("ContrastAndGatedEnforce", func(t *testing.T) {
	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 900)
	b.Visit("/")

	// Part A: image load, z-index stacking, and WCAG AA contrast over worst-case pure white.
	const checkPreviewJS = `((sectionSel) => {` + contrastHelpersJS + `
		const sec = document.querySelector(sectionSel);
		const facade = sec && sec.querySelector('.syna-consent-facade--has-preview');
		if (!facade) return { ok: false, failures: ['missing facade'] };
		const img = facade.querySelector('.syna-consent-facade__preview');
		const scrim = facade.querySelector('.syna-consent-facade__scrim');
		const content = facade.querySelector('.syna-consent-facade__content');
		const failures = [];
		if (!img || !img.complete || img.naturalWidth === 0) failures.push('preview img not loaded');
		const zImg = parseInt(getComputedStyle(img).zIndex, 10) || 0;
		const zScrim = parseInt(getComputedStyle(scrim).zIndex, 10) || 0;
		const zContent = parseInt(getComputedStyle(content).zIndex, 10) || 0;
		if (!(zScrim > zImg && zContent > zScrim)) {
			failures.push('bad z-index order img=' + zImg + ' scrim=' + zScrim + ' content=' + zContent);
		}
		const white = [255, 255, 255, 1];
		const scrimOverWhite = blend(parseRGBA(getComputedStyle(scrim).backgroundColor), white);
		const targets = facade.querySelectorAll('.syna-consent-facade__title, .syna-consent-facade__notice, .syna-consent-link, .btn');
		let checked = 0;
		for (const el of targets) {
			const cs = getComputedStyle(el);
			if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
			const rect = el.getBoundingClientRect();
			if (rect.width === 0 && rect.height === 0) continue;
			const txt = (el.textContent || '').trim();
			if (!txt) continue;
			checked++;
			const ownBg = parseRGBA(cs.backgroundColor);
			const bg = ownBg[3] > 0 ? blend(ownBg, scrimOverWhite) : scrimOverWhite;
			const fg = blend(parseRGBA(cs.color), bg);
			const r = ratio(fg, bg);
			const fs = parseFloat(cs.fontSize) || 16;
			const fw = parseInt(cs.fontWeight, 10) || 400;
			const minRatio = (fs >= 24 || (fw >= 700 && fs >= 18.66)) ? 3.0 : 4.5;
			if (r < minRatio) {
				failures.push(el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2) + ' min=' + minRatio.toFixed(1) + ' text=' + txt.slice(0, 24));
			}
		}
		return { ok: checked > 0 && failures.length === 0, checked, failures };
	})`
	for _, sel := range []string{"#p_light", "#p_primary"} {
		var res struct {
			OK       bool     `json:"ok"`
			Checked  int      `json:"checked"`
			Failures []string `json:"failures"`
		}
		b.Eval(checkPreviewJS+fmt.Sprintf(`(%q)`, sel), &res)
		if !res.OK {
			t.Errorf("%s preview contrast/stack check failed (checked=%d): %v", sel, res.Checked, res.Failures)
		}
	}

	// Mobile viewport overflow and button clipping.
	b.SetViewport(375, 667)
	var clipReport struct {
		Overflow bool     `json:"overflow"`
		Clipped  []string `json:"clipped"`
	}
	b.Eval(`(() => {
		const clipped = [];
		for (const f of document.querySelectorAll('.syna-consent-facade--has-preview')) {
			const fr = f.getBoundingClientRect();
			for (const btn of f.querySelectorAll('.btn')) {
				const br = btn.getBoundingClientRect();
				if (br.width === 0 && br.height === 0) continue;
				if (br.bottom > fr.bottom + 2) {
					clipped.push(btn.textContent.trim() + ' btnBottom=' + br.bottom.toFixed(1) + ' facadeBottom=' + fr.bottom.toFixed(1));
				}
			}
		}
		return { overflow: document.documentElement.scrollWidth > window.innerWidth, clipped };
	})()`, &clipReport)
	if clipReport.Overflow || len(clipReport.Clipped) > 0 {
		t.Fatalf("mobile preview facade layout check failed: %+v", clipReport)
	}

	// Part B: Gated enforce=true lifecycle.
	b.SetViewport(1280, 900)
	if enforceHits.Load() != 0 {
		t.Fatalf("expected 0 pre-consent embed hits, got %d", enforceHits.Load())
	}
	b.WaitNotHasClass("#p_enforce [data-consent-gate]", "d-none")
	b.WaitHasClass("#p_enforce [data-consent-enforced-play]", "d-none")

	// Click "Always allow" -> reveals immediately.
	b.Click("#p_enforce [data-consent-allow-service]")
	b.WaitUntil("enforced iframe revealed after Always allow", 0, func() (bool, string) {
		return enforceHits.Load() == 1, fmt.Sprintf("enforceHits=%d", enforceHits.Load())
	})

	// Reload -> stays lazy in single-button play mode (consent gate hidden, play visible).
	b.Visit("/")
	b.WaitHasClass("#p_enforce [data-consent-gate]", "d-none")
	b.WaitNotHasClass("#p_enforce [data-consent-enforced-play]", "d-none")
	if enforceHits.Load() != 1 {
		t.Fatalf("enforced embed must stay lazy across reload, got enforceHits=%d", enforceHits.Load())
	}

	// Click Play -> loads iframe.
	b.Click("#p_enforce [data-consent-enforced-play] [data-consent-load-once]")
	b.WaitUntil("enforced iframe loaded on Play click", 0, func() (bool, string) {
		return enforceHits.Load() == 2, fmt.Sprintf("enforceHits=%d", enforceHits.Load())
	})
	})

	// Part C: Ungated provider="off" + enforce=true performance click-to-load mode.
	t.Run("ProviderOffEnforceClickToLoad", func(t *testing.T) {
		offSrv := buildAndServeE2ESite(t, "", map[string]string{
			"assets/images/white.png": whitePNG,
			"static/local-frame.html": "<!doctype html><title>Local</title><body><p id='local-ok'>Local OK</p></body>",
			"content/_index.md":       "+++\ntitle = \"Perf Only\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/perf.md": "+++\nfragment = \"embed\"\nweight = 10\nratio = \"16by9\"\n" +
				"media_source = \"/local-frame.html\"\n[consent.preview]\n  image = \"white.png\"\n  enforce = true\n+++\n",
		}, "\n[params.privacy]\n  provider = \"off\"\n")

		bOff := testkit.NewSession(t, sharedDriver, offSrv)
		bOff.Visit("/")
		var offCheck struct {
			HasConsentUI bool `json:"hasConsentUI"`
			LiveIframes  int  `json:"liveIframes"`
		}
		bOff.Eval(`(() => ({
			hasConsentUI: Boolean(
				document.getElementById('syna-consent-banner') ||
				document.getElementById('syna-consent-dialog') ||
				document.getElementById('syna-consent-manifest') ||
				(window.syna && window.syna.consent)
			),
			liveIframes: document.querySelectorAll('#perf iframe').length,
		}))()`, &offCheck)
		if offCheck.HasConsentUI || offCheck.LiveIframes != 0 {
			t.Fatalf("provider=off enforced preview must emit zero consent UI and zero pre-click iframes, got %+v", offCheck)
		}

		bOff.Click("#perf [data-consent-load-once]")
		bOff.WaitCount("#perf iframe[src='/local-frame.html']", 1)
	})
}

func TestConsentPerServiceDenialPrecedence(t *testing.T) {
	var allowedHits atomic.Int32
	var deniedHits atomic.Int32
	var unregHits atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/allowed.js":
			allowedHits.Add(1)
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("window.__allowedLoaded = true;\n"))
		case "/denied.js":
			deniedHits.Add(1)
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("window.__deniedLoaded = true;\n"))
		case "/unreg.js":
			unregHits.Add(1)
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("window.__unregLoaded = true;\n"))
		case "/frame-allowed.html", "/frame-denied.html":
			w.Header().Set("Content-Type", "text/html")
			_, _ = w.Write([]byte("<!doctype html><title>frame</title>"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(mock.Close)

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": fmt.Sprintf("+++\nfragment = \"config\"\nweight = 1\n"+
			"[[config]]\n  type = \"js\"\n  consent = { category = \"analytics\", service = \"svc-allowed\", label = \"Allowed Analytics\" }\n  resource = %q\n"+
			"[[config]]\n  type = \"js\"\n  consent = { category = \"analytics\", service = \"svc-denied\", label = \"Denied Analytics\" }\n  resource = %q\n+++\n",
			mock.URL+"/allowed.js", mock.URL+"/denied.js"),
		"content/_index/vid1.md": fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 10\ntitle = \"Vid1\"\nmedia_source = %q\n[consent]\n  category = \"external\"\n  service = \"vid-allowed\"\n  provider = \"VidAllowed\"\n+++\n",
			mock.URL+"/frame-allowed.html"),
		"content/_index/vid2.md": fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 20\ntitle = \"Vid2\"\nmedia_source = %q\n[consent]\n  category = \"external\"\n  service = \"vid-denied\"\n  provider = \"VidDenied\"\n+++\n",
			mock.URL+"/frame-denied.html"),
		"content/_index/raw.md": fmt.Sprintf("+++\nfragment = \"content\"\nweight = 30\ntitle = \"Raw\"\n+++\n<script type=\"text/plain\" data-consent-category=\"external\" data-consent-service=\"custom-unregistered\" data-consent-src=\"%s/unreg.js\"></script>\n",
			mock.URL),
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n[params.privacy]\n  storage_key = \"e2e-per-service-deny\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")
	b.WaitVisible("#syna-consent-banner")
	if allowedHits.Load() != 0 || deniedHits.Load() != 0 || unregHits.Load() != 0 {
		t.Fatalf("unexpected pre-consent hits: allowed=%d denied=%d unreg=%d", allowedHits.Load(), deniedHits.Load(), unregHits.Load())
	}

	b.Click("#syna-consent-banner [data-consent-open]")
	b.Click("#syna-consent-svc-svc-allowed")
	b.Click("#syna-consent-svc-vid-allowed")
	b.Click("#syna-consent-dialog [data-consent-save]")

	b.WaitUntil("allowed scripts executed after save", 0, func() (bool, string) {
		var ok bool
		b.Eval(`Boolean(window.__allowedLoaded && window.__unregLoaded)`, &ok)
		return ok && allowedHits.Load() == 1 && unregHits.Load() == 1,
			fmt.Sprintf("allowed=%d unreg=%d ok=%v", allowedHits.Load(), unregHits.Load(), ok)
	})
	if deniedHits.Load() != 0 {
		t.Fatalf("denied script must not load when sibling is allowed, got deniedHits=%d", deniedHits.Load())
	}
	b.WaitCount(`#vid1 [data-consent-facade][data-consent-revealed="true"]`, 1)
	b.WaitCount(`#vid2 [data-consent-facade]:not([data-consent-revealed="true"])`, 1)

	// Reload and confirm persistence.
	b.Visit("/")
	b.WaitUntil("allowed scripts re-executed after reload", 0, func() (bool, string) {
		var ok bool
		b.Eval(`Boolean(window.__allowedLoaded && window.__unregLoaded)`, &ok)
		return ok && allowedHits.Load() == 2 && unregHits.Load() == 2,
			fmt.Sprintf("allowed=%d unreg=%d ok=%v", allowedHits.Load(), unregHits.Load(), ok)
	})
	if deniedHits.Load() != 0 {
		t.Fatalf("denied script loaded after reload, got deniedHits=%d", deniedHits.Load())
	}
	b.WaitCount(`#vid1 [data-consent-facade][data-consent-revealed="true"]`, 1)
	b.WaitCount(`#vid2 [data-consent-facade]:not([data-consent-revealed="true"])`, 1)
}

func TestConsentCrossPageTierAndCategoryPreservation(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".js") {
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("window.__pageAJs = true;\n"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>ok</title>"))
	}))
	t.Cleanup(mock.Close)

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/page-a/index.md": "+++\ntitle = \"Page A\"\n+++\n",
		"content/page-a/cfg.md":   fmt.Sprintf("+++\nfragment = \"config\"\nweight = 1\n[[config]]\n  type = \"js\"\n  consent = \"analytics\"\n  resource = %q\n+++\n", mock.URL+"/a.js"),
		"content/page-a/body.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"A\"\n+++\nPage A\n",
		"content/page-b/index.md": "+++\ntitle = \"Page B\"\n+++\n",
		"content/page-b/emb.md":   fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 10\ntitle = \"B\"\nmedia_source = %q\n[consent]\n  category = \"external\"\n  service = \"ext-vid\"\n  provider = \"ExtVid\"\n+++\n", mock.URL+"/b.html"),
	}, "\n[params.privacy]\n  storage_key = \"e2e-cross-page\"\n  policy_version = 2\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/page-a/")
	b.WaitVisible("#syna-consent-banner")
	b.Click("#syna-consent-banner [data-consent-accept]")
	b.WaitHasClass("#syna-consent-banner", "d-none")

	// Save on Tier 0 Page B (external only; analytics section omitted from DOM).
	b.Visit("/page-b/")
	b.Click("#syna-consent-revoke")
	b.Click("#syna-consent-dialog [data-consent-save]")

	var saved struct {
		Tier          int             `json:"tier"`
		PolicyVersion int             `json:"policyVersion"`
		Categories    map[string]bool `json:"categories"`
	}
	b.Eval(`JSON.parse(window.localStorage.getItem('e2e-cross-page'))`, &saved)
	if saved.Tier != 2 || saved.PolicyVersion != 2 || !saved.Categories["analytics"] {
		t.Fatalf("expected preserved tier=2, policyVersion=2, analytics=true after Page B save; got %+v", saved)
	}

	b.Visit("/page-a/")
	b.WaitHasClass("#syna-consent-banner", "d-none")

	// Simulate policy_version bump: stale saved record (tier=2, policyVersion=1).
	// Clicking Always allow on Tier 0 Page B must NOT suppress Tier 2 re-consent on Page A.
	b.Visit("/page-b/")
	b.Eval(`window.localStorage.setItem('e2e-cross-page', JSON.stringify({
		v: 2,
		tier: 2,
		policyVersion: 1,
		hash: 'oldhash',
		categories: { necessary: true, analytics: true, external: false },
		services: { 'ext-vid': false },
		knownGlobalServices: ['custom-config']
	}))`, nil)
	b.Visit("/page-b/")
	b.Click("#emb [data-consent-allow-service]")
	b.Eval(`JSON.parse(window.localStorage.getItem('e2e-cross-page'))`, &saved)
	if saved.Tier != 0 || saved.PolicyVersion != 1 {
		t.Fatalf("Tier 0 facade allow during policy bump must not stamp tier=2/policyVersion=2, got %+v", saved)
	}
	b.Visit("/page-a/")
	b.WaitNotHasClass("#syna-consent-banner", "d-none")
}

func TestConsentAcceptRejectAllAppliesToOffPageServices(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".js") {
			w.Header().Set("Content-Type", "application/javascript")
			_, _ = w.Write([]byte("window.__aJs = true;\n"))
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>ok</title>"))
	}))
	t.Cleanup(mock.Close)

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/page-a/index.md": "+++\ntitle = \"Page A\"\n+++\n",
		"content/page-a/cfg.md":   fmt.Sprintf("+++\nfragment = \"config\"\nweight = 1\n[[config]]\n  type = \"js\"\n  consent = \"analytics\"\n  resource = %q\n+++\n", mock.URL+"/a.js"),
		"content/page-a/body.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"A\"\n+++\nPage A\n",
		"content/page-b/index.md": "+++\ntitle = \"Page B\"\n+++\n",
		"content/page-b/emb.md":   fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 10\ntitle = \"B\"\nmedia_source = %q\n[consent]\n  category = \"external\"\n  service = \"ext-vid\"\n  provider = \"ExtVid\"\n+++\n", mock.URL+"/b.html"),
	}, "\n[params.privacy]\n  storage_key = \"e2e-offpage-all\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)

	// Allow ext-vid on Page B -> Reject all on Page A (which omits ext-vid) -> Page B must re-lock.
	b.Visit("/page-b/")
	b.Click("#emb [data-consent-allow-service]")
	b.WaitCount(`#emb [data-consent-facade][data-consent-revealed="true"]`, 1)

	b.Visit("/page-a/")
	b.WaitVisible("#syna-consent-banner")
	b.Click("#syna-consent-banner [data-consent-reject]")

	var stored struct {
		Services map[string]bool `json:"services"`
	}
	b.Eval(`JSON.parse(window.localStorage.getItem('e2e-offpage-all'))`, &stored)
	if val, ok := stored.Services["ext-vid"]; !ok || val {
		t.Fatalf("expected rejectAll on Page A to set off-page ext-vid=false, got %+v", stored.Services)
	}
	b.Visit("/page-b/")
	b.WaitCount(`#emb [data-consent-facade]:not([data-consent-revealed="true"])`, 1)

	// Accept all on Page A -> off-page ext-vid=true -> Page B reveals facade.
	b.Visit("/page-a/")
	b.Click("#syna-consent-revoke")
	b.Click("#syna-consent-dialog [data-consent-accept]")
	b.Eval(`JSON.parse(window.localStorage.getItem('e2e-offpage-all'))`, &stored)
	if !stored.Services["ext-vid"] {
		t.Fatalf("expected acceptAll on Page A to set off-page ext-vid=true, got %+v", stored.Services)
	}
	b.Visit("/page-b/")
	b.WaitCount(`#emb [data-consent-facade][data-consent-revealed="true"]`, 1)
}

func TestConsentPromotesCustomScriptAttributesAndESModules(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte(`const el = document.getElementById('plausible-live');
export const ok = true;
window.__promotedMeta = {
	isModule: Boolean(import.meta && import.meta.url),
	count: document.querySelectorAll('#plausible-live').length,
	type: el ? el.type : '',
	domain: el ? el.dataset.domain : '',
	websiteId: el ? el.dataset.websiteId : '',
};
`))
	}))
	t.Cleanup(mock.Close)

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": fmt.Sprintf("+++\nfragment = \"config\"\nweight = 1\n"+
			"[[config]]\n  type = \"js\"\n  consent = { category = \"analytics\", service = \"plausible\" }\n"+
			"  html = '<script defer type=\"module\" id=\"plausible-live\" data-domain=\"mysite.example\" data-website-id=\"site-123\" src=%q></script>'\n+++\n",
			mock.URL+"/mod.js"),
		"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"B\"\n+++\nBody\n",
	}, "\n[params.privacy]\n  storage_key = \"e2e-script-attrs\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")
	b.Click("#syna-consent-banner [data-consent-accept]")

	var meta struct {
		IsModule  bool   `json:"isModule"`
		Count     int    `json:"count"`
		Type      string `json:"type"`
		Domain    string `json:"domain"`
		WebsiteID string `json:"websiteId"`
	}
	b.WaitUntil("promoted module script executed", 0, func() (bool, string) {
		var ok bool
		b.Eval(`Boolean(window.__promotedMeta)`, &ok)
		return ok, "waiting for window.__promotedMeta"
	})
	b.Eval(`window.__promotedMeta`, &meta)
	if !meta.IsModule || meta.Count != 1 || meta.Type != "module" ||
		meta.Domain != "mysite.example" || meta.WebsiteID != "site-123" {
		t.Fatalf("unexpected promoted script meta: %+v", meta)
	}
}

func TestConsentConfigNonScriptMarkupGatedUntilConsent(t *testing.T) {
	var pixelHits atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/pixel.png" {
			pixelHits.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(testkit.PNG1x1)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(mock.Close)

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": fmt.Sprintf("+++\nfragment = \"config\"\nweight = 1\n"+
			"[[config]]\n  type = \"js\"\n  consent = \"analytics\"\n  block = true\n"+
			"  html = '<img id=\"gated-pixel\" src=%q alt=\"\">'\n+++\n", mock.URL+"/pixel.png"),
		"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"B\"\n+++\nBody\n",
	}, "\n[params.privacy]\n  storage_key = \"e2e-non-script-gate\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")
	b.WaitVisible("#syna-consent-banner")
	if pixelHits.Load() != 0 {
		t.Fatalf("gated non-script pixel fetched pre-consent: hits=%d", pixelHits.Load())
	}

	b.Click("#syna-consent-banner [data-consent-accept]")
	b.WaitUntil("gated pixel loaded after consent", 0, func() (bool, string) {
		return pixelHits.Load() == 1, fmt.Sprintf("pixelHits=%d", pixelHits.Load())
	})
}

func TestConsentSiteWidePreferencesAndRevokeFromCleanPage(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<!doctype html><title>vid</title>"))
	}))
	t.Cleanup(mock.Close)

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Clean\"\n+++\n<a id=\"open-prefs\" href=\"#consent-settings\">Privacy Settings</a>\n",
		"content/videos/index.md":   "+++\ntitle = \"Videos\"\n+++\n",
		"content/videos/yt.md":      fmt.Sprintf("+++\nfragment = \"embed\"\nweight = 10\ntitle = \"Video\"\nmedia_source = %q\n[consent]\n  category = \"external\"\n  service = \"youtube\"\n  provider = \"YouTube\"\n+++\n", mock.URL+"/yt.html"),
		"content/special/index.md":  "+++\ntitle = \"Special\"\n+++\n",
		"content/special/cfg.md":    "+++\nfragment = \"config\"\nweight = 1\n[[config]]\n  type = \"js\"\n  block = false\n  [config.consent]\n    enabled = true\n    category = \"analytics\"\n    service = \"page-analytics\"\n    label = \"Page Analytics\"\n    provider = \"LocalStats\"\n  html = '<script>window.__paLoaded = true;</script>'\n+++\n",
		"content/special/body.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Special\"\n+++\nSpecial page.\n",
		"content/notice/index.md":   "+++\ntitle = \"Notice\"\n[privacy.notice]\n  enabled = true\n  title = \"Page Notice\"\n  message = \"Essential storage only.\"\n  accept_text = \"Got it\"\n+++\n",
		"content/notice/body.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Notice\"\n+++\nNotice page.\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n[params.privacy]\n  storage_key = \"e2e-sitewide\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)

	// 1. Clean / and facade /videos/ hide floating revoke button before any choice is saved (Decision 2a).
	b.Visit("/")
	b.WaitCount("#syna-consent-banner", 0)
	b.WaitHasClass("#syna-consent-revoke", "d-none")

	b.Visit("/videos/")
	b.WaitCount("#syna-consent-banner", 0)
	b.WaitHasClass("#syna-consent-revoke", "d-none")

	// 2. #consent-settings on clean / opens dialog listing BOTH off-page analytics and youtube.
	b.Visit("/")
	b.Click("#open-prefs")
	b.WaitUntil("dialog opens on clean home", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	b.WaitCount("#syna-consent-svc-page-analytics", 1)
	b.WaitCount("#syna-consent-svc-youtube", 1)
	b.PressKey("Escape", false)
	b.WaitUntil("dialog closed", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return !open, fmt.Sprintf("open=%v", open)
	})

	// 3. Always allow on /videos/ shows floating revoke button on /videos/ AND on clean /, and allows revoking from /.
	b.Visit("/videos/")
	b.Click(`#yt [data-consent-allow-service="youtube"]`)
	b.WaitNotHasClass("#syna-consent-revoke", "d-none")

	b.Visit("/")
	b.WaitNotHasClass("#syna-consent-revoke", "d-none")
	b.Click("#syna-consent-revoke")
	b.WaitUntil("dialog opens from revoke on clean home", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	b.Click("#syna-consent-svc-youtube")
	b.Click("#syna-consent-dialog [data-consent-save]")
	b.WaitUntil("youtube revoked and dialog closed", 0, func() (bool, string) {
		var res struct {
			Open bool `json:"open"`
			YT   bool `json:"yt"`
		}
		b.Eval(`({ open: Boolean(document.getElementById('syna-consent-dialog').open), yt: Boolean(window.syna.consent.has('youtube')) })`, &res)
		return !res.Open && !res.YT, fmt.Sprintf("%+v", res)
	})

	// 4. Saving Preferences on / marks /special/'s global analytics service as known -> no re-prompt on /special/.
	b.Visit("/special/")
	b.WaitHasClass("#syna-consent-banner", "d-none")

	// 5. After reset(), acknowledging Tier 1 on /notice/ must NOT suppress Tier 2 banner on /special/.
	b.Eval(`window.syna.consent.reset()`, nil)
	b.Visit("/notice/")
	b.WaitVisible("#syna-consent-banner")
	b.Click("#syna-consent-banner [data-consent-acknowledge]")
	b.WaitHasClass("#syna-consent-banner", "d-none")

	b.Visit("/special/")
	b.WaitVisible("#syna-consent-banner")
	b.WaitNotHasClass("#syna-consent-banner", "d-none")
}

func TestExampleSiteConsentShowcaseAndImprint(t *testing.T) {
	b := testkit.NewSession(t, sharedDriver, sharedServer)

	// Clean home: no banner, floating revoke hidden, footer Privacy Settings opens dialog with site-wide services.
	b.Visit("/")
	b.WaitCount("#syna-consent-banner", 0)
	b.WaitHasClass("#syna-consent-revoke", "d-none")
	b.Click(`#footer a[href="#consent-settings"]`)
	b.WaitUntil("home dialog opens from footer link", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	// In offline sharedServer builds, api.github.com is rewritten to the same-origin mock port,
	// so assert the services that remain external/explicitly gated (demo-analytics, recaptcha, stripe, youtube).
	for _, id := range []string{"#syna-consent-svc-demo-analytics", "#syna-consent-svc-recaptcha", "#syna-consent-svc-stripe", "#syna-consent-svc-youtube"} {
		b.WaitCount(id, 1)
	}
	b.PressKey("Escape", false)

	// Imprint page linked from footer copyright bar has #data-privacy and working #consent-settings trigger.
	b.Visit("/imprint/#data-privacy")
	b.WaitCount("#data-privacy", 1)
	b.Click(`#data-privacy ~ ul a[href="#consent-settings"], a[href="#consent-settings"]`)
	b.WaitUntil("imprint dialog opens", 0, func() (bool, string) {
		var open bool
		b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
		return open, fmt.Sprintf("open=%v", open)
	})
	b.PressKey("Escape", false)

	// /docs/privacy/examples/: Tier 0 facades, hidden revoke before save, shown after save, hidden after reset.
	b.Visit("/docs/privacy/examples/")
	b.WaitCount("#syna-consent-banner", 0)
	b.WaitHasClass("#syna-consent-revoke", "d-none")
	b.WaitCount("#embed [data-consent-facade]", 1)
	b.WaitCount("#stripe [data-consent-facade]", 1)
	b.WaitCount("#events", 1)
	b.Click(`#stripe [data-consent-allow-service="stripe"]`)
	b.WaitNotHasClass("#syna-consent-revoke", "d-none")
	b.Click("[data-demo-consent-reset]")
	b.WaitHasClass("#syna-consent-revoke", "d-none")

	// /docs/privacy/tier-1/: shows Tier 1 banner and hides it on Got it.
	b.Visit("/docs/privacy/tier-1/")
	b.WaitVisible("#syna-consent-banner")
	b.Click("#syna-consent-banner [data-consent-acknowledge]")
	b.WaitHasClass("#syna-consent-banner", "d-none")

	// /docs/privacy/tier-2/: shows Tier 2 banner, keeps script blocked until Accept all.
	b.Visit("/docs/privacy/tier-2/")
	b.WaitVisible("#syna-consent-banner")
	b.WaitTextContains("#demo-tier2-status", "blocked")
	b.Click("#syna-consent-banner [data-consent-accept]")
	b.WaitHasClass("#syna-consent-banner", "d-none")
	b.WaitTextContains("#demo-tier2-status", "activated")
	b.Click("[data-demo-consent-reset]")
	b.WaitVisible("#syna-consent-banner")
	b.WaitTextContains("#demo-tier2-status", "blocked")
}
