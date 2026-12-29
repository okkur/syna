package helpers

import (
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestFilterSpecialPagesAndListPagesHelpers(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":             "+++\ntitle = \"Home\"\n+++\n",
		"content/_global/index.md":      "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":        "+++\nfragment = \"nav\"\nweight = 0\n+++\n",
		"content/blog/_index.md":        "+++\ntitle = \"Blog\"\n+++\n",
		"content/blog/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/blog/_index/list_leaves.md": "+++\nfragment = \"list\"\nweight = 10\nsubsection_leaves = true\nsort = \"Title\"\nsort_order = \"asc\"\n+++\n",
		"content/blog/_index/list_subs.md":   "+++\nfragment = \"list\"\nweight = 20\nsubsections = true\nsubsection_leaves = false\nsort = \"Title\"\nsort_order = \"desc\"\n+++\n",
		"content/blog/_index/list_bad_sort.md": "+++\nfragment = \"list\"\nweight = 30\nsort = \"NonExistentField\"\n+++\n",
		"content/blog/_global/index.md": "+++\nheadless = true\ntitle = \"GLOBAL_DIR\"\n+++\n",
		"content/blog/alpha.md":         "+++\nfragment = \"content\"\ntitle = \"Alpha Post\"\nweight = 20\n+++\nA\n",
		"content/blog/zeta.md":          "+++\nfragment = \"content\"\ntitle = \"Zeta Post\"\nweight = 10\n+++\nZ\n",
		"content/blog/sub/_index.md":    "+++\ntitle = \"Sub Section\"\n+++\n",
		"content/blog/sub/beta.md":      "+++\nfragment = \"content\"\ntitle = \"Beta Sub Leaf\"\n+++\nB\n",
	})

	html := testkit.ReadPublicFile(t, pub, "blog/index.html")
	testkit.AssertBalancedHTML(t, html, "blog/index.html")
	dom := testkit.ParseHTML(html)

	cardTitles := func(secID string) []string {
		t.Helper()
		sec := testkit.MustFindOne(t, dom, testkit.Query{Tag: "section", ID: secID}, "#"+secID)
		var out []string
		for _, el := range sec.FindAll(testkit.Query{Class: "article-title"}) {
			out = append(out, strings.TrimSpace(el.Text()))
		}
		return out
	}

	// subsection_leaves=true, sort=Title asc -> Alpha, Beta Sub Leaf, Zeta (excludes _index, _global, and Sub Section itself).
	if got, want := cardTitles("list_leaves"), []string{"Alpha Post", "Beta Sub Leaf", "Zeta Post"}; !slices.Equal(got, want) {
		t.Fatalf("#list_leaves titles = %v, want %v", got, want)
	}
	// subsections=true, subsection_leaves=false, sort=Title desc -> Zeta, Sub Section, Alpha (excludes _index, _global, and leaf Beta).
	if got, want := cardTitles("list_subs"), []string{"Zeta Post", "Sub Section", "Alpha Post"}; !slices.Equal(got, want) {
		t.Fatalf("#list_subs titles = %v, want %v", got, want)
	}
	// Unrecognized sort field safely falls back without failing build and still lists pages.
	if got := cardTitles("list_bad_sort"); len(got) == 0 {
		t.Fatal("#list_bad_sort expected fallback list entries, got 0")
	}
	if strings.Contains(html, "GLOBAL_DIR") || strings.Contains(html, "_global") {
		t.Fatal("special _global page must be excluded from list-pages output")
	}
}
