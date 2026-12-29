package helpers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestCategoriesAndTextColorAcrossBackgrounds(t *testing.T) {
	t.Parallel()

	allBgs := []struct {
		bg        string
		wantTitle string
		wantBadge string
	}{
		{"white", "text-body", "badge-primary"},
		{"light", "text-body", "badge-primary"},
		{"primary", "text-on-primary", "badge-light"},
		{"secondary", "text-on-secondary", "badge-light"},
		{"dark", "text-white", "badge-light"},
		{"black", "text-white", "badge-light"},
		{"success", "text-on-success", "badge-primary"},
		{"info", "text-on-info", "badge-primary"},
		{"warning", "text-on-warning", "badge-primary"},
		{"danger", "text-on-danger", "badge-primary"},
	}

	files := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/posts/_index/list.md":  "+++\nfragment = \"list\"\nweight = 10\nbackground = \"dark\"\ndisplay_categories = true\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"P1\"\ncategories = [\"guides\"]\n+++\nBody\n",
	}
	for i, tc := range allBgs {
		body := "Body\n"
		if tc.bg == "dark" {
			body = "> Quoted line\n"
		}
		files[fmt.Sprintf("content/_index/%s_art.md", tc.bg)] = fmt.Sprintf(
			"+++\nfragment = \"content\"\nweight = %d\nbackground = %q\ntitle = \"%s_ARTICLE\"\nsubtitle = \"%s_SUB\"\ncategories = [\"guides\", \"themes\"]\n+++\n%s",
			(i+1)*10, tc.bg, strings.ToUpper(tc.bg), strings.ToUpper(tc.bg), body,
		)
	}

	// 1. Taxonomies disabled: categories render as plain non-linked div.categories badges.
	noTaxFiles := make(map[string]string, len(files)+1)
	for k, v := range files {
		noTaxFiles[k] = v
	}
	noTaxFiles["hugo.toml"] = strings.Replace(testkit.BaseConfig("", ""), `disableKinds = ["rss", "taxonomy"]`, `disableKinds = ["rss", "taxonomy", "term"]`, 1)
	pub := testkit.BuildSite(t, noTaxFiles)
	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "categories/index.html")
	dom := testkit.ParseHTML(html)

	for _, tc := range allBgs {
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: tc.bg + "_art"}, "#"+tc.bg+"_art")
		testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "bg-" + tc.bg}, "#"+tc.bg+"_art bg")
		titleDiv := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "title"}, "#"+tc.bg+"_art title")
		if !titleDiv.HasClass(tc.wantTitle) {
			t.Errorf("%s title class = %q, want %s", tc.bg, titleDiv.Attr("class"), tc.wantTitle)
		}
		cats := sec.FindAll(testkit.Query{Tag: "div", Class: "categories"})
		if len(cats) != 2 {
			t.Fatalf("%s categories count = %d, want 2", tc.bg, len(cats))
		}
		if strings.TrimSpace(cats[0].Text()) != "guides" || strings.TrimSpace(cats[1].Text()) != "themes" {
			t.Errorf("%s category texts = [%q, %q]", tc.bg, cats[0].Text(), cats[1].Text())
		}
		for _, c := range cats {
			if !c.HasClass(tc.wantBadge) {
				t.Errorf("%s category badge class = %q, want %s", tc.bg, c.Attr("class"), tc.wantBadge)
			}
			if c.FindOne(testkit.Query{Tag: "a"}) != nil {
				t.Errorf("%s disabled-taxonomy category must not render <a>", tc.bg)
			}
		}
	}
	darkSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "dark_art"}, "#dark_art")
	testkit.MustFindOne(t, darkSec, testkit.Query{Tag: "blockquote", Class: "blockquote"}, "dark blockquote")

	// 2. Taxonomies enabled: categories render with <a> links inside div.categories on both content and list fragments.
	taxPub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[taxonomies]\n  category = \"categories\"\n"))

	taxHome := testkit.ParseHTML(testkit.ReadPublicFile(t, taxPub, "index.html"))
	darkBadge := testkit.MustFindOne(t, testkit.MustFindOne(t, taxHome, testkit.Query{Tag: "section", ID: "dark_art"}, "#dark_art"), testkit.Query{Tag: "div", Class: "categories"}, "dark category badge")
	darkLink := testkit.MustFindOne(t, darkBadge, testkit.Query{Tag: "a"}, "dark category <a>")
	if darkLink.Attr("href") != "/categories/guides/" || !darkBadge.HasClass("badge-light") {
		t.Fatalf("unexpected linked category on dark_art: badge=%v link=%v", darkBadge.Attrs, darkLink.Attrs)
	}
	listDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, taxPub, "posts/index.html"))
	listBadge := testkit.MustFindOne(t, testkit.MustFindOne(t, listDOM, testkit.Query{Tag: "section", ID: "list"}, "#list"), testkit.Query{Tag: "div", Class: "categories"}, "list category badge")
	listLink := testkit.MustFindOne(t, listBadge, testkit.Query{Tag: "a"}, "list category <a>")
	if listLink.Attr("href") != "/categories/guides/" || !listBadge.HasClass("badge-light") {
		t.Fatalf("unexpected linked category on dark list fragment: badge=%v link=%v", listBadge.Attrs, listLink.Attrs)
	}

	// 3. Direct helpers/text-color.html dark/light override parameter verification.
	// Note: `light` overrides text color on dark surfaces; `dark` overrides text color on light surfaces.
	tcPub := testkit.BuildSite(t, map[string]string{
		"layouts/index.html": `dark_bg_ovr={{ strings.TrimSpace (partial "helpers/text-color.html" (dict "self" . "bg" "dark" "light" "warning")) }}|` +
			`light_bg_ovr={{ strings.TrimSpace (partial "helpers/text-color.html" (dict "self" . "bg" "light" "dark" "secondary")) }}|` +
			`primary_def={{ strings.TrimSpace (partial "helpers/text-color.html" (dict "self" . "bg" "primary")) }}|`,
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
	})
	gotTC := testkit.ParseKeyValuePipes(t, testkit.ReadPublicFile(t, tcPub, "index.html"))
	wantTC := map[string]string{
		"dark_bg_ovr":  "text-warning",
		"light_bg_ovr": "text-secondary",
		"primary_def":  "text-on-primary",
	}
	for k, w := range wantTC {
		if gotTC[k] != w {
			t.Errorf("text-color[%q] = %q, want %q", k, gotTC[k], w)
		}
	}
}
