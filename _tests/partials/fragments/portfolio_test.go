package fragments

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestPortfolioFragmentSortingBackgroundsAndLabels(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 40\ntitle = \"PORTFOLIO\"\nheight = \"260px\"\n+++\n",
		"content/_index/portfolio/proj2.md": "+++\nweight = 20\ntitle = \"Project Beta\"\nsubtitle = \"IconWork\"\n" +
			"[background]\n  image = \"sample.png\"\n  text = \"BgImg\"\n" +
			"[asset]\n  icon = \"fab fa-github\"\n  text = \"IconAlt\"\n" +
			"[[labels]]\n  title = \"OSS\"\n  icon = \"fas fa-tag\"\n+++\nBeta study\n",
		"content/_index/portfolio/proj1.md": "+++\nweight = 10\ntitle = \"Project Alpha\"\nsubtitle = \"Work\"\n" +
			"[asset]\n  image = \"sample.png\"\n+++\nCase study\n",
	}, testkit.WithBinaryFiles(map[string][]byte{
		"static/images/sample.png": testkit.PNG1x1,
	}))

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "portfolio/index.html")
	dom := testkit.ParseHTML(html)

	portfolio := dom.FindOne(testkit.Query{Tag: "section", ID: "portfolio"})
	items := portfolio.FindAll(testkit.Query{Tag: "div", Class: "portfolio-item"})
	if len(items) != 2 {
		t.Fatalf("expected 2 portfolio items, got %d", len(items))
	}
	titles := []string{
		strings.TrimSpace(items[0].FindOne(testkit.Query{Tag: "h5", Class: "title"}).Text()),
		strings.TrimSpace(items[1].FindOne(testkit.Query{Tag: "h5", Class: "title"}).Text()),
	}
	if !slices.Equal(titles, []string{"Project Alpha", "Project Beta"}) {
		t.Fatalf("portfolio item order = %v", titles)
	}
	if !strings.Contains(items[0].Attr("style"), "min-height:260px") ||
		!items[0].HasClass("has-modal") ||
		!items[0].FindOne(testkit.Query{Tag: "div", Class: "content"}).HasClass("hidden") {
		t.Fatal("unexpected first portfolio item")
	}
	if !items[1].HasClass("has-background") ||
		items[1].FindOne(testkit.Query{Tag: "img", Class: "portfolio-background"}) == nil ||
		items[1].FindOne(testkit.Query{Tag: "span", Class: "portfolio-icon"}) == nil {
		t.Fatal("unexpected second portfolio item")
	}
	badge := items[1].FindOne(testkit.Query{Tag: "span", Class: "badge-dark"})
	if badge == nil || !strings.Contains(badge.Text(), "OSS") {
		t.Fatal("missing OSS badge-dark label")
	}
}

func TestPortfolioSkipsModalJSWhenAllItemsHaveItemURL(t *testing.T) {
	t.Parallel()

	linkedFiles := map[string]string{
		"content/_index.md":                 "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":           "+++\nheadless = true\n+++\n",
		"content/_index/portfolio/index.md": "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"PORTFOLIO_LINKED\"\n+++\n",
		"content/_index/portfolio/item1.md": "+++\nweight = 10\ntitle = \"Linked Item\"\nitem_url = \"/project-1/\"\n+++\n",
	}
	hasPortfolioJS := func(pubDir string) bool {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDir, "index.html"))
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Attr("src"), "syna-portfolio") {
				return true
			}
		}
		return false
	}

	if hasPortfolioJS(testkit.BuildSite(t, linkedFiles)) {
		t.Fatal("did not expect syna-portfolio script when all items have item_url")
	}

	withModal := make(map[string]string, len(linkedFiles)+1)
	for k, v := range linkedFiles {
		withModal[k] = v
	}
	withModal["content/_index/portfolio/item2.md"] = "+++\nweight = 20\ntitle = \"Modal Item\"\n+++\nModal body\n"
	if !hasPortfolioJS(testkit.BuildSite(t, withModal)) {
		t.Fatal("expected syna-portfolio script when modal item is present")
	}
}
