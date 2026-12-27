package e2e

import (
	"fmt"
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
		title: (el.querySelector('h5')?.textContent || '').trim(),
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

		b.Clear("#search-query-nav")
		b.Type("#search-query-nav", "zzzznonexistentquery")
		b.WaitCount("#search-results-nav .result", 0)
		b.WaitTextContains("#search-results-nav", "No matches found")
	})

	t.Run("SearchFragmentAndNoMatches", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/search/")

		b.WaitCount("#search-results-index .result", 0)
		b.Type("#search-query-index", "installation")
		b.WaitCountGreaterThan("#search-results-index .result", 0)
		b.WaitCountGreaterThan("#search-results-index .result mark", 0)
		assertSearchResults(t, b, "#search-results-index", "installation", "/docs/installation/", "installation")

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
			title: document.querySelector('#search-results-search .result h5')?.textContent || '',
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
}
