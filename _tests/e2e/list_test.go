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

func TestListFragmentSpacingDividersAndConditionalCSS(t *testing.T) {
	t.Run("ExampleSiteListLayoutsAndSidebar", func(t *testing.T) {
		b := newBrowser(t)
		b.SetViewport(1280, 900)
		b.Visit("/fragments/list/")
		b.WaitCount("#list article.list-item", 3)

		var loadedListCSS bool
		b.Eval(`Array.from(document.querySelectorAll('link[rel="stylesheet"]')).some(l => l.href.includes('/styles/syna/list'))`, &loadedListCSS)
		if !loadedListCSS {
			t.Fatal("/fragments/list/ did not load conditional styles/syna/list stylesheet")
		}

		type itemStyle struct {
			MarginBottom       string `json:"marginBottom"`
			PaddingBottom      string `json:"paddingBottom"`
			BorderBottomWidth  string `json:"borderBottomWidth"`
			BorderBottomStyle  string `json:"borderBottomStyle"`
			BorderBottomColor  string `json:"borderBottomColor"`
		}
		type sectionState struct {
			MarginTop string      `json:"marginTop"`
			Items     []itemStyle `json:"items"`
		}
		readSection := func(id string) sectionState {
			t.Helper()
			var st sectionState
			js := fmt.Sprintf(`(() => {
				const sec = document.getElementById(%q);
				const itemsWrap = sec.querySelector('.list-items');
				const items = Array.from(itemsWrap.querySelectorAll(':scope > article.list-item')).map(el => {
					const cs = getComputedStyle(el);
					return {
						marginBottom: cs.marginBottom,
						paddingBottom: cs.paddingBottom,
						borderBottomWidth: cs.borderBottomWidth,
						borderBottomStyle: cs.borderBottomStyle,
						borderBottomColor: cs.borderBottomColor,
					};
				});
				return { marginTop: getComputedStyle(itemsWrap).marginTop, items };
			})()`, id)
			b.Eval(js, &st)
			return st
		}

		// #list: subtitle offset + hairline dividers with symmetric 28px spacing, none on last.
		listSt := readSection("list")
		if listSt.MarginTop != "24px" || len(listSt.Items) < 2 {
			t.Fatalf("#list unexpected header offset or count: %+v", listSt)
		}
		for i, it := range listSt.Items {
			if i < len(listSt.Items)-1 {
				if it.BorderBottomWidth != "1px" || it.BorderBottomStyle != "solid" || it.PaddingBottom != "28px" || it.MarginBottom != "28px" {
					t.Fatalf("#list item[%d] unexpected divider/spacing: %+v", i, it)
				}
			} else if it.BorderBottomWidth != "0px" || it.PaddingBottom != "0px" || it.MarginBottom != "0px" {
				t.Fatalf("#list last item should have no divider or trailing spacing: %+v", it)
			}
		}

		// #list-collapsible: tighter 16px divider spacing, none on last.
		colSt := readSection("list-collapsible")
		if len(colSt.Items) < 2 {
			t.Fatalf("#list-collapsible expected >= 2 items, got %+v", colSt)
		}
		for i, it := range colSt.Items {
			if i < len(colSt.Items)-1 {
				if it.BorderBottomWidth != "1px" || it.BorderBottomStyle != "solid" || it.PaddingBottom != "16px" || it.MarginBottom != "16px" {
					t.Fatalf("#list-collapsible item[%d] unexpected divider/spacing: %+v", i, it)
				}
			} else if it.BorderBottomWidth != "0px" || it.PaddingBottom != "0px" || it.MarginBottom != "0px" {
				t.Fatalf("#list-collapsible last item should have no divider or trailing spacing: %+v", it)
			}
		}

		// #list-slots: single item has no divider.
		slotsSt := readSection("list-slots")
		if len(slotsSt.Items) != 1 || slotsSt.Items[0].BorderBottomWidth != "0px" {
			t.Fatalf("#list-slots single item should have no divider: %+v", slotsSt)
		}

		// #list-compact: 24px subtitle offset, no dividers, mb-2 (8px) item spacing.
		compactSt := readSection("list-compact")
		if compactSt.MarginTop != "24px" || len(compactSt.Items) < 2 {
			t.Fatalf("#list-compact unexpected header offset or count: %+v", compactSt)
		}
		for i, it := range compactSt.Items {
			if it.BorderBottomWidth != "0px" || it.MarginBottom != "8px" {
				t.Fatalf("#list-compact item[%d] should have no divider and 8px marginBottom: %+v", i, it)
			}
		}

		// #list-tiled desktop (1280x900): CSS grid + uniform 8px marginBottom.
		var tiledDesktop struct {
			Display string   `json:"display"`
			Margins []string `json:"margins"`
		}
		b.Eval(`(() => {
			const grid = document.querySelector('#list-tiled .list-tiled-grid');
			return {
				display: getComputedStyle(grid).display,
				margins: Array.from(grid.querySelectorAll(':scope > .list-tile-col')).map(el => getComputedStyle(el).marginBottom),
			};
		})()`, &tiledDesktop)
		if tiledDesktop.Display != "grid" || len(tiledDesktop.Margins) < 2 {
			t.Fatalf("#list-tiled desktop unexpected grid state: %+v", tiledDesktop)
		}
		for i, m := range tiledDesktop.Margins {
			if m != "8px" {
				t.Fatalf("#list-tiled desktop tile[%d] marginBottom = %q, want 8px", i, m)
			}
		}

		// #list-tiled mobile (375x800): 16px stacked spacing excluding last tile, no overflow.
		b.SetViewport(375, 800)
		var tiledMobile struct {
			Margins     []string `json:"margins"`
			ScrollWidth int      `json:"scrollWidth"`
			InnerWidth  int      `json:"innerWidth"`
		}
		b.Eval(`(() => {
			const grid = document.querySelector('#list-tiled .list-tiled-grid');
			return {
				margins: Array.from(grid.querySelectorAll(':scope > .list-tile-col')).map(el => getComputedStyle(el).marginBottom),
				scrollWidth: document.documentElement.scrollWidth,
				innerWidth: window.innerWidth,
			};
		})()`, &tiledMobile)
		if tiledMobile.ScrollWidth > tiledMobile.InnerWidth {
			t.Fatalf("/fragments/list/ mobile overflow: scrollWidth=%d innerWidth=%d", tiledMobile.ScrollWidth, tiledMobile.InnerWidth)
		}
		for i, m := range tiledMobile.Margins {
			want := "16px"
			if i == len(tiledMobile.Margins)-1 {
				want = "0px"
			}
			if m != want {
				t.Fatalf("#list-tiled mobile tile[%d] marginBottom = %q, want %q", i, m, want)
			}
		}

		// /docs/installation/ sidebar (untitled compact list in slot): no top margin, no dividers.
		b.SetViewport(1280, 900)
		b.Visit("/docs/installation/")
		b.WaitCountGreaterThan("#sidebar article.list-item", 0)
		sideSt := readSection("sidebar")
		if sideSt.MarginTop != "0px" {
			t.Fatalf("#sidebar untitled list-items marginTop = %q, want 0px", sideSt.MarginTop)
		}
		for i, it := range sideSt.Items {
			if it.BorderBottomWidth != "0px" {
				t.Fatalf("#sidebar compact item[%d] should have no divider: %+v", i, it)
			}
		}

		// /blog/ (untitled default list): no top margin, dividers between articles, none on last.
		b.Visit("/blog/")
		b.WaitCount("#list article.list-item", 3)
		blogSt := readSection("list")
		if blogSt.MarginTop != "0px" {
			t.Fatalf("/blog/ #list untitled list-items marginTop = %q, want 0px", blogSt.MarginTop)
		}
		for i, it := range blogSt.Items {
			if i < len(blogSt.Items)-1 {
				if it.BorderBottomWidth != "1px" || it.BorderBottomStyle != "solid" {
					t.Fatalf("/blog/ #list item[%d] missing divider: %+v", i, it)
				}
			} else if it.BorderBottomWidth != "0px" {
				t.Fatalf("/blog/ #list last item should have no divider: %+v", it)
			}
		}
	})

	t.Run("SummaryGroupingAllSurfacesAndNonListExclusion", func(t *testing.T) {
		files := map[string]string{
			"content/_index.md":         "+++\ntitle = \"List Surfaces\"\n+++\n",
			"content/_index/index.md":   "+++\nheadless = true\n+++\n",
			"content/nolist/index.md":   "+++\ntitle = \"No List\"\n+++\n",
			"content/nolist/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Plain\"\n+++\nNo list here.\n",
			"content/posts/_index.md":   "+++\ntitle = \"Posts\"\n+++\n",
			"content/posts/long.md": "+++\nfragment = \"content\"\ntitle = \"Long Post\"\ndate = \"2025-02-01\"\n+++\n" +
				"First paragraph.\n\nSecond paragraph.\n<!--more-->\nRest of post.\n",
			"content/posts/short.md": "+++\nfragment = \"content\"\ntitle = \"Short Post\"\ndate = \"2025-01-01\"\n+++\n" +
				"Only paragraph.\n",
		}
		surfaces := []string{"white", "light", "secondary", "primary", "dark", "black"}
		for i, s := range surfaces {
			files["content/_index/list-"+s+".md"] = fmt.Sprintf(
				"+++\nfragment = \"list\"\nweight = %d\nbackground = %q\nsection = \"posts\"\n+++\n",
				10+i*10, s,
			)
		}

		srv := buildAndServeE2ESite(t, "", files, "")
		b := testkit.NewSession(t, sharedDriver, srv)
		b.SetViewport(1280, 900)

		// Non-list page must not load styles/syna/list.
		b.Visit("/nolist/")
		var noListHasCSS bool
		b.Eval(`Array.from(document.querySelectorAll('link[rel="stylesheet"]')).some(l => l.href.includes('/styles/syna/list'))`, &noListHasCSS)
		if noListHasCSS {
			t.Fatal("/nolist/ unexpectedly loaded styles/syna/list stylesheet")
		}

		// Summary paragraph spacing + resolved divider alpha & polarity across all 6 surfaces.
		b.Visit("/")
		b.WaitCount("#list-white article.list-item", 2)

		var spacing struct {
			BeforeReadMore string `json:"beforeReadMore"`
			TrailingLast   string `json:"trailingLast"`
		}
		b.Eval(`(() => {
			const arts = document.querySelectorAll('#list-white article.list-item');
			const longPs = arts[0].querySelectorAll('.list-item-summary > p');
			const shortPs = arts[1].querySelectorAll('.list-item-summary > p');
			return {
				beforeReadMore: getComputedStyle(longPs[longPs.length - 1]).marginBottom,
				trailingLast: getComputedStyle(shortPs[shortPs.length - 1]).marginBottom,
			};
		})()`, &spacing)
		if spacing.BeforeReadMore != "8px" || spacing.TrailingLast != "0px" {
			t.Fatalf("unexpected summary paragraph spacing: %+v (want beforeReadMore=8px, trailingLast=0px)", spacing)
		}

		type surfaceCheck struct {
			Name     string  `json:"name"`
			BorderW  string  `json:"borderW"`
			RawColor string  `json:"rawColor"`
			Alpha    float64 `json:"alpha"`
			Matches  bool    `json:"matches"`
		}
		var checks []surfaceCheck
		b.Eval(`(() => {
			const parseColor = (str) => {
				const srgb = str.match(/color\(srgb\s+([\d.]+)\s+([\d.]+)\s+([\d.]+)(?:\s*\/\s*([\d.]+))?\)/);
				if (srgb) {
					return [parseFloat(srgb[1]), parseFloat(srgb[2]), parseFloat(srgb[3]), srgb[4] !== undefined ? parseFloat(srgb[4]) : 1];
				}
				const rgba = str.match(/rgba?\(\s*([\d.]+)[,\s]+([\d.]+)[,\s]+([\d.]+)(?:[,\s/]+([\d.]+))?\s*\)/);
				if (rgba) {
					return [parseFloat(rgba[1])/255, parseFloat(rgba[2])/255, parseFloat(rgba[3])/255, rgba[4] !== undefined ? parseFloat(rgba[4]) : 1];
				}
				return null;
			};
			return ['white', 'light', 'secondary', 'primary', 'dark', 'black'].map(name => {
				const el = document.querySelector('#list-' + name + ' article.list-item');
				const cs = getComputedStyle(el);
				const bc = parseColor(cs.borderBottomColor);
				const fc = parseColor(cs.color);
				const matches = !!(bc && fc && Math.abs(bc[0]-fc[0]) < 0.03 && Math.abs(bc[1]-fc[1]) < 0.03 && Math.abs(bc[2]-fc[2]) < 0.03);
				return {
					name,
					borderW: cs.borderBottomWidth,
					rawColor: cs.borderBottomColor,
					alpha: bc ? bc[3] : -1,
					matches,
				};
			});
		})()`, &checks)
		if len(checks) != len(surfaces) {
			t.Fatalf("surface checks count = %d, want %d", len(checks), len(surfaces))
		}
		for _, c := range checks {
			if c.BorderW != "1px" || c.Alpha < 0.15 || c.Alpha > 0.21 || !c.Matches {
				t.Fatalf("surface %s divider color unexpected: %+v", c.Name, c)
			}
		}
	})
}
