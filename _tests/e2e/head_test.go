package e2e

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestHeadJS(t *testing.T) {
	t.Run("Stream/AccessSynaStream", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			StreamType      string `json:"streamType"`
			SubscribeType   string `json:"subscribeType"`
			PublishType     string `json:"publishType"`
			UnsubscribeType string `json:"unsubscribeType"`
		}
		b.Eval(`({
			streamType: typeof window.syna.stream,
			subscribeType: typeof window.syna.stream.subscribe,
			publishType: typeof window.syna.stream.publish,
			unsubscribeType: typeof window.syna.stream.unsubscribe
		})`, &res)

		if res.StreamType != "object" || res.SubscribeType != "function" || res.PublishType != "function" || res.UnsubscribeType != "function" {
			t.Fatalf("unexpected syna.stream interface: %+v", res)
		}
	})

	t.Run("Stream/RegisterListeners", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			TokenType string `json:"tokenType"`
			IsArray   bool   `json:"isArray"`
			TopicLen  int    `json:"topicLen"`
		}
		b.Eval(`(() => {
			const token = window.syna.stream.subscribe('test', () => null);
			return {
				tokenType: typeof token,
				isArray: Array.isArray(window.syna.stream._topics.test),
				topicLen: window.syna.stream._topics.test.length
			};
		})()`, &res)

		if res.TokenType != "string" || !res.IsArray || res.TopicLen != 1 {
			t.Fatalf("unexpected subscribe result: %+v", res)
		}
	})

	t.Run("Stream/PublishObjectAndStringEvents", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			ObjCalls []map[string]any `json:"objCalls"`
			StrCalls []map[string]any `json:"strCalls"`
		}
		b.Eval(`(async () => {
			const objCalls = [];
			const strCalls = [];
			window.syna.stream.subscribe('test', (v) => objCalls.push(v));
			window.syna.stream.subscribe('test-str', (v) => strCalls.push(v));
			window.syna.stream.publish('test', { ok: true });
			window.syna.stream.publish('test-str', 'a:1,b:2');
			await new Promise(r => setTimeout(r, 20));
			return { objCalls, strCalls };
		})()`, &res)

		wantObj := []map[string]any{{"ok": true}}
		wantStr := []map[string]any{{"a": "1", "b": "2"}}
		if !reflect.DeepEqual(res.ObjCalls, wantObj) {
			t.Fatalf("object calls = %#v, want %#v", res.ObjCalls, wantObj)
		}
		if !reflect.DeepEqual(res.StrCalls, wantStr) {
			t.Fatalf("string calls = %#v, want %#v", res.StrCalls, wantStr)
		}
	})

	t.Run("Stream/UnregisterListeners", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			LenBefore int `json:"lenBefore"`
			LenAfter  int `json:"lenAfter"`
			CallCount int `json:"callCount"`
		}
		b.Eval(`(async () => {
			let calls = 0;
			const token = window.syna.stream.subscribe('test', () => { calls++; });
			const lenBefore = window.syna.stream._topics.test.length;
			window.syna.stream.unsubscribe(token);
			const lenAfter = window.syna.stream._topics.test.length;
			window.syna.stream.publish('test', { afterUnsubscribe: true });
			await new Promise(r => setTimeout(r, 20));
			return { lenBefore, lenAfter, callCount: calls };
		})()`, &res)

		if res.LenBefore != 1 || res.LenAfter != 0 || res.CallCount != 0 {
			t.Fatalf("unexpected unsubscribe result: %+v", res)
		}
	})

	t.Run("API/RegisterItems", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			ScopeType string `json:"scopeType"`
			Val       bool   `json:"val"`
		}
		b.Eval(`(() => {
			window.syna.api.register('test', 'testId', true);
			return {
				scopeType: typeof window.syna.api._registry.test,
				val: window.syna.api._registry.test.testId
			};
		})()`, &res)

		if res.ScopeType != "object" || !res.Val {
			t.Fatalf("unexpected register result: %+v", res)
		}
	})

	t.Run("API/UpdateItemInRegistry", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			Before        bool `json:"before"`
			After         bool `json:"after"`
			MissingIsNull bool `json:"missingIsNull"`
		}
		b.Eval(`(() => {
			window.syna.api.register('test', 'testId', true);
			const before = window.syna.api.get('test', 'testId');
			window.syna.api.update('test', 'testId', false);
			const after = window.syna.api.get('test', 'testId');
			const missing = window.syna.api.update('missing', 'testId', true);
			return { before, after, missingIsNull: missing === null };
		})()`, &res)

		if !res.Before || res.After || !res.MissingIsNull {
			t.Fatalf("unexpected update result: %+v", res)
		}
	})

	t.Run("API/GetItemFromRegistry", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			Val           bool `json:"val"`
			MissingIsNull bool `json:"missingIsNull"`
		}
		b.Eval(`(() => {
			window.syna.api.register('test', 'testId', true);
			return {
				val: window.syna.api.get('test', 'testId'),
				missingIsNull: window.syna.api.get('missing', 'testId') === null
			};
		})()`, &res)

		if !res.Val || !res.MissingIsNull {
			t.Fatalf("unexpected get result: %+v", res)
		}
	})

	t.Run("API/GetScopeFromRegistry", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var scope map[string]bool
		b.Eval(`(() => {
			window.syna.api.register('test', 'testId', true);
			return window.syna.api.getScope('test');
		})()`, &scope)

		want := map[string]bool{"testId": true}
		if !reflect.DeepEqual(scope, want) {
			t.Fatalf("getScope = %#v, want %#v", scope, want)
		}
	})

	t.Run("API/ToArrayFromRegistry", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var arr []bool
		b.Eval(`(() => {
			window.syna.api.register('test', 'testId', true);
			return window.syna.api.toArray('test');
		})()`, &arr)

		want := []bool{true}
		if !reflect.DeepEqual(arr, want) {
			t.Fatalf("toArray = %#v, want %#v", arr, want)
		}
	})

	t.Run("API/RenderTemplate", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var rendered string
		b.Eval(`window.syna.api.renderTemplate(
			'<title>Hello ${ name }</title>\n${ isset testTrue }should be there${ end }\n${ isset testFalse }should not be there${ end }',
			{ testTrue: true, name: 'world' }
		)`, &rendered)

		want := "<title>Hello world</title>\nshould be there\n"
		if rendered != want {
			t.Fatalf("renderTemplate = %q, want %q", rendered, want)
		}
	})

	t.Run("StreamAndAPI/EdgeCasesAndUnsafeEventsGate", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			MissingToArrayIsNull bool              `json:"missingToArrayIsNull"`
			UnsubMissing         bool              `json:"unsubMissing"`
			PubUnsubscribed      bool              `json:"pubUnsubscribed"`
			UnsafeHashBlocked    bool              `json:"unsafeHashBlocked"`
			UnsafeQueryEmpty     bool              `json:"unsafeQueryEmpty"`
			UnsafeEnabledPub     bool              `json:"unsafeEnabledPub"`
			UnsafeCalls          []map[string]any  `json:"unsafeCalls"`
			B64Published         bool              `json:"b64Published"`
			B64Payload           map[string]string `json:"b64Payload"`
		}
		b.Eval(`(async () => {
			const missingToArrayIsNull = window.syna.api.toArray('nonexistent') === null;
			const unsubMissing = window.syna.stream.unsubscribe('999999');
			const pubUnsubscribed = window.syna.stream.publish('e2e:nobody', { x: 1 });

			const prevUnsafe = window.syna.enabledUnsafeEvents;
			const unsafeCalls = [];
			const unsafeTok = window.syna.stream.subscribe('e2e:unsafe', (v) => unsafeCalls.push(v));

			window.syna.enabledUnsafeEvents = false;
			const unsafeHashBlocked = window.syna.stream._publishHashChange('http://127.0.0.1/#?event=e2e:unsafe&k=blocked');
			const unsafeQueryObj = window.syna.stream._updateActiveEvent('http://127.0.0.1/?event=e2e:unsafe&k=blocked');
			const unsafeQueryEmpty = Object.keys(unsafeQueryObj).length === 0;

			const b64Events = [];
			const b64Tok = window.syna.stream.subscribe('e2e:b64', (v) => b64Events.push(v));
			const b64Published = window.syna.stream._publishHashChange(
				'http://127.0.0.1/#?e=' + btoa('?event=e2e:b64&plan=starter')
			);

			window.syna.enabledUnsafeEvents = true;
			const unsafeEnabledPub = window.syna.stream._publishHashChange('http://127.0.0.1/#?event=e2e:unsafe&k=allowed');
			await new Promise(r => setTimeout(r, 20));
			window.syna.stream.unsubscribe(b64Tok);
			window.syna.stream.unsubscribe(unsafeTok);
			window.syna.enabledUnsafeEvents = prevUnsafe;

			return {
				missingToArrayIsNull,
				unsubMissing,
				pubUnsubscribed,
				unsafeHashBlocked,
				unsafeQueryEmpty,
				unsafeEnabledPub,
				unsafeCalls,
				b64Published,
				b64Payload: b64Events[0] || null,
			};
		})()`, &res)

		if !res.MissingToArrayIsNull || res.UnsubMissing || res.PubUnsubscribed {
			t.Fatalf("unexpected missing/unsubscribed results: %+v", res)
		}
		if res.UnsafeHashBlocked || !res.UnsafeQueryEmpty || !res.UnsafeEnabledPub ||
			!reflect.DeepEqual(res.UnsafeCalls, []map[string]any{{"k": "allowed"}}) ||
			!res.B64Published || !reflect.DeepEqual(res.B64Payload, map[string]string{"plan": "starter"}) {
			t.Fatalf("unexpected unsafeEvents/base64 hash dispatch: %+v", res)
		}
	})

	t.Run("StreamAndAPI/URLQueryPreservesQuestionMarksInArgs", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			RawMsg string `json:"rawMsg"`
			B64Msg string `json:"b64Msg"`
		}
		b.Eval(`(async () => {
			const rawEvents = [];
			const b64Events = [];
			const t1 = window.syna.stream.subscribe('e2e:qraw', (v) => rawEvents.push(v));
			const t2 = window.syna.stream.subscribe('e2e:qb64', (v) => b64Events.push(v));
			window.syna.stream._publishHashChange('http://127.0.0.1/#?event=e2e:qraw&msg=How%20much?%20Thanks');
			window.syna.stream._publishHashChange('http://127.0.0.1/#?e=' + btoa('?event=e2e:qb64&msg=Ready? Go!'));
			await new Promise(r => setTimeout(r, 30));
			window.syna.stream.unsubscribe(t1);
			window.syna.stream.unsubscribe(t2);
			return {
				rawMsg: rawEvents[0] ? rawEvents[0].msg : '',
				b64Msg: b64Events[0] ? b64Events[0].msg : '',
			};
		})()`, &res)
		if res.RawMsg != "How much? Thanks" || res.B64Msg != "Ready? Go!" {
			t.Fatalf("question mark truncated in URL event: %+v", res)
		}
	})

	t.Run("StreamAndAPI/RenderTemplateSinglePassAndPendingReplayAndHashEventWithQuery", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var res struct {
			Rendered   string `json:"rendered"`
			Sub1       string `json:"sub1"`
			Sub2       string `json:"sub2"`
			HashMsg    string `json:"hashMsg"`
		}
		b.Eval(`(async () => {
			const rendered = window.syna.api.renderTemplate('<h5>${title}</h5><p>${snippet}</p>', {
				title: 'Literal ${snippet}',
				snippet: '<mark>bad</mark>',
			});
			window.syna.stream.publish('e2e:multi', { v: 'ok' });
			let sub1 = '', sub2 = '';
			const t1 = window.syna.stream.subscribe('e2e:multi', (p) => { sub1 = p.v; });
			const t2 = window.syna.stream.subscribe('e2e:multi', (p) => { sub2 = p.v; });
			await new Promise(r => setTimeout(r, 20));
			window.syna.stream.unsubscribe(t1);
			window.syna.stream.unsubscribe(t2);

			let hashMsg = '';
			const t3 = window.syna.stream.subscribe('e2e:utm', (p) => { hashMsg = p.msg; });
			window.syna.stream._publishHashChange('http://127.0.0.1/?utm_source=test#?e=' + btoa('?event=e2e:utm&msg=Issue #42'));
			await new Promise(r => setTimeout(r, 20));
			window.syna.stream.unsubscribe(t3);
			return { rendered, sub1, sub2, hashMsg };
		})()`, &res)
		wantRendered := "<h5>Literal ${snippet}</h5><p><mark>bad</mark></p>"
		if res.Rendered != wantRendered || res.Sub1 != "ok" || res.Sub2 != "ok" || res.HashMsg != "Issue #42" {
			t.Fatalf("unexpected head.js regression result: %+v", res)
		}
	})

	t.Run("StreamAndAPI/RealHashchangeAndMalformedBase64", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/js-helpers/")

		var gotMsg string
		b.Eval(`(async () => {
			let msg = '';
			const tok = window.syna.stream.subscribe('e2e:realhash', (v) => { msg = v.msg; });
			window.location.hash = '?e=' + btoa('?event=e2e:realhash&msg=hi=there');
			await new Promise(r => setTimeout(r, 80));
			window.syna.stream.unsubscribe(tok);
			return msg;
		})()`, &gotMsg)
		if gotMsg != "hi=there" {
			t.Fatalf("real hashchange event msg = %q, want %q", gotMsg, "hi=there")
		}

		// Malformed base64 and percent encoding must not throw, and valid sibling params must still parse.
		b.Visit("/dev/js-helpers/?e=!!!invalid!!!")
		var parsed map[string]string
		b.Eval(`window.syna.stream._translateUrlQuery('http://example.test/?a=%E0%A4%A&ok=1')`, &parsed)
		if !reflect.DeepEqual(parsed, map[string]string{"ok": "1"}) {
			t.Fatalf("_translateUrlQuery malformed percent result = %#v, want map[ok:1]", parsed)
		}
	})
}

func TestThemeVersionMeta(t *testing.T) {
	versionBytes, err := os.ReadFile(filepath.Join(testkit.RepoRoot(), "VERSION"))
	if err != nil {
		t.Fatalf("read VERSION: %v", err)
	}
	want := strings.TrimSpace(string(versionBytes))

	b := newBrowser(t)
	b.Visit("/")

	var got string
	b.Eval(`document.querySelector('meta[name="theme-version"]')?.getAttribute('content') ?? ''`, &got)
	if got != want {
		t.Fatalf("meta[name=theme-version] = %q, want %q", got, want)
	}
}

func TestStreamHashChangeDoesNotRefireQueryAndDecodesUTF8Plus(t *testing.T) {
	b := newBrowser(t)
	// Base64 of "event=utf8test&label=Caf%C3%A9+10%E2%82%AC"
	b.Visit("/dev/js-helpers/?e=ZXZlbnQ9dXRmOHRlc3QmbGFiZWw9Q2FmJUMzJUE5KzEwJUUyJTgyJUFD")

	var res struct {
		Count int    `json:"count"`
		Label string `json:"label"`
	}
	b.Eval(`(async () => {
		const seen = [];
		window.syna.stream.subscribe('utf8test', (args) => seen.push(args));
		window.location.hash = '#plain-section';
		window.dispatchEvent(new HashChangeEvent('hashchange', { newURL: window.location.href }));
		await new Promise(r => setTimeout(r, 30));
		return { count: seen.length, label: seen[0] ? seen[0].label : '' };
	})()`, &res)
	if res.Count != 1 {
		t.Fatalf("hashchange to plain #anchor re-fired initial ?e= event: count=%d, want 1", res.Count)
	}
	if res.Label != "Café 10€" {
		t.Fatalf("UTF-8 + space decoded label = %q, want %q", res.Label, "Café 10€")
	}
}

func TestStreamDisableUrlEventsAndSourceMeta(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/dev/js-helpers/")

	var res struct {
		UrlMeta     string `json:"urlMeta"`
		PubMeta     string `json:"pubMeta"`
		BlockedB64  bool   `json:"blockedB64"`
		BlockedRaw  bool   `json:"blockedRaw"`
		BlockedObj  int    `json:"blockedObj"`
	}
	b.Eval(`(async () => {
		const metas = {};
		window.syna.stream.subscribe('e2e:meta-url', (_a, meta) => { metas.url = meta ? meta.source : ''; });
		window.syna.stream.subscribe('e2e:meta-pub', (_a, meta) => { metas.pub = meta ? meta.source : ''; });
		window.syna.stream._publishHashChange('http://127.0.0.1/#?e=' + btoa('?event=e2e:meta-url&x=1'));
		window.syna.stream.publish('e2e:meta-pub', { x: 1 });
		await new Promise(r => setTimeout(r, 25));

		const prev = window.syna.disableUrlEvents;
		window.syna.disableUrlEvents = true;
		const blockedB64 = window.syna.stream._publishHashChange('http://127.0.0.1/#?e=' + btoa('?event=e2e:meta-url&x=2'));
		const blockedRaw = window.syna.stream._publishHashChange('http://127.0.0.1/#?event=e2e:meta-url&x=2');
		const blockedObj = Object.keys(window.syna.stream._updateActiveEvent('http://127.0.0.1/?e=' + btoa('?event=e2e:meta-url&x=2'))).length;
		window.syna.disableUrlEvents = prev;

		return {
			urlMeta: metas.url || '',
			pubMeta: metas.pub || '',
			blockedB64,
			blockedRaw,
			blockedObj,
		};
	})()`, &res)

	if res.UrlMeta != "url" || res.PubMeta != "publish" || res.BlockedB64 || res.BlockedRaw || res.BlockedObj != 0 {
		t.Fatalf("unexpected disableUrlEvents/meta result: %+v", res)
	}
}

func TestStreamAndAPIPrototypeCollisionSafety(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/dev/js-helpers/")

	var res struct {
		GotVal          string `json:"gotVal"`
		UnsubOK         bool   `json:"unsubOK"`
		HashAsyncErr    string `json:"hashAsyncErr"`
		APIRegistered   int    `json:"apiRegistered"`
		PollutedObj     bool   `json:"pollutedObj"`
		HasOwnToArray   bool   `json:"hasOwnToArray"`
		ProtoKeyIgnored bool   `json:"protoKeyIgnored"`
	}
	b.Eval(`(async () => {
		let hashAsyncErr = '';
		const onErr = (ev) => {
			hashAsyncErr = String(ev.error || ev.message || '');
			ev.preventDefault();
		};
		window.addEventListener('error', onErr);

		// Hash event matching Object.prototype property before any subscriber exists
		window.syna.stream._publishHashChange('http://127.0.0.1/#?e=' + btoa('?event=constructor&k=1'));
		await new Promise(r => setTimeout(r, 25));

		// Subscribe/publish/unsubscribe on 'constructor'
		let gotVal = '';
		const tok = window.syna.stream.subscribe('constructor', (args) => { gotVal = args && args.k ? args.k : ''; });
		window.syna.stream.publish('constructor', { k: 'safe' });
		await new Promise(r => setTimeout(r, 25));
		const unsubOK = window.syna.stream.unsubscribe(tok) === tok;
		window.removeEventListener('error', onErr);

		// SynaAPI scope matching Object.prototype property
		window.syna.api.register('constructor', '__proto_test__', 42);
		const apiRegistered = window.syna.api.get('constructor', '__proto_test__');
		const pollutedObj = Object.__proto_test__ !== undefined;
		const hasOwnToArray = window.syna.api.toArray('hasOwnProperty') === null;

		// __proto__ keys skipped in query/args parsing
		const parsedQ = window.syna.stream._parseQueryString('__proto__=polluted&ok=1');
		const parsedA = window.syna.stream._parseArgs('__proto__:polluted,ok:1');
		const protoKeyIgnored =
			!Object.prototype.hasOwnProperty.call(parsedQ, '__proto__') &&
			!Object.prototype.hasOwnProperty.call(parsedA, '__proto__') &&
			parsedQ.ok === '1' && parsedA.ok === '1';

		return { gotVal, unsubOK, hashAsyncErr, apiRegistered, pollutedObj, hasOwnToArray, protoKeyIgnored };
	})()`, &res)

	if res.HashAsyncErr != "" || res.GotVal != "safe" || !res.UnsubOK ||
		res.APIRegistered != 42 || res.PollutedObj || !res.HasOwnToArray || !res.ProtoKeyIgnored {
		t.Fatalf("prototype collision check failed: %+v", res)
	}
}
