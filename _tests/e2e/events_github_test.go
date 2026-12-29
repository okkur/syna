package e2e

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestEventsGitHubE2E(t *testing.T) {
	t.Run("ExampleSiteShowcaseFetchesAndFiltersMockEvents", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/events_github/")
		b.WaitCount(".github-event-card", 3)
		b.WaitTextContains(".github-events", "Pushed 2 commits to master")
		b.WaitTextContains(".github-events", "Opened pull request #901: Add events fragment")
		b.WaitTextContains(".github-events", "Published release v0.19.0")
		b.WaitTextNotContains(".github-events", "Starred")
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
		defer okSrv.Close()

		emptyURL := testkit.StartMockHTTPServer(t, 200, "application/json", []byte(`[]`))
		errURL := testkit.StartMockHTTPServer(t, 403, "application/json", []byte(`{"message":"rate limit"}`))

		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/ok.md": fmt.Sprintf(
				"+++\nfragment = \"events_github\"\nweight = 10\nuser = \"alice\"\napi_url = %q\ncount = 2\ncache_ttl = 60\n+++\n",
				okSrv.URL,
			),
			"content/_index/empty.md": fmt.Sprintf(
				"+++\nfragment = \"events_github\"\nweight = 15\nuser = \"nobody\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				emptyURL,
			),
			"content/_index/fail.md": fmt.Sprintf(
				"+++\nfragment = \"events_github\"\nweight = 20\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				errURL,
			),
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		defer func() { _ = srv.Stop() }()

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("#ok .github-event-card", 2)
		b.WaitTextContains("#ok", "Starred okkur/syna")
		b.WaitTextContains("#ok", "<img src=x onerror=window.__xss=1>")
		b.WaitCount("#ok img[onerror]", 0)
		b.WaitCount("#empty .github-events__empty", 1)
		b.WaitTextContains("#empty", "No recent GitHub activity found.")
		b.WaitCount("#fail .github-events__error", 1)
		b.WaitTextContains("#fail", "Unable to load GitHub activity right now.")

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
			const empty = document.querySelector('#empty .github-events__empty');
			const errEl = document.querySelector('#fail .github-events__error');
			const fbLink = document.querySelector('#fail .github-events__error a');
			const link = document.querySelector('#ok .github-event-card a');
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
			t.Fatal("XSS payload executed in events_github summary")
		}
		if hits := okHits.Load(); hits != 1 {
			t.Fatalf("expected 1 fetch to okSrv before cache, got %d", hits)
		}

		// Revisit should serve from sessionStorage cache without another HTTP request
		b.Visit("/")
		b.WaitCount("#ok .github-event-card", 2)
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
				"+++\nfragment = \"events_github\"\nweight = %d\nbackground = %q\nuser = \"alice\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				weight, bg, okURL,
			)
			files[fmt.Sprintf("content/_index/empty-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events_github\"\nweight = %d\nbackground = %q\nuser = \"nobody\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				weight+1, bg, emptyURL,
			)
			files[fmt.Sprintf("content/_index/fail-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"events_github\"\nweight = %d\nbackground = %q\nrepo = \"okkur/syna\"\napi_url = %q\ncache_ttl = 0\n+++\n",
				weight+2, bg, errURL,
			)
			weight += 10
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		for _, bg := range bgs {
			b.WaitCount(fmt.Sprintf("#ok-%s .github-event-card", bg), 1)
			b.WaitCount(fmt.Sprintf("#empty-%s .github-events__empty", bg), 1)
			b.WaitCount(fmt.Sprintf("#fail-%s .github-events__error", bg), 1)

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
				const link = document.querySelector('#ok-%s .github-event-card a');
				const meta = document.querySelector('#ok-%s .github-event-card__meta');
				const empty = document.querySelector('#empty-%s .github-events__empty');
				const errEl = document.querySelector('#fail-%s .github-events__error');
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
