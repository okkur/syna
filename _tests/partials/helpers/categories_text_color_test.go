package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCategoriesAndTextColorAcrossBackgrounds(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/dark_art.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"background = \"dark\"\ntitle = \"DARK_ARTICLE\"\nsubtitle = \"DARK_SUB\"\n" +
			"categories = [\"hugodev\", \"themes\"]\n+++\n> Quoted line\n",
		"content/_index/light_art.md": "+++\nfragment = \"content\"\nweight = 20\n" +
			"background = \"light\"\ntitle = \"LIGHT_ARTICLE\"\n" +
			"categories = [\"guides\"]\n+++\nLight body\n",
		"content/_index/primary_art.md":   "+++\nfragment = \"content\"\nweight = 30\nbackground = \"primary\"\ntitle = \"PRIMARY_ARTICLE\"\n+++\nBody\n",
		"content/_index/secondary_art.md": "+++\nfragment = \"content\"\nweight = 40\nbackground = \"secondary\"\ntitle = \"SECONDARY_ARTICLE\"\n+++\nBody\n",
		"content/_index/white_art.md":     "+++\nfragment = \"content\"\nweight = 50\nbackground = \"white\"\ntitle = \"WHITE_ARTICLE\"\n+++\nBody\n",
		"content/_index/black_art.md":     "+++\nfragment = \"content\"\nweight = 60\nbackground = \"black\"\ntitle = \"BLACK_ARTICLE\"\n+++\nBody\n",
		"content/_index/success_art.md":   "+++\nfragment = \"content\"\nweight = 70\nbackground = \"success\"\ntitle = \"SUCCESS_ARTICLE\"\n+++\nBody\n",
		"content/_index/info_art.md":      "+++\nfragment = \"content\"\nweight = 80\nbackground = \"info\"\ntitle = \"INFO_ARTICLE\"\n+++\nBody\n",
		"content/_index/warning_art.md":   "+++\nfragment = \"content\"\nweight = 90\nbackground = \"warning\"\ntitle = \"WARNING_ARTICLE\"\n+++\nBody\n",
		"content/_index/danger_art.md":    "+++\nfragment = \"content\"\nweight = 100\nbackground = \"danger\"\ntitle = \"DANGER_ARTICLE\"\n+++\nBody\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	// Dark background -> text-white, badge-light categories, blockquote
	darkSec := dom.FindOne(testkit.Query{Tag: "section", ID: "dark_art"})
	if darkSec == nil || darkSec.FindOne(testkit.Query{Tag: "div", Class: "bg-dark"}) == nil {
		t.Fatal("missing dark section / bg-dark")
	}
	if !darkSec.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-white") {
		t.Fatal("expected text-white on dark title")
	}
	darkCats := darkSec.FindAll(testkit.Query{Tag: "div", Class: "categories"})
	if len(darkCats) != 2 ||
		strings.TrimSpace(darkCats[0].Text()) != "hugodev" || !darkCats[0].HasClass("badge-light") ||
		strings.TrimSpace(darkCats[1].Text()) != "themes" || !darkCats[1].HasClass("badge-light") {
		t.Fatalf("unexpected dark categories: %d", len(darkCats))
	}
	if darkSec.FindOne(testkit.Query{Tag: "blockquote", Class: "blockquote"}) == nil {
		t.Fatal("missing blockquote.blockquote")
	}

	// Light background -> text-body, badge-primary categories
	lightSec := dom.FindOne(testkit.Query{Tag: "section", ID: "light_art"})
	if !lightSec.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-body") {
		t.Fatal("expected text-body on light title")
	}
	lightCats := lightSec.FindAll(testkit.Query{Tag: "div", Class: "categories"})
	if len(lightCats) != 1 || strings.TrimSpace(lightCats[0].Text()) != "guides" || !lightCats[0].HasClass("badge-primary") {
		t.Fatalf("unexpected light categories: %d", len(lightCats))
	}

	// Primary background -> text-on-primary (honoring --syna-on-primary)
	primArt := dom.FindOne(testkit.Query{Tag: "section", ID: "primary_art"})
	if primArt == nil || !primArt.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-on-primary") {
		t.Fatal("expected text-on-primary on primary_art title")
	}
	// White background -> text-body
	whiteArt := dom.FindOne(testkit.Query{Tag: "section", ID: "white_art"})
	if whiteArt == nil || !whiteArt.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-body") {
		t.Fatal("expected text-body on white_art title")
	}
	// Secondary background -> text-on-secondary (honoring --syna-on-secondary)
	secArt := dom.FindOne(testkit.Query{Tag: "section", ID: "secondary_art"})
	if secArt == nil || !secArt.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-on-secondary") {
		t.Fatal("expected text-on-secondary on secondary_art title")
	}
	// Black background -> text-white
	blackArt := dom.FindOne(testkit.Query{Tag: "section", ID: "black_art"})
	if blackArt == nil || !blackArt.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-white") {
		t.Fatal("expected text-white on black_art title")
	}
	// Semantic backgrounds -> text-on-<bg>
	for _, bg := range []string{"success", "info", "warning", "danger"} {
		art := dom.FindOne(testkit.Query{Tag: "section", ID: bg + "_art"})
		want := "text-on-" + bg
		if art == nil || !art.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass(want) {
			t.Fatalf("expected %s on %s_art title", want, bg)
		}
	}
}
