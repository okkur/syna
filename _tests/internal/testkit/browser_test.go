package testkit

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type fatalAbort struct{}

type recordingReporter struct {
	name     string
	errors   []string
	fatals   []string
	cleanups []func()
}

func (r *recordingReporter) Helper() {}

func (r *recordingReporter) Name() string {
	return r.name
}

func (r *recordingReporter) Errorf(format string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(format, args...))
}

func (r *recordingReporter) Fatalf(format string, args ...any) {
	r.fatals = append(r.fatals, fmt.Sprintf(format, args...))
	panic(fatalAbort{})
}

func (r *recordingReporter) Cleanup(fn func()) {
	r.cleanups = append(r.cleanups, fn)
}

func (r *recordingReporter) runCleanups() {
	for i := len(r.cleanups) - 1; i >= 0; i-- {
		r.cleanups[i]()
	}
}

func (r *recordingReporter) allFailures() []string {
	out := make([]string, 0, len(r.fatals)+len(r.errors))
	out = append(out, r.fatals...)
	out = append(out, r.errors...)
	return out
}

func runRecordedSession(name string, drv *CDPDriver, srv *LocalServer, fn func(*BrowserSession)) *recordingReporter {
	rep := &recordingReporter{name: name}
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				if _, ok := rec.(fatalAbort); !ok {
					panic(rec)
				}
			}
			rep.runCleanups()
		}()
		s := newSession(rep, drv, srv)
		fn(s)
	}()
	return rep
}

func assertContainsFailure(t *testing.T, rep *recordingReporter, substr string) {
	t.Helper()
	failures := rep.allFailures()
	for _, f := range failures {
		if strings.Contains(f, substr) {
			return
		}
	}
	t.Fatalf("expected failure containing %q, got %v", substr, failures)
}

func assertNoFailures(t *testing.T, rep *recordingReporter) {
	t.Helper()
	if failures := rep.allFailures(); len(failures) > 0 {
		t.Fatalf("expected zero failures, got %v", failures)
	}
}

func writeTestSiteFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", p, err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}
}

func TestBrowserHarnessErrorDetection(t *testing.T) {
	chromiumBin, err := FindChromiumBin()
	if err != nil {
		t.Fatalf("find chromium: %v", err)
	}

	siteDir := t.TempDir()
	const headIcon = `<link rel="icon" href="data:,">`
	writeTestSiteFiles(t, siteDir, map[string]string{
		"ok/index.html": `<!doctype html><html><head>` + headIcon + `</head><body><h1 id="ok">OK</h1></body></html>`,
		"async-throw/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<button id="btn" onclick="setTimeout(() => { throw new Error('post-click async boom'); }, 10)">Go</button>
		</body></html>`,
		"async-reject/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<button id="btn" onclick="setTimeout(() => { Promise.reject(new Error('unhandled promise boom')); }, 10)">Go</button>
		</body></html>`,
		"async-console-error/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<button id="btn" onclick="setTimeout(() => { console.error('delayed console boom'); }, 10)">Go</button>
		</body></html>`,
		"teardown-isolation/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<script>
				window.addEventListener('beforeunload', () => { throw new Error('beforeunload boom'); });
				setInterval(() => { console.error('leaked interval'); }, 30);
			</script>
			<p>Teardown isolation test</p>
		</body></html>`,
		"link-to-404/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<a id="broken-link" href="/does-not-exist/">Broken</a>
		</body></html>`,
		"missing-script/index.html": `<!doctype html><html><head>` + headIcon + `
			<script src="/missing.js"></script>
		</head><body><p>Missing script</p></body></html>`,
		"missing-css/index.html": `<!doctype html><html><head>` + headIcon + `
			<link rel="stylesheet" href="/missing.css">
		</head><body><p>Missing css</p></body></html>`,
		"missing-img/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<img src="/missing.png">
		</body></html>`,
		"missing-bg/index.html": `<!doctype html><html><head>` + headIcon + `
			<style>body { background-image: url("/missing-bg.png"); }</style>
		</head><body><p>Missing bg</p></body></html>`,
		"missing-font/index.html": `<!doctype html><html><head>` + headIcon + `
			<style>
				@font-face { font-family: "MissingTestFont"; src: url("/missing.woff2") format("woff2"); }
				body { font-family: "MissingTestFont", sans-serif; }
			</style>
		</head><body><p>Missing font</p></body></html>`,
		"blocked-script/index.html": `<!doctype html><html><head>` + headIcon + `
			<script src="https://www.google.com/recaptcha/api.js"></script>
		</head><body><p>Blocked external script</p></body></html>`,
		"dynamic-missing-img/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<button id="btn" onclick="const i = document.createElement('img'); i.src = '/missing-dyn.png'; document.body.appendChild(i);">Add</button>
		</body></html>`,
		"empty-img-src/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<img src="">
		</body></html>`,
		"handled-fetch-500/index.html": `<!doctype html><html><head>` + headIcon + `</head><body>
			<div id="status">idle</div>
			<button id="btn" onclick="fetch('/__submit__/fail', { method: 'POST' }).then(r => { document.getElementById('status').textContent = String(r.status); })">Send</button>
		</body></html>`,
		"visibility-and-click/index.html": `<!doctype html><html><head>` + headIcon + `<style>
			.box { width: 120px; height: 40px; }
			.hidden-display { display: none; }
			.hidden-visibility { visibility: hidden; }
			.hidden-opacity { opacity: 0; }
			.zero-height { width: 120px; height: 0; overflow: hidden; border: 0; padding: 0; }
			.wrap { position: relative; width: 120px; height: 40px; }
			.overlay { position: absolute; inset: 0; background: rgba(0,0,0,0.5); z-index: 2; }
		</style></head><body>
			<div id="vis" class="box"><span id="vis-child">Visible</span></div>
			<button id="btn-display" class="box hidden-display" onclick="this.dataset.clicked='1'">Display</button>
			<button id="btn-visibility" class="box hidden-visibility" onclick="this.dataset.clicked='1'">Visibility</button>
			<button id="btn-opacity" class="box hidden-opacity" onclick="this.dataset.clicked='1'">Opacity</button>
			<button id="btn-zero" class="zero-height" onclick="this.dataset.clicked='1'">Zero</button>
			<div class="wrap">
				<button id="btn-covered" class="box" onclick="this.dataset.clicked='1'">Covered</button>
				<div id="cover" class="overlay"></div>
			</div>
			<button id="btn-ok" class="box" onclick="this.dataset.clicked='1'"><span>OK</span></button>
		</body></html>`,
	})

	srv := NewLocalServer(siteDir)
	if _, err := srv.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	drv := NewCDPDriver(chromiumBin)
	if err := drv.Start(); err != nil {
		t.Fatalf("start CDPDriver: %v", err)
	}
	t.Cleanup(func() { _ = drv.Close() })

	t.Run("PostCommandAsyncJSExceptionFailsOwningSessionAndNotNext", func(t *testing.T) {
		r1 := runRecordedSession("s1", drv, srv, func(s *BrowserSession) {
			s.Visit("/async-throw/")
			s.Click("#btn")
		})
		assertContainsFailure(t, r1, "post-click async boom")

		r2 := runRecordedSession("s2", drv, srv, func(s *BrowserSession) {
			s.Visit("/ok/")
			s.WaitTextEquals("#ok", "OK")
		})
		assertNoFailures(t, r2)
	})

	t.Run("PostCommandUnhandledPromiseRejectionFails", func(t *testing.T) {
		r := runRecordedSession("reject", drv, srv, func(s *BrowserSession) {
			s.Visit("/async-reject/")
			s.Click("#btn")
		})
		assertContainsFailure(t, r, "unhandled promise boom")
	})

	t.Run("PostCommandConsoleErrorFails", func(t *testing.T) {
		r := runRecordedSession("console-err", drv, srv, func(s *BrowserSession) {
			s.Visit("/async-console-error/")
			s.Click("#btn")
		})
		assertContainsFailure(t, r, "delayed console boom")
	})

	t.Run("TeardownBeforeunloadAndIntervalIsolatedToOwningSession", func(t *testing.T) {
		r1 := runRecordedSession("teardown-isolation", drv, srv, func(s *BrowserSession) {
			s.Visit("/teardown-isolation/")
		})
		assertContainsFailure(t, r1, "beforeunload boom")

		r2 := runRecordedSession("after-teardown", drv, srv, func(s *BrowserSession) {
			s.Visit("/ok/")
			s.Eval("new Promise(r => setTimeout(r, 80))", nil)
			s.WaitTextEquals("#ok", "OK")
		})
		assertNoFailures(t, r2)
	})

	t.Run("VisitURLAndCleanupOrderPreventLateResourceRefusal", func(t *testing.T) {
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/page":
				w.Header().Set("Content-Type", "text/html")
				_, _ = w.Write([]byte(`<!doctype html><html><head><title>ProxyOK</title></head><body><p>OK</p></body></html>`))
			case "/favicon.ico":
				time.Sleep(30 * time.Millisecond)
				w.Header().Set("Content-Type", "image/x-icon")
				_, _ = w.Write(ICO1x1)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))

		rep := &recordingReporter{name: "visit-url-cleanup-order"}
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					if _, ok := rec.(fatalAbort); !ok {
						panic(rec)
					}
				}
				rep.runCleanups()
			}()
			rep.Cleanup(proxy.Close)
			s := newSession(rep, drv, srv)
			s.VisitURL(proxy.URL + "/page")
			var title string
			s.Eval("document.title", &title)
			if title != "ProxyOK" {
				rep.Errorf("document.title = %q, want ProxyOK", title)
			}
		}()
		assertNoFailures(t, rep)
		if id := drv.ActiveLoaderID(); id != "" {
			t.Fatalf("expected activeLoaderID to be cleared after VisitURL teardown, got %q", id)
		}

		proxy404 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/favicon.ico" {
				w.Header().Set("Content-Type", "image/x-icon")
				_, _ = w.Write(ICO1x1)
				return
			}
			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<!doctype html><html><head><link rel="icon" href="data:,"></head><body>404</body></html>`))
		}))
		t.Cleanup(proxy404.Close)
		r404 := runRecordedSession("visit-url-status-404", drv, srv, func(s *BrowserSession) {
			s.VisitURLStatus(proxy404.URL+"/missing", http.StatusNotFound)
		})
		assertNoFailures(t, r404)
	})

	t.Run("OverlappingSessionFailsImmediately", func(t *testing.T) {
		outer := &recordingReporter{name: "outer"}
		defer outer.runCleanups()
		_ = newSession(outer, drv, srv)

		inner := runRecordedSession("inner", drv, srv, func(s *BrowserSession) {})
		assertContainsFailure(t, inner, "still active")
	})

	t.Run("AssertionBeforeVisitFailsImmediately", func(t *testing.T) {
		r := runRecordedSession("before-visit", drv, srv, func(s *BrowserSession) {
			s.WaitCount("#missing", 0)
		})
		assertContainsFailure(t, r, "called before Visit")
	})

	t.Run("Visit404FailsBeforeWaitCountZero", func(t *testing.T) {
		reachedAfterVisit := false
		r := runRecordedSession("visit-404", drv, srv, func(s *BrowserSession) {
			s.Visit("/does-not-exist/")
			reachedAfterVisit = true
			s.WaitCount("#missing", 0)
			s.WaitHidden("#missing")
		})
		assertContainsFailure(t, r, "HTTP status = 404, want 200")
		if reachedAfterVisit {
			t.Fatalf("expected Visit to abort via Fatalf before subsequent commands ran, got %v", r.allFailures())
		}
		if len(r.fatals) != 1 {
			t.Fatalf("expected exactly 1 fatal failure from Visit 404, got fatals=%v errors=%v", r.fatals, r.errors)
		}
	})

	t.Run("ClickNavigationTo404FailsSession", func(t *testing.T) {
		r := runRecordedSession("click-404", drv, srv, func(s *BrowserSession) {
			s.Visit("/link-to-404/")
			s.Click("#broken-link")
		})
		assertContainsFailure(t, r, "Document GET")
		assertContainsFailure(t, r, "HTTP 404")
	})

	t.Run("VisitStatusChecksExpectedStatus", func(t *testing.T) {
		rOK := runRecordedSession("status-404-ok", drv, srv, func(s *BrowserSession) {
			s.VisitStatus("/does-not-exist/", http.StatusNotFound)
		})
		assertNoFailures(t, rOK)

		rBad := runRecordedSession("status-404-mismatch", drv, srv, func(s *BrowserSession) {
			s.VisitStatus("/ok/", http.StatusNotFound)
		})
		assertContainsFailure(t, rBad, "HTTP status = 200, want 404")
	})

	t.Run("SubresourceFailuresRecorded", func(t *testing.T) {
		cases := []struct {
			name   string
			path   string
			substr string
			click  string
		}{
			{"MissingScript", "/missing-script/", "missing.js", ""},
			{"MissingCSS", "/missing-css/", "missing.css", ""},
			{"MissingImage", "/missing-img/", "missing.png", ""},
			{"MissingCSSBackground", "/missing-bg/", "missing-bg.png", ""},
			{"MissingFont", "/missing-font/", "missing.woff2", ""},
			{"BlockedExternalScript", "/blocked-script/", "blocked:inspector", ""},
			{"DynamicMissingImage", "/dynamic-missing-img/", "missing-dyn.png", "#btn"},
			{"EmptyImgSrc", "/empty-img-src/", "empty src/href attribute", ""},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				r := runRecordedSession(tc.name, drv, srv, func(s *BrowserSession) {
					s.Visit(tc.path)
					if tc.click != "" {
						s.Click(tc.click)
					}
				})
				assertContainsFailure(t, r, tc.substr)
			})
		}
	})

	t.Run("HandledFetch500Passes", func(t *testing.T) {
		r := runRecordedSession("fetch-500", drv, srv, func(s *BrowserSession) {
			s.Visit("/handled-fetch-500/")
			s.Click("#btn")
			s.WaitTextEquals("#status", "500")
		})
		assertNoFailures(t, r)
	})

	t.Run("ExpectHelpersMatchAndRequireOccurrence", func(t *testing.T) {
		rMatched := runRecordedSession("expect-matched", drv, srv, func(s *BrowserSession) {
			s.ExpectResourceError(regexp.MustCompile(`missing\.png.*HTTP 404`))
			s.Visit("/missing-img/")
		})
		assertNoFailures(t, rMatched)

		rMatchedConsole := runRecordedSession("expect-matched-console", drv, srv, func(s *BrowserSession) {
			s.ExpectConsoleError(regexp.MustCompile(`delayed console boom`))
			s.Visit("/async-console-error/")
			s.Click("#btn")
		})
		assertNoFailures(t, rMatchedConsole)

		rMatchedExc := runRecordedSession("expect-matched-exc", drv, srv, func(s *BrowserSession) {
			s.ExpectPageException(regexp.MustCompile(`post-click async boom`))
			s.Visit("/async-throw/")
			s.Click("#btn")
		})
		assertNoFailures(t, rMatchedExc)

		rUnmatchedRes := runRecordedSession("expect-unmatched-res", drv, srv, func(s *BrowserSession) {
			s.ExpectResourceError(regexp.MustCompile(`never-happens\.png`))
			s.Visit("/ok/")
		})
		assertContainsFailure(t, rUnmatchedRes, "expected resource load error matching")

		rUnmatchedConsole := runRecordedSession("expect-unmatched-console", drv, srv, func(s *BrowserSession) {
			s.ExpectConsoleError(regexp.MustCompile(`never-logged`))
			s.Visit("/ok/")
		})
		assertContainsFailure(t, rUnmatchedConsole, "expected console.error matching")

		rUnmatchedExc := runRecordedSession("expect-unmatched-exc", drv, srv, func(s *BrowserSession) {
			s.ExpectPageException(regexp.MustCompile(`never-thrown`))
			s.Visit("/ok/")
		})
		assertContainsFailure(t, rUnmatchedExc, "expected page JS exception matching")
	})

	t.Run("SetReducedMotionEmulatesMediaAndResetsOnTeardown", func(t *testing.T) {
		r1 := runRecordedSession("reduced-motion-on", drv, srv, func(s *BrowserSession) {
			s.SetReducedMotion(true)
			s.Visit("/ok/")
			var matches bool
			s.Eval(`window.matchMedia('(prefers-reduced-motion: reduce)').matches`, &matches)
			if !matches {
				s.t.Errorf("expected prefers-reduced-motion: reduce to match after SetReducedMotion(true)")
			}
			s.SetReducedMotion(false)
			s.Eval(`window.matchMedia('(prefers-reduced-motion: reduce)').matches`, &matches)
			if matches {
				s.t.Errorf("expected prefers-reduced-motion: reduce not to match after SetReducedMotion(false)")
			}
			s.SetReducedMotion(true)
		})
		assertNoFailures(t, r1)

		r2 := runRecordedSession("reduced-motion-reset", drv, srv, func(s *BrowserSession) {
			s.Visit("/ok/")
			var matches bool
			s.Eval(`window.matchMedia('(prefers-reduced-motion: reduce)').matches`, &matches)
			if matches {
				s.t.Errorf("expected prefers-reduced-motion to reset to false in next session")
			}
		})
		assertNoFailures(t, r2)
	})

	t.Run("ClickWaitVisibleAndWaitHiddenRejectShortcuts", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			sel    string
			substr string
		}{
			{"DisplayNone", "#btn-display", "hidden style"},
			{"VisibilityHidden", "#btn-visibility", "hidden style"},
			{"OpacityZero", "#btn-opacity", "hidden style"},
			{"ZeroHeight", "#btn-zero", "zero size"},
			{"CoveredByOverlay", "#btn-covered", "covered by div#cover"},
		} {
			t.Run("ClickFails/"+tc.name, func(t *testing.T) {
				r := runRecordedSession("click-fail-"+tc.name, drv, srv, func(s *BrowserSession) {
					s.timeout = 400 * time.Millisecond
					s.Visit("/visibility-and-click/")
					s.Click(tc.sel)
				})
				assertContainsFailure(t, r, tc.substr)
			})
		}

		t.Run("ClickSucceedsOnVisibleButtonWithChild", func(t *testing.T) {
			r := runRecordedSession("click-ok", drv, srv, func(s *BrowserSession) {
				s.Visit("/visibility-and-click/")
				s.Click("#btn-ok")
				s.WaitAttr("#btn-ok", "data-clicked", "1")
			})
			assertNoFailures(t, r)
		})

		t.Run("WaitVisibleFailsOnZeroHeightAndPassesOnVisible", func(t *testing.T) {
			rFail := runRecordedSession("wait-visible-zero", drv, srv, func(s *BrowserSession) {
				s.timeout = 400 * time.Millisecond
				s.Visit("/visibility-and-click/")
				s.WaitVisible("#btn-zero")
			})
			assertContainsFailure(t, rFail, "element hidden or missing")

			rOK := runRecordedSession("wait-visible-ok", drv, srv, func(s *BrowserSession) {
				s.Visit("/visibility-and-click/")
				s.WaitVisible("#vis")
			})
			assertNoFailures(t, rOK)
		})

		t.Run("WaitHiddenFailsWhenMissingAndPassesWhenHidden", func(t *testing.T) {
			rFail := runRecordedSession("wait-hidden-missing", drv, srv, func(s *BrowserSession) {
				s.timeout = 400 * time.Millisecond
				s.Visit("/visibility-and-click/")
				s.WaitHidden("#does-not-exist")
			})
			assertContainsFailure(t, rFail, "found=false")

			rOK := runRecordedSession("wait-hidden-ok", drv, srv, func(s *BrowserSession) {
				s.Visit("/visibility-and-click/")
				s.WaitHidden("#btn-display")
				s.WaitHidden("#btn-zero")
			})
			assertNoFailures(t, rOK)
		})
	})
}
