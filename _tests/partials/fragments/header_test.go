package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestHeaderFragment(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/header.md": "+++\nfragment = \"header\"\nweight = 5\n" +
			"title = \"HDR_TITLE\"\nsubtitle = \"HDR_SUB\"\ntitle_align = \"left\"\n+++\n",
		"content/_index/header_dark.md": "+++\nfragment = \"header\"\nweight = 10\nbackground = \"dark\"\n" +
			"title = \"HDR_DARK\"\nsubtitle = \"HDR_DARK_SUB\"\ntitle_align = \"right\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "header/index.html")
	testkit.AssertNoBadArtifacts(t, html, "header/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "header/index.html")

	header := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "header"}, "#header")
	testkit.MustFindOne(t, header, testkit.Query{Tag: "div", Class: "bg-light"}, "#header bg-light")
	if !testkit.MustFindOne(t, header, testkit.Query{Tag: "div", Class: "title"}, "#header .title").HasClass("text-left") {
		t.Fatal("expected text-left on header title")
	}
	if got := strings.TrimSpace(testkit.MustFindOne(t, header, testkit.Query{Tag: "h1"}, "#header h1").Text()); got != "HDR_TITLE" {
		t.Fatalf("h1 = %q, want HDR_TITLE", got)
	}
	if got := strings.TrimSpace(testkit.MustFindOne(t, header, testkit.Query{Tag: "div", Class: "h5"}, "#header div.h5").Text()); got != "HDR_SUB" {
		t.Fatalf("div.h5 = %q, want HDR_SUB", got)
	}

	dark := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "header_dark"}, "#header_dark")
	testkit.MustFindOne(t, dark, testkit.Query{Tag: "div", Class: "bg-dark"}, "#header_dark bg-dark")
	darkTitle := testkit.MustFindOne(t, dark, testkit.Query{Tag: "div", Class: "title"}, "#header_dark .title")
	if !darkTitle.HasClass("text-right") || !darkTitle.HasClass("text-white") {
		t.Fatalf("expected text-right and text-white on #header_dark .title, got %v", darkTitle.Classes())
	}
	darkH2 := testkit.MustFindOne(t, dark, testkit.Query{Tag: "h2"}, "#header_dark h2")
	if strings.TrimSpace(darkH2.Text()) != "HDR_DARK" {
		t.Fatalf("unexpected #header_dark h2 text %q, want HDR_DARK", strings.TrimSpace(darkH2.Text()))
	}
	if dark.FindOne(testkit.Query{Tag: "h1"}) != nil {
		t.Fatal("second header fragment should demote heading to <h2>")
	}
}
