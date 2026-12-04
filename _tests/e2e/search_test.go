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
		if strings.Contains(r.Pathname, wantPathSubstr) && strings.Contains(r.Title, wantTitleSubstr) {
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
}
