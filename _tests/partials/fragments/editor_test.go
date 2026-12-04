package fragments

import (
	"encoding/json"
	"reflect"
	"regexp"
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
}
