package compat

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/okkur/syna/_tests/internal/testkit"
)

func setupLanguageFixture(t *testing.T, withGlobals bool) string {
	t.Helper()
	siteDir := testkit.NewSiteDir(t)
	testkit.CopyThemePartial(t, siteDir, "helpers/fragments.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/deprecation-warning.html")
	testkit.CopyThemePartial(t, siteDir, "helpers/normalize-fragment-name.html")

	files := map[string]string{
		"config.toml": `baseURL = "https://example.invalid/"
defaultContentLanguage = "de"
defaultContentLanguageInSubdir = true
disableKinds = ["rss", "sitemap", "taxonomy", "term"]
[languages.de]
locale = "de-DE"
weight = 1
[languages.en]
locale = "en-US"
weight = 2
[params]
defaultContentLanguage = "de"
`,
		"layouts/index.html": "Synthetic home.\n",
		"layouts/_default/single.html": `{{- .Store.Set "layout_info" (dict "root" . "real_page" . "page" .) -}}
{{- partial "helpers/fragments.html" (dict "page_scratch" .Store) -}}
{{- $markers := slice -}}
{{- range .Store.Get "page_fragments" -}}
  {{- $markers = $markers | append .Params.marker -}}
{{- end -}}
{{- $markers | jsonify -}}
`,
		"content/_index.md":    "+++\ntitle = \"Deutsch\"\n+++\n",
		"content/_index.en.md": "+++\ntitle = \"English\"\n+++\n",
	}

	dirs := []string{"page"}
	if withGlobals {
		dirs = []string{"_global", "page"}
	}
	for _, dir := range dirs {
		meta := `title = "Synthetic page"`
		if dir == "_global" {
			meta = "headless = true"
		}
		for _, suffix := range []string{"", ".en"} {
			files[fmt.Sprintf("content/%s/index%s.md", dir, suffix)] = fmt.Sprintf("+++\n%s\n+++\n", meta)
		}
	}

	frags := []struct{ path, marker string }{
		{"page/localized.md", "local-de"},
		{"page/localized.en.md", "local-en"},
	}
	if withGlobals {
		frags = append(frags,
			struct{ path, marker string }{"_global/translated.md", "global-de"},
			struct{ path, marker string }{"_global/translated.en.md", "global-en"},
			struct{ path, marker string }{"_global/fallback.md", "global-fallback"},
		)
	}
	for _, f := range frags {
		files["content/"+f.path] = fmt.Sprintf("+++\nfragment = \"content\"\nmarker = %q\n+++\nSynthetic fragment.\n", f.marker)
	}
	testkit.WriteSiteFiles(t, siteDir, files, nil)
	return siteDir
}

func readJSONStrings(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal %s (%q): %v", path, string(raw), err)
	}
	return out
}

func TestLanguageSelection(t *testing.T) {
	t.Parallel()

	siteDir := setupLanguageFixture(t, false)
	if _, _, err := testkit.RunHugoOpts(siteDir, testkit.RunOptions{SkipTheme: true}); err != nil {
		t.Fatalf("hugo build failed: %v", err)
	}
	de := readJSONStrings(t, filepath.Join(siteDir, "public", "de", "page", "index.html"))
	en := readJSONStrings(t, filepath.Join(siteDir, "public", "en", "page", "index.html"))
	if !slices.Equal(de, []string{"local-de"}) || !slices.Equal(en, []string{"local-en"}) {
		t.Fatalf("language selection de=%v en=%v", de, en)
	}
}

var (
	reI18nID    = regexp.MustCompile(`(?m)^- id:\s*(\S+)`)
	reI18nEntry = regexp.MustCompile(`(?m)^- id:\s*(\S+)\s*\n\s*translation:\s*(?:"([^"]*)"|'([^']*)')`)
)

func loadI18nFile(t *testing.T, path string) map[string]string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	text := string(raw)
	rawIDs := reI18nID.FindAllStringSubmatch(text, -1)
	seen := make(map[string]bool, len(rawIDs))
	for _, m := range rawIDs {
		if seen[m[1]] {
			t.Fatalf("duplicate i18n key %q in %s", m[1], filepath.Base(path))
		}
		seen[m[1]] = true
	}
	parsed := make(map[string]string, len(rawIDs))
	for _, m := range reI18nEntry.FindAllStringSubmatch(text, -1) {
		val := m[2]
		if val == "" && m[3] != "" {
			val = m[3]
		}
		parsed[m[1]] = val
	}
	if len(parsed) != len(rawIDs) {
		t.Fatalf("failed to parse all entries in %s: parsed=%d raw=%d", filepath.Base(path), len(parsed), len(rawIDs))
	}
	return parsed
}

func TestAllI18nLocaleFilesValidAndConsistent(t *testing.T) {
	t.Parallel()

	i18nDir := filepath.Join(testkit.RepoRoot(), "i18n")
	stems := testkit.DiscoverI18nLocales(t)
	if !slices.Contains(stems, "en") || len(stems) < 7 {
		t.Fatalf("expected at least 7 i18n locales including en, got %v", stems)
	}
	rePlaceholder := regexp.MustCompile(`\{[a-zA-Z0-9_]+\}`)
	extractPlaceholders := func(s string) []string {
		ms := rePlaceholder.FindAllString(s, -1)
		slices.Sort(ms)
		return ms
	}

	enMap := loadI18nFile(t, filepath.Join(i18nDir, "en.yaml"))
	enShared := make(map[string]bool, len(enMap))
	for k := range enMap {
		if k != "en" {
			enShared[k] = true
		}
	}
	if len(enShared) == 0 {
		t.Fatal("en.yaml has no shared keys")
	}

	for _, lang := range stems {
		localeFile := filepath.Join(i18nDir, lang+".yaml")
		t.Run(lang, func(t *testing.T) {
			localeMap := loadI18nFile(t, localeFile)
			if _, ok := localeMap[lang]; !ok {
				t.Fatalf("%s missing own language key %q", filepath.Base(localeFile), lang)
			}
			for k, v := range localeMap {
				if len(v) == 0 {
					t.Fatalf("empty translation for %q in %s", k, filepath.Base(localeFile))
				}
				if k != lang && !enShared[k] {
					t.Fatalf("unknown key %q in %s", k, filepath.Base(localeFile))
				}
				if k != lang {
					wantPH := extractPlaceholders(enMap[k])
					gotPH := extractPlaceholders(v)
					if !slices.Equal(gotPH, wantPH) {
						t.Errorf("%s key %q placeholders = %v, want %v (en=%q, %s=%q)",
							filepath.Base(localeFile), k, gotPH, wantPH, enMap[k], lang, v)
					}
				}
			}
			for k := range enShared {
				if _, ok := localeMap[k]; !ok {
					t.Fatalf("%s missing key %q compared to en.yaml", filepath.Base(localeFile), k)
				}
			}
		})
	}
}

func TestAllLocalesRenderAllI18nFragmentsWithoutWarnings(t *testing.T) {
	t.Parallel()

	locales := testkit.DiscoverI18nLocales(t)
	i18nFrags := testkit.DiscoverFragmentsMatching(t, "i18n")

	fragFixtures := map[string]func(prefix string) map[string]string{
		"404": func(p string) map[string]string {
			return map[string]string{"content/_global/404.md": "+++\nfragment = \"404\"\nweight = 10\n+++\n"}
		},
		"bitcoin-lightning": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"bitcoin-lightning\"\nweight = 15\naddress = \"tips@example.com\"\n[user_input]\n  default = 1000\n+++\n"}
		},
		"carousel": func(p string) map[string]string {
			return map[string]string{
				p + ".md":    "+++\nfragment = \"carousel\"\nweight = 20\n+++\n",
				p + "/s1.md": "+++\nweight = 10\ntitle = \"S1\"\n+++\n",
				p + "/s2.md": "+++\nweight = 20\ntitle = \"S2\"\n+++\n",
			}
		},
		"contact": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"contact\"\nweight = 25\nemail = \"info@example.test\"\n[fields.name]\n[fields.email]\n[fields.phone]\n[fields.message]\n+++\n"}
		},
		"copyright": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"copyright\"\nweight = 90\nattribution = true\n+++\n"}
		},
		"editor": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"editor\"\nweight = 30\n+++\n"}
		},
		"embed": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"embed\"\nweight = 32\nmedia_source = \"https://example.test/v\"\n+++\n"}
		},
		"events": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"events\"\nweight = 35\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n"}
		},
		"issues": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"issues\"\nweight = 37\nrepo = \"okkur/syna\"\nprepopulate = false\n+++\n"}
		},
		"graph": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"graph\"\nweight = 40\n+++\n"}
		},
		"list": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"list\"\nweight = 45\nsection = \"docs\"\ncollapsible = true\nread_more = true\n+++\n"}
		},
		"member": func(p string) map[string]string {
			return map[string]string{
				p + ".md":    "+++\nfragment = \"member\"\nweight = 50\n+++\n",
				p + "/m1.md": "+++\nweight = 10\ntitle = \"M1\"\nlives_in = \"City\"\nreports_to = \"Lead\"\n+++\n",
			}
		},
		"nav": func(p string) map[string]string {
			return map[string]string{"content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\nscroll_to_top = true\n[asset]\n  text = \"Brand\"\n[repo_button]\n  url = \"https://github.com/okkur/syna\"\n[breadcrumb]\n  display = true\n  level = 0\n+++\n"}
		},
		"portfolio": func(p string) map[string]string {
			return map[string]string{
				p + ".md":    "+++\nfragment = \"portfolio\"\nweight = 52\n+++\n",
				p + "/p1.md": "+++\nweight = 10\ntitle = \"Port1\"\n+++\nDesc\n",
			}
		},
		"pricing": func(p string) map[string]string {
			return map[string]string{
				p + ".md":    "+++\nfragment = \"pricing\"\nweight = 53\n+++\n",
				p + "/p1.md": "+++\nweight = 10\ntitle = \"Plan1\"\nprice = \"$10\"\n+++\n",
			}
		},
		"react-portal": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"react-portal\"\nweight = 54\n+++\n"}
		},
		"repositories": nil, // requires live/mock HTTP endpoint; tested in repositories_test.go
		"search": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"search\"\nweight = 55\n+++\n"}
		},
		"section_nav": func(p string) map[string]string {
			return map[string]string{"content/docs/a/snav.md": "+++\nfragment = \"section_nav\"\nweight = 20\n+++\n"}
		},
		"stats": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"stats\"\nweight = 60\n[[metrics]]\n  value = \"1\"\n  label = \"M\"\n  trend = \"+1\"\n  trend_direction = \"up\"\n[[metrics]]\n  value = \"2\"\n  label = \"N\"\n  trend = \"-1\"\n  trend_direction = \"down\"\n[[metrics]]\n  value = \"3\"\n  label = \"Z\"\n  trend = \"0\"\n  trend_direction = \"neutral\"\n+++\n"}
		},
		"stripe": func(p string) map[string]string {
			return map[string]string{p + ".md": "+++\nfragment = \"stripe\"\nweight = 65\npublishable_key = \"pk_test_1\"\nbuy_button_id = \"buy_btn_1\"\n+++\n"}
		},
		"toc": func(p string) map[string]string {
			return map[string]string{
				"content/_index/body.md": "+++\nfragment = \"content\"\nweight = 5\ntitle = \"Body\"\n+++\n## One\n\nA\n\n## Two\n\nB\n",
				p + ".md":                "+++\nfragment = \"toc\"\nweight = 70\ncontent = \"body.md\"\n+++\n",
			}
		},
	}
	for _, f := range i18nFrags {
		if _, known := fragFixtures[f]; !known {
			t.Fatalf("fragment %q uses i18n but is not registered in TestAllLocalesRenderAllI18nFragmentsWithoutWarnings", f)
		}
	}

	var langCfg strings.Builder
	langCfg.WriteString("\ndefaultContentLanguageInSubdir = true\n[pagination]\n  pagerSize = 1\n[languages]\n")
	for i, lang := range locales {
		fmt.Fprintf(&langCfg, "  [languages.%s]\n    weight = %d\n", lang, i+1)
	}

	files := map[string]string{
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_index/index.md":  "+++\nheadless = true\n+++\n",
		"content/docs/_index.md":   "+++\ntitle = \"Docs\"\n+++\n",
		"content/docs/a/index.md":  "+++\ntitle = \"Doc A\"\nweight = 10\n+++\nA\n",
		"content/docs/b/index.md":  "+++\ntitle = \"Doc B\"\nweight = 20\n+++\nB\n",
	}
	for _, lang := range locales {
		files["content/_index."+lang+".md"] = "+++\ntitle = \"Home " + lang + "\"\n+++\n"
	}
	for _, f := range i18nFrags {
		fn := fragFixtures[f]
		if fn == nil {
			continue
		}
		safe := strings.ReplaceAll(f, "-", "_")
		for k, v := range fn("content/_index/" + safe) {
			files[k] = v
		}
	}

	// BuildSite fails on ANY Hugo warning, including missing i18n translations from --printI18nWarnings.
	pub := testkit.BuildSite(t, files,
		testkit.WithExtraConfig(langCfg.String()),
		testkit.WithArgs("--printI18nWarnings"),
	)
	for _, lang := range locales {
		page404 := lang + "/404.html"
		if lang == "en" {
			page404 = "404.html"
		}
		for _, page := range []string{lang + "/index.html", page404} {
			html := testkit.ReadPublicFile(t, pub, page)
			testkit.AssertBalancedHTML(t, html, page)
			testkit.AssertNoBadArtifacts(t, html, page)
		}
	}
}

func TestRussianI18nTranslations(t *testing.T) {
	t.Parallel()

	i18nDir := filepath.Join(testkit.RepoRoot(), "i18n")
	enMap := loadI18nFile(t, filepath.Join(i18nDir, "en.yaml"))
	ruMap := loadI18nFile(t, filepath.Join(i18nDir, "ru.yaml"))
	if ruMap["ru"] != "Русский" {
		t.Fatalf("ru key = %q, want Русский", ruMap["ru"])
	}
	if len(ruMap) != len(enMap) {
		t.Fatalf("ru key count = %d, want %d", len(ruMap), len(enMap))
	}

	cfg := fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"Syna RU Test\"\n"+
			"theme = %q\n"+
			"locale = \"ru-RU\"\n"+
			"defaultContentLanguage = \"ru\"\n"+
			"disableKinds = [\"rss\", \"taxonomy\"]\n"+
			"[pagination]\n  pagerSize = 1\n"+
			"[languages]\n"+
			"  [languages.ru]\n    locale = \"ru-RU\"\n    weight = 1\n"+
			"  [languages.en]\n    locale = \"en-US\"\n    weight = 2\n"+
			"[params]\n  name = \"SynaOrg\"\n  defaultContentLanguage = \"ru\"\n"+
			"[params.custom]\n  favicon = \"favicon.ico\"\n",
		filepath.Base(testkit.RepoRoot()),
	)

	files := map[string]string{
		"hugo.toml":                cfg,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 10\nsearch = true\n" +
			"[asset]\n  text = \"SYNA_RU\"\n[repo_button]\n  url = \"https://github.com/okkur/syna\"\n+++\n",
		"content/_global/404.md":       "+++\nfragment = \"404\"\nweight = 20\n+++\n",
		"content/_global/copyright.md": "+++\nfragment = \"copyright\"\nweight = 90\nattribution = true\n+++\n",
		"content/_index.md":            "+++\ntitle = \"Главная\"\n+++\n",
		"content/_index.en.md":         "+++\ntitle = \"Home\"\n+++\n",
		"content/_index/index.md":      "+++\nheadless = true\n+++\n",
		"content/_index/index.en.md":   "+++\nheadless = true\n+++\n",
		"content/_index/contact.md": "+++\nfragment = \"contact\"\nweight = 30\nemail = \"info@example.test\"\n" +
			"[fields.name]\n  text = \"Имя\"\n[fields.email]\n  text = \"Email\"\n" +
			"[fields.phone]\n  text = \"Телефон\"\n[fields.message]\n  text = \"Сообщение\"\n+++\n",
		"content/_index/member.md":      "+++\nfragment = \"member\"\nweight = 40\ntitle = \"Команда\"\n+++\n",
		"content/_index/member/ivan.md": "+++\nweight = 10\ntitle = \"Иван\"\nlives_in = \"Москве\"\nreports_to = \"Директору\"\n+++\n",
		"content/_index/stripe.md": "+++\nfragment = \"stripe\"\nweight = 50\ntitle = \"Оплата\"\n" +
			"publishable_key = \"pk_test_123\"\nbuy_button_id = \"buy_btn_123\"\nproduct = \"Widget\"\n+++\n",
		"content/posts/_index.md":       "+++\ntitle = \"Записи\"\n+++\n",
		"content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
		"content/posts/_index/list.md":  "+++\nfragment = \"list\"\nweight = 20\nread_more = true\ncollapsible = false\n+++\n",
	}
	for idx := 1; idx <= 3; idx++ {
		files[fmt.Sprintf("content/posts/p%d.md", idx)] = fmt.Sprintf("+++\nfragment = \"content\"\ntitle = \"Пост %d\"\nweight = %d\n+++\nТекст %d\n", idx, idx, idx)
	}

	pub := testkit.BuildSite(t, files, testkit.WithArgs("--printI18nWarnings"))
	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	for _, want := range []string{
		`<html lang="ru-RU">`,
		"Найти...",
		"Поиск",
		"Звезда",
		"Наверх",
		"Введите слово или фразу выше",
		"Ничего не найдено",
		"Введите своё имя",
		"Введите свой email",
		"Введите номер телефона",
		"Введите сообщение",
		"Благодарим за обращение",
		"Сообщение не может быть отправлено, так как JavaScript отключён. Пожалуйста, свяжитесь с нами тут:",
		"Отправить",
		"Живёт в",
		"Отчитывается перед",
		"Для загрузки оплаты Stripe требуется JavaScript.",
		"© Все права защищены",
		"Веб-сайт сделан с помощью",
		`href="/en/"`,
	} {
		if !strings.Contains(homeHTML, want) {
			t.Fatalf("RU home missing %q", want)
		}
	}
	if strings.Contains(homeHTML, "by SynaOrg") {
		t.Fatal("RU home should not contain English 'by SynaOrg'")
	}

	homeDOM := testkit.ParseHTML(homeHTML)
	if homeDOM.FindOne(testkit.Query{Tag: "input", ID: "search-query-nav"}).Attr("placeholder") != "Найти..." ||
		homeDOM.FindOne(testkit.Query{Tag: "button", Attrs: map[string]string{"title": "Поиск"}}) == nil ||
		homeDOM.FindOne(testkit.Query{Tag: "div", Class: "scroll-to-top"}).Attr("title") != "Наверх" ||
		strings.TrimSpace(homeDOM.FindOne(testkit.Query{Tag: "a", Attrs: map[string]string{"href": "https://github.com/okkur/syna"}}).Text()) != "Звезда" {
		t.Fatal("unexpected RU nav/search/scroll DOM attributes")
	}
	contactSec := homeDOM.FindOne(testkit.Query{Tag: "section", ID: "contact"})
	if contactSec.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "name"}}).Attr("data-validation-error-msg") != "Введите своё имя" ||
		contactSec.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "email"}}).Attr("data-validation-error-msg") != "Введите свой email" ||
		contactSec.FindOne(testkit.Query{Tag: "input", Attrs: map[string]string{"name": "phone"}}).Attr("data-validation-error-msg") != "Введите номер телефона" ||
		contactSec.FindOne(testkit.Query{Tag: "textarea", Attrs: map[string]string{"name": "message"}}).Attr("data-validation-error-msg") != "Введите сообщение" {
		t.Fatal("unexpected RU contact validation error messages")
	}

	notFoundHTML := testkit.ReadPublicFile(t, pub, "404.html")
	for _, want := range []string{"Страница не найдена", "Запрошенная страница не найдена", "Вы можете вернуться на главную страницу", "На главную"} {
		if !strings.Contains(notFoundHTML, want) {
			t.Fatalf("RU 404.html missing %q", want)
		}
	}

	postsP2HTML := testkit.ReadPublicFile(t, pub, "posts/page/2/index.html")
	for _, want := range []string{"Читать далее...", "Первая", "Предыдущая", "(текущая)", "Следующая", "Последняя"} {
		if !strings.Contains(postsP2HTML, want) {
			t.Fatalf("RU posts/page/2 missing %q", want)
		}
	}
}

func TestAllTemplateReferencedI18nKeysExistInEnglishLocale(t *testing.T) {
	t.Parallel()

	root := testkit.RepoRoot()
	enMap := loadI18nFile(t, filepath.Join(root, "i18n", "en.yaml"))
	reComment := regexp.MustCompile(`(?s)\{\{-?\s*/\*.*?\*/\s*-?\}\}`)
	reI18n := regexp.MustCompile(`\bi18n\s+"([^"]+)"`)
	reDisallowedI18n := []*regexp.Regexp{
		regexp.MustCompile(`\bT\s+"`),
		regexp.MustCompile(`\blang\.Translate\b`),
		regexp.MustCompile(`\bi18n\s+[^"\s]`),
	}

	found := make(map[string]bool)
	layoutsDir := filepath.Join(root, "layouts")
	if err := filepath.WalkDir(layoutsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".html" {
			return err
		}
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		stripped := reComment.ReplaceAllString(string(raw), "")
		rel, _ := filepath.Rel(layoutsDir, path)
		for _, reBad := range reDisallowedI18n {
			if reBad.MatchString(stripped) {
				t.Errorf("layouts/%s uses non-literal/alternative i18n call matching %s", filepath.ToSlash(rel), reBad.String())
			}
		}
		for _, m := range reI18n.FindAllStringSubmatch(stripped, -1) {
			key := m[1]
			found[key] = true
			if _, ok := enMap[key]; !ok {
				t.Errorf("layouts/%s references missing i18n key %q not in i18n/en.yaml", filepath.ToSlash(rel), key)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("walk layouts: %v", err)
	}
	if len(found) < 25 {
		t.Fatalf("expected at least 25 i18n keys in layouts, found %d", len(found))
	}
	for key := range enMap {
		if key == "en" {
			continue
		}
		if !found[key] {
			t.Errorf("i18n/en.yaml defines unused key %q not referenced in layouts/", key)
		}
	}
}

func TestNonEnglishLocalesNotEnglishCopies(t *testing.T) {
	t.Parallel()

	i18nDir := filepath.Join(testkit.RepoRoot(), "i18n")
	enMap := loadI18nFile(t, filepath.Join(i18nDir, "en.yaml"))
	allow := map[string]bool{
		"navbar.github":           true,
		"footerLegal.copyright":   true,
		"github.star":             true,
		"codehosting.stars":       true,
		"search.tags":             true,
		"carousel.slide":          true,
		"carousel.role_slide":     true,
		"bitcoin_lightning.sats":  true,
		"codehosting.events.commit":     true,
		"codehosting.events.commits":    true,
		"codehosting.events.repository": true,
		"codehosting.events.issue_noun": true,
		"codehosting.issues_state_open": true, // Dutch cognate "Open"
	}

	entries, err := os.ReadDir(i18nDir)
	if err != nil {
		t.Fatalf("read i18n dir: %v", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != ".yaml" || name == "en.yaml" {
			continue
		}
		locMap := loadI18nFile(t, filepath.Join(i18nDir, name))
		for k, enVal := range enMap {
			if k == "en" || allow[k] {
				continue
			}
			if locVal, ok := locMap[k]; ok && locVal == enVal {
				t.Errorf("i18n/%s key %q is an untranslated copy of English (%q)", name, k, enVal)
			}
		}
	}
}

func TestLocalizedUIAndAriaI18nKeysRendered(t *testing.T) {
	t.Parallel()

	i18nDir := filepath.Join(testkit.RepoRoot(), "i18n")
	if got := loadI18nFile(t, filepath.Join(i18nDir, "es.yaml"))["es"]; got != "Español" {
		t.Fatalf("es.yaml key 'es' = %q, want Español", got)
	}
	if got := loadI18nFile(t, filepath.Join(i18nDir, "fr.yaml"))["stripe.js_required"]; got != "JavaScript est requis pour charger le paiement Stripe." {
		t.Fatalf("fr.yaml key 'stripe.js_required' = %q, want JavaScript est requis pour charger le paiement Stripe.", got)
	}
	if got := loadI18nFile(t, filepath.Join(i18nDir, "nl.yaml"))["contact.defaultGenericSuccess"]; got == "Thank you for contacting us" {
		t.Fatalf("nl.yaml key 'contact.defaultGenericSuccess' is still untranslated English")
	}

	cfg := fmt.Sprintf(
		"baseURL = \"https://example.test/\"\n"+
			"title = \"Syna DE i18n Test\"\n"+
			"theme = %q\n"+
			"locale = \"de-DE\"\n"+
			"defaultContentLanguage = \"de\"\n"+
			"disableKinds = [\"rss\", \"taxonomy\"]\n"+
			"[languages.de]\n  locale = \"de-DE\"\n  weight = 1\n"+
			"[params]\n  name = \"SynaOrg\"\n  defaultContentLanguage = \"de\"\n",
		filepath.Base(testkit.RepoRoot()),
	)

	files := map[string]string{
		"hugo.toml":                cfg,
		"content/_global/index.md": "+++\nheadless = true\n+++\n",
		"content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 10\nsearch = true\n" +
			"[asset]\n  text = \"SYNA_DE\"\n[breadcrumb]\n  display = true\n  level = 0\n+++\n",
		"content/_index.md":           "+++\ntitle = \"Startseite\"\n+++\n",
		"content/_index/index.md":     "+++\nheadless = true\n+++\n",
		"content/_index/contact.md":   "+++\nfragment = \"contact\"\nweight = 20\nemail = \"info@example.test\"\n[fields.name]\n  error = \"Pflichtfeld\"\n[fields.email]\n  error = \"Pflichtfeld\"\n[fields.phone]\n  error = \"Pflichtfeld\"\n[fields.message]\n  error = \"Pflichtfeld\"\n+++\n",
		"content/_index/stripe.md":    "+++\nfragment = \"stripe\"\nweight = 25\npublishable_key = \"pk_test_de\"\nbuy_button_id = \"buy_btn_de\"\n+++\n",
		"content/_index/carousel.md":  "+++\nfragment = \"carousel\"\nweight = 30\n+++\n",
		"content/_index/carousel/s1.md": "+++\nweight = 10\ntitle = \"Erste\"\n+++\n",
		"content/_index/carousel/s2.md": "+++\nweight = 20\ntitle = \"Zweite\"\n+++\n",
		"content/_index/graph.md":     "+++\nfragment = \"graph\"\nweight = 35\n+++\n",
		"content/_index/list.md":      "+++\nfragment = \"list\"\nweight = 40\nsection = \"docs\"\ncollapsible = true\n+++\n",
		"content/docs/_index.md":      "+++\ntitle = \"Dokumentation\"\n+++\n",
		"content/docs/a/index.md":     "+++\ntitle = \"Seite A\"\nweight = 10\n+++\n",
		"content/docs/a/secnav.md":    "+++\nfragment = \"section_nav\"\nweight = 20\n+++\n",
		"content/docs/b/index.md":     "+++\ntitle = \"Seite B\"\nweight = 20\n+++\n",
	}

	pub := testkit.BuildSite(t, files, testkit.WithArgs("--printI18nWarnings"))
	homeHTML := testkit.ReadPublicFile(t, pub, "index.html")
	for _, want := range []string{
		`aria-label="Navigation umschalten"`,
		`data-action="return-form">Zurück</button>`,
		`<p>Schlagwörter: ${tags}</p>`,
		`<p>Kategorien: ${categories}</p>`,
		`aria-label="Diashow"`,
		`aria-label="Folie 1"`,
		`aria-label="Folie 2"`,
		`JavaScript ist erforderlich, um den Stripe-Checkout zu laden.`,
		`aria-label="Diagramm"`,
		`aria-label="Seite A umschalten"`,
		`aria-label="Ihr Name"`,
		`aria-label="Ihre E-Mail"`,
		`aria-label="Ihre Telefonnummer"`,
		`aria-label="Ihre Nachricht"`,
	} {
		if !strings.Contains(homeHTML, want) {
			t.Fatalf("DE home missing %q", want)
		}
	}

	docAHTML := testkit.ReadPublicFile(t, pub, "docs/a/index.html")
	for _, want := range []string{
		`aria-label="Brotkrümelnavigation"`,
		`aria-label="Abschnittsnavigation"`,
	} {
		if !strings.Contains(docAHTML, want) {
			t.Fatalf("DE docs/a missing %q", want)
		}
	}
}
