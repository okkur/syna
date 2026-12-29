package e2e

import (
	"math"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestHeroParticlesBundle(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/hero/")
	b.WaitCount("#hero-particles-js canvas.particles-js-canvas-el", 1)

	var st struct {
		HeroLeft        float64 `json:"heroLeft"`
		HeroWidth       float64 `json:"heroWidth"`
		HeroHeight      float64 `json:"heroHeight"`
		PartLeft        float64 `json:"partLeft"`
		PartWidth       float64 `json:"partWidth"`
		PartHeight      float64 `json:"partHeight"`
		CanvasLeft      float64 `json:"canvasLeft"`
		CanvasWidth     float64 `json:"canvasWidth"`
		CanvasHeight    float64 `json:"canvasHeight"`
		BorderRadius    string  `json:"borderRadius"`
		MarginBottom    string  `json:"marginBottom"`
		BgPosition      string  `json:"bgPosition"`
		ContainerCounts []int   `json:"containerCounts"`
		ParallaxEnabled bool    `json:"parallaxEnabled"`
	}
	b.Eval(`(() => {
		const hero = document.querySelector('#hero');
		const part = document.querySelector('#hero-particles-js');
		const canvas = document.querySelector('#hero-particles-js canvas.particles-js-canvas-el');
		const jumbo = document.querySelector('#hero .jumbotron');
		const hr = hero.getBoundingClientRect();
		const pr = part.getBoundingClientRect();
		const cr = canvas.getBoundingClientRect();
		const js = getComputedStyle(jumbo);
		const dom = window.tsParticles?.dom() || [];
		const heroC = dom.find((c) => c.id?.description === 'hero-particles-js');
		return {
			heroLeft: hr.left, heroWidth: hr.width, heroHeight: hr.height,
			partLeft: pr.left, partWidth: pr.width, partHeight: pr.height,
			canvasLeft: cr.left, canvasWidth: cr.width, canvasHeight: cr.height,
			borderRadius: js.borderRadius,
			marginBottom: js.marginBottom,
			bgPosition: js.backgroundPosition,
			containerCounts: dom.map((c) => c.particles.count),
			parallaxEnabled: Boolean(heroC?.actualOptions?.interactivity?.events?.onHover?.parallax?.enable),
		};
	})()`, &st)
	if math.Abs(st.HeroLeft-st.PartLeft) > 1 || math.Abs(st.HeroWidth-st.PartWidth) > 1 || math.Abs(st.HeroHeight-st.PartHeight) > 1 ||
		math.Abs(st.HeroLeft-st.CanvasLeft) > 1 || math.Abs(st.HeroWidth-st.CanvasWidth) > 1 || math.Abs(st.HeroHeight-st.CanvasHeight) > 1 {
		t.Fatalf("hero particles-js geometry mismatch: %+v", st)
	}
	if len(st.ContainerCounts) != 1 || st.ContainerCounts[0] <= 0 || !st.ParallaxEnabled {
		t.Fatalf("expected 1 active modern tsParticles container with parallax on /fragments/hero/, got %+v", st)
	}
	if st.BorderRadius != "0px" || st.MarginBottom != "0px" || st.BgPosition != "50% 100%" {
		t.Fatalf("unexpected hero jumbotron CSS: %+v", st)
	}
	var fragNameType string
	b.Eval(`typeof window.fragmentName`, &fragNameType)
	if fragNameType != "undefined" {
		t.Fatalf("hero inline script leaked global window.fragmentName (typeof=%q)", fragNameType)
	}
}

func TestHeroParticlesCompatibilityLifecycleAndReducedMotion(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero_default.md": "+++\nfragment = \"hero\"\nweight = 10\n" +
			"title = \"DEFAULT_HERO\"\nparticles = true\nminHeight = \"360px\"\n+++\n",
		"content/_index/hero_legacy/index.md": "+++\nfragment = \"hero\"\nweight = 20\n" +
			"title = \"LEGACY_HERO\"\nparticles = true\nminHeight = \"360px\"\n+++\n",
		"content/_index/hero_legacy/config.json": `{
			"particles": {
				"number": { "value": 36, "density": { "enable": true, "value_area": 800 } },
				"color": { "value": "#ffffff" },
				"shape": { "type": "edge" },
				"opacity": { "value": 0.6, "random": true },
				"size": { "value": 4, "random": true },
				"line_linked": { "enable": true, "distance": 140, "color": "#ffffff", "opacity": 0.4, "width": 1 },
				"move": { "enable": true, "speed": 6, "out_mode": "bounce" }
			},
			"interactivity": {
				"detect_on": "canvas",
				"events": {
					"onhover": { "enable": true, "mode": "grab" },
					"onclick": { "enable": true, "mode": "push" },
					"resize": true
				},
				"modes": {
					"bubble": { "distance": 200, "size": 20, "duration": 2, "opacity": 8, "speed": 3 },
					"push": { "particles_nb": 3 }
				}
			},
			"retina_detect": true
		}`,
		"content/_index/hero_legacy_noretina/index.md": "+++\nfragment = \"hero\"\nweight = 25\n" +
			"title = \"LEGACY_NORETINA\"\nparticles = true\nminHeight = \"360px\"\n+++\n",
		"content/_index/hero_legacy_noretina/config.json": `{
			"particles": { "number": { "value": 12 } },
			"retina_detect": false
		}`,
		"content/_index/hero_modern/index.md": "+++\nfragment = \"hero\"\nweight = 30\n" +
			"title = \"MODERN_HERO\"\nparticles = true\nminHeight = \"360px\"\n+++\n",
		"content/_index/hero_modern/config.json": `{
			"fpsLimit": 30,
			"particles": {
				"number": { "value": 24 },
				"color": { "value": "#38bdf8" },
				"shape": {
					"type": ["polygon", "star"],
					"options": { "polygon": { "sides": 6 }, "star": { "sides": 5 } }
				},
				"size": { "value": { "min": 2, "max": 5 } },
				"move": { "enable": true, "speed": 2 }
			},
			"interactivity": {
				"detectsOn": "canvas",
				"events": {
					"onHover": {
						"enable": true,
						"mode": "repulse",
						"parallax": { "enable": true, "force": 20, "smooth": 10 }
					}
				}
			}
		}`,
		"content/_index/spacer.md": "+++\nfragment = \"content\"\nweight = 40\ntitle = \"Spacer\"\n+++\n<div style=\"height: 2600px\">Spacer</div>\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 720)
	b.Visit("/")
	b.WaitCount("#hero_default-particles-js canvas.particles-js-canvas-el", 1)
	b.WaitCount("#hero_legacy-particles-js canvas.particles-js-canvas-el", 1)
	b.WaitCount("#hero_legacy_noretina-particles-js canvas.particles-js-canvas-el", 1)
	b.WaitCount("#hero_modern-particles-js canvas.particles-js-canvas-el", 1)

	var initState struct {
		HasParticlesJS        bool    `json:"hasParticlesJS"`
		PJSDomLen             int     `json:"pjsDomLen"`
		DefaultCount          int     `json:"defaultCount"`
		LegacyCount           int     `json:"legacyCount"`
		ModernCount           int     `json:"modernCount"`
		LegacyFullScreen      bool    `json:"legacyFullScreen"`
		LegacyPauseViewport   bool    `json:"legacyPauseViewport"`
		LegacyPauseBlur       bool    `json:"legacyPauseBlur"`
		LegacyLinksEnable     bool    `json:"legacyLinksEnable"`
		LegacyLinksDistance   float64 `json:"legacyLinksDistance"`
		LegacyMoveSpeed       float64 `json:"legacyMoveSpeed"`
		LegacyOutMode         string  `json:"legacyOutMode"`
		LegacyHoverMode       string  `json:"legacyHoverMode"`
		LegacyPushQty         float64 `json:"legacyPushQty"`
		LegacyDetectRetina    bool    `json:"legacyDetectRetina"`
		NoRetinaDetectRetina  bool    `json:"noRetinaDetectRetina"`
		LegacyBubbleOpacity   float64 `json:"legacyBubbleOpacity"`
		ModernFpsLimit        float64 `json:"modernFpsLimit"`
		ModernLinksEnable     bool    `json:"modernLinksEnable"`
		ModernParallaxEnable  bool    `json:"modernParallaxEnable"`
		DefaultAnimAtTop      bool    `json:"defaultAnimAtTop"`
	}
	b.Eval(`(() => {
		const dom = window.tsParticles?.dom() || [];
		const byID = (id) => dom.find((c) => c.id?.description === id);
		const defC = byID('hero_default-particles-js');
		const legC = byID('hero_legacy-particles-js');
		const nrC = byID('hero_legacy_noretina-particles-js');
		const modC = byID('hero_modern-particles-js');
		return {
			hasParticlesJS: typeof window.particlesJS === 'function',
			pjsDomLen: Array.isArray(window.pJSDom) ? window.pJSDom.length : -1,
			defaultCount: defC ? defC.particles.count : 0,
			legacyCount: legC ? legC.particles.count : 0,
			modernCount: modC ? modC.particles.count : 0,
			legacyFullScreen: legC?.actualOptions?.fullScreen?.enable,
			legacyPauseViewport: legC?.actualOptions?.pauseOnOutsideViewport,
			legacyPauseBlur: legC?.actualOptions?.pauseOnBlur,
			legacyLinksEnable: legC?.actualOptions?.particles?.links?.enable,
			legacyLinksDistance: legC?.actualOptions?.particles?.links?.distance,
			legacyMoveSpeed: legC?.actualOptions?.particles?.move?.speed,
			legacyOutMode: legC?.actualOptions?.particles?.move?.outModes?.default || '',
			legacyHoverMode: legC?.actualOptions?.interactivity?.events?.onHover?.mode || '',
			legacyPushQty: legC?.actualOptions?.interactivity?.modes?.push?.quantity,
			legacyDetectRetina: Boolean(legC?.actualOptions?.detectRetina),
			noRetinaDetectRetina: Boolean(nrC?.actualOptions?.detectRetina),
			legacyBubbleOpacity: legC?.actualOptions?.interactivity?.modes?.bubble?.opacity,
			modernFpsLimit: modC?.actualOptions?.fpsLimit,
			modernLinksEnable: modC?.actualOptions?.particles?.links?.enable,
			modernParallaxEnable: modC?.actualOptions?.interactivity?.events?.onHover?.parallax?.enable,
			defaultAnimAtTop: Boolean(defC?.animationStatus),
		};
	})()`, &initState)

	if !initState.HasParticlesJS || initState.PJSDomLen != 4 {
		t.Fatalf("unexpected particlesJS/pJSDom compatibility state: %+v", initState)
	}
	if initState.DefaultCount <= 0 || initState.LegacyCount <= 0 || initState.ModernCount <= 0 {
		t.Fatalf("expected particles in all 3 heroes: %+v", initState)
	}
	if initState.LegacyFullScreen || !initState.LegacyPauseViewport || !initState.LegacyPauseBlur ||
		!initState.LegacyLinksEnable || math.Abs(initState.LegacyLinksDistance-140) > 0.01 ||
		math.Abs(initState.LegacyMoveSpeed-2) > 0.01 ||
		initState.LegacyOutMode != "bounce" || initState.LegacyHoverMode != "grab" ||
		math.Abs(initState.LegacyPushQty-3) > 0.01 || !initState.LegacyDetectRetina ||
		initState.NoRetinaDetectRetina ||
		math.Abs(initState.LegacyBubbleOpacity-1) > 0.01 {
		t.Fatalf("unexpected legacy normalized options: %+v", initState)
	}
	if initState.ModernFpsLimit != 30 || initState.ModernLinksEnable || !initState.ModernParallaxEnable {
		t.Fatalf("unexpected modern tsParticles options: %+v", initState)
	}
	if !initState.DefaultAnimAtTop {
		t.Fatalf("expected hero_default animationStatus=true while in viewport")
	}

	// Scroll hero_default out of viewport and verify automatic pause, then scroll back and verify resume.
	b.ScrollTo(0, 2400)
	b.WaitUntil("hero_default pauses when scrolled outside viewport", 5*time.Second, func() (bool, string) {
		var paused bool
		b.Eval(`(() => {
			const c = (window.tsParticles?.dom() || []).find((x) => x.id?.description === 'hero_default-particles-js');
			return Boolean(c && c.animationStatus === false);
		})()`, &paused)
		return paused, "animationStatus still true"
	})

	b.ScrollTo(0, 0)
	b.WaitUntil("hero_default resumes when scrolled back into viewport", 5*time.Second, func() (bool, string) {
		var running bool
		b.Eval(`(() => {
			const c = (window.tsParticles?.dom() || []).find((x) => x.id?.description === 'hero_default-particles-js');
			return Boolean(c && c.animationStatus === true);
		})()`, &running)
		return running, "animationStatus still false"
	})

	// Verify prefers-reduced-motion: reduce renders static particles and pauses animation.
	if _, err := sharedDriver.SendCmd("Emulation.setEmulatedMedia", map[string]any{
		"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}},
	}); err != nil {
		t.Fatalf("setEmulatedMedia reduced-motion: %v", err)
	}
	defer func() {
		_, _ = sharedDriver.SendCmd("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
	}()

	b.Visit("/")
	b.WaitCount("#hero_default-particles-js canvas.particles-js-canvas-el", 1)

	var reduced struct {
		Count         int  `json:"count"`
		AnimStatus    bool `json:"animStatus"`
		HasDrawnPixel bool `json:"hasDrawnPixel"`
	}
	b.Eval(`(() => {
		const c = (window.tsParticles?.dom() || []).find((x) => x.id?.description === 'hero_default-particles-js');
		const canvas = document.querySelector('#hero_default-particles-js canvas.particles-js-canvas-el');
		const ctx = canvas.getContext('2d');
		const data = ctx.getImageData(0, 0, canvas.width, canvas.height).data;
		let hasDrawnPixel = false;
		for (let i = 3; i < data.length; i += 4) {
			if (data[i] > 0) {
				hasDrawnPixel = true;
				break;
			}
		}
		return {
			count: c ? c.particles.count : 0,
			animStatus: Boolean(c?.animationStatus),
			hasDrawnPixel,
		};
	})()`, &reduced)

	if reduced.Count <= 0 || !reduced.HasDrawnPixel || reduced.AnimStatus {
		t.Fatalf("unexpected prefers-reduced-motion behavior: %+v", reduced)
	}
}
