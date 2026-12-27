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

	// 1. /categories/ taxonomy index: <h1> title, alphabetical terms, count badges
	catIdxHTML := testkit.ReadPublicFile(t, pub, "categories/index.html")
	testkit.AssertBalancedHTML(t, catIdxHTML, "categories/index.html")
	catDOM := testkit.ParseHTML(catIdxHTML)
	if h1 := catDOM.FindOne(testkit.Query{Tag: "h1"}); h1 == nil || strings.TrimSpace(h1.Text()) != "Categories" {
		t.Fatalf("categories/index.html h1 = %v, want Categories", h1)
	}
	if !strings.Contains(catIdxHTML, "/categories/guides/") || !strings.Contains(catIdxHTML, ">2</span>") {
		t.Fatalf("categories/index.html missing Guides term link or count badge 2")
	}

	// 2. /tags/ taxonomy index: custom _global + _index overrides, alphabetical terms, count badges
	tagsIdxHTML := testkit.ReadPublicFile(t, pub, "tags/index.html")
	testkit.AssertBalancedHTML(t, tagsIdxHTML, "tags/index.html")
	if !strings.Contains(tagsIdxHTML, "TAGS_GLOBAL_BANNER") || !strings.Contains(tagsIdxHTML, "CUSTOM_TAGS_HEADER") {
		t.Fatalf("tags/index.html missing custom _global or _index overrides")
	}
	tagsDOM := testkit.ParseHTML(tagsIdxHTML)
	var tagHrefs []string
	for _, a := range tagsDOM.FindOne(testkit.Query{Tag: "section", ID: "list"}).FindAll(testkit.Query{Tag: "a"}) {
		tagHrefs = append(tagHrefs, a.Attr("href"))
	}
	if !slices.Equal(tagHrefs, []string{"/tags/alpha/", "/tags/zeta/"}) {
		t.Fatalf("tags/index.html term order = %v, want [/tags/alpha/ /tags/zeta/]", tagHrefs)
	}
	if !strings.Contains(tagsIdxHTML, ">3</span>") || !strings.Contains(tagsIdxHTML, ">1</span>") {
		t.Fatalf("tags/index.html missing expected term count badges")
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
	if !strings.Contains(alphaP2, "Alpha Post") {
		t.Fatalf("tags/alpha/page/2/index.html missing Alpha Post")
	}

	// 4. Custom taxonomy /series/ and /series/intro/
	seriesHTML := testkit.ReadPublicFile(t, pub, "series/intro/index.html")
	testkit.AssertBalancedHTML(t, seriesHTML, "series/intro/index.html")
	if !strings.Contains(seriesHTML, "Alpha Post") || strings.Contains(seriesHTML, "Beta Post") {
		t.Fatalf("series/intro/index.html unexpected posts")
	}

	// 5. Clickable category badge links on blog page and list when taxonomy is enabled
	blogPostHTML := testkit.ReadPublicFile(t, pub, "blog/a/index.html")
	catBadge := testkit.ParseHTML(blogPostHTML).FindOne(testkit.Query{Tag: "div", Class: "categories"})
	if catBadge == nil {
		t.Fatal("missing .categories badge")
	}
	catLink := catBadge.FindOne(testkit.Query{Tag: "a"})
	if catLink == nil || catLink.Attr("href") != "/categories/guides/" || strings.TrimSpace(catLink.Text()) != "Guides" {
		t.Fatalf("expected clickable category badge linking to /categories/guides/, got %v", catLink)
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

	blogPostHTML := testkit.ReadPublicFile(t, pub, "blog/a/index.html")
	dom := testkit.ParseHTML(blogPostHTML)
	div := dom.FindOne(testkit.Query{Tag: "div", Class: "categories"})
	if div == nil || strings.TrimSpace(div.Text()) != "Guides" {
		t.Fatalf("expected <div class=\"categories ...\">Guides</div>, got %v", div)
	}
	if div.FindOne(testkit.Query{Tag: "a"}) != nil {
		t.Fatal("expected category badge not to contain an <a> when taxonomy/term is disabled")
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
	if !strings.Contains(enTag, "EN Post") || strings.Contains(enTag, "DE Beitrag") {
		t.Fatalf("en tags/hugo/index.html unexpected content")
	}
	if !strings.Contains(deTag, "DE Beitrag") || strings.Contains(deTag, "EN Post") || !strings.Contains(deTag, "BRAND") {
		t.Fatalf("de/tags/hugo/index.html unexpected content")
	}
	if _, err := os.Stat(filepath.Join(pub, "de", "tags", "index.html")); err != nil {
		t.Fatalf("missing de/tags/index.html: %v", err)
	}
}
