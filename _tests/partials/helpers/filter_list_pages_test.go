package helpers

import (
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
		"content/blog/_index/list.md":   "+++\nfragment = \"list\"\nweight = 10\nsubsection_leaves = true\nsort = \"Title\"\nsort_order = \"asc\"\n+++\n",
		"content/blog/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/blog/alpha.md":         "+++\nfragment = \"content\"\ntitle = \"Alpha Post\"\n+++\nA\n",
		"content/blog/sub/_index.md":    "+++\ntitle = \"Sub\"\n+++\n",
		"content/blog/sub/beta.md":      "+++\nfragment = \"content\"\ntitle = \"Beta Sub Leaf\"\n+++\nB\n",
	})

	html := testkit.ReadPublicFile(t, pub, "blog/index.html")
	alphaIdx := strings.Index(html, "Alpha Post")
	betaIdx := strings.Index(html, "Beta Sub Leaf")
	if alphaIdx < 0 || betaIdx < 0 || alphaIdx > betaIdx {
		t.Fatalf("expected Alpha Post before Beta Sub Leaf (subsection_leaves + asc sort): alpha=%d beta=%d", alphaIdx, betaIdx)
	}
	if strings.Contains(html, "_global") {
		t.Fatal("special _global page must be excluded from list-pages output")
	}
}
