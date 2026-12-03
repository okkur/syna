package e2e

import (
	"fmt"
	"testing"
	"time"
)

func TestScroll(t *testing.T) {
	t.Run("Scroll/DisplayScrollToTopWhenScrolled", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		b.WaitHidden(".scroll-to-top")
		b.ScrollTo(0, 500)
		b.WaitVisible(".scroll-to-top")
	})

	t.Run("Scroll/ScrollToTopOnButtonClick", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		b.ScrollTo(0, 500)
		b.WaitVisible(".scroll-to-top")
		b.Click(".scroll-to-top")

		b.WaitUntil("window.scrollY == 0", 5*time.Second, func() (bool, string) {
			var y float64
			b.Eval("window.scrollY", &y)
			return y == 0, fmt.Sprintf("scrollY=%v", y)
		})
		b.WaitHidden(".scroll-to-top")
	})

	t.Run("Scroll/HighlightMatchingScrollSpyAnchor", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		var targetY float64
		b.Eval(`(() => {
			const target = Array.from(document.querySelectorAll('.fragment[id]')).find(
				el => el.id && el.getBoundingClientRect().top > 200
			);
			if (!target) throw new Error('no target fragment with top > 200');
			const spy = document.querySelector('.scroll-spy');
			const link = document.createElement('a');
			link.setAttribute('href', window.location.pathname + '#' + target.id);
			link.setAttribute('data-e2e', 'scroll-spy-target');
			const stale = document.createElement('a');
			stale.setAttribute('href', window.location.pathname + '#other');
			stale.setAttribute('data-e2e', 'scroll-spy-stale');
			stale.classList.add('active');
			spy.appendChild(link);
			spy.appendChild(stale);
			return target.getBoundingClientRect().top + window.scrollY - 20;
		})()`, &targetY)

		b.ScrollTo(0, int(targetY))
		b.WaitHasClass(`[data-e2e="scroll-spy-target"]`, "active")
		b.WaitNotHasClass(`[data-e2e="scroll-spy-stale"]`, "active")
	})

	t.Run("SidebarScroll/NotScrollableWhenNoOverflow", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sidebar-behavior/")
		b.SetViewport(1200, 1200)

		b.WaitUntil("sidebar clientHeight >= scrollHeight", 0, func() (bool, string) {
			var st struct {
				Client int `json:"client"`
				Scroll int `json:"scroll"`
			}
			b.Eval(`(() => {
				const el = document.querySelector('#content .content-sidebar-body');
				return { client: el.clientHeight, scroll: el.scrollHeight };
			})()`, &st)
			return st.Client >= st.Scroll, fmt.Sprintf("client=%d scroll=%d", st.Client, st.Scroll)
		})
	})

	t.Run("SidebarScroll/ScrollableWhenOverflows", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sidebar-behavior/")
		b.SetViewport(1200, 500)

		b.WaitUntil("sidebar clientHeight < scrollHeight", 0, func() (bool, string) {
			var st struct {
				Client int `json:"client"`
				Scroll int `json:"scroll"`
			}
			b.Eval(`(() => {
				const el = document.querySelector('#content .content-sidebar-body');
				return { client: el.clientHeight, scroll: el.scrollHeight };
			})()`, &st)
			return st.Client < st.Scroll, fmt.Sprintf("client=%d scroll=%d", st.Client, st.Scroll)
		})
	})
}
