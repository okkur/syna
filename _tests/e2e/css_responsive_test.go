package e2e

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCSSResponsiveBreakpointsReducedMotionAndTableCascade(t *testing.T) {
	t.Run("NavSecondaryContrastDefaultAndLight", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			cfg  string
		}{
			{"default_dark_secondary", ""},
			{"custom_light_secondary", "\n[params.colors]\n  secondary = \"#adb5bd\"\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				srv := buildAndServeE2ESite(t, "", map[string]string{
					"content/_index.md":       "+++\ntitle = \"Nav Contrast\"\n+++\n",
					"content/_index/index.md": "+++\nheadless = true\n+++\n",
					"content/_index/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nbackground = \"secondary\"\n[asset]\n  text = \"Brand\"\n+++\n",
				}, tc.cfg+"\n[[menu.main]]\n  name = \"Docs\"\n  url = \"/\"\n  weight = 10\n")
				b := testkit.NewSession(t, sharedDriver, srv)
				b.Visit("/")
				var res struct {
					BrandRatio float64 `json:"brandRatio"`
					LinkRatio  float64 `json:"linkRatio"`
				}
				b.Eval(`(() => {
					function parseRGB(s) {
						const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
						return m ? [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]] : [0, 0, 0, 1];
					}
					function blend(fg, bg) {
						const a = fg[3] + bg[3] * (1 - fg[3]);
						return [(fg[0]*fg[3]+bg[0]*bg[3]*(1-fg[3]))/a, (fg[1]*fg[3]+bg[1]*bg[3]*(1-fg[3]))/a, (fg[2]*fg[3]+bg[2]*bg[3]*(1-fg[3]))/a, a];
					}
					function lum(rgb) {
						const f = c => { c /= 255; return c <= 0.03928 ? c/12.92 : Math.pow((c+0.055)/1.055, 2.4); };
						return 0.2126*f(rgb[0]) + 0.7152*f(rgb[1]) + 0.0722*f(rgb[2]);
					}
					function ratio(a, b) { const l1 = lum(a), l2 = lum(b); return (Math.max(l1,l2)+0.05)/(Math.min(l1,l2)+0.05); }
					const bg = parseRGB(getComputedStyle(document.querySelector('#nav')).backgroundColor);
					const brand = blend(parseRGB(getComputedStyle(document.querySelector('#nav .navbar-brand')).color), bg);
					const link = blend(parseRGB(getComputedStyle(document.querySelector('#nav .nav-link')).color), bg);
					return { brandRatio: ratio(brand, bg), linkRatio: ratio(link, bg) };
				})()`, &res)
				if res.BrandRatio < 4.5 || res.LinkRatio < 4.5 {
					t.Fatalf("nav bg-secondary contrast below 4.5: %+v", res)
				}
			})
		}
	})

	t.Run("ExactBreakpointBoundaries", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":              "+++\ntitle = \"Breakpoints\"\n+++\n",
			"content/_index/index.md":        "+++\nheadless = true\n+++\n",
			"content/_index/nav.md":          "+++\nfragment = \"nav\"\nweight = 1\n[asset]\n  text = \"Brand\"\n+++\n",
			"content/_index/items/index.md":  "+++\nfragment = \"items\"\nweight = 10\n+++\n",
			"content/_index/items/i1.md":     "+++\nweight = 10\ntitle = \"I1\"\n+++\nOne\n",
			"content/_index/items/i2.md":     "+++\nweight = 20\ntitle = \"I2\"\n+++\nTwo\n",
			"content/_index/member/index.md": "+++\nfragment = \"member\"\nweight = 20\n+++\n",
			"content/_index/member/m1.md":    "+++\nweight = 10\ntitle = \"M1\"\n+++\nBio\n",
			"content/_index/member/m2.md":    "+++\nweight = 20\ntitle = \"M2\"\n+++\nBio\n",
			"content/_index/list.md":         "+++\nfragment = \"list\"\nweight = 30\nsection = \"posts\"\ntiled = true\n+++\n",
			"content/posts/_index.md":        "+++\ntitle = \"Posts\"\n+++\n",
			"content/posts/p1.md":            "+++\nfragment = \"content\"\ntitle = \"P1\"\ndate = \"2025-01-01\"\n+++\nOne\n",
			"content/posts/p2.md":            "+++\nfragment = \"content\"\ntitle = \"P2\"\ndate = \"2025-01-02\"\n+++\nTwo\n",
		}, "\n[[menu.main]]\n  name = \"Home\"\n  url = \"/\"\n  weight = 10\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		check := func(w int) (toggler, items, list string) {
			b.SetViewport(w, 900)
			var st struct {
				Toggler string `json:"toggler"`
				Items   string `json:"items"`
				List    string `json:"list"`
			}
			b.Eval(`({
				toggler: getComputedStyle(document.querySelector('#nav .navbar-toggler')).display,
				items: getComputedStyle(document.querySelector('.items.items-grid')).display,
				list: getComputedStyle(document.querySelector('.list-tiled-grid')).display,
			})`, &st)
			return st.Toggler, st.Items, st.List
		}
		if tog, it, ls := check(575); tog == "none" || it == "grid" || ls == "grid" {
			t.Fatalf("575px unexpected: toggler=%s items=%s list=%s", tog, it, ls)
		}
		if tog, it, ls := check(576); tog == "none" || it == "grid" || ls == "grid" {
			t.Fatalf("576px unexpected: toggler=%s items=%s list=%s", tog, it, ls)
		}
		if _, it, _ := check(767); it == "grid" {
			t.Fatalf("767px items-grid should not be grid yet")
		}
		if _, it, ls := check(768); it != "grid" || ls == "grid" {
			t.Fatalf("768px unexpected: items=%s list=%s", it, ls)
		}
		if tog, _, ls := check(991); tog == "none" || ls == "grid" {
			t.Fatalf("991px unexpected: toggler=%s list=%s", tog, ls)
		}
		if tog, _, ls := check(992); tog != "none" || ls != "grid" {
			t.Fatalf("992px unexpected: toggler=%s list=%s", tog, ls)
		}
		if tog, _, ls := check(1199); tog != "none" || ls != "grid" {
			t.Fatalf("1199px unexpected: toggler=%s list=%s", tog, ls)
		}
		if tog, _, ls := check(1200); tog != "none" || ls != "grid" {
			t.Fatalf("1200px unexpected: toggler=%s list=%s", tog, ls)
		}
	})

	t.Run("TableCascadeAndCustomCSSOverride", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"assets/styles/custom.css": ".syna-custom-override { letter-spacing: 3px; }\n",
			"content/_index.md":        "+++\ntitle = \"Table Cascade\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/t_pri.md":  "+++\nfragment = \"content\"\nweight = 10\nbackground = \"primary\"\ntitle = \"Primary\"\n+++\n| A | B |\n|---|---|\n| 1 | 2 |\n\n<div class=\"card p-2 bg-white\">\n\n| C | D |\n|---|---|\n| 3 | 4 |\n\n</div>\n",
			"content/_index/t_sec.md":  "+++\nfragment = \"content\"\nweight = 20\nbackground = \"secondary\"\ntitle = \"Secondary\"\n+++\n| E | F |\n|---|---|\n| 5 | 6 |\n\n<span class=\"syna-custom-override\">Custom</span>\n",
		}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		var res struct {
			CustomLS string   `json:"customLS"`
			Failures []string `json:"failures"`
			Checked  int      `json:"checked"`
		}
		b.Eval(`(() => {
			function parseRGB(s) {
				const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
				return m ? [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]] : [0, 0, 0, 0];
			}
			function blend(fg, bg) {
				const a = fg[3] + bg[3] * (1 - fg[3]);
				if (a === 0) return [255, 255, 255, 1];
				return [(fg[0]*fg[3]+bg[0]*bg[3]*(1-fg[3]))/a, (fg[1]*fg[3]+bg[1]*bg[3]*(1-fg[3]))/a, (fg[2]*fg[3]+bg[2]*bg[3]*(1-fg[3]))/a, a];
			}
			function effBg(el) {
				const layers = [];
				for (let cur = el; cur && cur.nodeType === 1; cur = cur.parentElement) {
					const c = parseRGB(getComputedStyle(cur).backgroundColor);
					if (c[3] > 0) layers.push(c);
					if (c[3] >= 1) break;
				}
				let out = [255, 255, 255, 1];
				for (let i = layers.length-1; i >= 0; i--) out = blend(layers[i], out);
				return out;
			}
			function lum(rgb) {
				const f = c => { c /= 255; return c <= 0.03928 ? c/12.92 : Math.pow((c+0.055)/1.055, 2.4); };
				return 0.2126*f(rgb[0]) + 0.7152*f(rgb[1]) + 0.0722*f(rgb[2]);
			}
			function ratio(a, b) { const l1 = lum(a), l2 = lum(b); return (Math.max(l1,l2)+0.05)/(Math.min(l1,l2)+0.05); }
			let checked = 0;
			const failures = [];
			for (const el of document.querySelectorAll('table th, table td')) {
				checked++;
				const bg = effBg(el);
				const fg = blend(parseRGB(getComputedStyle(el).color), bg);
				const r = ratio(fg, bg);
				if (r < 4.5) failures.push(el.textContent.trim() + ' ratio=' + r.toFixed(2));
			}
			return {
				customLS: getComputedStyle(document.querySelector('.syna-custom-override')).letterSpacing,
				failures,
				checked,
			};
		})()`, &res)
		if res.CustomLS != "3px" {
			t.Fatalf("expected custom.css override letter-spacing=3px, got %q", res.CustomLS)
		}
		if res.Checked < 8 || len(res.Failures) > 0 {
			t.Fatalf("table contrast cascade failed (checked=%d): %v", res.Checked, res.Failures)
		}
	})

	t.Run("ReducedMotionTransitions", func(t *testing.T) {
		b := newBrowser(t)
		if _, err := sharedDriver.SendCmd("Emulation.setEmulatedMedia", map[string]any{
			"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}},
		}); err != nil {
			t.Fatalf("setEmulatedMedia: %v", err)
		}
		defer func() {
			_, _ = sharedDriver.SendCmd("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
		}()
		b.Visit("/fragments/portfolio/")
		b.Eval(`window.syna.showModal({ title: 'Reduced' })`, nil)
		b.WaitCount(".modal.show .modal-dialog", 1)
		var dur string
		b.Eval(`getComputedStyle(document.querySelector('.modal.show .modal-dialog')).transitionDuration`, &dur)
		if dur != "0s" && dur != "0ms" {
			t.Fatalf("expected reduced-motion .modal-dialog transitionDuration=0s, got %q", dur)
		}
	})
}
