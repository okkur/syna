package helpers

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestColorYIQHelper(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.CopyThemePartial(t, siteDir, "helpers/color-yiq.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/bg-is-light.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/btn-state-mix.html")

	tpl := `hex3_light={{ partial "helpers/color-yiq.html" "#fff" }}
hex3_dark={{ partial "helpers/color-yiq.html" "#123" }}
hex4_light={{ partial "helpers/color-yiq.html" "#ffff" }}
hex4_dark={{ partial "helpers/color-yiq.html" "#123f" }}
hex8_light={{ partial "helpers/color-yiq.html" "#ffffffcc" }}
hex8_dark={{ partial "helpers/color-yiq.html" "#112233ff" }}
hex6_secondary={{ partial "helpers/color-yiq.html" (dict "color" "#868e96") }}
hex6_primary={{ partial "helpers/color-yiq.html" (dict "color" "#00838F") }}
hex6_mid_nzt={{ partial "helpers/color-yiq.html" (dict "color" "#0095b6") }}
hex6_mid_cyan={{ partial "helpers/color-yiq.html" (dict "color" "#008fa8") }}
hex6_info={{ partial "helpers/color-yiq.html" (dict "color" "#00c9dc") }}
hex6_success={{ partial "helpers/color-yiq.html" (dict "color" "#008f54") }}
hex6_danger={{ partial "helpers/color-yiq.html" (dict "color" "#dc1200") }}
named_light={{ partial "helpers/color-yiq.html" "gold" }}
named_dark={{ partial "helpers/color-yiq.html" "navy" }}
override={{ partial "helpers/color-yiq.html" (dict "color" "#000000" "override" "#ff00ff") }}
fallback={{ partial "helpers/color-yiq.html" (dict "color" "oklch(0.6 0.15 200)" "fallback" "#111111") }}
default_fallback={{ partial "helpers/color-yiq.html" (dict "color" "var(--custom)") }}
bg_white={{ partial "helpers/bg-is-light.html" (dict "bg" "white" "Site" .Site) }}
bg_light={{ partial "helpers/bg-is-light.html" (dict "bg" "light" "Site" .Site) }}
bg_dark={{ partial "helpers/bg-is-light.html" (dict "bg" "dark" "Site" .Site) }}
bg_black={{ partial "helpers/bg-is-light.html" (dict "bg" "black" "Site" .Site) }}
bg_primary={{ partial "helpers/bg-is-light.html" (dict "bg" "primary" "Site" .Site) }}
bg_secondary={{ partial "helpers/bg-is-light.html" (dict "bg" "secondary" "Site" .Site) }}
bg_success={{ partial "helpers/bg-is-light.html" (dict "bg" "success" "Site" .Site) }}
bg_info={{ partial "helpers/bg-is-light.html" (dict "bg" "info" "Site" .Site) }}
bg_warning={{ partial "helpers/bg-is-light.html" (dict "bg" "warning" "Site" .Site) }}
bg_danger={{ partial "helpers/bg-is-light.html" (dict "bg" "danger" "Site" .Site) }}
mix_mid_sec={{ partial "helpers/btn-state-mix.html" (dict "color" "#868e96" "on" "#212529") }}
mix_mid_pri={{ partial "helpers/btn-state-mix.html" (dict "color" "#0095b6" "on" "#000000") }}
mix_dark_pri={{ partial "helpers/btn-state-mix.html" (dict "color" "#00838F" "on" "#ffffff") }}
mix_light_bg={{ partial "helpers/btn-state-mix.html" (dict "color" "#f8f9fa" "on" "#212529") }}
mix_info={{ partial "helpers/btn-state-mix.html" (dict "color" "#00c9dc" "on" "#212529") }}
mix_named={{ partial "helpers/btn-state-mix.html" (dict "color" "gold" "on" "#212529") }}
`
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.toml":                  "baseURL = \"https://example.test/\"\ndisableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n[params.colors]\n  primary = \"#0095b6\"\n",
		"layouts/index.html":           tpl,
		"layouts/_default/list.html":   "list",
		"layouts/_default/single.html": "single",
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
	}, nil)

	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}

	out := testkit.ReadPublicFile(t, filepath.Join(siteDir, "public"), "index.html")
	got := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		k, v, ok := strings.Cut(line, "=")
		if ok {
			got[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}

	want := map[string]string{
		"hex3_light":       "#212529",
		"hex3_dark":        "#ffffff",
		"hex4_light":       "#212529",
		"hex4_dark":        "#ffffff",
		"hex8_light":       "#212529",
		"hex8_dark":        "#ffffff",
		"hex6_secondary":   "#212529",
		"hex6_primary":     "#ffffff",
		"hex6_mid_nzt":     "#000000",
		"hex6_mid_cyan":    "#000000",
		"hex6_info":        "#212529",
		"hex6_success":     "#ffffff",
		"hex6_danger":      "#ffffff",
		"named_light":      "#212529",
		"named_dark":       "#ffffff",
		"override":         "#ff00ff",
		"fallback":         "#111111",
		"default_fallback": "#ffffff",
		"bg_white":         "true",
		"bg_light":         "true",
		"bg_dark":          "false",
		"bg_black":         "false",
		"bg_primary":       "true",
		"bg_secondary":     "false",
		"bg_success":       "false",
		"bg_info":          "true",
		"bg_warning":       "true",
		"bg_danger":        "false",
		"mix_mid_sec":      "white",
		"mix_mid_pri":      "white",
		"mix_dark_pri":     "black",
		"mix_light_bg":     "black",
		"mix_info":         "black",
		"mix_named":        "black",
	}
	if len(got) != len(want) {
		t.Fatalf("parsed %d outputs, want %d (got=%v)", len(got), len(want), got)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %q, want %q (all=%v)", k, got[k], w, got)
		}
	}
}
