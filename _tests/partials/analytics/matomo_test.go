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

func extractAnalyticsScriptAndPixel(t *testing.T, html string) (string, *testkit.HTMLNode) {
	t.Helper()
	dom := testkit.ParseHTML(html)
	body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}, "analytics <body>")
	var paqScripts []*testkit.HTMLNode
	for _, s := range body.FindAll(testkit.Query{Tag: "script"}) {
		if strings.Contains(s.Text(), "_paq") {
			paqScripts = append(paqScripts, s)
		}
	}
	if len(paqScripts) != 1 {
		t.Fatalf("expected exactly 1 _paq analytics <script> in <body>, got %d", len(paqScripts))
	}
	noscripts := body.FindAll(testkit.Query{Tag: "noscript"})
	if len(noscripts) != 1 {
		t.Fatalf("expected exactly 1 <noscript> tracking pixel in <body>, got %d", len(noscripts))
	}
	pixel := testkit.MustFindOne(t, noscripts[0], testkit.Query{Tag: "img"}, "<noscript> <img>")
	if !pixel.HasAttr("alt") || pixel.Attr("alt") != "" || pixel.Attr("style") != "border:0;" {
		t.Fatalf("unexpected pixel attrs (must have explicit empty alt=\"\" and style=\"border:0;\"): %+v", pixel.Attrs)
	}
	return paqScripts[0].Text(), pixel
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
	script, pixel := extractAnalyticsScriptAndPixel(t, html)

	for _, want := range []string{
		`var u="https:\/\/analytics.example.test/";`,
		"_paq.push(['setTrackerUrl', u+'matomo.php']);",
		"g.src=u+'matomo.js';",
		`g.integrity="sha256-deadbeef";`,
		`g.crossOrigin="anonymous";`,
		`_paq.push(["setDomains", ["*.example.test"]]);`,
		"_paq.push(['enableLinkTracking']);",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("missing %q in Matomo <script>", want)
		}
	}
	if !reSiteID7.MatchString(script) {
		t.Fatalf("missing setSiteId 7 in Matomo <script>")
	}
	for _, forbidden := range []string{"piwik.js", "piwik.php", "//matomo.php", "setCookieDomain"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("unexpected %q in Matomo HTML", forbidden)
		}
	}
	if pixel.Attr("src") != "https://analytics.example.test/matomo.php?idsite=7&rec=1" {
		t.Fatalf("pixel src = %q, want https://analytics.example.test/matomo.php?idsite=7&rec=1", pixel.Attr("src"))
	}

	dntStmt := "_paq.push(['setDoNotTrack', true]);"
	cookiesStmt := "_paq.push(['disableCookies']);"
	domainsStmt := `_paq.push(["setDomains"`
	trackStmt := "_paq.push(['trackPageView']);"
	dntIdx := strings.Index(script, dntStmt)
	cookiesIdx := strings.Index(script, cookiesStmt)
	domainsIdx := strings.Index(script, domainsStmt)
	trackIdx := strings.Index(script, trackStmt)
	if dntIdx < 0 || cookiesIdx < 0 || domainsIdx < 0 || trackIdx < 0 {
		t.Fatalf("missing GDPR statements: dnt=%d cookies=%d domains=%d track=%d", dntIdx, cookiesIdx, domainsIdx, trackIdx)
	}
	if !(dntIdx < domainsIdx && cookiesIdx < domainsIdx && dntIdx < trackIdx && cookiesIdx < trackIdx) {
		t.Fatalf("GDPR statements out of order: dnt=%d cookies=%d domains=%d track=%d", dntIdx, cookiesIdx, domainsIdx, trackIdx)
	}

	// Minimal config without hash or domain must omit integrity, crossOrigin, setDomains, and setCookieDomain.
	minHTML := buildAnalyticsHTML(t, "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n")
	minScript, minPixel := extractAnalyticsScriptAndPixel(t, minHTML)
	if minPixel.Attr("src") != "https://analytics.example.test/matomo.php?idsite=7&rec=1" {
		t.Fatalf("minimal pixel src = %q", minPixel.Attr("src"))
	}
	for _, forbidden := range []string{"g.integrity", "g.crossOrigin", "setDomains", "setCookieDomain"} {
		if strings.Contains(minScript, forbidden) {
			t.Fatalf("minimal Matomo config unexpectedly emitted %q", forbidden)
		}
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
			name:    "suffix_normalized_js_filename",
			cfg:     "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  filename = \"stats.js\"\n",
			tracker: "stats.php",
			script:  "stats.js",
		},
		{
			name:    "suffix_normalized_php_filename",
			cfg:     "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  filename = \"stats.php\"\n",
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
		{
			name:    "tracker_script_precedence_over_aliases_and_filename",
			cfg:     "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  filename = \"base\"\n  php_filename = \"alias.php\"\n  js_filename = \"alias.js\"\n  tracker_filename = \"win.php\"\n  script_filename = \"win.js\"\n",
			tracker: "win.php",
			script:  "win.js",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			html := buildAnalyticsHTML(t, tc.cfg)
			script, pixel := extractAnalyticsScriptAndPixel(t, html)
			for _, want := range []string{
				"_paq.push(['setTrackerUrl', u+'" + tc.tracker + "']);",
				"g.src=u+'" + tc.script + "';",
			} {
				if !strings.Contains(script, want) {
					t.Fatalf("missing %q in script", want)
				}
			}
			wantPixel := "https://analytics.example.test/" + tc.tracker + "?idsite=7&rec=1"
			if pixel.Attr("src") != wantPixel {
				t.Fatalf("pixel src = %q, want %q", pixel.Attr("src"), wantPixel)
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
		{"do_not_track_alias_false", "  do_not_track = false\n", true, false},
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
			var script string
			if !tc.expectCookies {
				// Cookie-based Matomo is auto-gated by default: type="text/plain" and NO <noscript> tracking pixel.
				dom := testkit.ParseHTML(html)
				banner := testkit.MustFindOne(t, dom, testkit.Query{ID: "syna-consent-banner"}, "#syna-consent-banner")
				if banner.Attr("data-tier") != "2" {
					t.Fatalf("expected Tier 2 banner when cookies enabled, got %q", banner.Attr("data-tier"))
				}
				body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}, "analytics <body>")
				if len(body.FindAll(testkit.Query{Tag: "noscript"})) != 0 {
					t.Fatalf("gated Matomo must omit <noscript> tracking pixel")
				}
				var paq *testkit.HTMLNode
				for _, s := range body.FindAll(testkit.Query{Tag: "script"}) {
					if strings.Contains(s.Text(), "_paq") {
						paq = s
					}
				}
				if paq == nil {
					t.Fatalf("missing gated _paq script")
				}
				if paq.Attr("type") != "text/plain" || paq.Attr("data-consent-category") != "analytics" || paq.Attr("data-consent-service") != "matomo" {
					t.Fatalf("unexpected gated Matomo script attrs: %+v", paq.Attrs)
				}
				script = paq.Text()
			} else {
				script, _ = extractAnalyticsScriptAndPixel(t, html)
			}
			if !strings.Contains(script, "_paq.push(['trackPageView']);") || !reSiteID7.MatchString(script) {
				t.Fatalf("missing trackPageView or setSiteId 7")
			}
			hasCookies := strings.Contains(script, "_paq.push(['disableCookies']);")
			if hasCookies != tc.expectCookies {
				t.Fatalf("disableCookies = %v, want %v", hasCookies, tc.expectCookies)
			}
			hasCookieDomain := strings.Contains(script, `_paq.push(["setCookieDomain", "*.example.test"]);`)
			if hasCookieDomain != !tc.expectCookies {
				t.Fatalf("setCookieDomain = %v, want %v", hasCookieDomain, !tc.expectCookies)
			}
			if !strings.Contains(script, `_paq.push(["setDomains", ["*.example.test"]]);`) {
				t.Fatalf("expected setDomains to be emitted regardless of disable_cookies")
			}
			hasDNT := strings.Contains(script, "_paq.push(['setDoNotTrack', true]);")
			if hasDNT != tc.expectDNT {
				t.Fatalf("setDoNotTrack = %v, want %v", hasDNT, tc.expectDNT)
			}
			if hasDNT && hasCookieDomain {
				dntIdx := strings.Index(script, "_paq.push(['setDoNotTrack', true]);")
				domainIdx := strings.Index(script, `_paq.push(["setCookieDomain"`)
				trackIdx := strings.Index(script, "_paq.push(['trackPageView']);")
				if !(dntIdx < domainIdx && domainIdx < trackIdx) {
					t.Fatalf("expected setDoNotTrack before setCookieDomain before trackPageView: dnt=%d domain=%d track=%d", dntIdx, domainIdx, trackIdx)
				}
			}
		})
	}
}

func TestMatomoConsentGatingRequireConsentAndCustomCMP(t *testing.T) {
	t.Parallel()

	t.Run("cookieless_with_require_consent_true", func(t *testing.T) {
		t.Parallel()
		cfg := "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  disable_cookies = true\n  require_consent = true\n"
		html := buildAnalyticsHTML(t, cfg)
		dom := testkit.ParseHTML(html)
		banner := testkit.MustFindOne(t, dom, testkit.Query{ID: "syna-consent-banner"}, "#syna-consent-banner")
		if banner.Attr("data-tier") != "2" {
			t.Fatalf("expected Tier 2 banner, got %q", banner.Attr("data-tier"))
		}
		if len(dom.FindAll(testkit.Query{Tag: "noscript"})) != 0 {
			t.Fatal("gated Matomo must omit <noscript> pixel")
		}
		foundGated := false
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Text(), "_paq") && s.Attr("type") == "text/plain" && s.Attr("data-consent-service") == "matomo" {
				foundGated = true
				if !strings.Contains(s.Text(), "disableCookies") {
					t.Fatal("expected disableCookies to be preserved in gated script")
				}
			}
		}
		if !foundGated {
			t.Fatal("expected gated Matomo script when require_consent = true")
		}
	})

	t.Run("cookies_with_require_consent_false", func(t *testing.T) {
		t.Parallel()
		cfg := "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  disable_cookies = false\n  require_consent = false\n"
		html := buildAnalyticsHTML(t, cfg)
		dom := testkit.ParseHTML(html)
		if dom.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil {
			t.Fatal("require_consent = false must not trigger consent banner")
		}
		script, pixel := extractAnalyticsScriptAndPixel(t, html)
		if strings.Contains(script, "disableCookies") {
			t.Fatal("did not expect disableCookies")
		}
		if pixel.Attr("src") != "https://analytics.example.test/matomo.php?idsite=7&rec=1" {
			t.Fatalf("unexpected pixel src: %q", pixel.Attr("src"))
		}
	})

	t.Run("provider_custom_klaro", func(t *testing.T) {
		t.Parallel()
		cfg := "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n  disable_cookies = false\n" +
			"\n[params.privacy]\n  provider = \"custom\"\n" +
			"\n[params.privacy.external]\n  script_type = \"text/plain\"\n  script_attr = \"data-name\"\n  value_mode = \"service\"\n"
		html := buildAnalyticsHTML(t, cfg)
		dom := testkit.ParseHTML(html)
		if dom.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil {
			t.Fatal("custom CMP must not emit built-in banner")
		}
		if len(dom.FindAll(testkit.Query{Tag: "noscript"})) != 0 {
			t.Fatal("gated custom CMP Matomo must omit <noscript> pixel")
		}
		found := false
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if strings.Contains(s.Text(), "_paq") && s.Attr("type") == "text/plain" && s.Attr("data-name") == "matomo" {
				found = true
			}
		}
		if !found {
			t.Fatal("expected Klaro-attributed gated Matomo script")
		}
	})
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
		{"matomo_missing_id", "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n"},
		{"matomo_missing_url", "\n[params.analytics.matomo]\n  id = 7\n"},
		{"piwik_missing_id", "\n[params.analytics.piwik]\n  url = \"https://analytics.example.test\"\n"},
		{"piwik_missing_url", "\n[params.analytics.piwik]\n  id = 7\n"},
		{
			"disable_js_true",
			"\n[params]\n  disable_js = true\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = 7\n",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			html := buildAnalyticsHTML(t, tc.cfg)
			for _, forbidden := range []string{"matomo.js", "matomo.php", "piwik.js", "piwik.php", "_paq", "idsite="} {
				if strings.Contains(html, forbidden) {
					t.Fatalf("unexpected %q when analytics disabled", forbidden)
				}
			}
			dom := testkit.ParseHTML(html)
			if len(dom.FindAll(testkit.Query{Tag: "noscript"})) != 0 {
				t.Fatalf("unexpected <noscript> tracking pixel when analytics disabled")
			}
		})
	}
}

func TestMatomoSiteIDJSONEncoding(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		idTOML         string
		disableCookies bool
		wantExpr       string
		forbid         string
	}{
		{"int_gated", "7", false, `_paq.push(['setSiteId', 7]);`, ""},
		{"int_ungated", "7", true, `_paq.push(['setSiteId',  7 ]);`, ""},
		{"alpha_gated", `"site-alpha"`, false, `_paq.push(['setSiteId', "site-alpha"]);`, `setSiteId', site-alpha`},
		{"alpha_ungated", `"site-alpha"`, true, `_paq.push(['setSiteId', "site-alpha"]);`, `\"site-alpha\"`},
		{"leading_zero_gated", `"010"`, false, `_paq.push(['setSiteId', "010"]);`, `setSiteId', 010]`},
		{"leading_zero_ungated", `"010"`, true, `_paq.push(['setSiteId', "010"]);`, `setSiteId', 010]`},
		{"breakout_gated", `"1]);</script><script>x"`, false, `\u003c/script\u003e`, `</script><script>`},
		{"breakout_ungated", `"1]);</script><script>x"`, true, `\u003c/script\u003e`, `</script><script>`},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dc := "false"
			if tc.disableCookies {
				dc = "true"
			}
			cfg := "\n[params.analytics.matomo]\n  url = \"https://analytics.example.test\"\n  id = " + tc.idTOML + "\n  disable_cookies = " + dc + "\n"
			html := buildAnalyticsHTML(t, cfg)
			dom := testkit.ParseHTML(html)
			body := testkit.MustFindOne(t, dom, testkit.Query{Tag: "body"}, "analytics <body>")
			var script string
			for _, s := range body.FindAll(testkit.Query{Tag: "script"}) {
				if strings.Contains(s.Text(), "_paq") {
					script = s.Text()
				}
			}
			if !strings.Contains(script, tc.wantExpr) {
				t.Fatalf("missing %q in Matomo script:\n%s", tc.wantExpr, script)
			}
			if tc.forbid != "" && strings.Contains(script, tc.forbid) {
				t.Fatalf("forbidden %q found in Matomo script:\n%s", tc.forbid, script)
			}
		})
	}
}
