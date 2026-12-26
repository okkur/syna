package analytics

import (
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func buildAnalyticsHTML(t *testing.T, extraConfig string) string {
	t.Helper()
	pub := testkit.BuildSite(t, map[string]string{
		"assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
		"content/_index.md":           "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/hero.md":      "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"MATOMO\"\n+++\n",
	}, testkit.WithExtraConfig(extraConfig))
	html := testkit.ReadPublicFile(t, pub, "index.html")
	testkit.AssertBalancedHTML(t, html, "analytics/index.html")
	return html
}

var reSiteID7 = regexp.MustCompile(`_paq\.push\(\['setSiteId',\s*7\s*\]\);`)

func TestMatomoDefaultsSRIDomainsNoscriptAndPrivacyOrder(t *testing.T) {
	t.Parallel()

	cfg := "\n[params.analytics.matomo]\n" +
		"  url = \"https://analytics.example.test/\"\n" +
		"  id = 7\n" +
		"  domain = \"*.example.test\"\n" +
		"  hash = \"sha256-deadbeef\"\n"
	html := buildAnalyticsHTML(t, cfg)

	for _, want := range []string{
		`var u="https:\/\/analytics.example.test/";`,
		"_paq.push(['setTrackerUrl', u+'matomo.php']);",
		"g.src=u+'matomo.js';",
		`g.integrity="sha256-deadbeef";`,
		`g.crossOrigin="anonymous";`,
		`_paq.push(["setDomains", ["*.example.test"]]);`,
		"_paq.push(['enableLinkTracking']);",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in Matomo HTML", want)
		}
	}
	if !reSiteID7.MatchString(html) {
		t.Fatalf("missing setSiteId 7")
	}
	for _, forbidden := range []string{"piwik.js", "piwik.php", "//matomo.php", "setCookieDomain"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("unexpected %q in Matomo HTML", forbidden)
		}
	}

	dom := testkit.ParseHTML(html)
	noscript := dom.FindOne(testkit.Query{Tag: "noscript"})
	if noscript == nil {
		t.Fatal("missing <noscript> element")
	}
	pixel := noscript.FindOne(testkit.Query{Tag: "img"})
	if pixel == nil {
		t.Fatal("missing <img> inside <noscript>")
	}
	if pixel.Attr("src") != "https://analytics.example.test/matomo.php?idsite=7&rec=1" ||
		pixel.Attr("alt") != "" ||
		pixel.Attr("style") != "border:0;" {
		t.Fatalf("unexpected pixel attrs: %+v", pixel.Attrs)
	}

	dntStmt := "_paq.push(['setDoNotTrack', true]);"
	cookiesStmt := "_paq.push(['disableCookies']);"
	domainsStmt := `_paq.push(["setDomains"`
	trackStmt := "_paq.push(['trackPageView']);"
	dntIdx := strings.Index(html, dntStmt)
	cookiesIdx := strings.Index(html, cookiesStmt)
	domainsIdx := strings.Index(html, domainsStmt)
	trackIdx := strings.Index(html, trackStmt)
	if dntIdx < 0 || cookiesIdx < 0 || domainsIdx < 0 || trackIdx < 0 {
		t.Fatalf("missing GDPR statements: dnt=%d cookies=%d domains=%d track=%d", dntIdx, cookiesIdx, domainsIdx, trackIdx)
	}
	if !(dntIdx < domainsIdx && cookiesIdx < domainsIdx && dntIdx < trackIdx && cookiesIdx < trackIdx) {
		t.Fatalf("GDPR statements out of order: dnt=%d cookies=%d domains=%d track=%d", dntIdx, cookiesIdx, domainsIdx, trackIdx)
	}
}

func TestMatomoCustomAndSplitTrackerScriptFilenames(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		cfg     string
		tracker string
		script  string
	}{
		{
			name:    "suffix_normalized_filename",
			cfg:     "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  filename = \"stats.js\"\n",
			tracker: "stats.php",
			script:  "stats.js",
		},
		{
			name:    "split_tracker_script_filename",
			cfg:     "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  tracker_filename = \"collect.php\"\n  script_filename = \"app.js\"\n",
			tracker: "collect.php",
			script:  "app.js",
		},
		{
			name:    "split_php_js_filename_aliases",
			cfg:     "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  php_filename = \"hit.php\"\n  js_filename = \"tracker.js\"\n",
			tracker: "hit.php",
			script:  "tracker.js",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			html := buildAnalyticsHTML(t, tc.cfg)
			for _, want := range []string{
				"_paq.push(['setTrackerUrl', u+'" + tc.tracker + "']);",
				"g.src=u+'" + tc.script + "';",
				"https://analytics.example.test/" + tc.tracker + "?idsite=7&rec=1",
			} {
				if !strings.Contains(html, want) {
					t.Fatalf("missing %q", want)
				}
			}
		})
	}
}

func TestMatomoPrivacyFlagOptOutsAndAliases(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name          string
		flags         string
		expectCookies bool
		expectDNT     bool
	}{
		{"disable_cookies_false", "  disable_cookies = false\n", false, true},
		{"disablecookies_alias_false", "  disablecookies = false\n", false, true},
		{"dnt_false", "  disable_cookies = true\n  dnt = false\n", true, false},
		{"donottrack_alias_false", "  donottrack = false\n", true, false},
		{"set_do_not_track_alias_false", "  set_do_not_track = false\n", true, false},
		{"setdonottrack_alias_false", "  setdonottrack = false\n", true, false},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  domain = \"*.example.test\"\n" + tc.flags
			html := buildAnalyticsHTML(t, cfg)
			if !strings.Contains(html, "_paq.push(['trackPageView']);") || !reSiteID7.MatchString(html) {
				t.Fatalf("missing trackPageView or setSiteId 7")
			}
			hasCookies := strings.Contains(html, "_paq.push(['disableCookies']);")
			if hasCookies != tc.expectCookies {
				t.Fatalf("disableCookies = %v, want %v", hasCookies, tc.expectCookies)
			}
			hasCookieDomain := strings.Contains(html, `_paq.push(["setCookieDomain", "*.example.test"]);`)
			if hasCookieDomain != !tc.expectCookies {
				t.Fatalf("setCookieDomain = %v, want %v", hasCookieDomain, !tc.expectCookies)
			}
			if !strings.Contains(html, `_paq.push(["setDomains", ["*.example.test"]]);`) {
				t.Fatalf("expected setDomains to be emitted regardless of disable_cookies")
			}
			hasDNT := strings.Contains(html, "_paq.push(['setDoNotTrack', true]);")
			if hasDNT != tc.expectDNT {
				t.Fatalf("setDoNotTrack = %v, want %v", hasDNT, tc.expectDNT)
			}
			if hasDNT && hasCookieDomain {
				dntIdx := strings.Index(html, "_paq.push(['setDoNotTrack', true]);")
				domainIdx := strings.Index(html, `_paq.push(["setCookieDomain"`)
				trackIdx := strings.Index(html, "_paq.push(['trackPageView']);")
				if !(dntIdx < domainIdx && domainIdx < trackIdx) {
					t.Fatalf("expected setDoNotTrack before setCookieDomain before trackPageView: dnt=%d domain=%d track=%d", dntIdx, domainIdx, trackIdx)
				}
			}
		})
	}
}

func TestAnalyticsDisabledWhenUnconfiguredOrMissingURLOrID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		cfg  string
	}{
		{"absent", ""},
		{
			"privacy_flags_only",
			"\n[params.analytics.matomo]\n  disable_cookies = true\n  dnt = true\n" +
				"\n[params.analytics.piwik]\n  disable_cookies = true\n  dnt = true\n",
		},
		{"missing_id", "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n"},
		{"missing_url", "\n[params.analytics.matomo]\n  id = 7\n"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			html := buildAnalyticsHTML(t, tc.cfg)
			for _, forbidden := range []string{"matomo.js", "piwik.js", "_paq"} {
				if strings.Contains(html, forbidden) {
					t.Fatalf("unexpected %q when analytics disabled", forbidden)
				}
			}
		})
	}
}
