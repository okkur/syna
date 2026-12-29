package e2e

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestExampleSiteDevColorsAndAlignments(t *testing.T) {
	// Dev/colors: 24 dev-* pages, all 5 background classes
	colorsDir := filepath.Join(sharedPubDir, "dev", "colors")
	colorsIndex := testkit.ReadPublicFile(t, sharedPubDir, "dev/colors/index.html")
	colorEntries, err := os.ReadDir(colorsDir)
	if err != nil {
		t.Fatalf("read dev/colors: %v", err)
	}
	var colorDirs []string
	for _, e := range colorEntries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "dev-") {
			colorDirs = append(colorDirs, e.Name())
		}
	}
	slices.Sort(colorDirs)
	if len(colorDirs) != 31 {
		t.Fatalf("expected 31 dev/colors pages, got %d: %v", len(colorDirs), colorDirs)
	}
	for _, name := range colorDirs {
		if !strings.Contains(colorsIndex, "/dev/colors/"+name+"/") {
			t.Fatalf("dev/colors/index.html missing link to %s", name)
		}
		html := testkit.ReadPublicFile(t, sharedPubDir, "dev/colors/"+name+"/index.html")
		for _, bg := range []string{"bg-white", "bg-light", "bg-secondary", "bg-dark", "bg-primary"} {
			if !strings.Contains(html, bg) {
				t.Fatalf("dev/colors/%s missing %s", name, bg)
			}
		}
	}

	buttonsColors := testkit.ReadPublicFile(t, sharedPubDir, "dev/colors/dev-buttons/index.html")
	for _, variant := range []string{"buttons-icons", "buttons-outline", "buttons"} {
		for _, bg := range []string{"white", "light", "secondary", "dark", "primary"} {
			wantID := `id="` + variant + `-` + bg + `"`
			if !strings.Contains(buttonsColors, wantID) {
				t.Fatalf("dev-buttons missing %s", wantID)
			}
		}
	}

	tocColors := testkit.ReadPublicFile(t, sharedPubDir, "dev/colors/dev-toc/index.html")
	if strings.Count(tocColors, `<div class="toc">`) != 5 || strings.Contains(tocColors, "could not be found") {
		t.Fatal("unexpected dev/colors/dev-toc output")
	}

	portalColors := testkit.ReadPublicFile(t, sharedPubDir, "dev/colors/dev-react-portal/index.html")
	if !regexp.MustCompile(`/js/counter\.[0-9a-f]+\.js`).MatchString(portalColors) ||
		!strings.Contains(portalColors, `#counter-" + bg + " [data-portal]`) {
		t.Fatal("unexpected dev/colors/dev-react-portal script")
	}
	for _, bg := range []string{"white", "light", "secondary", "dark", "primary"} {
		if !strings.Contains(portalColors, `id="counter-`+bg+`"`) {
			t.Fatalf("dev-react-portal missing id=counter-%s", bg)
		}
	}

	heroColors := testkit.ReadPublicFile(t, sharedPubDir, "dev/colors/dev-hero/index.html")
	if strings.Contains(heroColors, "header.jpg") {
		t.Fatal("dev/colors/dev-hero should not contain header.jpg")
	}

	// Dev/alignments: 16 dev-* pages, left/center/right alignment fragments
	alignsDir := filepath.Join(sharedPubDir, "dev", "alignments")
	alignsIndex := testkit.ReadPublicFile(t, sharedPubDir, "dev/alignments/index.html")
	alignEntries, err := os.ReadDir(alignsDir)
	if err != nil {
		t.Fatalf("read dev/alignments: %v", err)
	}
	var alignDirs []string
	for _, e := range alignEntries {
		if e.IsDir() && strings.HasPrefix(e.Name(), "dev-") {
			alignDirs = append(alignDirs, e.Name())
		}
	}
	slices.Sort(alignDirs)
	if len(alignDirs) != 24 {
		t.Fatalf("expected 24 dev/alignments pages, got %d: %v", len(alignDirs), alignDirs)
	}
	for _, name := range alignDirs {
		if !strings.Contains(alignsIndex, "/dev/alignments/"+name+"/") {
			t.Fatalf("dev/alignments/index.html missing link to %s", name)
		}
		html := testkit.ReadPublicFile(t, sharedPubDir, "dev/alignments/"+name+"/index.html")
		for _, align := range []string{"left", "center", "right"} {
			if !regexp.MustCompile(`id="[^"]*-` + align + `"`).MatchString(html) {
				t.Fatalf("dev/alignments/%s missing -%s alignment fragment", name, align)
			}
		}
	}

	for _, name := range []string{"dev-buttons", "dev-pricing", "dev-items"} {
		html := testkit.ReadPublicFile(t, sharedPubDir, "dev/alignments/"+name+"/index.html")
		for _, cls := range []string{"text-left", "text-center", "text-right"} {
			if !strings.Contains(html, cls) {
				t.Fatalf("dev/alignments/%s missing %s", name, cls)
			}
		}
	}

	itemAligns := testkit.ReadPublicFile(t, sharedPubDir, "dev/alignments/dev-item/index.html")
	for _, want := range []string{"order-lg-1 pr-lg-5", "order-lg-1 text-center", "order-lg-12 pl-lg-5"} {
		if !strings.Contains(itemAligns, want) {
			t.Fatalf("dev/alignments/dev-item missing %q", want)
		}
	}

	// Dev/empty-subitems: all 7 empty-subpath callers (carousel, faq, items, member, portfolio, pricing, stats)
	emptySubitems := testkit.ReadPublicFile(t, sharedPubDir, "dev/empty-subitems/index.html")
	testkit.AssertBalancedHTML(t, emptySubitems, "dev/empty-subitems/index.html")
	for _, want := range []string{"carousel", "faq", "items", "member", "portfolio", "pricing", "stats"} {
		if !strings.Contains(emptySubitems, want) {
			t.Fatalf("dev/empty-subitems/index.html missing %q", want)
		}
	}

	// Dev/missing-images: content and list fallback to images/404.png
	missingImages := testkit.ReadPublicFile(t, sharedPubDir, "dev/missing-images/index.html")
	testkit.AssertBalancedHTML(t, missingImages, "dev/missing-images/index.html")
	missingDOM := testkit.ParseHTML(missingImages)
	for _, id := range []string{"content", "list"} {
		sec := missingDOM.FindOne(testkit.Query{Tag: "section", ID: id})
		if sec == nil {
			t.Fatalf("dev/missing-images/index.html missing section #%s", id)
		}
		img := sec.FindOne(testkit.Query{Tag: "img"})
		if img == nil || !strings.Contains(img.Attr("src"), "images/404.png") {
			t.Fatalf("dev/missing-images #%s img src = %v, want images/404.png", id, img)
		}
	}

	// Dev/unconfigured-images: content and list render cleanly without empty src=""
	unconfiguredImages := testkit.ReadPublicFile(t, sharedPubDir, "dev/unconfigured-images/index.html")
	testkit.AssertBalancedHTML(t, unconfiguredImages, "dev/unconfigured-images/index.html")
	if strings.Contains(unconfiguredImages, `src=""`) {
		t.Fatal("dev/unconfigured-images/index.html contains empty src=\"\"")
	}
	unconfiguredDOM := testkit.ParseHTML(unconfiguredImages)
	for _, id := range []string{"content", "list"} {
		if unconfiguredDOM.FindOne(testkit.Query{Tag: "section", ID: id}) == nil {
			t.Fatalf("dev/unconfigured-images/index.html missing section #%s", id)
		}
	}
}

func TestDevSectionsBrowserCSSAndLayoutRegressions(t *testing.T) {
	t.Run("ItemsColumnHeightsGridAndMobileAutoRows", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/items/column-heights/")
		b.WaitCountGreaterThan(".items-column", 0)

		var desk struct {
			Display  string `json:"display"`
			NoOverfl bool   `json:"noOverfl"`
		}
		b.Eval(`(() => {
			const cols = Array.from(document.querySelectorAll('.items-column'));
			const ok = cols.every(c => {
				const cr = c.getBoundingClientRect();
				const img = c.querySelector('img');
				return !img || img.getBoundingClientRect().bottom <= cr.bottom + 1;
			});
			return { display: getComputedStyle(cols[0]).display, noOverfl: ok };
		})()`, &desk)
		if desk.Display != "grid" || !desk.NoOverfl {
			t.Fatalf("unexpected desktop items-column grid state: %+v", desk)
		}

		b.SetViewport(375, 667)
		var mobRows string
		b.Eval(`getComputedStyle(document.querySelector('.items-column')).gridAutoRows`, &mobRows)
		if mobRows != "auto" {
			t.Fatalf("mobile .items-column gridAutoRows = %q, want auto", mobRows)
		}
	})

	t.Run("CodeBlockContrastPaddingAndPricingCardOverflow", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/colors/dev-content/")
		b.WaitCountGreaterThan("pre code", 0)

		var codeSt struct {
			HasPreCode       bool     `json:"hasPreCode"`
			HasPCode         bool     `json:"hasPCode"`
			PreCodePadLeft   string   `json:"preCodePadLeft"`
			PreCodeBorder    string   `json:"preCodeBorder"`
			PreCodeRadius    string   `json:"preCodeRadius"`
			PCodePadLeft     float64  `json:"pCodePadLeft"`
			PCodeRadius      string   `json:"pCodeRadius"`
			PCodeBorderWidth string   `json:"pCodeBorderWidth"`
			PreCodeBg        string   `json:"preCodeBg"`
			LightPreBg       string   `json:"lightPreBg"`
			LightPreRadius   string   `json:"lightPreRadius"`
			DarkPreBg        string   `json:"darkPreBg"`
			ContrastChecked  int      `json:"contrastChecked"`
			ContrastFailures []string `json:"contrastFailures"`
		}
		b.Eval(`(() => {
			function parseRGBA(s) {
				const csrgb = s.match(/color\(srgb\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)(?:\s*\/\s*([0-9.]+))?\)/);
				if (csrgb) return [+csrgb[1] * 255, +csrgb[2] * 255, +csrgb[3] * 255, csrgb[4] === undefined ? 1 : +csrgb[4]];
				const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
				if (!m) return [0, 0, 0, 0];
				return [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]];
			}
			function blend(fg, bg) {
				const a = fg[3] + bg[3] * (1 - fg[3]);
				if (a === 0) return [255, 255, 255, 1];
				return [
					(fg[0] * fg[3] + bg[0] * bg[3] * (1 - fg[3])) / a,
					(fg[1] * fg[3] + bg[1] * bg[3] * (1 - fg[3])) / a,
					(fg[2] * fg[3] + bg[2] * bg[3] * (1 - fg[3])) / a,
					a,
				];
			}
			function effectiveBg(el) {
				const layers = [];
				for (let cur = el; cur && cur.nodeType === 1; cur = cur.parentElement) {
					const c = parseRGBA(getComputedStyle(cur).backgroundColor);
					if (c[3] > 0) layers.push(c);
					if (c[3] >= 1) break;
				}
				let res = [255, 255, 255, 1];
				for (let i = layers.length - 1; i >= 0; i--) res = blend(layers[i], res);
				return res;
			}
			function lum(rgb) {
				const f = c => { c /= 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); };
				return 0.2126 * f(rgb[0]) + 0.7152 * f(rgb[1]) + 0.0722 * f(rgb[2]);
			}
			function ratio(c1, c2) {
				const l1 = lum(c1), l2 = lum(c2);
				return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
			}

			const preCode = document.querySelector('section .bg-light pre code');
			const pCode = document.querySelector('section .bg-light p code');
			const lightPre = document.querySelector('section .bg-light pre');
			const darkPre = document.querySelector('section .bg-dark pre');
			const pCodeCS = pCode ? getComputedStyle(pCode) : null;
			const preCodeCS = preCode ? getComputedStyle(preCode) : null;

			let contrastChecked = 0;
			const contrastFailures = [];
			for (const el of document.querySelectorAll('section :not(pre) > code, section pre')) {
				const cs = getComputedStyle(el);
				if (cs.display === 'none' || cs.visibility === 'hidden') continue;
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(cs.color), bg);
				const r = ratio(fg, bg);
				contrastChecked++;
				if (r < 4.5) {
					const sec = el.closest('[id]') ? el.closest('[id]').id : '';
					contrastFailures.push(sec + ' ' + el.tagName + ' ratio=' + r.toFixed(2));
				}
			}
			// Also verify remaining semantic section backgrounds (warning, info, success, danger)
			const extraWrap = document.createElement('div');
			for (const bgName of ['warning', 'info', 'success', 'danger']) {
				const sec = document.createElement('section');
				sec.className = 'fragment';
				sec.innerHTML = '<div class="container-fluid bg-' + bgName + '"><p><code>token</code> <a href="#x"><code>link</code></a></p><pre><code>block</code></pre></div>';
				extraWrap.appendChild(sec);
			}
			document.body.appendChild(extraWrap);
			for (const el of extraWrap.querySelectorAll('section :not(pre) > code, section pre')) {
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
				const r = ratio(fg, bg);
				contrastChecked++;
				if (r < 4.5) {
					const cls = el.closest('.container-fluid') ? el.closest('.container-fluid').className : '';
					contrastFailures.push(cls + ' ' + el.tagName + ' ratio=' + r.toFixed(2));
				}
			}
			extraWrap.remove();

			return {
				hasPreCode: Boolean(preCode),
				hasPCode: Boolean(pCode),
				preCodePadLeft: preCodeCS ? preCodeCS.paddingLeft : '',
				preCodeBorder: preCodeCS ? preCodeCS.borderTopWidth : '',
				preCodeRadius: preCodeCS ? preCodeCS.borderTopLeftRadius : '',
				pCodePadLeft: pCodeCS ? parseFloat(pCodeCS.paddingLeft) : 0,
				pCodeRadius: pCodeCS ? pCodeCS.borderTopLeftRadius : '',
				pCodeBorderWidth: pCodeCS ? pCodeCS.borderTopWidth : '',
				preCodeBg: preCodeCS ? preCodeCS.backgroundColor : '',
				lightPreBg: lightPre ? getComputedStyle(lightPre).backgroundColor : '',
				lightPreRadius: lightPre ? getComputedStyle(lightPre).borderTopLeftRadius : '',
				darkPreBg: darkPre ? getComputedStyle(darkPre).backgroundColor : '',
				contrastChecked,
				contrastFailures,
			};
		})()`, &codeSt)
		if !codeSt.HasPreCode || !codeSt.HasPCode ||
			codeSt.PreCodePadLeft != "0px" || codeSt.PreCodeBorder != "0px" || codeSt.PreCodeRadius != "0px" ||
			codeSt.PCodePadLeft < 4 || codeSt.PCodeRadius != "4px" || codeSt.PCodeBorderWidth != "1px" ||
			(codeSt.PreCodeBg != "rgba(0, 0, 0, 0)" && codeSt.PreCodeBg != codeSt.LightPreBg) ||
			codeSt.LightPreBg == "" || codeSt.DarkPreBg == "" || codeSt.LightPreBg == codeSt.DarkPreBg ||
			codeSt.LightPreRadius != "6px" ||
			codeSt.ContrastChecked == 0 || len(codeSt.ContrastFailures) > 0 {
			t.Fatalf("unexpected code block CSS state: %+v", codeSt)
		}

		b.Visit("/fragments/pricing/")
		b.WaitCountGreaterThan(".pricing-plan .card", 0)
		var priceSt struct {
			Overflow string `json:"overflow"`
			MaxWidth string `json:"maxWidth"`
		}
		b.Eval(`(() => {
			const cs = getComputedStyle(document.querySelector('.pricing-plan .card'));
			return { overflow: cs.overflow, maxWidth: cs.maxWidth };
		})()`, &priceSt)
		if priceSt.Overflow != "hidden" || priceSt.MaxWidth != "100%" {
			t.Fatalf("unexpected pricing card CSS state: %+v", priceSt)
		}
	})

	t.Run("InlineCodeConfigOverrideLinkedAndNestedSurfaces", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"static/late-theme.css": `code { font-size: 87.5%; color: #e83e8c; border-radius: 0; }
a > code { color: inherit; text-decoration: none; }
pre { display: block; font-size: 87.5%; color: #212529; border-radius: 0; }
`,
			"content/_index.md":       "+++\ntitle = \"Code Design\"\n+++\n",
			"content/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/_index/cfg.md": `+++
fragment = "config"
[[config]]
  type = "css"
  resource = "late-theme.css"
+++
`,
			"content/_index/light.md": `+++
fragment = "content"
weight = 10
background = "light"
title = "Config Light"
+++

Use ` + "`meta`" + ` and see [` + "`_global`" + `](#docs).

- List token ` + "`config.resource`" + `

| Key | Value |
| --- | --- |
| ` + "`config.type`" + ` | ` + "`css`" + ` |

### Heading ` + "`config.html`" + `

<div class="card bg-dark p-3"><p class="text-white">Nested dark <code>nested-dark</code></p></div>

<pre><a href="#x"><code>pre-link-code</code></a></pre>
`,
			"content/_index/dark.md": `+++
fragment = "content"
weight = 20
background = "dark"
title = "Config Dark"
+++

Dark inline ` + "`dark-token`" + ` and [` + "`dark-link`" + `](#docs).

<div class="card bg-white p-3"><p class="text-body">Nested white <code>nested-white</code></p></div>
`,
		}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.WaitCountGreaterThan("section p > code", 0)

		var st struct {
			LightPlainRadius   string   `json:"lightPlainRadius"`
			LightPlainBorder   string   `json:"lightPlainBorder"`
			LightPlainPadLeft  float64  `json:"lightPlainPadLeft"`
			ListCodePadLeft    float64  `json:"listCodePadLeft"`
			TableCodePadLeft   float64  `json:"tableCodePadLeft"`
			HeadingCodeRadius  string   `json:"headingCodeRadius"`
			LinkUnderline      bool     `json:"linkUnderline"`
			LinkDiffColor      bool     `json:"linkDiffColor"`
			PreLinkCodePadLeft string   `json:"preLinkCodePadLeft"`
			PreLinkCodeBorder  string   `json:"preLinkCodeBorder"`
			NestedDiffColor    bool     `json:"nestedDiffColor"`
			ContrastChecked    int      `json:"contrastChecked"`
			ContrastFailures   []string `json:"contrastFailures"`
		}
		b.Eval(`(() => {
			function parseRGBA(s) {
				const csrgb = s.match(/color\(srgb\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)(?:\s*\/\s*([0-9.]+))?\)/);
				if (csrgb) return [+csrgb[1] * 255, +csrgb[2] * 255, +csrgb[3] * 255, csrgb[4] === undefined ? 1 : +csrgb[4]];
				const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
				if (!m) return [0, 0, 0, 0];
				return [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]];
			}
			function blend(fg, bg) {
				const a = fg[3] + bg[3] * (1 - fg[3]);
				if (a === 0) return [255, 255, 255, 1];
				return [
					(fg[0] * fg[3] + bg[0] * bg[3] * (1 - fg[3])) / a,
					(fg[1] * fg[3] + bg[1] * bg[3] * (1 - fg[3])) / a,
					(fg[2] * fg[3] + bg[2] * bg[3] * (1 - fg[3])) / a,
					a,
				];
			}
			function effectiveBg(el) {
				const layers = [];
				for (let cur = el; cur && cur.nodeType === 1; cur = cur.parentElement) {
					const c = parseRGBA(getComputedStyle(cur).backgroundColor);
					if (c[3] > 0) layers.push(c);
					if (c[3] >= 1) break;
				}
				let res = [255, 255, 255, 1];
				for (let i = layers.length - 1; i >= 0; i--) res = blend(layers[i], res);
				return res;
			}
			function lum(rgb) {
				const f = c => { c /= 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); };
				return 0.2126 * f(rgb[0]) + 0.7152 * f(rgb[1]) + 0.0722 * f(rgb[2]);
			}
			function ratio(c1, c2) {
				const l1 = lum(c1), l2 = lum(c2);
				return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
			}

			const lightPlain = document.querySelector('#light p > code');
			const lightLink = document.querySelector('#light a > code');
			const listCode = document.querySelector('#light li > code');
			const tableCode = document.querySelector('#light td > code');
			const headingCode = document.querySelector('#light h3 > code');
			const preLinkCode = document.querySelector('#light pre a > code');
			const nestedDark = document.querySelector('#light .card.bg-dark code');
			const nestedWhite = document.querySelector('#dark .card.bg-white code');

			const lpCS = getComputedStyle(lightPlain);
			const llCS = getComputedStyle(lightLink);
			const plCS = getComputedStyle(preLinkCode);

			let contrastChecked = 0;
			const contrastFailures = [];
			for (const el of document.querySelectorAll('section :not(pre) > code')) {
				const bg = effectiveBg(el);
				const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
				const r = ratio(fg, bg);
				contrastChecked++;
				if (r < 4.5) {
					contrastFailures.push((el.textContent || '').trim() + ' ratio=' + r.toFixed(2));
				}
			}

			return {
				lightPlainRadius: lpCS.borderTopLeftRadius,
				lightPlainBorder: lpCS.borderTopWidth,
				lightPlainPadLeft: parseFloat(lpCS.paddingLeft),
				listCodePadLeft: parseFloat(getComputedStyle(listCode).paddingLeft),
				tableCodePadLeft: parseFloat(getComputedStyle(tableCode).paddingLeft),
				headingCodeRadius: getComputedStyle(headingCode).borderTopLeftRadius,
				linkUnderline: llCS.textDecorationLine.includes('underline'),
				linkDiffColor: lpCS.color !== llCS.color,
				preLinkCodePadLeft: plCS.paddingLeft,
				preLinkCodeBorder: plCS.borderTopWidth,
				nestedDiffColor: getComputedStyle(nestedDark).color !== getComputedStyle(nestedWhite).color,
				contrastChecked,
				contrastFailures,
			};
		})()`, &st)
		if st.LightPlainRadius != "4px" || st.LightPlainBorder != "1px" ||
			st.LightPlainPadLeft < 4 || st.ListCodePadLeft < 4 || st.TableCodePadLeft < 4 ||
			st.HeadingCodeRadius != "4px" || !st.LinkUnderline || !st.LinkDiffColor ||
			st.PreLinkCodePadLeft != "0px" || st.PreLinkCodeBorder != "0px" ||
			!st.NestedDiffColor || st.ContrastChecked == 0 || len(st.ContrastFailures) > 0 {
			t.Fatalf("unexpected inline code override/nesting state: %+v", st)
		}
	})
}

func TestDevColorsButtonAndFragmentContrast(t *testing.T) {
	const contrastCheckJS = `((selectors) => {
		function parseRGBA(s) {
			const csrgb = s.match(/color\(srgb\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)(?:\s*\/\s*([0-9.]+))?\)/);
			if (csrgb) return [+csrgb[1] * 255, +csrgb[2] * 255, +csrgb[3] * 255, csrgb[4] === undefined ? 1 : +csrgb[4]];
			const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
			if (!m) return [0, 0, 0, 0];
			return [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]];
		}
		function blend(fg, bg) {
			const a = fg[3] + bg[3] * (1 - fg[3]);
			if (a === 0) return [255, 255, 255, 1];
			return [
				(fg[0] * fg[3] + bg[0] * bg[3] * (1 - fg[3])) / a,
				(fg[1] * fg[3] + bg[1] * bg[3] * (1 - fg[3])) / a,
				(fg[2] * fg[3] + bg[2] * bg[3] * (1 - fg[3])) / a,
				a,
			];
		}
		function effectiveBg(el) {
			const layers = [];
			for (let cur = el; cur && cur.nodeType === 1; cur = cur.parentElement) {
				const c = parseRGBA(getComputedStyle(cur).backgroundColor);
				if (c[3] > 0) layers.push(c);
				if (c[3] >= 1) break;
			}
			let res = [255, 255, 255, 1];
			for (let i = layers.length - 1; i >= 0; i--) res = blend(layers[i], res);
			return res;
		}
		function lum(rgb) {
			const f = c => { c /= 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); };
			return 0.2126 * f(rgb[0]) + 0.7152 * f(rgb[1]) + 0.0722 * f(rgb[2]);
		}
		function ratio(c1, c2) {
			const l1 = lum(c1), l2 = lum(c2);
			return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
		}
		let checked = 0;
		const failures = [];
		for (const el of document.querySelectorAll(selectors)) {
			if (el.closest('.sr-only')) continue;
			const cs = getComputedStyle(el);
			if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
			const rect = el.getBoundingClientRect();
			if (rect.width === 0 && rect.height === 0) continue;
			const txt = (el.textContent || '').trim();
			if (!txt) continue;
			checked++;
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(cs.color), bg);
			const r = ratio(fg, bg);
			const fs = parseFloat(cs.fontSize) || 16;
			const fw = parseInt(cs.fontWeight, 10) || 400;
			const minRatio = (fs >= 24 || (fw >= 700 && fs >= 18.66)) ? 3.0 : 4.5;
			if (r < minRatio) {
				const sec = el.closest('[id]') ? el.closest('[id]').id : '';
				failures.push(sec + ' ' + el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2) + ' min=' + minRatio.toFixed(1) + ' text=' + txt.slice(0, 20));
			}
		}
		return { checked, failures };
	})`

	type contrastResult struct {
		Checked  int      `json:"checked"`
		Failures []string `json:"failures"`
	}

	b := newBrowser(t)

	// 1. Solid, icon, and outline buttons & hero buttons across all 5 background colors
	b.Visit("/dev/colors/dev-buttons/")
	var btnRes contrastResult
	btnSel := "#buttons-white .btn, #buttons-light .btn, #buttons-secondary .btn, #buttons-dark .btn, #buttons-primary .btn, " +
		"#buttons-outline-white .btn, #buttons-outline-light .btn, #buttons-outline-secondary .btn, #buttons-outline-dark .btn, #buttons-outline-primary .btn, " +
		"#buttons-icons-white .btn, #buttons-icons-light .btn, #buttons-icons-secondary .btn, #buttons-icons-dark .btn, #buttons-icons-primary .btn"
	b.Eval(contrastCheckJS+"("+`"`+btnSel+`"`+")", &btnRes)
	if btnRes.Checked == 0 || len(btnRes.Failures) > 0 {
		t.Fatalf("dev-buttons button contrast check failed (checked=%d): %v", btnRes.Checked, btnRes.Failures)
	}

	b.Visit("/fragments/buttons/")
	var fragBtnRes contrastResult
	b.Eval(contrastCheckJS+`(".fragment .btn")`, &fragBtnRes)
	if fragBtnRes.Checked == 0 || len(fragBtnRes.Failures) > 0 {
		t.Fatalf("fragments/buttons button contrast check failed (checked=%d): %v", fragBtnRes.Checked, fragBtnRes.Failures)
	}

	b.Visit("/dev/colors/dev-hero/")
	var heroBtnRes contrastResult
	b.Eval(contrastCheckJS+`(".hero .btn")`, &heroBtnRes)
	if heroBtnRes.Checked == 0 || len(heroBtnRes.Failures) > 0 {
		t.Fatalf("dev-hero button contrast check failed (checked=%d): %v", heroBtnRes.Checked, heroBtnRes.Failures)
	}

	// 2. Visible headings, paragraphs, links, buttons, and nav-links across ALL dev/colors/dev-* pages and /404.html
	devPages, err := filepath.Glob(filepath.Join(sharedPubDir, "dev", "colors", "dev-*", "index.html"))
	if err != nil || len(devPages) < 25 {
		t.Fatalf("expected >= 25 dev/colors/dev-* pages, got %d (%v)", len(devPages), err)
	}
	var sweepPages []string
	for _, dp := range devPages {
		rel, _ := filepath.Rel(sharedPubDir, dp)
		sweepPages = append(sweepPages, "/"+strings.TrimSuffix(filepath.ToSlash(rel), "index.html"))
	}
	sweepPages = append(sweepPages, "/404.html")
	for _, page := range sweepPages {
		b.Visit(page)
		var res contrastResult
		sel := ".fragment h1, .fragment h2, .fragment h3, .fragment h4, .fragment h5, .fragment h6, .fragment p, .fragment a, .fragment .nav-link"
		b.Eval(contrastCheckJS+"("+`"`+sel+`"`+")", &res)
		if res.Checked == 0 || len(res.Failures) > 0 {
			t.Fatalf("%s contrast check failed (checked=%d): %v", page, res.Checked, res.Failures)
		}
	}

	b.Visit("/dev/colors/dev-bitcoin-lightning/")
	var lnBtnRes contrastResult
	b.Eval(contrastCheckJS+`(".bitcoin-lightning-card .btn")`, &lnBtnRes)
	if lnBtnRes.Checked == 0 || len(lnBtnRes.Failures) > 0 {
		t.Fatalf("dev-bitcoin-lightning button contrast check failed (checked=%d): %v", lnBtnRes.Checked, lnBtnRes.Failures)
	}

	b.Visit("/dev/colors/dev-carousel/")
	var carouselBtnRes contrastResult
	b.Eval(contrastCheckJS+`(".syna-carousel .btn")`, &carouselBtnRes)
	if carouselBtnRes.Checked == 0 || len(carouselBtnRes.Failures) > 0 {
		t.Fatalf("dev-carousel button contrast check failed (checked=%d): %v", carouselBtnRes.Checked, carouselBtnRes.Failures)
	}

	b.Visit("/dev/colors/dev-cookie/")
	var cookieBtnRes contrastResult
	b.Eval(contrastCheckJS+`(".cookie-banner .btn")`, &cookieBtnRes)
	if cookieBtnRes.Checked == 0 || len(cookieBtnRes.Failures) > 0 {
		t.Fatalf("dev-cookie button contrast check failed (checked=%d): %v", cookieBtnRes.Checked, cookieBtnRes.Failures)
	}

	// 3. Social icon stacks (.fa-stack-1x vs .fa-stack-2x circle) across dev-footer and dev-author
	stackCheckJS := `(() => {
		function parseRGBA(s) {
			const csrgb = s.match(/color\(srgb\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)(?:\s*\/\s*([0-9.]+))?\)/);
			if (csrgb) return [+csrgb[1] * 255, +csrgb[2] * 255, +csrgb[3] * 255, csrgb[4] === undefined ? 1 : +csrgb[4]];
			const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
			if (!m) return [0, 0, 0, 0];
			return [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]];
		}
		function lum(rgb) {
			const f = c => { c /= 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); };
			return 0.2126 * f(rgb[0]) + 0.7152 * f(rgb[1]) + 0.0722 * f(rgb[2]);
		}
		function ratio(c1, c2) {
			const l1 = lum(c1), l2 = lum(c2);
			return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
		}
		let checked = 0;
		const failures = [];
		for (const stack of document.querySelectorAll('.fragment .fa-stack')) {
			const outer = stack.querySelector('.fa-stack-2x');
			const inner = stack.querySelector('.fa-stack-1x');
			if (!outer || !inner) continue;
			checked++;
			const outerCol = parseRGBA(getComputedStyle(outer).color);
			const r = ratio(parseRGBA(getComputedStyle(inner).color), outerCol);
			if (r < 3.0) {
				const sec = stack.closest('[id]') ? stack.closest('[id]').id : '';
				failures.push(sec + ' fa-stack inner/outer ratio=' + r.toFixed(2));
			}
			// Check outer circle against underlying section background
			const layers = [];
			for (let cur = stack.parentElement; cur && cur.nodeType === 1; cur = cur.parentElement) {
				const m = getComputedStyle(cur).backgroundColor.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
				if (m) {
					const a = m[4] === undefined ? 1 : +m[4];
					if (a > 0) layers.push([+m[1], +m[2], +m[3], a]);
					if (a >= 1) break;
				}
			}
			let bg = [255, 255, 255, 1];
			for (let i = layers.length - 1; i >= 0; i--) {
				const fg = layers[i], a = fg[3] + bg[3] * (1 - fg[3]);
				bg = [(fg[0]*fg[3]+bg[0]*bg[3]*(1-fg[3]))/a, (fg[1]*fg[3]+bg[1]*bg[3]*(1-fg[3]))/a, (fg[2]*fg[3]+bg[2]*bg[3]*(1-fg[3]))/a, a];
			}
			const rBg = ratio(outerCol, bg);
			if (rBg < 3.0) {
				const sec = stack.closest('[id]') ? stack.closest('[id]').id : '';
				failures.push(sec + ' fa-stack outer/bg ratio=' + rBg.toFixed(2));
			}
		}
		return { checked, failures };
	})()`
	for _, page := range []string{"dev-footer", "dev-author", "dev-member", "dev-item", "dev-items"} {
		b.Visit("/dev/colors/" + page + "/")
		var stackRes contrastResult
		b.Eval(stackCheckJS, &stackRes)
		if stackRes.Checked == 0 || len(stackRes.Failures) > 0 {
			t.Fatalf("%s social icon stack contrast check failed (checked=%d): %v", page, stackRes.Checked, stackRes.Failures)
		}
	}

	// 4. Showcase pages for author, section_nav, and cookie render expected components
	b.Visit("/fragments/author/")
	b.WaitCount(".author-card", 1)
	b.Visit("/fragments/section_nav/")
	b.WaitCount(".section-nav a", 2)
	b.Visit("/fragments/cookie/")
	b.WaitCount(".cookie-banner.cookie-banner--static", 1)
	var cookieZ string
	b.Eval(`getComputedStyle(document.querySelector('.cookie-banner--static')).zIndex`, &cookieZ)
	if cookieZ != "auto" {
		t.Fatalf("expected static .cookie-banner--static z-index = auto, got %q", cookieZ)
	}
	b.Visit("/fragments/events_github/")
	b.WaitCount(".github-event-card", 3)
	b.Visit("/fragments/item/")
	b.WaitCount(`#item-parallax [data-parallax="50"] .fragment-bg-layer`, 1)
	b.Visit("/fragments/carousel/")
	b.WaitCount(".syna-carousel .carousel-item", 3)
	b.Visit("/fragments/bitcoin-lightning/")
	b.WaitCount(".bitcoin-lightning-card", 2)
	b.Visit("/fragments/stripe/")
	b.WaitCount("stripe-buy-button", 1)
	b.WaitCount("stripe-pricing-table", 1)

	// Verify Commit 16 CSS selectors: modal dialog transform when hidden, items-column .btn box model, collapsed FAQ visibility, and reduced-motion.
	b.Visit("/fragments/portfolio/")
	b.Eval(`window.syna.showModal({ title: 'Check' })`, nil)
	b.WaitCount(".modal.show .modal-dialog", 1)
	b.Click(`.modal.show [data-dismiss="modal"]`)
	b.WaitCount(".modal:not(.show) .modal-dialog", 1)
	var modalTransform string
	b.Eval(`getComputedStyle(document.querySelector('.modal:not(.show) .modal-dialog')).transform`, &modalTransform)
	if modalTransform == "none" {
		t.Fatalf("expected hidden .modal:not(.show) .modal-dialog to have transform != none, got %q", modalTransform)
	}

	b.Visit("/fragments/items/")
	b.WaitCountGreaterThan(".items-column", 0)
	var btnDisplay string
	b.Eval(`(() => {
		const col = document.querySelector('.items-column');
		const a = document.createElement('a');
		a.className = 'btn btn-primary';
		a.textContent = 'Check';
		col.appendChild(a);
		const disp = getComputedStyle(a).display;
		a.remove();
		return disp;
	})()`, &btnDisplay)
	if btnDisplay == "contents" {
		t.Fatal("expected .items-column .btn not to inherit display: contents")
	}

	b.Visit("/fragments/faq/")
	b.WaitCountGreaterThan(".faq .collapse:not(.show)", 0)
	var faqVis string
	b.Eval(`getComputedStyle(document.querySelector('.faq .collapse:not(.show)')).visibility`, &faqVis)
	if faqVis != "hidden" {
		t.Fatalf("expected collapsed .faq .collapse:not(.show) visibility = hidden, got %q", faqVis)
	}

	if _, err := sharedDriver.SendCmd("Emulation.setEmulatedMedia", map[string]any{
		"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}},
	}); err != nil {
		t.Fatalf("setEmulatedMedia reduced-motion: %v", err)
	}
	defer func() {
		_, _ = sharedDriver.SendCmd("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{}})
	}()
	b.Visit("/fragments/faq/")
	var reduced struct {
		BaseTransition string `json:"baseTransition"`
		FaqTransition  string `json:"faqTransition"`
	}
	b.Eval(`({
		baseTransition: getComputedStyle(document.documentElement).getPropertyValue('--syna-transition-base').trim(),
		faqTransition: getComputedStyle(document.querySelector('.faq .collapse:not(.show)')).transitionDuration,
	})`, &reduced)
	if reduced.BaseTransition != "none" || (reduced.FaqTransition != "0s" && reduced.FaqTransition != "0ms") {
		t.Fatalf("expected reduced-motion to disable transitions, got %+v", reduced)
	}
	b.Visit("/fragments/hero/")
	b.WaitCount("#hero-parallax .header-image.parallax", 1)
	var heroAttach string
	b.Eval(`getComputedStyle(document.querySelector('#hero-parallax .header-image.parallax')).backgroundAttachment`, &heroAttach)
	if heroAttach != "scroll" {
		t.Fatalf("expected reduced-motion hero parallax background-attachment=scroll, got %q", heroAttach)
	}
}

func TestSecondaryBackgroundWCAGAAContrastWithDarkPrimary(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/sec.md": "+++\nfragment = \"content\"\nweight = 10\nbackground = \"secondary\"\ntitle = \"Secondary Heading\"\n+++\n" +
			"Body copy with an [inline link](/target/), a <a class=\"nav-link d-inline\" href=\"/nav/\">nav link</a>, and <a class=\"btn btn-outline-light\" href=\"/btn/\">outline light</a>.\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n[params.colors]\n  primary = \"#0071bc\"\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")
	var aaRes struct {
		Checked  int      `json:"checked"`
		Failures []string `json:"failures"`
	}
	b.Eval(`(() => {
		function parseRGBA(s) {
			const csrgb = s.match(/color\(srgb\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)(?:\s*\/\s*([0-9.]+))?\)/);
			if (csrgb) return [+csrgb[1] * 255, +csrgb[2] * 255, +csrgb[3] * 255, csrgb[4] === undefined ? 1 : +csrgb[4]];
			const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
			if (!m) return [0, 0, 0, 0];
			return [+m[1], +m[2], +m[3], m[4] === undefined ? 1 : +m[4]];
		}
		function blend(fg, bg) {
			const a = fg[3] + bg[3] * (1 - fg[3]);
			if (a === 0) return [255, 255, 255, 1];
			return [
				(fg[0] * fg[3] + bg[0] * bg[3] * (1 - fg[3])) / a,
				(fg[1] * fg[3] + bg[1] * bg[3] * (1 - fg[3])) / a,
				(fg[2] * fg[3] + bg[2] * bg[3] * (1 - fg[3])) / a,
				a,
			];
		}
		function effectiveBg(el) {
			const layers = [];
			for (let cur = el; cur && cur.nodeType === 1; cur = cur.parentElement) {
				const c = parseRGBA(getComputedStyle(cur).backgroundColor);
				if (c[3] > 0) layers.push(c);
				if (c[3] >= 1) break;
			}
			let res = [255, 255, 255, 1];
			for (let i = layers.length - 1; i >= 0; i--) res = blend(layers[i], res);
			return res;
		}
		function lum(rgb) {
			const f = c => { c /= 255; return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4); };
			return 0.2126 * f(rgb[0]) + 0.7152 * f(rgb[1]) + 0.0722 * f(rgb[2]);
		}
		function ratio(c1, c2) {
			const l1 = lum(c1), l2 = lum(c2);
			return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
		}
		let checked = 0;
		const failures = [];
		for (const el of document.querySelectorAll('#sec h2, #sec p, #sec a')) {
			checked++;
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(getComputedStyle(el).color), bg);
			const r = ratio(fg, bg);
			if (r < 4.5) {
				failures.push(el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2));
			}
		}
		return { checked, failures };
	})()`, &aaRes)
	if aaRes.Checked < 4 || len(aaRes.Failures) > 0 {
		t.Fatalf("bg-secondary WCAG AA contrast failed (checked=%d): %v", aaRes.Checked, aaRes.Failures)
	}
}

func TestDefaultAndCustomPaletteMultiFragmentContrast(t *testing.T) {
	palettes := []struct {
		name string
		cfg  string
	}{
		{"default_5a626a", ""},
		{"light_custom_secondary", "\n[params.colors]\n  primary = \"#ffd54f\"\n  secondary = \"#adb5bd\"\n"},
		{"dark_custom_palette", "\n[params.colors]\n  primary = \"#1d4ed8\"\n  secondary = \"#334155\"\n"},
	}
	for _, pal := range palettes {
		t.Run(pal.name, func(t *testing.T) {
			extraCfg := "\n[markup.goldmark.renderer]\n  unsafe = true\n" + pal.cfg +
				"\n[[menu.footer_social]]\n  name = \"GitHub\"\n  pre = \"fab fa-github\"\n  url = \"https://syna.okkur.org/\"\n  weight = 10\n"
			srv := buildAndServeE2ESite(t, "", map[string]string{
				"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
				"content/_index/index.md":  "+++\nheadless = true\n+++\n",
				"content/_index/nav.md":    "+++\nfragment = \"nav\"\nweight = 1\nbackground = \"secondary\"\n[asset]\n  text = \"Brand\"\n+++\n",
				"content/_index/c_pri.md":  "+++\nfragment = \"content\"\nweight = 10\nbackground = \"primary\"\ntitle = \"Pri\"\n+++\nText with [link](#c_pri) and `code`.\n",
				"content/_index/c_sec.md":  "+++\nfragment = \"content\"\nweight = 20\nbackground = \"secondary\"\ntitle = \"Sec\"\n+++\nText with [link](#c_sec) and `code`.\n",
				"content/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 30\nbackground = \"secondary\"\ntitle = \"Foot\"\n+++\nFooter text.\n",
			}, extraCfg)
			b := testkit.NewSession(t, sharedDriver, srv)
			b.Visit("/")
			var res struct {
				Checked  int      `json:"checked"`
				Failures []string `json:"failures"`
			}
			b.Eval(`(() => {
				function parseRGBA(s) {
					const csrgb = s.match(/color\(srgb\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)(?:\s*\/\s*([0-9.]+))?\)/);
					if (csrgb) return [+csrgb[1]*255, +csrgb[2]*255, +csrgb[3]*255, csrgb[4]===undefined?1:+csrgb[4]];
					const m = s.match(/rgba?\((\d+),\s*(\d+),\s*(\d+)(?:,\s*([0-9.]+))?\)/);
					if (!m) return [0,0,0,0];
					return [+m[1], +m[2], +m[3], m[4]===undefined?1:+m[4]];
				}
				function blend(fg, bg) {
					const a = fg[3] + bg[3]*(1-fg[3]);
					if (a === 0) return [255,255,255,1];
					return [(fg[0]*fg[3]+bg[0]*bg[3]*(1-fg[3]))/a, (fg[1]*fg[3]+bg[1]*bg[3]*(1-fg[3]))/a, (fg[2]*fg[3]+bg[2]*bg[3]*(1-fg[3]))/a, a];
				}
				function effBg(el) {
					const layers = [];
					for (let cur = el; cur && cur.nodeType === 1; cur = cur.parentElement) {
						const c = parseRGBA(getComputedStyle(cur).backgroundColor);
						if (c[3] > 0) layers.push(c);
						if (c[3] >= 1) break;
					}
					let res = [255,255,255,1];
					for (let i = layers.length-1; i >= 0; i--) res = blend(layers[i], res);
					return res;
				}
				function lum(rgb) {
					const f = c => { c /= 255; return c <= 0.03928 ? c/12.92 : Math.pow((c+0.055)/1.055, 2.4); };
					return 0.2126*f(rgb[0]) + 0.7152*f(rgb[1]) + 0.0722*f(rgb[2]);
				}
				function ratio(c1, c2) {
					const l1 = lum(c1), l2 = lum(c2);
					return (Math.max(l1,l2)+0.05)/(Math.min(l1,l2)+0.05);
				}
				let checked = 0;
				const failures = [];
				for (const el of document.querySelectorAll('.fragment h2, .fragment p, .fragment a:not(.ignore-color-change), .fragment code, #nav .navbar-brand')) {
					if (el.closest('.sr-only')) continue;
					const cs = getComputedStyle(el);
					if (cs.display === 'none' || cs.visibility === 'hidden') continue;
					const r = el.getBoundingClientRect();
					if (r.width === 0 || r.height === 0) continue;
					checked++;
					const bg = effBg(el);
					const fg = blend(parseRGBA(cs.color), bg);
					const cr = ratio(fg, bg);
					if (cr < 4.5) failures.push(el.tagName + '.' + el.className + ' ratio=' + cr.toFixed(2));
				}
				return { checked, failures };
			})()`, &res)
			if res.Checked < 6 || len(res.Failures) > 0 {
				t.Fatalf("palette %s contrast failed (checked=%d): %v", pal.name, res.Checked, res.Failures)
			}
		})
	}
}
