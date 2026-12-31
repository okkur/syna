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
				b.Eval(`(() => {`+contrastHelpersJS+`
					const bg = effectiveBg(document.querySelector('#nav'));
					const brand = blend(parseRGBA(getComputedStyle(document.querySelector('#nav .navbar-brand')).color), bg);
					const link = blend(parseRGBA(getComputedStyle(document.querySelector('#nav .nav-link')).color), bg);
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
			"content/_index/list.md":         "+++\nfragment = \"list\"\nweight = 30\nsection = \"posts\"\nlayout = \"tiles\"\n+++\n",
			"content/posts/_index.md":        "+++\ntitle = \"Posts\"\n+++\n",
			"content/posts/p1.md":            "+++\nfragment = \"content\"\ntitle = \"P1\"\ndate = \"2025-01-01\"\n+++\nOne\n",
			"content/posts/p2.md":            "+++\nfragment = \"content\"\ntitle = \"P2\"\ndate = \"2025-01-02\"\n+++\nTwo\n",
		}, "\n[[menu.main]]\n  name = \"Home\"\n  url = \"/\"\n  weight = 10\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		type bpState struct {
			Toggler        string `json:"toggler"`
			Items          string `json:"items"`
			List           string `json:"list"`
			Member         string `json:"member"`
			MemberCols     int    `json:"memberCols"`
			ContainerMaxW  string `json:"containerMaxW"`
			ContainerFluid bool   `json:"containerFluid"`
		}
		check := func(w int) bpState {
			b.SetViewport(w, 900)
			var st bpState
			b.Eval(`(() => {
				const mem = getComputedStyle(document.querySelector('.member-grid'));
				const cols = mem.gridTemplateColumns && mem.gridTemplateColumns !== 'none'
					? mem.gridTemplateColumns.trim().split(/\s+/).length : 0;
				const cont = document.querySelector('#items .container');
				const pcs = getComputedStyle(cont.parentElement);
				const parentInner = cont.parentElement.clientWidth - parseFloat(pcs.paddingLeft) - parseFloat(pcs.paddingRight);
				return {
					toggler: getComputedStyle(document.querySelector('#nav .navbar-toggler')).display,
					items: getComputedStyle(document.querySelector('.items.items-grid')).display,
					list: getComputedStyle(document.querySelector('.list-tiled-grid')).display,
					member: mem.display,
					memberCols: cols,
					containerMaxW: getComputedStyle(cont).maxWidth,
					containerFluid: Math.abs(cont.getBoundingClientRect().width - parentInner) <= 1,
				};
			})()`, &st)
			return st
		}
		if st := check(575); st.Toggler == "none" || st.Items == "grid" || st.List == "grid" || st.Member == "grid" || !st.ContainerFluid {
			t.Fatalf("575px unexpected: %+v", st)
		}
		if st := check(576); st.Toggler == "none" || st.Items == "grid" || st.List == "grid" || st.Member == "grid" || st.ContainerMaxW != "540px" {
			t.Fatalf("576px unexpected: %+v", st)
		}
		if st := check(767); st.Items == "grid" || st.Member == "grid" || st.ContainerMaxW != "540px" {
			t.Fatalf("767px unexpected: %+v", st)
		}
		if st := check(768); st.Items != "grid" || st.List == "grid" || st.Member != "grid" || st.MemberCols != 2 || st.ContainerMaxW != "720px" {
			t.Fatalf("768px unexpected: %+v", st)
		}
		if st := check(991); st.Toggler == "none" || st.List == "grid" || st.Member != "grid" || st.ContainerMaxW != "720px" {
			t.Fatalf("991px unexpected: %+v", st)
		}
		if st := check(992); st.Toggler != "none" || st.List != "grid" || st.Member != "grid" || st.MemberCols != 2 || st.ContainerMaxW != "960px" {
			t.Fatalf("992px unexpected: %+v", st)
		}
		if st := check(1199); st.Toggler != "none" || st.List != "grid" || st.ContainerMaxW != "960px" {
			t.Fatalf("1199px unexpected: %+v", st)
		}
		if st := check(1200); st.Toggler != "none" || st.List != "grid" || st.ContainerMaxW != "1140px" {
			t.Fatalf("1200px unexpected: %+v", st)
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
		b.Eval(`(() => {`+contrastHelpersJS+`
			let checked = 0;
			const failures = [];
			for (const el of document.querySelectorAll('table th, table td')) {
				checked++;
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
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
		b.SetReducedMotion(true)
		b.SetViewport(600, 800)
		b.Visit("/fragments/portfolio/")
		b.Eval(`window.syna.showModal({ title: 'Reduced' })`, nil)
		b.WaitCount(".modal.show .modal-dialog", 1)
		var durations struct {
			Modal string `json:"modal"`
			Nav   string `json:"nav"`
		}
		b.Eval(`({
			modal: getComputedStyle(document.querySelector('.modal.show .modal-dialog')).transitionDuration,
			nav: getComputedStyle(document.querySelector('#navbarCollapse')).transitionDuration,
		})`, &durations)
		if (durations.Modal != "0s" && durations.Modal != "0ms") || (durations.Nav != "0s" && durations.Nav != "0ms") {
			t.Fatalf("expected reduced-motion transitionDuration=0s, got %+v", durations)
		}

		b.Visit("/fragments/stats/")
		var statDur string
		b.Eval(`getComputedStyle(document.querySelector('.syna-stat-card--link') || document.querySelector('.syna-stat-card')).transitionDuration`, &statDur)
		if statDur != "0s" && statDur != "0ms" {
			t.Fatalf("expected reduced-motion .syna-stat-card transitionDuration=0s, got %q", statDur)
		}
	})
}
