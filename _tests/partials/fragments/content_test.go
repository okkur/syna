package fragments

import (
	"encoding/json"
	"slices"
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
	catsInfo := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "content_cats"}, "#content_cats"), testkit.Query{Tag: "div", Class: "content-info"}, "#content_cats .content-info")
	catBadge := testkit.MustFindOne(t, catsInfo, testkit.Query{Tag: "div", Class: "categories"}, "#content_cats badge")
	if strings.TrimSpace(catBadge.Text()) != "news" {
		t.Fatalf("#content_cats badge text = %q, want news", catBadge.Text())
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
		"content/blog/_index/list_tiled.md": "+++\nfragment = \"list\"\nweight = 20\nlayout = \"tiles\"\ndisplay_date = true\ndisplay_categories = true\n+++\n",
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

	// Post C explicit title="" suppresses heading while still rendering body
	cHTML := testkit.ReadPublicFile(t, pub, "blog/post-c/index.html")
	testkit.AssertBalancedHTML(t, cHTML, "blog/post-c/index.html")
	cSec := testkit.MustFindOne(t, testkit.ParseHTML(cHTML), testkit.Query{Tag: "section", ID: "content"}, "post-c #content")
	if cSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("post-c with explicit title=\"\" should suppress title-container")
	}
	if !strings.Contains(cSec.Text(), "Post C body") || strings.Contains(cSec.Text(), "Suppressed Index Title") {
		t.Fatalf("unexpected post-c content text: %q", cSec.Text())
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

	// index.json includes Content Only Title, cat-index, and tag-index
	jsonRaw := testkit.ReadPublicFile(t, pub, "index.json")
	var idx []struct {
		Title      string   `json:"title"`
		Categories []string `json:"categories"`
		Tags       []string `json:"tags"`
	}
	if err := json.Unmarshal([]byte(jsonRaw), &idx); err != nil {
		t.Fatalf("invalid index.json: %v\n%s", err, jsonRaw)
	}
	var foundPostA, foundPostB bool
	for _, e := range idx {
		if e.Title == "Index Only Title" && slices.Contains(e.Categories, "cat-index") && slices.Contains(e.Tags, "tag-index") {
			foundPostA = true
		}
		if e.Title == "Content Only Title" && slices.Contains(e.Categories, "cat-content") {
			foundPostB = true
		}
	}
	if !foundPostA || !foundPostB {
		t.Fatalf("index.json missing bidirectional metadata (postA=%v postB=%v): %+v", foundPostA, foundPostB, idx)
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
		id         string
		want       []string
		forbid     []string
		artWant    []string
		artForbid  []string
	}{
		{"left_default", []string{"order-1", "order-md-0"}, []string{"order-0", "order-md-1"}, []string{"order-0", "order-md-1"}, []string{"order-1", "order-md-0"}},
		{"left_top", []string{"order-0", "order-md-0"}, []string{"order-1", "order-md-1"}, []string{"order-1", "order-md-1"}, []string{"order-0", "order-md-0"}},
		{"right_default", []string{"order-1", "order-md-1"}, []string{"order-0", "order-md-0"}, []string{"order-0", "order-md-0"}, []string{"order-1", "order-md-1"}},
		{"right_top", []string{"order-0", "order-md-1"}, []string{"order-1", "order-md-0"}, []string{"order-1", "order-md-0"}, []string{"order-0", "order-md-1"}},
	}

	for _, tc := range cases {
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: tc.id}, "#"+tc.id)
		sidebar := testkit.MustFindOne(t, sec, testkit.Query{Tag: "div", Class: "content-sidebar"}, tc.id+" sidebar")
		article := testkit.MustFindOne(t, sec, testkit.Query{Tag: "article"}, tc.id+" article")
		for _, cls := range tc.want {
			if !sidebar.HasClass(cls) {
				t.Errorf("%s sidebar: expected class %q in %q", tc.id, cls, sidebar.Attr("class"))
			}
		}
		for _, cls := range tc.forbid {
			if sidebar.HasClass(cls) {
				t.Errorf("%s sidebar: unexpected class %q in %q", tc.id, cls, sidebar.Attr("class"))
			}
		}
		for _, cls := range tc.artWant {
			if !article.HasClass(cls) {
				t.Errorf("%s article: expected class %q in %q", tc.id, cls, article.Attr("class"))
			}
		}
		for _, cls := range tc.artForbid {
			if article.HasClass(cls) {
				t.Errorf("%s article: unexpected class %q in %q", tc.id, cls, article.Attr("class"))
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

	// with-hero: #status renders body and must not render <h2>Hosted</h2>
	heroSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "with-hero/index.html")), testkit.Query{Tag: "section", ID: "status"}, "with-hero #status")
	if !strings.Contains(heroSec.Text(), "Status badge") || heroSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatalf("with-hero #status unexpected content/title: %s", heroSec.Text())
	}

	// with-header: #body renders body and must not render <h2>Docs Page</h2>
	headerSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "with-header/index.html")), testkit.Query{Tag: "section", ID: "body"}, "with-header #body")
	if !strings.Contains(headerSec.Text(), "Body text") || headerSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatalf("with-header #body unexpected content/title: %s", headerSec.Text())
	}

	// multi-content: #intro renders Introduction, #status renders body and must not render Multi Page
	multiDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "multi-content/index.html"))
	introSec := testkit.MustFindOne(t, multiDOM, testkit.Query{Tag: "section", ID: "intro"}, "multi-content #intro")
	if strings.TrimSpace(testkit.MustFindOne(t, introSec, testkit.Query{Tag: "h1"}, "intro h1").Text()) != "Introduction" {
		t.Fatal("multi-content #intro should keep its explicit title")
	}
	statusSec := testkit.MustFindOne(t, multiDOM, testkit.Query{Tag: "section", ID: "status"}, "multi-content #status")
	if !strings.Contains(statusSec.Text(), "Uptime") || statusSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatalf("multi-content #status unexpected content/title: %s", statusSec.Text())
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

func TestContentFragmentSectionTitleInheritance(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		// Homepage must NOT inherit title = "Home"
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHome body.\n",
		// 1. Section with untitled _index/content.md, asset image, display_date = true, and dated/categorized child page
		"content/docs/_index.md":         "+++\ntitle = \"Documentation\"\n+++\n",
		"content/docs/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/docs/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ndisplay_date = true\n[asset]\n  image = \"sample.png\"\n+++\nDocs intro.\n",
		"content/docs/guide/index.md":    "+++\ntitle = \"Guide\"\ndate = \"2025-05-01\"\ncategories = [\"guides\"]\n+++\n",
		"content/docs/guide/content.md":  "+++\nfragment = \"content\"\nweight = 10\n+++\nGuide body.\n",
		// 2. Section with untitled _index/content.md + untitled _index/list.md
		"content/with-list/_index.md":         "+++\ntitle = \"With List\"\n+++\n",
		"content/with-list/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/with-list/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nList intro.\n",
		"content/with-list/_index/list.md":    "+++\nfragment = \"list\"\nweight = 20\n+++\n",
		"content/with-list/item.md":           "+++\ntitle = \"Item One\"\n+++\nItem.\n",
		// 3. Section with explicit title = "" suppresses .title-container
		"content/suppressed/_index.md":         "+++\ntitle = \"Suppressed\"\n+++\n",
		"content/suppressed/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/suppressed/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"\"\n+++\nNo heading.\n",
		// 4. Section with # Documentation in body skips inheritance
		"content/body-h1/_index.md":         "+++\ntitle = \"Documentation\"\n+++\n",
		"content/body-h1/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/body-h1/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n# Documentation\n\nBody.\n",
		// 5a. Section with hero + untitled content skips inheritance
		"content/with-hero/_index.md":         "+++\ntitle = \"Hero Section\"\n+++\n",
		"content/with-hero/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/with-hero/_index/hero.md":    "+++\nfragment = \"hero\"\nweight = 5\ntitle = \"Hero Title\"\n+++\n",
		"content/with-hero/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nBody below hero.\n",
		// 5b. Section with two content fragments skips inheritance
		"content/two-content/_index.md":       "+++\ntitle = \"Two Content\"\n+++\n",
		"content/two-content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/two-content/_index/first.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"First\"\n+++\nFirst.\n",
		"content/two-content/_index/extra.md": "+++\nfragment = \"content\"\nweight = 20\n+++\nExtra.\n",
		// 6. Section with _global untitled content fragment must NOT inherit section title
		"content/global-only/_index.md":          "+++\ntitle = \"Global Only Section\"\n+++\n",
		"content/global-only/_global/index.md":   "+++\nheadless = true\n+++\n",
		"content/global-only/_global/callout.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nGlobal callout.\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	// Homepage does NOT inherit "Home"
	homeSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html")), testkit.Query{Tag: "section", ID: "content"}, "home #content")
	if homeSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("homepage untitled _index/content.md must not inherit site/home title")
	}

	// 1. docs: inherits title = "Documentation", image alt, and does NOT inherit child date/categories
	docsDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/index.html"))
	docsSec := testkit.MustFindOne(t, docsDOM, testkit.Query{Tag: "section", ID: "content"}, "docs #content")
	if h1 := docsSec.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "Documentation" {
		t.Fatalf("docs: expected <h1>Documentation</h1>, got %+v", h1)
	}
	if img := docsSec.FindOne(testkit.Query{Tag: "div", Class: "content-image"}).FindOne(testkit.Query{Tag: "img"}); img == nil || img.Attr("alt") != "Documentation" {
		t.Fatalf("docs: expected image alt='Documentation', got %+v", img)
	}
	if docsSec.FindOne(testkit.Query{Tag: "div", Class: "content-info"}) != nil {
		t.Fatal("docs: section content fragment must not inherit child page date or categories")
	}

	// 2. with-list: untitled _index/content.md inherits title alongside _index/list.md
	wlSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "with-list/index.html")), testkit.Query{Tag: "section", ID: "content"}, "with-list #content")
	if h1 := wlSec.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "With List" {
		t.Fatalf("with-list: expected <h1>With List</h1>, got %+v", h1)
	}

	// 3. suppressed: explicit title = "" suppresses .title-container
	supSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "suppressed/index.html")), testkit.Query{Tag: "section", ID: "content"}, "suppressed #content")
	if supSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("suppressed: explicit title=\"\" should suppress .title-container")
	}

	// 4. body-h1: skips inheritance, emits sole body <h1>Documentation</h1>
	bhDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "body-h1/index.html"))
	if h1s := bhDOM.FindAll(testkit.Query{Tag: "h1"}); len(h1s) != 1 || strings.TrimSpace(h1s[0].Text()) != "Documentation" {
		t.Fatalf("body-h1: expected exactly 1 <h1>Documentation</h1>, got %d", len(h1s))
	}
	if testkit.MustFindOne(t, bhDOM, testkit.Query{Tag: "section", ID: "content"}, "body-h1 #content").FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("body-h1: should not emit .title-container when body contains <h1>")
	}

	// 5a. with-hero: untitled content does not inherit section title
	whSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "with-hero/index.html")), testkit.Query{Tag: "section", ID: "content"}, "with-hero #content")
	if whSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("with-hero: untitled content must not inherit section title when hero exists")
	}

	// 5b. two-content: untitled extra content does not inherit section title
	tcSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "two-content/index.html")), testkit.Query{Tag: "section", ID: "extra"}, "two-content #extra")
	if tcSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("two-content: untitled extra content must not inherit section title")
	}

	// 6. global-only: _global untitled content must NOT inherit section title
	goSec := testkit.MustFindOne(t, testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "global-only/index.html")), testkit.Query{Tag: "section", ID: "callout"}, "global-only #callout")
	if goSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("global-only: _global untitled content must not inherit section title")
	}
}
