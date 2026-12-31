package e2e

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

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
		b.WaitHidden(targetSel)

		b.Click(btnSel)
		b.WaitAttr(btnSel, "aria-expanded", "true")
		b.WaitNotHasClass(btnSel, "collapsed")
		b.WaitHasClass(targetSel, "show")
		b.WaitVisible(targetSel)

		b.Click(btnSel)
		b.WaitAttr(btnSel, "aria-expanded", "false")
		b.WaitHasClass(btnSel, "collapsed")
		b.WaitNotHasClass(targetSel, "show")
		b.WaitHidden(targetSel)

		b.SetViewport(375, 667)
		var mob struct {
			Checked  int      `json:"checked"`
			Failures []string `json:"failures"`
		}
		b.Eval(`(() => {
			const cards = Array.from(document.querySelectorAll('.faq .card'));
			const failures = [];
			for (const card of cards) {
				const hdr = card.querySelector('.card-header');
				const ws = hdr ? getComputedStyle(hdr).whiteSpace : '';
				const right = card.getBoundingClientRect().right;
				if (ws === 'nowrap') failures.push((hdr.id || hdr.textContent.trim()) + ': nowrap');
				if (right > window.innerWidth + 0.5) failures.push((hdr.id || '') + ': right=' + right.toFixed(1) + ' > ' + window.innerWidth);
			}
			return { checked: cards.length, failures };
		})()`, &mob)
		if mob.Checked == 0 || len(mob.Failures) > 0 {
			t.Fatalf("FAQ mobile overflow/nowrap regression (checked=%d): %v", mob.Checked, mob.Failures)
		}
	})

	t.Run("DocsCollapsibleListChevronToggleAndAnchorPassThrough", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/docs/")
		b.WaitCount(".content-sidebar .pagination", 0)
		b.WaitCountGreaterThan(".content-sidebar a", 10)
		b.WaitCountGreaterThan(`[data-toggle="collapse"][data-add-collapse] .syna-collapse-icon`, 0)

		const titleSel = `[data-toggle="collapse"][data-add-collapse]`
		var targetSel string
		b.Eval(`document.querySelector('[data-toggle="collapse"][data-add-collapse]').getAttribute('data-target') || ''`, &targetSel)
		if targetSel == "" {
			t.Fatal("docs collapsible list missing data-target")
		}

		b.WaitNotHasClass(targetSel, "show")
		b.WaitHidden(targetSel)

		b.Click(titleSel)
		b.WaitHasClass(targetSel, "show")
		b.WaitVisible(targetSel)

		b.Eval(`(() => {
			const toggle = document.querySelector('[data-toggle="collapse"][data-add-collapse]');
			const link = toggle.closest('article').querySelector('.article-title a');
			link.setAttribute('data-e2e-article-link', '1');
			link.addEventListener('click', (e) => e.preventDefault(), { once: true });
		})()`, nil)
		b.Click(`[data-e2e-article-link="1"]`)
		b.WaitHasClass(targetSel, "show")
		b.WaitVisible(targetSel)

		b.Click(titleSel)
		b.WaitNotHasClass(targetSel, "show")
		b.WaitHidden(targetSel)
	})

	t.Run("ListShowcaseCollapsiblePostSummary", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/list/")
		b.WaitCountGreaterThan(`#list-collapsible [data-toggle="collapse"][data-add-collapse] .syna-collapse-icon`, 0)

		const titleSel = `#list-collapsible [data-toggle="collapse"][data-add-collapse]`
		var targetSel string
		b.Eval(`document.querySelector('#list-collapsible [data-toggle="collapse"][data-add-collapse]').getAttribute('data-target') || ''`, &targetSel)
		if targetSel == "" {
			t.Fatal("#list-collapsible missing data-target")
		}

		b.WaitNotHasClass(targetSel, "show")
		b.WaitHidden(targetSel)

		b.Click(titleSel)
		b.WaitHasClass(targetSel, "show")
		b.WaitVisible(targetSel)

		b.Click(titleSel)
		b.WaitNotHasClass(targetSel, "show")
		b.WaitHidden(targetSel)
	})

	t.Run("InitiallyExpandedCollapsesOnFirstClickAndMissingTargetIsSafe", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/faq/")
		b.WaitCountGreaterThan(`.faq [data-toggle="collapse"]`, 0)

		var targetSel string
		b.Eval(`(() => {
			const btn = document.querySelector('.faq [data-toggle="collapse"]');
			const sel = btn.getAttribute('data-target');
			const target = document.querySelector(sel);
			target.classList.add('show');
			btn.setAttribute('aria-expanded', 'false');
			return sel;
		})()`, &targetSel)
		b.WaitHasClass(targetSel, "show")

		// First click must collapse an already-visible .collapse.show even if aria-expanded started false.
		b.Click(`.faq [data-toggle="collapse"]`)
		b.WaitNotHasClass(targetSel, "show")
		b.WaitAttr(`.faq [data-toggle="collapse"]`, "aria-expanded", "false")

		// Missing data-target or nonexistent target must not throw.
		b.Eval(`(() => {
			const btn = document.querySelector('.faq [data-toggle="collapse"]');
			btn.removeAttribute('data-target');
			btn.click();
			btn.setAttribute('data-target', '#does-not-exist-collapse');
			btn.click();
		})()`, nil)
	})

	t.Run("ListCollapsibleAndFAQKeyboardToggle", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/list/")
		const titleSel = `#list-collapsible [data-toggle="collapse"][data-add-collapse]`
		b.WaitCountGreaterThan(titleSel+` .syna-collapse-icon`, 0)
		b.WaitAttr(titleSel, "aria-expanded", "false")

		var controlsID string
		b.Eval(`document.querySelector('#list-collapsible [data-toggle="collapse"][data-add-collapse]').getAttribute('aria-controls') || ''`, &controlsID)
		if controlsID == "" {
			t.Fatal("collapsible list toggle missing aria-controls")
		}
		targetSel := "#" + controlsID
		b.WaitNotHasClass(targetSel, "show")

		b.Focus(titleSel)
		b.PressKey("Enter", false)
		b.WaitHasClass(targetSel, "show")
		b.WaitAttr(titleSel, "aria-expanded", "true")

		b.PressKey(" ", false)
		b.WaitNotHasClass(targetSel, "show")
		b.WaitAttr(titleSel, "aria-expanded", "false")

		b.Visit("/fragments/faq/")
		const faqBtn = `.faq [data-toggle="collapse"]`
		b.WaitCountGreaterThan(faqBtn, 0)
		var faqTarget string
		b.Eval(`document.querySelector('.faq [data-toggle="collapse"]').getAttribute('data-target') || ''`, &faqTarget)
		if faqTarget == "" {
			t.Fatal("FAQ collapse button missing data-target")
		}
		b.Focus(faqBtn)
		b.PressKey("Enter", false)
		b.WaitAttr(faqBtn, "aria-expanded", "true")
		b.WaitHasClass(faqTarget, "show")
		b.WaitVisible(faqTarget)
		b.PressKey(" ", false)
		b.WaitAttr(faqBtn, "aria-expanded", "false")
		b.WaitNotHasClass(faqTarget, "show")
		b.WaitHidden(faqTarget)
	})

	t.Run("DigitLeadingFAQAndListIDsToggleAndEmptyItemStaysStripped", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/01-faq.md":      "+++\nfragment = \"faq\"\nweight = 10\ntitle = \"FAQ\"\n+++\n",
			"content/_index/01-faq/q1.md":   "+++\nweight = 10\ntitle = \"Question 1\"\n+++\nAnswer 1\n",
			"content/_index/01-list.md":         "+++\nfragment = \"list\"\nweight = 20\nsection = \"docs\"\nlayout = \"compact\"\ncollapsible = true\n+++\n",
			"content/_index/01-list-toc.md":     "+++\nfragment = \"toc\"\nslot = \"01-list/after-item\"\nweight = 10\n+++\n",
			"content/docs/_index.md":            "+++\ntitle = \"Docs\"\n+++\n",
			"content/docs/with-body/index.md":   "+++\ntitle = \"WithBody\"\n+++\n",
			"content/docs/with-body/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"WithBody\"\n+++\n## Section A\n\nAlpha\n\n## Section B\n\nBeta\n",
			"content/docs/empty/index.md":       "+++\ntitle = \"EmptyItem\"\n+++\n",
			"content/docs/empty/content.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EmptyItem\"\n+++\nPlain text without headings.\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		const faqBtn = `[id="01-faq"] [data-toggle="collapse"]`
		b.WaitCount(faqBtn, 1)
		b.Click(faqBtn)
		b.WaitAttr(faqBtn, "aria-expanded", "true")
		b.Click(faqBtn)
		b.WaitAttr(faqBtn, "aria-expanded", "false")

		// Empty collapsible item must have role/aria-expanded/data-toggle stripped (or if it has children, clicking must not throw).
		const withBodyBtn = `[id="01-list"] [data-toggle="collapse"][data-add-collapse]`
		b.WaitCountGreaterThan(withBodyBtn, 0)
		b.Eval(`(() => {
			const h = Array.from(document.querySelectorAll('[id="01-list"] .article-title')).find(el => el.textContent.includes('WithBody'));
			h.querySelector('button.collapse-toggle').click();
		})()`, nil)
		b.WaitUntil("WithBody item expands", 0, func() (bool, string) {
			var expanded string
			b.Eval(`Array.from(document.querySelectorAll('[id="01-list"] .article-title')).find(el => el.textContent.includes('WithBody')).querySelector('button.collapse-toggle').getAttribute('aria-expanded') || ''`, &expanded)
			return expanded == "true", expanded
		})

		// Verify collapse.js automatically stripped the REAL EmptyItem's toggle button without any manual mutation,
		// and clicking it neither re-adds ARIA/toggle attributes nor shows an empty collapse body.
		var emptyState struct {
			Found         bool   `json:"found"`
			CollapseEmpty string `json:"collapseEmpty"`
			Hidden        bool   `json:"hidden"`
			HasAria       bool   `json:"hasAria"`
			HasRole       bool   `json:"hasRole"`
			HasDataToggle bool   `json:"hasDataToggle"`
			HasShow       bool   `json:"hasShow"`
		}
		b.Eval(`(() => {
			const art = Array.from(document.querySelectorAll('[id="01-list"] article')).find(el => el.textContent.includes('EmptyItem'));
			if (!art) return { found: false };
			const btn = art.querySelector('button.collapse-toggle');
			const body = art.querySelector('.collapse');
			if (!btn) return { found: false };
			btn.click();
			return {
				found: true,
				collapseEmpty: btn.dataset.collapseEmpty || '',
				hidden: btn.classList.contains('d-none'),
				hasAria: btn.hasAttribute('aria-expanded') || btn.hasAttribute('aria-controls'),
				hasRole: btn.hasAttribute('role'),
				hasDataToggle: btn.hasAttribute('data-toggle'),
				hasShow: Boolean(body && body.classList.contains('show')),
			};
		})()`, &emptyState)
		if !emptyState.Found || emptyState.CollapseEmpty != "true" || !emptyState.Hidden ||
			emptyState.HasAria || emptyState.HasRole || emptyState.HasDataToggle || emptyState.HasShow {
			t.Fatalf("real EmptyItem toggle was not cleanly stripped by collapse.js: %+v", emptyState)
		}
	})

	t.Run("FAQDataParentClosesSibling", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":       "+++\ntitle = \"FAQ\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/faq.md":   "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
			"content/_index/faq/q1.md": "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
			"content/_index/faq/q2.md": "+++\nweight = 20\ntitle = \"Q2\"\n+++\nA2\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Click("#faq-q1")
		b.WaitHasClass("#faq-q1-collapse", "show")
		b.WaitAttr("#faq-q1", "aria-expanded", "true")
		b.Click("#faq-q2")
		b.WaitHasClass("#faq-q2-collapse", "show")
		b.WaitAttr("#faq-q2", "aria-expanded", "true")
		b.WaitNotHasClass("#faq-q1-collapse", "show")
		b.WaitAttr("#faq-q1", "aria-expanded", "false")
	})

	t.Run("DocsSidebarCompactCollapsibleTOCToggles", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
			"content/docs/_index.md":         "+++\ntitle = \"Docs\"\n+++\n",
			"content/docs/_global/index.md":  "+++\nheadless = true\n+++\n",
			"content/docs/_global/sidebar.md": "+++\nfragment = \"list\"\nslot = \"content/sidebar\"\nweight = 10\nsection = \"docs\"\nlayout = \"compact\"\ncollapsible = true\ncount = 100\n+++\n",
			"content/docs/_global/toc.md":     "+++\nfragment = \"toc\"\nslot = \"sidebar/after-item\"\nweight = 0\n+++\n",
			"content/docs/alpha/index.md":     "+++\ntitle = \"Alpha Doc\"\n+++\n",
			"content/docs/alpha/content.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Alpha Doc\"\n[sidebar]\n  sticky = true\n+++\n## Alpha One\n\nText\n\n## Alpha Two\n\nText\n",
			"content/docs/beta/index.md":      "+++\ntitle = \"Beta Doc\"\n+++\n",
			"content/docs/beta/content.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Beta Doc\"\n[sidebar]\n  sticky = true\n+++\n## Beta One\n\nText\n\n## Beta Two\n\nText\n",
		}, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/docs/alpha/")

		// Active page starts expanded with its ToC visible.
		b.WaitUntil("Alpha Doc expanded with ToC", 0, func() (bool, string) {
			var state string
			b.Eval(`(() => {
				const art = Array.from(document.querySelectorAll('#sidebar article')).find(el => el.textContent.includes('Alpha Doc'));
				if (!art) return 'missing';
				const btn = art.querySelector('button.collapse-toggle');
				const col = art.querySelector('.collapse');
				return (btn && btn.getAttribute('aria-expanded') === 'true' && col && col.classList.contains('show') && col.textContent.includes('Alpha One')) ? 'ok' : 'not-expanded';
			})()`, &state)
			return state == "ok", state
		})

		// Toggle sibling Beta Doc open, then closed.
		b.Eval(`(() => {
			const art = Array.from(document.querySelectorAll('#sidebar article')).find(el => el.textContent.includes('Beta Doc'));
			art.querySelector('button.collapse-toggle').click();
		})()`, nil)
		b.WaitUntil("Beta Doc expands", 0, func() (bool, string) {
			var state string
			b.Eval(`(() => {
				const art = Array.from(document.querySelectorAll('#sidebar article')).find(el => el.textContent.includes('Beta Doc'));
				const btn = art.querySelector('button.collapse-toggle');
				const col = art.querySelector('.collapse');
				return (btn && btn.getAttribute('aria-expanded') === 'true' && col && col.classList.contains('show') && col.textContent.includes('Beta One')) ? 'ok' : 'closed';
			})()`, &state)
			return state == "ok", state
		})
		b.Eval(`(() => {
			const art = Array.from(document.querySelectorAll('#sidebar article')).find(el => el.textContent.includes('Beta Doc'));
			art.querySelector('button.collapse-toggle').click();
		})()`, nil)
		b.WaitUntil("Beta Doc collapses", 0, func() (bool, string) {
			var state string
			b.Eval(`(() => {
				const art = Array.from(document.querySelectorAll('#sidebar article')).find(el => el.textContent.includes('Beta Doc'));
				const btn = art.querySelector('button.collapse-toggle');
				const col = art.querySelector('.collapse');
				return (btn && btn.getAttribute('aria-expanded') === 'false' && col && !col.classList.contains('show')) ? 'ok' : 'open';
			})()`, &state)
			return state == "ok", state
		})
	})
}
