package compat

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

type navLangBtn struct {
	text string
	href string
	role string
}

func navSummary(t *testing.T, html string) (*testkit.HTMLNode, []navLangBtn) {
	t.Helper()
	dom := testkit.ParseHTML(html)
	nav := dom.FindOne(testkit.Query{Tag: "nav", ID: "nav"})
	if nav == nil {
		t.Fatal("missing nav#nav")
	}
	collapse := nav.FindOne(testkit.Query{Tag: "div", ID: "navbarCollapse"})
	if collapse == nil {
		t.Fatal("missing #navbarCollapse")
	}
	var btns []navLangBtn
	for _, a := range collapse.FindAll(testkit.Query{Tag: "a", Class: "btn-secondary"}) {
		btns = append(btns, navLangBtn{
			text: strings.TrimSpace(a.Text()),
			href: a.Attr("href"),
			role: a.Attr("role"),
		})
	}
	return nav, btns
}

func buildIsolatedNav(t *testing.T, multilingual bool) string {
	t.Helper()
	siteDir := testkit.NewSiteDir(t)
	cfg := "baseURL = \"https://example.invalid/\"\ndisableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n"
	if multilingual {
		cfg += "[languages.de]\nlocale = \"de-DE\"\nweight = 1\n[languages.en]\nlocale = \"en-US\"\nweight = 2\n"
	}
	testkit.CopyThemePartial(t, siteDir, "fragments/nav.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/is-anchor.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/menu-url.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/url.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/js-disabled.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/sanitize-id.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/claim-id.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/bg-is-light.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/color-yiq.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/relpath.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/safe-str.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/safe-bg.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/plain-text.html")
	files := map[string]string{
		"config.toml":        cfg,
		"layouts/index.html": `{{- partial "fragments/nav.html" (dict "self" . "page_scratch" .Store "root" . "Site" .Site "Params" (dict "asset" (dict "text" "Synthetic")) "Name" "nav") -}}`,
		"content/_index.md":  "+++\ntitle = 'Synthetic'\n+++\n",
	}
	if multilingual {
		files["content/_index.de.md"] = "+++\ntitle = 'Deutsch'\n+++\n"
	}
	testkit.WriteSiteFiles(t, siteDir, files, nil)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	return filepath.Join(siteDir, "public")
}

func TestNavigationOneLanguage(t *testing.T) {
	t.Parallel()

	pub := buildIsolatedNav(t, false)
	nav, btns := navSummary(t, testkit.ReadPublicFile(t, pub, "index.html"))
	toggler := nav.FindOne(testkit.Query{Tag: "button", Class: "navbar-toggler"})
	collapse := nav.FindOne(testkit.Query{Tag: "div", ID: "navbarCollapse"})
	brand := nav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"})
	if toggler == nil || toggler.Attr("aria-expanded") != "false" ||
		!collapse.HasClass("collapse") || collapse.HasClass("show") ||
		brand == nil || brand.Attr("href") != "/" || strings.TrimSpace(brand.Text()) != "Synthetic" ||
		len(btns) != 0 {
		t.Fatalf("unexpected single-language nav: btns=%v", btns)
	}
}

func TestNavigationSubpageBrandLinkAndImageAsset(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.CopyThemePartial(t, siteDir, "fragments/nav.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/is-anchor.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/menu-url.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/url.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/js-disabled.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/sanitize-id.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/claim-id.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/bg-is-light.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/color-yiq.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/relpath.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/image.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/safe-str.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/safe-bg.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/plain-text.html")
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.toml":                  "baseURL = \"https://example.invalid/\"\ndisableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n",
		"static/images/logo.svg":       testkit.SVGSample,
		"layouts/_default/single.html": `{{- partial "fragments/nav.html" (dict "self" . "page_scratch" .Store "root" . "Site" .Site "Params" (dict "asset" (dict "image" "logo.svg" "text" "Synthetic")) "Name" "nav") -}}`,
		"layouts/index.html":           "Home",
		"content/_index.md":            "+++\ntitle = 'Home'\n+++\n",
		"content/imprint/index.md":     "+++\ntitle = 'Imprint'\n+++\n",
	}, nil)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	pub := filepath.Join(siteDir, "public")
	nav, btns := navSummary(t, testkit.ReadPublicFile(t, pub, "imprint/index.html"))
	brand := nav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"})
	img := brand.FindOne(testkit.Query{Tag: "img"})
	collapse := nav.FindOne(testkit.Query{Tag: "div", ID: "navbarCollapse"})
	if brand.Attr("href") != "/" || img == nil || img.Attr("src") != "/images/logo.svg" ||
		img.Attr("alt") != "Synthetic" || img.Attr("height") != "35" ||
		!collapse.HasClass("collapse") || collapse.HasClass("show") || len(btns) != 0 {
		t.Fatal("unexpected subpage nav brand/image")
	}
}

func TestNavigationTwoLanguages(t *testing.T) {
	t.Parallel()

	pub := buildIsolatedNav(t, true)
	enNav, enBtns := navSummary(t, testkit.ReadPublicFile(t, pub, "index.html"))
	deNav, deBtns := navSummary(t, testkit.ReadPublicFile(t, pub, "de/index.html"))

	if enNav.FindOne(testkit.Query{Tag: "ul", Class: "navbar-nav"}) == nil ||
		enNav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}).Attr("href") != "/" ||
		!slices.Equal(enBtns, []navLangBtn{{text: "de", href: "/de/"}}) {
		t.Fatalf("unexpected EN nav: %v", enBtns)
	}
	if deNav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}).Attr("href") != "/de/" ||
		!slices.Equal(deBtns, []navLangBtn{{text: "en", href: "/"}}) {
		t.Fatalf("unexpected DE nav: %v", deBtns)
	}
}

func TestNavigationStaysOnCurrentPageLabelsAndUntranslated(t *testing.T) {
	t.Parallel()

	siteDir := testkit.NewSiteDir(t)
	testkit.CopyThemePartial(t, siteDir, "fragments/nav.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/is-anchor.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/menu-url.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/url.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/js-disabled.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/sanitize-id.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/claim-id.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/bg-is-light.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/color-yiq.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/relpath.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/search-result-template.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/text-color.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/safe-str.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/safe-bg.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/plain-text.html")
	navTpl := `{{- partial "fragments/nav.html" (dict "self" . "page_scratch" .Store "root" . "Site" .Site "Params" (dict "search" true "asset" (dict "text" "Synthetic")) "Name" "nav") -}}`
	testkit.WriteSiteFiles(t, siteDir, map[string]string{
		"config.toml": "baseURL = \"https://example.invalid/sub/\"\n" +
			"defaultContentLanguage = \"en\"\n" +
			"disableKinds = [\"rss\", \"sitemap\", \"taxonomy\", \"term\"]\n" +
			"[languages.en]\n  label = \"English\"\n  locale = \"en-US\"\n  weight = 1\n" +
			"[languages.de]\n  label = \"Deutsch\"\n  locale = \"de-DE\"\n  weight = 2\n" +
			"[languages.fr]\n  locale = \"fr-FR\"\n  weight = 3\n",
		"layouts/index.html":           navTpl,
		"layouts/_default/single.html": navTpl,
		"content/_index.md":            "+++\ntitle = 'Home'\n+++\n",
		"content/_index.de.md":         "+++\ntitle = 'Start'\n+++\n",
		"content/_index.fr.md":         "+++\ntitle = 'Accueil'\n+++\n",
		"content/about/index.md":       "+++\ntitle = 'About'\n+++\n",
		"content/about/index.de.md":    "+++\ntitle = 'Ueber'\n+++\n",
		"content/about/index.fr.md":    "+++\ntitle = 'A propos'\n+++\n",
		"content/partial/index.md":     "+++\ntitle = 'Partial'\n+++\n",
		"content/partial/index.de.md":  "+++\ntitle = 'Teilweise'\n+++\n",
		"content/only-en/index.md":     "+++\ntitle = 'Only EN'\n+++\n",
	}, nil)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	pub := filepath.Join(siteDir, "public")

	aboutEN := testkit.ReadPublicFile(t, pub, "about/index.html")
	aboutENNav, aboutENBtns := navSummary(t, aboutEN)
	if aboutENNav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}).Attr("href") != "/sub/" ||
		!strings.Contains(aboutEN, `indexUrl: "/sub/index.json"`) ||
		!slices.Equal(aboutENBtns, []navLangBtn{
			{text: "Deutsch", href: "/sub/de/about/"},
			{text: "fr", href: "/sub/fr/about/"},
		}) {
		t.Fatalf("unexpected about EN nav: %v", aboutENBtns)
	}

	aboutDE := testkit.ReadPublicFile(t, pub, "de/about/index.html")
	aboutDENav, aboutDEBtns := navSummary(t, aboutDE)
	if aboutDENav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}).Attr("href") != "/sub/de/" ||
		!strings.Contains(aboutDE, `indexUrl: "/sub/de/index.json"`) ||
		!slices.Equal(aboutDEBtns, []navLangBtn{
			{text: "English", href: "/sub/about/"},
			{text: "fr", href: "/sub/fr/about/"},
		}) {
		t.Fatalf("unexpected about DE nav: %v", aboutDEBtns)
	}

	aboutFR := testkit.ReadPublicFile(t, pub, "fr/about/index.html")
	aboutFRNav, aboutFRBtns := navSummary(t, aboutFR)
	if aboutFRNav.FindOne(testkit.Query{Tag: "a", Class: "navbar-brand"}).Attr("href") != "/sub/fr/" ||
		!strings.Contains(aboutFR, `indexUrl: "/sub/fr/index.json"`) ||
		!slices.Equal(aboutFRBtns, []navLangBtn{
			{text: "English", href: "/sub/about/"},
			{text: "Deutsch", href: "/sub/de/about/"},
		}) {
		t.Fatalf("unexpected about FR nav: %v", aboutFRBtns)
	}

	_, partialBtns := navSummary(t, testkit.ReadPublicFile(t, pub, "partial/index.html"))
	if !slices.Equal(partialBtns, []navLangBtn{{text: "Deutsch", href: "/sub/de/partial/"}}) {
		t.Fatalf("unexpected partial nav: %v", partialBtns)
	}

	_, onlyENBtns := navSummary(t, testkit.ReadPublicFile(t, pub, "only-en/index.html"))
	if len(onlyENBtns) != 0 {
		t.Fatalf("expected 0 buttons on untranslated page, got %v", onlyENBtns)
	}
}
