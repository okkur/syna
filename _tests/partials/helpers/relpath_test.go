package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestRelpathHelperEdgeCases(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"layouts/_default/single.html": `{{ define "main" }}` +
			`root-to-root={{ partial "helpers/relpath.html" (dict "from" "/" "to" "/") }}|` +
			`root-to-sub={{ partial "helpers/relpath.html" (dict "from" "/" "to" "/docs/guide/") }}|` +
			`sub-to-root={{ partial "helpers/relpath.html" (dict "from" "/docs/guide/" "to" "/") }}|` +
			`sibling={{ partial "helpers/relpath.html" (dict "from" "/docs/a/" "to" "/docs/b/") }}|` +
			`file-from={{ partial "helpers/relpath.html" (dict "from" "/docs/page.html" "to" "/assets/app.css") }}|` +
			`protocol-rel={{ partial "helpers/relpath.html" (dict "from" "/docs/" "to" "//cdn.example.test/x.js") }}|` +
			`external={{ partial "helpers/relpath.html" (dict "from" "/docs/" "to" "https://example.test/p") }}|` +
			`empty={{ partial "helpers/relpath.html" (dict "from" "/docs/" "to" "") }}` +
			`{{ end }}`,
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		"content/test.md":   "+++\ntitle = \"Test\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "test/index.html")
	want := []string{
		"root-to-root=./",
		"root-to-sub=./docs/guide/",
		"sub-to-root=../../",
		"sibling=../b/",
		"file-from=../assets/app.css",
		"protocol-rel=//cdn.example.test/x.js",
		"external=https://example.test/p",
		"empty=",
	}
	for _, w := range want {
		if !strings.Contains(html, w) {
			t.Fatalf("relpath output missing %q in:\n%s", w, html)
		}
	}
}
