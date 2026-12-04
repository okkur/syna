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
