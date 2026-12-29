package architecture

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestTaxonomiesAndTermPages(t *testing.T) {
	t.Parallel()

	cfg := fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"Taxonomy Test\"\n"+
			"theme = %q\n"+
			"locale = \"en-us\"\n"+
			"defaultContentLanguage = \"en\"\n"+
			"disableKinds = [\"rss\"]\n"+
			"[pagination]\n  pagerSize = 2\n"+
			"[taxonomies]\n  category = \"categories\"\n  tag = \"tags\"\n  series = \"series\"\n",
		filepath.Base(testkit.RepoRoot()),
	)

	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                  cfg,
		"content/_global/index.md":   "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":     "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"NAV\"\n+++\n",
		"content/_index.md":          "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":     "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HOME_ONLY\"\n+++\n",
		"content/blog/_index.md":     "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/a/index.md":    "+++\ntitle = \"Alpha Post\"\ndate = \"2026-01-01\"\ncategories = [\"Guides\"]\ntags = [\"zeta\", \"alpha\"]\nseries = [\"Intro\"]\n+++\n",
		"content/blog/a/content.md":  "+++\nfragment = \"content\"\nweight = 10\n+++\nAlpha summary\n",
		"content/blog/b/index.md":    "+++\ntitle = \"Beta Post\"\ndate = \"2026-01-02\"\ncategories = [\"Guides\"]\ntags = [\"alpha\"]\n+++\n",
		"content/blog/b/content.md":  "+++\nfragment = \"content\"\nweight = 10\n+++\nBeta summary\n",
		"content/blog/c/index.md":    "+++\ntitle = \"Gamma Post\"\ndate = \"2026-01-03\"\ntags = [\"alpha\"]\n+++\n",
		"content/blog/c/content.md":  "+++\nfragment = \"content\"\nweight = 10\n+++\nGamma summary\n",
		// Custom _global and _index overrides for tags taxonomy
		"content/tags/_global/index.md":  "+++\nheadless = true\n+++\n",
		"content/tags/_global/banner.md": "+++\nfragment = \"content\"\nweight = 5\ntitle = \"TAGS_GLOBAL_BANNER\"\n+++\n",
		"content/tags/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/tags/_index/header.md":  "+++\nfragment = \"header\"\nweight = 20\ntitle = \"CUSTOM_TAGS_HEADER\"\n+++\n",
		"content/tags/_index/list.md":    "+++\nfragment = \"list\"\nweight = 30\nsummary = false\n+++\n",
	})

	// Helper to collect term link href + badge count pairs from a taxonomy index #list section.
	collectTermCounts := func(dom *testkit.HTMLNode, label string) []string {
		t.Helper()
		listSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "list"}, label+" #list")
		var out []string
		for _, art := range listSec.FindAll(testkit.Query{Tag: "article"}) {
			a := testkit.MustFindOne(t, art, testkit.Query{Tag: "a"}, label+" term link")
			badge := testkit.MustFindOne(t, art, testkit.Query{Tag: "span", Class: "badge"}, label+" term badge")
			out = append(out, a.Attr("href")+"="+strings.TrimSpace(badge.Text()))
		}
		return out
	}

	// 1. /categories/ taxonomy index: <h1> title, alphabetical terms, count badges
	catIdxHTML := testkit.ReadPublicFile(t, pub, "categories/index.html")
	testkit.AssertBalancedHTML(t, catIdxHTML, "categories/index.html")
	testkit.AssertNoBadArtifacts(t, catIdxHTML, "categories/index.html")
	catDOM := testkit.ParseHTML(catIdxHTML)
	if h1 := testkit.MustFindOne(t, catDOM, testkit.Query{Tag: "h1"}, "categories h1"); strings.TrimSpace(h1.Text()) != "Categories" {
		t.Fatalf("categories/index.html h1 = %q, want Categories", strings.TrimSpace(h1.Text()))
	}
	if got := collectTermCounts(catDOM, "categories"); !slices.Equal(got, []string{"/categories/guides/=2"}) {
		t.Fatalf("categories/index.html term counts = %v, want [/categories/guides/=2]", got)
	}

	// 2. /tags/ taxonomy index: custom _global + _index overrides, alphabetical terms, count badges
	tagsIdxHTML := testkit.ReadPublicFile(t, pub, "tags/index.html")
	testkit.AssertBalancedHTML(t, tagsIdxHTML, "tags/index.html")
	testkit.AssertNoBadArtifacts(t, tagsIdxHTML, "tags/index.html")
	if !strings.Contains(tagsIdxHTML, "TAGS_GLOBAL_BANNER") || !strings.Contains(tagsIdxHTML, "CUSTOM_TAGS_HEADER") {
		t.Fatalf("tags/index.html missing custom _global or _index overrides")
	}
	tagsDOM := testkit.ParseHTML(tagsIdxHTML)
	if got := collectTermCounts(tagsDOM, "tags"); !slices.Equal(got, []string{"/tags/alpha/=3", "/tags/zeta/=1"}) {
		t.Fatalf("tags/index.html term counts = %v, want [/tags/alpha/=3 /tags/zeta/=1]", got)
	}

	// 3. /tags/alpha/ term page: inherits tags/_global banner, lists 3 posts paginated (2 on p1, 1 on p2)
	alphaP1 := testkit.ReadPublicFile(t, pub, "tags/alpha/index.html")
	alphaP2 := testkit.ReadPublicFile(t, pub, "tags/alpha/page/2/index.html")
	testkit.AssertBalancedHTML(t, alphaP1, "tags/alpha/index.html")
	testkit.AssertBalancedHTML(t, alphaP2, "tags/alpha/page/2/index.html")
	if !strings.Contains(alphaP1, "TAGS_GLOBAL_BANNER") || strings.Contains(alphaP1, "CUSTOM_TAGS_HEADER") || strings.Contains(alphaP1, "HOME_ONLY") {
		t.Fatalf("tags/alpha/index.html unexpected _global/_index isolation")
	}
	if !strings.Contains(alphaP1, "Gamma Post") || !strings.Contains(alphaP1, "Beta Post") || strings.Contains(alphaP1, "Alpha Post") {
		t.Fatalf("tags/alpha/index.html page 1 unexpected posts")
	}
	if !strings.Contains(alphaP2, "Alpha Post") || strings.Contains(alphaP2, "Gamma Post") || strings.Contains(alphaP2, "Beta Post") {
		t.Fatalf("tags/alpha/page/2/index.html unexpected posts (must contain only Alpha Post)")
	}

	// 4. Custom taxonomy /series/ and /series/intro/
	seriesIdxHTML := testkit.ReadPublicFile(t, pub, "series/index.html")
	testkit.AssertBalancedHTML(t, seriesIdxHTML, "series/index.html")
	if got := collectTermCounts(testkit.ParseHTML(seriesIdxHTML), "series"); !slices.Equal(got, []string{"/series/intro/=1"}) {
		t.Fatalf("series/index.html term counts = %v, want [/series/intro/=1]", got)
	}
	seriesHTML := testkit.ReadPublicFile(t, pub, "series/intro/index.html")
	testkit.AssertBalancedHTML(t, seriesHTML, "series/intro/index.html")
	if !strings.Contains(seriesHTML, "Alpha Post") || strings.Contains(seriesHTML, "Beta Post") {
		t.Fatalf("series/intro/index.html unexpected posts")
	}

	// 5. Clickable category badge links on BOTH single blog page and blog list page when taxonomy is enabled
	for _, relPath := range []string{"blog/a/index.html", "blog/index.html"} {
		pageHTML := testkit.ReadPublicFile(t, pub, relPath)
		catBadge := testkit.MustFindOne(t, testkit.ParseHTML(pageHTML), testkit.Query{Tag: "div", Class: "categories"}, relPath+" .categories")
		catLink := testkit.MustFindOne(t, catBadge, testkit.Query{Tag: "a"}, relPath+" .categories a")
		if catLink.Attr("href") != "/categories/guides/" || strings.TrimSpace(catLink.Text()) != "Guides" {
			t.Fatalf("%s expected clickable category badge linking to /categories/guides/, got %+v", relPath, catLink.Attrs)
		}
	}
}

func TestCategoryBadgesStayNonLinksWhenTaxonomyDisabled(t *testing.T) {
	t.Parallel()

	cfg := fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"No Taxonomy Test\"\n"+
			"theme = %q\n"+
			"disableKinds = [\"rss\", \"taxonomy\", \"term\"]\n",
		filepath.Base(testkit.RepoRoot()),
	)

	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                 cfg,
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":    "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/a/index.md":   "+++\ntitle = \"Alpha Post\"\ncategories = [\"Guides\"]\n+++\n",
		"content/blog/a/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nBody\n",
	})

	for _, relPath := range []string{"blog/a/index.html", "blog/index.html"} {
		pageHTML := testkit.ReadPublicFile(t, pub, relPath)
		dom := testkit.ParseHTML(pageHTML)
		div := testkit.MustFindOne(t, dom, testkit.Query{Tag: "div", Class: "categories"}, relPath+" .categories")
		if strings.TrimSpace(div.Text()) != "Guides" {
			t.Fatalf("%s expected <div class=\"categories ...\">Guides</div>, got %q", relPath, strings.TrimSpace(div.Text()))
		}
		if div.FindOne(testkit.Query{Tag: "a"}) != nil {
			t.Fatalf("%s expected category badge not to contain an <a> when taxonomy/term is disabled", relPath)
		}
	}
}

func TestDisableKindsTaxonomyRequiresTermToSuppressTermPages(t *testing.T) {
	t.Parallel()

	baseFiles := func(disableKinds string) map[string]string {
		cfg := fmt.Sprintf(
			"baseURL = \"https://example.test/\"\n"+
				"title = \"DisableKinds Taxonomy Test\"\n"+
				"theme = %q\n"+
				"disableKinds = %s\n",
			filepath.Base(testkit.RepoRoot()),
			disableKinds,
		)
		return map[string]string{
			"hugo.toml":                 cfg,
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/blog/_index.md":    "+++\ntitle = \"Blog\"\n+++\n",
			"content/blog/a/index.md":   "+++\ntitle = \"Alpha Post\"\ncategories = [\"Guides\"]\n+++\n",
			"content/blog/a/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nBody\n",
		}
	}

	t.Run("taxonomy only still generates term pages", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, baseFiles(`["rss", "taxonomy"]`))

		if _, err := os.Stat(filepath.Join(pub, "categories", "index.html")); !os.IsNotExist(err) {
			t.Fatalf("categories/index.html should not exist when taxonomy kind is disabled (err=%v)", err)
		}
		if _, err := os.Stat(filepath.Join(pub, "categories", "guides", "index.html")); err != nil {
			t.Fatalf("categories/guides/index.html should still exist when only taxonomy (not term) is disabled: %v", err)
		}

		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/a/index.html"))
		catBadge := dom.FindOne(testkit.Query{Tag: "div", Class: "categories"})
		if catBadge == nil {
			t.Fatal("missing .categories badge")
		}
		catLink := catBadge.FindOne(testkit.Query{Tag: "a"})
		if catLink == nil || catLink.Attr("href") != "/categories/guides/" {
			t.Fatalf("expected .categories a[href=\"/categories/guides/\"], got %v", catLink)
		}
	})

	t.Run("taxonomy and term disables both", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, baseFiles(`["rss", "taxonomy", "term"]`))

		if _, err := os.Stat(filepath.Join(pub, "categories", "index.html")); !os.IsNotExist(err) {
			t.Fatalf("categories/index.html should not exist when taxonomy and term are disabled (err=%v)", err)
		}
		if _, err := os.Stat(filepath.Join(pub, "categories", "guides", "index.html")); !os.IsNotExist(err) {
			t.Fatalf("categories/guides/index.html should not exist when taxonomy and term are disabled (err=%v)", err)
		}

		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/a/index.html"))
		catBadge := dom.FindOne(testkit.Query{Tag: "div", Class: "categories"})
		if catBadge == nil || strings.TrimSpace(catBadge.Text()) != "Guides" {
			t.Fatalf("expected .categories text Guides, got %v", catBadge)
		}
		if catBadge.FindOne(testkit.Query{Tag: "a"}) != nil {
			t.Fatal("expected category badge not to contain an <a> when taxonomy and term are disabled")
		}
	})
}

func TestMultilingualTaxonomies(t *testing.T) {
	t.Parallel()

	cfg := fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"ML Taxonomy\"\n"+
			"theme = %q\n"+
			"defaultContentLanguage = \"en\"\n"+
			"disableKinds = [\"rss\"]\n"+
			"[languages]\n"+
			"  [languages.en]\n    contentDir = \"content/en\"\n    weight = 1\n"+
			"  [languages.de]\n    contentDir = \"content/de\"\n    weight = 2\n",
		filepath.Base(testkit.RepoRoot()),
	)

	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                 cfg,
		"content/en/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/en/_global/nav.md":   "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"BRAND\"\n+++\n",
		"content/en/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/de/_index.md":        "+++\ntitle = \"Start\"\n+++\n",
		"content/en/blog/_index.md":   "+++\ntitle = \"Blog\"\n+++\n",
		"content/de/blog/_index.md":   "+++\ntitle = \"Blog DE\"\n+++\n",
		"content/en/blog/p1/index.md": "+++\ntitle = \"EN Post\"\ntags = [\"hugo\"]\n+++\n",
		"content/de/blog/p1/index.md": "+++\ntitle = \"DE Beitrag\"\ntags = [\"hugo\"]\n+++\n",
	})

	enTag := testkit.ReadPublicFile(t, pub, "tags/hugo/index.html")
	deTag := testkit.ReadPublicFile(t, pub, "de/tags/hugo/index.html")
	testkit.AssertBalancedHTML(t, enTag, "tags/hugo/index.html")
	testkit.AssertBalancedHTML(t, deTag, "de/tags/hugo/index.html")
	if !strings.Contains(enTag, "EN Post") || strings.Contains(enTag, "DE Beitrag") {
		t.Fatalf("en tags/hugo/index.html unexpected content")
	}
	if !strings.Contains(deTag, "DE Beitrag") || strings.Contains(deTag, "EN Post") || !strings.Contains(deTag, "BRAND") {
		t.Fatalf("de/tags/hugo/index.html unexpected content")
	}
	deTagsIdx := testkit.ReadPublicFile(t, pub, "de/tags/index.html")
	testkit.AssertBalancedHTML(t, deTagsIdx, "de/tags/index.html")
	deTagsDOM := testkit.ParseHTML(deTagsIdx)
	deList := testkit.MustFindOne(t, deTagsDOM, testkit.Query{Tag: "section", ID: "list"}, "de/tags #list")
	deArt := testkit.MustFindOne(t, deList, testkit.Query{Tag: "article"}, "de/tags term article")
	if a := testkit.MustFindOne(t, deArt, testkit.Query{Tag: "a"}, "de/tags term link"); a.Attr("href") != "/de/tags/hugo/" {
		t.Fatalf("de/tags/index.html term href = %q, want /de/tags/hugo/", a.Attr("href"))
	}
	if b := testkit.MustFindOne(t, deArt, testkit.Query{Tag: "span", Class: "badge"}, "de/tags count badge"); strings.TrimSpace(b.Text()) != "1" {
		t.Fatalf("de/tags/index.html term count badge = %q, want 1", strings.TrimSpace(b.Text()))
	}
}
