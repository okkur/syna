package e2e

import (
	"fmt"
	"strings"
	"testing"
	"time"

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
		// did not attach .syna-collapse-row to its .article-title, and clicking either the button or row neither
		// re-adds ARIA/toggle attributes nor shows an empty collapse body.
		var emptyState struct {
			Found         bool   `json:"found"`
			CollapseEmpty string `json:"collapseEmpty"`
			Hidden        bool   `json:"hidden"`
			HasAria       bool   `json:"hasAria"`
			HasRole       bool   `json:"hasRole"`
			HasDataToggle bool   `json:"hasDataToggle"`
			HasRowClass   bool   `json:"hasRowClass"`
			RowCursor     string `json:"rowCursor"`
			HasShow       bool   `json:"hasShow"`
		}
		b.Eval(`(() => {
			const art = Array.from(document.querySelectorAll('[id="01-list"] article')).find(el => el.textContent.includes('EmptyItem'));
			if (!art) return { found: false };
			const row = art.querySelector('.article-title');
			const btn = art.querySelector('button.collapse-toggle');
			const body = art.querySelector('.collapse');
			if (!btn || !row) return { found: false };
			btn.click();
			row.click();
			return {
				found: true,
				collapseEmpty: btn.dataset.collapseEmpty || '',
				hidden: btn.classList.contains('d-none'),
				hasAria: btn.hasAttribute('aria-expanded') || btn.hasAttribute('aria-controls'),
				hasRole: btn.hasAttribute('role'),
				hasDataToggle: btn.hasAttribute('data-toggle'),
				hasRowClass: row.classList.contains('syna-collapse-row'),
				rowCursor: getComputedStyle(row).cursor,
				hasShow: Boolean(body && body.classList.contains('show')),
			};
		})()`, &emptyState)
		if !emptyState.Found || emptyState.CollapseEmpty != "true" || !emptyState.Hidden ||
			emptyState.HasAria || emptyState.HasRole || emptyState.HasDataToggle ||
			emptyState.HasRowClass || emptyState.RowCursor == "pointer" || emptyState.HasShow {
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

	t.Run("ListRowClickHitTargetChevronRotationAndCollapsedClass", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(1280, 900)
		b.Visit("/docs/installation/")
		b.WaitCountGreaterThan(`#sidebar .article-title.syna-collapse-row`, 0)

		var initial struct {
			InactiveHasCollapsed bool    `json:"inactiveHasCollapsed"`
			InactiveAria         string  `json:"inactiveAria"`
			InactiveTransform    string  `json:"inactiveTransform"`
			ActiveHasCollapsed   bool    `json:"activeHasCollapsed"`
			ActiveAria           string  `json:"activeAria"`
			ActiveTransform      string  `json:"activeTransform"`
			BtnWidth             float64 `json:"btnWidth"`
			BtnHeight            float64 `json:"btnHeight"`
		}
		b.Eval(`(() => {
			const arts = Array.from(document.querySelectorAll('#sidebar article'));
			const active = arts.find(el => el.id === 'list-page-installation');
			const inactive = arts.find(el => el.id !== 'list-page-installation');
			const aBtn = active.querySelector('button.collapse-toggle');
			const iBtn = inactive.querySelector('button.collapse-toggle');
			const rect = iBtn.getBoundingClientRect();
			return {
				inactiveHasCollapsed: iBtn.classList.contains('collapsed'),
				inactiveAria: iBtn.getAttribute('aria-expanded') || '',
				inactiveTransform: getComputedStyle(iBtn.querySelector('.syna-collapse-icon')).transform,
				activeHasCollapsed: aBtn.classList.contains('collapsed'),
				activeAria: aBtn.getAttribute('aria-expanded') || '',
				activeTransform: getComputedStyle(aBtn.querySelector('.syna-collapse-icon')).transform,
				btnWidth: rect.width,
				btnHeight: rect.height,
			};
		})()`, &initial)
		if !initial.InactiveHasCollapsed || initial.InactiveAria != "false" || initial.InactiveTransform != "none" {
			t.Fatalf("inactive sidebar item unexpected initial state: %+v", initial)
		}
		if initial.ActiveHasCollapsed || initial.ActiveAria != "true" {
			t.Fatalf("active sidebar item unexpected initial state: %+v", initial)
		}
		if initial.BtnWidth < 27 || initial.BtnHeight < 27 {
			t.Fatalf("collapse-toggle hit target too small: %.1fx%.1f (want >= 27x27)", initial.BtnWidth, initial.BtnHeight)
		}

		// Click empty space inside the active Installation heading container (not <a>, not <button>) to collapse it.
		b.Eval(`(() => {
			const art = document.getElementById('list-page-installation');
			const h = art.querySelector('.article-title h2, .article-title h3, .article-title h4, .article-title h5, .article-title h6');
			h.click();
		})()`, nil)
		b.WaitUntil("active Installation collapses on row click", 0, func() (bool, string) {
			var st string
			b.Eval(`(() => {
				const art = document.getElementById('list-page-installation');
				const btn = art.querySelector('button.collapse-toggle');
				const col = art.querySelector('.collapse');
				const tf = getComputedStyle(btn.querySelector('.syna-collapse-icon')).transform;
				return (btn.getAttribute('aria-expanded') === 'false' && btn.classList.contains('collapsed') && !col.classList.contains('show') && tf === 'none') ? 'ok' : 'aria=' + btn.getAttribute('aria-expanded') + ' col=' + btn.className + ' tf=' + tf;
			})()`, &st)
			return st == "ok", st
		})

		// Click empty space inside the row again to re-expand and assert 180deg rotated chevron matrix.
		b.Eval(`(() => {
			const art = document.getElementById('list-page-installation');
			const h = art.querySelector('.article-title h2, .article-title h3, .article-title h4, .article-title h5, .article-title h6');
			h.click();
		})()`, nil)
		b.WaitUntil("active Installation re-expands with rotated chevron", 0, func() (bool, string) {
			var st struct {
				Open bool    `json:"open"`
				MatA float64 `json:"matA"`
				Tf   string  `json:"tf"`
			}
			b.Eval(`(() => {
				const art = document.getElementById('list-page-installation');
				const btn = art.querySelector('button.collapse-toggle');
				const col = art.querySelector('.collapse');
				const tf = getComputedStyle(btn.querySelector('.syna-collapse-icon')).transform;
				const m = tf && tf.startsWith('matrix(') ? parseFloat(tf.slice(7).split(',')[0]) : 1;
				return {
					open: btn.getAttribute('aria-expanded') === 'true' && !btn.classList.contains('collapsed') && col.classList.contains('show'),
					matA: m,
					tf,
				};
			})()`, &st)
			return st.Open && st.MatA < -0.99, fmt.Sprintf("%+v", st)
		})

		// Clicking button.collapse-toggle directly toggles once (no double toggle).
		b.Click(`#list-page-installation button.collapse-toggle`)
		b.WaitNotHasClass(`#list-page-installation .collapse`, "show")
		b.WaitAttr(`#list-page-installation button.collapse-toggle`, "aria-expanded", "false")
		b.WaitHasClass(`#list-page-installation button.collapse-toggle`, "collapsed")

		// Clicking the <a> inside .article-title must not toggle collapse.
		b.Eval(`(() => {
			const link = document.querySelector('#list-page-installation .article-title a');
			link.addEventListener('click', (e) => e.preventDefault(), { once: true });
			link.click();
		})()`, nil)
		b.WaitNotHasClass(`#list-page-installation .collapse`, "show")

		// Also verify row-click toggling on /fragments/list/#list-collapsible.
		b.Visit("/fragments/list/")
		b.WaitCountGreaterThan(`#list-collapsible .article-title.syna-collapse-row`, 0)
		b.Eval(`(() => {
			const h = document.querySelector('#list-collapsible article .article-title h3, #list-collapsible article .article-title h4');
			h.click();
		})()`, nil)
		b.WaitHasClass(`#list-collapsible article .collapse`, "show")
		b.WaitAttr(`#list-collapsible article button.collapse-toggle`, "aria-expanded", "true")
	})

	t.Run("CollapsibleTOCFragmentDocsAndShowcase", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(1280, 800)
		b.Visit("/docs/installation/")

		const detSel = `#content-toc details.toc-collapsible`
		const sumSel = `#content-toc summary.toc-collapsible-toggle`
		b.WaitCount(detSel, 1)

		var initState struct {
			Open      bool   `json:"open"`
			NavHidden bool   `json:"navHidden"`
			Label     string `json:"label"`
			Transform string `json:"transform"`
		}
		b.Eval(`(() => {
			const det = document.querySelector('#content-toc details.toc-collapsible');
			const sum = det.querySelector('summary');
			const nav = det.querySelector('nav');
			const icon = det.querySelector('.toc-collapsible-icon');
			return {
				open: det.open,
				navHidden: !nav.checkVisibility({ contentVisibilityAuto: true }) &&
					Math.abs(det.getBoundingClientRect().height - sum.getBoundingClientRect().height) <= 4,
				label: (det.querySelector('.toc-collapsible-label').textContent || '').trim(),
				transform: getComputedStyle(icon).transform,
			};
		})()`, &initState)
		if initState.Open || !initState.NavHidden || initState.Label != "Table of contents" || initState.Transform != "none" {
			t.Fatalf("unexpected initial #content-toc state on /docs/installation/: %+v", initState)
		}

		// Click toggles open (with rotated chevron) and closed again.
		b.Click(sumSel)
		b.WaitUntil("#content-toc opens with rotated chevron", 0, func() (bool, string) {
			var st struct {
				Open bool    `json:"open"`
				Vis  bool    `json:"vis"`
				MatA float64 `json:"matA"`
			}
			b.Eval(`(() => {
				const det = document.querySelector('#content-toc details.toc-collapsible');
				const sum = det.querySelector('summary');
				const nav = det.querySelector('nav');
				const tf = getComputedStyle(det.querySelector('.toc-collapsible-icon')).transform;
				const m = tf && tf.startsWith('matrix(') ? parseFloat(tf.slice(7).split(',')[0]) : 1;
				return {
					open: det.open,
					vis: nav.checkVisibility({ contentVisibilityAuto: true }) &&
						det.getBoundingClientRect().height > sum.getBoundingClientRect().height + 20,
					matA: m,
				};
			})()`, &st)
			return st.Open && st.Vis && st.MatA < -0.99, fmt.Sprintf("%+v", st)
		})

		// Clicking a heading link inside expanded #content-toc scrolls it below the sticky navbar.
		b.Click(`#content-toc nav a[href$="#git-ignore"]`)
		b.WaitUntil("#git-ignore scrolls below sticky navbar", 5*time.Second, func() (bool, string) {
			var st struct {
				Hash      string  `json:"hash"`
				NavBottom float64 `json:"navBottom"`
				TargetTop float64 `json:"targetTop"`
			}
			b.Eval(`(() => {
				const nav = document.querySelector('#nav');
				const target = document.getElementById('git-ignore');
				return {
					hash: location.hash,
					navBottom: nav.getBoundingClientRect().bottom,
					targetTop: target.getBoundingClientRect().top,
				};
			})()`, &st)
			return st.Hash == "#git-ignore" && st.TargetTop >= st.NavBottom+8 && st.TargetTop <= st.NavBottom+24, fmt.Sprintf("%+v", st)
		})

		// Close via click, then toggle via keyboard Enter and Space.
		b.Click(sumSel)
		b.WaitUntil("#content-toc closes on click", 0, func() (bool, string) {
			var open bool
			b.Eval(`document.querySelector('#content-toc details.toc-collapsible').open`, &open)
			return !open, fmt.Sprintf("open=%v", open)
		})
		b.Focus(sumSel)
		b.PressKey("Enter", false)
		b.WaitUntil("#content-toc opens on Enter", 0, func() (bool, string) {
			var open bool
			b.Eval(`document.querySelector('#content-toc details.toc-collapsible').open`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.PressKey(" ", false)
		b.WaitUntil("#content-toc closes on Space", 0, func() (bool, string) {
			var open bool
			b.Eval(`document.querySelector('#content-toc details.toc-collapsible').open`, &open)
			return !open, fmt.Sprintf("open=%v", open)
		})

		// Mobile 375x667 has zero horizontal overflow.
		b.SetViewport(375, 667)
		var mob struct {
			ScrollWidth int `json:"scrollWidth"`
			InnerWidth  int `json:"innerWidth"`
		}
		b.Eval(`({ scrollWidth: document.documentElement.scrollWidth, innerWidth: window.innerWidth })`, &mob)
		if mob.ScrollWidth > mob.InnerWidth {
			t.Fatalf("/docs/installation/ mobile overflow with #content-toc: scrollWidth=%d innerWidth=%d", mob.ScrollWidth, mob.InnerWidth)
		}

		// Verify #toc-collapsible showcase on /fragments/toc/.
		b.SetViewport(1280, 800)
		b.Visit("/fragments/toc/")
		b.WaitCount(`#toc-collapsible details.toc-collapsible`, 1)
		b.Click(`#toc-collapsible summary.toc-collapsible-toggle`)
		b.WaitUntil("#toc-collapsible opens on /fragments/toc/", 0, func() (bool, string) {
			var open bool
			b.Eval(`document.querySelector('#toc-collapsible details.toc-collapsible').open`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
	})

	t.Run("CollapsibleTOCZeroJSAndAllSurfaceContrast", func(t *testing.T) {
		files := map[string]string{
			"content/_index.md":       "+++\ntitle = \"TOC Surfaces\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/body.md":  "+++\nfragment = \"content\"\nweight = 5\ntitle = \"Targets\"\n+++\n## Alpha\n\nText\n\n## Beta\n\nText\n",
			"content/nojs/index.md":   "+++\ntitle = \"NoJS TOC\"\ndisable_js = true\n+++\n",
			"content/nojs/body.md":    "+++\nfragment = \"content\"\nweight = 5\ntitle = \"Targets\"\n+++\n## Alpha\n\nText\n\n## Beta\n\nText\n",
			"content/nojs/toc.md":     "+++\nfragment = \"toc\"\nweight = 10\ncontent = \"body.md\"\ncollapsible = true\n+++\n",
		}
		surfaces := []string{"white", "light", "secondary", "primary", "dark", "black"}
		for i, s := range surfaces {
			files["content/_index/toc-"+s+".md"] = fmt.Sprintf(
				"+++\nfragment = \"toc\"\nweight = %d\nbackground = %q\ncontent = \"body.md\"\ncollapsible = true\nopen = true\n+++\n",
				10+i*10, s,
			)
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 900)

		// Verify zero-JS collapsible TOC works natively.
		b.Visit("/nojs/")
		var scriptCount int
		b.Eval(`document.querySelectorAll('script[src*="syna-"]').length`, &scriptCount)
		if scriptCount != 0 {
			t.Fatalf("disable_js collapsible toc loaded %d syna scripts", scriptCount)
		}
		b.Click(`#toc summary.toc-collapsible-toggle`)
		b.WaitUntil("nojs #toc opens natively", 0, func() (bool, string) {
			var open bool
			b.Eval(`document.querySelector('#toc details.toc-collapsible').open`, &open)
			return open, fmt.Sprintf("open=%v", open)
		})
		b.Click(`#toc summary.toc-collapsible-toggle`)
		b.WaitUntil("nojs #toc closes natively", 0, func() (bool, string) {
			var open bool
			b.Eval(`document.querySelector('#toc details.toc-collapsible').open`, &open)
			return !open, fmt.Sprintf("open=%v", open)
		})

		// Verify WCAG AA contrast across all 6 backgrounds for toggle label, icon, and links.
		b.Visit("/")
		var res struct {
			Checked  int      `json:"checked"`
			Failures []string `json:"failures"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			let checked = 0;
			const failures = [];
			for (const bgName of ['white', 'light', 'secondary', 'primary', 'dark', 'black']) {
				const sec = document.getElementById('toc-' + bgName);
				if (!sec) { failures.push('missing #toc-' + bgName); continue; }
				const targets = [
					['label', sec.querySelector('.toc-collapsible-toggle')],
					['icon', sec.querySelector('.toc-collapsible-icon')],
					['link', sec.querySelector('.toc-collapsible nav a')],
				];
				for (const [role, el] of targets) {
					if (!el) { failures.push(bgName + ' missing ' + role); continue; }
					const bg = effectiveBg(el);
					const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
					const r = ratio(fg, bg);
					checked++;
					if (r < 4.5) {
						failures.push(bgName + ' ' + role + ' contrast=' + r.toFixed(2) + ' < 4.5');
					}
				}
			}
			return { checked, failures };
		})()`, &res)
		if res.Checked != len(surfaces)*3 || len(res.Failures) > 0 {
			t.Fatalf("collapsible TOC WCAG AA contrast failed (checked=%d): %s", res.Checked, strings.Join(res.Failures, "; "))
		}
	})
}
