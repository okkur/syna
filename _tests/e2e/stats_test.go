package e2e

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestStatsE2E(t *testing.T) {
	t.Run("ResponsiveFourColumnGridAndEqualHeights", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/stats/")

		// Both the card and flat 4-column KPI strips render on the page without an embedded graph.
		b.WaitCount("#stats .syna-stats__item", 4)
		b.WaitCount("#stats-flat .syna-stats__item", 4)
		var hasGraph bool
		b.Eval(`document.querySelector('#stats-graph') !== null`, &hasGraph)
		if hasGraph {
			t.Fatalf("expected #stats-graph to not be present on /fragments/stats/")
		}

		type rect struct {
			Top    float64 `json:"top"`
			Left   float64 `json:"left"`
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
		}

		readRects := func() []rect {
			var rects []rect
			b.Eval(`Array.from(document.querySelectorAll('#stats .syna-stat-card')).map(el => {
				const r = el.getBoundingClientRect();
				return { top: Math.round(r.top), left: Math.round(r.left), width: Math.round(r.width), height: Math.round(r.height) };
			})`, &rects)
			if len(rects) != 4 {
				t.Fatalf("expected 4 stat cards, got %d", len(rects))
			}
			return rects
		}

		// Desktop (1280x800): 4 columns in a single row with equal heights.
		b.SetViewport(1280, 800)
		desktop := readRects()
		for i := 1; i < len(desktop); i++ {
			if math.Abs(desktop[i].Top-desktop[0].Top) > 2 {
				t.Fatalf("desktop: expected all 4 KPI cards on one row, got tops %v", desktop)
			}
			if math.Abs(desktop[i].Height-desktop[0].Height) > 2 {
				t.Fatalf("desktop: expected equal card heights, got %v", desktop)
			}
			if desktop[i].Left <= desktop[i-1].Left {
				t.Fatalf("desktop: expected cards ordered left-to-right, got %v", desktop)
			}
		}

		// Tablet (768x900): 2 columns x 2 rows.
		b.SetViewport(768, 900)
		tablet := readRects()
		if math.Abs(tablet[0].Top-tablet[1].Top) > 2 || math.Abs(tablet[2].Top-tablet[3].Top) > 2 {
			t.Fatalf("tablet: expected 2 cards per row, got %v", tablet)
		}
		if tablet[2].Top <= tablet[0].Top+10 {
			t.Fatalf("tablet: expected second row below first row, got %v", tablet)
		}

		// Mobile (375x812): 1 column stacked vertically.
		b.SetViewport(375, 812)
		mobile := readRects()
		for i := 1; i < len(mobile); i++ {
			if mobile[i].Top <= mobile[i-1].Top+10 {
				t.Fatalf("mobile: expected stacked single column, got %v", mobile)
			}
		}
	})

	t.Run("FlatTrendPillContrastWithoutBodyLeak", func(t *testing.T) {
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
		}
		weight := 10
		for _, bg := range []string{"light", "white", "secondary", "dark", "primary"} {
			files[fmt.Sprintf("content/_index/stats-%s.md", bg)] = fmt.Sprintf(
				"+++\nfragment = \"stats\"\nweight = %d\nbackground = %q\nstyle = \"flat\"\ncolumns = 3\n"+
					"[[metrics]]\n  value = \"10\"\n  label = \"Pos\"\n  trend = \"+5%%\"\n  trend_direction = \"up\"\n"+
					"[[metrics]]\n  value = \"20\"\n  label = \"Neg\"\n  trend = \"-5%%\"\n  trend_direction = \"down\"\n"+
					"[[metrics]]\n  value = \"30\"\n  label = \"Neu\"\n  trend = \"0%%\"\n  trend_direction = \"neutral\"\n+++\n",
				weight, bg,
			)
			weight += 10
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		var results []struct {
			BG    string  `json:"bg"`
			Kind  string  `json:"kind"`
			Color string  `json:"color"`
			Ratio float64 `json:"ratio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const out = [];
			for (const bg of ['light', 'white', 'secondary', 'dark', 'primary']) {
				for (const kind of ['positive', 'negative', 'neutral']) {
					const el = document.querySelector('#stats-' + bg + ' .syna-stat__trend--' + kind);
					const ebg = effectiveBg(el);
					const fg = blend(parseRGBA(getComputedStyle(el).color), ebg);
					out.push({ bg, kind, color: getComputedStyle(el).color, ratio: ratio(fg, ebg) });
				}
			}
			return out;
		})()`, &results)

		darkColors := map[string]string{
			"positive": "rgb(167, 243, 208)",
			"negative": "rgb(254, 202, 202)",
			"neutral":  "rgb(248, 249, 250)",
		}
		for _, r := range results {
			if r.Ratio < 4.5 {
				t.Errorf("stats-%s %s trend pill contrast = %.2f (color=%s), want >= 4.5", r.BG, r.Kind, r.Ratio, r.Color)
			}
			switch r.BG {
			case "light", "white":
				if r.Color == darkColors[r.Kind] {
					t.Errorf("stats-%s %s trend pill leaked dark-surface color %s from body.bg-secondary", r.BG, r.Kind, r.Color)
				}
			case "secondary", "dark", "primary":
				if r.Color != darkColors[r.Kind] {
					t.Errorf("stats-%s %s trend pill color = %q, want %q", r.BG, r.Kind, r.Color, darkColors[r.Kind])
				}
			}
		}
	})

	t.Run("LinkedCardFocusVisibleContrastUnderPrimaryBody", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/stats-light.md": "+++\nfragment = \"stats\"\nweight = 10\nbackground = \"light\"\n[[metrics]]\n  value = \"1\"\n  label = \"Light\"\n  url = \"#docs\"\n+++\n",
			"content/_index/stats-pri.md":   "+++\nfragment = \"stats\"\nweight = 20\nbackground = \"primary\"\n[[metrics]]\n  value = \"2\"\n  label = \"Primary\"\n  url = \"#docs\"\n+++\n",
		}, "\n[params.style]\n  background = \"primary\"\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		pressTab := func() {
			t.Helper()
			if _, err := sharedDriver.SendCmd("Input.dispatchKeyEvent", map[string]any{
				"type":                  "keyDown",
				"key":                   "Tab",
				"code":                  "Tab",
				"windowsVirtualKeyCode": 9,
			}); err != nil {
				t.Fatalf("dispatch Tab keyDown: %v", err)
			}
			if _, err := sharedDriver.SendCmd("Input.dispatchKeyEvent", map[string]any{
				"type":                  "keyUp",
				"key":                   "Tab",
				"code":                  "Tab",
				"windowsVirtualKeyCode": 9,
			}); err != nil {
				t.Fatalf("dispatch Tab keyUp: %v", err)
			}
		}

		pressTab()
		b.WaitCSS("#stats-light div.syna-stat-card--link", "border-top-color", "rgb(0, 131, 143)")
		var lightFocus struct {
			Focused        bool   `json:"focused"`
			OutlineColor   string `json:"outlineColor"`
			BorderTopColor string `json:"borderTopColor"`
		}
		b.Eval(`(() => {
			const el = document.querySelector('#stats-light div.syna-stat-card--link');
			const cs = getComputedStyle(el);
			return {
				focused: Boolean(el.querySelector('.syna-stat__link:focus-visible')),
				outlineColor: cs.outlineColor,
				borderTopColor: cs.borderTopColor,
			};
		})()`, &lightFocus)
		if !lightFocus.Focused || lightFocus.OutlineColor != "rgb(0, 131, 143)" || !strings.EqualFold(lightFocus.BorderTopColor, "rgb(0, 131, 143)") {
			t.Fatalf("stats-light focus-visible leaked body.bg-primary style: %+v", lightFocus)
		}

		pressTab()
		b.WaitCSS("#stats-pri div.syna-stat-card--link", "border-top-color", "rgb(255, 255, 255)")
		var priFocus struct {
			Focused        bool   `json:"focused"`
			OutlineColor   string `json:"outlineColor"`
			BorderTopColor string `json:"borderTopColor"`
		}
		b.Eval(`(() => {
			const el = document.querySelector('#stats-pri div.syna-stat-card--link');
			const cs = getComputedStyle(el);
			return {
				focused: Boolean(el.querySelector('.syna-stat__link:focus-visible')),
				outlineColor: cs.outlineColor,
				borderTopColor: cs.borderTopColor,
			};
		})()`, &priFocus)
		if !priFocus.Focused || priFocus.OutlineColor != "rgb(255, 255, 255)" || !strings.EqualFold(priFocus.BorderTopColor, "rgb(255, 255, 255)") {
			t.Fatalf("stats-pri focus-visible check failed: %+v", priFocus)
		}
	})

	t.Run("MinifiedFlatStatsRowStartBordersRemoved", func(t *testing.T) {
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Stats\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/stats.md": "+++\nfragment = \"stats\"\nweight = 10\nstyle = \"flat\"\ncolumns = 2\n" +
				"[[metrics]]\n  value = \"1\"\n  label = \"A\"\n" +
				"[[metrics]]\n  value = \"2\"\n  label = \"B\"\n" +
				"[[metrics]]\n  value = \"3\"\n  label = \"C\"\n" +
				"[[metrics]]\n  value = \"4\"\n  label = \"D\"\n+++\n",
		}, testkit.WithArgs("--minify"), testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		defer func() { _ = srv.Stop() }()

		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 800)
		b.Visit("/")
		var borders []string
		b.Eval(`Array.from(document.querySelectorAll('#stats .syna-stat-card')).map(el => getComputedStyle(el).borderLeftWidth)`, &borders)
		if len(borders) != 4 || borders[0] != "0px" || borders[1] == "0px" || borders[2] != "0px" || borders[3] == "0px" {
			t.Fatalf("unexpected minified flat 2-col border-left-width values: %v (want [0px >0px 0px >0px])", borders)
		}
	})
}
