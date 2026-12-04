package e2e

import "testing"

func TestCollapseFAQAndDocsList(t *testing.T) {
	t.Run("FAQCollapseOpenAndClose", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/faq/")
		b.WaitCountGreaterThan(`.faq [data-toggle="collapse"]`, 0)

		type faqState struct {
			AriaExpanded string `json:"ariaExpanded"`
			HasCollapsed bool   `json:"hasCollapsed"`
			TargetShow   bool   `json:"targetShow"`
		}
		getState := func() faqState {
			var st faqState
			b.Eval(`(() => {
				const btn = document.querySelector('.faq [data-toggle="collapse"]');
				const target = document.querySelector(btn.getAttribute('data-target'));
				return {
					ariaExpanded: btn.getAttribute('aria-expanded') || '',
					hasCollapsed: btn.classList.contains('collapsed'),
					targetShow: target.classList.contains('show'),
				};
			})()`, &st)
			return st
		}

		before := getState()
		if before.AriaExpanded != "false" || before.TargetShow {
			t.Fatalf("FAQ initial state = %+v", before)
		}

		b.Click(`.faq [data-toggle="collapse"]`)
		open := getState()
		if open.AriaExpanded != "true" || open.HasCollapsed || !open.TargetShow {
			t.Fatalf("FAQ open state = %+v", open)
		}

		b.Click(`.faq [data-toggle="collapse"]`)
		closed := getState()
		if closed.AriaExpanded != "false" || !closed.HasCollapsed || closed.TargetShow {
			t.Fatalf("FAQ closed state = %+v", closed)
		}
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
