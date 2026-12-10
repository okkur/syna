package architecture

import (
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
		!strings.Contains(deHome, `href="/"`) || strings.Contains(deHome, `href="/de/" role="button"`) ||
		!strings.Contains(deHome, `<html lang="de-DE">`) {
		t.Fatal("unexpected de home content")
	}
	if !slices.Equal(hrefsByClass(deHome, "navbar-brand"), []string{"/de/"}) ||
		!slices.Equal(hrefsByClass(deHome, "btn-secondary"), []string{"/"}) {
		t.Fatal("unexpected de home nav links")
	}

	if !strings.Contains(enDocs, "EN_DOCS_MAIN") || !strings.Contains(enDocs, "SHARED_DOCS") ||
		!strings.Contains(deDocs, "DE_DOCS_MAIN") || !strings.Contains(deDocs, "SHARED_DOCS") {
		t.Fatal("unexpected docs multilingual fallback")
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
	hdr := faqSec.FindOne(testkit.Query{Tag: "div", Class: "card-header"})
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
	subHdr := nestedFAQ.FindOne(testkit.Query{Tag: "div", Class: "card-header"})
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

	deDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "de/index.html"))
	for _, l := range deDOM.FindOne(testkit.Query{Tag: "head"}).FindAll(testkit.Query{Tag: "link"}) {
		if strings.Contains(l.Attr("rel"), "icon") {
			href := l.Attr("href")
			if !strings.HasPrefix(href, "/sub/") || strings.HasPrefix(href, "/sub/de/") {
				t.Fatalf("DE favicon href %q must start with /sub/ without /de/", href)
			}
		}
	}
	for _, s := range deDOM.FindAll(testkit.Query{Tag: "script"}) {
		if src := s.Attr("src"); src != "" {
			if !strings.HasPrefix(src, "/sub/") || strings.HasPrefix(src, "/sub/de/") {
				t.Fatalf("DE script src %q must start with /sub/ without /de/", src)
			}
		}
	}
	img := deDOM.FindOne(testkit.Query{Tag: "nav"}).FindOne(testkit.Query{Tag: "img"})
	if img == nil || img.Attr("src") != "/sub/images/brand.svg" {
		t.Fatalf("DE nav static img src = %v, want /sub/images/brand.svg", img)
	}
}
