package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestAuthorFragmentStandaloneAndSlotted(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/author_dark.md": "+++\nfragment = \"author\"\nweight = 10\nbackground = \"dark\"\n" +
			"title = \"Ada Lovelace\"\nposition = \"Mathematician\"\n" +
			"[asset]\n  image = \"avatar.png\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  url = \"https://github.com/ada\"\n  target = \"_blank\"\n" +
			"+++\nPioneer of **computing**.\n",
		"content/_index/author_primary.md": "+++\nfragment = \"author\"\nweight = 20\nbackground = \"primary\"\n" +
			"name = \"Grace Hopper\"\nsubtitle = \"Rear Admiral\"\n" +
			"[asset]\n  image = \"static_pic.png\"\n  text = \"Grace Portrait\"\n" +
			"[[icons]]\n  icon = \"fas fa-globe\"\n  text = \"Website\"\n  url = \"https://example.test/grace\"\n" +
			"+++\n",
		"content/post/index.md":   "+++\ntitle = \"Post\"\n+++\n",
		"content/post/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Post Title\"\n[sidebar]\n  title = \"About\"\n+++\nBody\n",
		"content/post/author_after.md": "+++\nfragment = \"author\"\nslot = \"content/after-content\"\nweight = 10\ntitle = \"Slot Author\"\n+++\nAfter content bio.\n",
		"content/post/author_side.md":  "+++\nfragment = \"author\"\nslot = \"content/sidebar\"\nweight = 10\ntitle = \"Side Author\"\n+++\nSidebar bio.\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"content/_index/author_dark/avatar.png": testkit.PNG1x1,
		"static/images/static_pic.png":          testkit.PNG1x1,
	}))

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "author/index.html")
	homeDOM := testkit.ParseHTML(homeHTML)

	darkSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "author_dark"})
	if darkSec == nil || !darkSec.HasClass("author-fragment") || darkSec.FindOne(testkit.Query{Tag: "div", Class: "bg-dark"}) == nil {
		t.Fatal("missing #author_dark.author-fragment with bg-dark")
	}
	darkImg := darkSec.FindOne(testkit.Query{Tag: "img"})
	if darkImg == nil || !darkImg.HasClass("rounded-circle") || !darkImg.HasClass("border-white") || darkImg.Attr("alt") != "Ada Lovelace" {
		t.Fatalf("unexpected dark author img: %+v", darkImg)
	}
	if !strings.Contains(darkImg.Attr("src"), "avatar_hu_") {
		t.Fatalf("expected resized bundle avatar, got %q", darkImg.Attr("src"))
	}
	if strings.TrimSpace(darkSec.FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text()) != "Ada Lovelace" ||
		darkSec.FindOne(testkit.Query{Tag: "strong"}) == nil {
		t.Fatal("unexpected author_dark heading or markdown bio")
	}
	ghLink := darkSec.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/ada"}})
	if ghLink == nil || ghLink.Attr("aria-label") != "Github" || ghLink.Attr("target") != "_blank" || ghLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected accessible social link: %+v", ghLink)
	}

	priSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "author_primary"})
	if priSec == nil || !priSec.FindOne(testkit.Query{Tag: "img"}).HasClass("border-white") ||
		priSec.FindOne(testkit.Query{Tag: "img"}).Attr("alt") != "Grace Portrait" ||
		!priSec.FindOne(testkit.Query{Tag: "i", Class: "fa-circle"}).HasClass("text-light") {
		t.Fatal("unexpected primary background author contrast/border")
	}

	postHTML := testkit.ReadPublicFile(t, pub, "post/index.html")
	testkit.AssertBalancedHTML(t, postHTML, "post/index.html")
	postDOM := testkit.ParseHTML(postHTML)
	if !strings.Contains(postDOM.FindOne(testkit.Query{Tag: "div", Class: "content-body"}).Text(), "Slot Author") {
		t.Fatal("missing slotted author in content/after-content")
	}
	if !strings.Contains(postDOM.FindOne(testkit.Query{Tag: "div", Class: "content-sidebar"}).Text(), "Side Author") {
		t.Fatal("missing slotted author in content/sidebar")
	}
}
