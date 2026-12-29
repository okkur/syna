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
	title := graph.FindOne(testkit.Query{Tag: "div", Class: "title"})
	if title == nil || !title.HasClass("text-body") || title.HasClass("text-white") {
		t.Fatalf("expected text-body (not text-white) on default-bg graph title, got %+v", title)
	}
}

func TestGraphFragmentGlobalConfigAndLightBgTextColor(t *testing.T) {
	t.Parallel()

	wantCfg := map[string]any{
		"type": "bar",
		"data": map[string]any{
			"labels": []any{"X"},
			"datasets": []any{
				map[string]any{"label": "D", "data": []any{float64(1)}},
			},
		},
	}
	cfgJSON, _ := json.Marshal(wantCfg)

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/_global/g.v1.md":          "+++\nfragment = \"graph\"\nweight = 10\nbackground = \"light\"\ntitle = \"GLOBAL_GRAPH\"\n+++\n",
		"content/_global/g.v1/config.json": string(cfgJSON),
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/content.md":        "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Body\"\n+++\nHi\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "graph-global/index.html")
	dom := testkit.ParseHTML(html)
	sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "g-v1"}, "section#g-v1")
	testkit.MustFindOne(t, sec, testkit.Query{Tag: "canvas", ID: "chart-g-v1"}, "canvas#chart-g-v1")
	title := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "title"}, "title")
	if !title.HasClass("text-body") || title.HasClass("text-white") {
		t.Fatalf("expected text-body on light-bg global graph title, got %+v", title.Attrs)
	}
	reGlobalCfg := regexp.MustCompile(`(?s)selector:\s*"#chart-g-v1",\s*config:\s*JSON\.parse\((.*?)\),`)
	m := reGlobalCfg.FindStringSubmatch(html)
	if len(m) < 2 {
		t.Fatalf("expected global graph config JSON.parse call for #chart-g-v1")
	}
	var innerStr string
	if err := json.Unmarshal([]byte(m[1]), &innerStr); err != nil {
		t.Fatalf("unmarshal global graph outer string: %v", err)
	}
	var gotCfg map[string]any
	if err := json.Unmarshal([]byte(innerStr), &gotCfg); err != nil {
		t.Fatalf("unmarshal global graph inner JSON: %v", err)
	}
	if !reflect.DeepEqual(gotCfg, wantCfg) {
		t.Fatalf("global graph config = %#v, want %#v", gotCfg, wantCfg)
	}
}

func TestGraphFragmentWithoutConfigJSONDoesNotEmitEmptyJSONParse(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/graph.md": "+++\nfragment = \"graph\"\nweight = 10\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "graph-empty/index.html")
	if strings.Contains(html, `JSON.parse("")`) {
		t.Fatal(`graph without config.json must not emit JSON.parse("")`)
	}
	if !strings.Contains(html, `config: null`) {
		t.Fatal("graph without config.json should emit config: null")
	}
	dom := testkit.ParseHTML(html)
	testkit.MustFindOne(t, dom, testkit.Query{Tag: "canvas", ID: "chart-graph"}, "canvas#chart-graph")
}

func TestGraphRootLevelDoesNotLeakSiteConfigJSON(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	themeName := strings.TrimSpace(testkit.RepoRoot()[strings.LastIndex(testkit.RepoRoot(), "/")+1:])
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.json":      `{"baseURL":"https://example.test/","title":"SecretRoot","theme":"` + themeName + `","params":{"secret_marker":"TOP_SECRET_GRAPH_CFG"}}`,
		"content/index.md": "+++\ntitle = \"Home\"\n+++\n",
		"content/graph.md": "+++\nfragment = \"graph\"\nweight = 10\n+++\n",
	}, nil)
	if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
		ExpectedWarnings: []*regexp.Regexp{regexp.MustCompile(`Using index\.md in your content's root directory`)},
	}); err != nil {
		t.Fatalf("root config.json graph build failed: %v\n%s", err, out)
	}
	rootHTML := testkit.ReadPublicFile(t, siteDir+"/public", "index.html")
	testkit.AssertBalancedHTML(t, rootHTML, "root-graph/index.html")
	rootDOM := testkit.ParseHTML(rootHTML)
	sec := testkit.MustFindOne(t, rootDOM, testkit.Query{Tag: "section", ID: "graph"}, "root section#graph")
	testkit.MustFindOne(t, sec, testkit.Query{Tag: "canvas", ID: "chart-graph"}, "root canvas#chart-graph")
	if !strings.Contains(rootHTML, "config: null") {
		t.Fatal("root-level graph.md without fragment config.json should emit config: null")
	}
	if strings.Contains(rootHTML, "TOP_SECRET_GRAPH_CFG") {
		t.Fatal("root-level graph.md leaked root site config.json into public HTML")
	}
}
