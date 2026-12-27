package architecture

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
		titleRow := arts[0].FindOne(testkit.Query{Tag: "div", Class: "article-title"})
		if titleRow == nil || titleRow.Attr("data-toggle") != "collapse" ||
			titleRow.Attr("data-target") != "#list-page-n2 .collapse" ||
			titleRow.Attr("data-add-collapse") != "#list-page-n2 .article-title" {
			t.Fatal("unexpected collapsible list title attributes")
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
				AllowWarnings: true,
				ExtraEnv:      map[string]string{"PATH": ""},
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
