package fragments

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestFragmentFallbackIDWhenOmitted(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	themeName := strings.TrimSpace(testkit.RepoRoot()[strings.LastIndex(testkit.RepoRoot(), "/")+1:])
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":               testkit.BaseConfig("", "https://example.test/") + "\ntheme = \"" + themeName + "\"\n",
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/f.md":     "+++\nfragment = \"faq\"\nweight = 10\n+++\n",
		"content/_index/f/q1.md":  "+++\nweight = 10\ntitle = \"Q1\"\n+++\nA1\n",
		"content/_index/p.md":     "+++\nfragment = \"pricing\"\nweight = 20\n+++\n",
		"content/_index/p/p1.md":  "+++\nweight = 10\ntitle = \"Plan\"\nprice = \"$5\"\nbutton_text = \"Buy\"\n+++\n",
		"layouts/index.html": `{{- $pg := .Site.GetPage "/_index/index" -}}` +
			`{{- $s := newScratch -}}{{- $s.Set "bg" "light" -}}` +
			`{{- $fake := dict "Store" $s "File" nil "Content" "" "Title" "" -}}` +
			`{{- .Store.Set "js" slice -}}` +
			`{{- partial "fragments/cookie.html" (dict "Site" .Site "root" . "page" $pg "page_scratch" .Store "self" $fake "Name" "ck-fb" "Params" (dict "fragment" "cookie" "position" "static")) -}}` +
			`{{- partial "fragments/editor.html" (dict "Site" .Site "root" . "page" $pg "page_scratch" .Store "self" $fake "Name" "ed-fb" "Params" (dict "fragment" "editor")) -}}` +
			`{{- partial "fragments/graph.html" (dict "Site" .Site "root" . "page" $pg "page_scratch" .Store "self" $fake "Name" "gr-fb" "Params" (dict "fragment" "graph")) -}}` +
			`{{- partial "fragments/search.html" (dict "Site" .Site "root" . "page" $pg "page_scratch" .Store "self" $fake "Name" "sr-fb" "Params" (dict "fragment" "search")) -}}` +
			`{{- $faq := $pg.Resources.GetMatch "f.md" -}}{{- $faq.Store.Set "bg" "white" -}}` +
			`{{- partial "fragments/faq.html" (dict "Site" .Site "root" . "page" $pg "page_scratch" .Store "self" $faq "Name" "f" "Params" $faq.Params) -}}` +
			`{{- $pr := $pg.Resources.GetMatch "p.md" -}}{{- $pr.Store.Set "bg" "light" -}}` +
			`{{- partial "fragments/pricing.html" (dict "Site" .Site "root" . "page" $pg "page_scratch" .Store "self" $pr "Name" "p" "Params" $pr.Params) -}}`,
	}, nil)

	if out, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{}); err != nil {
		t.Fatalf("fallback ID build failed: %v\n%s", err, out)
	}
	html := testkit.ReadPublicFile(t, siteDir+"/public", "index.html")
	for _, want := range []string{
		`id="ck-fb"`,
		`id="ed-fb"`,
		`container: "#ed-fb [data-portal]"`,
		`id="gr-fb"`,
		`id="chart-gr-fb"`,
		`var fragmentName = "gr-fb"`,
		`id="sr-fb"`,
		`id="search-query-sr-fb"`,
		`var fragmentName = "sr-fb"`,
		`id="f"`,
		`data-parent="#f"`,
		`id="p"`,
		`document.getElementById("p")`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing expected fallback ID snippet %q", want)
		}
	}
	if regexp.MustCompile(`id=""`).MatchString(html) {
		t.Error("rendered HTML contains empty id=\"\"")
	}
}
