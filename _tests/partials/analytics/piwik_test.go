package analytics

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

var reSiteID11 = regexp.MustCompile(`_paq\.push\(\['setSiteId',\s*11\s*\]\);`)

func TestPiwikFallbackAndMatomoPrecedence(t *testing.T) {
	t.Parallel()

	// Legacy [params.analytics.piwik] fallback even with empty OR partial [params.analytics.matomo]
	for _, tc := range []struct {
		name string
		cfg  string
	}{
		{
			name: "empty_matomo_table",
			cfg:  "\n[params.analytics.matomo]\n\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  domain = \"*.example.test\"\n",
		},
		{
			name: "partial_matomo_missing_id",
			cfg:  "\n[params.analytics.matomo]\n  url = \"https://incomplete.example.test\"\n\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  domain = \"*.example.test\"\n",
		},
	} {
		html := buildAnalyticsHTML(t, tc.cfg)
		script, pixel := extractAnalyticsScriptAndPixel(t, html)
		for _, want := range []string{
			"g.src=u+'piwik.js';",
			"_paq.push(['setTrackerUrl', u+'piwik.php']);",
			"_paq.push(['disableCookies']);",
			"_paq.push(['setDoNotTrack', true]);",
			`_paq.push(["setDomains", ["*.example.test"]]);`,
		} {
			if !strings.Contains(script, want) {
				t.Fatalf("%s: missing %q in piwik fallback <script>", tc.name, want)
			}
		}
		if pixel.Attr("src") != "https://analytics.example.test/piwik.php?idsite=7&rec=1" {
			t.Fatalf("%s: pixel src = %q", tc.name, pixel.Attr("src"))
		}
		dntIdx := strings.Index(script, "_paq.push(['setDoNotTrack', true]);")
		cookiesIdx := strings.Index(script, "_paq.push(['disableCookies']);")
		trackIdx := strings.Index(script, "_paq.push(['trackPageView']);")
		if !(dntIdx >= 0 && cookiesIdx >= 0 && trackIdx >= 0 && dntIdx < trackIdx && cookiesIdx < trackIdx) {
			t.Fatalf("%s: GDPR statements out of order: dnt=%d cookies=%d track=%d", tc.name, dntIdx, cookiesIdx, trackIdx)
		}
		for _, forbidden := range []string{"matomo.js", "matomo.php", "setCookieDomain", "g.integrity=", "incomplete.example.test"} {
			if strings.Contains(html, forbidden) {
				t.Fatalf("%s: unexpected %q in piwik fallback HTML", tc.name, forbidden)
			}
		}
		if !reSiteID7.MatchString(script) {
			t.Fatalf("%s: missing setSiteId 7 in piwik fallback <script>", tc.name)
		}
	}

	// Matomo takes precedence when both [params.analytics.matomo] and [params.analytics.piwik] are configured
	bothCfg := "\n[params.analytics.matomo]\n  url = \"https://matomo.example.test\"\n  id = 11\n" +
		"\n[params.analytics.piwik]\n  url = \"https://piwik.example.test\"\n  id = 22\n"
	bothHTML := buildAnalyticsHTML(t, bothCfg)
	bothScript, bothPixel := extractAnalyticsScriptAndPixel(t, bothHTML)
	if !reSiteID11.MatchString(bothScript) {
		t.Fatalf("expected setSiteId 11")
	}
	if !strings.Contains(bothScript, "g.src=u+'matomo.js';") {
		t.Fatalf("expected matomo.js endpoint in script")
	}
	if bothPixel.Attr("src") != "https://matomo.example.test/matomo.php?idsite=11&rec=1" {
		t.Fatalf("unexpected matomo pixel src: %q", bothPixel.Attr("src"))
	}
	for _, forbidden := range []string{"piwik.example.test", "piwik.js", "piwik.php", "idsite=22", "setSiteId', 22"} {
		if strings.Contains(bothHTML, forbidden) {
			t.Fatalf("piwik config %q should not render when matomo is configured", forbidden)
		}
	}
	if strings.Count(bothScript, "_paq.push(['trackPageView']);") != 1 {
		t.Fatalf("expected exactly 1 trackPageView call")
	}
}

func TestPiwikLegacyFilenameAndDoNotTrackAlias(t *testing.T) {
	t.Parallel()

	overrideHTML := buildAnalyticsHTML(
		t,
		"\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  filename = \"matomo\"\n",
	)
	overrideScript, overridePixel := extractAnalyticsScriptAndPixel(t, overrideHTML)
	for _, want := range []string{
		"_paq.push(['setTrackerUrl', u+'matomo.php']);",
		"g.src=u+'matomo.js';",
	} {
		if !strings.Contains(overrideScript, want) {
			t.Fatalf("missing %q in script", want)
		}
	}
	if overridePixel.Attr("src") != "https://analytics.example.test/matomo.php?idsite=7&rec=1" {
		t.Fatalf("unexpected override pixel src: %q", overridePixel.Attr("src"))
	}
	if strings.Contains(overrideHTML, "piwik.js") || strings.Contains(overrideHTML, "piwik.php") {
		t.Fatalf("unexpected piwik filenames when filename=\"matomo\"")
	}

	optOutHTML := buildAnalyticsHTML(
		t,
		"\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  domain = \"*.example.test\"\n  disable_cookies = false\n  do_not_track = false\n",
	)
	optOutDOM := testkit.ParseHTML(optOutHTML)
	if len(optOutDOM.FindAll(testkit.Query{Tag: "noscript"})) != 0 {
		t.Fatalf("cookie-based piwik must be gated by default and omit <noscript> pixel")
	}
	var optOutScript string
	for _, s := range optOutDOM.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Text(), "_paq") {
			if s.Attr("type") != "text/plain" || s.Attr("data-consent-service") != "matomo" {
				t.Fatalf("expected gated piwik script attrs, got %+v", s.Attrs)
			}
			optOutScript = s.Text()
		}
	}
	if !strings.Contains(optOutScript, "_paq.push(['trackPageView']);") || !reSiteID7.MatchString(optOutScript) {
		t.Fatalf("missing trackPageView or setSiteId 7")
	}
	if strings.Contains(optOutScript, "_paq.push(['disableCookies']);") ||
		strings.Contains(optOutScript, "_paq.push(['setDoNotTrack', true]);") {
		t.Fatalf("expected disableCookies and setDoNotTrack to be omitted")
	}
	for _, want := range []string{
		`_paq.push(["setCookieDomain", "*.example.test"]);`,
		`_paq.push(["setDomains", ["*.example.test"]]);`,
	} {
		if !strings.Contains(optOutScript, want) {
			t.Fatalf("missing %q when disable_cookies = false", want)
		}
	}

	ungatedHTML := buildAnalyticsHTML(
		t,
		"\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  domain = \"*.example.test\"\n  disable_cookies = false\n  do_not_track = false\n  require_consent = false\n",
	)
	_, ungatedPixel := extractAnalyticsScriptAndPixel(t, ungatedHTML)
	if ungatedPixel.Attr("src") != "https://analytics.example.test/piwik.php?idsite=7&rec=1" {
		t.Fatalf("unexpected ungated piwik pixel src: %q", ungatedPixel.Attr("src"))
	}
}
