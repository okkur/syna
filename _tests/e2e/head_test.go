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
