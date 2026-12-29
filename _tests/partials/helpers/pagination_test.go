package helpers

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reLeadingInt = regexp.MustCompile(`^(\d+)`)

func TestPaginationSlidingWindowAndCurrentSROnly(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/posts/_index.md":      "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/posts/_index/list.md": "+++\nfragment = \"list\"\nweight = 10\nsort = \"Title\"\nsort_order = \"asc\"\n+++\n",
	}
	for i := 1; i <= 7; i++ {
		files[fmt.Sprintf("content/posts/p%d.md", i)] = fmt.Sprintf("+++\nfragment = \"content\"\ntitle = \"Post %d\"\n+++\nBody %d\n", i, i)
	}

	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 1\n"))

	type pagerInfo struct {
		nums         []int
		activeNum    int
		hasCurrentSR bool
		labels       []string
		hrefs        map[string]string
		items        []*testkit.HTMLNode
	}
	inspectPager := func(pubDir, relPath string) pagerInfo {
		t.Helper()
		html := testkit.ReadPublicFile(t, pubDir, relPath)
		testkit.AssertBalancedHTML(t, html, relPath)
		dom := testkit.ParseHTML(html)
		nav := testkit.MustFindOne(t, dom, testkit.Query{Tag: "nav", Attrs: map[string]string{"aria-label": "Pagination"}}, relPath+" pagination nav")
		ul := testkit.MustFindOne(t, nav, testkit.Query{Tag: "ul", Class: "pagination"}, relPath+" ul.pagination")
		items := ul.FindAll(testkit.Query{Tag: "li", Class: "page-item"})
		info := pagerInfo{
			items: items,
			hrefs: make(map[string]string),
		}
		var activeCount int
		for _, li := range items {
			a := li.FindOne(testkit.Query{Tag: "a", Class: "page-link"})
			sp := li.FindOne(testkit.Query{Tag: "span", Class: "page-link"})
			if li.HasClass("disabled") {
				if a != nil || sp == nil || sp.Attr("aria-disabled") != "true" {
					t.Fatalf("%s: disabled page-item must use <span class=\"page-link\" aria-disabled=\"true\"> without <a>, got a=%v sp=%v", relPath, a, sp)
				}
				info.labels = append(info.labels, strings.TrimSpace(sp.Text()))
				continue
			}
			if a == nil {
				t.Fatalf("%s: enabled page-item missing <a class=\"page-link\">", relPath)
			}
			txt := strings.TrimSpace(a.Text())
			info.labels = append(info.labels, txt)
			info.hrefs[txt] = a.Attr("href")
			if li.HasClass("active") {
				activeCount++
				if a.Attr("aria-current") != "page" {
					t.Fatalf("%s: active page-link missing aria-current=\"page\"", relPath)
				}
			} else if a.HasAttr("aria-current") {
				t.Fatalf("%s: non-active page-link %q must not have aria-current", relPath, txt)
			}
			if m := reLeadingInt.FindStringSubmatch(txt); len(m) == 2 {
				n, _ := strconv.Atoi(m[1])
				info.nums = append(info.nums, n)
				if li.HasClass("active") {
					info.activeNum = n
					sr := a.FindOne(testkit.Query{Tag: "span", Class: "sr-only"})
					info.hasCurrentSR = sr != nil && strings.Contains(sr.Text(), "(current)")
				}
			}
		}
		if activeCount != 1 {
			t.Fatalf("%s: active page-item count = %d, want 1", relPath, activeCount)
		}
		return info
	}

	// Page 1: window [1..5], Previous disabled, no First, has Next & Last
	p1 := inspectPager(pub, "posts/index.html")
	if !slices.Equal(p1.nums, []int{1, 2, 3, 4, 5}) || p1.activeNum != 1 || !p1.hasCurrentSR {
		t.Fatalf("page 1 unexpected: nums=%v active=%d sr=%v", p1.nums, p1.activeNum, p1.hasCurrentSR)
	}
	if slices.Contains(p1.labels, "First") || !p1.items[0].HasClass("disabled") || p1.labels[0] != "Previous" ||
		p1.hrefs["Next"] != "/posts/page/2/" || p1.hrefs["Last"] != "/posts/page/7/" {
		t.Fatalf("page 1 labels/hrefs unexpected: labels=%v hrefs=%v", p1.labels, p1.hrefs)
	}

	// Page 4 (middle): window [2..6], has First, Previous, Next, Last with exact hrefs
	p4 := inspectPager(pub, "posts/page/4/index.html")
	if !slices.Equal(p4.nums, []int{2, 3, 4, 5, 6}) || p4.activeNum != 4 || !p4.hasCurrentSR {
		t.Fatalf("page 4 unexpected: nums=%v active=%d sr=%v", p4.nums, p4.activeNum, p4.hasCurrentSR)
	}
	if p4.labels[0] != "First" || p4.labels[1] != "Previous" || p4.items[1].HasClass("disabled") ||
		p4.labels[len(p4.labels)-2] != "Next" || p4.labels[len(p4.labels)-1] != "Last" ||
		p4.hrefs["First"] != "/posts/" || p4.hrefs["Previous"] != "/posts/page/3/" ||
		p4.hrefs["Next"] != "/posts/page/5/" || p4.hrefs["Last"] != "/posts/page/7/" {
		t.Fatalf("page 4 labels/hrefs unexpected: labels=%v hrefs=%v", p4.labels, p4.hrefs)
	}

	// Page 7 (last): window [3..7], has First & Previous, Next disabled, no Last
	p7 := inspectPager(pub, "posts/page/7/index.html")
	if !slices.Equal(p7.nums, []int{3, 4, 5, 6, 7}) || p7.activeNum != 7 || !p7.hasCurrentSR {
		t.Fatalf("page 7 unexpected: nums=%v active=%d sr=%v", p7.nums, p7.activeNum, p7.hasCurrentSR)
	}
	if p7.hrefs["First"] != "/posts/" || p7.hrefs["Previous"] != "/posts/page/6/" ||
		slices.Contains(p7.labels, "Last") || !p7.items[len(p7.items)-1].HasClass("disabled") ||
		p7.labels[len(p7.labels)-1] != "Next" {
		t.Fatalf("page 7 labels/hrefs unexpected: labels=%v hrefs=%v", p7.labels, p7.hrefs)
	}
	p7HTML := testkit.ReadPublicFile(t, pub, "posts/page/7/index.html")
	if !strings.Contains(p7HTML, `<span class="sr-only"> (current)</span>`) {
		t.Fatal("pagination missing leading space before (current)")
	}

	// 1-page paginator omits <nav aria-label="Pagination"> completely.
	onePub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/posts/_index/list.md":  "+++\nfragment = \"list\"\nweight = 10\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"P1\"\n+++\n1\n",
	}, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 1\n"))
	oneDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, onePub, "posts/index.html"))
	if oneDOM.FindOne(testkit.Query{Tag: "ul", Class: "pagination"}) != nil {
		t.Fatal("1-page section must not render ul.pagination")
	}

	// 2-page paginator (TotalPages <= 2 branch) must still emit aria-current="page" and sr-only (current).
	twoPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/posts/_index/list.md":  "+++\nfragment = \"list\"\nweight = 10\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"P1\"\n+++\n1\n",
		"content/posts/p2.md":           "+++\nfragment = \"content\"\ntitle = \"P2\"\n+++\n2\n",
	}, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 1\n"))
	twoInfo := inspectPager(twoPub, "posts/index.html")
	if !slices.Equal(twoInfo.nums, []int{1, 2}) || twoInfo.activeNum != 1 || !twoInfo.hasCurrentSR {
		t.Fatalf("2-page paginator unexpected: nums=%v active=%d sr=%v", twoInfo.nums, twoInfo.activeNum, twoInfo.hasCurrentSR)
	}

	// 4-page paginator (2 < TotalPages <= 5 branch) shows all pages [1, 2, 3, 4] without truncation.
	fourFiles := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/posts/_index/list.md":  "+++\nfragment = \"list\"\nweight = 10\n+++\n",
	}
	for i := 1; i <= 4; i++ {
		fourFiles[fmt.Sprintf("content/posts/p%d.md", i)] = fmt.Sprintf("+++\nfragment = \"content\"\ntitle = \"P%d\"\n+++\n%d\n", i, i)
	}
	fourPub := testkit.BuildSite(t, fourFiles, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 1\n"))
	fourInfo := inspectPager(fourPub, "posts/page/2/index.html")
	if !slices.Equal(fourInfo.nums, []int{1, 2, 3, 4}) || fourInfo.activeNum != 2 || !fourInfo.hasCurrentSR {
		t.Fatalf("4-page paginator unexpected: nums=%v active=%d sr=%v", fourInfo.nums, fourInfo.activeNum, fourInfo.hasCurrentSR)
	}
}
