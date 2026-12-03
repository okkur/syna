package e2e

import "testing"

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
		b.Type("#search-query-nav", "installation")
		b.WaitVisible(".search-results-container")
		b.WaitCountGreaterThan("#search-results-nav .result", 0)
	})
}
