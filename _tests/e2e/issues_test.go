package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestIssuesFragmentE2E(t *testing.T) {
	t.Run("ExampleSiteShowcaseRendersIssuesAndExcludesPR", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/issues/")
		b.WaitCount(".codehosting-issue-card", 2)
		b.WaitTextContains(".codehosting-issues", "Add issues fragment docs")
		b.WaitTextContains(".codehosting-issues", "Improve keyboard focus styles")
		b.WaitTextNotContains(".codehosting-issues", "PR mixed into GitHub issues")
		b.WaitCount(".codehosting-issues__cta", 1)
		b.WaitCount(".codehosting-issues__all-link", 1)
		b.WaitCount(".codehosting-label__dot", 3)
	})

	t.Run("MultiBackendCoalescingForgejoANDAndGitLabNormalization", func(t *testing.T) {
		glSrv := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":9001,"iid":14,"title":"GitLab opened issue","web_url":"https://gl.example.test/acme/app/-/issues/14","state":"opened","labels":[{"name":"help wanted","color":"#428bca"},"legacy-str"],"user_notes_count":4,"author":{"username":"glbot"},"updated_at":"2026-12-12T10:00:00Z"}
		]`))

		var fjHits atomic.Int32
		fjSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			fjHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"number":1,"title":"Bug only","html_url":"https://fj.example.test/acme/app/issues/1","state":"open","labels":[{"name":"bug","color":"d73a4a"}],"comments":1,"user":{"login":"alice"},"updated_at":"2026-12-12T00:00:00Z"},
				{"number":2,"title":"Bug and docs","html_url":"https://fj.example.test/acme/app/issues/2","state":"open","labels":[{"name":"BUG","color":"d73a4a"},{"name":"docs","color":"0075ca"}],"comments":2,"user":{"login":"bob"},"updated_at":"2026-12-11T00:00:00Z"},
				{"number":3,"title":"Docs only","html_url":"https://fj.example.test/acme/app/issues/3","state":"open","labels":[{"name":"docs","color":"0075ca"}],"comments":0,"user":{"login":"carol"},"updated_at":"2026-12-10T00:00:00Z"}
			]`))
		}))
		t.Cleanup(fjSrv.Close)

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/gl.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\nprepopulate = false\ncache_ttl = 0\n+++\n",
				glSrv,
			),
			"content/_index/fj_both.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"acme/app\"\nlabels = [\"bug\", \"docs\"]\nprepopulate = false\ncache_ttl = 60\n+++\n",
				fjSrv.URL,
			),
			"content/_index/fj_docs.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 30\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"acme/app\"\nlabels = [\"docs\"]\nprepopulate = false\ncache_ttl = 60\n+++\n",
				fjSrv.URL,
			),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		if hits := fjHits.Load(); hits != 0 {
			t.Fatalf("expected 0 pre-consent hits to fjSrv, got %d", hits)
		}
		b.Click(`#gl [data-consent-allow-service="gitlab"]`)
		b.Click(`#fj_both [data-consent-allow-service="forgejo"]`)
		b.WaitCount("#gl .codehosting-issue-card", 1)
		b.WaitTextContains("#gl", "GitLab opened issue")
		b.WaitTextContains("#gl", "#14")
		b.WaitTextContains("#gl", "@glbot")
		b.WaitTextContains("#gl", "help wanted")
		b.WaitTextContains("#gl", "legacy-str")

		b.WaitCount("#fj_both .codehosting-issue-card", 1)
		b.WaitTextContains("#fj_both", "Bug and docs")
		b.WaitTextNotContains("#fj_both", "Bug only")
		b.WaitTextNotContains("#fj_both", "Docs only")

		b.WaitCount("#fj_docs .codehosting-issue-card", 2)
		b.WaitTextContains("#fj_docs", "Bug and docs")
		b.WaitTextContains("#fj_docs", "Docs only")
		b.WaitTextNotContains("#fj_docs", "Bug only")

		if hits := fjHits.Load(); hits != 1 {
			t.Fatalf("expected concurrent Forgejo requests to coalesce to 1, got %d", hits)
		}

		// Reload should reuse raw unfiltered sessionStorage cache across both Forgejo fragments
		b.Visit("/")
		b.WaitCount("#fj_both .codehosting-issue-card", 1)
		b.WaitCount("#fj_docs .codehosting-issue-card", 2)
		if hits := fjHits.Load(); hits != 1 {
			t.Fatalf("expected sessionStorage cache hit on reload (1 total request), got %d", hits)
		}
	})

	t.Run("SwatchSanitizationXSSEscapingAndSafeURL", func(t *testing.T) {
		var okHits atomic.Int32
		okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			okHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{
					"number": 50,
					"title": "<img src=x onerror=window.__xss=1>",
					"html_url": "javascript:window.__xss=2",
					"state": "open",
					"labels": [
						{"name": "white-label", "color": "ffffff"},
						{"name": "bad-4", "color": "#1234"},
						{"name": "bad-5", "color": "12345"},
						{"name": "css-inj", "color": "red;background:url(evil)"},
						{"name": "<b>xss-lbl</b>", "color": "0e8a16"}
					],
					"comments": 1,
					"user": {"login": "<script>window.__xss=3</script>"},
					"updated_at": "2026-12-12T00:00:00Z"
				}
			]`))
		}))
		t.Cleanup(okSrv.Close)

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/iss.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 60\nprepopulate = false\n+++\n",
				okSrv.URL,
			),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		if hits := okHits.Load(); hits != 0 {
			t.Fatalf("expected 0 pre-consent hits to okSrv, got %d", hits)
		}
		b.Click(`#iss [data-consent-allow-service="github"]`)
		b.WaitCount("#iss .codehosting-issue-card", 1)
		b.WaitTextContains("#iss", "<img src=x onerror=window.__xss=1>")
		b.WaitTextContains("#iss", "<b>xss-lbl</b>")
		b.WaitCount("#iss img[onerror]", 0)
		b.WaitCount("#iss .codehosting-label__dot", 2) // only ffffff and 0e8a16
		b.WaitCount("#iss .codehosting-issue-card__title a", 0)

		var check struct {
			XSS       bool   `json:"xss"`
			DotBorder string `json:"dotBorder"`
		}
		b.Eval(`(() => {
			const dot = document.querySelector('#iss .codehosting-label__dot');
			return {
				xss: Boolean(window.__xss),
				dotBorder: dot ? getComputedStyle(dot).borderTopStyle : '',
			};
		})()`, &check)
		if check.XSS {
			t.Fatal("XSS payload executed in issues fragment")
		}
		if check.DotBorder != "solid" {
			t.Fatalf("expected solid border on label swatch dot for white-color visibility, got %q", check.DotBorder)
		}
		if hits := okHits.Load(); hits != 1 {
			t.Fatalf("expected 1 fetch before cache, got %d", hits)
		}
		b.Visit("/")
		b.WaitCount("#iss .codehosting-issue-card", 1)
		if hits := okHits.Load(); hits != 1 {
			t.Fatalf("expected sessionStorage cache hit, got %d", hits)
		}
	})

	t.Run("StaleFallbackAndLiveFalseZeroBrowserFetch", func(t *testing.T) {
		var flakyHits atomic.Int32
		flakySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if flakyHits.Add(1) == 1 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[
					{"number":11,"title":"SSR preserved issue","html_url":"https://example.test/issues/11","state":"open","labels":[{"name":"help wanted","color":"008672"}],"comments":2,"user":{"login":"alice"},"updated_at":"2026-12-11T00:00:00Z"}
				]`))
				return
			}
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message":"rate limit"}`))
		}))
		t.Cleanup(flakySrv.Close)

		var staticHits atomic.Int32
		staticSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			staticHits.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"number":12,"title":"Static snapshot issue","html_url":"https://example.test/issues/12","state":"open","labels":[],"comments":0,"user":{"login":"bob"},"updated_at":"2026-12-10T00:00:00Z"}
			]`))
		}))
		t.Cleanup(staticSrv.Close)

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/stale.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 10\nbackground = \"dark\"\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				flakySrv.URL,
			),
			"content/_index/static.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 20\nbackground = \"light\"\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\ncache_ttl = 0\n+++\n",
				staticSrv.URL,
			),
		}, httpAllowCfg)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		// live=false shows SSR cards + snapshot notice immediately with 0 facades and 0 browser fetches
		b.WaitCount("#static [data-consent-facade]", 0)
		b.WaitCount("#static .codehosting-issue-card", 1)
		b.WaitCount("#static .codehosting-issues__snapshot", 1)
		b.WaitTextContains("#static", "Static snapshot issue")
		if hits := staticHits.Load(); hits != 1 {
			t.Fatalf("expected live=false to make only 1 build-time fetch and 0 browser fetches, got %d", hits)
		}

		// Pre-consent: #stale already displays the SSR card, CTA, and compact live-updates consent bar with 0 browser fetches.
		b.WaitCount("#stale [data-consent-facade][data-issues-live-facade]", 1)
		b.WaitCount("#stale .codehosting-issue-card", 1)
		b.WaitTextContains("#stale", "SSR preserved issue")
		b.WaitCount("#stale .codehosting-issues__cta", 1)
		if hits := flakyHits.Load(); hits != 1 {
			t.Fatalf("expected only 1 build-time fetch on #stale before consent, got %d", hits)
		}

		// Stale fallback hides the bar, hits 403 rate limit, preserves SSR cards + prepends stale banner + leaves CTA intact
		b.Click("#stale [data-consent-load-once]")
		b.WaitCount("#stale .codehosting-issue-card", 1)
		b.WaitCount("#stale .codehosting-issues__stale", 1)
		b.WaitTextContains("#stale", "SSR preserved issue")
		b.WaitTextContains("#stale .codehosting-issues__stale", "live data unavailable")
		b.WaitCount("#stale .codehosting-issues__cta", 1)
		var staleBarHidden bool
		b.Eval(`getComputedStyle(document.querySelector('#stale [data-issues-live-facade]')).display === 'none'`, &staleBarHidden)
		if !staleBarHidden {
			t.Fatal("expected live-updates consent bar to hide after clicking Load live updates")
		}
	})

	t.Run("GatedPrepopulatedShowcaseLiveUpdatesAndRevocation", func(t *testing.T) {
		var buildHits, liveHits atomic.Int32
		srvAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Header.Get("User-Agent") == "Syna-Hugo" {
				buildHits.Add(1)
				_, _ = w.Write([]byte(`[
					{"number":1,"title":"Prepopulated SSR issue","html_url":"https://example.test/issues/1","state":"open","labels":[{"name":"docs","color":"0075ca"}],"comments":1,"user":{"login":"alice"},"updated_at":"2026-12-10T00:00:00Z"}
				]`))
				return
			}
			liveHits.Add(1)
			_, _ = w.Write([]byte(`[
				{"number":2,"title":"Fresh live issue","html_url":"https://example.test/issues/2","state":"open","labels":[{"name":"bug","color":"d73a4a"}],"comments":3,"user":{"login":"bob"},"updated_at":"2026-12-11T00:00:00Z"}
			]`))
		}))
		t.Cleanup(srvAPI.Close)

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Issues Showcase\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/intro.md": "+++\nfragment = \"content\"\nweight = 1\ntitle = \"Intro\"\n+++\n<a id=\"open-prefs\" href=\"#consent-settings\">Privacy</a>\n",
		}
		surfaces := []string{"white", "light", "secondary", "primary", "dark", "black"}
		for i, bg := range surfaces {
			files[fmt.Sprintf("content/_index/iss_%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				(i+1)*10, bg, srvAPI.URL,
			)
		}

		srv := buildAndServeE2ESite(t, "", files, httpAllowCfg+"\n[markup.goldmark.renderer]\n  unsafe = true\n[params.privacy]\n  storage_key = \"e2e-iss-showcase\"\n  privacy_policy_url = \"/privacy/\"\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 900)
		b.Visit("/")

		// Pre-consent: SSR card #1, CTA, View-all link, and compact live-updates bar visible immediately with 0 browser fetches.
		b.WaitCount("#iss_white [data-consent-facade][data-issues-live-facade]", 1)
		b.WaitCount("#iss_white .codehosting-issue-card", 1)
		b.WaitTextContains("#iss_white", "Prepopulated SSR issue")
		b.WaitCount("#iss_white .codehosting-issues__cta", 1)
		b.WaitCount("#iss_white .codehosting-issues__all-link", 1)
		b.WaitTextContains("#iss_white [data-issues-live-facade]", "Load live updates")
		b.WaitTextContains("#iss_white [data-issues-live-facade]", "Always allow GitHub")
		if liveHits.Load() != 0 {
			t.Fatalf("expected 0 pre-consent live hits, got %d", liveHits.Load())
		}

		// WCAG AA contrast across all 6 surfaces + 375x667 mobile layout
		for _, bg := range surfaces {
			sel := fmt.Sprintf("#iss_%s", bg)
			var res struct {
				Checked  int      `json:"checked"`
				Failures []string `json:"failures"`
			}
			b.Eval(`((sel) => {`+contrastHelpersJS+`
				let checked = 0;
				const failures = [];
				for (const el of document.querySelectorAll(sel + ' .syna-consent-facade--issues-live .syna-consent-facade__notice, ' + sel + ' .syna-consent-facade--issues-live .syna-consent-link, ' + sel + ' .syna-consent-facade--issues-live .btn, ' + sel + ' .codehosting-issue-card a, ' + sel + ' .codehosting-issue-card__meta, ' + sel + ' .codehosting-issues__cta, ' + sel + ' .codehosting-issues__all-link')) {
					const cs = getComputedStyle(el);
					if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
					const rect = el.getBoundingClientRect();
					if (rect.width === 0 && rect.height === 0) continue;
					if (!(el.textContent || '').trim()) continue;
					checked++;
					const bg = effectiveBg(el);
					const fg = blend(parseRGBA(cs.color), bg);
					const r = ratio(fg, bg);
					if (r < 4.5) failures.push(el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2));
				}
				return { checked, failures };
			})(`+fmt.Sprintf("%q", sel)+`)`, &res)
			if res.Checked == 0 || len(res.Failures) > 0 {
				t.Errorf("%s issues live-facade/card contrast failed (checked=%d): %v", bg, res.Checked, res.Failures)
			}
		}

		b.SetViewport(375, 667)
		var mob struct {
			Overflow bool     `json:"overflow"`
			Clipped  []string `json:"clipped"`
		}
		b.Eval(`(() => {
			const clipped = [];
			for (const f of document.querySelectorAll('.syna-consent-facade--issues-live')) {
				const fr = f.getBoundingClientRect();
				for (const btn of f.querySelectorAll('.btn')) {
					const br = btn.getBoundingClientRect();
					if (br.bottom > fr.bottom + 2 || br.right > fr.right + 2) {
						clipped.push(btn.textContent.trim());
					}
				}
			}
			return { overflow: document.documentElement.scrollWidth > window.innerWidth, clipped };
		})()`, &mob)
		if mob.Overflow || len(mob.Clipped) > 0 {
			t.Fatalf("mobile live-updates issues layout check failed: %+v", mob)
		}
		b.SetViewport(1280, 900)

		// Load once: hides consent bar, fetches issue #2, replaces card #1 with card #2; does NOT persist across reload.
		b.Click("#iss_white [data-consent-load-once]")
		b.WaitTextContains("#iss_white", "Fresh live issue")
		b.WaitCount("#iss_white .codehosting-issues__snapshot", 0)
		b.WaitCount("#iss_white .codehosting-issues__stale", 0)
		if liveHits.Load() < 1 {
			t.Fatalf("expected live fetch after Load live updates, got %d", liveHits.Load())
		}

		prevLive := liveHits.Load()
		b.Visit("/")
		b.WaitCount("#iss_white [data-consent-facade][data-issues-live-facade]:not([data-consent-revealed])", 1)
		b.WaitTextContains("#iss_white", "Prepopulated SSR issue")
		if liveHits.Load() != prevLive {
			t.Fatalf("Load once must not persist across reload: before=%d after=%d", prevLive, liveHits.Load())
		}

		// Always allow persists across reload (script-order-safe auto-reveal).
		b.Click(`#iss_white [data-consent-allow-service="github"]`)
		b.WaitTextContains("#iss_white", "Fresh live issue")
		b.Visit("/")
		b.WaitTextContains("#iss_white", "Fresh live issue")

		// Revoke github in dialog -> immediately restores consent bar and SSR card #1 (removing card #2).
		b.Click("#open-prefs")
		b.WaitUntil("dialog opens", 0, func() (bool, string) {
			var open bool
			b.Eval(`Boolean(document.getElementById('syna-consent-dialog').open)`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.Click(`#syna-consent-dialog [data-consent-service-toggle="github"]`)
		b.Click(`#syna-consent-dialog [data-consent-save]`)
		b.WaitCount("#iss_white [data-consent-facade][data-issues-live-facade]:not([data-consent-revealed])", 1)
		b.WaitTextContains("#iss_white", "Prepopulated SSR issue")
		b.WaitTextNotContains("#iss_white", "Fresh live issue")
	})

	t.Run("CustomCMPDeferredLiveRefresh", func(t *testing.T) {
		var liveHits atomic.Int32
		srvAPI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if r.Header.Get("User-Agent") == "Syna-Hugo" {
				_, _ = w.Write([]byte(`[
					{"number":1,"title":"Prepopulated SSR issue","html_url":"https://example.test/issues/1","state":"open","labels":[],"comments":0,"user":{"login":"alice"},"updated_at":"2026-12-10T00:00:00Z"}
				]`))
				return
			}
			liveHits.Add(1)
			_, _ = w.Write([]byte(`[
				{"number":2,"title":"Fresh live issue","html_url":"https://example.test/issues/2","state":"open","labels":[],"comments":1,"user":{"login":"bob"},"updated_at":"2026-12-11T00:00:00Z"}
			]`))
		}))
		t.Cleanup(srvAPI.Close)

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		customSrv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Custom CMP Issues\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/iss.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				srvAPI.URL,
			),
		}, httpAllowCfg+"\n[params.privacy]\n  provider = \"custom\"\n")
		bCustom := testkit.NewSession(t, sharedDriver, customSrv)
		bCustom.Visit("/")
		bCustom.WaitCount("#iss .codehosting-issue-card", 1)
		bCustom.WaitTextContains("#iss", "Prepopulated SSR issue")
		bCustom.WaitTextContains("#iss .codehosting-issues__snapshot", "Showing issues from")
		if liveHits.Load() != 0 {
			t.Fatalf("expected 0 pre-CMP live hits under provider=custom, got %d", liveHits.Load())
		}
		bCustom.Eval(`(() => {
			const c = document.querySelector('#iss .codehosting-issues');
			c.removeAttribute('data-consent-defer');
			document.dispatchEvent(new CustomEvent('syna:consent:reveal', { detail: { container: c } }));
		})()`, nil)
		bCustom.WaitTextContains("#iss", "Fresh live issue")
		bCustom.WaitCount("#iss .codehosting-issues__snapshot", 0)
		if liveHits.Load() < 1 {
			t.Fatalf("expected live fetch after simulated CMP activation, got %d", liveHits.Load())
		}
	})

	t.Run("WCAGAAContrastAcrossAllSixBackgroundsAndSlots", func(t *testing.T) {
		okURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"number":77,"title":"Contrast check issue","html_url":"https://example.test/issues/77","state":"open","labels":[{"name":"a11y","color":"0075ca"}],"comments":2,"user":{"login":"alice"},"updated_at":"2026-12-11T00:00:00Z"}
		]`))
		emptyURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[]`))
		errURL := testkit.StartMockHTTPServer(t, 403, "application/json", []byte(`{"message":"rate limit"}`))

		bgs := []string{"white", "light", "secondary", "dark", "black", "primary"}
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/host_dark.md": "+++\nfragment = \"content\"\nweight = 200\nbackground = \"dark\"\ntitle = \"Dark Host\"\n+++\nBody\n",
			"content/_index/slot_dark.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nslot = \"host_dark/after-content\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				okURL,
			),
			"content/_index/host_prim.md": "+++\nfragment = \"content\"\nweight = 210\nbackground = \"primary\"\ntitle = \"Primary Host\"\n+++\nBody\n",
			"content/_index/slot_prim.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nslot = \"host_prim/after-content\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				okURL,
			),
		}
		weight := 10
		for _, bg := range bgs {
			files[fmt.Sprintf("content/_index/ok-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight, bg, okURL,
			)
			files[fmt.Sprintf("content/_index/empty-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight+1, bg, emptyURL,
			)
			files[fmt.Sprintf("content/_index/fail-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight+2, bg, errURL,
			)
			weight += 10
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Click(`#ok-white [data-consent-allow-service="github"]`)

		targets := append([]string{}, bgs...)
		for _, bg := range targets {
			b.WaitCount(fmt.Sprintf("#ok-%s .codehosting-issue-card", bg), 1)
			b.WaitCount(fmt.Sprintf("#empty-%s .codehosting-issues__empty", bg), 1)
			b.WaitCount(fmt.Sprintf("#fail-%s .codehosting-issues__error", bg), 1)

			var res struct {
				Link  float64 `json:"link"`
				Meta  float64 `json:"meta"`
				Date  float64 `json:"date"`
				Label float64 `json:"label"`
				CTA   float64 `json:"cta"`
				All   float64 `json:"all"`
				Empty float64 `json:"empty"`
				Err   float64 `json:"err"`
			}
			b.Eval(`(() => {`+contrastHelpersJS+fmt.Sprintf(`
				const calc = sel => {
					const el = document.querySelector(sel);
					if (!el) return -1;
					const bg = effectiveBg(el);
					return Math.round(ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg) * 100) / 100;
				};
				return {
					link: calc('#ok-%s .codehosting-issue-card a'),
					meta: calc('#ok-%s .codehosting-issue-card__meta'),
					date: calc('#ok-%s .codehosting-issue-card__date'),
					label: calc('#ok-%s .codehosting-label'),
					cta: calc('#ok-%s .codehosting-issues__cta'),
					all: calc('#ok-%s .codehosting-issues__all-link'),
					empty: calc('#empty-%s .codehosting-issues__empty'),
					err: calc('#fail-%s .codehosting-issues__error'),
				};
			})()`, bg, bg, bg, bg, bg, bg, bg, bg), &res)

			for name, r := range map[string]float64{
				"link": res.Link, "meta": res.Meta, "date": res.Date,
				"label": res.Label, "cta": res.CTA, "all": res.All,
				"empty": res.Empty, "error": res.Err,
			} {
				if r < 4.5 {
					t.Errorf("%s %s contrast ratio = %.2f (want >= 4.50)", bg, name, r)
				}
			}
		}

		// Slotted dark/primary hosts also maintain contrast
		for _, id := range []string{"slot_dark", "slot_prim"} {
			b.WaitCount(fmt.Sprintf("#%s .codehosting-issue-card", id), 1)
			var res struct {
				Link float64 `json:"link"`
				All  float64 `json:"all"`
			}
			b.Eval(`(() => {`+contrastHelpersJS+fmt.Sprintf(`
				const calc = sel => {
					const el = document.querySelector(sel);
					if (!el) return -1;
					const bg = effectiveBg(el);
					return Math.round(ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg) * 100) / 100;
				};
				return {
					link: calc('#%s .codehosting-issue-card a'),
					all: calc('#%s .codehosting-issues__all-link'),
				};
			})()`, id, id), &res)
			if res.Link < 4.5 || res.All < 4.5 {
				t.Errorf("%s contrast failed: %+v", id, res)
			}
		}
	})

	t.Run("PrepopulatedMatchesLiveUpdateWithoutHydrationDrift", func(t *testing.T) {
		var useCurrent atomic.Bool
		var liveHits atomic.Int32
		mux := http.NewServeMux()
		cors := func(w http.ResponseWriter, r *http.Request) bool {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return true
			}
			if r.Header.Get("User-Agent") != "Syna-Hugo" {
				liveHits.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "public, max-age=60")
			return false
		}
		mux.HandleFunc("/gh/repos/okkur/syna/issues", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			if !useCurrent.Load() {
				_, _ = w.Write([]byte(`[{"number":1,"title":"Stale cached issue","html_url":"https://example.test/issues/1","state":"open","labels":[],"comments":0,"user":{"login":"old"},"updated_at":"2026-12-01T00:00:00Z"}]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"number":101,"title":"Fresh open issue","html_url":"https://example.test/issues/101","state":"open","labels":[{"name":"bug","color":"d73a4a"},{"name":"short","color":"#abc"}],"comments":1,"user":{"login":"alice"},"updated_at":"2026-12-12T00:00:00Z"},
				{"number":102,"title":"Closed issue","html_url":"https://example.test/issues/102","state":"closed","labels":[],"comments":3,"user":{"login":"bob"},"updated_at":"2026-12-11T00:00:00Z"}
			]`))
		})
		mux.HandleFunc("/gl/projects/acme%2Fapp/issues", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			if !useCurrent.Load() {
				_, _ = w.Write([]byte(`[{"id":1,"iid":1,"title":"Stale GL","web_url":"https://gl.example.test/acme/app/-/issues/1","state":"opened","labels":[],"user_notes_count":0,"author":{"username":"old"},"updated_at":"2026-12-01T00:00:00Z"}]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"id":9001,"iid":14,"title":"GitLab parity issue","web_url":"https://gl.example.test/acme/app/-/issues/14","state":"opened","labels":[{"name":"help wanted","color":"#428bca"},"bare-label"],"user_notes_count":4,"author":{"username":"glbot"},"updated_at":"2026-12-12T10:00:00Z"}
			]`))
		})
		mux.HandleFunc("/fj/repos/forge/tool/issues", func(w http.ResponseWriter, r *http.Request) {
			if cors(w, r) {
				return
			}
			if !useCurrent.Load() {
				_, _ = w.Write([]byte(`[{"number":1,"title":"Stale FJ","html_url":"https://fj.example.test/forge/tool/issues/1","state":"open","labels":[{"name":"bug","color":"d73a4a"}],"comments":0,"user":{"login":"old"},"updated_at":"2026-12-01T00:00:00Z"}]`))
				return
			}
			_, _ = w.Write([]byte(`[
				{"number":8,"title":"Forgejo parity issue","html_url":"https://fj.example.test/forge/tool/issues/8","state":"open","labels":[{"name":"bug","color":"d73a4a"},{"name":"docs","color":"0075ca"}],"comments":2,"user":{"login":"erin"},"updated_at":"2026-12-11T00:00:00Z"}
			]`))
		})
		apiSrv := httptest.NewServer(mux)
		t.Cleanup(apiSrv.Close)

		cacheDir := t.TempDir()
		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Parity\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/gh.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 10\nrepo = \"okkur/syna\"\napi_url = %q\nstate = \"all\"\ncount = 5\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/gh",
			),
			"content/_index/gl.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 20\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\ncount = 5\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/gl",
			),
			"content/_index/fj.md": fmt.Sprintf(
				"+++\nfragment = \"issues\"\nweight = 30\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"forge/tool\"\nlabels = [\"bug\", \"docs\"]\ncount = 5\ncache_ttl = 0\n+++\n",
				apiSrv.URL+"/fj",
			),
		}

		// Warm persistent cache with stale data, then rebuild with current data using the same cacheDir (no --ignoreCache).
		_ = testkit.BuildSite(t, files, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir))
		useCurrent.Store(true)
		pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(httpAllowCfg), testkit.WithArgs("--cacheDir", cacheDir), testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		type issueLabelSnap struct {
			Text  string `json:"text"`
			Color string `json:"color"`
		}
		type issueCardSnap struct {
			Icon     string           `json:"icon"`
			SrState  string           `json:"srState"`
			Href     string           `json:"href"`
			Title    string           `json:"title"`
			Date     string           `json:"date"`
			Labels   []issueLabelSnap `json:"labels"`
			MetaText string           `json:"metaText"`
		}
		snapshotJS := `(sel) => Array.from(document.querySelectorAll(sel + ' .codehosting-issue-card')).map((card) => {
			const iconEl = card.querySelector('.codehosting-issue-card__title i[aria-hidden="true"]');
			const srEl = card.querySelector('.codehosting-issue-card__title .sr-only');
			const titleEl = card.querySelector('.codehosting-issue-card__title a, .codehosting-issue-card__title span.font-weight-bold');
			const dateEl = card.querySelector('.codehosting-issue-card__date');
			const metaEl = card.querySelector('.codehosting-issue-card__meta');
			const labels = Array.from(card.querySelectorAll('.codehosting-label')).map((l) => {
				const dot = l.querySelector('.codehosting-label__dot');
				return {
					text: l.textContent,
					color: dot ? getComputedStyle(dot).backgroundColor : '',
				};
			});
			return {
				icon: iconEl ? iconEl.className : '',
				srState: srEl ? srEl.textContent : '',
				href: titleEl && titleEl.tagName === 'A' ? (titleEl.getAttribute('href') || '') : '',
				title: titleEl ? titleEl.textContent : '',
				date: dateEl ? dateEl.textContent : '',
				labels,
				metaText: metaEl ? metaEl.textContent : '',
			};
		})`

		for _, id := range []string{"gh", "gl", "fj"} {
			sel := "#" + id
			var before []issueCardSnap
			b.Eval(`(`+snapshotJS+`)(`+fmt.Sprintf("%q", sel)+`)`, &before)
			if len(before) == 0 {
				t.Fatalf("%s expected prepopulated SSR issue cards before live update", sel)
			}
			prevLive := liveHits.Load()
			b.Click(sel + " [data-consent-load-once]")
			b.WaitUntil(sel+" live fetch completes", 0, func() (bool, string) {
				var revealed bool
				b.Eval(`Boolean(document.querySelector('`+sel+` [data-issues-live-facade][data-consent-revealed="true"]'))`, &revealed)
				return revealed && liveHits.Load() > prevLive, fmt.Sprintf("revealed=%v liveHits=%d->%d", revealed, prevLive, liveHits.Load())
			})
			b.Eval(`new Promise(r => setTimeout(r, 150))`, nil)
			var after []issueCardSnap
			b.Eval(`(`+snapshotJS+`)(`+fmt.Sprintf("%q", sel)+`)`, &after)
			if !reflect.DeepEqual(before, after) {
				t.Fatalf("%s prepopulated SSR issues differed from live update:\n  before: %#v\n  after:  %#v", sel, before, after)
			}
		}
	})
}
