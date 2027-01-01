package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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

		// Stale fallback preserves SSR cards + prepends stale banner + leaves CTA intact once revealed
		b.Click("#stale [data-consent-load-once]")
		b.WaitCount("#stale .codehosting-issue-card", 1)
		b.WaitCount("#stale .codehosting-issues__stale", 1)
		b.WaitTextContains("#stale", "SSR preserved issue")
		b.WaitTextContains("#stale .codehosting-issues__stale", "live data unavailable")
		b.WaitCount("#stale .codehosting-issues__cta", 1)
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
}
