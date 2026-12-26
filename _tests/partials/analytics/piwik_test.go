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
		"  url = \"https://analytics.example.test\"\n  id = 7\n  domain = \"*.example.test\"\n"
	html := buildAnalyticsHTML(t, piwikCfg)
	for _, want := range []string{
		"g.src=u+'piwik.js';",
		"_paq.push(['setTrackerUrl', u+'piwik.php']);",
		"https://analytics.example.test/piwik.php?idsite=7&rec=1",
		"_paq.push(['disableCookies']);",
		"_paq.push(['setDoNotTrack', true]);",
		`_paq.push(["setDomains", ["*.example.test"]]);`,
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in piwik fallback HTML", want)
		}
	}
	for _, forbidden := range []string{"matomo.js", "matomo.php", "setCookieDomain", "g.integrity="} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("unexpected %q in piwik fallback HTML", forbidden)
		}
	}
	if !reSiteID7.MatchString(html) {
		t.Fatalf("missing setSiteId 7 in piwik fallback HTML")
	}

	// Matomo takes precedence when both [params.analytics.matomo] and [params.analytics.piwik] are configured
	bothCfg := "\n[params.analytics.matomo]\n  url = \"https://matomo.example.test\"\n  id = 11\n" +
		"\n[params.analytics.piwik]\n  url = \"https://piwik.example.test\"\n  id = 22\n"
	bothHTML := buildAnalyticsHTML(t, bothCfg)
	if !reSiteID11.MatchString(bothHTML) {
		t.Fatalf("expected setSiteId 11")
	}
	if !strings.Contains(bothHTML, "https://matomo.example.test/matomo.php?idsite=11") ||
		!strings.Contains(bothHTML, "g.src=u+'matomo.js';") {
		t.Fatalf("expected matomo endpoints and noscript pixel")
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

	overrideHTML := buildAnalyticsHTML(
		t,
		"\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  filename = \"matomo\"\n",
	)
	for _, want := range []string{
		"_paq.push(['setTrackerUrl', u+'matomo.php']);",
		"g.src=u+'matomo.js';",
		"https://analytics.example.test/matomo.php?idsite=7&rec=1",
	} {
		if !strings.Contains(overrideHTML, want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(overrideHTML, "piwik.js") || strings.Contains(overrideHTML, "piwik.php") {
		t.Fatalf("unexpected piwik filenames when filename=\"matomo\"")
	}

	optOutHTML := buildAnalyticsHTML(
		t,
		"\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n  id = 7\n  domain = \"*.example.test\"\n  disable_cookies = false\n  do_not_track = false\n",
	)
	if !strings.Contains(optOutHTML, "_paq.push(['trackPageView']);") || !reSiteID7.MatchString(optOutHTML) {
		t.Fatalf("missing trackPageView or setSiteId 7")
	}
	if strings.Contains(optOutHTML, "_paq.push(['disableCookies']);") ||
		strings.Contains(optOutHTML, "_paq.push(['setDoNotTrack', true]);") {
		t.Fatalf("expected disableCookies and setDoNotTrack to be omitted")
	}
	for _, want := range []string{
		`_paq.push(["setCookieDomain", "*.example.test"]);`,
		`_paq.push(["setDomains", ["*.example.test"]]);`,
	} {
		if !strings.Contains(optOutHTML, want) {
			t.Fatalf("missing %q when disable_cookies = false", want)
		}
	}
}
