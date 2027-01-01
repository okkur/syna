package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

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
		Title     string `json:"title"`
		Pathname  string `json:"pathname"`
		Summary   string `json:"summary"`
		LinkCount int    `json:"linkCount"`
	}
	b.Eval(`Array.from(document.querySelectorAll('#list article.card')).map(card => {
		const a = card.querySelector('.card-title a');
		const content = card.querySelector('.card-content');
		return {
			title: a ? (a.textContent || '').trim() : '',
			pathname: a ? new URL(a.href).pathname : '',
			summary: content ? (content.textContent || '').trim().replace(/\s+/g, ' ') : '',
			linkCount: content ? content.querySelectorAll('a').length : 0
		};
	})`, &items)
	if len(items) != len(wantPaths) {
		t.Fatalf("fragment showcase card count = %d, want %d", len(items), len(wantPaths))
	}

	gotPaths := make([]string, len(items))
	for i, it := range items {
		if it.Title == "" {
			t.Fatalf("fragment showcase card %d (%s) has empty title", i, it.Pathname)
		}
		if it.Summary == "" {
			t.Fatalf("fragment showcase card %d (%s) has empty summary", i, it.Pathname)
		}
		if n := utf8.RuneCountInString(it.Summary); n < 80 || n > 155 {
			t.Fatalf("fragment showcase card %s summary rune length = %d, want 80..155 (%q)", it.Pathname, n, it.Summary)
		}
		if !strings.HasSuffix(it.Summary, ".") {
			t.Fatalf("fragment showcase card %s summary must end with '.', got %q", it.Pathname, it.Summary)
		}
		if it.LinkCount != 0 {
			t.Fatalf("fragment showcase card %s summary contains %d <a> link(s), want 0", it.Pathname, it.LinkCount)
		}
		if i > 0 {
			prev := strings.ToLower(items[i-1].Title)
			cur := strings.ToLower(items[i].Title)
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

func TestDocsSidebarOrder(t *testing.T) {
	wantPaths := []string{
		"/docs/installation/",
		"/docs/fragments/",
		"/docs/global-variables/",
		"/docs/styling/",
		"/docs/markdown-tables/",
		"/docs/privacy/",
		"/docs/multilingual/",
		"/docs/rss/",
		"/docs/deployment/",
		"/docs/image-fallthrough/",
		"/docs/events/",
		"/docs/development/",
		"/docs/fragments-implementation/",
	}

	docsDir := filepath.Join(testkit.RepoRoot(), "exampleSite", "content", "docs")
	entries, err := os.ReadDir(docsDir)
	if err != nil {
		t.Fatalf("read docs dir: %v", err)
	}
	var discovered []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), "_") {
			discovered = append(discovered, "/docs/"+entry.Name()+"/")
		}
	}
	sortedWant := slices.Clone(wantPaths)
	slices.Sort(sortedWant)
	slices.Sort(discovered)
	if !slices.Equal(discovered, sortedWant) {
		t.Fatalf("wantPaths out of sync with exampleSite/content/docs/: discovered=%v, want=%v", discovered, sortedWant)
	}

	b := newBrowser(t)
	for _, route := range []string{"/docs/", "/docs/installation/", "/docs/privacy/"} {
		b.Visit(route)
		b.WaitCount(".content-sidebar #sidebar article .article-title a", len(wantPaths))

		var gotPaths []string
		b.Eval(`Array.from(document.querySelectorAll('.content-sidebar #sidebar article .article-title a')).map(a => new URL(a.href).pathname)`, &gotPaths)
		if !slices.Equal(gotPaths, wantPaths) {
			t.Fatalf("%s docs sidebar order = %v, want %v", route, gotPaths, wantPaths)
		}
	}
}
