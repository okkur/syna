package e2e

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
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

		b.ScrollTo(0, 0)
		b.WaitUntil("sticky sidebar paddingTop resets at scrollY=0", 0, func() (bool, string) {
			var pad int
			b.Eval(`parseInt(getComputedStyle(document.querySelector('.content-sidebar .sticky-top')).paddingTop, 10)`, &pad)
			return pad == before.InitialPadding, fmt.Sprintf("pad=%d want=%d", pad, before.InitialPadding)
		})
	})

	t.Run("ContentSidebar/DoesNotStickWhenBothNotSticky", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-not-sticky/")
		b.ScrollTo(0, 500)

		b.WaitUntil("non-sticky sidebar title scrolls off-screen", 0, func() (bool, string) {
			var st struct {
				TitleY       float64 `json:"titleY"`
				HasStickyTop bool    `json:"hasStickyTop"`
			}
			b.Eval(`(() => {
				const title = document.querySelector('.content-sidebar > .content-sidebar-title');
				const sidebar = title ? title.closest('.content-sidebar') : null;
				return {
					titleY: title ? title.getBoundingClientRect().y : 999,
					hasStickyTop: Boolean(sidebar && sidebar.querySelector('.sticky-top')),
				};
			})()`, &st)
			return st.TitleY < 0 && !st.HasStickyTop, fmt.Sprintf("%+v", st)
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

	t.Run("MultipleStickyNavsStackVerticallyAndAdjustSidebar", func(t *testing.T) {
		longBody := strings.Repeat("Paragraph of filler content for scrolling.\n\n", 40)
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/nav1.md":    "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\nbackground = \"dark\"\n[asset]\n  text = \"NAV_ONE\"\n+++\n",
			"content/_index/nav2.md":    "+++\nfragment = \"nav\"\nweight = 2\nsticky = true\nbackground = \"secondary\"\n[asset]\n  text = \"NAV_TWO\"\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Main\"\n[sidebar]\n  sticky = true\n  title = \"Sidebar\"\n+++\n" + longBody,
			"content/_index/sidebar.md": "+++\nfragment = \"content\"\nslot = \"content/sidebar\"\nweight = 10\n+++\nSidebar text.\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))
		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.ScrollTo(0, 400)

		b.WaitUntil("two sticky navs stack and sidebar clears nav2", 0, func() (bool, string) {
			var st struct {
				Nav1Top    float64 `json:"nav1Top"`
				Nav1Bottom float64 `json:"nav1Bottom"`
				Nav2Top    float64 `json:"nav2Top"`
				Nav2Bottom float64 `json:"nav2Bottom"`
				TitleY     float64 `json:"titleY"`
				HeaderH    int     `json:"headerH"`
			}
			b.Eval(`(() => {
				const n1 = document.querySelector('#nav1').getBoundingClientRect();
				const n2 = document.querySelector('#nav2').getBoundingClientRect();
				const t = document.querySelector('.content-sidebar .sticky-top .content-sidebar-title').getBoundingClientRect();
				const hh = parseInt(getComputedStyle(document.documentElement).getPropertyValue('--header-height'), 10) || 0;
				return { nav1Top: n1.top, nav1Bottom: n1.bottom, nav2Top: n2.top, nav2Bottom: n2.bottom, titleY: t.y, headerH: hh };
			})()`, &st)
			ok := math.Abs(st.Nav1Top) <= 1 && math.Abs(st.Nav2Top-st.Nav1Bottom) <= 2 &&
				st.TitleY >= st.Nav2Bottom-1 && st.HeaderH >= int(math.Round(st.Nav2Bottom))-2
			return ok, fmt.Sprintf("%+v", st)
		})
	})

	t.Run("ExampleSiteMultiStickyNavFooterCopyrightPage", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sticky/nav-multiple-sticky/")
		b.WaitCount("nav.fragment[data-sticky-nav='true']", 2)
		b.WaitCount("section.fragment.footer", 2)
		b.WaitCount("footer.fragment", 2)

		b.ScrollTo(0, 400)
		b.WaitUntil("exampleSite stacked sticky navs position cleanly", 0, func() (bool, string) {
			var st struct {
				Top0    float64 `json:"top0"`
				Bottom0 float64 `json:"bottom0"`
				Top1    float64 `json:"top1"`
			}
			b.Eval(`(() => {
				const navs = document.querySelectorAll('nav.fragment[data-sticky-nav="true"]');
				const r0 = navs[0].getBoundingClientRect();
				const r1 = navs[1].getBoundingClientRect();
				return { top0: r0.top, bottom0: r0.bottom, top1: r1.top };
			})()`, &st)
			return math.Abs(st.Top0) <= 1 && math.Abs(st.Top1-st.Bottom0) <= 2, fmt.Sprintf("%+v", st)
		})
	})
}
