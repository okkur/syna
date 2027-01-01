package fragments

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestTOCFragmentLocalCrossPageIndexOmissionAndInvalidTargetError(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":      "+++\ntitle = \"Home\"\n+++\n",
		"content/other/index.md": "+++\ntitle = \"Other\"\n+++\n",
		"content/other/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"OTHER\"\n+++\n" +
			"## Remote One\n\nText\n\n### Remote Two\n\nText\n",
		"content/doc/index.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"IndexDoc\"\n+++\n" +
			"## Local Alpha\n\nText\n\n### Local Beta\n\nText\n",
		"content/doc/body.md": "+++\nfragment = \"content\"\nweight = 15\ntitle = \"BODY\"\n+++\n" +
			"## Section One\n\nPara\n\n### Subsection Two\n\nPara\n\n## Section Four\n\nPara\n",
		"content/doc/one_heading.md":  "+++\nfragment = \"content\"\nweight = 16\ntitle = \"ONE\"\n+++\n## Only One\n\nPara\n",
		"content/doc/out_of_range.md": "+++\nfragment = \"content\"\nweight = 17\ntitle = \"H5_ONLY\"\n+++\n##### Single H5\n",
		"content/doc/my_toc.md":       "+++\nfragment = \"toc\"\nweight = 20\ncontent = \"body.md\"\n+++\n",
		"content/doc/toc_index.md":    "+++\nfragment = \"toc\"\nweight = 25\ncontent = \"index.md\"\n+++\n",
		"content/doc/toc_remote.md":   "+++\nfragment = \"toc\"\nweight = 30\ncontent = \"/other/body.md\"\n+++\n",
		"content/doc/toc_single.md":   "+++\nfragment = \"toc\"\nweight = 35\ncontent = \"one_heading.md\"\n+++\n",
		"content/doc/toc_h5.md":       "+++\nfragment = \"toc\"\nweight = 40\ncontent = \"out_of_range.md\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "doc/index.html")
	testkit.AssertBalancedHTML(t, html, "doc/index.html")
	testkit.AssertNoBadArtifacts(t, html, "doc/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "doc/index.html")

	myTOC := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "my_toc"}, "#my_toc")
	var gotLinks []string
	for _, a := range myTOC.FindAll(testkit.Query{Tag: "a"}) {
		if !a.HasClass("anchor") {
			t.Fatalf("same-page TOC link %q missing .anchor class", a.Attr("href"))
		}
		gotLinks = append(gotLinks, a.Attr("href")+"|"+strings.TrimSpace(a.Text()))
	}
	wantLinks := []string{
		"/doc/#section-one|Section One",
		"/doc/#subsection-two|Subsection Two",
		"/doc/#section-four|Section Four",
	}
	if !slices.Equal(gotLinks, wantLinks) {
		t.Fatalf("my_toc links = %v, want %v", gotLinks, wantLinks)
	}
	tocNav := testkit.MustFindOne(t, myTOC, testkit.Query{Tag: "nav", ID: "TableOfContents"}, "nav#TableOfContents")
	if tocNav.Attr("aria-label") != "Table of contents" || len(tocNav.ElementChildren()) != 1 {
		t.Fatalf("unexpected #TableOfContents nav attrs=%+v children=%d", tocNav.Attrs, len(tocNav.ElementChildren()))
	}
	topUL := tocNav.ElementChildren()[0]
	topItems := topUL.ElementChildren()
	if len(topItems) != 2 || topItems[0].FindOne(testkit.Query{Tag: "ul"}) == nil ||
		testkit.MustFindOne(t, topItems[1], testkit.Query{Tag: "a"}, "2nd top item link").Attr("href") != "/doc/#section-four" {
		t.Fatalf("TOC nested <ul>/<li> hierarchy flattened or malformed")
	}

	collectLinks := func(secID string, wantAnchor bool) []string {
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: secID}, "#"+secID)
		var out []string
		for _, a := range sec.FindAll(testkit.Query{Tag: "a"}) {
			if a.HasClass("anchor") != wantAnchor {
				t.Fatalf("#%s link %q anchor=%v, want %v", secID, a.Attr("href"), a.HasClass("anchor"), wantAnchor)
			}
			out = append(out, a.Attr("href")+"|"+strings.TrimSpace(a.Text()))
		}
		return out
	}
	if got := collectLinks("toc_index", true); !slices.Equal(got, []string{"/doc/#local-alpha|Local Alpha", "/doc/#local-beta|Local Beta"}) {
		t.Fatalf("toc_index links = %v", got)
	}
	if got := collectLinks("toc_remote", false); !slices.Equal(got, []string{"/other/#remote-one|Remote One", "/other/#remote-two|Remote Two"}) {
		t.Fatalf("toc_remote links = %v", got)
	}
	// Multiple TOCs on the same page must deduplicate #TableOfContents (1st keeps #TableOfContents).
	if len(dom.FindAll(testkit.Query{Tag: "nav", ID: "TableOfContents"})) != 1 {
		t.Fatalf("expected exactly 1 nav#TableOfContents, got %d", len(dom.FindAll(testkit.Query{Tag: "nav", ID: "TableOfContents"})))
	}
	idxNav := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "toc_index"}, "#toc_index"), testkit.Query{Tag: "nav", ID: "TableOfContents-toc_index"}, "nav#TableOfContents-toc_index")
	if idxNav.Attr("aria-label") != "Table of contents" {
		t.Fatalf("toc_index nav aria-label = %q", idxNav.Attr("aria-label"))
	}
	remNav := testkit.MustFindOne(t, testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: "toc_remote"}, "#toc_remote"), testkit.Query{Tag: "nav", ID: "TableOfContents-toc_remote"}, "nav#TableOfContents-toc_remote")
	if remNav.Attr("aria-label") != "Table of contents" {
		t.Fatalf("toc_remote nav aria-label = %q", remNav.Attr("aria-label"))
	}
	if dom.FindOne(testkit.Query{Tag: "section", ID: "toc_single"}) != nil ||
		dom.FindOne(testkit.Query{Tag: "section", ID: "toc_h5"}) != nil {
		t.Fatal("toc should be omitted when <= 1 heading link")
	}

	errOut := testkit.BuildSiteExpectError(t, map[string]string{
		"content/_index.md":    "+++\ntitle = \"Home\"\n+++\n",
		"content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
		"content/doc/hero.md":  "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HERO\"\n+++\n",
		"content/doc/toc.md":   "+++\nfragment = \"toc\"\nweight = 20\ncontent = \"hero.md\"\n+++\n",
	})
	if !strings.Contains(errOut, "is not a content fragment") {
		t.Fatalf("expected non-content fragment error, got:\n%s", errOut)
	}
}

func TestTOCSlotPrecedencePaginationAndNoScratchPollution(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		// Standalone toc without content -> silent no-op
		"content/standalone/index.md":     "+++\ntitle = \"Standalone\"\n+++\n",
		"content/standalone/empty_toc.md": "+++\nfragment = \"toc\"\nweight = 10\n+++\n",
		"content/standalone/body.md":      "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Body\"\n+++\n## One\n\n## Two\n",
		// Explicit content inside content/sidebar slot overrides host content_fragment
		"content/override/index.md": "+++\ntitle = \"Override\"\n+++\n",
		"content/override/host.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Host\"\n[sidebar]\n  title = \"Sidebar\"\n+++\n" +
			"## Host One\n\nText\n\n## Host Two\n\nText\n",
		"content/override/other.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Other\"\n+++\n" +
			"## Other Alpha\n\nText\n\n## Other Beta\n\nText\n",
		"content/override/explicit_toc.md": "+++\nfragment = \"toc\"\nslot = \"host/sidebar\"\nweight = 10\ncontent = \"other.md\"\n+++\n",
		"content/override/ambient_toc.md":  "+++\nfragment = \"toc\"\nslot = \"host/sidebar\"\nweight = 20\n+++\n",
		// Paginated section with list/after-item TOC (both ambient & explicit) + content/sidebar TOC
		"content/blog/_index.md":          "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/blog/_index/list.md":     "+++\nfragment = \"list\"\nweight = 10\n+++\n",
		"content/blog/_index/item_toc.md": "+++\nfragment = \"toc\"\nslot = \"list/after-item\"\nweight = 10\n+++\n",
		"content/blog/_index/item_exp.md": "+++\nfragment = \"toc\"\nslot = \"list/after-item\"\nweight = 20\ncontent = \"/override/other.md\"\n+++\n",
		"content/blog/_index/intro.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"Intro\"\n[sidebar]\n  title = \"On Page\"\n+++\n" +
			"## Intro One\n\nText\n\n## Intro Two\n\nText\n",
		"content/blog/_index/intro_toc.md": "+++\nfragment = \"toc\"\nslot = \"intro/sidebar\"\nweight = 10\n+++\n",
		"content/blog/p1/index.md":         "+++\ntitle = \"Post 1\"\ndate = \"2025-01-01\"\n+++\n",
		"content/blog/p1/content.md":       "+++\nfragment = \"content\"\nweight = 10\n+++\n## P1 One\n\nText\n\n## P1 Two\n\nText\n",
		"content/blog/p2/index.md":         "+++\ntitle = \"Post 2\"\ndate = \"2025-01-02\"\n+++\n",
		"content/blog/p2/content.md":       "+++\nfragment = \"content\"\nweight = 10\n+++\n## P2 One\n\nText\n\n## P2 Two\n\nText\n",
		"content/blog/p3/index.md":         "+++\ntitle = \"Post 3\"\ndate = \"2025-01-03\"\n+++\n",
		"content/blog/p3/hero.md":          "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"No Content Frag\"\n+++\n",
		// Scratch isolation check via wrapper partial override on a synthetic page
		"content/scratch/index.md": "+++\ntitle = \"Scratch\"\n+++\n",
		"content/scratch/body.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Body\"\n+++\n## S1\n\nText\n\n## S2\n\nText\n",
		"content/scratch/toc.md":   "+++\nfragment = \"toc\"\nweight = 20\ncontent = \"body.md\"\n+++\n",
		"layouts/shortcodes/check_toc_scratch.html": "{{- $ps := newScratch -}}" +
			"{{- $sentinel := \"SENTINEL_VAL\" -}}" +
			"{{- range (slice \"page\" \"path\" \"url\" \"content_page\" \"content_fragment_path\" \"fragment_path\" \"toc_content_fragment\") -}}" +
			"{{- $ps.Set . $sentinel -}}" +
			"{{- end -}}" +
			"{{- $host := .Site.GetPage \"/scratch\" -}}" +
			"{{- $res := partial \"helpers/resolve-toc-target.html\" (dict \"Params\" (dict \"content\" \"body.md\") \"data\" (dict) \"page\" $host \"root\" $host \"Site\" .Site \"page_scratch\" $ps) -}}" +
			"{{- $leaks := slice -}}" +
			"{{- range (slice \"page\" \"path\" \"url\" \"content_page\" \"content_fragment_path\" \"fragment_path\" \"toc_content_fragment\") -}}" +
			"{{- if ne ($ps.Get .) $sentinel -}}{{- $leaks = $leaks | append . -}}{{- end -}}" +
			"{{- end -}}" +
			"leaks={{ len $leaks }};has_target={{ ne $res.content_page false }};url={{ $res.url }}",
		"content/scratch/probe.md": "+++\nfragment = \"content\"\nweight = 30\ntitle = \"Probe\"\n+++\n{{< check_toc_scratch >}}\n",
	}, testkit.WithExtraConfig("\n[pagination]\n  pagerSize = 1\n"))

	// 1. Standalone toc without content is a silent no-op
	soloHTML := testkit.ReadPublicFile(t, pub, "standalone/index.html")
	testkit.AssertBalancedHTML(t, soloHTML, "standalone/index.html")
	soloDOM := testkit.ParseHTML(soloHTML)
	if soloDOM.FindOne(testkit.Query{Tag: "section", ID: "empty_toc"}) != nil {
		t.Fatal("standalone toc without content should render nothing")
	}

	// 2. Explicit content overrides host content_fragment inside content/sidebar
	ovDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "override/index.html"))
	getHrefs := func(sec *testkit.HTMLNode) []string {
		var out []string
		for _, a := range sec.FindAll(testkit.Query{Tag: "a"}) {
			out = append(out, a.Attr("href"))
		}
		return out
	}
	explicitTOC := testkit.MustFindOne(t, ovDOM, testkit.Query{Tag: "section", ID: "explicit_toc"}, "#explicit_toc")
	if got := getHrefs(explicitTOC); !slices.Equal(got, []string{"/override/#other-alpha", "/override/#other-beta"}) {
		t.Fatalf("explicit toc inside content/sidebar = %v, want other fragment headings", got)
	}
	ambientTOC := testkit.MustFindOne(t, ovDOM, testkit.Query{Tag: "section", ID: "ambient_toc"}, "#ambient_toc")
	if got := getHrefs(ambientTOC); !slices.Equal(got, []string{"/override/#host-one", "/override/#host-two"}) {
		t.Fatalf("ambient toc inside content/sidebar = %v, want host fragment headings", got)
	}

	// 3. Paginated list/after-item on /blog/page/2/ (p2) keeps post permalink (not /blog/page/2/) and no .anchor
	p2HTML := testkit.ReadPublicFile(t, pub, "blog/page/2/index.html")
	testkit.AssertBalancedHTML(t, p2HTML, "blog/page/2/index.html")
	p2DOM := testkit.ParseHTML(p2HTML)
	p2List := testkit.MustFindOne(t, p2DOM, testkit.Query{Tag: "section", ID: "list"}, "page 2 #list")
	p2ItemTOC := testkit.MustFindOne(t, p2List, testkit.Query{Tag: "section", ID: "item_toc"}, "page 2 #item_toc")
	for _, a := range p2ItemTOC.FindAll(testkit.Query{Tag: "a"}) {
		if a.HasClass("anchor") {
			t.Fatalf("paginated list/after-item link %q should not have .anchor class", a.Attr("href"))
		}
	}
	if got := getHrefs(p2ItemTOC); !slices.Equal(got, []string{"/blog/p2/#p2-one", "/blog/p2/#p2-two"}) {
		t.Fatalf("paginated list/after-item ambient toc hrefs = %v, want [/blog/p2/#p2-one /blog/p2/#p2-two]", got)
	}
	p2ItemExp := testkit.MustFindOne(t, p2List, testkit.Query{Tag: "section", ID: "item_exp"}, "page 2 #item_exp")
	if got := getHrefs(p2ItemExp); !slices.Equal(got, []string{"/override/#other-alpha", "/override/#other-beta"}) {
		t.Fatalf("paginated list/after-item explicit toc hrefs = %v, want override/other headings", got)
	}

	// 4. Paginated content/sidebar TOC on /blog/page/2/ keeps /blog/page/2/#... with .anchor
	p2IntroTOC := testkit.MustFindOne(t, p2DOM, testkit.Query{Tag: "section", ID: "intro_toc"}, "page 2 #intro_toc")
	for _, a := range p2IntroTOC.FindAll(testkit.Query{Tag: "a"}) {
		if !a.HasClass("anchor") {
			t.Fatalf("paginated content/sidebar link %q missing .anchor class", a.Attr("href"))
		}
	}
	if got := getHrefs(p2IntroTOC); !slices.Equal(got, []string{"/blog/page/2/#intro-one", "/blog/page/2/#intro-two"}) {
		t.Fatalf("paginated content/sidebar toc hrefs = %v, want [/blog/page/2/#intro-one /blog/page/2/#intro-two]", got)
	}

	// 5. Listed page without content fragment (p3 on page 1) omits ambient toc cleanly
	p1DOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "blog/index.html"))
	p1List := testkit.MustFindOne(t, p1DOM, testkit.Query{Tag: "section", ID: "list"}, "page 1 #list")
	if p1List.FindOne(testkit.Query{Tag: "section", ID: "item_toc"}) != nil {
		t.Fatal("ambient toc inside list/after-item should omit cleanly when page has no content fragment")
	}

	// 6. resolve-toc-target does not mutate any temporary page_scratch keys
	scratchHTML := testkit.ReadPublicFile(t, pub, "scratch/index.html")
	if !strings.Contains(scratchHTML, "leaks=0;has_target=true;url=/scratch/") {
		t.Fatalf("resolve-toc-target scratch check failed in:\n%s", scratchHTML)
	}
}

func TestTOCCollapsibleModesLabelEscapingDisableJSAndSurfaceClasses(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		// Light default collapsed, open, custom escaped label, whitespace/non-string label, non-bool collapsible/open
		"content/modes/index.md": "+++\ntitle = \"Modes\"\n+++\n",
		"content/modes/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Body\"\n+++\n" +
			"## Alpha\n\nText\n\n## Beta\n\nText\n",
		"content/modes/toc_closed.md":    "+++\nfragment = \"toc\"\nweight = 20\nbackground = \"light\"\ncontent = \"body.md\"\ncollapsible = true\n+++\n",
		"content/modes/toc_open.md":      "+++\nfragment = \"toc\"\nweight = 25\nbackground = \"dark\"\ncontent = \"body.md\"\ncollapsible = true\nopen = true\n+++\n",
		"content/modes/toc_label.md":     "+++\nfragment = \"toc\"\nweight = 30\nbackground = \"primary\"\ncontent = \"body.md\"\ncollapsible = true\nlabel = \"On this <page> & more\"\n+++\n",
		"content/modes/toc_ws_label.md":  "+++\nfragment = \"toc\"\nweight = 35\nbackground = \"secondary\"\ncontent = \"body.md\"\ncollapsible = true\nlabel = \"   \"\n+++\n",
		"content/modes/toc_num_label.md": "+++\nfragment = \"toc\"\nweight = 40\ncontent = \"body.md\"\ncollapsible = true\nlabel = 123\n+++\n",
		"content/modes/toc_nonbool.md":   "+++\nfragment = \"toc\"\nweight = 45\ncontent = \"body.md\"\ncollapsible = \"true\"\nopen = \"true\"\n+++\n",
		// disable_js = true page with collapsible toc
		"content/nojs/index.md": "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/body.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Body\"\n+++\n## One\n\n## Two\n",
		"content/nojs/toc.md":   "+++\nfragment = \"toc\"\nweight = 20\ncontent = \"body.md\"\ncollapsible = true\n+++\n",
		// In-slot inherited host background
		"content/slotbg/index.md": "+++\ntitle = \"SlotBG\"\n+++\n",
		"content/slotbg/host.md":  "+++\nfragment = \"content\"\nweight = 10\nbackground = \"primary\"\ntitle = \"Host\"\n[sidebar]\n  sticky = false\n+++\n## One\n\n## Two\n",
		"content/slotbg/toc.md":   "+++\nfragment = \"toc\"\nslot = \"host/sidebar\"\nweight = 10\ncollapsible = true\n+++\n",
	})

	modesHTML := testkit.ReadPublicFile(t, pub, "modes/index.html")
	testkit.AssertBalancedHTML(t, modesHTML, "modes/index.html")
	testkit.AssertNoBadArtifacts(t, modesHTML, "modes/index.html")
	modesDOM := testkit.ParseHTML(modesHTML)
	for _, sc := range modesDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(sc.Attr("src"), "syna-collapse") {
			t.Fatalf("collapsible toc must not enqueue syna-collapse.js, got %q", sc.Attr("src"))
		}
	}
	testkit.AssertUniqueIDs(t, modesDOM, "modes/index.html")

	// Default collapsed light surface
	closedSec := testkit.MustFindOne(t, modesDOM, testkit.Query{Tag: "section", ID: "toc_closed"}, "#toc_closed")
	closedDet := testkit.MustFindOne(t, closedSec, testkit.Query{Tag: "details", Class: "toc-collapsible"}, "#toc_closed details")
	if !closedDet.HasClass("text-body") {
		t.Fatalf("light collapsible toc details class = %q, want text-body", closedDet.Attr("class"))
	}
	if _, hasOpen := closedDet.Attrs["open"]; hasOpen {
		t.Fatal("#toc_closed should start without open attribute")
	}
	closedSum := testkit.MustFindOne(t, closedDet, testkit.Query{Tag: "summary", Class: "toc-collapsible-toggle"}, "#toc_closed summary")
	if strings.TrimSpace(closedSum.Text()) != "Table of contents" {
		t.Fatalf("#toc_closed summary text = %q, want Table of contents", strings.TrimSpace(closedSum.Text()))
	}
	testkit.MustFindOne(t, closedSum, testkit.Query{Tag: "svg", Class: "toc-collapsible-icon"}, "#toc_closed icon")
	if icon := closedSum.FindOne(testkit.Query{Tag: "svg"}); icon == nil || !icon.HasClass("syna-collapse-icon") {
		t.Fatalf("#toc_closed icon missing syna-collapse-icon class: %+v", icon)
	}
	testkit.MustFindOne(t, closedDet, testkit.Query{Tag: "nav", ID: "TableOfContents"}, "#toc_closed nav#TableOfContents")

	// Open dark surface
	openSec := testkit.MustFindOne(t, modesDOM, testkit.Query{Tag: "section", ID: "toc_open"}, "#toc_open")
	openDet := testkit.MustFindOne(t, openSec, testkit.Query{Tag: "details", Class: "toc-collapsible"}, "#toc_open details")
	if !openDet.HasClass("text-white") {
		t.Fatalf("dark collapsible toc details class = %q, want text-white", openDet.Attr("class"))
	}
	if _, hasOpen := openDet.Attrs["open"]; !hasOpen {
		t.Fatal("#toc_open should have open attribute")
	}

	// Custom escaped label on primary surface
	labelSec := testkit.MustFindOne(t, modesDOM, testkit.Query{Tag: "section", ID: "toc_label"}, "#toc_label")
	labelDet := testkit.MustFindOne(t, labelSec, testkit.Query{Tag: "details", Class: "toc-collapsible"}, "#toc_label details")
	if !labelDet.HasClass("text-on-primary") {
		t.Fatalf("primary collapsible toc details class = %q, want text-on-primary", labelDet.Attr("class"))
	}
	labelSum := testkit.MustFindOne(t, labelDet, testkit.Query{Tag: "summary", Class: "toc-collapsible-toggle"}, "#toc_label summary")
	if got := strings.TrimSpace(labelSum.Text()); got != "On this <page> & more" {
		t.Fatalf("#toc_label summary decoded text = %q, want %q", got, "On this <page> & more")
	}
	if !strings.Contains(modesHTML, "On this &lt;page&gt; &amp; more") {
		t.Fatal("custom toc label was not HTML-escaped in rendered HTML")
	}

	// Whitespace label on secondary surface falls back to localized toc.aria_label
	wsSec := testkit.MustFindOne(t, modesDOM, testkit.Query{Tag: "section", ID: "toc_ws_label"}, "#toc_ws_label")
	wsDet := testkit.MustFindOne(t, wsSec, testkit.Query{Tag: "details", Class: "toc-collapsible"}, "#toc_ws_label details")
	if !wsDet.HasClass("text-on-secondary") {
		t.Fatalf("secondary collapsible toc details class = %q, want text-on-secondary", wsDet.Attr("class"))
	}
	if got := strings.TrimSpace(testkit.MustFindOne(t, wsDet, testkit.Query{Tag: "summary"}, "#toc_ws_label summary").Text()); got != "Table of contents" {
		t.Fatalf("#toc_ws_label summary = %q, want Table of contents", got)
	}

	// Non-string label falls back cleanly
	numSec := testkit.MustFindOne(t, modesDOM, testkit.Query{Tag: "section", ID: "toc_num_label"}, "#toc_num_label")
	if got := strings.TrimSpace(testkit.MustFindOne(t, numSec, testkit.Query{Tag: "summary"}, "#toc_num_label summary").Text()); got != "Table of contents" {
		t.Fatalf("#toc_num_label summary = %q, want Table of contents", got)
	}

	// Non-boolean collapsible/open treated as false
	nonBoolSec := testkit.MustFindOne(t, modesDOM, testkit.Query{Tag: "section", ID: "toc_nonbool"}, "#toc_nonbool")
	if nonBoolSec.FindOne(testkit.Query{Tag: "details"}) != nil {
		t.Fatal("non-boolean collapsible = \"true\" should not render <details>")
	}

	// disable_js = true still emits native <details> with zero JS
	nojsHTML := testkit.ReadPublicFile(t, pub, "nojs/index.html")
	testkit.AssertBalancedHTML(t, nojsHTML, "nojs/index.html")
	nojsDOM := testkit.ParseHTML(nojsHTML)
	for _, sc := range nojsDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(sc.Attr("src"), "syna-") {
			t.Fatalf("disable_js collapsible toc page must not emit syna JS bundles, got %q", sc.Attr("src"))
		}
	}
	testkit.MustFindOne(t, testkit.MustFindOne(t, nojsDOM, testkit.Query{Tag: "section", ID: "toc"}, "nojs #toc"), testkit.Query{Tag: "details", Class: "toc-collapsible"}, "nojs details.toc-collapsible")

	// In-slot inherits host primary background text color
	slotDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "slotbg/index.html"))
	slotDet := testkit.MustFindOne(t, testkit.MustFindOne(t, slotDOM, testkit.Query{Tag: "section", ID: "toc"}, "slotbg #toc"), testkit.Query{Tag: "details", Class: "toc-collapsible"}, "slotbg details.toc-collapsible")
	if !slotDet.HasClass("text-on-primary") {
		t.Fatalf("in-slot collapsible toc on primary host class = %q, want text-on-primary", slotDet.Attr("class"))
	}
}
