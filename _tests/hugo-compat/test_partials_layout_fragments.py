#!/usr/bin/env python3
"""Tests for Syna layout/navigation fragment partials: nav, hero, header, buttons, config, footer, copyright, 404."""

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
    parse_html,
    run_hugo,
    write_files,
)


class LayoutFragmentPartialsTests(unittest.TestCase):
    _tmp: tempfile.TemporaryDirectory[str]
    layout_public: Path

    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory(prefix="syna-partials-layout-")
        cls.addClassCleanup(cls._tmp.cleanup)
        site = Path(cls._tmp.name)

        cfg = (
            '\n[params]\n'
            '  name = "AcmeOrg"\n'
            '[menu]\n'
            '  [[menu.main]]\n'
            '    name = "FeaturesMenu"\n'
            '    url = "#items"\n'
            '    weight = 10\n'
            '  [[menu.main]]\n'
            '    name = "DocsParent"\n'
            '    identifier = "docs_parent"\n'
            '    weight = 20\n'
            '  [[menu.main]]\n'
            '    name = "GuideChild"\n'
            '    url = "/docs/guide/"\n'
            '    parent = "docs_parent"\n'
            '    weight = 10\n'
            '  [[menu.copyright_footer]]\n'
            '    name = "Privacy"\n'
            '    url = "/privacy/"\n'
            '    weight = 10\n'
            '  [[menu.copyright_footer]]\n'
            '    name = "TopAnchor"\n'
            '    url = "#top"\n'
            '    weight = 20\n'
            '  [[menu.footer]]\n'
            '    name = "DocsMenu"\n'
            '    url = "/docs/"\n'
            '    weight = 10\n'
            '  [[menu.footer]]\n'
            '    name = "FooterAnchor"\n'
            '    url = "#contact"\n'
            '    weight = 20\n'
            '  [[menu.footer_social]]\n'
            '    pre = "fab fa-github"\n'
            '    name = "GitHub"\n'
            '    url = "https://github.com/okkur/syna"\n'
            '    weight = 10\n'
        )
        files = {
            "hugo.toml": base_config(extra=cfg),
            "static/images/logo.svg": SVG_SAMPLE,
            "static/images/hero-bg.png": PNG_1X1,
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                '+++\nfragment = "404"\nweight = 10\n'
                'title = "NOT_FOUND_TITLE"\nsubtitle = "NOT_FOUND_SUB"\n'
                'redirect_text = "GO_HOME"\nredirect_url = "/"\n'
                '[asset]\n  image = "logo.svg"\n+++\n'
            ),
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/cfg.md": (
                '+++\nfragment = "config"\nweight = 1\n'
                '[[config]]\n  type = "meta"\n  block = true\n'
                '  html = \'<meta name="custom-meta" content="ENABLED">\'\n+++\n'
            ),
            "content/_index/nav.md": (
                '+++\nfragment = "nav"\nweight = 2\nsearch = true\nsticky = true\n'
                'background = "dark"\n'
                '[asset]\n  text = "SYNA_NAV"\n'
                '[[prepend]]\n  name = "PrepLink"\n  url = "/prep/"\n'
                '[[postpend]]\n  name = "PostLink"\n  url = "/post/"\n'
                '[repo_button]\n  text = "RepoBtn"\n  icon = "fab fa-github"\n  url = "https://github.com/okkur/syna"\n'
                '[[buttons]]\n  title = "GitLab"\n  url = "https://gitlab.example/syna"\n'
                '[[buttons]]\n  title = "EmptyText"\n  text = ""\n  icon = "fas fa-code"\n  url = "https://code.example"\n'
                '+++\n'
            ),
            "content/_index/header.md": (
                '+++\nfragment = "header"\nweight = 5\n'
                'title = "HDR_TITLE"\nsubtitle = "HDR_SUB"\ntitle_align = "left"\n+++\n'
            ),
            "content/_index/hero.md": (
                '+++\nfragment = "hero"\nweight = 10\n'
                'title = "HERO_TITLE"\nsubtitle = "HERO_SUB"\nparticles = true\n'
                'minHeight = "420px"\n'
                '[header]\n  image = "hero-bg.png"\n'
                '[asset]\n  image = "hero-bg.png"\n  width = "120px"\n  height = "80px"\n'
                '[[buttons]]\n  text = "HERO_CTA"\n  url = "#contact"\n  color = "primary"\n'
                '[[buttons]]\n  text = "HERO_ABOUT"\n  url = "/about"\n  color = "secondary"\n+++\n'
            ),
            "content/_index/hero/config.json": json.dumps({"particles": {"number": {"value": 42}}}),
            "content/_index/hero_text_only.md": (
                '+++\nfragment = "hero"\nweight = 12\n'
                'title = "TEXT_HERO_TITLE"\nsubtitle = "TEXT_HERO_SUB"\nparticles = false\n+++\n'
            ),
            "content/_index/buttons.md": (
                '+++\nfragment = "buttons"\nweight = 15\ntitle = "BTN_SECTION"\n'
                '[[buttons]]\n  text = "BTN_ONE"\n  url = "/go"\n  color = "primary"\n'
                '[[buttons]]\n  text = "BTN_TWO"\n  url = "#alt"\n  color = "secondary"\n  icon = "fas fa-rocket"\n'
                '[[buttons]]\n  url = "/icon-only"\n  icon = ""\n+++\n'
            ),
            "content/_index/footer.md": (
                '+++\nfragment = "footer"\nweight = 80\ntitle = "FooterBrand"\nmenu_title = "LINKS_COL"\n'
                'background = "primary"\n'
                '[asset]\n  image = "footer_logo.png"\n  text = "BrandAlt"\n  url = "/home"\n+++\nFOOTER_DESC\n'
            ),
            "content/_index/footer_logo.png": PNG_1X1,
            "content/_index/footer_text_asset.md": (
                '+++\nfragment = "footer"\nweight = 82\ntitle = "TextOnlyFooter"\n'
                '[asset]\n  text = "TextBrandLink"\n  url = "/brand"\n+++\n'
            ),
            "content/_index/copyright.md": (
                '+++\nfragment = "copyright"\nweight = 90\n'
                'copyright = "ACME_CORP"\nattribution = true\n+++\n'
            ),
            "content/_index/copyright_default.md": (
                '+++\nfragment = "copyright"\nweight = 95\nbackground = "dark"\n'
                'attribution = false\n+++\n'
            ),
            # Nested section + page for breadcrumb & hero title_page tests
            "content/docs/_index.md": '+++\ntitle = "Docs Section"\n+++\n',
            "content/docs/guide/index.md": '+++\ntitle = "Guide Page"\n+++\n',
            "content/docs/guide/nav_bc.md": (
                '+++\nfragment = "nav"\nweight = 1\n'
                '[asset]\n  text = "BC_NAV"\n'
                '[repo_button]\n  no_text = true\n  url = "https://github.com/okkur/syna"\n'
                '[breadcrumb]\n  display = true\n  level = 1\n  background = "secondary"\n+++\n'
            ),
            "content/docs/guide/hero_page.md": (
                '+++\nfragment = "hero"\nweight = 10\ntitle_page = true\nsubtitle = "PAGE_SUB"\n+++\n'
            ),
        }
        write_files(site, files)
        run_hugo(site)
        cls.layout_public = site / "public"

    def test_config_header_and_buttons_partials(self):
        html = (self.layout_public / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(html, "layout/index.html")
        dom = parse_html(html)

        # config fragment emits zero <section id="cfg"> and injects meta into <head>
        self.assertIsNone(dom.root.find_one(tag="section", elem_id="cfg"))
        custom_metas = find_nodes(dom, tag="meta", attrs={"name": "custom-meta"})
        self.assertEqual([m.attrs.get("content") for m in custom_metas], ["ENABLED"])

        # header fragment
        header = dom.root.find_one(tag="section", elem_id="header")
        self.assertIsNotNone(header)
        self.assertIn("text-left", header.find_one(tag="div", cls="title").classes)
        self.assertEqual(header.find_one(tag="h2").text().strip(), "HDR_TITLE")
        self.assertEqual(header.find_one(tag="div", cls="h5").text().strip(), "HDR_SUB")

        # buttons fragment: colors, #anchor, icon with mr-2 when text set, icon-only without mr-2 & default fa-check
        btn_sec = dom.root.find_one(tag="section", elem_id="buttons")
        self.assertIsNotNone(btn_sec)
        self.assertEqual(btn_sec.find_one(tag="h2").text().strip(), "BTN_SECTION")
        btn_links = btn_sec.find_all(tag="a", cls="btn")
        self.assertEqual(len(btn_links), 3)

        self.assertEqual(btn_links[0].attrs.get("href"), "/go")
        self.assertIn("btn-primary", btn_links[0].classes)
        self.assertNotIn("anchor", btn_links[0].classes)
        self.assertEqual(btn_links[0].text().strip(), "BTN_ONE")

        self.assertEqual(btn_links[1].attrs.get("href"), "/#alt")
        self.assertIn("btn-secondary", btn_links[1].classes)
        self.assertIn("anchor", btn_links[1].classes)
        icon2 = btn_links[1].find_one(tag="i")
        self.assertIsNotNone(icon2)
        self.assertIn("fa-rocket", icon2.classes)
        self.assertIn("mr-2", icon2.classes)

        self.assertEqual(btn_links[2].attrs.get("href"), "/icon-only")
        self.assertIn("btn-primary", btn_links[2].classes)
        icon3 = btn_links[2].find_one(tag="i")
        self.assertIsNotNone(icon3)
        self.assertIn("fa-check", icon3.classes)
        self.assertNotIn("mr-2", icon3.classes)

    def test_nav_partial_menus_dropdowns_buttons_sticky_and_breadcrumbs(self):
        home_html = (self.layout_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(home_html)
        nav = dom.root.find_one(tag="nav", elem_id="nav")
        self.assertIsNotNone(nav)
        self.assertIn("bg-dark", nav.classes)
        self.assertIn("navbar-dark", nav.classes)
        self.assertIn("position: sticky", nav.attrs.get("style", ""))
        self.assertIn("--header-height: 56px;", home_html)

        self.assertEqual(nav.find_one(tag="a", cls="navbar-brand").text().strip(), "SYNA_NAV")
        nav_hrefs = [a.attrs.get("href") for a in nav.find_all(tag="a", cls="nav-link")]
        self.assertIn("/prep/", nav_hrefs)
        self.assertIn("/#items", nav_hrefs)
        self.assertIn("/post/", nav_hrefs)

        # Hash menu link gets anchor class
        items_link = nav.find_one(tag="a", attrs={"href": "/#items"})
        self.assertIn("anchor", items_link.classes)

        # Dropdown menu with HasChildren
        dropdown_toggle = nav.find_one(tag="a", elem_id="navbarDropdown")
        self.assertIsNotNone(dropdown_toggle)
        self.assertEqual(dropdown_toggle.attrs.get("data-toggle"), "dropdown")
        self.assertEqual(dropdown_toggle.text().strip(), "DocsParent")
        dropdown_items = nav.find_all(tag="a", cls="dropdown-item")
        self.assertEqual([(a.text().strip(), a.attrs.get("href")) for a in dropdown_items], [("GuideChild", "/docs/guide/")])

        # Search input and FontAwesome v5 fas icon
        self.assertIsNotNone(nav.find_one(tag="input", elem_id="search-query-nav"))
        nav_search_icons = [i for i in nav.find_all(tag="i") if "fa-search" in i.classes]
        self.assertEqual(len(nav_search_icons), 1)
        self.assertIn("fas", nav_search_icons[0].classes)
        self.assertNotIn("fa", nav_search_icons[0].classes)

        # repo_button + [[buttons]] defaults (GitLab -> fab fa-gitlab + text "GitLab"; EmptyText -> no mr-2)
        repo_link = nav.find_one(tag="a", attrs={"href": "https://github.com/okkur/syna"})
        self.assertIsNotNone(repo_link)
        self.assertEqual(repo_link.text().strip(), "RepoBtn")
        self.assertIsNone(repo_link.attrs.get("target"))
        self.assertIsNone(repo_link.attrs.get("rel"))

        gitlab_btn = nav.find_one(tag="a", attrs={"href": "https://gitlab.example/syna"})
        self.assertIsNotNone(gitlab_btn)
        self.assertEqual(gitlab_btn.text().strip(), "GitLab")
        gitlab_icon = gitlab_btn.find_one(tag="i")
        self.assertIn("fa-gitlab", gitlab_icon.classes)
        self.assertIn("mr-2", gitlab_icon.classes)

        empty_txt_btn = nav.find_one(tag="a", attrs={"href": "https://code.example"})
        self.assertIsNotNone(empty_txt_btn)
        self.assertEqual(empty_txt_btn.text().strip(), "")
        empty_icon = empty_txt_btn.find_one(tag="i")
        self.assertIn("fa-code", empty_icon.classes)
        self.assertNotIn("mr-2", empty_icon.classes)

        # Breadcrumb & repo_button no_text on /docs/guide/
        guide_html = (self.layout_public / "docs" / "guide" / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(guide_html, "docs/guide/index.html")
        guide_dom = parse_html(guide_html)
        guide_nav = guide_dom.root.find_one(tag="nav", elem_id="nav_bc")
        self.assertIsNotNone(guide_nav)
        no_text_repo = guide_nav.find_one(tag="a", attrs={"href": "https://github.com/okkur/syna"})
        self.assertEqual(no_text_repo.text().strip(), "")
        self.assertNotIn("mr-2", no_text_repo.find_one(tag="i").classes)

        bc_nav = guide_dom.root.find_one(tag="nav", elem_id="nav_bc-breadcrumb")
        self.assertIsNotNone(bc_nav)
        self.assertIn("bg-secondary", bc_nav.classes)
        crumbs = bc_nav.find_all(tag="li", cls="breadcrumb-item")
        self.assertEqual(len(crumbs), 2)
        self.assertEqual(crumbs[0].find_one(tag="a").text().strip(), "Docs Section")
        self.assertEqual(crumbs[0].find_one(tag="a").attrs.get("href"), "https://example.test/docs/")
        self.assertEqual(crumbs[1].text().strip(), "Guide Page")
        self.assertIsNone(crumbs[1].find_one(tag="a"))

    def test_hero_partial_asset_text_only_title_page_and_particles(self):
        home_html = (self.layout_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(home_html)

        # Strict <header id="hero"> (never <section>)
        hero = dom.root.find_one(tag="header", elem_id="hero")
        self.assertIsNotNone(hero)
        self.assertIn("hero", hero.classes)
        jumbotron = hero.find_one(tag="div", cls="jumbotron")
        self.assertIsNotNone(jumbotron)
        self.assertIn("header-image", jumbotron.classes)
        self.assertIn("min-height: 420px;", jumbotron.attrs.get("style", ""))
        self.assertIn("background-image:url(/images/hero-bg.png)", jumbotron.attrs.get("style", ""))
        self.assertIsNotNone(hero.find_one(tag="div", elem_id="hero-particles-js"))

        hero_img = hero.find_one(tag="img", cls="hero-image")
        self.assertIsNotNone(hero_img)
        self.assertIn("width: 120px", hero_img.attrs.get("style", ""))
        self.assertIn("height: 80px", hero_img.attrs.get("style", ""))
        self.assertEqual(hero_img.attrs.get("alt"), "HERO_TITLE")
        self.assertEqual(hero.find_one(tag="h1", cls="hero-subtitle").text().strip(), "HERO_SUB")

        cta = hero.find_one(tag="a", attrs={"href": "/#contact"})
        about_btn = hero.find_one(tag="a", attrs={"href": "/about"})
        self.assertIsNotNone(cta)
        self.assertIn("anchor", cta.classes)
        self.assertIsNotNone(about_btn)
        self.assertNotIn("anchor", about_btn.classes)

        # Verify custom hero/config.json is embedded and parseable as JSON
        m = re.search(r'selector:\s*"hero-particles-js",\s*config:\s*JSON\.parse\((.*?)\)', home_html, re.S)
        self.assertIsNotNone(m, "Expected hero particles config JSON.parse call")
        parsed_cfg = json.loads(json.loads(m.group(1)))
        self.assertEqual(parsed_cfg, {"particles": {"number": {"value": 42}}})

        # Text-only hero (no [asset], no [header], particles=false)
        text_hero = dom.root.find_one(tag="header", elem_id="hero_text_only")
        self.assertIsNotNone(text_hero)
        self.assertNotIn('"class="jumbotron', home_html)
        self.assertIsNone(text_hero.find_one(tag="div", cls="particles-js"))
        self.assertEqual(text_hero.find_one(tag="h1", cls="hero-title").text().strip(), "TEXT_HERO_TITLE")
        self.assertEqual(text_hero.find_one(tag="div", cls="hero-subtitle").text().strip(), "TEXT_HERO_SUB")

        # Hero with title_page=true and particles=false on /docs/guide/ omits syna-hero.js
        guide_html = (self.layout_public / "docs" / "guide" / "index.html").read_text(encoding="utf-8")
        guide_dom = parse_html(guide_html)
        page_hero = guide_dom.root.find_one(tag="header", elem_id="hero_page")
        self.assertIsNotNone(page_hero)
        self.assertEqual(page_hero.find_one(tag="h1", cls="hero-page-title").text().strip(), "Guide Page")
        self.assertEqual(page_hero.find_one(tag="div", cls="hero-subtitle").text().strip(), "PAGE_SUB")
        guide_scripts = [s.attrs.get("src", "") for s in guide_dom.root.find_all(tag="script")]
        self.assertFalse(any("syna-hero" in src for src in guide_scripts))

    def test_hero_parallax_enabled_disabled_and_without_header(self):
        files = {
            "static/images/hero-bg.png": PNG_1X1,
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero_default.md": (
                "+++\nfragment = \"hero\"\nweight = 10\n"
                "title = \"HERO_DEFAULT\"\n"
                "[header]\n  image = \"hero-bg.png\"\n+++\n"
            ),
            "content/_index/hero_false.md": (
                "+++\nfragment = \"hero\"\nweight = 20\n"
                "title = \"HERO_FALSE\"\nparallax = false\n"
                "[header]\n  image = \"hero-bg.png\"\n+++\n"
            ),
            "content/_index/hero_parallax.md": (
                "+++\nfragment = \"hero\"\nweight = 30\n"
                "title = \"HERO_PARALLAX\"\nparallax = true\nminHeight = \"360px\"\n"
                "[header]\n  image = \"hero-bg.png\"\n+++\n"
            ),
            "content/_index/hero_no_header.md": (
                "+++\nfragment = \"hero\"\nweight = 40\n"
                "title = \"HERO_NO_HEADER\"\nparallax = true\n+++\n"
            ),
        }

        with built_site(files, args=["--environment", "development"]) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("ZgotmplZ", html)
            dom = parse_html(html)

            def hero_jumbotron(hero_id: str):
                headers = find_nodes(dom, tag="header", elem_id=hero_id)
                self.assertEqual(len(headers), 1, f"Missing header #{hero_id}")
                jumbotrons = [ch for ch in headers[0].children if "jumbotron" in ch.classes]
                self.assertEqual(len(jumbotrons), 1, f"Missing jumbotron in #{hero_id}")
                return jumbotrons[0]

            default_div = hero_jumbotron("hero_default")
            self.assertIn("header-image", default_div.classes)
            self.assertNotIn("parallax", default_div.classes)
            self.assertNotIn("background-attachment: fixed", default_div.attrs.get("style") or "")

            false_div = hero_jumbotron("hero_false")
            self.assertIn("header-image", false_div.classes)
            self.assertNotIn("parallax", false_div.classes)
            self.assertNotIn("background-attachment: fixed", false_div.attrs.get("style") or "")

            parallax_div = hero_jumbotron("hero_parallax")
            self.assertIn("header-image", parallax_div.classes)
            self.assertIn("parallax", parallax_div.classes)
            parallax_style = parallax_div.attrs.get("style") or ""
            self.assertIn("min-height: 360px;", parallax_style)
            self.assertIn("background-attachment: fixed;", parallax_style)
            self.assertIn("background-image:url(", parallax_style)

            no_header_div = hero_jumbotron("hero_no_header")
            self.assertNotIn("header-image", no_header_div.classes)
            self.assertNotIn("parallax", no_header_div.classes)
            self.assertNotIn("background-attachment: fixed", no_header_div.attrs.get("style") or "")

            css_text = (public / "style.css").read_text(encoding="utf-8")
            self.assertRegex(
                css_text,
                r"\.header-image\.parallax\s*\{[^}]*background-attachment:\s*fixed",
            )
            self.assertRegex(
                css_text,
                r"\.header-image\.parallax\s*\{[^}]*background-position:\s*center",
            )

    def test_footer_and_copyright_partials(self):
        html = (self.layout_public / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        # Footer with raster image (220x100 resize) and primary bg (social links get text-dark)
        footer = dom.root.find_one(tag="section", elem_id="footer")
        self.assertIsNotNone(footer)
        self.assertIn("FooterBrand", [h.text().strip() for h in footer.find_all(tag="h4")])
        self.assertIn("LINKS_COL", [h.text().strip() for h in footer.find_all(tag="h4")])
        self.assertIn("FOOTER_DESC", footer.text())
        footer_img = footer.find_one(tag="img")
        self.assertIsNotNone(footer_img)
        self.assertRegex(footer_img.attrs.get("src", ""), r"^/_index/footer_logo_hu_.*\.png$")
        self.assertEqual(footer_img.attrs.get("alt"), "BrandAlt")

        social_link = footer.find_one(tag="a", attrs={"href": "https://github.com/okkur/syna"})
        self.assertIsNotNone(social_link)
        self.assertIn("text-dark", social_link.classes)
        self.assertEqual(social_link.find_one(tag="span", cls="sr-only").text().strip(), "GitHub")
        self.assertIsNotNone(footer.find_one(tag="a", attrs={"href": "/docs/"}))
        self.assertIsNotNone(footer.find_one(tag="a", attrs={"href": "/#contact"}))

        # Footer with text-only [asset] fallback (no <img>)
        footer_text = dom.root.find_one(tag="section", elem_id="footer_text_asset")
        self.assertIsNotNone(footer_text)
        self.assertIsNone(footer_text.find_one(tag="img"))
        brand_link = footer_text.find_one(tag="a", attrs={"href": "/brand"})
        self.assertIsNotNone(brand_link)
        self.assertEqual(brand_link.text().strip(), "TextBrandLink")

        # Copyright custom notice + attribution=true
        cp = dom.root.find_one(tag="footer", elem_id="copyright")
        self.assertIsNotNone(cp)
        self.assertIn("ACME_CORP", cp.find_one(tag="div", cls="copyright-notice").text())
        self.assertIn("Website based on", cp.text())
        syna_links = cp.find_all(tag="a", attrs={"href": "https://syna.okkur.org"})
        self.assertEqual([a.text().strip() for a in syna_links], ["Syna"])
        self.assertIsNotNone(cp.find_one(tag="a", attrs={"href": "/privacy/"}))
        top_tags = re.findall(r'<a [^>]*href="[^"]*#top"[^>]*>', html)
        self.assertGreaterEqual(len(top_tags), 1)
        for top_tag in top_tags:
            self.assertEqual(len(re.findall(r'\sclass=', top_tag)), 1, top_tag)
        top_link = cp.find_one(tag="a", cls="anchor")
        self.assertIsNotNone(top_link)
        for cls in ("nav-link", "py-0", "anchor"):
            self.assertIn(cls, top_link.classes)

        # Copyright default legal + attribution=false + dark bg text-white
        cp_default = dom.root.find_one(tag="footer", elem_id="copyright_default")
        self.assertIsNotNone(cp_default)
        self.assertIn("bg-dark", cp_default.classes)
        self.assertIsNotNone(cp_default.find_one(tag="div", cls="text-white"))
        self.assertIn("© Copyright", cp_default.find_one(tag="div", cls="copyright-legal").text())
        self.assertIn("AcmeOrg", cp_default.find_one(tag="div", cls="copyright-by").text())
        self.assertEqual(cp_default.find_all(tag="a", attrs={"href": "https://syna.okkur.org"}), [])

    def test_404_light_dark_contrast_and_default_fallbacks(self):
        html_404 = (self.layout_public / "404.html").read_text(encoding="utf-8")
        assert_balanced_html(html_404, "layout/404.html")
        dom_404 = parse_html(html_404)
        sec = dom_404.root.find_one(tag="section", elem_id="404")
        self.assertIsNotNone(sec)
        jumbo = sec.find_one(tag="div", cls="jumbotron")
        self.assertIn("bg-light", jumbo.classes)
        self.assertEqual(jumbo.find_one(tag="img").attrs.get("src"), "/images/logo.svg")
        self.assertEqual(jumbo.find_one(tag="h1").text().strip(), "NOT_FOUND_TITLE")
        self.assertEqual(jumbo.find_one(tag="h2", cls="h3").text().strip(), "NOT_FOUND_SUB")
        self.assertEqual(jumbo.find_one(tag="p", cls="h5").text().strip(), "GO_HOME")
        # Heading outline: h1 -> h2 only (no skipped levels)
        self.assertIsNone(jumbo.find_one(tag="h3"))
        self.assertIsNone(jumbo.find_one(tag="h5"))
        btn = jumbo.find_one(tag="a", cls="btn")
        self.assertEqual(btn.attrs.get("href"), "/")
        self.assertEqual(btn.text().strip(), "Main page")
        for tag in ("h1", "h2", "p"):
            heading = jumbo.find_one(tag=tag)
            self.assertIn("text-body", heading.classes)
            self.assertNotIn("text-white", heading.classes)

        # Dark background + default logo.svg + default i18n texts + explicit height/width attribute spacing
        dark_files = {
            "static/images/logo.svg": SVG_SAMPLE,
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                '+++\nfragment = "404"\nweight = 10\nbackground = "dark"\n'
                '[asset]\n  image = "logo.svg"\n  height = "120"\n  width = "240"\n+++\n'
            ),
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
        }
        with built_site(dark_files, minimal_assets=True) as (_, public, _):
            dark_html = (public / "404.html").read_text(encoding="utf-8")
            self.assertNotIn("</img>", dark_html)
            self.assertIn('alt="Syna Test" height="120" width="240">', dark_html)
            self.assertNotIn('"height="', dark_html)
            self.assertNotIn('"width="', dark_html)
            dark_dom = parse_html(dark_html)
            dark_jumbo = dark_dom.root.find_one(tag="section", elem_id="404").find_one(tag="div", cls="jumbotron")
            self.assertIn("bg-dark", dark_jumbo.classes)
            self.assertEqual(dark_jumbo.find_one(tag="h1").text().strip(), "Page not found")
            for tag in ("h1", "h2", "p"):
                heading = dark_jumbo.find_one(tag=tag)
                self.assertIn("text-white", heading.classes)
                self.assertNotIn("text-body", heading.classes)

    def test_404_image_dimensions_are_valid_html(self):
        files = {
            "static/images/logo.svg": SVG_SAMPLE,
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                '+++\nfragment = "404"\nweight = 10\n'
                '[asset]\n  image = "logo.svg"\n  width = "500px"\n  height = "50%"\n+++\n'
            ),
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
        }
        with built_site(files, minimal_assets=True) as (_, public, _):
            html_404 = (public / "404.html").read_text(encoding="utf-8")
            img_tag = html_404.split("<img", 1)[1].split(">", 1)[0]
            self.assertIn('width="500"', img_tag)
            self.assertNotIn("500px", img_tag)
            self.assertNotIn('height="50%"', img_tag)
            self.assertIn('style="height: 50%;"', img_tag)

    def test_nav_scroll_to_top_svg_independent_of_fontawesome(self):
        files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/nav.md": '+++\nfragment = "nav"\nweight = 1\n[asset]\n  text = "BRAND"\n+++\n',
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
                    self.assertEqual(len([ch for ch in svg.children if ch.tag == "path"]), 1)

                    sr_only = [ch for ch in scroll.children if ch.tag == "span" and "sr-only" in ch.classes]
                    self.assertEqual(len(sr_only), 1)
                    self.assertEqual(sr_only[0].text().strip(), "Back to top")

    def test_link_target_attribute_across_fragments(self):
        cfg = (
            '\n[menu]\n'
            '  [[menu.main]]\n    name = "DefaultMain"\n    url = "/default-main"\n    weight = 10\n'
            '  [[menu.main]]\n    name = "BlankMain"\n    url = "https://external.example/main-blank"\n    weight = 20\n'
            '    [menu.main.params]\n      target = "_blank"\n'
            '  [[menu.main]]\n    name = "ParentMenu"\n    identifier = "parent_menu"\n    weight = 30\n'
            '  [[menu.main]]\n    name = "ChildBlank"\n    url = "https://external.example/child-blank"\n    parent = "parent_menu"\n    weight = 10\n'
            '    [menu.main.params]\n      target = "_blank"\n'
            '  [[menu.footer]]\n    name = "FooterBlank"\n    url = "https://external.example/footer-link"\n    weight = 10\n'
            '    [menu.footer.params]\n      target = "_blank"\n'
            '  [[menu.footer_social]]\n    name = "SocialBlank"\n    url = "https://external.example/social"\n    pre = "fab fa-github"\n    weight = 10\n'
            '    [menu.footer_social.params]\n      target = "_blank"\n'
            '  [[menu.copyright_footer]]\n    name = "CopyrightBlank"\n    url = "https://external.example/legal"\n    weight = 10\n'
            '    [menu.copyright_footer.params]\n      target = "_blank"\n'
        )
        files = {
            "static/images/sample.png": PNG_1X1,
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/nav.md": (
                '+++\nfragment = "nav"\nweight = 1\n[asset]\n  text = "NAV_BRAND"\n'
                '[[prepend]]\n  name = "PrepDefault"\n  url = "/prep-default"\n'
                '[[prepend]]\n  name = "PrepBlank"\n  url = "https://external.example/prep"\n  target = "_blank"\n'
                '[[postpend]]\n  name = "PostSelf"\n  url = "/post-self"\n  target = "_self"\n'
                '[repo_button]\n  text = "RepoBlank"\n  url = "https://external.example/repo"\n  target = "_blank"\n'
                '[[buttons]]\n  title = "GitLab"\n  text = "NavBtnBlank"\n  url = "https://external.example/nav-btn-blank"\n  target = "_blank"\n'
                '[[buttons]]\n  title = "Bitbucket"\n  text = "NavBtnDefault"\n  url = "/nav-btn-default"\n+++\n'
            ),
            "content/_index/buttons.md": (
                '+++\nfragment = "buttons"\nweight = 10\n'
                '[[buttons]]\n  text = "BtnsFragDefault"\n  url = "/btns-default"\n'
                '[[buttons]]\n  text = "BtnsFragBlank"\n  url = "https://external.example/btns-blank"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/hero.md": (
                '+++\nfragment = "hero"\nweight = 20\ntitle = "HERO"\n'
                '[[buttons]]\n  text = "HeroDefault"\n  url = "/hero-default"\n'
                '[[buttons]]\n  text = "HeroBlank"\n  url = "https://external.example/hero-blank"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/item_buttons.md": (
                '+++\nfragment = "item"\nweight = 30\nalign = "left"\ntitle = "ITEM_NO_ASSET"\n'
                '[[buttons]]\n  text = "ItemNoAssetDefault"\n  url = "/item-default"\n'
                '[[buttons]]\n  text = "ItemNoAssetBlank"\n  url = "https://external.example/item-blank"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/item_asset.md": (
                '+++\nfragment = "item"\nweight = 35\nalign = "left"\ntitle = "ITEM_WITH_ASSET"\n'
                '[asset]\n  image = "sample.png"\n  text = "ItemAssetImg"\n  url = "https://external.example/item-asset"\n  target = "_blank"\n'
                '[[buttons]]\n  text = "ItemWithAssetBlank"\n  url = "https://external.example/item-with-asset-btn"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/items.md": '+++\nfragment = "items"\nweight = 40\ntitle = "ITEMS"\n+++\n',
            "content/_index/items/c1.md": (
                '+++\nweight = 10\ntitle = "ItemColBlank"\n'
                '[asset]\n  icon = "fas fa-star"\n  url = "https://external.example/items-c1"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/table.md": (
                '+++\nfragment = "table"\nweight = 50\ntitle = "TABLE"\n'
                '[header]\n  [[header.values]]\n    text = "A"\n  [[header.values]]\n    text = "B"\n  [[header.values]]\n    text = "C"\n'
                '[[rows]]\n'
                '  [[rows.values]]\n    button = "TableBtnDefault"\n    url = "/tbl-default"\n'
                '  [[rows.values]]\n    button = "TableBtnBlank"\n    url = "https://external.example/tbl-btn"\n    target = "_blank"\n'
                '  [[rows.values]]\n    icon = "fas fa-link"\n    url = "https://external.example/tbl-icon"\n    target = "_blank"\n+++\n'
            ),
            "content/_index/pricing.md": '+++\nfragment = "pricing"\nweight = 60\ntitle = "PRICING"\n+++\n',
            "content/_index/pricing/default_plan.md": (
                '+++\nweight = 10\ntitle = "Default Plan"\nprice = "$9"\n'
                'button_text = "PricingDefault"\nbutton_url = "/pricing-default"\n'
                '[[features]]\n  text = "Base"\n  icon = "fas fa-check"\n+++\n'
            ),
            "content/_index/pricing/blank_plan.md": (
                '+++\nweight = 20\ntitle = "Blank Plan"\nprice = "$19"\n'
                'button_text = "PricingBlank"\nbutton_url = "https://external.example/pricing-blank"\nbutton_target = "_blank"\n'
                '[[features]]\n  text = "Pro"\n  icon = "fas fa-check"\n+++\n'
            ),
            "content/_index/member_multi.md": '+++\nfragment = "member"\nweight = 70\ntitle = "TEAM_MULTI"\n+++\n',
            "content/_index/member_multi/alice.md": (
                '+++\nweight = 10\ntitle = "Alice"\n'
                '[[icons]]\n  icon = "fab fa-github"\n  text = "AliceIcon"\n  url = "https://external.example/alice"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/member_multi/bob.md": (
                '+++\nweight = 20\ntitle = "Bob"\n'
                '[[icons]]\n  icon = "fab fa-twitter"\n  text = "BobIcon"\n  url = "https://external.example/bob"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/member_single.md": '+++\nfragment = "member"\nweight = 75\ntitle = "TEAM_SINGLE"\n+++\n',
            "content/_index/member_single/solo.md": (
                '+++\nweight = 10\ntitle = "Solo"\n'
                '[[icons]]\n  icon = "fab fa-linkedin"\n  text = "SoloIcon"\n  url = "https://external.example/solo"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/portfolio.md": '+++\nfragment = "portfolio"\nweight = 80\ntitle = "PORTFOLIO"\n+++\n',
            "content/_index/portfolio/proj.md": (
                '+++\nweight = 10\ntitle = "PortfolioProj"\n'
                'item_url = "https://external.example/portfolio-proj"\nitem_target = "_blank"\n'
                '[asset]\n  image = "sample.png"\n+++\n'
            ),
            "content/_index/footer.md": (
                '+++\nfragment = "footer"\nweight = 90\n'
                '[asset]\n  text = "FooterAssetBlank"\n  url = "https://external.example/footer-asset"\n  target = "_blank"\n+++\n'
            ),
            "content/_index/copyright.md": '+++\nfragment = "copyright"\nweight = 100\n+++\n',
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/404.md": (
                '+++\nfragment = "404"\nweight = 10\n'
                'redirect_url = "https://external.example/home"\n'
                'button_target = "_blank"\nbutton_text = "NotFoundBlank"\n'
                '[asset]\n  image = "sample.png"\n+++\n'
            ),
        }

        with built_site(files, extra_config=cfg, minimal_assets=True) as (_, public, _):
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

            assert_unset(by_href("/prep-default"))
            assert_blank(by_href("https://external.example/prep"))
            post_self = by_href("/post-self")
            self.assertEqual(len(post_self), 1)
            self.assertEqual(post_self[0].attrs.get("target"), "_self")
            self.assertIsNone(post_self[0].attrs.get("rel"))

            assert_unset(by_href("/default-main"))
            assert_blank(by_href("https://external.example/main-blank"))
            assert_blank(by_href("https://external.example/child-blank"))
            assert_unset([a for a in anchors if a.attrs.get("data-toggle") == "dropdown"])

            assert_blank(by_href("https://external.example/repo"))
            assert_blank(by_href("https://external.example/nav-btn-blank"))
            assert_unset(by_href("/nav-btn-default"))

            assert_unset(by_href("/btns-default"))
            assert_blank(by_href("https://external.example/btns-blank"))
            assert_unset(by_href("/hero-default"))
            assert_blank(by_href("https://external.example/hero-blank"))

            assert_unset(by_href("/item-default"), expected_count=2)
            assert_blank(by_href("https://external.example/item-blank"), expected_count=2)
            assert_blank(by_href("https://external.example/item-asset"))
            assert_blank(by_href("https://external.example/item-with-asset-btn"))

            assert_blank(by_href("https://external.example/items-c1"), expected_count=2)

            assert_unset(by_href("/tbl-default"))
            assert_blank(by_href("https://external.example/tbl-btn"))
            assert_blank(by_href("https://external.example/tbl-icon"))

            assert_unset(by_href("/pricing-default"))
            assert_blank(by_href("https://external.example/pricing-blank"))

            assert_blank(by_href("https://external.example/alice"))
            assert_blank(by_href("https://external.example/bob"))
            assert_blank(by_href("https://external.example/solo"))

            assert_blank(by_href("https://external.example/portfolio-proj"))

            assert_blank(by_href("https://external.example/footer-asset"))
            assert_blank(by_href("https://external.example/footer-link"))
            assert_blank(by_href("https://external.example/social"))
            assert_blank(by_href("https://external.example/legal"))

            nf_links = find_nodes(not_found_dom, tag="a", attrs={"href": "https://external.example/home"})
            assert_blank(nf_links)


if __name__ == "__main__":
    unittest.main(verbosity=2)
