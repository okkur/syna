#!/usr/bin/env python3
"""Architecture & fallthrough E2E tests for Syna (fragments, slots, resources, i18n, lists)."""

from __future__ import annotations

import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    PNG_1X1,
    SVG_SAMPLE,
    assert_balanced_html,
    built_site,
    find_nodes,
    get_theme_root,
    parse_html,
    run_hugo,
    write_files,
)


class FragmentsFallthroughTests(unittest.TestCase):
    def test_global_section_local_precedence_override_and_weight_order(self):
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/header_banner.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "title = \"ROOT_GLOBAL_BANNER\"\n+++\n"
            ),
            "content/_global/shared_footer.md": (
                "+++\nfragment = \"content\"\nweight = 90\n"
                "title = \"ROOT_GLOBAL_FOOTER\"\n+++\n"
            ),
            "content/_global/override_me.md": (
                "+++\nfragment = \"content\"\nweight = 30\n"
                "title = \"SHOULD_BE_HIDDEN\"\n+++\n"
            ),
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": (
                "+++\nfragment = \"hero\"\nweight = 20\n"
                "title = \"HOME_HERO\"\n+++\n"
            ),
            "content/docs/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/docs/_global/header_banner.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "title = \"DOCS_GLOBAL_BANNER\"\n+++\n"
            ),
            # hide = true overrides and suppresses inherited _global/override_me.md
            "content/docs/_global/override_me.md": (
                "+++\nfragment = \"content\"\nweight = 30\n"
                "hide = true\n+++\n"
            ),
            "content/docs/_index.md": "+++\ntitle = \"Docs\"\n+++\n",
            "content/docs/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/docs/_index/intro.md": (
                "+++\nfragment = \"content\"\nweight = 25\n"
                "title = \"DOCS_INTRO\"\n+++\n"
            ),
            # Local directory fragment bundle on a leaf bundle page
            "content/docs/guide/index.md": "+++\ntitle = \"Guide\"\n+++\n",
            "content/docs/guide/header_banner/index.md": (
                "+++\nfragment = \"content\"\nweight = 15\n"
                "title = \"LOCAL_BUNDLE_BANNER\"\n"
                "[asset]\n  image = \"local.png\"\n+++\n"
            ),
            "content/docs/guide/header_banner/local.png": PNG_1X1,
            # disabled = true completely skips rendering a local fragment
            "content/docs/guide/disabled_panel.md": (
                "+++\nfragment = \"content\"\nweight = 40\n"
                "disabled = true\ntitle = \"DISABLED_PANEL\"\n+++\n"
            ),
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            home_html = (public / "index.html").read_text(encoding="utf-8")
            docs_html = (public / "docs" / "index.html").read_text(encoding="utf-8")
            guide_html = (public / "docs" / "guide" / "index.html").read_text(encoding="utf-8")

            def top_fragment_ids(html_text: str) -> list[str | None]:
                body = parse_html(html_text).root.find_one(tag="body")
                self.assertIsNotNone(body)
                return [
                    ch.id
                    for ch in body.children
                    if "fragment" in ch.classes
                ]

            # Home uses root _global + _index in exact weight order: 10 < 20 < 30 < 90
            self.assertEqual(
                top_fragment_ids(home_html),
                ["header_banner", "hero", "override_me", "shared_footer"],
            )
            self.assertIn("ROOT_GLOBAL_BANNER", home_html)
            self.assertIn("HOME_HERO", home_html)
            self.assertIn("SHOULD_BE_HIDDEN", home_html)
            self.assertIn("ROOT_GLOBAL_FOOTER", home_html)

            # Docs section overrides same-named root _global fragments while inheriting unshadowed root _global
            self.assertEqual(
                top_fragment_ids(docs_html),
                ["header_banner", "intro", "shared_footer"],
            )
            self.assertIn("DOCS_GLOBAL_BANNER", docs_html)
            self.assertIn("DOCS_INTRO", docs_html)
            self.assertIn("ROOT_GLOBAL_FOOTER", docs_html)
            self.assertNotIn("ROOT_GLOBAL_BANNER", docs_html)
            self.assertNotIn("SHOULD_BE_HIDDEN", docs_html)

            # Guide page overrides section header_banner with directory bundle and skips disabled fragment
            self.assertEqual(
                top_fragment_ids(guide_html),
                ["header_banner", "shared_footer"],
            )
            self.assertIn("LOCAL_BUNDLE_BANNER", guide_html)
            self.assertNotIn("DOCS_GLOBAL_BANNER", guide_html)
            self.assertNotIn("DOCS_INTRO", guide_html)
            self.assertNotIn("DISABLED_PANEL", guide_html)
            self.assertIn("/docs/guide/header_banner/local.png", guide_html)

    def test_deep_section_inherits_nearest_ancestor_global(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/a/_index.md": "+++\ntitle = \"A\"\n+++\n",
            "content/a/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/a/_global/banner.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"A_GLOBAL\"\n+++\n",
            "content/a/b/_index.md": "+++\ntitle = \"B\"\n+++\n",
            "content/a/b/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/a/b/_global/banner.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"B_GLOBAL\"\n+++\n",
            "content/a/b/c/_index.md": "+++\ntitle = \"C\"\n+++\n",
            "content/a/b/c/leaf.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"C_LEAF\"\n+++\nLeaf body\n",
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            c_html = (public / "a" / "b" / "c" / "index.html").read_text(encoding="utf-8")
            leaf_html = (public / "a" / "b" / "c" / "leaf" / "index.html").read_text(encoding="utf-8")

            self.assertIn("B_GLOBAL", c_html)
            self.assertNotIn("A_GLOBAL", c_html)

            self.assertIn("B_GLOBAL", leaf_html)
            self.assertIn("C_LEAF", leaf_html)
            self.assertNotIn("A_GLOBAL", leaf_html)

    def test_intermediate_section_dir_without_index_global_fallthrough(self):
        """Intermediate dirs lacking _index.md still participate in _global fallthrough."""
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/blog/_index.md": "+++\ntitle = \"Blog\"\n+++\n",
            "content/blog/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/blog/_global/banner.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BLOG_GLOBAL\"\n+++\n",
            # author-1 has _global but no _index.md (matches exampleSite blog/author-1 pattern)
            "content/blog/author-1/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/blog/author-1/_global/banner.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"AUTHOR_1_GLOBAL\"\n+++\n"
            ),
            "content/blog/author-1/article-1.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"ARTICLE_1\"\n+++\nBody\n",
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            article_html = (public / "blog" / "author-1" / "article-1" / "index.html").read_text(encoding="utf-8")
            self.assertIn("ARTICLE_1", article_html)
            self.assertIn("AUTHOR_1_GLOBAL", article_html)
            self.assertNotIn("BLOG_GLOBAL", article_html)

    def test_config_fragment_flat_override_and_hide(self):
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/cfg.md": (
                "+++\nfragment = \"config\"\nweight = 10\n"
                "[[config]]\n"
                "  type = \"meta\"\n"
                "  block = true\n"
                "  html = '<meta name=\"syna-cfg\" content=\"GLOBAL_CFG\">'\n"
                "+++\n"
            ),
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HOME\"\n+++\n",
            "content/p1/index.md": "+++\ntitle = \"P1\"\n+++\n",
            "content/p1/cfg.md": (
                "+++\nfragment = \"config\"\nweight = 10\n"
                "[[config]]\n"
                "  type = \"meta\"\n"
                "  block = true\n"
                "  html = '<meta name=\"syna-cfg\" content=\"LOCAL_CFG\">'\n"
                "+++\n"
            ),
            "content/p2/index.md": "+++\ntitle = \"P2\"\n+++\n",
            "content/p2/cfg.md": (
                "+++\nfragment = \"config\"\nhide = true\n+++\n"
            ),
            "content/p2/body.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"P2_BODY\"\n+++\n",
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            home_html = (public / "index.html").read_text(encoding="utf-8")
            p1_html = (public / "p1" / "index.html").read_text(encoding="utf-8")
            p2_html = (public / "p2" / "index.html").read_text(encoding="utf-8")

            self.assertIn('content="GLOBAL_CFG"', home_html)
            self.assertIn('content="LOCAL_CFG"', p1_html)
            self.assertNotIn('content="GLOBAL_CFG"', p1_html)
            self.assertIn("P2_BODY", p2_html)
            self.assertNotIn('content="GLOBAL_CFG"', p2_html)

    def test_config_directory_bundle_overrides_global_flat_config(self):
        """Local directory bundle cfg/index.md overrides _global/cfg.md."""
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/cfg.md": (
                "+++\nfragment = \"config\"\nweight = 10\n"
                "[[config]]\n"
                "  type = \"meta\"\n"
                "  block = true\n"
                "  html = '<meta name=\"syna-cfg\" content=\"GLOBAL_CFG\">'\n"
                "+++\n"
            ),
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/p1/index.md": "+++\ntitle = \"P1\"\n+++\n",
            "content/p1/cfg/index.md": (
                "+++\nfragment = \"config\"\nweight = 10\n"
                "[[config]]\n"
                "  type = \"meta\"\n"
                "  block = true\n"
                "  html = '<meta name=\"syna-cfg\" content=\"LOCAL_BUNDLE_CFG\">'\n"
                "+++\n"
            ),
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            p1_html = (public / "p1" / "index.html").read_text(encoding="utf-8")
            self.assertIn('content="LOCAL_BUNDLE_CFG"', p1_html)
            self.assertNotIn('content="GLOBAL_CFG"', p1_html)


class MultilingualArchitectureTests(unittest.TestCase):
    LANG_CONFIG = (
        "\n[languages]\n"
        "  [languages.en]\n"
        '    locale = "en-US"\n'
        "    weight = 1\n"
        "  [languages.de]\n"
        '    locale = "de-DE"\n'
        "    weight = 2\n"
    )

    def test_multilingual_root_and_section_fallback_and_nav(self):
        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"BRAND\"\n+++\n",
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index.de.md": "+++\ntitle = \"Start\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/index.de.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"EN_HERO\"\n+++\n",
            "content/_index/hero.de.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"DE_HERO\"\n+++\n",
            "content/_index/shared.md": "+++\nfragment = \"content\"\nweight = 30\ntitle = \"SHARED_HOME\"\n+++\n",
            "content/docs/_index.md": "+++\ntitle = \"Docs\"\n+++\n",
            "content/docs/_index.de.md": "+++\ntitle = \"Doku\"\n+++\n",
            "content/docs/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/docs/_index/index.de.md": "+++\nheadless = true\n+++\n",
            "content/docs/_index/main.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"EN_DOCS_MAIN\"\n+++\n",
            "content/docs/_index/main.de.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"DE_DOCS_MAIN\"\n+++\n",
            "content/docs/_index/shared_docs.md": "+++\nfragment = \"content\"\nweight = 40\ntitle = \"SHARED_DOCS\"\n+++\n",
        }

        with built_site(files, extra_config=self.LANG_CONFIG, minimal_assets=True) as (_, public, _):
            en_home = (public / "index.html").read_text(encoding="utf-8")
            de_home = (public / "de" / "index.html").read_text(encoding="utf-8")
            en_docs = (public / "docs" / "index.html").read_text(encoding="utf-8")
            de_docs = (public / "de" / "docs" / "index.html").read_text(encoding="utf-8")

            self.assertIn("EN_HERO", en_home)
            self.assertNotIn("DE_HERO", en_home)
            self.assertIn("SHARED_HOME", en_home)
            self.assertIn('href="/de/"', en_home)
            self.assertNotIn('href="/en"', en_home)
            en_home_dom = parse_html(en_home)
            en_home_brands = [a.attrs.get("href") for a in find_nodes(en_home_dom, tag="a", cls="navbar-brand")]
            en_home_btns = [a.attrs.get("href") for a in find_nodes(en_home_dom, tag="a", cls="btn-secondary")]
            self.assertEqual(en_home_brands, ["/"])
            self.assertEqual(en_home_btns, ["/de/"])

            self.assertIn("DE_HERO", de_home)
            self.assertNotIn("EN_HERO", de_home)
            self.assertIn("SHARED_HOME", de_home)
            self.assertIn('href="/"', de_home)
            self.assertNotIn('href="/de/" role="button"', de_home)
            de_home_dom = parse_html(de_home)
            de_home_brands = [a.attrs.get("href") for a in find_nodes(de_home_dom, tag="a", cls="navbar-brand")]
            de_home_btns = [a.attrs.get("href") for a in find_nodes(de_home_dom, tag="a", cls="btn-secondary")]
            self.assertEqual(de_home_brands, ["/de/"])
            self.assertEqual(de_home_btns, ["/"])
            self.assertIn('<html lang="de-DE">', de_home)

            self.assertIn("EN_DOCS_MAIN", en_docs)
            self.assertIn("SHARED_DOCS", en_docs)
            self.assertIn("DE_DOCS_MAIN", de_docs)
            self.assertIn("SHARED_DOCS", de_docs)

            en_docs_btns = [
                a.attrs.get("href") for a in find_nodes(parse_html(en_docs), tag="a", cls="btn-secondary")
            ]
            de_docs_btns = [
                a.attrs.get("href") for a in find_nodes(parse_html(de_docs), tag="a", cls="btn-secondary")
            ]
            self.assertEqual(en_docs_btns, ["/de/docs/"])
            self.assertEqual(de_docs_btns, ["/docs/"])

    def test_multilingual_leaf_bundle_untranslated_fragment_fallback(self):
        """Translated leaf bundles inherit untranslated fragments from the default-language bundle."""
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index.de.md": "+++\ntitle = \"Start\"\n+++\n",
            "content/about/index.md": "+++\ntitle = \"About\"\n+++\n",
            "content/about/index.de.md": "+++\ntitle = \"Ueber uns\"\n+++\n",
            "content/about/intro.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"EN_INTRO\"\n+++\n",
            "content/about/intro.de.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"DE_INTRO\"\n+++\n",
            "content/about/shared.md": "+++\nfragment = \"content\"\nweight = 20\ntitle = \"UNTRANSLATED_SHARED\"\n+++\n",
        }

        with built_site(files, extra_config=self.LANG_CONFIG, minimal_assets=True) as (_, public, _):
            en_about = (public / "about" / "index.html").read_text(encoding="utf-8")
            de_about = (public / "de" / "about" / "index.html").read_text(encoding="utf-8")

            self.assertIn("EN_INTRO", en_about)
            self.assertIn("UNTRANSLATED_SHARED", en_about)
            self.assertNotIn("DE_INTRO", en_about)

            self.assertIn("DE_INTRO", de_about)
            self.assertIn("UNTRANSLATED_SHARED", de_about)
            self.assertNotIn("EN_INTRO", de_about)

            for label, html_doc in (("about/index.html", en_about), ("de/about/index.html", de_about)):
                dom = parse_html(html_doc)
                section_ids = [s.id for s in find_nodes(dom, tag="section", cls="fragment")]
                self.assertEqual(section_ids, ["intro", "shared"], f"Unexpected section IDs in {label}")


class ResourceAndSubitemFallthroughTests(unittest.TestCase):
    def test_image_resource_fallthrough_priority_and_resize(self):
        files = {
            "static/images/static-only.png": PNG_1X1,
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/home.png": PNG_1X1,
            "content/_index/hero.md": (
                "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"HOME_BUNDLE_HERO\"\n"
                "[asset]\n  image = \"home.png\"\n+++\n"
            ),
            "content/sec/_index.md": "+++\ntitle = \"Sec\"\n+++\n",
            # Page 1: fragment bundle > page bundle > static/images fallback, plus image processing (.Fill)
            "content/sec/p1/index.md": "+++\ntitle = \"P1\"\n+++\n",
            "content/sec/p1/shared.png": PNG_1X1,
            "content/sec/p1/page-only.png": PNG_1X1,
            "content/sec/p1/from_page.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"FROM_PAGE\"\n"
                "[asset]\n  image = \"shared.png\"\n+++\n"
            ),
            "content/sec/p1/from_frag/index.md": (
                "+++\nfragment = \"content\"\nweight = 20\ntitle = \"FROM_FRAG\"\n"
                "[asset]\n  image = \"shared.png\"\n+++\n"
            ),
            "content/sec/p1/from_frag/shared.png": PNG_1X1,
            "content/sec/p1/from_static.md": (
                "+++\nfragment = \"content\"\nweight = 30\ntitle = \"FROM_STATIC\"\n"
                "[asset]\n  image = \"static-only.png\"\n+++\n"
            ),
            "content/sec/p1/member.md": (
                "+++\nfragment = \"member\"\nweight = 40\ntitle = \"TEAM\"\n+++\n"
            ),
            "content/sec/p1/member/alice.md": (
                "+++\nweight = 10\ntitle = \"Alice\"\n"
                "[asset]\n  image = \"page-only.png\"\n+++\n"
            ),
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            home_html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("/_index/home.png", home_html)
            p1_html = (public / "sec" / "p1" / "index.html").read_text(encoding="utf-8")
            dom1 = parse_html(p1_html)
            imgs1 = [img.attrs.get("src", "") for img in find_nodes(dom1, tag="img")]
            self.assertEqual(
                imgs1[:3],
                [
                    "/sec/p1/shared.png",
                    "/sec/p1/from_frag/shared.png",
                    "/images/static-only.png",
                ],
            )
            # member fragment applies 250x250 Fill resize on page resource
            self.assertRegex(imgs1[3], r"^/sec/p1/page-only_hu_.*\.png$")

    def test_subitem_image_fallthrough_on_headless_index_and_global_bundles(self):
        files = {
            "static/images/static-only.png": PNG_1X1,
            # Global headless bundle with subitem image
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/partners.md": (
                "+++\nfragment = \"items\"\nweight = 90\ntitle = \"GLOBAL_PARTNERS\"\n+++\n"
            ),
            "content/_global/partners/partner.png": PNG_1X1,
            "content/_global/partners/p1.md": (
                "+++\nweight = 10\ntitle = \"GlobalPartner\"\n"
                "[asset]\n  image = \"partner.png\"\n  text = \"GlobalPartner\"\n+++\n"
            ),
            # Home headless bundle with member (fragment, page, static) & items (SVG, static)
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/page-avatar.png": PNG_1X1,
            "content/_index/team.md": (
                "+++\nfragment = \"member\"\nweight = 10\ntitle = \"HOME_TEAM\"\n+++\n"
            ),
            "content/_index/team/alice.png": PNG_1X1,
            "content/_index/team/alice.md": (
                "+++\nweight = 10\ntitle = \"Alice\"\n"
                "[asset]\n  image = \"alice.png\"\n+++\n"
            ),
            "content/_index/team/bob.md": (
                "+++\nweight = 20\ntitle = \"Bob\"\n"
                "[asset]\n  image = \"page-avatar.png\"\n+++\n"
            ),
            "content/_index/team/carol.md": (
                "+++\nweight = 30\ntitle = \"Carol\"\n"
                "[asset]\n  image = \"static-only.png\"\n+++\n"
            ),
            "content/_index/clients.md": (
                "+++\nfragment = \"items\"\nweight = 20\ntitle = \"HOME_CLIENTS\"\n+++\n"
            ),
            "content/_index/clients/logo.svg": SVG_SAMPLE,
            "content/_index/clients/a.md": (
                "+++\nweight = 10\ntitle = \"ClientSVG\"\n"
                "[asset]\n  image = \"logo.svg\"\n  text = \"ClientSVG\"\n+++\n"
            ),
            "content/_index/clients/b.md": (
                "+++\nweight = 20\ntitle = \"ClientStatic\"\n"
                "[asset]\n  image = \"static-only.png\"\n  text = \"ClientStatic\"\n+++\n"
            ),
            # Section headless bundle with portfolio (page-level background & fragment-level asset)
            "content/sec/_index.md": "+++\ntitle = \"Sec\"\n+++\n",
            "content/sec/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/sec/_index/sec-bg.png": PNG_1X1,
            "content/sec/_index/portfolio.md": (
                "+++\nfragment = \"portfolio\"\nweight = 10\ntitle = \"SEC_PORTFOLIO\"\n+++\n"
            ),
            "content/sec/_index/portfolio/shot.png": PNG_1X1,
            "content/sec/_index/portfolio/proj1.md": (
                "+++\nweight = 10\ntitle = \"Proj1\"\n"
                "[background]\n  image = \"sec-bg.png\"\n  text = \"SecBg\"\n"
                "[asset]\n  image = \"shot.png\"\n  text = \"SecShot\"\n+++\n"
            ),
            # Regular leaf bundle hosting inherited _global subitem fragment
            "content/sec/leaf/index.md": "+++\ntitle = \"Leaf\"\n+++\n",
            "content/sec/leaf/body.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"LEAF_BODY\"\n+++\n"
            ),
            # Nested section headless bundle with single-member branch (member.html:103)
            "content/a/_index.md": "+++\ntitle = \"A\"\n+++\n",
            "content/a/b/_index.md": "+++\ntitle = \"B\"\n+++\n",
            "content/a/b/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/a/b/_index/team.md": (
                "+++\nfragment = \"member\"\nweight = 10\ntitle = \"NESTED_TEAM\"\n+++\n"
            ),
            "content/a/b/_index/team/nested.png": PNG_1X1,
            "content/a/b/_index/team/nested.md": (
                "+++\nweight = 10\ntitle = \"NestedSolo\"\n"
                "[asset]\n  image = \"nested.png\"\n+++\n"
            ),
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            def img_map(rel_html: str) -> dict[str, str]:
                dom = parse_html((public / rel_html).read_text(encoding="utf-8"))
                return {
                    img.attrs.get("alt", ""): img.attrs.get("src", "")
                    for img in find_nodes(dom, tag="img")
                }

            home_imgs = img_map("index.html")
            self.assertRegex(home_imgs.get("Alice", ""), r"^/_index/team/alice_hu_.*\.png$")
            self.assertRegex(home_imgs.get("Bob", ""), r"^/_index/page-avatar_hu_.*\.png$")
            self.assertEqual(home_imgs.get("Carol"), "/images/static-only.png")
            self.assertEqual(home_imgs.get("ClientSVG"), "/_index/clients/logo.svg")
            self.assertEqual(home_imgs.get("ClientStatic"), "/images/static-only.png")
            self.assertRegex(home_imgs.get("GlobalPartner", ""), r"^/_global/partners/partner_hu_.*\.png$")

            sec_imgs = img_map("sec/index.html")
            self.assertRegex(sec_imgs.get("SecBg", ""), r"^/sec/_index/sec-bg_hu_.*\.png$")
            self.assertRegex(sec_imgs.get("SecShot", ""), r"^/sec/_index/portfolio/shot_hu_.*\.png$")
            self.assertRegex(sec_imgs.get("GlobalPartner", ""), r"^/_global/partners/partner_hu_.*\.png$")

            leaf_imgs = img_map("sec/leaf/index.html")
            self.assertRegex(leaf_imgs.get("GlobalPartner", ""), r"^/_global/partners/partner_hu_.*\.png$")

            nested_imgs = img_map("a/b/index.html")
            self.assertRegex(nested_imgs.get("NestedSolo", ""), r"^/a/b/_index/team/nested_hu_.*\.png$")

    def test_subitems_discovery_weight_sorting_and_disabled_filtering(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/items.md": "+++\nfragment = \"items\"\nweight = 10\ntitle = \"FEATURES\"\n+++\n",
            "content/_index/items/second.md": (
                "+++\nweight = 20\ntitle = \"SECOND_ITEM\"\n+++\nSecond text\n"
            ),
            "content/_index/items/first.md": (
                "+++\nweight = 10\ntitle = \"FIRST_ITEM\"\n+++\nFirst text\n"
            ),
            "content/_index/items/hidden.md": (
                "+++\nweight = 5\ndisabled = true\ntitle = \"DISABLED_ITEM\"\n+++\nHidden text\n"
            ),
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            dom = parse_html(html)
            items_sec = dom.root.find_one(tag="section", elem_id="items")
            self.assertIsNotNone(items_sec)
            cols = items_sec.find_all(tag="div", cls="items-column")
            self.assertEqual([c.find_one(tag="h4").text().strip() for c in cols], ["FIRST_ITEM", "SECOND_ITEM"])
            self.assertNotIn("DISABLED_ITEM", html)


class SlotArchitectureTests(unittest.TestCase):
    def test_slot_injection_and_context_in_flat_host_fragment(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/body.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"HOST_BODY\"\n"
                "[sidebar]\n  title = \"SIDEBAR_TITLE\"\n+++\n"
                "## First Heading\n\nHost content\n\n## Second Heading\n\nMore text\n"
            ),
            "content/_index/injected_before.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "slot = \"body/before-content\"\n"
                "title = \"BEFORE_SLOT_TITLE\"\n+++\n"
            ),
            "content/_index/injected_after.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "slot = \"body/after-content\"\n"
                "title = \"AFTER_SLOT_TITLE\"\n+++\n"
            ),
            "content/_index/injected_disabled.md": (
                "+++\nfragment = \"content\"\nweight = 15\n"
                "slot = \"body/after-content\"\ndisabled = true\n"
                "title = \"DISABLED_SLOT_TITLE\"\n+++\n"
            ),
            "content/_index/injected_sidebar.md": (
                "+++\nfragment = \"buttons\"\nweight = 10\n"
                "slot = \"body/sidebar\"\n"
                "[[buttons]]\n  text = \"SIDEBAR_SLOT_BTN\"\n  url = \"#slot\"\n+++\n"
            ),
            "content/_index/sidebar_toc.md": (
                "+++\nfragment = \"toc\"\nweight = 20\n"
                "slot = \"body/sidebar\"\n+++\n"
            ),
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(html, "slot host page")
            dom = parse_html(html)

            body_node = dom.root.find_one(tag="body")
            self.assertIsNotNone(body_node)
            top_sections = [
                ch for ch in body_node.children
                if ch.tag == "section" and "fragment" in ch.classes
            ]
            self.assertEqual([s.id for s in top_sections], ["body"])

            host_section = top_sections[0]
            content_body = host_section.find_one(tag="div", cls="content-body")
            self.assertIsNotNone(content_body)
            body_slot_sections = content_body.find_all(tag="section", cls="fragment")
            self.assertEqual([s.id for s in body_slot_sections], ["injected_before", "injected_after"])

            before_section, after_section = body_slot_sections
            self.assertIn("BEFORE_SLOT_TITLE", before_section.text())
            self.assertIn("AFTER_SLOT_TITLE", after_section.text())
            for slot_sec in (before_section, after_section):
                self.assertEqual(slot_sec.find_all(tag="div", cls="container-fluid"), [])
                slot_container = slot_sec.find_one(tag="div", cls="container")
                self.assertIsNotNone(slot_container)
                self.assertIn("p-0", slot_container.classes)
            self.assertLess(html.index("BEFORE_SLOT_TITLE"), html.index("Host content"))
            self.assertLess(html.index("Host content"), html.index("AFTER_SLOT_TITLE"))
            self.assertNotIn("DISABLED_SLOT_TITLE", html)

            sidebar = host_section.find_one(tag="div", cls="content-sidebar")
            self.assertIsNotNone(sidebar)
            self.assertIn("SIDEBAR_TITLE", sidebar.text())
            slot_btns = [
                a for a in sidebar.find_all(tag="a")
                if a.attrs.get("href") == "/#slot" and "anchor" in a.classes and "SIDEBAR_SLOT_BTN" in a.text()
            ]
            self.assertEqual(len(slot_btns), 1)
            self.assertLess(sidebar.text().index("SIDEBAR_TITLE"), sidebar.text().index("SIDEBAR_SLOT_BTN"))

            # toc in content/sidebar slot receives .data.content_fragment automatically
            toc_sec = sidebar.find_one(tag="section", elem_id="sidebar_toc")
            self.assertIsNotNone(toc_sec)
            toc_nav = toc_sec.find_one(tag="nav", elem_id="TableOfContents")
            self.assertIsNotNone(toc_nav)
            toc_links = [a.attrs.get("href") for a in toc_nav.find_all(tag="a")]
            self.assertEqual(toc_links, ["#first-heading", "#second-heading"])

            self.assertEqual(html.count("BEFORE_SLOT_TITLE"), 1)
            self.assertEqual(html.count("AFTER_SLOT_TITLE"), 1)
            self.assertEqual(html.count("SIDEBAR_SLOT_BTN"), 1)

    def test_slot_with_host_directory_bundle(self):
        """Slots resolve host fragment name when the host is a directory bundle."""
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/body/index.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BUNDLE_HOST\"\n+++\n"
                "Bundle host body\n"
            ),
            "content/_index/injected.md": (
                "+++\nfragment = \"content\"\nweight = 10\n"
                "slot = \"body/before-content\"\n"
                "title = \"BUNDLE_SLOT_CHILD\"\n+++\n"
            ),
        }

        with built_site(files, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(html, "bundle slot host page")
            dom = parse_html(html)
            body_node = dom.root.find_one(tag="body")
            top_sections = [ch for ch in body_node.children if ch.tag == "section" and "fragment" in ch.classes]
            self.assertEqual([s.id for s in top_sections], ["body"])
            content_body = top_sections[0].find_one(tag="div", cls="content-body")
            self.assertIsNotNone(content_body)
            nested = content_body.find_one(tag="section", elem_id="injected")
            self.assertIsNotNone(nested)
            self.assertIn("BUNDLE_SLOT_CHILD", nested.text())
            self.assertEqual(nested.find_all(tag="div", cls="container-fluid"), [])
            self.assertIn("p-0", nested.find_one(tag="div", cls="container").classes)
            self.assertEqual(html.count("BUNDLE_SLOT_CHILD"), 1)

    def test_list_item_slots_and_nested_slot_depth_limit(self):
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/blog/_index.md": '+++\ntitle = "Blog"\n+++\n',
            "content/blog/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/blog/_index/list.md": (
                '+++\nfragment = "list"\nweight = 10\ncollapsible = false\n'
                'sort = "Title"\nsort_order = "asc"\n+++\n'
            ),
            "content/blog/_index/pre_item.md": (
                '+++\nfragment = "header"\nweight = 10\n'
                'slot = "list/before-item"\ntitle = "BEFORE_LIST_ITEM"\n+++\n'
            ),
            "content/blog/_index/post_item.md": (
                '+++\nfragment = "header"\nweight = 10\n'
                'slot = "list/after-item"\ntitle = "AFTER_LIST_ITEM"\n+++\n'
            ),
            "content/blog/p1.md": '+++\nfragment = "content"\ntitle = "Post One"\n+++\nBody 1\n',
            "content/blog/p2.md": '+++\nfragment = "content"\ntitle = "Post Two"\n+++\nBody 2\n',
            # Nested slot depth guard: host (0) -> level1 (1) -> level2 (2, blocked by lt $nested_level 2)
            "content/nest/index.md": '+++\ntitle = "Nest"\n+++\n',
            "content/nest/host.md": '+++\nfragment = "content"\nweight = 10\ntitle = "NEST_HOST"\n+++\nHost\n',
            "content/nest/level1.md": (
                '+++\nfragment = "content"\nweight = 10\n'
                'slot = "host/after-content"\ntitle = "NEST_L1"\n+++\nL1\n'
            ),
            "content/nest/level2.md": (
                '+++\nfragment = "content"\nweight = 10\n'
                'slot = "level1/after-content"\ntitle = "NEST_L2"\n+++\nL2\n'
            ),
            "content/nest/level3.md": (
                '+++\nfragment = "content"\nweight = 10\n'
                'slot = "level2/after-content"\ntitle = "NEST_L3_BLOCKED"\n+++\nL3\n'
            ),
        }
        with built_site(files, minimal_assets=True) as (_, public, _):
            blog_html = (public / "blog" / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(blog_html, "blog/index.html")
            self.assertEqual(blog_html.count("BEFORE_LIST_ITEM"), 2)
            self.assertEqual(blog_html.count("AFTER_LIST_ITEM"), 2)
            self.assertLess(blog_html.index("BEFORE_LIST_ITEM"), blog_html.index("Post One"))
            self.assertLess(blog_html.index("Post One"), blog_html.index("AFTER_LIST_ITEM"))

            nest_html = (public / "nest" / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(nest_html, "nest/index.html")
            self.assertIn("NEST_HOST", nest_html)
            self.assertIn("NEST_L1", nest_html)
            self.assertIn("NEST_L2", nest_html)
            self.assertNotIn("NEST_L3_BLOCKED", nest_html)


class ListAndIndexArchitectureTests(unittest.TestCase):
    _tmp: tempfile.TemporaryDirectory[str]
    public: Path

    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory(prefix="syna-arch-list-")
        cls.addClassCleanup(cls._tmp.cleanup)
        site = Path(cls._tmp.name)

        files = {
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/nav.md": "+++\nfragment = \"nav\"\nweight = 10\n[asset]\n  text = \"NAV_BRAND\"\n+++\n",
            "content/_global/404.md": "+++\nfragment = \"404\"\nweight = 20\ntitle = \"CUSTOM_404\"\n+++\n",
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 20\ntitle = \"HOME_ONLY_HERO\"\n+++\n",
            # Section without count -> uses Hugo pagination.pagerSize = 2
            "content/posts/_index.md": "+++\ntitle = \"Posts\"\n+++\n",
            "content/posts/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/posts/_index/list.md": (
                "+++\nfragment = \"list\"\nweight = 20\n"
                "collapsible = false\n"
                "sort = \"Title\"\nsort_order = \"asc\"\n+++\n"
            ),
            "content/posts/p1.md": (
                "+++\nfragment = \"content\"\ntitle = \"Post Alpha\"\nweight = 1\n"
                "tags = [\"go\"]\ncategories = [\"backend\"]\n+++\nSummary one\n"
            ),
            "content/posts/p2.md": (
                "+++\nfragment = \"content\"\ntitle = \"Post Beta\"\nweight = 2\n"
                "tags = [\"go\"]\n+++\nSummary two\n"
            ),
            "content/posts/p3.md": (
                "+++\nfragment = \"content\"\ntitle = \"Post Gamma\"\nweight = 3\n"
                "+++\nSummary three\n"
            ),
            "content/posts/hidden-bundle/index.md": "+++\nheadless = true\ntitle = \"HIDDEN_BUNDLE\"\n+++\n",
            # Second list with count=1 slice mode (no pagination) + collapsible
            "content/notes/_index.md": "+++\ntitle = \"Notes\"\n+++\n",
            "content/notes/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/notes/_index/list.md": (
                "+++\nfragment = \"list\"\nweight = 20\ncount = 1\ncollapsible = true\n+++\n"
            ),
            "content/notes/n1.md": (
                "+++\nfragment = \"content\"\ntitle = \"Note One\"\ndate = \"2025-01-01\"\n+++\nBody one\n"
            ),
            "content/notes/n2.md": (
                "+++\nfragment = \"content\"\ntitle = \"Note Two\"\ndate = \"2025-01-02\"\n+++\nBody two\n"
            ),
            "content/about/index.md": "+++\ntitle = \"ABOUT_SINGLE\"\n+++\n",
            "content/about/content.md": "+++\nfragment = \"content\"\nweight = 10\ntitle = \"ABOUT_SINGLE\"\n+++\nAbout body\n",
            "content/about/list.md": "+++\nfragment = \"list\"\nweight = 20\ncollapsible = true\nsummary = false\n+++\n",
            "hugo.toml": (
                f'baseURL = "https://example.test/"\n'
                f'title = "Syna Test"\n'
                f'theme = "{get_theme_root().name}"\n'
                f'locale = "en-us"\n'
                f'defaultContentLanguage = "en"\n'
                f'disableKinds = ["rss"]\n'
                f'[pagination]\n'
                f'  pagerSize = 2\n'
                f'[outputs]\n'
                f'  home = ["HTML", "JSON"]\n'
                f'[taxonomies]\n'
                f'  tag = "tags"\n'
                f'[params.custom]\n'
                f'  favicon = "favicon.ico"\n'
            ),
        }
        write_files(site, files)
        run_hugo(site)
        cls.public = site / "public"

    def test_list_pagination_sorting_summaries_and_headless_exclusion(self):
        posts_p1 = (self.public / "posts" / "index.html").read_text(encoding="utf-8")
        posts_p2 = (self.public / "posts" / "page" / "2" / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(posts_p1, "posts/index.html")
        assert_balanced_html(posts_p2, "posts/page/2/index.html")

        dom1 = parse_html(posts_p1)
        list1 = dom1.root.find_one(tag="section", elem_id="list")
        self.assertIsNotNone(list1)
        articles1 = list1.find_all(tag="article")
        self.assertEqual(len(articles1), 2)
        titles1 = [a.find_one(tag="h4").text().strip() for a in articles1]
        self.assertEqual(titles1, ["Post Alpha", "Post Beta"])
        self.assertIn("Summary one", articles1[0].text())
        self.assertIn("Summary two", articles1[1].text())
        self.assertNotIn("Post Gamma", posts_p1)
        self.assertNotIn("HIDDEN_BUNDLE", posts_p1)

        pag1 = list1.find_one(tag="ul", cls="pagination")
        self.assertIsNotNone(pag1)
        pag1_items = pag1.find_all(tag="li", cls="page-item")
        self.assertIn("disabled", pag1_items[0].classes)
        self.assertIn("Previous", pag1_items[0].text())
        pag1_links = [a.attrs.get("href") for a in pag1.find_all(tag="a")]
        self.assertIn("/posts/page/2/", pag1_links)
        self.assertIn("Next", pag1.text())
        self.assertIn("Last", pag1.text())

        dom2 = parse_html(posts_p2)
        list2 = dom2.root.find_one(tag="section", elem_id="list")
        self.assertIsNotNone(list2)
        articles2 = list2.find_all(tag="article")
        self.assertEqual(len(articles2), 1)
        self.assertEqual(articles2[0].find_one(tag="h4").text().strip(), "Post Gamma")
        self.assertIn("Summary three", articles2[0].text())
        self.assertNotIn("Post Alpha", posts_p2)
        self.assertNotIn("Post Beta", posts_p2)

        pag2 = list2.find_one(tag="ul", cls="pagination")
        self.assertIsNotNone(pag2)
        pag2_links = [a.attrs.get("href") for a in pag2.find_all(tag="a")]
        self.assertIn("/posts/", pag2_links)
        self.assertIn("First", pag2.text())
        self.assertIn("Previous", pag2.text())
        pag2_items = pag2.find_all(tag="li", cls="page-item")
        self.assertIn("disabled", pag2_items[-1].classes)
        self.assertIn("Next", pag2_items[-1].text())

    def test_list_count_slice_and_collapsible_dom_structure(self):
        notes_html = (self.public / "notes" / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(notes_html, "notes/index.html")
        self.assertFalse((self.public / "notes" / "page" / "2" / "index.html").exists())

        dom = parse_html(notes_html)
        list_sec = dom.root.find_one(tag="section", elem_id="list")
        self.assertIsNotNone(list_sec)
        articles = list_sec.find_all(tag="article")
        self.assertEqual(len(articles), 1, "count = 1 must render exactly one article")
        article = articles[0]
        self.assertEqual(article.id, "list-page-notes")
        self.assertIn("Note Two", article.find_one(tag="h4").text())
        self.assertNotIn("Note One", notes_html)

        title_row = article.find_one(tag="div", cls="article-title")
        self.assertIsNotNone(title_row)
        self.assertEqual(title_row.attrs.get("data-toggle"), "collapse")
        self.assertEqual(title_row.attrs.get("data-target"), "#list-page-notes .collapse")
        self.assertEqual(title_row.attrs.get("data-add-collapse"), "#list-page-notes .article-title")

        collapse_body = article.find_one(tag="div", cls="collapse")
        self.assertIsNotNone(collapse_body)
        self.assertIn("Body two", collapse_body.text())

    def test_single_page_404_and_taxonomy_term_layout_isolation(self):
        about_html = (self.public / "about" / "index.html").read_text(encoding="utf-8")
        html_404 = (self.public / "404.html").read_text(encoding="utf-8")
        tag_html = (self.public / "tags" / "go" / "index.html").read_text(encoding="utf-8")

        assert_balanced_html(about_html, "about/index.html")
        assert_balanced_html(html_404, "404.html")
        assert_balanced_html(tag_html, "tags/go/index.html")

        self.assertIn("ABOUT_SINGLE", about_html)
        self.assertIn("About body", about_html)
        self.assertIn("NAV_BRAND", about_html)
        self.assertNotIn("HOME_ONLY_HERO", about_html)

        self.assertIn("CUSTOM_404", html_404)
        self.assertIn("NAV_BRAND", html_404)
        self.assertNotIn("HOME_ONLY_HERO", html_404)

        self.assertIn("NAV_BRAND", tag_html)
        self.assertNotIn("HOME_ONLY_HERO", tag_html)

    def test_search_index_json_schema_and_headless_filtering(self):
        index_json = json.loads((self.public / "index.json").read_text(encoding="utf-8"))
        by_title = {
            entry["title"]: entry
            for entry in index_json
            if isinstance(entry, dict) and entry.get("title")
        }
        self.assertIn("Post Alpha", by_title)
        alpha = by_title["Post Alpha"]
        self.assertEqual(alpha["permalink"], "https://example.test/posts/p1/")
        self.assertIn("Summary one", alpha["contents"] or "")
        self.assertEqual(alpha["tags"], ["go"])
        self.assertEqual(alpha["categories"], ["backend"])
        self.assertNotIn("HIDDEN_BUNDLE", by_title)


if __name__ == "__main__":
    unittest.main(verbosity=2)
