package helpers

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestSectionHeaderHeadingHierarchyAndPageTitleFallback(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/default-content.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"title = \"DEFAULT_TITLE\"\nsubtitle = \"DEFAULT_SUBTITLE\"\ntitle_align = \"left\"\n" +
			"[sidebar]\n  title = \"DEFAULT_SIDEBAR\"\n  content = \"Side\"\n+++\nBody\n",
		"content/_index/explicit-h1.md": "+++\nfragment = \"header\"\nweight = 20\n" +
			"title = \"EXPLICIT_H1\"\nheading = \"H1\"\ntitle_align = \"right\"\n+++\n",
		"content/_index/explicit-level.md": "+++\nfragment = \"header\"\nweight = 30\n" +
			"title = \"EXPLICIT_H3\"\nheading_level = 3\n+++\n",
		"content/_index/invalid-heading.md": "+++\nfragment = \"header\"\nweight = 40\n" +
			"title = \"INVALID_FALLBACK\"\nheading = \"h9\"\n+++\n",
		"content/_index/invalid-level.md": "+++\nfragment = \"header\"\nweight = 45\n" +
			"title = \"INVALID_LEVEL_FALLBACK\"\nheading_level = 9\n+++\n",
		"content/article/index.md": "+++\ntitle = \"STANDALONE_PAGE_TITLE\"\n+++\n",
		"content/article/content.md": "+++\nfragment = \"content\"\nweight = 10\n" +
			"title_page = true\nsubtitle = \"ARTICLE_SUB\"\n" +
			"[sidebar]\n  title = \"ARTICLE_SIDEBAR\"\n  content = \"Side\"\n+++\nArticle body\n",
		"content/untitled/index.md": "+++\n+++\n",
		"content/untitled/body.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"FALLBACK_CONTENT_TITLE\"\n+++\nBody\n",
	})

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))

	defaultSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "default-content"})
	if !defaultSec.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-left") {
		t.Fatal("expected text-left on default-content title")
	}
	if h2 := defaultSec.FindOne(testkit.Query{Tag: "h2"}); h2 == nil || !strings.Contains(h2.Text(), "DEFAULT_TITLE") {
		t.Fatal("expected h2 DEFAULT_TITLE")
	}
	subContainers := defaultSec.FindAll(testkit.Query{Tag: "div", Class: "subtitle-container"})
	if len(subContainers) != 1 || len(subContainers[0].FindAll(testkit.Query{Tag: "h5"})) != 0 {
		t.Fatal("expected 1 subtitle-container with no <h5>")
	}
	if sub := subContainers[0].FindOne(testkit.Query{Tag: "div", Class: "h5"}); sub == nil || !strings.Contains(sub.Text(), "DEFAULT_SUBTITLE") {
		t.Fatal("expected div.h5 with DEFAULT_SUBTITLE")
	}
	sidebarH3 := defaultSec.FindAll(testkit.Query{Tag: "h3", Class: "sidebar-title"})
	if len(sidebarH3) != 1 || !strings.Contains(sidebarH3[0].Text(), "DEFAULT_SIDEBAR") {
		t.Fatal("expected h3.sidebar-title with DEFAULT_SIDEBAR")
	}

	h1Sec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "explicit-h1"})
	if !h1Sec.FindOne(testkit.Query{Tag: "div", Class: "title"}).HasClass("text-right") {
		t.Fatal("expected text-right on explicit-h1")
	}
	if h1 := h1Sec.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || !strings.Contains(h1.Text(), "EXPLICIT_H1") {
		t.Fatal("expected h1 EXPLICIT_H1")
	}

	h3Sec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "explicit-level"})
	if h3 := h3Sec.FindOne(testkit.Query{Tag: "h3"}); h3 == nil || !strings.Contains(h3.Text(), "EXPLICIT_H3") {
		t.Fatal("expected h3 EXPLICIT_H3")
	}

	for _, tc := range []struct{ id, txt string }{
		{"invalid-heading", "INVALID_FALLBACK"},
		{"invalid-level", "INVALID_LEVEL_FALLBACK"},
	} {
		sec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: tc.id})
		var h2Texts []string
		for _, n := range sec.FindAll(testkit.Query{Tag: "h2"}) {
			h2Texts = append(h2Texts, strings.TrimSpace(n.Text()))
		}
		if !slices.Equal(h2Texts, []string{tc.txt}) {
			t.Fatalf("%s h2 texts = %v, want [%s]", tc.id, h2Texts, tc.txt)
		}
	}

	articleDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "article/index.html"))
	articleSec := articleDOM.FindOne(testkit.Query{Tag: "section", ID: "content"})
	if h1 := articleSec.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || !strings.Contains(h1.Text(), "STANDALONE_PAGE_TITLE") {
		t.Fatal("expected h1 STANDALONE_PAGE_TITLE")
	}
	sidebarH2 := articleSec.FindAll(testkit.Query{Tag: "h2", Class: "sidebar-title"})
	if len(sidebarH2) != 1 || !strings.Contains(sidebarH2[0].Text(), "ARTICLE_SIDEBAR") {
		t.Fatal("expected h2.sidebar-title ARTICLE_SIDEBAR")
	}
	if len(articleSec.FindAll(testkit.Query{Tag: "h3", Class: "sidebar-title"})) != 0 {
		t.Fatal("did not expect h3.sidebar-title when title_page=true")
	}

	untitledDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "untitled/index.html"))
	gotTitle := strings.TrimSpace(untitledDOM.FindOne(testkit.Query{Tag: "title"}).Text())
	wantTitle := "FALLBACK_CONTENT_TITLE \u00b7 Syna Test"
	if gotTitle != wantTitle {
		t.Fatalf("untitled page title = %q, want %q", gotTitle, wantTitle)
	}
}

func TestHeadingOutlineNoSkipsAndSingleH1AcrossPageCompositions(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":      "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md": "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/p1.md":     "+++\ntitle = \"Post One\"\ndate = \"2025-01-01\"\n+++\nSummary\n",
		// 1. Logo-only hero + content (about.nzt.ventures pattern)
		"content/logo-hero/index.md":   "+++\ntitle = \"Logo Site\"\n+++\n",
		"content/logo-hero/hero.md":    "+++\nfragment = \"hero\"\nweight = 10\n[asset]\n  image = \"logo.png\"\n+++\n",
		"content/logo-hero/content.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"About\"\n+++\n### Sub-detail\n",
		// 2. Untitled single-member (about.stp-ip.net pattern)
		"content/solo-member/index.md":    "+++\ntitle = \"Solo Site\"\n+++\n",
		"content/solo-member/member.md":   "+++\nfragment = \"member\"\nweight = 10\n+++\n",
		"content/solo-member/member/p.md": "+++\nweight = 10\ntitle = \"Jane Doe\"\nposition = \"Engineer\"\ncompany = \"Acme\"\n+++\nBio\n",
		// 3. Hero + untitled list (blog.okkur.org pattern)
		"content/blog-home/index.md": "+++\ntitle = \"Blog Home\"\n+++\n",
		"content/blog-home/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Blog\"\n+++\n",
		"content/blog-home/list.md":  "+++\nfragment = \"list\"\nweight = 20\nsection = \"blog\"\n+++\n",
		// 4. Hero + portfolio + item (about.txtdirect.org / about.gitns.com pattern)
		"content/showcase/index.md":      "+++\ntitle = \"Showcase\"\n+++\n",
		"content/showcase/hero.md":       "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Showcase\"\n+++\n",
		"content/showcase/portfolio.md":  "+++\nfragment = \"portfolio\"\nweight = 20\ntitle = \"Projects\"\n+++\n",
		"content/showcase/portfolio/a.md": "+++\nweight = 10\ntitle = \"Alpha\"\nsubtitle = \"Tool\"\n+++\n",
		"content/showcase/item.md":       "+++\nfragment = \"item\"\nweight = 30\ntitle = \"Details\"\nsubtitle = \"How it works\"\n+++\nBody\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/logo.png": testkit.PNG1x1,
	}))

	headingLevel := func(tag string) int {
		switch tag {
		case "h1":
			return 1
		case "h2":
			return 2
		case "h3":
			return 3
		case "h4":
			return 4
		case "h5":
			return 5
		case "h6":
			return 6
		default:
			return 0
		}
	}

	for _, page := range []string{
		"logo-hero/index.html",
		"solo-member/index.html",
		"blog-home/index.html",
		"showcase/index.html",
	} {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, page))
		var levels []int
		var tags []string
		var walk func(n *testkit.HTMLNode)
		walk = func(n *testkit.HTMLNode) {
			if n == nil || n.IsText {
				return
			}
			if lvl := headingLevel(n.Tag); lvl > 0 {
				levels = append(levels, lvl)
				tags = append(tags, n.Tag)
			}
			for _, ch := range n.Children {
				walk(ch)
			}
		}
		walk(dom.FindOne(testkit.Query{Tag: "body"}))

		h1Count := 0
		for _, l := range levels {
			if l == 1 {
				h1Count++
			}
		}
		if h1Count != 1 {
			t.Fatalf("%s: got %d <h1> elements (outline=%v), want 1", page, h1Count, tags)
		}
		for i := 1; i < len(levels); i++ {
			if levels[i] > levels[i-1]+1 {
				t.Fatalf("%s: heading level skip %s -> %s in outline %v", page, tags[i-1], tags[i], tags)
			}
		}
	}
}
