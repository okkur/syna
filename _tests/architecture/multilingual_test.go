package architecture

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

const langConfig = "\n[languages]\n" +
	"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
	"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

func TestMultilingualRootAndSectionFallbackAndNav(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":       "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":         "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"BRAND\"\n+++\n",
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":           "+++\ntitle = \"Start\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/index.de.md":     "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":         "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"EN_HERO\"\n+++\n",
		"content/_index/hero.de.md":      "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"DE_HERO\"\n+++\n",
		"content/_index/shared.md":       "+++\nfragment = \"content\"\nweight = 30\ntitle = \"SHARED_HOME\"\n+++\n",
		"content/docs/_index.md":         "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/_index.de.md":      "+++\ntitle = \"Doku\"\n+++\n",
		"content/docs/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/docs/_index/index.de.md": "+++\nheadless = true\n+++\n",
		"content/docs/_index/main.md":    "+++\nfragment = \"content\"\nweight = 20\ntitle = \"EN_DOCS_MAIN\"\n+++\n",
		"content/docs/_index/main.de.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"DE_DOCS_MAIN\"\n+++\n",
		"content/docs/_index/shared_docs.md": "+++\nfragment = \"content\"\nweight = 40\ntitle = \"SHARED_DOCS\"\n+++\n",
	}, testkit.WithExtraConfig(langConfig))

	hrefsByClass := func(htmlText, cls string) []string {
		dom := testkit.ParseHTML(htmlText)
		var out []string
		for _, a := range dom.FindAll(testkit.Query{Tag: "a", Class: cls}) {
			out = append(out, a.Attr("href"))
		}
		return out
	}

	enHome := testkit.ReadPublicFile(t, pub, "index.html")
	deHome := testkit.ReadPublicFile(t, pub, "de/index.html")
	enDocs := testkit.ReadPublicFile(t, pub, "docs/index.html")
	deDocs := testkit.ReadPublicFile(t, pub, "de/docs/index.html")

	if !strings.Contains(enHome, "EN_HERO") || strings.Contains(enHome, "DE_HERO") || !strings.Contains(enHome, "SHARED_HOME") ||
		!strings.Contains(enHome, `href="/de/"`) || strings.Contains(enHome, `href="/en"`) {
		t.Fatal("unexpected en home content")
	}
	if !slices.Equal(hrefsByClass(enHome, "navbar-brand"), []string{"/"}) ||
		!slices.Equal(hrefsByClass(enHome, "btn-secondary"), []string{"/de/"}) {
		t.Fatal("unexpected en home nav links")
	}

	if !strings.Contains(deHome, "DE_HERO") || strings.Contains(deHome, "EN_HERO") || !strings.Contains(deHome, "SHARED_HOME") ||
		!strings.Contains(deHome, `<html lang="de-DE">`) {
		t.Fatal("unexpected de home content")
	}
	if !slices.Equal(hrefsByClass(deHome, "navbar-brand"), []string{"/de/"}) ||
		!slices.Equal(hrefsByClass(deHome, "btn-secondary"), []string{"/"}) {
		t.Fatal("unexpected de home nav links")
	}

	if !strings.Contains(enDocs, "EN_DOCS_MAIN") || strings.Contains(enDocs, "DE_DOCS_MAIN") || !strings.Contains(enDocs, "SHARED_DOCS") ||
		!strings.Contains(deDocs, "DE_DOCS_MAIN") || strings.Contains(deDocs, "EN_DOCS_MAIN") || !strings.Contains(deDocs, "SHARED_DOCS") {
		t.Fatal("unexpected docs multilingual fallback or cross-language leak")
	}
	if !slices.Equal(hrefsByClass(enDocs, "btn-secondary"), []string{"/de/docs/"}) ||
		!slices.Equal(hrefsByClass(deDocs, "btn-secondary"), []string{"/docs/"}) {
		t.Fatal("unexpected docs language switcher links")
	}
}

func TestMultilingualLeafBundleUntranslatedFragmentFallback(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":     "+++\ntitle = \"Start\"\n+++\n",
		"content/about/index.md":   "+++\ntitle = \"About\"\n+++\n",
		"content/about/index.de.md": "+++\ntitle = \"Ueber uns\"\n+++\n",
		"content/about/intro.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EN_INTRO\"\n+++\n",
		"content/about/intro.de.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DE_INTRO\"\n+++\n",
		"content/about/shared.md":  "+++\nfragment = \"content\"\nweight = 20\ntitle = \"UNTRANSLATED_SHARED\"\n+++\n",
	}, testkit.WithExtraConfig(langConfig))

	enAbout := testkit.ReadPublicFile(t, pub, "about/index.html")
	deAbout := testkit.ReadPublicFile(t, pub, "de/about/index.html")

	if !strings.Contains(enAbout, "EN_INTRO") || !strings.Contains(enAbout, "UNTRANSLATED_SHARED") || strings.Contains(enAbout, "DE_INTRO") {
		t.Fatal("unexpected en about content")
	}
	if !strings.Contains(deAbout, "DE_INTRO") || !strings.Contains(deAbout, "UNTRANSLATED_SHARED") || strings.Contains(deAbout, "EN_INTRO") {
		t.Fatal("unexpected de about content")
	}
	for _, tc := range []struct{ label, doc string }{
		{"about/index.html", enAbout},
		{"de/about/index.html", deAbout},
	} {
		var ids []string
		for _, s := range testkit.ParseHTML(tc.doc).FindAll(testkit.Query{Tag: "section", Class: "fragment"}) {
			ids = append(ids, s.ID())
		}
		if !slices.Equal(ids, []string{"intro", "shared"}) {
			t.Fatalf("%s section IDs = %v, want [intro shared]", tc.label, ids)
		}
	}
}

func TestMultilingualSubitemsAndSubdirectoryFragmentIDs(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":              "+++\ntitle = \"Start\"\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/index.de.md":        "+++\nheadless = true\n+++\n",
		"content/_index/items.md":           "+++\nfragment = \"items\"\nweight = 10\ntitle = \"EN_ITEMS\"\n+++\n",
		"content/_index/items.de.md":        "+++\nfragment = \"items\"\nweight = 10\ntitle = \"DE_ITEMS\"\n+++\n",
		"content/_index/items/c1.md":        "+++\nweight = 10\ntitle = \"SHARED_COL\"\n+++\nShared\n",
		"content/_index/items/c2.md":        "+++\nweight = 20\ntitle = \"EN_COL\"\n+++\nEN\n",
		"content/_index/faq.de.md":          "+++\nfragment = \"faq\"\nweight = 20\ntitle = \"DE_FAQ\"\n+++\n",
		"content/_index/faq/q1.de.md":       "+++\nweight = 10\ntitle = \"DE_QUESTION\"\n+++\nDE Answer\n",
		"content/_index/dir_items/index.de.md": "+++\nfragment = \"items\"\nweight = 25\ntitle = \"DE_DIR_ITEMS\"\n+++\n",
		"content/_index/dir_items/d1.de.md": "+++\nweight = 10\ntitle = \"DE_DIR_SUBITEM\"\n+++\nDir Subitem\n",
		"content/subpage/index.md":          "+++\ntitle = \"Subpage\"\n+++\n",
		"content/subpage/nested/faq/index.md": "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/subpage/nested/faq/q1.md":  "+++\nweight = 10\ntitle = \"SUBDIR_Q\"\n+++\nSubdir A\n",
	}, testkit.WithExtraConfig(langConfig))

	deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
	testkit.AssertBalancedHTML(t, deHTML, "de/index.html")
	deDOM := testkit.ParseHTML(deHTML)

	itemsSec := deDOM.FindOne(testkit.Query{Tag: "section", ID: "items"})
	if itemsSec == nil || !strings.Contains(itemsSec.Text(), "SHARED_COL") || !strings.Contains(itemsSec.Text(), "EN_COL") {
		t.Fatalf("de/index.html #items missing expected multilingual fallback subitems")
	}
	faqSec := deDOM.FindOne(testkit.Query{Tag: "section", ID: "faq"})
	if faqSec == nil || !strings.Contains(faqSec.Text(), "DE_QUESTION") {
		t.Fatalf("de/index.html #faq missing DE_QUESTION")
	}
	hdr := faqSec.FindOne(testkit.Query{Tag: "button", Class: "card-header"})
	panel := faqSec.FindOne(testkit.Query{Tag: "div", Class: "collapse"})
	if hdr == nil || panel == nil || hdr.Attr("data-target") != "#"+panel.ID() || strings.ContainsAny(panel.ID(), "./") {
		t.Fatalf("invalid DE faq collapse ids: header=%v panel=%v", hdr, panel)
	}
	dirItemsSec := deDOM.FindOne(testkit.Query{Tag: "section", ID: "dir_items"})
	if dirItemsSec == nil || !strings.Contains(dirItemsSec.Text(), "DE_DIR_SUBITEM") {
		t.Fatalf("de/index.html #dir_items missing DE_DIR_SUBITEM")
	}

	subHTML := testkit.ReadPublicFile(t, pub, "subpage/index.html")
	testkit.AssertBalancedHTML(t, subHTML, "subpage/index.html")
	subDOM := testkit.ParseHTML(subHTML)
	nestedFAQ := subDOM.FindOne(testkit.Query{Tag: "section", ID: "nested-faq"})
	if nestedFAQ == nil || !strings.Contains(nestedFAQ.Text(), "SUBDIR_Q") {
		t.Fatalf("subpage/index.html missing #nested-faq")
	}
	subHdr := nestedFAQ.FindOne(testkit.Query{Tag: "button", Class: "card-header"})
	subPanel := nestedFAQ.FindOne(testkit.Query{Tag: "div", Class: "collapse"})
	if subHdr == nil || subPanel == nil || subHdr.Attr("data-target") != "#"+subPanel.ID() || strings.ContainsAny(subPanel.ID(), "./") {
		t.Fatalf("invalid subdir faq collapse ids: header=%v panel=%v", subHdr, subPanel)
	}
}

func TestMultilingualSubpathStaticAssetsLackLanguagePrefix(t *testing.T) {
	t.Parallel()

	hugoCfg := strings.ReplaceAll(
		testkit.BaseConfig(langConfig, "https://example.test/sub/"),
		"  favicon = \"favicon.ico\"\n",
		"  favicon = \"favicon.ico\"\n"+
			"  favicon_png = \"favicon.png\"\n"+
			"  favicon_svg = \"favicon.svg\"\n",
	)
	pub := testkit.BuildSite(t, map[string]string{
		"hugo.toml":                  hugoCfg,
		"static/images/brand.svg":    testkit.SVGSample,
		"content/_global/index.md":   "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":     "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  image = \"brand.svg\"\n  text = \"Brand\"\n+++\n",
		"content/_index.md":          "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":       "+++\ntitle = \"Start\"\n+++\n",
		"content/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/_index/index.de.md": "+++\nheadless = true\n+++\n",
		"content/_index/faq.de.md":   "+++\nfragment = \"faq\"\nweight = 20\n+++\n",
		"content/_index/faq/q1.de.md": "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
	})

	deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
	testkit.AssertBalancedHTML(t, deHTML, "ml-subpath/de/index.html")
	deDOM := testkit.ParseHTML(deHTML)
	head := testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "head"}, "de <head>")
	var favCount, cssCount, scriptCount int
	for _, l := range head.FindAll(testkit.Query{Tag: "link"}) {
		rel := l.Attr("rel")
		href := l.Attr("href")
		switch {
		case strings.Contains(rel, "icon"):
			favCount++
			if !strings.HasPrefix(href, "/sub/") || strings.HasPrefix(href, "/sub/de/") {
				t.Fatalf("DE favicon href %q must start with /sub/ without /de/", href)
			}
		case rel == "stylesheet":
			cssCount++
			if !strings.HasPrefix(href, "/sub/") || strings.HasPrefix(href, "/sub/de/") {
				t.Fatalf("DE stylesheet href %q must start with /sub/ without /de/", href)
			}
		}
	}
	for _, s := range deDOM.FindAll(testkit.Query{Tag: "script"}) {
		if src := s.Attr("src"); src != "" {
			scriptCount++
			if !strings.HasPrefix(src, "/sub/") || strings.HasPrefix(src, "/sub/de/") {
				t.Fatalf("DE script src %q must start with /sub/ without /de/", src)
			}
		}
	}
	if favCount < 3 || cssCount < 2 || scriptCount < 1 {
		t.Fatalf("expected positive asset counts on DE subpath page, got fav=%d css=%d script=%d", favCount, cssCount, scriptCount)
	}
	img := testkit.MustFindOne(t, testkit.MustFindOne(t, deDOM, testkit.Query{Tag: "nav"}, "de nav"), testkit.Query{Tag: "img"}, "de nav img")
	if img.Attr("src") != "/sub/images/brand.svg" {
		t.Fatalf("DE nav static img src = %q, want /sub/images/brand.svg", img.Attr("src"))
	}
}

func TestMultilingualContentDirectoriesFallthroughAndOverrides(t *testing.T) {
	t.Parallel()

	contentDirCfg := "\n[languages]\n" +
		"  [languages.en]\n    label = \"English\"\n    locale = \"en-US\"\n    contentDir = \"content/en\"\n    weight = 1\n" +
		"  [languages.de]\n    label = \"Deutsch\"\n    locale = \"de-DE\"\n    contentDir = \"content/de\"\n    weight = 2\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/en/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/en/_global/nav.md":           "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"EN_BRAND\"\n+++\n",
		"content/en/_global/shared_footer.md": "+++\nfragment = \"content\"\nweight = 90\ntitle = \"SHARED_GLOBAL_FOOTER\"\n+++\n",
		"content/de/_global/index.md":         "+++\nheadless = true\n+++\n",
		"content/de/_global/nav.md":           "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"DE_BRAND\"\n+++\n",

		"content/en/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/en/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/en/_index/hero.md":           "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"EN_HOME_HERO\"\n+++\n",
		"content/en/_index/items.md":          "+++\nfragment = \"items\"\nweight = 20\ntitle = \"EN_HOME_ITEMS\"\n+++\n",
		"content/en/_index/items/one.md":      "+++\nweight = 10\ntitle = \"SHARED_SUBITEM\"\n[asset]\n  image = \"sub.png\"\n+++\nSub\n",
		"content/en/_index/dir_items/index.md": "+++\nfragment = \"items\"\nweight = 25\ntitle = \"EN_DIR_ITEMS\"\n+++\n",
		"content/en/_index/dir_items/d1.md":   "+++\nweight = 10\ntitle = \"SHARED_DIR_SUBITEM\"\n+++\nDir Sub\n",
		"content/de/_index.md":                "+++\ntitle = \"Start\"\n+++\n",
		"content/de/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/de/_index/hero.md":           "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"DE_HOME_HERO\"\n+++\n",

		// Section without content/de/guides/_index/ directory falls back to content/en/guides/_index/
		"content/en/guides/_index.md":         "+++\ntitle = \"Guides\"\n+++\n",
		"content/en/guides/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/en/guides/_index/intro.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EN_GUIDES_INTRO\"\n+++\n",
		"content/de/guides/_index.md":         "+++\ntitle = \"Anleitungen\"\nurl = \"/de/anleitungen/\"\n+++\n",

		// Standalone page with different localized titles deduplicates by filename
		"content/en/solo.md":                  "+++\nfragment = \"content\"\ntitle = \"EN_SOLO_TITLE\"\n+++\nEN solo\n",
		"content/de/solo.md":                  "+++\nfragment = \"content\"\ntitle = \"DE_SOLO_TITLE\"\n+++\nDE solo\n",

		// Leaf bundle with localized + shared fragments, fallback image, and local image override
		"content/en/about/index.md":           "+++\ntitle = \"About\"\n+++\n",
		"content/en/about/body.md":            "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EN_ABOUT_BODY\"\n[asset]\n  image = \"shared-pic.png\"\n+++\n",
		"content/en/about/shared.md":          "+++\nfragment = \"content\"\nweight = 20\ntitle = \"SHARED_ABOUT_FRAG\"\n[asset]\n  image = \"fallback-only.png\"\n+++\n",
		"content/de/about/index.md":           "+++\ntitle = \"Ueber\"\n+++\n",
		"content/de/about/body.md":            "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DE_ABOUT_BODY\"\n[asset]\n  image = \"shared-pic.png\"\n+++\n",
	}, testkit.WithExtraConfig(contentDirCfg), testkit.WithBinaryFiles(map[string][]byte{
		"content/en/_index/items/sub.png":        testkit.PNG1x1,
		"content/en/about/shared-pic.png":        testkit.PNG1x1,
		"content/de/about/shared-pic.png":        testkit.PNG1x1,
		"content/en/about/fallback-only.png":     testkit.PNG1x1,
	}))

	enHome := testkit.ReadPublicFile(t, pub, "index.html")
	deHome := testkit.ReadPublicFile(t, pub, "de/index.html")
	testkit.AssertBalancedHTML(t, enHome, "index.html")
	testkit.AssertBalancedHTML(t, deHome, "de/index.html")

	if !strings.Contains(enHome, "EN_BRAND") || strings.Contains(enHome, "DE_BRAND") ||
		!strings.Contains(enHome, "EN_HOME_HERO") || strings.Contains(enHome, "DE_HOME_HERO") ||
		!strings.Contains(enHome, "SHARED_GLOBAL_FOOTER") {
		t.Fatal("unexpected EN home content")
	}
	if !strings.Contains(deHome, "DE_BRAND") || strings.Contains(deHome, "EN_BRAND") ||
		!strings.Contains(deHome, "DE_HOME_HERO") || strings.Contains(deHome, "EN_HOME_HERO") ||
		!strings.Contains(deHome, "SHARED_GLOBAL_FOOTER") ||
		!strings.Contains(deHome, "SHARED_SUBITEM") || !strings.Contains(deHome, "SHARED_DIR_SUBITEM") ||
		!strings.Contains(deHome, "/_index/items/sub") {
		t.Fatal("unexpected DE home fallthrough/override content")
	}

	deGuides := testkit.ReadPublicFile(t, pub, "de/anleitungen/index.html")
	if !strings.Contains(deGuides, "EN_GUIDES_INTRO") || !strings.Contains(deGuides, "DE_BRAND") || strings.Contains(deGuides, "EN_BRAND") {
		t.Fatalf("de/anleitungen/index.html missing localized section URL _index fallback or leaked EN_BRAND")
	}

	deSolo := testkit.ReadPublicFile(t, pub, "de/solo/index.html")
	if !strings.Contains(deSolo, "DE_SOLO_TITLE") || strings.Contains(deSolo, "EN_SOLO_TITLE") {
		t.Fatalf("de/solo/index.html should override EN_SOLO_TITLE without duplicating")
	}

	deAbout := testkit.ReadPublicFile(t, pub, "de/about/index.html")
	testkit.AssertBalancedHTML(t, deAbout, "de/about/index.html")
	if !strings.Contains(deAbout, "DE_ABOUT_BODY") || strings.Contains(deAbout, "EN_ABOUT_BODY") ||
		!strings.Contains(deAbout, "SHARED_ABOUT_FRAG") ||
		!strings.Contains(deAbout, "/de/about/shared-pic.png") ||
		!strings.Contains(deAbout, "/about/fallback-only.png") {
		t.Fatalf("de/about/index.html missing expected fragment or image fallthrough/override")
	}

	de404 := testkit.ReadPublicFile(t, pub, "de/404.html")
	if !strings.Contains(de404, "DE_BRAND") || strings.Contains(de404, "EN_BRAND") ||
		!strings.Contains(de404, "SHARED_GLOBAL_FOOTER") {
		t.Fatalf("de/404.html missing expected _global override/fallthrough")
	}
}

func TestMultilingual404LocalizedGlobalPrecedence(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":    "+++\nheadless = true\n+++\n",
		"content/_global/index.de.md": "+++\nheadless = true\n+++\n",
		"content/_global/404.md":      "+++\nfragment = \"404\"\nweight = 10\ntitle = \"EN_404\"\n+++\n",
		"content/_global/404.de.md":   "+++\nfragment = \"404\"\nweight = 10\ntitle = \"DE_404\"\n+++\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":        "+++\ntitle = \"Start\"\n+++\n",
	}, testkit.WithExtraConfig(langCfg))

	en404 := testkit.ReadPublicFile(t, pub, "404.html")
	de404 := testkit.ReadPublicFile(t, pub, "de/404.html")
	if !strings.Contains(en404, "EN_404") || strings.Contains(en404, "DE_404") {
		t.Fatal("EN 404 should render EN_404")
	}
	if !strings.Contains(de404, "DE_404") || strings.Contains(de404, "EN_404") {
		t.Fatal("DE 404 should prefer localized DE_404 over default-language EN_404")
	}
}

func TestMultilingualPartialSubitemsHideTombstoneAndIndexJSONMerge(t *testing.T) {
	t.Parallel()

	langCfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":        "+++\nheadless = true\n+++\n",
		"content/_global/gitems.md":       "+++\nfragment = \"items\"\nweight = 50\ntitle = \"GITEMS\"\n+++\n",
		"content/_global/gitems/a.md":     "+++\nweight = 10\ntitle = \"GLOBAL_A\"\n+++\nA\n",
		"content/_global/gitems/b.md":     "+++\nweight = 20\ntitle = \"GLOBAL_B\"\n+++\nB\n",
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":            "+++\ntitle = \"Start\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/index.de.md":      "+++\nheadless = true\n+++\n",
		"content/_index/body.md":          "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Shared\"\n+++\nSHARED_INDEX_BODY\n",
		"content/_index/secret.md":        "+++\nfragment = \"content\"\nweight = 12\ntitle = \"Secret\"\n+++\nHIDDEN_EN_BODY\n",
		"content/_index/secret.de.md":     "+++\nfragment = \"content\"\nweight = 12\nhide = true\n+++\n",
		"content/_index/items.md":         "+++\nfragment = \"items\"\nweight = 20\ntitle = \"ITEMS\"\n+++\n",
		"content/_index/items/c1.md":      "+++\nweight = 10\ntitle = \"EN_C1\"\n+++\n1\n",
		"content/_index/items/c1.de.md":   "+++\nweight = 10\ntitle = \"DE_C1\"\n+++\n1\n",
		"content/_index/items/c2.md":      "+++\nweight = 20\ntitle = \"SHARED_C2\"\n+++\n2\n",
		"content/hideone/index.md":        "+++\ntitle = \"HideOne\"\n+++\n",
		"content/hideone/gitems/a.md":     "+++\nweight = 10\nhide = true\n+++\n",
	}, testkit.WithExtraConfig(langCfg))

	deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
	if !strings.Contains(deHTML, "DE_C1") || strings.Contains(deHTML, "EN_C1") || !strings.Contains(deHTML, "SHARED_C2") {
		t.Fatalf("partial multilingual subitem translation dropped untranslated sibling or failed to override c1 (DE_C1=%v EN_C1=%v SHARED_C2=%v)", strings.Contains(deHTML, "DE_C1"), strings.Contains(deHTML, "EN_C1"), strings.Contains(deHTML, "SHARED_C2"))
	}

	hideHTML := testkit.ReadPublicFile(t, pub, "hideone/index.html")
	if strings.Contains(hideHTML, "GLOBAL_A") || !strings.Contains(hideHTML, "GLOBAL_B") {
		t.Fatal("expected local hide = true subitem to tombstone GLOBAL_A while keeping GLOBAL_B")
	}

	deJSONRaw := testkit.ReadPublicFile(t, pub, "de/index.json")
	var deEntries []struct {
		Permalink string `json:"permalink"`
		Contents  string `json:"contents"`
	}
	if err := json.Unmarshal([]byte(deJSONRaw), &deEntries); err != nil {
		t.Fatalf("unmarshal de/index.json: %v", err)
	}
	var foundDEHome bool
	for _, e := range deEntries {
		if strings.Contains(e.Contents, "HIDDEN_EN_BODY") {
			t.Fatalf("de/index.json entry %q leaked hidden tombstone HIDDEN_EN_BODY", e.Permalink)
		}
		if e.Permalink == "https://example.test/de/" {
			foundDEHome = true
			if !strings.Contains(e.Contents, "SHARED_INDEX_BODY") {
				t.Fatalf("expected de/index.json home entry to contain SHARED_INDEX_BODY, got %q", e.Contents)
			}
		}
	}
	if !foundDEHome {
		t.Fatalf("missing https://example.test/de/ entry in de/index.json: %+v", deEntries)
	}
}

func TestMultilingualContentDirFragmentJSONConfigs(t *testing.T) {
	t.Parallel()

	contentDirCfg := "\n[languages]\n" +
		"  [languages.en]\n    label = \"English\"\n    locale = \"en-US\"\n    contentDir = \"content/en\"\n    weight = 1\n" +
		"  [languages.de]\n    label = \"Deutsch\"\n    locale = \"de-DE\"\n    contentDir = \"content/de\"\n    weight = 2\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/en/_global/index.md":             "+++\nheadless = true\n+++\n",
		"content/en/_global/gg.md":                "+++\nfragment = \"graph\"\nweight = 5\n+++\n",
		"content/en/_global/gg/config.json":       `{"type":"bar","data":{"labels":["EN_GLOBAL"],"datasets":[{"label":"G","data":[1]}]}}`,
		"content/de/_global/index.md":             "+++\nheadless = true\n+++\n",
		"content/de/_global/gg.md":                "+++\nfragment = \"graph\"\nweight = 5\n+++\n",
		"content/de/_global/gg/config.json":       `{"type":"bar","data":{"labels":["DE_GLOBAL"],"datasets":[{"label":"G","data":[2]}]}}`,

		"content/en/_index.md":                    "+++\ntitle = \"EN\"\n+++\n",
		"content/en/_index/index.md":              "+++\nheadless = true\n+++\n",
		"content/en/_index/graph.md":              "+++\nfragment = \"graph\"\nweight = 10\n+++\n",
		"content/en/_index/graph/config.json":     `{"type":"line","data":{"labels":["EN_GRAPH_MAIN"],"datasets":[{"label":"G","data":[1]}]}}`,
		"content/en/_index/graph_only_en.md":      "+++\nfragment = \"graph\"\nweight = 12\n+++\n",
		"content/en/_index/graph_only_en/config.json": `{"type":"line","data":{"labels":["ONLY_EN_GRAPH"],"datasets":[{"label":"G","data":[3]}]}}`,
		"content/en/_index/graph_only_de.md":      "+++\nfragment = \"graph\"\nweight = 14\n+++\n",
		"content/en/_index/editor.md":             "+++\nfragment = \"editor\"\nweight = 20\n+++\n",
		"content/en/_index/editor/ui.json":        `{"marker":"EN_UI"}`,
		"content/en/_index/editor/schema.json":    `{"title":"EN_SCHEMA","type":"object"}`,
		"content/en/_index/hero.md":               "+++\nfragment = \"hero\"\nweight = 30\ntitle = \"EN\"\nparticles = true\n+++\n",
		"content/en/_index/hero/config.json":      `{"marker":"EN_PARTICLES"}`,

		"content/de/_index.md":                    "+++\ntitle = \"DE\"\n+++\n",
		"content/de/_index/index.md":              "+++\nheadless = true\n+++\n",
		"content/de/_index/graph.md":              "+++\nfragment = \"graph\"\nweight = 10\n+++\n",
		"content/de/_index/graph/config.json":     `{"type":"line","data":{"labels":["DE_GRAPH_MAIN"],"datasets":[{"label":"G","data":[2]}]}}`,
		"content/de/_index/graph_only_de.md":      "+++\nfragment = \"graph\"\nweight = 14\n+++\n",
		"content/de/_index/graph_only_de/config.json": `{"type":"line","data":{"labels":["ONLY_DE_GRAPH"],"datasets":[{"label":"G","data":[4]}]}}`,
		"content/de/_index/editor.md":             "+++\nfragment = \"editor\"\nweight = 20\n+++\n",
		"content/de/_index/editor/ui.json":        `{"marker":"DE_UI"}`,
		"content/de/_index/editor/schema.json":    `{"title":"DE_SCHEMA","type":"object"}`,
		"content/de/_index/hero.md":               "+++\nfragment = \"hero\"\nweight = 30\ntitle = \"DE\"\nparticles = true\n+++\n",
		"content/de/_index/hero/config.json":      `{"marker":"DE_PARTICLES"}`,
	}, testkit.WithExtraConfig(contentDirCfg))

	enHTML := testkit.ReadPublicFile(t, pub, "index.html")
	for _, want := range []string{"EN_GLOBAL", "EN_GRAPH_MAIN", "ONLY_EN_GRAPH", "EN_UI", "EN_SCHEMA", "EN_PARTICLES"} {
		if !strings.Contains(enHTML, want) {
			t.Errorf("EN page missing %q", want)
		}
	}
	for _, forbidden := range []string{"DE_GLOBAL", "DE_GRAPH_MAIN", "ONLY_DE_GRAPH", "DE_UI", "DE_SCHEMA", "DE_PARTICLES"} {
		if strings.Contains(enHTML, forbidden) {
			t.Errorf("EN page leaked DE config marker %q", forbidden)
		}
	}

	deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
	for _, want := range []string{"DE_GLOBAL", "DE_GRAPH_MAIN", "ONLY_EN_GRAPH", "ONLY_DE_GRAPH", "DE_UI", "DE_SCHEMA", "DE_PARTICLES"} {
		if !strings.Contains(deHTML, want) {
			t.Errorf("DE page missing %q", want)
		}
	}
	for _, forbidden := range []string{"EN_GLOBAL", "EN_GRAPH_MAIN", "EN_UI", "EN_SCHEMA", "EN_PARTICLES"} {
		if strings.Contains(deHTML, forbidden) {
			t.Errorf("DE page leaked EN config marker %q", forbidden)
		}
	}
}

func TestMultilingualSubitemWeightOrdering(t *testing.T) {
	t.Parallel()

	langCfg := "\n[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

	consumers, specs := allSubitemConsumerSpecs(t)
	files := map[string]string{
		"content/_index.md":          "+++\ntitle = \"EN\"\n+++\n",
		"content/_index.de.md":       "+++\ntitle = \"DE\"\n+++\n",
		"content/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/_index/index.de.md": "+++\nheadless = true\n+++\n",
	}
	for i, frag := range consumers {
		spec := specs[frag]
		upper := strings.ToUpper(frag)
		files["content/_index/"+frag+".md"] = "+++\nfragment = \"" + frag + "\"\nweight = " + itoa((i+1)*10) + "\n+++\n"
		files["content/_index/"+frag+"/a.md"] = "+++\nweight = 10\ntitle = \"" + upper + "_W10\"\n" + spec.subitemExtra + "+++\nA10\n"
		files["content/_index/"+frag+"/b.de.md"] = "+++\nweight = 20\ntitle = \"" + upper + "_W20\"\n" + spec.subitemExtra + "+++\nA20\n"
		files["content/_index/"+frag+"/c.de.md"] = "+++\nweight = 5\ntitle = \"" + upper + "_W05\"\n" + spec.subitemExtra + "+++\nA05\n"
	}

	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig(langCfg))

	enHTML := testkit.ReadPublicFile(t, pub, "index.html")
	deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
	testkit.AssertBalancedHTML(t, enHTML, "ml-subitem-order/index.html")
	testkit.AssertBalancedHTML(t, deHTML, "ml-subitem-order/de/index.html")

	for _, frag := range consumers {
		upper := strings.ToUpper(frag)
		i05 := strings.Index(deHTML, upper+"_W05")
		i10 := strings.Index(deHTML, upper+"_W10")
		i20 := strings.Index(deHTML, upper+"_W20")
		if i05 < 0 || i10 < 0 || i20 < 0 || !(i05 < i10 && i10 < i20) {
			t.Errorf("DE %s weight order wrong: W05=%d W10=%d W20=%d", frag, i05, i10, i20)
		}
		if !strings.Contains(enHTML, upper+"_W10") || strings.Contains(enHTML, upper+"_W05") || strings.Contains(enHTML, upper+"_W20") {
			t.Errorf("EN %s leaked DE-only subitems or dropped W10", frag)
		}
	}
}

func TestMultilingualThreeLangContentDirFragmentJSONNoLeak(t *testing.T) {
	t.Parallel()

	jsonConsumers := testkit.DiscoverFragmentsMatching(t, "helpers/fragment-json.html")
	type jsonFragSpec struct {
		fragExtra string
		jsonFile  string
		makeJSON  func(marker string) string
	}
	specs := map[string]jsonFragSpec{
		"editor": {jsonFile: "ui.json", makeJSON: func(m string) string { return `{"marker":"` + m + `"}` }},
		"graph":  {jsonFile: "config.json", makeJSON: func(m string) string { return `{"data":{"labels":["` + m + `"]}}` }},
		"hero":   {fragExtra: "title = \"H\"\nparticles = true\n", jsonFile: "config.json", makeJSON: func(m string) string { return `{"marker":"` + m + `"}` }},
	}
	for _, f := range jsonConsumers {
		if _, ok := specs[f]; !ok {
			t.Fatalf("fragment %q calls helpers/fragment-json.html but is missing from TestMultilingualThreeLangContentDirFragmentJSONNoLeak", f)
		}
	}

	for _, inSubdir := range []bool{false, true} {
		inSubdir := inSubdir
		name := "defaultAtRoot"
		if inSubdir {
			name = "defaultInSubdir"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			langCfg := "\n[languages]\n" +
				"  [languages.en]\n    contentDir = \"content/en\"\n    weight = 1\n" +
				"  [languages.de]\n    contentDir = \"content/de\"\n    weight = 2\n" +
				"  [languages.fr]\n    contentDir = \"content/fr\"\n    weight = 3\n"

			files := map[string]string{
				"hugo.toml":                  fmt.Sprintf("defaultContentLanguageInSubdir = %t\n", inSubdir) + testkit.BaseConfig(langCfg, "https://example.test/"),
				"content/en/_index.md":       "+++\ntitle = \"EN\"\n+++\n",
				"content/en/_index/index.md": "+++\nheadless = true\n+++\n",
				"content/de/_index.md":       "+++\ntitle = \"DE\"\n+++\n",
				"content/de/_index/index.md": "+++\nheadless = true\n+++\n",
				"content/fr/_index.md":       "+++\ntitle = \"FR\"\n+++\n",
				"content/fr/_index/index.md": "+++\nheadless = true\n+++\n",
			}
			for i, f := range jsonConsumers {
				sp := specs[f]
				upper := strings.ToUpper(f)
				w1 := itoa((i*2 + 1) * 10)
				w2 := itoa((i*2 + 2) * 10)
				for _, lang := range []string{"en", "de", "fr"} {
					files["content/"+lang+"/_index/"+f+"1.md"] = "+++\nfragment = \"" + f + "\"\nweight = " + w1 + "\n" + sp.fragExtra + "+++\n"
				}
				files["content/de/_index/"+f+"1/"+sp.jsonFile] = sp.makeJSON("DE_ONLY_" + upper)
				files["content/en/_index/"+f+"2.md"] = "+++\nfragment = \"" + f + "\"\nweight = " + w2 + "\n" + sp.fragExtra + "+++\n"
				files["content/en/_index/"+f+"2/"+sp.jsonFile] = sp.makeJSON("EN_DEFAULT_" + upper)
				files["content/fr/_index/"+f+"2.md"] = "+++\nfragment = \"" + f + "\"\nweight = " + w2 + "\n" + sp.fragExtra + "+++\n"
			}

			pub := testkit.BuildSite(t, files)
			enPath := "index.html"
			if inSubdir {
				enPath = "en/index.html"
			}
			enHTML := testkit.ReadPublicFile(t, pub, enPath)
			deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
			frHTML := testkit.ReadPublicFile(t, pub, "fr/index.html")

			for _, f := range jsonConsumers {
				upper := strings.ToUpper(f)
				deLeak := "DE_ONLY_" + upper
				enDef := "EN_DEFAULT_" + upper
				if strings.Contains(enHTML, deLeak) {
					t.Errorf("EN page leaked DE %s JSON (%s)", f, deLeak)
				}
				if !strings.Contains(enHTML, enDef) {
					t.Errorf("EN page missing %s default JSON (%s)", f, enDef)
				}
				if !strings.Contains(deHTML, deLeak) {
					t.Errorf("DE page missing %s DE JSON (%s)", f, deLeak)
				}
				if strings.Contains(frHTML, deLeak) {
					t.Errorf("FR page leaked DE %s JSON (%s) via fallback", f, deLeak)
				}
				if !strings.Contains(frHTML, enDef) {
					t.Errorf("FR page missing %s EN fallback JSON (%s)", f, enDef)
				}
			}
		})
	}
}
