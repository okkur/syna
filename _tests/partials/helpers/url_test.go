package helpers

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestURLHelperNormalization(t *testing.T) {
	t.Parallel()

	themeName := filepath.Base(testkit.RepoRoot())
	cases := []struct {
		key string
		url string
	}{
		{"root", "/"},
		{"rootHash", "/#action"},
		{"localHash", "#action"},
		{"bareHash", "#"},
		{"slashAbout", "/about"},
		{"slashAboutSlash", "/about/"},
		{"slashAboutHash", "/about/#team"},
		{"noSlashAbout", "about/"},
		{"dotHash", "./#action"},
		{"queryHash", "/?tab=2#services"},
		{"queryOnly", "/?tab=2"},
		{"alreadySub", "/sub/about/"},
		{"alreadySubHash", "/sub/#action"},
		{"alreadySubExact", "/sub"},
		{"alreadySubDe", "/sub/de/about/"},
		{"otherPrefix", "/sub2/foo"},
		{"protoRel", "//cdn.example.org/x#h"},
		{"extHttps", "https://other.example/#sec"},
		{"selfAbs", "https://example.test/sub/#sec"},
		{"mailto", "mailto:hi@example.org"},
	}

	var tpl strings.Builder
	for _, tc := range cases {
		fmt.Fprintf(&tpl, "%s={{ partial \"helpers/url.html\" (dict \"url\" %q) }}|", tc.key, tc.url)
	}
	tpl.WriteString(`noLang={{ partial "helpers/url.html" (dict "url" "/other-app" "lang_url" false) }}|`)

	baseFiles := map[string]string{
		"layouts/index.html":           tpl.String(),
		"layouts/_default/single.html": tpl.String(),
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":         "+++\ntitle = \"Start\"\n+++\n",
	}

	makeMultilangCfg := func(baseURL string, inSubdir bool) string {
		subdirLine := ""
		if inSubdir {
			subdirLine = "defaultContentLanguageInSubdir = true\n"
		}
		return fmt.Sprintf(
			"baseURL = %q\n"+
				"title = \"URL Test\"\n"+
				"theme = %q\n"+
				"locale = \"en-us\"\n"+
				"defaultContentLanguage = \"en\"\n"+
				"%s"+
				"disableKinds = [\"rss\", \"taxonomy\"]\n"+
				"[languages.en]\n  weight = 1\n"+
				"[languages.de]\n  weight = 2\n",
			baseURL, themeName, subdirLine,
		)
	}

	assertAll := func(t *testing.T, label, html string, want []string) {
		t.Helper()
		for _, w := range want {
			if !strings.Contains(html, w) {
				t.Errorf("%s missing %q in:\n%s", label, w, html)
			}
		}
	}

	t.Run("subpath_multilingual", func(t *testing.T) {
		t.Parallel()
		files := make(map[string]string, len(baseFiles)+1)
		for k, v := range baseFiles {
			files[k] = v
		}
		files["hugo.toml"] = makeMultilangCfg("https://example.test/sub/", false)
		pub := testkit.BuildSite(t, files)

		assertAll(t, "EN", testkit.ReadPublicFile(t, pub, "index.html"), []string{
			"root=/sub/|",
			"rootHash=/sub/#action|",
			"localHash=#action|",
			"bareHash=#|",
			"slashAbout=/sub/about|",
			"slashAboutSlash=/sub/about/|",
			"slashAboutHash=/sub/about/#team|",
			"noSlashAbout=/sub/about/|",
			"dotHash=/sub/#action|",
			"queryHash=/sub/?tab=2#services|",
			"queryOnly=/sub/?tab=2|",
			"alreadySub=/sub/about/|",
			"alreadySubHash=/sub/#action|",
			"alreadySubExact=/sub/|",
			"alreadySubDe=/sub/de/about/|",
			"otherPrefix=/sub/sub2/foo|",
			"protoRel=//cdn.example.org/x#h|",
			"extHttps=https://other.example/#sec|",
			"selfAbs=/sub/#sec|",
			"mailto=mailto:hi@example.org|",
			"noLang=/other-app|",
		})
		assertAll(t, "DE", testkit.ReadPublicFile(t, pub, "de/index.html"), []string{
			"root=/sub/de/|",
			"rootHash=/sub/de/#action|",
			"localHash=#action|",
			"bareHash=#|",
			"slashAbout=/sub/de/about|",
			"slashAboutSlash=/sub/de/about/|",
			"slashAboutHash=/sub/de/about/#team|",
			"noSlashAbout=/sub/de/about/|",
			"dotHash=/sub/de/#action|",
			"queryHash=/sub/de/?tab=2#services|",
			"queryOnly=/sub/de/?tab=2|",
			"alreadySub=/sub/de/about/|",
			"alreadySubHash=/sub/de/#action|",
			"alreadySubExact=/sub/de/|",
			"alreadySubDe=/sub/de/about/|",
			"otherPrefix=/sub/de/sub2/foo|",
			"protoRel=//cdn.example.org/x#h|",
			"extHttps=https://other.example/#sec|",
			"selfAbs=/sub/de/#sec|",
			"mailto=mailto:hi@example.org|",
			"noLang=/other-app|",
		})
	})

	t.Run("subpath_multilingual_default_in_subdir", func(t *testing.T) {
		t.Parallel()
		files := make(map[string]string, len(baseFiles)+1)
		for k, v := range baseFiles {
			files[k] = v
		}
		files["hugo.toml"] = makeMultilangCfg("https://example.test/sub/", true)
		pub := testkit.BuildSite(t, files)

		assertAll(t, "EN", testkit.ReadPublicFile(t, pub, "en/index.html"), []string{
			"root=/sub/en/|",
			"rootHash=/sub/en/#action|",
			"slashAbout=/sub/en/about|",
			"alreadySub=/sub/en/about/|",
			"selfAbs=/sub/en/#sec|",
			"noLang=/other-app|",
		})
		assertAll(t, "DE", testkit.ReadPublicFile(t, pub, "de/index.html"), []string{
			"root=/sub/de/|",
			"rootHash=/sub/de/#action|",
			"slashAbout=/sub/de/about|",
			"alreadySub=/sub/de/about/|",
			"selfAbs=/sub/de/#sec|",
			"noLang=/other-app|",
		})
	})

	t.Run("root_multilingual", func(t *testing.T) {
		t.Parallel()
		files := make(map[string]string, len(baseFiles)+1)
		for k, v := range baseFiles {
			files[k] = v
		}
		files["hugo.toml"] = makeMultilangCfg("https://example.test/", false)
		pub := testkit.BuildSite(t, files)

		assertAll(t, "EN", testkit.ReadPublicFile(t, pub, "index.html"), []string{
			"root=/|",
			"rootHash=/#action|",
			"localHash=#action|",
			"slashAbout=/about|",
			"slashAboutHash=/about/#team|",
			"queryHash=/?tab=2#services|",
			"noLang=/other-app|",
		})
		assertAll(t, "DE", testkit.ReadPublicFile(t, pub, "de/index.html"), []string{
			"root=/de/|",
			"rootHash=/de/#action|",
			"localHash=#action|",
			"slashAbout=/de/about|",
			"slashAboutHash=/de/about/#team|",
			"queryHash=/de/?tab=2#services|",
			"noLang=/other-app|",
		})
	})

	t.Run("slash_baseurl", func(t *testing.T) {
		t.Parallel()
		slashTpl := `root={{ partial "helpers/url.html" (dict "url" "/") }}|` +
			`rootHash={{ partial "helpers/url.html" (dict "url" "/#action") }}|` +
			`about={{ partial "helpers/url.html" (dict "url" "/about/") }}|` +
			`event={{ partial "helpers/url.html" (dict "url" "/dev/events/payment?event=pricing:change&product=Starting%20plan&price=$9.99/mo") }}|`
		pub := testkit.BuildSite(t, map[string]string{
			"hugo.toml": fmt.Sprintf(
				"baseURL = \"/\"\ntitle = \"Slash\"\ntheme = %q\ndisableKinds = [\"rss\", \"taxonomy\"]\n",
				themeName,
			),
			"layouts/index.html": slashTpl,
			"content/_index.md":  "+++\ntitle = \"Home\"\n+++\n",
		})
		assertAll(t, "slash", testkit.ReadPublicFile(t, pub, "index.html"), []string{
			"root=/|",
			"rootHash=/#action|",
			"about=/about/|",
			"event=/dev/events/payment?event=pricing:change&amp;product=Starting%20plan&amp;price=$9.99/mo|",
		})
	})

	t.Run("relative_urls", func(t *testing.T) {
		t.Parallel()
		relTpl := `<a href="{{ partial "helpers/url.html" (dict "url" "/") }}">root</a>` +
			`<a href="{{ partial "helpers/url.html" (dict "url" "/#action") }}">rootHash</a>` +
			`<a href="{{ partial "helpers/url.html" (dict "url" "#action") }}">localHash</a>`
		pub := testkit.BuildSite(t, map[string]string{
			"hugo.toml": fmt.Sprintf(
				"baseURL = \"https://example.test/\"\ntitle = \"Rel\"\ntheme = %q\nrelativeURLs = true\ndisableKinds = [\"rss\", \"taxonomy\"]\n",
				themeName,
			),
			"layouts/index.html":           relTpl,
			"layouts/_default/single.html": relTpl,
			"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
			"content/sub/index.md":         "+++\ntitle = \"Sub\"\n+++\n",
		})
		assertAll(t, "home", testkit.ReadPublicFile(t, pub, "index.html"), []string{
			`href="./"`,
			`href="./#action"`,
			`href="#action"`,
		})
		assertAll(t, "sub", testkit.ReadPublicFile(t, pub, "sub/index.html"), []string{
			`href="../"`,
			`href="../#action"`,
			`href="#action"`,
		})
	})

	t.Run("query_only_and_site_rel", func(t *testing.T) {
		t.Parallel()
		qTpl := `q={{ partial "helpers/url.html" (dict "url" "?tab=2") }}|sr={{ partial "helpers/url.html" (dict "url" "/assets/file.pdf" "site_rel" true) }}|`
		pub := testkit.BuildSite(t, map[string]string{
			"hugo.toml":                    makeMultilangCfg("https://example.test/sub/", false),
			"layouts/index.html":           qTpl,
			"layouts/_default/single.html": qTpl,
			"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
			"content/_index.de.md":         "+++\ntitle = \"Start\"\n+++\n",
		})
		assertAll(t, "DE", testkit.ReadPublicFile(t, pub, "de/index.html"), []string{
			"q=?tab=2|",
			"sr=/sub/assets/file.pdf|",
		})
	})
}
