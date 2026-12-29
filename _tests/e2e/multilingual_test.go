package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func buildMultilingualBrowserSite(t *testing.T) *testkit.LocalServer {
	t.Helper()
	tmpDir := t.TempDir()
	pubDir := filepath.Join(tmpDir, "public")
	if err := os.MkdirAll(pubDir, 0o755); err != nil {
		t.Fatal(err)
	}

	srv := testkit.NewLocalServer(pubDir)
	port, err := srv.Start()
	if err != nil {
		t.Fatalf("start multilingual server: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	langCfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n" +
		"\n[languages]\n" +
		"  [languages.en]\n    label = \"English\"\n    locale = \"en-US\"\n    weight = 1\n" +
		"  [languages.de]\n    label = \"Deutsch\"\n    locale = \"de-DE\"\n    weight = 2\n" +
		"  [languages.fr]\n    locale = \"fr-FR\"\n    weight = 3\n"

	siteDir := filepath.Join(tmpDir, "site")
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                    testkit.BaseConfig(langCfg, fmt.Sprintf("http://127.0.0.1:%d/", port)),
		"content/_global/index.md":     "+++\nheadless = true\n+++\n",
		"content/_global/nav.md":       "+++\nfragment = \"nav\"\nweight = 10\nsearch = true\n[asset]\n  text = \"BRAND\"\n+++\n",
		"content/_index.md":            "+++\ntitle = \"Home\"\n+++\n",
		"content/_index.de.md":         "+++\ntitle = \"Start\"\n+++\n",
		"content/_index.fr.md":         "+++\ntitle = \"Accueil\"\n+++\n",
		"content/about/index.md":       "+++\ntitle = \"About\"\n+++\n",
		"content/about/index.de.md":    "+++\ntitle = \"Ueber\"\n+++\n",
		"content/about/index.fr.md":    "+++\ntitle = \"A propos\"\n+++\n",
		"content/about/content.md":     "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ABOUT_EN\"\n+++\nUniqueEnglishAboutTerm\n",
		"content/about/content.de.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ABOUT_DE\"\n+++\nEinzigartigerDeutscherBegriff\n",
		"content/about/content.fr.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ABOUT_FR\"\n+++\n",
		"content/only-en/index.md":     "+++\ntitle = \"Only EN\"\n+++\n",
		"content/only-en/content.md":   "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ONLY_EN\"\n+++\n",
	}, map[string][]byte{"static/favicon.ico": testkit.ICO1x1})

	if _, err := testkit.RunHugo(siteDir, []string{"--destination", pubDir}, nil); err != nil {
		t.Fatalf("build multilingual browser site: %v", err)
	}
	return srv
}

func TestMultilingualBrowserE2E(t *testing.T) {
	mlServer := buildMultilingualBrowserSite(t)

	t.Run("LanguageSwitcherStaysOnPageLabelsAndHidesUntranslated", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, mlServer)
		b.Visit("/about/")
		b.WaitCount(".navbar-nav.mr-2", 1)

		type langBtn struct {
			Text string `json:"text"`
			Href string `json:"href"`
		}
		var btns []langBtn
		b.Eval(`Array.from(document.querySelectorAll('#navbarCollapse a.btn.btn-secondary.mr-1.my-2'))
			.map(a => ({ text: a.textContent.trim(), href: a.getAttribute('href') }))`, &btns)
		wantEN := []langBtn{
			{Text: "Deutsch", Href: "/de/about/"},
			{Text: "fr", Href: "/fr/about/"},
		}
		if !reflect.DeepEqual(btns, wantEN) {
			t.Fatalf("EN about language buttons = %+v, want %+v", btns, wantEN)
		}

		b.Click(`#navbarCollapse a.btn.btn-secondary[href="/de/about/"]`)
		b.WaitUntil("window.location.pathname === '/de/about/' and readyState === complete", 0, func() (bool, string) {
			var st struct {
				Path  string `json:"path"`
				Ready string `json:"ready"`
			}
			b.Eval(`({ path: window.location.pathname, ready: document.readyState })`, &st)
			return st.Path == "/de/about/" && st.Ready == "complete", fmt.Sprintf("path=%q ready=%q", st.Path, st.Ready)
		})

		var deBtns []langBtn
		b.Eval(`Array.from(document.querySelectorAll('#navbarCollapse a.btn.btn-secondary.mr-1.my-2'))
			.map(a => ({ text: a.textContent.trim(), href: a.getAttribute('href') }))`, &deBtns)
		wantDE := []langBtn{
			{Text: "English", Href: "/about/"},
			{Text: "fr", Href: "/fr/about/"},
		}
		if !reflect.DeepEqual(deBtns, wantDE) {
			t.Fatalf("DE about language buttons = %+v, want %+v", deBtns, wantDE)
		}
		b.WaitTextContains("body", "ABOUT_DE")

		b.Visit("/only-en/")
		b.WaitCount("#navbarCollapse a.btn.btn-secondary", 0)
	})

	t.Run("SubpageLiveSearchFetchesLanguageIndexJSON", func(t *testing.T) {
		b := testkit.NewSession(t, sharedDriver, mlServer)
		b.Visit("/de/about/")
		b.WaitCount("#search-query-nav", 1)

		b.Eval(`(() => {
			window.__fetchUrls = [];
			const origFetch = window.fetch;
			window.fetch = function(input, init) {
				window.__fetchUrls.push(String(typeof input === 'string' ? input : input.url));
				return origFetch.call(this, input, init);
			};
		})()`, nil)
		b.Type("#search-query-nav", "Einzigartiger")
		b.WaitCountGreaterThan("#search-results-nav .result", 0)

		var urls []string
		b.Eval("window.__fetchUrls", &urls)
		if !slices.Contains(urls, "/de/index.json") {
			t.Fatalf("/de/about/ search did not fetch /de/index.json: %v", urls)
		}
		for _, u := range urls {
			if strings.HasSuffix(u, "/de/about/index.json") {
				t.Fatalf("/de/about/ search unexpectedly fetched %s", u)
			}
		}
		b.WaitTextContains("#search-results-nav", "Ueber")
	})
}

func TestMultilingualContentDirBrowserE2E(t *testing.T) {
	tmpDir := t.TempDir()
	pubDir := filepath.Join(tmpDir, "public")
	if err := os.MkdirAll(pubDir, 0o755); err != nil {
		t.Fatal(err)
	}

	srv := testkit.NewLocalServer(pubDir)
	port, err := srv.Start()
	if err != nil {
		t.Fatalf("start contentDir server: %v", err)
	}
	t.Cleanup(func() { _ = srv.Stop() })

	langCfg := "\n[outputs]\n  home = [\"HTML\", \"JSON\"]\n" +
		"\n[languages]\n" +
		"  [languages.en]\n    label = \"English\"\n    locale = \"en-US\"\n    contentDir = \"content/en\"\n    weight = 1\n" +
		"  [languages.de]\n    label = \"Deutsch\"\n    locale = \"de-DE\"\n    contentDir = \"content/de\"\n    weight = 2\n"

	siteDir := filepath.Join(tmpDir, "site")
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"hugo.toml":                    testkit.BaseConfig(langCfg, fmt.Sprintf("http://127.0.0.1:%d/", port)),
		"content/en/_global/index.md":  "+++\nheadless = true\n+++\n",
		"content/en/_global/nav.md":    "+++\nfragment = \"nav\"\nweight = 10\nsearch = true\n[asset]\n  text = \"BRAND\"\n+++\n",
		"content/en/_index.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/de/_index.md":         "+++\ntitle = \"Start\"\n+++\n",
		"content/en/about/index.md":    "+++\ntitle = \"About\"\n+++\n",
		"content/en/about/content.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ABOUT_EN\"\n+++\nContentDirEnglishTerm\n",
		"content/de/about/index.md":    "+++\ntitle = \"Ueber\"\n+++\n",
		"content/de/about/content.md":  "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ABOUT_DE\"\n+++\nContentDirDeutscherBegriff\n",
	}, map[string][]byte{"static/favicon.ico": testkit.ICO1x1})

	if _, err := testkit.RunHugo(siteDir, []string{"--destination", pubDir}, nil); err != nil {
		t.Fatalf("build contentDir multilingual site: %v", err)
	}

	b := testkit.NewSession(t, sharedDriver, srv)
	b.Visit("/about/")
	b.WaitTextContains("body", "ABOUT_EN")
	b.Click(`#navbarCollapse a.btn.btn-secondary[href="/de/about/"]`)
	b.WaitUntil("window.location.pathname === '/de/about/'", 0, func() (bool, string) {
		var p string
		b.Eval("window.location.pathname", &p)
		return p == "/de/about/", p
	})
	b.WaitTextContains("body", "ABOUT_DE")

	b.Type("#search-query-nav", "ContentDirDeutscherBegriff")
	b.WaitCountGreaterThan("#search-results-nav .result", 0)
	b.WaitTextContains("#search-results-nav", "Ueber")
}
