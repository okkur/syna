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
	if strings.Contains(html404, "modal fade") || strings.Contains(html404, "modal-dialog") {
		t.Fatalf("404.html should not contain legacy modal markup")
	}
	if strings.Contains(html404, `id="react"`) || strings.Contains(html404, `id="syna-react-root"`) {
		t.Fatalf("404.html without react fragments should not emit #react or #syna-react-root mount div")
	}
	testkit.AssertBalancedHTML(t, indexHTML, "index.html")
	testkit.AssertBalancedHTML(t, html404, "404.html")
}

func Test404WithGlobalListFragmentNilCurrentSection(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":       "+++\nheadless = true\n+++\n",
		"content/_index/content.md":     "+++\nfragment = \"content\"\nweight = 10\n+++\nHome body\n",
		"content/_global/index.md":      "+++\nheadless = true\n+++\n",
		"content/_global/recent.md":     "+++\nfragment = \"list\"\nweight = 10\nsection = \"posts\"\n+++\n",
		"content/_global/default_list.md": "+++\nfragment = \"list\"\nweight = 20\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Posts\"\n+++\n",
		"content/posts/p1.md":           "+++\nfragment = \"content\"\ntitle = \"Post One\"\n+++\nPost body\n",
	})

	html404 := testkit.ReadPublicFile(t, pub, "404.html")
	testkit.AssertBalancedHTML(t, html404, "404.html")
	dom404 := testkit.ParseHTML(html404)
	recent := dom404.FindOne(testkit.Query{Tag: "section", ID: "recent"})
	if recent == nil || !strings.Contains(recent.Text(), "Post One") {
		t.Fatalf("404.html #recent missing Post One")
	}
}
