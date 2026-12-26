package e2e

import (
	"fmt"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestGraphChartJSBundle(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/graph/")

	b.WaitUntil("#chart-graph canvas rendered with width > 0", 0, func() (bool, string) {
		var w int
		b.Eval(`(() => { const c = document.querySelector('#chart-graph'); return c ? c.width : 0; })()`, &w)
		return w > 0, fmt.Sprintf("width=%d", w)
	})

	var info struct {
		Count    int    `json:"count"`
		Type     string `json:"type"`
		Datasets int    `json:"datasets"`
	}
	b.Eval(`(() => {
		const charts = window.syna.api.toArray('graphCharts') || [];
		const first = charts[0];
		return {
			count: charts.length,
			type: first?.config?.type || '',
			datasets: first?.config?.data?.datasets?.length || 0,
		};
	})()`, &info)
	if info.Count == 0 || info.Type == "" || info.Datasets == 0 {
		t.Fatalf("unexpected graphCharts registry state: %+v", info)
	}
}

func TestGraphEmptyScopeNoCrash(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"js\"\n  block = false\n  resource = \"js/graph.js\"\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Empty\"\n+++\nBody\n",
	}, "")
	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")
	// Fails automatically on any console/page error when graph.js runs with undefined scope.
	b.WaitTextEquals("#content .title", "Empty")
}
