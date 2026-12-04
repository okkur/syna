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
