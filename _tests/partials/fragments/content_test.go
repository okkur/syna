package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestContentFragmentSidebarAlignmentStickyAndImageAlt(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/content_right.md": "+++\nfragment = \"content\"\nweight = 5\n" +
			"title = \"CONTENT_TITLE\"\nsubtitle = \"IMG_ALT_SUB\"\n" +
			"[asset]\n  image = \"sample.png\"\n" +
			"[sidebar]\n  title = \"RIGHT_SIDE\"\n  align = \"right\"\n  sticky = true\n  content = \"Sidebar **md**\"\n" +
			"+++\n> Quoted body\n\n![InlineAlt](/images/sample.png)\n",
		"content/_index/content_cats.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"WITH_CATS\"\ncategories = [\"news\"]\n+++\nBody\n",
		"content/_index/content_left.md": "+++\nfragment = \"content\"\nweight = 15\ntitle = \"LEFT_CONTENT\"\n" +
			"[sidebar]\n  title = \"LEFT_SIDE\"\n  content = \"Left side\"\n+++\nLeft body\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "content/index.html")
	dom := testkit.ParseHTML(html)

	sec := dom.FindOne(testkit.Query{Tag: "section", ID: "content_right"})
	if sec == nil {
		t.Fatal("missing #content_right")
	}
	sidebar := sec.FindOne(testkit.Query{Tag: "div", Class: "content-sidebar"})
	if sidebar == nil || !sidebar.HasClass("order-1") || sidebar.HasClass("order-md-0") || !sidebar.HasClass("px-md-0") ||
		sidebar.FindOne(testkit.Query{Tag: "div", Class: "sticky-top"}) == nil ||
		strings.TrimSpace(sidebar.FindOne(testkit.Query{Tag: "h3", Class: "sidebar-title"}).Text()) != "RIGHT_SIDE" ||
		sidebar.FindOne(testkit.Query{Tag: "strong"}) == nil {
		t.Fatal("unexpected content sidebar structure")
	}
	leftSidebar := dom.FindOne(testkit.Query{Tag: "section", ID: "content_left"}).FindOne(testkit.Query{Tag: "div", Class: "content-sidebar"})
	if leftSidebar == nil || !leftSidebar.HasClass("order-1") || !leftSidebar.HasClass("order-md-0") || leftSidebar.HasClass("order-0") {
		t.Fatalf("left/default sidebar should have order-1 order-md-0 (not order-0): %+v", leftSidebar)
	}
	if sec.FindOne(testkit.Query{Tag: "div", Class: "content-info"}) != nil {
		t.Fatal("expected no .content-info when display_date and categories are unset")
	}
	art := sec.FindOne(testkit.Query{Tag: "article"})
	bodyDiv := art.FindOne(testkit.Query{Tag: "div", Class: "content-body"})
	if bodyDiv == nil || !bodyDiv.HasClass("content") || !bodyDiv.HasClass("px-0") ||
		bodyDiv.FindOne(testkit.Query{Tag: "img", Attrs: map[string]string{"src": "/images/sample.png", "alt": "InlineAlt"}}) == nil {
		t.Fatal("expected article > div.content-body.content.px-0 with inline markdown img")
	}
	img := sec.FindOne(testkit.Query{Tag: "div", Class: "content-image"}).FindOne(testkit.Query{Tag: "img"})
	if img == nil || img.Attr("src") != "/images/sample.png" || img.Attr("alt") != "IMG_ALT_SUB" {
		t.Fatalf("unexpected content image: %+v", img)
	}
	if sec.FindOne(testkit.Query{Tag: "blockquote", Class: "blockquote"}) == nil {
		t.Fatal("missing blockquote.blockquote")
	}
	if dom.FindOne(testkit.Query{Tag: "section", ID: "content_cats"}).FindOne(testkit.Query{Tag: "div", Class: "content-info"}) == nil {
		t.Fatal("expected .content-info when categories are set")
	}
}
