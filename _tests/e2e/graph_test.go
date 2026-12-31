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
	var fragNameType string
	b.Eval(`typeof window.fragmentName`, &fragNameType)
	if fragNameType != "undefined" {
		t.Fatalf("graph inline script leaked global window.fragmentName (typeof=%q)", fragNameType)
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

func TestGraphReducedMotionDisablesAnimations(t *testing.T) {
	b := newBrowser(t)
	b.SetReducedMotion(true)
	t.Cleanup(func() { b.SetReducedMotion(false) })
	b.Visit("/fragments/graph/")
	b.WaitUntil("graph rendered with animation duration 0 under reduced motion", 0, func() (bool, string) {
		var dur int
		b.Eval(`(() => {
			const charts = window.syna.api.toArray('graphCharts') || [];
			return charts[0] && charts[0].options && charts[0].options.animation ? charts[0].options.animation.duration : -1;
		})()`, &dur)
		return dur == 0, fmt.Sprintf("dur=%d", dur)
	})
}

func TestGraphSurfaceContrastNoBodyLeak(t *testing.T) {
	graphCfg := `{"type":"line","data":{"labels":["A","B"],"datasets":[{"label":"S","data":[1,2]}]},"options":{"scales":{"xAxes":[{}],"yAxes":[{}]}}}`
	files := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Graphs\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/gwhite.md":      "+++\nfragment = \"graph\"\nweight = 10\nbackground = \"white\"\n+++\n",
		"content/_index/gwhite/config.json": graphCfg,
		"content/_index/gprim.md":       "+++\nfragment = \"graph\"\nweight = 20\nbackground = \"primary\"\n+++\n",
		"content/_index/gprim/config.json": graphCfg,
	}

	type chartColors struct {
		TickColor string `json:"tickColor"`
		GridColor string `json:"gridColor"`
	}
	readColors := func(sess *testkit.BrowserSession, canvasID string) chartColors {
		var c chartColors
		sess.Eval(`(() => {
			const charts = window.syna.api.toArray('graphCharts') || [];
			const ch = charts.find(item => item && item.canvas && item.canvas.id === `+`"`+canvasID+`"`+`);
			const x = ch && ch.options && ch.options.scales && ch.options.scales.xAxes && ch.options.scales.xAxes[0];
			return {
				tickColor: (x && x.ticks && x.ticks.fontColor) || '',
				gridColor: (x && x.gridLines && x.gridLines.color) || '',
			};
		})()`, &c)
		return c
	}

	t.Run("DefaultPalette", func(t *testing.T) {
		srvDefault := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srvDefault)
		b.Visit("/")
		b.WaitUntil("both graphs initialized", 0, func() (bool, string) {
			var n int
			b.Eval(`(window.syna.api.toArray('graphCharts') || []).length`, &n)
			return n == 2, fmt.Sprintf("count=%d", n)
		})
		whiteC := readColors(b, "chart-gwhite")
		if whiteC.GridColor != "rgba(0,0,0,0.1)" || whiteC.TickColor != "" {
			t.Fatalf("white graph should retain default light grid/ticks (not dark-surface overrides from body .bg-secondary): %+v", whiteC)
		}
		primC := readColors(b, "chart-gprim")
		if primC.GridColor != "rgba(255, 255, 255, 0.18)" || primC.TickColor == "" {
			t.Fatalf("default dark primary graph expected white gridlines and tick color, got %+v", primC)
		}
	})

	t.Run("LightCustomPrimary", func(t *testing.T) {
		srvLight := buildAndServeE2ESite(t, "", files, "\n[params.colors]\n  primary = \"#ffe066\"\n")
		b2 := testkit.NewSession(t, sharedDriver, srvLight)
		b2.Visit("/")
		b2.WaitUntil("light primary graphs initialized", 0, func() (bool, string) {
			var n int
			b2.Eval(`(window.syna.api.toArray('graphCharts') || []).length`, &n)
			return n == 2, fmt.Sprintf("count=%d", n)
		})
		lightPrimC := readColors(b2, "chart-gprim")
		if lightPrimC.GridColor != "rgba(0, 0, 0, 0.12)" || lightPrimC.TickColor != "#212529" {
			t.Fatalf("light custom primary graph expected dark grid/ticks, got %+v", lightPrimC)
		}
	})
}

func TestGraphResponsiveMobileNoHorizontalOverflow(t *testing.T) {
	b := newBrowser(t)
	b.SetViewport(1280, 900)
	b.Visit("/dev/colors/dev-graph/")
	b.WaitUntil("all 5 dev-graph charts rendered on desktop", 0, func() (bool, string) {
		var n int
		b.Eval(`(window.syna.api.toArray('graphCharts') || []).length`, &n)
		return n == 5, fmt.Sprintf("count=%d", n)
	})

	// Narrowing from desktop 1280px to mobile 375px must not leave 1140px horizontal overflow.
	b.SetViewport(375, 667)
	b.TriggerResize()
	b.WaitUntil("dev-graph fits 375px mobile viewport after resize", 0, func() (bool, string) {
		var st struct {
			ScrollW int     `json:"scrollW"`
			InnerW  int     `json:"innerW"`
			CanvasR float64 `json:"canvasR"`
		}
		b.Eval(`(() => {
			const c = document.getElementById('chart-graph-white');
			return {
				scrollW: document.documentElement.scrollWidth,
				innerW: window.innerWidth,
				canvasR: c ? c.getBoundingClientRect().right : 9999,
			};
		})()`, &st)
		return st.ScrollW <= st.InnerW && st.CanvasR <= float64(st.InnerW)+0.5, fmt.Sprintf("%+v", st)
	})
}
