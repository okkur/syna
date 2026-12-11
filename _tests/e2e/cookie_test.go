package e2e

import (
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
		})

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		defer func() { _ = srv.Stop() }()

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitVisible("#cookie")
		b.WaitNotHasClass("#cookie", "d-none")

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
}
