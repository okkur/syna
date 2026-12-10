package fragments

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestSearchFragmentFormTemplatesAndAPIRegistration(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/search.md": "+++\nfragment = \"search\"\nweight = 50\ntitle = \"SEARCH_PAGE\"\n+++\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "search/index.html")
	dom := testkit.ParseHTML(html)

	search := dom.FindOne(testkit.Query{Tag: "section", ID: "search"})
	if search == nil ||
		search.FindOne(testkit.Query{Tag: "form"}).Attr("action") != "https://example.test/search" ||
		search.FindOne(testkit.Query{Tag: "input", ID: "search-query-search"}) == nil ||
		search.FindOne(testkit.Query{Tag: "div", ID: "search-results-search"}) == nil {
		t.Fatal("unexpected #search fragment DOM")
	}
	for _, tplID := range []string{
		"search-empty-template-search",
		"search-no-results-template-search",
		"search-result-template-search",
	} {
		tpl := dom.FindOne(testkit.Query{Tag: "script", ID: tplID})
		if tpl == nil || tpl.Attr("type") != "text/x-js-template" {
			t.Fatalf("missing or invalid template #%s", tplID)
		}
	}
	if !strings.Contains(dom.FindOne(testkit.Query{Tag: "script", ID: "search-empty-template-search"}).Text(), "text-center mt-4") {
		t.Fatal("missing text-center mt-4 in empty search template")
	}
	if !strings.Contains(html, "window.syna.api.register('search', 'search-' + fragmentName") {
		t.Fatal("missing search API registration")
	}
	hasSearchJS := false
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-search") {
			hasSearchJS = true
			break
		}
	}
	if !hasSearchJS {
		t.Fatal("missing syna-search script")
	}
}

func TestSearchFragmentSubpathMultilingualIndexURL(t *testing.T) {
	t.Parallel()

	langCfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n" +
		"[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":        "+++\ntitle = \"Start\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/index.de.md":  "+++\nheadless = true\n+++\n",
		"content/_index/search.md":    "+++\nfragment = \"search\"\nweight = 50\n+++\n",
		"content/_index/search.de.md": "+++\nfragment = \"search\"\nweight = 50\n+++\n",
	}, testkit.WithBaseURL("https://example.test/sub/"), testkit.WithExtraConfig(langCfg))

	enHTML := testkit.ReadPublicFile(t, pub, "index.html")
	if !strings.Contains(enHTML, `indexUrl: "/sub/index.json"`) && !strings.Contains(enHTML, `indexUrl: "\/sub\/index.json"`) {
		t.Fatalf("EN search missing /sub/index.json indexUrl")
	}
	deHTML := testkit.ReadPublicFile(t, pub, "de/index.html")
	if !strings.Contains(deHTML, `indexUrl: "/sub/de/index.json"`) && !strings.Contains(deHTML, `indexUrl: "\/sub\/de\/index.json"`) {
		t.Fatalf("DE search missing /sub/de/index.json indexUrl")
	}
}
