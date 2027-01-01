package fragments

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestListFragmentTiledCompactReadMoreAndCrossSection(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/blog_list.md": "+++\nfragment = \"list\"\nweight = 80\nsection = \"blog\"\ncount = 2\n+++\n",
		"content/blog/_index.md":      "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/blog/_index/list_tiled.md": "+++\nfragment = \"list\"\nweight = 10\nlayout = \"tiles\"\n" +
			"subsections = true\nsubsection_leaves = true\ndisplay_date = true\ndisplay_categories = true\n+++\n",
		"content/blog/_index/list_compact.md": "+++\nfragment = \"list\"\nweight = 20\nlayout = \"compact\"\nbackground = \"primary\"\n+++\n",
		"content/blog/_index/list_forced_readmore.md": "+++\nfragment = \"list\"\nweight = 30\nlayout = \"list\"\nbackground = \"primary\"\n" +
			"read_more = true\n+++\n",
		"content/blog/entry.md": "+++\nfragment = \"content\"\ntitle = \"Tiled Entry\"\ndate = \"2025-04-01\"\n" +
			"categories = [\"news\"]\n[asset]\n  image = \"sample.png\"\n+++\n" +
			"Intro summary\n<!--more-->\nTiled body\n",
		"content/blog/short.md":         "+++\nfragment = \"content\"\ntitle = \"Short Entry\"\ndate = \"2025-04-02\"\n+++\nShort body\n",
		"content/blog/sub/_index.md":    "+++\ntitle = \"Sub Section\"\n+++\n",
		"content/blog/sub/sub_entry.md": "+++\nfragment = \"content\"\ntitle = \"Sub Leaf Entry\"\n+++\nSub leaf text\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	// Cross-section list on homepage
	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	cross := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "blog_list"})
	if cross == nil || len(cross.FindAll(testkit.Query{Tag: "article"})) != 2 {
		t.Fatal("expected 2 articles in cross-section #blog_list")
	}

	blogHTML := testkit.ReadPublicFile(t, pub, "blog/index.html")
	testkit.AssertBalancedHTML(t, blogHTML, "blog/index.html")
	if !strings.Contains(blogHTML, "/styles/syna/list") {
		t.Fatal("blog/index.html with list fragments must load styles/syna/list stylesheet")
	}
	dom := testkit.ParseHTML(blogHTML)

	// Tiled list
	tiled := dom.FindOne(testkit.Query{Tag: "section", ID: "list_tiled"})
	if tiledItems := tiled.FindOne(testkit.Query{Tag: "div", Class: "list-items"}); tiledItems == nil || !tiledItems.HasClass("list-layout-tiles") || !tiledItems.HasClass("list-tiled-grid") {
		t.Fatal("tiled list should emit .list-items.list-layout-tiles.list-tiled-grid")
	}
	if tileCol := tiled.FindOne(testkit.Query{Tag: "div", Class: "list-tile-col"}); tileCol == nil || tileCol.HasClass("mb-2") {
		t.Fatal("tiled list .list-tile-col should omit Bootstrap mb-2 (spacing managed by list.css)")
	}
	cards := tiled.FindAll(testkit.Query{Tag: "article", Class: "card"})
	var titles []string
	var entryCard *testkit.HTMLNode
	for _, c := range cards {
		title := strings.TrimSpace(c.FindOne(testkit.Query{Tag: "div", Class: "card-title"}).FindOne(testkit.Query{Tag: "a"}).Text())
		titles = append(titles, title)
		if title == "Tiled Entry" {
			entryCard = c
		}
	}
	for _, want := range []string{"Short Entry", "Tiled Entry", "Sub Section", "Sub Leaf Entry"} {
		if !slices.Contains(titles, want) {
			t.Fatalf("tiled titles %v missing %q", titles, want)
		}
	}
	if len(titles) != 4 {
		t.Fatalf("tiled titles count = %d (%v), want 4", len(titles), titles)
	}
	if entryCard == nil || !strings.Contains(entryCard.Text(), "Intro summary") || strings.Contains(entryCard.Text(), "Tiled body") ||
		entryCard.FindOne(testkit.Query{Tag: "span", Class: "publish-date"}) == nil ||
		strings.TrimSpace(entryCard.FindOne(testkit.Query{Tag: "div", Class: "categories"}).Text()) != "news" ||
		entryCard.FindOne(testkit.Query{Tag: "img"}).Attr("src") != "/images/sample.png" {
		t.Fatal("unexpected tiled entry card")
	}
	readMore := entryCard.FindOne(testkit.Query{Tag: "div", Class: "card-footer"}).FindOne(testkit.Query{Tag: "a"})
	if readMore.Attr("href") != "/blog/entry/" || !strings.Contains(readMore.Text(), "Read more") {
		t.Fatalf("unexpected read_more link: %+v", readMore)
	}

	// Compact list
	compact := dom.FindOne(testkit.Query{Tag: "section", ID: "list_compact"})
	if compactItems := compact.FindOne(testkit.Query{Tag: "div", Class: "list-items"}); compactItems == nil || !compactItems.HasClass("list-layout-compact") {
		t.Fatal("compact list should emit .list-items.list-layout-compact")
	}
	compactArticles := compact.FindAll(testkit.Query{Tag: "article"})
	if len(compactArticles) == 0 {
		t.Fatal("expected compact articles")
	}
	for _, art := range compactArticles {
		if !art.HasClass("list-item") || !art.HasClass("mb-2") || art.FindOne(testkit.Query{Tag: "h2", Class: "h5"}) == nil || art.FindOne(testkit.Query{Tag: "h4"}) != nil {
			t.Fatal("unexpected compact article structure")
		}
	}
	if len(compact.FindAll(testkit.Query{Tag: "div", Class: "categories"})) != 0 ||
		len(compact.FindAll(testkit.Query{Tag: "img"})) != 0 ||
		strings.Contains(compact.Text(), "Read more") {
		t.Fatal("compact list should suppress categories, images, and Read more")
	}

	// Forced read_more=true on default dark primary bg -> badge-light
	forced := dom.FindOne(testkit.Query{Tag: "section", ID: "list_forced_readmore"})
	if forcedItems := forced.FindOne(testkit.Query{Tag: "div", Class: "list-items"}); forcedItems == nil || !forcedItems.HasClass("list-layout-list") {
		t.Fatal("list layout should emit .list-items.list-layout-list")
	}
	if forced.FindOne(testkit.Query{Tag: "div", Class: "list-item-summary"}) == nil {
		t.Fatal("list layout with summary should emit .list-item-summary")
	}
	forcedReadMore := forced.FindAll(testkit.Query{Tag: "a", Class: "badge-light"})
	if len(forcedReadMore) < 2 {
		t.Fatal("expected >= 2 badge-light read_more links")
	}
	for _, a := range forcedReadMore {
		if !a.HasClass("list-item-read-more") {
			t.Fatalf("expected .list-item-read-more on read_more link, got class=%q", a.Attr("class"))
		}
	}
}

func TestListFragmentSortingOrder(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/news/_index.md":    "+++\ntitle = \"News\"\n+++\n",
		"content/news/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/news/_index/list_desc.md": "+++\nfragment = \"list\"\nweight = 10\ncount = 10\n+++\n",
		"content/news/_index/list_asc.md":  "+++\nfragment = \"list\"\nweight = 20\ncount = 10\nsort_order = \"asc\"\n+++\n",
		"content/news/oldest.md":    "+++\nfragment = \"content\"\ntitle = \"Oldest\"\ndate = \"2025-01-01\"\n+++\nOld\n",
		"content/news/middle.md":    "+++\nfragment = \"content\"\ntitle = \"Middle\"\ndate = \"2025-02-01\"\n+++\nMid\n",
		"content/news/newest.md":    "+++\nfragment = \"content\"\ntitle = \"Newest\"\ndate = \"2025-03-01\"\n+++\nNew\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "news/index.html"))
	titlesIn := func(sectionID string) []string {
		t.Helper()
		sec := dom.FindOne(testkit.Query{Tag: "section", ID: sectionID})
		if sec == nil {
			t.Fatalf("missing section #%s", sectionID)
		}
		var out []string
		for _, art := range sec.FindAll(testkit.Query{Tag: "article"}) {
			a := art.FindOne(testkit.Query{Tag: "a"})
			out = append(out, strings.TrimSpace(a.Text()))
		}
		return out
	}

	if got := titlesIn("list_desc"); !slices.Equal(got, []string{"Newest", "Middle", "Oldest"}) {
		t.Fatalf("list_desc order = %v, want [Newest Middle Oldest]", got)
	}
	if got := titlesIn("list_asc"); !slices.Equal(got, []string{"Oldest", "Middle", "Newest"}) {
		t.Fatalf("list_asc order = %v, want [Oldest Middle Newest]", got)
	}
}

func TestListLeafBundleReadMoreLinksToArticlePermalink(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/list_tiled.md":  "+++\nfragment = \"list\"\nweight = 10\nsection = \"blog\"\nlayout = \"tiles\"\n+++\n",
		"content/_index/list_plain.md":  "+++\nfragment = \"list\"\nweight = 20\nsection = \"blog\"\nlayout = \"list\"\nread_more = true\n+++\n",
		"content/blog/_index.md":        "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/bundled/index.md": "+++\ntitle = \"Bundled Post\"\ndate = \"2025-05-01\"\n+++\n",
		"content/blog/bundled/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\n" +
			"Bundle intro\n<!--more-->\nBundle rest\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	tiled := dom.FindOne(testkit.Query{Tag: "section", ID: "list_tiled"})
	tiledMore := tiled.FindOne(testkit.Query{Tag: "div", Class: "card-footer"}).FindOne(testkit.Query{Tag: "a"})
	if tiledMore == nil || tiledMore.Attr("href") != "/blog/bundled/" {
		t.Fatalf("tiled leaf-bundle read_more href = %v, want /blog/bundled/", tiledMore)
	}

	plain := dom.FindOne(testkit.Query{Tag: "section", ID: "list_plain"})
	plainMore := plain.FindOne(testkit.Query{Tag: "a", Class: "badge"})
	if plainMore == nil || plainMore.Attr("href") != "/blog/bundled/" {
		t.Fatalf("plain leaf-bundle read_more href = %v, want /blog/bundled/", plainMore)
	}
}

func TestListReadMoreTriStateNormalAndTiled(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/norm_default.md":  "+++\nfragment = \"list\"\nweight = 10\nsection = \"blog\"\nlayout = \"list\"\n+++\n",
		"content/_index/norm_false.md":    "+++\nfragment = \"list\"\nweight = 20\nsection = \"blog\"\nlayout = \"list\"\nread_more = false\n+++\n",
		"content/_index/norm_true.md":     "+++\nfragment = \"list\"\nweight = 30\nsection = \"blog\"\nlayout = \"list\"\nread_more = true\n+++\n",
		"content/_index/tiled_default.md": "+++\nfragment = \"list\"\nweight = 40\nsection = \"blog\"\nlayout = \"tiles\"\n+++\n",
		"content/_index/tiled_false.md":   "+++\nfragment = \"list\"\nweight = 50\nsection = \"blog\"\nlayout = \"tiles\"\nread_more = false\n+++\n",
		"content/_index/tiled_true.md":    "+++\nfragment = \"list\"\nweight = 60\nsection = \"blog\"\nlayout = \"tiles\"\nread_more = true\n+++\n",
		"content/blog/_index.md":          "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/long.md":            "+++\nfragment = \"content\"\ntitle = \"Long\"\ndate = \"2025-02-01\"\n+++\nSummary\n<!--more-->\nBody\n",
		"content/blog/short.md":           "+++\nfragment = \"content\"\ntitle = \"Short\"\ndate = \"2025-01-01\"\n+++\nShort body\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	for _, tc := range []struct {
		id        string
		tiled     bool
		wantCount int
	}{
		{"norm_default", false, 1},
		{"norm_false", false, 0},
		{"norm_true", false, 2},
		{"tiled_default", true, 1},
		{"tiled_false", true, 0},
		{"tiled_true", true, 2},
	} {
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: tc.id}, "#"+tc.id)
		if gotArts := len(sec.FindAll(testkit.Query{Tag: "article"})); gotArts != 2 {
			t.Fatalf("%s article count = %d, want 2", tc.id, gotArts)
		}
		var got int
		if tc.tiled {
			got = len(sec.FindAll(testkit.Query{Tag: "div", Class: "card-footer"}))
		} else {
			got = len(sec.FindAll(testkit.Query{Tag: "a", Class: "badge"}))
		}
		if got != tc.wantCount {
			t.Fatalf("%s read_more count = %d, want %d", tc.id, got, tc.wantCount)
		}
	}
}

func TestListSectionResolutionDefaultNestedRootAndExplicit(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                     "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":               "+++\nheadless = true\n+++\n",
		"content/_index/list_explicit_sub.md":   "+++\nfragment = \"list\"\nweight = 10\nsection = \"docs/sub\"\n+++\n",
		"content/root_note.md":                  "+++\nfragment = \"content\"\ntitle = \"Root Note\"\n+++\nRoot\n",
		"content/docs/_index.md":                "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/top_doc.md":               "+++\nfragment = \"content\"\ntitle = \"Top Doc\"\n+++\nTop\n",
		"content/docs/sub/_index.md":            "+++\ntitle = \"Sub\"\n+++\n",
		"content/docs/sub/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/docs/sub/_index/list_default.md": "+++\nfragment = \"list\"\nweight = 10\n+++\n",
		"content/docs/sub/p1/index.md":           "+++\ntitle = \"P1\"\n+++\n",
		"content/docs/sub/p1/list_root.md":      "+++\nfragment = \"list\"\nweight = 20\nsection = \"/\"\nsubsections = false\n+++\n",
		"content/docs/sub/sub_doc.md":           "+++\nfragment = \"content\"\ntitle = \"Sub Doc\"\n+++\nSub\n",
		"content/about/index.md":                "+++\ntitle = \"About\"\n+++\n",
		"content/about/list_empty_sec.md":       "+++\nfragment = \"list\"\nweight = 10\nsection = \"\"\nsubsections = false\n+++\n",
	})

	articleTitles := func(sec *testkit.HTMLNode) []string {
		t.Helper()
		var out []string
		for _, art := range sec.FindAll(testkit.Query{Tag: "article"}) {
			if a := art.FindOne(testkit.Query{Tag: "a"}); a != nil {
				out = append(out, strings.TrimSpace(a.Text()))
			}
		}
		return out
	}

	subDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/sub/index.html"))
	defTitles := articleTitles(subDOM.FindOne(testkit.Query{Tag: "section", ID: "list_default"}))
	if !slices.Equal(defTitles, []string{"P1", "Sub Doc"}) {
		t.Fatalf("nested default list titles = %v, want [P1 Sub Doc]", defTitles)
	}
	p1DOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "docs/sub/p1/index.html"))
	rootTitles := articleTitles(p1DOM.FindOne(testkit.Query{Tag: "section", ID: "list_root"}))
	if !slices.Contains(rootTitles, "Root Note") || slices.Contains(rootTitles, "Sub Doc") || slices.Contains(rootTitles, "Top Doc") {
		t.Fatalf("explicit section=\"/\" list titles = %v", rootTitles)
	}

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	expTitles := articleTitles(homeDOM.FindOne(testkit.Query{Tag: "section", ID: "list_explicit_sub"}))
	if !slices.Equal(expTitles, []string{"P1", "Sub Doc"}) {
		t.Fatalf("explicit section=\"docs/sub\" titles = %v, want [P1 Sub Doc]", expTitles)
	}

	aboutDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "about/index.html"))
	emptyTitles := articleTitles(aboutDOM.FindOne(testkit.Query{Tag: "section", ID: "list_empty_sec"}))
	if !slices.Equal(emptyTitles, []string{"About", "Root Note"}) {
		t.Fatalf("about/index.html #list_empty_sec titles = %v, want [About Root Note]", emptyTitles)
	}
}

func TestListLeafPagesWithoutContentFragmentActivePageAndAnchorize(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                              "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":                        "+++\nheadless = true\n+++\n",
		"content/_index/norm.md":                         "+++\nfragment = \"list\"\nweight = 10\nsection = \"blog\"\ndisplay_categories = true\n+++\n",
		"content/_index/tiled.md":                        "+++\nfragment = \"list\"\nweight = 20\nsection = \"blog\"\nlayout = \"tiles\"\ndisplay_categories = true\n+++\n",
		"content/_index/collapse_special.md":             "+++\nfragment = \"list\"\nweight = 30\nsection = \"blog\"\ncollapsible = true\n+++\n",
		"content/blog/_index.md":                         "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/landing/index.md":                  "+++\ntitle = \"Landing\"\ncategories = [\"launch\"]\ndate = \"2025-05-01\"\n+++\n",
		"content/blog/landing/hero.md":                   "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Hero\"\n+++\n",
		"content/blog/Getting Started (v2)!/index.md":    "+++\ntitle = \"Getting Started (v2)!\"\ndate = \"2025-05-02\"\n+++\n",
		"content/blog/Getting Started (v2)!/content.md":  "+++\nfragment = \"content\"\nweight = 10\n+++\nGuide body\n",
		"content/blog/p1/index.md":                       "+++\ntitle = \"Post One\"\ndate = \"2025-05-03\"\n+++\n",
		"content/blog/p1/list.md":                        "+++\nfragment = \"list\"\nweight = 10\nsection = \"blog\"\ncollapsible = true\n+++\n",
		"content/blog/p1/host_content.md":                "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Host\"\n[sidebar]\n  align = \"left\"\n+++\nMain\n",
		"content/blog/p1/badge_btn.md":                   "+++\nfragment = \"buttons\"\nslot = \"host_content/sidebar\"\nweight = 10\n[[buttons]]\n  text = \"SLOTTED_BTN\"\n  url = \"/go\"\n+++\n",
		"content/blog/p2/index.md":                       "+++\ntitle = \"Post Two\"\ndate = \"2025-05-04\"\n+++\n",
		"content/blog/p2/content.md":                     "+++\nfragment = \"content\"\nweight = 10\n+++\nTwo body\n",
	})

	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, homeHTML, "index.html")
	homeDOM := testkit.ParseHTML(homeHTML)
	for _, id := range []string{"norm", "tiled"} {
		sec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: id})
		if sec.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/blog/landing/"}}) == nil ||
			!strings.Contains(sec.Text(), "launch") {
			t.Fatalf("%s missing leaf bundle without content fragment", id)
		}
	}
	colSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "collapse_special"})
	if colItems := colSec.FindOne(testkit.Query{Tag: "div", Class: "list-items"}); colItems == nil || !colItems.HasClass("list-layout-list") || !colItems.HasClass("list-collapsible") {
		t.Fatal("collapsible list should emit .list-items.list-layout-list.list-collapsible")
	}
	var foundGettingStarted bool
	for _, art := range colSec.FindAll(testkit.Query{Tag: "article"}) {
		if strings.ContainsAny(art.ID(), " ()!") {
			t.Fatalf("article id %q not anchorized", art.ID())
		}
		if strings.Contains(art.Text(), "Getting Started (v2)!") {
			foundGettingStarted = true
			if art.ID() != "list-page-getting-started-v2" {
				t.Fatalf("Getting Started (v2)! article id = %q, want list-page-getting-started-v2", art.ID())
			}
			toggleBtn := art.FindOne(testkit.Query{Tag: "button", Class: "collapse-toggle"})
			if toggleBtn == nil || toggleBtn.Attr("data-target") != "#list-page-getting-started-v2 .collapse" {
				t.Fatalf("unexpected data-target for anchorized article: %+v", toggleBtn)
			}
		}
	}
	if !foundGettingStarted {
		t.Fatal("missing Getting Started (v2)! article in #collapse_special")
	}

	p1HTML := testkit.ReadPublicFile(t, pub, "blog/p1/index.html")
	testkit.AssertBalancedHTML(t, p1HTML, "blog/p1/index.html")
	p1DOM := testkit.ParseHTML(p1HTML)
	p1List := p1DOM.FindOne(testkit.Query{Tag: "section", ID: "list"})
	var activeAndShownCount int
	for _, art := range p1List.FindAll(testkit.Query{Tag: "article"}) {
		hd := art.FindOne(testkit.Query{Tag: "h2", Class: "h4"})
		col := art.FindOne(testkit.Query{Tag: "div", Class: "collapse"})
		btn := art.FindOne(testkit.Query{Tag: "button", Class: "collapse-toggle"})
		isActive := hd != nil && hd.HasClass("active-page")
		isShown := col != nil && col.HasClass("show")
		if isActive != isShown {
			t.Fatalf("active-page (%v) and .collapse.show (%v) must be on the same article (%q)", isActive, isShown, strings.TrimSpace(hd.Text()))
		}
		if btn == nil {
			t.Fatalf("collapsible article %q missing button.collapse-toggle", strings.TrimSpace(hd.Text()))
		}
		if isActive {
			if btn.HasClass("collapsed") || btn.Attr("aria-expanded") != "true" {
				t.Fatalf("active article %q toggle should not have .collapsed and must have aria-expanded=true, got class=%q aria-expanded=%q", strings.TrimSpace(hd.Text()), btn.Attr("class"), btn.Attr("aria-expanded"))
			}
			activeAndShownCount++
			if !strings.Contains(hd.Text(), "Post One") {
				t.Fatalf("wrong active-page heading: %s", hd.Text())
			}
		} else {
			if !btn.HasClass("collapsed") || btn.Attr("aria-expanded") != "false" {
				t.Fatalf("inactive article %q toggle should have .collapsed and aria-expanded=false, got class=%q aria-expanded=%q", strings.TrimSpace(hd.Text()), btn.Attr("class"), btn.Attr("aria-expanded"))
			}
		}
	}
	if activeAndShownCount != 1 {
		t.Fatalf("activeAndShownCount=%d, want 1", activeAndShownCount)
	}
	hostSidebar := p1DOM.FindOne(testkit.Query{Tag: "section", ID: "host_content"}).FindOne(testkit.Query{Tag: "div", Class: "content-sidebar"})
	if hostSidebar == nil || !strings.Contains(hostSidebar.Text(), "SLOTTED_BTN") {
		t.Fatalf("slotted fragment after list was clobbered (page_fragments overwritten)")
	}
}

func TestListFragmentTileBackgroundDefaultDarkAndCustom(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/blog/_index.md":    "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/blog/_index/tiled_light.md": "+++\nfragment = \"list\"\nweight = 10\nlayout = \"tiles\"\nbackground = \"light\"\n+++\n",
		"content/blog/_index/tiled_dark.md":  "+++\nfragment = \"list\"\nweight = 20\nlayout = \"tiles\"\nbackground = \"dark\"\n+++\n",
		"content/blog/_index/tiled_dark_custom.md": "+++\nfragment = \"list\"\nweight = 30\nlayout = \"tiles\"\nbackground = \"dark\"\ntile_background = \"light\"\n+++\n",
		"content/blog/_index/tiled_primary_tile.md": "+++\nfragment = \"list\"\nweight = 40\nlayout = \"tiles\"\nbackground = \"light\"\ntile_background = \"primary\"\n+++\n",
		"content/blog/post.md": "+++\nfragment = \"content\"\ntitle = \"Sample Post\"\ndate = \"2025-05-01\"\ncategories = [\"news\"]\n+++\nPost summary\n",
	})

	html := testkit.ReadPublicFile(t, pub, "blog/index.html")
	testkit.AssertBalancedHTML(t, html, "blog/index.html")
	dom := testkit.ParseHTML(html)

	// (a) Default tiled=true on light -> bg-white and text-body
	lightCard := dom.FindOne(testkit.Query{Tag: "section", ID: "tiled_light"}).FindOne(testkit.Query{Tag: "article", Class: "card"})
	if lightCard == nil || !lightCard.HasClass("bg-white") {
		t.Fatalf("expected bg-white on tiled_light card, got %v", lightCard)
	}
	if lightCard.FindOne(testkit.Query{Tag: "div", Class: "text-body"}) == nil {
		t.Fatal("expected text-body inside tiled_light card")
	}

	// (b) tiled=true with background=dark -> bg-dark, border-secondary, text-white, badge-light
	darkCard := dom.FindOne(testkit.Query{Tag: "section", ID: "tiled_dark"}).FindOne(testkit.Query{Tag: "article", Class: "card"})
	if darkCard == nil || !darkCard.HasClass("bg-dark") || !darkCard.HasClass("border-secondary") {
		t.Fatalf("expected bg-dark and border-secondary on tiled_dark card, got %v", darkCard)
	}
	if darkCard.FindOne(testkit.Query{Tag: "div", Class: "text-white"}) == nil {
		t.Fatal("expected text-white inside tiled_dark card")
	}
	if darkCard.FindOne(testkit.Query{Tag: "div", Class: "badge-light"}) == nil {
		t.Fatal("expected badge-light categories inside tiled_dark card")
	}

	// (c) tiled=true with background=dark and tile_background=light -> bg-light, text-body, badge-primary
	customCard := dom.FindOne(testkit.Query{Tag: "section", ID: "tiled_dark_custom"}).FindOne(testkit.Query{Tag: "article", Class: "card"})
	if customCard == nil || !customCard.HasClass("bg-light") || customCard.HasClass("bg-dark") {
		t.Fatalf("expected bg-light on tiled_dark_custom card, got %v", customCard)
	}
	if customCard.FindOne(testkit.Query{Tag: "div", Class: "text-body"}) == nil {
		t.Fatal("expected text-body inside tiled_dark_custom card")
	}
	if customCard.FindOne(testkit.Query{Tag: "div", Class: "badge-primary"}) == nil {
		t.Fatal("expected badge-primary categories inside tiled_dark_custom card")
	}

	// (d) tile_background=primary -> bg-primary, text-on-primary, badge-light
	primaryCard := dom.FindOne(testkit.Query{Tag: "section", ID: "tiled_primary_tile"}).FindOne(testkit.Query{Tag: "article", Class: "card"})
	if primaryCard == nil || !primaryCard.HasClass("bg-primary") {
		t.Fatalf("expected bg-primary on tiled_primary_tile card, got %v", primaryCard)
	}
	if primaryCard.FindOne(testkit.Query{Tag: "div", Class: "text-on-primary"}) == nil {
		t.Fatal("expected text-on-primary inside tiled_primary_tile card")
	}
	if primaryCard.FindOne(testkit.Query{Tag: "div", Class: "badge-light"}) == nil {
		t.Fatal("expected badge-light categories inside tiled_primary_tile card")
	}
}

func TestSectionDefaultsToListFragmentWithoutIndexDirectory(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_global/index.md":  "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":    "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_global/footer.md": "+++\nfragment = \"footer\"\nweight = 1000\n+++\n",
		"content/blog/_index.md":    "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/first.md":     "+++\nfragment = \"content\"\ntitle = \"First Post\"\ndate = \"2025-02-01\"\n+++\nFirst summary\n",
		"content/blog/second/index.md":   "+++\ntitle = \"Second Post\"\ndate = \"2025-01-01\"\n+++\n",
		"content/blog/second/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nSecond summary\n",
		"content/landing/_index.md":       "+++\ntitle = \"Landing\"\n+++\n",
		"content/landing/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/landing/_index/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"Custom Landing\"\n+++\n",
		"content/landing/child.md":        "+++\nfragment = \"content\"\ntitle = \"Hidden Child\"\n+++\nBody\n",
	})

	blogHTML := testkit.ReadPublicFile(t, pub, "blog/index.html")
	testkit.AssertBalancedHTML(t, blogHTML, "blog/index.html")
	if !strings.Contains(blogHTML, "/styles/syna/list") {
		t.Fatal("auto-default section list page blog/index.html must load styles/syna/list")
	}
	navIdx := strings.Index(blogHTML, `id="nav"`)
	listIdx := strings.Index(blogHTML, `id="list"`)
	footerIdx := strings.Index(blogHTML, `id="footer"`)
	if navIdx < 0 || listIdx < 0 || footerIdx < 0 || !(navIdx < listIdx && listIdx < footerIdx) {
		t.Fatalf("expected nav -> list -> footer order, got nav=%d list=%d footer=%d", navIdx, listIdx, footerIdx)
	}
	blogList := testkit.ParseHTML(blogHTML).FindOne(testkit.Query{Tag: "section", ID: "list"})
	if blogList == nil || !strings.Contains(blogList.Text(), "First Post") || !strings.Contains(blogList.Text(), "Second Post") {
		t.Fatalf("default section list missing posts")
	}

	landingHTML := testkit.ReadPublicFile(t, pub, "landing/index.html")
	testkit.AssertBalancedHTML(t, landingHTML, "landing/index.html")
	landingDOM := testkit.ParseHTML(landingHTML)
	landingHero := testkit.MustFindOne(t, landingDOM, testkit.Query{Tag: "header", ID: "hero"}, "landing #hero")
	if !strings.Contains(landingHero.Text(), "Custom Landing") {
		t.Fatalf("landing/index.html #hero missing 'Custom Landing', got %q", landingHero.Text())
	}
	if landingDOM.FindOne(testkit.Query{Tag: "section", ID: "list"}) != nil || strings.Contains(landingHTML, "Hidden Child") {
		t.Fatal("section with explicit _index/hero.md should not inject default list fragment")
	}
	if strings.Contains(landingHTML, "/styles/syna/list") {
		t.Fatal("landing/index.html without list fragment must not load styles/syna/list")
	}
}

func TestListNonexistentSectionPaginationCapUTCSortAndUniqueCollapsibleIDs(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/missing.md":     "+++\nfragment = \"list\"\nweight = 10\nsection = \"does-not-exist\"\n+++\n",
		"content/big/_index.md":         "+++\ntitle = \"Big\"\n+++\n",
		"content/big/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/big/_index/list.md":    "+++\nfragment = \"list\"\nweight = 10\nsort = \"Date\"\nsort_order = \"desc\"\n+++\n",
		"content/tz/_index.md":          "+++\ntitle = \"TZ\"\n+++\n",
		"content/tz/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/tz/_index/l1.md":       "+++\nfragment = \"list\"\nweight = 10\ncollapsible = true\nsort = \"Date\"\nsort_order = \"desc\"\n+++\n",
		"content/tz/_index/l2.md":       "+++\nfragment = \"list\"\nweight = 20\ncollapsible = true\nsort = \"Date\"\nsort_order = \"desc\"\n+++\n",
		// 2025-05-01T12:00:00+02:00 == 10:00Z (older than 11:00Z!)
		"content/tz/a.md":               "+++\nfragment = \"content\"\ntitle = \"Earlier\"\ndate = \"2025-05-01T12:00:00+02:00\"\n+++\nA\n",
		"content/tz/b.md":               "+++\nfragment = \"content\"\ntitle = \"Later\"\ndate = \"2025-05-01T11:00:00Z\"\n+++\nB\n",
	}
	for i := 1; i <= 14; i++ {
		name := string(rune('a' + i - 1))
		date := "2025-01-" + (func(n int) string {
			if n < 10 {
				return "0" + string(rune('0'+n))
			}
			return "1" + string(rune('0'+(n-10)))
		})(i)
		files["content/big/p_"+name+".md"] = "+++\nfragment = \"content\"\ntitle = \"Item " + name + "\"\ndate = \"" + date + "\"\n+++\nBody\n"
	}

	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 12\n"))

	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	missing := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "missing"})
	if missing == nil || len(missing.FindAll(testkit.Query{Tag: "article"})) != 0 {
		t.Fatal("nonexistent section should render 0 articles cleanly")
	}

	// pagerSize = 12 must NOT truncate page 1 at 10 items, and must sort globally (n..c on p1, b..a on p2)
	big1 := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "big/index.html")).FindOne(testkit.Query{Tag: "section", ID: "list"})
	big2 := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "big/page/2/index.html")).FindOne(testkit.Query{Tag: "section", ID: "list"})
	if got := len(big1.FindAll(testkit.Query{Tag: "article"})); got != 12 {
		t.Fatalf("expected 12 articles on big page 1 (no 10-item cap), got %d", got)
	}
	firstP1 := strings.TrimSpace(big1.FindAll(testkit.Query{Tag: "article"})[0].FindOne(testkit.Query{Tag: "a"}).Text())
	if firstP1 != "Item n" {
		t.Fatalf("expected newest Item n first on page 1 (global sort before paginate), got %q", firstP1)
	}
	if got := len(big2.FindAll(testkit.Query{Tag: "article"})); got != 2 {
		t.Fatalf("expected 2 articles on big page 2, got %d", got)
	}

	// UTC date sorting + unique collapsible IDs across flat files and multiple lists
	tzDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "tz/index.html"))
	l1Arts := tzDOM.FindOne(testkit.Query{Tag: "section", ID: "l1"}).FindAll(testkit.Query{Tag: "article"})
	if len(l1Arts) != 2 || strings.TrimSpace(l1Arts[0].FindOne(testkit.Query{Tag: "a"}).Text()) != "Later" {
		t.Fatalf("expected Later (11:00Z) before Earlier (12:00+02:00 == 10:00Z)")
	}
	seenIDs := map[string]bool{}
	for _, art := range tzDOM.FindAll(testkit.Query{Tag: "article"}) {
		id := art.ID()
		if id == "" || seenIDs[id] {
			t.Fatalf("duplicate or empty collapsible article id %q", id)
		}
		seenIDs[id] = true
	}
	if len(seenIDs) != 4 {
		t.Fatalf("expected 4 unique collapsible article IDs, got %d: %v", len(seenIDs), seenIDs)
	}
}

func TestListDefaultSortOrderDescendingDate(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/posts/_index.md":   "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":       "+++\ntitle = \"Jan\"\ndate = \"2025-01-01\"\n+++\n",
		"content/posts/p2.md":       "+++\ntitle = \"Feb\"\ndate = \"2025-02-01\"\n+++\n",
		"content/posts/p3.md":       "+++\ntitle = \"Mar\"\ndate = \"2025-03-01\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "posts/index.html"))
	arts := dom.FindOne(testkit.Query{Tag: "section", ID: "list"}).FindAll(testkit.Query{Tag: "article"})
	if len(arts) != 3 {
		t.Fatalf("expected 3 articles, got %d", len(arts))
	}
	got := []string{
		strings.TrimSpace(arts[0].FindOne(testkit.Query{Tag: "a"}).Text()),
		strings.TrimSpace(arts[1].FindOne(testkit.Query{Tag: "a"}).Text()),
		strings.TrimSpace(arts[2].FindOne(testkit.Query{Tag: "a"}).Text()),
	}
	if strings.Join(got, ",") != "Mar,Feb,Jan" {
		t.Fatalf("default list sort order = %v, want [Mar Feb Jan]", got)
	}
}

func TestListHeadingLevelsTitledUntitledTitlePageAndSidebarSlot(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		"content/blog/_index.md": "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/p1.md":     "+++\nfragment = \"content\"\ntitle = \"Alpha\"\ndate = \"2025-01-01\"\n+++\nSummary\n",
		"content/lists/index.md": "+++\ntitle = \"Lists\"\n+++\n",
		"content/lists/untitled.md": "+++\nfragment = \"list\"\nweight = 10\nsection = \"blog\"\n+++\n",
		"content/lists/untitled-nosummary.md": "+++\nfragment = \"list\"\nweight = 12\nsection = \"blog\"\nsummary = false\nread_more = true\n+++\n",
		"content/lists/untitled-compact.md": "+++\nfragment = \"list\"\nweight = 15\nsection = \"blog\"\nlayout = \"compact\"\n+++\n",
		"content/lists/titled.md": "+++\nfragment = \"list\"\nweight = 20\nsection = \"blog\"\ntitle = \"Posts\"\n+++\n",
		"content/lists/titled-compact.md": "+++\nfragment = \"list\"\nweight = 25\nsection = \"blog\"\ntitle = \"Compact\"\nlayout = \"compact\"\n+++\n",
		"content/lists/tp.md": "+++\nfragment = \"list\"\nweight = 30\nsection = \"blog\"\ntitle_page = true\n+++\n",
		"content/lists/host-h2.md": "+++\nfragment = \"content\"\nweight = 40\ntitle = \"Host H2\"\n[sidebar]\n  title = \"Nav\"\n+++\nBody\n",
		"content/lists/side-h2.md": "+++\nfragment = \"list\"\nslot = \"host-h2/sidebar\"\nweight = 10\nsection = \"blog\"\nlayout = \"compact\"\n+++\n",
		"content/lists/host-h1.md": "+++\nfragment = \"content\"\nweight = 50\ntitle = \"Host H1\"\nheading = \"H1\"\n[sidebar]\n  title = \"Nav\"\n+++\nBody\n",
		"content/lists/side-h1.md": "+++\nfragment = \"list\"\nslot = \"host-h1/sidebar\"\nweight = 10\nsection = \"blog\"\nlayout = \"compact\"\n+++\n",
	})

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "lists/index.html"))
	checkTag := func(secID, tag, cls string) {
		t.Helper()
		sec := dom.FindOne(testkit.Query{Tag: "section", ID: secID})
		if sec == nil {
			t.Fatalf("missing section #%s", secID)
		}
		art := sec.FindOne(testkit.Query{Tag: "article"})
		if art == nil || art.FindOne(testkit.Query{Tag: tag, Class: cls}) == nil {
			t.Fatalf("#%s expected article heading <%s class=\"%s\">", secID, tag, cls)
		}
	}
	checkTag("untitled", "h2", "h4")
	checkTag("untitled-nosummary", "h2", "h4")
	checkTag("untitled-compact", "h2", "h5")
	checkTag("titled", "h3", "h4")
	checkTag("titled-compact", "h3", "h5")
	checkTag("tp", "h2", "h4")
	checkTag("side-h2", "h4", "h5")
	checkTag("side-h1", "h3", "h5")
	noSumSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "untitled-nosummary"}, "#untitled-nosummary")
	noSumItems := testkit.MustFindOne(t, noSumSec, testkit.Query{Tag: "div", Class: "list-items"}, "#untitled-nosummary .list-items")
	noSumArt := testkit.MustFindOne(t, noSumSec, testkit.Query{Tag: "article"}, "#untitled-nosummary article")
	noSumMore := noSumArt.FindOne(testkit.Query{Tag: "a", Class: "badge"})
	if !noSumItems.HasClass("list-layout-list") || !noSumArt.HasClass("list-item") || noSumArt.HasClass("mb-2") ||
		noSumArt.FindOne(testkit.Query{Tag: "h2", Class: "h4"}) == nil ||
		strings.Contains(noSumArt.Text(), "Summary") || noSumMore == nil || !noSumMore.HasClass("list-item-read-more") {
		t.Fatal("layout=list with summary=false and read_more=true should emit list-layout-list, list-item (no mb-2), h4, hide summary, and render .list-item-read-more badge")
	}
	if h1 := dom.FindOne(testkit.Query{Tag: "section", ID: "tp"}).FindOne(testkit.Query{Tag: "h1"}); h1 == nil {
		t.Fatal("#tp title_page list should emit <h1>")
	}
}

func TestMultiListPaginationIsolationNestedCollapseAndPage2Canonical(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/multi/_index.md":       "+++\ntitle = \"Multi\"\n+++\n",
		"content/multi/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/multi/_index/l1.md":    "+++\nfragment = \"list\"\nweight = 10\nsection = \"sec1\"\n+++\n",
		"content/multi/_index/l2.md":    "+++\nfragment = \"list\"\nweight = 20\nsection = \"sec2\"\n+++\n",
		"content/sec1/_index.md":        "+++\ntitle = \"Sec1\"\n+++\n",
		"content/sec2/_index.md":        "+++\ntitle = \"Sec2\"\n+++\n",
		"content/sec2/s2a.md":           "+++\nfragment = \"content\"\ntitle = \"SEC2_ONLY\"\ndate = \"2025-01-01\"\n+++\nBody\n",
		"content/nest/_index.md":        "+++\ntitle = \"Nest\"\n+++\n",
		"content/nest/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/nest/_index/outer.md":  "+++\nfragment = \"list\"\nweight = 10\nsection = \"sec2\"\ncollapsible = true\n+++\n",
		"content/nest/_index/inner.md":  "+++\nfragment = \"list\"\nslot = \"outer/before-item\"\nweight = 10\nsection = \"sec2\"\ncollapsible = true\n+++\n",
	}
	for i := 1; i <= 4; i++ {
		n := string(rune('0' + i))
		files["content/sec1/p"+n+".md"] = "+++\nfragment = \"content\"\ntitle = \"SEC1_P" + n + "\"\ndate = \"2025-01-0" + n + "\"\n+++\nBody\n"
	}

	pub := testkit.BuildSite(t, files, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 2\n"))

	p1HTML := testkit.ReadPublicFile(t, pub, "multi/index.html")
	p1DOM := testkit.ParseHTML(p1HTML)
	if l2 := p1DOM.FindOne(testkit.Query{Tag: "section", ID: "l2"}); l2 == nil || !strings.Contains(l2.Text(), "SEC2_ONLY") || strings.Contains(l2.Text(), "SEC1_P") {
		t.Fatal("second paginating list #l2 was corrupted by first list's paginator")
	}
	if len(p1DOM.FindAll(testkit.Query{Tag: "ul", Class: "pagination"})) != 1 {
		t.Fatalf("expected exactly 1 pagination bar on multi/index.html, got %d", len(p1DOM.FindAll(testkit.Query{Tag: "ul", Class: "pagination"})))
	}

	p2HTML := testkit.ReadPublicFile(t, pub, "multi/page/2/index.html")
	p2DOM := testkit.ParseHTML(p2HTML)
	canon := p2DOM.FindOne(testkit.Query{Tag: "link", Attrs: map[string]string{"rel": "canonical"}})
	if canon == nil || !strings.HasSuffix(canon.Attr("href"), "/multi/page/2/") {
		t.Fatalf("page 2 canonical = %+v, want suffix /multi/page/2/", canon)
	}
	twURL := p2DOM.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "twitter:url"}})
	if twURL == nil || !strings.HasSuffix(twURL.Attr("content"), "/multi/page/2/") {
		t.Fatalf("page 2 twitter:url = %+v, want suffix /multi/page/2/", twURL)
	}

	nestDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "nest/index.html"))
	outerArt := testkit.MustFindOne(t, testkit.MustFindOne(t, nestDOM, testkit.Query{Tag: "section", ID: "outer"}, "#outer"), testkit.Query{Tag: "article"}, "outer article")
	outerBtn := testkit.MustFindOne(t, outerArt, testkit.Query{Tag: "button", Class: "collapse-toggle"}, "outer toggle")
	outerCol := testkit.MustFindOne(t, outerArt, testkit.Query{Tag: "div", Class: "collapse"}, "outer collapse")
	if outerCol.ID() == "" || outerBtn.Attr("aria-controls") == "" || outerBtn.Attr("aria-controls") != outerCol.ID() {
		t.Fatalf("nested before-item collapsible list clobbered outer aria-controls (%q) vs collapse id (%q)", outerBtn.Attr("aria-controls"), outerCol.ID())
	}
}

func TestListLayoutEnumWarningsSectionIndexAndEmptyCardContent(t *testing.T) {
	t.Parallel()

	t.Run("CompactDefaultsAndExplicitOverrides", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/compact_def.md": "+++\nfragment = \"list\"\nweight = 10\nsection = \"blog\"\nlayout = \"compact\"\n+++\n",
			"content/_index/compact_ov.md": "+++\nfragment = \"list\"\nweight = 20\nsection = \"blog\"\nlayout = \"compact\"\n" +
				"display_date = true\nsummary = true\nread_more = true\n+++\n",
			"content/_index/invalid_layout.md": "+++\nfragment = \"list\"\nweight = 30\nsection = \"blog\"\nlayout = \"bogus\"\n+++\n",
			"content/blog/_index.md":           "+++\ntitle = \"Blog\"\n+++\n",
			"content/blog/post.md": "+++\nfragment = \"content\"\ntitle = \"Post\"\ndate = \"2025-05-01\"\ncategories = [\"cat\"]\n" +
				"[asset]\n  image = \"sample.png\"\n+++\nIntro summary\n<!--more-->\nBody\n",
		}, testkit.WithBinaryFiles(map[string][]byte{
			"static/images/sample.png": testkit.PNG1x1,
		}))

		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
		cDef := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "compact_def"}, "#compact_def")
		defArt := testkit.MustFindOne(t, cDef, testkit.Query{Tag: "article"}, "compact_def article")
		if !defArt.HasClass("mb-2") || defArt.FindOne(testkit.Query{Tag: "h2", Class: "h5"}) == nil {
			t.Fatal("compact default should emit mb-2 and h5")
		}
		if strings.Contains(defArt.Text(), "Intro summary") || defArt.FindOne(testkit.Query{Tag: "img"}) != nil ||
			defArt.FindOne(testkit.Query{Tag: "div", Class: "categories"}) != nil ||
			defArt.FindOne(testkit.Query{Tag: "span", Class: "publish-date"}) != nil ||
			strings.Contains(defArt.Text(), "Read more") {
			t.Fatal("compact default should suppress summary, image, categories, date, and read_more")
		}

		cOv := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "compact_ov"}, "#compact_ov")
		ovArt := testkit.MustFindOne(t, cOv, testkit.Query{Tag: "article"}, "compact_ov article")
		if !strings.Contains(ovArt.Text(), "Intro summary") ||
			ovArt.FindOne(testkit.Query{Tag: "span", Class: "publish-date"}) == nil ||
			ovArt.FindOne(testkit.Query{Tag: "a", Class: "badge"}) == nil {
			t.Fatal("compact overrides should enable display_date, summary, and read_more")
		}

		inv := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "invalid_layout"}, "#invalid_layout")
		invItems := testkit.MustFindOne(t, inv, testkit.Query{Tag: "div", Class: "list-items"}, "#invalid_layout .list-items")
		invArt := testkit.MustFindOne(t, inv, testkit.Query{Tag: "article"}, "invalid_layout article")
		if !invItems.HasClass("list-layout-list") || !invArt.HasClass("list-item") || invArt.HasClass("mb-2") || invArt.FindOne(testkit.Query{Tag: "h2", Class: "h4"}) == nil {
			t.Fatal("invalid layout should fall back to default list layout")
		}
	})

	t.Run("TilesCollapsibleAndRemovedTiledWarnings", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":       "+++\nheadless = true\n+++\n",
			"content/_index/tiles_col.md":   "+++\nfragment = \"list\"\nweight = 10\nsection = \"blog\"\nlayout = \"tiles\"\ncollapsible = true\n+++\n",
			"content/_index/legacy_tile.md": "+++\nfragment = \"list\"\nweight = 20\nsection = \"blog\"\ntiled = true\n+++\n",
			"content/blog/_index.md":        "+++\ntitle = \"Blog\"\n+++\n",
			"content/blog/post.md":          "+++\nfragment = \"content\"\ntitle = \"Post\"\ndate = \"2025-05-01\"\n+++\nSummary\n",
		}, testkit.WithExpectedWarnings(
			regexp.MustCompile(`sets 'collapsible = true' with 'layout = "tiles"'`),
			regexp.MustCompile(`uses removed 'tiled' parameter`),
		))

		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "index.html")
		dom := testkit.ParseHTML(html)

		tc := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "tiles_col"}, "#tiles_col")
		if tc.FindOne(testkit.Query{Tag: "div", Class: "list-tiled-grid"}) == nil ||
			tc.FindOne(testkit.Query{Tag: "button", Class: "collapse-toggle"}) != nil ||
			tc.FindOne(testkit.Query{Tag: "div", Class: "collapse"}) != nil {
			t.Fatal("layout=tiles with collapsible=true should keep .list-tiled-grid and disable collapse markup")
		}
		if strings.Contains(html, "syna-collapse") {
			t.Fatal("syna-collapse.js must not be loaded when collapsible is disabled on tiles")
		}

		leg := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "legacy_tile"}, "#legacy_tile")
		if leg.FindOne(testkit.Query{Tag: "div", Class: "list-tiled-grid"}) != nil ||
			leg.FindOne(testkit.Query{Tag: "article", Class: "card"}) != nil {
			t.Fatal("removed tiled=true should fall back to default list layout")
		}
	})

	t.Run("SectionIndexContentFallbackAndEmptyCardContent", func(t *testing.T) {
		t.Parallel()
		pub := testkit.BuildSite(t, map[string]string{
			"content/_index.md":              "+++\ntitle = \"Home\"\n+++\n",
			"content/_index/index.md":        "+++\nheadless = true\n+++\n",
			"content/_index/sec_list.md":     "+++\nfragment = \"list\"\nweight = 10\nsection = \"docs\"\nsubsections = true\ndisplay_date = true\ndisplay_categories = true\n+++\n",
			"content/_index/sec_toc.md":      "+++\nfragment = \"toc\"\nslot = \"sec_list/after-item\"\nweight = 10\n+++\n",
			"content/_index/empty_tiles.md":  "+++\nfragment = \"list\"\nweight = 20\nsection = \"emptysec\"\nlayout = \"tiles\"\nsummary = false\nimages = false\n+++\n",
			"content/_index/empty_toc.md":    "+++\nfragment = \"toc\"\nslot = \"empty_tiles/after-item\"\nweight = 10\n+++\n",
			"content/docs/_index.md":         "+++\ntitle = \"Docs\"\n+++\n",
			"content/docs/sub/_index.md":     "+++\ntitle = \"Sub Section\"\n+++\n",
			"content/docs/sub/_index/index.md": "+++\nheadless = true\n+++\n",
			"content/docs/sub/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ndate = \"2025-06-01\"\ncategories = [\"guides\"]\n+++\n" +
				"Sub summary text\n<!--more-->\n## Sub Alpha\n\nA\n\n## Sub Beta\n\nB\n",
			"content/emptysec/_index.md":     "+++\ntitle = \"Empty\"\n+++\n",
			"content/emptysec/plain.md":      "+++\nfragment = \"content\"\ntitle = \"No Headings\"\n+++\nJust plain text.\n",
		})

		html := testkit.ReadPublicFile(t, pub, "index.html")
		testkit.AssertBalancedHTML(t, html, "index.html")
		dom := testkit.ParseHTML(html)

		secList := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "sec_list"}, "#sec_list")
		if !strings.Contains(secList.Text(), "Sub summary text") ||
			secList.FindOne(testkit.Query{Tag: "span", Class: "publish-data"}) == nil ||
			strings.TrimSpace(testkit.MustFindOne(t, secList, testkit.Query{Tag: "div", Class: "categories"}, "sub categories").Text()) != "guides" {
			t.Fatal("child section _index/content.md summary, date, or categories missing in list")
		}
		subTOC := testkit.MustFindOne(t, secList, testkit.Query{Tag: "section", ID: "sec_toc"}, "#sec_toc")
		if !strings.Contains(subTOC.Text(), "Sub Alpha") || !strings.Contains(subTOC.Text(), "Sub Beta") {
			t.Fatal("child section _index/content.md was not exposed as content_fragment to after-item toc slot")
		}

		emptyTiles := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "empty_tiles"}, "#empty_tiles")
		if emptyTiles.FindOne(testkit.Query{Tag: "div", Class: "card-content"}) != nil {
			t.Fatal("tiles card should omit empty .card-content when after-item slot emits nothing")
		}
	})
}

func TestExampleSiteFragmentShowcaseListSortsAlphabeticallyRegardlessOfDates(t *testing.T) {
	t.Parallel()

	listFragPath := filepath.Join(testkit.RepoRoot(), "exampleSite", "content", "fragments", "_index", "list.md")
	listFragBytes, err := os.ReadFile(listFragPath)
	if err != nil {
		t.Fatalf("read %s: %v", listFragPath, err)
	}

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                  "+++\ntitle = \"Home\"\n+++\n",
		"content/fragments/_index.md":        "+++\ntitle = \"Fragments showcase\"\n+++\n",
		"content/fragments/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/fragments/_index/list.md":   string(listFragBytes),
		"content/fragments/zeta/index.md":    "+++\nfragment = \"content\"\nweight = 100\ntitle = \"Zeta\"\ndate = \"2026-03-01\"\n+++\nZeta summary\n",
		"content/fragments/middle/index.md":  "+++\nfragment = \"content\"\nweight = 100\ntitle = \"Middle\"\ndate = \"2026-02-01\"\n+++\nMiddle summary\n",
		"content/fragments/404/index.md":     "+++\nfragment = \"content\"\nweight = 100\ntitle = \"404\"\ndate = \"2026-01-15\"\n+++\n404 summary\n",
		"content/fragments/alpha/index.md":   "+++\nfragment = \"content\"\nweight = 100\ntitle = \"Alpha\"\ndate = \"2026-01-01\"\n+++\nAlpha summary\n",
	})

	html := testkit.ReadPublicFile(t, pub, "fragments/index.html")
	testkit.AssertBalancedHTML(t, html, "fragments/index.html")
	dom := testkit.ParseHTML(html)

	listSec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "list"}, "#list")
	var got []string
	for _, card := range listSec.FindAll(testkit.Query{Tag: "article", Class: "card"}) {
		cardTitle := testkit.MustFindOne(t, card, testkit.Query{Tag: "div", Class: "card-title"}, "card-title")
		a := testkit.MustFindOne(t, cardTitle, testkit.Query{Tag: "a"}, "card-title link")
		got = append(got, strings.TrimSpace(a.Text()))
	}
	want := []string{"404", "Alpha", "Middle", "Zeta"}
	if !slices.Equal(got, want) {
		t.Fatalf("fragment showcase order = %v, want %v", got, want)
	}
}
