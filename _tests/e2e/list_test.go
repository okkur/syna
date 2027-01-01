package e2e

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestListFragment(t *testing.T) {
	b := newBrowser(t)
	b.Visit("/dev/list/")

	getArticlePathnames := func(selector string) []string {
		t.Helper()
		var paths []string
		js := fmt.Sprintf(`Array.from(document.querySelectorAll(%q)).map(a => new URL(a.href).pathname)`, selector+" article a")
		b.Eval(js, &paths)
		return paths
	}

	b.WaitCount("#upper-leaves article", 2)
	wantUpper := []string{
		"/dev/list/page-1/",
		"/dev/list/page-2/",
	}
	if got := getArticlePathnames("#upper-leaves"); !reflect.DeepEqual(got, wantUpper) {
		t.Fatalf("#upper-leaves pathnames = %v, want %v", got, wantUpper)
	}
	b.WaitTextNotContains("#upper-leaves", "Section 1")
	b.WaitTextNotContains("#upper-leaves", "Section 2")

	b.WaitCount("#branches article", 4)
	wantBranches := []string{
		"/dev/list/page-1/",
		"/dev/list/page-2/",
		"/dev/list/section-1/",
		"/dev/list/section-2/",
	}
	if got := getArticlePathnames("#branches"); !reflect.DeepEqual(got, wantBranches) {
		t.Fatalf("#branches pathnames = %v, want %v", got, wantBranches)
	}

	b.WaitCount("#leaves article", 8)
	wantLeaves := []string{
		"/dev/list/page-1/",
		"/dev/list/page-2/",
		"/dev/list/section-1/",
		"/dev/list/section-2/",
		"/dev/list/section-1/page-1/",
		"/dev/list/section-1/page-2/",
		"/dev/list/section-2/page-1/",
		"/dev/list/section-2/page-2/",
	}
	if got := getArticlePathnames("#leaves"); !reflect.DeepEqual(got, wantLeaves) {
		t.Fatalf("#leaves pathnames = %v, want %v", got, wantLeaves)
	}
}

func TestTaxonomyAndCategoryBadgeNavigationE2E(t *testing.T) {
	b := newBrowser(t)

	b.Visit("/blog/")
	b.WaitCountGreaterThan(".categories.badge", 0)
	b.Click(`.categories.badge a[href*="/categories/architecture/"]`)
	b.WaitUntil("navigated to /categories/architecture/", 0, func() (bool, string) {
		var p string
		b.Eval("window.location.pathname", &p)
		return p == "/categories/architecture/", p
	})
	b.WaitTextContains("h1", "Architecture")
	b.WaitTextContains("#list", "Composing Modular Pages with Fragments")

	b.Visit("/categories/")
	b.WaitTextContains("h1", "Categories")
	b.WaitCountGreaterThan(`#list a[href*="/categories/"]`, 0)

	b.Visit("/tags/")
	b.WaitTextContains("h1", "Tags")
	b.WaitCountGreaterThan(`#list a[href*="/tags/"]`, 0)
}

func TestFragmentShowcaseSortedAlphabetically(t *testing.T) {
	var wantPaths []string
	for _, name := range testkit.DiscoverFragments(t) {
		if name != "navigation" {
			wantPaths = append(wantPaths, "/fragments/"+name+"/")
		}
	}
	slices.Sort(wantPaths)

	b := newBrowser(t)
	b.Visit("/fragments/")
	b.WaitCount("#list article.card", len(wantPaths))

	var items []struct {
		Title    string `json:"title"`
		Pathname string `json:"pathname"`
	}
	b.Eval(`Array.from(document.querySelectorAll('#list article.card .card-title a')).map(a => ({ title: (a.textContent || '').trim(), pathname: new URL(a.href).pathname }))`, &items)
	if len(items) != len(wantPaths) {
		t.Fatalf("fragment showcase card count = %d, want %d", len(items), len(wantPaths))
	}

	gotPaths := make([]string, len(items))
	for i, it := range items {
		if it.Title == "" {
			t.Fatalf("fragment showcase card %d (%s) has empty title", i, it.Pathname)
		}
		if i > 0 {
			prev := strings.ToLower(items[i-1].Title)
			cur := strings.ToLower(it.Title)
			if strings.Compare(prev, cur) >= 0 {
				t.Fatalf("fragment showcase not strictly sorted at index %d: %q followed by %q", i, items[i-1].Title, it.Title)
			}
		}
		gotPaths[i] = it.Pathname
	}
	slices.Sort(gotPaths)
	if !slices.Equal(gotPaths, wantPaths) {
		t.Fatalf("fragment showcase paths = %v, want %v", gotPaths, wantPaths)
	}
}
