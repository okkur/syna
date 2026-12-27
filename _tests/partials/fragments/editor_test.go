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
	dom := testkit.ParseHTML(html)

	editor := dom.FindOne(testkit.Query{Tag: "section", ID: "editor"})
	if editor == nil || editor.FindOne(testkit.Query{HasAttrs: []string{"data-portal"}}) == nil {
		t.Fatal("missing #editor or [data-portal]")
	}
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
	if strings.Contains(html, `JSON.parse("")`) {
		t.Fatal(`editor without JSON files must not emit JSON.parse("")`)
	}
	for _, want := range []string{
		`idPrefix: "editor-editor2"`,
		`container: "#editor [data-portal]"`,
		`container: "#editor2 [data-portal]"`,
		`container: "#editor3 [data-portal]"`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %s in multi-editor output", want)
		}
	}
}
