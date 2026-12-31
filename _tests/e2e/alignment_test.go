package e2e

import (
	"math"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestMultiColumnSubgridAlignment(t *testing.T) {
	srv := buildAndServeE2ESite(t, "", map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/items.md": "+++\nfragment = \"items\"\nweight = 10\ntitle = \"ITEMS\"\n+++\n",
		"content/_index/items/i1.md": "+++\nweight = 10\ntitle = \"Short\"\n[asset]\n  icon = \"fas fa-bolt\"\n+++\nFirst description.\n",
		"content/_index/items/i2.md": "+++\nweight = 20\ntitle = \"Very Long Multi Line Item Heading That Wraps Across Multiple Lines\"\n[asset]\n  icon = \"fas fa-cog\"\n+++\nSecond description.\n",
		"content/_index/items/i3.md": "+++\nweight = 30\ntitle = \"Mid\"\n[asset]\n  icon = \"fas fa-star\"\n+++\nThird description.\n",
		"content/_index/member.md": "+++\nfragment = \"member\"\nweight = 20\ntitle = \"TEAM\"\n+++\n",
		"content/_index/member/m1.md": "+++\nweight = 10\ntitle = \"Short Name\"\nposition = \"Lead\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  text = \"GH\"\n  url = \"https://example.test/1\"\n+++\nBio one.\n",
		"content/_index/member/m2.md": "+++\nweight = 20\ntitle = \"Extremely Long Team Member Full Name That Wraps Across Two Or Three Lines\"\nposition = \"Engineer\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  text = \"GH\"\n  url = \"https://example.test/2\"\n+++\nBio two.\n",
		"content/_index/member/m3.md": "+++\nweight = 30\ntitle = \"Third\"\nposition = \"Designer\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  text = \"GH\"\n  url = \"https://example.test/3\"\n+++\nBio three.\n",
		"content/_index/list.md": "+++\nfragment = \"list\"\nweight = 30\nsection = \"blog\"\nlayout = \"tiles\"\nread_more = true\n+++\n",
		"content/blog/_index.md": "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/a.md": "+++\nfragment = \"content\"\ntitle = \"Short Post\"\ndate = \"2025-02-01\"\n+++\nSummary A\n",
		"content/blog/b.md": "+++\nfragment = \"content\"\ntitle = \"A Very Long Blog Post Title That Deliberately Wraps Onto Multiple Lines In The Card Header\"\ndate = \"2025-01-01\"\n+++\nSummary B\n",
	}, "\n[markup.goldmark.renderer]\n  unsafe = true\n")

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/")
	b.SetViewport(1200, 800)
	b.WaitCount("#items .items-description", 3)

	var desk struct {
		ItemsDescTops   []float64 `json:"itemsDescTops"`
		MemberMetaTops  []float64 `json:"memberMetaTops"`
		MemberIconTops  []float64 `json:"memberIconTops"`
		MemberBioTops   []float64 `json:"memberBioTops"`
		ListContentTops []float64 `json:"listContentTops"`
		ListFooterTops  []float64 `json:"listFooterTops"`
	}
	b.Eval(`(() => {
		const tops = (sel) => Array.from(document.querySelectorAll(sel)).map(el => el.getBoundingClientRect().top);
		return {
			itemsDescTops: tops('#items .items-description'),
			memberMetaTops: tops('#member .member-meta'),
			memberIconTops: tops('#member .member-icons'),
			memberBioTops: tops('#member .member-bio'),
			listContentTops: tops('#list .card-content'),
			listFooterTops: tops('#list .card-footer'),
		};
	})()`, &desk)

	assertAligned := func(name string, vals []float64, want int) {
		t.Helper()
		if len(vals) != want {
			t.Fatalf("%s count = %d, want %d", name, len(vals), want)
		}
		for i := 1; i < len(vals); i++ {
			if math.Abs(vals[i]-vals[0]) > 2.0 {
				t.Fatalf("%s misaligned: %v", name, vals)
			}
		}
	}
	assertAligned("items.items-description", desk.ItemsDescTops, 3)
	assertAligned("member.member-meta", desk.MemberMetaTops, 3)
	assertAligned("member.member-icons", desk.MemberIconTops, 3)
	assertAligned("member.member-bio", desk.MemberBioTops, 3)
	assertAligned("list.card-content", desk.ListContentTops, 2)
	assertAligned("list.card-footer", desk.ListFooterTops, 2)

	b.SetViewport(375, 667)
	var mob struct {
		GridAutoRows string  `json:"gridAutoRows"`
		Overflow     bool    `json:"overflow"`
		Col1Top      float64 `json:"col1Top"`
		Col2Top      float64 `json:"col2Top"`
	}
	b.Eval(`(() => {
		const cols = document.querySelectorAll('#items .items-column');
		return {
			gridAutoRows: getComputedStyle(cols[0]).gridAutoRows,
			overflow: document.documentElement.scrollWidth > window.innerWidth,
			col1Top: cols[0].getBoundingClientRect().top,
			col2Top: cols[1].getBoundingClientRect().top,
		};
	})()`, &mob)
	if mob.GridAutoRows != "auto" || mob.Overflow || !(mob.Col2Top > mob.Col1Top) {
		t.Fatalf("unexpected mobile layout state: %+v", mob)
	}
}
