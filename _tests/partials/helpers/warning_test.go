package helpers

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestWarningHelperStrictDemoModesAndDebugToggle(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/toc.md": "+++\nfragment = \"toc\"\nweight = 10\n" +
			"content = \"missing/content.md\"\n+++\n",
	}

	// Strict mode (no demo env): build fails with errorf message
	errOut := testkit.BuildSiteExpectError(t, files)
	if !strings.Contains(errOut, "The content fragment (path: missing/content.md) could not be found.") {
		t.Fatalf("expected missing content fragment error, got:\n%s", errOut)
	}
	if strings.Contains(errOut, "is not whitelisted") {
		t.Fatalf("unexpected whitelist error:\n%s", errOut)
	}

	// HUGO_DEMO_MODE=true with debug=false: succeeds and suppresses .alert-danger
	pubNoDebug := testkit.BuildSite(
		t,
		files,
		testkit.WithExtraConfig("\n[params]\n  debug = false\n"),
		testkit.WithEnv(map[string]string{"HUGO_DEMO_MODE": "true"}),
	)
	domNoDebug := testkit.ParseHTML(testkit.ReadPublicFile(t, pubNoDebug, "index.html"))
	if alerts := domNoDebug.FindAll(testkit.Query{Tag: "div", Class: "alert-danger"}); len(alerts) != 0 {
		t.Fatalf("expected 0 .alert-danger with debug=false, got %d", len(alerts))
	}

	// DEMO_MODE=true (with security.funcs.getenv allowlist) + debug=true: succeeds and renders .alert-danger
	demoCfg := "\n[security.funcs]\n" +
		"  getenv = [\"^HUGO_\", \"^CI$\", \"^DEMO_MODE$\"]\n" +
		"[params]\n" +
		"  debug = true\n"
	pubDebug := testkit.BuildSite(
		t,
		files,
		testkit.WithExtraConfig(demoCfg),
		testkit.WithEnv(map[string]string{"DEMO_MODE": "true"}),
	)
	domDebug := testkit.ParseHTML(testkit.ReadPublicFile(t, pubDebug, "index.html"))
	alerts := domDebug.FindAll(testkit.Query{Tag: "div", Class: "alert-danger"})
	if len(alerts) != 1 || !strings.Contains(alerts[0].Text(), "The content fragment (path: missing/content.md) could not be found.") {
		t.Fatalf("expected 1 .alert-danger with missing content message, got %d", len(alerts))
	}
}

func TestUtilityHelpersSanitizationAndContrastContracts(t *testing.T) {
	t.Parallel()

	tpl := `<div id="kv">` +
		`safe_btn_ok={{ partial "helpers/safe-btn-color.html" (dict "color" "Success" "bg" "light" "Site" .Site) }}|` +
		`safe_btn_bad={{ partial "helpers/safe-btn-color.html" (dict "color" "danger;x" "default" "secondary" "bg" "light" "Site" .Site) }}|` +
		`safe_btn_flip_dark={{ partial "helpers/safe-btn-color.html" (dict "color" "primary" "bg" "primary" "Site" .Site) }}|` +
		`safe_btn_flip_light={{ partial "helpers/safe-btn-color.html" (dict "color" "light" "bg" "light" "Site" .Site) }}|` +
		`safe_btn_no_avoid={{ partial "helpers/safe-btn-color.html" (dict "color" "dark" "bg" "dark" "avoid_bg" false "Site" .Site) }}|` +
		`fa_white={{ $c := partial "helpers/fa-stack-colors.html" (dict "bg" "white" "Site" .Site) }}{{ $c.outer }}:{{ $c.inner }}|` +
		`fa_dark={{ $c := partial "helpers/fa-stack-colors.html" (dict "bg" "dark" "Site" .Site) }}{{ $c.outer }}:{{ $c.inner }}|` +
		`fa_warning={{ $c := partial "helpers/fa-stack-colors.html" (dict "bg" "warning" "Site" .Site) }}{{ $c.outer }}:{{ $c.inner }}|` +
		`safe_str_ok={{ partial "helpers/safe-str.html" "  hello  " }}|` +
		`safe_str_bool={{ partial "helpers/safe-str.html" (dict "value" true "default" "fb") }}|` +
		`safe_str_slice={{ partial "helpers/safe-str.html" (dict "value" (slice "a") "default" "fb") }}|` +
		`safe_str_num_off={{ partial "helpers/safe-str.html" (dict "value" 42 "default" "fb") }}|` +
		`safe_str_num_on={{ partial "helpers/safe-str.html" (dict "value" 42 "allow_num" true) }}|` +
		`safe_bg_ok={{ partial "helpers/safe-bg.html" "  BLACK " }}|` +
		`safe_bg_bad={{ partial "helpers/safe-bg.html" (dict "bg" "evil;url()" "default" "secondary") }}|` +
		`plain_md={{ partial "helpers/plain-text.html" "**Bold**  [Link](https://example.test)\nLine2" }}|` +
		`plain_bool={{ partial "helpers/plain-text.html" true }}|` +
		`url_host={{ partial "helpers/url-label.html" "https://docs.example.org/a/b?q=1" }}|` +
		`url_rel={{ partial "helpers/url-label.html" "/local/path" }}|` +
		`url_empty={{ partial "helpers/url-label.html" "   " }}|` +
		`</div>` +
		`{{ partial "helpers/search-result-template.html" (dict "self" (dict "self" .) "name" "blk" "background" "black" "message_class" "m" "listbox" true) }}`

	pub := testkit.BuildSite(t, map[string]string{
		"layouts/index.html": tpl,
		"content/_index.md":  "+++\ntitle = \"Home\"\n+++\n",
	})

	html := testkit.ReadPublicFile(t, pub, "index.html")
	dom := testkit.ParseHTML(html)
	kvRaw := testkit.MustFindOne(t, dom, testkit.Query{Tag: "div", ID: "kv"}, "#kv").Text()
	got := testkit.ParseKeyValuePipes(t, kvRaw)

	want := map[string]string{
		"safe_btn_ok":         "success",
		"safe_btn_bad":        "secondary",
		"safe_btn_flip_dark":  "light",
		"safe_btn_flip_light": "dark",
		"safe_btn_no_avoid":   "dark",
		"fa_white":            "text-primary:text-on-primary",
		"fa_dark":             "text-light:text-dark",
		"fa_warning":          "text-dark:fa-inverse",
		"safe_str_ok":         "hello",
		"safe_str_bool":       "fb",
		"safe_str_slice":      "fb",
		"safe_str_num_off":    "fb",
		"safe_str_num_on":     "42",
		"safe_bg_ok":          "black",
		"safe_bg_bad":         "secondary",
		"plain_md":            "Bold Link Line2",
		"plain_bool":          "",
		"url_host":            "docs.example.org",
		"url_rel":             "/local/path",
		"url_empty":           "",
	}
	if len(got) != len(want) {
		t.Fatalf("parsed %d utility entries (%v), want %d", len(got), got, len(want))
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %q, want %q", k, got[k], w)
		}
	}

	// Verify search-result-template.html on black background emits role="option" and light-on-dark snippet class text-secondary.
	resTpl := testkit.MustFindOne(t, dom, testkit.Query{Tag: "script", ID: "search-result-template-blk"}, "search-result-template-blk")
	if !strings.Contains(resTpl.Text(), `role="option"`) || !strings.Contains(resTpl.Text(), "text-secondary") {
		t.Fatalf("search-result-template on black bg missing role=option or text-secondary: %s", resTpl.Text())
	}
}
