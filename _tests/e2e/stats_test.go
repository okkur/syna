package e2e

import (
	"math"
	"testing"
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
}
