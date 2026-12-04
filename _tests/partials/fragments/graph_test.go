package fragments

import (
	"encoding/json"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reGraphCfg = regexp.MustCompile(`(?s)selector:\s*"#chart-graph",\s*config:\s*JSON\.parse\((.*?)\),`)

func TestGraphFragmentDimensionsCanvasAndConfigJSON(t *testing.T) {
	t.Parallel()

	wantCfg := map[string]any{
		"type": "bar",
		"data": map[string]any{
			"labels": []any{"A", "B"},
			"datasets": []any{
				map[string]any{"label": "Hits", "data": []any{float64(3), float64(7)}},
			},
		},
	}
	cfgJSON, _ := json.Marshal(wantCfg)

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/graph.md":         "+++\nfragment = \"graph\"\nweight = 40\ntitle = \"METRICS_GRAPH\"\nwidth = \"80%\"\nheight = \"300px\"\n+++\n",
		"content/_index/graph/config.json": string(cfgJSON),
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "graph/index.html")
	dom := testkit.ParseHTML(html)

	graph := dom.FindOne(testkit.Query{Tag: "section", ID: "graph"})
	chartBox := graph.FindOne(testkit.Query{Tag: "div", Class: "chart-container"})
	if chartBox == nil || !strings.Contains(chartBox.Attr("style"), "width: 80%;") || !strings.Contains(chartBox.Attr("style"), "height: 300px;") {
		t.Fatalf("unexpected chart-container style: %+v", chartBox)
	}
	if graph.FindOne(testkit.Query{Tag: "canvas", ID: "chart-graph"}) == nil {
		t.Fatal("missing canvas #chart-graph")
	}

	m := reGraphCfg.FindStringSubmatch(html)
	if len(m) < 2 {
		t.Fatal("expected graph config JSON.parse call")
	}
	var innerStr string
	if err := json.Unmarshal([]byte(m[1]), &innerStr); err != nil {
		t.Fatalf("unmarshal graph outer string: %v", err)
	}
	var gotCfg map[string]any
	if err := json.Unmarshal([]byte(innerStr), &gotCfg); err != nil {
		t.Fatalf("unmarshal graph inner JSON: %v", err)
	}
	if !reflect.DeepEqual(gotCfg, wantCfg) {
		t.Fatalf("graph config = %#v, want %#v", gotCfg, wantCfg)
	}

	hasGraphJS := false
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-graph") {
			hasGraphJS = true
			break
		}
	}
	if !hasGraphJS {
		t.Fatal("missing syna-graph script")
	}
}
