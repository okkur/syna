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
		strings.TrimSpace(sidebar.FindOne(testkit.Query{Tag: "h2", Class: "sidebar-title"}).Text()) != "RIGHT_SIDE" ||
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

func TestBidirectionalMetadataBetweenBundleIndexAndContentFragment(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/blog/_index.md":    "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/blog/_index/list_plain.md": "+++\nfragment = \"list\"\nweight = 10\ndisplay_date = true\ndisplay_categories = true\n+++\n",
		"content/blog/_index/list_tiled.md": "+++\nfragment = \"list\"\nweight = 20\ntiled = true\ndisplay_date = true\ndisplay_categories = true\n+++\n",
		// Post A: metadata only in index.md
		"content/blog/post-a/index.md": "+++\ntitle = \"Index Only Title\"\ndate = \"2025-03-01\"\ncategories = [\"cat-index\"]\ntags = [\"tag-index\"]\n+++\n",
		"content/blog/post-a/content.md": "+++\nfragment = \"content\"\nweight = 10\ndisplay_date = true\n+++\nPost A body\n",
		// Post B: metadata only in content.md
		"content/blog/post-b/index.md": "+++\n+++\n",
		"content/blog/post-b/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Content Only Title\"\ndate = \"2025-04-01\"\ncategories = [\"cat-content\"]\ndisplay_date = true\n+++\nPost B body\n",
		// Post C: explicit title = "" suppresses heading
		"content/blog/post-c/index.md":   "+++\ntitle = \"Suppressed Index Title\"\ndate = \"2025-02-01\"\n+++\n",
		"content/blog/post-c/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"\"\n+++\nPost C body\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	// Post A page inherits title, date, categories from index.md
	aDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/post-a/index.html"))
	aSec := aDOM.FindOne(testkit.Query{Tag: "section", ID: "content"})
	if aSec.FindOne(testkit.Query{Tag: "h1"}) == nil || strings.TrimSpace(aSec.FindOne(testkit.Query{Tag: "h1"}).Text()) != "Index Only Title" {
		t.Fatal("post-a should inherit title from index.md")
	}
	if aSec.FindOne(testkit.Query{Tag: "time"}) == nil || strings.TrimSpace(aSec.FindOne(testkit.Query{Tag: "time"}).Text()) != "2025-03-01" {
		t.Fatal("post-a should inherit date from index.md")
	}
	if aSec.FindOne(testkit.Query{Tag: "div", Class: "categories"}) == nil || !strings.Contains(aSec.FindOne(testkit.Query{Tag: "div", Class: "categories"}).Text(), "cat-index") {
		t.Fatal("post-a should inherit categories from index.md")
	}

	// Post B page inherits <title> from content.md and renders own metadata
	bHTML := testkit.ReadPublicFile(t, pub, "blog/post-b/index.html")
	bDOM := testkit.ParseHTML(bHTML)
	if !strings.Contains(bDOM.FindOne(testkit.Query{Tag: "title"}).Text(), "Content Only Title") {
		t.Fatal("post-b <title> should inherit from content.md")
	}
	bSec := bDOM.FindOne(testkit.Query{Tag: "section", ID: "content"})
	if bSec.FindOne(testkit.Query{Tag: "h1"}) == nil || strings.TrimSpace(bSec.FindOne(testkit.Query{Tag: "h1"}).Text()) != "Content Only Title" {
		t.Fatal("post-b should render title from content.md")
	}
	if bSec.FindOne(testkit.Query{Tag: "time"}) == nil || strings.TrimSpace(bSec.FindOne(testkit.Query{Tag: "time"}).Text()) != "2025-04-01" {
		t.Fatal("post-b should render date from content.md")
	}

	// Post C explicit title="" suppresses heading
	cSec := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/post-c/index.html")).FindOne(testkit.Query{Tag: "section", ID: "content"})
	if cSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("post-c with explicit title=\"\" should suppress title-container")
	}

	// List views sort Post B (2025-04-01) before Post A (2025-03-01) before Post C (2025-02-01) and render dates/categories
	blogDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/index.html"))
	for _, listID := range []string{"list_plain", "list_tiled"} {
		sec := blogDOM.FindOne(testkit.Query{Tag: "section", ID: listID})
		arts := sec.FindAll(testkit.Query{Tag: "article"})
		if len(arts) != 3 {
			t.Fatalf("%s article count = %d, want 3", listID, len(arts))
		}
		if !strings.Contains(arts[0].Text(), "Content Only Title") || !strings.Contains(arts[0].Text(), "2025-04-01") || !strings.Contains(arts[0].Text(), "cat-content") {
			t.Fatalf("%s first article mismatch: %s", listID, arts[0].Text())
		}
		if !strings.Contains(arts[1].Text(), "Index Only Title") || !strings.Contains(arts[1].Text(), "2025-03-01") || !strings.Contains(arts[1].Text(), "cat-index") {
			t.Fatalf("%s second article mismatch: %s", listID, arts[1].Text())
		}
		if !strings.Contains(arts[2].Text(), "Suppressed Index Title") || !strings.Contains(arts[2].Text(), "2025-02-01") {
			t.Fatalf("%s third article mismatch: %s", listID, arts[2].Text())
		}
	}

	// index.json includes Content Only Title and cat-index
	jsonRaw := testkit.ReadPublicFile(t, pub, "index.json")
	if !strings.Contains(jsonRaw, `"title":"Content Only Title"`) || !strings.Contains(jsonRaw, `"cat-index"`) {
		t.Fatalf("index.json missing bidirectional metadata: %s", jsonRaw)
	}
}

func TestContentFragmentSidebarMobileOrder(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/left_default.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"LD\"\n" +
			"[sidebar]\n  align = \"left\"\n  content = \"Left default\"\n+++\nBody\n",
		"content/_index/left_top.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"LT\"\n" +
			"[sidebar]\n  align = \"left\"\n  mobile_order = \"top\"\n  content = \"Left top\"\n+++\nBody\n",
		"content/_index/right_default.md": "+++\nfragment = \"content\"\nweight = 30\ntitle = \"RD\"\n" +
			"[sidebar]\n  align = \"right\"\n  content = \"Right default\"\n+++\nBody\n",
		"content/_index/right_top.md": "+++\nfragment = \"content\"\nweight = 40\ntitle = \"RT\"\n" +
			"[sidebar]\n  align = \"right\"\n  mobile_order = \"top\"\n  content = \"Right top\"\n+++\nBody\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	cases := []struct {
		id     string
		want   []string
		forbid []string
	}{
		{"left_default", []string{"order-1", "order-md-0"}, []string{"order-0", "order-md-1"}},
		{"left_top", []string{"order-0", "order-md-0"}, []string{"order-1", "order-md-1"}},
		{"right_default", []string{"order-1", "order-md-1"}, []string{"order-0", "order-md-0"}},
		{"right_top", []string{"order-0", "order-md-1"}, []string{"order-1", "order-md-0"}},
	}

	for _, tc := range cases {
		sidebar := dom.FindOne(testkit.Query{Tag: "section", ID: tc.id}).
			FindOne(testkit.Query{Tag: "div", Class: "content-sidebar"})
		if sidebar == nil {
			t.Fatalf("%s: missing .content-sidebar", tc.id)
		}
		for _, cls := range tc.want {
			if !sidebar.HasClass(cls) {
				t.Errorf("%s: expected class %q in %q", tc.id, cls, sidebar.Attr("class"))
			}
		}
		for _, cls := range tc.forbid {
			if sidebar.HasClass(cls) {
				t.Errorf("%s: unexpected class %q in %q", tc.id, cls, sidebar.Attr("class"))
			}
		}
	}
}

func TestContentFragmentSkipsTitleInheritanceOnMultiFragmentPages(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		// Page with hero + untitled content fragment: must not inherit index.md title
		"content/with-hero/index.md":   "+++\ntitle = \"Hosted\"\n+++\n",
		"content/with-hero/hero.md":    "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hosted Hero\"\n+++\n",
		"content/with-hero/status.md":  "+++\nfragment = \"content\"\nweight = 20\n+++\nStatus badge\n",
		// Page with header + untitled content fragment: must not inherit index.md title
		"content/with-header/index.md":  "+++\ntitle = \"Docs Page\"\n+++\n",
		"content/with-header/header.md": "+++\nfragment = \"header\"\nweight = 10\ntitle = \"Docs Header\"\n+++\n",
		"content/with-header/body.md":   "+++\nfragment = \"content\"\nweight = 20\n+++\nBody text\n",
		// Page with two content fragments (one titled, one untitled): untitled must not inherit index.md title
		"content/multi-content/index.md":  "+++\ntitle = \"Multi Page\"\n+++\n",
		"content/multi-content/intro.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Introduction\"\n+++\nIntro\n",
		"content/multi-content/status.md": "+++\nfragment = \"content\"\nweight = 20\n+++\nUptime\n",
		// Page with single untitled content fragment + hidden hero: should still inherit index.md title
		"content/single-content/index.md":   "+++\ntitle = \"Single Article\"\n+++\n",
		"content/single-content/hero.md":    "+++\nfragment = \"hero\"\nweight = 5\nhide = true\n+++\n",
		"content/single-content/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nArticle body\n",
	})

	// with-hero: #status must not render <h2>Hosted</h2>
	heroSec := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "with-hero/index.html")).
		FindOne(testkit.Query{Tag: "section", ID: "status"})
	if heroSec == nil {
		t.Fatal("missing #status section on /with-hero/")
	}
	if heroSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatalf("with-hero #status unexpectedly inherited index.md title: %s", heroSec.Text())
	}

	// with-header: #body must not render <h2>Docs Page</h2>
	headerSec := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "with-header/index.html")).
		FindOne(testkit.Query{Tag: "section", ID: "body"})
	if headerSec == nil {
		t.Fatal("missing #body section on /with-header/")
	}
	if headerSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatalf("with-header #body unexpectedly inherited index.md title: %s", headerSec.Text())
	}

	// multi-content: #intro renders Introduction, #status must not render Multi Page
	multiDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "multi-content/index.html"))
	introSec := multiDOM.FindOne(testkit.Query{Tag: "section", ID: "intro"})
	if introSec == nil || strings.TrimSpace(introSec.FindOne(testkit.Query{Tag: "h1"}).Text()) != "Introduction" {
		t.Fatal("multi-content #intro should keep its explicit title")
	}
	statusSec := multiDOM.FindOne(testkit.Query{Tag: "section", ID: "status"})
	if statusSec == nil {
		t.Fatal("missing #status section on /multi-content/")
	}
	if statusSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatalf("multi-content #status unexpectedly inherited index.md title: %s", statusSec.Text())
	}

	// single-content with hidden hero still inherits Single Article
	singleSec := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "single-content/index.html")).
		FindOne(testkit.Query{Tag: "section", ID: "content"})
	if singleSec == nil || singleSec.FindOne(testkit.Query{Tag: "h1"}) == nil ||
		strings.TrimSpace(singleSec.FindOne(testkit.Query{Tag: "h1"}).Text()) != "Single Article" {
		t.Fatal("single-content with only a hidden hero should still inherit index.md title")
	}
}

func TestContentSidebarTitleAndContentAlign(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"[sidebar]\n  title = \"S\"\n  content = \"c\"\n  title_align = \"right\"\n  content_align = \"center\"\n+++\nBody\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	title := dom.FindOne(testkit.Query{Tag: "h2", Class: "sidebar-title"})
	body := dom.FindOne(testkit.Query{Tag: "div", Class: "content-sidebar-body"})
	if title == nil || !title.HasClass("text-right") {
		t.Fatalf("expected .sidebar-title.text-right, got %+v", title)
	}
	if body == nil || !body.HasClass("text-center") {
		t.Fatalf("expected .content-sidebar-body.text-center, got %+v", body)
	}
}

func TestContentLeafBundleInheritedTitleImageAlt(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/post/index.md":     "+++\ntitle = \"**Bundle** Title\"\n+++\n",
		"content/post/content.md":   "+++\nfragment = \"content\"\nweight = 10\n[asset]\n  image = \"sample.png\"\n+++\nBody\n",
	}, testkit.WithBinaryFiles(map[string][]byte{"static/images/sample.png": testkit.PNG1x1}))

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "post/index.html"))
	img := dom.FindOne(testkit.Query{Tag: "div", Class: "content-image"}).FindOne(testkit.Query{Tag: "img"})
	if img == nil || img.Attr("alt") != "Bundle Title" {
		t.Fatalf("expected leaf-bundle content image alt='Bundle Title', got %+v", img)
	}
}
