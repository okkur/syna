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
		})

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
}
