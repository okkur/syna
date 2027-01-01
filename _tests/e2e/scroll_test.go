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

	t.Run("Scroll/ScrollToTopKeyboard", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		for _, key := range []string{"Enter", " "} {
			b.ScrollTo(0, 800)
			b.WaitVisible(".scroll-to-top")
			b.Focus(".scroll-to-top")
			b.PressKey(key, false)
			b.WaitUntil("window.scrollY ~= 0 after "+key, 5*time.Second, func() (bool, string) {
				var y float64
				b.Eval("window.scrollY", &y)
				return math.Abs(y) <= 0.5, fmt.Sprintf("scrollY=%v", y)
			})
		}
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

		b.Click(`#buttons-fragment a.btn[href="#docs"]`)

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

	t.Run("Scroll/HomeAndSubpageHashAnchorLinks", func(t *testing.T) {
		extraCfg := "\n[markup.goldmark.renderer]\n  unsafe = true\n" +
			"[menu]\n" +
			"  [[menu.main]]\n    name = \"Services\"\n    url = \"/#services\"\n    weight = 10\n" +
			"  [[menu.main]]\n    name = \"Local\"\n    url = \"#local-sec\"\n    weight = 20\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"static/images/logo.svg":   testkit.SVGSample,
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n" +
				"[asset]\n  text = \"BRAND\"\n" +
				"[[postpend]]\n  name = \"TabServices\"\n  url = \"/?tab=2#services\"\n+++\n",
			"content/_global/404.md":   "+++\nfragment = \"404\"\nweight = 10\ntitle = \"Not Found\"\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/hero.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Hero\"\n+++\n<div style=\"height: 1200px\">Hero</div>\n",
			"content/_index/services.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Services\"\n+++\n<div style=\"height: 1200px\">Services</div>\n",
			"content/sub/index.md":     "+++\ntitle = \"Sub\"\n+++\n",
			"content/sub/intro.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Intro\"\n+++\n<div style=\"height: 1200px\">Intro</div>\n",
			"content/sub/local-sec.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Local\"\n+++\n<div style=\"height: 1200px\">Local</div>\n",
		}, extraCfg)

		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 600)

		// 1. Subpage /#services navigates to /#services
		b.Visit("/sub/")
		b.Click(`nav a.nav-link[href="/#services"]`)
		b.WaitUntil("navigated from /sub/ to /#services", 5*time.Second, func() (bool, string) {
			var st struct {
				Path string `json:"path"`
				Hash string `json:"hash"`
			}
			b.Eval(`({ path: location.pathname, hash: location.hash })`, &st)
			return st.Path == "/" && st.Hash == "#services", fmt.Sprintf("%+v", st)
		})

		// 2. /404.html /#services navigates to /#services
		b.Visit("/404.html")
		b.Click(`nav a.nav-link[href="/#services"]`)
		b.WaitUntil("navigated from /404.html to /#services", 5*time.Second, func() (bool, string) {
			var st struct {
				Path string `json:"path"`
				Hash string `json:"hash"`
			}
			b.Eval(`({ path: location.pathname, hash: location.hash })`, &st)
			return st.Path == "/" && st.Hash == "#services", fmt.Sprintf("%+v", st)
		})

		// 3. Subpage #local-sec stays on /sub/ and scrolls
		b.Visit("/sub/")
		b.Eval(`window.__noReload = true`, nil)
		b.Click(`nav a.nav-link[href="#local-sec"]`)
		b.WaitUntil("stayed on /sub/ and scrolled to #local-sec", 5*time.Second, func() (bool, string) {
			var st struct {
				NoReload bool    `json:"noReload"`
				Path     string  `json:"path"`
				Hash     string  `json:"hash"`
				ScrollY  float64 `json:"scrollY"`
			}
			b.Eval(`({ noReload: !!window.__noReload, path: location.pathname, hash: location.hash, scrollY: window.scrollY })`, &st)
			return st.NoReload && st.Path == "/sub/" && st.Hash == "#local-sec" && st.ScrollY > 100, fmt.Sprintf("%+v", st)
		})

		// 4. Mobile /: /#services smooth-scrolls without reload, closes collapse, updates scroll-spy
		b.SetViewport(600, 800)
		b.Visit("/")
		b.Eval(`window.__noReload = true`, nil)
		b.Click(`[data-toggle="collapse"][data-target="#navbarCollapse"]`)
		b.WaitHasClass("#navbarCollapse", "show")
		b.Click(`nav a.nav-link[href="/#services"]`)
		b.WaitUntil("mobile /#services smooth-scrolled without reload and closed collapse", 5*time.Second, func() (bool, string) {
			var st struct {
				NoReload bool    `json:"noReload"`
				Path     string  `json:"path"`
				Hash     string  `json:"hash"`
				ScrollY  float64 `json:"scrollY"`
				Open     bool    `json:"open"`
				Active   bool    `json:"active"`
			}
			b.Eval(`({
				noReload: !!window.__noReload,
				path: location.pathname,
				hash: location.hash,
				scrollY: window.scrollY,
				open: document.querySelector('#navbarCollapse').classList.contains('show'),
				active: document.querySelector('nav a.nav-link[href="/#services"]').classList.contains('active'),
			})`, &st)
			return st.NoReload && st.Path == "/" && st.Hash == "#services" && st.ScrollY > 100 && !st.Open && st.Active, fmt.Sprintf("%+v", st)
		})

		// 5. /index.html normPath matching: /#services smooth-scrolls without reload
		b.SetViewport(1280, 600)
		b.Visit("/index.html")
		b.Eval(`window.__noReload = true`, nil)
		b.Click(`nav a.nav-link[href="/#services"]`)
		b.WaitUntil("/index.html /#services smooth-scrolled without reload", 5*time.Second, func() (bool, string) {
			var st struct {
				NoReload bool    `json:"noReload"`
				Hash     string  `json:"hash"`
				ScrollY  float64 `json:"scrollY"`
			}
			b.Eval(`({ noReload: !!window.__noReload, hash: location.hash, scrollY: window.scrollY })`, &st)
			return st.NoReload && st.Hash == "#services" && st.ScrollY > 100, fmt.Sprintf("%+v", st)
		})

		// 6. Query-bearing anchor link is not swallowed, and target="_blank" is not intercepted
		b.Visit("/")
		var targetBlankPrevented bool
		b.Eval(`(() => {
			const a = document.createElement('a');
			a.className = 'anchor';
			a.href = '/#services';
			a.target = '_blank';
			document.body.appendChild(a);
			let preventedByHandler = false;
			document.addEventListener('click', (ev) => {
				if (ev.target === a) {
					preventedByHandler = ev.defaultPrevented;
					ev.preventDefault();
				}
			}, { once: true });
			a.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 }));
			a.remove();
			return preventedByHandler;
		})()`, &targetBlankPrevented)
		if targetBlankPrevented {
			t.Fatal("target=_blank .anchor click must not be intercepted by smooth-scroll handler")
		}

		b.Click(`nav a.nav-link[href="/?tab=2#services"]`)
		b.WaitUntil("query-bearing anchor navigated with ?tab=2#services", 5*time.Second, func() (bool, string) {
			var st struct {
				Search string `json:"search"`
				Hash   string `json:"hash"`
			}
			b.Eval(`({ search: location.search, hash: location.hash })`, &st)
			return st.Search == "?tab=2" && st.Hash == "#services", fmt.Sprintf("%+v", st)
		})
	})

	t.Run("Scroll/MobileAnchorClickDoesNotOvershootAfterCollapse", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"static/images/logo.svg":   testkit.SVGSample,
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/imprint/index.md": "+++\ntitle = \"Imprint\"\n+++\n",
			"content/imprint/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = false\n" +
				"[asset]\n  text = \"BRAND\"\n" +
				"[[prepend]]\n  name = \"Imprint\"\n  url = \"/imprint/\"\n" +
				"[[prepend]]\n  name = \"Privacy Policy\"\n  url = \"/imprint/#privacy-policy\"\n" +
				"[[prepend]]\n  name = \"Home\"\n  url = \"/\"\n+++\n",
			"content/imprint/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Imprint\"\n+++\n" +
				"<p><a id=\"content-anchor-link\" class=\"anchor\" href=\"#privacy-policy\">Jump via anchor</a> | <a id=\"content-plain-hash-link\" href=\"#privacy-policy\">Jump via plain hash</a></p>\n\n" +
				"<div style=\"height: 600px\">Intro</div>\n\n" +
				"<h2 id=\"privacy-policy\">Privacy Policy</h2>\n\n" +
				"<div style=\"height: 1500px\">Policy body</div>\n",
			"content/sticky-imprint/index.md": "+++\ntitle = \"Sticky Imprint\"\n+++\n",
			"content/sticky-imprint/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n" +
				"[asset]\n  text = \"BRAND\"\n" +
				"[[prepend]]\n  name = \"Imprint\"\n  url = \"/sticky-imprint/\"\n" +
				"[[prepend]]\n  name = \"Privacy Policy\"\n  url = \"/sticky-imprint/#privacy-policy\"\n" +
				"[[prepend]]\n  name = \"Home\"\n  url = \"/\"\n+++\n",
			"content/sticky-imprint/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Sticky Imprint\"\n+++\n" +
				"<div style=\"height: 600px\">Intro</div>\n\n" +
				"<h2 id=\"privacy-policy\">Privacy Policy</h2>\n\n" +
				"<div style=\"height: 1500px\">Policy body</div>\n",
		}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(375, 812)

		for _, tc := range []struct {
			name string
			path string
		}{
			{"non_sticky", "/imprint/"},
			{"sticky", "/sticky-imprint/"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				b.Visit(tc.path)
				b.Click(`.navbar-toggler`)
				b.WaitHasClass("#navbarCollapse", "show")
				b.WaitUntil("#navbarCollapse expanded height >= 60", 5*time.Second, func() (bool, string) {
					var h float64
					b.Eval(`document.querySelector('#navbarCollapse').getBoundingClientRect().height`, &h)
					return h >= 60, fmt.Sprintf("height=%v", h)
				})

				href := tc.path + "#privacy-policy"
				b.Click(fmt.Sprintf(`a.anchor[href=%q]`, href))

				var prevY float64 = -1
				var settledCount int
				b.WaitUntil("collapse closed and #privacy-policy scroll settled", 5*time.Second, func() (bool, string) {
					var st struct {
						Show        bool    `json:"show"`
						Height      float64 `json:"height"`
						Hash        string  `json:"hash"`
						ScrollY     float64 `json:"scrollY"`
						Top         float64 `json:"top"`
						ExpectedTop float64 `json:"expectedTop"`
						NavBottom   float64 `json:"navBottom"`
					}
					b.Eval(`(() => {
						const menu = document.querySelector('#navbarCollapse');
						const nav = document.querySelector('#nav');
						const target = document.getElementById('privacy-policy');
						const pad = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0;
						const margin = parseFloat(getComputedStyle(target).scrollMarginTop) || 0;
						return {
							show: menu.classList.contains('show'),
							height: menu.getBoundingClientRect().height,
							hash: location.hash,
							scrollY: window.scrollY,
							top: target.getBoundingClientRect().top,
							expectedTop: pad + margin,
							navBottom: nav.getBoundingClientRect().bottom,
						};
					})()`, &st)
					if st.Show || st.Height > 0.5 || st.Hash != "#privacy-policy" || st.ScrollY <= 100 {
						settledCount = 0
						prevY = st.ScrollY
						return false, fmt.Sprintf("%+v", st)
					}
					if math.Abs(st.ScrollY-prevY) <= 0.5 {
						settledCount++
					} else {
						settledCount = 0
					}
					prevY = st.ScrollY
					return settledCount >= 2 && st.Top >= st.ExpectedTop-2 && st.Top <= st.ExpectedTop+3, fmt.Sprintf("settled=%d %+v", settledCount, st)
				})

				var final struct {
					Top         float64 `json:"top"`
					ExpectedTop float64 `json:"expectedTop"`
					NavBottom   float64 `json:"navBottom"`
				}
				b.Eval(`(() => {
					const nav = document.querySelector('#nav');
					const target = document.getElementById('privacy-policy');
					const pad = parseFloat(getComputedStyle(document.documentElement).scrollPaddingTop) || 0;
					const margin = parseFloat(getComputedStyle(target).scrollMarginTop) || 0;
					return {
						top: target.getBoundingClientRect().top,
						expectedTop: pad + margin,
						navBottom: nav.getBoundingClientRect().bottom,
					};
				})()`, &final)
				if final.Top < final.ExpectedTop-2 || final.Top > final.ExpectedTop+3 {
					t.Fatalf("%s: #privacy-policy top = %v after collapse+scroll, want [%v, %v]", tc.name, final.Top, final.ExpectedTop-2, final.ExpectedTop+3)
				}
				if tc.name == "non_sticky" && final.NavBottom > 0 {
					t.Fatalf("non_sticky: expected #nav scrolled off-screen, got bottom=%v", final.NavBottom)
				}
				if tc.name == "sticky" && final.Top < final.NavBottom+8 {
					t.Fatalf("sticky: #privacy-policy top = %v overlaps or is too close to #nav bottom = %v", final.Top, final.NavBottom)
				}

				if tc.name == "non_sticky" {
					b.Click(`.navbar-toggler`)
					b.WaitHasClass("#navbarCollapse", "show")
					var transitionProp string
					b.Eval(`getComputedStyle(document.querySelector('#navbarCollapse')).transitionProperty`, &transitionProp)
					if transitionProp == "none" || transitionProp == "" {
						t.Fatalf("expected CSS transition to be restored on #navbarCollapse after immediate close, got %q", transitionProp)
					}
					b.WaitUntil("#navbarCollapse re-expanded height >= 60", 5*time.Second, func() (bool, string) {
						var h float64
						b.Eval(`document.querySelector('#navbarCollapse').getBoundingClientRect().height`, &h)
						return h >= 60, fmt.Sprintf("height=%v", h)
					})
				}
			})
		}

		// Same-page #hash clicks outside .navbar-collapse (both .anchor and plain content/TOC hash links)
		// must also close any open mobile .navbar-collapse.show
		for _, tc := range []struct {
			name string
			sel  string
		}{
			{"outside_collapse_anchor", "#content-anchor-link"},
			{"outside_collapse_plain_hash", "#content-plain-hash-link"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				b.Visit("/imprint/")
				b.Click(`.navbar-toggler`)
				b.WaitHasClass("#navbarCollapse", "show")
				b.Click(tc.sel)
				b.WaitNotHasClass("#navbarCollapse", "show")
				b.WaitAttr(`.navbar-toggler`, "aria-expanded", "false")
				b.WaitUntil("outside hash link scrolled to #privacy-policy", 5*time.Second, func() (bool, string) {
					var hash string
					var scrollY float64
					b.Eval(`location.hash`, &hash)
					b.Eval(`window.scrollY`, &scrollY)
					return hash == "#privacy-policy" && scrollY > 100, fmt.Sprintf("hash=%q scrollY=%v", hash, scrollY)
				})
			})
		}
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
			const links = Array.from(document.querySelectorAll('.toc nav li a[href*="#"]'));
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
		firstSel := fmt.Sprintf(`.toc nav li a[href=%q]`, first.Href)
		lastSel := fmt.Sprintf(`.toc nav li a[href=%q]`, last.Href)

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

	t.Run("ScrollSpy/IgnoresCookieBannerAndHiddenElements", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_global/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n[asset]\n  text = \"BRAND\"\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/top.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Top\"\n+++\n<div style=\"height: 1100px\">Top</div>\n",
			"content/_index/mid.md":    "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Mid\"\n+++\n<div style=\"height: 1100px\">Mid</div>\n",
			"content/_index/hidden_none.md": "+++\nfragment = \"content\"\nweight = 25\ntitle = \"HiddenNone\"\n+++\n<div style=\"height: 200px\">Hidden</div>\n",
			"content/_index/hidden_vis.md":  "+++\nfragment = \"content\"\nweight = 26\ntitle = \"HiddenVis\"\n+++\n<div style=\"height: 200px\">HiddenVis</div>\n",
		}, "\n[params.privacy]\n  notice = true\n  position = \"top\"\n  storage_key = \"spy-consent\"\n[markup.goldmark.renderer]\n  unsafe = true\n[menu]\n  [[menu.main]]\n    name = \"Mid\"\n    url = \"/#mid\"\n    weight = 10\n  [[menu.main]]\n    name = \"HiddenNone\"\n    url = \"/#hidden_none\"\n    weight = 20\n  [[menu.main]]\n    name = \"HiddenVis\"\n    url = \"/#hidden_vis\"\n    weight = 30\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 600)
		b.Visit("/")
		b.Eval(`(() => {
			document.getElementById('hidden_none').style.display = 'none';
			document.getElementById('hidden_vis').style.visibility = 'hidden';
			window.scrollTo(0, document.querySelector('#mid').getBoundingClientRect().top + window.scrollY - 20);
			window.dispatchEvent(new Event('scroll'));
		})()`, nil)
		b.WaitHasClass(`nav a.nav-link[href="/#mid"]`, "active")
		b.WaitNotHasClass(`nav a.nav-link[href="/#hidden_none"]`, "active")
		b.WaitNotHasClass(`nav a.nav-link[href="/#hidden_vis"]`, "active")

		// Dismiss privacy notice banner (d-none) and verify scroll-spy still tracks #mid.
		b.Click("#syna-consent-banner [data-consent-acknowledge]")
		b.WaitHasClass("#syna-consent-banner", "d-none")
		b.Eval(`window.dispatchEvent(new Event('scroll'));`, nil)
		b.WaitHasClass(`nav a.nav-link[href="/#mid"]`, "active")
		b.WaitNotHasClass(`nav a.nav-link[href="/#hidden_none"]`, "active")
		b.WaitNotHasClass(`nav a.nav-link[href="/#hidden_vis"]`, "active")
	})

	t.Run("Scroll/IDlessHeadingAndStickySubnavPreserveActiveLink", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_global/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n[asset]\n  text = \"BRAND\"\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/sec1.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Section One\"\n+++\n<div style=\"height: 400px\">Intro</div>\n<h2>ID-less Heading Inside Sec1</h2>\n<div style=\"height: 800px\">Body</div>\n",
			"content/_index/subnav.md": "+++\nfragment = \"nav\"\nweight = 15\nsticky = true\n+++\n",
			"content/_index/sec2.md":   "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Section Two\"\n+++\n<div style=\"height: 1200px\">Body</div>\n",
		}, "\n[markup.goldmark.renderer]\n  unsafe = true\n[menu]\n  [[menu.main]]\n    name = \"Sec1\"\n    url = \"/#sec1\"\n    weight = 10\n  [[menu.main]]\n    name = \"Sec2\"\n    url = \"/#sec2\"\n    weight = 20\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 600)
		b.Visit("/")

		// Scroll past the ID-less <h2> inside #sec1 -> #sec1 link must remain active.
		b.Eval(`(() => {
			const h2 = document.querySelector('#sec1 h2');
			if (!h2 || h2.id) throw new Error('expected ID-less h2 inside #sec1');
			window.scrollTo(0, h2.getBoundingClientRect().top + window.scrollY + 50);
			window.dispatchEvent(new Event('scroll'));
		})()`, nil)
		b.WaitHasClass(`#nav a.nav-link[href="/#sec1"]`, "active")

		// Scroll into #sec2 past sticky #subnav -> #subnav sticks, and #sec2 becomes active (not cleared by sticky #subnav).
		b.Eval(`(() => {
			const s2 = document.querySelector('#sec2');
			window.scrollTo(0, s2.getBoundingClientRect().top + window.scrollY + 50);
			window.dispatchEvent(new Event('scroll'));
		})()`, nil)
		b.WaitHasClass(`#nav a.nav-link[href="/#sec2"]`, "active")
		b.WaitNotHasClass(`#nav a.nav-link[href="/#sec1"]`, "active")
	})

	t.Run("Scroll/StickyNavAnchorAndDirectHashClearNavbar", func(t *testing.T) {
		t.Run("direct_hash_load", func(t *testing.T) {
			b := newBrowser(t)
			b.SetViewport(1280, 800)
			b.Visit("/docs/rss/#enabling-feeds")

			b.WaitUntil("#enabling-feeds clears #nav and is active in TOC", 5*time.Second, func() (bool, string) {
				var st struct {
					NavBottom       float64 `json:"navBottom"`
					EnablingTop     float64 `json:"enablingTop"`
					EnablingBottom  float64 `json:"enablingBottom"`
					SiteConfigTop   float64 `json:"siteConfigTop"`
					EnablingActive  bool    `json:"enablingActive"`
					SiteConfigActiv bool    `json:"siteConfigActive"`
				}
				b.Eval(`(() => {
					const nav = document.querySelector('#nav');
					const en = document.getElementById('enabling-feeds');
					const sc = document.getElementById('site-configuration');
					const enLink = document.querySelector('.content-sidebar .toc nav a[href$="#enabling-feeds"]');
					const scLink = document.querySelector('.content-sidebar .toc nav a[href$="#site-configuration"]');
					return {
						navBottom: nav.getBoundingClientRect().bottom,
						enablingTop: en.getBoundingClientRect().top,
						enablingBottom: en.getBoundingClientRect().bottom,
						siteConfigTop: sc.getBoundingClientRect().top,
						enablingActive: Boolean(enLink && enLink.classList.contains('active')),
						siteConfigActive: Boolean(scLink && scLink.classList.contains('active')),
					};
				})()`, &st)
				ok := st.EnablingTop >= st.NavBottom+8 &&
					st.EnablingTop <= st.NavBottom+24 &&
					st.SiteConfigTop > st.EnablingBottom &&
					st.EnablingActive &&
					!st.SiteConfigActiv
				return ok, fmt.Sprintf("%+v", st)
			})
		})

		t.Run("toc_anchor_clicks", func(t *testing.T) {
			b := newBrowser(t)
			b.SetViewport(1280, 800)
			b.Visit("/docs/rss/")

			b.Click(`.content-sidebar .toc nav a.anchor[href="/docs/rss/#enabling-feeds"]`)
			b.WaitUntil("clicked #enabling-feeds settled below #nav and active", 5*time.Second, func() (bool, string) {
				var st struct {
					Hash            string  `json:"hash"`
					NavBottom       float64 `json:"navBottom"`
					EnablingTop     float64 `json:"enablingTop"`
					EnablingActive  bool    `json:"enablingActive"`
					SiteConfigActiv bool    `json:"siteConfigActive"`
				}
				b.Eval(`(() => {
					const nav = document.querySelector('#nav');
					const en = document.getElementById('enabling-feeds');
					const enLink = document.querySelector('.content-sidebar .toc nav a[href$="#enabling-feeds"]');
					const scLink = document.querySelector('.content-sidebar .toc nav a[href$="#site-configuration"]');
					return {
						hash: location.hash,
						navBottom: nav.getBoundingClientRect().bottom,
						enablingTop: en.getBoundingClientRect().top,
						enablingActive: Boolean(enLink && enLink.classList.contains('active')),
						siteConfigActive: Boolean(scLink && scLink.classList.contains('active')),
					};
				})()`, &st)
				ok := st.Hash == "#enabling-feeds" &&
					st.EnablingTop >= st.NavBottom+8 &&
					st.EnablingTop <= st.NavBottom+24 &&
					st.EnablingActive &&
					!st.SiteConfigActiv
				return ok, fmt.Sprintf("%+v", st)
			})

			b.Click(`.content-sidebar .toc nav a.anchor[href="/docs/rss/#site-configuration"]`)
			b.WaitUntil("clicked #site-configuration settled below #nav and active", 5*time.Second, func() (bool, string) {
				var st struct {
					Hash            string  `json:"hash"`
					NavBottom       float64 `json:"navBottom"`
					SiteConfigTop   float64 `json:"siteConfigTop"`
					EnablingActive  bool    `json:"enablingActive"`
					SiteConfigActiv bool    `json:"siteConfigActive"`
				}
				b.Eval(`(() => {
					const nav = document.querySelector('#nav');
					const sc = document.getElementById('site-configuration');
					const enLink = document.querySelector('.content-sidebar .toc nav a[href$="#enabling-feeds"]');
					const scLink = document.querySelector('.content-sidebar .toc nav a[href$="#site-configuration"]');
					return {
						hash: location.hash,
						navBottom: nav.getBoundingClientRect().bottom,
						siteConfigTop: sc.getBoundingClientRect().top,
						enablingActive: Boolean(enLink && enLink.classList.contains('active')),
						siteConfigActive: Boolean(scLink && scLink.classList.contains('active')),
					};
				})()`, &st)
				ok := st.Hash == "#site-configuration" &&
					st.SiteConfigTop >= st.NavBottom+8 &&
					st.SiteConfigTop <= st.NavBottom+24 &&
					st.SiteConfigActiv &&
					!st.EnablingActive
				return ok, fmt.Sprintf("%+v", st)
			})
		})

		t.Run("direct_hash_no_js", func(t *testing.T) {
			b := newBrowser(t)
			b.SetViewport(1280, 800)
			b.SetScriptExecutionDisabled(true)
			defer b.SetScriptExecutionDisabled(false)
			b.Visit("/docs/rss/#enabling-feeds")

			b.WaitUntil("no-JS #enabling-feeds clears #nav", 5*time.Second, func() (bool, string) {
				var st struct {
					NavBottom   float64 `json:"navBottom"`
					EnablingTop float64 `json:"enablingTop"`
				}
				b.Eval(`(() => {
					const nav = document.querySelector('#nav');
					const en = document.getElementById('enabling-feeds');
					return {
						navBottom: nav.getBoundingClientRect().bottom,
						enablingTop: en.getBoundingClientRect().top,
					};
				})()`, &st)
				return st.EnablingTop >= st.NavBottom+8, fmt.Sprintf("%+v", st)
			})
		})
	})

	t.Run("Scroll/StickyNavEdgeCases", func(t *testing.T) {
		docBody := "<p><a id=\"jump-third\" href=\"#third-heading\">Jump third</a> | <a id=\"jump-services\" class=\"anchor\" href=\"#services\">Jump services</a></p>\n" +
			"<div style=\"height: 400px\">Intro</div>\n\n" +
			"## First Heading\n\n" +
			"### Second Heading\n\n" +
			"<div style=\"height: 500px\">Middle</div>\n\n" +
			"## Third Heading\n\n" +
			"<div style=\"height: 1200px\">Tail</div>\n"
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"static/images/logo.svg":   testkit.SVGSample,
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",

			"content/tall/index.md": "+++\ntitle = \"Tall Sticky\"\n+++\n",
			"content/tall/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n[asset]\n  text = \"BRAND\"\n" +
				"[[prepend]]\n  name = \"First\"\n  url = \"#first-heading\"\n" +
				"[[prepend]]\n  name = \"Second\"\n  url = \"#second-heading\"\n" +
				"[[prepend]]\n  name = \"Services\"\n  url = \"#services\"\n+++\n",
			"content/tall/content.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Tall Page\"\n+++\n" + docBody,
			"content/tall/services.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Services\"\n+++\n<div style=\"height: 1200px\">Services</div>\n",

			"content/multi/index.md": "+++\ntitle = \"Multi Sticky\"\n+++\n",
			"content/multi/nav1.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\nbackground = \"dark\"\n[asset]\n  text = \"NAV1\"\n" +
				"[[prepend]]\n  name = \"First\"\n  url = \"#first-heading\"\n" +
				"[[prepend]]\n  name = \"Second\"\n  url = \"#second-heading\"\n+++\n",
			"content/multi/nav2.md":    "+++\nfragment = \"nav\"\nweight = 2\nsticky = true\nbackground = \"secondary\"\n[asset]\n  text = \"NAV2\"\n+++\n",
			"content/multi/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Multi Page\"\n+++\n" + docBody,

			"content/plain/index.md": "+++\ntitle = \"Non Sticky\"\n+++\n",
			"content/plain/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = false\n[asset]\n  text = \"BRAND\"\n" +
				"[[prepend]]\n  name = \"First\"\n  url = \"#first-heading\"\n" +
				"[[prepend]]\n  name = \"Second\"\n  url = \"#second-heading\"\n+++\n",
			"content/plain/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Plain Page\"\n+++\n" + docBody,
		}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

		// Separate server with unconditional 96px tall sticky navbar so direct initial load
		// starts with the real 96px height while SSR <head> emits --header-height: 56px.
		tallSrv := buildAndServeE2ESite(t, "", map[string]string{
			"static/images/logo.svg":   testkit.SVGSample,
			"assets/styles/custom.css": "nav.fragment[data-sticky-nav=\"true\"] { min-height: 96px; }\n",
			"content/_global/index.md": "+++\nheadless = true\n+++\n",
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/tall/index.md":    "+++\ntitle = \"Tall Sticky\"\n+++\n",
			"content/tall/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n[asset]\n  text = \"BRAND\"\n" +
				"[[prepend]]\n  name = \"First\"\n  url = \"#first-heading\"\n" +
				"[[prepend]]\n  name = \"Second\"\n  url = \"#second-heading\"\n" +
				"[[prepend]]\n  name = \"Services\"\n  url = \"#services\"\n+++\n",
			"content/tall/content.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Tall Page\"\n+++\n" + docBody,
			"content/tall/services.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Services\"\n+++\n<div style=\"height: 1200px\">Services</div>\n",
		}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

		t.Run("tall_sticky_nav_direct_hash_and_plain_link", func(t *testing.T) {
			b := testkit.NewSession(t, sharedDriver, tallSrv)
			b.SetViewport(1280, 700)
			b.Visit("/tall/#first-heading")

			b.WaitUntil("#first-heading realigns below 96px sticky nav and is active", 5*time.Second, func() (bool, string) {
				var st struct {
					HeaderH      float64 `json:"headerH"`
					NavBottom    float64 `json:"navBottom"`
					FirstTop     float64 `json:"firstTop"`
					FirstActive  bool    `json:"firstActive"`
					SecondActive bool    `json:"secondActive"`
				}
				b.Eval(`(() => {
					const nav = document.querySelector('#nav');
					const first = document.getElementById('first-heading');
					const a1 = document.querySelector('nav a.nav-link[href="#first-heading"]');
					const a2 = document.querySelector('nav a.nav-link[href="#second-heading"]');
					return {
						headerH: parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--header-height')) || 0,
						navBottom: nav.getBoundingClientRect().bottom,
						firstTop: first.getBoundingClientRect().top,
						firstActive: Boolean(a1 && a1.classList.contains('active')),
						secondActive: Boolean(a2 && a2.classList.contains('active')),
					};
				})()`, &st)
				ok := st.HeaderH >= 96 &&
					st.FirstTop >= st.NavBottom+8 &&
					st.FirstActive &&
					!st.SecondActive
				return ok, fmt.Sprintf("%+v", st)
			})

			b.Click("#jump-third")
			b.WaitUntil("plain #third-heading link clears 96px sticky nav", 5*time.Second, func() (bool, string) {
				var st struct {
					Hash      string  `json:"hash"`
					NavBottom float64 `json:"navBottom"`
					ThirdTop  float64 `json:"thirdTop"`
				}
				b.Eval(`({
					hash: location.hash,
					navBottom: document.querySelector('#nav').getBoundingClientRect().bottom,
					thirdTop: document.getElementById('third-heading').getBoundingClientRect().top,
				})`, &st)
				return st.Hash == "#third-heading" && st.ThirdTop >= st.NavBottom+8, fmt.Sprintf("%+v", st)
			})
		})

		t.Run("multiple_stacked_sticky_navs_direct_hash", func(t *testing.T) {
			b := testkit.NewSession(t, sharedDriver, srv)
			b.SetViewport(1280, 700)
			b.Visit("/multi/#first-heading")

			b.WaitUntil("#first-heading clears stacked #nav2 and is active", 5*time.Second, func() (bool, string) {
				var st struct {
					Nav2Bottom   float64 `json:"nav2Bottom"`
					FirstTop     float64 `json:"firstTop"`
					FirstActive  bool    `json:"firstActive"`
					SecondActive bool    `json:"secondActive"`
				}
				b.Eval(`(() => {
					const nav2 = document.querySelector('#nav2');
					const first = document.getElementById('first-heading');
					const a1 = document.querySelector('#nav1 a.nav-link[href="#first-heading"]');
					const a2 = document.querySelector('#nav1 a.nav-link[href="#second-heading"]');
					return {
						nav2Bottom: nav2.getBoundingClientRect().bottom,
						firstTop: first.getBoundingClientRect().top,
						firstActive: Boolean(a1 && a1.classList.contains('active')),
						secondActive: Boolean(a2 && a2.classList.contains('active')),
					};
				})()`, &st)
				return st.Nav2Bottom >= 100 && st.FirstTop >= st.Nav2Bottom+8 && st.FirstTop <= st.Nav2Bottom+24 && st.FirstActive && !st.SecondActive, fmt.Sprintf("%+v", st)
			})
		})

		t.Run("full_bleed_section_anchor_flush_below_sticky_nav", func(t *testing.T) {
			b := testkit.NewSession(t, sharedDriver, srv)
			b.SetViewport(1280, 700)
			b.Visit("/tall/")

			b.Click(`nav a.nav-link.anchor[href="#services"]`)
			b.WaitUntil("#services lands flush at navBottom and is active", 5*time.Second, func() (bool, string) {
				var st struct {
					Hash        string  `json:"hash"`
					HeaderH     float64 `json:"headerH"`
					NavBottom   float64 `json:"navBottom"`
					ServicesTop float64 `json:"servicesTop"`
					Active      bool    `json:"active"`
				}
				b.Eval(`(() => {
					const nav = document.querySelector('#nav');
					const s = document.getElementById('services');
					const a = document.querySelector('nav a.nav-link.anchor[href="#services"]');
					return {
						hash: location.hash,
						headerH: parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--header-height')) || 0,
						navBottom: nav.getBoundingClientRect().bottom,
						servicesTop: s.getBoundingClientRect().top,
						active: Boolean(a && a.classList.contains('active')),
					};
				})()`, &st)
				diff := st.ServicesTop - st.NavBottom
				return st.Hash == "#services" && diff >= -2 && diff <= 6 && math.Abs(st.ServicesTop-st.HeaderH) <= 6 && st.Active, fmt.Sprintf("%+v", st)
			})
		})

		t.Run("non_sticky_nav_direct_hash_preserves_heading_active", func(t *testing.T) {
			b := testkit.NewSession(t, sharedDriver, srv)
			b.SetViewport(1280, 700)
			b.Visit("/plain/#first-heading")

			b.WaitUntil("non-sticky #first-heading lands at ~16px and is active", 5*time.Second, func() (bool, string) {
				var st struct {
					FirstTop     float64 `json:"firstTop"`
					FirstActive  bool    `json:"firstActive"`
					SecondActive bool    `json:"secondActive"`
				}
				b.Eval(`(() => {
					const first = document.getElementById('first-heading');
					const a1 = document.querySelector('nav a.nav-link[href="#first-heading"]');
					const a2 = document.querySelector('nav a.nav-link[href="#second-heading"]');
					return {
						firstTop: first.getBoundingClientRect().top,
						firstActive: Boolean(a1 && a1.classList.contains('active')),
						secondActive: Boolean(a2 && a2.classList.contains('active')),
					};
				})()`, &st)
				return st.FirstTop >= 12 && st.FirstTop <= 20 && st.FirstActive && !st.SecondActive, fmt.Sprintf("%+v", st)
			})
		})
	})
}
