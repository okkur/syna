package helpers

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func TestMenuURLHelperSubpathAndMultilingual(t *testing.T) {
	t.Parallel()

	themeName := filepath.Base(testkit.RepoRoot())
	tpl := `{{- range site.Menus.main }}{{ .Name }}={{ partial "helpers/menu-url.html" .URL }}|{{- end }}DirectOther={{ partial "helpers/menu-url.html" "/app2/" }}|DirectExact={{ partial "helpers/menu-url.html" "/app" }}|DirectHash={{ partial "helpers/menu-url.html" "/app#sec" }}|DirectProto={{ partial "helpers/menu-url.html" "//cdn.example.test/x#h" }}|`
	menuCfg := "\n[menu]\n" +
		"  [[menu.main]]\n    name = \"Home\"\n    url = \"/\"\n    weight = 1\n" +
		"  [[menu.main]]\n    name = \"RootHash\"\n    url = \"/#sec\"\n    weight = 2\n" +
		"  [[menu.main]]\n    name = \"LocalHash\"\n    url = \"#sec\"\n    weight = 3\n" +
		"  [[menu.main]]\n    name = \"Sub\"\n    url = \"/sub/\"\n    weight = 4\n" +
		"  [[menu.main]]\n    name = \"PageRef\"\n    pageRef = \"/sub\"\n    weight = 5\n" +
		"  [[menu.main]]\n    name = \"ExtHash\"\n    url = \"https://other.example/#sec\"\n    weight = 6\n"

	baseFiles := map[string]string{
		"layouts/index.html":           tpl,
		"layouts/_default/single.html": tpl,
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":         "+++\ntitle = \"Start\"\n+++\n",
		"content/sub/index.md":         "+++\ntitle = \"Sub\"\n+++\n",
		"content/sub/index.de.md":      "+++\ntitle = \"Unter\"\n+++\n",
	}

	makeConfig := func(baseURL string, inSubdir bool) string {
		subdirLine := ""
		if inSubdir {
			subdirLine = "defaultContentLanguageInSubdir = true\n"
		}
		return fmt.Sprintf(
			"baseURL = %q\n"+
				"title = \"Menu URL Test\"\n"+
				"theme = %q\n"+
				"locale = \"en-us\"\n"+
				"defaultContentLanguage = \"en\"\n"+
				"%s"+
				"disableKinds = [\"rss\", \"taxonomy\"]\n"+
				"[languages.en]\n  weight = 1\n"+
				"[languages.de]\n  weight = 2\n"+
				"%s",
			baseURL, themeName, subdirLine, menuCfg,
		)
	}

	assertMenuMap := func(t *testing.T, label, raw string, want map[string]string) {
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
		files["hugo.toml"] = makeConfig("https://example.test/app/", false)
		pub := testkit.BuildSite(t, files)

		assertMenuMap(t, "EN", testkit.ReadPublicFile(t, pub, "index.html"), map[string]string{
			"Home":        "/app/",
			"RootHash":    "/app/#sec",
			"LocalHash":   "#sec",
			"Sub":         "/app/sub/",
			"PageRef":     "/app/sub/",
			"ExtHash":     "https://other.example/#sec",
			"DirectOther": "/app/app2/",
			"DirectExact": "/app/",
			"DirectHash":  "/app/#sec",
			"DirectProto": "//cdn.example.test/x#h",
		})

		de := testkit.ReadPublicFile(t, pub, "de/index.html")
		assertMenuMap(t, "DE", de, map[string]string{
			"Home":        "/app/de/",
			"RootHash":    "/app/de/#sec",
			"LocalHash":   "#sec",
			"Sub":         "/app/de/sub/",
			"PageRef":     "/app/de/sub/",
			"ExtHash":     "https://other.example/#sec",
			"DirectOther": "/app/de/app2/",
			"DirectExact": "/app/de/",
			"DirectHash":  "/app/de/#sec",
			"DirectProto": "//cdn.example.test/x#h",
		})
		if strings.Contains(de, "/de/app/") {
			t.Errorf("DE subpath output contains inverted /de/app/ prefix:\n%s", de)
		}
	})

	t.Run("subpath_multilingual_default_in_subdir", func(t *testing.T) {
		t.Parallel()
		files := make(map[string]string, len(baseFiles)+1)
		for k, v := range baseFiles {
			files[k] = v
		}
		files["hugo.toml"] = makeConfig("https://example.test/app/", true)
		pub := testkit.BuildSite(t, files)

		assertMenuMap(t, "EN subdir", testkit.ReadPublicFile(t, pub, "en/index.html"), map[string]string{
			"Home":        "/app/en/",
			"RootHash":    "/app/en/#sec",
			"LocalHash":   "#sec",
			"Sub":         "/app/en/sub/",
			"PageRef":     "/app/en/sub/",
			"ExtHash":     "https://other.example/#sec",
			"DirectOther": "/app/en/app2/",
			"DirectExact": "/app/en/",
			"DirectHash":  "/app/en/#sec",
			"DirectProto": "//cdn.example.test/x#h",
		})
		assertMenuMap(t, "DE subdir", testkit.ReadPublicFile(t, pub, "de/index.html"), map[string]string{
			"Home":        "/app/de/",
			"RootHash":    "/app/de/#sec",
			"LocalHash":   "#sec",
			"Sub":         "/app/de/sub/",
			"PageRef":     "/app/de/sub/",
			"ExtHash":     "https://other.example/#sec",
			"DirectOther": "/app/de/app2/",
			"DirectExact": "/app/de/",
			"DirectHash":  "/app/de/#sec",
			"DirectProto": "//cdn.example.test/x#h",
		})
	})

	t.Run("root_multilingual", func(t *testing.T) {
		t.Parallel()
		files := make(map[string]string, len(baseFiles)+1)
		for k, v := range baseFiles {
			files[k] = v
		}
		files["hugo.toml"] = makeConfig("https://example.test/", false)
		pub := testkit.BuildSite(t, files)

		assertMenuMap(t, "EN root", testkit.ReadPublicFile(t, pub, "index.html"), map[string]string{
			"Home":        "/",
			"RootHash":    "/#sec",
			"LocalHash":   "#sec",
			"Sub":         "/sub/",
			"PageRef":     "/sub/",
			"ExtHash":     "https://other.example/#sec",
			"DirectOther": "/app2/",
			"DirectExact": "/app",
			"DirectHash":  "/app#sec",
			"DirectProto": "//cdn.example.test/x#h",
		})
		assertMenuMap(t, "DE root", testkit.ReadPublicFile(t, pub, "de/index.html"), map[string]string{
			"Home":        "/de/",
			"RootHash":    "/de/#sec",
			"LocalHash":   "#sec",
			"Sub":         "/de/sub/",
			"PageRef":     "/de/sub/",
			"ExtHash":     "https://other.example/#sec",
			"DirectOther": "/de/app2/",
			"DirectExact": "/de/app",
			"DirectHash":  "/de/app#sec",
			"DirectProto": "//cdn.example.test/x#h",
		})
	})
}
