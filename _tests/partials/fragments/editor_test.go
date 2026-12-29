package fragments

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reEditorJSON = regexp.MustCompile(`(?s)ui:\s*JSON\.parse\((.*?)\),\s*schema:\s*JSON\.parse\((.*?)\),\s*container:\s*"#editor \[data-portal\]"`)

func TestEditorFragmentPortalAndJSONSchemas(t *testing.T) {
	t.Parallel()

	wantUI := map[string]any{"title": map[string]any{"ui:placeholder": "Enter title"}}
	wantSchema := map[string]any{
		"type":       "object",
		"title":      "TestSchema",
		"properties": map[string]any{"title": map[string]any{"type": "string"}},
	}
	uiJSON, _ := json.Marshal(wantUI)
	schemaJSON, _ := json.Marshal(wantSchema)

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/editor.md":        "+++\nfragment = \"editor\"\nweight = 20\ntitle = \"SCHEMA_EDITOR\"\n+++\n",
		"content/_index/editor/ui.json":   string(uiJSON),
		"content/_index/editor/schema.json": string(schemaJSON),
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "editor/index.html")
	testkit.AssertNoBadArtifacts(t, html, "editor/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "editor/index.html")

	editor := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "editor"}, "#editor")
	if got := strings.TrimSpace(testkit.MustFindOne(t, editor, testkit.Query{Tag: "h1"}, "#editor h1").Text()); got != "SCHEMA_EDITOR" {
		t.Fatalf("#editor h1 = %q, want SCHEMA_EDITOR", got)
	}
	testkit.MustFindOne(t, editor, testkit.Query{HasAttrs: []string{"data-portal"}}, "#editor [data-portal]")
	testkit.MustFindOne(t, dom, testkit.Query{Tag: "div", ID: "syna-react-root"}, "#syna-react-root")
	m := reEditorJSON.FindStringSubmatch(html)
	if len(m) < 3 {
		t.Fatal("expected valid editor ui/schema JSON.parse registration")
	}

	var uiStr, schemaStr string
	if err := json.Unmarshal([]byte(m[1]), &uiStr); err != nil {
		t.Fatalf("unmarshal ui string: %v", err)
	}
	if err := json.Unmarshal([]byte(m[2]), &schemaStr); err != nil {
		t.Fatalf("unmarshal schema string: %v", err)
	}
	var gotUI, gotSchema map[string]any
	if err := json.Unmarshal([]byte(uiStr), &gotUI); err != nil {
		t.Fatalf("unmarshal ui JSON: %v", err)
	}
	if err := json.Unmarshal([]byte(schemaStr), &gotSchema); err != nil {
		t.Fatalf("unmarshal schema JSON: %v", err)
	}
	if !reflect.DeepEqual(gotUI, wantUI) {
		t.Fatalf("editor ui = %#v, want %#v", gotUI, wantUI)
	}
	if !reflect.DeepEqual(gotSchema, wantSchema) {
		t.Fatalf("editor schema = %#v, want %#v", gotSchema, wantSchema)
	}

	var reactIdx, editorIdx = -1, -1
	var reactSrc, editorSrc string
	scripts := dom.FindAll(testkit.Query{Tag: "script"})
	for i, s := range scripts {
		src := s.Attr("src")
		switch {
		case strings.Contains(src, "syna-react"):
			reactIdx = i
			reactSrc = src
			if !s.HasAttr("defer") || s.HasAttr("async") {
				t.Fatalf("syna-react script must have defer without async: %v", s.Attrs)
			}
		case strings.Contains(src, "syna-editor"):
			editorIdx = i
			editorSrc = src
			if !s.HasAttr("defer") || s.HasAttr("async") {
				t.Fatalf("syna-editor script must have defer without async: %v", s.Attrs)
			}
		}
	}
	if reactIdx == -1 || editorIdx == -1 {
		t.Fatalf("missing syna-react (%d) or syna-editor (%d) script", reactIdx, editorIdx)
	}
	if reactIdx >= editorIdx {
		t.Fatalf("expected syna-react (idx %d) before syna-editor (idx %d)", reactIdx, editorIdx)
	}

	reactJS := testkit.ReadPublicFile(t, pub, strings.TrimPrefix(reactSrc, "/"))
	editorJS := testkit.ReadPublicFile(t, pub, strings.TrimPrefix(editorSrc, "/"))
	if !strings.Contains(reactJS, "window.React") {
		t.Fatal("syna-react bundle must expose window.React")
	}
	if !strings.Contains(editorJS, "window.React") {
		t.Fatal("syna-editor bundle must use window.React shim")
	}
	if strings.Contains(editorJS, "react.production.min.js") {
		t.Fatal("syna-editor bundle should not bundle React runtime")
	}
}

func TestEditorMissingSchemaAndMultipleInstances(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/editor.md":        "+++\nfragment = \"editor\"\nweight = 10\n+++\n",
		"content/_index/editor/ui.json":   `{"a":1}`,
		"content/_index/editor/schema.json": `{"type":"object"}`,
		"content/_index/editor2.md":       "+++\nfragment = \"editor\"\nweight = 20\n+++\n",
		"content/_index/editor2/ui.json":  `{"b":2}`,
		"content/_index/editor2/schema.json": `{"type":"object"}`,
		"content/_index/editor3.md":       "+++\nfragment = \"editor\"\nweight = 30\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "editor-multi/index.html")
	testkit.AssertNoBadArtifacts(t, html, "editor-multi/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "editor-multi/index.html")
	for _, id := range []string{"editor", "editor2", "editor3"} {
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: id}, "#"+id)
		testkit.MustFindOne(t, sec, testkit.Query{HasAttrs: []string{"data-portal"}}, "#"+id+" [data-portal]")
	}
	if strings.Contains(html, `JSON.parse("")`) {
		t.Fatal(`editor without JSON files must not emit JSON.parse("")`)
	}
	if got := strings.Count(html, "(window.editors || (window.editors = [])).push({"); got != 3 {
		t.Fatalf("expected 3 window.editors.push registrations, got %d", got)
	}
	if strings.Contains(html, `idPrefix: "editor-editor"`) {
		t.Fatal("first editor should use default root prefix when #root is free")
	}
	for _, want := range []string{
		`idPrefix: "editor-editor2"`,
		`idPrefix: "editor-editor3"`,
		`container: "#editor [data-portal]"`,
		`container: "#editor2 [data-portal]"`,
		`container: "#editor3 [data-portal]"`,
		"ui: {},",
		"schema: {},",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %s in multi-editor output", want)
		}
	}

	// disable_js = true omits React/editor scripts, portal, and inline registrations.
	noJSPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\ndisable_js = true\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/editor.md":  "+++\nfragment = \"editor\"\nweight = 10\ntitle = \"NO_JS_EDITOR\"\n+++\n",
	})
	noJSHTML := testkit.ReadPublicFile(t, noJSPub, "index.html")
	testkit.AssertBalancedHTML(t, noJSHTML, "editor-nojs/index.html")
	testkit.AssertNoBadArtifacts(t, noJSHTML, "editor-nojs/index.html")
	noJSDOM := testkit.ParseHTML(noJSHTML)
	noJSSec := testkit.MustFindOne(t, noJSDOM, testkit.Query{Tag: "section", ID: "editor"}, "nojs #editor")
	if !strings.Contains(noJSSec.Text(), "JavaScript is required to display this editor.") {
		t.Fatalf("expected JS-required fallback notice in nojs editor, got %q", noJSSec.Text())
	}
	if noJSSec.FindOne(testkit.Query{HasAttrs: []string{"data-portal"}}) != nil ||
		noJSDOM.FindOne(testkit.Query{Tag: "div", ID: "syna-react-root"}) != nil {
		t.Fatal("disable_js editor must omit [data-portal] and #syna-react-root")
	}
	if strings.Contains(noJSHTML, "window.editors") || strings.Contains(noJSHTML, "syna-editor") || strings.Contains(noJSHTML, "syna-react") {
		t.Fatal("disable_js editor must omit syna-react, syna-editor, and window.editors scripts")
	}
}
