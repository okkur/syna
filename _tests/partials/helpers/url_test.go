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

	assertMap := func(t *testing.T, label, raw string, want map[string]string) {
		t.Helper()
		got := testkit.ParseKeyValuePipes(t, raw)
		if len(got) != len(want) {
			t.Fatalf("%s: parsed %d entries (%v), want %d", label, len(got), got, len(want))
		}
		for k, w := range want {
			if got[k] != w {
				t.Errorf("%s[%q] = %q, want %q", label, k, got[k], w)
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

		assertMap(t, "EN", testkit.ReadPublicFile(t, pub, "index.html"), map[string]string{
			"root":            "/sub/",
			"rootHash":        "/sub/#action",
			"localHash":       "#action",
			"bareHash":        "#",
			"slashAbout":      "/sub/about",
			"slashAboutSlash": "/sub/about/",
			"slashAboutHash":  "/sub/about/#team",
			"noSlashAbout":    "/sub/about/",
			"dotHash":         "/sub/#action",
			"queryHash":       "/sub/?tab=2#services",
			"queryOnly":       "/sub/?tab=2",
			"alreadySub":      "/sub/about/",
			"alreadySubHash":  "/sub/#action",
			"alreadySubExact": "/sub/",
			"alreadySubDe":    "/sub/de/about/",
			"otherPrefix":     "/sub/sub2/foo",
			"protoRel":        "//cdn.example.org/x#h",
			"extHttps":        "https://other.example/#sec",
			"selfAbs":         "/sub/#sec",
			"mailto":          "mailto:hi@example.org",
			"noLang":          "/other-app",
		})
		assertMap(t, "DE", testkit.ReadPublicFile(t, pub, "de/index.html"), map[string]string{
			"root":            "/sub/de/",
			"rootHash":        "/sub/de/#action",
			"localHash":       "#action",
			"bareHash":        "#",
			"slashAbout":      "/sub/de/about",
			"slashAboutSlash": "/sub/de/about/",
			"slashAboutHash":  "/sub/de/about/#team",
			"noSlashAbout":    "/sub/de/about/",
			"dotHash":         "/sub/de/#action",
			"queryHash":       "/sub/de/?tab=2#services",
			"queryOnly":       "/sub/de/?tab=2",
			"alreadySub":      "/sub/de/about/",
			"alreadySubHash":  "/sub/de/#action",
			"alreadySubExact": "/sub/de/",
			"alreadySubDe":    "/sub/de/about/",
			"otherPrefix":     "/sub/de/sub2/foo",
			"protoRel":        "//cdn.example.org/x#h",
			"extHttps":        "https://other.example/#sec",
			"selfAbs":         "/sub/de/#sec",
			"mailto":          "mailto:hi@example.org",
			"noLang":          "/other-app",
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

		assertMap(t, "EN subdir", testkit.ReadPublicFile(t, pub, "en/index.html"), map[string]string{
			"root":            "/sub/en/",
			"rootHash":        "/sub/en/#action",
			"localHash":       "#action",
			"bareHash":        "#",
			"slashAbout":      "/sub/en/about",
			"slashAboutSlash": "/sub/en/about/",
			"slashAboutHash":  "/sub/en/about/#team",
			"noSlashAbout":    "/sub/en/about/",
			"dotHash":         "/sub/en/#action",
			"queryHash":       "/sub/en/?tab=2#services",
			"queryOnly":       "/sub/en/?tab=2",
			"alreadySub":      "/sub/en/about/",
			"alreadySubHash":  "/sub/en/#action",
			"alreadySubExact": "/sub/en/",
			"alreadySubDe":    "/sub/en/de/about/",
			"otherPrefix":     "/sub/en/sub2/foo",
			"protoRel":        "//cdn.example.org/x#h",
			"extHttps":        "https://other.example/#sec",
			"selfAbs":         "/sub/en/#sec",
			"mailto":          "mailto:hi@example.org",
			"noLang":          "/other-app",
		})
		assertMap(t, "DE subdir", testkit.ReadPublicFile(t, pub, "de/index.html"), map[string]string{
			"root":            "/sub/de/",
			"rootHash":        "/sub/de/#action",
			"localHash":       "#action",
			"bareHash":        "#",
			"slashAbout":      "/sub/de/about",
			"slashAboutSlash": "/sub/de/about/",
			"slashAboutHash":  "/sub/de/about/#team",
			"noSlashAbout":    "/sub/de/about/",
			"dotHash":         "/sub/de/#action",
			"queryHash":       "/sub/de/?tab=2#services",
			"queryOnly":       "/sub/de/?tab=2",
			"alreadySub":      "/sub/de/about/",
			"alreadySubHash":  "/sub/de/#action",
			"alreadySubExact": "/sub/de/",
			"alreadySubDe":    "/sub/de/about/",
			"otherPrefix":     "/sub/de/sub2/foo",
			"protoRel":        "//cdn.example.org/x#h",
			"extHttps":        "https://other.example/#sec",
			"selfAbs":         "/sub/de/#sec",
			"mailto":          "mailto:hi@example.org",
			"noLang":          "/other-app",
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

		assertMap(t, "EN root", testkit.ReadPublicFile(t, pub, "index.html"), map[string]string{
			"root":            "/",
			"rootHash":        "/#action",
			"localHash":       "#action",
			"bareHash":        "#",
			"slashAbout":      "/about",
			"slashAboutSlash": "/about/",
			"slashAboutHash":  "/about/#team",
			"noSlashAbout":    "/about/",
			"dotHash":         "/#action",
			"queryHash":       "/?tab=2#services",
			"queryOnly":       "/?tab=2",
			"alreadySub":      "/sub/about/",
			"alreadySubHash":  "/sub/#action",
			"alreadySubExact": "/sub",
			"alreadySubDe":    "/sub/de/about/",
			"otherPrefix":     "/sub2/foo",
			"protoRel":        "//cdn.example.org/x#h",
			"extHttps":        "https://other.example/#sec",
			"selfAbs":         "/sub/#sec",
			"mailto":          "mailto:hi@example.org",
			"noLang":          "/other-app",
		})
		assertMap(t, "DE root", testkit.ReadPublicFile(t, pub, "de/index.html"), map[string]string{
			"root":            "/de/",
			"rootHash":        "/de/#action",
			"localHash":       "#action",
			"bareHash":        "#",
			"slashAbout":      "/de/about",
			"slashAboutSlash": "/de/about/",
			"slashAboutHash":  "/de/about/#team",
			"noSlashAbout":    "/de/about/",
			"dotHash":         "/de/#action",
			"queryHash":       "/de/?tab=2#services",
			"queryOnly":       "/de/?tab=2",
			"alreadySub":      "/de/sub/about/",
			"alreadySubHash":  "/de/sub/#action",
			"alreadySubExact": "/de/sub",
			"alreadySubDe":    "/de/sub/de/about/",
			"otherPrefix":     "/de/sub2/foo",
			"protoRel":        "//cdn.example.org/x#h",
			"extHttps":        "https://other.example/#sec",
			"selfAbs":         "/de/sub/#sec",
			"mailto":          "mailto:hi@example.org",
			"noLang":          "/other-app",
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
		assertMap(t, "slash", testkit.ReadPublicFile(t, pub, "index.html"), map[string]string{
			"root":     "/",
			"rootHash": "/#action",
			"about":    "/about/",
			"event":    "/dev/events/payment?event=pricing:change&amp;product=Starting%20plan&amp;price=$9.99/mo",
		})
	})

	t.Run("relative_urls", func(t *testing.T) {
		t.Parallel()
		relTpl := `<a id="r" href="{{ partial "helpers/url.html" (dict "url" "/") }}">root</a>` +
			`<a id="rh" href="{{ partial "helpers/url.html" (dict "url" "/#action") }}">rootHash</a>` +
			`<a id="lh" href="{{ partial "helpers/url.html" (dict "url" "#action") }}">localHash</a>`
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
		for _, tc := range []struct {
			page   string
			r, rh, lh string
		}{
			{"index.html", "./", "./#action", "#action"},
			{"sub/index.html", "../", "../#action", "#action"},
		} {
			dom := testkit.ParseHTML(testkit.ReadPublicFile(t, pub, tc.page))
			if got := testkit.MustFindOne(t, dom, testkit.Query{Tag: "a", ID: "r"}, tc.page+" #r").Attr("href"); got != tc.r {
				t.Errorf("%s #r href = %q, want %q", tc.page, got, tc.r)
			}
			if got := testkit.MustFindOne(t, dom, testkit.Query{Tag: "a", ID: "rh"}, tc.page+" #rh").Attr("href"); got != tc.rh {
				t.Errorf("%s #rh href = %q, want %q", tc.page, got, tc.rh)
			}
			if got := testkit.MustFindOne(t, dom, testkit.Query{Tag: "a", ID: "lh"}, tc.page+" #lh").Attr("href"); got != tc.lh {
				t.Errorf("%s #lh href = %q, want %q", tc.page, got, tc.lh)
			}
		}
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
		assertMap(t, "DE", testkit.ReadPublicFile(t, pub, "de/index.html"), map[string]string{
			"q":  "?tab=2",
			"sr": "/sub/assets/file.pdf",
		})
	})
}
