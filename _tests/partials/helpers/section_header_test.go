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

		if len(levels) == 0 || levels[0] != 1 {
			t.Fatalf("%s: first heading must be <h1> (outline=%v)", page, tags)
		}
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

func TestDefaultH1AutoPromotion(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/search/index.md":       "+++\nfragment = \"search\"\nweight = 10\ntitle = \"Search Site\"\n+++\n",
		"content/standalone/index.md":   "+++\ntitle = \"Standalone\"\n+++\n",
		"content/standalone/first.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"First Heading\"\n+++\nBody\n",
		"content/standalone/second.md":  "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Second Heading\"\n+++\nBody\n",
		"content/withhero/index.md":     "+++\ntitle = \"With Hero\"\n+++\n",
		"content/withhero/pre.md":       "+++\nfragment = \"content\"\nweight = 5\ntitle = \"Pre Hero\"\n+++\nBody\n",
		"content/withhero/hero.md":      "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hero Wins\"\n+++\n",
		"content/withcookie/index.md":   "+++\ntitle = \"With Cookie\"\n+++\n",
		"content/withcookie/cookie.md":  "+++\nfragment = \"cookie\"\nweight = 5\nposition = \"static\"\ntitle = \"Cookie Notice\"\n+++\nNotice\n",
		"content/withcookie/body.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Main Article\"\n+++\nBody\n",
		"content/withchrome/index.md":   "+++\ntitle = \"With Chrome\"\n+++\n",
		"content/withchrome/footer.md":  "+++\nfragment = \"footer\"\nweight = 1\ntitle = \"Footer Title\"\n+++\n",
		"content/withchrome/toc.md":     "+++\nfragment = \"toc\"\nweight = 2\ntitle = \"TOC Title\"\ncontent = \"withchrome/body.md\"\n+++\n",
		"content/withchrome/body.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Body Wins\"\n+++\n## Sub One\n\nText\n\n## Sub Two\n\nMore\n",
		"content/sec/_index.md":         "+++\ntitle = \"Sec\"\n+++\n",
		"content/sec/a/index.md":        "+++\ntitle = \"A\"\nweight = 10\n+++\n",
		"content/sec/a/c.md":            "+++\nfragment = \"content\"\nweight = 10\ntitle = \"A\"\n+++\nA\n",
		"content/sec/b/index.md":        "+++\ntitle = \"B\"\nweight = 20\n+++\n",
		"content/sec/b/snav.md":         "+++\nfragment = \"section_nav\"\nweight = 1\ntitle = \"Section Nav Title\"\n+++\n",
		"content/sec/b/navalias.md":     "+++\nfragment = \"navigation\"\nweight = 2\ntitle = \"Nav Alias Title\"\n+++\n",
		"content/sec/b/body.md":         "+++\nfragment = \"content\"\nweight = 10\ntitle = \"B Main\"\n+++\nB\n",
		"content/explicit/index.md":     "+++\ntitle = \"Explicit\"\n+++\n",
		"content/explicit/c1.md":        "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Explicit H2\"\nheading = \"h2\"\n+++\nBody\n",
		"content/explicit/c2.md":        "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Explicit H3\"\nheading = \"h3\"\n+++\nBody\n",
	})

	assertH1 := func(page, want string) {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, page))
		h1s := dom.FindAll(testkit.Query{Tag: "h1"})
		if want == "" {
			if len(h1s) != 0 {
				t.Fatalf("%s: expected 0 <h1>, got %d", page, len(h1s))
			}
			return
		}
		if len(h1s) != 1 || strings.TrimSpace(h1s[0].Text()) != want {
			t.Fatalf("%s: got %d <h1> elements (first=%v), want 1 %q", page, len(h1s), h1s, want)
		}
	}

	assertH1("search/index.html", "Search Site")
	assertH1("standalone/index.html", "First Heading")
	assertH1("withhero/index.html", "Hero Wins")
	assertH1("withcookie/index.html", "Main Article")
	assertH1("withchrome/index.html", "Body Wins")
	assertH1("sec/b/index.html", "B Main")
	assertH1("explicit/index.html", "")

	standaloneDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "standalone/index.html"))
	if h2 := testkit.MustFindOne(t, standaloneDOM, testkit.Query{Tag: "section", ID: "second"}, "#second").FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "Second Heading" {
		t.Fatal("standalone #second should remain <h2>")
	}
	cookieDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "withcookie/index.html"))
	if testkit.MustFindOne(t, cookieDOM, testkit.Query{Tag: "aside", ID: "cookie"}, "#cookie").FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatal("static cookie banner before content should remain <h2>")
	}
	chromeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "withchrome/index.html"))
	if testkit.MustFindOne(t, chromeDOM, testkit.Query{Tag: "section", ID: "footer"}, "#footer").FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatal("footer before content should remain <h2>")
	}
	if testkit.MustFindOne(t, chromeDOM, testkit.Query{Tag: "section", ID: "toc"}, "#toc").FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatal("toc before content should remain <h2>")
	}
	secBDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "sec/b/index.html"))
	if testkit.MustFindOne(t, secBDOM, testkit.Query{Tag: "section", ID: "snav"}, "#snav").FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatal("section_nav before content should remain <h2>")
	}
	if testkit.MustFindOne(t, secBDOM, testkit.Query{Tag: "section", ID: "navalias"}, "#navalias").FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatal("navigation alias before content should remain <h2>")
	}
	withHeroDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "withhero/index.html"))
	if testkit.MustFindOne(t, withHeroDOM, testkit.Query{Tag: "section", ID: "pre"}, "#pre").FindOne(testkit.Query{Tag: "h2"}) == nil {
		t.Fatal("content fragment before hero should stay <h2> while hero owns <h1>")
	}
}

func TestBodyH1SuppressesAutoH1PromotionAndDuplicateInheritance(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		// 1. Explicit title = "Dockerv2" + # Dockerv2 in Markdown body
		"content/explicit-body/index.md":   "+++\ntitle = \"Dockerv2\"\n+++\n",
		"content/explicit-body/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Dockerv2\"\n+++\n# Dockerv2\n\nBody text.\n",
		// 2. Leaf bundle index.md title + untitled content.md starting with # Dockerv2
		"content/inherited-body/index.md":   "+++\ntitle = \"Dockerv2\"\n+++\n",
		"content/inherited-body/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n# Dockerv2\n\nBody text.\n",
		// 3. Preceding header fragment + content.md with # Body Heading
		"content/pre-header/index.md":   "+++\ntitle = \"Pre Header\"\n+++\n",
		"content/pre-header/header.md":  "+++\nfragment = \"header\"\nweight = 5\ntitle = \"Pre\"\n+++\n",
		"content/pre-header/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n# Body Heading\n\nBody text.\n",
		// 4a. Setext H1
		"content/setext-body/index.md":   "+++\ntitle = \"Setext\"\n+++\n",
		"content/setext-body/header.md":  "+++\nfragment = \"header\"\nweight = 5\ntitle = \"Top Header\"\n+++\n",
		"content/setext-body/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nSetext Title\n============\n\nBody text.\n",
		// 4b. Raw HTML <h1>
		"content/rawhtml-body/index.md":   "+++\ntitle = \"Raw HTML\"\n+++\n",
		"content/rawhtml-body/header.md":  "+++\nfragment = \"header\"\nweight = 5\ntitle = \"Top Header\"\n+++\n",
		"content/rawhtml-body/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n<h1>Raw H1</h1>\n\nBody text.\n",
		// 5. Untitled single-member fragment + content.md with # Body H1
		"content/solo-member-body/index.md":    "+++\ntitle = \"Solo Member\"\n+++\n",
		"content/solo-member-body/member.md":   "+++\nfragment = \"member\"\nweight = 10\n+++\n",
		"content/solo-member-body/member/p.md": "+++\nweight = 10\ntitle = \"Jane Doe\"\n+++\nBio\n",
		"content/solo-member-body/content.md":  "+++\nfragment = \"content\"\nweight = 20\n+++\n# Body H1\n\nDetails.\n",
		// 6. Slotted content fragment with # Slotted H1
		"content/slotted-body/index.md":   "+++\ntitle = \"Slotted\"\n+++\n",
		"content/slotted-body/host.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Host Title\"\n+++\nHost body.\n",
		"content/slotted-body/slotted.md": "+++\nfragment = \"content\"\nslot = \"host/after-content\"\nweight = 20\n+++\n# Slotted H1\n\nSlotted body.\n",
		// 7. False-positive guards: code block, inline code, HTML comment, <h10>, hidden/disabled fragments
		"content/false-positives/index.md":    "+++\ntitle = \"False Positives\"\n+++\n",
		"content/false-positives/main.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Promoted Title\"\n+++\n```html\n<h1>Code</h1>\n```\n\nUse `<h1>` inline.\n\n<!-- <h1>Draft</h1> -->\n\n<h10>Not H1</h10>\n",
		"content/false-positives/hidden.md":   "+++\nfragment = \"content\"\nweight = 20\nhide = true\n+++\n# Hidden H1\n",
		"content/false-positives/disabled.md": "+++\nfragment = \"content\"\nweight = 30\ndisabled = true\n+++\n# Disabled H1\n",
	}, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"))

	assertSingleH1 := func(page, wantText string) *testkit.HTMLNode {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, page))
		h1s := dom.FindAll(testkit.Query{Tag: "h1"})
		if len(h1s) != 1 || strings.TrimSpace(h1s[0].Text()) != wantText {
			t.Fatalf("%s: got %d <h1> elements (first=%q), want 1 %q", page, len(h1s), func() string {
				if len(h1s) > 0 {
					return strings.TrimSpace(h1s[0].Text())
				}
				return ""
			}(), wantText)
		}
		return dom
	}

	// 1. Explicit title + body H1
	explicitDOM := assertSingleH1("explicit-body/index.html", "Dockerv2")
	expSec := testkit.MustFindOne(t, explicitDOM, testkit.Query{Tag: "section", ID: "content"}, "explicit #content")
	if h2 := expSec.FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "Dockerv2" {
		t.Fatal("explicit-body: fragment title should stay <h2> when body has <h1>")
	}

	// 2. Leaf bundle title + untitled content.md with body H1
	inheritedDOM := assertSingleH1("inherited-body/index.html", "Dockerv2")
	inhSec := testkit.MustFindOne(t, inheritedDOM, testkit.Query{Tag: "section", ID: "content"}, "inherited #content")
	if inhSec.FindOne(testkit.Query{Tag: "div", Class: "title-container"}) != nil {
		t.Fatal("inherited-body: should not inherit index.md title when content.md body contains <h1>")
	}

	// 3. Preceding header + body H1
	preDOM := assertSingleH1("pre-header/index.html", "Body Heading")
	if h2 := testkit.MustFindOne(t, preDOM, testkit.Query{Tag: "section", ID: "header"}, "pre #header").FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "Pre" {
		t.Fatal("pre-header: preceding header should stay <h2> when body has <h1>")
	}

	// 4a. Setext H1
	setextDOM := assertSingleH1("setext-body/index.html", "Setext Title")
	if h2 := testkit.MustFindOne(t, setextDOM, testkit.Query{Tag: "section", ID: "header"}, "setext #header").FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "Top Header" {
		t.Fatal("setext-body: header should stay <h2> when body has Setext <h1>")
	}

	// 4b. Raw HTML H1
	rawDOM := assertSingleH1("rawhtml-body/index.html", "Raw H1")
	if h2 := testkit.MustFindOne(t, rawDOM, testkit.Query{Tag: "section", ID: "header"}, "rawhtml #header").FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "Top Header" {
		t.Fatal("rawhtml-body: header should stay <h2> when body has raw HTML <h1>")
	}

	// 5. Untitled single-member + body H1
	memDOM := assertSingleH1("solo-member-body/index.html", "Body H1")
	memSec := testkit.MustFindOne(t, memDOM, testkit.Query{Tag: "section", ID: "member"}, "solo #member")
	if h2 := memSec.FindOne(testkit.Query{Tag: "h2", Class: "h1"}); h2 == nil || strings.TrimSpace(h2.Text()) != "Jane Doe" {
		t.Fatalf("solo-member-body: single member should render <h2 class=\"h1\"> when body has <h1>")
	}

	// 6. Slotted content body H1 suppresses host auto-promotion
	slotDOM := assertSingleH1("slotted-body/index.html", "Slotted H1")
	hostSec := testkit.MustFindOne(t, slotDOM, testkit.Query{Tag: "section", ID: "host"}, "slotted #host")
	if h2 := hostSec.FindOne(testkit.Query{Tag: "h2"}); h2 == nil || strings.TrimSpace(h2.Text()) != "Host Title" {
		t.Fatal("slotted-body: host title should stay <h2> when active slotted content has <h1>")
	}

	// 7. False positives do NOT suppress auto-h1 promotion
	assertSingleH1("false-positives/index.html", "Promoted Title")
}
