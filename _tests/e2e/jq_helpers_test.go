package e2e

import (
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestJQHelpers(t *testing.T) {
	t.Run("AvailableOnDevPage", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var typ string
		b.Eval("typeof window.jqHelpers", &typ)
		if typ != "function" {
			t.Fatalf("typeof window.jqHelpers = %q, want function", typ)
		}
	})

	t.Run("SelectorsAndScopedSubSelectors", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			IndexLen int `json:"indexLen"`
			SubLen   int `json:"subLen"`
		}
		b.Eval(`({
			indexLen: window.jqHelpers('#index').$nodes.length,
			subLen: window.jqHelpers('#empty-content').$('.content-body').$nodes.length
		})`, &res)

		if res.IndexLen != 1 || res.SubLen != 1 {
			t.Fatalf("unexpected selector lengths: %+v", res)
		}
	})

	t.Run("AddAndRemoveClasses", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		b.Eval("window.jqHelpers('#nav').addClass('new-class')", nil)
		b.WaitHasClass("#nav", "new-class")

		b.Eval("window.jqHelpers('#nav').removeClass('new-class')", nil)
		b.WaitNotHasClass("#nav", "new-class")
	})

	t.Run("ReadWriteRemoveAttributesAndGuardMulti", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			Initial     string `json:"initial"`
			Updated     string `json:"updated"`
			AfterRemove any    `json:"afterRemove"`
			MultiErr    string `json:"multiErr"`
		}
		b.Eval(`(() => {
			const initial = window.jqHelpers('#nav').attr('role');
			window.jqHelpers('#nav').attr('role', 'nothing');
			const updated = window.jqHelpers('#nav').attr('role');
			window.jqHelpers('#nav').removeAttr('role');
			const afterRemove = window.jqHelpers('#nav').attr('role');
			let multiErr = '';
			try { window.jqHelpers('div').attr('class'); } catch (e) { multiErr = e.message; }
			return { initial, updated, afterRemove, multiErr };
		})()`, &res)

		if res.Initial != "navigation" || res.Updated != "nothing" || res.AfterRemove != nil {
			t.Fatalf("unexpected attr results: %+v", res)
		}
		if res.MultiErr != "Can't access value of several nodes' attributes" {
			t.Fatalf("multi-node attr error = %q", res.MultiErr)
		}
	})

	t.Run("ReadSetInnerHTMLAndGuardMulti", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			Initial  string `json:"initial"`
			Updated  string `json:"updated"`
			Cleared  string `json:"cleared"`
			MultiErr string `json:"multiErr"`
		}
		b.Eval(`(() => {
			const el = window.jqHelpers('#empty-content .content-body');
			const initial = el.html();
			el.html('<h3>Not empty now</h3>');
			const updated = el.html();
			el.html('');
			const cleared = el.html();
			let multiErr = '';
			try { window.jqHelpers('div').html(); } catch (e) { multiErr = e.message; }
			return { initial, updated, cleared, multiErr };
		})()`, &res)

		if res.Initial != "" || res.Updated != "<h3>Not empty now</h3>" || res.Cleared != "" {
			t.Fatalf("unexpected html results: %+v", res)
		}
		if res.MultiErr != "Can't get several nodes innerHTML at once" {
			t.Fatalf("multi-node html error = %q", res.MultiErr)
		}
	})

	t.Run("AppendHTMLElements", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			Initial    string `json:"initial"`
			Updated    string `json:"updated"`
			SameRef    bool   `json:"sameRef"`
			ClickCount int    `json:"clickCount"`
		}
		b.Eval(`(() => {
			const el = window.jqHelpers('#empty-content .content-body');
			const initial = el.html();
			el[0].innerHTML = '<button type="button" class="keep-btn">Keep</button>';
			const savedRef = el[0].querySelector('.keep-btn');
			let clickCount = 0;
			savedRef.addEventListener('click', () => { clickCount++; });
			el.append('<h3>Not empty now</h3>');
			const afterBtn = document.querySelector('#empty-content .keep-btn');
			if (afterBtn) afterBtn.click();
			return {
				initial,
				updated: el.html(),
				sameRef: afterBtn === savedRef,
				clickCount,
			};
		})()`, &res)

		const wantUpdated = `<button type="button" class="keep-btn">Keep</button><h3>Not empty now</h3>`
		if res.Initial != "" || res.Updated != wantUpdated || !res.SameRef || res.ClickCount != 1 {
			t.Fatalf("unexpected append results (should preserve existing DOM nodes/listeners): %+v", res)
		}
	})

	t.Run("ReadSetTextContentAndGuardMulti", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			Initial  string `json:"initial"`
			Updated  string `json:"updated"`
			Cleared  string `json:"cleared"`
			MultiErr string `json:"multiErr"`
		}
		b.Eval(`(() => {
			const el = window.jqHelpers('#empty-content .content-body');
			const initial = el.text();
			el.text('Not empty now');
			const updated = el.text();
			el.text('');
			const cleared = el.text();
			el.text('Not empty now');
			let multiErr = '';
			try { window.jqHelpers('div').text(); } catch (e) { multiErr = e.message; }
			return { initial, updated, cleared, multiErr };
		})()`, &res)

		if res.Initial != "" || res.Updated != "Not empty now" || res.Cleared != "" {
			t.Fatalf("unexpected text results: %+v", res)
		}
		if res.MultiErr != "Can't get several nodes innerText at once" {
			t.Fatalf("multi-node text error = %q", res.MultiErr)
		}
		b.WaitTextEquals("#empty-content .content-body", "Not empty now")
	})

	t.Run("ReadSetValueAndGuardMulti", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			Initial  string `json:"initial"`
			Updated  string `json:"updated"`
			MultiErr string `json:"multiErr"`
		}
		b.Eval(`(() => {
			const initial = window.jqHelpers('#contact input').val();
			window.jqHelpers('#contact input').val('value');
			const updated = window.jqHelpers('#contact input').val();
			let multiErr = '';
			try { window.jqHelpers('div').val(); } catch (e) { multiErr = e.message; }
			return { initial, updated, multiErr };
		})()`, &res)

		if res.Initial != "" || res.Updated != "value" {
			t.Fatalf("unexpected val results: %+v", res)
		}
		if res.MultiErr != "Can't get several nodes value at once" {
			t.Fatalf("multi-node val error = %q", res.MultiErr)
		}
	})

	t.Run("SerializeFormCheckboxesSelectsAndGuardMulti", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			ContactStr  string `json:"contactStr"`
			ContactJSON string `json:"contactJSON"`
			DynStr      string `json:"dynStr"`
			DynJSON     string `json:"dynJSON"`
			MultiErr    string `json:"multiErr"`
		}
		b.Eval(`(() => {
			window.jqHelpers('#contact input').val('value');
			const contactStr = window.jqHelpers('#contact form').serialize();
			const contactJSON = window.jqHelpers('#contact form').serialize(true);

			const form = document.createElement('form');
			form.innerHTML =
				'<input name="alpha" value="1">' +
				'<input type="checkbox" name="chk" value="yes" checked>' +
				'<input type="checkbox" name="unchk" value="no">' +
				'<input type="checkbox" name="tags" value="a" checked>' +
				'<input type="checkbox" name="tags" value="b" checked>' +
				'<input type="checkbox" name="tags" value="c">' +
				'<input type="radio" name="tier" value="pro" checked>' +
				'<input type="radio" name="tier" value="ent">' +
				'<input type="file" name="upload">' +
				'<select name="sel"><option value="a">A</option><option value="b" selected>B</option></select>';
			document.body.appendChild(form);
			const dynStr = window.jqHelpers(form).serialize();
			const dynJSON = window.jqHelpers(form).serialize(true);
			let multiErr = '';
			try { window.jqHelpers('form').serialize(); } catch (e) { multiErr = e.message; }
			form.remove();
			return { contactStr, contactJSON, dynStr, dynJSON, multiErr };
		})()`, &res)

		if res.ContactStr != "name=value" || res.ContactJSON != `{"name":"value"}` {
			t.Fatalf("unexpected contact serialize: %+v", res)
		}
		dynQuery, err := url.ParseQuery(res.DynStr)
		if err != nil {
			t.Fatalf("parse dynStr %q: %v", res.DynStr, err)
		}
		wantQuery := url.Values{
			"alpha": {"1"},
			"chk":   {"yes"},
			"tags":  {"b", "a"},
			"tier":  {"pro"},
			"sel":   {"b"},
		}
		if !reflect.DeepEqual(dynQuery, wantQuery) {
			t.Fatalf("dynStr parsed = %#v, want %#v (raw=%q)", dynQuery, wantQuery, res.DynStr)
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(res.DynJSON), &parsed); err != nil {
			t.Fatalf("unmarshal dynJSON %q: %v", res.DynJSON, err)
		}
		want := map[string]any{"alpha": "1", "chk": "yes", "tags": []any{"a", "b"}, "tier": "pro", "sel": "b"}
		if !reflect.DeepEqual(parsed, want) {
			t.Fatalf("dynJSON = %#v, want %#v", parsed, want)
		}
		if res.MultiErr != "Can't serialize multiple forms at once" {
			t.Fatalf("multi-form serialize error = %q", res.MultiErr)
		}
	})

	t.Run("ScrollToElement", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")
		b.SetViewport(1200, 400)

		b.Eval("window.jqHelpers.scrollTo(document.scrollingElement, 200, 200)", nil)
		b.WaitUntil("document.scrollingElement.scrollTop ~= 200", 5*time.Second, func() (bool, string) {
			var top float64
			b.Eval("document.scrollingElement.scrollTop", &top)
			return math.Abs(top-200) <= 1, fmt.Sprintf("scrollTop=%v", top)
		})
	})

	t.Run("PostJSONRequest", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var postResp map[string]bool
		b.Eval(`window.jqHelpers.post('/__test__/echo', JSON.stringify({ ping: 'pong' }))`, &postResp)
		if !postResp["ok"] {
			t.Fatalf("postResp = %+v, want {ok:true}", postResp)
		}
		var matched []testkit.CapturedPost
		for _, p := range sharedServer.Posts() {
			if p.Path == "/__test__/echo" {
				matched = append(matched, p)
			}
		}
		if len(matched) != 1 {
			t.Fatalf("captured /__test__/echo posts = %+v, want 1", matched)
		}
		var body map[string]string
		if err := json.Unmarshal([]byte(matched[0].Body), &body); err != nil || body["ping"] != "pong" {
			t.Fatalf("captured post body = %q, err=%v", matched[0].Body, err)
		}
	})

	t.Run("DelegationEmptySelectionAndNonJSONAjax", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/jq-helpers/")

		var res struct {
			DelegatedHit bool   `json:"delegatedHit"`
			EmptyLen     int    `json:"emptyLen"`
			EmptyAttrOK  bool   `json:"emptyAttrOK"`
			AjaxText     string `json:"ajaxText"`
			Ajax204OK    bool   `json:"ajax204OK"`
			ScrollMode   string `json:"scrollMode"`
		}
		b.Eval(`(async () => {
			// Empty selection chaining and addClass('') no-op
			const empty = window.jqHelpers('.does-not-exist-xyz').addClass('').removeClass('').$('.inner');
			const emptyLen = empty.length;
			const emptyAttrOK = empty.attr('id') === undefined && empty.val() === undefined && empty.html() === '';

			// Event delegation on nested child span
			const host = document.createElement('div');
			host.innerHTML = '<button class="del-btn"><span class="del-child">Click</span></button>';
			document.body.appendChild(host);
			let delegatedHit = false;
			window.jqHelpers(host).on('click', '.del-btn', function() {
				delegatedHit = this.classList.contains('del-btn');
			});
			host.querySelector('.del-child').click();
			host.remove();

			// Non-JSON 200 text/plain & 204 No Content in $.ajax
			const origFetch = window.fetch;
			window.fetch = async (url) => {
				if (url === '/__mock_text__') {
					return new Response('OK', { status: 200, headers: { 'Content-Type': 'text/plain' } });
				}
				return new Response(null, { status: 204 });
			};
			let ajaxText = '', ajax204OK = false;
			try {
				ajaxText = await window.jqHelpers.post('/__mock_text__', 'a=1');
				ajax204OK = (await window.jqHelpers.post('/__mock_204__', 'a=1')) === null;
			} finally {
				window.fetch = origFetch;
			}

			// prefers-reduced-motion passes behavior: 'auto'
			let scrollMode = '';
			const fakeEl = { scrollTo: (opts) => { scrollMode = opts.behavior; } };
			const origMM = window.matchMedia;
			window.matchMedia = () => ({ matches: true });
			try { window.jqHelpers.scrollTo(fakeEl, 100, 200); } finally { window.matchMedia = origMM; }

			return { delegatedHit, emptyLen, emptyAttrOK, ajaxText, ajax204OK, scrollMode };
		})()`, &res)
		if !res.DelegatedHit || res.EmptyLen != 0 || !res.EmptyAttrOK || res.AjaxText != "OK" || !res.Ajax204OK || res.ScrollMode != "auto" {
			t.Fatalf("unexpected jq-helpers regression results: %+v", res)
		}
	})
}
