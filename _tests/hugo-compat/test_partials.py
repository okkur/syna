#!/usr/bin/env python3
"""End-to-end tests for every Syna chrome, analytics, helper, and fragment partial."""

from __future__ import annotations

import json
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    PNG_1X1,
    REPO_ROOT,
    SVG_SAMPLE,
    base_config,
    built_site,
    find_nodes,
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

    def test_piwik_analytics_partial_enabled_and_disabled(self):
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/hero.md": "+++\nfragment = \"hero\"\nweight = 10\ntitle = \"PIWIK\"\n+++\n",
        }
        piwik_cfg = (
            "\n[params.analytics.piwik]\n"
            '  url = "https://analytics.example.test"\n'
            '  id = 7\n'
            '  domain = "*.example.test"\n'
            '  hash = "sha256-deadbeef"\n'
        )
        with built_site(files, extra_config=piwik_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("analytics.example.test", html)
            self.assertIn("piwik.js", html)
            self.assertIn("https://analytics.example.test/piwik.php?idsite=7", html)
            self.assertIn("setSiteId", html)
            self.assertIn("sha256-deadbeef", html)

        with built_site(files) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertNotIn("piwik.js", html)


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


class FragmentPartialsCoreTests(unittest.TestCase):
    def test_404_buttons_config_content_copyright_footer(self):
        cfg = (
            '\n[menu]\n'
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
        files = {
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
        }

        with built_site(files, extra_config=cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            html_404 = (public / "404.html").read_text(encoding="utf-8")

            self.assertIn('content="ENABLED"', html)
            self.assertIn("BTN_SECTION", html)
            self.assertIn("BTN_ONE", html)
            self.assertIn("BTN_TWO", html)
            self.assertIn("btn-primary", html)
            self.assertIn("btn-secondary", html)

            self.assertIn("LINKS_COL", html)
            self.assertIn("DocsMenu", html)
            self.assertIn("FOOTER_DESC", html)
            self.assertIn("fa-github", html)

            self.assertIn("ACME_CORP", html)
            self.assertIn("Privacy", html)
            self.assertIn("syna", html.lower())

            self.assertIn("NOT_FOUND_TITLE", html_404)
            self.assertIn("NOT_FOUND_SUB", html_404)
            self.assertIn("GO_HOME", html_404)

    def test_contact_editor_embed_faq_graph_header_hero(self):
        files = {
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

        with built_site(files) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")

            # header + hero
            self.assertIn("HDR_TITLE", html)
            self.assertIn("HERO_TITLE", html)
            self.assertIn("HERO_CTA", html)
            self.assertIn("hero-particles-js", html)
            self.assertIn("syna-hero", html)

            # contact
            self.assertIn("CONTACT_US", html)
            self.assertIn('action="/submit"', html)
            self.assertIn("SEND_NOW", html)
            self.assertIn('name="name"', html)
            self.assertIn('name="email"', html)
            self.assertIn('name="phone"', html)
            self.assertIn('name="message"', html)
            self.assertIn('value="test"', html)

            # editor + embed + faq + graph
            self.assertIn("window.editors", html)
            self.assertIn("syna-react", html)
            self.assertIn('data-portal', html)
            self.assertIn("EMBED_VIDEO", html)
            self.assertIn("embed-responsive-16by9", html)
            self.assertIn("https://example.test/video", html)
            self.assertIn("Question One?", html)
            self.assertIn("<strong>One</strong>", html)
            self.assertIn("METRICS_GRAPH", html)
            self.assertIn("chart-graph", html)
            self.assertIn("syna-graph", html)


class FragmentPartialsExtendedTests(unittest.TestCase):
    def test_item_items_list_member_nav_portfolio_pricing_react_search_stripe_table(self):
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
            "content/blog/entry.md": "+++\ntitle = \"Tiled Entry\"\n+++\n<!--more-->Tiled body\n",
        }

        with built_site(files, extra_config=cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            blog_html = (public / "blog" / "index.html").read_text(encoding="utf-8")

            # nav
            self.assertIn("SYNA_NAV", html)
            self.assertIn("FeaturesMenu", html)
            self.assertIn("RepoBtn", html)
            self.assertIn("search-query-nav", html)

            # item & items
            self.assertIn("ITEM_TITLE", html)
            self.assertIn("Item markdown body", html)
            self.assertIn("ITEMS_GRID", html)
            self.assertIn("COL_ONE", html)
            self.assertIn("fa-bolt", html)

            # member & portfolio & pricing
            self.assertIn("Bob Dev", html)
            self.assertIn("Lead", html)
            self.assertIn("Project Alpha", html)
            self.assertIn("has-modal", html)
            self.assertIn("Pro Plan", html)
            self.assertIn("$19", html)
            self.assertIn("Buy Pro", html)

            # react-portal & search & stripe & table
            self.assertIn("data-portal", html)
            self.assertIn("SEARCH_PAGE", html)
            self.assertIn("search-query-search", html)
            self.assertIn("CHECKOUT", html)
            self.assertIn("pk_test_123", html)
            self.assertIn("card-element", html)
            self.assertIn("DATA_TABLE", html)
            self.assertIn("Col A", html)
            self.assertIn("Cell 1", html)
            self.assertIn("RowBtn", html)

            # list tiled layout
            self.assertIn("Tiled Entry", blog_html)
            self.assertIn("card", blog_html)

        # Focused check: stripe forbids combining [user_input] with a single [[prices]]
        invalid_stripe_files = {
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
                    (REPO_ROOT / "layouts/partials/fragments/repositories_github.html")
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
                    (REPO_ROOT / "layouts/partials/fragments/repositories_github.html")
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

    @unittest.expectedFailure
    def test_toc_and_repositories_github_preserve_section_id(self):
        """Bug #4: repositories_github.html:25 and toc.html:61 emit id=\"\" due to Name vs id/Params."""
        with mock_github_server(mode="ok") as port:
            files = {
                "layouts/partials/fragments/repositories_github_local.html": (
                    (REPO_ROOT / "layouts/partials/fragments/repositories_github.html")
                    .read_text(encoding="utf-8")
                    .replace("https://api.github.com/users/%s/repos", f"http://127.0.0.1:{port}/users/%s/repos")
                ),
                "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
                "content/doc/index.md": "+++\ntitle = \"Doc\"\n+++\n",
                "content/doc/body.md": (
                    "+++\nfragment = \"content\"\nweight = 10\ntitle = \"BODY\"\n+++\n"
                    "## Heading One\n\nText\n"
                ),
                "content/doc/my_toc.md": (
                    "+++\nfragment = \"toc\"\nweight = 20\n"
                    "content = \"body.md\"\n+++\n"
                ),
                "content/doc/repos.md": (
                    "+++\nfragment = \"repositories_github_local\"\nweight = 30\n"
                    "user = \"okkur\"\ndisplay_forks = false\n+++\n"
                ),
            }
            extra_cfg = '\n[security.http]\n  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n'
            with built_site(files, extra_config=extra_cfg) as (_, public, _):
                html = (public / "doc" / "index.html").read_text(encoding="utf-8")
                dom = parse_html(html)
                sections = find_nodes(dom, tag="section", cls="fragment")
                section_ids = {s.id for s in sections}
                self.assertIn("my_toc", section_ids)
                self.assertIn("repos", section_ids)

    @unittest.expectedFailure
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


if __name__ == "__main__":
    unittest.main(verbosity=2)
