#!/usr/bin/env python3
"""End-to-end tests for every Syna chrome, analytics, helper, and fragment partial."""

from __future__ import annotations

import json
import re
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    PNG_1X1,
    SVG_SAMPLE,
    assert_balanced_html,
    base_config,
    built_site,
    find_nodes,
    get_theme_root,
    mock_github_server,
    parse_html,
    run_hugo,
    write_files,
)


class ChromeAndAnalyticsPartialsTests(unittest.TestCase):
    def test_head_sass_dev_prod_metadata_and_grid_css(self):
        with tempfile.TemporaryDirectory() as tmp:
            site = Path(tmp)
            cfg = base_config(
                '\n[params]\n'
                '  description = "SITE_DESC"\n'
                '  [params.style]\n'
                '    background = "primary"\n'
            )
            write_files(
                site,
                {
                    "hugo.toml": cfg,
                    "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
                    "content/_index/index.md": "+++\nheadless = true\n+++\n",
                    "content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"CSS\"\n+++\n",
                },
            )

            # Dev build: non-fingerprinted style.css + source map + inline grid-css
            run_hugo(site, ["--environment", "development", "--destination", str(site / "pub-dev")])
            dev_css = site / "pub-dev" / "style.css"
            dev_map = site / "pub-dev" / "style.css.map"
            self.assertTrue(dev_css.is_file())
            self.assertTrue(dev_map.is_file())
            self.assertIn(".scroll-to-top", dev_css.read_text(encoding="utf-8"))

            dev_html = (site / "pub-dev" / "index.html").read_text(encoding="utf-8")
            self.assertIn("SITE_DESC", dev_html)
            self.assertIn("window.syna", dev_html)
            self.assertIn(".container-fluid", dev_html)  # from extra/grid-css.html

            # Production build: minified, fingerprinted, no source maps
            run_hugo(site, ["--minify", "--destination", str(site / "pub-prod")])
            prod_css_files = list((site / "pub-prod").glob("style.min.*.css"))
            self.assertEqual(len(prod_css_files), 1)
            self.assertEqual(list((site / "pub-prod").glob("*.map")), [])
            self.assertIn(".scroll-to-top", prod_css_files[0].read_text(encoding="utf-8"))

            prod_html = (site / "pub-prod" / "index.html").read_text(encoding="utf-8")
            prod_404_html = (site / "pub-prod" / "404.html").read_text(encoding="utf-8")
            for html_doc in (dev_html, prod_html, prod_404_html):
                metas = find_nodes(parse_html(html_doc), tag="meta")
                self.assertEqual(
                    [m.attrs.get("content") for m in metas if m.attrs.get("name") == "mobile-web-app-capable"],
                    ["yes"],
                )
                self.assertEqual(
                    [m for m in metas if m.attrs.get("name") == "apple-mobile-web-app-capable"],
                    [],
                )

    def test_head_title_and_twitter_title_middot_separator(self):
        files = {
            "hugo.toml": base_config().replace('title = "Syna Test"', 'title = "nzt.ventures"'),
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "HOME"\n+++\n',
            "content/imprint/index.md": '+++\ntitle = "Imprint"\n+++\n',
            "content/imprint/content.md": '+++\nfragment = "content"\nweight = 10\ntitle = "Imprint"\n+++\nLegal\n',
            "content/terms/index.md": '+++\ntitle = "Terms & Conditions"\n+++\n',
            "content/terms/content.md": '+++\nfragment = "content"\nweight = 10\ntitle = "Terms"\n+++\nTerms body\n',
        }

        with built_site(files) as (_, public, _):
            def get_titles(html_text: str) -> tuple[str, str | None]:
                dom = parse_html(html_text)
                title_nodes = find_nodes(dom, tag="title")
                self.assertEqual(len(title_nodes), 1)
                twitter_metas = [
                    m for m in find_nodes(dom, tag="meta") if m.attrs.get("name") == "twitter:title"
                ]
                self.assertEqual(len(twitter_metas), 1)
                return title_nodes[0].text(), twitter_metas[0].attrs.get("content")

            home_html = (public / "index.html").read_text(encoding="utf-8")
            self.assertEqual(get_titles(home_html), ("Home", "Home"))
            self.assertNotIn("&middot;", home_html)
            self.assertNotIn("&amp;middot;", home_html)

            imprint_html = (public / "imprint" / "index.html").read_text(encoding="utf-8")
            self.assertIn("<title>Imprint \u00b7 nzt.ventures</title>", imprint_html)
            self.assertIn('<meta name="twitter:title" content="Imprint \u00b7 nzt.ventures" />', imprint_html)
            self.assertNotIn("&middot;", imprint_html)
            self.assertNotIn("&amp;middot;", imprint_html)
            self.assertEqual(
                get_titles(imprint_html),
                ("Imprint \u00b7 nzt.ventures", "Imprint \u00b7 nzt.ventures"),
            )

            terms_html = (public / "terms" / "index.html").read_text(encoding="utf-8")
            self.assertIn("<title>Terms &amp; Conditions \u00b7 nzt.ventures</title>", terms_html)
            self.assertIn(
                '<meta name="twitter:title" content="Terms &amp; Conditions \u00b7 nzt.ventures" />',
                terms_html,
            )
            self.assertNotIn("&amp;middot;", terms_html)
            self.assertEqual(
                get_titles(terms_html),
                ("Terms & Conditions \u00b7 nzt.ventures", "Terms & Conditions \u00b7 nzt.ventures"),
            )

    def test_head_social_and_description_meta_guards(self):
        def meta_maps(html_text: str):
            dom = parse_html(html_text)
            metas = find_nodes(dom, tag="meta")
            by_name = {m.attrs["name"]: m.attrs.get("content") for m in metas if "name" in m.attrs}
            by_prop = {m.attrs["property"]: m.attrs.get("content") for m in metas if "property" in m.attrs}
            return metas, by_name, by_prop

        # 1. Unset site description and image (no content fragment summary/image)
        unset_files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HERO\"\n+++\n",
        }
        with built_site(unset_files) as (_, public, _):
            for rel_path in ("index.html", "404.html"):
                metas, by_name, by_prop = meta_maps((public / rel_path).read_text(encoding="utf-8"))
                self.assertEqual(
                    [m.attrs for m in metas if m.attrs.get("content") == ""],
                    [],
                    f"Found empty meta content in {rel_path}",
                )
                self.assertNotIn("description", by_name)
                self.assertNotIn("twitter:description", by_name)
                self.assertNotIn("og:image", by_prop)
                self.assertNotIn("twitter:image", by_name)
                self.assertEqual(by_name.get("twitter:card"), "summary")

        # 2. Site-level description and image set, with an empty-body content fragment
        site_meta_files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/empty.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EMPTY_BODY\"\n+++\n",
        }
        site_meta_cfg = (
            '\n[params]\n'
            '  description = "SITE_SOCIAL_DESC"\n'
            '  image = "https://example.test/images/site-card.png"\n'
        )
        with built_site(site_meta_files, extra_config=site_meta_cfg) as (_, public, _):
            metas, by_name, by_prop = meta_maps((public / "index.html").read_text(encoding="utf-8"))
            self.assertEqual([m.attrs for m in metas if m.attrs.get("content") == ""], [])
            self.assertEqual(by_name.get("description"), "SITE_SOCIAL_DESC")
            self.assertEqual(by_name.get("twitter:description"), "SITE_SOCIAL_DESC")
            self.assertEqual(by_prop.get("og:image"), "https://example.test/images/site-card.png")
            self.assertEqual(by_name.get("twitter:image"), "https://example.test/images/site-card.png")
            self.assertEqual(by_name.get("twitter:card"), "summary_large_image")

        # 3. Content fragment with markdown summary and [asset] image
        content_meta_files = {
            "static/images/card.png": PNG_1X1,
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/article.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ARTICLE\"\n"
                "[asset]\n  image = \"card.png\"\n+++\n"
                "Fragment summary description.\n"
            ),
        }
        with built_site(content_meta_files) as (_, public, _):
            metas, by_name, by_prop = meta_maps((public / "index.html").read_text(encoding="utf-8"))
            self.assertEqual([m.attrs for m in metas if m.attrs.get("content") == ""], [])
            self.assertEqual(by_name.get("description"), "Fragment summary description.")
            self.assertEqual(by_name.get("twitter:description"), "Fragment summary description.")
            self.assertEqual(by_prop.get("og:image"), "https://example.test/images/card.png")
            self.assertEqual(by_name.get("twitter:image"), "https://example.test/images/card.png")
            self.assertEqual(by_name.get("twitter:card"), "summary_large_image")

    def test_piwik_analytics_partial_enabled_and_disabled(self):
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"MATOMO\"\n+++\n",
        }
        # Modern [params.analytics.matomo] defaults (matomo.php / matomo.js, cookieless, DNT)
        matomo_cfg = (
            "\n[params.analytics.matomo]\n"
            '  url = "https://analytics.example.test/"\n'
            "  id = 7\n"
            '  domain = "*.example.test"\n'
            '  hash = "sha256-deadbeef"\n'
        )
        with built_site(files, extra_config=matomo_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("analytics.example.test", html)
            self.assertIn("u+'matomo.js'", html)
            self.assertIn("u+'matomo.php'", html)
            self.assertIn("https://analytics.example.test/matomo.php?idsite=7", html)
            self.assertNotIn("piwik.js", html)
            self.assertNotIn("piwik.php", html)
            self.assertNotIn("//matomo.php", html)
            self.assertIn("setSiteId", html)
            self.assertIn('g.integrity="sha256-deadbeef";', html)
            self.assertIn('g.crossorigin="anonymous";', html)
            self.assertIn('_paq.push(["setDomains", ["*.example.test"]]);', html)
            self.assertIn("_paq.push(['enableLinkTracking']);", html)
            self.assertIn('<img src="https://analytics.example.test/matomo.php?idsite=7"', html)
            # Default GDPR / § 25(1) TDDDG cookieless & client-side DNT behavior
            dnt_stmt = "_paq.push(['setDoNotTrack', true]);"
            cookies_stmt = "_paq.push(['disableCookies']);"
            cookie_domain_stmt = '_paq.push(["setCookieDomain"'
            track_stmt = "_paq.push(['trackPageView']);"
            self.assertIn(dnt_stmt, html)
            self.assertIn(cookies_stmt, html)
            self.assertLess(html.index(dnt_stmt), html.index(cookie_domain_stmt))
            self.assertLess(html.index(cookies_stmt), html.index(cookie_domain_stmt))
            self.assertLess(html.index(dnt_stmt), html.index(track_stmt))
            self.assertLess(html.index(cookies_stmt), html.index(track_stmt))

        # Legacy [params.analytics.piwik] fallback (even with an empty [params.analytics.matomo] table)
        piwik_fallback_cfg = (
            "\n[params.analytics.matomo]\n"
            "\n[params.analytics.piwik]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
        )
        with built_site(files, extra_config=piwik_fallback_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("u+'matomo.js'", html)
            self.assertIn("u+'matomo.php'", html)
            self.assertIn("https://analytics.example.test/matomo.php?idsite=7", html)
            self.assertIn("_paq.push(['disableCookies']);", html)
            self.assertIn("_paq.push(['setDoNotTrack', true]);", html)
            self.assertNotIn("g.integrity=", html)

        # Precedence when both [params.analytics.matomo] and [params.analytics.piwik] are configured
        both_cfg = (
            "\n[params.analytics.matomo]\n"
            '  url = "https://matomo.example.test"\n'
            "  id = 11\n"
            "\n[params.analytics.piwik]\n"
            '  url = "https://piwik.example.test"\n'
            "  id = 22\n"
        )
        with built_site(files, extra_config=both_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("https://matomo.example.test/matomo.php?idsite=11", html)
            self.assertNotIn("piwik.example.test", html)
            self.assertEqual(html.count("_paq.push(['trackPageView']);"), 1)

        # Configurable filename = "piwik" for legacy installs
        legacy_filename_cfg = (
            "\n[params.analytics.piwik]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
            '  filename = "piwik"\n'
        )
        with built_site(files, extra_config=legacy_filename_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("u+'piwik.js'", html)
            self.assertIn("u+'piwik.php'", html)
            self.assertIn("https://analytics.example.test/piwik.php?idsite=7", html)
            self.assertNotIn("matomo.js", html)
            self.assertNotIn("matomo.php", html)

        # Custom filename with suffix normalization
        custom_filename_cfg = (
            "\n[params.analytics.matomo]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
            '  filename = "stats.js"\n'
        )
        with built_site(files, extra_config=custom_filename_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("u+'stats.js'", html)
            self.assertIn("u+'stats.php'", html)
            self.assertIn("https://analytics.example.test/stats.php?idsite=7", html)

        # Split tracker_filename / script_filename overrides
        split_filename_cfg = (
            "\n[params.analytics.matomo]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
            '  tracker_filename = "collect.php"\n'
            '  script_filename = "app.js"\n'
        )
        with built_site(files, extra_config=split_filename_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("u+'collect.php'", html)
            self.assertIn("u+'app.js'", html)
            self.assertIn("https://analytics.example.test/collect.php?idsite=7", html)

        # Opt out of disable_cookies while keeping default DNT
        cookies_enabled_cfg = (
            "\n[params.analytics.matomo]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
            "  disable_cookies = false\n"
        )
        with built_site(files, extra_config=cookies_enabled_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("_paq.push(['disableCookies']);", html)
            self.assertIn("_paq.push(['setDoNotTrack', true]);", html)
            self.assertNotIn("setCookieDomain", html)
            self.assertNotIn("setDomains", html)
            self.assertIn("matomo.js", html)
            self.assertIn("setSiteId", html)

        # Keep disable_cookies explicitly true while opting out of DNT
        dnt_disabled_cfg = (
            "\n[params.analytics.matomo]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
            "  disable_cookies = true\n"
            "  dnt = false\n"
        )
        with built_site(files, extra_config=dnt_disabled_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("_paq.push(['disableCookies']);", html)
            self.assertNotIn("_paq.push(['setDoNotTrack', true]);", html)

        # Opt out of both using the do_not_track alias
        both_disabled_cfg = (
            "\n[params.analytics.piwik]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
            "  disable_cookies = false\n"
            "  do_not_track = false\n"
        )
        with built_site(files, extra_config=both_disabled_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("_paq.push(['disableCookies']);", html)
            self.assertNotIn("_paq.push(['setDoNotTrack', true]);", html)
            self.assertIn("matomo.js", html)
            self.assertIn("_paq.push(['trackPageView']);", html)

        # Disabled when analytics config is absent
        with built_site(files) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("matomo.js", html)
            self.assertNotIn("piwik.js", html)

        # Disabled when only privacy flags are set without url/id
        flags_only_cfg = (
            "\n[params.analytics.matomo]\n"
            "  disable_cookies = true\n"
            "  dnt = true\n"
            "\n[params.analytics.piwik]\n"
            "  disable_cookies = true\n"
            "  dnt = true\n"
        )
        with built_site(files, extra_config=flags_only_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("matomo.js", html)
            self.assertNotIn("piwik.js", html)

    def test_404_doctype_no_legacy_modal_and_balanced_divs(self):
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/content.md": '+++\nfragment = "content"\nweight = 10\n+++\nHome body\n',
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/nav.md": '+++\nfragment = "nav"\nweight = 0\n[asset]\n  text = "Brand"\n+++\n',
            "content/_global/404.md": '+++\nfragment = "404"\nweight = 10\ntitle = "Not Found"\n+++\n',
        }
        with built_site(files) as (_, public, _):
            index_html = (public / "index.html").read_text(encoding="utf-8")
            html_404 = (public / "404.html").read_text(encoding="utf-8")

            self.assertTrue(index_html.startswith("<!DOCTYPE html>\n"))
            self.assertTrue(html_404.startswith("<!DOCTYPE html>\n"))
            self.assertNotIn("modal fade", html_404)
            self.assertNotIn("modal-dialog", html_404)
            self.assertIn('<div id="react"></div>', html_404)
            assert_balanced_html(index_html, "index.html")
            assert_balanced_html(html_404, "404.html")


class HelperPartialsTests(unittest.TestCase):
    def test_warning_helper_strict_vs_hugo_demo_mode(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/toc.md": (
                "+++\nfragment = \"toc\"\nweight = 10\n"
                "content = \"missing/content.md\"\n+++\n"
            ),
        }

        with built_site(files, extra_env={"HUGO_DEMO_MODE": "true"}) as (_, public, _):
            self.assertTrue((public / "index.html").is_file())

        with built_site(files, expect_ok=False) as (_, _, proc):
            self.assertNotEqual(proc.returncode, 0)
            combined = proc.stderr + proc.stdout
            self.assertIn("The content fragment (path: missing/content.md) could not be found.", combined)
            self.assertNotIn("is not whitelisted", combined)

    def test_content_helper_publish_date_categories_and_text_color(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/article.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "date = \"2025-05-01\"\n"
                "background = \"dark\"\n"
                "title = \"ARTICLE_TITLE\"\n"
                "subtitle = \"ARTICLE_SUBTITLE\"\n"
                "display_date = true\n"
                "categories = [\"hugodev\", \"themes\"]\n"
                "+++\n"
                "> Quoted line\n"
            ),
        }

        with built_site(files) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("ARTICLE_TITLE", html)
            self.assertIn("ARTICLE_SUBTITLE", html)
            self.assertIn("bg-dark", html)
            self.assertIn("text-white", html)
            self.assertIn("2025-05-01", html)
            self.assertIn("hugodev", html)
            self.assertIn("themes", html)
            self.assertIn('class="blockquote"', html)

    def test_portfolio_skips_modal_js_when_all_items_have_item_url(self):
        linked_only_files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/portfolio/index.md": (
                "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"PORTFOLIO_LINKED\"\n+++\n"
            ),
            "content/_index/portfolio/item1.md": (
                "+++\nweight = 10\ntitle = \"Linked Item\"\nitem_url = \"/project-1/\"\n+++\n"
            ),
        }
        with built_site(linked_only_files) as (_, public, _):
            root = parse_html((public / "index.html").read_text(encoding="utf-8"))
            script_srcs = [n.attrs.get("src", "") for n in find_nodes(root, tag="script") if n.attrs.get("src")]
            self.assertFalse(any("syna-portfolio" in src for src in script_srcs), script_srcs)

        with_modal_files = dict(linked_only_files)
        with_modal_files["content/_index/portfolio/item2.md"] = (
            "+++\nweight = 20\ntitle = \"Modal Item\"\n+++\nModal body\n"
        )
        with built_site(with_modal_files) as (_, public, _):
            root = parse_html((public / "index.html").read_text(encoding="utf-8"))
            script_srcs = [n.attrs.get("src", "") for n in find_nodes(root, tag="script") if n.attrs.get("src")]
            self.assertTrue(any("syna-portfolio" in src for src in script_srcs), script_srcs)

    def test_section_header_and_content_heading_hierarchy(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/default-content.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "title = \"DEFAULT_TITLE\"\n"
                "subtitle = \"DEFAULT_SUBTITLE\"\n"
                "[sidebar]\n  title = \"DEFAULT_SIDEBAR\"\n  content = \"Side\"\n"
                "+++\nBody\n"
            ),
            "content/_index/explicit-h1.md": (
                "+++\nfragment = \"header\"\nweight = 20\n"
                "title = \"EXPLICIT_H1\"\nheading = \"h1\"\n+++\n"
            ),
            "content/_index/explicit-level.md": (
                "+++\nfragment = \"header\"\nweight = 30\n"
                "title = \"EXPLICIT_H3\"\nheading_level = 3\n+++\n"
            ),
            "content/article/index.md": "+++\ntitle = \"STANDALONE_PAGE_TITLE\"\n+++\n",
            "content/article/content.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "title_page = true\n"
                "subtitle = \"ARTICLE_SUB\"\n"
                "[sidebar]\n  title = \"ARTICLE_SIDEBAR\"\n  content = \"Side\"\n"
                "+++\nArticle body\n"
            ),
        }
        def walk(node, tag=None, cls=None):
            out = []
            for ch in node.children:
                if (tag is None or ch.tag == tag) and (cls is None or cls in ch.classes):
                    out.append(ch)
                out.extend(walk(ch, tag=tag, cls=cls))
            return out

        with built_site(files) as (_, public, _):
            home_dom = parse_html((public / "index.html").read_text(encoding="utf-8"))

            default_sec = find_nodes(home_dom, tag="section", elem_id="default-content")[0]
            default_titles = walk(default_sec, tag="h2")
            self.assertTrue(any("DEFAULT_TITLE" in n.text() for n in default_titles))
            sub_containers = walk(default_sec, tag="div", cls="subtitle-container")
            self.assertEqual(len(sub_containers), 1)
            self.assertEqual(walk(sub_containers[0], tag="h5"), [])
            self.assertTrue(any("DEFAULT_SUBTITLE" in n.text() for n in walk(sub_containers[0], tag="div", cls="h5")))
            default_sidebar_h3 = walk(default_sec, tag="h3", cls="sidebar-title")
            self.assertEqual(len(default_sidebar_h3), 1)
            self.assertIn("DEFAULT_SIDEBAR", default_sidebar_h3[0].text())

            h1_sec = find_nodes(home_dom, tag="section", elem_id="explicit-h1")[0]
            self.assertTrue(any("EXPLICIT_H1" in n.text() for n in walk(h1_sec, tag="h1")))

            h3_sec = find_nodes(home_dom, tag="section", elem_id="explicit-level")[0]
            self.assertTrue(any("EXPLICIT_H3" in n.text() for n in walk(h3_sec, tag="h3")))

            article_dom = parse_html((public / "article" / "index.html").read_text(encoding="utf-8"))
            article_sec = find_nodes(article_dom, tag="section", elem_id="content")[0]
            article_h1s = walk(article_sec, tag="h1")
            self.assertTrue(any("STANDALONE_PAGE_TITLE" in n.text() for n in article_h1s))
            article_sidebar_h2 = walk(article_sec, tag="h2", cls="sidebar-title")
            self.assertEqual(len(article_sidebar_h2), 1)
            self.assertIn("ARTICLE_SIDEBAR", article_sidebar_h2[0].text())
            self.assertEqual(walk(article_sec, tag="h3", cls="sidebar-title"), [])

    def test_config_helper_css_js_icon_resources_and_head_vs_body_placement(self):
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
            "static/scripts/app.js": "console.log('static');\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/demo/index.md": '+++\ntitle = "Demo"\n+++\n',
            "content/demo/local.css": ".local { color: green; }\n",
            "content/demo/cfg.md": (
                '+++\nfragment = "config"\nweight = 1\n'
                '[[config]]\n  type = "icon"\n  resource = "custom-icon.png"\n'
                '[[config]]\n  type = "css"\n  resource = "local.css"\n'
                '[[config]]\n  type = "js"\n  resource = "scripts/app.js"\n'
                '[[config]]\n  type = "js"\n  resource = "https://cdn.example.test/ext.js"\n'
                '[[config]]\n  type = "js"\n  block = true\n  html = "<script>window.__HEAD_BLOCK=1;</script>"\n'
                '[[config]]\n  type = "js"\n  block = false\n  html = "<script>window.__BODY_BLOCK=1;</script>"\n'
                '+++\n'
            ),
            "content/demo/body.md": '+++\nfragment = "content"\nweight = 10\ntitle = "DEMO"\n+++\nBody\n',
        }
        with built_site(files) as (_, public, _):
            html = (public / "demo" / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(html, "demo/index.html")
            dom = parse_html(html)
            head = dom.root.find_one(tag="head")
            body = dom.root.find_one(tag="body")
            self.assertIsNotNone(head)
            self.assertIsNotNone(body)

            head_links = [(l.attrs.get("rel"), l.attrs.get("href")) for l in head.find_all(tag="link")]
            self.assertIn(("icon", "/custom-icon.png"), head_links)
            self.assertIn(("stylesheet", "/demo/local.css"), head_links)

            head_scripts = [s.attrs.get("src") for s in head.find_all(tag="script")]
            self.assertIn("/scripts/app.js", head_scripts)
            self.assertIn("https://cdn.example.test/ext.js", head_scripts)

            self.assertIn("window.__HEAD_BLOCK=1;", head.text())
            self.assertNotIn("window.__BODY_BLOCK=1;", head.text())
            self.assertIn("window.__BODY_BLOCK=1;", body.text())
            self.assertNotIn("window.__HEAD_BLOCK=1;", body.text())

    def test_deprecation_warning_and_empty_subpath_helpers(self):
        base_files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/body.md": (
                '+++\nfragment = "content"\nweight = 10\npadding = "py-2"\ntitle = "PAD"\n+++\nText\n'
            ),
        }
        with built_site(base_files, extra_config="\n[params]\n  debug = true\n") as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("Syna deprecation warning:", html)
            self.assertIn("FrontMatter variable 'padding' is experimental", html)

        with built_site(base_files, extra_config="\n[params]\n  debug = false\n") as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("Syna deprecation warning:", html)

        empty_items_files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/items.md": '+++\nfragment = "items"\nweight = 10\ntitle = "EMPTY"\n+++\n',
        }
        with built_site(empty_items_files, expect_ok=False) as (_, _, proc):
            self.assertNotEqual(proc.returncode, 0)
            self.assertIn("Currently there is no configured items content files present", proc.stderr + proc.stdout)

        with built_site(
            empty_items_files,
            extra_config="\n[params]\n  debug = true\n",
            extra_env={"HUGO_DEMO_MODE": "true"},
        ) as (_, public, _):
            dom = parse_html((public / "index.html").read_text(encoding="utf-8"))
            alerts = dom.root.find_all(tag="div", cls="alert-danger")
            self.assertEqual(len(alerts), 1)
            self.assertIn("Currently there is no configured items content files present", alerts[0].text())


class FragmentPartialsCoreTests(unittest.TestCase):
    _tmp: tempfile.TemporaryDirectory[str]
    core_public: Path
    media_public: Path

    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory(prefix="syna-partials-core-")
        cls.addClassCleanup(cls._tmp.cleanup)
        tmp_root = Path(cls._tmp.name)

        core_site = tmp_root / "core"
        core_cfg = (
            '\n[params]\n'
            '  name = "AcmeOrg"\n'
            '[menu]\n'
            '  [[menu.copyright_footer]]\n'
            '    name = "Privacy"\n'
            '    url = "/privacy/"\n'
            '    weight = 10\n'
            '  [[menu.footer]]\n'
            '    name = "DocsMenu"\n'
            '    url = "/docs/"\n'
            '    weight = 10\n'
            '  [[menu.footer_social]]\n'
            '    pre = "fab fa-github"\n'
            '    name = "GitHub"\n'
            '    url = "https://github.com/okkur/syna"\n'
            '    weight = 10\n'
        )
        core_files = {
            "hugo.toml": base_config(extra=core_cfg),
            "assets/styles/index.scss": ".s{color:#000}\n",
            "static/images/logo.svg": SVG_SAMPLE,
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                "+++\nfragment = \"404\"\nweight = 10\n"
                "title = \"NOT_FOUND_TITLE\"\nsubtitle = \"NOT_FOUND_SUB\"\n"
                "redirect_text = \"GO_HOME\"\nredirect_url = \"/\"\n"
                "[asset]\n  image = \"logo.svg\"\n+++\n"
            ),
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/cfg.md": (
                "+++\nfragment = \"config\"\nweight = 1\n"
                "[[config]]\n  type = \"meta\"\n  block = true\n"
                "  html = '<meta name=\"custom-meta\" content=\"ENABLED\">'\n+++\n"
            ),
            "content/_index/buttons.md": (
                "+++\nfragment = \"buttons\"\nweight = 10\ntitle = \"BTN_SECTION\"\n"
                "[[buttons]]\n  text = \"BTN_ONE\"\n  url = \"/go\"\n  color = \"primary\"\n"
                "[[buttons]]\n  text = \"BTN_TWO\"\n  url = \"/alt\"\n  color = \"secondary\"\n+++\n"
            ),
            "content/_index/footer.md": (
                "+++\nfragment = \"footer\"\nweight = 80\nmenu_title = \"LINKS_COL\"\n"
                "[asset]\n  image = \"logo.svg\"\n  text = \"BrandAlt\"\n+++\nFOOTER_DESC\n"
            ),
            "content/_index/copyright.md": (
                "+++\nfragment = \"copyright\"\nweight = 90\n"
                "copyright = \"ACME_CORP\"\nattribution = true\n+++\n"
            ),
            "content/_index/copyright_default.md": (
                "+++\nfragment = \"copyright\"\nweight = 95\n"
                "attribution = false\n+++\n"
            ),
        }
        write_files(core_site, core_files)
        run_hugo(core_site)
        cls.core_public = core_site / "public"

        media_site = tmp_root / "media"
        media_files = {
            "hugo.toml": base_config(),
            "assets/styles/index.scss": ".s{color:#000}\n",
            "static/images/hero-bg.png": PNG_1X1,
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/header.md": (
                "+++\nfragment = \"header\"\nweight = 5\n"
                "title = \"HDR_TITLE\"\nsubtitle = \"HDR_SUB\"\n+++\n"
            ),
            "content/_index/hero.md": (
                "+++\nfragment = \"hero\"\nweight = 10\n"
                "title = \"HERO_TITLE\"\nsubtitle = \"HERO_SUB\"\nparticles = true\n"
                "minHeight = \"420px\"\n"
                "[header]\n  image = \"hero-bg.png\"\n"
                "[asset]\n  image = \"hero-bg.png\"\n  width = \"120px\"\n"
                "[[buttons]]\n  text = \"HERO_CTA\"\n  url = \"#contact\"\n  color = \"primary\"\n+++\n"
            ),
            "content/_index/contact.md": (
                "+++\nfragment = \"contact\"\nweight = 20\n"
                "title = \"CONTACT_US\"\npost_url = \"/submit\"\nbutton_text = \"SEND_NOW\"\n"
                "[fields.name]\n  text = \"Full Name\"\n  error = \"Name missing\"\n"
                "[fields.email]\n  text = \"Email Addr\"\n  error = \"Email invalid\"\n"
                "[fields.phone]\n  text = \"Phone Num\"\n"
                "[fields.message]\n  text = \"Your Msg\"\n"
                "[[fields.hidden]]\n  name = \"source\"\n  value = \"test\"\n+++\n"
            ),
            "content/_index/editor.md": (
                "+++\nfragment = \"editor\"\nweight = 30\n"
                "title = \"SCHEMA_EDITOR\"\n+++\n"
            ),
            "content/_index/embed.md": (
                "+++\nfragment = \"embed\"\nweight = 40\n"
                "title = \"EMBED_VIDEO\"\n"
                "media_source = \"https://example.test/video\"\n"
                "ratio = \"16by9\"\nsize = \"100\"\n+++\n"
            ),
            "content/_index/faq.md": "+++\nfragment = \"faq\"\nweight = 50\ntitle = \"FAQ_BLOCK\"\n+++\n",
            "content/_index/faq/q1.md": "+++\nweight = 10\ntitle = \"Question One?\"\n+++\nAnswer **One**\n",
            "content/_index/graph.md": "+++\nfragment = \"graph\"\nweight = 60\ntitle = \"METRICS_GRAPH\"\nheight = \"300px\"\n+++\n",
            "content/_index/graph/config.json": json.dumps({
                "type": "bar",
                "data": {"labels": ["A", "B"], "datasets": [{"label": "Hits", "data": [3, 7]}]},
            }),
        }
        write_files(media_site, media_files)
        run_hugo(media_site)
        cls.media_public = media_site / "public"

    def test_config_and_buttons_partials(self):
        html = (self.core_public / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(html, "core/index.html")
        dom = parse_html(html)

        custom_metas = [
            m for m in dom.root.find_all(tag="meta")
            if m.attrs.get("name") == "custom-meta"
        ]
        self.assertEqual(len(custom_metas), 1)
        self.assertEqual(custom_metas[0].attrs.get("content"), "ENABLED")

        btn_sec = dom.root.find_one(tag="section", elem_id="buttons")
        self.assertIsNotNone(btn_sec)
        self.assertIn("BTN_SECTION", btn_sec.text())
        btn_links = btn_sec.find_all(tag="a", cls="btn")
        self.assertEqual(len(btn_links), 2)
        self.assertEqual(btn_links[0].attrs.get("href"), "/go")
        self.assertIn("btn-primary", btn_links[0].classes)
        self.assertEqual(btn_links[0].text().strip(), "BTN_ONE")
        self.assertEqual(btn_links[1].attrs.get("href"), "/alt")
        self.assertIn("btn-secondary", btn_links[1].classes)
        self.assertEqual(btn_links[1].text().strip(), "BTN_TWO")

    def test_footer_and_copyright_partials(self):
        html = (self.core_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        footer = dom.root.find_one(tag="section", elem_id="footer")
        self.assertIsNotNone(footer)
        self.assertIn("LINKS_COL", footer.text())
        self.assertIn("FOOTER_DESC", footer.text())
        self.assertTrue(any(a.attrs.get("href") == "/docs/" and "DocsMenu" in a.text() for a in footer.find_all(tag="a")))
        self.assertTrue(any("fa-github" in i.classes for i in footer.find_all(tag="i")))
        footer_img = footer.find_one(tag="img")
        self.assertIsNotNone(footer_img)
        self.assertEqual(footer_img.attrs.get("alt"), "BrandAlt")

        cp = dom.root.find_one(tag="footer", elem_id="copyright")
        self.assertIsNotNone(cp)
        notice = cp.find_one(tag="div", cls="copyright-notice")
        self.assertIsNotNone(notice)
        self.assertIn("ACME_CORP", notice.text())
        self.assertIn("Website based on", cp.text())
        syna_links = [a for a in cp.find_all(tag="a") if a.attrs.get("href") == "https://syna.okkur.org"]
        self.assertEqual(len(syna_links), 1)
        self.assertEqual(syna_links[0].text().strip(), "Syna")
        self.assertTrue(any(a.attrs.get("href") == "/privacy/" and "Privacy" in a.text() for a in cp.find_all(tag="a")))

        cp_default = dom.root.find_one(tag="footer", elem_id="copyright_default")
        self.assertIsNotNone(cp_default)
        legal = cp_default.find_one(tag="div", cls="copyright-legal")
        by_node = cp_default.find_one(tag="div", cls="copyright-by")
        self.assertIsNotNone(legal)
        self.assertIsNotNone(by_node)
        self.assertIn("© Copyright", legal.text())
        self.assertIn("AcmeOrg", by_node.text())
        self.assertEqual(
            [a for a in cp_default.find_all(tag="a") if a.attrs.get("href") == "https://syna.okkur.org"],
            [],
        )

    def test_404_light_default_contrast(self):
        html_404 = (self.core_public / "404.html").read_text(encoding="utf-8")
        assert_balanced_html(html_404, "core/404.html")
        self.assertIn("NOT_FOUND_TITLE", html_404)
        self.assertIn("NOT_FOUND_SUB", html_404)
        self.assertIn("GO_HOME", html_404)

        dom_404 = parse_html(html_404)
        sections_404 = find_nodes(dom_404, tag="section", elem_id="404")
        self.assertEqual(len(sections_404), 1)
        jumbotrons = [
            ch for ch in sections_404[0].children
            if ch.tag == "div" and "jumbotron" in ch.classes
        ]
        self.assertEqual(len(jumbotrons), 1)
        self.assertIn("bg-light", jumbotrons[0].classes)
        for tag in ("h1", "h3", "h5"):
            headings = [ch for ch in jumbotrons[0].children if ch.tag == tag]
            self.assertEqual(len(headings), 1, f"Expected one <{tag}> in 404 jumbotron")
            self.assertIn("text-body", headings[0].classes)
            self.assertNotIn("text-white", headings[0].classes)

    def test_404_dark_background_text_contrast(self):
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "static/images/logo.svg": SVG_SAMPLE,
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                "+++\nfragment = \"404\"\nweight = 10\n"
                "background = \"dark\"\n"
                "title = \"DARK_404_TITLE\"\nsubtitle = \"DARK_404_SUB\"\n"
                "redirect_text = \"DARK_404_REDIRECT\"\nredirect_url = \"/\"\n"
                "[asset]\n  image = \"logo.svg\"\n+++\n"
            ),
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
        }

        with built_site(files) as (_, public, _):
            html_404 = (public / "404.html").read_text(encoding="utf-8")
            self.assertIn("DARK_404_TITLE", html_404)
            self.assertIn("DARK_404_SUB", html_404)
            self.assertIn("DARK_404_REDIRECT", html_404)

            dom_404 = parse_html(html_404)
            sections_404 = find_nodes(dom_404, tag="section", elem_id="404")
            self.assertEqual(len(sections_404), 1)
            jumbotrons = [
                ch for ch in sections_404[0].children
                if ch.tag == "div" and "jumbotron" in ch.classes
            ]
            self.assertEqual(len(jumbotrons), 1)
            self.assertIn("bg-dark", jumbotrons[0].classes)
            for tag in ("h1", "h3", "h5"):
                headings = [ch for ch in jumbotrons[0].children if ch.tag == tag]
                self.assertEqual(len(headings), 1, f"Expected one <{tag}> in 404 jumbotron")
                self.assertIn("text-white", headings[0].classes)
                self.assertNotIn("text-body", headings[0].classes)

    def test_header_and_hero_partials(self):
        html = (self.media_public / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(html, "media/index.html")
        dom = parse_html(html)

        header = dom.root.find_one(tag="section", elem_id="header")
        self.assertIsNotNone(header)
        self.assertIn("HDR_TITLE", header.text())
        self.assertIn("HDR_SUB", header.text())

        hero = dom.root.find_one(tag="header", elem_id="hero") or dom.root.find_one(tag="section", elem_id="hero")
        self.assertIsNotNone(hero)
        self.assertIn("HERO_SUB", hero.text())
        self.assertIn("420px", html)
        self.assertIsNotNone(hero.find_one(elem_id="hero-particles-js"))
        hero_img = hero.find_one(tag="img")
        self.assertIsNotNone(hero_img)
        self.assertIn("width: 120px", hero_img.attrs.get("style", ""))
        self.assertEqual(hero_img.attrs.get("alt"), "HERO_TITLE")
        cta = [a for a in hero.find_all(tag="a") if "HERO_CTA" in a.text()]
        self.assertEqual(len(cta), 1)
        self.assertEqual(cta[0].attrs.get("href"), "/#contact")
        self.assertIn("syna-hero", html)

    def test_contact_editor_embed_faq_and_graph_partials(self):
        html = (self.media_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        # contact
        contact = dom.root.find_one(tag="section", elem_id="contact")
        self.assertIsNotNone(contact)
        self.assertIn("CONTACT_US", contact.text())
        form = contact.find_one(tag="form")
        self.assertIsNotNone(form)
        self.assertEqual(form.attrs.get("action"), "/submit")
        inputs_by_name = {i.attrs.get("name"): i for i in form.find_all(tag="input")}
        self.assertEqual(inputs_by_name["name"].attrs.get("data-validation-error-msg"), "Name missing")
        self.assertEqual(inputs_by_name["email"].attrs.get("data-validation-error-msg"), "Email invalid")
        self.assertIn("phone", inputs_by_name)
        self.assertEqual(inputs_by_name["source"].attrs.get("type"), "hidden")
        self.assertEqual(inputs_by_name["source"].attrs.get("value"), "test")
        self.assertIsNotNone(form.find_one(tag="textarea"))
        submit_btn = form.find_one(tag="button", cls="submit-btn")
        self.assertIsNotNone(submit_btn)
        self.assertEqual(submit_btn.text().strip(), "SEND_NOW")

        # editor
        editor = dom.root.find_one(tag="section", elem_id="editor")
        self.assertIsNotNone(editor)
        self.assertTrue(any("data-portal" in n.attrs for n in editor.find_all()))
        self.assertIn("window.editors", html)
        self.assertIn("syna-react", html)

        # embed
        embed = dom.root.find_one(tag="section", elem_id="embed")
        self.assertIsNotNone(embed)
        self.assertIn("EMBED_VIDEO", embed.text())
        self.assertIsNotNone(embed.find_one(tag="div", cls="embed-responsive-16by9"))
        iframe = embed.find_one(tag="iframe")
        self.assertIsNotNone(iframe)
        self.assertEqual(iframe.attrs.get("src"), "https://example.test/video")

        # faq
        faq = dom.root.find_one(tag="section", elem_id="faq")
        self.assertIsNotNone(faq)
        self.assertIn("Question One?", faq.text())
        self.assertIn("<strong>One</strong>", html)
        toggle_nodes = [n for n in faq.find_all() if n.attrs.get("data-toggle") == "collapse"]
        self.assertEqual(len(toggle_nodes), 1)
        target_sel = toggle_nodes[0].attrs.get("data-target") or ""
        self.assertTrue(target_sel.startswith("#"))
        self.assertIsNotNone(faq.find_one(elem_id=target_sel.lstrip("#")))

        # graph
        graph = dom.root.find_one(tag="section", elem_id="graph")
        self.assertIsNotNone(graph)
        self.assertIn("METRICS_GRAPH", graph.text())
        self.assertIsNotNone(graph.find_one(tag="canvas", elem_id="chart-graph"))
        self.assertIn("syna-graph", html)


class FragmentPartialsExtendedTests(unittest.TestCase):
    _tmp: tempfile.TemporaryDirectory[str]
    ext_public: Path

    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory(prefix="syna-partials-ext-")
        cls.addClassCleanup(cls._tmp.cleanup)
        site = Path(cls._tmp.name)

        cfg = (
            '\n[markup.goldmark.renderer]\n'
            '  unsafe = true\n'
            '[outputs]\n'
            '  home = ["HTML", "JSON"]\n'
            '[menu]\n'
            '  [[menu.main]]\n'
            '    name = "FeaturesMenu"\n'
            '    url = "#items"\n'
            '    weight = 10\n'
        )
        files = {
            "hugo.toml": base_config(extra=cfg),
            "assets/styles/index.scss": ".s{color:#000}\n",
            "static/images/sample.png": PNG_1X1,
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/nav.md": (
                "+++\nfragment = \"nav\"\nweight = 1\nsearch = true\nsticky = true\n"
                "[asset]\n  text = \"SYNA_NAV\"\n"
                "[repo_button]\n  text = \"RepoBtn\"\n  icon = \"fab fa-github\"\n  url = \"https://github.com/okkur/syna\"\n+++\n"
            ),
            "content/_index/item.md": (
                "+++\nfragment = \"item\"\nweight = 10\nalign = \"left\"\n"
                "title = \"ITEM_TITLE\"\n"
                "[asset]\n  image = \"sample.png\"\n+++\nItem markdown body\n"
            ),
            "content/_index/items.md": "+++\nfragment = \"items\"\nweight = 20\ntitle = \"ITEMS_GRID\"\n+++\n",
            "content/_index/items/c1.md": "+++\nweight = 10\ntitle = \"COL_ONE\"\n[asset]\n  icon = \"fas fa-bolt\"\n+++\nFast\n",
            "content/_index/member.md": "+++\nfragment = \"member\"\nweight = 30\ntitle = \"OUR_TEAM\"\n+++\n",
            "content/_index/member/bob.md": (
                "+++\nweight = 10\ntitle = \"Bob Dev\"\nposition = \"Lead\"\n"
                "[[icons]]\n  icon = \"fab fa-twitter\"\n  url = \"https://example.test/bob\"\n+++\nBio\n"
            ),
            "content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 40\ntitle = \"PORTFOLIO\"\n+++\n",
            "content/_index/portfolio/proj1.md": (
                "+++\nweight = 10\ntitle = \"Project Alpha\"\nsubtitle = \"Work\"\n"
                "[asset]\n  image = \"sample.png\"\n+++\nCase study\n"
            ),
            "content/_index/pricing.md": "+++\nfragment = \"pricing\"\nweight = 50\ntitle = \"PRICING\"\n+++\n",
            "content/_index/pricing/pro.md": (
                "+++\nweight = 10\ntitle = \"Pro Plan\"\nprice = \"$19\"\nhighlight = true\n"
                "button_text = \"Buy Pro\"\n"
                "[[features]]\n  text = \"Unlimited\"\n  icon = \"fas fa-check\"\n+++\n"
            ),
            "content/_index/react.md": (
                "+++\nfragment = \"react-portal\"\nweight = 60\n"
                "component = \"counter\"\n+++\n"
            ),
            "content/_index/search.md": (
                "+++\nfragment = \"search\"\nweight = 70\n"
                "title = \"SEARCH_PAGE\"\n+++\n"
            ),
            "content/_index/stripe.md": (
                "+++\nfragment = \"stripe\"\nweight = 80\ntitle = \"CHECKOUT\"\n"
                "post_url = \"/charge\"\nstripe_token = \"pk_test_123\"\nproduct = \"Widget\"\n"
                "[user_input]\n  default = \"15.00\"\n  currencies = [\"usd\", \"eur\"]\n"
                "[[prices]]\n  text = \"15.00$\"\n  currency = \"usd\"\n"
                "[[prices]]\n  text = \"30.00$\"\n  currency = \"usd\"\n"
                "[fields.email]\n  text = \"Billing Email\"\n+++\n"
            ),
            "content/_index/table.md": (
                "+++\nfragment = \"table\"\nweight = 90\ntitle = \"DATA_TABLE\"\n"
                "[header]\n  [[header.values]]\n    text = \"Col A\"\n"
                "  [[header.values]]\n    text = \"Col B\"\n"
                "[[rows]]\n  [[rows.values]]\n    text = \"Cell 1\"\n"
                "  [[rows.values]]\n    button = \"RowBtn\"\n    url = \"#row\"\n    color = \"success\"\n+++\n"
            ),
            "content/blog/_index.md": "+++\ntitle = \"Blog\"\n+++\n",
            "content/blog/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/blog/_index/list.md": (
                "+++\nfragment = \"list\"\nweight = 10\ntiled = true\n"
                "subsections = true\nsubsection_leaves = true\n+++\n"
            ),
            "content/blog/entry.md": (
                "+++\nfragment = \"content\"\ntitle = \"Tiled Entry\"\n+++\n"
                "Intro summary\n<!--more-->\nTiled body\n"
            ),
            "content/blog/sub/_index.md": "+++\ntitle = \"Sub Section\"\n+++\n",
            "content/blog/sub/sub_entry.md": (
                "+++\nfragment = \"content\"\ntitle = \"Sub Leaf Entry\"\n+++\nSub leaf text\n"
            ),
        }
        write_files(site, files)
        run_hugo(site)
        cls.ext_public = site / "public"

    def test_nav_partial_menus_search_and_repo_button(self):
        html = (self.ext_public / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(html, "ext/index.html")
        nav_dom = parse_html(html)
        nav_el = find_nodes(nav_dom, tag="nav", elem_id="nav")
        self.assertEqual(len(nav_el), 1)
        nav = nav_el[0]

        self.assertIn("SYNA_NAV", nav.text())
        self.assertIn("FeaturesMenu", nav.text())
        self.assertIsNotNone(nav.find_one(tag="input", elem_id="search-query-nav"))
        nav_search_icons = [i for i in nav.find_all(tag="i") if "fa-search" in i.classes]
        self.assertEqual(len(nav_search_icons), 1)
        self.assertIn("fas", nav_search_icons[0].classes)
        self.assertNotIn("fa", nav_search_icons[0].classes)

        repo_links = [a for a in nav.find_all(tag="a") if "RepoBtn" in a.text()]
        self.assertEqual(len(repo_links), 1)
        self.assertIsNone(repo_links[0].attrs.get("target"))
        self.assertIsNone(repo_links[0].attrs.get("rel"))

    def test_item_and_items_partials(self):
        html = (self.ext_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        item = dom.root.find_one(tag="section", elem_id="item")
        self.assertIsNotNone(item)
        self.assertIn("ITEM_TITLE", item.text())
        self.assertIn("Item markdown body", item.text())
        self.assertEqual(item.find_one(tag="img").attrs.get("src"), "/images/sample.png")

        items = dom.root.find_one(tag="section", elem_id="items")
        self.assertIsNotNone(items)
        self.assertIn("ITEMS_GRID", items.text())
        self.assertIn("COL_ONE", items.text())
        self.assertIn("Fast", items.text())
        self.assertTrue(any("fa-bolt" in i.classes for i in items.find_all(tag="i")))

    def test_member_portfolio_and_pricing_partials(self):
        html = (self.ext_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        member = dom.root.find_one(tag="section", elem_id="member")
        self.assertIsNotNone(member)
        self.assertIn("Bob Dev", member.text())
        self.assertIn("Lead", member.text())
        self.assertIn("Bio", member.text())
        self.assertTrue(any(a.attrs.get("href") == "https://example.test/bob" for a in member.find_all(tag="a")))
        self.assertTrue(any("fa-twitter" in i.classes for i in member.find_all(tag="i")))

        portfolio = dom.root.find_one(tag="section", elem_id="portfolio")
        self.assertIsNotNone(portfolio)
        p_item = portfolio.find_one(tag="div", cls="has-modal")
        self.assertIsNotNone(p_item)
        self.assertIn("Project Alpha", p_item.text())
        self.assertIn("Work", p_item.text())
        hidden_content = p_item.find_one(tag="div", cls="content")
        self.assertIsNotNone(hidden_content)
        self.assertIn("hidden", hidden_content.classes)
        self.assertIn("Case study", hidden_content.text())

        pricing = dom.root.find_one(tag="section", elem_id="pricing")
        self.assertIsNotNone(pricing)
        plan = pricing.find_one(tag="div", cls="pricing-plan-highlight")
        self.assertIsNotNone(plan)
        self.assertIn("Pro Plan", plan.text())
        self.assertIn("$19", plan.text())
        self.assertIn("Unlimited", plan.text())
        self.assertTrue(any("fa-check" in i.classes for i in plan.find_all(tag="i")))
        plan_btn = plan.find_one(tag="a", cls="btn")
        self.assertIsNotNone(plan_btn)
        self.assertEqual(plan_btn.text().strip(), "Buy Pro")
        self.assertIn("data-event-args", plan_btn.attrs)
        self.assertIn("syna-pricing", html)

    def test_react_portal_search_stripe_and_table_partials(self):
        html = (self.ext_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        react = dom.root.find_one(tag="section", elem_id="react")
        self.assertIsNotNone(react)
        self.assertTrue(any("data-portal" in n.attrs for n in react.find_all()))

        search = dom.root.find_one(tag="section", elem_id="search")
        self.assertIsNotNone(search)
        self.assertIn("SEARCH_PAGE", search.text())
        self.assertIsNotNone(search.find_one(tag="input", elem_id="search-query-search"))

        stripe = dom.root.find_one(tag="section", elem_id="stripe")
        self.assertIsNotNone(stripe)
        self.assertIn("CHECKOUT", stripe.text())
        sform = stripe.find_one(tag="form", elem_id="payment-form-stripe")
        self.assertIsNotNone(sform)
        self.assertEqual(sform.attrs.get("action"), "/charge")
        self.assertEqual(sform.find_one(tag="input", elem_id="email").attrs.get("placeholder"), "Billing Email")
        self.assertIsNotNone(sform.find_one(tag="div", elem_id="card-element"))
        price_radios = [i.attrs.get("value") for i in sform.find_all(tag="input") if i.attrs.get("name") == "price_text"]
        self.assertEqual(price_radios, ["15.00$", "30.00$"])
        currency_items = [d.attrs.get("data-value") for d in sform.find_all(tag="div", cls="dropdown-item")]
        self.assertEqual(currency_items, ["usd", "eur"])
        self.assertTrue(any(n.attrs.get("data-action") == "toggle-price-change" for n in sform.find_all()))
        self.assertIn("pk_test_123", html)

        table = dom.root.find_one(tag="section", elem_id="table")
        self.assertIsNotNone(table)
        self.assertIn("DATA_TABLE", table.text())
        headers = [th.text().strip() for th in table.find_all(tag="th")]
        self.assertEqual(headers, ["Col A", "Col B"])
        cells = [td.text().strip() for td in table.find_all(tag="td")]
        self.assertIn("Cell 1", cells)
        row_btn = table.find_one(tag="a", cls="btn-success")
        self.assertIsNotNone(row_btn)
        self.assertEqual(row_btn.attrs.get("href"), "/#row")
        self.assertEqual(row_btn.text().strip(), "RowBtn")

    def test_list_tiled_subsections_and_read_more_partial(self):
        blog_html = (self.ext_public / "blog" / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(blog_html, "blog/index.html")
        dom = parse_html(blog_html)
        list_sec = dom.root.find_one(tag="section", elem_id="list")
        self.assertIsNotNone(list_sec)

        cards = list_sec.find_all(tag="article", cls="card")
        titles = [c.find_one(tag="div", cls="card-title").find_one(tag="a").text().strip() for c in cards]
        self.assertIn("Tiled Entry", titles)
        self.assertIn("Sub Section", titles)
        self.assertIn("Sub Leaf Entry", titles)

        entry_card = next(c for c in cards if "Tiled Entry" in c.find_one(tag="div", cls="card-title").text())
        self.assertIn("Intro summary", entry_card.text())
        self.assertNotIn("Tiled body", entry_card.text())
        card_footer = entry_card.find_one(tag="div", cls="card-footer")
        self.assertIsNotNone(card_footer)
        read_more = card_footer.find_one(tag="a")
        self.assertIsNotNone(read_more)
        self.assertEqual(read_more.attrs.get("href"), "https://example.test/blog/entry/")
        self.assertIn("Read more", read_more.text())

    def test_stripe_forbids_user_input_with_single_price(self):
        invalid_stripe_files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/stripe.md": (
                "+++\nfragment = \"stripe\"\nweight = 10\n"
                "post_url = \"/charge\"\nstripe_token = \"pk_test_123\"\nproduct = \"Widget\"\n"
                "[user_input]\n  default = \"15.00\"\n  currencies = [\"usd\"]\n"
                "[[prices]]\n  text = \"15.00$\"\n  currency = \"usd\"\n+++\n"
            ),
        }
        with built_site(invalid_stripe_files, expect_ok=False) as (_, _, proc):
            self.assertNotEqual(proc.returncode, 0)
            self.assertIn("You have configured both", proc.stderr + proc.stdout)

    def test_repositories_github_renders_and_errors(self):
        with mock_github_server(mode="ok") as port:
            files = {
                "layouts/partials/fragments/repositories_github_local.html": (
                    (get_theme_root() / "layouts/partials/fragments/repositories_github.html")
                    .read_text(encoding="utf-8")
                    .replace("https://api.github.com/users/%s/repos", f"http://127.0.0.1:{port}/users/%s/repos")
                ),
                "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
                "content/_index/index.md": "+++\nheadless = true\n+++\n",
                "content/_index/repos.md": (
                    "+++\nfragment = \"repositories_github_local\"\nweight = 10\n"
                    "user = \"okkur\"\ndisplay_forks = false\n+++\n"
                ),
            }
            extra_cfg = '\n[security.http]\n  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n'
            with built_site(files, extra_config=extra_cfg) as (_, public, _):
                html = (public / "index.html").read_text(encoding="utf-8")
                self.assertIn("syna-core", html)
                self.assertNotIn("forked-repo", html)

        with mock_github_server(mode="error") as err_port:
            files = {
                "layouts/partials/fragments/repositories_github_local.html": (
                    (get_theme_root() / "layouts/partials/fragments/repositories_github.html")
                    .read_text(encoding="utf-8")
                    .replace("https://api.github.com/users/%s/repos", f"http://127.0.0.1:{err_port}/users/%s/repos")
                ),
                "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
                "content/_index/index.md": "+++\nheadless = true\n+++\n",
                "content/_index/repos.md": (
                    "+++\nfragment = \"repositories_github_local\"\nweight = 10\n"
                    "user = \"okkur\"\n+++\n"
                ),
            }
            extra_cfg = '\n[security.http]\n  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n'
            with built_site(files, extra_config=extra_cfg, expect_ok=False) as (_, _, proc):
                self.assertNotEqual(proc.returncode, 0)
                self.assertIn("Unable to load GitHub repositories", proc.stderr + proc.stdout)

    def test_toc_renders_heading_links_when_headings_exist(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
            "content/doc/body.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BODY\"\n+++\n"
                "## Section One\n\nPara one\n\n### Subsection Two\n\nPara two\n"
            ),
            "content/doc/toc.md": (
                "+++\nfragment = \"toc\"\nweight = 20\n"
                "content = \"body.md\"\n+++\n"
            ),
        }

        with built_site(files) as (_, public, _):
            html = (public / "doc" / "index.html").read_text(encoding="utf-8")
            self.assertIn('id="TableOfContents"', html)
            self.assertIn("#section-one", html)
            self.assertIn("Section One", html)

    def test_toc_cross_page_index_md_and_non_content_warning(self):
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/other/index.md": '+++\ntitle = "Other"\n+++\n',
            "content/other/body.md": (
                '+++\nfragment = "content"\nweight = 10\ntitle = "OTHER"\n+++\n'
                "## Remote One\n\nText\n\n### Remote Two\n\nText\n"
            ),
            "content/doc/index.md": (
                '+++\nfragment = "content"\nweight = 10\ntitle = "IndexDoc"\n+++\n'
                "## Local Alpha\n\nText\n\n### Local Beta\n\nText\n"
            ),
            "content/doc/toc_index.md": '+++\nfragment = "toc"\nweight = 20\ncontent = "index.md"\n+++\n',
            "content/doc/toc_remote.md": '+++\nfragment = "toc"\nweight = 30\ncontent = "/other/body.md"\n+++\n',
        }
        with built_site(files) as (_, public, _):
            html = (public / "doc" / "index.html").read_text(encoding="utf-8")
            self.assertIn("https://example.test/doc/#local-alpha", html)
            self.assertIn("https://example.test/other/#remote-one", html)

        bad_toc_files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/doc/index.md": '+++\ntitle = "Doc"\n+++\n',
            "content/doc/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "HERO"\n+++\n',
            "content/doc/toc.md": '+++\nfragment = "toc"\nweight = 20\ncontent = "hero.md"\n+++\n',
        }
        with built_site(bad_toc_files, expect_ok=False) as (_, _, proc):
            self.assertNotEqual(proc.returncode, 0)
            self.assertIn("is not a content fragment", proc.stderr + proc.stdout)

    def test_toc_preserves_section_id(self):
        """Bug #4a: toc.html:61 emits id=\"\" due to Name vs id/Params."""
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
            "content/doc/body.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BODY\"\n+++\n"
                "## Heading One\n\n### Subheading Two\n\nText\n"
            ),
            "content/doc/my_toc.md": (
                "+++\nfragment = \"toc\"\nweight = 20\n"
                "content = \"body.md\"\n+++\n"
            ),
        }
        with built_site(files) as (_, public, _):
            html = (public / "doc" / "index.html").read_text(encoding="utf-8")
            self.assertIn('id="TableOfContents"', html)
            dom = parse_html(html)
            section_ids = {s.id for s in find_nodes(dom, tag="section", cls="fragment")}
            self.assertIn("my_toc", section_ids)

    def test_repositories_github_preserves_section_id(self):
        """Bug #4b: repositories_github.html:25 emits id=\"\" due to Name vs id/Params."""
        with mock_github_server(mode="ok") as port:
            files = {
                "layouts/partials/fragments/repositories_github_local.html": (
                    (get_theme_root() / "layouts/partials/fragments/repositories_github.html")
                    .read_text(encoding="utf-8")
                    .replace("https://api.github.com/users/%s/repos", f"http://127.0.0.1:{port}/users/%s/repos")
                ),
                "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
                "content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
                "content/doc/repos.md": (
                    "+++\nfragment = \"repositories_github_local\"\nweight = 30\n"
                    "user = \"okkur\"\ndisplay_forks = false\n+++\n"
                ),
            }
            extra_cfg = '\n[security.http]\n  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n'
            with built_site(files, extra_config=extra_cfg) as (_, public, _):
                html = (public / "doc" / "index.html").read_text(encoding="utf-8")
                self.assertIn("syna-core", html)
                dom = parse_html(html)
                section_ids = {s.id for s in find_nodes(dom, tag="section", cls="fragment")}
                self.assertIn("repos", section_ids)

    def test_toc_omitted_when_only_out_of_range_headings_exist(self):
        """Bug #5: toc.html:60 renders an empty .toc when Goldmark emits empty wrapper <li> tags."""
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
            "content/doc/body.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"OUT_OF_RANGE_HEADINGS\"\n+++\n"
                "##### Single H5\n"
            ),
            "content/doc/toc.md": (
                "+++\nfragment = \"toc\"\nweight = 20\n"
                "content = \"body.md\"\n+++\n"
            ),
        }

        with built_site(files) as (_, public, _):
            html = (public / "doc" / "index.html").read_text(encoding="utf-8")
            self.assertNotIn('id="TableOfContents"', html)

    def test_link_target_attribute_across_fragments(self):
        cfg = (
            '\n[menu]\n'
            '  [[menu.main]]\n'
            '    name = "DefaultMain"\n'
            '    url = "/default-main"\n'
            '    weight = 10\n'
            '  [[menu.main]]\n'
            '    name = "BlankMain"\n'
            '    url = "https://external.example/main-blank"\n'
            '    weight = 20\n'
            '    [menu.main.params]\n'
            '      target = "_blank"\n'
            '  [[menu.main]]\n'
            '    name = "ParentMenu"\n'
            '    identifier = "parent_menu"\n'
            '    weight = 30\n'
            '  [[menu.main]]\n'
            '    name = "ChildBlank"\n'
            '    url = "https://external.example/child-blank"\n'
            '    parent = "parent_menu"\n'
            '    weight = 10\n'
            '    [menu.main.params]\n'
            '      target = "_blank"\n'
            '  [[menu.footer]]\n'
            '    name = "FooterBlank"\n'
            '    url = "https://external.example/footer-link"\n'
            '    weight = 10\n'
            '    [menu.footer.params]\n'
            '      target = "_blank"\n'
            '  [[menu.footer_social]]\n'
            '    name = "SocialBlank"\n'
            '    url = "https://external.example/social"\n'
            '    pre = "fab fa-github"\n'
            '    weight = 10\n'
            '    [menu.footer_social.params]\n'
            '      target = "_blank"\n'
            '  [[menu.copyright_footer]]\n'
            '    name = "CopyrightBlank"\n'
            '    url = "https://external.example/legal"\n'
            '    weight = 10\n'
            '    [menu.copyright_footer.params]\n'
            '      target = "_blank"\n'
        )
        files = {
            "static/images/sample.png": PNG_1X1,
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/nav.md": (
                "+++\nfragment = \"nav\"\nweight = 1\n"
                "[asset]\n  text = \"NAV_BRAND\"\n"
                "[[prepend]]\n  name = \"PrepDefault\"\n  url = \"/prep-default\"\n"
                "[[prepend]]\n  name = \"PrepBlank\"\n  url = \"https://external.example/prep\"\n  target = \"_blank\"\n"
                "[[postpend]]\n  name = \"PostSelf\"\n  url = \"/post-self\"\n  target = \"_self\"\n"
                "[repo_button]\n  text = \"RepoBlank\"\n  url = \"https://external.example/repo\"\n  target = \"_blank\"\n"
                "[[buttons]]\n  title = \"GitLab\"\n  text = \"NavBtnBlank\"\n  url = \"https://external.example/nav-btn-blank\"\n  target = \"_blank\"\n"
                "[[buttons]]\n  title = \"Bitbucket\"\n  text = \"NavBtnDefault\"\n  url = \"/nav-btn-default\"\n"
                "+++\n"
            ),
            "content/_index/buttons.md": (
                "+++\nfragment = \"buttons\"\nweight = 10\n"
                "[[buttons]]\n  text = \"BtnsFragDefault\"\n  url = \"/btns-default\"\n"
                "[[buttons]]\n  text = \"BtnsFragBlank\"\n  url = \"https://external.example/btns-blank\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/hero.md": (
                "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"HERO\"\n"
                "[[buttons]]\n  text = \"HeroDefault\"\n  url = \"/hero-default\"\n"
                "[[buttons]]\n  text = \"HeroBlank\"\n  url = \"https://external.example/hero-blank\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/item_buttons.md": (
                "+++\nfragment = \"item\"\nweight = 30\nalign = \"left\"\ntitle = \"ITEM_NO_ASSET\"\n"
                "[[buttons]]\n  text = \"ItemNoAssetDefault\"\n  url = \"/item-default\"\n"
                "[[buttons]]\n  text = \"ItemNoAssetBlank\"\n  url = \"https://external.example/item-blank\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/item_asset.md": (
                "+++\nfragment = \"item\"\nweight = 35\nalign = \"left\"\ntitle = \"ITEM_WITH_ASSET\"\n"
                "[asset]\n  image = \"sample.png\"\n  text = \"ItemAssetImg\"\n  url = \"https://external.example/item-asset\"\n  target = \"_blank\"\n"
                "[[buttons]]\n  text = \"ItemWithAssetBlank\"\n  url = \"https://external.example/item-with-asset-btn\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/items.md": "+++\nfragment = \"items\"\nweight = 40\ntitle = \"ITEMS\"\n+++\n",
            "content/_index/items/c1.md": (
                "+++\nweight = 10\ntitle = \"ItemColBlank\"\n"
                "[asset]\n  icon = \"fas fa-star\"\n  url = \"https://external.example/items-c1\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/table.md": (
                "+++\nfragment = \"table\"\nweight = 50\ntitle = \"TABLE\"\n"
                "[header]\n  [[header.values]]\n    text = \"A\"\n  [[header.values]]\n    text = \"B\"\n  [[header.values]]\n    text = \"C\"\n"
                "[[rows]]\n"
                "  [[rows.values]]\n    button = \"TableBtnDefault\"\n    url = \"/tbl-default\"\n"
                "  [[rows.values]]\n    button = \"TableBtnBlank\"\n    url = \"https://external.example/tbl-btn\"\n    target = \"_blank\"\n"
                "  [[rows.values]]\n    icon = \"fas fa-link\"\n    url = \"https://external.example/tbl-icon\"\n    target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/pricing.md": "+++\nfragment = \"pricing\"\nweight = 60\ntitle = \"PRICING\"\n+++\n",
            "content/_index/pricing/default_plan.md": (
                "+++\nweight = 10\ntitle = \"Default Plan\"\nprice = \"$9\"\n"
                "button_text = \"PricingDefault\"\nbutton_url = \"/pricing-default\"\n"
                "[[features]]\n  text = \"Base\"\n  icon = \"fas fa-check\"\n+++\n"
            ),
            "content/_index/pricing/blank_plan.md": (
                "+++\nweight = 20\ntitle = \"Blank Plan\"\nprice = \"$19\"\n"
                "button_text = \"PricingBlank\"\nbutton_url = \"https://external.example/pricing-blank\"\nbutton_target = \"_blank\"\n"
                "[[features]]\n  text = \"Pro\"\n  icon = \"fas fa-check\"\n+++\n"
            ),
            "content/_index/member_multi.md": "+++\nfragment = \"member\"\nweight = 70\ntitle = \"TEAM_MULTI\"\n+++\n",
            "content/_index/member_multi/alice.md": (
                "+++\nweight = 10\ntitle = \"Alice\"\n"
                "[[icons]]\n  icon = \"fab fa-github\"\n  text = \"AliceIcon\"\n  url = \"https://external.example/alice\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/member_multi/bob.md": (
                "+++\nweight = 20\ntitle = \"Bob\"\n"
                "[[icons]]\n  icon = \"fab fa-twitter\"\n  text = \"BobIcon\"\n  url = \"https://external.example/bob\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/member_single.md": "+++\nfragment = \"member\"\nweight = 75\ntitle = \"TEAM_SINGLE\"\n+++\n",
            "content/_index/member_single/solo.md": (
                "+++\nweight = 10\ntitle = \"Solo\"\n"
                "[[icons]]\n  icon = \"fab fa-linkedin\"\n  text = \"SoloIcon\"\n  url = \"https://external.example/solo\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/portfolio.md": "+++\nfragment = \"portfolio\"\nweight = 80\ntitle = \"PORTFOLIO\"\n+++\n",
            "content/_index/portfolio/proj.md": (
                "+++\nweight = 10\ntitle = \"PortfolioProj\"\n"
                "item_url = \"https://external.example/portfolio-proj\"\nitem_target = \"_blank\"\n"
                "[asset]\n  image = \"sample.png\"\n+++\n"
            ),
            "content/_index/footer.md": (
                "+++\nfragment = \"footer\"\nweight = 90\n"
                "[asset]\n  text = \"FooterAssetBlank\"\n  url = \"https://external.example/footer-asset\"\n  target = \"_blank\"\n"
                "+++\n"
            ),
            "content/_index/copyright.md": "+++\nfragment = \"copyright\"\nweight = 100\n+++\n",
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                "+++\nfragment = \"404\"\nweight = 10\n"
                "redirect_url = \"https://external.example/home\"\n"
                "button_target = \"_blank\"\n"
                "button_text = \"NotFoundBlank\"\n"
                "[asset]\n  image = \"sample.png\"\n+++\n"
            ),
        }

        with built_site(files, extra_config=cfg) as (_, public, _):
            home_dom = parse_html((public / "index.html").read_text(encoding="utf-8"))
            not_found_dom = parse_html((public / "404.html").read_text(encoding="utf-8"))
            anchors = find_nodes(home_dom, tag="a")

            def by_href(href: str):
                return [a for a in anchors if a.attrs.get("href") == href]

            def assert_blank(nodes, expected_count=1):
                self.assertEqual(len(nodes), expected_count)
                for node in nodes:
                    self.assertEqual(node.attrs.get("target"), "_blank")
                    self.assertEqual(node.attrs.get("rel"), "noopener noreferrer")

            def assert_unset(nodes, expected_count=1):
                self.assertEqual(len(nodes), expected_count)
                for node in nodes:
                    self.assertIsNone(node.attrs.get("target"))
                    self.assertIsNone(node.attrs.get("rel"))

            # nav links & buttons
            assert_unset(by_href("/prep-default"))
            assert_blank(by_href("https://external.example/prep"))
            post_self = by_href("/post-self")
            self.assertEqual(len(post_self), 1)
            self.assertEqual(post_self[0].attrs.get("target"), "_self")
            self.assertIsNone(post_self[0].attrs.get("rel"))

            assert_unset(by_href("/default-main"))
            assert_blank(by_href("https://external.example/main-blank"))
            assert_blank(by_href("https://external.example/child-blank"))
            dropdown_toggles = [a for a in anchors if a.attrs.get("data-toggle") == "dropdown"]
            assert_unset(dropdown_toggles)

            assert_blank(by_href("https://external.example/repo"))
            assert_blank(by_href("https://external.example/nav-btn-blank"))
            assert_unset(by_href("/nav-btn-default"))

            # buttons & hero
            assert_unset(by_href("/btns-default"))
            assert_blank(by_href("https://external.example/btns-blank"))
            assert_unset(by_href("/hero-default"))
            assert_blank(by_href("https://external.example/hero-blank"))

            # item (without asset renders 2 responsive buttons; with asset renders asset + button)
            assert_unset(by_href("/item-default"), expected_count=2)
            assert_blank(by_href("https://external.example/item-blank"), expected_count=2)
            assert_blank(by_href("https://external.example/item-asset"))
            assert_blank(by_href("https://external.example/item-with-asset-btn"))

            # items (renders icon/image link and title link)
            assert_blank(by_href("https://external.example/items-c1"), expected_count=2)

            # table
            assert_unset(by_href("/tbl-default"))
            assert_blank(by_href("https://external.example/tbl-btn"))
            assert_blank(by_href("https://external.example/tbl-icon"))

            # pricing
            assert_unset(by_href("/pricing-default"))
            assert_blank(by_href("https://external.example/pricing-blank"))

            # member (multi and single)
            assert_blank(by_href("https://external.example/alice"))
            assert_blank(by_href("https://external.example/bob"))
            assert_blank(by_href("https://external.example/solo"))

            # portfolio
            assert_blank(by_href("https://external.example/portfolio-proj"))

            # footer & copyright
            assert_blank(by_href("https://external.example/footer-asset"))
            assert_blank(by_href("https://external.example/footer-link"))
            assert_blank(by_href("https://external.example/social"))
            assert_blank(by_href("https://external.example/legal"))

            # 404
            nf_links = [
                a for a in find_nodes(not_found_dom, tag="a")
                if a.attrs.get("href") == "https://external.example/home"
            ]
            self.assertEqual(len(nf_links), 1)
            self.assertEqual(nf_links[0].attrs.get("target"), "_blank")
            self.assertEqual(nf_links[0].attrs.get("rel"), "noopener noreferrer")

    def test_nav_scroll_to_top_svg_independent_of_fontawesome(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/nav.md": (
                "+++\nfragment = \"nav\"\nweight = 1\n"
                "[asset]\n  text = \"BRAND\"\n+++\n"
            ),
        }
        cases = [
            ("default", "", None),
            ("brands_subset", '\n[params.fontawesome]\n  subsets = ["brands"]\n', ["--minify"]),
            ("disabled", "\n[params.fontawesome]\n  disabled = true\n", None),
        ]
        for label, extra_cfg, args in cases:
            with self.subTest(case=label):
                with built_site(files, extra_config=extra_cfg, args=args) as (_, public, _):
                    html = (public / "index.html").read_text(encoding="utf-8")
                    self.assertNotIn("fa-angle-up", html)
                    dom = parse_html(html)
                    scroll_nodes = find_nodes(dom, tag="div", cls="scroll-to-top")
                    self.assertEqual(len(scroll_nodes), 1)
                    scroll = scroll_nodes[0]
                    self.assertNotIn("has-font-icon", scroll.classes)
                    self.assertEqual(scroll.attrs.get("title"), "Back to top")
                    self.assertEqual(scroll.text().strip(), "Back to top")

                    svgs = [ch for ch in scroll.children if ch.tag == "svg"]
                    self.assertEqual(len(svgs), 1)
                    svg = svgs[0]
                    self.assertEqual(svg.attrs.get("aria-hidden"), "true")
                    self.assertEqual(svg.attrs.get("stroke"), "currentColor")
                    paths = [ch for ch in svg.children if ch.tag == "path"]
                    self.assertEqual(len(paths), 1)

                    sr_only = [ch for ch in scroll.children if ch.tag == "span" and "sr-only" in ch.classes]
                    self.assertEqual(len(sr_only), 1)
                    self.assertEqual(sr_only[0].text().strip(), "Back to top")

    def test_hero_404_and_member_html_validity_and_anchor_class(self):
        files = {
            "static/images/logo.svg": SVG_SAMPLE,
            "static/images/sample.png": PNG_1X1,
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": (
                '+++\nfragment = "hero"\nweight = 10\ntitle = "HERO_VALID"\n'
                '[asset]\n  image = "logo.svg"\n  text = "Logo"\n'
                '[[buttons]]\n  text = "Contact"\n  url = "#contact"\n  color = "primary"\n'
                '[[buttons]]\n  text = "About"\n  url = "/about"\n  color = "secondary"\n+++\n'
            ),
            "content/_index/member_multi.md": '+++\nfragment = "member"\nweight = 20\ntitle = "MULTI"\n+++\n',
            "content/_index/member_multi/alice.md": (
                '+++\nweight = 10\ntitle = "Alice"\n[asset]\n  image = "sample.png"\n+++\n'
            ),
            "content/_index/member_multi/bob.md": (
                '+++\nweight = 20\ntitle = "Bob"\n[asset]\n  image = "sample.png"\n+++\n'
            ),
            "content/_index/member_single.md": '+++\nfragment = "member"\nweight = 30\ntitle = "SINGLE"\n+++\n',
            "content/_index/member_single/solo.md": (
                '+++\nweight = 10\ntitle = "Solo"\n[asset]\n  image = "sample.png"\n+++\n'
            ),
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                '+++\nfragment = "404"\nweight = 10\n'
                '[asset]\n  image = "logo.svg"\n  height = "120"\n  width = "240"\n+++\n'
            ),
        }
        with built_site(files) as (_, public, _):
            home_html = (public / "index.html").read_text(encoding="utf-8")
            html_404 = (public / "404.html").read_text(encoding="utf-8")

            # No invalid closing </img> tags anywhere
            self.assertNotIn("</img>", home_html)
            self.assertNotIn("</img>", html_404)

            # Hero without [header] has space between style="" and class="jumbotron..."
            self.assertNotIn('"class="jumbotron', home_html)
            self.assertIn('" class="jumbotron', home_html)

            # Hero #contact button has class "anchor", non-hash button does not
            home_dom = parse_html(home_html)
            anchors = find_nodes(home_dom, tag="a")
            contact_btns = [a for a in anchors if a.attrs.get("href") == "/#contact"]
            about_btns = [a for a in anchors if a.attrs.get("href") == "/about"]
            self.assertEqual(len(contact_btns), 1)
            self.assertIn("anchor", contact_btns[0].classes)
            self.assertEqual(len(about_btns), 1)
            self.assertNotIn("anchor", about_btns[0].classes)

            # 404 image has properly space-separated alt, height, width attributes
            self.assertIn('alt="Syna Test" height="120" width="240">', html_404)
            self.assertNotIn('"height="', html_404)
            self.assertNotIn('"width="', html_404)


if __name__ == "__main__":
    unittest.main(verbosity=2)
