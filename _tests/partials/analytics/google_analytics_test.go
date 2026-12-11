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
	testkit.AssertBalancedHTML(t, enabledHTML, "ga/enabled.html")
	enabledDOM := testkit.ParseHTML(enabledHTML)
	gtagScript := enabledDOM.FindOne(testkit.Query{Tag: "script", Attrs: map[string]string{"src": "https://www.googletagmanager.com/gtag/js?id=G-SYNATEST01"}})
	if gtagScript == nil || !gtagScript.HasAttr("async") {
		t.Fatalf("expected <script async src=\"https://www.googletagmanager.com/gtag/js?id=G-SYNATEST01\">, got %+v", gtagScript)
	}
	hasConfigCall := false
	for _, s := range enabledDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Text(), "gtag('config', 'G-SYNATEST01')") {
			hasConfigCall = true
			break
		}
	}
	if !hasConfigCall {
		t.Fatal("missing inline gtag('config', 'G-SYNATEST01') script")
	}

	pubDisabled := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"NO_GA\"\n+++\nBody\n",
	}, testkit.WithExtraConfig("\n[services.googleAnalytics]\n  id = \"\"\n"))

	disabledHTML := testkit.ReadPublicFile(t, pubDisabled, "index.html")
	testkit.AssertBalancedHTML(t, disabledHTML, "ga/disabled.html")
	disabledDOM := testkit.ParseHTML(disabledHTML)
	for _, s := range disabledDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Attr("src"), "googletagmanager.com") || strings.Contains(s.Text(), "googletagmanager.com") {
			t.Fatalf("disabled GA index.html unexpectedly emitted googletagmanager.com script: %+v", s.Attrs)
		}
	}
}
