#!/usr/bin/env python3
"""Tests for Syna chrome partials: head.html, js.html, extra/grid-css.html, baseof.html, and 404.html."""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    PNG_1X1,
    assert_balanced_html,
    base_config,
    built_site,
    find_nodes,
    parse_html,
    run_hugo,
    write_files,
)


class ChromePartialsTests(unittest.TestCase):
    def test_head_sass_dev_prod_metadata_and_grid_css(self):
        with tempfile.TemporaryDirectory() as tmp:
            site = Path(tmp)
            cfg = base_config(
                '\n[params]\n'
                '  description = "SITE_DESC"\n'
                '  name = "Syna Author"\n'
                '  [params.style]\n'
                '    background = "primary"\n'
            )
            write_files(
                site,
                {
                    "hugo.toml": cfg,
                    "content/_index.md": '+++\ntitle = "Home"\n+++\n',
                    "content/_index/index.md": "+++\nheadless = true\n+++\n",
                    "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "CSS"\n+++\n',
                },
            )

            # Dev build: non-fingerprinted style.css + no source map + inline grid-css (and no sass on PATH)
            run_hugo(
                site,
                ["--environment", "development", "--destination", str(site / "pub-dev")],
                extra_env={"PATH": ""},
            )
            dev_css = site / "pub-dev" / "style.css"
            self.assertTrue(dev_css.is_file())
            self.assertEqual(list((site / "pub-dev").glob("*.map")), [])
            self.assertIn(".scroll-to-top", dev_css.read_text(encoding="utf-8"))

            dev_html = (site / "pub-dev" / "index.html").read_text(encoding="utf-8")
            self.assertIn("SITE_DESC", dev_html)
            self.assertIn("window.syna", dev_html)
            self.assertIn(".container-fluid", dev_html)  # from extra/grid-css.html

            # Production build: minified, fingerprinted, no source maps (and no sass on PATH)
            run_hugo(
                site,
                ["--minify", "--destination", str(site / "pub-prod")],
                extra_env={"PATH": ""},
            )
            prod_css_files = list((site / "pub-prod").glob("style.min.*.css"))
            self.assertEqual(len(prod_css_files), 1)
            self.assertEqual(list((site / "pub-prod").glob("*.map")), [])
            self.assertIn(".scroll-to-top", prod_css_files[0].read_text(encoding="utf-8"))

            prod_html = (site / "pub-prod" / "index.html").read_text(encoding="utf-8")
            prod_404_html = (site / "pub-prod" / "404.html").read_text(encoding="utf-8")
            for html_doc in (dev_html, prod_html, prod_404_html):
                dom = parse_html(html_doc)
                body = dom.root.find_one(tag="body")
                self.assertIsNotNone(body)
                self.assertIn("bg-primary", body.classes)
                metas = find_nodes(dom, tag="meta")
                self.assertEqual(
                    [m.attrs.get("content") for m in metas if m.attrs.get("name") == "mobile-web-app-capable"],
                    ["yes"],
                )
                self.assertEqual(
                    [m for m in metas if m.attrs.get("name") == "apple-mobile-web-app-capable"],
                    [],
                )
                self.assertEqual(
                    [m.attrs.get("content") for m in metas if m.attrs.get("name") == "author"],
                    ["Syna Author"],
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

        with built_site(files, minimal_assets=True) as (_, public, _):
            def get_titles(html_text: str) -> tuple[str, str | None]:
                dom = parse_html(html_text)
                title_nodes = find_nodes(dom, tag="title")
                self.assertEqual(len(title_nodes), 1)
                twitter_metas = find_nodes(dom, tag="meta", attrs={"name": "twitter:title"})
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
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "HERO"\n+++\n',
        }
        with built_site(unset_files, minimal_assets=True) as (_, public, _):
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
                self.assertNotIn("author", by_name)
                self.assertEqual(by_name.get("twitter:card"), "summary")

        # 2. Site-level description and image set, with an empty-body content fragment
        site_meta_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/empty.md": '+++\nfragment = "content"\nweight = 10\ntitle = "EMPTY_BODY"\n+++\n',
        }
        site_meta_cfg = (
            '\n[params]\n'
            '  description = "SITE_SOCIAL_DESC"\n'
            '  image = "https://example.test/images/site-card.png"\n'
        )
        with built_site(site_meta_files, extra_config=site_meta_cfg, minimal_assets=True) as (_, public, _):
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
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/article.md": (
                '+++\nfragment = "content"\nweight = 10\ntitle = "ARTICLE"\n'
                '[asset]\n  image = "card.png"\n+++\n'
                'Fragment summary description.\n'
            ),
        }
        with built_site(content_meta_files, minimal_assets=True) as (_, public, _):
            metas, by_name, by_prop = meta_maps((public / "index.html").read_text(encoding="utf-8"))
            self.assertEqual([m.attrs for m in metas if m.attrs.get("content") == ""], [])
            self.assertEqual(by_name.get("description"), "Fragment summary description.")
            self.assertEqual(by_name.get("twitter:description"), "Fragment summary description.")
            self.assertEqual(by_prop.get("og:image"), "https://example.test/images/card.png")
            self.assertEqual(by_name.get("twitter:image"), "https://example.test/images/card.png")
            self.assertEqual(by_name.get("twitter:card"), "summary_large_image")

    def test_head_page_description_precedence_and_whitespace(self):
        def descs(html_text: str):
            dom = parse_html(html_text)
            by_name = {m.attrs["name"]: m.attrs.get("content") for m in find_nodes(dom, tag="meta") if "name" in m.attrs}
            by_prop = {m.attrs["property"]: m.attrs.get("content") for m in find_nodes(dom, tag="meta") if "property" in m.attrs}
            return by_name, by_prop

        fragment = (
            '+++\nfragment = "content"\nweight = 10\ntitle = "ARTICLE"\n+++\n'
            'Line one of summary\nline two   of summary.\n'
        )
        # Explicit page .Description wins over fragment summary
        with_desc = {
            "content/_index.md": '+++\ntitle = "Home"\ndescription = "PAGE_DESC"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/article.md": fragment,
        }
        with built_site(with_desc, minimal_assets=True) as (_, public, _):
            by_name, by_prop = descs((public / "index.html").read_text(encoding="utf-8"))
            self.assertEqual(by_name.get("description"), "PAGE_DESC")
            self.assertEqual(by_name.get("twitter:description"), "PAGE_DESC")
            self.assertEqual(by_prop.get("og:description"), "PAGE_DESC")

        # Without .Description: fragment summary with whitespace collapsed
        without_desc = dict(with_desc)
        without_desc["content/_index.md"] = '+++\ntitle = "Home"\n+++\n'
        with built_site(without_desc, minimal_assets=True) as (_, public, _):
            by_name, _ = descs((public / "index.html").read_text(encoding="utf-8"))
            self.assertEqual(by_name.get("description"), "Line one of summary line two of summary.")
            self.assertEqual(by_name.get("twitter:description"), by_name.get("description"))

    def test_head_favicons_variants_and_unsafe_events_flag(self):
        base_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "FAV"\n+++\n',
        }
        # Custom favicon + sizes + png + svg + unsafeEvents = true
        custom_cfg = (
            base_config()
            .replace(
                '  favicon = "favicon.ico"\n',
                '  favicon = "custom.ico"\n'
                '  favicon_ico_sizes = "16x16 32x32"\n'
                '  favicon_png = "custom.png"\n'
                '  favicon_svg = "custom.svg"\n'
                '[params]\n'
                '  unsafeEvents = true\n',
            )
        )
        with built_site({**base_files, "hugo.toml": custom_cfg}, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            head = parse_html(html).root.find_one(tag="head")
            links = head.find_all(tag="link")
            shortcut = [l for l in links if l.attrs.get("rel") == "shortcut icon"]
            self.assertEqual([(l.attrs.get("href"), l.attrs.get("type")) for l in shortcut], [("/custom.ico", "image/x-icon")])
            sized_ico = [l for l in links if l.attrs.get("rel") == "icon" and l.attrs.get("type") == "image/x-icon"]
            self.assertEqual(len(sized_ico), 1)
            self.assertEqual(sized_ico[0].attrs.get("sizes"), "16x16 32x32")
            self.assertEqual(sized_ico[0].attrs.get("href"), "/custom.ico")
            self.assertTrue(any(l.attrs.get("rel") == "icon" and l.attrs.get("href") == "/custom.png" for l in links))
            self.assertTrue(
                any(l.attrs.get("rel") == "apple-touch-icon-precomposed" and l.attrs.get("href") == "/custom.png" for l in links)
            )
            self.assertTrue(
                any(l.attrs.get("rel") == "icon" and l.attrs.get("type") == "image/svg+xml" and l.attrs.get("href") == "/custom.svg" for l in links)
            )
            self.assertIn("enabledUnsafeEvents: true,", head.text())

        # Empty favicon params fall back to /favicon.png, apple-touch-icon-precomposed, /favicon.svg; unsafeEvents absent
        fallback_cfg = base_config().replace('  favicon = "favicon.ico"\n', '  favicon = ""\n')
        with built_site({**base_files, "hugo.toml": fallback_cfg}, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            head = parse_html(html).root.find_one(tag="head")
            links = head.find_all(tag="link")
            self.assertTrue(any(l.attrs.get("rel") == "icon" and l.attrs.get("href") == "/favicon.png" for l in links))
            self.assertTrue(
                any(l.attrs.get("rel") == "apple-touch-icon-precomposed" and l.attrs.get("href") == "/favicon.png" for l in links)
            )
            self.assertTrue(
                any(l.attrs.get("rel") == "icon" and l.attrs.get("type") == "image/svg+xml" and l.attrs.get("href") == "/favicon.svg" for l in links)
            )
            self.assertNotIn("enabledUnsafeEvents", head.text())

    def test_js_partial_syna_portals_guard_script_attrs_and_deduplication(self):
        # Page without react/editor: no window.synaPortals, no syna-react; default async+defer on syna-main.js
        plain_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/content.md": '+++\nfragment = "content"\nweight = 10\ntitle = "PLAIN"\n+++\nBody\n',
        }
        with built_site(plain_files, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            body = parse_html(html).root.find_one(tag="body")
            self.assertNotIn("window.synaPortals", body.text())
            scripts = body.find_all(tag="script")
            main_scripts = [s for s in scripts if "syna-main" in (s.attrs.get("src") or "")]
            self.assertEqual(len(main_scripts), 1)
            self.assertIn("async", main_scripts[0].attrs)
            self.assertIn("defer", main_scripts[0].attrs)
            self.assertFalse(any("syna-react" in (s.attrs.get("src") or "") for s in scripts))

        # Page with react-portal + stripe: emits window.synaPortals, syna-react, and non-async/non-defer Stripe v3 URL
        rich_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/portal.md": '+++\nfragment = "react-portal"\nweight = 10\ncomponent = "counter"\n+++\n',
            "content/_index/stripe.md": (
                '+++\nfragment = "stripe"\nweight = 20\npost_url = "/charge"\n'
                'stripe_token = "pk_test_1"\nproduct = "W"\n'
                '[[prices]]\n  text = "10$"\n  currency = "usd"\n+++\n'
            ),
        }
        with built_site(rich_files, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            body = parse_html(html).root.find_one(tag="body")
            self.assertIn("window.synaPortals = {};", body.text())
            scripts = body.find_all(tag="script")
            self.assertTrue(any("syna-react" in (s.attrs.get("src") or "") for s in scripts))
            stripe_v3 = [s for s in scripts if s.attrs.get("src") == "https://js.stripe.com/v3/"]
            self.assertEqual(len(stripe_v3), 1)
            self.assertNotIn("async", stripe_v3[0].attrs)
            self.assertNotIn("defer", stripe_v3[0].attrs)

    def test_404_doctype_no_legacy_modal_and_balanced_divs(self):
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/content.md": '+++\nfragment = "content"\nweight = 10\n+++\nHome body\n',
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/nav.md": '+++\nfragment = "nav"\nweight = 0\n[asset]\n  text = "Brand"\n+++\n',
            "content/_global/404.md": '+++\nfragment = "404"\nweight = 10\ntitle = "Not Found"\n+++\n',
        }
        with built_site(files, minimal_assets=True) as (_, public, _):
            index_html = (public / "index.html").read_text(encoding="utf-8")
            html_404 = (public / "404.html").read_text(encoding="utf-8")

            self.assertTrue(index_html.startswith("<!DOCTYPE html>\n"))
            self.assertTrue(html_404.startswith("<!DOCTYPE html>\n"))
            self.assertNotIn("modal fade", html_404)
            self.assertNotIn("modal-dialog", html_404)
            self.assertIn('<div id="react"></div>', html_404)
            assert_balanced_html(index_html, "index.html")
            assert_balanced_html(html_404, "404.html")

    def test_conditional_fragment_css_and_no_postcss(self):
        with tempfile.TemporaryDirectory() as tmp:
            site = Path(tmp)
            cfg = base_config("\n[params]\n  postcss = true\n")
            write_files(
                site,
                {
                    "hugo.toml": cfg,
                    "content/_index.md": '+++\ntitle = "Home"\n+++\n',
                    "content/_index/index.md": "+++\nheadless = true\n+++\n",
                    "content/_index/nav.md": '+++\nfragment = "nav"\nweight = 0\nsearch = false\n[asset]\n  text = "Brand"\n+++\n',
                    "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "Home"\n+++\n',
                    "content/faq/index.md": '+++\nheadless = false\n+++\n',
                    "content/faq/faq.md": '+++\nfragment = "faq"\nweight = 10\n+++\n',
                    "content/faq/faq/q1.md": '+++\ntitle = "Question 1"\nweight = 10\n+++\nAnswer 1\n',
                    "content/forms/index.md": '+++\nheadless = false\n+++\n',
                    "content/forms/contact.md": '+++\nfragment = "contact"\nweight = 10\npost_url = "/send"\n+++\n',
                    "content/forms/stripe.md": (
                        '+++\nfragment = "stripe"\nweight = 20\npost_url = "/charge"\n'
                        'stripe_token = "pk_test_1"\nproduct = "W"\n'
                        '[[prices]]\n  text = "10$"\n  currency = "usd"\n+++\n'
                    ),
                    "content/portfolio/index.md": '+++\nheadless = false\n+++\n',
                    "content/portfolio/portfolio.md": '+++\nfragment = "portfolio"\nweight = 10\n+++\n',
                    "content/portfolio/portfolio/item1.md": '+++\ntitle = "Item 1"\nweight = 10\n+++\n',
                    "content/pricing/index.md": '+++\nheadless = false\n+++\n',
                    "content/pricing/pricing.md": '+++\nfragment = "pricing"\nweight = 10\n+++\n',
                    "content/pricing/pricing/plan1.md": '+++\ntitle = "Plan 1"\nprice = "$10"\nweight = 10\n+++\n',
                    "content/nav-search/index.md": '+++\nheadless = false\n+++\n',
                    "content/nav-search/nav.md": '+++\nfragment = "nav"\nweight = 0\nsearch = true\n[asset]\n  text = "Brand"\n+++\n',
                    "content/search/index.md": '+++\nfragment = "search"\nweight = 10\n+++\n',
                    "content/doc/index.md": '+++\nheadless = false\n+++\n',
                    "content/doc/content.md": (
                        '+++\nfragment = "content"\nweight = 10\ntitle = "Doc"\n'
                        '[sidebar]\n  align = "left"\n+++\n'
                        '## One\n\nText\n\n## Two\n\nMore\n'
                    ),
                    "content/doc/toc.md": '+++\nfragment = "toc"\nslot = "content/sidebar"\nweight = 10\n+++\n',
                },
            )

            def stylesheet_hrefs(html_path: Path) -> list[str]:
                dom = parse_html(html_path.read_text(encoding="utf-8"))
                return [
                    l.attrs["href"]
                    for l in dom.root.find_one(tag="head").find_all(tag="link")
                    if l.attrs.get("rel") == "stylesheet" and "href" in l.attrs
                ]

            def syna_fragment_css_hrefs(html_path: Path) -> list[str]:
                return [h for h in stylesheet_hrefs(html_path) if "/styles/syna/" in h]

            # Both dev and prod builds must succeed with postcss = true and empty PATH
            run_hugo(
                site,
                ["--environment", "development", "--destination", str(site / "pub-dev")],
                extra_env={"PATH": ""},
            )
            run_hugo(
                site,
                ["--minify", "--destination", str(site / "pub-prod")],
                extra_env={"PATH": ""},
            )

            dev_bundle = (site / "pub-dev" / "style.css").read_text(encoding="utf-8")
            prod_bundles = list((site / "pub-prod").glob("style.min.*.css"))
            self.assertEqual(len(prod_bundles), 1)
            prod_bundle = prod_bundles[0].read_text(encoding="utf-8")

            excluded_selectors = (
                ".faq .card",
                ".pricing-plan",
                ".portfolio-item",
                ".modal-background",
                ".search-results-full-container",
                ".submit-price-display",
                ".toc",
                "#generic-success",
            )
            for bundle in (dev_bundle, prod_bundle):
                for selector in excluded_selectors:
                    self.assertNotIn(selector, bundle)

            # Home page: no fragment-specific stylesheets
            self.assertEqual(syna_fragment_css_hrefs(site / "pub-dev" / "index.html"), [])
            self.assertEqual(syna_fragment_css_hrefs(site / "pub-prod" / "index.html"), [])

            # Dev expectations: exact /styles/syna/<name>.css
            dev_expected = {
                "faq/index.html": ["/styles/syna/faq.css"],
                "forms/index.html": ["/styles/syna/form.css", "/styles/syna/stripe.css"],
                "portfolio/index.html": ["/styles/syna/portfolio.css", "/styles/syna/modal.css"],
                "pricing/index.html": ["/styles/syna/pricing.css"],
                "nav-search/index.html": ["/styles/syna/search.css"],
                "search/index.html": ["/styles/syna/search.css"],
                "doc/index.html": ["/styles/syna/toc.css"],
            }
            for rel_page, expected_suffixes in dev_expected.items():
                hrefs = syna_fragment_css_hrefs(site / "pub-dev" / rel_page)
                self.assertEqual(len(hrefs), len(expected_suffixes), rel_page)
                for suffix in expected_suffixes:
                    self.assertTrue(any(h.endswith(suffix) for h in hrefs), (rel_page, suffix, hrefs))

            # Prod expectations: fingerprinted /styles/syna/<name>.min.<hash>.css
            prod_expected = {
                "faq/index.html": ["faq"],
                "forms/index.html": ["form", "stripe"],
                "portfolio/index.html": ["portfolio", "modal"],
                "pricing/index.html": ["pricing"],
                "nav-search/index.html": ["search"],
                "search/index.html": ["search"],
                "doc/index.html": ["toc"],
            }
            for rel_page, expected_names in prod_expected.items():
                hrefs = syna_fragment_css_hrefs(site / "pub-prod" / rel_page)
                self.assertEqual(len(hrefs), len(expected_names), rel_page)
                for name in expected_names:
                    self.assertTrue(
                        any(f"/styles/syna/{name}.min." in h and h.endswith(".css") for h in hrefs),
                        (rel_page, name, hrefs),
                    )


if __name__ == "__main__":
    unittest.main(verbosity=2)
