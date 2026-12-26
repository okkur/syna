package e2e

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestScroll(t *testing.T) {
	t.Run("Scroll/DisplayScrollToTopWhenScrolled", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		b.WaitHidden(".scroll-to-top")
		b.ScrollTo(0, 500)
		b.WaitVisible(".scroll-to-top")
	})

	t.Run("Scroll/ScrollToTopOnButtonClick", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		b.ScrollTo(0, 500)
		b.WaitVisible(".scroll-to-top")
		b.Click(".scroll-to-top")

		b.WaitUntil("window.scrollY ~= 0", 5*time.Second, func() (bool, string) {
			var y float64
			b.Eval("window.scrollY", &y)
			return math.Abs(y) <= 0.5, fmt.Sprintf("scrollY=%v", y)
		})
		b.WaitHidden(".scroll-to-top")
	})

	t.Run("Scroll/HighlightMatchingScrollSpyAnchor", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		var targetY float64
		b.Eval(`(() => {
			const target = Array.from(document.querySelectorAll('.fragment[id]')).find(
				el => el.id && el.getBoundingClientRect().top > 200
			);
			if (!target) throw new Error('no target fragment with top > 200');
			const spy = document.querySelector('.scroll-spy');
			const link = document.createElement('a');
			link.setAttribute('href', window.location.pathname + '#' + target.id);
			link.setAttribute('data-e2e', 'scroll-spy-target');
			const relLink = document.createElement('a');
			relLink.setAttribute('href', '#' + target.id);
			relLink.setAttribute('data-e2e', 'scroll-spy-rel-target');
			const stale = document.createElement('a');
			stale.setAttribute('href', window.location.pathname + '#other');
			stale.setAttribute('data-e2e', 'scroll-spy-stale');
			stale.classList.add('active');
			const defActive = document.createElement('a');
			defActive.setAttribute('href', '/current/');
			defActive.setAttribute('data-e2e', 'default-active-page');
			defActive.classList.add('nav-link', 'active', 'default-active');
			spy.appendChild(link);
			spy.appendChild(relLink);
			spy.appendChild(stale);
			spy.appendChild(defActive);
			return target.getBoundingClientRect().top + window.scrollY - 20;
		})()`, &targetY)

		b.ScrollTo(0, int(targetY))
		b.WaitHasClass(`[data-e2e="scroll-spy-target"]`, "active")
		b.WaitHasClass(`[data-e2e="scroll-spy-rel-target"]`, "active")
		b.WaitNotHasClass(`[data-e2e="scroll-spy-stale"]`, "active")
		b.WaitHasClass(`[data-e2e="default-active-page"]`, "active")
	})

	t.Run("Scroll/RelativeURLsAndSpecialCharHeadingID", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
			"content/guide/_index.md":         "+++\ntitle = \"Guide\"\n+++\n",
			"content/guide/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/guide/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Guide\"\n+++\n\n<h2 id=\"c++\">C++</h2>\n\n<div style=\"height: 1200px\"></div>\n\n<h2 id=\"café\">Café</h2>\n\n<div style=\"height: 1200px\"></div>\n",
			"content/guide/_index/nav.md":     "+++\nfragment = \"nav\"\nweight = 5\n+++\n",
		}, "\nrelativeURLs = true\n\n[markup.goldmark.renderer]\nunsafe = true\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/guide/")
		b.SetViewport(1280, 500)

		var targetY float64
		b.Eval(`(() => {
			const spy = document.querySelector('.scroll-spy');
			const relLink = document.createElement('a');
			relLink.setAttribute('href', '../guide/#c%2B%2B');
			relLink.setAttribute('data-e2e', 'rel-cpp');
			const utf8Link = document.createElement('a');
			utf8Link.setAttribute('href', '../guide/index.html#caf%C3%A9');
			utf8Link.setAttribute('data-e2e', 'rel-cafe');
			const badLink = document.createElement('a');
			badLink.setAttribute('href', '../guide/#%E0%A4%A');
			badLink.setAttribute('data-e2e', 'rel-bad');
			spy.appendChild(relLink);
			spy.appendChild(utf8Link);
			spy.appendChild(badLink);
			return document.getElementById('c++').getBoundingClientRect().top + window.scrollY - 10;
		})()`, &targetY)

		b.ScrollTo(0, int(targetY))
		b.WaitHasClass(`[data-e2e="rel-cpp"]`, "active")
		b.WaitNotHasClass(`[data-e2e="rel-cafe"]`, "active")
		b.WaitNotHasClass(`[data-e2e="rel-bad"]`, "active")

		var cafeY float64
		b.Eval(`document.getElementById('café').getBoundingClientRect().top + window.scrollY - 10`, &cafeY)
		b.ScrollTo(0, int(cafeY))
		b.WaitHasClass(`[data-e2e="rel-cafe"]`, "active")
		b.WaitNotHasClass(`[data-e2e="rel-cpp"]`, "active")
	})

	t.Run("Scroll/HashButtonStaysOnSubpageAndScrolls", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/buttons/")

		b.Click(`#buttons a.btn[href="#docs"]`)

		b.WaitUntil("stayed on /fragments/buttons/ and scrolled to #docs", 5*time.Second, func() (bool, string) {
			var st struct {
				Path    string  `json:"path"`
				Hash    string  `json:"hash"`
				ScrollY float64 `json:"scrollY"`
			}
			b.Eval(`({ path: location.pathname, hash: location.hash, scrollY: window.scrollY })`, &st)
			return st.Path == "/fragments/buttons/" && st.Hash == "#docs" && st.ScrollY > 100,
				fmt.Sprintf("path=%q hash=%q scrollY=%v", st.Path, st.Hash, st.ScrollY)
		})
	})

	t.Run("TOC/HighlightActiveHeadingOnScroll", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/docs/styling/")
		b.SetViewport(1280, 400)

		var targets []struct {
			ID   string  `json:"id"`
			Href string  `json:"href"`
			Top  float64 `json:"top"`
		}
		b.Eval(`(() => {
			const maxScroll = document.documentElement.scrollHeight - window.innerHeight;
			const links = Array.from(document.querySelectorAll('.toc #TableOfContents li a[href*="#"]'));
			const seen = new Set();
			return links.map(a => {
				const id = new URL(a.href, window.location.origin).hash.slice(1);
				const el = id ? document.getElementById(id) : null;
				return {
					id,
					href: a.getAttribute('href') || '',
					top: el ? el.getBoundingClientRect().top + window.scrollY : -1,
				};
			}).filter(x => {
				if (!x.id || x.top <= 0 || x.top - 20 > maxScroll || seen.has(x.id)) return false;
				seen.add(x.id);
				return true;
			});
		})()`, &targets)
		if len(targets) < 2 {
			t.Fatalf("expected at least 2 TOC heading targets on /docs/styling/, got %+v", targets)
		}

		first := targets[0]
		last := targets[len(targets)-1]
		firstSel := fmt.Sprintf(`.toc #TableOfContents li a[href=%q]`, first.Href)
		lastSel := fmt.Sprintf(`.toc #TableOfContents li a[href=%q]`, last.Href)

		b.ScrollTo(0, int(first.Top)-20)
		b.WaitHasClass(firstSel, "active")
		b.WaitNotHasClass(lastSel, "active")

		b.ScrollTo(0, int(last.Top)-20)
		b.WaitHasClass(lastSel, "active")
		b.WaitNotHasClass(firstSel, "active")
	})

	t.Run("HeroParallax/ScrollByDefaultFixedWhenEnabled", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/hero/")
		b.WaitCount("#hero-parallax", 1)

		var st struct {
			DefaultAttachment  string `json:"defaultAttachment"`
			HasParallaxClass   bool   `json:"hasParallaxClass"`
			ParallaxAttachment string `json:"parallaxAttachment"`
			ParallaxPosition   string `json:"parallaxPosition"`
		}
		b.Eval(`(() => {
			const def = getComputedStyle(document.querySelector('#hero .header-image'));
			const parEl = document.querySelector('#hero-parallax .header-image');
			const par = getComputedStyle(parEl);
			return {
				defaultAttachment: def.backgroundAttachment,
				hasParallaxClass: parEl.classList.contains('parallax'),
				parallaxAttachment: par.backgroundAttachment,
				parallaxPosition: par.backgroundPosition,
			};
		})()`, &st)
		if st.DefaultAttachment != "scroll" {
			t.Fatalf("#hero attachment = %q, want scroll", st.DefaultAttachment)
		}
		if !st.HasParallaxClass || st.ParallaxAttachment != "fixed" || st.ParallaxPosition != "50% 50%" {
			t.Fatalf("#hero-parallax unexpected: %+v", st)
		}
	})

	t.Run("SidebarScroll/NotScrollableWhenNoOverflow", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sidebar-behavior/")
		b.SetViewport(1200, 1200)

		var wordBreak string
		b.Eval(`getComputedStyle(document.querySelector('.content-sidebar')).wordBreak`, &wordBreak)
		if wordBreak != "break-word" {
			t.Fatalf(".content-sidebar word-break = %q, want break-word", wordBreak)
		}

		b.WaitUntil("sidebar clientHeight >= scrollHeight", 0, func() (bool, string) {
			var st struct {
				Client int `json:"client"`
				Scroll int `json:"scroll"`
			}
			b.Eval(`(() => {
				const el = document.querySelector('#content .content-sidebar-body');
				return { client: el.clientHeight, scroll: el.scrollHeight };
			})()`, &st)
			return st.Client >= st.Scroll, fmt.Sprintf("client=%d scroll=%d", st.Client, st.Scroll)
		})
	})

	t.Run("SidebarScroll/ScrollableWhenOverflows", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/sidebar-behavior/")
		b.SetViewport(1200, 500)

		b.WaitUntil("sidebar clientHeight < scrollHeight and actually scrollable", 0, func() (bool, string) {
			var st struct {
				Client    int     `json:"client"`
				Scroll    int     `json:"scroll"`
				OverflowY string  `json:"overflowY"`
				ScrollTop float64 `json:"scrollTop"`
			}
			b.Eval(`(() => {
				const el = document.querySelector('#content .content-sidebar-body');
				el.scrollTop = 50;
				return {
					client: el.clientHeight,
					scroll: el.scrollHeight,
					overflowY: getComputedStyle(el).overflowY,
					scrollTop: el.scrollTop,
				};
			})()`, &st)
			return st.Client < st.Scroll && (st.OverflowY == "auto" || st.OverflowY == "scroll") && st.ScrollTop > 0,
				fmt.Sprintf("client=%d scroll=%d overflowY=%q scrollTop=%v", st.Client, st.Scroll, st.OverflowY, st.ScrollTop)
		})
	})
}
