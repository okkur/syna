package analytics

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestGoogleAnalyticsInternalTemplateIntegration(t *testing.T) {
	t.Parallel()

	pubEnabled := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"GA\"\n+++\nBody\n",
	}, testkit.WithExtraConfig("\n[services.googleAnalytics]\n  id = \"G-SYNATEST01\"\n"))

	enabledHTML := testkit.ReadPublicFile(t, pubEnabled, "index.html")
	for _, want := range []string{
		"https://www.googletagmanager.com/gtag/js?id=G-SYNATEST01",
		"G-SYNATEST01",
	} {
		if !strings.Contains(enabledHTML, want) {
			t.Fatalf("enabled GA index.html missing %q", want)
		}
	}

	pubDisabled := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"NO_GA\"\n+++\nBody\n",
	}, testkit.WithExtraConfig("\n[services.googleAnalytics]\n  id = \"\"\n"))

	disabledHTML := testkit.ReadPublicFile(t, pubDisabled, "index.html")
	if strings.Contains(disabledHTML, "googletagmanager.com") {
		t.Fatalf("disabled GA index.html unexpectedly emitted googletagmanager.com")
	}
}
