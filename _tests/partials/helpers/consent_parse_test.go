package helpers

import (
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestConsentParseHelper(t *testing.T) {
	t.Parallel()

	tmpl := `{{- define "main" -}}
{{- $def := cond (isset .Params "def") .Params.def true -}}
{{- $r := partial "helpers/consent-parse.html" (dict "value" .Params.consent "default_enabled" $def) -}}
enabled={{ $r.enabled }}|explicit={{ $r.explicit_enabled }}|category={{ $r.category }}|service={{ $r.service }}|provider={{ $r.provider }}|label={{ $r.label }}|
{{- end -}}`

	pub := testkit.BuildSite(t, map[string]string{
		"layouts/_default/baseof.html": `{{- block "main" . -}}{{- end -}}`,
		"layouts/_default/single.html": tmpl,
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/omitted_on.md":        "+++\ntitle = \"OmittedOn\"\n+++\n",
		"content/omitted_off.md":       "+++\ntitle = \"OmittedOff\"\ndef = false\n+++\n",
		"content/bool_false.md":        "+++\ntitle = \"BoolFalse\"\nconsent = false\n+++\n",
		"content/bool_true.md":         "+++\ntitle = \"BoolTrue\"\ndef = false\nconsent = true\n+++\n",
		"content/str_analytics.md":     "+++\ntitle = \"StrAnalytics\"\ndef = false\nconsent = \"ANALYTICS\"\n+++\n",
		"content/str_external.md":      "+++\ntitle = \"StrExternal\"\nconsent = \" external \"\n+++\n",
		"content/str_false.md":         "+++\ntitle = \"StrFalse\"\nconsent = \"false\"\n+++\n",
		"content/str_true.md":          "+++\ntitle = \"StrTrue\"\ndef = false\nconsent = \"true\"\n+++\n",
		"content/str_invalid.md":       "+++\ntitle = \"StrInvalid\"\ndef = false\nconsent = \"marketing\"\n+++\n",
		"content/map_full.md":          "+++\ntitle = \"MapFull\"\n[consent]\n  enabled = true\n  category = \"Analytics\"\n  service = \"My Chat Widget!\"\n  provider = \"Example Inc.\"\n  label = \"Live Support\"\n+++\n",
		"content/map_disabled.md":      "+++\ntitle = \"MapDisabled\"\n[consent]\n  enabled = false\n  category = \"external\"\n+++\n",
		"content/map_cat_only.md":      "+++\ntitle = \"MapCatOnly\"\ndef = false\n[consent]\n  category = \"external\"\n+++\n",
		"content/map_provider_only.md": "+++\ntitle = \"MapProviderOnly\"\n[consent]\n  provider = \"Calendly\"\n+++\n",
		"content/fuzz_int.md":          "+++\ntitle = \"FuzzInt\"\nconsent = 42\n+++\n",
		"content/fuzz_slice.md":        "+++\ntitle = \"FuzzSlice\"\nconsent = [\"analytics\"]\n+++\n",
		"content/fuzz_map_types.md":    "+++\ntitle = \"FuzzMapTypes\"\n[consent]\n  enabled = \"yes\"\n  category = 99\n  service = [\"bad\"]\n  provider = true\n  label = { a = 1 }\n+++\n",
	})

	cases := []struct {
		page string
		want map[string]string
	}{
		{"omitted_on", map[string]string{"enabled": "true", "explicit": "false", "category": "", "service": "", "provider": "", "label": ""}},
		{"omitted_off", map[string]string{"enabled": "false", "explicit": "false", "category": "", "service": "", "provider": "", "label": ""}},
		{"bool_false", map[string]string{"enabled": "false", "explicit": "true", "category": "", "service": "", "provider": "", "label": ""}},
		{"bool_true", map[string]string{"enabled": "true", "explicit": "true", "category": "", "service": "", "provider": "", "label": ""}},
		{"str_analytics", map[string]string{"enabled": "true", "explicit": "true", "category": "analytics", "service": "", "provider": "", "label": ""}},
		{"str_external", map[string]string{"enabled": "true", "explicit": "true", "category": "external", "service": "", "provider": "", "label": ""}},
		{"str_false", map[string]string{"enabled": "false", "explicit": "true", "category": "", "service": "", "provider": "", "label": ""}},
		{"str_true", map[string]string{"enabled": "true", "explicit": "true", "category": "", "service": "", "provider": "", "label": ""}},
		{"str_invalid", map[string]string{"enabled": "false", "explicit": "false", "category": "", "service": "", "provider": "", "label": ""}},
		{"map_full", map[string]string{"enabled": "true", "explicit": "true", "category": "analytics", "service": "my-chat-widget", "provider": "Example Inc.", "label": "Live Support"}},
		{"map_disabled", map[string]string{"enabled": "false", "explicit": "true", "category": "external", "service": "", "provider": "", "label": ""}},
		{"map_cat_only", map[string]string{"enabled": "true", "explicit": "false", "category": "external", "service": "", "provider": "", "label": ""}},
		{"map_provider_only", map[string]string{"enabled": "true", "explicit": "false", "category": "", "service": "", "provider": "Calendly", "label": ""}},
		{"fuzz_int", map[string]string{"enabled": "true", "explicit": "false", "category": "", "service": "", "provider": "", "label": ""}},
		{"fuzz_slice", map[string]string{"enabled": "true", "explicit": "false", "category": "", "service": "", "provider": "", "label": ""}},
		{"fuzz_map_types", map[string]string{"enabled": "true", "explicit": "false", "category": "", "service": "", "provider": "", "label": ""}},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.page, func(t *testing.T) {
			t.Parallel()
			raw := testkit.ReadPublicFile(t, pub, tc.page+"/index.html")
			testkit.AssertNoBadArtifacts(t, raw, tc.page)
			got := testkit.ParseKeyValuePipes(t, raw)
			for k, wantVal := range tc.want {
				if got[k] != wantVal {
					t.Errorf("%s field %q: got %q, want %q (all=%+v)", tc.page, k, got[k], wantVal, got)
				}
			}
		})
	}
}
