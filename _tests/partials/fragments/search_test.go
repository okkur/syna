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
		"content/chrome-only/index.md":    "+++\ntitle = \"Chrome Only\"\n+++\n",
		"content/chrome-only/footer.md":   "+++\nfragment = \"footer\"\nweight = 10\ntitle = \"Footer Title\"\n+++\nFooter body.\n",
		"content/chrome-only/cookie.md":   "+++\nfragment = \"cookie\"\nweight = 20\nposition = \"static\"\n+++\nCookie notice.\n",
		"content/chrome-only/config.md":   "+++\nfragment = \"config\"\nweight = 30\n+++\n",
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
		"https://example.test/search/",
		"https://example.test/empty-body/",
		"https://example.test/hidden-only/",
		"https://example.test/chrome-only/",
	} {
		if e, ok := byURL[absent]; ok {
			t.Fatalf("expected %s to be omitted from index.json, got %+v", absent, e)
		}
	}

	home, ok := byURL["https://example.test/"]
	if !ok || !strings.Contains(*home.Contents, "Hero Only") {
		t.Fatalf("expected hero-only homepage to be indexed, got %+v", home)
	}
	sub, ok := byURL["https://example.test/subscription/"]
	if !ok || !strings.Contains(*sub.Contents, "Item fragment body text.") {
		t.Fatalf("expected item-only /subscription/ to be indexed, got %+v", sub)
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

func TestSearchIndexJSONIndexesDisplayFragmentsAndSubitems(t *testing.T) {
	t.Parallel()

	langCfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n" +
		"[languages]\n" +
		"  [languages.en]\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    locale = \"de-DE\"\n    weight = 2\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Landing\"\n+++\n",
		"content/_index.de.md":          "+++\ntitle = \"Startseite\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/index.de.md":    "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":        "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HERO_MARKER\"\nsubtitle = \"HERO_SUB_MARKER\"\n+++\n",
		"content/_index/header.md":      "+++\nfragment = \"header\"\nweight = 15\ntitle = \"HEADER_MARKER\"\n+++\n",
		"content/_index/item.md":        "+++\nfragment = \"item\"\nweight = 20\ntitle = \"ITEM_MARKER\"\npre = \"PRE_MARKER\"\npost = \"POST_MARKER\"\n+++\nITEM_BODY_MARKER\n",
		"content/_index/items.md":       "+++\nfragment = \"items\"\nweight = 25\ntitle = \"ITEMS_MARKER\"\n+++\n",
		"content/_index/items/i1.md":    "+++\nweight = 10\ntitle = \"SUB_ITEM_EN\"\n+++\nSUB_ITEM_BODY\n",
		"content/_index/items/i1.de.md": "+++\nweight = 10\ntitle = \"SUB_ITEM_DE\"\n+++\nSUB_ITEM_BODY_DE\n",
		"content/_index/items/i2.md":    "+++\nweight = 20\ntitle = \"TOMBSTONED_EN\"\n+++\n",
		"content/_index/items/i2.de.md": "+++\nweight = 20\nhide = true\n+++\n",
		"content/_index/items/i3.md":    "+++\nweight = 30\ndisabled = true\ntitle = \"DISABLED_SUB_ITEM\"\n+++\n",
		"content/_index/faq.md":         "+++\nfragment = \"faq\"\nweight = 30\ntitle = \"FAQ_MARKER\"\n+++\n",
		"content/_index/faq/q1.md":      "+++\nweight = 10\ntitle = \"FAQ_Q1\"\n+++\nFAQ_A1\n",
		"content/_index/member.md":      "+++\nfragment = \"member\"\nweight = 35\ntitle = \"MEMBER_MARKER\"\n+++\n",
		"content/_index/member/m1.md":   "+++\nweight = 10\ntitle = \"Jane\"\nposition = \"MEMBER_ROLE\"\ncompany = \"MEMBER_CO\"\nscope = [\"MEMBER_SCOPE\"]\n+++\nMEMBER_BIO\n",
		"content/_index/author.md":      "+++\nfragment = \"author\"\nweight = 40\nname = \"AUTHOR_NAME\"\nposition = \"AUTHOR_ROLE\"\n+++\nAUTHOR_BIO\n",
		"content/_index/stats_in.md":    "+++\nfragment = \"stats\"\nweight = 45\ntitle = \"STATS_INLINE\"\n[[metrics]]\n  prefix = \"$\"\n  value = \"99\"\n  suffix = \"%\"\n  label = \"STAT_LBL\"\n  description = \"STAT_DESC\"\n+++\n",
		"content/_index/stats_sub/index.md": "+++\nfragment = \"stats\"\nweight = 46\ntitle = \"STATS_SUB\"\n+++\n",
		"content/_index/stats_sub/s1.md": "+++\nweight = 10\nvalue = \"42\"\nlabel = \"SUB_STAT_LBL\"\ndescription = \"SUB_STAT_DESC\"\n+++\n",
		"content/_index/port/index.md":  "+++\nfragment = \"portfolio\"\nweight = 50\ntitle = \"PORT_MARKER\"\n+++\n",
		"content/_index/port/p1.md":     "+++\nweight = 10\ntitle = \"PORT_P1\"\nsubtitle = \"PORT_SUB\"\n[[labels]]\n  title = \"PORT_LBL\"\n+++\nPORT_BODY\n",
		"content/_index/pricing/index.md": "+++\nfragment = \"pricing\"\nweight = 55\ntitle = \"PRICE_MARKER\"\n+++\n",
		"content/_index/pricing/pl1.md": "+++\nweight = 10\ntitle = \"PLAN_PRO\"\nprice = \"$19\"\n[[features]]\n  text = \"PLAN_FEAT\"\n+++\n",
		"content/_index/car/index.md":   "+++\nfragment = \"carousel\"\nweight = 60\ntitle = \"CAR_MARKER\"\n+++\n",
		"content/_index/car/s1.md":      "+++\nweight = 10\ntitle = \"SLIDE_ONE\"\n+++\nSLIDE_BODY\n",
		"content/_index/buttons.md":     "+++\nfragment = \"buttons\"\nweight = 65\ntitle = \"BTN_MARKER\"\n[[buttons]]\n  text = \"BTN_TEXT\"\n  url = \"#top\"\n+++\n",
		"content/_index/contact.md":     "+++\nfragment = \"contact\"\nweight = 70\ntitle = \"CONTACT_MARKER\"\n+++\nCONTACT_BODY\n",
		"content/_index/table.md":       "+++\nfragment = \"table\"\nweight = 75\ntitle = \"TABLE_MARKER\"\n[header]\n  [[header.values]]\n    text = \"TBL_HDR\"\n[[rows]]\n  [[rows.values]]\n    text = \"TBL_CELL\"\n+++\n",
	}, testkit.WithExtraConfig(langCfg))

	enJSON := testkit.ReadPublicFile(t, pub, "index.json")
	for _, want := range []string{
		"HERO_MARKER", "HERO_SUB_MARKER", "HEADER_MARKER",
		"ITEM_MARKER", "PRE_MARKER", "POST_MARKER", "ITEM_BODY_MARKER",
		"ITEMS_MARKER", "SUB_ITEM_EN", "SUB_ITEM_BODY", "TOMBSTONED_EN",
		"FAQ_MARKER", "FAQ_Q1", "FAQ_A1",
		"MEMBER_MARKER", "MEMBER_ROLE", "MEMBER_CO", "MEMBER_SCOPE", "MEMBER_BIO",
		"AUTHOR_NAME", "AUTHOR_ROLE", "AUTHOR_BIO",
		"STATS_INLINE", "$99%", "STAT_LBL", "STAT_DESC",
		"STATS_SUB", "42", "SUB_STAT_LBL", "SUB_STAT_DESC",
		"PORT_MARKER", "PORT_P1", "PORT_SUB", "PORT_LBL", "PORT_BODY",
		"PRICE_MARKER", "PLAN_PRO", "$19", "PLAN_FEAT",
		"CAR_MARKER", "SLIDE_ONE", "SLIDE_BODY",
		"BTN_MARKER", "BTN_TEXT", "CONTACT_MARKER", "CONTACT_BODY",
		"TABLE_MARKER", "TBL_HDR", "TBL_CELL",
	} {
		if !strings.Contains(enJSON, want) {
			t.Errorf("EN index.json missing %q", want)
		}
	}
	if strings.Contains(enJSON, "DISABLED_SUB_ITEM") {
		t.Errorf("EN index.json should omit DISABLED_SUB_ITEM")
	}

	deJSON := testkit.ReadPublicFile(t, pub, "de/index.json")
	if !strings.Contains(deJSON, "SUB_ITEM_DE") || strings.Contains(deJSON, "SUB_ITEM_EN") {
		t.Errorf("DE index.json should prefer SUB_ITEM_DE over SUB_ITEM_EN")
	}
	if strings.Contains(deJSON, "TOMBSTONED_EN") {
		t.Errorf("DE index.json should respect hide=true tombstone on i2.de.md")
	}
}
