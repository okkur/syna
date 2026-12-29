package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestJSDisabledHelperScoping(t *testing.T) {
	t.Parallel()

	tmpl := `{{ define "main" }}disabled={{ partial "helpers/js-disabled.html" . }}{{ end }}`

	pubDefault := testkit.BuildSite(t, map[string]string{
		"layouts/_default/single.html": tmpl,
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/normal.md":            "+++\ntitle = \"Normal\"\n+++\n",
		"content/off.md":               "+++\ntitle = \"Off\"\ndisable_js = true\n+++\n",
		"content/str_true.md":          "+++\ntitle = \"StrTrue\"\ndisable_js = \"true\"\n+++\n",
	})
	if got := testkit.ReadPublicFile(t, pubDefault, "normal/index.html"); !strings.Contains(got, "disabled=false") {
		t.Fatalf("expected normal page disabled=false, got:\n%s", got)
	}
	if got := testkit.ReadPublicFile(t, pubDefault, "off/index.html"); !strings.Contains(got, "disabled=true") {
		t.Fatalf("expected off page disabled=true, got:\n%s", got)
	}
	// Non-boolean string "true" must not satisfy strict `eq .Params.disable_js true`.
	if got := testkit.ReadPublicFile(t, pubDefault, "str_true/index.html"); !strings.Contains(got, "disabled=false") {
		t.Fatalf("expected non-boolean string disable_js=\"true\" to evaluate false, got:\n%s", got)
	}

	// Real Syna section layout: verify layout_info.page (headless _index/index.md) and
	// layout_info.real_page (section _index.md) both propagate disable_js = true.
	pubSection := testkit.BuildSite(t, map[string]string{
		"content/_index.md":                "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":          "+++\nheadless = true\n+++\n",
		"content/_index/content.md":        "+++\nfragment = \"content\"\nweight = 10\n+++\nHome\n",
		"content/sec_real/_index.md":       "+++\ntitle = \"Real\"\ndisable_js = true\n+++\n",
		"content/sec_real/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/sec_real/_index/c.md":     "+++\nfragment = \"content\"\nweight = 10\n+++\nReal\n",
		"content/sec_dir/_index.md":        "+++\ntitle = \"Dir\"\n+++\n",
		"content/sec_dir/_index/index.md":  "+++\nheadless = true\ndisable_js = true\n+++\n",
		"content/sec_dir/_index/c.md":      "+++\nfragment = \"content\"\nweight = 10\n+++\nDir\n",
	})
	for _, rel := range []string{"sec_real/index.html", "sec_dir/index.html"} {
		dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pubSection, rel))
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("type") != "application/ld+json" {
				t.Fatalf("%s unexpectedly emitted <script> despite disable_js=true: %+v", rel, s.Attrs)
			}
		}
	}
	homeDOM := testkit.ParseHTML(testkit.ReadPublicFile(t, pubSection, "index.html"))
	foundMain := false
	for _, s := range homeDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "syna-main") {
			foundMain = true
			break
		}
	}
	if !foundMain {
		t.Fatal("home page without disable_js must still emit syna-main script")
	}

	pubSite := testkit.BuildSite(t, map[string]string{
		"layouts/_default/single.html": tmpl,
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/normal.md":            "+++\ntitle = \"Normal\"\ndisable_js = false\n+++\n",
	}, testkit.WithExtraConfig("\n[params]\n  disable_js = true\n"))
	if got := testkit.ReadPublicFile(t, pubSite, "normal/index.html"); !strings.Contains(got, "disabled=true") {
		t.Fatalf("expected site disable_js=true to override page, got:\n%s", got)
	}
}
