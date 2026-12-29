package fragments

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var (
	reTopAnchorTag = regexp.MustCompile(`<a [^>]*href="[^"]*#top"[^>]*>`)
	reClassAttr    = regexp.MustCompile(`\sclass=`)
)

func TestCopyrightFragment(t *testing.T) {
	t.Parallel()

	cfg := "\n[params]\n  name = \"AcmeOrg\"\n" +
		"[menu]\n" +
		"  [[menu.copyright_footer]]\n    name = \"Privacy\"\n    url = \"/privacy/\"\n    weight = 10\n" +
		"  [[menu.copyright_footer]]\n    name = \"TopAnchor\"\n    url = \"#top\"\n    weight = 20\n" +
		"  [[menu.copyright_footer]]\n    name = \"HomeCopy\"\n    url = \"/#home-copy\"\n    weight = 30\n" +
		"  [[menu.copyright_footer]]\n    name = \"ExtCopy\"\n    url = \"https://other.example/#ext\"\n    weight = 40\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/copyright.md": "+++\nfragment = \"copyright\"\nweight = 90\n" +
			"copyright = \"**ACME_CORP** [Terms](/terms)\"\nattribution = true\n+++\n",
		"content/_index/copyright_default.md": "+++\nfragment = \"copyright\"\nweight = 95\nbackground = \"dark\"\n" +
			"attribution = false\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "copyright/index.html")
	testkit.AssertNoBadArtifacts(t, html, "copyright/index.html")
	dom := testkit.ParseHTML(html)
	testkit.AssertUniqueIDs(t, dom, "copyright/index.html")

	// Custom notice + attribution=true
	cp := testkit.MustFindOne(t, dom, testkit.Query{Tag: "footer", ID: "copyright"}, "footer#copyright")
	notice := testkit.MustFindOne(t, cp, testkit.Query{Tag: "div", Class: "copyright-notice"}, "copyright-notice")
	if !strings.Contains(notice.Text(), "ACME_CORP") ||
		notice.FindOne(testkit.Query{Tag: "strong"}) == nil ||
		notice.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/terms"}}) == nil {
		t.Fatal("missing markdown-rendered ACME_CORP notice")
	}
	if cp.FindOne(testkit.Query{Tag: "div", Class: "justify-content-center"}) == nil ||
		cp.FindOne(testkit.Query{Tag: "div", Class: "justify-content-lg-start"}) == nil {
		t.Fatal("copyright row missing justify-content-center / justify-content-lg-start")
	}
	testkit.AssertNoNestedRow(t, cp, "copyright")
	if !strings.Contains(cp.Text(), "Website based on") {
		t.Fatal("missing attribution text")
	}
	var synaTexts []string
	for _, a := range cp.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://syna.okkur.org"}}) {
		synaTexts = append(synaTexts, strings.TrimSpace(a.Text()))
	}
	if !slices.Equal(synaTexts, []string{"Syna"}) {
		t.Fatalf("syna attribution links = %v, want [Syna]", synaTexts)
	}
	testkit.MustFindOne(t, cp, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/privacy/"}}, "privacy link")

	topTags := reTopAnchorTag.FindAllString(html, -1)
	if len(topTags) < 1 {
		t.Fatal("expected at least 1 #top anchor tag")
	}
	for _, tag := range topTags {
		if n := len(reClassAttr.FindAllStringIndex(tag, -1)); n != 1 {
			t.Fatalf("expected single class attribute on %s, got %d", tag, n)
		}
	}
	topLink := testkit.MustFindOne(t, cp, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "#top"}}, "#top link")
	if !topLink.HasClass("nav-link") || !topLink.HasClass("py-0") || !topLink.HasClass("anchor") {
		t.Fatalf("unexpected #top link classes: %+v", topLink.Attrs)
	}
	if homeCopy := testkit.MustFindOne(t, cp, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/#home-copy"}}, "/#home-copy"); !homeCopy.HasClass("anchor") {
		t.Fatalf("expected anchor class on /#home-copy, got %+v", homeCopy.Attrs)
	}
	if extCopy := testkit.MustFindOne(t, cp, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://other.example/#ext"}}, "external hash"); extCopy.HasClass("anchor") {
		t.Fatalf("external copyright hash link should not have anchor class, got %+v", extCopy.Attrs)
	}

	// Default legal + attribution=false + dark bg text-white
	cpDef := testkit.MustFindOne(t, dom, testkit.Query{Tag: "footer", ID: "copyright_default"}, "footer#copyright_default")
	if !cpDef.HasClass("bg-dark") || cpDef.FindOne(testkit.Query{Tag: "div", Class: "text-white"}) == nil ||
		cpDef.FindOne(testkit.Query{Tag: "div", Class: "text-lg-left"}) == nil {
		t.Fatal("unexpected #copyright_default styling")
	}
	legalText := testkit.MustFindOne(t, cpDef, testkit.Query{Tag: "div", Class: "copyright-legal"}, "copyright-legal").Text()
	if !strings.Contains(legalText, "© Copyright") || !strings.Contains(legalText, time.Now().Format("2006")) {
		t.Fatalf("missing default copyright-legal or current year in %q", legalText)
	}
	if !strings.Contains(testkit.MustFindOne(t, cpDef, testkit.Query{Tag: "div", Class: "copyright-by"}, "copyright-by").Text(), "AcmeOrg") {
		t.Fatal("missing AcmeOrg in copyright-by")
	}
	if len(cpDef.FindAll(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://syna.okkur.org"}})) != 0 {
		t.Fatal("did not expect Syna attribution when attribution=false")
	}
}

func TestCopyrightCustomMenuName(t *testing.T) {
	t.Parallel()

	cfg := "\n[menu]\n" +
		"  [[menu.copyright_footer]]\n    name = \"DefLegal\"\n    url = \"/def-legal\"\n    weight = 10\n" +
		"  [[menu.custom_legal]]\n    name = \"CustomLegal\"\n    url = \"/custom-legal\"\n    weight = 10\n"

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/cp_custom.md":   "+++\nfragment = \"copyright\"\nweight = 10\nmenu = \"custom_legal\"\n+++\n",
		"content/_index/cp_missing.md":  "+++\nfragment = \"copyright\"\nweight = 20\nmenu = \"missing_legal\"\n+++\n",
	}, testkit.WithExtraConfig(cfg))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "copyright-custom-menu/index.html")
	testkit.AssertNoBadArtifacts(t, html, "copyright-custom-menu/index.html")
	dom := testkit.ParseHTML(html)
	custom := testkit.MustFindOne(t, dom, testkit.Query{Tag: "footer", ID: "cp_custom"}, "footer#cp_custom")
	testkit.MustFindOne(t, custom, testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/custom-legal"}}, "/custom-legal")
	if custom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/def-legal"}}) != nil {
		t.Fatal("cp_custom must not render default copyright_footer menu")
	}
	missing := testkit.MustFindOne(t, dom, testkit.Query{Tag: "footer", ID: "cp_missing"}, "footer#cp_missing")
	if len(missing.FindAll(testkit.Query{Tag: "a"})) != 0 {
		t.Fatal("cp_missing should render no menu links")
	}
}

func TestCopyrightDisambiguatesHeadingIDCollision(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_global/index.md":     "+++\nheadless = true\n+++\n",
		"content/_global/copyright.md": "+++\nfragment = \"copyright\"\nweight = 1000\n+++\n",
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/imprint/index.md":     "+++\ntitle = \"Imprint\"\n+++\n",
		"content/imprint/content.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Imprint\"\n+++\n## Copyright\n\nAll rights reserved.\n",
		"content/about/index.md":       "+++\ntitle = \"About\"\n+++\n",
		"content/about/content.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"About\"\n+++\nNo heading collision.\n",
	})

	imprintHTML := testkit.ReadPublicFile(t, pub, "imprint/index.html")
	testkit.AssertBalancedHTML(t, imprintHTML, "imprint/index.html")
	testkit.AssertNoBadArtifacts(t, imprintHTML, "imprint/index.html")
	imprintDOM := testkit.ParseHTML(imprintHTML)
	testkit.AssertUniqueIDs(t, imprintDOM, "imprint/index.html")
	testkit.MustFindOne(t, imprintDOM, testkit.Query{Tag: "h2", ID: "copyright"}, "imprint h2#copyright")
	testkit.MustFindOne(t, imprintDOM, testkit.Query{Tag: "footer", ID: "copyright-fragment"}, "imprint footer#copyright-fragment")

	aboutHTML := testkit.ReadPublicFile(t, pub, "about/index.html")
	testkit.AssertBalancedHTML(t, aboutHTML, "about/index.html")
	testkit.AssertNoBadArtifacts(t, aboutHTML, "about/index.html")
	aboutDOM := testkit.ParseHTML(aboutHTML)
	testkit.AssertUniqueIDs(t, aboutDOM, "about/index.html")
	testkit.MustFindOne(t, aboutDOM, testkit.Query{Tag: "footer", ID: "copyright"}, "about footer#copyright")
}
