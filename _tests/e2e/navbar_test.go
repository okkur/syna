package e2e

import (
	"regexp"
	"strings"
	"testing"
)

func TestNavbar(t *testing.T) {
	t.Run("DisplayProperBreadcrumb", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/")

		b.WaitCount(".breadcrumb li", 1)
		b.WaitTextContains(".breadcrumb li", "Dev section")
		b.WaitCount(".breadcrumb li a", 0)

		b.Visit("/dev/blog/")
		b.WaitCount(".breadcrumb li", 2)
		b.WaitCount(".breadcrumb li:nth-child(1) a", 1)
		b.WaitTextContains(".breadcrumb li:nth-child(1) a", "Dev section")
		b.WaitAttrMatches(".breadcrumb li:nth-child(1) a", "href", regexp.MustCompile(`/dev/$`))
		b.WaitTextContains(".breadcrumb li:nth-child(2)", "Blog")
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
		b.WaitAttr(`[data-toggle="collapse"][data-target="#navbarCollapse"]`, "aria-expanded", "false")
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
}
