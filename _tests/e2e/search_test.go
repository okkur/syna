package e2e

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

func assertSearchResults(t *testing.T, b *testkit.BrowserSession, resultsSel, query, wantPathSubstr, wantTitleSubstr string) {
	t.Helper()
	var results []struct {
		Href     string   `json:"href"`
		Pathname string   `json:"pathname"`
		Title    string   `json:"title"`
		Marks    []string `json:"marks"`
	}
	js := fmt.Sprintf(`Array.from(document.querySelectorAll(%q)).map(el => ({
		href: el.getAttribute('href') || '',
		pathname: new URL(el.href, window.location.origin).pathname,
		title: (el.querySelector('h5, .h5')?.textContent || '').trim(),
		marks: Array.from(el.querySelectorAll('mark')).map(m => (m.textContent || '').trim())
	}))`, resultsSel+" .result")
	b.Eval(js, &results)

	if len(results) == 0 {
		t.Fatalf("%s: expected at least 1 search result for %q", resultsSel, query)
	}
	totalMarks := 0
	matchedTarget := false
	for i, r := range results {
		if r.Href == "" {
			t.Fatalf("%s result[%d]: empty href", resultsSel, i)
		}
		if r.Title == "" {
			t.Fatalf("%s result[%d] (%s): empty title", resultsSel, i, r.Href)
		}
		for _, m := range r.Marks {
			totalMarks++
			if !strings.EqualFold(m, query) {
				t.Fatalf("%s result[%d] (%s): <mark> text = %q, want case-insensitive %q", resultsSel, i, r.Href, m, query)
			}
		}
		if strings.Contains(r.Pathname, wantPathSubstr) && strings.Contains(strings.ToLower(r.Title), strings.ToLower(wantTitleSubstr)) {
			matchedTarget = true
		}
	}
	if totalMarks == 0 {
		t.Fatalf("%s: expected at least 1 <mark> highlight for %q, results=%+v", resultsSel, query, results)
	}
	if !matchedTarget {
		t.Fatalf("%s: no result with pathname containing %q and title containing %q in %+v", resultsSel, wantPathSubstr, wantTitleSubstr, results)
	}
}

func TestSearch(t *testing.T) {
	t.Run("NavFragmentSearchAndNoMatches", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		b.WaitHidden(".search-results-container")
		b.Type("#search-query-nav", "installation")
		b.WaitVisible(".search-results-container")
		b.WaitCountGreaterThan("#search-results-nav .result", 0)
		b.WaitCountGreaterThan("#search-results-nav .result mark", 0)
		assertSearchResults(t, b, "#search-results-nav", "installation", "/docs/installation/", "installation")

		var navContrast struct {
			HasTextBody      bool    `json:"hasTextBody"`
			HasTextSecondary bool    `json:"hasTextSecondary"`
			SnippetColor     string  `json:"snippetColor"`
			SnippetBg        string  `json:"snippetBg"`
			SnippetRatio     float64 `json:"snippetRatio"`
			H5Color          string  `json:"h5Color"`
			H5Ratio          float64 `json:"h5Ratio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const a = document.querySelector('#search-results-nav a.result');
			const h5 = a.querySelector('h5, .h5');
			const p = a.querySelector('p');
			const pBg = effectiveBg(p);
			const pFg = blend(parseRGBA(getComputedStyle(p).color), pBg);
			const h5Bg = effectiveBg(h5);
			const h5Fg = blend(parseRGBA(getComputedStyle(h5).color), h5Bg);
			return {
				hasTextBody: p.classList.contains('text-body'),
				hasTextSecondary: p.classList.contains('text-secondary'),
				snippetColor: getComputedStyle(p).color,
				snippetBg: `+"`rgb(${Math.round(pBg[0])}, ${Math.round(pBg[1])}, ${Math.round(pBg[2])})`"+`,
				snippetRatio: ratio(pFg, pBg),
				h5Color: getComputedStyle(h5).color,
				h5Ratio: ratio(h5Fg, h5Bg),
			};
		})()`, &navContrast)
		if !navContrast.HasTextBody || navContrast.HasTextSecondary ||
			navContrast.SnippetColor != "rgb(33, 37, 41)" ||
			navContrast.SnippetBg != "rgb(255, 255, 255)" ||
			navContrast.SnippetRatio < 4.5 ||
			navContrast.H5Ratio < 4.5 {
			t.Fatalf("navbar search dropdown contrast check failed: %+v", navContrast)
		}

		b.Clear("#search-query-nav")
		b.Type("#search-query-nav", "zzzznonexistentquery")
		b.WaitCount("#search-results-nav .result", 0)
		b.WaitTextContains("#search-results-nav", "No matches found")

		var noMatchRatio float64
		b.Eval(`(() => {`+contrastHelpersJS+`
			const p = document.querySelector('#search-results-nav p');
			const bg = effectiveBg(p);
			const fg = blend(parseRGBA(getComputedStyle(p).color), bg);
			return ratio(fg, bg);
		})()`, &noMatchRatio)
		if noMatchRatio < 4.5 {
			t.Fatalf("navbar search no-matches contrast ratio = %.2f, want >= 4.5", noMatchRatio)
		}
	})

	t.Run("SearchFragmentAndNoMatches", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/search/")

		b.WaitCount("#search-results-index .result", 0)
		b.Type("#search-query-index", "installation")
		b.WaitCountGreaterThan("#search-results-index .result", 0)
		b.WaitCountGreaterThan("#search-results-index .result mark", 0)
		assertSearchResults(t, b, "#search-results-index", "installation", "/docs/installation/", "installation")

		var indexContrast struct {
			H5Color      string  `json:"h5Color"`
			H5Ratio      float64 `json:"h5Ratio"`
			SnippetRatio float64 `json:"snippetRatio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const h5 = document.querySelector('#search-results-index .result .h5');
			const p = document.querySelector('#search-results-index .result p');
			const h5Bg = effectiveBg(h5);
			const h5Fg = blend(parseRGBA(getComputedStyle(h5).color), h5Bg);
			const pBg = effectiveBg(p);
			const pFg = blend(parseRGBA(getComputedStyle(p).color), pBg);
			return {
				h5Color: getComputedStyle(h5).color,
				h5Ratio: ratio(h5Fg, h5Bg),
				snippetRatio: ratio(pFg, pBg),
			};
		})()`, &indexContrast)
		if indexContrast.H5Ratio < 4.5 || indexContrast.SnippetRatio < 4.5 {
			t.Fatalf("/search/ (bg-light under body.bg-secondary) contrast check failed: %+v", indexContrast)
		}

		b.Clear("#search-query-index")
		b.Type("#search-query-index", "zzzznonexistentquery")
		b.WaitCount("#search-results-index .result", 0)
		b.WaitTextContains("#search-results-index", "No matches found")
	})

	t.Run("NavFragmentOnSubpages", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/about/")

		b.WaitHidden(".search-results-container")
		b.Eval(`(() => {
			window.__fetchUrls = [];
			const origFetch = window.fetch;
			window.fetch = function(input, init) {
				window.__fetchUrls.push(String(typeof input === 'string' ? input : input.url));
				return origFetch.call(this, input, init);
			};
		})()`, nil)
		b.Type("#search-query-nav", "installation")
		b.WaitVisible(".search-results-container")
		b.WaitCountGreaterThan("#search-results-nav .result", 0)
		b.WaitCountGreaterThan("#search-results-nav .result mark", 0)
		assertSearchResults(t, b, "#search-results-nav", "installation", "/docs/installation/", "installation")

		var urls []string
		b.Eval("window.__fetchUrls", &urls)
		if !slices.Contains(urls, "/index.json") {
			t.Fatalf("/about/ search did not fetch /index.json: %v", urls)
		}
		for _, u := range urls {
			if strings.HasSuffix(u, "/about/index.json") {
				t.Fatalf("/about/ search unexpectedly fetched %s", u)
			}
		}

		// Clearing navbar input hides .search-results-container
		b.Clear("#search-query-nav")
		b.WaitNotHasClass(".search-results-container", "show")
	})

	t.Run("SearchFragmentOnSubpageFetchesRootIndexJSON", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/fragments/search/")
		b.WaitCount("#search-query-search", 1)

		b.Eval(`(() => {
			window.__fetchUrls = [];
			const origFetch = window.fetch;
			window.fetch = function(input, init) {
				window.__fetchUrls.push(String(typeof input === 'string' ? input : input.url));
				return origFetch.call(this, input, init);
			};
		})()`, nil)
		b.Type("#search-query-search", "hero")
		b.WaitCountGreaterThan("#search-results-search .result", 0)
		b.WaitCountGreaterThan("#search-results-search .result mark", 0)
		assertSearchResults(t, b, "#search-results-search", "hero", "/fragments/hero/", "hero")

		var secContrast struct {
			H5Color string  `json:"h5Color"`
			H5Ratio float64 `json:"h5Ratio"`
		}
		b.Eval(`(() => {`+contrastHelpersJS+`
			const h5 = document.querySelector('#search-results-search .result .h5');
			const bg = effectiveBg(h5);
			const fg = blend(parseRGBA(getComputedStyle(h5).color), bg);
			return { h5Color: getComputedStyle(h5).color, h5Ratio: ratio(fg, bg) };
		})()`, &secContrast)
		// exampleSite/config*.toml overrides secondary to #868e96 (--syna-on-secondary: #212529).
		if secContrast.H5Color != "rgb(33, 37, 41)" || secContrast.H5Ratio < 4.5 {
			t.Fatalf("/fragments/search/ (bg-secondary) contrast check failed: %+v", secContrast)
		}

		var urls []string
		b.Eval("window.__fetchUrls", &urls)
		if !slices.Contains(urls, "/index.json") {
			t.Fatalf("/fragments/search/ did not fetch /index.json: %v", urls)
		}
		for _, u := range urls {
			if strings.HasSuffix(u, "/fragments/index.json") {
				t.Fatalf("/fragments/search/ unexpectedly fetched %s", u)
			}
		}
	})

	t.Run("SearchURLQueryParamAndEmptyReset", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/search/?s=hero")

		b.WaitValue("#search-query-index", "hero")
		b.WaitCountGreaterThan("#search-results-index .result", 0)
		b.WaitCountGreaterThan("#search-results-index .result mark", 0)
		assertSearchResults(t, b, "#search-results-index", "hero", "/fragments/hero/", "hero")

		b.Clear("#search-query-index")
		b.WaitTextContains("#search-results-index", "Please enter a word or phrase above")
	})

	t.Run("NavbarZIndexAboveNextSectionOverlay", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")
		b.Type("#search-query-nav", "Syna")
		b.WaitVisible(".search-results-container")
		b.WaitCountGreaterThan("#search-results-nav .result", 0)

		var res struct {
			ZIndex int  `json:"zIndex"`
			HitOK  bool `json:"hitOK"`
		}
		b.Eval(`(() => {
			const nav = document.querySelector('nav[role="navigation"]');
			const box = document.querySelector('.search-results-container.show');
			const r = box.getBoundingClientRect();
			const hit = document.elementFromPoint(r.left + r.width / 2, r.top + Math.min(20, r.height / 2));
			return {
				zIndex: parseInt(getComputedStyle(nav).zIndex, 10) || 0,
				hitOK: Boolean(hit && box.contains(hit)),
			};
		})()`, &res)
		if res.ZIndex < 1000 || !res.HitOK {
			t.Fatalf("navbar z-index/overlay check failed: %+v", res)
		}
	})
}

func TestSearchUnderSubpathBaseURL(t *testing.T) {
	srv := buildAndServeE2ESite(t, "sub", map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":   "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"SUB_BRAND\"\n+++\n",
		"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
		"content/search/index.md":  "+++\ntitle = \"Search\"\n+++\n",
		"content/search/search.md": "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		"content/docs/guide/index.md":   "+++\ntitle = \"Subpath Guide\"\n+++\n",
		"content/docs/guide/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nSubpathUniqueSearchToken\n",
	}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

	t.Run("NavSearchOnSubpathSubpage", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/sub/docs/guide/")
		b.Eval(`(() => {
			window.__fetchUrls = [];
			const origFetch = window.fetch;
			window.fetch = function(input, init) {
				window.__fetchUrls.push(String(typeof input === 'string' ? input : input.url));
				return origFetch.call(this, input, init);
			};
		})()`, nil)
		b.Type("#search-query-nav", "SubpathUniqueSearchToken")
		b.WaitCountGreaterThan("#search-results-nav .result", 0)
		assertSearchResults(t, b, "#search-results-nav", "SubpathUniqueSearchToken", "/sub/docs/guide/", "Subpath Guide")

		var urls []string
		b.Eval(`window.__fetchUrls`, &urls)
		if !slices.Contains(urls, "/sub/index.json") {
			t.Fatalf("expected /sub/index.json fetch, got %v", urls)
		}
		for _, u := range urls {
			if u == "/index.json" || strings.HasSuffix(u, "/docs/guide/index.json") {
				t.Fatalf("unexpected subpath search fetch: %s", u)
			}
		}
	})

	t.Run("SearchFragmentAndNavbarBrandFallback", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/sub/search/")

		var brandPath string
		b.Eval(`new URL(document.querySelector('.navbar-brand').href, window.location.origin).pathname`, &brandPath)
		if brandPath != "/sub/" {
			t.Fatalf(".navbar-brand pathname = %q, want /sub/", brandPath)
		}

		b.Eval(`(() => {
			window.__fetchUrls = [];
			const origFetch = window.fetch;
			window.fetch = function(input, init) {
				window.__fetchUrls.push(String(typeof input === 'string' ? input : input.url));
				return origFetch.call(this, input, init);
			};
		})()`, nil)
		b.Type("#search-query-search", "SubpathUniqueSearchToken")
		b.WaitCountGreaterThan("#search-results-search .result", 0)
		assertSearchResults(t, b, "#search-results-search", "SubpathUniqueSearchToken", "/sub/docs/guide/", "Subpath Guide")

		var urls []string
		b.Eval(`window.__fetchUrls`, &urls)
		if !slices.Contains(urls, "/sub/index.json") {
			t.Fatalf("expected /sub/index.json fetch on /sub/search/, got %v", urls)
		}
	})
}

func TestSearchSecurityRegexQueryParamAnd404(t *testing.T) {
	t.Run("EscapesXSSRegexCharsAndDollarLiterals", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/search.md": "+++\nfragment = \"search\"\nweight = 10\n+++\n",
			"content/posts/xss.md":     "+++\nfragment = \"content\"\ntitle = 'Price $19 $& <img src=x onerror=window.__xss=1>'\ntags = ['<script>window.__xss=2</script>']\n+++\nContent mentions c++ and [brackets] and $19 literal, plus a -> b and \"quoted\" & text.\n",
		}, "\n[markup.goldmark.renderer]\n  unsafe = true\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		// Unrelated param ending in "s=" must not populate search input
		b.Visit("/?focus=hello")
		b.WaitValue("#search-query-search", "")

		// XSS in query param must not execute and must be escaped
		b.Visit("/?s=%3Cimg%20src%3Dx%20onerror%3Dwindow.__xss%3D9%3E")
		b.WaitCount("#search-results-search .result", 1)
		var xss bool
		b.Eval(`Boolean(window.__xss)`, &xss)
		if xss {
			t.Fatal("XSS payload executed via search query")
		}

		// Indexed XSS payload & regex metacharacters & $19/$& literal preservation
		b.Clear("#search-query-search")
		b.Type("#search-query-search", "mentions")
		b.WaitCount("#search-results-search .result", 1)
		var res struct {
			Title string `json:"title"`
			Text  string `json:"text"`
			XSS   bool   `json:"xss"`
		}
		b.Eval(`(() => ({
			title: document.querySelector('#search-results-search .result .h5')?.textContent || '',
			text: document.querySelector('#search-results-search .result')?.textContent || '',
			xss: Boolean(window.__xss),
		}))()`, &res)
		if res.XSS {
			t.Fatal("XSS payload executed from indexed search content")
		}
		if !strings.Contains(res.Title, "$19 $& <img") {
			t.Fatalf("expected literal $19 $& <img in title, got %q", res.Title)
		}
		if !strings.Contains(res.Text, "a -> b") || strings.Contains(res.Text, "-&gt;") || strings.Contains(res.Text, "&#34;") {
			t.Fatalf("expected unescaped 'a -> b' without double-escaped entities in snippet, got %q", res.Text)
		}

		// Regex metacharacters must not throw SyntaxError
		for _, q := range []string{"[foo", "c++", "(test)"} {
			b.Clear("#search-query-search")
			b.Type("#search-query-search", q)
		}
	})

	t.Run("MissingIndexJSONFailsCleanly", func(t *testing.T) {
		// Missing index.json must fail cleanly with zero unhandled rejections
		noIdxSrv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":        "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":  "+++\nheadless = true\n+++\n",
			"content/_index/search.md": "+++\nfragment = \"search\"\nweight = 10\n+++\n",
		}, "")
		b2 := testkit.NewSession(t, sharedDriver, noIdxSrv)
		b2.Visit("/")
		b2.Type("#search-query-search", "hello")
		b2.WaitTextContains("#search-results-search", "No matches found")
	})

	t.Run("IndexJSONFetchedOnceDuringRapidTyping", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")
		b.Eval(`(() => {
			performance.clearResourceTimings();
			const inp = document.querySelector('#search-query-nav');
			['inst', 'insta', 'instal', 'install', 'installa', 'installation'].forEach((val) => {
				inp.value = val;
				inp.dispatchEvent(new Event('input', { bubbles: true }));
			});
		})()`, nil)
		b.WaitCountGreaterThan("#nav .search-results-container a.result", 0)
		var fetchCount int
		b.Eval(`performance.getEntriesByType('resource').filter(e => /\/index\.json$/.test(e.name)).length`, &fetchCount)
		if fetchCount != 1 {
			t.Fatalf("expected index.json to be fetched exactly once during rapid typing, got %d", fetchCount)
		}
	})

	t.Run("HighlightDoesNotCorruptEntities", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/search.md":  "+++\nfragment = \"search\"\nweight = 10\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Quotes\"\n+++\nHello \"quoted\" world & 5 < 10\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Type("#search-query-search", "quot")
		b.WaitCountGreaterThan("#search-results-search a.result", 0)
		var res struct {
			HTML        string `json:"html"`
			Text        string `json:"text"`
			ScriptCount int    `json:"scriptCount"`
		}
		b.Eval(`(() => {
			const el = document.querySelector('#search-results-search');
			return {
				html: el.innerHTML,
				text: el.textContent || '',
				scriptCount: el.querySelectorAll('script').length,
			};
		})()`, &res)
		if res.ScriptCount != 0 {
			t.Fatalf("search highlight injected <script>: %s", res.HTML)
		}
		if strings.Contains(res.HTML, "&<mark>quot</mark>;") {
			t.Fatalf("search highlight corrupted HTML entity: %s", res.HTML)
		}
		if !strings.Contains(strings.ToLower(res.HTML), "<mark>quot</mark>") ||
			!strings.Contains(res.HTML, "&amp; 5 &lt; 10") ||
			!strings.Contains(strings.ToLower(res.Text), "quoted") {
			t.Fatalf("expected clean <mark>quot</mark> and escaped entities, got html=%s text=%q", res.HTML, res.Text)
		}
	})
}

func TestSearchResultContrastAcrossBackgrounds(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":                  "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":            "+++\nheadless = true\n+++\n",
		"content/_index/search-white.md":     "+++\nfragment = \"search\"\nweight = 10\nbackground = \"white\"\n+++\n",
		"content/_index/search-light.md":     "+++\nfragment = \"search\"\nweight = 20\nbackground = \"light\"\n+++\n",
		"content/_index/search-secondary.md": "+++\nfragment = \"search\"\nweight = 30\nbackground = \"secondary\"\n+++\n",
		"content/_index/search-dark.md":      "+++\nfragment = \"search\"\nweight = 40\nbackground = \"dark\"\n+++\n",
		"content/_index/search-black.md":     "+++\nfragment = \"search\"\nweight = 45\nbackground = \"black\"\n+++\n",
		"content/_index/search-primary.md":   "+++\nfragment = \"search\"\nweight = 50\nbackground = \"primary\"\n+++\n",
		"content/posts/gometa.md":            "+++\nfragment = \"content\"\ntitle = \"Gometa\"\ntags = [\"meta\"]\ncategories = [\"docs\"]\n+++\nHost Path Gometa\n",
	}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

	t.Run("BodySecondaryDoesNotLeakIntoLightOrWhiteSearchFragments", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/?s=Gometa")

		for _, id := range []string{"search-white", "search-light", "search-secondary", "search-dark", "search-black", "search-primary"} {
			b.WaitCount(fmt.Sprintf("#search-results-%s .result", id), 1)
		}

		type check struct {
			ID           string  `json:"id"`
			BodyClass    string  `json:"bodyClass"`
			H5Color      string  `json:"h5Color"`
			H5Ratio      float64 `json:"h5Ratio"`
			LinkColor    string  `json:"linkColor"`
			SnippetRatio float64 `json:"snippetRatio"`
			TagsRatio    float64 `json:"tagsRatio"`
			CatsRatio    float64 `json:"catsRatio"`
		}
		var checks []check
		b.Eval(`(() => {`+contrastHelpersJS+`
			const ids = ['search-white', 'search-light', 'search-secondary', 'search-dark', 'search-black', 'search-primary'];
			return ids.map(id => {
				const a = document.querySelector('#search-results-' + id + ' a.result');
				const h5 = a.querySelector('h5, .h5');
				const ps = a.querySelectorAll('p');
				const calc = el => {
					const bg = effectiveBg(el);
					return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
				};
				return {
					id,
					bodyClass: document.body.className,
					h5Color: getComputedStyle(h5).color,
					h5Ratio: calc(h5),
					linkColor: getComputedStyle(a).color,
					snippetRatio: calc(ps[0]),
					tagsRatio: calc(ps[1]),
					catsRatio: calc(ps[2]),
				};
			});
		})()`, &checks)

		for _, c := range checks {
			if c.BodyClass != "bg-secondary" {
				t.Fatalf("expected default body class bg-secondary, got %q", c.BodyClass)
			}
			switch c.ID {
			case "search-white", "search-light":
				if c.H5Ratio < 4.5 {
					t.Errorf("%s: h5 contrast ratio = %.2f, want >= 4.5 (color=%q)", c.ID, c.H5Ratio, c.H5Color)
				}
				if c.SnippetRatio < 4.5 {
					t.Errorf("%s: snippet contrast ratio = %.2f, want >= 4.5", c.ID, c.SnippetRatio)
				}
			case "search-secondary", "search-dark", "search-black", "search-primary":
				if c.H5Color != "rgb(255, 255, 255)" {
					t.Errorf("%s: h5 color = %q, want rgb(255, 255, 255)", c.ID, c.H5Color)
				}
				if c.LinkColor != "rgb(255, 255, 255)" {
					t.Errorf("%s: a.result color = %q, want rgb(255, 255, 255)", c.ID, c.LinkColor)
				}
				if c.H5Ratio < 4.5 || c.TagsRatio < 4.5 || c.CatsRatio < 4.5 {
					t.Errorf("%s: expected >= 4.5 contrast for h5/tags/cats, got %+v", c.ID, c)
				}
			}
		}
	})

	t.Run("NavSearchDropdownContrastAcrossAllNavBackgrounds", func(t *testing.T) {
		navSrv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/nav-dark.md":      "+++\nfragment = \"nav\"\nweight = 10\nsearch = true\nbackground = \"dark\"\n+++\n",
			"content/_index/nav-black.md":     "+++\nfragment = \"nav\"\nweight = 15\nsearch = true\nbackground = \"black\"\n+++\n",
			"content/_index/nav-secondary.md": "+++\nfragment = \"nav\"\nweight = 20\nsearch = true\nbackground = \"secondary\"\n+++\n",
			"content/_index/nav-primary.md": "+++\nfragment = \"nav\"\nweight = 30\nsearch = true\nbackground = \"primary\"\n+++\n",
			"content/_index/nav-light.md":   "+++\nfragment = \"nav\"\nweight = 40\nsearch = true\nbackground = \"light\"\n+++\n",
			"content/_index/nav-white.md":   "+++\nfragment = \"nav\"\nweight = 50\nsearch = true\nbackground = \"white\"\n+++\n",
			"content/posts/gometa.md":       "+++\nfragment = \"content\"\ntitle = \"Gometa\"\ntags = [\"meta\"]\ncategories = [\"docs\"]\n+++\nHost Path Gometa\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

		b := testkit.NewSession(t, sharedDriver, navSrv)
		b.Visit("/")

		for _, id := range []string{"nav-dark", "nav-black", "nav-secondary", "nav-primary", "nav-light", "nav-white"} {
			b.Type("#search-query-"+id, "Gometa")
			b.WaitVisible("#" + id + " .search-results-container")
			b.WaitCount("#search-results-"+id+" .result", 1)

			var res struct {
				H5Color            string  `json:"h5Color"`
				H5Ratio            float64 `json:"h5Ratio"`
				HasTextBody        bool    `json:"hasTextBody"`
				HasTextSecondary   bool    `json:"hasTextSecondary"`
				HasTextOnSecondary bool    `json:"hasTextOnSecondary"`
				SnippetColor       string  `json:"snippetColor"`
				SnippetRatio       float64 `json:"snippetRatio"`
				TagsRatio          float64 `json:"tagsRatio"`
				CatsRatio          float64 `json:"catsRatio"`
				MarkCount          int     `json:"markCount"`
				MinMarkRatio       float64 `json:"minMarkRatio"`
				SnippetMarkCount   int     `json:"snippetMarkCount"`
				MinSnippetMarkRatio float64 `json:"minSnippetMarkRatio"`
				ProbeColor         string  `json:"probeColor"`
				ProbeRatio         float64 `json:"probeRatio"`
			}
			js := fmt.Sprintf(`(() => {%s
				const id = %q;
				const box = document.querySelector('#' + id + ' .search-results-container');
				const a = document.querySelector('#search-results-' + id + ' a.result');
				const h5 = a.querySelector('h5, .h5');
				const ps = a.querySelectorAll('p');
				const calc = el => {
					const bg = effectiveBg(el);
					return ratio(blend(parseRGBA(getComputedStyle(el).color), bg), bg);
				};
				const marks = Array.from(a.querySelectorAll('mark'));
				const snippetMarks = Array.from(ps[0].querySelectorAll('mark'));
				const minRatio = els => els.length ? Math.min(...els.map(calc)) : 0;
				let probeColor = '';
				let probeRatio = 0;
				if (id === 'nav-dark') {
					const probe = document.createElement('span');
					probe.className = 'text-secondary';
					probe.textContent = 'Probe';
					box.appendChild(probe);
					probeColor = getComputedStyle(probe).color;
					probeRatio = calc(probe);
					probe.remove();
				}
				return {
					h5Color: getComputedStyle(h5).color,
					h5Ratio: calc(h5),
					hasTextBody: ps[0].classList.contains('text-body'),
					hasTextSecondary: ps[0].classList.contains('text-secondary'),
					hasTextOnSecondary: ps[0].classList.contains('text-on-secondary'),
					snippetColor: getComputedStyle(ps[0]).color,
					snippetRatio: calc(ps[0]),
					tagsRatio: calc(ps[1]),
					catsRatio: calc(ps[2]),
					markCount: marks.length,
					minMarkRatio: minRatio(marks),
					snippetMarkCount: snippetMarks.length,
					minSnippetMarkRatio: minRatio(snippetMarks),
					probeColor,
					probeRatio,
				};
			})()`, contrastHelpersJS, id)
			b.Eval(js, &res)

			if res.H5Ratio < 4.5 {
				t.Errorf("%s: h5 color=%q ratio=%.2f, want >= 4.5", id, res.H5Color, res.H5Ratio)
			}
			if !res.HasTextBody || res.HasTextSecondary || res.HasTextOnSecondary {
				t.Errorf("%s: unexpected snippet classes: text-body=%v text-secondary=%v text-on-secondary=%v", id, res.HasTextBody, res.HasTextSecondary, res.HasTextOnSecondary)
			}
			if res.SnippetColor != "rgb(33, 37, 41)" || res.SnippetRatio < 4.5 {
				t.Errorf("%s: snippet color=%q ratio=%.2f, want rgb(33, 37, 41) and >= 4.5", id, res.SnippetColor, res.SnippetRatio)
			}
			if res.TagsRatio < 4.5 || res.CatsRatio < 4.5 {
				t.Errorf("%s: tags/cats contrast ratio below 4.5: tags=%.2f cats=%.2f", id, res.TagsRatio, res.CatsRatio)
			}
			if res.MarkCount > 0 && res.MinMarkRatio < 4.0 {
				t.Errorf("%s: <mark> contrast ratio = %.2f, want >= 4.0", id, res.MinMarkRatio)
			}
			if res.SnippetMarkCount > 0 && res.MinSnippetMarkRatio < 4.5 {
				t.Errorf("%s: snippet <mark> contrast ratio = %.2f, want >= 4.5", id, res.MinSnippetMarkRatio)
			}
			if id == "nav-dark" {
				if res.ProbeRatio < 4.5 {
					t.Errorf("nav-dark .text-secondary probe color=%q ratio=%.2f, want >= 4.5", res.ProbeColor, res.ProbeRatio)
				}
			}

			b.Clear("#search-query-" + id)
		}
	})
}

func TestSearchNullAndEmptyContentsNeverRenderBlank(t *testing.T) {
	t.Run("RealBuildOmitsNonContentPagesAndShowsNoMatches", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_global/index.md":        "+++\nheadless = true\n+++\n",
			"content/_global/nav.md":          "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"BRAND\"\n+++\n",
			"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
			"content/search/index.md":         "+++\nfragment = \"search\"\nweight = 100\ntitle = \"Search\"\n+++\n",
			"content/chrome-only/index.md":    "+++\ntitle = \"Chromeonly\"\n+++\n",
			"content/chrome-only/footer.md":   "+++\nfragment = \"footer\"\nweight = 10\ntitle = \"Footeronly\"\n+++\n",
			"content/subscription/index.md":   "+++\ntitle = \"Payment\"\n+++\n",
			"content/subscription/contact.md": "+++\nfragment = \"item\"\nweight = 10\ntitle = \"Contact\"\n+++\nItem body marker\n",
			"content/blank/index.md":          "+++\ntitle = \"Blankpage\"\n+++\n",
			"content/blank/content.md":        "+++\nfragment = \"content\"\nweight = 10\n+++\n   \n",
			"content/guide/index.md":          "+++\ntitle = \"Guide\"\n+++\n",
			"content/guide/content.md":        "+++\nfragment = \"content\"\nweight = 10\n+++\nReal indexed guide body\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		for _, q := range []string{"Search", "Chromeonly", "Blankpage"} {
			b.Visit("/search/?s=" + q)
			b.WaitTextContains("#search-results-index", "No matches found")
			b.WaitCount("#search-results-index .result", 0)
		}

		b.Clear("#search-query-index")
		b.Type("#search-query-index", "Payment")
		b.WaitCount("#search-results-index .result", 1)
		assertSearchResults(t, b, "#search-results-index", "Payment", "/subscription/", "Payment")

		b.Clear("#search-query-index")
		b.Type("#search-query-index", "Guide")
		b.WaitCount("#search-results-index .result", 1)
		assertSearchResults(t, b, "#search-results-index", "Guide", "/guide/", "Guide")
	})

	t.Run("DefenseInDepthCustomIndexJSONWithNullContents", func(t *testing.T) {
		customIndex := `[
  null,
  {"title":"LegacyNullTitle","contents":null,"permalink":"/legacy-null/","tags":null,"categories":null},
  {"title":"WhitespaceTitle","contents":"   \n\t ","permalink":"/whitespace/","tags":null,"categories":null},
  {"title":"EmptyTitle","contents":"","permalink":"/empty/","tags":null,"categories":null},
  {"title":"ValidDoc","contents":"Valid searchable body","permalink":"/valid/","tags":null,"categories":null}
]`
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"layouts/_default/index.json": customIndex,
			"content/_global/index.md":    "+++\nheadless = true\n+++\n",
			"content/_global/nav.md":      "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\n[asset]\n  text = \"BRAND\"\n+++\n",
			"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
			"content/search/index.md":     "+++\nfragment = \"search\"\nweight = 100\ntitle = \"Search\"\n+++\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/search/?s=LegacyNullTitle")
		b.WaitTextContains("#search-results-index", "No matches found")
		b.WaitCount("#search-results-index .result", 0)

		for _, q := range []string{"WhitespaceTitle", "EmptyTitle"} {
			b.Clear("#search-query-index")
			b.Type("#search-query-index", q)
			b.WaitTextContains("#search-results-index", "No matches found")
			b.WaitCount("#search-results-index .result", 0)
		}

		b.Clear("#search-query-index")
		b.Type("#search-query-index", "ValidDoc")
		b.WaitCount("#search-results-index .result", 1)
		assertSearchResults(t, b, "#search-results-index", "ValidDoc", "/valid/", "ValidDoc")

		b.Type("#search-query-nav", "LegacyNullTitle")
		b.WaitTextContains("#search-results-nav", "No matches found")
		b.WaitCount("#search-results-nav .result", 0)
	})

	t.Run("ExampleSiteIndexJSONAndSitemapInvariants", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(sharedPubDir, "index.json"))
		if err != nil {
			t.Fatalf("read exampleSite index.json: %v", err)
		}
		var entries []struct {
			Title     string  `json:"title"`
			Permalink string  `json:"permalink"`
			Contents  *string `json:"contents"`
		}
		if err := json.Unmarshal(raw, &entries); err != nil {
			t.Fatalf("unmarshal exampleSite index.json: %v", err)
		}
		if len(entries) == 0 {
			t.Fatal("expected non-empty exampleSite index.json")
		}
		searchPageURL := strings.TrimRight(sharedServer.BaseURL(), "/") + "/search/"
		for _, e := range entries {
			if e.Contents == nil || strings.TrimSpace(*e.Contents) == "" {
				t.Fatalf("exampleSite index.json contains null or empty contents entry: %+v", e)
			}
			if e.Permalink == searchPageURL {
				t.Fatalf("exampleSite index.json should omit %s: %+v", searchPageURL, e)
			}
		}

		sitemapRaw, err := os.ReadFile(filepath.Join(sharedPubDir, "sitemap.xml"))
		if err != nil {
			t.Fatalf("read exampleSite sitemap.xml: %v", err)
		}
		sitemapStr := string(sitemapRaw)
		if strings.Contains(sitemapStr, "<loc>"+searchPageURL+"</loc>") || strings.Contains(sitemapStr, "<loc>/search/</loc>") {
			t.Fatalf("exampleSite sitemap.xml should omit %s due to [build] list = \"never\"", searchPageURL)
		}
		if _, err := os.Stat(filepath.Join(sharedPubDir, "search", "index.html")); err != nil {
			t.Fatalf("expected exampleSite /search/index.html to remain built: %v", err)
		}
	})

	t.Run("WhitespaceQueryShowsEmptyPrompt", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/search/?s=%20%20")
		b.WaitTextContains("#search-results-index", "Please enter a word or phrase above")
	})

	t.Run("JavascriptPermalinkBlocked", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/search/")
		b.Eval(`(() => {
			const orig = window.fetch;
			window.fetch = (url, opts) => {
				if (String(url).includes('index.json')) {
					return Promise.resolve(new Response(JSON.stringify([
						{ title: 'EvilResult', permalink: 'javascript:alert(1)', contents: 'evilpayloadtoken', tags: [], categories: [] }
					]), { status: 200, headers: { 'Content-Type': 'application/json' } }));
				}
				return orig(url, opts);
			};
		})()`, nil)
		b.Type("#search-query-index", "evilpayloadtoken")
		b.WaitCount("#search-results-index .result", 1)
		var href string
		b.Eval(`(() => { const a = document.querySelector('#search-results-index a.result'); return a ? (a.getAttribute('href') || '') : ''; })()`, &href)
		if href != "#" {
			t.Fatalf("search.js allowed unsafe javascript: permalink href=%q, want \"#\"", href)
		}
	})

	t.Run("MultiWordQueryHighlightsIndividualTokens", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/search.md":  "+++\nfragment = \"search\"\nweight = 10\n+++\n",
			"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Alpha Guide\"\n+++\nThis paragraph contains Alpha and later Omega tokens.\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/")
		b.Type("#search-query-search", "Alpha Omega")
		b.WaitCountGreaterThan("#search-results-search a.result mark", 1)
		var marks []string
		b.Eval(`Array.from(document.querySelectorAll('#search-results-search a.result mark')).map(m => m.textContent.toLowerCase())`, &marks)
		if !slices.Contains(marks, "alpha") || !slices.Contains(marks, "omega") {
			t.Fatalf("expected individual <mark> highlights for alpha and omega, got %v", marks)
		}
	})

	t.Run("ShortThreeCharQueriesExampleSite", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/search/")
		for _, q := range []string{"toc", "faq"} {
			b.Clear("#search-query-index")
			b.Type("#search-query-index", q)
			b.WaitCountGreaterThan("#search-results-index .result", 0)
			b.WaitCountGreaterThan("#search-results-index .result mark", 0)
			assertSearchResults(t, b, "#search-results-index", q, "/fragments/"+q+"/", q)
		}
	})

	t.Run("ShortTwoAndThreeCharQueriesAndMinMatchOverride", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/_index/search_def.md": "+++\nfragment = \"search\"\nweight = 10\n+++\n",
			"content/_index/search_min4.md": "+++\nfragment = \"search\"\nweight = 20\nmin_match_char_length = 4\n+++\n",
			"content/dns-guide/index.md": "+++\ntitle = \"DNS Guide\"\n+++\n",
			"content/dns-guide/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nConfigure DNS records and Go modules cleanly.\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

		b2 := testkit.NewSession(t, sharedDriver, srv)
		b2.Visit("/")
		for _, q := range []string{"dns", "go"} {
			b2.Clear("#search-query-search_def")
			b2.Type("#search-query-search_def", q)
			b2.WaitCountGreaterThan("#search-results-search_def .result", 0)
			assertSearchResults(t, b2, "#search-results-search_def", q, "/dns-guide/", "DNS Guide")
		}

		b2.Type("#search-query-search_min4", "dns")
		b2.WaitTextContains("#search-results-search_min4", "No matches found")
		b2.WaitCount("#search-results-search_min4 .result", 0)

		b2.Clear("#search-query-search_min4")
		b2.Type("#search-query-search_min4", "records")
		b2.WaitCount("#search-results-search_min4 .result", 1)
	})

	t.Run("DisplayFragmentsLandingPageSearchableWithShortQueries", func(t *testing.T) {
		srv := buildAndServeE2ESite(t, "", map[string]string{
			"content/_index.md":           "+++\ntitle = \"GitNS Home\"\n+++\n",
			"content/_index/index.md":     "+++\nheadless = true\n+++\n",
			"content/_index/hero.md":      "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Decentralized DNS\"\nsubtitle = \"Powered by Git\"\n+++\n",
			"content/_index/items.md":     "+++\nfragment = \"items\"\nweight = 20\ntitle = \"Features\"\n+++\n",
			"content/_index/items/i1.md":  "+++\nweight = 10\ntitle = \"Zero Ops\"\n+++\nStatic hosting\n",
			"content/_index/faq.md":       "+++\nfragment = \"faq\"\nweight = 30\ntitle = \"FAQ\"\n+++\n",
			"content/_index/faq/q1.md":    "+++\nweight = 10\ntitle = \"How does SSL work?\"\n+++\nAutomatic certificates.\n",
			"content/_index/member.md":    "+++\nfragment = \"member\"\nweight = 40\ntitle = \"Team\"\n+++\n",
			"content/_index/member/m1.md": "+++\nweight = 10\ntitle = \"Ada\"\nposition = \"Architect\"\n+++\n",
			"content/_index/author.md":    "+++\nfragment = \"author\"\nweight = 50\nname = \"Maintainer\"\n+++\nMaintains the spec.\n",
			"content/_index/stats.md":     "+++\nfragment = \"stats\"\nweight = 60\ntitle = \"Metrics\"\n[[metrics]]\n  value = \"99.9\"\n  suffix = \"%\"\n  label = \"Uptime\"\n+++\n",
			"content/search/index.md":     "+++\nfragment = \"search\"\nweight = 100\ntitle = \"Search\"\n+++\n",
		}, "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n")

		b := testkit.NewSession(t, sharedDriver, srv)
		b.Visit("/search/")
		for _, q := range []string{"DNS", "FAQ", "SSL", "Architect", "Uptime"} {
			b.Clear("#search-query-index")
			b.Type("#search-query-index", q)
			b.WaitCount("#search-results-index .result", 1)
			assertSearchResults(t, b, "#search-results-index", q, "/", "GitNS Home")
		}
	})
}
