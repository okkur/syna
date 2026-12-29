package helpers

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestRelpathHelperEdgeCases(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"layouts/_default/single.html": `{{ define "main" }}<div id="out">` +
			`root-to-root={{ partial "helpers/relpath.html" (dict "from" "/" "to" "/") }}|` +
			`root-to-sub={{ partial "helpers/relpath.html" (dict "from" "/" "to" "/docs/guide/") }}|` +
			`sub-to-root={{ partial "helpers/relpath.html" (dict "from" "/docs/guide/" "to" "/") }}|` +
			`same-dir={{ partial "helpers/relpath.html" (dict "from" "/docs/a/" "to" "/docs/a/") }}|` +
			`nested-child={{ partial "helpers/relpath.html" (dict "from" "/docs/a/" "to" "/docs/a/b/c.png") }}|` +
			`sibling={{ partial "helpers/relpath.html" (dict "from" "/docs/a/" "to" "/docs/b/") }}|` +
			`file-from={{ partial "helpers/relpath.html" (dict "from" "/docs/page.html" "to" "/assets/app.css") }}|` +
			`root-file={{ partial "helpers/relpath.html" (dict "from" "/" "to" "/images/logo.png") }}|` +
			`omitted-from={{ partial "helpers/relpath.html" (dict "to" "/docs/a/") }}|` +
			`protocol-rel={{ partial "helpers/relpath.html" (dict "from" "/docs/" "to" "//cdn.example.test/x.js") }}|` +
			`external={{ partial "helpers/relpath.html" (dict "from" "/docs/" "to" "https://example.test/p") }}|` +
			`empty={{ partial "helpers/relpath.html" (dict "from" "/docs/" "to" "") }}|` +
			`</div>{{ end }}`,
		"content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
		"content/test.md":   "+++\ntitle = \"Test\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "test/index.html")
	out := testkit.MustFindOne(t, testkit.ParseHTML(html), testkit.Query{Tag: "div", ID: "out"}, "#out").Text()
	got := testkit.ParseKeyValuePipes(t, out)
	want := map[string]string{
		"root-to-root": "./",
		"root-to-sub":  "./docs/guide/",
		"sub-to-root":  "../../",
		"same-dir":     "../a/",
		"nested-child": "./b/c.png",
		"sibling":      "../b/",
		"file-from":    "../assets/app.css",
		"root-file":    "./images/logo.png",
		"omitted-from": "./docs/a/",
		"protocol-rel": "//cdn.example.test/x.js",
		"external":     "https://example.test/p",
		"empty":        "",
	}
	if len(got) != len(want) {
		t.Fatalf("parsed %d relpath entries (%v), want %d", len(got), got, len(want))
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("relpath[%q] = %q, want %q", k, got[k], w)
		}
	}
}
