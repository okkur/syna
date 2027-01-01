package e2e

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func parseTranslateY(transform string) (float64, bool) {
	m := regexp.MustCompile(`translate3d\(0px,\s*([-0-9.]+)px,\s*0px\)|translate3d\(0,\s*([-0-9.]+)px,\s*0\)`).FindStringSubmatch(transform)
	if len(m) == 0 {
		return 0, false
	}
	raw := m[1]
	if raw == "" {
		raw = m[2]
	}
	v, err := strconv.ParseFloat(raw, 64)
	return v, err == nil
}

func TestParallaxBackgroundE2E(t *testing.T) {
	t.Run("NumericParallaxRatiosDirectionalMathAndReducedMotion", func(t *testing.T) {
		filler := strings.Repeat("Spacer paragraph for scroll range.\n\n", 25)
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/top.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Top\"\n+++\n" + filler,
			"content/_index/p0.md": "+++\nfragment = \"content\"\nweight = 15\nbackground = \"dark\"\ntitle = \"P0\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n  parallax = 0\n+++\nStationary.\n",
			"content/_index/p50.md": "+++\nfragment = \"item\"\nweight = 20\nbackground = \"dark\"\ntitle = \"P50\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n  parallax = 50\n+++\nHalf speed.\n",
			"content/_index/p140.md": "+++\nfragment = \"content\"\nweight = 30\nbackground = \"dark\"\ntitle = \"P140\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n  parallax = 140\n+++\nFast speed.\n",
			"content/_index/bottom.md": "+++\nfragment = \"content\"\nweight = 40\ntitle = \"Bottom\"\n+++\n" + filler,
			"static/images/bg.png":     string(testkit.PNG1x1),
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))

		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCount("[data-parallax] .fragment-bg-layer", 3)

		var before50 string
		b.Eval(`document.querySelector('#p50 .fragment-bg-layer').style.transform`, &before50)

		b.ScrollTo(0, 700)
		b.WaitUntil("parallax layers update directional transforms after scroll", 0, func() (bool, string) {
			var t0, t50, t140 string
			b.Eval(`document.querySelector('#p0 .fragment-bg-layer').style.transform`, &t0)
			b.Eval(`document.querySelector('#p50 .fragment-bg-layer').style.transform`, &t50)
			b.Eval(`document.querySelector('#p140 .fragment-bg-layer').style.transform`, &t140)
			y0, ok0 := parseTranslateY(t0)
			y50, ok50 := parseTranslateY(t50)
			y140, ok140 := parseTranslateY(t140)
			// p0 (factor 1.0) and p50 (factor 0.5) move opposite to p140 (factor -0.4)
			ok := ok0 && ok50 && ok140 && t50 != before50 && y50 != 0 && (y0*y140 < 0 || y50*y140 < 0)
			return ok, fmt.Sprintf("y0=%v y50=%v y140=%v", y0, y50, y140)
		})

		b.SetReducedMotion(true)
		t.Cleanup(func() { b.SetReducedMotion(false) })

		b.ScrollTo(0, 800)
		b.WaitUntil("prefers-reduced-motion clears parallax transform", 0, func() (bool, string) {
			var t50 string
			b.Eval(`document.querySelector('#p50 .fragment-bg-layer').style.transform`, &t50)
			return t50 == "", fmt.Sprintf("transform=%q", t50)
		})
	})

	t.Run("ExampleSiteItemParallaxShowcaseRendersCleanly", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/item/")
		b.WaitCount(`#item-parallax [data-parallax="50"] .fragment-bg-layer`, 1)
	})

	t.Run("HeroFixedParallaxScrollsUnderReducedMotion", func(t *testing.T) {
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":       "+++\ntitle = \"Hero\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hero\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n  parallax = true\n+++\n",
			"static/images/bg.png": string(testkit.PNG1x1),
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))
		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.SetReducedMotion(true)
		t.Cleanup(func() { b.SetReducedMotion(false) })
		var attach string
		b.Eval(`getComputedStyle(document.querySelector('.header-image.parallax')).backgroundAttachment`, &attach)
		if attach != "scroll" {
			t.Fatalf("expected hero .header-image.parallax background-attachment=scroll under reduced motion, got %q", attach)
		}
	})

	t.Run("404ParallaxLayerStacksBehindContent", func(t *testing.T) {
		pub := testkit.BuildSite(t, map[string]string{
			"static/images/logo.svg":   testkit.SVGSample,
			"static/images/bg.png":     string(testkit.PNG1x1),
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\nbackground = \"dark\"\n" +
				"[background_asset]\n  image = \"bg.png\"\n  parallax = 50\n" +
				"[asset]\n  image = \"logo.svg\"\n+++\n",
			"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))
		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/404.html")
		b.WaitCount(`[id="404"] [data-parallax="50"] .fragment-bg-layer`, 1)
		var heading struct {
			Position string `json:"position"`
			ZIndex   string `json:"zIndex"`
		}
		b.Eval(`(() => {
			const cs = getComputedStyle(document.querySelector('[id="404"] h1'));
			return { position: cs.position, zIndex: cs.zIndex };
		})()`, &heading)
		if heading.Position != "relative" || heading.ZIndex != "1" {
			t.Fatalf("expected 404 h1 to stack above .fragment-bg-layer (relative, z-index 1), got %+v", heading)
		}
	})
}
