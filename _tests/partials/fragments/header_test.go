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
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "header/index.html")
	dom := testkit.ParseHTML(html)

	header := dom.FindOne(testkit.Query{Tag: "section", ID: "header"})
	if header == nil {
		t.Fatal("missing section #header")
	}
	if !header.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-left") {
		t.Fatal("expected text-left on header title")
	}
	if got := strings.TrimSpace(header.FindOne(testkit.Query{Tag: "h2"}).Text()); got != "HDR_TITLE" {
		t.Fatalf("h2 = %q, want HDR_TITLE", got)
	}
	if got := strings.TrimSpace(header.FindOne(testkit.Query{Tag: "div", Class: "h5"}).Text()); got != "HDR_SUB" {
		t.Fatalf("div.h5 = %q, want HDR_SUB", got)
	}
}
