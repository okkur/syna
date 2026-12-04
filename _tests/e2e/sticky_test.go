package e2e

import (
	"fmt"
	"math"
	"testing"
)

func TestSticky(t *testing.T) {
	t.Run("Navbar/SticksToTopWhenStickyTrue", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-sticky/")
		b.ScrollTo(0, 300)

		b.WaitUntil("#nav rect.y ~= 0", 0, func() (bool, string) {
			var y float64
			b.Eval("document.querySelector('#nav').getBoundingClientRect().y", &y)
			return math.Abs(y) <= 0.5, fmt.Sprintf("y=%v", y)
		})
	})

	t.Run("Navbar/DoesNotStickWhenStickyFalse", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-not-sticky/")
		b.ScrollTo(0, 300)

		b.WaitUntil("#nav rect.y < 0", 0, func() (bool, string) {
			var y float64
			b.Eval("document.querySelector('#nav').getBoundingClientRect().y", &y)
			return y < 0, fmt.Sprintf("y=%v", y)
		})
	})

	t.Run("ContentSidebar/SticksToTopWhenNavNotStickyAndSidebarSticky", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-not-sticky/")
		b.ScrollTo(0, 500)

		b.WaitUntil(".content-sidebar .sticky-top rect.y ~= 0", 0, func() (bool, string) {
			var y float64
			b.Eval("document.querySelector('.content-sidebar .sticky-top').getBoundingClientRect().y", &y)
			return math.Abs(y) <= 0.5, fmt.Sprintf("y=%v", y)
		})
	})

	t.Run("ContentSidebar/SticksBelowNavbarWhenBothSticky", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-sticky/")

		var before struct {
			InitialPadding int `json:"initialPadding"`
			HeaderHeight   int `json:"headerHeight"`
		}
		b.Eval(`(() => {
			const sticky = document.querySelector('.content-sidebar .sticky-top');
			return {
				initialPadding: parseInt(getComputedStyle(sticky).paddingTop, 10),
				headerHeight: parseInt(getComputedStyle(document.documentElement).getPropertyValue('--header-height'), 10)
			};
		})()`, &before)
		if before.HeaderHeight <= 0 {
			t.Fatalf("expected positive --header-height on sticky nav page, got %d", before.HeaderHeight)
		}
		expectedOffset := before.InitialPadding + before.HeaderHeight

		b.ScrollTo(0, 500)

		b.WaitUntil("sticky sidebar title sits below sticky navbar", 0, func() (bool, string) {
			var st struct {
				NavBottom float64 `json:"navBottom"`
				TitleY    float64 `json:"titleY"`
			}
			b.Eval(`(() => {
				const nav = document.querySelector('#nav');
				const title = document.querySelector('.content-sidebar .sticky-top .content-sidebar-title');
				return {
					navBottom: nav.getBoundingClientRect().bottom,
					titleY: title.getBoundingClientRect().y
				};
			})()`, &st)
			rounded := int(math.Round(st.TitleY))
			return rounded == expectedOffset && st.TitleY >= st.NavBottom,
				fmt.Sprintf("roundedTitleY=%d expectedOffset=%d navBottom=%v", rounded, expectedOffset, st.NavBottom)
		})
	})

	t.Run("ContentSidebar/DoesNotStickWhenBothNotSticky", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-not-sticky/")
		b.ScrollTo(0, 500)

		b.WaitUntil(".content-sidebar:nth-child(1) rect.y < 0", 0, func() (bool, string) {
			var y float64
			b.Eval("document.querySelector('.content-sidebar:nth-child(1)').getBoundingClientRect().y", &y)
			return y < 0, fmt.Sprintf("y=%v", y)
		})
	})

	t.Run("ContentSidebar/DoesNotStickToNavbarWhenNavStickyAndSidebarNotSticky", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-sticky/")
		b.ScrollTo(0, 500)

		b.WaitUntil(".content-sidebar > .content-sidebar-title rect.y < 0", 0, func() (bool, string) {
			var y float64
			b.Eval("document.querySelector('.content-sidebar > .content-sidebar-title').getBoundingClientRect().y", &y)
			return y < 0, fmt.Sprintf("y=%v", y)
		})
	})
}
