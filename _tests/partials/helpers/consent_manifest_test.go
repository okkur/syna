package helpers

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

type manifestSvc struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Scope       string `json:"scope"`
	Label       string `json:"label"`
	Provider    string `json:"provider"`
	Description string `json:"description"`
}

type manifestPayload struct {
	Provider         string            `json:"provider"`
	AutoGate         string            `json:"auto_gate"`
	AutoEnabled      bool              `json:"auto_enabled"`
	PolicyVersion    int               `json:"policy_version"`
	StorageKey       string            `json:"storage_key"`
	Position         string            `json:"position"`
	Background       string            `json:"background"`
	RevokeButton     bool              `json:"revoke_button"`
	RevokePosition   string            `json:"revoke_position"`
	PrivacyPolicyURL string            `json:"privacy_policy_url"`
	Notice           map[string]any    `json:"notice"`
	Necessary        []map[string]any  `json:"necessary"`
	External         map[string]any    `json:"external"`
	GlobalServices      []manifestSvc     `json:"global_services"`
	InlineServices      []manifestSvc     `json:"inline_services"`
	SiteGlobalServices  []manifestSvc     `json:"site_global_services"`
	SiteInlineServices  []manifestSvc     `json:"site_inline_services"`
	AllServices         []manifestSvc     `json:"all_services"`
	SelfHostMedia       bool              `json:"self_host_media"`
	HasEnforcedPreviews bool              `json:"has_enforced_previews"`
	HasFacades          bool              `json:"has_facades"`
	HasSiteServices     bool              `json:"has_site_services"`
	Tier                int               `json:"tier"`
	Hash                string            `json:"hash"`
	NeedsAssets         bool              `json:"needs_assets"`
}

const manifestDumpBaseof = `{{- block "main" . -}}{{- end -}}{{ partial "helpers/consent-manifest.html" (dict "root" .) | jsonify }}`

func dumpManifest(t *testing.T, files map[string]string, pagePath, extraCfg string) manifestPayload {
	t.Helper()
	site := map[string]string{
		"layouts/_default/baseof.html": manifestDumpBaseof,
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
	}
	for k, v := range files {
		site[k] = v
	}
	pub := testkit.BuildSite(t, site, testkit.WithExtraConfig(extraCfg))
	raw := strings.TrimSpace(testkit.ReadPublicFile(t, pub, pagePath))
	testkit.AssertNoBadArtifacts(t, raw, pagePath)
	var m manifestPayload
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		t.Fatalf("unmarshal manifest for %s: %v\nraw:\n%s", pagePath, err, raw)
	}
	return m
}

func svcIDs(list []manifestSvc) string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		out = append(out, s.ID+":"+s.Category)
	}
	return strings.Join(out, ",")
}

func findSvc(list []manifestSvc, id string) (manifestSvc, bool) {
	for _, s := range list {
		if s.ID == id {
			return s, true
		}
	}
	return manifestSvc{}, false
}

var reHex8 = regexp.MustCompile(`^[0-9a-f]{8}$`)

func TestConsentManifestTier0CleanStaticAndNecessaryOnly(t *testing.T) {
	t.Parallel()

	extra := `
[params.analytics.matomo]
  url = "https://analytics.example.test"
  id = 1

[[params.privacy.necessary]]
  id = "prefs"
  label = "UI Preferences"
  description = "Local preference storage."

[params.privacy.services.youtube]
  label = "YouTube Video"
  description = "Video player override should not trigger Tier 2 on clean pages."
`
	m := dumpManifest(t, map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"Clean\"\n+++\nHello\n",
		"content/_index/cfg.md":     "+++\nfragment = \"config\"\nweight = 1\n[[config]]\n  type = \"css\"\n  resource = \"local.css\"\n[[config]]\n  type = \"js\"\n  resource = \"scripts/local.js\"\n+++\n",
		"content/_index/embed.md":   "+++\nfragment = \"embed\"\nweight = 20\nmedia_source = \"/embeds/local.html\"\n+++\n",
		"content/_index/events.md":  "+++\nfragment = \"events\"\nweight = 30\nrepo = \"okkur/syna\"\nlive = false\n+++\n",
		"content/_index/hidden.md":  "+++\nfragment = \"embed\"\nweight = 40\nhide = true\nmedia_source = \"https://www.youtube.com/embed/abc\"\n+++\n",
		"content/_index/dis.md":     "+++\nfragment = \"embed\"\nweight = 50\ndisabled = true\nmedia_source = \"https://vimeo.com/123\"\n+++\n",
		"content/_index/orphan.md":  "+++\nfragment = \"embed\"\nweight = 60\nslot = \"missing/slot\"\nmedia_source = \"https://vimeo.com/456\"\n+++\n",
	}, "index.html", extra)

	if m.Tier != 0 || m.HasFacades || m.NeedsAssets {
		t.Fatalf("expected clean Tier 0 page with no facades/assets, got tier=%d facades=%v needsAssets=%v global=%s inline=%s",
			m.Tier, m.HasFacades, m.NeedsAssets, svcIDs(m.GlobalServices), svcIDs(m.InlineServices))
	}
	if len(m.Necessary) != 1 || m.Necessary[0]["id"] != "prefs" {
		t.Fatalf("expected necessary entry preserved without raising tier, got %+v", m.Necessary)
	}
	if !reHex8.MatchString(m.Hash) {
		t.Fatalf("expected 8-char hex hash, got %q", m.Hash)
	}
}

func TestConsentManifestTier1NoticeAndTier2Precedence(t *testing.T) {
	t.Parallel()

	mBool := dumpManifest(t, map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
	}, "index.html", "\n[params.privacy]\n  notice = true\n")
	if mBool.Tier != 1 || !mBool.NeedsAssets || mBool.Notice["enabled"] != true {
		t.Fatalf("expected Tier 1 with notice=true, got tier=%d needsAssets=%v notice=%+v", mBool.Tier, mBool.NeedsAssets, mBool.Notice)
	}

	mMap := dumpManifest(t, map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
	}, "index.html", `
[params.privacy.notice]
  enabled = true
  title = "Notice Title"
  message = "Essential only."
  accept_text = "Got it"
`)
	if mMap.Tier != 1 || mMap.Notice["title"] != "Notice Title" || mMap.Notice["accept_text"] != "Got it" {
		t.Fatalf("unexpected Tier 1 custom notice: %+v", mMap.Notice)
	}

	mTier2 := dumpManifest(t, map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
	}, "index.html", `
[services.googleAnalytics]
  id = "G-TEST1234"
[params.privacy]
  notice = true
`)
	if mTier2.Tier != 2 || svcIDs(mTier2.GlobalServices) != "google-analytics:analytics" {
		t.Fatalf("expected Tier 2 to override Tier 1 when GA is active, got tier=%d global=%s", mTier2.Tier, svcIDs(mTier2.GlobalServices))
	}
}

func TestConsentManifestTier2AnalyticsConfigAndCustomServices(t *testing.T) {
	t.Parallel()

	extra := `
[services.googleAnalytics]
  id = "G-TEST99"

[params.analytics.matomo]
  url = "https://matomo.example.org"
  id = 4
  disable_cookies = false

[params.privacy.services.my-chat]
  category = "external"
  label = "Support Chat"
  provider = "Example Inc."
  description = "Live support widget."
`
	m := dumpManifest(t, map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
		"content/_index/cfg.md": `+++
fragment = "config"
weight = 1

[[config]]
  type = "js"
  resource = "https://plausible.io/js/script.js"

[[config]]
  type = "css"
  resource = "https://fonts.googleapis.com/css2?family=Inter"

[[config]]
  type = "js"
  resource = "https://cdn.example-chat.com/widget.js"
  consent = { category = "external", service = "example-chat", label = "Example Chat" }

[[config]]
  type = "js"
  resource = "https://cmp.example.org/loader.js"
  consent = false
+++
`,
	}, "index.html", extra)

	want := "example-chat:external,google-analytics:analytics,google-fonts:external,matomo:analytics,my-chat:external,plausible:analytics"
	if m.Tier != 2 || svcIDs(m.GlobalServices) != want {
		t.Fatalf("unexpected global services:\n got: %s\nwant: %s\ntier=%d", svcIDs(m.GlobalServices), want, m.Tier)
	}
	if ex, ok := findSvc(m.GlobalServices, "example-chat"); !ok || ex.Label != "Example Chat" {
		t.Fatalf("expected example-chat with custom label, got %+v ok=%v", ex, ok)
	}
	if _, ok := findSvc(m.GlobalServices, "cmp-example-org"); ok {
		t.Fatal("consent = false config resource must not appear in manifest")
	}

	// Also verify cookieless Matomo with explicit require_consent = true.
	mCookielessReq := dumpManifest(t, map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
	}, "index.html", `
[params.analytics.matomo]
  url = "https://stats.example.org"
  id = 2
  disable_cookies = true
  require_consent = true
`)
	if mCookielessReq.Tier != 2 || svcIDs(mCookielessReq.GlobalServices) != "matomo:analytics" {
		t.Fatalf("expected cookieless Matomo with require_consent=true to be Tier 2, got tier=%d global=%s", mCookielessReq.Tier, svcIDs(mCookielessReq.GlobalServices))
	}
}

func TestConsentManifestInlineFacadesAndOverrides(t *testing.T) {
	t.Parallel()

	extra := `
[params.privacy.services.youtube]
  label = "YouTube Video Embed"
  description = "Loads video from YouTube."
`
	m := dumpManifest(t, map[string]string{
		"content/_index/index.md":    "+++\nheadless = true\n+++\n",
		"content/_index/yt.md":       "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube-nocookie.com/embed/abc\"\n+++\n",
		"content/_index/cal.md":      "+++\nfragment = \"embed\"\nweight = 15\nmedia = \"<div class='cal'></div>\"\n[consent]\n  provider = \"Calendly\"\n+++\n",
		"content/_index/skip_emb.md": "+++\nfragment = \"embed\"\nweight = 18\nmedia_source = \"https://vimeo.com/123\"\nconsent = false\n+++\n",
		"content/_index/stripe.md":   "+++\nfragment = \"stripe\"\nweight = 20\npublishable_key = \"pk_test_123\"\nbuy_button_id = \"buy_btn_123\"\n+++\n",
		"content/_index/contact.md":  "+++\nfragment = \"contact\"\nweight = 30\n[recaptcha]\n  sitekey = \"sitekey123\"\n+++\n",
		"content/_index/netlify.md":  "+++\nfragment = \"contact\"\nweight = 35\nnetlify = true\n[recaptcha]\n  sitekey = \"ignored\"\n+++\n",
		"content/_index/ev_gh.md":    "+++\nfragment = \"events\"\nweight = 40\nbackend = \"github\"\nrepo = \"okkur/syna\"\n+++\n",
		"content/_index/ev_gl.md":    "+++\nfragment = \"events\"\nweight = 42\nbackend = \"gitlab\"\nuser = \"alice\"\n+++\n",
		"content/_index/ev_cb.md":    "+++\nfragment = \"events\"\nweight = 44\nbackend = \"codeberg\"\nuser = \"bob\"\n+++\n",
		"content/_index/ev_off.md":   "+++\nfragment = \"events\"\nweight = 46\nbackend = \"github\"\nrepo = \"okkur/syna\"\nlive = false\n+++\n",
		"content/_index/ev_same.md":  "+++\nfragment = \"events\"\nweight = 48\nbackend = \"github\"\nrepo = \"okkur/syna\"\napi_url = \"https://example.org/api\"\n+++\n",
	}, "index.html", extra)

	if m.Tier != 0 || !m.HasFacades || !m.NeedsAssets {
		t.Fatalf("expected inline-only page to remain Tier 0 with has_facades=true and needs_assets=true, got tier=%d facades=%v assets=%v",
			m.Tier, m.HasFacades, m.NeedsAssets)
	}
	want := "calendly:external,codeberg:external,github:external,gitlab:external,recaptcha:external,stripe:external,youtube:external"
	if svcIDs(m.InlineServices) != want {
		t.Fatalf("unexpected inline services:\n got: %s\nwant: %s", svcIDs(m.InlineServices), want)
	}
	yt, ok := findSvc(m.InlineServices, "youtube")
	if !ok || yt.Label != "YouTube Video Embed" || yt.Description != "Loads video from YouTube." {
		t.Fatalf("expected youtube metadata override applied, got %+v ok=%v", yt, ok)
	}
	if _, ok := findSvc(m.InlineServices, "vimeo"); ok {
		t.Fatal("consent = false embed must not appear in inline_services")
	}
}

func TestConsentManifestHashDeterminismAndModes(t *testing.T) {
	t.Parallel()

	base := map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
	}
	gaCfg := "\n[services.googleAnalytics]\n  id = \"G-HASH1\"\n"
	m1 := dumpManifest(t, base, "index.html", gaCfg)
	m2 := dumpManifest(t, base, "index.html", gaCfg)
	if m1.Hash != m2.Hash || !reHex8.MatchString(m1.Hash) {
		t.Fatalf("expected deterministic 8-char hash, got %q vs %q", m1.Hash, m2.Hash)
	}

	// Inline facade must NOT change global hash.
	withInline := map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
		"content/_index/embed.md":   "+++\nfragment = \"embed\"\nweight = 20\nmedia_source = \"https://www.youtube.com/embed/xyz\"\n+++\n",
	}
	mInline := dumpManifest(t, withInline, "index.html", gaCfg)
	if mInline.Hash != m1.Hash {
		t.Fatalf("inline facade must not alter global hash: base=%q inline=%q", m1.Hash, mInline.Hash)
	}

	// Bumping policy_version MUST change hash.
	mBump := dumpManifest(t, base, "index.html", gaCfg+"\n[params.privacy]\n  policy_version = 2\n")
	if mBump.Hash == m1.Hash {
		t.Fatalf("expected policy_version bump to change hash (both %q)", m1.Hash)
	}

	// Adding a global service MUST change hash.
	mAdd := dumpManifest(t, base, "index.html", gaCfg+"\n[params.analytics.matomo]\n  url = \"https://m.example.org\"\n  id = 1\n  disable_cookies = false\n")
	if mAdd.Hash == m1.Hash {
		t.Fatalf("expected new global service to change hash (both %q)", m1.Hash)
	}

	// provider = "off" disables gating & assets completely.
	mOff := dumpManifest(t, withInline, "index.html", gaCfg+"\n[params.privacy]\n  provider = \"off\"\n")
	if mOff.Provider != "off" || mOff.Tier != 0 || mOff.HasFacades || mOff.NeedsAssets || mOff.Hash != "" {
		t.Fatalf("unexpected provider=off manifest: %+v", mOff)
	}

	// auto_gate = "off" disables auto-gating.
	mNoAuto := dumpManifest(t, withInline, "index.html", gaCfg+"\n[params.privacy]\n  auto_gate = \"off\"\n")
	if mNoAuto.Tier != 0 || mNoAuto.HasFacades || mNoAuto.NeedsAssets {
		t.Fatalf("unexpected auto_gate=off manifest: tier=%d facades=%v assets=%v", mNoAuto.Tier, mNoAuto.HasFacades, mNoAuto.NeedsAssets)
	}

	// disable_js = true suppresses JS services and consent assets, while keeping non-JS external embeds gated.
	mNoJS := dumpManifest(t, withInline, "index.html", gaCfg+"\n[params]\n  disable_js = true\n")
	if mNoJS.Tier != 0 || len(mNoJS.GlobalServices) != 0 || !mNoJS.HasFacades || mNoJS.NeedsAssets {
		t.Fatalf("unexpected disable_js=true manifest: tier=%d global=%s facades=%v assets=%v", mNoJS.Tier, svcIDs(mNoJS.GlobalServices), mNoJS.HasFacades, mNoJS.NeedsAssets)
	}

	// Fuzz / malformed [params.privacy] types must build safely without crashing.
	mFuzz := dumpManifest(t, base, "index.html", `
[params.privacy]
  provider = 123
  auto_gate = ["bad"]
  policy_version = "abc"
  storage_key = true
  position = "diagonal"
  background = "not-a-color"
  revoke_button = "maybe"
  revoke_position = 9
  notice = "invalid"
  necessary = ["bad"]
  [params.privacy.external]
    script_attr = "bad attr!"
    src_attr = "href"
    value_mode = 99
    value_map = ["not-map"]
`)
	if mFuzz.Provider != "builtin" || mFuzz.AutoGate != "auto" || mFuzz.PolicyVersion != 1 || mFuzz.StorageKey != "syna-consent" {
		t.Fatalf("expected malformed privacy config to fall back safely, got %+v", mFuzz)
	}
	if mFuzz.External["script_attr"] != "" || mFuzz.External["src_attr"] != "src" || mFuzz.External["value_mode"] != "service" {
		t.Fatalf("expected malformed external config sanitized, got %+v", mFuzz.External)
	}
}

func TestConsentManifestSelfHostMediaAndEnforcedPreviews(t *testing.T) {
	t.Parallel()

	base := map[string]string{
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
	}

	// Default self_host_media is true.
	mDef := dumpManifest(t, base, "index.html", "")
	if !mDef.SelfHostMedia || mDef.HasEnforcedPreviews || mDef.NeedsAssets {
		t.Fatalf("expected default self_host_media=true, has_enforced_previews=false, needs_assets=false; got %+v", mDef)
	}

	// Explicit self_host_media = false.
	mOff := dumpManifest(t, base, "index.html", "\n[params.privacy]\n  self_host_media = false\n")
	if mOff.SelfHostMedia {
		t.Fatalf("expected self_host_media=false, got %+v", mOff)
	}

	// Non-bool self_host_media falls back safely to true.
	mBad := dumpManifest(t, base, "index.html", "\n[params.privacy]\n  self_host_media = \"no\"\n")
	if !mBad.SelfHostMedia {
		t.Fatalf("expected malformed self_host_media to fall back to true, got %+v", mBad)
	}

	// Same-origin embed with preview.enforce = true sets has_enforced_previews & needs_assets even with provider = "off".
	enforcedSameOrigin := map[string]string{
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/embed.md": "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"/local-embed/\"\n[consent.preview]\n  enforce = true\n+++\n",
	}
	mEnfOff := dumpManifest(t, enforcedSameOrigin, "index.html", "\n[params.privacy]\n  provider = \"off\"\n")
	if !mEnfOff.HasEnforcedPreviews || !mEnfOff.NeedsAssets || mEnfOff.Tier != 0 || mEnfOff.HasFacades {
		t.Fatalf("expected provider=off with enforced preview to set has_enforced_previews=true and needs_assets=true while staying Tier 0 without facades, got %+v", mEnfOff)
	}

	// disable_js = true suppresses assets even with preview.enforce = true.
	mEnfNoJS := dumpManifest(t, enforcedSameOrigin, "index.html", "\n[params]\n  disable_js = true\n")
	if !mEnfNoJS.HasEnforcedPreviews || mEnfNoJS.NeedsAssets {
		t.Fatalf("expected disable_js=true to keep needs_assets=false even with enforced preview, got %+v", mEnfNoJS)
	}
}

func TestConsentManifestMultiURLAndUnquotedAttrs(t *testing.T) {
	t.Parallel()

	m := dumpManifest(t, map[string]string{
		"content/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/cfg.md": "+++\nfragment = \"config\"\nweight = 1\n" +
			"[[config]]\n  type = \"js\"\n  html = '<script src=\"https://example.test/local.js\"></script><script src=\"https://plausible.io/js/script.js\"></script><script src=https://www.googletagmanager.com/gtag/js?id=G-1></script>'\n" +
			"+++\n",
		"content/_index/emb.md": "+++\nfragment = \"embed\"\nweight = 10\n" +
			"media = '<img src=\"/poster.png\" alt=\"\"><iframe src=\"https://www.youtube-nocookie.com/embed/abc\"></iframe>'\n" +
			"+++\n",
		"content/_index/emb_unq.md": "+++\nfragment = \"embed\"\nweight = 20\n" +
			"media = '<iframe src=https://player.vimeo.com/video/123></iframe>'\n" +
			"+++\n",
	}, "index.html", "")

	if got := svcIDs(m.GlobalServices); got != "google-analytics:analytics,plausible:analytics" {
		t.Fatalf("expected both multi-URL external global services registered, got %q", got)
	}
	if got := svcIDs(m.InlineServices); got != "vimeo:external,youtube:external" {
		t.Fatalf("expected youtube and unquoted vimeo inline services registered, got %q", got)
	}
}

func TestConsentManifestSiteWideAggregationAndPerPageBannerScope(t *testing.T) {
	t.Parallel()

	extra := `
[params.privacy.services.calendly]
  category = "external"
  label = "Book a Call"
  description = "Scheduling widget."
`
	files := map[string]string{
		"content/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":   "+++\nheadless = true\n+++\n",
		"content/_index/content.md": "+++\nfragment = \"content\"\nweight = 10\n+++\nClean home.\n",
		"content/videos/index.md":   "+++\ntitle = \"Videos\"\n+++\n",
		"content/videos/yt.md":      "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/abc\"\n+++\n",
		"content/videos/cal.md":     "+++\nfragment = \"embed\"\nweight = 20\nmedia = \"<div>cal</div>\"\n[consent]\n  service = \"calendly\"\n  provider = \"Calendly\"\n+++\n",
		"content/videos/hid.md":     "+++\nfragment = \"embed\"\nweight = 30\nhide = true\nmedia_source = \"https://vimeo.com/999\"\n+++\n",
		"content/videos/dis.md":     "+++\nfragment = \"embed\"\nweight = 40\ndisabled = true\nmedia_source = \"https://open.spotify.com/track/1\"\n+++\n",
		"content/videos/orph.md":    "+++\nfragment = \"embed\"\nweight = 50\nslot = \"missing/slot\"\nmedia_source = \"https://codepen.io/pen/1\"\n+++\n",
		"content/shop/index.md":     "+++\ntitle = \"Shop\"\n+++\n",
		"content/shop/stripe.md":    "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n",
		"content/special/index.md":  "+++\ntitle = \"Special\"\n+++\n",
		"content/special/cfg.md":    "+++\nfragment = \"config\"\nweight = 1\n[[config]]\n  type = \"js\"\n  consent = { category = \"analytics\", service = \"page-analytics\", label = \"Page Analytics\", provider = \"LocalStats\" }\n  html = '<script>window.__pa=1;</script>'\n+++\n",
		"content/notice/index.md":   "+++\ntitle = \"Notice\"\n[privacy.notice]\n  enabled = true\n  title = \"Page Notice\"\n  message = \"Only here.\"\n  accept_text = \"OK\"\n+++\n",
		"content/notice/body.md":    "+++\nfragment = \"content\"\nweight = 10\n+++\nHi\n",
		"content/nojs/index.md":     "+++\ntitle = \"NoJS\"\ndisable_js = true\n+++\n",
		"content/nojs/body.md":      "+++\nfragment = \"content\"\nweight = 10\n+++\nStatic\n",
	}

	site := map[string]string{
		"layouts/_default/baseof.html": manifestDumpBaseof,
	}
	for k, v := range files {
		site[k] = v
	}
	pub := testkit.BuildSite(t, site, testkit.WithExtraConfig(extra))

	read := func(p string) manifestPayload {
		t.Helper()
		raw := strings.TrimSpace(testkit.ReadPublicFile(t, pub, p))
		testkit.AssertNoBadArtifacts(t, raw, p)
		var m manifestPayload
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("unmarshal %s: %v\nraw:\n%s", p, err, raw)
		}
		return m
	}

	home := read("index.html")
	wantAll := "calendly:external,page-analytics:analytics,stripe:external,youtube:external"
	if home.Tier != 0 || home.HasFacades || !home.HasSiteServices || !home.NeedsAssets {
		t.Fatalf("home unexpected flags: tier=%d facades=%v site=%v assets=%v", home.Tier, home.HasFacades, home.HasSiteServices, home.NeedsAssets)
	}
	if len(home.GlobalServices) != 0 || len(home.InlineServices) != 0 {
		t.Fatalf("home should have empty per-page global/inline services, got global=%s inline=%s", svcIDs(home.GlobalServices), svcIDs(home.InlineServices))
	}
	if got := svcIDs(home.AllServices); got != wantAll {
		t.Fatalf("home all_services = %q, want %q", got, wantAll)
	}
	cal, ok := findSvc(home.AllServices, "calendly")
	if !ok || cal.Label != "Book a Call" || cal.Description != "Scheduling widget." || cal.Scope != "inline" {
		t.Fatalf("expected calendly metadata override without Tier 2 escalation, got %+v ok=%v", cal, ok)
	}

	videos := read("videos/index.html")
	if videos.Tier != 0 || !videos.HasFacades || svcIDs(videos.InlineServices) != "calendly:external,youtube:external" || svcIDs(videos.AllServices) != wantAll {
		t.Fatalf("videos unexpected manifest: tier=%d facades=%v inline=%s all=%s", videos.Tier, videos.HasFacades, svcIDs(videos.InlineServices), svcIDs(videos.AllServices))
	}

	special := read("special/index.html")
	if special.Tier != 2 || svcIDs(special.GlobalServices) != "page-analytics:analytics" || svcIDs(special.AllServices) != wantAll {
		t.Fatalf("special unexpected manifest: tier=%d global=%s all=%s", special.Tier, svcIDs(special.GlobalServices), svcIDs(special.AllServices))
	}

	notice := read("notice/index.html")
	if notice.Tier != 1 || notice.Notice["enabled"] != true || notice.Notice["title"] != "Page Notice" {
		t.Fatalf("notice expected per-page Tier 1 override, got tier=%d notice=%+v", notice.Tier, notice.Notice)
	}

	nojs := read("nojs/index.html")
	if nojs.NeedsAssets {
		t.Fatalf("disable_js page must keep needs_assets=false even with site services")
	}

	// Verify multilingual sites isolate site-wide service discovery per language.
	mlCfg := `
defaultContentLanguage = "en"
[languages.en]
  label = "English"
  weight = 1
[languages.de]
  label = "Deutsch"
  weight = 2
`
	mlSite := map[string]string{
		"layouts/_default/baseof.html": manifestDumpBaseof,
		"content/_index.md":            "+++\ntitle = \"Home EN\"\n+++\n",
		"content/_index.de.md":         "+++\ntitle = \"Start DE\"\n+++\n",
		"content/vid/index.md":         "+++\ntitle = \"Vid EN\"\n+++\n",
		"content/vid/yt.md":            "+++\nfragment = \"embed\"\nweight = 10\nmedia_source = \"https://www.youtube.com/embed/en\"\n+++\n",
		"content/shop/index.de.md":     "+++\ntitle = \"Shop DE\"\n+++\n",
		"content/shop/stripe.de.md":    "+++\nfragment = \"stripe\"\nweight = 10\npublishable_key = \"pk_test_de\"\nbuy_button_id = \"buy_btn_de\"\n+++\n",
	}
	mlPub := testkit.BuildSite(t, mlSite, testkit.WithExtraConfig(mlCfg))
	var enM, deM manifestPayload
	if err := json.Unmarshal([]byte(strings.TrimSpace(testkit.ReadPublicFile(t, mlPub, "index.html"))), &enM); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(testkit.ReadPublicFile(t, mlPub, "de/index.html"))), &deM); err != nil {
		t.Fatal(err)
	}
	if got := svcIDs(enM.AllServices); got != "youtube:external" {
		t.Fatalf("en all_services leaked another language: got %q, want youtube:external", got)
	}
	if got := svcIDs(deM.AllServices); got != "stripe:external" {
		t.Fatalf("de all_services leaked another language: got %q, want stripe:external", got)
	}
}
