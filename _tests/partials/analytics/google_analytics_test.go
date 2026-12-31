package analytics

import (
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestGoogleAnalyticsGatedByDefault(t *testing.T) {
	t.Parallel()

	cfg := "\n[services.googleAnalytics]\n  ID = \"G-TEST12345\"\n"
	html := buildAnalyticsHTML(t, cfg)
	dom := testkit.ParseHTML(html)

	banner := testkit.MustFindOne(t, dom, testkit.Query{ID: "syna-consent-banner"}, "#syna-consent-banner")
	if banner.Attr("data-tier") != "2" {
		t.Fatalf("expected Tier 2 banner for GA, got data-tier=%q", banner.Attr("data-tier"))
	}

	var extScript, initScript *testkit.HTMLNode
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if s.HasAttr("src") && strings.Contains(s.Attr("src"), "googletagmanager.com") {
			t.Fatalf("GA script must not have live src when gated: %+v", s.Attrs)
		}
		if s.Attr("data-consent-name") == "google-analytics" {
			extScript = s
		}
		if s.Attr("data-consent-name") == "google-analytics-init" {
			initScript = s
		}
	}
	if extScript == nil || initScript == nil {
		t.Fatalf("expected both google-analytics and google-analytics-init gated scripts (ext=%v init=%v)", extScript != nil, initScript != nil)
	}
	if extScript.Attr("type") != "text/plain" || extScript.Attr("data-consent-category") != "analytics" || extScript.Attr("data-consent-service") != "google-analytics" {
		t.Fatalf("unexpected ext GA attrs: %+v", extScript.Attrs)
	}
	if !strings.Contains(extScript.Attr("data-consent-src"), "https://www.googletagmanager.com/gtag/js?id=G-TEST12345") {
		t.Fatalf("unexpected GA data-consent-src: %q", extScript.Attr("data-consent-src"))
	}
	if extScript.Attr("data-consent-async") != "true" {
		t.Fatalf("expected data-consent-async=\"true\" on GA external script, got %+v", extScript.Attrs)
	}
	if initScript.Attr("type") != "text/plain" || initScript.Attr("data-consent-category") != "analytics" || initScript.Attr("data-consent-service") != "google-analytics" {
		t.Fatalf("unexpected init GA attrs: %+v", initScript.Attrs)
	}
	if !strings.Contains(initScript.Text(), `gtag('config',"G-TEST12345")`) {
		t.Fatalf("expected gtag config call in GA init script, got %q", initScript.Text())
	}
}

func TestGoogleAnalyticsRespectDoNotTrackAndDisable(t *testing.T) {
	t.Parallel()

	dntCfg := "\n[services.googleAnalytics]\n  ID = \"G-DNT999\"\n" +
		"\n[privacy.googleAnalytics]\n  respectDoNotTrack = true\n"
	html := buildAnalyticsHTML(t, dntCfg)
	dom := testkit.ParseHTML(html)
	foundDNT := false
	for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
		if s.Attr("data-consent-name") == "google-analytics-init" {
			if strings.Contains(s.Text(), "doNotTrack") && strings.Contains(s.Text(), `gtag('config',"G-DNT999")`) {
				foundDNT = true
			}
		}
	}
	if !foundDNT {
		t.Fatal("expected DNT guard inside gated GA init script")
	}

	disabledCfg := "\n[services.googleAnalytics]\n  ID = \"G-OFF999\"\n" +
		"\n[privacy.googleAnalytics]\n  disable = true\n"
	disabledHTML := buildAnalyticsHTML(t, disabledCfg)
	if strings.Contains(disabledHTML, "G-OFF999") || strings.Contains(disabledHTML, "googletagmanager.com") {
		t.Fatal("disabled Google Analytics must emit nothing")
	}
	disabledDOM := testkit.ParseHTML(disabledHTML)
	if disabledDOM.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil {
		t.Fatal("disabled Google Analytics must not trigger consent banner")
	}

	for _, tc := range []struct {
		name string
		cfg  string
	}{
		{"empty_id", "\n[services.googleAnalytics]\n  id = \"\"\n"},
		{"absent_config", ""},
		{"disable_js_true", "\n[params]\n  disable_js = true\n[services.googleAnalytics]\n  id = \"G-SYNATEST01\"\n"},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			docHTML := buildAnalyticsHTML(t, tc.cfg)
			dom := testkit.ParseHTML(docHTML)
			for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
				if strings.Contains(s.Attr("src"), "googletagmanager.com") ||
					strings.Contains(s.Attr("data-consent-src"), "googletagmanager.com") ||
					strings.Contains(s.Text(), "googletagmanager.com") ||
					strings.Contains(s.Text(), "gtag(") ||
					strings.Contains(s.Text(), "dataLayer") {
					t.Fatalf("%s unexpectedly emitted GA script: attrs=%v text=%q", tc.name, s.Attrs, s.Text())
				}
			}
		})
	}
}

func TestGoogleAnalyticsOptOutAndCustomCMP(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		extra string
	}{
		{"provider_off", "\n[params.privacy]\n  provider = \"off\"\n"},
		{"auto_gate_off", "\n[params.privacy]\n  auto_gate = \"off\"\n"},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := "\n[services.googleAnalytics]\n  ID = \"G-UNGATED\"\n" + tc.extra
			html := buildAnalyticsHTML(t, cfg)
			dom := testkit.ParseHTML(html)
			if dom.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil {
				t.Fatalf("%s: expected no consent banner", tc.name)
			}
			foundLive := false
			for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
				if strings.Contains(s.Attr("src"), "googletagmanager.com/gtag/js?id=G-UNGATED") {
					foundLive = true
				}
			}
			if !foundLive {
				t.Fatalf("%s: expected ungated gtag script src", tc.name)
			}
		})
	}

	t.Run("provider_custom_usercentrics", func(t *testing.T) {
		t.Parallel()
		cfg := "\n[services.googleAnalytics]\n  ID = \"G-UC123\"\n" +
			"\n[params.privacy]\n  provider = \"custom\"\n" +
			"\n[params.privacy.external]\n" +
			"  script_type = \"text/plain\"\n" +
			"  script_attr = \"data-usercentrics\"\n" +
			"  value_mode = \"service\"\n" +
			"  [params.privacy.external.value_map]\n" +
			"    google-analytics = \"Google Analytics\"\n"
		html := buildAnalyticsHTML(t, cfg)
		dom := testkit.ParseHTML(html)
		if dom.FindOne(testkit.Query{ID: "syna-consent-banner"}) != nil {
			t.Fatal("custom CMP provider must not emit built-in consent banner")
		}
		matched := 0
		for _, s := range dom.FindAll(testkit.Query{Tag: "script"}) {
			if s.Attr("data-usercentrics") == "Google Analytics" && s.Attr("type") == "text/plain" {
				matched++
			}
		}
		if matched != 2 {
			t.Fatalf("expected 2 GA scripts with data-usercentrics=\"Google Analytics\", got %d", matched)
		}
	})
}
