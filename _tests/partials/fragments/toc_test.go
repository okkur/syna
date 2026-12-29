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
