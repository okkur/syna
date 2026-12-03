#!/usr/bin/env python3
"""Hugo compatibility regression tests for Syna (stdlib-only)."""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent))
import helpers  # noqa: E402
import test_architecture  # noqa: E402
import test_browser_e2e  # noqa: E402
import test_partials_analytics  # noqa: E402
import test_partials_chrome  # noqa: E402
import test_partials_content_fragments  # noqa: E402
import test_partials_helpers  # noqa: E402
import test_partials_interactive_fragments  # noqa: E402
import test_partials_layout_fragments  # noqa: E402

PARTIAL_TEST_MODULES = {
    "partials-chrome": test_partials_chrome,
    "partials-analytics": test_partials_analytics,
    "partials-helpers": test_partials_helpers,
    "partials-layout": test_partials_layout_fragments,
    "partials-content": test_partials_content_fragments,
    "partials-interactive": test_partials_interactive_fragments,
}

REPO_ROOT = helpers.REPO_ROOT
DEFAULT_HUGO = helpers.DEFAULT_HUGO

PARSER = argparse.ArgumentParser(description=__doc__)
PARSER.add_argument("--hugo", default=DEFAULT_HUGO, help="Path to a Hugo binary")
PARSER.add_argument(
    "--theme-root",
    type=Path,
    default=REPO_ROOT,
    help="Path to the Syna theme root",
)
PARSER.add_argument(
    "--artifacts",
    type=Path,
    default=None,
    help="Directory to preserve generated fixtures, commands, and build logs",
)
PARSER.add_argument(
    "--group",
    choices=[
        "language",
        "paths",
        "css",
        "navigation",
        "repositories",
        "smoke",
        "architecture",
        "partials",
        "partials-chrome",
        "partials-analytics",
        "partials-helpers",
        "partials-layout",
        "partials-content",
        "partials-interactive",
        "browser",
        "all",
    ],
    default="all",
    help="Test group to execute",
)
OPTIONS = PARSER.parse_args([])


class HugoCase(unittest.TestCase):
    def setUp(self):
        self.theme = helpers.get_theme_root()
        artifacts_dir = helpers.get_artifacts_dir()
        if artifacts_dir is not None:
            self.root = artifacts_dir / self.id().split(".")[-1]
            self.root.mkdir(parents=True, exist_ok=False)
        else:
            temp = tempfile.TemporaryDirectory(prefix="syna-hugo-")
            self.addCleanup(temp.cleanup)
            self.root = Path(temp.name)

    def write(self, path: str, content: str | bytes):
        target = self.root / path
        target.parent.mkdir(parents=True, exist_ok=True)
        if isinstance(content, bytes):
            target.write_bytes(content)
        else:
            target.write_text(content, encoding="utf-8")

    def partial(self, path: str):
        target = self.root / "layouts/partials" / path
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(self.theme / "layouts/partials" / path, target)

    def build(
        self,
        *args: str,
        expected: int = 0,
        extra_env: dict[str, str] | None = None,
        use_theme: bool = False,
    ) -> subprocess.CompletedProcess[str]:
        result = helpers.run_hugo(
            self.root,
            args=list(args) if args else None,
            expect_ok=(expected == 0),
            extra_env=extra_env,
            use_theme=use_theme,
            destination=None if "--destination" in args else (self.root / "public"),
        )
        if expected != 0:
            self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
        return result


class FragmentFixtureCase(HugoCase):
    def language_fixture(self, globals: bool = False):
        self.write(
            "config.toml",
            """baseURL = "https://example.invalid/"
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
""",
        )
        self.partial("helpers/fragments.html")
        self.partial("helpers/deprecation-warning.html")
        self.write("layouts/index.html", "Synthetic home.\n")
        self.write(
            "layouts/_default/single.html",
            """{{- .Scratch.Set "layout_info" (dict "root" . "real_page" . "page" .) -}}
{{- partial "helpers/fragments.html" (dict "page_scratch" .Scratch) -}}
{{- $markers := slice -}}
{{- range .Scratch.Get "page_fragments" -}}
  {{- $markers = $markers | append .Params.marker -}}
{{- end -}}
{{- $markers | jsonify -}}
""",
        )
        for path, title in [("_index.md", "Deutsch"), ("_index.en.md", "English")]:
            self.write("content/" + path, f'+++\ntitle = "{title}"\n+++\n')
        for directory in (["_global", "page"] if globals else ["page"]):
            for suffix in ["", ".en"]:
                metadata = "headless = true" if directory == "_global" else 'title = "Synthetic page"'
                self.write(f"content/{directory}/index{suffix}.md", f"+++\n{metadata}\n+++\n")
        fragments = [
            ("page/localized.md", "local-de"),
            ("page/localized.en.md", "local-en"),
        ]
        if globals:
            fragments += [
                ("_global/translated.md", "global-de"),
                ("_global/translated.en.md", "global-en"),
                ("_global/fallback.md", "global-fallback"),
            ]
        for path, marker in fragments:
            self.write(
                "content/" + path,
                f'+++\nfragment = "content"\nmarker = "{marker}"\n+++\nSynthetic fragment.\n',
            )


class FragmentLanguageTests(FragmentFixtureCase):
    _I18N_ENTRY_RE = re.compile(
        r'^- id:\s*(\S+)\s*\n\s*translation:\s*(?:"([^"]*)"|\'([^\']*)\')',
        re.M,
    )

    def _load_i18n(self, path: Path) -> dict[str, str]:
        text = path.read_text(encoding="utf-8")
        raw_ids = re.findall(r"^- id:\s*(\S+)", text, re.M)
        self.assertEqual(len(raw_ids), len(set(raw_ids)), f"Duplicate i18n keys in {path.name}")
        parsed = {
            m.group(1): (m.group(2) if m.group(2) is not None else m.group(3))
            for m in self._I18N_ENTRY_RE.finditer(text)
        }
        self.assertEqual(len(parsed), len(raw_ids), f"Failed to parse all entries in {path.name}")
        return parsed

    def test_language_selection(self):
        self.language_fixture()
        self.build()
        de = json.loads((self.root / "public/de/page/index.html").read_text(encoding="utf-8"))
        en = json.loads((self.root / "public/en/page/index.html").read_text(encoding="utf-8"))
        self.assertEqual(de, ["local-de"])
        self.assertEqual(en, ["local-en"])

    def test_all_i18n_locale_files_valid_and_consistent(self):
        i18n_dir = self.theme / "i18n"
        locale_files = sorted(i18n_dir.glob("*.yaml"))
        self.assertEqual(
            [p.stem for p in locale_files],
            ["de", "en", "es", "fr", "nl", "pt", "ru"],
        )
        en_map = self._load_i18n(i18n_dir / "en.yaml")
        en_shared_keys = set(en_map) - {"en"}
        self.assertGreater(len(en_shared_keys), 0)

        for locale_file in locale_files:
            lang = locale_file.stem
            with self.subTest(locale=lang):
                locale_map = self._load_i18n(locale_file)
                self.assertIn(lang, locale_map, f"{locale_file.name} missing own language key '{lang}'")
                for key, val in locale_map.items():
                    self.assertGreater(len(val), 0, f"Empty translation for '{key}' in {locale_file.name}")
                unknown = (set(locale_map) - {lang}) - en_shared_keys
                self.assertEqual(unknown, set(), f"Unknown keys in {locale_file.name}: {sorted(unknown)}")
                if lang in ("en", "fr", "ru"):
                    self.assertEqual(
                        set(locale_map) - {lang},
                        en_shared_keys,
                        f"{locale_file.name} missing keys compared to en.yaml",
                    )

    def test_russian_i18n_translations(self):
        en_map = self._load_i18n(self.theme / "i18n/en.yaml")
        ru_map = self._load_i18n(self.theme / "i18n/ru.yaml")
        self.assertIn("ru", ru_map)
        self.assertEqual(ru_map["ru"], "Русский")
        self.assertEqual(set(ru_map) - {"ru"}, set(en_map) - {"en"})

        config = (
            f'baseURL = "https://example.test/"\n'
            f'title = "Syna RU Test"\n'
            f'theme = "{self.theme.name}"\n'
            f'locale = "ru-RU"\n'
            f'defaultContentLanguage = "ru"\n'
            f'disableKinds = ["rss", "taxonomy"]\n'
            f'[pagination]\n'
            f'  pagerSize = 1\n'
            f'[languages]\n'
            f'  [languages.ru]\n'
            f'    locale = "ru-RU"\n'
            f'    weight = 1\n'
            f'  [languages.en]\n'
            f'    locale = "en-US"\n'
            f'    weight = 2\n'
            f'[params]\n'
            f'  name = "SynaOrg"\n'
            f'  defaultContentLanguage = "ru"\n'
            f'[params.custom]\n'
            f'  favicon = "favicon.ico"\n'
        )
        self.write("hugo.toml", config)
        self.write("content/_global/index.md", "+++\nheadless = true\n+++\n")
        self.write(
            "content/_global/nav.md",
            '+++\nfragment = "nav"\nweight = 10\nsearch = true\n'
            '[asset]\n  text = "SYNA_RU"\n'
            '[repo_button]\n  url = "https://github.com/okkur/syna"\n+++\n',
        )
        self.write("content/_global/404.md", '+++\nfragment = "404"\nweight = 20\n+++\n')
        self.write(
            "content/_global/copyright.md",
            '+++\nfragment = "copyright"\nweight = 90\nattribution = true\n+++\n',
        )
        self.write("content/_index.md", '+++\ntitle = "Главная"\n+++\n')
        self.write("content/_index.en.md", '+++\ntitle = "Home"\n+++\n')
        self.write("content/_index/index.md", "+++\nheadless = true\n+++\n")
        self.write("content/_index/index.en.md", "+++\nheadless = true\n+++\n")
        self.write(
            "content/_index/contact.md",
            '+++\nfragment = "contact"\nweight = 30\nemail = "info@example.test"\n'
            '[fields.name]\n  text = "Имя"\n'
            '[fields.email]\n  text = "Email"\n'
            '[fields.phone]\n  text = "Телефон"\n'
            '[fields.message]\n  text = "Сообщение"\n+++\n',
        )
        self.write(
            "content/_index/member.md",
            '+++\nfragment = "member"\nweight = 40\ntitle = "Команда"\n+++\n',
        )
        self.write(
            "content/_index/member/ivan.md",
            '+++\nweight = 10\ntitle = "Иван"\nlives_in = "Москве"\nreports_to = "Директору"\n+++\n',
        )
        self.write(
            "content/_index/stripe.md",
            '+++\nfragment = "stripe"\nweight = 50\ntitle = "Оплата"\n'
            'post_url = "/charge"\nstripe_token = "pk_test_123"\nproduct = "Widget"\n'
            '[user_input]\n  default = "15.00"\n  currencies = ["usd", "eur"]\n'
            '[[prices]]\n  text = "15.00$"\n  currency = "usd"\n'
            '[[prices]]\n  text = "30.00$"\n  currency = "usd"\n+++\n',
        )
        self.write("content/posts/_index.md", '+++\ntitle = "Записи"\n+++\n')
        self.write("content/posts/_index/index.md", "+++\nheadless = true\n+++\n")
        self.write(
            "content/posts/_index/list.md",
            '+++\nfragment = "list"\nweight = 20\nread_more = true\ncollapsible = false\n+++\n',
        )
        for idx in (1, 2, 3):
            self.write(
                f"content/posts/p{idx}.md",
                f'+++\nfragment = "content"\ntitle = "Пост {idx}"\nweight = {idx}\n+++\nТекст {idx}\n',
            )

        self.build("--printI18nWarnings", use_theme=True)

        home_html = (self.root / "public/index.html").read_text(encoding="utf-8")
        for expected in (
            '<html lang="ru-RU">',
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
            "Сообщение не может быть отправлено, так как javascript отключён. Пожалуйста, свяжитесь с нами тут:",
            "Отправить",
            "Живёт в",
            "Отчитывается перед",
            "Оплатить",
            "Вернуться",
            "Ваш email",
            "Введите свою сумму",
            "Оплата прошла успешно. Спасибо.",
            "Что-то пошло не так. Попробуйте через несколько минут.",
            "Изменить сумму",
            "Изменить валюту",
            "© Все права защищены",
            "Веб-сайт сделан с помощью",
            'href="/en/"',
        ):
            self.assertIn(expected, home_html)
        self.assertNotIn("by SynaOrg", home_html)

        home_dom = helpers.parse_html(home_html)
        search_input = home_dom.root.find_one(tag="input", elem_id="search-query-nav")
        self.assertIsNotNone(search_input)
        self.assertEqual(search_input.attrs.get("placeholder"), "Найти...")
        search_btn = home_dom.root.find_one(tag="button", attrs={"title": "Поиск"})
        self.assertIsNotNone(search_btn)
        scroll_top = home_dom.root.find_one(tag="div", cls="scroll-to-top")
        self.assertIsNotNone(scroll_top)
        self.assertEqual(scroll_top.attrs.get("title"), "Наверх")
        repo_btn = home_dom.root.find_one(tag="a", attrs={"href": "https://github.com/okkur/syna"})
        self.assertIsNotNone(repo_btn)
        self.assertEqual(repo_btn.text().strip(), "Звезда")
        contact_sec = home_dom.root.find_one(tag="section", elem_id="contact")
        self.assertIsNotNone(contact_sec)
        self.assertEqual(
            contact_sec.find_one(tag="input", attrs={"name": "name"}).attrs.get("data-validation-error-msg"),
            "Введите своё имя",
        )
        self.assertEqual(
            contact_sec.find_one(tag="input", attrs={"name": "email"}).attrs.get("data-validation-error-msg"),
            "Введите свой email",
        )
        self.assertEqual(
            contact_sec.find_one(tag="input", attrs={"name": "phone"}).attrs.get("data-validation-error-msg"),
            "Введите номер телефона",
        )
        self.assertEqual(
            contact_sec.find_one(tag="textarea", attrs={"name": "message"}).attrs.get("data-validation-error-msg"),
            "Введите сообщение",
        )

        not_found_html = (self.root / "public/404.html").read_text(encoding="utf-8")
        for expected in (
            "Страница не найдена",
            "Запрошенная страница не найдена",
            "Вы можете вернуться на главную страницу",
            "На главную",
        ):
            self.assertIn(expected, not_found_html)

        posts_p2_html = (self.root / "public/posts/page/2/index.html").read_text(encoding="utf-8")
        for expected in (
            "Читать далее...",
            "Первая",
            "Предыдущая",
            "(текущая)",
            "Следующая",
            "Последняя",
        ):
            self.assertIn(expected, posts_p2_html)


class FragmentPathTests(FragmentFixtureCase):
    def test_global_fallback(self):
        self.language_fixture(globals=True)
        self.build()
        de = json.loads((self.root / "public/de/page/index.html").read_text(encoding="utf-8"))
        en = json.loads((self.root / "public/en/page/index.html").read_text(encoding="utf-8"))
        self.assertEqual(de, ["local-de", "global-fallback", "global-de"])
        self.assertEqual(en, ["local-en", "global-en", "global-fallback"])

    def test_home_fragment_bundle(self):
        self.language_fixture()
        self.write("layouts/index.html", (self.root / "layouts/_default/single.html").read_text(encoding="utf-8"))
        for suffix in ["", ".en"]:
            self.write(f"content/_index/index{suffix}.md", "+++\nheadless = true\n+++\n")
        self.write("content/_index/home.md", '+++\nfragment = "content"\nmarker = "home-de"\n+++\n')
        self.write("content/_index/home.en.md", '+++\nfragment = "content"\nmarker = "home-en"\n+++\n')
        self.build()
        self.assertEqual(json.loads((self.root / "public/de/index.html").read_text(encoding="utf-8")), ["home-de"])
        self.assertEqual(json.loads((self.root / "public/en/index.html").read_text(encoding="utf-8")), ["home-en"])

    def test_local_precedence(self):
        self.language_fixture(globals=True)
        for path, marker in [("_global/override.md", "global"), ("page/override.md", "local")]:
            self.write("content/" + path, f'+++\nfragment = "content"\nmarker = "{marker}"\n+++\n')
        self.build()
        de = json.loads((self.root / "public/de/page/index.html").read_text(encoding="utf-8"))
        en = json.loads((self.root / "public/en/page/index.html").read_text(encoding="utf-8"))
        self.assertEqual(de, ["local-de", "local", "global-fallback", "global-de"])
        self.assertEqual(en, ["local-en", "local", "global-en", "global-fallback"])
        self.assertNotIn("global", de)
        self.assertNotIn("global", en)

    def test_not_found_fragments(self):
        self.language_fixture(globals=True)
        template = (self.root / "layouts/_default/single.html").read_text(encoding="utf-8")
        self.write("layouts/404.html", template.replace('(dict "root" .', '(dict "is_404" true "root" .'))
        self.build()
        self.assertEqual(
            json.loads((self.root / "public/de/404.html").read_text(encoding="utf-8")),
            ["global-fallback", "global-de"],
        )
        self.assertEqual(
            json.loads((self.root / "public/en/404.html").read_text(encoding="utf-8")),
            ["global-fallback", "global-en"],
        )


class NavigationTests(HugoCase):
    def _nav_summary(self, html: str) -> tuple[helpers.TagNode, list[tuple[str, str | None, str | None]]]:
        dom = helpers.parse_html(html)
        nav = dom.root.find_one(tag="nav", elem_id="nav")
        self.assertIsNotNone(nav)
        collapse = nav.find_one(tag="div", elem_id="navbarCollapse")
        self.assertIsNotNone(collapse)
        lang_btns = [
            (a.text().strip(), a.attrs.get("href"), a.attrs.get("role"))
            for a in collapse.find_all(tag="a", cls="btn-secondary")
        ]
        return nav, lang_btns

    def navigation(self, multilingual: bool):
        config = 'baseURL = "https://example.invalid/"\ndisableKinds = ["rss", "sitemap", "taxonomy", "term"]\n'
        if multilingual:
            config += '[languages.de]\nlocale = "de-DE"\nweight = 1\n[languages.en]\nlocale = "en-US"\nweight = 2\n'
        self.write("config.toml", config)
        self.partial("fragments/nav.html")
        self.write(
            "layouts/index.html",
            '{{- partial "fragments/nav.html" (dict "self" . "page_scratch" .Scratch "root" . "Site" .Site "Params" (dict "asset" (dict "text" "Synthetic")) "Name" "nav") -}}',
        )
        self.write("content/_index.md", "+++\ntitle = 'Synthetic'\n+++\n")
        if multilingual:
            self.write("content/_index.de.md", "+++\ntitle = 'Deutsch'\n+++\n")
        self.build()

    def test_navigation_one_language(self):
        self.navigation(False)
        html = (self.root / "public/index.html").read_text(encoding="utf-8")
        nav, lang_btns = self._nav_summary(html)
        toggler = nav.find_one(tag="button", cls="navbar-toggler")
        self.assertIsNotNone(toggler)
        self.assertEqual(toggler.attrs.get("aria-expanded"), "false")
        collapse = nav.find_one(tag="div", elem_id="navbarCollapse")
        self.assertIn("collapse", collapse.classes)
        self.assertNotIn("show", collapse.classes)
        brand = nav.find_one(tag="a", cls="navbar-brand")
        self.assertIsNotNone(brand)
        self.assertEqual(brand.attrs.get("href"), "/")
        self.assertEqual(brand.text().strip(), "Synthetic")
        self.assertEqual(lang_btns, [])

    def test_navigation_subpage_brand_link_and_image_asset(self):
        config = 'baseURL = "https://example.invalid/"\ndisableKinds = ["rss", "sitemap", "taxonomy", "term"]\n'
        self.write("config.toml", config)
        self.partial("fragments/nav.html")
        self.partial("helpers/image.html")
        self.write("static/images/logo.svg", helpers.SVG_SAMPLE)
        self.write(
            "layouts/_default/single.html",
            '{{- partial "fragments/nav.html" (dict "self" . "page_scratch" .Scratch "root" . "Site" .Site "Params" (dict "asset" (dict "image" "logo.svg" "text" "Synthetic")) "Name" "nav") -}}',
        )
        self.write("layouts/index.html", "Home")
        self.write("content/_index.md", "+++\ntitle = 'Home'\n+++\n")
        self.write("content/imprint/index.md", "+++\ntitle = 'Imprint'\n+++\n")
        self.build()
        imprint_html = (self.root / "public/imprint/index.html").read_text(encoding="utf-8")
        nav, lang_btns = self._nav_summary(imprint_html)
        brand = nav.find_one(tag="a", cls="navbar-brand")
        self.assertIsNotNone(brand)
        self.assertEqual(brand.attrs.get("href"), "/")
        brand_img = brand.find_one(tag="img")
        self.assertIsNotNone(brand_img)
        self.assertEqual(brand_img.attrs.get("src"), "/images/logo.svg")
        self.assertEqual(brand_img.attrs.get("alt"), "Synthetic")
        self.assertEqual(brand_img.attrs.get("height"), "35")
        collapse = nav.find_one(tag="div", elem_id="navbarCollapse")
        self.assertIn("collapse", collapse.classes)
        self.assertNotIn("show", collapse.classes)
        self.assertEqual(lang_btns, [])

    def test_navigation_two_languages(self):
        self.navigation(True)
        en_html = (self.root / "public/index.html").read_text(encoding="utf-8")
        de_html = (self.root / "public/de/index.html").read_text(encoding="utf-8")

        en_nav, en_btns = self._nav_summary(en_html)
        self.assertIsNotNone(en_nav.find_one(tag="ul", cls="navbar-nav"))
        self.assertEqual(en_nav.find_one(tag="a", cls="navbar-brand").attrs.get("href"), "/")
        self.assertEqual(en_btns, [("de", "/de/", "button")])

        de_nav, de_btns = self._nav_summary(de_html)
        self.assertEqual(de_nav.find_one(tag="a", cls="navbar-brand").attrs.get("href"), "/de/")
        self.assertEqual(de_btns, [("en", "/", "button")])

    def test_navigation_stays_on_current_page_labels_and_untranslated(self):
        config = (
            'baseURL = "https://example.invalid/sub/"\n'
            'defaultContentLanguage = "en"\n'
            'disableKinds = ["rss", "sitemap", "taxonomy", "term"]\n'
            '[languages.en]\n'
            '  label = "English"\n'
            '  locale = "en-US"\n'
            '  weight = 1\n'
            '[languages.de]\n'
            '  label = "Deutsch"\n'
            '  locale = "de-DE"\n'
            '  weight = 2\n'
            '[languages.fr]\n'
            '  locale = "fr-FR"\n'
            '  weight = 3\n'
        )
        nav_tpl = '{{- partial "fragments/nav.html" (dict "self" . "page_scratch" .Scratch "root" . "Site" .Site "Params" (dict "search" true "asset" (dict "text" "Synthetic")) "Name" "nav") -}}'
        self.write("config.toml", config)
        self.partial("fragments/nav.html")
        self.partial("helpers/search-result-template.html")
        self.partial("helpers/text-color.html")
        self.write("layouts/index.html", nav_tpl)
        self.write("layouts/_default/single.html", nav_tpl)
        self.write("content/_index.md", "+++\ntitle = 'Home'\n+++\n")
        self.write("content/_index.de.md", "+++\ntitle = 'Start'\n+++\n")
        self.write("content/_index.fr.md", "+++\ntitle = 'Accueil'\n+++\n")
        self.write("content/about/index.md", "+++\ntitle = 'About'\n+++\n")
        self.write("content/about/index.de.md", "+++\ntitle = 'Ueber'\n+++\n")
        self.write("content/about/index.fr.md", "+++\ntitle = 'A propos'\n+++\n")
        self.write("content/partial/index.md", "+++\ntitle = 'Partial'\n+++\n")
        self.write("content/partial/index.de.md", "+++\ntitle = 'Teilweise'\n+++\n")
        self.write("content/only-en/index.md", "+++\ntitle = 'Only EN'\n+++\n")
        self.build()

        about_en = (self.root / "public/about/index.html").read_text(encoding="utf-8")
        about_en_nav, about_en_btns = self._nav_summary(about_en)
        self.assertEqual(about_en_nav.find_one(tag="a", cls="navbar-brand").attrs.get("href"), "/sub/")
        self.assertIn('indexUrl: "/sub/index.json"', about_en)
        self.assertEqual(
            about_en_btns,
            [("Deutsch", "/sub/de/about/", "button"), ("fr", "/sub/fr/about/", "button")],
        )

        about_de = (self.root / "public/de/about/index.html").read_text(encoding="utf-8")
        about_de_nav, about_de_btns = self._nav_summary(about_de)
        self.assertEqual(about_de_nav.find_one(tag="a", cls="navbar-brand").attrs.get("href"), "/sub/de/")
        self.assertIn('indexUrl: "/sub/de/index.json"', about_de)
        self.assertEqual(
            about_de_btns,
            [("English", "/sub/about/", "button"), ("fr", "/sub/fr/about/", "button")],
        )

        _, partial_en_btns = self._nav_summary(
            (self.root / "public/partial/index.html").read_text(encoding="utf-8")
        )
        self.assertEqual(partial_en_btns, [("Deutsch", "/sub/de/partial/", "button")])

        _, only_en_btns = self._nav_summary(
            (self.root / "public/only-en/index.html").read_text(encoding="utf-8")
        )
        self.assertEqual(only_en_btns, [])


class CssTests(HugoCase):
    def css_build(self, development: bool):
        self.write(
            "config.toml",
            'baseURL = "https://example.invalid/"\ndisableKinds = ["rss", "sitemap", "taxonomy", "term"]\n',
        )
        for path in ["head.html", "helpers/page-title.html", "extra/grid-css.html"]:
            self.partial(path)
        self.write("layouts/index.html", '{{ partial "head.html" . }}')
        self.write("content/_index.md", "+++\ntitle = 'Synthetic'\n+++\n")
        # Exercise ExecuteAsTemplate and the actual head partial with tiny deterministic assets.
        self.write("assets/styles/index.scss", "$c: #112233; .synthetic {color: $c;}")
        self.write("assets/scripts/syna-head.js", "window.synthetic = true;")
        self.build("--environment", "development" if development else "production", "--minify")
        css_files = list((self.root / "public").glob("style*.css"))
        self.assertEqual(len(css_files), 1)
        if development:
            self.assertEqual(css_files[0].name, "style.css")
            self.assertTrue((self.root / "public/style.css.map").is_file())
        else:
            self.assertRegex(css_files[0].name, r"^style\.min\.[0-9a-f]+\.css$")
            self.assertEqual(list((self.root / "public").glob("*.map")), [])
        css_text = css_files[0].read_text(encoding="utf-8")
        self.assertIn(".synthetic", css_text)
        self.assertIn("#123", css_text)
        html = (self.root / "public/index.html").read_text(encoding="utf-8")
        self.assertIn(css_files[0].name, html)

    def test_css_production(self):
        self.css_build(False)

    def test_css_development(self):
        self.css_build(True)

    def _build_fa_css(self, extra_config: str = "", extra_files: dict[str, str] | None = None) -> str:
        files: dict[str, str | bytes] = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "CSS"\n+++\n',
        }
        if extra_files:
            files.update(extra_files)
        with helpers.built_site(files, extra_config=extra_config, args=["--environment", "development"]) as (_, public, _):
            return (public / "style.css").read_text(encoding="utf-8")

    def test_fontawesome_subsets_builtin_styles(self):
        default_css = self._build_fa_css()
        for token in ("fa-regular-400", "fa-solid-900", "fa-brands-400", ".far{", ".fas{", ".fab{", ".fa-github"):
            self.assertIn(token, default_css)

        subset_css = self._build_fa_css(
            extra_config='\n[params.fontawesome]\n  subsets = ["solid", "brands"]\n',
        )
        for token in ("fa-solid-900", "fa-brands-400", ".fas{", ".fab{", ".fa-github"):
            self.assertIn(token, subset_css)
        for absent in ("fa-regular-400", ".far{"):
            self.assertNotIn(absent, subset_css)

        empty_subset_css = self._build_fa_css(
            extra_config="\n[params.fontawesome]\n  subsets = []\n",
        )
        for token in ("fa-regular-400", "fa-solid-900", "fa-brands-400"):
            self.assertIn(token, empty_subset_css)

    def test_fontawesome_custom_subset_pro_and_disabled(self):
        custom_subset_files = {
            "assets/styles/fontawesome/_icons.scss": (
                '.#{$fa-css-prefix}-custom-subset-only:before { content: fa-content("f000"); }\n'
            ),
            "assets/styles/fontawesome/solid.scss": (
                "@import 'variables';\n"
                "@font-face {\n"
                "  font-family: 'Font Awesome 5 Pro';\n"
                "  font-style: normal;\n"
                "  font-weight: 900;\n"
                "  src: url('#{$fa-font-path}/fa-solid-900.woff2') format('woff2');\n"
                "}\n"
                ".fa, .fas { font-family: 'Font Awesome 5 Pro'; font-weight: 900; }\n"
            ),
            "assets/styles/fontawesome/brands.scss": (
                "@import 'variables';\n"
                "@font-face {\n"
                "  font-family: 'Font Awesome 5 Brands';\n"
                "  font-style: normal;\n"
                "  font-weight: 400;\n"
                "  src: url('#{$fa-font-path}/fa-brands-400.woff2') format('woff2');\n"
                "}\n"
                ".fab { font-family: 'Font Awesome 5 Brands'; font-weight: 400; }\n"
            ),
        }
        custom_css = self._build_fa_css(
            extra_config='\n[params.fontawesome]\n  subsets = ["solid", "brands"]\n',
            extra_files=custom_subset_files,
        )
        for token in (".fa-custom-subset-only", "Font Awesome 5 Pro", "fa-solid-900", "fa-brands-400"):
            self.assertIn(token, custom_css)
        for absent in (".fa-github", "fa-regular-400"):
            self.assertNotIn(absent, custom_css)

        light_scss = (
            "@import 'variables';\n"
            "@font-face {\n"
            "  font-family: 'Font Awesome 5 Pro';\n"
            "  font-style: normal;\n"
            "  font-weight: 300;\n"
            "  src: url('#{$fa-font-path}/fa-light-300.woff2') format('woff2');\n"
            "}\n"
            ".fal { font-family: 'Font Awesome 5 Pro'; font-weight: 300; }\n"
        )
        duotone_scss = (
            "@import 'variables';\n"
            "@font-face {\n"
            "  font-family: 'Font Awesome 5 Duotone';\n"
            "  font-style: normal;\n"
            "  font-weight: 900;\n"
            "  src: url('#{$fa-font-path}/fa-duotone-900.woff2') format('woff2');\n"
            "}\n"
            ".fad { font-family: 'Font Awesome 5 Duotone'; font-weight: 900; }\n"
        )
        pro_css = self._build_fa_css(
            extra_config="\n[params.fontawesome]\n  pro = true\n",
            extra_files={
                "assets/styles/fontawesome/light.scss": light_scss,
                "assets/styles/fontawesome/duotone.scss": duotone_scss,
            },
        )
        for token in ("fa-regular-400", "fa-solid-900", "fa-brands-400", "fa-light-300", "fa-duotone-900"):
            self.assertIn(token, pro_css)

        pro_subset_css = self._build_fa_css(
            extra_config='\n[params.fontawesome]\n  pro = true\n  subsets = ["solid", "light"]\n',
            extra_files={"assets/styles/fontawesome/light.scss": light_scss},
        )
        for token in ("fa-solid-900", "fa-light-300"):
            self.assertIn(token, pro_subset_css)
        for absent in ("fa-regular-400", "fa-brands-400", "fa-duotone-900"):
            self.assertNotIn(absent, pro_subset_css)

        disabled_css = self._build_fa_css(
            extra_config='\n[params.fontawesome]\n  disabled = true\n  subsets = ["solid", "brands"]\n',
        )
        for absent in ("fa-regular-400", "fa-solid-900", "fa-brands-400", ".fa-github"):
            self.assertNotIn(absent, disabled_css)

    def test_custom_theme_colors_compile_into_css(self):
        colored_css = self._build_fa_css(
            extra_config=(
                "\n[params.fontawesome]\n  disabled = true\n"
                "[params.colors]\n"
                '  primary = "#123456"\n'
                '  secondary = "#654321"\n'
            ),
        )
        self.assertIn("#123456", colored_css)
        self.assertIn("#654321", colored_css)
        self.assertIn(".bg-primary{background-color:#123456", colored_css)
        self.assertIn(".bg-secondary{background-color:#654321", colored_css)


class RepositoriesTests(HugoCase):
    def repositories(self, body: str, status: int = 200, params: str = "", expected: int = 0) -> str:
        with helpers.mock_http_endpoint(body, status=status) as endpoint:
            endpoint_pattern = re.escape(endpoint)
            self.write(
                "config.toml",
                f"""baseURL = "https://example.invalid/"
timeout = "1s"
disableKinds = ["rss", "sitemap", "taxonomy", "term"]
[params.repositories]
user = "synthetic"
{params}
[security.http]
urls = ['^{endpoint_pattern}/users/synthetic/repos$']
""",
            )
            self.partial("fragments/repositories_github.html")
            self.partial("helpers/container.html")
            target = self.root / "layouts/partials/fragments/repositories_github.html"
            source = target.read_text(encoding="utf-8")
            # Redirect only the fixed API origin in this temporary copy; never call GitHub.
            self.assertEqual(source.count("https://api.github.com"), 1)
            target.write_text(source.replace("https://api.github.com", endpoint), encoding="utf-8")
            self.write(
                "layouts/index.html",
                '{{- partial "fragments/repositories_github.html" (dict "self" . "page_scratch" .Scratch "Params" .Site.Params.repositories "Name" "repositories") -}}',
            )
            self.write("content/_index.md", "+++\ntitle = 'Synthetic'\n+++\n")
            result = self.build(expected=expected)
            return (self.root / "public/index.html").read_text(encoding="utf-8") if expected == 0 else result.stdout + result.stderr

    def test_repositories_sort_count_and_forks(self):
        data = [
            {
                "name": name,
                "fork": fork,
                "stargazers_count": stars,
                "svn_url": f"https://example.invalid/{name}",
                "updated_at": "2020-01-01T00:00:00Z",
                "description": f"Description for {name}",
            }
            for name, fork, stars in [("low", False, 1), ("fork", True, 100), ("high", False, 9)]
        ]
        html = self.repositories(json.dumps(data), params="count = 1")
        dom = helpers.parse_html(html)
        cards = helpers.find_nodes(dom, tag="div", cls="repository")
        self.assertEqual(len(cards), 1)
        self.assertEqual(cards[0].find_one(tag="h5", cls="card-title").text().strip(), "high")
        self.assertIn("9", cards[0].find_one(tag="a").text())
        self.assertEqual(cards[0].find_one(tag="a").attrs.get("href"), "https://example.invalid/high")
        self.assertEqual(cards[0].find_one(tag="a").attrs.get("target"), "_blank")
        self.assertIn("Last updated on: 01/01/2020", cards[0].text())
        self.assertIn("Description for high", cards[0].text())
        self.assertNotIn('href="https://example.invalid/low"', html)
        self.assertNotIn('href="https://example.invalid/fork"', html)

        # Verify descending star order when count = 2 and custom sort by name
        html_two = self.repositories(json.dumps(data), params="count = 2")
        titles_stars = [
            c.find_one(tag="h5", cls="card-title").text().strip()
            for c in helpers.find_nodes(helpers.parse_html(html_two), tag="div", cls="repository")
        ]
        self.assertEqual(titles_stars, ["high", "low"])

        html_by_name = self.repositories(json.dumps(data), params='count = 2\nsort = "name"')
        titles_name = [
            c.find_one(tag="h5", cls="card-title").text().strip()
            for c in helpers.find_nodes(helpers.parse_html(html_by_name), tag="div", cls="repository")
        ]
        self.assertEqual(titles_name, ["low", "high"])

    def test_repositories_allowlist_and_display_forks(self):
        data = [
            {
                "name": name,
                "fork": fork,
                "stargazers_count": 1,
                "svn_url": f"https://example.invalid/{name}",
                "updated_at": "2020-01-01T00:00:00Z",
                "description": f"Desc {name}",
            }
            for name, fork in [("selected", True), ("excluded", False)]
        ]
        html = self.repositories(json.dumps(data), params='display_forks = true\nallowlist = ["selected"]')
        dom = helpers.parse_html(html)
        cards = helpers.find_nodes(dom, tag="div", cls="repository")
        self.assertEqual(len(cards), 1)
        self.assertEqual(cards[0].find_one(tag="h5", cls="card-title").text().strip(), "selected")
        self.assertEqual(cards[0].find_one(tag="a").attrs.get("href"), "https://example.invalid/selected")
        self.assertNotIn('href="https://example.invalid/excluded"', html)

    def test_repositories_empty_list(self):
        html = self.repositories("[]")
        dom = helpers.parse_html(html)
        containers = helpers.find_nodes(dom, tag="div", cls="repositories")
        self.assertEqual(len(containers), 1)
        self.assertEqual(containers[0].find_all(tag="div", cls="repository"), [])

    def test_repositories_not_found(self):
        output = self.repositories("{}", status=404, expected=1)
        self.assertIn("Unable to load GitHub repositories", output)
        self.assertIn("resource not found", output)

    def test_repositories_http_error(self):
        output = self.repositories("{}", status=500, expected=1)
        self.assertIn("Unable to load GitHub repositories", output)
        self.assertIn("500", output)

    def test_repositories_invalid_json(self):
        self.assertIn("unmarshal", self.repositories("invalid JSON", expected=1).lower())


class SmokeTests(HugoCase):
    def full_theme(self, generated_terms: bool = False):
        disable_kinds = '["rss", "sitemap", "taxonomy"]' if generated_terms else '["rss", "sitemap", "taxonomy", "term"]'
        self.write(
            "config.toml",
            f"""baseURL = "https://example.invalid/"
title = "Synthetic Syna"
disableKinds = {disable_kinds}
[outputs]
home = ["HTML", "JSON"]
""",
        )
        self.write("content/_index.md", "+++\ntitle = 'Synthetic home'\n+++\n")
        self.write("content/_index/index.md", "+++\nheadless = true\n+++\n")
        self.write("content/_index/content.md", "+++\nfragment = 'content'\nweight = 10\n+++\nSYNTHETIC_HOME_MARKER\n")
        self.write("content/_global/index.md", "+++\nheadless = true\n+++\n")
        self.write("content/_global/nav.md", "+++\nfragment = 'nav'\nweight = 0\n[asset]\ntext = 'NAV_OK'\n+++\n")
        self.write(
            "content/_global/hero.md",
            "+++\nfragment = 'hero'\ntitle = 'SYNTHETIC_GLOBAL_HERO_MARKER'\nweight = 5\nparticles = true\n[header]\nimage = 'synthetic-hero.svg'\n+++\n",
        )
        self.write(
            "static/images/synthetic-hero.svg",
            '<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2"><rect width="2" height="2" fill="red"/></svg>',
        )
        self.write("content/_global/not-found.md", "+++\nfragment = '404'\ntitle = 'SYNTHETIC_NOT_FOUND_MARKER'\n+++\n")
        if generated_terms:
            self.write(
                "content/page/index.md",
                "+++\ntitle = 'Synthetic page'\ncategories = ['synthetic']\ntags = ['release']\n+++\n",
            )
        else:
            self.write("content/page/index.md", "+++\ntitle = 'Synthetic page'\n+++\n")
        self.write("content/page/content.md", "+++\nfragment = 'content'\n+++\nSYNTHETIC_PAGE_MARKER\n")
        self.write("content/section/_index.md", "+++\ntitle = 'Synthetic section'\n+++\n")
        self.write("content/section/_index/index.md", "+++\nheadless = true\n+++\n")
        self.write("content/section/_index/content.md", "+++\nfragment = 'content'\n+++\nSYNTHETIC_SECTION_MARKER\n")

        self.build("--themesDir", str(self.theme.parent), "--theme", self.theme.name, "--minify")

        home = (self.root / "public/index.html").read_text(encoding="utf-8")
        page = (self.root / "public/page/index.html").read_text(encoding="utf-8")
        section = (self.root / "public/section/index.html").read_text(encoding="utf-8")
        helpers.assert_balanced_html(home, "index.html")
        helpers.assert_balanced_html(page, "page/index.html")
        helpers.assert_balanced_html(section, "section/index.html")
        self.assertIn("SYNTHETIC_HOME_MARKER", home)
        self.assertIn("SYNTHETIC_PAGE_MARKER", page)
        self.assertIn("SYNTHETIC_SECTION_MARKER", section)
        self.assertIn("navbar-toggler", home)
        self.assertIn("navbar-toggler", page)

        index_entries = json.loads((self.root / "public/index.json").read_text(encoding="utf-8"))
        by_permalink = {e["permalink"]: e for e in index_entries if isinstance(e, dict)}
        self.assertIn("https://example.invalid/page/", by_permalink)
        self.assertEqual(by_permalink["https://example.invalid/page/"]["title"], "Synthetic page")
        self.assertIn("SYNTHETIC_PAGE_MARKER", by_permalink["https://example.invalid/page/"]["contents"] or "")

        not_found = (self.root / "public/404.html").read_text(encoding="utf-8")
        self.assertTrue(not_found.lstrip().lower().startswith("<!doctype html>"))
        self.assertNotIn("modal-dialog", not_found)
        helpers.assert_balanced_html(not_found, "404.html")
        self.assertIn("navbar-toggler", not_found)
        self.assertIn("NAV_OK", not_found)
        self.assertIn("SYNTHETIC_GLOBAL_HERO_MARKER", not_found)
        self.assertIn("SYNTHETIC_NOT_FOUND_MARKER", not_found)
        self.assertIn("images/synthetic-hero.svg", not_found)
        self.assertIn("hero-particles particles-js", not_found)
        self.assertIn('window.syna.api.register("hero"', home)
        self.assertNotIn("SYNTHETIC_NOT_FOUND_MARKER", home)
        self.assertNotIn("SYNTHETIC_HOME_MARKER", not_found)
        self.assertGreater(len(list((self.root / "public").glob("style*.css"))), 0)

        if generated_terms:
            for term_path, expected_title in (
                (self.root / "public/categories/synthetic/index.html", "Synthetic \u00b7 Synthetic Syna"),
                (self.root / "public/tags/release/index.html", "Release \u00b7 Synthetic Syna"),
            ):
                self.assertTrue(term_path.is_file(), f"Missing term page: {term_path}")
                term_html = term_path.read_text(encoding="utf-8")
                helpers.assert_balanced_html(term_html, str(term_path.relative_to(self.root / "public")))
                term_dom = helpers.parse_html(term_html)
                self.assertEqual(term_dom.root.find_one(tag="title").text().strip(), expected_title)
                body = term_dom.root.find_one(tag="body")
                self.assertIsNotNone(body)
                self.assertIn("bg-secondary", body.classes)
                self.assertIsNotNone(body.find_one(tag="div", elem_id="react"))
                self.assertIn("NAV_OK", term_html)
                self.assertNotIn("SYNTHETIC_HOME_MARKER", term_html)

    def test_full_theme(self):
        self.full_theme()

    def test_generated_term_and_404_without_file(self):
        self.full_theme(generated_terms=True)

    def test_dev_generator_unit_and_edge_cases(self):
        node_bin = shutil.which("node")
        self.assertIsNotNone(node_bin, "Node.js is required to test dev generators")

        script = r"""
const assert = require("assert");
const fs = require("fs");
const os = require("os");
const path = require("path");
const gen = require(path.resolve(process.argv[1], "_tests/lib/dev-generator"));
const { generateColorsSite } = require(path.resolve(process.argv[1], "_tests/colors-generator"));
const { generateAlignmentsSite } = require(path.resolve(process.argv[1], "_tests/align-generator"));

// parseTomlMarkdown: LF, CRLF, with/without tables, invalid frontmatter
assert.strictEqual(gen.parseTomlMarkdown("# Just markdown\nNo frontmatter"), null);
const lf = gen.parseTomlMarkdown('+++\nfragment = "hero"\nbackground = "dark"\n[header]\n  image = "x.jpg"\n+++\nBody\n');
assert(lf && lf.topLevel.includes('background = "dark"') && lf.tables.includes("[header]") && lf.rest.includes("Body"));
const crlf = gen.parseTomlMarkdown('+++\r\nfragment = "content"\r\ntitle = "Hi"\r\n+++\r\nBody\r\n');
assert(crlf && crlf.topLevel.includes('title = "Hi"') && crlf.tables === "" && crlf.rest.includes("Body"));

// isBlacklisted & rewriteWeight
assert.strictEqual(gen.isBlacklisted("items", "items-only"), true);
assert.strictEqual(gen.isBlacklisted("embed", "embed_video"), true);
assert.strictEqual(gen.isBlacklisted("items", "regular"), false);
assert.strictEqual(gen.rewriteWeight('weight = 10\ntitle = "A"', 120), 'weight = 120\ntitle = "A"');
assert.strictEqual(gen.rewriteWeight('title = "A"', 120), 'weight = 120\ntitle = "A"');

// parseCliOptions: defaults, space-separated, and equals-separated flags
const defaultOpts = gen.parseCliOptions([], "exampleSite/content/dev/colors");
assert.strictEqual(defaultOpts.fragmentsDir, path.resolve(process.argv[1], "exampleSite/content/fragments"));
assert.strictEqual(defaultOpts.outDir, path.resolve(process.argv[1], "exampleSite/content/dev/colors"));
const spaceOpts = gen.parseCliOptions(["--root", "/tmp/r1", "--out", "/tmp/o1"], "dev/out");
assert.strictEqual(spaceOpts.root, path.resolve("/tmp/r1"));
assert.strictEqual(spaceOpts.fragmentsDir, path.resolve("/tmp/r1/exampleSite/content/fragments"));
assert.strictEqual(spaceOpts.outDir, path.resolve("/tmp/o1"));
const eqOpts = gen.parseCliOptions(["--root=/tmp/r2", "--out=/tmp/o2"], "dev/out");
assert.strictEqual(eqOpts.root, path.resolve("/tmp/r2"));
assert.strictEqual(eqOpts.outDir, path.resolve("/tmp/o2"));

// End-to-end synthetic fixture for colors & alignments edge cases
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "syna-devgen-"));
try {
  const fragRoot = path.join(tmp, "fragments");
  const write = (rel, content) => {
    const p = path.join(fragRoot, rel);
    fs.mkdirSync(path.dirname(p), { recursive: true });
    fs.writeFileSync(p, content, "utf8");
  };
  write("hero/hero.md", '+++\nfragment = "hero"\nbackground = "dark"\ntitle = "Hero"\n[header]\n  image = "header.jpg"\n+++\n');
  write("hero/nested-hero/index.md", '+++\nfragment = "hero"\nbackground = "light"\ntitle = "NestedHero"\n+++\n');
  write("hero/nested-hero/keep.png", "PNGDATA");
  write("hero/nested-hero/header.jpg", "SKIPME");
  write("embed/embed_video.md", '+++\nfragment = "embed"\nbackground = "light"\ntitle = "Skip"\n+++\n');
  write("404/notfound.md", '+++\nfragment = "404"\nbackground = "light"\ntitle = "404"\n+++\n');
  write("react-portal/counter.md", '+++\nfragment = "react-portal"\nbackground = "light"\ntitle = "Counter"\n+++\n');
  write("react-portal/config.md", '+++\nfragment = "config"\n[[config]]\n  type = "js"\n  resource = "counter.js"\n+++\n');
  write("react-portal/helper.md", '+++\nfragment = "content"\ndisabled = true\n+++\nDisabled companion\n');
  write("item/item.md", '+++\nfragment = "item"\nbackground = "light"\ntitle = "Item"\nalign = "left"\n#title_align = "center"\n+++\n');

  const colorsOut = path.join(tmp, "out-colors");
  generateColorsSite({ fragmentsDir: fragRoot, outDir: colorsOut });

  // Blacklisted embed_video and 404 skipped
  assert.strictEqual(fs.existsSync(path.join(colorsOut, "dev-embed")), false);
  assert.strictEqual(fs.existsSync(path.join(colorsOut, "dev-404")), false);

  // Hero header.jpg stripped and all 5 backgrounds generated; nested bundle copies non-blacklisted assets only
  for (const bg of ["white", "light", "secondary", "dark", "primary"]) {
    const heroFile = fs.readFileSync(path.join(colorsOut, "dev-hero", `hero-${bg}.md`), "utf8");
    assert(heroFile.includes(`background = "${bg}"`), `missing bg ${bg}`);
    assert(!heroFile.includes("header.jpg"), "header.jpg should be stripped");
    assert.strictEqual(
      fs.readFileSync(path.join(colorsOut, "dev-hero", `nested-hero-${bg}`, "keep.png"), "utf8"),
      "PNGDATA"
    );
    assert.strictEqual(
      fs.existsSync(path.join(colorsOut, "dev-hero", `nested-hero-${bg}`, "header.jpg")),
      false
    );
  }

  // Companion config.md gets react-portal multi-background script & disabled companion copied
  const cfgOut = fs.readFileSync(path.join(colorsOut, "dev-react-portal", "config.md"), "utf8");
  assert(cfgOut.includes('#counter-" + bg + " [data-portal]'));
  assert(fs.existsSync(path.join(colorsOut, "dev-react-portal", "helper.md")));

  // Alignments: title_align uncommented/set and item align rewritten
  const alignOut = path.join(tmp, "out-align");
  generateAlignmentsSite({ fragmentsDir: fragRoot, outDir: alignOut });
  for (const align of ["left", "center", "right"]) {
    const itemFile = fs.readFileSync(path.join(alignOut, "dev-item", `item-${align}.md`), "utf8");
    assert(itemFile.includes(`title_align = "${align}"`), `missing title_align ${align}`);
    assert(itemFile.includes(`align = "${align}"`), `missing align ${align}`);
  }
} finally {
  fs.rmSync(tmp, { recursive: true, force: true });
}
"""
        proc = subprocess.run(
            [node_bin, "-e", script, str(self.theme)],
            capture_output=True,
            text=True,
        )
        self.assertEqual(proc.returncode, 0, f"Dev generator unit test failed:\n{proc.stdout}\n{proc.stderr}")

    def test_example_site_dev_colors_and_alignments(self):
        node_bin = shutil.which("node")
        self.assertIsNotNone(node_bin, "Node.js is required to test dev generators")

        work_root = self.root / "dev_sections"
        work_root.mkdir(parents=True, exist_ok=True)
        for section, script_rel in (
            ("colors", "_tests/colors-generator/index.js"),
            ("alignments", "_tests/align-generator/index.js"),
        ):
            gen_root = work_root / section
            subprocess.run(
                [
                    node_bin,
                    str(self.theme / script_rel),
                    "--root",
                    str(self.theme),
                    "--out",
                    str(gen_root),
                ],
                check=True,
                capture_output=True,
                text=True,
            )
            ref_root = self.theme / "exampleSite/content/dev" / section
            gen_files = sorted(p.relative_to(gen_root) for p in gen_root.rglob("*") if p.is_file())
            ref_files = sorted(p.relative_to(ref_root) for p in ref_root.rglob("*") if p.is_file())
            self.assertEqual(
                gen_files,
                ref_files,
                f"Generated dev/{section} file tree differs from committed exampleSite/content/dev/{section}",
            )
            for rel in ref_files:
                self.assertEqual(
                    (gen_root / rel).read_bytes(),
                    (ref_root / rel).read_bytes(),
                    f"Generated dev/{section}/{rel} differs from committed file",
                )

        pub_dir, _ = helpers.get_shared_offline_example_site()

        colors_index = (pub_dir / "dev/colors/index.html").read_text(encoding="utf-8")
        color_dirs = sorted(d for d in (pub_dir / "dev/colors").iterdir() if d.is_dir() and d.name.startswith("dev-"))
        self.assertEqual(len(color_dirs), 24, f"Expected 24 dev/colors pages, got {len(color_dirs)}")
        for d in color_dirs:
            self.assertIn(f"/dev/colors/{d.name}/", colors_index)
            html = (d / "index.html").read_text(encoding="utf-8")
            for bg in ("bg-white", "bg-light", "bg-secondary", "bg-dark", "bg-primary"):
                self.assertIn(bg, html, f"{d.name} missing {bg}")

        buttons_colors = (pub_dir / "dev/colors/dev-buttons/index.html").read_text(encoding="utf-8")
        for variant in ("buttons-icons", "buttons-outline", "buttons"):
            for bg in ("white", "light", "secondary", "dark", "primary"):
                self.assertIn(f'id="{variant}-{bg}"', buttons_colors)

        toc_colors = (pub_dir / "dev/colors/dev-toc/index.html").read_text(encoding="utf-8")
        self.assertEqual(toc_colors.count('<div class="toc">'), 5)
        self.assertNotIn("could not be found", toc_colors)

        portal_colors = (pub_dir / "dev/colors/dev-react-portal/index.html").read_text(encoding="utf-8")
        self.assertIn("counter.js", portal_colors)
        self.assertIn('#counter-" + bg + " [data-portal]', portal_colors)
        for bg in ("white", "light", "secondary", "dark", "primary"):
            self.assertIn(f'id="counter-{bg}"', portal_colors)

        hero_colors = (pub_dir / "dev/colors/dev-hero/index.html").read_text(encoding="utf-8")
        self.assertNotIn("header.jpg", hero_colors)

        aligns_index = (pub_dir / "dev/alignments/index.html").read_text(encoding="utf-8")
        align_dirs = sorted(
            d for d in (pub_dir / "dev/alignments").iterdir() if d.is_dir() and d.name.startswith("dev-")
        )
        self.assertEqual(len(align_dirs), 16, f"Expected 16 dev/alignments pages, got {len(align_dirs)}")
        for d in align_dirs:
            self.assertIn(f"/dev/alignments/{d.name}/", aligns_index)
            html = (d / "index.html").read_text(encoding="utf-8")
            for align in ("left", "center", "right"):
                self.assertRegex(
                    html,
                    rf'id="[^"]*-{align}"',
                    f"{d.name} missing -{align} alignment fragment",
                )

        for name in ("dev-buttons", "dev-pricing", "dev-items"):
            html = (pub_dir / "dev/alignments" / name / "index.html").read_text(encoding="utf-8")
            for cls in ("text-left", "text-center", "text-right"):
                self.assertIn(cls, html, f"alignments/{name} missing {cls}")

        item_aligns = (pub_dir / "dev/alignments/dev-item/index.html").read_text(encoding="utf-8")
        self.assertIn("order-lg-1 pr-lg-5", item_aligns)
        self.assertIn("order-lg-1 text-center", item_aligns)
        self.assertIn("order-lg-12 pl-lg-5", item_aligns)


if __name__ == "__main__":
    OPTIONS, remaining = PARSER.parse_known_args()
    helpers.set_hugo_bin(OPTIONS.hugo)
    helpers.set_theme_root(OPTIONS.theme_root)
    helpers.set_artifacts_dir(OPTIONS.artifacts)

    groups = {
        "language": FragmentLanguageTests,
        "paths": FragmentPathTests,
        "css": CssTests,
        "navigation": NavigationTests,
        "repositories": RepositoriesTests,
        "smoke": SmokeTests,
    }
    extra_modules = {
        "architecture": [test_architecture],
        "partials": list(PARTIAL_TEST_MODULES.values()),
        **{k: [v] for k, v in PARTIAL_TEST_MODULES.items()},
        "browser": [test_browser_e2e],
    }
    if OPTIONS.group == "all" and remaining:
        unittest.main(argv=[sys.argv[0], *remaining], verbosity=2)
    else:
        if remaining:
            PARSER.error(f"Unrecognized arguments when --group={OPTIONS.group}: {' '.join(remaining)}")
        loader = unittest.defaultTestLoader
        suite = unittest.TestSuite()
        if OPTIONS.group == "all":
            for cls in groups.values():
                suite.addTests(loader.loadTestsFromTestCase(cls))
            for mod in (test_architecture, *PARTIAL_TEST_MODULES.values(), test_browser_e2e):
                suite.addTests(loader.loadTestsFromModule(mod))
        elif OPTIONS.group in groups:
            suite.addTests(loader.loadTestsFromTestCase(groups[OPTIONS.group]))
        else:
            for mod in extra_modules[OPTIONS.group]:
                suite.addTests(loader.loadTestsFromModule(mod))
        result = unittest.TextTestRunner(verbosity=2).run(suite)
        raise SystemExit(not result.wasSuccessful() or bool(result.unexpectedSuccesses))
