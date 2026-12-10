package e2e

import "testing"

func TestCollapseFAQAndDocsList(t *testing.T) {
	t.Run("FAQCollapseOpenAndClose", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/faq/")
		const btnSel = `.faq [data-toggle="collapse"]`
		b.WaitCountGreaterThan(btnSel, 0)

		var targetSel string
		b.Eval(`document.querySelector('.faq [data-toggle="collapse"]').getAttribute('data-target') || ''`, &targetSel)
		if targetSel == "" {
			t.Fatal("FAQ collapse button missing data-target")
		}

		b.WaitAttr(btnSel, "aria-expanded", "false")
		b.WaitNotHasClass(targetSel, "show")

		b.Click(btnSel)
		b.WaitAttr(btnSel, "aria-expanded", "true")
		b.WaitNotHasClass(btnSel, "collapsed")
		b.WaitHasClass(targetSel, "show")

		b.Click(btnSel)
		b.WaitAttr(btnSel, "aria-expanded", "false")
		b.WaitHasClass(btnSel, "collapsed")
		b.WaitNotHasClass(targetSel, "show")

		b.SetViewport(375, 667)
		var mob struct {
			WhiteSpace string  `json:"whiteSpace"`
			CardRight  float64 `json:"cardRight"`
			WinWidth   float64 `json:"winWidth"`
		}
		b.Eval(`({
			whiteSpace: getComputedStyle(document.querySelector('.faq .card .card-header')).whiteSpace,
			cardRight: document.querySelector('.faq .card').getBoundingClientRect().right,
			winWidth: window.innerWidth,
		})`, &mob)
		if mob.WhiteSpace == "nowrap" || mob.CardRight > mob.WinWidth+0.5 {
			t.Fatalf("FAQ mobile overflow/nowrap regression: %+v", mob)
		}
	})

	t.Run("DocsCollapsibleListChevronToggleAndAnchorPassThrough", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/docs/")
		b.WaitCount(".content-sidebar .pagination", 0)
		b.WaitCountGreaterThan(".content-sidebar a", 10)
		b.WaitCountGreaterThan(`[data-toggle="collapse"][data-add-collapse] .fa-chevron-down`, 0)

		var st struct {
			Before           bool `json:"before"`
			AfterOpen        bool `json:"afterOpen"`
			AfterAnchorClick bool `json:"afterAnchorClick"`
			AfterClose       bool `json:"afterClose"`
		}
		b.Eval(`(() => {
			const titleEl = document.querySelector('[data-toggle="collapse"][data-add-collapse]');
			const target = document.querySelector(titleEl.getAttribute('data-target'));
			const before = target.classList.contains('show');
			titleEl.click();
			const afterOpen = target.classList.contains('show');
			const anchor = titleEl.querySelector('a');
			anchor.addEventListener('click', (e) => e.preventDefault(), { once: true });
			anchor.click();
			const afterAnchorClick = target.classList.contains('show');
			titleEl.click();
			const afterClose = target.classList.contains('show');
			return { before, afterOpen, afterAnchorClick, afterClose };
		})()`, &st)
		if st.Before || !st.AfterOpen || !st.AfterAnchorClick || st.AfterClose {
			t.Fatalf("unexpected docs collapsible list state: %+v", st)
		}
	})
}
