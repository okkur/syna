package fragments

import (
	"slices"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestConfigFragment(t *testing.T) {
	t.Parallel()

	pub := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"meta\"\n  block = true\n" +
			"  html = '<meta name=\"custom-meta\" content=\"ENABLED\">'\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "config/index.html")
	testkit.AssertNoBadArtifacts(t, html, "config/index.html")
	dom := testkit.ParseHTML(html)

	if sec := dom.FindOne(testkit.Query{Tag: "section", ID: "cfg"}); sec != nil {
		t.Fatal("config fragment should not emit <section id=\"cfg\">")
	}
	head := testkit.MustFindOne(t, dom, testkit.Query{Tag: "head"}, "<head>")
	body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}, "<body>")
	metas := head.FindAll(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "custom-meta"}})
	var vals []string
	for _, m := range metas {
		vals = append(vals, m.Attr("content"))
	}
	if !slices.Equal(vals, []string{"ENABLED"}) {
		t.Fatalf("head custom-meta contents = %v, want [ENABLED]", vals)
	}
	if body.FindOne(testkit.Query{Tag: "meta", Attrs: map[string]string{"name": "custom-meta"}}) != nil {
		t.Fatal("custom-meta must not leak into <body>")
	}
}
