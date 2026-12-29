package fragments

import (
	"encoding/json"
	"slices"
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
		search.FindOne(testkit.Query{Tag: "form"}).Attr("action") != "/search" ||
		search.FindOne(testkit.Query{Tag: "input", ID: "search-query-search"}) == nil ||
		search.FindOne(testkit.Query{Tag: "div", ID: "search-results-search"}) == nil {
		t.Fatal("unexpected #search fragment DOM")
	}
	if btn := search.FindOne(testkit.Query{Tag: "button"}); btn == nil || btn.Attr("aria-label") != "Search" {
		t.Fatalf("expected aria-label=Search on search button, got %+v", btn)
	}
	if icon := search.FindOne(testkit.Query{Tag: "svg"}); icon == nil || icon.Attr("aria-hidden") != "true" {
		t.Fatalf("expected inline <svg aria-hidden=\"true\"> on search button, got %+v", icon)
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

func TestSearchIndexJSONUnescapesHTMLEntities(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/docs/entities/index.md": "+++\ntitle = \"Entities & Quotes\"\n+++\n",
		"content/docs/entities/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nArrow a -> b, \"quoted\", 'single', and rock & roll.\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	raw := testkit.ReadPublicFile(t, pub, "index.json")
	var entries []struct {
		Title     string `json:"title"`
		Contents  string `json:"contents"`
		Permalink string `json:"permalink"`
	}
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatalf("failed to parse index.json: %v\nraw: %s", err, raw)
	}
	var found bool
	for _, e := range entries {
		if !strings.Contains(e.Permalink, "/docs/entities/") {
			continue
		}
		found = true
		if strings.Contains(e.Contents, "-&gt;") || strings.Contains(e.Contents, "&#34;") || strings.Contains(e.Contents, "&amp;") || strings.Contains(e.Contents, "&#39;") {
			t.Fatalf("index.json contents contains unescaped HTML entities: %q", e.Contents)
		}
		if !strings.Contains(e.Contents, "a -> b") || !strings.Contains(e.Contents, "rock & roll") {
			t.Fatalf("index.json contents missing expected plain characters: %q", e.Contents)
		}
	}
	if !found {
		t.Fatalf("did not find /docs/entities/ entry in index.json: %+v", entries)
	}
}

func TestSearchMultipleInstancesUniqueIDsAndDisableJS(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":     "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"B\"\n+++\n",
		"content/_index/search_a.md": "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/_index/search_b.md": "+++\nfragment = \"search\"\nweight = 20\n+++\n",
		"content/nojs/index.md":     "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/search.md":    "+++\nfragment = \"search\"\nweight = 10\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "search-multi/index.html")
	dom := testkit.ParseHTML(html)
	seenIDs := map[string]bool{}
	for _, el := range dom.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
		id := el.ID()
		if seenIDs[id] {
			t.Fatalf("duplicate HTML id %q across nav + search fragments", id)
		}
		seenIDs[id] = true
	}
	for _, tplID := range []string{"search-result-template-nav", "search-result-template-search_a", "search-result-template-search_b"} {
		if dom.FindOne(testkit.Query{Tag: "script", ID: tplID}) == nil {
			t.Fatalf("missing template script #%s", tplID)
		}
	}
	searchScripts := 0
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-search") {
			searchScripts++
		}
	}
	if searchScripts != 1 {
		t.Fatalf("expected 1 syna-search script, got %d", searchScripts)
	}

	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	if nojsDOM.FindOne(testkit.Query{Tag: "form"}) != nil {
		t.Fatal("disable_js = true search page should not render dead search form")
	}
	if !strings.Contains(nojsHTML, "JavaScript is required") {
		t.Fatal("disable_js = true search page should render JS-required notice")
	}
	if strings.Contains(nojsHTML, "search-result-template-") || strings.Contains(nojsHTML, "window.syna.api.register") || strings.Contains(nojsHTML, "syna-search") {
		t.Fatal("disable_js = true search page should omit templates, register script, and syna-search bundle")
	}
}

func TestSearchResultTemplateRespectsBackgroundAcrossSearchFragments(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                  "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":            "+++\nheadless = true\n+++\n",
		"content/_index/search-white.md":     "+++\nfragment = \"search\"\nweight = 10\nbackground = \"white\"\n+++\n",
		"content/_index/search-light.md":     "+++\nfragment = \"search\"\nweight = 20\nbackground = \"light\"\n+++\n",
		"content/_index/search-primary.md":   "+++\nfragment = \"search\"\nweight = 30\nbackground = \"primary\"\n+++\n",
		"content/_index/search-secondary.md": "+++\nfragment = \"search\"\nweight = 40\nbackground = \"secondary\"\n+++\n",
		"content/_index/search-dark.md":      "+++\nfragment = \"search\"\nweight = 50\nbackground = \"dark\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	cases := []struct {
		id   string
		want string
	}{
		{"search-white", "text-body"},
		{"search-light", "text-body"},
		{"search-primary", "text-on-primary"},
		{"search-secondary", "text-on-secondary"},
		{"search-dark", "text-secondary"},
	}
	for _, tc := range cases {
		tpl := dom.FindOne(testkit.Query{Tag: "script", ID: "search-result-template-" + tc.id})
		if tpl == nil {
			t.Fatalf("missing #search-result-template-%s", tc.id)
		}
		frag := testkit.ParseHTML(tpl.Text())
		p := frag.FindOne(testkit.Query{Tag: "p"})
		if p == nil {
			t.Fatalf("%s: missing snippet <p> in template %q", tc.id, tpl.Text())
		}
		if !p.HasClass(tc.want) {
			t.Errorf("%s: snippet <p> class = %q, want %s", tc.id, p.Attr("class"), tc.want)
		}
	}
}

func TestSearchIndexJSONOmitsEmptyAndNullContents(t *testing.T) {
	t.Parallel()

	type indexEntry struct {
		Title      string   `json:"title"`
		Permalink  string   `json:"permalink"`
		Contents   *string  `json:"contents"`
		Tags       []string `json:"tags"`
		Categories []string `json:"categories"`
	}

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":          "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hero Only\"\n+++\n",
		"content/search/index.md":         "+++\nfragment = \"search\"\nweight = 100\ntitle = \"Search\"\n+++\n",
		"content/subscription/index.md":   "+++\ntitle = \"Payment\"\n+++\n",
		"content/subscription/contact.md": "+++\nfragment = \"item\"\nweight = 10\ntitle = \"Contact\"\n+++\nItem fragment body text.\n",
		"content/empty-body/index.md":     "+++\ntitle = \"Empty Body\"\n+++\n",
		"content/empty-body/content.md":   "+++\nfragment = \"content\"\nweight = 10\n+++\n   \n\t  \n",
		"content/hidden-only/index.md":    "+++\ntitle = \"Hidden Only\"\n+++\n",
		"content/hidden-only/hidden.md":   "+++\nfragment = \"content\"\nweight = 10\nhide = true\n+++\nHidden searchable body.\n",
		"content/hidden-only/disabled.md": "+++\nfragment = \"content\"\nweight = 20\ndisabled = true\n+++\nDisabled searchable body.\n",
		"content/multi-content/index.md":  "+++\ntitle = \"Multi Content\"\ntags = [\"fallback-tag\"]\n+++\n",
		"content/multi-content/first.md":  "+++\nfragment = \"content\"\nweight = 10\ncategories = [\"cat-first\"]\n+++\n   \n",
		"content/multi-content/second.md": "+++\nfragment = \"content\"\nweight = 20\n+++\n  Second fragment searchable text  \n",
		"content/article/index.md":        "+++\ntitle = \"Real Article\"\ntags = [\"go\"]\ncategories = [\"docs\"]\n+++\n",
		"content/article/content.md":      "+++\nfragment = \"content\"\nweight = 10\n+++\nNormal searchable article body.\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))

	raw := testkit.ReadPublicFile(t, pub, "index.json")
	var entries []indexEntry
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		t.Fatalf("failed to parse index.json: %v\nraw: %s", err, raw)
	}

	byURL := make(map[string]indexEntry, len(entries))
	for _, e := range entries {
		if e.Contents == nil || strings.TrimSpace(*e.Contents) == "" {
			t.Fatalf("index.json emitted null or empty contents entry: %+v", e)
		}
		byURL[e.Permalink] = e
	}

	for _, absent := range []string{
		"https://example.test/",
		"https://example.test/search/",
		"https://example.test/subscription/",
		"https://example.test/empty-body/",
		"https://example.test/hidden-only/",
	} {
		if e, ok := byURL[absent]; ok {
			t.Fatalf("expected %s to be omitted from index.json, got %+v", absent, e)
		}
	}

	article, ok := byURL["https://example.test/article/"]
	if !ok {
		t.Fatalf("expected /article/ in index.json, got %s", raw)
	}
	if article.Title != "Real Article" ||
		*article.Contents != "Normal searchable article body." ||
		!slices.Equal(article.Tags, []string{"go"}) ||
		!slices.Equal(article.Categories, []string{"docs"}) {
		t.Fatalf("unexpected /article/ entry: %+v (contents=%q)", article, *article.Contents)
	}

	multi, ok := byURL["https://example.test/multi-content/"]
	if !ok {
		t.Fatalf("expected /multi-content/ in index.json, got %s", raw)
	}
	if *multi.Contents != "Second fragment searchable text" ||
		!slices.Equal(multi.Tags, []string{"fallback-tag"}) ||
		!slices.Equal(multi.Categories, []string{"cat-first"}) {
		t.Fatalf("unexpected /multi-content/ entry: %+v (contents=%q)", multi, *multi.Contents)
	}

	emptyPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/search/index.md": "+++\nfragment = \"search\"\nweight = 100\ntitle = \"Search\"\n+++\n",
	}, testkit.WithExtraConfig("\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n"))
	emptyRaw := strings.TrimSpace(testkit.ReadPublicFile(t, emptyPub, "index.json"))
	if emptyRaw != "[]" {
		t.Fatalf("expected empty index.json to be \"[]\", got %q", emptyRaw)
	}
}

func TestSearchMinMatchCharLengthConfig(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/_index/nav.md":    "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"B\"\n+++\n",
		"content/_index/search1.md": "+++\nfragment = \"search\"\nweight = 10\nmin_match_char_length = 4\n+++\n",
		"content/_index/search2.md": "+++\nfragment = \"search\"\nweight = 20\n+++\n",
		"content/_index/search3.md": "+++\nfragment = \"search\"\nweight = 30\nmin_match_char_length = \"bad\"\n+++\n",
		"content/navovr/index.md":   "+++\ntitle = \"NavOvr\"\n+++\n",
		"content/navovr/nav.md":     "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\nsearch_min_match_char_length = 5\n[asset]\n  text = \"B\"\n+++\n",
	}, testkit.WithExtraConfig("\n[params.search]\n  min_match_char_length = 3\n"))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	if !strings.Contains(html, `var fragmentName = "search1";`) || !strings.Contains(html, "minMatchCharLength: 4,") {
		t.Fatalf("expected search1 to emit minMatchCharLength: 4")
	}
	if strings.Count(html, "minMatchCharLength: 3,") != 2 {
		t.Fatalf("expected nav and search2 to inherit site minMatchCharLength: 3, got count=%d", strings.Count(html, "minMatchCharLength: 3,"))
	}
	if strings.Contains(html, "minMatchCharLength: bad") {
		t.Fatalf("expected invalid min_match_char_length to be ignored")
	}
	navOvrHTML := testkit.ReadPublicFile(t, pub, "navovr/index.html")
	if !strings.Contains(navOvrHTML, "minMatchCharLength: 5,") {
		t.Fatalf("expected navovr to emit minMatchCharLength: 5")
	}
}
