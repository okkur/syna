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
