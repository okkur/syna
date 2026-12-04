package analytics

import (
	"regexp"
	"strings"
	"testing"
)

var reSiteID11 = regexp.MustCompile(`_paq\.push\(\['setSiteId',\s*11\s*\]\);`)

func TestPiwikFallbackAndMatomoPrecedence(t *testing.T) {
	t.Parallel()

	// Legacy [params.analytics.piwik] fallback even with empty [params.analytics.matomo]
	piwikCfg := "\n[params.analytics.matomo]\n\n[params.analytics.piwik]\n" +
		"  url = \"https://analytics.example.test\"\n  id = 7\n"
	html := buildAnalyticsHTML(t, piwikCfg)
	for _, want := range []string{
		"g.src=u+'matomo.js';",
		"_paq.push(['setTrackerUrl', u+'matomo.php']);",
		"https://analytics.example.test/matomo.php?idsite=7",
		"_paq.push(['disableCookies']);",
		"_paq.push(['setDoNotTrack', true]);",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in piwik fallback HTML", want)
		}
	}
	if !reSiteID7.MatchString(html) {
		t.Fatalf("missing setSiteId 7 in piwik fallback HTML")
	}
	if strings.Contains(html, "g.integrity=") {
		t.Fatalf("unexpected g.integrity= without hash")
	}

	// Matomo takes precedence when both [params.analytics.matomo] and [params.analytics.piwik] are configured
	bothCfg := "\n[params.analytics.matomo]\n  url = \"https://matomo.example.test\"\n  id = 11\n" +
		"\n[params.analytics.piwik]\n  url = \"https://piwik.example.test\"\n  id = 22\n"
	bothHTML := buildAnalyticsHTML(t, bothCfg)
	if !reSiteID11.MatchString(bothHTML) {
		t.Fatalf("expected setSiteId 11")
	}
	if !strings.Contains(bothHTML, "https://matomo.example.test/matomo.php?idsite=11") {
		t.Fatalf("expected matomo noscript pixel")
	}
	if strings.Contains(bothHTML, "piwik.example.test") {
		t.Fatalf("piwik config should not render when matomo is configured")
	}
	if strings.Count(bothHTML, "_paq.push(['trackPageView']);") != 1 {
		t.Fatalf("expected exactly 1 trackPageView call")
	}
}

func TestPiwikLegacyFilenameAndDoNotTrackAlias(t *testing.T) {
	t.Parallel()

	legacyHTML := buildAnalyticsHTML(
		t,
		"\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  filename = \"piwik\"\n",
	)
	for _, want := range []string{
		"_paq.push(['setTrackerUrl', u+'piwik.php']);",
		"g.src=u+'piwik.js';",
		"https://analytics.example.test/piwik.php?idsite=7",
	} {
		if !strings.Contains(legacyHTML, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(legacyHTML, "matomo.js") || strings.Contains(legacyHTML, "matomo.php") {
		t.Fatalf("unexpected matomo filenames when filename=\"piwik\"")
	}

	optOutHTML := buildAnalyticsHTML(
		t,
		"\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  disable_cookies = false\n  do_not_track = false\n",
	)
	if !strings.Contains(optOutHTML, "_paq.push(['trackPageView']);") || !reSiteID7.MatchString(optOutHTML) {
		t.Fatalf("missing trackPageView or setSiteId 7")
	}
	if strings.Contains(optOutHTML, "_paq.push(['disableCookies']);") ||
		strings.Contains(optOutHTML, "_paq.push(['setDoNotTrack', true]);") {
		t.Fatalf("expected disableCookies and setDoNotTrack to be omitted")
	}
}
