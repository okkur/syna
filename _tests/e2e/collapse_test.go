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
	})

	t.Run("DocsCollapsibleListChevronToggleAndAnchorPassThrough", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/docs/")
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
