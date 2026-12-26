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
	dom := testkit.ParseHTML(html)

	myTOC := dom.FindOne(testkit.Query{Tag: "section", ID: "my_toc"})
	if myTOC == nil {
		t.Fatal("missing #my_toc")
	}
	var gotLinks []string
	for _, a := range myTOC.FindAll(testkit.Query{Tag: "a"}) {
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
	tocNav := myTOC.FindOne(testkit.Query{Tag: "nav", ID: "TableOfContents"})
	if tocNav == nil || len(tocNav.ElementChildren()) != 1 {
		t.Fatalf("unexpected #TableOfContents root structure")
	}
	topUL := tocNav.ElementChildren()[0]
	topItems := topUL.ElementChildren()
	if len(topItems) != 2 || topItems[0].FindOne(testkit.Query{Tag: "ul"}) == nil ||
		topItems[1].FindOne(testkit.Query{Tag: "a"}).Attr("href") != "/doc/#section-four" {
		t.Fatalf("TOC nested <ul>/<li> hierarchy flattened or malformed")
	}

	hasHref := func(secID, wantHref string) bool {
		sec := dom.FindOne(testkit.Query{Tag: "section", ID: secID})
		if sec == nil {
			return false
		}
		for _, a := range sec.FindAll(testkit.Query{Tag: "a"}) {
			if a.Attr("href") == wantHref {
				return true
			}
		}
		return false
	}
	if !hasHref("toc_index", "/doc/#local-alpha") {
		t.Fatal("missing local-alpha link in #toc_index")
	}
	if !hasHref("toc_remote", "/other/#remote-one") {
		t.Fatal("missing remote-one link in #toc_remote")
	}
	// Multiple TOCs on the same page must deduplicate #TableOfContents (1st keeps #TableOfContents).
	if len(dom.FindAll(testkit.Query{Tag: "nav", ID: "TableOfContents"})) != 1 {
		t.Fatalf("expected exactly 1 nav#TableOfContents, got %d", len(dom.FindAll(testkit.Query{Tag: "nav", ID: "TableOfContents"})))
	}
	if dom.FindOne(testkit.Query{Tag: "section", ID: "toc_index"}).FindOne(testkit.Query{Tag: "nav", ID: "TableOfContents-toc_index"}) == nil {
		t.Fatal("expected deduplicated nav#TableOfContents-toc_index on 2nd TOC")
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
