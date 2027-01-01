package testkit

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

const mockStripeBuyButtonJS = `(function() {
  window.__stripeMounts = window.__stripeMounts || [];
  if (!customElements.get('stripe-buy-button')) {
    class MockStripeBuyButton extends HTMLElement {
      connectedCallback() {
        const buyButtonId = this.getAttribute('buy-button-id') || '';
        const publishableKey = this.getAttribute('publishable-key') || '';
        const clientReferenceId = this.getAttribute('client-reference-id') || '';
        const container = this.closest('[data-stripe-fragment]');
        const fragment = container ? container.getAttribute('data-stripe-fragment') || '' : '';

        window.__stripeMounts.push({
          type: 'buy-button',
          buyButtonId,
          publishableKey,
          clientReferenceId,
          fragment,
        });

        const root = this.shadowRoot || this.attachShadow({ mode: 'open' });
        root.innerHTML = '';
        const btn = document.createElement('button');
        btn.type = 'button';
        btn.setAttribute('data-mock-buy-button', buyButtonId);
        btn.style.cssText = 'display:inline-block;min-width:140px;min-height:44px;padding:10px 18px;';
        btn.textContent = 'Buy (' + buyButtonId + ')';
        root.appendChild(btn);
      }
    }
    customElements.define('stripe-buy-button', MockStripeBuyButton);
  }
})();
`

const mockStripePricingTableJS = `(function() {
  window.__stripeMounts = window.__stripeMounts || [];
  if (!customElements.get('stripe-pricing-table')) {
    class MockStripePricingTable extends HTMLElement {
      connectedCallback() {
        const pricingTableId = this.getAttribute('pricing-table-id') || '';
        const publishableKey = this.getAttribute('publishable-key') || '';
        const clientReferenceId = this.getAttribute('client-reference-id') || '';
        const container = this.closest('[data-stripe-fragment]');
        const fragment = container ? container.getAttribute('data-stripe-fragment') || '' : '';

        window.__stripeMounts.push({
          type: 'pricing-table',
          pricingTableId,
          publishableKey,
          clientReferenceId,
          fragment,
        });

        const root = this.shadowRoot || this.attachShadow({ mode: 'open' });
        root.innerHTML = '';
        const grid = document.createElement('div');
        grid.setAttribute('data-mock-pricing-table', pricingTableId);
        grid.style.cssText = 'display:block;width:100%;min-height:280px;padding:16px;box-sizing:border-box;';
        grid.textContent = 'Pricing Table (' + pricingTableId + ')';
        root.appendChild(grid);
      }
    }
    customElements.define('stripe-pricing-table', MockStripePricingTable);
  }
})();
`

// CapturedPost records an HTTP POST request received by LocalServer.
type CapturedPost struct {
	Path string
	Body string
}

// LocalServer serves a static Hugo public directory alongside local mock endpoints
// so E2E tests execute completely offline without hitting external services.
type LocalServer struct {
	dir string

	mu         sync.Mutex
	posts      []CapturedPost
	pathDelays map[string]time.Duration

	ln   net.Listener
	srv  *http.Server
	port int
}

// SetPathDelay sleeps d before responding to GET/HEAD requests whose path contains substr.
// Pass d == 0 to clear the delay.
func (s *LocalServer) SetPathDelay(substr string, d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pathDelays == nil {
		s.pathDelays = make(map[string]time.Duration)
	}
	if d <= 0 {
		delete(s.pathDelays, substr)
	} else {
		s.pathDelays[substr] = d
	}
}

// NewLocalServer creates a LocalServer rooted at dir.
func NewLocalServer(dir string) *LocalServer {
	return &LocalServer{dir: dir}
}

// Start binds an ephemeral localhost port and begins serving requests.
func (s *LocalServer) Start() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("listen on 127.0.0.1:0: %w", err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close()
		return 0, fmt.Errorf("unexpected listener addr %T", ln.Addr())
	}

	fs := http.FileServer(http.Dir(s.dir))
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			raw, _ := io.ReadAll(r.Body)
			_ = r.Body.Close()

			s.mu.Lock()
			s.posts = append(s.posts, CapturedPost{
				Path: r.URL.RequestURI(),
				Body: string(raw),
			})
			s.mu.Unlock()

			w.Header().Set("Content-Type", "application/json")
			if strings.HasSuffix(r.URL.Path, "/fail") {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error": "simulated failure"}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok": true}`))
			return
		}

		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			s.mu.Lock()
			var delay time.Duration
			for substr, d := range s.pathDelays {
				if strings.Contains(r.URL.Path, substr) && d > delay {
					delay = d
				}
			}
			s.mu.Unlock()
			if delay > 0 {
				time.Sleep(delay)
			}
			switch {
			case r.URL.Path == "/__mock__/stripe-buy-button.js":
				w.Header().Set("Content-Type", "application/javascript")
				w.WriteHeader(http.StatusOK)
				if r.Method == http.MethodGet {
					_, _ = w.Write([]byte(mockStripeBuyButtonJS))
				}
				return
			case r.URL.Path == "/__mock__/stripe-pricing-table.js":
				w.Header().Set("Content-Type", "application/javascript")
				w.WriteHeader(http.StatusOK)
				if r.Method == http.MethodGet {
					_, _ = w.Write([]byte(mockStripePricingTableJS))
				}
				return
			case strings.HasPrefix(r.URL.Path, "/__mock__/ytimg/"):
				w.Header().Set("Content-Type", "image/png")
				w.WriteHeader(http.StatusOK)
				if r.Method == http.MethodGet {
					_, _ = w.Write(PNG1x1)
				}
				return
			case r.URL.Path == "/__mock__/vimeo/oembed.json":
				body, _ := json.Marshal(map[string]any{
					"thumbnail_url": "http://" + r.Host + "/__mock__/ytimg/vimeo.png",
				})
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				if r.Method == http.MethodGet {
					_, _ = w.Write(body)
				}
				return
			case strings.HasPrefix(r.URL.Path, "/__mock__/github/"):
				var body []byte
				if strings.Contains(r.URL.Path, "/events") {
					body, _ = json.Marshal([]map[string]any{
						{
							"id":         "101",
							"type":       "PushEvent",
							"actor":      map[string]any{"login": "octocat", "display_login": "octocat"},
							"repo":       map[string]any{"name": "okkur/syna"},
							"payload":    map[string]any{"ref": "refs/heads/master", "size": 2},
							"created_at": "2026-12-10T10:00:00Z",
						},
						{
							"id":         "102",
							"type":       "PullRequestEvent",
							"actor":      map[string]any{"login": "contributor", "display_login": "contributor"},
							"repo":       map[string]any{"name": "okkur/syna"},
							"payload":    map[string]any{"action": "opened", "pull_request": map[string]any{"number": 901, "title": "Add events fragment", "html_url": "https://example.test/pr/901"}},
							"created_at": "2026-12-09T12:00:00Z",
						},
						{
							"id":         "103",
							"type":       "ReleaseEvent",
							"actor":      map[string]any{"login": "maintainer", "display_login": "maintainer"},
							"repo":       map[string]any{"name": "okkur/syna"},
							"payload":    map[string]any{"action": "published", "release": map[string]any{"tag_name": "v0.19.0", "html_url": "https://example.test/releases/v0.19.0"}},
							"created_at": "2026-12-08T15:00:00Z",
						},
						{
							"id":         "105",
							"type":       "IssueCommentEvent",
							"actor":      map[string]any{"login": "reviewer", "display_login": "reviewer"},
							"repo":       map[string]any{"name": "okkur/syna"},
							"payload":    map[string]any{"action": "created", "issue": map[string]any{"number": 902, "html_url": "https://example.test/issues/902"}, "comment": map[string]any{"html_url": "https://example.test/issues/902#issuecomment-1"}},
							"created_at": "2026-12-08T10:00:00Z",
						},
						{
							"id":         "106",
							"type":       "IssuesEvent",
							"actor":      map[string]any{"login": "reporter", "display_login": "reporter"},
							"repo":       map[string]any{"name": "okkur/syna"},
							"payload":    map[string]any{"action": "opened", "issue": map[string]any{"number": 902, "title": "Filter noisy events", "html_url": "https://example.test/issues/902"}},
							"created_at": "2026-12-07T18:00:00Z",
						},
						{
							"id":         "104",
							"type":       "WatchEvent",
							"actor":      map[string]any{"login": "stargazer", "display_login": "stargazer"},
							"repo":       map[string]any{"name": "okkur/syna"},
							"payload":    map[string]any{"action": "started"},
							"created_at": "2026-12-07T09:00:00Z",
						},
					})
				} else if strings.HasSuffix(r.URL.Path, "/languages") {
					body, _ = json.Marshal(map[string]any{
						"HTML":       52000,
						"CSS":        28000,
						"Go":         14000,
						"JavaScript": 6000,
						"Shell":      400,
					})
				} else if strings.Contains(r.URL.Path, "/issues") {
					body, _ = json.Marshal([]map[string]any{
						{
							"number":     903,
							"title":      "Add issues fragment docs",
							"html_url":   "https://example.test/okkur/syna/issues/903",
							"state":      "open",
							"labels":     []map[string]any{{"name": "good first issue", "color": "7057ff"}, {"name": "docs", "color": "0075ca"}},
							"comments":   3,
							"user":       map[string]any{"login": "contributor"},
							"updated_at": "2026-12-12T10:00:00Z",
						},
						{
							"number":       904,
							"title":        "PR mixed into GitHub issues",
							"html_url":     "https://example.test/okkur/syna/pull/904",
							"state":        "open",
							"pull_request": map[string]any{"url": "https://example.test/pulls/904"},
							"labels":       []map[string]any{{"name": "good first issue", "color": "7057ff"}},
							"comments":     1,
							"user":         map[string]any{"login": "prbot"},
							"updated_at":   "2026-12-11T10:00:00Z",
						},
						{
							"number":     905,
							"title":      "Improve keyboard focus styles",
							"html_url":   "https://example.test/okkur/syna/issues/905",
							"state":      "open",
							"labels":     []map[string]any{{"name": "good first issue", "color": "7057ff"}},
							"comments":   0,
							"user":       map[string]any{"login": "maintainer"},
							"updated_at": "2026-12-10T08:00:00Z",
						},
					})
				} else {
					body, _ = json.Marshal([]map[string]any{
						{
							"name":             "syna",
							"full_name":        "okkur/syna",
							"fork":             false,
							"archived":         false,
							"html_url":         "https://example.test/syna",
							"svn_url":          "https://example.test/syna",
							"stargazers_count": 100,
							"updated_at":       "2026-01-15T12:00:00Z",
							"language":         "Go",
							"description":      "Mock repository for E2E build",
						},
					})
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				if r.Method == http.MethodGet {
					_, _ = w.Write(body)
				}
				return
			case strings.HasPrefix(r.URL.Path, "/__mock__/gitlab/"):
				var body []byte
				if strings.Contains(r.URL.Path, "/events") {
					body, _ = json.Marshal([]map[string]any{
						{
							"id":          201,
							"action_name": "pushed to",
							"created_at":  "2026-12-10T10:00:00Z",
							"author":      map[string]any{"username": "gluser"},
							"push_data":   map[string]any{"commit_count": 3, "ref": "main", "ref_type": "branch", "action": "pushed"},
						},
					})
				} else if strings.HasSuffix(r.URL.Path, "/languages") {
					body, _ = json.Marshal(map[string]any{
						"Go":    62.5,
						"HTML":  24.0,
						"CSS":   10.5,
						"Shell": 3.0,
					})
				} else if strings.Contains(r.URL.Path, "/issues") {
					body, _ = json.Marshal([]map[string]any{
						{
							"iid":              21,
							"title":            "Mock GitLab issue",
							"web_url":          "https://example.test/okkur/syna-gl/-/issues/21",
							"state":            "opened",
							"labels":           []map[string]any{{"name": "good first issue", "color": "#428bca"}},
							"user_notes_count": 2,
							"author":           map[string]any{"username": "gluser"},
							"updated_at":       "2026-12-10T10:00:00Z",
						},
					})
				} else {
					body, _ = json.Marshal([]map[string]any{
						{
							"name":                "syna-gl",
							"path_with_namespace": "okkur/syna-gl",
							"description":         "Mock GitLab repository",
							"web_url":             "https://example.test/okkur/syna-gl",
							"star_count":          55,
							"last_activity_at":    "2026-02-01T12:00:00Z",
							"forked_from_project": nil,
							"archived":            false,
						},
					})
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.WriteHeader(http.StatusOK)
				if r.Method == http.MethodGet {
					_, _ = w.Write(body)
				}
				return
			case strings.HasPrefix(r.URL.Path, "/__mock__/forgejo/"):
				var body []byte
				if strings.Contains(r.URL.Path, "/activities/feeds") {
					body, _ = json.Marshal([]map[string]any{
						{
							"id":       301,
							"op_type":  "commit_repo",
							"act_user": map[string]any{"login": "fjuser"},
							"repo":     map[string]any{"full_name": "okkur/syna", "html_url": "https://example.test/okkur/syna"},
							"ref_name": "refs/heads/main",
							"content":  `{"Len":2,"Commits":[{"Message":"Update docs"}]}`,
							"created":  "2026-12-10T10:00:00Z",
						},
					})
				} else if strings.HasSuffix(r.URL.Path, "/languages") {
					body, _ = json.Marshal(map[string]any{
						"HTML":     48000,
						"CSS":      22000,
						"Rust":     12000,
						"Makefile": 500,
					})
				} else if strings.Contains(r.URL.Path, "/issues") {
					body, _ = json.Marshal([]map[string]any{
						{
							"number":     31,
							"title":      "Mock Forgejo issue",
							"html_url":   "https://example.test/okkur/syna-fj/issues/31",
							"state":      "open",
							"labels":     []map[string]any{{"name": "good first issue", "color": "ee0701"}},
							"comments":   1,
							"user":       map[string]any{"login": "fjuser"},
							"updated_at": "2026-12-10T10:00:00Z",
						},
					})
				} else {
					body, _ = json.Marshal([]map[string]any{
						{
							"name":        "syna-fj",
							"full_name":   "okkur/syna-fj",
							"description": "Mock Forgejo repository",
							"html_url":    "https://example.test/okkur/syna-fj",
							"stars_count": 33,
							"updated_at":  "2026-03-01T12:00:00Z",
							"language":    "HTML",
							"fork":        false,
							"archived":    false,
						},
					})
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.WriteHeader(http.StatusOK)
				if r.Method == http.MethodGet {
					_, _ = w.Write(body)
				}
				return
			}
		}

		fs.ServeHTTP(w, r)
	})

	s.ln = ln
	s.port = addr.Port
	s.srv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		_ = s.srv.Serve(ln)
	}()

	return s.port, nil
}

// Stop gracefully shuts down the server.
func (s *LocalServer) Stop() error {
	if s.srv == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := s.srv.Shutdown(ctx)
	s.srv = nil
	s.ln = nil
	return err
}

// Port returns the bound TCP port.
func (s *LocalServer) Port() int {
	return s.port
}

// BaseURL returns the server's base URL without a trailing slash.
func (s *LocalServer) BaseURL() string {
	return fmt.Sprintf("http://127.0.0.1:%d", s.port)
}

// URL resolves path against the local server's base URL.
func (s *LocalServer) URL(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return s.BaseURL() + path
}

// ClearPosts clears all recorded POST requests.
func (s *LocalServer) ClearPosts() {
	s.mu.Lock()
	s.posts = s.posts[:0]
	s.mu.Unlock()
}

// Posts returns a snapshot copy of recorded POST requests.
func (s *LocalServer) Posts() []CapturedPost {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]CapturedPost, len(s.posts))
	copy(out, s.posts)
	return out
}

// StartMockHTTPServer starts a short-lived local 127.0.0.1 HTTP server that serves body
// with status and contentType for all requests, and automatically closes it in t.Cleanup.
func StartMockHTTPServer(t testing.TB, status int, contentType string, body []byte) string {
	t.Helper()
	if status == 0 {
		status = http.StatusOK
	}
	if contentType == "" {
		contentType = "application/json"
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen mock http server: %v", err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close()
		t.Fatalf("unexpected mock listener addr %T", ln.Addr())
	}

	payload := append([]byte(nil), body...)
	srv := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
			w.Header().Set("Connection", "close")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.Header().Set("Content-Type", contentType)
			w.WriteHeader(status)
			_, _ = w.Write(payload)
		}),
	}
	go func() {
		_ = srv.Serve(ln)
	}()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	})
	return fmt.Sprintf("http://127.0.0.1:%d", addr.Port)
}

// DefaultMockGitHubReposJSON returns the standard 2-repository fixture payload
// (one non-fork repo with 42 stars and one forked repo with 999 stars).
func DefaultMockGitHubReposJSON() []byte {
	b, _ := json.Marshal([]map[string]any{
		{
			"name":             "syna-core",
			"fork":             false,
			"svn_url":          "https://example.test/syna-core",
			"stargazers_count": 42,
			"updated_at":       "2026-01-15T12:00:00Z",
			"description":      "Primary non-fork repo",
		},
		{
			"name":             "forked-repo",
			"fork":             true,
			"svn_url":          "https://example.test/forked-repo",
			"stargazers_count": 999,
			"updated_at":       "2026-01-15T12:00:00Z",
			"description":      "Should be filtered when display_forks=false",
		},
	})
	return b
}
