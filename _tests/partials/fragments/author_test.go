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
	testkit.AssertNoBadArtifacts(t, homeHTML, "author/index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	testkit.AssertUniqueIDs(t, homeDOM, "author/index.html")

	darkSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "author_dark"}, "#author_dark")
	if !darkSec.HasClass("author-fragment") || darkSec.FindOne(testkit.Query{Tag: "div", Class: "bg-dark"}) == nil {
		t.Fatal("missing #author_dark.author-fragment with bg-dark")
	}
	darkImg := testkit.MustFindOne(t, darkSec, testkit.Query{Tag: "img"}, "dark author img")
	if !darkImg.HasClass("rounded-circle") || !darkImg.HasClass("border-white") || darkImg.Attr("alt") != "Ada Lovelace" {
		t.Fatalf("unexpected dark author img: %+v", darkImg.Attrs)
	}
	if !strings.Contains(darkImg.Attr("src"), "avatar_hu_") {
		t.Fatalf("expected resized bundle avatar, got %q", darkImg.Attr("src"))
	}
	if strings.TrimSpace(testkit.MustFindOne(t, darkSec, testkit.Query{Tag: "h1", Class: "h4"}, "dark author h1").Text()) != "Ada Lovelace" ||
		strings.TrimSpace(testkit.MustFindOne(t, darkSec, testkit.Query{Tag: "div", Class: "h6"}, "dark author role").Text()) != "Mathematician" ||
		darkSec.FindOne(testkit.Query{Tag: "strong"}) == nil {
		t.Fatal("unexpected author_dark heading, role, or markdown bio")
	}
	ghLink := testkit.MustFindOne(t, darkSec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/ada"}}, "github social link")
	if ghLink.Attr("aria-label") != "Github" || ghLink.Attr("target") != "_blank" || ghLink.Attr("rel") != "noopener noreferrer" {
		t.Fatalf("unexpected accessible social link: %+v", ghLink.Attrs)
	}
	if strings.TrimSpace(testkit.MustFindOne(t, ghLink, testkit.Query{Tag: "span", Class: "sr-only"}, "gh sr-only").Text()) != "Github" {
		t.Fatal("expected sr-only Github label inside author social link")
	}
	for _, ic := range ghLink.FindAll(testkit.Query{Tag: "i"}) {
		if ic.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=true on author icon, got %+v", ic.Attrs)
		}
	}

	priSec := testkit.MustFindOne(t, homeDOM, testkit.Query{Tag: "section", ID: "author_primary"}, "#author_primary")
	testkit.MustFindOne(t, priSec, testkit.Query{Tag: "div", Class: "bg-primary"}, "primary bg wrapper")
	if strings.TrimSpace(testkit.MustFindOne(t, priSec, testkit.Query{Tag: "h2", Class: "h4"}, "primary author h2").Text()) != "Grace Hopper" ||
		strings.TrimSpace(testkit.MustFindOne(t, priSec, testkit.Query{Tag: "div", Class: "h6"}, "primary author role").Text()) != "Rear Admiral" {
		t.Fatal("unexpected #author_primary heading or role")
	}
	priImg := testkit.MustFindOne(t, priSec, testkit.Query{Tag: "img"}, "primary author img")
	if !priImg.HasClass("border-white") || priImg.Attr("alt") != "Grace Portrait" || priImg.Attr("src") != "/images/static_pic.png" {
		t.Fatalf("unexpected primary author img: %+v", priImg.Attrs)
	}
	if !testkit.MustFindOne(t, priSec, testkit.Query{Tag: "i", Class: "fa-circle"}, "primary fa-circle").HasClass("text-light") ||
		!testkit.MustFindOne(t, priSec, testkit.Query{Tag: "i", Class: "fa-globe"}, "primary fa-globe").HasClass("text-dark") {
		t.Fatal("unexpected primary background author icon contrast")
	}
	siteLink := testkit.MustFindOne(t, priSec, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/grace"}}, "same-origin site link")
	if siteLink.Attr("aria-label") != "Website" || siteLink.HasAttr("rel") {
		t.Fatalf("unexpected same-origin author link: %+v", siteLink.Attrs)
	}

	postHTML := testkit.ReadPublicFile(t, pub, "post/index.html")
	testkit.AssertBalancedHTML(t, postHTML, "post/index.html")
	testkit.AssertNoBadArtifacts(t, postHTML, "post/index.html")
	postDOM := testkit.ParseHTML(postHTML)
	testkit.AssertUniqueIDs(t, postDOM, "post/index.html")
	afterSec := testkit.MustFindOne(t, testkit.MustFindOne(t, postDOM, testkit.Query{Tag: "div", Class: "content-body"}, "content-body"), testkit.Query{Tag: "section", ID: "author_after"}, "slotted #author_after")
	if !strings.Contains(afterSec.Text(), "Slot Author") || afterSec.FindOne(testkit.Query{Tag: "div", Class: "container-fluid"}) != nil {
		t.Fatal("unexpected slotted author in content/after-content")
	}
	sideSec := testkit.MustFindOne(t, testkit.MustFindOne(t, postDOM, testkit.Query{Tag: "div", Class: "content-sidebar"}, "content-sidebar"), testkit.Query{Tag: "section", ID: "author_side"}, "slotted #author_side")
	if !strings.Contains(sideSec.Text(), "Side Author") || sideSec.FindOne(testkit.Query{Tag: "div", Class: "container-fluid"}) != nil {
		t.Fatal("unexpected slotted author in content/sidebar")
	}
}
