package fragments

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reMemberStackNoTitle = regexp.MustCompile(`<span class="fa-stack fa-2x m-2">\s*<a href="https://github.com/solo"`)

func TestMemberFragmentMultiAndSingleAccessibleIcons(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":        "+++\nheadless = true\n+++\n",
		"content/_index/member_multi.md": "+++\nfragment = \"member\"\nweight = 30\ntitle = \"TEAM_MULTI\"\nbackground = \"dark\"\n+++\n",
		"content/_index/member_multi/alice.md": "+++\nweight = 10\ntitle = \"Alice Dev\"\nposition = \"CTO\"\n" +
			"reports_to = \"Board\"\nlives_in = \"Berlin\"\nscope = [\"Arch\", \"Ops\"]\n" +
			"[asset]\n  image = \"sample.png\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  text = \"GH\"\n  url = \"https://example.test/alice\"\n+++\nAlice bio\n",
		"content/_index/member_multi/bob.md": "+++\nweight = 20\ntitle = \"Bob Dev\"\nposition = \"Lead\"\n+++\nBob bio\n",
		"content/_index/member_single.md":    "+++\nfragment = \"member\"\nweight = 32\ntitle = \"TEAM_SINGLE\"\nbackground = \"dark\"\n+++\n",
		"content/_index/member_single/solo.md": "+++\nweight = 10\ntitle = \"Solo Founder\"\nposition = \"CEO\"\ncompany = \"AcmeInc\"\n" +
			"reports_to = \"Users\"\nlives_in = \"Munich\"\nscope = [\"Product\"]\n" +
			"[[icons]]\n  icon = \"fab fa-twitter\"\n  text = \"TW\"\n  url = \"https://example.test/solo\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  url = \"https://github.com/solo\"\n" +
			"[[icons]]\n  icon = \"fas fa-fw\"\n  url = \"https://mastodon.example.test/@solo\"\n" +
			"[[icons]]\n  icon = \"\"\n  url = \"/contact\"\n+++\nSolo bio\n\nSecond bio paragraph\n",
		"content/_index/member_single_asset.md": "+++\nfragment = \"member\"\nweight = 34\ntitle = \"TEAM_ASSET\"\nbackground = \"primary\"\n+++\n",
		"content/_index/member_single_asset/solo_img.md": "+++\nweight = 10\ntitle = \"Asset Solo\"\n" +
			"[asset]\n  image = \"sample.png\"\n" +
			"[[icons]]\n  icon = \"fab fa-github\"\n  text = \"GH\"\n  url = \"https://github.com/asset\"\n+++\nAsset bio\n",
	}, testkit.WithExtraConfig("\n[markup.goldmark.renderer]\n  unsafe = true\n"), testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "member/index.html")
	if strings.Contains(html, "</img>") {
		t.Fatal("unexpected closing </img> tag")
	}
	dom := testkit.ParseHTML(html)

	// Multi-member grid (promoted first titled fragment h1 -> member names are h2, metadata uses div.h5/div.h6)
	mMulti := dom.FindOne(testkit.Query{Tag: "section", ID: "member_multi"})
	h2s := mMulti.FindAll(testkit.Query{Tag: "h2"})
	var names []string
	for _, h := range h2s {
		names = append(names, strings.TrimSpace(h.Text()))
	}
	if !slices.Equal(names, []string{"Alice Dev", "Bob Dev"}) {
		t.Fatalf("member_multi h2 names = %v", names)
	}
	if mMulti.FindOne(testkit.Query{Tag: "h5"}) != nil || mMulti.FindOne(testkit.Query{Tag: "h6"}) != nil {
		t.Fatal("member_multi metadata should use div.h5/div.h6 instead of h5/h6")
	}
	if len(mMulti.FindAll(testkit.Query{Tag: "img"})) != 1 {
		t.Fatalf("expected 1 img in member_multi (bob has no asset)")
	}
	if !mMulti.FindOne(testkit.Query{Tag: "img"}).HasClass("border-white") {
		t.Fatal("expected border-white on dark member img")
	}
	for _, want := range []string{"CTO", "Reports to", "Board", "Lives in", "Berlin", "Arch", "Ops"} {
		if !strings.Contains(mMulti.Text(), want) {
			t.Fatalf("member_multi missing %q", want)
		}
	}
	if mMulti.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/alice"}}) == nil {
		t.Fatal("missing Alice social link")
	}

	// Single-member card
	mSingle := dom.FindOne(testkit.Query{Tag: "section", ID: "member_single"})
	card := mSingle.FindOne(testkit.Query{Tag: "div", Class: "card"})
	if card == nil ||
		strings.TrimSpace(card.FindOne(testkit.Query{Tag: "h3", Class: "h1"}).Text()) != "Solo Founder" ||
		card.FindOne(testkit.Query{Tag: "h1"}) != nil ||
		!strings.Contains(card.Text(), "AcmeInc") ||
		!strings.Contains(card.Text(), "Product") {
		t.Fatal("unexpected single member card")
	}

	gh := card.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/solo"}})
	if gh == nil || gh.Attr("aria-label") != "Github" ||
		strings.TrimSpace(gh.FindOne(testkit.Query{Tag: "span", Class: "sr-only"}).Text()) != "Github" {
		t.Fatalf("unexpected accessible GitHub icon link: %+v", gh)
	}
	if !reMemberStackNoTitle.MatchString(html) {
		t.Fatal("expected no title attribute on icon stack without text")
	}
	for _, icon := range gh.FindAll(testkit.Query{Tag: "i"}) {
		if icon.Attr("aria-hidden") != "true" {
			t.Fatalf("expected aria-hidden=true on decorative icon: %+v", icon.Attrs)
		}
	}
	if card.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/solo"}}) == nil {
		t.Fatal("missing Twitter link")
	}
	if !strings.Contains(html, `<span class="fa-stack fa-2x m-2" title="TW">`) ||
		strings.Contains(html, `title=""`) ||
		strings.Contains(html, `<span class="sr-only"></span>`) {
		t.Fatal("unexpected title / sr-only markup in member icons")
	}
	if !strings.Contains(card.FindOne(testkit.Query{Tag: "div", Class: "description"}).Text(), "Solo bio") {
		t.Fatal("missing Solo bio")
	}
	if len(card.FindAll(testkit.Query{Tag: "img"})) != 0 ||
		card.FindOne(testkit.Query{Tag: "div", Class: "text-dark"}) == nil ||
		card.FindOne(testkit.Query{Tag: "div", Class: "col-lg-4"}) == nil ||
		card.FindOne(testkit.Query{Tag: "div", Class: "col-lg-8"}) == nil ||
		card.FindOne(testkit.Query{Tag: "div", Class: "align-items-center"}) != nil ||
		len(card.FindOne(testkit.Query{Tag: "div", Class: "description"}).FindAll(testkit.Query{Tag: "p"})) != 2 {
		t.Fatalf("unexpected dark single-member no-asset layout")
	}
	for _, circle := range card.FindAll(testkit.Query{Tag: "i", Class: "fa-circle"}) {
		if !circle.HasClass("text-primary") || circle.HasClass("text-dark") {
			t.Fatalf("single-member white-card icon circle should use text-primary, got %v", circle.Classes())
		}
	}
	for _, inner := range card.FindAll(testkit.Query{Tag: "i", Class: "fa-stack-1x"}) {
		if !inner.HasClass("text-on-primary") {
			t.Fatalf("single-member white-card inner icon should use text-on-primary, got %v", inner.Classes())
		}
	}
	if card.FindOne(testkit.Query{Tag: "div", Class: "font-weight-bold"}) != nil {
		t.Fatalf("member scope should not have font-weight-bold")
	}
	mast := card.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://mastodon.example.test/@solo"}})
	relLink := card.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/contact"}})
	if mast == nil || mast.Attr("aria-label") != "mastodon.example.test" ||
		relLink == nil || relLink.Attr("aria-label") != "/contact" {
		t.Fatalf("unexpected Tier 3 accessible icon labels: mast=%+v rel=%+v", mast, relLink)
	}

	mSingleImg := dom.FindOne(testkit.Query{Tag: "section", ID: "member_single_asset"})
	imgCard := mSingleImg.FindOne(testkit.Query{Tag: "div", Class: "card"})
	if imgCard == nil ||
		len(imgCard.FindAll(testkit.Query{Tag: "img"})) != 1 ||
		imgCard.FindOne(testkit.Query{Tag: "div", Class: "align-items-center"}) == nil ||
		imgCard.FindOne(testkit.Query{Tag: "div", Class: "col-lg-5"}) == nil ||
		imgCard.FindOne(testkit.Query{Tag: "div", Class: "col-lg-7"}) == nil ||
		imgCard.FindOne(testkit.Query{Tag: "div", Class: "p-4"}) == nil ||
		!imgCard.FindOne(testkit.Query{Tag: "img"}).HasClass("border-dark") ||
		imgCard.FindOne(testkit.Query{Tag: "i", Class: "fa-circle"}).HasClass("text-dark") {
		t.Fatalf("unexpected primary single-member with-asset layout")
	}
}

func TestMemberDefaultSafeGoldmarkNoDoubleMarkdownifyAndVisibleCount(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/team.md":    "+++\nfragment = \"member\"\nweight = 10\nbackground = \"light\"\n+++\n",
		"content/_index/team/m1.md": "+++\nweight = 10\ntitle = \"One\"\n[[icons]]\n  icon = \"fab fa-github\"\n  url = \"https://github.com/one\"\n+++\nBio with **bold** and <span>raw</span>.\n",
		"content/_index/team/m2.md": "+++\nweight = 20\ntitle = \"Two\"\n+++\nSecond bio.\n",
		"content/_index/team/m3.md": "+++\nweight = 30\ntitle = \"Hidden\"\nhide = true\n+++\nHidden bio.\n",
		"content/_index/team/m4.md": "+++\nweight = 40\ntitle = \"Disabled\"\ndisabled = true\n+++\nDisabled bio.\n",
	}, testkit.WithExpectedWarnings(regexp.MustCompile("Raw HTML omitted")))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "member/safe.html")
	if strings.Contains(html, "<span>raw</span>") || strings.Contains(html, "&lt;!-- raw HTML omitted --&gt;") {
		t.Fatalf("unexpected double-markdownified/raw HTML comment in member output:\n%s", html)
	}
	dom := testkit.ParseHTML(html)
	grid := dom.FindOne(testkit.Query{Tag: "div", Class: "member-grid"})
	if grid == nil || !grid.HasClass("member-cols-2") {
		t.Fatalf("expected member-cols-2 after excluding hidden/disabled members, got %+v", grid)
	}
	gh := grid.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/one"}})
	if gh == nil || gh.Attr("aria-label") != "Github" {
		t.Fatalf("expected accessible aria-label on multi-member icon, got %+v", gh)
	}
}

func TestMemberGridRendersCompanyAndDashIndexSubitem(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                  "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":            "+++\nheadless = true\n+++\n",
		"content/_index/team.md":             "+++\nfragment = \"member\"\nweight = 10\n+++\n",
		"content/_index/team/alice.md":       "+++\nweight = 10\ntitle = \"Alice\"\ncompany = \"ACME_GRID\"\n+++\n",
		"content/_index/team/search-index.md": "+++\nweight = 20\ntitle = \"Search Index Member\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "member-grid-company/index.html")
	dom := testkit.ParseHTML(html)
	grid := dom.FindOne(testkit.Query{Tag: "div", Class: "member-grid"})
	if grid == nil || !grid.HasClass("member-cols-2") {
		t.Fatalf("expected member-cols-2 including search-index.md subitem, got %+v", grid)
	}
	if !strings.Contains(grid.Text(), "Search Index Member") {
		t.Fatal("expected search-index.md member to be rendered")
	}
	metas := grid.FindAll(testkit.Query{Tag: "div", Class: "member-meta"})
	if len(metas) != 2 || !strings.Contains(metas[0].FindOne(testkit.Query{Tag: "div", Class: "h6"}).Text(), "ACME_GRID") {
		t.Fatalf("expected first grid member .member-meta div.h6 to contain ACME_GRID, got %+v", metas)
	}
}

func TestMemberSingleHeadingHierarchyAndPrimaryH1(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		"content/solo/index.md": "+++\ntitle = \"Solo\"\n+++\n",
		"content/solo/member1.md": "+++\nfragment = \"member\"\nweight = 10\n+++\n",
		"content/solo/member1/p.md": "+++\nweight = 10\ntitle = \"First Person\"\nposition = \"Founder\"\ncompany = \"Acme\"\n+++\nBio.\n",
		"content/solo/member2.md": "+++\nfragment = \"member\"\nweight = 20\n+++\n",
		"content/solo/member2/p.md": "+++\nweight = 10\ntitle = \"Second Person\"\n+++\nBio.\n",
		"content/with-hero/index.md": "+++\ntitle = \"With Hero\"\n+++\n",
		"content/with-hero/hero.md":  "+++\nfragment = \"hero\"\nweight = 5\ntitle = \"Hero H1\"\n+++\n",
		"content/with-hero/member.md": "+++\nfragment = \"member\"\nweight = 10\n+++\n",
		"content/with-hero/member/p.md": "+++\nweight = 10\ntitle = \"After Hero\"\n+++\nBio.\n",
		"content/title-page/index.md": "+++\ntitle = \"Team Page\"\n+++\n",
		"content/title-page/member.md": "+++\nfragment = \"member\"\nweight = 10\ntitle_page = true\n+++\n",
		"content/title-page/member/p.md": "+++\nweight = 10\ntitle = \"Page Solo\"\n+++\nBio.\n",
	})

	soloDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "solo/index.html"))
	if m1 := soloDOM.FindOne(testkit.Query{Tag: "section", ID: "member1"}); m1.FindOne(testkit.Query{Tag: "h1"}) == nil ||
		strings.TrimSpace(m1.FindOne(testkit.Query{Tag: "h1"}).Text()) != "First Person" {
		t.Fatal("expected first untitled single-member without page h1 to emit <h1>")
	}
	if soloDOM.FindOne(testkit.Query{Tag: "section", ID: "member1"}).FindOne(testkit.Query{Tag: "h5"}) != nil ||
		soloDOM.FindOne(testkit.Query{Tag: "section", ID: "member1"}).FindOne(testkit.Query{Tag: "h6"}) != nil {
		t.Fatal("single-member metadata should use div.h5/div.h6 instead of h5/h6")
	}
	if m2 := soloDOM.FindOne(testkit.Query{Tag: "section", ID: "member2"}); m2.FindOne(testkit.Query{Tag: "h2", Class: "h1"}) == nil {
		t.Fatal("expected second untitled single-member to emit <h2 class=\"h1\">")
	}

	heroDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "with-hero/index.html"))
	if len(heroDOM.FindAll(testkit.Query{Tag: "h1"})) != 1 {
		t.Fatal("expected exactly 1 <h1> on page with hero + untitled single-member")
	}
	if heroDOM.FindOne(testkit.Query{Tag: "section", ID: "member"}).FindOne(testkit.Query{Tag: "h2", Class: "h1"}) == nil {
		t.Fatal("expected untitled single-member after hero to emit <h2 class=\"h1\">")
	}

	tpDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "title-page/index.html"))
	tpSec := tpDOM.FindOne(testkit.Query{Tag: "section", ID: "member"})
	if tpSec.FindOne(testkit.Query{Tag: "h1"}) == nil || tpSec.FindOne(testkit.Query{Tag: "h2", Class: "h1"}) == nil {
		t.Fatal("expected title_page single-member to emit <h1> title and <h2 class=\"h1\"> member name")
	}
}
