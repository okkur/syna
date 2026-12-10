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
