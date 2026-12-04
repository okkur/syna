package e2e

import (
	"slices"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	t.Run("NavFragmentSearchAndNoMatches", func(t *testing.T) {
		b := newBrowser(t)
		b.Visit("/")

		b.WaitHidden(".search-results-container")
		b.Type("#search-query-nav", "installation")
		b.WaitVisible(".search-results-container")
		b.WaitCountGreaterThan("#search-results-nav .result", 0)
		b.WaitCountGreaterThan("#search-results-nav .result mark", 0)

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

		b.Clear("#search-query-index")
		b.WaitTextContains("#search-results-index", "Please enter a word or phrase above")
	})
}
