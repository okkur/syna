package architecture

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestGlobalSectionLocalPrecedenceOverrideAndWeightOrder(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/_global/header_banner.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ROOT_GLOBAL_BANNER\"\n+++\n",
		"content/_global/shared_footer.md": "+++\nfragment = \"content\"\nweight = 90\ntitle = \"ROOT_GLOBAL_FOOTER\"\n+++\n",
		"content/_global/override_me.md":   "+++\nfragment = \"content\"\nweight = 30\ntitle = \"SHOULD_BE_HIDDEN\"\n+++\n",
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":           "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"HOME_HERO\"\n+++\n",
		"content/docs/_global/index.md":    "+++\nheadless = true\n+++\n",
		"content/docs/_global/header_banner.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DOCS_GLOBAL_BANNER\"\n+++\n",
		"content/docs/_global/override_me.md":   "+++\nfragment = \"content\"\nweight = 30\nhide = true\n+++\n",
		"content/docs/_index.md":                "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/docs/_index/intro.md":          "+++\nfragment = \"content\"\nweight = 25\ntitle = \"DOCS_INTRO\"\n+++\n",
		"content/docs/guide/index.md":           "+++\ntitle = \"Guide\"\n+++\n",
		"content/docs/guide/header_banner/index.md": "+++\nfragment = \"content\"\nweight = 15\ntitle = \"LOCAL_BUNDLE_BANNER\"\n" +
			"[asset]\n  image = \"local.png\"\n+++\n",
		"content/docs/guide/early_banner.md": "+++\nfragment = \"content\"\nweight = 12\ntitle = \"GUIDE_EARLY\"\n+++\n",
		"content/docs/guide/disabled_panel.md": "+++\nfragment = \"content\"\nweight = 40\ndisabled = true\ntitle = \"DISABLED_PANEL\"\n+++\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"content/docs/guide/header_banner/local.png": testkit.PNG1x1,
	}))

	topFragmentIDs := func(htmlText string) []string {
		t.Helper()
		body := testkit.ParseHTML(htmlText).FindOne(testkit.Query{Tag: "body"})
		if body == nil {
			t.Fatal("missing <body>")
		}
		var ids []string
		for _, ch := range body.ElementChildren() {
			if ch.HasClass("fragment") {
				ids = append(ids, ch.ID())
			}
		}
		return ids
	}

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	docsHTML := testkit.ReadPublicFile(t, pub, "docs/index.html")
	guideHTML := testkit.ReadPublicFile(t, pub, "docs/guide/index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	testkit.AssertBalancedHTML(t, docsHTML, "docs/index.html")
	testkit.AssertBalancedHTML(t, guideHTML, "docs/guide/index.html")
	testkit.AssertNoBadArtifacts(t, homeHTML, "index.html")
	testkit.AssertNoBadArtifacts(t, docsHTML, "docs/index.html")
	testkit.AssertNoBadArtifacts(t, guideHTML, "docs/guide/index.html")

	if got := topFragmentIDs(homeHTML); !slices.Equal(got, []string{"header_banner", "hero", "override_me", "shared_footer"}) {
		t.Fatalf("home fragment ids = %v", got)
	}
	for _, want := range []string{"ROOT_GLOBAL_BANNER", "HOME_HERO", "SHOULD_BE_HIDDEN", "ROOT_GLOBAL_FOOTER"} {
		if !strings.Contains(homeHTML, want) {
			t.Fatalf("home missing %q", want)
		}
	}

	if got := topFragmentIDs(docsHTML); !slices.Equal(got, []string{"header_banner", "intro", "shared_footer"}) {
		t.Fatalf("docs fragment ids = %v", got)
	}
	for _, want := range []string{"DOCS_GLOBAL_BANNER", "DOCS_INTRO", "ROOT_GLOBAL_FOOTER"} {
		if !strings.Contains(docsHTML, want) {
			t.Fatalf("docs missing %q", want)
		}
	}
	for _, absent := range []string{"ROOT_GLOBAL_BANNER", "SHOULD_BE_HIDDEN"} {
		if strings.Contains(docsHTML, absent) {
			t.Fatalf("docs unexpectedly contains %q", absent)
		}
	}

	// Local header_banner (weight=15) overrides global header_banner (weight=10) and must sort after early_banner (weight=12).
	if got := topFragmentIDs(guideHTML); !slices.Equal(got, []string{"early_banner", "header_banner", "shared_footer"}) {
		t.Fatalf("guide fragment ids = %v, want [early_banner header_banner shared_footer]", got)
	}
	if !strings.Contains(guideHTML, "GUIDE_EARLY") || !strings.Contains(guideHTML, "LOCAL_BUNDLE_BANNER") || !strings.Contains(guideHTML, "/docs/guide/header_banner/local.png") {
		t.Fatal("guide missing early banner, local bundle banner, or local image")
	}
	for _, absent := range []string{"DOCS_GLOBAL_BANNER", "DOCS_INTRO", "DISABLED_PANEL"} {
		if strings.Contains(guideHTML, absent) {
			t.Fatalf("guide unexpectedly contains %q", absent)
		}
	}
}

func TestDeepSectionInheritsNearestAncestorGlobal(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/a/_index.md":          "+++\ntitle = \"A\"\n+++\n",
		"content/a/_global/index.md":   "+++\nheadless = true\n+++\n",
		"content/a/_global/banner.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"A_GLOBAL\"\n+++\n",
		"content/a/b/_index.md":        "+++\ntitle = \"B\"\n+++\n",
		"content/a/b/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/a/b/_global/banner.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"B_GLOBAL\"\n+++\n",
		"content/a/b/c/_index.md":      "+++\ntitle = \"C\"\n+++\n",
		"content/a/b/c/leaf.md":        "+++\nfragment = \"content\"\nweight = 20\ntitle = \"C_LEAF\"\n+++\nLeaf body\n",
	})

	cHTML := testkit.ReadPublicFile(t, pub, "a/b/c/index.html")
	leafHTML := testkit.ReadPublicFile(t, pub, "a/b/c/leaf/index.html")
	if !strings.Contains(cHTML, "B_GLOBAL") || strings.Contains(cHTML, "A_GLOBAL") {
		t.Fatal("unexpected global inheritance on /a/b/c/")
	}
	if !strings.Contains(leafHTML, "B_GLOBAL") || !strings.Contains(leafHTML, "C_LEAF") || strings.Contains(leafHTML, "A_GLOBAL") {
		t.Fatal("unexpected global inheritance on /a/b/c/leaf/")
	}
}

func TestIntermediateSectionDirWithoutIndexGlobalFallthrough(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                       "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md":                  "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_global/index.md":           "+++\nheadless = true\n+++\n",
		"content/blog/_global/banner.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BLOG_GLOBAL\"\n+++\n",
		"content/blog/author-1/_global/index.md":  "+++\nheadless = true\n+++\n",
		"content/blog/author-1/_global/banner.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"AUTHOR_1_GLOBAL\"\n+++\n",
		"content/blog/author-1/article-1.md":      "+++\nfragment = \"content\"\nweight = 20\ntitle = \"ARTICLE_1\"\n+++\nBody\n",
	})

	html := testkit.ReadPublicFile(t, pub, "blog/author-1/article-1/index.html")
	if !strings.Contains(html, "ARTICLE_1") || !strings.Contains(html, "AUTHOR_1_GLOBAL") || strings.Contains(html, "BLOG_GLOBAL") {
		t.Fatal("unexpected intermediate _global fallthrough")
	}
}

func TestConfigFragmentFlatOverrideAndHide(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/cfg.md": "+++\nfragment = \"config\"\nweight = 10\n" +
			"[[config]]\n  type = \"meta\"\n  block = true\n  html = '<meta name=\"syna-cfg\" content=\"GLOBAL_CFG\">'\n+++\n",
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HOME\"\n+++\n",
		"content/p1/index.md":     "+++\ntitle = \"P1\"\n+++\n",
		"content/p1/cfg.md": "+++\nfragment = \"config\"\nweight = 10\n" +
			"[[config]]\n  type = \"meta\"\n  block = true\n  html = '<meta name=\"syna-cfg\" content=\"LOCAL_CFG\">'\n+++\n",
		"content/p2/index.md": "+++\ntitle = \"P2\"\n+++\n",
		"content/p2/cfg.md":   "+++\nfragment = \"config\"\nhide = true\n+++\n",
		"content/p2/body.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"P2_BODY\"\n+++\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	p1HTML := testkit.ReadPublicFile(t, pub, "p1/index.html")
	p2HTML := testkit.ReadPublicFile(t, pub, "p2/index.html")
	if !strings.Contains(homeHTML, `content="GLOBAL_CFG"`) {
		t.Fatal("home missing GLOBAL_CFG")
	}
	if !strings.Contains(p1HTML, `content="LOCAL_CFG"`) || strings.Contains(p1HTML, `content="GLOBAL_CFG"`) {
		t.Fatal("p1 should override GLOBAL_CFG with LOCAL_CFG")
	}
	if !strings.Contains(p2HTML, "P2_BODY") || strings.Contains(p2HTML, `content="GLOBAL_CFG"`) {
		t.Fatal("p2 should hide GLOBAL_CFG")
	}
}

func TestConfigDirectoryBundleOverridesGlobalFlatConfig(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/cfg.md": "+++\nfragment = \"config\"\nweight = 10\n" +
			"[[config]]\n  type = \"meta\"\n  block = true\n  html = '<meta name=\"syna-cfg\" content=\"GLOBAL_CFG\">'\n+++\n",
		"content/_index.md":   "+++\ntitle = \"Home\"\n+++\n",
		"content/p1/index.md": "+++\ntitle = \"P1\"\n+++\n",
		"content/p1/cfg/index.md": "+++\nfragment = \"config\"\nweight = 10\n" +
			"[[config]]\n  type = \"meta\"\n  block = true\n  html = '<meta name=\"syna-cfg\" content=\"LOCAL_BUNDLE_CFG\">'\n+++\n",
	})

	p1HTML := testkit.ReadPublicFile(t, pub, "p1/index.html")
	if !strings.Contains(p1HTML, `content="LOCAL_BUNDLE_CFG"`) || strings.Contains(p1HTML, `content="GLOBAL_CFG"`) {
		t.Fatal("directory bundle cfg/index.md should override _global/cfg.md")
	}
}

func TestDisabledVsHideOverGlobalFragment(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":        "+++\nheadless = true\n+++\n",
		"content/_global/banner.md":       "+++\nfragment = \"content\"\nweight = 10\ntitle = \"GLOBAL_BANNER\"\n+++\nGlobal\n",
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/with-disabled/index.md":  "+++\ntitle = \"Disabled\"\n+++\n",
		"content/with-disabled/banner.md": "+++\nfragment = \"content\"\nweight = 10\ndisabled = true\ntitle = \"LOCAL_DISABLED\"\n+++\n",
		"content/with-hide/index.md":      "+++\ntitle = \"Hide\"\n+++\n",
		"content/with-hide/banner.md":     "+++\nfragment = \"content\"\nweight = 10\nhide = true\ntitle = \"LOCAL_HIDDEN\"\n+++\n",
	})

	disabledHTML := testkit.ReadPublicFile(t, pub, "with-disabled/index.html")
	if !strings.Contains(disabledHTML, "GLOBAL_BANNER") || strings.Contains(disabledHTML, "LOCAL_DISABLED") {
		t.Fatalf("with-disabled should fall through to GLOBAL_BANNER")
	}
	hideHTML := testkit.ReadPublicFile(t, pub, "with-hide/index.html")
	if strings.Contains(hideHTML, "GLOBAL_BANNER") || strings.Contains(hideHTML, "LOCAL_HIDDEN") {
		t.Fatalf("with-hide should suppress both local and global banner")
	}
}

func TestConfigAndRegularFragmentSameNameInteraction(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/shared.md": "+++\nfragment = \"config\"\nweight = 10\n" +
			"[[config]]\n  type = \"meta\"\n  block = true\n  html = '<meta name=\"syna-cfg\" content=\"GLOBAL_SHARED_CFG\">'\n+++\n",
		"content/_global/banner.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"GLOBAL_BANNER\"\n+++\n",
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/p1/index.md":       "+++\ntitle = \"P1\"\n+++\n",
		"content/p1/shared.md":      "+++\nfragment = \"content\"\nweight = 10\ntitle = \"LOCAL_SHARED_FRAG\"\n+++\n",
		"content/p2/index.md":       "+++\ntitle = \"P2\"\n+++\n",
		"content/p2/banner.md": "+++\nfragment = \"config\"\nweight = 10\n" +
			"[[config]]\n  type = \"meta\"\n  block = true\n  html = '<meta name=\"syna-cfg\" content=\"LOCAL_BANNER_CFG\">'\n+++\n",
	})

	p1HTML := testkit.ReadPublicFile(t, pub, "p1/index.html")
	if !strings.Contains(p1HTML, "LOCAL_SHARED_FRAG") || strings.Contains(p1HTML, `content="GLOBAL_SHARED_CFG"`) {
		t.Fatal("p1 local regular fragment should block global config fragment of the same name")
	}

	p2HTML := testkit.ReadPublicFile(t, pub, "p2/index.html")
	if !strings.Contains(p2HTML, `content="LOCAL_BANNER_CFG"`) || !strings.Contains(p2HTML, "GLOBAL_BANNER") {
		t.Fatal("p2 local config fragment should not block global regular fragment of the same name")
	}
}

func TestSynthetic404AndSectionListSuppression(t *testing.T) {
	t.Parallel()

	pubDefault := testkit.BuildSite(t, map[string]string{
		"content/_index.md":          "+++\ntitle = \"Home\"\n+++\n",
		"content/empty/_index.md":    "+++\ntitle = \"Empty\"\n+++\n",
		"content/empty/item.md":      "+++\ntitle = \"Empty Item\"\n+++\nItem\n",
		"content/no-list/_index.md":  "+++\ntitle = \"No List\"\n+++\n",
		"content/no-list/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/no-list/_index/list.md":  "+++\nfragment = \"list\"\nweight = 10\ndisabled = true\n+++\n",
		"content/no-list/item.md":         "+++\ntitle = \"Hidden Item\"\n+++\nItem\n",
	})

	default404 := testkit.ReadPublicFile(t, pubDefault, "404.html")
	testkit.AssertBalancedHTML(t, default404, "default/404.html")
	testkit.MustFindOne(t, testkit.ParseHTML(default404), testkit.Query{Tag: "section", ID: "404"}, "synthetic #404")
	emptyHTML := testkit.ReadPublicFile(t, pubDefault, "empty/index.html")
	testkit.AssertBalancedHTML(t, emptyHTML, "empty/index.html")
	emptyList := testkit.MustFindOne(t, testkit.ParseHTML(emptyHTML), testkit.Query{Tag: "section", ID: "list"}, "synthetic #list")
	if !strings.Contains(emptyList.Text(), "Empty Item") {
		t.Fatal("synthetic section#list missing expected child item Empty Item")
	}
	noListHTML := testkit.ReadPublicFile(t, pubDefault, "no-list/index.html")
	testkit.AssertBalancedHTML(t, noListHTML, "no-list/index.html")
	if testkit.ParseHTML(noListHTML).FindOne(testkit.Query{Tag: "section", ID: "list"}) != nil || strings.Contains(noListHTML, "Hidden Item") {
		t.Fatal("expected disabled _index/list.md to suppress synthetic section#list and its items")
	}

	pubSuppressed404 := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md":   "+++\nfragment = \"404\"\nweight = 10\ndisabled = true\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
	})
	suppressed404 := testkit.ReadPublicFile(t, pubSuppressed404, "404.html")
	testkit.AssertBalancedHTML(t, suppressed404, "suppressed/404.html")
	if testkit.ParseHTML(suppressed404).FindOne(testkit.Query{Tag: "section", ID: "404"}) != nil {
		t.Fatal("expected disabled _global/404.md to suppress synthetic section#404")
	}

	pubGlobalList := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/global_list.md": "+++\nfragment = \"list\"\nweight = 10\ntitle = \"GLOBAL_LIST_TITLE\"\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/docs/_index.md":   "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/doc1.md":     "+++\ntitle = \"Doc One\"\n+++\nBody\n",
	})
	docsListHTML := testkit.ReadPublicFile(t, pubGlobalList, "docs/index.html")
	testkit.AssertBalancedHTML(t, docsListHTML, "global-list/docs/index.html")
	docsDOM := testkit.ParseHTML(docsListHTML)
	var listIDs []string
	for _, s := range docsDOM.FindAll(testkit.Query{Tag: "section", Class: "fragment"}) {
		listIDs = append(listIDs, s.ID())
	}
	if !slices.Equal(listIDs, []string{"global_list"}) {
		t.Fatalf("expected only [global_list] without duplicate synthetic list, got %v", listIDs)
	}
	gList := testkit.MustFindOne(t, docsDOM, testkit.Query{Tag: "section", ID: "global_list"}, "#global_list")
	if !strings.Contains(gList.Text(), "GLOBAL_LIST_TITLE") || !strings.Contains(gList.Text(), "Doc One") {
		t.Fatalf("expected #global_list to render GLOBAL_LIST_TITLE and Doc One, got %q", gList.Text())
	}
}
