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
	// Dev/colors: dynamically verify every non-exempt fragment has a dev-<name> page with all 5 background classes.
	devColorsExempt := map[string]bool{"404": true, "config": true, "navigation": true}
	var wantColorDirs []string
	for _, frag := range testkit.DiscoverFragments(t) {
		if !devColorsExempt[frag] {
			wantColorDirs = append(wantColorDirs, "dev-"+frag)
		}
	}
	slices.Sort(wantColorDirs)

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
	if !slices.Equal(colorDirs, wantColorDirs) {
		t.Fatalf("dev/colors pages = %v (len=%d), want %v (len=%d)", colorDirs, len(colorDirs), wantColorDirs, len(wantColorDirs))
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

	// Dev/alignments: dynamically verify every alignable fragment has a dev-<name> page with real left/center/right alignment differences.
	devAlignsExempt := map[string]bool{
		"404":          true,
		"author":       true,
		"config":       true,
		"copyright":    true,
		"editor":       true,
		"footer":       true,
		"nav":          true,
		"navigation":   true,
		"react-portal": true,
		"toc":          true,
	}
	var wantAlignDirs []string
	for _, frag := range testkit.DiscoverFragments(t) {
		if !devAlignsExempt[frag] {
			wantAlignDirs = append(wantAlignDirs, "dev-"+frag)
		}
	}
	slices.Sort(wantAlignDirs)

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
	if !slices.Equal(alignDirs, wantAlignDirs) {
		t.Fatalf("dev/alignments pages = %v (len=%d), want %v (len=%d)", alignDirs, len(alignDirs), wantAlignDirs, len(wantAlignDirs))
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
		if name == "dev-item" {
			for _, want := range []string{"order-lg-1 pr-lg-5", "order-lg-1 text-center", "order-lg-12 pl-lg-5"} {
				if !strings.Contains(html, want) {
					t.Fatalf("dev/alignments/dev-item missing %q", want)
				}
			}
		} else {
			for _, cls := range []string{"text-left", "text-center", "text-right"} {
				if !strings.Contains(html, cls) {
					t.Fatalf("dev/alignments/%s missing %s", name, cls)
				}
			}
		}
	}

	heroAligns := testkit.ReadPublicFile(t, sharedPubDir, "dev/alignments/dev-hero/index.html")
	for _, want := range []string{"justify-content-start", "justify-content-center", "justify-content-end"} {
		if !strings.Contains(heroAligns, want) {
			t.Fatalf("dev/alignments/dev-hero missing %q", want)
		}
	}

	// Dev root index: verify all 18 dev subsections are linked from /dev/index.html.
	devIndex := testkit.ReadPublicFile(t, sharedPubDir, "dev/index.html")
	for _, sub := range []string{
		"alignments", "blog", "colors", "contact", "empty-subitems", "events",
		"fragment-fallthrough", "image-sizes", "items", "js-helpers", "list",
		"missing-images", "nav-multiple", "resource-fallthrough", "sidebar-behavior",
		"sticky", "toc", "unconfigured-images",
	} {
		if !strings.Contains(devIndex, "/dev/"+sub+"/") {
			t.Fatalf("dev/index.html missing link to /dev/%s/", sub)
		}
	}

	// Dev/empty-subitems: dynamically verify every fragment calling helpers/empty-subpath.html is covered.
	emptySubitems := testkit.ReadPublicFile(t, sharedPubDir, "dev/empty-subitems/index.html")
	testkit.AssertBalancedHTML(t, emptySubitems, "dev/empty-subitems/index.html")
	emptySubpathFrags := testkit.DiscoverFragmentsMatching(t, "helpers/empty-subpath.html")
	if len(emptySubpathFrags) == 0 {
		t.Fatal("DiscoverFragmentsMatching(helpers/empty-subpath.html) returned 0 fragments")
	}
	for _, want := range emptySubpathFrags {
		if !strings.Contains(emptySubitems, want) {
			t.Fatalf("dev/empty-subitems/index.html missing empty-subpath caller %q", want)
		}
	}

	// Dev/missing-images: all foreground/background image-bearing fragments resolve missing assets to images/404.png.
	missingImages := testkit.ReadPublicFile(t, sharedPubDir, "dev/missing-images/index.html")
	testkit.AssertBalancedHTML(t, missingImages, "dev/missing-images/index.html")
	missingDOM := testkit.ParseHTML(missingImages)
	for _, spec := range []struct {
		tag, id string
	}{
		{"nav", "nav"},
		{"header", "hero"},
		{"section", "author"},
		{"section", "carousel"},
		{"section", "member"},
		{"section", "member-single"},
		{"section", "items"},
		{"section", "item_image-right"},
		{"section", "content"},
		{"section", "list"},
		{"section", "portfolio"},
		{"section", "footer"},
	} {
		sec := missingDOM.FindOne(testkit.Query{Tag: spec.tag, ID: spec.id})
		if sec == nil {
			t.Fatalf("dev/missing-images/index.html missing <%s id=%q>", spec.tag, spec.id)
		}
		imgs := sec.FindAll(testkit.Query{Tag: "img"})
		if len(imgs) == 0 {
			t.Fatalf("dev/missing-images #%s rendered 0 <img> elements", spec.id)
		}
		for _, img := range imgs {
			if !strings.Contains(img.Attr("src"), "images/404.png") {
				t.Fatalf("dev/missing-images #%s img src = %q, want images/404.png", spec.id, img.Attr("src"))
			}
		}
	}

	// Dev/unconfigured-images: all image-supporting fragments render cleanly without empty src="" or fallback 404.png.
	unconfiguredImages := testkit.ReadPublicFile(t, sharedPubDir, "dev/unconfigured-images/index.html")
	testkit.AssertBalancedHTML(t, unconfiguredImages, "dev/unconfigured-images/index.html")
	if strings.Contains(unconfiguredImages, `src=""`) || strings.Contains(unconfiguredImages, "404.png") {
		t.Fatal("dev/unconfigured-images/index.html contains unexpected empty src=\"\" or 404.png")
	}
	unconfiguredDOM := testkit.ParseHTML(unconfiguredImages)
	for _, spec := range []struct {
		tag, id string
	}{
		{"nav", "nav"},
		{"header", "hero"},
		{"section", "author"},
		{"section", "carousel"},
		{"section", "member"},
		{"section", "member-single"},
		{"section", "items"},
		{"section", "item_image-right"},
		{"section", "content"},
		{"section", "list"},
		{"section", "portfolio"},
		{"section", "footer"},
	} {
		sec := unconfiguredDOM.FindOne(testkit.Query{Tag: spec.tag, ID: spec.id})
		if sec == nil {
			t.Fatalf("dev/unconfigured-images/index.html missing <%s id=%q>", spec.tag, spec.id)
		}
		if len(sec.FindAll(testkit.Query{Tag: "img"})) != 0 {
			t.Fatalf("dev/unconfigured-images #%s expected 0 <img> elements when unconfigured", spec.id)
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
		b.Eval(`(() => {`+contrastHelpersJS+`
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
		b.Eval(`(() => {`+contrastHelpersJS+`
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
	const contrastCheckJS = `((selectors) => {` + contrastHelpersJS + `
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

	// 2. Visible headings, paragraphs, links, buttons, nav-links, and any social icon stacks (.fa-stack) across ALL dev/colors/dev-* pages and /404.html
	devColorsExempt := map[string]bool{"404": true, "config": true, "navigation": true}
	expectedDevCount := 0
	for _, frag := range testkit.DiscoverFragments(t) {
		if !devColorsExempt[frag] {
			expectedDevCount++
		}
	}
	devPages, err := filepath.Glob(filepath.Join(sharedPubDir, "dev", "colors", "dev-*", "index.html"))
	if err != nil || len(devPages) != expectedDevCount {
		t.Fatalf("expected %d dev/colors/dev-* pages, got %d (%v)", expectedDevCount, len(devPages), err)
	}
	stackCheckJS := `(() => {` + contrastHelpersJS + `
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
			const bg = effectiveBg(stack.parentElement);
			const rBg = ratio(blend(outerCol, bg), bg);
			if (rBg < 3.0) {
				const sec = stack.closest('[id]') ? stack.closest('[id]').id : '';
				failures.push(sec + ' fa-stack outer/bg ratio=' + rBg.toFixed(2));
			}
		}
		return { checked, failures };
	})()`

	var sweepPages []string
	for _, dp := range devPages {
		rel, _ := filepath.Rel(sharedPubDir, dp)
		sweepPages = append(sweepPages, "/"+strings.TrimSuffix(filepath.ToSlash(rel), "index.html"))
	}
	sweepPages = append(sweepPages, "/404.html")
	stackPagesChecked := map[string]int{}
	for _, page := range sweepPages {
		b.Visit(page)
		var res contrastResult
		sel := ".fragment h1, .fragment h2, .fragment h3, .fragment h4, .fragment h5, .fragment h6, .fragment p, .fragment a, .fragment .nav-link"
		b.Eval(contrastCheckJS+"("+`"`+sel+`"`+")", &res)
		if res.Checked == 0 || len(res.Failures) > 0 {
			t.Fatalf("%s contrast check failed (checked=%d): %v", page, res.Checked, res.Failures)
		}
		var stackRes contrastResult
		b.Eval(stackCheckJS, &stackRes)
		if len(stackRes.Failures) > 0 {
			t.Fatalf("%s social icon stack contrast check failed (checked=%d): %v", page, stackRes.Checked, stackRes.Failures)
		}
		if stackRes.Checked > 0 {
			stackPagesChecked[page] = stackRes.Checked
		}
	}
	for _, page := range []string{"dev-footer", "dev-author", "dev-member", "dev-item", "dev-items"} {
		key := "/dev/colors/" + page + "/"
		if stackPagesChecked[key] == 0 {
			t.Fatalf("expected %s to contain checked .fa-stack icons, got 0", key)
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

	// 4. Showcase pages for author, section_nav, and events render expected components
	b.Visit("/fragments/author/")
	b.WaitCount(".author-card", 1)
	b.Visit("/fragments/section_nav/")
	b.WaitCount(".section-nav a", 2)
	b.Visit("/fragments/events/")
	b.WaitCount(".codehosting-event-card", 3)
	b.Visit("/fragments/issues/")
	b.WaitCount(".codehosting-issue-card", 2)
	b.WaitCount(".codehosting-issues__cta", 1)
	b.Visit("/fragments/item/")
	b.WaitCount(`#item-parallax [data-parallax="50"] .fragment-bg-layer`, 1)
	b.Visit("/fragments/carousel/")
	b.WaitCount(".syna-carousel .carousel-item", 3)
	b.Visit("/fragments/bitcoin-lightning/")
	b.WaitCount(".bitcoin-lightning-card", 2)
	b.Visit("/fragments/stripe/")
	b.WaitCount(`[data-consent-facade][data-consent-service="stripe"]`, 2)
	b.Click(`[data-consent-allow-service="stripe"]`)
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

	b.SetReducedMotion(true)
	t.Cleanup(func() { b.SetReducedMotion(false) })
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
	b.Eval(`(() => {`+contrastHelpersJS+`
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
			b.Eval(`(() => {`+contrastHelpersJS+`
				let checked = 0;
				const failures = [];
				for (const el of document.querySelectorAll('.fragment h2, .fragment p, .fragment a:not(.ignore-color-change), .fragment code, #nav .navbar-brand')) {
					if (el.closest('.sr-only')) continue;
					const cs = getComputedStyle(el);
					if (cs.display === 'none' || cs.visibility === 'hidden') continue;
					const r = el.getBoundingClientRect();
					if (r.width === 0 || r.height === 0) continue;
					checked++;
					const bg = effectiveBg(el);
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

func TestDevSectionToCBlogImageSizesAndMobileLayoutE2E(t *testing.T) {
	t.Run("DevToCSamePageCrossPageSlottedAndErrorWarnings", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/toc/")

		// Every ID on /dev/toc/ must be unique (both TableOfContents navs and headings).
		var dupIDs []string
		b.Eval(`(() => {
			const seen = new Set();
			const dups = [];
			for (const el of document.querySelectorAll('[id]')) {
				if (seen.has(el.id)) dups.push(el.id);
				seen.add(el.id);
			}
			return dups;
		})()`, &dupIDs)
		if len(dupIDs) > 0 {
			t.Fatalf("/dev/toc/ has duplicate DOM IDs: %v", dupIDs)
		}

		// Same-page index.md vs content.md ToCs point to distinct heading targets with .anchor class.
		b.WaitCount(`#toc-index .toc nav a.anchor[href$="#sample-header-2"]`, 1)
		b.WaitCount(`#toc-index .toc nav a.anchor[href$="#sample-header-3"]`, 1)
		b.WaitCount(`#toc-content .toc nav a.anchor[href$="#content-header-2"]`, 1)
		b.WaitCount(`#toc-content .toc nav a.anchor[href$="#content-header-2b"]`, 1)
		b.WaitCount(`#toc-content .toc nav a.anchor[href$="#content-header-3"]`, 1)

		// Cross-page ToCs resolve external page URLs without same-page .anchor class.
		b.WaitCount(`#toc-another-page-index .toc nav a[href*="/dev/blog/article-1/#you-know"]:not(.anchor)`, 1)
		b.WaitCount(`#toc-another-page-content .toc nav a[href*="/docs/global-variables/#fragment"]:not(.anchor)`, 1)

		// Slotted ToC inside #slotted-content .content-sidebar automatically resolves host headings.
		b.WaitCount(`#slotted-content .content-sidebar #toc-slot .toc nav a.anchor[href$="#slotted-header-1"]`, 1)
		b.WaitCount(`#slotted-content .content-sidebar #toc-slot .toc nav a.anchor[href$="#slotted-subheader"]`, 1)
		b.WaitCount(`#slotted-content .content-sidebar #toc-slot .toc nav a.anchor[href$="#slotted-header-2"]`, 1)

		// Error cases render expected diagnostic alerts in DEMO_MODE.
		b.WaitTextContains("body", "The content fragment (path: page-cannot-be-found/index.md) could not be found.")
		b.WaitTextContains("body", "The content fragment (path: about/fragment-cannot-be-found.md) could not be found.")
		b.WaitTextContains("body", "The fragment (path: toc-index.md) is not a content fragment.")
	})

	t.Run("DevBlogGlobalHideOverrideSidebarSlotsAndSummaries", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/blog/")

		// _index/contact.md hide=true suppresses _global/contact.md on the blog listing page.
		b.WaitCount("#contact", 0)
		b.WaitCount("#list article", 3)
		b.WaitCount(`#list article strong`, 1) // custom Markdown summary on article-1

		// Individual articles inherit _global/contact.md and _global/sidebar-{header,list}.md slots.
		b.Visit("/dev/blog/article-1/")
		b.WaitCount("#contact form", 1)
		b.WaitCount("#index .content-sidebar #sidebar-header", 1)
		b.WaitTextContains("#index .content-sidebar #sidebar-header", "Recent pages")
		b.WaitCount("#index .content-sidebar #sidebar-list a[href*='/dev/blog/article-']", 3)
	})

	t.Run("DevImageSizesHorizontalAndVerticalAllFragmentsAndMobileFit", func(t *testing.T) {
		b := newBrowser(t)
		wantSections := []string{
			"#nav img",
			"#hero img.hero-image",
			"#author img.rounded-circle",
			"#carousel img.syna-carousel__img",
			"#items img",
			"#item img",
			"#item-item-left img",
			"#content .content-image img",
			"#portfolio img",
			"#member img.rounded-circle",
			"#member-single img.rounded-circle",
			"#footer img",
		}
		for _, route := range []string{"/dev/image-sizes/horizontal/", "/dev/image-sizes/vertical/"} {
			b.SetViewport(1280, 900)
			b.Visit(route)
			for _, sel := range wantSections {
				b.WaitCountGreaterThan(sel, 0)
			}

			var st struct {
				Broken      []string `json:"broken"`
				NonSquare   []string `json:"nonSquare"`
				DeskScrollW int      `json:"deskScrollW"`
				DeskInnerW  int      `json:"deskInnerW"`
			}
			b.Eval(`(() => {
				const imgs = Array.from(document.querySelectorAll('img')).filter(i => i.getAttribute('src'));
				const broken = imgs.filter(i => !i.complete || i.naturalWidth === 0).map(i => i.getAttribute('src'));
				const nonSquare = [];
				for (const av of document.querySelectorAll('img.rounded-circle')) {
					const r = av.getBoundingClientRect();
					if (r.width > 0 && Math.abs(r.width - r.height) > 1.5) {
						nonSquare.push(av.alt + ':' + r.width.toFixed(1) + 'x' + r.height.toFixed(1));
					}
				}
				return {
					broken,
					nonSquare,
					deskScrollW: document.documentElement.scrollWidth,
					deskInnerW: window.innerWidth,
				};
			})()`, &st)
			if len(st.Broken) > 0 || len(st.NonSquare) > 0 || st.DeskScrollW > st.DeskInnerW {
				t.Fatalf("%s desktop image-size state failed: %+v", route, st)
			}

			b.SetViewport(375, 667)
			b.TriggerResize()
			var mob struct {
				ScrollW int `json:"scrollW"`
				InnerW  int `json:"innerW"`
			}
			b.Eval(`({ scrollW: document.documentElement.scrollWidth, innerW: window.innerWidth })`, &mob)
			if mob.ScrollW > mob.InnerW {
				t.Fatalf("%s mobile horizontal overflow: scrollWidth=%d > innerWidth=%d", route, mob.ScrollW, mob.InnerW)
			}
		}
	})

	t.Run("DevUnconfiguredAndMissingImagesBrowserCheck", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/dev/unconfigured-images/")
		var unconfImgs int
		b.Eval(`document.querySelectorAll('#nav img, #hero img, #author img, #carousel img, #member img, #member-single img, #items img, #item_image-right img, #content img, #list img, #portfolio img, #footer img').length`, &unconfImgs)
		if unconfImgs != 0 {
			t.Fatalf("expected 0 <img> tags in unconfigured-images fragments, found %d", unconfImgs)
		}

		b.ExpectResourceError(regexp.MustCompile(`images/404\.png`))
		b.Visit("/dev/missing-images/")
		b.SetViewport(375, 667)
		var mob struct {
			ScrollW int `json:"scrollW"`
			InnerW  int `json:"innerW"`
		}
		b.Eval(`({ scrollW: document.documentElement.scrollWidth, innerW: window.innerWidth })`, &mob)
		if mob.ScrollW > mob.InnerW {
			t.Fatalf("/dev/missing-images/ mobile horizontal overflow: scrollWidth=%d > innerWidth=%d", mob.ScrollW, mob.InnerW)
		}
	})

	t.Run("DevItemTableHeroAndRepositoriesAlignmentsAndMobileFit", func(t *testing.T) {
		b := newBrowser(t)

		// Verify hero left/center/right alignments produce distinct horizontal logo/button positions on desktop.
		b.SetViewport(1280, 900)
		b.Visit("/dev/alignments/dev-hero/")
		var heroX struct {
			LeftX   float64 `json:"leftX"`
			CenterX float64 `json:"centerX"`
			RightX  float64 `json:"rightX"`
		}
		b.Eval(`(() => {
			const x = (sel) => document.querySelector(sel).getBoundingClientRect().left;
			return {
				leftX: x('#hero-left .hero-image'),
				centerX: x('#hero-center .hero-image'),
				rightX: x('#hero-right .hero-image'),
			};
		})()`, &heroX)
		if !(heroX.LeftX < heroX.CenterX && heroX.CenterX < heroX.RightX) {
			t.Fatalf("expected #hero-left (%v) < #hero-center (%v) < #hero-right (%v)", heroX.LeftX, heroX.CenterX, heroX.RightX)
		}
		var heroAlignContrast []struct {
			ID       string  `json:"id"`
			HasLight bool    `json:"hasLight"`
			HasSec   bool    `json:"hasSec"`
			Color    string  `json:"color"`
			Ratio    float64 `json:"ratio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			return ['hero-left', 'hero-center', 'hero-right'].map((id) => {
				const jumbo = document.querySelector('#' + id + ' .jumbotron');
				const sub = document.querySelector('#' + id + ' .hero-subtitle');
				const cs = sub ? getComputedStyle(sub) : null;
				const bg = sub ? effectiveBg(sub) : [255, 255, 255, 1];
				const fg = cs ? blend(parseRGBA(cs.color), bg) : [255, 255, 255, 1];
				return {
					id,
					hasLight: Boolean(jumbo && jumbo.classList.contains('bg-light')),
					hasSec: Boolean(jumbo && jumbo.classList.contains('bg-secondary')),
					color: cs ? cs.color : '',
					ratio: Math.round(ratio(fg, bg) * 100) / 100,
				};
			});
		})()`, &heroAlignContrast)
		for _, h := range heroAlignContrast {
			if !h.HasLight || h.HasSec || h.Ratio < 4.5 {
				t.Fatalf("/dev/alignments/dev-hero/ #%s contrast/surface check failed: %+v", h.ID, h)
			}
		}

		// Verify dev/alignments/dev-repositories renders all 3 aligned headers and repository cards.
		b.Visit("/dev/alignments/dev-repositories/")
		b.WaitCount(".repository .card", 3)
		b.WaitCSS("#repositories-left .title", "text-align", "left")
		b.WaitCSS("#repositories-center .title", "text-align", "center")
		b.WaitCSS("#repositories-right .title", "text-align", "right")

		// Verify wide Markdown tables inside item (.sr-only icon shortcode inside .table-responsive) scroll internally without mobile page overflow.
		for _, route := range []string{"/dev/colors/dev-item/", "/dev/alignments/dev-item/", "/fragments/item/"} {
			b.SetViewport(375, 667)
			b.Visit(route)
			var tbl struct {
				PageScrollW int `json:"pageScrollW"`
				PageInnerW  int `json:"pageInnerW"`
				WrapScrollW int `json:"wrapScrollW"`
				WrapClientW int `json:"wrapClientW"`
			}
			b.Eval(`(() => {
				const wrap = document.querySelector('.table-responsive');
				return {
					pageScrollW: document.documentElement.scrollWidth,
					pageInnerW: window.innerWidth,
					wrapScrollW: wrap ? wrap.scrollWidth : 0,
					wrapClientW: wrap ? wrap.clientWidth : 0,
				};
			})()`, &tbl)
			if tbl.PageScrollW > tbl.PageInnerW || !(tbl.WrapScrollW > tbl.WrapClientW) {
				t.Fatalf("%s mobile item table responsive state failed: %+v", route, tbl)
			}
		}
	})
}
