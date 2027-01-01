package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEventsFragmentE2E(t *testing.T) {
	t.Run("ExampleSiteShowcaseFetchesAndFiltersMockEvents", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/events/")
		b.WaitCount(".codehosting-event-card", 3)
		b.WaitTextContains(".codehosting-events", "Pushed 2 commits to master")
		b.WaitTextContains(".codehosting-events", "Opened pull request #901: Add events fragment")
		b.WaitTextContains(".codehosting-events", "Published release v0.19.0")
		b.WaitTextNotContains(".codehosting-events", "Starred")
	})

	t.Run("MultiBackendNormalizationAndForgejoRepoFiltering", func(t *testing.T) {
		glSrv := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":1,"action_name":"accepted","target_type":"MergeRequest","target_iid":12,"target_title":"Ship unified events","author":{"username":"glbot"},"created_at":"2026-12-10T00:00:00Z"},
			{"id":2,"action_name":"pushed to","author":{"username":"glbot"},"push_data":{"commit_count":3,"ref":"main","ref_type":"branch","action":"pushed"},"created_at":"2026-12-09T00:00:00Z"},
			{"id":3,"action_name":"created","target_type":"Issue","target_iid":7,"target_title":"Hidden issue","author":{"username":"glbot"},"created_at":"2026-12-08T00:00:00Z"}
		]`))
		fjSrv := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":1,"op_type":"commit_repo","act_user":{"login":"other"},"repo":{"full_name":"acme/other","html_url":"https://fj.example.test/acme/other"},"ref_name":"refs/heads/main","content":"{\"Len\":1}","created":"2026-12-11T00:00:00Z"},
			{"id":2,"op_type":"create_pull_request","act_user":{"login":"alice"},"repo":{"full_name":"acme/target","html_url":"https://fj.example.test/acme/target"},"content":"55|Add Forgejo support","created":"2026-12-10T00:00:00Z"},
			{"id":3,"op_type":"star_repo","act_user":{"login":"bob"},"repo":{"full_name":"acme/target","html_url":"https://fj.example.test/acme/target"},"created":"2026-12-09T00:00:00Z"}
		]`))

		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/gl.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nbackend = \"gitlab\"\nbase_url = \"https://gl.example.test\"\napi_url = %q\nrepo = \"acme/app\"\nallowlist = [\"mr\", \"push\"]\nprepopulate = false\ncache_ttl = 0\n+++\n",
				glSrv,
			),
			"content/_index/fj.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nbackend = \"forgejo\"\nbase_url = \"https://fj.example.test\"\napi_url = %q\nrepo = \"acme/target\"\nallowlist = [\"pr\"]\nprepopulate = false\ncache_ttl = 0\n+++\n",
				fjSrv,
			),
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Click("#gl [data-consent-load-once]")
		b.Click("#fj [data-consent-load-once]")
		b.WaitCount("#gl .codehosting-event-card", 2)
		b.WaitTextContains("#gl", "Merged pull request #12: Ship unified events")
		b.WaitTextContains("#gl", "Pushed 3 commits to main")
		b.WaitTextNotContains("#gl", "Hidden issue")

		b.WaitCount("#fj .codehosting-event-card", 1)
		b.WaitTextContains("#fj", "Opened pull request #55: Add Forgejo support")
		b.WaitTextNotContains("#fj", "acme/other")
		b.WaitTextNotContains("#fj", "Starred")
	})

	t.Run("PrepopulatedStaleFallbackAndLiveFalse", func(t *testing.T) {
		var reqCount atomic.Int32
		flakySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			// First request comes from Hugo build-time prepopulation -> 200 OK
			// Subsequent browser requests -> 403 rate limit to trigger stale-data fallback
			if reqCount.Add(1) == 1 {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`[
					{"id":"1","type":"PushEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"ref":"refs/heads/main","size":2},"created_at":"2026-12-11T00:00:00Z"}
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
				{"id":"2","type":"ReleaseEvent","actor":{"login":"bob"},"repo":{"name":"okkur/syna"},"payload":{"release":{"tag_name":"v1.2.3","html_url":"https://example.test/r/1.2.3"}},"created_at":"2026-12-10T00:00:00Z"}
			]`))
		}))
		t.Cleanup(staticSrv.Close)

		httpAllowCfg := "\n[security.http]\n  urls = [\"^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/\"]\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/stale.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nbackground = \"dark\"\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				flakySrv.URL,
			),
			"content/_index/static.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nbackground = \"light\"\nrepo = \"okkur/syna\"\napi_url = %q\nlive = false\ncache_ttl = 0\n+++\n",
				staticSrv.URL,
			),
		}, httpAllowCfg)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		// live = false renders prepopulated card + stale banner immediately WITHOUT facade and zero browser fetch()
		b.WaitCount("#static [data-consent-facade]", 0)
		b.WaitCount("#static .codehosting-event-card", 1)
		b.WaitCount("#static .codehosting-events__stale", 1)
		b.WaitTextContains("#static", "Published release v1.2.3")
		if hits := staticHits.Load(); hits != 1 {
			t.Fatalf("expected live=false to make only 1 build-time fetch and 0 browser fetches, got %d", hits)
		}

		// Stale fallback renders prepopulated card + stale banner once revealed via facade
		b.Click("#stale [data-consent-load-once]")
		b.WaitCount("#stale .codehosting-event-card", 1)
		b.WaitCount("#stale .codehosting-events__stale", 1)
		b.WaitTextContains("#stale", "Pushed 2 commits to main")
		b.WaitTextContains("#stale .codehosting-events__stale", "live data unavailable")

		var contrast struct {
			DarkStaleRatio      float64 `json:"darkStaleRatio"`
			DarkStaleLinkRatio  float64 `json:"darkStaleLinkRatio"`
			LightStaleRatio     float64 `json:"lightStaleRatio"`
			LightStaleLinkRatio float64 `json:"lightStaleLinkRatio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const calc = el => {
				if (!el) return 0;
				const bg = effectiveBg(el);
				return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
			};
			return {
				darkStaleRatio: calc(document.querySelector('#stale .codehosting-events__stale')),
				darkStaleLinkRatio: calc(document.querySelector('#stale .codehosting-events__stale a')),
				lightStaleRatio: calc(document.querySelector('#static .codehosting-events__stale')),
				lightStaleLinkRatio: calc(document.querySelector('#static .codehosting-events__stale a')),
			};
		})()`, &contrast)
		if contrast.DarkStaleRatio < 4.5 || contrast.DarkStaleLinkRatio < 4.5 ||
			contrast.LightStaleRatio < 4.5 || contrast.LightStaleLinkRatio < 4.5 {
			t.Fatalf("stale banner contrast below WCAG AA 4.5: %+v", contrast)
		}
	})

	t.Run("UserModeCachingEmptyXSSEscapingAndErrorFallback", func(t *testing.T) {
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
				{"id":"1","type":"WatchEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"action":"started"},"created_at":"2026-12-11T00:00:00Z"},
				{"id":"2","type":"PullRequestEvent","actor":{"login":"bob"},"repo":{"name":"okkur/syna"},"payload":{"action":"opened","pull_request":{"number":42,"title":"<img src=x onerror=window.__xss=1>","html_url":"https://example.test/pr/42"}},"created_at":"2026-12-10T00:00:00Z"}
			]`))
		}))
		t.Cleanup(okSrv.Close)

		emptyURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[]`))
		errURL := testkit.StartMockHTTPServer(t, 403, "application/json", []byte(`{"message":"rate limit"}`))

		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ok.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 10\nuser = \"alice\"\napi_url = %q\ncount = 2\ncache_ttl = 60\nprepopulate = false\n+++\n",
				okSrv.URL,
			),
			"content/_index/empty.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 15\nuser = \"nobody\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				emptyURL,
			),
			"content/_index/fail.md": fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				errURL,
			),
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		if hits := okHits.Load(); hits != 0 {
			t.Fatalf("expected 0 pre-consent hits to okSrv, got %d", hits)
		}
		b.Click(`#ok [data-consent-allow-service="github"]`)
		b.WaitCount("#ok .codehosting-event-card", 2)
		b.WaitTextContains("#ok", "Starred okkur/syna")
		b.WaitTextContains("#ok", "<img src=x onerror=window.__xss=1>")
		b.WaitCount("#ok img[onerror]", 0)
		b.WaitCount("#empty .codehosting-events__empty", 1)
		b.WaitTextContains("#empty", "No recent activity found.")
		b.WaitCount("#fail .codehosting-events__error", 1)
		b.WaitTextContains("#fail", "Unable to load recent activity right now.")

		var lightChecks struct {
			EmptyColor    string  `json:"emptyColor"`
			EmptyRatio    float64 `json:"emptyRatio"`
			ErrorColor    string  `json:"errorColor"`
			ErrorRatio    float64 `json:"errorRatio"`
			LinkColor     string  `json:"linkColor"`
			LinkRatio     float64 `json:"linkRatio"`
			FallbackHref  string  `json:"fallbackHref"`
			FallbackRatio float64 `json:"fallbackRatio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const empty = document.querySelector('#empty .codehosting-events__empty');
			const errEl = document.querySelector('#fail .codehosting-events__error');
			const fbLink = document.querySelector('#fail .codehosting-events__error a');
			const link = document.querySelector('#ok .codehosting-event-card a');
			const calc = el => {
				const bg = effectiveBg(el);
				return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
			};
			return {
				emptyColor: getComputedStyle(empty).color,
				emptyRatio: calc(empty),
				errorColor: getComputedStyle(errEl).color,
				errorRatio: calc(errEl),
				linkColor: getComputedStyle(link).color,
				linkRatio: calc(link),
				fallbackHref: fbLink ? fbLink.getAttribute('href') || '' : '',
				fallbackRatio: fbLink ? calc(fbLink) : 0,
			};
		})()`, &lightChecks)
		if lightChecks.EmptyColor != "rgb(33, 37, 41)" || lightChecks.EmptyRatio < 4.5 {
			t.Fatalf("light empty state leaked body.bg-secondary styles: %+v", lightChecks)
		}
		if lightChecks.ErrorColor != "rgb(33, 37, 41)" || lightChecks.ErrorRatio < 4.5 {
			t.Fatalf("light error state leaked body.bg-secondary styles: %+v", lightChecks)
		}
		if lightChecks.LinkColor == "rgb(255, 255, 255)" || lightChecks.LinkRatio < 4.5 {
			t.Fatalf("light event card link contrast/color check failed: %+v", lightChecks)
		}
		if lightChecks.FallbackHref != "https://github.com/okkur/syna" || lightChecks.FallbackRatio < 4.5 {
			t.Fatalf("light error fallback link check failed: %+v", lightChecks)
		}

		var xssTriggered bool
		b.Eval(`Boolean(window.__xss)`, &xssTriggered)
		if xssTriggered {
			t.Fatal("XSS payload executed in events summary")
		}
		if hits := okHits.Load(); hits != 1 {
			t.Fatalf("expected 1 fetch to okSrv before cache, got %d", hits)
		}

		// Revisit should serve from sessionStorage cache without another HTTP request
		b.Visit("/")
		b.WaitCount("#ok .codehosting-event-card", 2)
		if hits := okHits.Load(); hits != 1 {
			t.Fatalf("expected sessionStorage cache hit (1 total request), got %d", hits)
		}
	})

	t.Run("DarkAndColoredBackgroundsKeepHighContrast", func(t *testing.T) {
		okURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[
			{"id":"1","type":"WatchEvent","actor":{"login":"alice"},"repo":{"name":"okkur/syna"},"payload":{"action":"started"},"created_at":"2026-12-11T00:00:00Z"}
		]`))
		emptyURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[]`))
		errURL := testkit.StartMockHTTPServer(t, 403, "application/json", []byte(`{"message":"rate limit"}`))

		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
		}
		weight := 10
		bgs := []string{"secondary", "dark", "black", "primary"}
		for _, bg := range bgs {
			files[fmt.Sprintf("content/_index/ok-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nuser = \"alice\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight, bg, okURL,
			)
			files[fmt.Sprintf("content/_index/empty-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nuser = \"nobody\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight+1, bg, emptyURL,
			)
			files[fmt.Sprintf("content/_index/fail-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\nprepopulate = false\n+++\n",
				weight+2, bg, errURL,
			)
			weight += 10
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Click(`#ok-secondary [data-consent-allow-service="github"]`)

		for _, bg := range bgs {
			b.WaitCount(fmt.Sprintf("#ok-%s .codehosting-event-card", bg), 1)
			b.WaitCount(fmt.Sprintf("#empty-%s .codehosting-events__empty", bg), 1)
			b.WaitCount(fmt.Sprintf("#fail-%s .codehosting-events__error", bg), 1)

			var res struct {
				LinkColor  string  `json:"linkColor"`
				LinkRatio  float64 `json:"linkRatio"`
				MetaRatio  float64 `json:"metaRatio"`
				EmptyColor string  `json:"emptyColor"`
				EmptyRatio float64 `json:"emptyRatio"`
				ErrorColor string  `json:"errorColor"`
				ErrorRatio float64 `json:"errorRatio"`
			}
			b.Eval(`(() => {`+contrastHelpersJS+fmt.Sprintf(`
				const link = document.querySelector('#ok-%s .codehosting-event-card a');
				const meta = document.querySelector('#ok-%s .codehosting-event-card__meta');
				const empty = document.querySelector('#empty-%s .codehosting-events__empty');
				const errEl = document.querySelector('#fail-%s .codehosting-events__error');
				const calc = el => {
					const bg = effectiveBg(el);
					return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
				};
				return {
					linkColor: getComputedStyle(link).color,
					linkRatio: calc(link),
					metaRatio: meta ? calc(meta) : 0,
					emptyColor: getComputedStyle(empty).color,
					emptyRatio: calc(empty),
					errorColor: getComputedStyle(errEl).color,
					errorRatio: calc(errEl),
				};
			})()`, bg, bg, bg, bg), &res)
			if res.LinkRatio < 4.5 || res.LinkColor == "rgb(255, 255, 255)" {
				t.Errorf("%s event card link contrast check failed: %+v", bg, res)
			}
			if res.MetaRatio < 4.5 {
				t.Errorf("%s event card meta contrast check failed: %+v", bg, res)
			}
			if res.EmptyColor != "rgb(255, 255, 255)" || res.EmptyRatio < 4.5 {
				t.Errorf("%s empty state contrast check failed: %+v", bg, res)
			}
			if res.ErrorColor != "rgb(255, 255, 255)" || res.ErrorRatio < 4.5 {
				t.Errorf("%s error state contrast check failed: %+v", bg, res)
			}
		}
	})
}
