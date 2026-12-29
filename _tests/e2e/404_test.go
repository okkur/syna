package e2e

import (
	"net/http"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func Test404PageE2E(t *testing.T) {
	t.Run("ExampleSite404RendersCleanly", func(t *testing.T) {
		b := newBrowser(t)
		b.VisitStatus("/404.html", http.StatusOK)
		b.WaitVisible(`[id="404"]`)
		b.WaitTextContains(`[id="404"]`, "Page not found")
		b.WaitCount(`[id="404"] a.btn[href="/"]`, 1)
		b.WaitVisible(`[id="404"] a.btn[href="/"]`)
		b.Click(`[id="404"] a.btn[href="/"]`)
		b.WaitUntil("exampleSite 404 CTA navigates to /", 5*time.Second, func() (bool, string) {
			var pathname string
			b.Eval("window.location.pathname", &pathname)
			return pathname == "/", "pathname=" + pathname
		})
	})

	t.Run("Custom404RedirectURL", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"static/images/logo.svg":   testkit.SVGSample,
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_global/index.md":  "+++\nheadless = true\n+++\n",
			"content/_global/404.md":    "+++\nfragment = \"404\"\nweight = 10\ntitle = \"CUSTOM_404\"\nredirect_url = \"/landing/\"\n+++\n",
			"content/landing/index.md":  "+++\ntitle = \"Landing\"\n+++\n",
			"content/landing/hero.md":   "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"LANDED_TARGET\"\n+++\n",
		}, "")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.VisitStatus("/404.html", http.StatusOK)
		b.WaitTextContains("body", "CUSTOM_404")
		b.WaitCount(`a.btn[href="/landing/"]`, 1)
		b.Click(`a.btn[href="/landing/"]`)
		b.WaitUntil("404 button navigates to /landing/", 5*time.Second, func() (bool, string) {
			var pathname string
			b.Eval("window.location.pathname", &pathname)
			return pathname == "/landing/", "pathname=" + pathname
		})
		b.WaitTextContains("body", "LANDED_TARGET")
	})
}
