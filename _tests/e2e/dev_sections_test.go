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
	if len(colorDirs) != 24 {
		t.Fatalf("expected 24 dev/colors pages, got %d: %v", len(colorDirs), colorDirs)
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
	if len(alignDirs) != 16 {
		t.Fatalf("expected 16 dev/alignments pages, got %d: %v", len(alignDirs), alignDirs)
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
			PreCodePadLeft string `json:"preCodePadLeft"`
			PCodePadLeft   string `json:"pCodePadLeft"`
			PreCodeBg      string `json:"preCodeBg"`
			LightPreBg     string `json:"lightPreBg"`
			DarkPreBg      string `json:"darkPreBg"`
		}
		b.Eval(`(() => {
			const preCode = document.querySelector('section .bg-light pre code') || document.querySelector('pre code');
			const pCode = document.querySelector('section .bg-light p code') || document.querySelector('p code');
			const lightPre = document.querySelector('section .bg-light pre');
			const darkPre = document.querySelector('section .bg-dark pre');
			return {
				preCodePadLeft: getComputedStyle(preCode).paddingLeft,
				pCodePadLeft: pCode ? getComputedStyle(pCode).paddingLeft : '4px',
				preCodeBg: getComputedStyle(preCode).backgroundColor,
				lightPreBg: lightPre ? getComputedStyle(lightPre).backgroundColor : '',
				darkPreBg: darkPre ? getComputedStyle(darkPre).backgroundColor : '',
			};
		})()`, &codeSt)
		if codeSt.PreCodePadLeft != "0px" || codeSt.PCodePadLeft != "4px" ||
			(codeSt.PreCodeBg != "rgba(0, 0, 0, 0)" && codeSt.PreCodeBg != codeSt.LightPreBg) ||
			codeSt.LightPreBg == "" || codeSt.DarkPreBg == "" || codeSt.LightPreBg == codeSt.DarkPreBg {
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
		const failures = [];
		for (const el of document.querySelectorAll(selectors)) {
			if (el.closest('.sr-only')) continue;
			const cs = getComputedStyle(el);
			if (cs.display === 'none' || cs.visibility === 'hidden' || parseFloat(cs.opacity) === 0) continue;
			const rect = el.getBoundingClientRect();
			if (rect.width === 0 && rect.height === 0) continue;
			const txt = (el.textContent || '').trim();
			if (!txt) continue;
			const bg = effectiveBg(el);
			const fg = blend(parseRGBA(cs.color), bg);
			const r = ratio(fg, bg);
			if (r < 3.0) {
				const sec = el.closest('[id]') ? el.closest('[id]').id : '';
				failures.push(sec + ' ' + el.tagName + '.' + el.className + ' ratio=' + r.toFixed(2) + ' text=' + txt.slice(0, 20));
			}
		}
		return failures;
	})`

	b := newBrowser(t)

	// 1. Solid buttons & hero buttons across all 5 background colors
	b.Visit("/dev/colors/dev-buttons/")
	var btnFailures []string
	btnSel := "#buttons-white .btn, #buttons-light .btn, #buttons-secondary .btn, #buttons-dark .btn, #buttons-primary .btn, " +
		"#buttons-icons-white .btn, #buttons-icons-light .btn, #buttons-icons-secondary .btn, #buttons-icons-dark .btn, #buttons-icons-primary .btn"
	b.Eval(contrastCheckJS+"("+`"`+btnSel+`"`+")", &btnFailures)
	if len(btnFailures) > 0 {
		t.Fatalf("dev-buttons solid button contrast < 3.0: %v", btnFailures)
	}

	b.Visit("/dev/colors/dev-hero/")
	var heroBtnFailures []string
	b.Eval(contrastCheckJS+`(".hero .btn")`, &heroBtnFailures)
	if len(heroBtnFailures) > 0 {
		t.Fatalf("dev-hero button contrast < 3.0: %v", heroBtnFailures)
	}

	// 2. Visible headings, paragraphs, links, and nav-links across dev-hero, dev-list, dev-content, dev-footer
	for _, page := range []string{"dev-hero", "dev-list", "dev-content", "dev-footer"} {
		b.Visit("/dev/colors/" + page + "/")
		var failures []string
		b.Eval(contrastCheckJS+`(".fragment h1, .fragment h2, .fragment h3, .fragment h4, .fragment h5, .fragment h6, .fragment p, .fragment a:not([class*='btn-outline-']), .fragment .nav-link")`, &failures)
		if len(failures) > 0 {
			t.Fatalf("%s contrast < 3.0: %v", page, failures)
		}
	}
}

func TestLandingPageStructureAndShowcaseModal(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/")

	for _, sel := range []string{"#hero", "#overview", "#features", "#showcase", "#cta"} {
		b.WaitCount(sel, 1)
	}
	b.WaitCount("#features .items-column", 6)
	b.WaitCount("#showcase .portfolio-item.has-modal", 3)

	b.Click("#showcase .portfolio-item.has-modal")
	b.WaitCount(".modal.show", 1)
	b.Click(`.modal.show [data-dismiss="modal"]`)
	b.WaitCount(".modal.show", 0)
}
