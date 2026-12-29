package chrome

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func Test404DoctypeNoLegacyModalAndBalancedDivs(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHome body\n",
		"content/_global/index.md":  "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":    "+++\nfragment = \"nav\"\nweight = 0\n[asset]\n  text = \"Brand\"\n+++\n",
		"content/_global/404.md":    "+++\nfragment = \"404\"\nweight = 10\ntitle = \"Not Found\"\n+++\n",
	})

	indexHTML := testkit.ReadPublicFile(t, pub, "index.html")
	html404 := testkit.ReadPublicFile(t, pub, "404.html")

	if !strings.HasPrefix(indexHTML, "<!DOCTYPE html>\n") {
		t.Fatalf("index.html does not start with <!DOCTYPE html>\\n")
	}
	if !strings.HasPrefix(html404, "<!DOCTYPE html>\n") {
		t.Fatalf("404.html does not start with <!DOCTYPE html>\\n")
	}
	testkit.AssertBalancedHTML(t, indexHTML, "index.html")
	testkit.AssertBalancedHTML(t, html404, "404.html")
	testkit.AssertNoBadArtifacts(t, indexHTML, "index.html")
	testkit.AssertNoBadArtifacts(t, html404, "404.html")

	indexDOM := testkit.ParseHTML(indexHTML)
	dom404 := testkit.ParseHTML(html404)

	if indexDOM.FindOne(testkit.Query{Tag: "section", ID: "404"}) != nil {
		t.Fatal("index.html must not render _global/404.md")
	}
	sec404 := testkit.MustFindOne(t, dom404, testkit.Query{Tag: "section", ID: "404"}, "404.html section#404")
	if !strings.Contains(sec404.Text(), "Not Found") {
		t.Fatalf("404.html section#404 missing title 'Not Found', got %q", sec404.Text())
	}
	testkit.MustFindOne(t, dom404, testkit.Query{Tag: "nav", ID: "nav"}, "404.html nav#nav")
	htmlEl := testkit.MustFindOne(t, dom404, testkit.Query{Tag: "html"}, "404.html <html>")
	if htmlEl.Attr("lang") == "" {
		t.Fatal("404.html <html> missing non-empty lang attribute")
	}
	bodyEl := testkit.MustFindOne(t, dom404, testkit.Query{Tag: "body"}, "404.html <body>")
	if bodyEl.Attr("data-i18n-modal-close") == "" {
		t.Fatal("404.html <body> missing data-i18n-modal-close attribute")
	}
	if strings.Contains(html404, "modal fade") || strings.Contains(html404, "modal-dialog") {
		t.Fatalf("404.html should not contain legacy modal markup")
	}
	if dom404.FindOne(testkit.Query{ID: "react"}) != nil || dom404.FindOne(testkit.Query{ID: "syna-react-root"}) != nil {
		t.Fatalf("404.html without react fragments should not emit #react or #syna-react-root mount div")
	}

	// Verify synthetic 404 fallback when no content/_global/404.md exists.
	fallbackPub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHome body\n",
	})
	fallbackHTML := testkit.ReadPublicFile(t, fallbackPub, "404.html")
	testkit.AssertBalancedHTML(t, fallbackHTML, "fallback/404.html")
	testkit.AssertNoBadArtifacts(t, fallbackHTML, "fallback/404.html")
	fallbackDOM := testkit.ParseHTML(fallbackHTML)
	fallbackSec := testkit.MustFindOne(t, fallbackDOM, testkit.Query{Tag: "section", ID: "404"}, "fallback section#404")
	if fallbackSec.FindOne(testkit.Query{Tag: "h1"}) == nil {
		t.Fatal("synthetic 404 fallback missing <h1>")
	}
}

func Test404WithGlobalListFragmentNilCurrentSection(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":               "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":         "+++\nheadless = true\n+++\n",
		"content/_index/content.md":       "+++\nfragment = \"content\"\nweight = 10\n+++\nHome body\n",
		"content/_global/index.md":        "+++\nheadless = true\n+++\n",
		"content/_global/recent.md":       "+++\nfragment = \"list\"\nweight = 10\nsection = \"posts\"\n+++\n",
		"content/_global/default_list.md": "+++\nfragment = \"list\"\nweight = 20\n+++\n",
		"content/posts/_index.md":         "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":             "+++\nfragment = \"content\"\ntitle = \"Post One\"\n+++\nPost body\n",
	})

	html404 := testkit.ReadPublicFile(t, pub, "404.html")
	testkit.AssertBalancedHTML(t, html404, "404.html")
	testkit.AssertNoBadArtifacts(t, html404, "404.html")
	dom404 := testkit.ParseHTML(html404)
	recent := testkit.MustFindOne(t, dom404, testkit.Query{Tag: "section", ID: "recent"}, "404 #recent")
	if !strings.Contains(recent.Text(), "Post One") {
		t.Fatalf("404.html #recent missing Post One, got %q", recent.Text())
	}
	testkit.MustFindOne(t, dom404, testkit.Query{Tag: "section", ID: "default_list"}, "404 #default_list")
}
