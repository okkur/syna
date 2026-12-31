package e2e

import (
	"fmt"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestContrastRegressionsAcrossCardsSlotsAndBlackBg(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":             "+++\ntitle = \"Contrast\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/pricing/index.md": "+++\nfragment = \"pricing\"\nweight = 10\ntitle = \"Pricing\"\n+++\n",
		"content/_index/pricing/p1.md": "+++\nweight = 10\ntitle = \"Pro\"\nsubtitle = \"See [details](https://example.test)\"\nprice = \"$10\"\nheader_bg = \"primary\"\nbg = \"dark\"\nbutton_text = \"Buy\"\n+++\n",
		"content/_index/dark_host.md":  "+++\nfragment = \"content\"\nweight = 20\nbackground = \"dark\"\ntitle = \"Dark\"\n+++\n> Quoted\n\n<footer class=\"blockquote-footer\">Author</footer>\n\n<div class=\"card\"><div class=\"card-body\">Card body text</div></div>\n",
		"content/_index/dark_author.md": "+++\nfragment = \"author\"\nslot = \"dark_host/after-content\"\nweight = 10\nname = \"Jane Doe\"\n+++\nBio text\n",
		"content/_index/prim_host.md":  "+++\nfragment = \"content\"\nweight = 30\nbackground = \"primary\"\ntitle = \"Primary\"\n+++\nBody\n",
		"content/_index/prim_stats.md": "+++\nfragment = \"stats\"\nslot = \"prim_host/after-content\"\nweight = 10\nstyle = \"flat\"\n[[metrics]]\n  value = \"42\"\n  label = \"Users\"\n+++\n",
		"content/_index/black_events.md": "+++\nfragment = \"events\"\nweight = 40\nbackground = \"black\"\nrepo = \"okkur/syna\"\nprepopulate = false\nconsent = false\n+++\n",
		"content/_index/black_search.md": "+++\nfragment = \"search\"\nweight = 50\nbackground = \"black\"\n+++\n",
		"content/_index/black_contact.md": "+++\nfragment = \"contact\"\nweight = 60\nbackground = \"black\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/prim_list.md":  "+++\nfragment = \"list\"\nweight = 70\nbackground = \"primary\"\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/posts/_index.md":      "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":          "+++\nfragment = \"content\"\ntitle = \"Post 1\"\n+++\nPost body\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 900)
	b.Visit("/")

	// Trigger validation error on #black_contact so .form-error is rendered and checked too.
	b.Eval(`(() => {
		const inp = document.querySelector('#black_contact input[name="email"]');
		if (inp) {
			inp.value = 'invalid-email';
			inp.dispatchEvent(new Event('blur', { bubbles: true }));
		}
	})()`, nil)
	b.WaitCountGreaterThan("#black_contact .form-error", 0)

	var results []struct {
		Name  string  `json:"name"`
		Ratio float64 `json:"ratio"`
	}
	b.Eval(`(() => {`+contrastHelpersJS+`
		const out = [];
		const add = (name, sel) => {
			const el = document.querySelector(sel);
			if (!el) { out.push({ name, ratio: -1 }); return; }
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
			out.push({ name, ratio: Math.round(ratio(fg, bg) * 100) / 100 });
		};
		add('pricing-header-link', '#pricing .card-header.bg-primary a');
		add('dark-slot-author-name', '#dark_author h3');
		add('dark-blockquote-footer', '#dark_host .blockquote-footer');
		add('dark-plain-card-body', '#dark_host .card .card-body');
		add('prim-slot-stats-value', '#prim_stats .syna-stat__value');
		add('black-events-status', '#black_events .codehosting-events__status');
		add('black-search-input', '#black_search input.form-control');
		add('black-search-btn', '#black_search button.btn');
		add('black-contact-input', '#black_contact input[name="email"]');
		add('black-contact-submit', '#black_contact .submit-btn');
		add('black-contact-error', '#black_contact .form-error');
		add('prim-list-chevron', '#prim_list .syna-collapse-icon');
		return out;
	})()`, &results)

	for _, r := range results {
		if r.Ratio < 4.5 {
			t.Errorf("%s contrast ratio = %.2f (want >= 4.50)", r.Name, r.Ratio)
		}
	}
}

func TestOutlineButtonContrastAcrossAllSurfacesAndNestedCards(t *testing.T) {
	variants := []string{"primary", "secondary", "success", "info", "warning", "danger", "light", "dark"}
	var btns strings.Builder
	for _, v := range variants {
		btns.WriteString(`<a class="btn btn-outline-` + v + `" href="#` + v + `">` + v + `</a> `)
	}
	btnHTML := btns.String()

	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Outline Contrast\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
	}
	surfaces := []string{"white", "light", "secondary", "primary", "dark", "black"}
	for i, s := range surfaces {
		extra := ""
		if s == "dark" || s == "secondary" {
			extra = "\n\n<div class=\"card\"><div class=\"card-body\">" + btnHTML + "</div></div>\n"
		}
		files["content/_index/surf-"+s+".md"] = "+++\nfragment = \"content\"\nweight = " +
			string(rune('1'+i)) + "0\nbackground = \"" + s + "\"\ntitle = \"Surface " + s + "\"\n+++\n\n" + btnHTML + extra
	}

	srv := buildAndServeE2ESite(t, "", files, "\n[markup.goldmark.renderer]\n  unsafe = true\n")
	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 900)
	b.Visit("/")

	var res struct {
		Checked  int      `json:"checked"`
		Failures []string `json:"failures"`
	}
	b.Eval(`(() => {`+contrastHelpersJS+`
		let checked = 0;
		const failures = [];
		for (const el of document.querySelectorAll('section a.btn[class*="btn-outline-"]')) {
			const cs = getComputedStyle(el);
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(cs.color), bg);
			const bd = blend(parseRGBA(cs.borderTopColor), bg);
			const textRatio = ratio(fg, bg);
			const borderRatio = ratio(bd, bg);
			checked++;
			const sec = el.closest('[id]') ? el.closest('[id]').id : '';
			const inCard = el.closest('.card') ? ' .card' : '';
			if (textRatio < 4.5) {
				failures.push(sec + inCard + ' ' + el.className + ' text ratio=' + textRatio.toFixed(2) + ' < 4.5');
			}
			if (borderRatio < 3.0) {
				failures.push(sec + inCard + ' ' + el.className + ' border ratio=' + borderRatio.toFixed(2) + ' < 3.0');
			}
		}
		return { checked, failures };
	})()`, &res)

	wantMin := 6*8 + 2*8 // 6 surfaces * 8 variants + 2 nested cards * 8 variants
	if res.Checked != wantMin {
		t.Fatalf("expected %d outline buttons checked, got %d", wantMin, res.Checked)
	}
	if len(res.Failures) > 0 {
		t.Fatalf("outline button contrast failures:\n%s", strings.Join(res.Failures, "\n"))
	}
}

func TestMidLuminancePrimaryColorYIQBlackFallback(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"static/images/logo.svg":  testkit.SVGSample,
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/prim.md": "+++\nfragment = \"content\"\nweight = 10\nbackground = \"primary\"\ntitle = \"Primary Mid\"\n+++\n" +
			"Body with `inline` code, <a class=\"btn btn-primary\" href=\"#p\">Solid</a>, <a class=\"btn btn-primary active\" href=\"#pa\">Active</a>, <a class=\"btn btn-secondary active\" href=\"#sa\">SecActive</a>, and <a class=\"btn btn-outline-primary\" href=\"#o\">Outline</a>.\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n[params.colors]\n  primary = \"#0095b6\"\n  secondary = \"#868e96\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 900)
	b.SetReducedMotion(true)
	t.Cleanup(func() { b.SetReducedMotion(false) })

	for _, tc := range []struct {
		route     string
		selectors []string
	}{
		{"/", []string{"#prim .title", "#prim p", "#prim code", "#prim a.btn-primary:not(.active)", "#prim a.btn-primary.active", "#prim a.btn-secondary.active", "#prim a.btn-outline-primary"}},
		{"/404.html", []string{`section[id=\"404\"] a.btn-primary`}},
	} {
		b.Visit(tc.route)
		for _, sel := range tc.selectors {
			var res struct {
				Color string  `json:"color"`
				Ratio float64 `json:"ratio"`
			}
			b.Eval(`(() => {`+contrastHelpersJS+`
				const el = document.querySelector(`+`"`+sel+`"`+`);
				if (!el) return { color: 'missing', ratio: -1 };
				const cs = getComputedStyle(el);
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(cs.color), bg);
				return { color: cs.color, ratio: Math.round(ratio(fg, bg) * 100) / 100 };
			})()`, &res)
			if res.Ratio < 4.5 {
				t.Errorf("%s %s color=%q ratio=%.2f (want >= 4.50)", tc.route, sel, res.Color, res.Ratio)
			}
		}
	}
}

func TestLightCustomPrimaryAndSecondaryContrast(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":             "+++\ntitle = \"Light Palette\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/cp.md":          "+++\nfragment = \"contact\"\nweight = 10\nbackground = \"primary\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/cs.md":          "+++\nfragment = \"contact\"\nweight = 20\nbackground = \"secondary\"\n[fields.email]\n  text = \"Email\"\n+++\n",
		"content/_index/sp.md":          "+++\nfragment = \"stats\"\nweight = 30\nbackground = \"primary\"\nstyle = \"flat\"\n[[metrics]]\n  value = \"10\"\n  trend = \"+5%\"\n  trend_direction = \"up\"\n[[metrics]]\n  value = \"20\"\n  trend = \"-3%\"\n  trend_direction = \"down\"\n[[metrics]]\n  value = \"30\"\n  trend = \"0%\"\n  trend_direction = \"neutral\"\n+++\n",
		"content/_index/ss.md":          "+++\nfragment = \"stats\"\nweight = 40\nbackground = \"secondary\"\nstyle = \"flat\"\n[[metrics]]\n  value = \"10\"\n  trend = \"+5%\"\n  trend_direction = \"up\"\n[[metrics]]\n  value = \"20\"\n  trend = \"-3%\"\n  trend_direction = \"down\"\n[[metrics]]\n  value = \"30\"\n  trend = \"0%\"\n  trend_direction = \"neutral\"\n+++\n",
		"content/_index/auth.md":        "+++\nfragment = \"author\"\nweight = 50\nbackground = \"white\"\nname = \"Jane\"\n[[icons]]\n  icon = \"fas fa-star\"\n  url = \"/star\"\n+++\n",
		"content/_index/port/index.md":  "+++\nfragment = \"portfolio\"\nweight = 60\nbackground = \"primary\"\n+++\n",
		"content/_index/port/p1.md":     "+++\nweight = 10\ntitle = \"P1\"\nmodal = true\n+++\nBody\n",
	}, "\n[params.colors]\n  primary = \"#ffe066\"\n  secondary = \"#e2e8f0\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.SetViewport(1280, 900)
	b.Visit("/")

	// Trigger validation error on both contact forms so .form-error is rendered
	b.Eval(`(() => {
		for (const sel of ['#cp input[name=email]', '#cs input[name=email]']) {
			const inp = document.querySelector(sel);
			if (inp) {
				inp.value = 'not-an-email';
				inp.dispatchEvent(new Event('blur', { bubbles: true }));
			}
		}
	})()`, nil)
	b.WaitCountGreaterThan("#cp .form-error", 0)
	b.WaitCountGreaterThan("#cs .form-error", 0)

	var results []struct {
		Name  string  `json:"name"`
		Ratio float64 `json:"ratio"`
	}
	b.Eval(`(() => {`+contrastHelpersJS+`
		const out = [];
		const add = (name, sel) => {
			const el = document.querySelector(sel);
			if (!el) { out.push({ name, ratio: -1 }); return; }
			const cs = getComputedStyle(el);
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(cs.color), bg);
			out.push({ name, ratio: Math.round(ratio(fg, bg) * 100) / 100 });
		};
		add('cp-form-error', '#cp .form-error');
		add('cs-form-error', '#cs .form-error');
		add('cp-submit-btn', '#cp .submit-btn');
		add('sp-trend-pos', '#sp .syna-stat__trend--positive');
		add('sp-trend-neg', '#sp .syna-stat__trend--negative');
		add('sp-trend-neu', '#sp .syna-stat__trend--neutral');
		add('ss-trend-pos', '#ss .syna-stat__trend--positive');
		add('ss-trend-neg', '#ss .syna-stat__trend--negative');
		add('ss-trend-neu', '#ss .syna-stat__trend--neutral');
		// Stacked icon inner vs outer circle
		const outer = document.querySelector('#auth .fa-circle');
		const inner = document.querySelector('#auth .fa-star');
		if (outer && inner) {
			const oCol = parseRGBA(getComputedStyle(outer).color);
			const iCol = parseRGBA(getComputedStyle(inner).color);
			out.push({ name: 'auth-fa-stack', ratio: Math.round(ratio(iCol, oCol) * 100) / 100 });
		} else {
			out.push({ name: 'auth-fa-stack', ratio: -1 });
		}
		return out;
	})()`, &results)

	for _, r := range results {
		if r.Ratio < 4.5 {
			t.Errorf("%s contrast ratio = %.2f (want >= 4.50)", r.Name, r.Ratio)
		}
	}

	// Verify portfolio trigger focus outline uses --syna-on-primary (#212529)
	var outlineColor string
	b.Eval(`(() => {
		const el = document.querySelector('#port .portfolio-trigger');
		if (!el) return 'missing';
		el.focus();
		return getComputedStyle(el).outlineColor;
	})()`, &outlineColor)
	if outlineColor != "rgb(33, 37, 41)" {
		t.Errorf("portfolio trigger focus outline color = %q, want rgb(33, 37, 41)", outlineColor)
	}
}

func TestAllFragmentsMultiPaletteContrast(t *testing.T) {
	palettes := []struct {
		name      string
		primary   string
		secondary string
		bodyBg    string
	}{
		{"lightCustom", "#ffe066", "#e2e8f0", ""},
		{"darkCustom", "#002244", "#0f172a", ""},
		{"lightCustomPrimaryBody", "#ffe066", "#e2e8f0", "primary"},
	}
	surfaces := []string{"white", "light", "primary", "secondary", "dark", "black"}
	outlineVariants := []string{"primary", "secondary"}
	var btns strings.Builder
	for _, v := range outlineVariants {
		btns.WriteString(`<a class="btn btn-outline-` + v + `" href="#` + v + `">` + v + `</a> `)
	}
	btnHTML := btns.String()

	for _, pal := range palettes {
		pal := pal
		t.Run(pal.name, func(t *testing.T) {
			files := map[string]string{
				"content/_index.md":       "+++\ntitle = \"Multi-Palette\"\n+++\n",
				"content/_index/index.md": "+++\nheadless = true\n+++\n",
			}
			w := 10
			for _, s := range surfaces {
				files[fmt.Sprintf("content/_index/content-%s.md", s)] = fmt.Sprintf(
					"+++\nfragment = \"content\"\nweight = %d\nbackground = %q\ntitle = \"Content %s\"\n+++\n\n"+
						"Read [docs](https://example.test) and [`inline`](https://example.test).\n\n%s\n",
					w, s, s, btnHTML,
				)
				w += 10
				files[fmt.Sprintf("content/_index/faq-%s/index.md", s)] = fmt.Sprintf(
					"+++\nfragment = \"faq\"\nweight = %d\nbackground = %q\ntitle = \"FAQ %s\"\n+++\n",
					w, s, s,
				)
				files[fmt.Sprintf("content/_index/faq-%s/q1.md", s)] = "+++\nweight = 10\ntitle = \"Question?\"\n+++\nAnswer.\n"
				w += 10
				files[fmt.Sprintf("content/_index/contact-%s.md", s)] = fmt.Sprintf(
					"+++\nfragment = \"contact\"\nweight = %d\nbackground = %q\n[fields.email]\n  text = \"Email\"\n+++\n",
					w, s,
				)
				w += 10
				files[fmt.Sprintf("content/_index/stats-%s.md", s)] = fmt.Sprintf(
					"+++\nfragment = \"stats\"\nweight = %d\nbackground = %q\nstyle = \"flat\"\n"+
						"[[metrics]]\n  value = \"10\"\n  trend = \"+5%%\"\n  trend_direction = \"up\"\n"+
						"[[metrics]]\n  value = \"20\"\n  trend = \"-3%%\"\n  trend_direction = \"down\"\n"+
						"[[metrics]]\n  value = \"30\"\n  trend = \"0%%\"\n  trend_direction = \"neutral\"\n+++\n",
					w, s,
				)
				w += 10
				files[fmt.Sprintf("content/_index/auth-%s.md", s)] = fmt.Sprintf(
					"+++\nfragment = \"author\"\nweight = %d\nbackground = %q\nname = \"Jane\"\n[[icons]]\n  icon = \"fas fa-star\"\n  url = \"/star\"\n+++\n",
					w, s,
				)
				w += 10
				files[fmt.Sprintf("content/_index/port-%s/index.md", s)] = fmt.Sprintf(
					"+++\nfragment = \"portfolio\"\nweight = %d\nbackground = %q\n+++\n",
					w, s,
				)
				files[fmt.Sprintf("content/_index/port-%s/p1.md", s)] = "+++\nweight = 10\ntitle = \"P1\"\nmodal = true\n[asset]\n  icon = \"fas fa-rocket\"\n+++\nBody\n"
				w += 10
			}
			extraCfg := fmt.Sprintf("\n[markup.goldmark.renderer]\n  unsafe = true\n[params.colors]\n  primary = %q\n  secondary = %q\n", pal.primary, pal.secondary)
			if pal.bodyBg != "" {
				extraCfg += fmt.Sprintf("[params.style]\n  background = %q\n", pal.bodyBg)
			}
			srv := buildAndServeE2ESite(t, "", files, extraCfg)
			b := testkit.NewSession(t, sharedDriver, srv)
			b.SetViewport(1280, 900)
			b.Visit("/")

			var leaked []string
			b.Eval(`['fragmentName', 'messages'].filter((k) => typeof window[k] !== 'undefined')`, &leaked)
			if len(leaked) > 0 {
				t.Errorf("%s leaked global JS variable(s): %v", pal.name, leaked)
			}

			// Trigger contact validation errors across all surfaces
			b.Eval(`(() => {
				for (const inp of document.querySelectorAll('form.contact input[name="email"]')) {
					inp.value = 'not-an-email';
					inp.dispatchEvent(new Event('blur', { bubbles: true }));
				}
			})()`, nil)
			b.WaitCountGreaterThan("form.contact .form-error", len(surfaces)-1)

			var res struct {
				Checked  int      `json:"checked"`
				Failures []string `json:"failures"`
			}
			b.Eval(`(() => {`+contrastHelpersJS+`
				let checked = 0;
				const failures = [];
				const checkText = (label, el, min) => {
					if (!el) { failures.push(label + ' missing'); return; }
					const cs = getComputedStyle(el);
					const bg = effectiveBg(el);
					const fg = blend(parseRGBA(cs.color), bg);
					const r = ratio(fg, bg);
					checked++;
					if (r < min) failures.push(label + ' ratio=' + r.toFixed(2) + ' < ' + min.toFixed(2) + ' fg=' + cs.color + ' bg=rgb(' + Math.round(bg[0]) + ',' + Math.round(bg[1]) + ',' + Math.round(bg[2]) + ')');
				};
				const surfaces = ['white', 'light', 'primary', 'secondary', 'dark', 'black'];
				for (const s of surfaces) {
					checkText(s + ':link', document.querySelector('#content-' + s + ' p a'), 4.5);
					checkText(s + ':code-link', document.querySelector('#content-' + s + ' p a code'), 4.5);
					for (const v of ['primary', 'secondary']) {
						const btn = document.querySelector('#content-' + s + ' a.btn-outline-' + v);
						checkText(s + ':btn-outline-' + v, btn, 4.5);
						if (btn) {
							const bg = effectiveBg(btn);
							const bd = blend(parseRGBA(getComputedStyle(btn).borderTopColor), bg);
							const br = ratio(bd, bg);
							checked++;
							if (br < 3.0) failures.push(s + ':btn-outline-' + v + '-border ratio=' + br.toFixed(2) + ' < 3.00');
						}
					}
					checkText(s + ':faq-header', document.querySelector('#faq-' + s + ' .card-header'), 4.5);
					checkText(s + ':form-error', document.querySelector('#contact-' + s + ' .form-error'), 4.5);
					for (const tr of ['positive', 'negative', 'neutral']) {
						checkText(s + ':trend-' + tr, document.querySelector('#stats-' + s + ' .syna-stat__trend--' + tr), 4.5);
					}
					const outer = document.querySelector('#auth-' + s + ' .fa-circle');
					const inner = document.querySelector('#auth-' + s + ' .fa-star');
					if (outer && inner) {
						const r = ratio(parseRGBA(getComputedStyle(inner).color), parseRGBA(getComputedStyle(outer).color));
						checked++;
						if (r < 4.5) failures.push(s + ':fa-stack ratio=' + r.toFixed(2) + ' < 4.50');
					} else {
						failures.push(s + ':fa-stack missing');
					}
					// Un-framed portfolio icon contrast on its surface (non-text UI >= 3.0:1)
					const portIcon = document.querySelector('#port-' + s + ' .portfolio-icon i');
					checkText(s + ':portfolio-icon', portIcon, 3.0);
					// Focus-visible outline contrast on portfolio trigger (>= 3.0:1)
					const trig = document.querySelector('#port-' + s + ' .portfolio-trigger');
					if (trig) {
						trig.focus();
						const oc = parseRGBA(getComputedStyle(trig).outlineColor);
						const sbg = effectiveBg(trig);
						const or = ratio(blend(oc, sbg), sbg);
						checked++;
						if (or < 3.0) failures.push(s + ':portfolio-focus-outline ratio=' + or.toFixed(2) + ' < 3.00');
					}
				}
				return { checked, failures };
			})()`, &res)

			if res.Checked < len(surfaces)*10 {
				t.Fatalf("expected >= %d checks, got %d", len(surfaces)*10, res.Checked)
			}
			if len(res.Failures) > 0 {
				t.Fatalf("%s contrast failures:\n%s", pal.name, strings.Join(res.Failures, "\n"))
			}
		})
	}
}

func TestDefaultCodeBlockSyntaxHighlightWCAGContrast(t *testing.T) {
	codeMD := "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Code Samples\"\n+++\n\n" +
		"```sh\n# shell comment\nexport NAME=\"syna\"\necho \"$NAME\" 42\n```\n\n" +
		"```toml\n# toml comment\n[params]\n  enabled = true\n  count = 10\n  title = \"Example\"\n```\n\n" +
		"```go\n// go comment\npackage main\n\nfunc hello(name string) int {\n\treturn len(name) + 1\n}\n```\n"

	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":         "+++\ntitle = \"Code Contrast\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": codeMD,
	}, "")

	checkCodeBlocks := func(b *testkit.BrowserSession, label string) {
		t.Helper()
		var res struct {
			Checked  int      `json:"checked"`
			Failures []string `json:"failures"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			let checked = 0;
			const failures = [];
			for (const codeEl of document.querySelectorAll('.highlight pre code')) {
				const walker = document.createTreeWalker(codeEl, NodeFilter.SHOW_TEXT);
				let node;
				while ((node = walker.nextNode())) {
					if (!node.nodeValue || node.nodeValue.trim() === '') continue;
					const el = node.parentElement;
					if (!el) continue;
					const cs = getComputedStyle(el);
					const bg = effectiveBg(el);
					const fg = blend(parseRGBA(cs.color), bg);
					const r = ratio(fg, bg);
					checked++;
					if (r < 4.5) {
						failures.push(JSON.stringify(node.nodeValue.trim()) + ' fg=' + cs.color + ' bg=rgb(' + Math.round(bg[0]) + ',' + Math.round(bg[1]) + ',' + Math.round(bg[2]) + ') ratio=' + r.toFixed(2));
					}
				}
			}
			return { checked, failures };
		})()`, &res)
		if res.Checked == 0 {
			t.Fatalf("%s: expected highlighted code tokens to check, got 0", label)
		}
		if len(res.Failures) > 0 {
			t.Fatalf("%s: code token WCAG AA contrast failures:\n%s", label, strings.Join(res.Failures, "\n"))
		}
	}

	t.Run("defaultSite", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 900)
		b.Visit("/")
		checkCodeBlocks(b, "default-site/")
	})

	t.Run("exampleSiteDocsStyling", func(t *testing.T) {
		sb := newBrowser(t)
		sb.SetViewport(1280, 900)
		sb.Visit("/docs/styling/")
		checkCodeBlocks(sb, "exampleSite/docs/styling/")
	})
}
