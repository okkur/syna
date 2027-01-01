package chrome

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestConsentUIRenderingAcrossTiers(t *testing.T) {
	t.Parallel()

	base := map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Home\"\n+++\nBody.\n",
	}

	// 1. Tier 0 clean static page emits ZERO consent chrome, manifest, CSS, or JS.
	pubT0 := testkit.BuildSite(t, base)
	htmlT0 := testkit.ReadPublicFile(t, pubT0, "index.html")
	testkit.AssertBalancedHTML(t, htmlT0, "tier0/index.html")
	testkit.AssertUniqueIDs(t, testkit.ParseHTML(htmlT0), "tier0/index.html")
	testkit.AssertNoBadArtifacts(t, htmlT0, "tier0/index.html")
	for _, banned := range []string{"syna-consent-banner", "syna-consent-dialog", "syna-consent-manifest", "styles/syna/consent", "scripts/syna-consent"} {
		if strings.Contains(htmlT0, banned) {
			t.Fatalf("Tier 0 page unexpectedly contained %q", banned)
		}
	}

	// 2. Tier 1 explicit notice banner (no dialog, no reject button).
	pubT1 := testkit.BuildSite(t, base, testkit.WithExtraConfig(`
[params.privacy]
  position = "top"
  background = "primary"
  privacy_policy_url = "/privacy/"
  [params.privacy.notice]
    enabled = true
    title = "Privacy notice"
    message = "Essential storage only."
    accept_text = "Understood"
`))
	htmlT1 := testkit.ReadPublicFile(t, pubT1, "index.html")
	testkit.AssertBalancedHTML(t, htmlT1, "tier1/index.html")
	domT1 := testkit.ParseHTML(htmlT1)
	testkit.AssertUniqueIDs(t, domT1, "tier1/index.html")
	testkit.AssertNoBadArtifacts(t, htmlT1, "tier1/index.html")
	testkit.AssertNoBodyNoscriptStyle(t, domT1, "tier1/index.html")
	bannerT1 := testkit.MustFindOne(t, domT1, testkit.Query{Tag: "aside", ID: "syna-consent-banner"}, "tier1 banner")
	if bannerT1.Attr("data-tier") != "1" || !bannerT1.HasClass("syna-consent-banner--top") || !bannerT1.HasClass("bg-primary") {
		t.Fatalf("unexpected tier1 banner attrs: %+v", bannerT1.Attrs)
	}
	if !strings.Contains(bannerT1.Text(), "Essential storage only.") || !strings.Contains(bannerT1.Text(), "Understood") {
		t.Fatalf("tier1 banner missing custom copy: %q", bannerT1.Text())
	}
	if domT1.FindOne(testkit.Query{Tag: "dialog", ID: "syna-consent-dialog"}) != nil {
		t.Fatal("tier1 notice must not render preferences <dialog>")
	}
	if !strings.Contains(htmlT1, "/styles/syna/consent") || !strings.Contains(htmlT1, "scripts/syna-consent") {
		t.Fatal("tier1 must load conditional consent.css and syna-consent.js")
	}

	// 3. Tier 2 full opt-in UI with GA + [[params.privacy.necessary]].
	pubT2 := testkit.BuildSite(t, base, testkit.WithExtraConfig(`
[services.googleAnalytics]
  id = "G-UI001"

[params.privacy]
  background = "dark"
  privacy_policy_url = "/privacy/"
  [[params.privacy.necessary]]
    id = "prefs"
    label = "UI Preferences"
    description = "Remembers local settings."
`))
	htmlT2 := testkit.ReadPublicFile(t, pubT2, "index.html")
	testkit.AssertBalancedHTML(t, htmlT2, "tier2/index.html")
	domT2 := testkit.ParseHTML(htmlT2)
	testkit.AssertUniqueIDs(t, domT2, "tier2/index.html")
	testkit.AssertNoBadArtifacts(t, htmlT2, "tier2/index.html")
	bannerT2 := testkit.MustFindOne(t, domT2, testkit.Query{Tag: "aside", ID: "syna-consent-banner"}, "tier2 banner")
	if bannerT2.Attr("data-tier") != "2" {
		t.Fatalf("expected data-tier=2, got %+v", bannerT2.Attrs)
	}
	rejectBtn := testkit.MustFindOne(t, bannerT2, testkit.Query{Tag: "button", Attrs: map[string]string{"data-consent-reject": ""}}, "reject btn")
	acceptBtn := testkit.MustFindOne(t, bannerT2, testkit.Query{Tag: "button", Attrs: map[string]string{"data-consent-accept": ""}}, "accept btn")
	if rejectBtn.Attr("class") != acceptBtn.Attr("class") {
		t.Fatalf("reject and accept buttons should share equal-prominence classes: reject=%q accept=%q", rejectBtn.Attr("class"), acceptBtn.Attr("class"))
	}
	testkit.MustFindOne(t, bannerT2, testkit.Query{Tag: "button", Attrs: map[string]string{"data-consent-open": ""}}, "customize btn")
	dialog := testkit.MustFindOne(t, domT2, testkit.Query{Tag: "dialog", ID: "syna-consent-dialog"}, "tier2 dialog")
	testkit.MustFindOne(t, dialog, testkit.Query{Tag: "input", ID: "syna-consent-cat-necessary"}, "necessary switch")
	testkit.MustFindOne(t, dialog, testkit.Query{Tag: "input", ID: "syna-consent-cat-analytics"}, "analytics switch")
	if dialog.FindOne(testkit.Query{Tag: "input", ID: "syna-consent-cat-external"}) != nil {
		t.Fatal("tier2 dialog should omit external section when no external services exist on page")
	}
	testkit.MustFindOne(t, domT2, testkit.Query{Tag: "button", ID: "syna-consent-revoke"}, "revoke btn")

	manifestEl := testkit.MustFindOne(t, domT2, testkit.Query{Tag: "script", ID: "syna-consent-manifest"}, "manifest JSON")
	var manifest map[string]any
	if err := json.Unmarshal([]byte(manifestEl.Text()), &manifest); err != nil {
		t.Fatalf("invalid #syna-consent-manifest JSON: %v\nraw: %s", err, manifestEl.Text())
	}
	if manifest["tier"] != float64(2) || manifest["storageKey"] != "syna-consent" {
		t.Fatalf("unexpected manifest JSON: %+v", manifest)
	}

	// 4. Tier 0 with inline external embed: no banner, but renders dialog + revoke + assets.
	pubInline := testkit.BuildSite(t, map[string]string{
		"content/_index.md":       "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/embed.md": "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/abc\"\n+++\n",
	})
	htmlInline := testkit.ReadPublicFile(t, pubInline, "index.html")
	domInline := testkit.ParseHTML(htmlInline)
	testkit.AssertUniqueIDs(t, domInline, "inline/index.html")
	if domInline.FindOne(testkit.Query{Tag: "aside", ID: "syna-consent-banner"}) != nil {
		t.Fatal("inline-only page must NOT show global consent banner")
	}
	testkit.MustFindOne(t, domInline, testkit.Query{Tag: "dialog", ID: "syna-consent-dialog"}, "inline dialog")
	if !strings.Contains(htmlInline, "/styles/syna/consent") || !strings.Contains(htmlInline, "scripts/syna-consent") {
		t.Fatal("inline-only page must load consent.css and syna-consent.js")
	}

	// 5. Clean page on a multi-page site with an off-page gated embed: no banner, but emits dialog, revoke, manifest, CSS, and JS.
	pubMulti := testkit.BuildSite(t, map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Home\"\n+++\nClean.\n",
		"content/videos/index.md":   "+++\ntitle = \"Videos\"\n+++\n",
		"content/videos/embed.md":   "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/abc\"\n+++\n",
		"content/notice/index.md":   "+++\ntitle = \"Notice\"\n[privacy]\n  notice = true\n+++\n",
		"content/notice/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nNotice body.\n",
	})
	htmlMultiHome := testkit.ReadPublicFile(t, pubMulti, "index.html")
	domMultiHome := testkit.ParseHTML(htmlMultiHome)
	testkit.AssertBalancedHTML(t, htmlMultiHome, "multi/index.html")
	testkit.AssertUniqueIDs(t, domMultiHome, "multi/index.html")
	if domMultiHome.FindOne(testkit.Query{Tag: "aside", ID: "syna-consent-banner"}) != nil {
		t.Fatal("clean page with only off-page inline facades must NOT render upfront banner")
	}
	multiDialog := testkit.MustFindOne(t, domMultiHome, testkit.Query{Tag: "dialog", ID: "syna-consent-dialog"}, "multi home dialog")
	testkit.MustFindOne(t, multiDialog, testkit.Query{Tag: "input", ID: "syna-consent-svc-youtube"}, "youtube toggle on clean home")
	testkit.MustFindOne(t, domMultiHome, testkit.Query{Tag: "button", ID: "syna-consent-revoke"}, "revoke btn on clean home")
	multiManifestEl := testkit.MustFindOne(t, domMultiHome, testkit.Query{Tag: "script", ID: "syna-consent-manifest"}, "multi manifest JSON")
	var multiManifest map[string]any
	if err := json.Unmarshal([]byte(multiManifestEl.Text()), &multiManifest); err != nil {
		t.Fatalf("invalid multi manifest JSON: %v", err)
	}
	if pgs, ok := multiManifest["pageGlobalServices"].([]any); !ok || len(pgs) != 0 {
		t.Fatalf("expected empty pageGlobalServices on clean home, got %#v", multiManifest["pageGlobalServices"])
	}
	if !strings.Contains(htmlMultiHome, "/styles/syna/consent") || !strings.Contains(htmlMultiHome, "scripts/syna-consent") {
		t.Fatal("clean home on site with gated services must load consent.css and syna-consent.js")
	}
	domMultiNotice := testkit.ParseHTML(testkit.ReadPublicFile(t, pubMulti, "notice/index.html"))
	noticeBanner := testkit.MustFindOne(t, domMultiNotice, testkit.Query{Tag: "aside", ID: "syna-consent-banner"}, "per-page tier1 banner")
	if noticeBanner.Attr("data-tier") != "1" {
		t.Fatalf("expected per-page notice data-tier=1, got %q", noticeBanner.Attr("data-tier"))
	}

	// 6. provider = "custom", provider = "off", and disable_js = true emit ZERO built-in consent UI.
	for name, cfg := range map[string]string{
		"custom":     "\n[services.googleAnalytics]\n  id = \"G-1\"\n[params.privacy]\n  provider = \"custom\"\n",
		"off":        "\n[services.googleAnalytics]\n  id = \"G-1\"\n[params.privacy]\n  provider = \"off\"\n",
		"disable_js": "\n[services.googleAnalytics]\n  id = \"G-1\"\n[params]\n  disable_js = true\n",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pub := testkit.BuildSite(t, base, testkit.WithExtraConfig(cfg))
			h := testkit.ReadPublicFile(t, pub, "index.html")
			for _, banned := range []string{"syna-consent-banner", "syna-consent-dialog", "syna-consent-manifest", "styles/syna/consent", "scripts/syna-consent"} {
				if strings.Contains(h, banned) {
					t.Fatalf("%s unexpectedly contained %q", name, banned)
				}
			}
		})
	}
}
