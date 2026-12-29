package analytics

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestGoogleAnalyticsInternalTemplateIntegration(t *testing.T) {
	t.Parallel()

	baseFiles := map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"GA\"\n+++\nBody\n",
	}

	pubEnabled := testkit.BuildSite(t, baseFiles, testkit.WithExtraConfig("\n[services.googleAnalytics]\n  id = \"G-SYNATEST01\"\n"))
	enabledHTML := testkit.ReadPublicFile(t, pubEnabled, "index.html")
	testkit.AssertBalancedHTML(t, enabledHTML, "ga/enabled.html")
	enabledBody := testkit.MustFindOne(t, testkit.ParseHTML(enabledHTML), testkit.Query{Tag: "body"}, "ga enabled <body>")

	var extScripts, inlineScripts []*testkit.HTMLNode
	for _, s := range enabledBody.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("src") == "https://www.googletagmanager.com/gtag/js?id=G-SYNATEST01" {
			extScripts = append(extScripts, s)
		}
		if !s.HasAttr("src") && strings.Contains(s.Text(), "gtag('config', 'G-SYNATEST01')") {
			inlineScripts = append(inlineScripts, s)
		}
	}
	if len(extScripts) != 1 || !extScripts[0].HasAttr("async") {
		t.Fatalf("expected exactly 1 <script async src=\"https://www.googletagmanager.com/gtag/js?id=G-SYNATEST01\"> in <body>, got %d", len(extScripts))
	}
	if len(inlineScripts) != 1 || !strings.Contains(inlineScripts[0].Text(), "dataLayer") {
		t.Fatalf("expected exactly 1 inline GA config script with dataLayer in <body>, got %d", len(inlineScripts))
	}

	disabledCases := []struct {
		name string
		cfg  string
	}{
		{"empty_id", "\n[services.googleAnalytics]\n  id = \"\"\n"},
		{"absent_config", ""},
		{"disable_js_true", "\n[params]\n  disable_js = true\n[services.googleAnalytics]\n  id = \"G-SYNATEST01\"\n"},
	}
	for _, tc := range disabledCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			pub := testkit.BuildSite(t, baseFiles, testkit.WithExtraConfig(tc.cfg))
			docHTML := testkit.ReadPublicFile(t, pub, "index.html")
			testkit.AssertBalancedHTML(t, docHTML, "ga/"+tc.name)
			dom := testkit.ParseHTML(docHTML)
			for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
				if strings.Contains(s.Attr("src"), "googletagmanager.com") ||
					strings.Contains(s.Text(), "googletagmanager.com") ||
					strings.Contains(s.Text(), "gtag(") ||
					strings.Contains(s.Text(), "dataLayer") {
					t.Fatalf("%s unexpectedly emitted GA script: attrs=%v text=%q", tc.name, s.Attrs, s.Text())
				}
			}
		})
	}
}
