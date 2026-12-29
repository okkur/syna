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
}
