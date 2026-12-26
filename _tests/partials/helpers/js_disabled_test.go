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
	})
	if got := testkit.ReadPublicFile(t, pubDefault, "normal/index.html"); !strings.Contains(got, "disabled=false") {
		t.Fatalf("expected normal page disabled=false, got:\n%s", got)
	}
	if got := testkit.ReadPublicFile(t, pubDefault, "off/index.html"); !strings.Contains(got, "disabled=true") {
		t.Fatalf("expected off page disabled=true, got:\n%s", got)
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
