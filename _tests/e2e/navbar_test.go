package e2e

import (
	"math"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestNavbar(t *testing.T) {
	t.Run("DisplayProperBreadcrumb", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/")

		b.WaitCount(".breadcrumb li", 1)
		b.WaitTextEquals(".breadcrumb li", "Dev section")
		b.WaitCount(".breadcrumb li a", 0)

		b.Visit("/dev/blog/")
		b.WaitCount(".breadcrumb li", 2)
		b.WaitCount(".breadcrumb li:nth-child(1) a", 1)
		b.WaitTextEquals(".breadcrumb li:nth-child(1) a", "Dev section")
		b.WaitAttrMatches(".breadcrumb li:nth-child(1) a", "href", regexp.MustCompile(`/dev/$`))
		b.WaitTextEquals(".breadcrumb li:nth-child(2)", "Blog")
		b.WaitCount(".breadcrumb li:nth-child(2) a", 0)
	})

	t.Run("MobileDisplayNavigationOnClick", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(600, 800)
		b.Visit("/")

		b.WaitHidden("#navbarCollapse")
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "false")
		b.Click(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "true")
		b.WaitVisible("#navbarCollapse")
	})

	t.Run("MobileHideNavigationOnSecondClick", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(600, 800)
		b.Visit("/")

		b.WaitHidden("#navbarCollapse")
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "false")
		b.Click(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "true")
		b.WaitVisible("#navbarCollapse")

		b.Click(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "false")
		b.WaitHidden("#navbarCollapse")
	})

	t.Run("MobileToggleOnSubpagesAndResetOnDesktopResize", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(600, 800)
		b.Visit("/about/")

		b.WaitHidden("#navbarCollapse")
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "false")
		b.Click(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "true")
		b.WaitVisible("#navbarCollapse")
		b.WaitHasClass("#navbarCollapse", "show")

		b.SetViewport(1280, 900)
		b.TriggerResize()
		b.WaitNotHasClass("#navbarCollapse", "show")
		b.WaitVisible("#navbarCollapse")
		b.WaitHidden(".navbar-toggler")
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "false")

		var desktop struct {
			CollapseDisplay    string  `json:"collapseDisplay"`
			CollapseVisibility string  `json:"collapseVisibility"`
			CollapseHeight     float64 `json:"collapseHeight"`
			NavFlexDirection   string  `json:"navFlexDirection"`
			Items              []struct {
				Top  float64 `json:"top"`
				Left float64 `json:"left"`
			} `json:"items"`
		}
		b.Eval(`(() => {
			const collapse = document.querySelector('#navbarCollapse');
			const nav = collapse.querySelector('.navbar-nav');
			const csCollapse = getComputedStyle(collapse);
			const csNav = getComputedStyle(nav);
			const items = Array.from(nav.querySelectorAll('.nav-item')).filter(el => {
				const r = el.getBoundingClientRect();
				return r.width > 0 && r.height > 0;
			}).map(el => {
				const r = el.getBoundingClientRect();
				return { top: r.top, left: r.left };
			});
			return {
				collapseDisplay: csCollapse.display,
				collapseVisibility: csCollapse.visibility,
				collapseHeight: collapse.getBoundingClientRect().height,
				navFlexDirection: csNav.flexDirection,
				items,
			};
		})()`, &desktop)
		if desktop.CollapseDisplay != "flex" || desktop.CollapseVisibility != "visible" || desktop.CollapseHeight <= 0 ||
			desktop.NavFlexDirection != "row" || len(desktop.Items) < 2 {
			t.Fatalf("unexpected desktop navbar layout after resize: %+v", desktop)
		}
		for i := 1; i < len(desktop.Items); i++ {
			if math.Abs(desktop.Items[i].Top-desktop.Items[0].Top) > 2 || desktop.Items[i].Left <= desktop.Items[i-1].Left {
				t.Fatalf("desktop nav items not laid out horizontally: %+v", desktop.Items)
			}
		}
	})

	t.Run("MobileCollapsedIsAnimatableAndNotTabbable", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(600, 800)
		b.Visit("/")

		var style struct {
			Display    string `json:"display"`
			Visibility string `json:"visibility"`
			Property   string `json:"property"`
		}
		b.Eval(`(() => {
			const cs = getComputedStyle(document.querySelector('#navbarCollapse'));
			return { display: cs.display, visibility: cs.visibility, property: cs.transitionProperty };
		})()`, &style)
		if style.Display != "block" || style.Visibility != "hidden" || !strings.Contains(style.Property, "max-height") {
			t.Fatalf("collapsed #navbarCollapse style = %+v, want display:block, visibility:hidden, max-height transition", style)
		}

		// Real Tab from .navbar-toggler must skip collapsed #navbarCollapse.
		b.Focus(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.PressKey("Tab", false)
		var insideCollapsed bool
		b.Eval(`document.querySelector('#navbarCollapse').contains(document.activeElement)`, &insideCollapsed)
		if insideCollapsed {
			t.Fatal("Tab entered collapsed #navbarCollapse")
		}

		b.Click(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.WaitVisible("#navbarCollapse")
		b.Eval(`getComputedStyle(document.querySelector('#navbarCollapse')).visibility`, &style.Visibility)
		if style.Visibility != "visible" {
			t.Fatalf("expanded #navbarCollapse visibility = %q, want visible", style.Visibility)
		}
	})

	t.Run("MobileAnchorClickClosesMenu", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(600, 800)
		b.Visit("/")

		var id string
		b.Eval(`(() => {
			const target = document.querySelector('section.fragment[id]:not(nav)');
			const li = document.createElement('li');
			li.className = 'nav-item';
			li.innerHTML = '<a class="nav-link anchor" data-e2e="anchor" href="#' + target.id + '">X</a>';
			document.querySelector('#navbarCollapse .navbar-nav').appendChild(li);
			return target.id;
		})()`, &id)
		if id == "" {
			t.Fatal("no fragment section with an id found on home page")
		}

		b.Click(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "true")
		b.WaitVisible("#navbarCollapse")

		b.Click(`[data-e2e="anchor"]`)
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "false")
		b.WaitNotHasClass("#navbarCollapse", "show")
		b.WaitHidden("#navbarCollapse")

		var loc struct {
			Hash string `json:"hash"`
			Path string `json:"path"`
		}
		b.Eval(`({ hash: location.hash, path: location.pathname })`, &loc)
		if loc.Hash != "#"+id || loc.Path != "/" {
			t.Fatalf("location = %+v, want hash #%s on /", loc, id)
		}
	})

	t.Run("BrandLinksToHomeWithoutHash", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/about/")

		b.WaitAttr(".navbar-brand", "href", "/")
		var href string
		b.Eval("document.querySelector('.navbar-brand').getAttribute('href')", &href)
		if strings.Contains(href, "#") {
			t.Fatalf(".navbar-brand href = %q, must not contain '#'", href)
		}
	})

	t.Run("MobileCollapsedWithoutJavaScript", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(375, 800)
		b.SetScriptExecutionDisabled(true)
		defer b.SetScriptExecutionDisabled(false)

		b.Visit("/about/")
		var st struct {
			HasShow        bool    `json:"hasShow"`
			AriaExpanded   string  `json:"ariaExpanded"`
			MenuDisplay    string  `json:"menuDisplay"`
			MenuVisibility string  `json:"menuVisibility"`
			MenuHeight     float64 `json:"menuHeight"`
			BrandPath      string  `json:"brandPath"`
			BrandHash      string  `json:"brandHash"`
		}
		b.Eval(`(() => {
			const menu = document.querySelector('#navbarCollapse');
			const btn = document.querySelector('.navbar-toggler');
			const brand = document.querySelector('.navbar-brand');
			const ms = getComputedStyle(menu);
			const u = new URL(brand.href);
			return {
				hasShow: menu.classList.contains('show'),
				ariaExpanded: btn.getAttribute('aria-expanded') || '',
				menuDisplay: ms.display,
				menuVisibility: ms.visibility,
				menuHeight: menu.getBoundingClientRect().height,
				brandPath: u.pathname,
				brandHash: u.hash,
			};
		})()`, &st)
		if st.HasShow || st.AriaExpanded != "false" || st.MenuDisplay != "block" ||
			st.MenuVisibility != "hidden" || st.MenuHeight > 0.5 ||
			st.BrandPath != "/" || st.BrandHash != "" {
			t.Fatalf("unexpected no-JS mobile navbar state: %+v", st)
		}
	})

	t.Run("IsolateSearchAcrossMultipleNavs", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/nav-multiple/")

		b.Type("#nav-1 .search-container input", "nav")
		b.WaitValue("#nav-1 .search-container input", "nav")
		b.WaitValue("#nav-2 .search-container input", "")
		b.WaitVisible("#nav-1 .search-results-container")
		b.WaitCountGreaterThan("#search-results-nav-1 .result", 0)
		b.WaitHidden("#nav-2 .search-results-container")

		b.Click("body")
		b.WaitHidden("#nav-1 .search-results-container")
		b.WaitValue("#nav-1 .search-container input", "")

		b.Type("#nav-2 .search-container input", "nav")
		b.WaitValue("#nav-2 .search-container input", "nav")
		b.WaitValue("#nav-1 .search-container input", "")
		b.WaitVisible("#nav-2 .search-results-container")
		b.WaitCountGreaterThan("#search-results-nav-2 .result", 0)
		b.WaitHidden("#nav-1 .search-results-container")

		b.Click("body")
		b.WaitHidden("#nav-2 .search-results-container")
		b.WaitValue("#nav-2 .search-container input", "")
	})

	t.Run("DropdownClickPreservesNavTitleAndTabletCollapseStaysOpen", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")
		b.WaitCount(".nav-item.dropdown a.dropdown-toggle", 1)

		var parentTitle string
		b.Eval(`(() => {
			const toggle = document.querySelector('.nav-item.dropdown a.dropdown-toggle');
			const firstChild = document.querySelector('.nav-item.dropdown .dropdown-item');
			toggle.addEventListener('click', (e) => e.preventDefault());
			firstChild.setAttribute('href', '#footer');
			firstChild.addEventListener('click', (e) => e.preventDefault());
			return toggle.textContent.trim();
		})()`, &parentTitle)
		if parentTitle == "" {
			t.Fatal("missing dropdown parent title")
		}

		b.Click(".nav-item.dropdown a.dropdown-toggle")
		b.Click(`.nav-item.dropdown .dropdown-item[href="#footer"]`)
		b.WaitTextEquals(".nav-item.dropdown a.dropdown-toggle", parentTitle)

		b.SetViewport(800, 800)
		b.Click(".navbar-toggler")
		b.WaitHasClass("#navbarCollapse", "show")
		b.Click(".nav-item.dropdown a.dropdown-toggle")
		b.WaitHasClass(".nav-item.dropdown", "show")
		b.WaitHasClass("#navbarCollapse", "show")
		// Clicking the open toggle again on mobile must close it (no reopen race).
		b.Click(".nav-item.dropdown a.dropdown-toggle")
		b.WaitNotHasClass(".nav-item.dropdown", "show")
		b.WaitAttr(".nav-item.dropdown a.dropdown-toggle", "aria-expanded", "false")
		b.Click(".nav-item.dropdown a.dropdown-toggle")
		b.WaitHasClass(".nav-item.dropdown", "show")
		b.Click(`.nav-item.dropdown .dropdown-item[href="#footer"]`)
		b.WaitNotHasClass("#navbarCollapse", "show")
	})

	t.Run("DropdownClosesOnOutsideClickEscapeAndSecondDropdown", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")
		b.WaitCount(".nav-item.dropdown a.dropdown-toggle", 1)

		// Click toggle to open dropdown
		b.Click(".nav-item.dropdown a.dropdown-toggle")
		b.WaitHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.WaitAttr(".nav-item.dropdown a.dropdown-toggle", "aria-expanded", "true")

		// Clicking outside closes the dropdown
		b.Click("section.fragment:not(nav)")
		b.WaitNotHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.WaitAttr(".nav-item.dropdown a.dropdown-toggle", "aria-expanded", "false")

		// Re-open and press real Escape to close
		b.Click(".nav-item.dropdown a.dropdown-toggle")
		b.WaitHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.WaitVisible(".nav-item.dropdown .dropdown-menu")
		b.PressKey("Escape", false)
		b.WaitNotHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.WaitHidden(".nav-item.dropdown .dropdown-menu")
		b.WaitAttr(".nav-item.dropdown a.dropdown-toggle", "aria-expanded", "false")

		// Opening a second dropdown closes the first one
		b.Eval(`(() => {
			const first = document.querySelector('.nav-item.dropdown');
			const clone = first.cloneNode(true);
			clone.setAttribute('data-e2e-second-dropdown', '1');
			const toggle = clone.querySelector('.dropdown-toggle');
			toggle.id = 'navbarDropdown2';
			toggle.textContent = 'Second';
			first.parentElement.appendChild(clone);
		})()`, nil)

		b.Click(".nav-item.dropdown:not([data-e2e-second-dropdown]) a.dropdown-toggle")
		b.WaitHasClass(".nav-item.dropdown:not([data-e2e-second-dropdown]) .dropdown-menu", "show")

		b.Click(`[data-e2e-second-dropdown="1"] a.dropdown-toggle`)
		b.WaitHasClass(`[data-e2e-second-dropdown="1"] .dropdown-menu`, "show")
		b.WaitNotHasClass(".nav-item.dropdown:not([data-e2e-second-dropdown]) .dropdown-menu", "show")
		b.WaitAttr(".nav-item.dropdown:not([data-e2e-second-dropdown]) a.dropdown-toggle", "aria-expanded", "false")
	})

	t.Run("MobileCollapseToggleIsolatedAcrossMultipleNavs", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(600, 800)
		b.Visit("/dev/nav-multiple/")

		b.WaitHidden("#navbarCollapse")
		b.WaitHidden("#navbarCollapse-nav-1")
		b.WaitHidden("#navbarCollapse-nav-2")

		b.Click(`#nav-1 .navbar-toggler`)
		b.WaitVisible("#navbarCollapse-nav-1")
		b.WaitHidden("#navbarCollapse")
		b.WaitHidden("#navbarCollapse-nav-2")

		b.Click(`#nav-2 .navbar-toggler`)
		b.WaitVisible("#navbarCollapse-nav-2")
		b.WaitVisible("#navbarCollapse-nav-1")

		b.Click(`#nav-1 .navbar-toggler`)
		b.WaitHidden("#navbarCollapse-nav-1")
		b.WaitVisible("#navbarCollapse-nav-2")
	})

	t.Run("NavSearchEscapeAndFocusOutClose", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")
		b.Type("#search-query-nav", "installation")
		b.WaitHasClass("#nav .search-results-container", "show")
		b.WaitAttr("#search-query-nav", "aria-expanded", "true")

		b.PressKey("Escape", false)
		b.WaitNotHasClass("#nav .search-results-container", "show")
		b.WaitAttr("#search-query-nav", "aria-expanded", "false")

		b.Type("#search-query-nav", "x")
		b.WaitHasClass("#nav .search-results-container", "show")
		b.Focus(".navbar-brand")
		b.WaitNotHasClass("#nav .search-results-container", "show")
		b.WaitAttr("#search-query-nav", "aria-expanded", "false")
	})

	t.Run("DropdownEscapeReturnsFocus", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")
		b.Click(".nav-item.dropdown a.dropdown-toggle")
		b.WaitHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.Focus(".nav-item.dropdown .dropdown-menu .dropdown-item")
		b.PressKey("Escape", false)
		b.WaitNotHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.WaitAttr(".nav-item.dropdown a.dropdown-toggle", "aria-expanded", "false")
		b.WaitFocused(".nav-item.dropdown a.dropdown-toggle")

		// Space activates <a role="button" class="dropdown-toggle">.
		b.PressKey(" ", false)
		b.WaitHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.WaitAttr(".nav-item.dropdown a.dropdown-toggle", "aria-expanded", "true")
		b.PressKey(" ", false)
		b.WaitNotHasClass(".nav-item.dropdown .dropdown-menu", "show")
		b.WaitAttr(".nav-item.dropdown a.dropdown-toggle", "aria-expanded", "false")
	})

	t.Run("DigitLeadingNavAndPricingIDsHaveZeroErrors", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":      "+++\nheadless = true\n+++\n",
			"content/_index/1-nav.md":      "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"Brand\"\n+++\n",
			"content/_index/1-pricing.md":  "+++\nfragment = \"pricing\"\nweight = 10\n+++\n",
			"content/_index/1-pricing/p.md": "+++\nweight = 10\ntitle = \"Free\"\nprice = 0\nbutton_text = \"Select\"\n+++\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Type("#search-query-1-nav", "Home")
		b.WaitHasClass(`[id="1-nav"] .search-results-container`, "show")
		b.WaitCountGreaterThan(`[id="search-results-1-nav"] .result`, 0)
		b.Eval(`window.__p = null; window.syna.stream.subscribe('pricing:change', (a) => { window.__p = a; });`, nil)
		b.Click(`[id="1-pricing"] .btn[data-event-args]`)
		var got map[string]string
		b.WaitUntil("digit-id pricing publishes price 0", 0, func() (bool, string) {
			b.Eval(`window.__p`, &got)
			return got != nil && got["price"] == "0", ""
		})
	})

	t.Run("MobileTogglerWithCollapseJSLoaded", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/nav.md":    "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"Brand\"\n+++\n",
			"content/_index/faq.md":    "+++\nfragment = \"faq\"\nweight = 10\ntitle = \"FAQ\"\n+++\n",
			"content/_index/faq/q1.md": "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
		}, "\n[[menu.main]]\n  name = \"Docs\"\n  url = \"#faq\"\n  weight = 10\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(375, 812)
		b.Visit("/")
		b.WaitHidden("#navbarCollapse")
		b.Click("#nav .navbar-toggler")
		b.WaitVisible("#navbarCollapse")
		b.Click("#nav .navbar-toggler")
		b.WaitHidden("#navbarCollapse")
	})

	t.Run("NavButtonsSpacingAlignmentAndNoWrapDesktop", func(t *testing.T) {
		b := newBrowser(t)
		for _, vp := range [][2]int{{1920, 900}, {1280, 900}, {992, 900}} {
			b.SetViewport(vp[0], vp[1])
			b.Visit("/fragments/nav/")

			var st struct {
				ScrollWidth  int       `json:"scrollWidth"`
				InnerWidth   int       `json:"innerWidth"`
				NavLeft      float64   `json:"navLeft"`
				NavRight     float64   `json:"navRight"`
				ExLeft       float64   `json:"exLeft"`
				ExRight      float64   `json:"exRight"`
				BcLeft       float64   `json:"bcLeft"`
				BcRight      float64   `json:"bcRight"`
				InCollapse   bool      `json:"inCollapse"`
				SearchGap    float64   `json:"searchGap"`
				SearchInputH float64   `json:"searchInputH"`
				BtnGaps      []float64 `json:"btnGaps"`
				Buttons      []struct {
					Title     string  `json:"title"`
					Top       float64 `json:"top"`
					Bottom    float64 `json:"bottom"`
					Left      float64 `json:"left"`
					Right     float64 `json:"right"`
					Width     float64 `json:"width"`
					Height    float64 `json:"height"`
					WhiteSp   string  `json:"whiteSp"`
					HasSpan   bool    `json:"hasSpan"`
					SpanRects int     `json:"spanRects"`
					IconGap   float64 `json:"iconGap"`
					VCenterD  float64 `json:"vCenterD"`
				} `json:"buttons"`
			}
			b.Eval(`(() => {
				const navC = document.querySelector('#nav .container').getBoundingClientRect();
				const exC = document.querySelector('#nav-example .container').getBoundingClientRect();
				const bcC = document.querySelector('#nav-example-breadcrumb .container').getBoundingClientRect();
				const collapse = document.querySelector('#nav-example .navbar-collapse');
				const group = document.querySelector('#nav-example .nav-buttons');
				const search = document.querySelector('#nav-example .search-container');
				const searchInput = document.querySelector('#nav-example .search-container .form-control');
				const btns = Array.from(group.querySelectorAll('a.btn'));
				const rects = btns.map(el => el.getBoundingClientRect());
				const btnGaps = [];
				for (let i = 1; i < rects.length; i++) {
					btnGaps.push(rects[i].left - rects[i - 1].right);
				}
				const buttons = btns.map((el, i) => {
					const r = rects[i];
					const icon = el.querySelector('i');
					const span = el.querySelector('span');
					const iconR = icon ? icon.getBoundingClientRect() : null;
					const spanR = span ? span.getBoundingClientRect() : null;
					const icY = iconR ? iconR.top + iconR.height / 2 : 0;
					const spY = spanR ? spanR.top + spanR.height / 2 : 0;
					return {
						title: el.getAttribute('title') || '',
						top: r.top,
						bottom: r.bottom,
						left: r.left,
						right: r.right,
						width: r.width,
						height: r.height,
						whiteSp: getComputedStyle(el).whiteSpace,
						hasSpan: Boolean(span),
						spanRects: span ? span.getClientRects().length : 0,
						iconGap: (iconR && spanR) ? (spanR.left - iconR.right) : 0,
						vCenterD: (iconR && spanR) ? Math.abs(icY - spY) : 0,
					};
				});
				return {
					scrollWidth: document.documentElement.scrollWidth,
					innerWidth: window.innerWidth,
					navLeft: navC.left,
					navRight: navC.right,
					exLeft: exC.left,
					exRight: exC.right,
					bcLeft: bcC.left,
					bcRight: bcC.right,
					inCollapse: collapse.contains(group),
					searchGap: group.getBoundingClientRect().left - search.getBoundingClientRect().right,
					searchInputH: searchInput.getBoundingClientRect().height,
					btnGaps,
					buttons,
				};
			})()`, &st)

			if st.ScrollWidth > st.InnerWidth {
				t.Fatalf("%dx%d: horizontal overflow scrollWidth=%d innerWidth=%d", vp[0], vp[1], st.ScrollWidth, st.InnerWidth)
			}
			if !st.InCollapse {
				t.Fatalf("%dx%d: #nav-example .nav-buttons must be inside .navbar-collapse", vp[0], vp[1])
			}
			if math.Abs(st.NavLeft-st.ExLeft) > 1 || math.Abs(st.NavRight-st.ExRight) > 1 ||
				math.Abs(st.ExLeft-st.BcLeft) > 1 || math.Abs(st.ExRight-st.BcRight) > 1 {
				t.Fatalf("%dx%d: container alignment mismatch: nav=[%.1f,%.1f] ex=[%.1f,%.1f] bc=[%.1f,%.1f]",
					vp[0], vp[1], st.NavLeft, st.NavRight, st.ExLeft, st.ExRight, st.BcLeft, st.BcRight)
			}
			if len(st.Buttons) != 4 {
				t.Fatalf("%dx%d: expected 4 nav buttons, got %d (%+v)", vp[0], vp[1], len(st.Buttons), st.Buttons)
			}
			if st.SearchGap < 10 || st.SearchGap > 16 {
				t.Fatalf("%dx%d: search-to-buttons gap = %.2fpx, want [10,16]", vp[0], vp[1], st.SearchGap)
			}
			for i, g := range st.BtnGaps {
				if g < 6 || g > 10 {
					t.Fatalf("%dx%d: gap[%d] between buttons = %.2fpx, want [6,10]", vp[0], vp[1], i, g)
				}
			}
			for i, btn := range st.Buttons {
				if math.Abs(btn.Top-st.Buttons[0].Top) > 1 {
					t.Fatalf("%dx%d: button %d (%s) top=%.1f not aligned with button 0 top=%.1f", vp[0], vp[1], i, btn.Title, btn.Top, st.Buttons[0].Top)
				}
				if btn.Right > st.ExRight+1 || btn.Left < st.ExLeft-1 {
					t.Fatalf("%dx%d: button %d (%s) [%.1f,%.1f] outside container [%.1f,%.1f]", vp[0], vp[1], i, btn.Title, btn.Left, btn.Right, st.ExLeft, st.ExRight)
				}
				if btn.Width < 36 {
					t.Fatalf("%dx%d: button %d (%s) width=%.1f < 36", vp[0], vp[1], i, btn.Title, btn.Width)
				}
				if math.Abs(btn.Height-st.Buttons[0].Height) > 1 || math.Abs(btn.Height-st.SearchInputH) > 2 {
					t.Fatalf("%dx%d: button %d (%s) height=%.1f mismatch (b0=%.1f search=%.1f)", vp[0], vp[1], i, btn.Title, btn.Height, st.Buttons[0].Height, st.SearchInputH)
				}
				if btn.WhiteSp != "nowrap" {
					t.Fatalf("%dx%d: button %d (%s) white-space=%q, want nowrap", vp[0], vp[1], i, btn.Title, btn.WhiteSp)
				}
				if btn.HasSpan {
					if btn.SpanRects != 1 {
						t.Fatalf("%dx%d: button %d (%s) wrapped onto %d lines", vp[0], vp[1], i, btn.Title, btn.SpanRects)
					}
					if btn.IconGap < 4 || btn.IconGap > 8 {
						t.Fatalf("%dx%d: button %d (%s) icon-to-text gap=%.2fpx, want [4,8]", vp[0], vp[1], i, btn.Title, btn.IconGap)
					}
					if btn.VCenterD > 2 {
						t.Fatalf("%dx%d: button %d (%s) icon/text vertical center delta=%.2fpx > 2", vp[0], vp[1], i, btn.Title, btn.VCenterD)
					}
				}
			}
		}
	})

	t.Run("NavButtonsMobileMenuNoWrapAndAnchorClose", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(375, 800)
		b.Visit("/fragments/nav/")

		b.WaitHidden("#navbarCollapse-nav-example")
		b.WaitHidden("#nav-example .nav-buttons")
		b.Focus("#nav-example .navbar-toggler")
		b.PressKey("Tab", false)
		var focusInCollapsed bool
		b.Eval(`document.querySelector('#navbarCollapse-nav-example').contains(document.activeElement)`, &focusInCollapsed)
		if focusInCollapsed {
			t.Fatal("Tab entered collapsed #navbarCollapse-nav-example")
		}

		b.Click("#nav-example .navbar-toggler")
		b.WaitVisible("#navbarCollapse-nav-example")
		b.WaitVisible("#nav-example .nav-buttons")

		var mob struct {
			ScrollWidth int       `json:"scrollWidth"`
			InnerWidth  int       `json:"innerWidth"`
			Heights     []float64 `json:"heights"`
			Gaps        []float64 `json:"gaps"`
			OutOfBounds []string  `json:"outOfBounds"`
		}
		b.Eval(`(() => {
			const vw = window.innerWidth;
			const btns = Array.from(document.querySelectorAll('#nav-example .nav-buttons a.btn'));
			const rects = btns.map(el => el.getBoundingClientRect());
			const heights = rects.map(r => r.height);
			const gaps = [];
			const outOfBounds = [];
			for (let i = 0; i < rects.length; i++) {
				if (rects[i].left < -1 || rects[i].right > vw + 1) {
					outOfBounds.push(btns[i].getAttribute('title') + ':' + rects[i].left.toFixed(1) + '..' + rects[i].right.toFixed(1));
				}
				if (i > 0 && Math.abs(rects[i].top - rects[i - 1].top) <= 2) {
					gaps.push(rects[i].left - rects[i - 1].right);
				}
			}
			return { scrollWidth: document.documentElement.scrollWidth, innerWidth: vw, heights, gaps, outOfBounds };
		})()`, &mob)
		if mob.ScrollWidth > mob.InnerWidth || len(mob.OutOfBounds) > 0 || len(mob.Heights) != 4 {
			t.Fatalf("mobile /fragments/nav/ buttons layout invalid: %+v", mob)
		}
		for i, h := range mob.Heights {
			if math.Abs(h-mob.Heights[0]) > 1 {
				t.Fatalf("mobile button %d height=%.1f mismatch with button 0 height=%.1f", i, h, mob.Heights[0])
			}
		}
		for i, g := range mob.Gaps {
			if g < 6 || g > 10 {
				t.Fatalf("mobile same-row gap[%d]=%.2fpx, want [6,10]", i, g)
			}
		}
	})

	t.Run("NavButtonsCustomNoSearchMobileAndMultilingual", func(t *testing.T) {
		// Custom fixture: search=false multi-word anchor button + icon-only button, and search=true multilingual + button.
		cfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n" +
			"\n[languages]\n" +
			"  [languages.en]\n    label = \"English\"\n    locale = \"en-US\"\n    weight = 1\n" +
			"  [languages.de]\n    label = \"Deutsch\"\n    locale = \"de-DE\"\n    weight = 2\n" +
			"\n[[menu.main]]\n  name = \"Docs\"\n  url = \"/\"\n  weight = 10\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index.de.md":     "+++\ntitle = \"Start\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/nav.md":    "+++\nfragment = \"nav\"\nweight = 1\nsearch = false\n[asset]\n  text = \"Brand\"\n[repo_button]\n  url = \"#target\"\n  text = \"Get Started\"\n[[buttons]]\n  title = \"GitLab\"\n  text = \"\"\n  url = \"https://gitlab.example/\"\n+++\n",
			"content/_index/target.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Target\"\n+++\nBody\n",
			"content/ml/index.md":      "+++\ntitle = \"ML\"\n+++\n",
			"content/ml/index.de.md":   "+++\ntitle = \"ML DE\"\n+++\n",
			"content/ml/nav.md":        "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"Brand\"\n[repo_button]\n  url = \"https://github.com/okkur/syna\"\n  text = \"Star\"\n+++\n",
		}, cfg)
		s := testkit.NewSession(t, sharedDriver, srv)

		s.SetViewport(1280, 900)
		s.Visit("/")
		var deskNoSearch struct {
			ContainerRight float64 `json:"containerRight"`
			GroupRight     float64 `json:"groupRight"`
			NavLinkGap     float64 `json:"navLinkGap"`
			WhiteSp        string  `json:"whiteSp"`
			SpanRects      int     `json:"spanRects"`
			ScrollWidth    int     `json:"scrollWidth"`
			InnerWidth     int     `json:"innerWidth"`
		}
		s.Eval(`(() => {
			const cR = document.querySelector('#nav .container').getBoundingClientRect();
			const cs = getComputedStyle(document.querySelector('#nav .container'));
			const innerRight = cR.right - parseFloat(cs.paddingRight);
			const group = document.querySelector('#nav .nav-buttons');
			const ul = document.querySelector('#nav .navbar-nav');
			const btn = group.querySelector('a.btn[href="#target"]');
			const span = btn.querySelector('span');
			return {
				containerRight: innerRight,
				groupRight: group.getBoundingClientRect().right,
				navLinkGap: group.getBoundingClientRect().left - ul.getBoundingClientRect().right,
				whiteSp: getComputedStyle(btn).whiteSpace,
				spanRects: span ? span.getClientRects().length : 0,
				scrollWidth: document.documentElement.scrollWidth,
				innerWidth: window.innerWidth,
			};
		})()`, &deskNoSearch)
		if deskNoSearch.ScrollWidth > deskNoSearch.InnerWidth ||
			deskNoSearch.WhiteSp != "nowrap" || deskNoSearch.SpanRects != 1 ||
			math.Abs(deskNoSearch.ContainerRight-deskNoSearch.GroupRight) > 1 ||
			deskNoSearch.NavLinkGap < 8 {
			t.Fatalf("search=false desktop nav button layout unexpected: %+v", deskNoSearch)
		}

		// Mobile anchor button inside expanded menu closes menu and updates hash.
		s.SetViewport(375, 800)
		s.Click("#nav .navbar-toggler")
		s.WaitVisible("#navbarCollapse")
		s.Click(`#nav .nav-buttons a.btn[href="#target"]`)
		s.WaitAttr("#nav .navbar-toggler", "aria-expanded", "false")
		s.WaitNotHasClass("#navbarCollapse", "show")
		s.WaitHidden("#navbarCollapse")
		var hash string
		s.Eval("location.hash", &hash)
		if hash != "#target" {
			t.Fatalf("location.hash = %q, want #target", hash)
		}

		// Multilingual page with search=true + nav button at 1280x900.
		s.SetViewport(1280, 900)
		s.Visit("/ml/")
		var ml struct {
			ScrollWidth int     `json:"scrollWidth"`
			InnerWidth  int     `json:"innerWidth"`
			SearchTop   float64 `json:"searchTop"`
			LangTop     float64 `json:"langTop"`
			BtnTop      float64 `json:"btnTop"`
			SearchLangG float64 `json:"searchLangG"`
			LangBtnG    float64 `json:"langBtnG"`
		}
		s.Eval(`(() => {
			const search = document.querySelector('#nav .search-container').getBoundingClientRect();
			const lang = document.querySelector('#navbarCollapse a.btn.btn-secondary').getBoundingClientRect();
			const group = document.querySelector('#nav .nav-buttons').getBoundingClientRect();
			return {
				scrollWidth: document.documentElement.scrollWidth,
				innerWidth: window.innerWidth,
				searchTop: search.top,
				langTop: lang.top,
				btnTop: group.top,
				searchLangG: lang.left - search.right,
				langBtnG: group.left - lang.right,
			};
		})()`, &ml)
		if ml.ScrollWidth > ml.InnerWidth ||
			math.Abs(ml.SearchTop-ml.LangTop) > 2 || math.Abs(ml.SearchTop-ml.BtnTop) > 2 ||
			ml.SearchLangG < 4 || ml.LangBtnG < 8 {
			t.Fatalf("multilingual search+button desktop alignment unexpected: %+v", ml)
		}
	})
}
