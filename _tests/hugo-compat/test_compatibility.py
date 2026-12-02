#!/usr/bin/env python3
"""Hugo compatibility regression tests for Syna (stdlib-only)."""

import argparse
from contextlib import contextmanager
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import threading
import unittest

REPO_ROOT = Path(__file__).resolve().parents[2]
DEFAULT_HUGO = shutil.which("hugo") or "hugo"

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
    choices=["language", "paths", "css", "navigation", "repositories", "smoke", "all"],
    default="all",
    help="Test group to execute",
)
OPTIONS = PARSER.parse_args([])

# 1x1 transparent PNG bytes for page-level image resource tests.
PNG_1X1 = (
    b"\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01"
    b"\x08\x06\x00\x00\x00\x1f\x15c4\x00\x00\x00\rIDATx\x9cc`\x00\x02\x00"
    b"\x00\x05\x00\x01\r\n-\xb4\x00\x00\x00\x00IEND\xaeB`\x82"
)


def find_dart_sass_dir(theme_root: Path) -> Path | None:
    for root in (theme_root, REPO_ROOT):
        node_modules = root / "node_modules"
        if not node_modules.is_dir():
            continue
        for candidate in sorted(node_modules.glob("sass-embedded-*/dart-sass")):
            exe = candidate / "sass"
            if exe.is_file() and subprocess.run([str(exe), "--version"], capture_output=True).returncode == 0:
                return candidate
    return None


class HugoCase(unittest.TestCase):
    def setUp(self):
        self.theme = OPTIONS.theme_root.resolve()
        self.dart_sass_dir = find_dart_sass_dir(self.theme)
        if OPTIONS.artifacts:
            self.root = OPTIONS.artifacts.resolve() / self.id().split(".")[-1]
            self.root.mkdir(parents=True, exist_ok=False)
        else:
            temp = tempfile.TemporaryDirectory(prefix="syna-hugo-")
            self.addCleanup(temp.cleanup)
            self.root = Path(temp.name)

    @contextmanager
    def site_dir(self, subname: str | None = None):
        if subname is None:
            yield self.root
            return
        if OPTIONS.artifacts:
            path = self.root / subname
            path.mkdir(parents=True, exist_ok=False)
            yield path
            return
        with tempfile.TemporaryDirectory(prefix=f"syna-hugo-{subname}-") as tmp:
            yield Path(tmp)

    def write(self, path: str, content: str | bytes, site: Path | None = None):
        target = (site or self.root) / path
        target.parent.mkdir(parents=True, exist_ok=True)
        if isinstance(content, bytes):
            target.write_bytes(content)
        else:
            target.write_text(content, encoding="utf-8")

    def partial(self, path: str, site: Path | None = None):
        target = (site or self.root) / "layouts/partials" / path
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(self.theme / "layouts/partials" / path, target)

    def base_config(self, extra: str = "") -> str:
        return (
            f'baseURL = "https://example.test/"\n'
            f'title = "Syna Test"\n'
            f'theme = "{self.theme.name}"\n'
            f'locale = "en-us"\n'
            f'defaultContentLanguage = "en"\n'
            f'disableKinds = ["rss", "taxonomy"]\n'
            f'[params.custom]\n'
            f'  favicon = "favicon.ico"\n'
            f'{extra}'
        )

    def build(
        self,
        *args: str,
        site: Path | None = None,
        expected: int = 0,
        extra_env: dict[str, str] | None = None,
        use_theme: bool = False,
    ) -> subprocess.CompletedProcess[str]:
        target_site = site or self.root
        hugo_path = Path(OPTIONS.hugo)
        hugo_bin = str(hugo_path.resolve()) if hugo_path.exists() else (shutil.which(OPTIONS.hugo) or OPTIONS.hugo)

        command = [hugo_bin, "--source", str(target_site)]
        if "--destination" not in args:
            command.extend(["--destination", str(target_site / "public")])
        command.extend(["--cacheDir", str(target_site / "cache"), "--ignoreCache", "--logLevel", "info"])
        if use_theme and "--themesDir" not in args:
            command.extend(["--themesDir", str(self.theme.parent)])
        command.extend(args)

        env = {
            key: value
            for key, value in os.environ.items()
            if not key.startswith("HUGO_") and "PROXY" not in key.upper()
        }
        env.update(GOMAXPROCS="2", HUGO_RESOURCEDIR=str(target_site / "resources"))
        if self.dart_sass_dir and self.dart_sass_dir.is_dir():
            env["PATH"] = f"{self.dart_sass_dir}:{env.get('PATH', '')}"
        if extra_env:
            env.update(extra_env)

        result = subprocess.run(command, capture_output=True, text=True, env=env, timeout=30)
        combined = result.stdout + result.stderr
        (target_site / "command.json").write_text(json.dumps(command, indent=2), encoding="utf-8")
        (target_site / "build.log").write_text(combined, encoding="utf-8")
        (target_site / "build-result.json").write_text(
            json.dumps(
                {
                    "exit_code": result.returncode,
                    "expected_success": expected == 0,
                    "environment": {"GOMAXPROCS": "2", "HUGO_RESOURCEDIR": str(target_site / "resources")},
                },
                indent=2,
            ),
            encoding="utf-8",
        )
        if expected == 0:
            self.assertEqual(result.returncode, 0, combined)
            for line in combined.splitlines():
                if re.search(r"^(WARN|ERROR)\b|\bdeprecated\b", line, re.IGNORECASE):
                    self.fail(f"Unexpected Hugo warning/deprecation:\n{line}\nFull output:\n{combined}")
        else:
            self.assertNotEqual(result.returncode, 0, combined)
        return result


class FragmentLanguageTests(HugoCase):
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

    def test_language_selection(self):
        self.language_fixture()
        self.build()
        de = json.loads((self.root / "public/de/page/index.html").read_text(encoding="utf-8"))
        en = json.loads((self.root / "public/en/page/index.html").read_text(encoding="utf-8"))
        self.assertEqual(de, ["local-de"])
        self.assertEqual(en, ["local-en"])

    def test_multilingual_fragments_and_navigation_full_theme(self):
        with self.site_dir("full-theme") as site:
            config = self.base_config(
                '\n[languages]\n'
                '  [languages.en]\n'
                '    locale = "en-US"\n'
                '    weight = 1\n'
                '  [languages.de]\n'
                '    locale = "de-DE"\n'
                '    weight = 2\n'
            )
            self.write("hugo.toml", config, site=site)
            self.write("content/_global/index.md", "+++\nheadless = true\n+++\n", site=site)
            self.write("content/_global/nav.md", '+++\nfragment = "nav"\nweight = 10\n+++\n', site=site)
            self.write("content/_index.md", '+++\ntitle = "Home"\n+++\n', site=site)
            self.write("content/_index.de.md", '+++\ntitle = "Start"\n+++\n', site=site)
            self.write("content/_index/index.md", "+++\nheadless = true\n+++\n", site=site)
            self.write("content/_index/index.de.md", "+++\nheadless = true\n+++\n", site=site)
            self.write("content/_index/hero.md", '+++\nfragment = "hero"\nweight = 20\ntitle = "ENGLISH_HERO"\n+++\n', site=site)
            self.write("content/_index/hero.de.md", '+++\nfragment = "hero"\nweight = 20\ntitle = "DEUTSCH_HERO"\n+++\n', site=site)
            self.write(
                "content/_index/fallback.md",
                '+++\nfragment = "content"\nweight = 30\ntitle = "SHARED_FALLBACK"\n+++\nSHARED_BODY\n',
                site=site,
            )

            self.build(site=site, use_theme=True)

            en_html = (site / "public/index.html").read_text(encoding="utf-8")
            de_html = (site / "public/de/index.html").read_text(encoding="utf-8")

            self.assertIn("ENGLISH_HERO", en_html)
            self.assertNotIn("DEUTSCH_HERO", en_html)
            self.assertIn("SHARED_FALLBACK", en_html)
            self.assertIn('href="/de"', en_html)

            self.assertIn("DEUTSCH_HERO", de_html)
            self.assertNotIn("ENGLISH_HERO", de_html)
            self.assertIn("SHARED_FALLBACK", de_html)
            self.assertIn('<html lang="de-DE">', de_html)


class FragmentPathTests(FragmentLanguageTests):
    test_language_selection = None
    test_multilingual_fragments_and_navigation_full_theme = None

    def test_global_fallback(self):
        self.language_fixture(globals=True)
        self.build()
        de = json.loads((self.root / "public/de/page/index.html").read_text(encoding="utf-8"))
        en = json.loads((self.root / "public/en/page/index.html").read_text(encoding="utf-8"))
        self.assertCountEqual(de, ["global-de", "global-fallback", "local-de"])
        self.assertCountEqual(en, ["global-en", "global-fallback", "local-en"])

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
        self.assertIn("local", de)
        self.assertNotIn("global", de)
        self.assertEqual(de.count("local"), 1)

    def test_not_found_fragments(self):
        self.language_fixture(globals=True)
        template = (self.root / "layouts/_default/single.html").read_text(encoding="utf-8")
        self.write("layouts/404.html", template.replace('(dict "root" .', '(dict "is_404" true "root" .'))
        self.build()
        self.assertCountEqual(
            json.loads((self.root / "public/de/404.html").read_text(encoding="utf-8")),
            ["global-de", "global-fallback"],
        )
        self.assertCountEqual(
            json.loads((self.root / "public/en/404.html").read_text(encoding="utf-8")),
            ["global-en", "global-fallback"],
        )

    def test_global_section_and_local_precedence_with_resources(self):
        self.write("hugo.toml", self.base_config())
        self.write("content/_global/index.md", "+++\nheadless = true\n+++\n")
        self.write("content/_global/banner.md", '+++\nfragment = "content"\nweight = 10\ntitle = "ROOT_GLOBAL_BANNER"\n+++\n')
        self.write("content/_index.md", '+++\ntitle = "Home"\n+++\n')
        self.write("content/_index/index.md", "+++\nheadless = true\n+++\n")
        self.write(
            "content/_index/hero.md",
            '+++\nfragment = "hero"\nweight = 20\ntitle = "HOME_BUNDLE_HERO"\n[asset]\n  image = "home.png"\n+++\n',
        )
        self.write("content/_index/home.png", PNG_1X1)
        self.write("content/docs/_global/index.md", "+++\nheadless = true\n+++\n")
        self.write("content/docs/_global/banner.md", '+++\nfragment = "content"\nweight = 10\ntitle = "SECTION_GLOBAL_BANNER"\n+++\n')
        self.write("content/docs/_index.md", '+++\ntitle = "Docs"\n+++\n')
        self.write("content/docs/_index/index.md", "+++\nheadless = true\n+++\n")
        self.write("content/docs/_index/hero.md", '+++\nfragment = "hero"\nweight = 20\ntitle = "DOCS_SECTION_HERO"\n+++\n')
        self.write("content/docs/guide/index.md", '+++\ntitle = "Guide"\n+++\n')
        self.write("content/docs/guide/banner.md", '+++\nfragment = "content"\nweight = 10\ntitle = "LOCAL_PAGE_BANNER"\n+++\n')

        self.build(use_theme=True)

        home_html = (self.root / "public/index.html").read_text(encoding="utf-8")
        docs_html = (self.root / "public/docs/index.html").read_text(encoding="utf-8")
        guide_html = (self.root / "public/docs/guide/index.html").read_text(encoding="utf-8")

        self.assertIn("ROOT_GLOBAL_BANNER", home_html)
        self.assertIn("HOME_BUNDLE_HERO", home_html)
        self.assertIn("/_index/home.png", home_html)

        self.assertIn("SECTION_GLOBAL_BANNER", docs_html)
        self.assertNotIn("ROOT_GLOBAL_BANNER", docs_html)
        self.assertIn("DOCS_SECTION_HERO", docs_html)

        self.assertIn("LOCAL_PAGE_BANNER", guide_html)
        self.assertNotIn("SECTION_GLOBAL_BANNER", guide_html)

    def test_list_fragment_edge_cases_and_hugo_demo_mode(self):
        with self.site_dir("list") as site:
            self.write("hugo.toml", self.base_config(), site=site)
            self.write("content/_global/index.md", "+++\nheadless = true\n+++\n", site=site)
            self.write(
                "content/_global/list.md",
                '+++\nfragment = "list"\nweight = 10\ncollapsible = true\nsummary = false\n+++\n',
                site=site,
            )
            self.write("content/_index.md", '+++\ntitle = "Home"\n+++\n', site=site)
            self.write("content/about.md", '+++\ntitle = "About"\n+++\n', site=site)
            self.write("content/posts/_index.md", '+++\ntitle = "Posts"\n+++\n', site=site)
            self.write("content/posts/flat.md", '+++\ntitle = "Flat Post"\n+++\nFlat post body\n', site=site)

            self.build(site=site, use_theme=True)
            posts_html = (site / "public/posts/index.html").read_text(encoding="utf-8")
            about_html = (site / "public/about/index.html").read_text(encoding="utf-8")
            self.assertIn("Flat Post", posts_html)
            self.assertIn("list-page-", posts_html)
            self.assertIn("About", about_html)

        demo_files = {
            "hugo.toml": self.base_config(),
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/toc.md": '+++\nfragment = "toc"\nweight = 10\ncontent = "missing/content.md"\n+++\n',
        }
        with self.site_dir("demo-mode-on") as site:
            for rel, body in demo_files.items():
                self.write(rel, body, site=site)
            self.build(site=site, use_theme=True, extra_env={"HUGO_DEMO_MODE": "true"})
            self.assertTrue((site / "public/index.html").is_file())

        with self.site_dir("demo-mode-off") as site:
            for rel, body in demo_files.items():
                self.write(rel, body, site=site)
            proc = self.build(site=site, use_theme=True, expected=1)
            combined = proc.stderr + proc.stdout
            self.assertIn("The content fragment (path: missing/content.md) could not be found.", combined)
            self.assertNotIn("is not whitelisted", combined)


class NavigationTests(HugoCase):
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
        self.assertIn("navbar-toggler", html)
        self.assertNotIn('href="/en"', html)
        self.assertNotIn('href="/de"', html)

    def test_navigation_two_languages(self):
        self.navigation(True)
        html = (self.root / "public/index.html").read_text(encoding="utf-8")
        self.assertIn('href="/en"', html)
        self.assertIn('href="/de"', html)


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
        css_text = css_files[0].read_text(encoding="utf-8")
        self.assertIn(".synthetic", css_text)
        self.assertIn("#123", css_text)
        html = (self.root / "public/index.html").read_text(encoding="utf-8")
        self.assertIn(css_files[0].name, html)

    def test_css_isolated_head_production(self):
        self.css_build(False)

    def test_css_isolated_head_development(self):
        self.css_build(True)

    def test_theme_scss_dev_and_prod(self):
        fixture = {
            "hugo.toml": self.base_config(),
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "CSS"\n+++\n',
        }
        with self.site_dir("dev") as site:
            for rel, body in fixture.items():
                self.write(rel, body, site=site)
            self.build("--environment", "development", site=site, use_theme=True)
            dev_css = site / "public/style.css"
            dev_map = site / "public/style.css.map"
            self.assertTrue(dev_css.is_file())
            self.assertTrue(dev_map.is_file())
            self.assertIn(".scroll-to-top", dev_css.read_text(encoding="utf-8"))

        with self.site_dir("prod") as site:
            for rel, body in fixture.items():
                self.write(rel, body, site=site)
            self.build("--minify", site=site, use_theme=True)
            prod_css_files = list((site / "public").glob("style.min.*.css"))
            self.assertEqual(len(prod_css_files), 1)
            self.assertEqual(list((site / "public").glob("*.map")), [])
            self.assertIn(".scroll-to-top", prod_css_files[0].read_text(encoding="utf-8"))

    def _fa_fixture(self, extra_config: str = "", extra_files: dict[str, str] | None = None) -> dict[str, str]:
        fixture = {
            "hugo.toml": self.base_config(extra_config),
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "CSS"\n+++\n',
        }
        if extra_files:
            fixture.update(extra_files)
        return fixture

    def _build_fa_css(self, subname: str, extra_config: str = "", extra_files: dict[str, str] | None = None) -> str:
        with self.site_dir(subname) as site:
            for rel, body in self._fa_fixture(extra_config, extra_files).items():
                self.write(rel, body, site=site)
            self.build("--environment", "development", site=site, use_theme=True)
            return (site / "public/style.css").read_text(encoding="utf-8")

    def test_fontawesome_subsets_builtin_styles(self):
        default_css = self._build_fa_css("default")
        for token in ("fa-regular-400", "fa-solid-900", "fa-brands-400", ".far{", ".fas{", ".fab{", ".fa-github"):
            self.assertIn(token, default_css)

        subset_css = self._build_fa_css(
            "subset-solid-brands",
            extra_config='\n[params.fontawesome]\n  subsets = ["solid", "brands"]\n',
        )
        for token in ("fa-solid-900", "fa-brands-400", ".fas{", ".fab{", ".fa-github"):
            self.assertIn(token, subset_css)
        for absent in ("fa-regular-400", ".far{"):
            self.assertNotIn(absent, subset_css)

        empty_subset_css = self._build_fa_css(
            "subset-empty",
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
            "custom-subset",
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
            "pro-all",
            extra_config="\n[params.fontawesome]\n  pro = true\n",
            extra_files={
                "assets/styles/fontawesome/light.scss": light_scss,
                "assets/styles/fontawesome/duotone.scss": duotone_scss,
            },
        )
        for token in ("fa-regular-400", "fa-solid-900", "fa-brands-400", "fa-light-300", "fa-duotone-900"):
            self.assertIn(token, pro_css)

        pro_subset_css = self._build_fa_css(
            "pro-subset",
            extra_config='\n[params.fontawesome]\n  pro = true\n  subsets = ["solid", "light"]\n',
            extra_files={"assets/styles/fontawesome/light.scss": light_scss},
        )
        for token in ("fa-solid-900", "fa-light-300"):
            self.assertIn(token, pro_subset_css)
        for absent in ("fa-regular-400", "fa-brands-400", "fa-duotone-900"):
            self.assertNotIn(absent, pro_subset_css)

        disabled_css = self._build_fa_css(
            "disabled-with-subsets",
            extra_config='\n[params.fontawesome]\n  disabled = true\n  subsets = ["solid", "brands"]\n',
        )
        for absent in ("fa-regular-400", "fa-solid-900", "fa-brands-400", ".fa-github"):
            self.assertNotIn(absent, disabled_css)


class RepositoriesTests(HugoCase):
    @contextmanager
    def api(self, body: str, status: int = 200):
        payload = body.encode()

        class Handler(BaseHTTPRequestHandler):
            def do_GET(self):
                self.send_response(status)
                self.send_header("Content-Type", "application/json")
                self.end_headers()
                self.wfile.write(payload)

            def log_message(self, *args):
                pass

        server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        thread = threading.Thread(target=server.serve_forever, daemon=True)
        thread.start()
        try:
            yield f"http://127.0.0.1:{server.server_port}"
        finally:
            server.shutdown()
            server.server_close()
            thread.join()

    def repositories(self, body: str, status: int = 200, params: str = "", expected: int = 0) -> str:
        with self.api(body, status) as endpoint:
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
            }
            for name, fork, stars in [("low", False, 1), ("fork", True, 100), ("high", False, 9)]
        ]
        html = self.repositories(json.dumps(data), params="count = 1")
        self.assertIn('href="https://example.invalid/high"', html)
        self.assertNotIn('href="https://example.invalid/low"', html)
        self.assertNotIn('href="https://example.invalid/fork"', html)

    def test_repositories_allowlist_and_display_forks(self):
        data = [
            {
                "name": name,
                "fork": fork,
                "stargazers_count": 1,
                "svn_url": f"https://example.invalid/{name}",
                "updated_at": "2020-01-01T00:00:00Z",
            }
            for name, fork in [("selected", True), ("excluded", False)]
        ]
        html = self.repositories(json.dumps(data), params='display_forks = true\nallowlist = ["selected"]')
        self.assertIn('href="https://example.invalid/selected"', html)
        self.assertNotIn('href="https://example.invalid/excluded"', html)

    def test_repositories_empty_list(self):
        self.assertNotIn('class="card"', self.repositories("[]"))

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
        self.assertIn("SYNTHETIC_HOME_MARKER", home)
        self.assertIn("SYNTHETIC_PAGE_MARKER", page)
        self.assertIn("SYNTHETIC_SECTION_MARKER", section)
        self.assertIn("navbar-toggler", home)
        self.assertIn("navbar-toggler", page)
        self.assertGreater(len(json.loads((self.root / "public/index.json").read_text(encoding="utf-8"))), 0)

        not_found = (self.root / "public/404.html").read_text(encoding="utf-8")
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
            for term_path in (
                self.root / "public/categories/synthetic/index.html",
                self.root / "public/tags/release/index.html",
            ):
                self.assertTrue(term_path.is_file(), f"Missing term page: {term_path}")
                term_html = term_path.read_text(encoding="utf-8")
                self.assertIn("<html", term_html)
                self.assertIn("NAV_OK", term_html)
                self.assertNotIn("SYNTHETIC_HOME_MARKER", term_html)

    def test_full_theme(self):
        self.full_theme()

    def test_generated_term_and_404_without_file(self):
        self.full_theme(generated_terms=True)


if __name__ == "__main__":
    OPTIONS, remaining = PARSER.parse_known_args()
    groups = {
        "language": FragmentLanguageTests,
        "paths": FragmentPathTests,
        "css": CssTests,
        "navigation": NavigationTests,
        "repositories": RepositoriesTests,
        "smoke": SmokeTests,
    }
    if OPTIONS.group == "all" and remaining:
        unittest.main(argv=[sys.argv[0], *remaining], verbosity=2)
    else:
        if remaining:
            PARSER.error(f"Unrecognized arguments when --group={OPTIONS.group}: {' '.join(remaining)}")
        classes = list(groups.values()) if OPTIONS.group == "all" else [groups[OPTIONS.group]]
        suite = unittest.TestSuite(unittest.defaultTestLoader.loadTestsFromTestCase(c) for c in classes)
        result = unittest.TextTestRunner(verbosity=2).run(suite)
        raise SystemExit(not result.wasSuccessful())
