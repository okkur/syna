package architecture

import (
	"encoding/json"
	"fmt"
	stdhtml "html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func buildListIndexFixture(t *testing.T) string {
	t.Helper()
	hugoToml := fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"Syna Test\"\n"+
			"theme = %q\n"+
			"locale = \"en-us\"\n"+
			"defaultContentLanguage = \"en\"\n"+
			"disableKinds = [\"rss\"]\n"+
			"[pagination]\n  pagerSize = 2\n"+
			"[outputs]\n  home = [\"HTML\", \"JSON\"]\n"+
			"[taxonomies]\n  tag = \"tags\"\n"+
			"[params.custom]\n  favicon = \"favicon.ico\"\n",
		filepath.Base(testkit.RepoRoot()),
	)
	return testkit.BuildSite(t, map[string]string{
		"hugo.toml":                        hugoToml,
		"content/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":           "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"NAV_BRAND\"\n+++\n",
		"content/_global/404.md":           "+++\nfragment = \"404\"\nweight = 20\ntitle = \"CUSTOM_404\"\n+++\n",
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":           "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"HOME_ONLY_HERO\"\n+++\n",
		"content/posts/_index.md":          "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/posts/_index/list.md":     "+++\nfragment = \"list\"\nweight = 20\ncollapsible = false\nsort = \"Title\"\nsort_order = \"asc\"\n+++\n",
		"content/posts/p1.md":              "+++\nfragment = \"content\"\ntitle = \"Post Alpha\"\nweight = 1\ntags = [\"go\"]\ncategories = [\"backend\"]\n+++\nSummary one\n",
		"content/posts/p2.md":              "+++\nfragment = \"content\"\ntitle = \"Post Beta\"\nweight = 2\ntags = [\"go\"]\n+++\nSummary two\n",
		"content/posts/p3.md":              "+++\nfragment = \"content\"\ntitle = \"Post Gamma\"\nweight = 3\n+++\nSummary three\n",
		"content/posts/hidden-bundle/index.md": "+++\nheadless = true\ntitle = \"HIDDEN_BUNDLE\"\n+++\n",
		"content/notes/_index.md":          "+++\ntitle = \"Notes\"\n+++\n",
		"content/notes/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/notes/_index/list.md":     "+++\nfragment = \"list\"\nweight = 20\ncount = 1\ncollapsible = true\n+++\n",
		"content/notes/n1.md":              "+++\nfragment = \"content\"\ntitle = \"Note One\"\ndate = \"2025-01-01\"\n+++\nBody one\n",
		"content/notes/n2.md":              "+++\nfragment = \"content\"\ntitle = \"Note Two\"\ndate = \"2025-01-02\"\n+++\nBody two\n",
		"content/about/index.md":           "+++\ntitle = \"ABOUT_SINGLE\"\n+++\n",
		"content/about/content.md":         "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ABOUT_SINGLE\"\n+++\nAbout body\n",
		"content/about/list.md":            "+++\nfragment = \"list\"\nweight = 20\ncollapsible = true\nsummary = false\n+++\n",
	})
}

func TestListAndIndexArchitecture(t *testing.T) {
	t.Parallel()

	pub := buildListIndexFixture(t)

	t.Run("ListPaginationSortingSummariesAndHeadlessExclusion", func(t *testing.T) {
		p1 := testkit.ReadPublicFile(t, pub, "posts/index.html")
		p2 := testkit.ReadPublicFile(t, pub, "posts/page/2/index.html")
		testkit.AssertBalancedHTML(t, p1, "posts/index.html")
		testkit.AssertBalancedHTML(t, p2, "posts/page/2/index.html")

		list1 := testkit.ParseHTML(p1).FindOne(testkit.Query{Tag: "section", ID: "list"})
		arts1 := list1.FindAll(testkit.Query{Tag: "article"})
		if len(arts1) != 2 {
			t.Fatalf("expected 2 articles on page 1, got %d", len(arts1))
		}
		titles1 := []string{
			strings.TrimSpace(arts1[0].FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text()),
			strings.TrimSpace(arts1[1].FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text()),
		}
		if !slices.Equal(titles1, []string{"Post Alpha", "Post Beta"}) ||
			!strings.Contains(arts1[0].Text(), "Summary one") || !strings.Contains(arts1[1].Text(), "Summary two") ||
			strings.Contains(p1, "Post Gamma") || strings.Contains(p1, "HIDDEN_BUNDLE") {
			t.Fatalf("unexpected page 1 articles: %v", titles1)
		}
		pag1 := list1.FindOne(testkit.Query{Tag: "ul", Class: "pagination"})
		pag1Items := pag1.FindAll(testkit.Query{Tag: "li", Class: "page-item"})
		if !pag1Items[0].HasClass("disabled") || !strings.Contains(pag1Items[0].Text(), "Previous") ||
			!strings.Contains(pag1.Text(), "Next") || !strings.Contains(pag1.Text(), "Last") {
			t.Fatal("unexpected page 1 pagination")
		}
		hasP2Link := false
		for _, a := range pag1.FindAll(testkit.Query{Tag: "a"}) {
			if a.Attr("href") == "/posts/page/2/" {
				hasP2Link = true
			}
		}
		if !hasP2Link {
			t.Fatal("page 1 missing /posts/page/2/ link")
		}

		list2 := testkit.ParseHTML(p2).FindOne(testkit.Query{Tag: "section", ID: "list"})
		arts2 := list2.FindAll(testkit.Query{Tag: "article"})
		if len(arts2) != 1 || strings.TrimSpace(arts2[0].FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text()) != "Post Gamma" ||
			!strings.Contains(arts2[0].Text(), "Summary three") ||
			strings.Contains(p2, "Post Alpha") || strings.Contains(p2, "Post Beta") {
			t.Fatal("unexpected page 2 articles")
		}
		pag2 := list2.FindOne(testkit.Query{Tag: "ul", Class: "pagination"})
		pag2Items := pag2.FindAll(testkit.Query{Tag: "li", Class: "page-item"})
		if !pag2Items[len(pag2Items)-1].HasClass("disabled") || !strings.Contains(pag2Items[len(pag2Items)-1].Text(), "Next") ||
			!strings.Contains(pag2.Text(), "First") || !strings.Contains(pag2.Text(), "Previous") {
			t.Fatal("unexpected page 2 pagination")
		}
		hasP1Link := false
		for _, a := range pag2.FindAll(testkit.Query{Tag: "a"}) {
			if a.Attr("href") == "/posts/" {
				hasP1Link = true
			}
		}
		if !hasP1Link {
			t.Fatal("page 2 missing /posts/ link")
		}
	})

	t.Run("ListCountSliceAndCollapsibleDOMStructure", func(t *testing.T) {
		notesHTML := testkit.ReadPublicFile(t, pub, "notes/index.html")
		testkit.AssertBalancedHTML(t, notesHTML, "notes/index.html")
		if _, err := os.Stat(filepath.Join(pub, "notes", "page", "2", "index.html")); !os.IsNotExist(err) {
			t.Fatal("count=1 list should not generate page 2")
		}

		listSec := testkit.ParseHTML(notesHTML).FindOne(testkit.Query{Tag: "section", ID: "list"})
		arts := listSec.FindAll(testkit.Query{Tag: "article"})
		if len(arts) != 1 || arts[0].ID() != "list-page-n2" ||
			!strings.Contains(arts[0].FindOne(testkit.Query{Tag: "h2", Class: "h4"}).Text(), "Note Two") ||
			strings.Contains(notesHTML, "Note One") {
			t.Fatal("unexpected count=1 notes article")
		}
		toggleBtn := arts[0].FindOne(testkit.Query{Tag: "button", Class: "collapse-toggle"})
		if toggleBtn == nil || toggleBtn.Attr("data-target") != "#list-page-n2 .collapse" ||
			toggleBtn.Attr("data-add-collapse") != "#list-page-n2 .collapse-toggle" {
			t.Fatal("unexpected collapsible list toggle button attributes")
		}
		collapseBody := arts[0].FindOne(testkit.Query{Tag: "div", Class: "collapse"})
		if collapseBody == nil || !strings.Contains(collapseBody.Text(), "Body two") {
			t.Fatal("missing collapsible body text")
		}
	})

	t.Run("SinglePage404AndTaxonomyTermLayoutIsolation", func(t *testing.T) {
		aboutHTML := testkit.ReadPublicFile(t, pub, "about/index.html")
		html404 := testkit.ReadPublicFile(t, pub, "404.html")
		tagHTML := testkit.ReadPublicFile(t, pub, "tags/go/index.html")

		testkit.AssertBalancedHTML(t, aboutHTML, "about/index.html")
		testkit.AssertBalancedHTML(t, html404, "404.html")
		testkit.AssertBalancedHTML(t, tagHTML, "tags/go/index.html")
		testkit.AssertNoBadArtifacts(t, aboutHTML, "about/index.html")
		testkit.AssertNoBadArtifacts(t, html404, "404.html")
		testkit.AssertNoBadArtifacts(t, tagHTML, "tags/go/index.html")

		aboutDOM := testkit.ParseHTML(aboutHTML)
		testkit.MustFindOne(t, aboutDOM, testkit.Query{Tag: "section", ID: "content"}, "about #content")
		testkit.MustFindOne(t, aboutDOM, testkit.Query{Tag: "section", ID: "list"}, "about #list")
		if !strings.Contains(aboutHTML, "ABOUT_SINGLE") || !strings.Contains(aboutHTML, "About body") ||
			!strings.Contains(aboutHTML, "NAV_BRAND") || strings.Contains(aboutHTML, "HOME_ONLY_HERO") ||
			strings.Contains(aboutHTML, "CUSTOM_404") {
			t.Fatal("unexpected about page isolation")
		}
		if !strings.Contains(html404, "CUSTOM_404") || !strings.Contains(html404, "NAV_BRAND") || strings.Contains(html404, "HOME_ONLY_HERO") {
			t.Fatal("unexpected 404 isolation")
		}
		if !strings.Contains(tagHTML, "NAV_BRAND") || strings.Contains(tagHTML, "HOME_ONLY_HERO") ||
			strings.Contains(tagHTML, "CUSTOM_404") ||
			!strings.Contains(tagHTML, "Post Alpha") || !strings.Contains(tagHTML, "Post Beta") ||
			strings.Contains(tagHTML, "Post Gamma") {
			t.Fatal("unexpected taxonomy term isolation or listed posts")
		}
	})

	t.Run("SearchIndexJSONSchemaAndHeadlessFiltering", func(t *testing.T) {
		var entries []struct {
			Title      string   `json:"title"`
			Permalink  string   `json:"permalink"`
			Contents   *string  `json:"contents"`
			Tags       []string `json:"tags"`
			Categories []string `json:"categories"`
		}
		raw := testkit.ReadPublicFile(t, pub, "index.json")
		if err := json.Unmarshal([]byte(raw), &entries); err != nil {
			t.Fatalf("unmarshal index.json: %v", err)
		}
		byTitle := make(map[string]int)
		for i, e := range entries {
			if e.Contents == nil || strings.TrimSpace(*e.Contents) == "" {
				t.Fatalf("index.json emitted null or empty contents entry: %+v", e)
			}
			if e.Title != "" {
				byTitle[e.Title] = i
			}
		}
		idx, ok := byTitle["Post Alpha"]
		if !ok {
			t.Fatal("Post Alpha missing from index.json")
		}
		alpha := entries[idx]
		if alpha.Permalink != "https://example.test/posts/p1/" ||
			!strings.Contains(*alpha.Contents, "Summary one") ||
			!slices.Equal(alpha.Tags, []string{"go"}) ||
			!slices.Equal(alpha.Categories, []string{"backend"}) {
			t.Fatalf("unexpected Post Alpha entry: %+v", alpha)
		}
		if _, hasHidden := byTitle["HIDDEN_BUNDLE"]; hasHidden {
			t.Fatal("HIDDEN_BUNDLE should be excluded from index.json")
		}
	})
}

func TestListFiltersNonHeadlessSpecialPages(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                      "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":                "+++\nheadless = true\n+++\n",
		"content/_index/list.md":                 "+++\nfragment = \"list\"\nweight = 10\nsection = \"articles\"\n+++\n",
		"content/articles/_index.md":             "+++\ntitle = \"Articles\"\n+++\n",
		"content/articles/real.md":               "+++\nfragment = \"content\"\ntitle = \"Real Article\"\n+++\nBody\n",
		"content/articles/_global/accidental.md": "+++\ntitle = \"Accidental Global\"\n+++\n",
		"content/articles/_index/accidental.md":  "+++\ntitle = \"Accidental Index\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	if !strings.Contains(html, "Real Article") {
		t.Fatalf("expected Real Article in list")
	}
	if strings.Contains(html, "Accidental Global") || strings.Contains(html, "Accidental Index") {
		t.Fatalf("list should filter out non-headless _global and _index pages")
	}
}

func TestPaginatorPage2StoreIsolation(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"content/_index.md":              "+++\ntitle = \"Blog\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":          "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\nscroll_to_top = true\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_index/body.md":         "+++\nfragment = \"content\"\nweight = 3\ntitle = \"FIRST_HEADING\"\n+++\n## Alpha\n\nBody\n\n## Beta\n\nMore\n",
		"content/_index/slot_hdr.md":     "+++\nfragment = \"header\"\nslot = \"body/after-content\"\nweight = 10\ntitle = \"SLOTTED_HDR\"\n+++\n",
		"content/_index/toc.md":          "+++\nfragment = \"toc\"\nweight = 5\ntitle = \"TOC\"\ncontent = \"body.md\"\n+++\n",
		"content/_index/editor/index.md": "+++\nfragment = \"editor\"\nweight = 8\ntitle = \"Ed\"\n+++\n",
		"content/_index/editor/schema.json": `{"type":"object"}`,
		"content/_index/editor/ui.json":     `{}`,
		"content/_index/contact.md":      "+++\nfragment = \"contact\"\nweight = 9\ntitle = \"CONTACT\"\n+++\n",
		"content/_index/list.md":         "+++\nfragment = \"list\"\nweight = 10\nsection = \"posts\"\ncollapsible = true\n+++\n",
		"content/posts/_index.md":        "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":            "+++\nfragment = \"content\"\ntitle = \"P1\"\ndate = \"2025-01-01\"\n+++\nBody 1\n",
		"content/posts/p2.md":            "+++\nfragment = \"content\"\ntitle = \"P2\"\ndate = \"2025-01-02\"\n+++\nBody 2\n",
		"content/posts/p3.md":            "+++\nfragment = \"content\"\ntitle = \"P3\"\ndate = \"2025-01-03\"\n+++\nBody 3\n",
	}
	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 1\n"))
	p1 := testkit.ReadPublicFile(t, pub, "index.html")
	p2 := testkit.ReadPublicFile(t, pub, "page/2/index.html")
	for label, html := range map[string]string{"page/1": p1, "page/2": p2} {
		testkit.AssertBalancedHTML(t, html, label)
		testkit.AssertNoBadArtifacts(t, html, label)
		dom := testkit.ParseHTML(html)
		testkit.AssertUniqueIDs(t, dom, label)

		if got := len(dom.FindAll(testkit.Query{Class: "scroll-to-top"})); got != 1 {
			t.Errorf("%s expected 1 .scroll-to-top (scroll_to_top_rendered leaked?), got %d", label, got)
		}
		nav := testkit.MustFindOne(t, dom, testkit.Query{Tag: "nav", ID: "nav"}, label+" nav#nav")
		if !strings.Contains(nav.Attr("style"), "top: 0;") {
			t.Errorf("%s sticky nav shifted down (sticky_nav_count leaked?): style=%q", label, nav.Attr("style"))
		}
		testkit.MustFindOne(t, nav, testkit.Query{Tag: "div", ID: "navbarCollapse"}, label+" #navbarCollapse")
		// First titled fragment must keep <h1> on every paginator page (page_has_h1 reset).
		bodySec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "body"}, label+" #body")
		if h1 := testkit.MustFindOne(t, bodySec, testkit.Query{Tag: "h1"}, label+" #body h1"); strings.TrimSpace(h1.Text()) != "FIRST_HEADING" {
			t.Errorf("%s #body h1 = %q, want FIRST_HEADING", label, strings.TrimSpace(h1.Text()))
		}
		// Slotted fragment must keep its first-instance ID (rendered_fragment_ids reset).
		testkit.MustFindOne(t, bodySec, testkit.Query{Tag: "section", ID: "slot_hdr"}, label+" #slot_hdr")
		if dom.FindOne(testkit.Query{Tag: "section", ID: "slot_hdr-2"}) != nil {
			t.Errorf("%s unexpected #slot_hdr-2 (rendered_fragment_ids leaked across paginator pages)", label)
		}
		// TOC must keep first-instance #TableOfContents (toc_instance_count reset).
		tocSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "toc"}, label+" #toc")
		testkit.MustFindOne(t, tocSec, testkit.Query{Tag: "nav", ID: "TableOfContents"}, label+" nav#TableOfContents")
		// Editor must emit #syna-react-root once and keep default root idPrefix (editor_rendered_count reset).
		if got := len(dom.FindAll(testkit.Query{Tag: "div", ID: "syna-react-root"})); got != 1 {
			t.Errorf("%s expected 1 #syna-react-root, got %d", label, got)
		}
		if strings.Contains(html, `idPrefix: "editor-editor"`) {
			t.Errorf("%s editor emitted idPrefix (editor_rendered_count leaked across paginator pages)", label)
		}
		// Contact form must keep its clean first-instance form ID.
		contactSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "contact"}, label+" #contact")
		testkit.MustFindOne(t, contactSec, testkit.Query{Tag: "form", ID: "contact-form-contact"}, label+" contact form")
	}
}

func TestNonHeadlessSpecialBundleWarns(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		path      string
		wantRel   string
	}{
		{
			name:    "section_index_bundle",
			path:    "content/docs/hosted/_index/index.md",
			wantRel: "/docs/hosted/_index/",
		},
		{
			name:    "root_global_bundle",
			path:    "content/_global/index.md",
			wantRel: "/_global/",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			siteDir := testkit.NewSiteDir(t)
			files := map[string]string{
				"hugo.toml":               testkit.BaseConfig("", ""),
				"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
				"content/docs/_index.md":  "+++\ntitle = \"Docs\"\n+++\n",
				tc.path:                   "+++\ntitle = \"Forgot Headless\"\n+++\n",
			}
			testkit.WriteSiteFiles(t, siteDir, files, nil)

			out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{
				ExpectedWarnings: []*regexp.Regexp{regexp.MustCompile(`without 'headless = true'`)},
				ExtraEnv:         map[string]string{"PATH": ""},
			})
			if err != nil {
				t.Fatalf("expected build to succeed with warning, got: %v\n%s", err, out)
			}
			for _, want := range []string{"WARN", "syna-non-headless-bundle", tc.wantRel, "headless = true"} {
				if !strings.Contains(out, want) {
					t.Fatalf("expected warning output containing %q, got:\n%s", want, out)
				}
			}

			// Suppressible via ignoreLogs
			ignoreDir := testkit.NewSiteDir(t)
			ignoreFiles := make(map[string]string, len(files))
			for k, v := range files {
				ignoreFiles[k] = v
			}
			ignoreFiles["hugo.toml"] = "ignoreLogs = [\"syna-non-headless-bundle\"]\n" + testkit.BaseConfig("", "")
			testkit.WriteSiteFiles(t, ignoreDir, ignoreFiles, nil)
			if _, _, err := testkit.RunHugoOpts(ignoreDir, testkit.RunOptions{
				ExtraEnv: map[string]string{"PATH": ""},
			}); err != nil {
				t.Fatalf("expected ignoreLogs to suppress syna-non-headless-bundle warning, got: %v", err)
			}
		})
	}
}

func TestIndexJSONAutoSectionDoesNotInheritHomeFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/body.md":            "+++\nfragment = \"content\"\nweight = 10\ntitle = \"HomeBody\"\n+++\nHOME_ONLY_TEXT\n",
		"content/blog/post.md":              "+++\ntitle = \"Post\"\ndate = \"2025-01-01\"\n+++\nPost body\n",
		"content/guides/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/guides/_index/intro.md":    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"GuidesIntro\"\n+++\nGUIDES_ONLY_TEXT\n",
		"content/guides/p1.md":              "+++\ntitle = \"Guide One\"\ndate = \"2025-01-02\"\n+++\nGuide body\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	raw, err := os.ReadFile(filepath.Join(pub, "index.json"))
	if err != nil {
		t.Fatalf("read index.json: %v", err)
	}
	var entries []struct {
		Permalink string `json:"permalink"`
		Contents  string `json:"contents"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("unmarshal index.json: %v", err)
	}
	byURL := make(map[string]string, len(entries))
	for _, e := range entries {
		byURL[e.Permalink] = e.Contents
	}
	if !strings.Contains(byURL["https://example.test/"], "HOME_ONLY_TEXT") {
		t.Fatalf("expected home index.json entry to contain HOME_ONLY_TEXT, got %q", byURL["https://example.test/"])
	}
	if blogContents, ok := byURL["https://example.test/blog/"]; ok && strings.Contains(blogContents, "HOME_ONLY_TEXT") {
		t.Fatalf("auto-section /blog/ inherited HOME_ONLY_TEXT from homepage: %q", blogContents)
	}
	guidesContents, ok := byURL["https://example.test/guides/"]
	if !ok {
		t.Fatalf("missing /guides/ entry in index.json: %v", byURL)
	}
	if !strings.Contains(guidesContents, "GUIDES_ONLY_TEXT") || strings.Contains(guidesContents, "HOME_ONLY_TEXT") {
		t.Fatalf("unexpected /guides/ index.json contents: %q", guidesContents)
	}
}

func TestPaginatedBackgroundRelpathAndCounterResets(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":        "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/blog/_index/nav.md":    "+++\nfragment = \"nav\"\nweight = 1\nsticky = true\n[asset]\n  text = \"Blog\"\n+++\n",
		"content/blog/_index/hero.md":   "+++\nfragment = \"hero\"\nweight = 5\ntitle = \"Blog\"\n[background_asset]\n  image = \"hero-bg.png\"\n+++\n",
		"content/blog/_index/list.md":   "+++\nfragment = \"list\"\nweight = 10\ncount = 0\n[background_asset]\n  image = \"list-bg.png\"\n+++\n",
		"content/blog/_index/footer.md": "+++\nfragment = \"footer\"\nweight = 90\n+++\n",
		"content/blog/p1.md":            "+++\ntitle = \"P1\"\ndate = \"2025-01-01\"\n+++\nBody 1\n",
		"content/blog/p2.md":            "+++\ntitle = \"P2\"\ndate = \"2025-01-02\"\n+++\nBody 2\n",
		"content/blog/p3.md":            "+++\ntitle = \"P3\"\ndate = \"2025-01-03\"\n+++\nBody 3\n",
	}, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 2\n"),
		testkit.WithBinaryFiles(map[string][]byte{
			"static/images/hero-bg.png": testkit.PNG1x1,
			"static/images/list-bg.png": testkit.PNG1x1,
		}))

	p1 := testkit.ReadPublicFile(t, pub, "blog/index.html")
	p2 := testkit.ReadPublicFile(t, pub, "blog/page/2/index.html")
	testkit.AssertBalancedHTML(t, p1, "blog/index.html")
	testkit.AssertBalancedHTML(t, p2, "blog/page/2/index.html")

	bgURLRe := regexp.MustCompile(`background-image:\s*url\(([^)]+)\)`)
	extractBgURL := func(label string, container *testkit.HTMLNode) string {
		t.Helper()
		for _, el := range container.FindAll(testkit.Query{HasAttrs: []string{"style"}}) {
			if m := bgURLRe.FindStringSubmatch(stdhtml.UnescapeString(el.Attr("style"))); len(m) == 2 {
				return strings.Trim(m[1], `"'`)
			}
		}
		t.Fatalf("%s missing background-image style", label)
		return ""
	}

	dom1 := testkit.ParseHTML(p1)
	if got := extractBgURL("p1 #hero", testkit.MustFindOne(t, dom1, testkit.Query{Tag: "header", ID: "hero"}, "p1 #hero")); got != "../images/hero-bg.png" {
		t.Fatalf("p1 hero background-image = %q, want ../images/hero-bg.png", got)
	}
	if got := extractBgURL("p1 #list", testkit.MustFindOne(t, dom1, testkit.Query{Tag: "section", ID: "list"}, "p1 #list")); got != "../images/list-bg.png" {
		t.Fatalf("p1 list background-image = %q, want ../images/list-bg.png", got)
	}

	dom2 := testkit.ParseHTML(p2)
	if got := extractBgURL("p2 #hero", testkit.MustFindOne(t, dom2, testkit.Query{Tag: "header", ID: "hero"}, "p2 #hero")); got != "../../../images/hero-bg.png" {
		t.Fatalf("p2 hero background-image = %q, want ../../../images/hero-bg.png", got)
	}
	if got := extractBgURL("p2 #list", testkit.MustFindOne(t, dom2, testkit.Query{Tag: "section", ID: "list"}, "p2 #list")); got != "../../../images/list-bg.png" {
		t.Fatalf("p2 list background-image = %q, want ../../../images/list-bg.png", got)
	}
	// Per-render counters must reset on page 2 (scroll-to-top, sticky nav)
	if len(dom2.FindAll(testkit.Query{Class: "scroll-to-top"})) != 1 {
		t.Fatalf("expected 1 .scroll-to-top on page 2, got %d", len(dom2.FindAll(testkit.Query{Class: "scroll-to-top"})))
	}
	nav2 := testkit.MustFindOne(t, dom2, testkit.Query{Tag: "nav"}, "p2 nav")
	if nav2.Attr("data-sticky-nav") != "true" || !strings.Contains(nav2.Attr("style"), "top: 0;") {
		t.Fatalf("expected sticky nav counter reset cleanly on page 2, got %+v", nav2.Attrs)
	}
}

func TestIndexJSONMultiContentSelfFragmentAndSubsectionLeaves(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/docs/_index.md":            "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/_index/index.md":      "+++\nheadless = true\nfragment = \"content\"\nweight = 5\ntitle = \"DOCS_SELF\"\n+++\nSELF_BODY_TEXT\n",
		"content/docs/_index/part2.md":      "+++\nfragment = \"content\"\nweight = 20\ntitle = \"PART_TWO\"\n+++\nPART_TWO_TEXT\n",
		"content/docs/_index/list.md":       "+++\nfragment = \"list\"\nweight = 30\nsubsection_leaves = true\ncollapsible = false\ncount = 20\n+++\n",
		"content/docs/sub/_index.md":        "+++\ntitle = \"Sub\"\n+++\n",
		"content/docs/sub/leaf.md":          "+++\ntitle = \"SUB_LEAF\"\n+++\nLeaf\n",
		"content/docs/sub/deep/_index.md":   "+++\ntitle = \"DEEP_GRANDCHILD_SECTION\"\n+++\n",
		"content/docs/sub/deep/deeper.md":   "+++\ntitle = \"TOO_DEEP\"\n+++\nDeep\n",
		"content/navsec/_index.md":          "+++\ntitle = \"NavSec\"\n+++\n",
		"content/navsec/_global/index.md":   "+++\nheadless = true\n+++\n",
		"content/navsec/_global/snav.md":    "+++\nfragment = \"section_nav\"\nweight = 10\nsort = \"date\"\nsort_order = \"asc\"\n+++\n",
		"content/navsec/utc_late.md":        "+++\ntitle = \"LATE_UTC\"\ndate = \"2025-05-01T12:00:00Z\"\n+++\n",
		"content/navsec/plus_early.md":      "+++\ntitle = \"EARLY_PLUS\"\ndate = \"2025-05-01T13:00:00+02:00\"\n+++\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	raw, err := os.ReadFile(filepath.Join(pub, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var entries []struct {
		Permalink string `json:"permalink"`
		Contents  string `json:"contents"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range entries {
		if e.Permalink == "https://example.test/docs/" {
			found = true
			if !strings.Contains(e.Contents, "SELF_BODY_TEXT") || !strings.Contains(e.Contents, "PART_TWO_TEXT") {
				t.Fatalf("expected index.json /docs/ to join self and part2 content, got %q", e.Contents)
			}
		}
	}
	if !found {
		t.Fatal("missing /docs/ entry in index.json")
	}

	docsHTML := testkit.ReadPublicFile(t, pub, "docs/index.html")
	if !strings.Contains(docsHTML, "SUB_LEAF") {
		t.Fatal("expected subsection_leaves to include child section leaf page")
	}
	if strings.Contains(docsHTML, "DEEP_GRANDCHILD_SECTION") || strings.Contains(docsHTML, "TOO_DEEP") {
		t.Fatal("expected subsection_leaves to exclude grandchild section and its leaves")
	}

	// 13:00+02:00 == 11:00Z < 12:00Z, so EARLY_PLUS must precede LATE_UTC in section_nav.
	earlyDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "navsec/plus_early/index.html"))
	earlyNav := testkit.MustFindOne(t, earlyDOM, testkit.Query{Tag: "section", ID: "snav"}, "plus_early #snav")
	earlyNext := testkit.MustFindOne(t, earlyNav, testkit.Query{Tag: "a", Class: "section-nav-next"}, "plus_early next link")
	if earlyNext.Attr("rel") != "next" || !strings.Contains(earlyNext.Text(), "LATE_UTC") {
		t.Fatalf("expected plus_early next link to LATE_UTC, got attrs=%+v text=%q", earlyNext.Attrs, earlyNext.Text())
	}
	if earlyNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-prev"}) != nil {
		t.Fatal("expected plus_early to have no prev link")
	}

	lateDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "navsec/utc_late/index.html"))
	lateNav := testkit.MustFindOne(t, lateDOM, testkit.Query{Tag: "section", ID: "snav"}, "utc_late #snav")
	latePrev := testkit.MustFindOne(t, lateNav, testkit.Query{Tag: "a", Class: "section-nav-prev"}, "utc_late prev link")
	if latePrev.Attr("rel") != "prev" || !strings.Contains(latePrev.Text(), "EARLY_PLUS") {
		t.Fatalf("expected utc_late prev link to EARLY_PLUS, got attrs=%+v text=%q", latePrev.Attrs, latePrev.Text())
	}
	if lateNav.FindOne(testkit.Query{Tag: "a", Class: "section-nav-next"}) != nil {
		t.Fatal("expected utc_late to have no next link")
	}
}
