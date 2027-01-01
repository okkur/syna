package e2e

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCarouselE2E(t *testing.T) {
	t.Run("ControlsIndicatorsWrapAroundKeyboardAndSwipeNavigateSlides", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/carousel/")

		b.WaitCount("#carousel-carousel .carousel-item", 3)
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(1)", "active")
		b.WaitAttr("#carousel-carousel .carousel-indicators li:nth-child(1) button", "aria-current", "true")
		assertIndicatorCurrent := func(wantActive int) {
			t.Helper()
			var states []string
			b.Eval(`Array.from(document.querySelectorAll('#carousel-carousel .carousel-indicators li button')).map(b => b.getAttribute('aria-current') || '')`, &states)
			if len(states) != 3 {
				t.Fatalf("expected 3 carousel indicators, got %v", states)
			}
			for i, val := range states {
				want := ""
				if i == wantActive {
					want = "true"
				}
				if val != want {
					t.Fatalf("indicator %d aria-current = %q, want %q (all=%v)", i, val, want, states)
				}
			}
		}
		assertIndicatorCurrent(0)

		// Wrap-around backwards: slide 1 -> slide 3
		b.Click("#carousel-carousel .carousel-control-prev")
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(3)", "active")
		b.WaitAttr("#carousel-carousel .carousel-indicators li:nth-child(3) button", "aria-current", "true")
		assertIndicatorCurrent(2)

		// Wrap-around forwards: slide 3 -> slide 1
		b.Click("#carousel-carousel .carousel-control-next")
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(1)", "active")

		b.Click("#carousel-carousel .carousel-control-next")
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(2)", "active")

		b.Click("#carousel-carousel .carousel-indicators li:nth-child(3) button")
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(3)", "active")

		b.Focus("#carousel-carousel .carousel-control-next")
		b.PressKey("ArrowLeft", false)
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(2)", "active")

		b.Eval(`(() => {
			const el = document.querySelector('#carousel-carousel');
			el.dispatchEvent(new PointerEvent('pointerdown', { clientX: 300, button: 0, isPrimary: true, bubbles: true }));
			el.dispatchEvent(new PointerEvent('pointerup', { clientX: 180, button: 0, isPrimary: true, bubbles: true }));
		})()`, nil)
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(3)", "active")

		// pointercancel clears in-progress swipe so subsequent pointerup does not advance slide.
		b.Eval(`(() => {
			const el = document.querySelector('#carousel-carousel');
			el.dispatchEvent(new PointerEvent('pointerdown', { clientX: 300, button: 0, isPrimary: true, bubbles: true }));
			el.dispatchEvent(new PointerEvent('pointercancel', { clientX: 250, isPrimary: true, bubbles: true }));
			el.dispatchEvent(new PointerEvent('pointerup', { clientX: 100, button: 0, isPrimary: true, bubbles: true }));
		})()`, nil)
		b.WaitHasClass("#carousel-carousel .carousel-item:nth-child(3)", "active")
	})

	t.Run("AutoplayHoverPauseAndReducedMotion", func(t *testing.T) {
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":      "+++\nheadless = true\n+++\n",
			"content/_index/car.md":        "+++\nfragment = \"carousel\"\nweight = 10\ninterval = 120\n+++\n",
			"content/_index/car/slide1.md": "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
			"content/_index/car/slide2.md": "+++\nweight = 20\ntitle = \"S2\"\n+++\n",
			"content/_index/car/slide3.md": "+++\nweight = 30\ntitle = \"S3\"\n+++\n",
		}, testkit.WithBinaryFiles(map[string][]byte{"static/favicon.ico": testkit.ICO1x1}))
		srv := testkit.NewLocalServer(pub)
		if _, err := srv.Start(); err != nil {
			t.Fatalf("start server: %v", err)
		}
		t.Cleanup(func() { _ = srv.Stop() })

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitHasClass("#car-carousel .carousel-item:nth-child(2)", "active")

		// Hovering pauses autoplay; leaving resumes it.
		b.Eval(`document.querySelector('#car-carousel').dispatchEvent(new MouseEvent('mouseenter', { bubbles: false }))`, nil)
		b.Eval(`new Promise(r => setTimeout(r, 260))`, nil)
		b.WaitHasClass("#car-carousel .carousel-item:nth-child(2)", "active")

		// Focus + hover pause independently: focusout while still hovered keeps autoplay paused.
		b.Eval(`document.querySelector('#car-carousel').dispatchEvent(new FocusEvent('focusin', { bubbles: true }))`, nil)
		b.Eval(`document.querySelector('#car-carousel').dispatchEvent(new FocusEvent('focusout', { bubbles: true, relatedTarget: null }))`, nil)
		b.Eval(`new Promise(r => setTimeout(r, 260))`, nil)
		b.WaitHasClass("#car-carousel .carousel-item:nth-child(2)", "active")

		b.Eval(`document.querySelector('#car-carousel').dispatchEvent(new MouseEvent('mouseleave', { bubbles: false }))`, nil)
		b.WaitHasClass("#car-carousel .carousel-item:nth-child(3)", "active")

		// With prefers-reduced-motion: reduce, autoplay does not advance from slide 1
		b.SetReducedMotion(true)
		t.Cleanup(func() { b.SetReducedMotion(false) })

		b.Visit("/")
		b.WaitHasClass("#car-carousel .carousel-item:nth-child(1)", "active")
		b.Eval(`new Promise(r => setTimeout(r, 220))`, nil)
		b.WaitHasClass("#car-carousel .carousel-item:nth-child(1)", "active")
	})

	t.Run("PrimaryIndicatorScopingWithoutBodyLeak", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":                  "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":            "+++\nheadless = true\n+++\n",
			"content/_index/car-light.md":        "+++\nfragment = \"carousel\"\nweight = 10\nbackground = \"light\"\ninterval = 0\n+++\n",
			"content/_index/car-light/s1.md":     "+++\nweight = 10\ntitle = \"L1\"\n+++\n",
			"content/_index/car-light/s2.md":     "+++\nweight = 20\ntitle = \"L2\"\n+++\n",
			"content/_index/car-primary.md":      "+++\nfragment = \"carousel\"\nweight = 20\nbackground = \"primary\"\ninterval = 0\n+++\n",
			"content/_index/car-primary/s1.md":   "+++\nweight = 10\ntitle = \"P1\"\n+++\n",
			"content/_index/car-primary/s2.md":   "+++\nweight = 20\ntitle = \"P2\"\n+++\n",
		}, "\n[params.style]\n  background = \"primary\"\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")

		var res struct {
			LightBg   string `json:"lightBg"`
			PrimaryBg string `json:"primaryBg"`
		}
		b.Eval(`({
			lightBg: getComputedStyle(document.querySelector('#car-light-carousel .carousel-indicators li.active')).backgroundColor,
			primaryBg: getComputedStyle(document.querySelector('#car-primary-carousel .carousel-indicators li.active')).backgroundColor,
		})`, &res)
		if res.LightBg != "rgb(0, 131, 143)" {
			t.Fatalf("car-light active indicator leaked body.bg-primary color: got %q, want rgb(0, 131, 143)", res.LightBg)
		}
		if res.PrimaryBg != "rgb(255, 255, 255)" {
			t.Fatalf("car-primary active indicator color = %q, want rgb(255, 255, 255)", res.PrimaryBg)
		}
	})
}
