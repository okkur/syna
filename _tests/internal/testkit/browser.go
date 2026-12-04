package testkit

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

const defaultWaitTimeout = 8 * time.Second

// BrowserSession provides Cypress-style navigation, interaction, and auto-retrying
// assertions scoped to a single *testing.T test.
type BrowserSession struct {
	t               *testing.T
	drv             *CDPDriver
	srv             *LocalServer
	timeout         time.Duration
	scriptsDisabled bool
}

// NewSession resets browser state (1280x900 viewport, scripts enabled, cleared errors)
// and registers a t.Cleanup assertion enforcing zero uncaught JS exceptions and zero console.error calls.
func NewSession(t *testing.T, drv *CDPDriver, srv *LocalServer) *BrowserSession {
	t.Helper()
	srv.ClearPosts()
	if _, err := drv.SendCmd("Emulation.setScriptExecutionDisabled", map[string]any{"value": false}); err != nil {
		t.Fatalf("enable scripts: %v", err)
	}
	s := &BrowserSession{
		t:       t,
		drv:     drv,
		srv:     srv,
		timeout: defaultWaitTimeout,
	}
	s.SetViewport(1280, 900)
	drv.ClearErrors()

	t.Cleanup(func() {
		excs, errs := drv.Errors()
		if len(excs) > 0 {
			t.Errorf("uncaught page JS exceptions: %v", excs)
		}
		if len(errs) > 0 {
			t.Errorf("unexpected console.error logs: %v", errs)
		}
	})
	return s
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
	s.Eval("window.dispatchEvent(new Event('resize'))", nil)
}

// ScrollTo scrolls the window to (x, y) and dispatches scroll events on window and document.
func (s *BrowserSession) ScrollTo(x, y int) {
	s.t.Helper()
	s.Eval(fmt.Sprintf("window.scrollTo(%d, %d); window.dispatchEvent(new Event('scroll')); document.dispatchEvent(new Event('scroll'));", x, y), nil)
}

// Eval evaluates expr in the current page and unmarshals the JSON result into out (if non-nil).
func (s *BrowserSession) Eval(expr string, out any) {
	s.t.Helper()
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

// Visit navigates to path on the local server and waits for document load and initial micro/macrotasks.
func (s *BrowserSession) Visit(path string) {
	s.t.Helper()
	url := s.srv.URL(path)
	if _, err := s.drv.SendCmd("Page.navigate", map[string]any{"url": url}); err != nil {
		s.t.Fatalf("navigate to %s: %v", url, err)
	}
	s.WaitUntil("document.readyState === complete for "+path, s.timeout, func() (bool, string) {
		var ready string
		if ok, detail := s.evalPolling("document.readyState", &ready); !ok {
			return false, detail
		}
		return ready == "complete", fmt.Sprintf("readyState=%q", ready)
	})
	if !s.scriptsDisabled {
		s.Eval("new Promise(r => setTimeout(r, 0))", nil)
	}
}

// WaitForResource waits until a PerformanceResourceTiming entry matching fileSubstr and optional initiatorType exists.
func (s *BrowserSession) WaitForResource(fileSubstr, initiatorType string, timeout time.Duration) {
	s.t.Helper()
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

// Click waits for selector to exist, scrolls it into view, and clicks it.
func (s *BrowserSession) Click(selector string) {
	s.t.Helper()
	s.WaitCountGreaterThan(selector, 0)
	js := fmt.Sprintf(`(() => {
		const el = document.querySelector(%s);
		if (!el) return false;
		if (typeof el.scrollIntoView === 'function') {
			el.scrollIntoView({ block: 'center', behavior: 'instant' });
		}
		el.click();
		return true;
	})()`, jsQuote(selector))
	var clicked bool
	s.Eval(js, &clicked)
	if !clicked {
		s.t.Fatalf("click %q: element disappeared", selector)
	}
}

// ClickTopLeft dispatches a real CDP mouse click near the top-left corner of selector's bounding box.
func (s *BrowserSession) ClickTopLeft(selector string) {
	s.t.Helper()
	s.WaitVisible(selector)
	var pt struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	js := fmt.Sprintf(`(() => {
		const r = document.querySelector(%s).getBoundingClientRect();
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
	s.Focus(selector)
	if _, err := s.drv.SendCmd("Input.insertText", map[string]any{"text": text}); err != nil {
		s.t.Fatalf("type into %q: %v", selector, err)
	}
}

// Clear focuses selector, empties its value, and dispatches bubbling input and change events.
func (s *BrowserSession) Clear(selector string) {
	s.t.Helper()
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
	return el.offsetWidth > 0 || el.offsetHeight > 0 || el.getClientRects().length > 0;
})`

// WaitVisible waits until selector is visible in the viewport layout.
func (s *BrowserSession) WaitVisible(selector string) {
	s.t.Helper()
	js := fmt.Sprintf("(%s)(%s)", isVisibleHelperJS, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q to be visible", selector), s.timeout, func() (bool, string) {
		var vis bool
		if ok, detail := s.evalPolling(js, &vis); !ok {
			return false, detail
		}
		return vis, "element hidden or missing"
	})
}

// WaitHidden waits until selector is hidden (or absent).
func (s *BrowserSession) WaitHidden(selector string) {
	s.t.Helper()
	js := fmt.Sprintf("!(%s)(%s)", isVisibleHelperJS, jsQuote(selector))
	s.WaitUntil(fmt.Sprintf("%q to be hidden", selector), s.timeout, func() (bool, string) {
		var hid bool
		if ok, detail := s.evalPolling(js, &hid); !ok {
			return false, detail
		}
		return hid, "element is visible"
	})
}

// WaitHasClass waits until selector has CSS class cls.
func (s *BrowserSession) WaitHasClass(selector, cls string) {
	s.t.Helper()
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
