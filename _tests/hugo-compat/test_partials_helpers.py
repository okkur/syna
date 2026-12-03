#!/usr/bin/env python3
"""Tests for Syna helper partials in layouts/partials/helpers/."""

from __future__ import annotations

import json
import re
import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    assert_balanced_html,
    built_site,
    find_nodes,
    parse_html,
)


class HelperPartialsTests(unittest.TestCase):
    def test_warning_helper_strict_hugo_demo_mode_demo_mode_and_debug_toggle(self):
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/toc.md": (
                '+++\nfragment = "toc"\nweight = 10\n'
                'content = "missing/content.md"\n+++\n'
            ),
        }

        # Strict mode (no demo env): build fails with errorf message
        with built_site(files, expect_ok=False, minimal_assets=True) as (_, _, proc):
            self.assertNotEqual(proc.returncode, 0)
            combined = proc.stderr + proc.stdout
            self.assertIn("The content fragment (path: missing/content.md) could not be found.", combined)
            self.assertNotIn("is not whitelisted", combined)

        # HUGO_DEMO_MODE=true with debug=false: succeeds and suppresses .alert-danger
        with built_site(
            files,
            extra_config="\n[params]\n  debug = false\n",
            extra_env={"HUGO_DEMO_MODE": "true"},
            minimal_assets=True,
        ) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertEqual(parse_html(html).root.find_all(tag="div", cls="alert-danger"), [])

        # DEMO_MODE=true (with security.funcs.getenv allowlist) + debug=true: succeeds and renders .alert-danger
        demo_cfg = (
            '\n[security.funcs]\n'
            '  getenv = ["^HUGO_", "^CI$", "^DEMO_MODE$"]\n'
            '[params]\n'
            '  debug = true\n'
        )
        with built_site(
            files,
            extra_config=demo_cfg,
            extra_env={"DEMO_MODE": "true"},
            minimal_assets=True,
        ) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            alerts = parse_html(html).root.find_all(tag="div", cls="alert-danger")
            self.assertEqual(len(alerts), 1)
            self.assertIn("The content fragment (path: missing/content.md) could not be found.", alerts[0].text())

    def test_deprecation_warning_and_container_custom_padding(self):
        base_files = {
            "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/body.md": (
                '+++\nfragment = "content"\nweight = 10\npadding = "py-2"\ntitle = "PAD"\n+++\nText\n'
            ),
        }
        with built_site(base_files, extra_config="\n[params]\n  debug = true\n", minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            dom = parse_html(html)
            sec = dom.root.find_one(tag="section", elem_id="body")
            self.assertIsNotNone(sec)
            container = sec.find_one(tag="div", cls="container")
            self.assertIsNotNone(container)
            self.assertIn("py-2", container.classes)
            self.assertNotIn("py-5", container.classes)

            # Parse the exact JSON array emitted into var messages = [...]
            match = re.search(r"var messages = (\[.*?\]);", html)
            self.assertIsNotNone(match, "Expected var messages = [...] in deprecation-warning script")
            messages = json.loads(match.group(1))
            self.assertEqual(
                messages,
                ["FrontMatter variable 'padding' is experimental and may get removed without notice"],
            )
            self.assertIn("console.warn('Syna deprecation warning:', message);", html)

        with built_site(base_files, extra_config="\n[params]\n  debug = false\n", minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("Syna deprecation warning:", html)
            self.assertNotIn("var messages =", html)

    def test_empty_subpath_helper_across_collection_fragments(self):
        for frag in ("items", "faq", "member", "portfolio", "pricing"):
            with self.subTest(fragment=frag):
                files = {
                    "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
                    "content/_index.md": '+++\ntitle = "Home"\n+++\n',
                    "content/_index/index.md": "+++\nheadless = true\n+++\n",
                    f"content/_index/empty_{frag}.md": f'+++\nfragment = "{frag}"\nweight = 10\ntitle = "EMPTY"\n+++\n',
                }
                expected_msg = (
                    f"Currently there is no configured {frag} content files present. "
                    f"To add new members add a content file within _index/empty_{frag}"
                )
                with built_site(files, expect_ok=False, minimal_assets=True) as (_, _, proc):
                    self.assertNotEqual(proc.returncode, 0)
                    self.assertIn(expected_msg, proc.stderr + proc.stdout)

                with built_site(
                    files,
                    extra_config="\n[params]\n  debug = true\n",
                    extra_env={"HUGO_DEMO_MODE": "true"},
                    minimal_assets=True,
                ) as (_, public, _):
                    dom = parse_html((public / "index.html").read_text(encoding="utf-8"))
                    alerts = dom.root.find_all(tag="div", cls="alert-danger")
                    self.assertEqual(len(alerts), 1)
                    self.assertEqual(alerts[0].text().strip(), expected_msg)

    def test_publish_date_categories_and_text_color_helpers(self):
        cfg = '\n[params]\n  date_format = "02.01.2006"\n'
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/dark_art.md": (
                '+++\nfragment = "content"\nweight = 10\n'
                'date = "2025-05-01"\nbackground = "dark"\n'
                'title = "DARK_ARTICLE"\nsubtitle = "DARK_SUB"\n'
                'display_date = true\ncategories = ["hugodev", "themes"]\n+++\n'
                '> Quoted line\n'
            ),
            "content/_index/light_art.md": (
                '+++\nfragment = "content"\nweight = 20\n'
                'lastmod = "2025-06-15"\nbackground = "light"\n'
                'title = "LIGHT_ARTICLE"\n'
                'display_date = true\ncategories = ["guides"]\n+++\n'
                'Light body\n'
            ),
            "content/_index/primary_art.md": (
                '+++\nfragment = "content"\nweight = 30\n'
                'background = "primary"\ntitle = "PRIMARY_ARTICLE"\n+++\nBody\n'
            ),
            "content/_index/secondary_art.md": (
                '+++\nfragment = "content"\nweight = 40\n'
                'background = "secondary"\ntitle = "SECONDARY_ARTICLE"\n+++\nBody\n'
            ),
            "content/_index/white_art.md": (
                '+++\nfragment = "content"\nweight = 50\n'
                'background = "white"\ntitle = "WHITE_ARTICLE"\n+++\nBody\n'
            ),
            # Non-tiled list with display_date=true exercises publish-date.html badge=false (.publish-data)
            "content/news/_index.md": '+++\ntitle = "News"\n+++\n',
            "content/news/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/news/_index/list_light.md": (
                '+++\nfragment = "list"\nweight = 10\nbackground = "light"\n'
                'tiled = false\ndisplay_date = true\n+++\n'
            ),
            "content/news/_index/list_dark.md": (
                '+++\nfragment = "list"\nweight = 20\nbackground = "dark"\n'
                'tiled = false\ndisplay_date = true\n+++\n'
            ),
            "content/news/item1.md": (
                '+++\nfragment = "content"\ntitle = "News One"\ndate = "2025-07-04"\n+++\nSummary\n'
            ),
        }

        with built_site(files, extra_config=cfg, minimal_assets=True) as (_, public, _):
            home_dom = parse_html((public / "index.html").read_text(encoding="utf-8"))

            # Dark background -> text-white, badge-light
            dark_sec = home_dom.root.find_one(tag="section", elem_id="dark_art")
            self.assertIsNotNone(dark_sec)
            self.assertIsNotNone(dark_sec.find_one(tag="div", cls="bg-dark"))
            self.assertIn("text-white", dark_sec.find_one(tag="div", cls="title").classes)
            dark_date = dark_sec.find_one(tag="span", cls="publish-date")
            self.assertIsNotNone(dark_date)
            self.assertIn("badge-light", dark_date.classes)
            dark_time = dark_date.find_one(tag="time")
            self.assertIsNotNone(dark_time)
            self.assertEqual(dark_time.attrs.get("itemprop"), "datePublished dateModified")
            self.assertEqual(dark_time.text().strip(), "01.05.2025")
            dark_cats = dark_sec.find_all(tag="div", cls="categories")
            self.assertEqual([(c.text().strip(), "badge-light" in c.classes) for c in dark_cats], [("hugodev", True), ("themes", True)])
            self.assertIsNotNone(dark_sec.find_one(tag="blockquote", cls="blockquote"))

            # Light background -> text-body, badge-primary, Lastmod fallback
            light_sec = home_dom.root.find_one(tag="section", elem_id="light_art")
            self.assertIsNotNone(light_sec)
            self.assertIn("text-body", light_sec.find_one(tag="div", cls="title").classes)
            light_date = light_sec.find_one(tag="span", cls="publish-date")
            self.assertIsNotNone(light_date)
            self.assertIn("badge-primary", light_date.classes)
            self.assertEqual(light_date.find_one(tag="time").text().strip(), "15.06.2025")
            light_cats = light_sec.find_all(tag="div", cls="categories")
            self.assertEqual([(c.text().strip(), "badge-primary" in c.classes) for c in light_cats], [("guides", True)])

            # Other non-dark backgrounds (primary, secondary, white) -> text-body
            for sec_id in ("primary_art", "secondary_art", "white_art"):
                sec = home_dom.root.find_one(tag="section", elem_id=sec_id)
                self.assertIn("text-body", sec.find_one(tag="div", cls="title").classes)

            # publish-date.html badge=false (.publish-data) on light vs dark non-tiled list
            news_dom = parse_html((public / "news" / "index.html").read_text(encoding="utf-8"))
            light_list = news_dom.root.find_one(tag="section", elem_id="list_light")
            light_pub = light_list.find_one(tag="span", cls="publish-data")
            self.assertIsNotNone(light_pub)
            self.assertNotIn("badge-primary", light_pub.classes)
            self.assertNotIn("badge-light", light_pub.classes)
            self.assertEqual(light_pub.find_one(tag="time").text().strip(), "04.07.2025")

            dark_list = news_dom.root.find_one(tag="section", elem_id="list_dark")
            dark_pub = dark_list.find_one(tag="span", cls="publish-data")
            self.assertIsNotNone(dark_pub)
            self.assertIn("badge-light", dark_pub.classes)

    def test_section_header_heading_hierarchy_and_page_title_fallback(self):
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/default-content.md": (
                '+++\nfragment = "content"\nweight = 10\n'
                'title = "DEFAULT_TITLE"\nsubtitle = "DEFAULT_SUBTITLE"\n'
                'title_align = "left"\n'
                '[sidebar]\n  title = "DEFAULT_SIDEBAR"\n  content = "Side"\n+++\nBody\n'
            ),
            "content/_index/explicit-h1.md": (
                '+++\nfragment = "header"\nweight = 20\n'
                'title = "EXPLICIT_H1"\nheading = "H1"\ntitle_align = "right"\n+++\n'
            ),
            "content/_index/explicit-level.md": (
                '+++\nfragment = "header"\nweight = 30\n'
                'title = "EXPLICIT_H3"\nheading_level = 3\n+++\n'
            ),
            "content/_index/invalid-heading.md": (
                '+++\nfragment = "header"\nweight = 40\n'
                'title = "INVALID_FALLBACK"\nheading = "h9"\n+++\n'
            ),
            "content/_index/invalid-level.md": (
                '+++\nfragment = "header"\nweight = 45\n'
                'title = "INVALID_LEVEL_FALLBACK"\nheading_level = 9\n+++\n'
            ),
            "content/article/index.md": '+++\ntitle = "STANDALONE_PAGE_TITLE"\n+++\n',
            "content/article/content.md": (
                '+++\nfragment = "content"\nweight = 10\n'
                'title_page = true\nsubtitle = "ARTICLE_SUB"\n'
                '[sidebar]\n  title = "ARTICLE_SIDEBAR"\n  content = "Side"\n+++\nArticle body\n'
            ),
            # Page without title in index.md -> page-title.html falls back to first content fragment's title
            "content/untitled/index.md": "+++\n+++\n",
            "content/untitled/body.md": '+++\nfragment = "content"\nweight = 10\ntitle = "FALLBACK_CONTENT_TITLE"\n+++\nBody\n',
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            home_dom = parse_html((public / "index.html").read_text(encoding="utf-8"))

            default_sec = home_dom.root.find_one(tag="section", elem_id="default-content")
            self.assertIn("text-left", default_sec.find_one(tag="div", cls="title").classes)
            self.assertTrue(any("DEFAULT_TITLE" in n.text() for n in default_sec.find_all(tag="h2")))
            sub_containers = default_sec.find_all(tag="div", cls="subtitle-container")
            self.assertEqual(len(sub_containers), 1)
            self.assertEqual(sub_containers[0].find_all(tag="h5"), [])
            self.assertTrue(any("DEFAULT_SUBTITLE" in n.text() for n in sub_containers[0].find_all(tag="div", cls="h5")))
            default_sidebar_h3 = default_sec.find_all(tag="h3", cls="sidebar-title")
            self.assertEqual(len(default_sidebar_h3), 1)
            self.assertIn("DEFAULT_SIDEBAR", default_sidebar_h3[0].text())

            h1_sec = home_dom.root.find_one(tag="section", elem_id="explicit-h1")
            self.assertIn("text-right", h1_sec.find_one(tag="div", cls="title").classes)
            self.assertTrue(any("EXPLICIT_H1" in n.text() for n in h1_sec.find_all(tag="h1")))

            h3_sec = home_dom.root.find_one(tag="section", elem_id="explicit-level")
            self.assertTrue(any("EXPLICIT_H3" in n.text() for n in h3_sec.find_all(tag="h3")))

            # Invalid heading / heading_level must fall back safely to h2
            for sec_id, expected_txt in (("invalid-heading", "INVALID_FALLBACK"), ("invalid-level", "INVALID_LEVEL_FALLBACK")):
                sec = home_dom.root.find_one(tag="section", elem_id=sec_id)
                self.assertEqual([n.text().strip() for n in sec.find_all(tag="h2")], [expected_txt])

            article_dom = parse_html((public / "article" / "index.html").read_text(encoding="utf-8"))
            article_sec = article_dom.root.find_one(tag="section", elem_id="content")
            self.assertTrue(any("STANDALONE_PAGE_TITLE" in n.text() for n in article_sec.find_all(tag="h1")))
            article_sidebar_h2 = article_sec.find_all(tag="h2", cls="sidebar-title")
            self.assertEqual(len(article_sidebar_h2), 1)
            self.assertIn("ARTICLE_SIDEBAR", article_sidebar_h2[0].text())
            self.assertEqual(article_sec.find_all(tag="h3", cls="sidebar-title"), [])

            # page-title.html fallback to first content fragment's title
            untitled_dom = parse_html((public / "untitled" / "index.html").read_text(encoding="utf-8"))
            self.assertEqual(
                untitled_dom.root.find_one(tag="title").text().strip(),
                "FALLBACK_CONTENT_TITLE \u00b7 Syna Test",
            )

    def test_config_helper_css_js_icon_resources_and_head_vs_body_placement(self):
        files = {
            "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
            "static/scripts/app.js": "console.log('static');\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/demo/index.md": '+++\ntitle = "Demo"\n+++\n',
            "content/demo/local.css": ".local { color: green; }\n",
            "content/demo/cfg.md": (
                '+++\nfragment = "config"\nweight = 1\n'
                '[[config]]\n  type = "icon"\n  resource = "custom-icon.png"\n'
                '[[config]]\n  type = "css"\n  resource = "local.css"\n'
                '[[config]]\n  type = "css"\n  resource = "https://cdn.example.test/ext.css"\n'
                '[[config]]\n  type = "css"\n  block = true\n  html = "<style>.head-inline{color:red}</style>"\n'
                '[[config]]\n  type = "css"\n  block = false\n  html = "<style>.body-inline{color:blue}</style>"\n'
                '[[config]]\n  type = "js"\n  resource = "scripts/app.js"\n'
                '[[config]]\n  type = "js"\n  resource = "https://cdn.example.test/ext.js"\n'
                '[[config]]\n  type = "js"\n  block = true\n  html = "<script>window.__HEAD_BLOCK=1;</script>"\n'
                '[[config]]\n  type = "js"\n  block = false\n  html = "<script>window.__BODY_BLOCK=1;</script>"\n'
                '[[config]]\n  type = "unknown"\n  html = "<div id=ignored>IGNORED</div>"\n'
                '[[config]]\n  type = "js"\n  resource = ""\n'
                '+++\n'
            ),
            "content/demo/body.md": '+++\nfragment = "content"\nweight = 10\ntitle = "DEMO"\n+++\nBody\n',
        }
        with built_site(files, minimal_assets=True) as (_, public, _):
            html = (public / "demo" / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(html, "demo/index.html")
            dom = parse_html(html)
            head = dom.root.find_one(tag="head")
            body = dom.root.find_one(tag="body")
            self.assertIsNotNone(head)
            self.assertIsNotNone(body)

            head_links = [(l.attrs.get("rel"), l.attrs.get("href")) for l in head.find_all(tag="link")]
            body_links = [(l.attrs.get("rel"), l.attrs.get("href")) for l in body.find_all(tag="link")]
            self.assertIn(("icon", "/custom-icon.png"), head_links)
            self.assertNotIn(("icon", "/custom-icon.png"), body_links)
            self.assertIn(("stylesheet", "/demo/local.css"), head_links)
            self.assertIn(("stylesheet", "https://cdn.example.test/ext.css"), head_links)

            head_scripts = [s.attrs.get("src") for s in head.find_all(tag="script")]
            self.assertIn("/scripts/app.js", head_scripts)
            self.assertIn("https://cdn.example.test/ext.js", head_scripts)

            self.assertIn(".head-inline{color:red}", head.text())
            self.assertNotIn(".body-inline{color:blue}", head.text())
            self.assertIn(".body-inline{color:blue}", body.text())
            self.assertNotIn(".head-inline{color:red}", body.text())

            self.assertIn("window.__HEAD_BLOCK=1;", head.text())
            self.assertNotIn("window.__BODY_BLOCK=1;", head.text())
            self.assertIn("window.__BODY_BLOCK=1;", body.text())
            self.assertNotIn("window.__HEAD_BLOCK=1;", body.text())
            self.assertNotIn("IGNORED", html)

    def test_pagination_helper_sliding_window_and_current_sr_only(self):
        cfg = "\n[pagination]\n  pagerSize = 1\n"
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/posts/_index.md": '+++\ntitle = "Posts"\n+++\n',
            "content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/posts/_index/list.md": '+++\nfragment = "list"\nweight = 10\nsort = "Title"\nsort_order = "asc"\n+++\n',
        }
        for i in range(1, 8):
            files[f"content/posts/p{i}.md"] = f'+++\nfragment = "content"\ntitle = "Post {i}"\n+++\nBody {i}\n'

        with built_site(files, extra_config=cfg, minimal_assets=True) as (_, public, _):
            def inspect_pager(rel_path: str):
                dom = parse_html((public / rel_path).read_text(encoding="utf-8"))
                ul = dom.root.find_one(tag="ul", cls="pagination")
                self.assertIsNotNone(ul)
                items = ul.find_all(tag="li", cls="page-item")
                nums = []
                active_num = None
                has_current_sr = False
                for li in items:
                    a = li.find_one(tag="a")
                    txt = a.text().strip()
                    m = re.match(r"^(\d+)", txt)
                    if m:
                        n = int(m.group(1))
                        nums.append(n)
                        if "active" in li.classes:
                            active_num = n
                            sr = a.find_one(tag="span", cls="sr-only")
                            has_current_sr = sr is not None and "(current)" in sr.text()
                labels = [li.find_one(tag="a").text().strip() for li in items]
                return nums, active_num, has_current_sr, labels, items

            # Page 1: window [1..5], Previous disabled, no First, has Next & Last
            nums1, act1, sr1, labels1, items1 = inspect_pager("posts/index.html")
            self.assertEqual(nums1, [1, 2, 3, 4, 5])
            self.assertEqual(act1, 1)
            self.assertTrue(sr1)
            self.assertNotIn("First", labels1)
            self.assertIn("disabled", items1[0].classes)
            self.assertIn("Next", labels1)
            self.assertIn("Last", labels1)

            # Page 4 (middle): window [2..6], has First, Previous, Next, Last
            nums4, act4, sr4, labels4, items4 = inspect_pager("posts/page/4/index.html")
            self.assertEqual(nums4, [2, 3, 4, 5, 6])
            self.assertEqual(act4, 4)
            self.assertTrue(sr4)
            self.assertEqual(labels4[0], "First")
            self.assertEqual(labels4[1], "Previous")
            self.assertNotIn("disabled", items4[1].classes)
            self.assertEqual(labels4[-2], "Next")
            self.assertEqual(labels4[-1], "Last")

            # Page 7 (last): window [3..7], has First & Previous, Next disabled, no Last
            nums7, act7, sr7, labels7, items7 = inspect_pager("posts/page/7/index.html")
            self.assertEqual(nums7, [3, 4, 5, 6, 7])
            self.assertEqual(act7, 7)
            self.assertTrue(sr7)
            self.assertIn("First", labels7)
            self.assertIn("Previous", labels7)
            self.assertNotIn("Last", labels7)
            self.assertIn("disabled", items7[-1].classes)


if __name__ == "__main__":
    unittest.main(verbosity=2)
