package e2e

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCookieBannerE2E(t *testing.T) {
	t.Run("FixedBottomBannerDismissesFiresEventAndPersistsAcrossReload", func(t *testing.T) {
		pub := testkit.BuildSite(t, map[string]string{
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_global/cookie.md": "+++\nfragment = \"cookie\"\nweight = 999\nbackground = \"dark\"\n" +
				"position = \"bottom\"\nstorage_key = \"e2e-cookie-key\"\naccept_text = \"Accept All\"\n" +
				"[link]\n  text = \"About\"\n  url = \"/about/\"\n+++\nWe use cookies.\n",
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Home\"\n+++\nHello.\n",
			"content/about/index.md":    "+++\ntitle = \"About\"\n+++\n",
			"content/about/content.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"About\"\n+++\nPrivacy details.\n",
			"content/top/index.md":      "+++\ntitle = \"Top\"\n+++\n",
			"content/top/cookie.md": "+++\nfragment = \"cookie\"\nweight = 999\nposition = \"top\"\nstorage_key = \"e2e-top-key\"\n" +
				"[[buttons]]\n  text = \"Policy\"\n  url = \"/about/\"\n  color = \"secondary\"\n" +
				"[[buttons]]\n  text = \"Dismiss Top\"\n  dismiss = true\n  color = \"primary\"\n+++\nTop notice.\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		defer func() { _ = srv.Stop() }()

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitVisible("#cookie")
		b.WaitNotHasClass("#cookie", "d-none")
		b.WaitUntil("bottom cookie banner sits at viewport bottom", 0, func() (bool, string) {
			var diff float64
			b.Eval(`Math.abs(document.querySelector('#cookie').getBoundingClientRect().bottom - window.innerHeight)`, &diff)
			return diff <= 1.0, fmt.Sprintf("diff=%v", diff)
		})

		b.Eval(`window.__cookieAcceptedKey = ''; window.addEventListener('cookie:accept', (e) => { window.__cookieAcceptedKey = e.detail.storageKey; });`, nil)

		b.Click("#cookie [data-cookie-accept]")
		b.WaitHasClass("#cookie", "d-none")
		b.WaitHidden("#cookie")

		var st struct {
			Stored   string `json:"stored"`
			EventKey string `json:"eventKey"`
		}
		b.Eval(`({ stored: window.localStorage.getItem('e2e-cookie-key') || '', eventKey: window.__cookieAcceptedKey || '' })`, &st)
		if st.Stored != "accepted" || st.EventKey != "e2e-cookie-key" {
			t.Fatalf("unexpected cookie accept state: %+v", st)
		}

		b.Visit("/about/")
		b.WaitHasClass("#cookie", "d-none")
		b.WaitHidden("#cookie")

		b.Visit("/top/")
		b.WaitVisible("#cookie")
		b.WaitUntil("top cookie banner sits at y=0", 0, func() (bool, string) {
			var top float64
			b.Eval(`document.querySelector('#cookie').getBoundingClientRect().top`, &top)
			return math.Abs(top) <= 0.5, fmt.Sprintf("top=%v", top)
		})
		b.Click("#cookie [data-cookie-accept]")
		b.WaitHasClass("#cookie", "d-none")
	})

	t.Run("ExampleSiteCookieShowcaseVisibleAndInteractive", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/cookie/")
		b.WaitVisible("#cookie")
		b.Click("#cookie [data-cookie-accept]")
		b.WaitHasClass("#cookie", "d-none")
	})

	t.Run("StorageDeniedUsesMemoryFallbackAndFocusNotLostAfterKeyboardDismiss", func(t *testing.T) {
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Main\"\n+++\nHello.\n",
			"content/_index/cookie.md":  "+++\nfragment = \"cookie\"\nweight = 999\nposition = \"bottom\"\nstorage_key = \"denied-key\"\n+++\nNotice.\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))
		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		defer func() { _ = srv.Stop() }()

		resBytes, err := sharedDriver.SendCmd("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": `Object.defineProperty(window, 'localStorage', { configurable: true, get() { throw new DOMException('Blocked', 'SecurityError'); } });`,
		})
		if err != nil {
			t.Fatalf("addScriptToEvaluateOnNewDocument: %v", err)
		}
		var reg struct {
			Identifier string `json:"identifier"`
		}
		if err := json.Unmarshal(resBytes, &reg); err != nil {
			t.Fatalf("unmarshal script id: %v", err)
		}
		t.Cleanup(func() {
			_, _ = sharedDriver.SendCmd("Page.removeScriptToEvaluateOnNewDocument", map[string]any{"identifier": reg.Identifier})
		})

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitVisible("#cookie")
		b.Focus("#cookie [data-cookie-accept]")
		b.PressKey("Enter", false)
		b.WaitHasClass("#cookie", "d-none")
		var focusState struct {
			IsBody   bool   `json:"isBody"`
			InCookie bool   `json:"inCookie"`
			Tag      string `json:"tag"`
		}
		b.Eval(`(() => {
			const ae = document.activeElement;
			const c = document.querySelector('#cookie');
			return {
				isBody: ae === document.body,
				inCookie: Boolean(c && ae && c.contains(ae)),
				tag: ae ? ae.tagName : '',
			};
		})()`, &focusState)
		if focusState.IsBody || focusState.InCookie || focusState.Tag == "" {
			t.Fatalf("focus was lost or left inside hidden cookie banner after keyboard dismiss: %+v", focusState)
		}
	})

	t.Run("ZIndexStackingModalOverFixedCookieOverStickyNavOverStaticCookie", func(t *testing.T) {
		pub := testkit.BuildSite(t, map[string]string{
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_global/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n[asset]\n  text = \"Brand\"\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Stack\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 10\n+++\n",
			"content/_index/portfolio/p1.md": "+++\nweight = 10\ntitle = \"Item\"\n+++\nBody\n",
			"content/_index/cookie_static.md": "+++\nfragment = \"cookie\"\nweight = 20\nposition = \"static\"\nstorage_key = \"stack-static\"\n+++\nStatic notice.\n",
			"content/_index/cookie_fixed.md": "+++\nfragment = \"cookie\"\nweight = 999\nposition = \"bottom\"\nstorage_key = \"stack-fixed\"\n+++\nFixed notice.\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))
		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		defer func() { _ = srv.Stop() }()

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitVisible("#cookie_fixed")
		b.Eval(`window.syna.showModal({ title: 'Stack Check' })`, nil)
		b.WaitCount(".modal.show", 1)

		var z struct {
			Modal        int    `json:"modal"`
			CookieFixed  int    `json:"cookieFixed"`
			Nav          int    `json:"nav"`
			CookieStatic string `json:"cookieStatic"`
		}
		b.Eval(`(() => ({
			modal: parseInt(getComputedStyle(document.querySelector('.modal')).zIndex, 10) || 0,
			cookieFixed: parseInt(getComputedStyle(document.querySelector('#cookie_fixed')).zIndex, 10) || 0,
			nav: parseInt(getComputedStyle(document.querySelector('nav[data-sticky-nav]')).zIndex, 10) || 0,
			cookieStatic: getComputedStyle(document.querySelector('#cookie_static')).zIndex,
		}))()`, &z)
		if z.Modal <= z.CookieFixed || z.CookieFixed <= z.Nav || z.CookieStatic != "auto" {
			t.Fatalf("unexpected stacking order (want modal > cookieFixed > nav, cookieStatic=auto): %+v", z)
		}
	})
}
