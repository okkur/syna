package testkit

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

const defaultWaitTimeout = 8 * time.Second

type testReporter interface {
	Helper()
	Name() string
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
	Cleanup(fn func())
}

// BrowserSession provides Cypress-style navigation, interaction, and auto-retrying
// assertions scoped to a single *testing.T test.
type BrowserSession struct {
	t                      testReporter
	drv                    *CDPDriver
	srv                    *LocalServer
	timeout                time.Duration
	scriptsDisabled        bool
	hasVisited             bool
	lastDocStatus          int
	expectedResourceErrors []*regexp.Regexp
	expectedConsoleErrors  []*regexp.Regexp
	expectedPageExceptions []*regexp.Regexp
}

// NewSession resets browser state (1280x900 viewport, scripts enabled, cleared errors)
// and registers a t.Cleanup assertion enforcing zero uncaught JS exceptions,
// zero console.error calls, and zero failed document/subresource loads.
func NewSession(t *testing.T, drv *CDPDriver, srv *LocalServer) *BrowserSession {
	t.Helper()
	return newSession(t, drv, srv)
}

func newSession(t testReporter, drv *CDPDriver, srv *LocalServer) *BrowserSession {
	t.Helper()

	if prev, ok := drv.AcquireSession(t.Name()); !ok {
		t.Fatalf("NewSession called in %q while session for %q is still active; isolate each browser session in its own t.Run subtest", t.Name(), prev)
	}
	if err := drv.Flush(); err != nil {
		drv.ReleaseSession(t.Name())
		t.Fatalf("flush CDP events before session: %v", err)
	}
	excs, errs, resErrs := drv.DrainErrors()
	if len(excs) > 0 || len(errs) > 0 || len(resErrs) > 0 {
		drv.ReleaseSession(t.Name())
		t.Fatalf("unclaimed browser errors from prior activity: exceptions=%v consoleErrors=%v resourceErrors=%v", excs, errs, formatResourceErrors(resErrs))
	}

	s := &BrowserSession{
		t:       t,
		drv:     drv,
		srv:     srv,
		timeout: defaultWaitTimeout,
	}
	t.Cleanup(s.teardown)

	srv.ClearPosts()
	if _, err := drv.SendCmd("Emulation.setScriptExecutionDisabled", map[string]any{"value": false}); err != nil {
		t.Fatalf("enable scripts: %v", err)
	}
	_, _ = drv.SendCmd("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
	_, _ = drv.SendCmd("Network.clearBrowserCookies", nil)
	if origin := srv.BaseURL(); origin != "" && !strings.HasPrefix(origin, "about:") {
		_, _ = drv.SendCmd("Storage.clearDataForOrigin", map[string]any{
			"origin":       origin,
			"storageTypes": "local_storage,session_storage,indexeddb,cache_storage",
		})
	}
	s.SetViewport(1280, 900)
	return s
}

func (s *BrowserSession) teardown() {
	s.t.Helper()
	defer s.drv.ReleaseSession(s.t.Name())

	_, _ = s.drv.SendCmd("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
	needLeavePage := s.hasVisited
	if !needLeavePage {
		_ = s.drv.Flush()
		needLeavePage = s.drv.ActiveLoaderID() != ""
	}
	if needLeavePage {
		s.settlePageBestEffort()
		if !s.scriptsDisabled {
			// Trigger a renderer-initiated navigation to about:blank first so beforeunload
			// handlers run inside the currently attached execution context (Chrome for Testing
			// skips or detaches beforeunload on browser-initiated Page.navigate to about:blank).
			_, _ = s.drv.EvalRaw("if (location.href !== 'about:blank') window.location.replace('about:blank')")
			s.waitAboutBlank(2 * time.Second)
		}
		if _, err := s.drv.SendCmd("Page.navigate", map[string]any{"url": "about:blank"}); err == nil {
			s.waitAboutBlank(2 * time.Second)
		}
	}

	if err := s.drv.Flush(); err != nil {
		s.t.Errorf("flush CDP events: %v", err)
	}
	excs, errs, resErrs := s.drv.DrainErrors()

	unexpectedExcs, unmatchedExcs := filterExpected(excs, s.expectedPageExceptions)
	unexpectedErrs, unmatchedErrs := filterExpected(errs, s.expectedConsoleErrors)
	unexpectedRes, unmatchedRes := filterExpected(formatResourceErrors(resErrs), s.expectedResourceErrors)

	if len(unexpectedExcs) > 0 {
		s.t.Errorf("uncaught page JS exceptions: %v", unexpectedExcs)
	}
	if len(unexpectedErrs) > 0 {
		s.t.Errorf("unexpected console.error logs: %v", unexpectedErrs)
	}
	if len(unexpectedRes) > 0 {
		s.t.Errorf("failed resource loads: %v", unexpectedRes)
	}
	for _, re := range unmatchedExcs {
		s.t.Errorf("expected page JS exception matching %q, but none occurred", re.String())
	}
	for _, re := range unmatchedErrs {
		s.t.Errorf("expected console.error matching %q, but none occurred", re.String())
	}
	for _, re := range unmatchedRes {
		s.t.Errorf("expected resource load error matching %q, but none occurred", re.String())
	}
}

func (s *BrowserSession) waitAboutBlank(timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var done bool
		if ok, _ := s.evalPolling("location.href === 'about:blank' && document.readyState === 'complete'", &done); ok && done {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func filterExpected(items []string, patterns []*regexp.Regexp) (unexpected []string, unmatched []*regexp.Regexp) {
	matched := make([]bool, len(patterns))
	for _, item := range items {
		isExpected := false
		for i, re := range patterns {
			if re.MatchString(item) {
				matched[i] = true
				isExpected = true
			}
		}
		if !isExpected {
			unexpected = append(unexpected, item)
		}
	}
	for i, re := range patterns {
		if !matched[i] {
			unmatched = append(unmatched, re)
		}
	}
	return unexpected, unmatched
}

func formatResourceErrors(errs []ResourceError) []string {
	if len(errs) == 0 {
		return nil
	}
	out := make([]string, len(errs))
	for i, e := range errs {
		out[i] = e.String()
	}
	return out
}

// ExpectResourceError allows a resource load failure matching re during this session
// and fails at teardown if no matching failure occurred.
func (s *BrowserSession) ExpectResourceError(re *regexp.Regexp) {
	s.t.Helper()
	if re != nil {
		s.expectedResourceErrors = append(s.expectedResourceErrors, re)
	}
}

// ExpectConsoleError allows a console.error log matching re during this session
// and fails at teardown if no matching log occurred.
func (s *BrowserSession) ExpectConsoleError(re *regexp.Regexp) {
	s.t.Helper()
	if re != nil {
		s.expectedConsoleErrors = append(s.expectedConsoleErrors, re)
	}
}

// ExpectPageException allows an uncaught page JS exception matching re during this session
// and fails at teardown if no matching exception occurred.
func (s *BrowserSession) ExpectPageException(re *regexp.Regexp) {
	s.t.Helper()
	if re != nil {
		s.expectedPageExceptions = append(s.expectedPageExceptions, re)
	}
}

func (s *BrowserSession) requireVisited() {
	s.t.Helper()
	if !s.hasVisited {
		s.t.Fatalf("browser command called before Visit")
	}
}

func (s *BrowserSession) settlePageBestEffort() {
	if !s.scriptsDisabled {
		_, _ = s.drv.EvalRaw("new Promise(r => setTimeout(r, 25))")
	}
	s.checkEmptyResourceAttrsBestEffort()

	loaderID := s.drv.ActiveLoaderID()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := s.drv.Flush(); err != nil {
			break
		}
		if s.drv.InFlightMonitoredCount(loaderID) == 0 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
}

func (s *BrowserSession) checkEmptyResourceAttrsBestEffort() {
	const js = `(() => {
		const bad = [];
		for (const el of document.querySelectorAll('img[src=""], script[src=""], link[rel="stylesheet"][href=""]')) {
			const tag = el.tagName.toLowerCase();
			let typ = 'Other';
			if (tag === 'img') typ = 'Image';
			else if (tag === 'script') typ = 'Script';
			else if (tag === 'link') typ = 'Stylesheet';
			bad.push({ type: typ, html: el.outerHTML.slice(0, 120) });
		}
		return { url: location.href, bad };
	})()`
	var res struct {
		URL string `json:"url"`
		Bad []struct {
			Type string `json:"type"`
			HTML string `json:"html"`
		} `json:"bad"`
	}
	if ok, _ := s.evalPolling(js, &res); !ok {
		return
	}
	loaderID := s.drv.ActiveLoaderID()
	for _, b := range res.Bad {
		s.drv.RecordResourceError(ResourceError{
			LoaderID:     loaderID,
			ResourceType: b.Type,
			Method:       "DOM",
			URL:          res.URL,
			ErrorText:    "empty src/href attribute: " + b.HTML,
		})
	}
}

// BaseURL returns the local server base URL without a trailing slash.
func (s *BrowserSession) BaseURL() string {
	return s.srv.BaseURL()
}

// SetViewport resizes the emulated browser viewport.
func (s *BrowserSession) SetViewport(width, height int) {
	s.t.Helper()
	if _, err := s.drv.SendCmd("Emulation.setDeviceMetricsOverride", map[string]any{
		"width":             width,
		"height":            height,
		"deviceScaleFactor": 1,
		"mobile":            false,
	}); err != nil {
		s.t.Fatalf("set viewport %dx%d: %v", width, height, err)
	}
}

// TriggerResize dispatches a window resize event.
func (s *BrowserSession) TriggerResize() {
	s.t.Helper()
	s.requireVisited()
	s.Eval("window.dispatchEvent(new Event('resize'))", nil)
}

// ScrollTo scrolls the window to (x, y) and dispatches scroll events on window and document.
func (s *BrowserSession) ScrollTo(x, y int) {
	s.t.Helper()
	s.requireVisited()
	s.Eval(fmt.Sprintf("window.scrollTo(%d, %d); window.dispatchEvent(new Event('scroll')); document.dispatchEvent(new Event('scroll'));", x, y), nil)
}

// Eval evaluates expr in the current page and unmarshals the JSON result into out (if non-nil).
func (s *BrowserSession) Eval(expr string, out any) {
	s.t.Helper()
	s.requireVisited()
	raw, err := s.drv.EvalRaw(expr)
	if err != nil {
		s.t.Fatalf("eval failed: %v\nexpression:\n%s", err, expr)
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			s.t.Fatalf("unmarshal eval result %s into %T: %v", string(raw), out, err)
		}
	}
}

func isTransientNavError(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "Execution context was destroyed") ||
		strings.Contains(msg, "Cannot find context") ||
		strings.Contains(msg, "Inspected target navigated or closed")
}

func (s *BrowserSession) evalPolling(expr string, out any) (bool, string) {
	raw, err := s.drv.EvalRaw(expr)
	if err != nil {
		if isTransientNavError(err) {
			return false, "navigation in progress"
		}
		return false, err.Error()
	}
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			return false, fmt.Sprintf("unmarshal %s: %v", string(raw), err)
		}
	}
	return true, ""
}

// WaitUntil polls fn every 25ms until it returns true or timeout expires.
func (s *BrowserSession) WaitUntil(desc string, timeout time.Duration, fn func() (bool, string)) {
	s.t.Helper()
	if timeout <= 0 {
		timeout = s.timeout
	}
	deadline := time.Now().Add(timeout)
	var lastDetail string
	for {
		ok, detail := fn()
		if ok {
			return
		}
		lastDetail = detail
		if time.Now().After(deadline) {
			flushErr := s.drv.Flush()
			excs, errs, resErrs := s.drv.AllErrors()
			var extra []string
			if flushErr != nil {
				extra = append(extra, fmt.Sprintf("flushErr=%v", flushErr))
			}
			if len(excs) > 0 {
				extra = append(extra, fmt.Sprintf("exceptions=%v", excs))
			}
			if len(errs) > 0 {
				extra = append(extra, fmt.Sprintf("consoleErrors=%v", errs))
			}
			if len(resErrs) > 0 {
				extra = append(extra, fmt.Sprintf("resourceErrors=%v", formatResourceErrors(resErrs)))
			}
			if len(extra) > 0 {
				s.t.Fatalf("timed out waiting for %s (last: %s; %s)", desc, lastDetail, strings.Join(extra, ", "))
			}
			s.t.Fatalf("timed out waiting for %s (last: %s)", desc, lastDetail)
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// SetScriptExecutionDisabled toggles JavaScript execution in the emulated page.
func (s *BrowserSession) SetScriptExecutionDisabled(disabled bool) {
	s.t.Helper()
	if _, err := s.drv.SendCmd("Emulation.setScriptExecutionDisabled", map[string]any{"value": disabled}); err != nil {
		s.t.Fatalf("set script execution disabled=%v: %v", disabled, err)
	}
	s.scriptsDisabled = disabled
}

// SetReducedMotion toggles CSS/JS prefers-reduced-motion media emulation via CDP.
// The session teardown automatically resets emulated media features.
func (s *BrowserSession) SetReducedMotion(enabled bool) {
	s.t.Helper()
	features := []map[string]string{}
	if enabled {
		features = append(features, map[string]string{"name": "prefers-reduced-motion", "value": "reduce"})
	}
	if _, err := s.drv.SendCmd("Emulation.setEmulatedMedia", map[string]any{"features": features}); err != nil {
		s.t.Fatalf("set prefers-reduced-motion=%v: %v", enabled, err)
	}
}

// Visit navigates to path on the local server, asserts HTTP 200,
// and waits for document load, subresource settlement, and initial micro/macrotasks.
func (s *BrowserSession) Visit(path string) {
	s.t.Helper()
	s.VisitStatus(path, http.StatusOK)
}

// VisitStatus navigates to path on the local server, asserts the main document HTTP status
// equals expectedStatus, and waits for document load and subresource settlement.
func (s *BrowserSession) VisitStatus(path string, expectedStatus int) {
	s.t.Helper()
	s.visitURLStatus(path, s.srv.URL(path), expectedStatus)
}

// VisitURL navigates to an arbitrary URL (such as a local proxy server), asserts HTTP 200,
// and waits for document load, subresource settlement, and initial micro/macrotasks.
func (s *BrowserSession) VisitURL(rawURL string) {
	s.t.Helper()
	s.VisitURLStatus(rawURL, http.StatusOK)
}

// VisitURLStatus navigates to an arbitrary URL, asserts the main document HTTP status
// equals expectedStatus, and waits for document load and subresource settlement.
func (s *BrowserSession) VisitURLStatus(rawURL string, expectedStatus int) {
	s.t.Helper()
	s.visitURLStatus(rawURL, rawURL, expectedStatus)
}

func (s *BrowserSession) visitURLStatus(label, url string, expectedStatus int) {
	s.t.Helper()
	if s.hasVisited {
		s.settlePageBestEffort()
	}

	navBytes, err := s.drv.SendCmd("Page.navigate", map[string]any{"url": url})
	if err != nil {
		s.t.Fatalf("navigate to %s: %v", url, err)
	}
	var nav struct {
		FrameID   string `json:"frameId"`
		LoaderID  string `json:"loaderId"`
		ErrorText string `json:"errorText"`
	}
	if err := json.Unmarshal(navBytes, &nav); err != nil {
		s.t.Fatalf("decode Page.navigate for %s: %v", url, err)
	}
	if nav.ErrorText != "" {
		s.t.Fatalf("visit %s (%s): navigation failed: %s", label, url, nav.ErrorText)
	}

	prevVisited := s.hasVisited
	s.hasVisited = true

	if nav.LoaderID != "" {
		var gotStatus int
		s.WaitUntil("HTTP response status for "+label, s.timeout, func() (bool, string) {
			if err := s.drv.Flush(); err != nil {
				return false, fmt.Sprintf("flush error: %v", err)
			}
			st, ok := s.drv.DocStatus(nav.LoaderID)
			if !ok {
				return false, "waiting for document response"
			}
			gotStatus = st
			return true, ""
		})
		if gotStatus != expectedStatus {
			s.t.Fatalf("visit %s (%s): HTTP status = %d, want %d", label, url, gotStatus, expectedStatus)
		}
		if expectedStatus >= 400 {
			s.drv.ExemptDocumentLoader(nav.LoaderID)
		}
	} else if !prevVisited || s.lastDocStatus != expectedStatus {
		s.t.Fatalf("visit %s (%s): same-document navigation without prior status %d", label, url, expectedStatus)
	}

	s.WaitUntil("document.readyState === complete and subresources settled for "+label, s.timeout, func() (bool, string) {
		var ready string
		if ok, detail := s.evalPolling("document.readyState", &ready); !ok {
			return false, detail
		}
		if ready != "complete" {
			return false, fmt.Sprintf("readyState=%q", ready)
		}
		if inFlight := s.drv.InFlightMonitoredCount(nav.LoaderID); inFlight > 0 {
			return false, fmt.Sprintf("%d subresource(s) still in flight", inFlight)
		}
		return true, ""
	})

	s.hasVisited = true
	s.lastDocStatus = expectedStatus
	if !s.scriptsDisabled {
		s.Eval("new Promise(r => setTimeout(r, 0))", nil)
	}
	s.checkEmptyResourceAttrsBestEffort()
}

// WaitForResource waits until a PerformanceResourceTiming entry matching fileSubstr and optional initiatorType exists.
func (s *BrowserSession) WaitForResource(fileSubstr, initiatorType string, timeout time.Duration) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const nameSub = %s;
		const typeFilter = %s;
		const entry = performance.getEntriesByType('resource')
			.filter(e => !typeFilter || e.initiatorType === typeFilter)
			.find(e => e.name.includes(nameSub));
		return Boolean(entry);
	})()`, jsQuote(fileSubstr), jsQuote(initiatorType))
	s.WaitUntil(fmt.Sprintf("resource %q (type=%q)", fileSubstr, initiatorType), timeout, func() (bool, string) {
		var found bool
		if ok, detail := s.evalPolling(js, &found); !ok {
			return false, detail
		}
		return found, "resource not loaded yet"
	})
}

// Click waits until selector is visible, scrolled into the viewport, and passes hit-testing, then clicks it.
func (s *BrowserSession) Click(selector string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return { ok: false, reason: 'not found' };
		const style = getComputedStyle(el);
		if (style.display === 'none' || style.visibility === 'hidden' || style.opacity === '0') {
			return { ok: false, reason: 'hidden style' };
		}
		if (typeof el.scrollIntoView === 'function') {
			el.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' });
		}
		const rect = el.getBoundingClientRect();
		if (rect.width <= 0 || rect.height <= 0) {
			return { ok: false, reason: 'zero size' };
		}
		const left = Math.max(0, rect.left);
		const right = Math.min(window.innerWidth, rect.right);
		const top = Math.max(0, rect.top);
		const bottom = Math.min(window.innerHeight, rect.bottom);
		if (right <= left || bottom <= top) {
			return { ok: false, reason: 'outside viewport' };
		}
		const cx = (left + right) / 2;
		const cy = (top + bottom) / 2;
		const hit = document.elementFromPoint(cx, cy);
		if (!hit || (el !== hit && !el.contains(hit))) {
			return { ok: false, reason: 'covered by ' + (hit ? hit.tagName.toLowerCase() + (hit.id ? '#' + hit.id : '') : 'null') };
		}
		el.click();
		return { ok: true, reason: '' };
	})()`, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("click %q", selector), s.timeout, func() (bool, string) {
		var res struct {
			OK     bool   `json:"ok"`
			Reason string `json:"reason"`
		}
		if ok, detail := s.evalPolling(js, &res); !ok {
			return false, detail
		}
		return res.OK, res.Reason
	})
}

// ClickTopLeft dispatches a real CDP mouse click near the top-left corner of selector's bounding box.
func (s *BrowserSession) ClickTopLeft(selector string) {
	s.t.Helper()
	s.requireVisited()
	s.WaitVisible(selector)
	var pt struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (typeof el.scrollIntoView === 'function') {
			el.scrollIntoView({ block: 'center', inline: 'center', behavior: 'instant' });
		}
		const r = el.getBoundingClientRect();
		return { x: r.left + 2, y: r.top + 2 };
	})()`, jsQuote(selector))
	s.Eval(js, &pt)

	for _, eventType := range []string{"mousePressed", "mouseReleased"} {
		if _, err := s.drv.SendCmd("Input.dispatchMouseEvent", map[string]any{
			"type":       eventType,
			"x":          pt.X,
			"y":          pt.Y,
			"button":     "left",
			"clickCount": 1,
		}); err != nil {
			s.t.Fatalf("ClickTopLeft %q (%s): %v", selector, eventType, err)
		}
	}
}

// Focus focuses the element matching selector.
func (s *BrowserSession) Focus(selector string) {
	s.t.Helper()
	s.requireVisited()
	s.WaitCountGreaterThan(selector, 0)
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return false;
		el.focus();
		return true;
	})()`, jsQuote(selector))
	var ok bool
	s.Eval(js, &ok)
	if !ok {
		s.t.Fatalf("focus %q: element not found", selector)
	}
}

// Blur blurs the element matching selector.
func (s *BrowserSession) Blur(selector string) {
	s.t.Helper()
	s.requireVisited()
	s.WaitCountGreaterThan(selector, 0)
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return false;
		el.blur();
		return true;
	})()`, jsQuote(selector))
	var ok bool
	s.Eval(js, &ok)
	if !ok {
		s.t.Fatalf("blur %q: element not found", selector)
	}
}

// Type focuses selector and inserts text using CDP Input.insertText so native input events fire.
func (s *BrowserSession) Type(selector, text string) {
	s.t.Helper()
	s.requireVisited()
	s.Focus(selector)
	if _, err := s.drv.SendCmd("Input.insertText", map[string]any{"text": text}); err != nil {
		s.t.Fatalf("type into %q: %v", selector, err)
	}
}

// Clear focuses selector, empties its value, and dispatches bubbling input and change events.
// PressKey dispatches a CDP keyboard press (rawKeyDown + keyUp) for the named key.
func (s *BrowserSession) PressKey(key string, shift bool) {
	s.t.Helper()
	code := key
	vk := 0
	text := ""
	switch key {
	case "Tab":
		code = "Tab"
		vk = 9
	case "Enter":
		code = "Enter"
		vk = 13
		text = "\r"
	case "Escape":
		code = "Escape"
		vk = 27
	case " ":
		code = "Space"
		vk = 32
		text = " "
	case "ArrowLeft":
		code = "ArrowLeft"
		vk = 37
	case "ArrowRight":
		code = "ArrowRight"
		vk = 39
	}
	modifiers := 0
	if shift {
		modifiers = 8
	}
	down := map[string]any{
		"type":                  "keyDown",
		"key":                   key,
		"code":                  code,
		"windowsVirtualKeyCode": vk,
		"nativeVirtualKeyCode":  vk,
		"modifiers":             modifiers,
	}
	if text != "" && !shift {
		down["text"] = text
	}
	if _, err := s.drv.SendCmd("Input.dispatchKeyEvent", down); err != nil {
		s.t.Fatalf("PressKey(%q) down: %v", key, err)
	}
	up := map[string]any{
		"type":                  "keyUp",
		"key":                   key,
		"code":                  code,
		"windowsVirtualKeyCode": vk,
		"nativeVirtualKeyCode":  vk,
		"modifiers":             modifiers,
	}
	if _, err := s.drv.SendCmd("Input.dispatchKeyEvent", up); err != nil {
		s.t.Fatalf("PressKey(%q) up: %v", key, err)
	}
}

func (s *BrowserSession) Clear(selector string) {
	s.t.Helper()
	s.requireVisited()
	s.Focus(selector)
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return false;
		el.value = '';
		el.dispatchEvent(new Event('input', { bubbles: true }));
		el.dispatchEvent(new Event('change', { bubbles: true }));
		return true;
	})()`, jsQuote(selector))
	var ok bool
	s.Eval(js, &ok)
	if !ok {
		s.t.Fatalf("clear %q: element not found", selector)
	}
}

// WaitCount waits until document.querySelectorAll(selector).length == expected.
func (s *BrowserSession) WaitCount(selector string, expected int) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf("document.querySelectorAll(%s).length", jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("count(%q) == %d", selector, expected), s.timeout, func() (bool, string) {
		var n int
		if ok, detail := s.evalPolling(js, &n); !ok {
			return false, detail
		}
		return n == expected, fmt.Sprintf("count=%d", n)
	})
}

// WaitCountGreaterThan waits until document.querySelectorAll(selector).length > min.
func (s *BrowserSession) WaitCountGreaterThan(selector string, min int) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf("document.querySelectorAll(%s).length", jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("count(%q) > %d", selector, min), s.timeout, func() (bool, string) {
		var n int
		if ok, detail := s.evalPolling(js, &n); !ok {
			return false, detail
		}
		return n > min, fmt.Sprintf("count=%d", n)
	})
}

const isVisibleHelperJS = `((sel) => {
	const el = document.querySelector(sel);
	if (!el) return false;
	const style = getComputedStyle(el);
	if (style.display === 'none' || style.visibility === 'hidden' || style.opacity === '0') return false;
	const rect = el.getBoundingClientRect();
	return rect.width > 0 && rect.height > 0;
})`

// WaitVisible waits until selector is visible in the viewport layout.
func (s *BrowserSession) WaitVisible(selector string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf("(%s)(%s)", isVisibleHelperJS, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q to be visible", selector), s.timeout, func() (bool, string) {
		var vis bool
		if ok, detail := s.evalPolling(js, &vis); !ok {
			return false, detail
		}
		return vis, "element hidden or missing"
	})
}

// WaitHidden waits until selector exists in the DOM and is hidden.
func (s *BrowserSession) WaitHidden(selector string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return { found: false, visible: false };
		const visible = (%s)(%s);
		return { found: true, visible };
	})()`, jsQuote(selector), isVisibleHelperJS, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q to be hidden", selector), s.timeout, func() (bool, string) {
		var st struct {
			Found   bool `json:"found"`
			Visible bool `json:"visible"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && !st.Visible, fmt.Sprintf("found=%v visible=%v", st.Found, st.Visible)
	})
}

// WaitHasClass waits until selector has CSS class cls.
func (s *BrowserSession) WaitHasClass(selector, cls string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), has: Boolean(el && el.classList.contains(%s)), classes: el ? el.className : '' };
	})()`, jsQuote(selector), jsQuote(cls))
	s.WaitUntil(fmt.Sprintf("%q to have class %q", selector, cls), s.timeout, func() (bool, string) {
		var st struct {
			Found   bool   `json:"found"`
			Has     bool   `json:"has"`
			Classes string `json:"classes"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Has, fmt.Sprintf("found=%v classes=%q", st.Found, st.Classes)
	})
}

// WaitNotHasClass waits until selector exists and does not have CSS class cls.
func (s *BrowserSession) WaitNotHasClass(selector, cls string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), has: Boolean(el && el.classList.contains(%s)), classes: el ? el.className : '' };
	})()`, jsQuote(selector), jsQuote(cls))
	s.WaitUntil(fmt.Sprintf("%q not to have class %q", selector, cls), s.timeout, func() (bool, string) {
		var st struct {
			Found   bool   `json:"found"`
			Has     bool   `json:"has"`
			Classes string `json:"classes"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && !st.Has, fmt.Sprintf("found=%v classes=%q", st.Found, st.Classes)
	})
}

// WaitTextContains waits until selector's textContent contains substr.
func (s *BrowserSession) WaitTextContains(selector, substr string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), text: el ? (el.textContent || '') : '' };
	})()`, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q text to contain %q", selector, substr), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Text  string `json:"text"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && strings.Contains(st.Text, substr), fmt.Sprintf("found=%v text=%q", st.Found, st.Text)
	})
}

// WaitTextEquals waits until selector's trimmed textContent equals exact.
func (s *BrowserSession) WaitTextEquals(selector, exact string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), text: el ? (el.textContent || '').trim() : '' };
	})()`, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q text to equal %q", selector, exact), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Text  string `json:"text"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Text == exact, fmt.Sprintf("found=%v text=%q", st.Found, st.Text)
	})
}

// WaitTextNotContains waits until selector exists and its textContent does not contain substr.
func (s *BrowserSession) WaitTextNotContains(selector, substr string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), text: el ? (el.textContent || '') : '' };
	})()`, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q text not to contain %q", selector, substr), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Text  string `json:"text"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && !strings.Contains(st.Text, substr), fmt.Sprintf("found=%v contains %q", st.Found, substr)
	})
}

// WaitAttr waits until selector's attribute attr equals expected.
func (s *BrowserSession) WaitAttr(selector, attr, expected string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return { found: false, has: false, val: '' };
		return { found: true, has: el.hasAttribute(%s), val: el.getAttribute(%s) || '' };
	})()`, jsQuote(selector), jsQuote(attr), jsQuote(attr))
	s.WaitUntil(fmt.Sprintf("%q attr %q == %q", selector, attr, expected), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Has   bool   `json:"has"`
			Val   string `json:"val"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Has && st.Val == expected, fmt.Sprintf("found=%v has=%v val=%q", st.Found, st.Has, st.Val)
	})
}

// WaitAttrContains waits until selector's attribute attr contains substr.
func (s *BrowserSession) WaitAttrContains(selector, attr, substr string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return { found: false, has: false, val: '' };
		return { found: true, has: el.hasAttribute(%s), val: el.getAttribute(%s) || '' };
	})()`, jsQuote(selector), jsQuote(attr), jsQuote(attr))
	s.WaitUntil(fmt.Sprintf("%q attr %q to contain %q", selector, attr, substr), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Has   bool   `json:"has"`
			Val   string `json:"val"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Has && strings.Contains(st.Val, substr), fmt.Sprintf("found=%v has=%v val=%q", st.Found, st.Has, st.Val)
	})
}

// WaitAttrMatches waits until selector's attribute attr matches re.
func (s *BrowserSession) WaitAttrMatches(selector, attr string, re *regexp.Regexp) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return { found: false, has: false, val: '' };
		return { found: true, has: el.hasAttribute(%s), val: el.getAttribute(%s) || '' };
	})()`, jsQuote(selector), jsQuote(attr), jsQuote(attr))
	s.WaitUntil(fmt.Sprintf("%q attr %q to match %q", selector, attr, re.String()), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Has   bool   `json:"has"`
			Val   string `json:"val"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Has && re.MatchString(st.Val), fmt.Sprintf("found=%v has=%v val=%q", st.Found, st.Has, st.Val)
	})
}

// WaitAttrNotEmpty waits until selector has non-empty attribute attr.
func (s *BrowserSession) WaitAttrNotEmpty(selector, attr string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return { found: false, val: '' };
		return { found: true, val: el.getAttribute(%s) || '' };
	})()`, jsQuote(selector), jsQuote(attr))
	s.WaitUntil(fmt.Sprintf("%q attr %q to be non-empty", selector, attr), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Val   string `json:"val"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Val != "", fmt.Sprintf("found=%v val=%q", st.Found, st.Val)
	})
}

// WaitValue waits until input/textarea selector's .value equals expected.
func (s *BrowserSession) WaitValue(selector, expected string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), val: el ? (el.value || '') : '' };
	})()`, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q value == %q", selector, expected), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Val   string `json:"val"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Val == expected, fmt.Sprintf("found=%v val=%q", st.Found, st.Val)
	})
}

// WaitFocused waits until document.activeElement matches selector.
func (s *BrowserSession) WaitFocused(selector string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return {
			found: Boolean(el),
			focused: Boolean(el && document.activeElement === el),
			activeTag: document.activeElement ? document.activeElement.tagName : 'none',
			activeName: document.activeElement ? (document.activeElement.getAttribute('name') || '') : ''
		};
	})()`, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q to be focused", selector), s.timeout, func() (bool, string) {
		var st struct {
			Found      bool   `json:"found"`
			Focused    bool   `json:"focused"`
			ActiveTag  string `json:"activeTag"`
			ActiveName string `json:"activeName"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Focused, fmt.Sprintf("found=%v active=%s[name=%s]", st.Found, st.ActiveTag, st.ActiveName)
	})
}

// WaitDisabled waits until selector's disabled property equals expected.
func (s *BrowserSession) WaitDisabled(selector string, expected bool) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), disabled: Boolean(el && el.disabled) };
	})()`, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q disabled == %v", selector, expected), s.timeout, func() (bool, string) {
		var st struct {
			Found    bool `json:"found"`
			Disabled bool `json:"disabled"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Disabled == expected, fmt.Sprintf("found=%v disabled=%v", st.Found, st.Disabled)
	})
}

// WaitCSS waits until getComputedStyle(el).getPropertyValue(prop) equals expected.
func (s *BrowserSession) WaitCSS(selector, prop, expected string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), val: el ? getComputedStyle(el).getPropertyValue(%s).trim() : '' };
	})()`, jsQuote(selector), jsQuote(prop))
	s.WaitUntil(fmt.Sprintf("%q CSS %s == %q", selector, prop, expected), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Val   string `json:"val"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Val == expected, fmt.Sprintf("found=%v val=%q", st.Found, st.Val)
	})
}

// WaitNotCSS waits until getComputedStyle(el).getPropertyValue(prop) does not equal forbidden.
func (s *BrowserSession) WaitNotCSS(selector, prop, forbidden string) {
	s.t.Helper()
	s.requireVisited()
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		return { found: Boolean(el), val: el ? getComputedStyle(el).getPropertyValue(%s).trim() : '' };
	})()`, jsQuote(selector), jsQuote(prop))
	s.WaitUntil(fmt.Sprintf("%q CSS %s != %q", selector, prop, forbidden), s.timeout, func() (bool, string) {
		var st struct {
			Found bool   `json:"found"`
			Val   string `json:"val"`
		}
		if ok, detail := s.evalPolling(js, &st); !ok {
			return false, detail
		}
		return st.Found && st.Val != forbidden, fmt.Sprintf("found=%v val=%q", st.Found, st.Val)
	})
}

func jsQuote(v string) string {
	b, _ := json.Marshal(v)
	return string(b)
}
