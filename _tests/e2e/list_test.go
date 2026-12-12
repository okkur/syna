package e2e

import (
	"fmt"
	"reflect"
	"testing"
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
