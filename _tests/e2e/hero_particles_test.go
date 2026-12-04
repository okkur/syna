package e2e

import "testing"

func TestHeroParticlesBundle(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/fragments/hero/")
	b.WaitCount("#hero-particles-js canvas.particles-js-canvas-el", 1)
}
