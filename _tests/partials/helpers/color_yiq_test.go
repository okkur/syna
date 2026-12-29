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

	tpl := `hex3_light={{ partial "helpers/color-yiq.html" "#fff" }}
hex3_dark={{ partial "helpers/color-yiq.html" "#123" }}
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
bg_is_light_mid={{ partial "helpers/bg-is-light.html" (dict "bg" "primary" "Site" .Site) }}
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
		"bg_is_light_mid":  "true",
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s = %q, want %q (all=%v)", k, got[k], w, got)
		}
	}
}
