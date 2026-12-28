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
		items        []*testkit.HTMLNode
	}
	inspectPager := func(relPath string) pagerInfo {
		t.Helper()
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, relPath))
		ul := dom.FindOne(testkit.Query{Tag: "ul", Class: "pagination"})
		if ul == nil {
			t.Fatalf("%s: missing ul.pagination", relPath)
		}
		items := ul.FindAll(testkit.Query{Tag: "li", Class: "page-item"})
		var info pagerInfo
		info.items = items
		for _, li := range items {
			a := li.FindOne(testkit.Query{Tag: "a"})
			txt := strings.TrimSpace(a.Text())
			info.labels = append(info.labels, txt)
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
		return info
	}

	// Page 1: window [1..5], Previous disabled, no First, has Next & Last
	p1 := inspectPager("posts/index.html")
	if !slices.Equal(p1.nums, []int{1, 2, 3, 4, 5}) || p1.activeNum != 1 || !p1.hasCurrentSR {
		t.Fatalf("page 1 unexpected: nums=%v active=%d sr=%v", p1.nums, p1.activeNum, p1.hasCurrentSR)
	}
	if slices.Contains(p1.labels, "First") || !p1.items[0].HasClass("disabled") ||
		!slices.Contains(p1.labels, "Next") || !slices.Contains(p1.labels, "Last") {
		t.Fatalf("page 1 labels/disabled unexpected: %v", p1.labels)
	}

	// Page 4 (middle): window [2..6], has First, Previous, Next, Last
	p4 := inspectPager("posts/page/4/index.html")
	if !slices.Equal(p4.nums, []int{2, 3, 4, 5, 6}) || p4.activeNum != 4 || !p4.hasCurrentSR {
		t.Fatalf("page 4 unexpected: nums=%v active=%d sr=%v", p4.nums, p4.activeNum, p4.hasCurrentSR)
	}
	if p4.labels[0] != "First" || p4.labels[1] != "Previous" || p4.items[1].HasClass("disabled") ||
		p4.labels[len(p4.labels)-2] != "Next" || p4.labels[len(p4.labels)-1] != "Last" {
		t.Fatalf("page 4 labels unexpected: %v", p4.labels)
	}

	// Page 7 (last): window [3..7], has First & Previous, Next disabled, no Last
	p7 := inspectPager("posts/page/7/index.html")
	if !slices.Equal(p7.nums, []int{3, 4, 5, 6, 7}) || p7.activeNum != 7 || !p7.hasCurrentSR {
		t.Fatalf("page 7 unexpected: nums=%v active=%d sr=%v", p7.nums, p7.activeNum, p7.hasCurrentSR)
	}
	if !slices.Contains(p7.labels, "First") || !slices.Contains(p7.labels, "Previous") ||
		slices.Contains(p7.labels, "Last") || !p7.items[len(p7.items)-1].HasClass("disabled") ||
		p7.items[len(p7.items)-1].FindOne(testkit.Query{Tag: "span"}).Attr("aria-disabled") != "true" {
		t.Fatalf("page 7 labels/disabled unexpected: %v", p7.labels)
	}
	p7HTML := testkit.ReadPublicFile(t, pub, "posts/page/7/index.html")
	if !strings.Contains(p7HTML, `<nav aria-label="Pagination">`) || !strings.Contains(p7HTML, `<span class="sr-only"> (current)</span>`) {
		t.Fatal("pagination missing <nav aria-label=\"Pagination\"> or leading space before (current)")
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
	twoDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, twoPub, "posts/index.html"))
	activeLink := twoDOM.FindOne(testkit.Query{Tag: "li", Class: "active"}).FindOne(testkit.Query{Tag: "a"})
	if activeLink == nil || activeLink.Attr("aria-current") != "page" || activeLink.FindOne(testkit.Query{Tag: "span", Class: "sr-only"}) == nil {
		t.Fatalf("2-page paginator active link missing aria-current/sr-only: %+v", activeLink)
	}
}
