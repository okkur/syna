package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestIsAnchorHelperEdgeCases(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		url  string
		want string
	}{
		{"bare_hash", "#", "true"},
		{"local_hash", "#sec", "true"},
		{"root_hash", "/#sec", "true"},
		{"subpath_hash", "/sub/#sec", "true"},
		{"lang_hash", "/de/#sec", "true"},
		{"dot_rel_hash", "./#sec", "true"},
		{"parent_rel_hash", "../#sec", "true"},
		{"page_hash", "/about/#content", "true"},
		{"colon_in_hash", "#foo:bar", "true"},
		{"colon_in_path", "/page/a:b/#sec", "true"},
		{"empty", "", "false"},
		{"root", "/", "false"},
		{"page_no_hash", "/about/", "false"},
		{"https_hash", "https://other.example/#sec", "false"},
		{"https_upper_hash", "HTTPS://other.example/#sec", "false"},
		{"http_hash", "http://other.example/#sec", "false"},
		{"protocol_rel_hash", "//other.example/#sec", "false"},
		{"mailto_hash", "mailto:a@b.test#x", "false"},
		{"tel_hash", "tel:+123#45", "false"},
		{"javascript_hash", "javascript:void(0)#x", "false"},
	}

	var tpl strings.Builder
	tpl.WriteString(`{{ define "main" }}<div id="out">`)
	for _, tc := range cases {
		tpl.WriteString(tc.name)
		tpl.WriteString(`={{ partial "helpers/is-anchor.html" `)
		tpl.WriteString(`"` + tc.url + `"`)
		tpl.WriteString(` }}|`)
	}
	tpl.WriteString(`</div>{{ end }}`)

	pub := testkit.BuildSite(t, map[string]string{
		"layouts/_default/single.html": tpl.String(),
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/test.md":              "+++\ntitle = \"Test\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "test/index.html")
	out := testkit.MustFindOne(t, testkit.ParseHTML(html), testkit.Query{Tag: "div", ID: "out"}, "#out").Text()
	got := testkit.ParseKeyValuePipes(t, out)
	if len(got) != len(cases) {
		t.Fatalf("parsed %d is-anchor cases, want %d (got=%v)", len(got), len(cases), got)
	}
	for _, tc := range cases {
		if got[tc.name] != tc.want {
			t.Errorf("is-anchor(%q) [%s] = %q, want %q", tc.url, tc.name, got[tc.name], tc.want)
		}
	}
}
