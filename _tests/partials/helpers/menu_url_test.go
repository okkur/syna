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

	t.Run("subpath_multilingual", func(t *testing.T) {
		t.Parallel()
		files := make(map[string]string, len(baseFiles)+1)
		for k, v := range baseFiles {
			files[k] = v
		}
		files["hugo.toml"] = makeConfig("https://example.test/app/", false)
		pub := testkit.BuildSite(t, files)

		en := testkit.ReadPublicFile(t, pub, "index.html")
		for _, want := range []string{
			"Home=/app/|",
			"RootHash=/app/#sec|",
			"LocalHash=#sec|",
			"Sub=/app/sub/|",
			"PageRef=/app/sub/|",
			"ExtHash=https://other.example/#sec|",
			"DirectOther=/app/app2/|",
			"DirectExact=/app/|",
			"DirectHash=/app/#sec|",
			"DirectProto=//cdn.example.test/x#h|",
		} {
			if !strings.Contains(en, want) {
				t.Errorf("EN subpath output missing %q in:\n%s", want, en)
			}
		}

		de := testkit.ReadPublicFile(t, pub, "de/index.html")
		for _, want := range []string{
			"Home=/app/de/|",
			"RootHash=/app/de/#sec|",
			"LocalHash=#sec|",
			"Sub=/app/de/sub/|",
			"PageRef=/app/de/sub/|",
			"ExtHash=https://other.example/#sec|",
			"DirectOther=/app/de/app2/|",
			"DirectExact=/app/de/|",
			"DirectHash=/app/de/#sec|",
			"DirectProto=//cdn.example.test/x#h|",
		} {
			if !strings.Contains(de, want) {
				t.Errorf("DE subpath output missing %q in:\n%s", want, de)
			}
		}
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

		en := testkit.ReadPublicFile(t, pub, "en/index.html")
		for _, want := range []string{"Home=/app/en/|", "RootHash=/app/en/#sec|", "LocalHash=#sec|", "Sub=/app/en/sub/|", "PageRef=/app/en/sub/|"} {
			if !strings.Contains(en, want) {
				t.Errorf("EN subdir output missing %q in:\n%s", want, en)
			}
		}
		de := testkit.ReadPublicFile(t, pub, "de/index.html")
		for _, want := range []string{"Home=/app/de/|", "RootHash=/app/de/#sec|", "LocalHash=#sec|", "Sub=/app/de/sub/|", "PageRef=/app/de/sub/|"} {
			if !strings.Contains(de, want) {
				t.Errorf("DE subdir output missing %q in:\n%s", want, de)
			}
		}
	})

	t.Run("root_multilingual", func(t *testing.T) {
		t.Parallel()
		files := make(map[string]string, len(baseFiles)+1)
		for k, v := range baseFiles {
			files[k] = v
		}
		files["hugo.toml"] = makeConfig("https://example.test/", false)
		pub := testkit.BuildSite(t, files)

		en := testkit.ReadPublicFile(t, pub, "index.html")
		for _, want := range []string{"Home=/|", "RootHash=/#sec|", "LocalHash=#sec|", "Sub=/sub/|", "PageRef=/sub/|"} {
			if !strings.Contains(en, want) {
				t.Errorf("EN root output missing %q in:\n%s", want, en)
			}
		}
		de := testkit.ReadPublicFile(t, pub, "de/index.html")
		for _, want := range []string{"Home=/de/|", "RootHash=/de/#sec|", "LocalHash=#sec|", "Sub=/de/sub/|", "PageRef=/de/sub/|"} {
			if !strings.Contains(de, want) {
				t.Errorf("DE root output missing %q in:\n%s", want, de)
			}
		}
	})
}
