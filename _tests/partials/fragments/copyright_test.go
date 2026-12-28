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
	dom := testkit.ParseHTML(html)

	// Custom notice + attribution=true
	cp := dom.FindOne(testkit.Query{Tag: "footer", ID: "copyright"})
	if cp == nil {
		t.Fatal("missing footer #copyright")
	}
	notice := cp.FindOne(testkit.Query{Tag: "div", Class: "copyright-notice"})
	if !strings.Contains(notice.Text(), "ACME_CORP") ||
		notice.FindOne(testkit.Query{Tag: "strong"}) == nil ||
		notice.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/terms"}}) == nil {
		t.Fatal("missing markdown-rendered ACME_CORP notice")
	}
	if cp.FindOne(testkit.Query{Tag: "div", Class: "justify-content-center"}) == nil ||
		cp.FindOne(testkit.Query{Tag: "div", Class: "justify-content-lg-start"}) == nil {
		t.Fatal("copyright row missing justify-content-center / justify-content-lg-start")
	}
	for _, r := range cp.FindAll(testkit.Query{Tag: "div", Class: "row"}) {
		for _, ch := range r.Children {
			if ch != nil && !ch.IsText && ch.Tag == "div" && ch.HasClass("row") {
				t.Fatal("unexpected direct .row nested inside .row in copyright")
			}
		}
	}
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
	if cp.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/privacy/"}}) == nil {
		t.Fatal("missing /privacy/ link")
	}

	topTags := reTopAnchorTag.FindAllString(html, -1)
	if len(topTags) < 1 {
		t.Fatal("expected at least 1 #top anchor tag")
	}
	for _, tag := range topTags {
		if n := len(reClassAttr.FindAllStringIndex(tag, -1)); n != 1 {
			t.Fatalf("expected single class attribute on %s, got %d", tag, n)
		}
	}
	topLink := cp.FindOne(testkit.Query{Tag: "a", Class: "anchor"})
	if topLink == nil || !topLink.HasClass("nav-link") || !topLink.HasClass("py-0") || !topLink.HasClass("anchor") {
		t.Fatalf("unexpected #top link classes: %+v", topLink)
	}
	if homeCopy := cp.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/#home-copy"}}); homeCopy == nil || !homeCopy.HasClass("anchor") {
		t.Fatalf("expected anchor class on /#home-copy, got %+v", homeCopy)
	}
	if extCopy := cp.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://other.example/#ext"}}); extCopy == nil || extCopy.HasClass("anchor") {
		t.Fatalf("external copyright hash link should not have anchor class, got %+v", extCopy)
	}

	// Default legal + attribution=false + dark bg text-white
	cpDef := dom.FindOne(testkit.Query{Tag: "footer", ID: "copyright_default"})
	if cpDef == nil || !cpDef.HasClass("bg-dark") || cpDef.FindOne(testkit.Query{Tag: "div", Class: "text-white"}) == nil ||
		cpDef.FindOne(testkit.Query{Tag: "div", Class: "text-lg-left"}) == nil {
		t.Fatal("unexpected #copyright_default styling")
	}
	legalText := cpDef.FindOne(testkit.Query{Tag: "div", Class: "copyright-legal"}).Text()
	if !strings.Contains(legalText, "© Copyright") || !strings.Contains(legalText, time.Now().Format("2006")) {
		t.Fatalf("missing default copyright-legal or current year in %q", legalText)
	}
	if !strings.Contains(cpDef.FindOne(testkit.Query{Tag: "div", Class: "copyright-by"}).Text(), "AcmeOrg") {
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

	dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "index.html"))
	custom := dom.FindOne(testkit.Query{Tag: "footer", ID: "cp_custom"})
	if custom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/custom-legal"}}) == nil ||
		custom.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "/def-legal"}}) != nil {
		t.Fatal("cp_custom did not use custom_legal menu")
	}
	missing := dom.FindOne(testkit.Query{Tag: "footer", ID: "cp_missing"})
	if missing == nil || len(missing.FindAll(testkit.Query{Tag: "a"})) != 0 {
		t.Fatal("cp_missing should render no menu links")
	}
	// Nil Site.Params.name must not print "%!s(<nil>)".
	if strings.Contains(missing.Text(), "<nil>") {
		t.Fatalf("unexpected <nil> in copyright text: %q", missing.Text())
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

	imprintDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "imprint/index.html"))
	seen := map[string]string{}
	for _, el := range imprintDOM.FindAll(testkit.Query{HasAttrs: []string{"id"}}) {
		if prev, exists := seen[el.ID()]; exists {
			t.Fatalf("imprint duplicate id %q on <%s> and <%s>", el.ID(), prev, el.Tag)
		}
		seen[el.ID()] = el.Tag
	}
	if imprintDOM.FindOne(testkit.Query{Tag: "h2", ID: "copyright"}) == nil {
		t.Fatal("imprint page should keep <h2 id=\"copyright\">")
	}
	if imprintDOM.FindOne(testkit.Query{Tag: "footer", ID: "copyright-fragment"}) == nil {
		t.Fatal("imprint page should disambiguate footer to #copyright-fragment")
	}

	aboutDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, "about/index.html"))
	if aboutDOM.FindOne(testkit.Query{Tag: "footer", ID: "copyright"}) == nil {
		t.Fatal("about page without ## Copyright should keep <footer id=\"copyright\">")
	}
}
