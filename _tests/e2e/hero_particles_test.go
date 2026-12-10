package e2e

import (
	"math"
	"testing"
)

func TestHeroParticlesBundle(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/hero/")
	b.WaitCount("#hero-particles-js canvas.particles-js-canvas-el", 1)

	var st struct {
		HeroLeft     float64 `json:"heroLeft"`
		HeroWidth    float64 `json:"heroWidth"`
		HeroHeight   float64 `json:"heroHeight"`
		PartLeft     float64 `json:"partLeft"`
		PartWidth    float64 `json:"partWidth"`
		PartHeight   float64 `json:"partHeight"`
		CanvasLeft   float64 `json:"canvasLeft"`
		CanvasWidth  float64 `json:"canvasWidth"`
		CanvasHeight float64 `json:"canvasHeight"`
		BorderRadius string  `json:"borderRadius"`
		MarginBottom string  `json:"marginBottom"`
		BgPosition   string  `json:"bgPosition"`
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
		return {
			heroLeft: hr.left, heroWidth: hr.width, heroHeight: hr.height,
			partLeft: pr.left, partWidth: pr.width, partHeight: pr.height,
			canvasLeft: cr.left, canvasWidth: cr.width, canvasHeight: cr.height,
			borderRadius: js.borderRadius,
			marginBottom: js.marginBottom,
			bgPosition: js.backgroundPosition,
		};
	})()`, &st)
	if math.Abs(st.HeroLeft-st.PartLeft) > 1 || math.Abs(st.HeroWidth-st.PartWidth) > 1 || math.Abs(st.HeroHeight-st.PartHeight) > 1 ||
		math.Abs(st.HeroLeft-st.CanvasLeft) > 1 || math.Abs(st.HeroWidth-st.CanvasWidth) > 1 || math.Abs(st.HeroHeight-st.CanvasHeight) > 1 {
		t.Fatalf("hero particles-js geometry mismatch: %+v", st)
	}
	if st.BorderRadius != "0px" || st.MarginBottom != "0px" || st.BgPosition != "50% 100%" {
		t.Fatalf("unexpected hero jumbotron CSS: %+v", st)
	}
}
