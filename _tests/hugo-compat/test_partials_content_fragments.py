#!/usr/bin/env python3
"""Tests for Syna content & collection fragment partials: content, toc, list, item, items, member, portfolio, pricing, faq, table."""

from __future__ import annotations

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


class ContentFragmentPartialsTests(unittest.TestCase):
    _tmp: tempfile.TemporaryDirectory[str]
    pub: Path

    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory(prefix="syna-partials-content-")
        cls.addClassCleanup(cls._tmp.cleanup)
        site = Path(cls._tmp.name)

        cfg = '\n[markup.goldmark.renderer]\n  unsafe = true\n'
        files = {
            "hugo.toml": base_config(extra=cfg),
            "static/images/sample.png": PNG_1X1,
            "static/images/logo.svg": SVG_SAMPLE,
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/content_right.md": (
                '+++\nfragment = "content"\nweight = 5\n'
                'title = "CONTENT_TITLE"\nsubtitle = "IMG_ALT_SUB"\n'
                '[asset]\n  image = "sample.png"\n'
                '[sidebar]\n  title = "RIGHT_SIDE"\n  align = "right"\n  sticky = true\n  content = "Sidebar **md**"\n'
                '+++\n> Quoted body\n'
            ),
            "content/_index/item_left.md": (
                '+++\nfragment = "item"\nweight = 10\nalign = "left"\n'
                'title = "ITEM_LEFT"\nsubtitle = "ITEM_SUB"\npre = "Pre *text*"\npost = "Post *text*"\n'
                '[asset]\n  image = "sample.png"\n'
                '[[buttons]]\n  text = "ItemCTA"\n  url = "#go"\n'
                '[header]\n  [[header.values]]\n    text = "H1"\n'
                '[[rows]]\n  [[rows.values]]\n    text = "EmbeddedCell"\n'
                '+++\nItem markdown body\n'
            ),
            "content/_index/item_right_icon.md": (
                '+++\nfragment = "item"\nweight = 12\nalign = "right"\nbackground = "primary"\n'
                'title = "ITEM_RIGHT"\n'
                '[asset]\n  icon = "fas fa-cog"\n  text = "GearIcon"\n+++\nRight body\n'
            ),
            "content/_index/item_center.md": (
                '+++\nfragment = "item"\nweight = 14\nalign = "center"\ntitle = "ITEM_CENTER"\n+++\nCenter body\n'
            ),
            "content/_index/items.md": '+++\nfragment = "items"\nweight = 20\ntitle = "ITEMS_GRID"\nbackground = "primary"\n+++\n',
            "content/_index/items/c1.md": (
                '+++\nweight = 10\ntitle = "COL_ICON"\n'
                '[asset]\n  icon = "fas fa-bolt"\n  url = "/fast"\n+++\nFast\n'
            ),
            "content/_index/items/c2.md": (
                '+++\nweight = 20\ntitle = "COL_RASTER"\n'
                '[asset]\n  image = "item_pic.png"\n  text = "ItemPic"\n+++\nPic\n'
            ),
            "content/_index/items/item_pic.png": PNG_1X1,
            "content/_index/member_multi.md": '+++\nfragment = "member"\nweight = 30\ntitle = "TEAM_MULTI"\nbackground = "dark"\n+++\n',
            "content/_index/member_multi/alice.md": (
                '+++\nweight = 10\ntitle = "Alice Dev"\nposition = "CTO"\n'
                'reports_to = "Board"\nlives_in = "Berlin"\nscope = ["Arch", "Ops"]\n'
                '[asset]\n  image = "sample.png"\n'
                '[[icons]]\n  icon = "fab fa-github"\n  text = "GH"\n  url = "https://example.test/alice"\n+++\nAlice bio\n'
            ),
            "content/_index/member_multi/bob.md": (
                '+++\nweight = 20\ntitle = "Bob Dev"\nposition = "Lead"\n+++\nBob bio\n'
            ),
            "content/_index/member_single.md": '+++\nfragment = "member"\nweight = 32\ntitle = "TEAM_SINGLE"\n+++\n',
            "content/_index/member_single/solo.md": (
                '+++\nweight = 10\ntitle = "Solo Founder"\nposition = "CEO"\ncompany = "AcmeInc"\n'
                'reports_to = "Users"\nlives_in = "Munich"\nscope = ["Product"]\n'
                '[[icons]]\n  icon = "fab fa-twitter"\n  text = "TW"\n  url = "https://example.test/solo"\n'
                '[[icons]]\n  icon = "fab fa-github"\n  url = "https://github.com/solo"\n+++\nSolo bio\n'
            ),
            "content/_index/portfolio.md": '+++\nfragment = "portfolio"\nweight = 40\ntitle = "PORTFOLIO"\nheight = "260px"\n+++\n',
            "content/_index/portfolio/proj2.md": (
                '+++\nweight = 20\ntitle = "Project Beta"\nsubtitle = "IconWork"\n'
                '[background]\n  image = "sample.png"\n  text = "BgImg"\n'
                '[asset]\n  icon = "fab fa-github"\n  text = "IconAlt"\n'
                '[[labels]]\n  title = "OSS"\n  icon = "fas fa-tag"\n+++\nBeta study\n'
            ),
            "content/_index/portfolio/proj1.md": (
                '+++\nweight = 10\ntitle = "Project Alpha"\nsubtitle = "Work"\n'
                '[asset]\n  image = "sample.png"\n+++\nCase study\n'
            ),
            "content/_index/pricing.md": '+++\nfragment = "pricing"\nweight = 50\ntitle = "PRICING"\n+++\nPricing intro text\n',
            "content/_index/pricing/b_pro.md": (
                '+++\nweight = 20\ntitle = "Pro Plan"\nsubtitle = "Best"\nprice = "$19"\nprice_text = "$19/mo"\n'
                'highlight = true\nheader_bg = "dark"\nheader_text_color = "warning"\nbg = "white"\n'
                'button_text = "Buy Pro"\n'
                '[[features]]\n  text = "Unlimited"\n  icon = "fas fa-check"\n+++\n'
            ),
            "content/_index/pricing/a_starter.md": (
                '+++\nweight = 10\ntitle = "Starter Plan"\nprice = "$5"\n'
                'button_text = "Go Starter"\nbutton_url = "/signup"\n'
                '[[features]]\n  text = "Basic"\n  icon = "fas fa-check"\n+++\n'
            ),
            "content/_index/faq.md": '+++\nfragment = "faq"\nweight = 60\ntitle = "FAQ_BLOCK"\n+++\n',
            "content/_index/faq/q1.md": '+++\nweight = 10\ntitle = "Question One?"\n+++\nAnswer **One**\n',
            "content/_index/faq/q2.md": '+++\nweight = 20\ntitle = "Question Two?"\n+++\nAnswer Two\n',
            "content/_index/table.md": (
                '+++\nfragment = "table"\nweight = 70\ntitle = "DATA_TABLE"\n'
                '[header]\n'
                '  [[header.values]]\n    text = "Col A"\n    align = "left"\n'
                '  [[header.values]]\n    text = "Col B"\n    align = "center"\n    hide_on_mobile = true\n'
                '  [[header.values]]\n    text = "Col C"\n    align = "right"\n'
                '[[rows]]\n'
                '  [[rows.values]]\n    header = "RowHead"\n'
                '  [[rows.values]]\n    button = "RowBtn"\n    url = "#row"\n    color = "success"\n    align = "center"\n'
                '  [[rows.values]]\n    icon = "fas fa-star"\n    url = "https://example.test/star"\n    align = "right"\n'
                '+++\n'
            ),
            "content/_index/table_empty.md": '+++\nfragment = "table"\nweight = 72\ntitle = "EMPTY_TABLE"\n+++\n',
            # Blog section for list fragment options
            "content/blog/_index.md": '+++\ntitle = "Blog"\n+++\n',
            "content/blog/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/blog/_index/list_tiled.md": (
                '+++\nfragment = "list"\nweight = 10\ntiled = true\n'
                'subsections = true\nsubsection_leaves = true\n'
                'display_date = true\ndisplay_categories = true\n+++\n'
            ),
            "content/blog/_index/list_compact.md": (
                '+++\nfragment = "list"\nweight = 20\ntiled = false\nbackground = "primary"\n'
                'summary = false\ndisplay_categories = false\nimages = false\nread_more = false\n+++\n'
            ),
            "content/blog/_index/list_forced_readmore.md": (
                '+++\nfragment = "list"\nweight = 30\ntiled = false\nbackground = "primary"\n'
                'read_more = true\n+++\n'
            ),
            "content/blog/entry.md": (
                '+++\nfragment = "content"\ntitle = "Tiled Entry"\ndate = "2025-04-01"\n'
                'categories = ["news"]\n[asset]\n  image = "sample.png"\n+++\n'
                'Intro summary\n<!--more-->\nTiled body\n'
            ),
            "content/blog/short.md": (
                '+++\nfragment = "content"\ntitle = "Short Entry"\ndate = "2025-04-02"\n+++\nShort body\n'
            ),
            "content/blog/sub/_index.md": '+++\ntitle = "Sub Section"\n+++\n',
            "content/blog/sub/sub_entry.md": (
                '+++\nfragment = "content"\ntitle = "Sub Leaf Entry"\n+++\nSub leaf text\n'
            ),
            # Cross-section list on homepage
            "content/_index/blog_list.md": (
                '+++\nfragment = "list"\nweight = 80\nsection = "blog"\ncount = 2\n+++\n'
            ),
        }
        write_files(site, files)
        run_hugo(site)
        cls.pub = site / "public"

    def test_content_partial_sidebar_alignment_sticky_and_image_alt(self):
        html = (self.pub / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(html, "content/index.html")
        dom = parse_html(html)

        sec = dom.root.find_one(tag="section", elem_id="content_right")
        self.assertIsNotNone(sec)
        sidebar = sec.find_one(tag="div", cls="content-sidebar")
        self.assertIsNotNone(sidebar)
        self.assertIn("order-1", sidebar.classes)
        self.assertIsNotNone(sidebar.find_one(tag="div", cls="sticky-top"))
        self.assertEqual(sidebar.find_one(tag="h3", cls="sidebar-title").text().strip(), "RIGHT_SIDE")
        self.assertIsNotNone(sidebar.find_one(tag="strong"))
        img = sec.find_one(tag="div", cls="content-image").find_one(tag="img")
        self.assertEqual(img.attrs.get("src"), "/images/sample.png")
        self.assertEqual(img.attrs.get("alt"), "IMG_ALT_SUB")
        self.assertIsNotNone(sec.find_one(tag="blockquote", cls="blockquote"))

    def test_item_and_items_partials(self):
        html = (self.pub / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        # item left: image, subtitle, pre, post, button, embedded table
        left = dom.root.find_one(tag="section", elem_id="item_left")
        self.assertIsNotNone(left)
        self.assertIsNotNone(left.find_one(tag="div", cls="pr-lg-5"))
        self.assertEqual(left.find_one(tag="h2").text().strip(), "ITEM_LEFT")
        self.assertEqual(left.find_one(tag="h5").text().strip(), "ITEM_SUB")
        self.assertIn("Pre text", left.text())
        self.assertIn("Post text", left.text())
        self.assertIn("Item markdown body", left.text())
        self.assertEqual(left.find_one(tag="img").attrs.get("src"), "/images/sample.png")
        self.assertIn("anchor", left.find_one(tag="a", attrs={"href": "/#go"}).classes)
        self.assertEqual(left.find_one(tag="td").text().strip(), "EmbeddedCell")

        # item right with icon on primary bg -> text-dark circle
        right = dom.root.find_one(tag="section", elem_id="item_right_icon")
        self.assertIsNotNone(right)
        self.assertIsNotNone(right.find_one(tag="div", cls="pl-lg-5"))
        self.assertIsNotNone(right.find_one(tag="i", cls="fa-cog"))
        self.assertIsNotNone(right.find_one(tag="i", cls="text-dark"))

        # item center
        center = dom.root.find_one(tag="section", elem_id="item_center")
        self.assertIsNotNone(center)
        self.assertIsNotNone(center.find_one(tag="div", cls="justify-content-end"))

        # items grid: linked icon on primary bg + unlinked raster image resized 300x110
        items = dom.root.find_one(tag="section", elem_id="items")
        self.assertIsNotNone(items)
        cols = items.find_all(tag="div", cls="items-column")
        self.assertEqual(len(cols), 2)
        self.assertEqual(cols[0].find_one(tag="h3", cls="h4").text().strip(), "COL_ICON")
        self.assertEqual(len(cols[0].find_all(tag="a", attrs={"href": "/fast"})), 2)
        self.assertIsNotNone(cols[0].find_one(tag="i", cls="fa-bolt"))
        self.assertIsNotNone(cols[0].find_one(tag="i", cls="text-dark"))

        self.assertEqual(cols[1].find_one(tag="h3", cls="h4").text().strip(), "COL_RASTER")
        self.assertIsNone(items.find_one(tag="h4"))
        self.assertEqual(cols[1].find_all(tag="a"), [])
        self.assertRegex(cols[1].find_one(tag="img").attrs.get("src", ""), r"^/_index/items/item_pic_hu_.*\.png$")

    def test_member_portfolio_and_pricing_partials(self):
        html = (self.pub / "index.html").read_text(encoding="utf-8")
        self.assertNotIn("</img>", html)
        dom = parse_html(html)

        # Multi-member grid (dark bg -> border-white, <h2> names, metadata, scope, icons)
        m_multi = dom.root.find_one(tag="section", elem_id="member_multi")
        self.assertIsNotNone(m_multi)
        self.assertEqual([h.text().strip() for h in m_multi.find_all(tag="h2")[1:]], ["Alice Dev", "Bob Dev"])
        self.assertIn("border-white", m_multi.find_one(tag="img").classes)
        self.assertIn("CTO", m_multi.text())
        self.assertIn("Reports to", m_multi.text())
        self.assertIn("Board", m_multi.text())
        self.assertIn("Lives in", m_multi.text())
        self.assertIn("Berlin", m_multi.text())
        self.assertIn("Arch", m_multi.text())
        self.assertIn("Ops", m_multi.text())
        self.assertIsNotNone(m_multi.find_one(tag="a", attrs={"href": "https://example.test/alice"}))

        # Single-member card (.card, <h3 class="h1"> name, company field)
        m_single = dom.root.find_one(tag="section", elem_id="member_single")
        self.assertIsNotNone(m_single)
        card = m_single.find_one(tag="div", cls="card")
        self.assertIsNotNone(card)
        self.assertEqual(card.find_one(tag="h3", cls="h1").text().strip(), "Solo Founder")
        self.assertIsNone(card.find_one(tag="h1"))
        self.assertIn("AcmeInc", card.text())
        self.assertIn("Product", card.text())
        # Icons without text: no empty title, derived accessible name, decorative <i>
        gh = card.find_one(tag="a", attrs={"href": "https://github.com/solo"})
        self.assertIsNotNone(gh)
        self.assertEqual(gh.attrs.get("aria-label"), "Github")
        self.assertEqual(gh.find_one(tag="span", cls="sr-only").text().strip(), "Github")
        self.assertRegex(html, r'<span class="fa-stack fa-2x m-2">\s*<a href="https://github.com/solo"')
        for icon in gh.find_all(tag="i"):
            self.assertEqual(icon.attrs.get("aria-hidden"), "true")
        tw = card.find_one(tag="a", attrs={"href": "https://example.test/solo"})
        self.assertIsNotNone(tw)
        self.assertIn('<span class="fa-stack fa-2x m-2" title="TW">', html)
        self.assertNotIn('title=""', html)
        self.assertNotIn('<span class="sr-only"></span>', html)
        self.assertIn("Solo bio", card.find_one(tag="div", cls="description").text())

        # Portfolio: weight sorting (Alpha before Beta), height style, background, icon, labels
        portfolio = dom.root.find_one(tag="section", elem_id="portfolio")
        self.assertIsNotNone(portfolio)
        p_items = portfolio.find_all(tag="div", cls="portfolio-item")
        self.assertEqual(len(p_items), 2)
        self.assertEqual([p.find_one(tag="h5", cls="title").text().strip() for p in p_items], ["Project Alpha", "Project Beta"])
        self.assertIn("min-height:260px", p_items[0].attrs.get("style", ""))
        self.assertIn("has-modal", p_items[0].classes)
        self.assertIn("hidden", p_items[0].find_one(tag="div", cls="content").classes)
        self.assertIn("has-background", p_items[1].classes)
        self.assertIsNotNone(p_items[1].find_one(tag="img", cls="portfolio-background"))
        self.assertIsNotNone(p_items[1].find_one(tag="span", cls="portfolio-icon"))
        badge = p_items[1].find_one(tag="span", cls="badge-dark")
        self.assertIsNotNone(badge)
        self.assertIn("OSS", badge.text())

        # Pricing: weight order (Starter before Pro), button_url suppresses data-event-args
        pricing = dom.root.find_one(tag="section", elem_id="pricing")
        self.assertIsNotNone(pricing)
        self.assertIsNotNone(pricing.find_one(tag="div", cls="pt-4"))
        plans = pricing.find_all(tag="div", cls="pricing-plan")
        self.assertEqual(len(plans), 2)
        self.assertEqual([p.find_one(tag="h4").text().strip() for p in plans], ["Starter Plan", "Pro Plan"])

        starter_btn = plans[0].find_one(tag="a", cls="btn")
        self.assertEqual(starter_btn.attrs.get("href"), "/signup")
        self.assertNotIn("data-event-args", starter_btn.attrs)

        self.assertIn("pricing-plan-highlight", plans[1].classes)
        self.assertIn("bg-dark", plans[1].find_one(tag="div", cls="card-header").classes)
        self.assertIn("text-warning", plans[1].find_one(tag="div", cls="card-header").classes)
        self.assertIn("bg-white", plans[1].find_one(tag="div", cls="card-body").classes)
        self.assertEqual(plans[1].find_one(tag="h2", cls="pricing-card-title").text().strip(), "$19/mo")
        pro_btn = plans[1].find_one(tag="a", cls="btn")
        self.assertIn("data-event-args", pro_btn.attrs)
        self.assertIn("price:$19", pro_btn.attrs["data-event-args"])
        self.assertTrue(any("syna-pricing" in (s.attrs.get("src") or "") for s in dom.root.find_all(tag="script")))

    def test_faq_and_table_partials(self):
        html = (self.pub / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        # FAQ: default bg-white, aria attributes, data-parent="faq", scoped <strong> in .card-body
        faq = dom.root.find_one(tag="section", elem_id="faq")
        self.assertIsNotNone(faq)
        self.assertIsNotNone(faq.find_one(tag="div", cls="bg-white"))
        cards = faq.find_all(tag="div", cls="card")
        self.assertEqual(len(cards), 2)
        hdr1 = cards[0].find_one(tag="div", cls="card-header")
        self.assertEqual(hdr1.attrs.get("data-toggle"), "collapse")
        self.assertEqual(hdr1.attrs.get("aria-expanded"), "false")
        controls_id = hdr1.attrs.get("aria-controls")
        self.assertEqual(hdr1.attrs.get("data-target"), f"#{controls_id}")
        collapse1 = cards[0].find_one(tag="div", elem_id=controls_id)
        self.assertIsNotNone(collapse1)
        self.assertEqual(collapse1.attrs.get("aria-labelledby"), hdr1.id)
        self.assertEqual(collapse1.attrs.get("data-parent"), "faq")
        self.assertEqual(collapse1.find_one(tag="strong").text().strip(), "One")
        self.assertTrue(any("syna-collapse" in (s.attrs.get("src") or "") for s in dom.root.find_all(tag="script")))

        # Table: align classes, hide-on-mobile propagation to header & body, row header <th>, button #anchor, icon
        table_sec = dom.root.find_one(tag="section", elem_id="table")
        self.assertIsNotNone(table_sec)
        thead_ths = table_sec.find_one(tag="thead").find_all(tag="th")
        self.assertEqual([th.text().strip() for th in thead_ths], ["Col A", "Col B", "Col C"])
        self.assertIn("text-left", thead_ths[0].classes)
        self.assertIn("text-center", thead_ths[1].classes)
        self.assertIn("hide-on-mobile", thead_ths[1].classes)
        self.assertIn("text-right", thead_ths[2].classes)

        tbody_row = table_sec.find_one(tag="tbody").find_one(tag="tr")
        row_th = tbody_row.find_one(tag="th")
        self.assertIsNotNone(row_th)
        self.assertEqual(row_th.text().strip(), "RowHead")
        tds = tbody_row.find_all(tag="td")
        self.assertEqual(len(tds), 2)
        self.assertIn("hide-on-mobile", tds[0].classes)
        self.assertIn("text-center", tds[0].classes)
        row_btn = tds[0].find_one(tag="a", cls="btn-success")
        self.assertIn("anchor", row_btn.classes)
        self.assertEqual(row_btn.attrs.get("href"), "/#row")
        self.assertIn("text-right", tds[1].classes)
        self.assertIsNotNone(tds[1].find_one(tag="i", cls="fa-2x"))

        # Empty table omits <table>
        empty_tbl = dom.root.find_one(tag="section", elem_id="table_empty")
        self.assertIsNotNone(empty_tbl)
        self.assertIsNone(empty_tbl.find_one(tag="table"))

    def test_markdown_tables_shortcodes_and_table_deprecation(self):
        # 1) Markdown tables + shortcodes with Goldmark unsafe = false and debug = true
        files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/tbl_content.md": (
                "+++\nfragment = \"content\"\nweight = 10\ntitle = \"MD_TABLE_CONTENT\"\n+++\n"
                "| Col1 | {{< hide-on-mobile >}}Col2{{< /hide-on-mobile >}} | Col3 | Col4 |\n"
                "| :--- | :---: | ---: | --- |\n"
                "| **R1** | Val | {{< button url=\"#target\" color=\"success\" >}}PairedBtn{{< /button >}} | {{< button text=\"SelfBtn\" url=\"/go\" color=\"danger\" />}} |\n"
                "| **R2** | Val2 | {{< icon icon=\"fas fa-download\" size=\"2x\" url=\"#dl\" >}} | {{< align \"center\" >}}{{< icon \"fas fa-check\" >}}{{< /align >}} |\n\n"
                "```markdown\n"
                "{{</* button text=\"LiteralBtn\" url=\"#\" /*/>}}\n"
                "```\n"
            ),
            "content/_index/tbl_item.md": (
                "+++\nfragment = \"item\"\nweight = 20\nbackground = \"dark\"\ntitle = \"MD_TABLE_ITEM\"\n+++\n"
                "| ItemH1 | ItemH2 |\n"
                "| :--- | ---: |\n"
                "| Alpha | Beta |\n"
            ),
        }
        debug_cfg = "\n[params]\n  debug = true\n"
        with built_site(files, extra_config=debug_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn('<div class="table-responsive">', html)
            self.assertIn('<table class="table table-bordered"', html)
            self.assertIn("text-left", html)
            self.assertIn("text-center", html)
            self.assertIn("text-right", html)
            self.assertIn("align-middle", html)
            self.assertIn("btn btn-success ignore-color-change anchor", html)
            self.assertIn('href="#target"', html)
            self.assertIn("PairedBtn", html)
            self.assertIn("btn btn-danger ignore-color-change", html)
            self.assertIn('href="/go"', html)
            self.assertIn("SelfBtn", html)
            self.assertIn("fas fa-download fa-2x", html)
            self.assertIn('<div class="text-center"><i class="fas fa-check"></i></div>', html)
            self.assertIn('<span class="hide-on-mobile">Col2</span>', html)
            self.assertIn('{{&lt; button text=&#34;LiteralBtn&#34; url=&#34;#&#34; /&gt;}}', html)
            self.assertNotIn("LiteralBtn</a>", html)
            self.assertIn("ItemH1", html)
            self.assertNotIn("Syna deprecation warning:", html)

        # 1b) target, align start/end and linked icon title
        # icon must not be self-closed: Hugo rejects a closing tag on shortcodes that don't evaluate .Inner.
        extra_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/tbl_extra.md": (
                '+++\nfragment = "content"\nweight = 10\ntitle = "EXTRA"\n+++\n'
                "| A | B | C |\n| --- | --- | --- |\n"
                '| {{< button text="T" url="https://x.test" target="_blank" />}} '
                '| {{< align "end" >}}x{{< /align >}} '
                '| {{< icon title="Download" icon="fas fa-download" url="/dl" >}} |\n'
            ),
        }
        with built_site(extra_files) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn('target="_blank" rel="noopener noreferrer"', html)
            self.assertIn('<div class="text-right">x</div>', html)
            self.assertIn('<span class="sr-only">Download</span>', html)

        # 2) Legacy table fragment + legacy item rows still render and emit deprecation warnings in debug mode
        legacy_files = {
            "content/_index.md": "+++\ntitle = \"Home\"\n+++\n",
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/legacy_table.md": (
                "+++\nfragment = \"table\"\nweight = 10\ntitle = \"LEGACY_TBL\"\n"
                "[header]\n  [[header.values]]\n    text = \"LegacyH\"\n"
                "[[rows]]\n  [[rows.values]]\n    text = \"LegacyCell\"\n+++\n"
            ),
            "content/_index/legacy_md_table.md": (
                "+++\nfragment = \"table\"\nweight = 20\ntitle = \"LEGACY_MD_TBL\"\n+++\n"
                "| MdH |\n| --- |\n| MdCell |\n"
            ),
            "content/_index/legacy_item.md": (
                "+++\nfragment = \"item\"\nweight = 30\ntitle = \"LEGACY_ITEM_TBL\"\n"
                "[header]\n  [[header.values]]\n    text = \"ItemLegacyH\"\n"
                "[[rows]]\n  [[rows.values]]\n    text = \"ItemLegacyCell\"\n+++\n"
            ),
        }
        with built_site(legacy_files, extra_config=debug_cfg) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            self.assertIn("LEGACY_TBL", html)
            self.assertIn("LegacyCell", html)
            self.assertIn("LEGACY_MD_TBL", html)
            self.assertIn("MdCell", html)
            self.assertIn("LEGACY_ITEM_TBL", html)
            self.assertIn("ItemLegacyCell", html)
            self.assertIn("Syna deprecation warning:", html)
            self.assertIn("Fragment 'table' is deprecated", html)
            self.assertIn("FrontMatter variables 'header' and 'rows' in 'item' fragment are deprecated", html)

    def test_list_partial_tiled_compact_readmore_and_cross_section(self):
        # Cross-section list on homepage
        home_dom = parse_html((self.pub / "index.html").read_text(encoding="utf-8"))
        cross = home_dom.root.find_one(tag="section", elem_id="blog_list")
        self.assertIsNotNone(cross)
        self.assertEqual(len(cross.find_all(tag="article")), 2)

        blog_html = (self.pub / "blog" / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(blog_html, "blog/index.html")
        dom = parse_html(blog_html)

        # Tiled list with subsections, subsection_leaves, display_date, categories, image, and <!--more--> read_more
        tiled = dom.root.find_one(tag="section", elem_id="list_tiled")
        cards = tiled.find_all(tag="article", cls="card")
        titles = [c.find_one(tag="div", cls="card-title").find_one(tag="a").text().strip() for c in cards]
        self.assertIn("Tiled Entry", titles)
        self.assertIn("Sub Section", titles)
        self.assertIn("Sub Leaf Entry", titles)

        entry_card = next(c for c in cards if "Tiled Entry" in c.find_one(tag="div", cls="card-title").text())
        self.assertIn("Intro summary", entry_card.text())
        self.assertNotIn("Tiled body", entry_card.text())
        self.assertIsNotNone(entry_card.find_one(tag="span", cls="publish-date"))
        self.assertEqual(entry_card.find_one(tag="div", cls="categories").text().strip(), "news")
        self.assertEqual(entry_card.find_one(tag="img").attrs.get("src"), "/images/sample.png")
        read_more = entry_card.find_one(tag="div", cls="card-footer").find_one(tag="a")
        self.assertEqual(read_more.attrs.get("href"), "https://example.test/blog/entry/")
        self.assertIn("Read more", read_more.text())

        # Compact list: summary=false -> <h5> & mb-2, display_categories=false, images=false, read_more=false
        compact = dom.root.find_one(tag="section", elem_id="list_compact")
        compact_articles = compact.find_all(tag="article")
        self.assertGreater(len(compact_articles), 0)
        for art in compact_articles:
            self.assertIn("mb-2", art.classes)
            self.assertIsNotNone(art.find_one(tag="h5"))
            self.assertIsNone(art.find_one(tag="h4"))
        self.assertEqual(compact.find_all(tag="div", cls="categories"), [])
        self.assertEqual(compact.find_all(tag="img"), [])
        self.assertNotIn("Read more", compact.text())

        # Forced read_more=true on primary bg -> badge-dark even for non-truncated Short Entry
        forced = dom.root.find_one(tag="section", elem_id="list_forced_readmore")
        badges = forced.find_all(tag="a", cls="badge-dark")
        self.assertGreaterEqual(len(badges), 2)

    def test_portfolio_skips_modal_js_when_all_items_have_item_url(self):
        linked_only_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/portfolio/index.md": '+++\nfragment = "portfolio"\nweight = 10\ntitle = "PORTFOLIO_LINKED"\n+++\n',
            "content/_index/portfolio/item1.md": '+++\nweight = 10\ntitle = "Linked Item"\nitem_url = "/project-1/"\n+++\n',
        }
        with built_site(linked_only_files, minimal_assets=True) as (_, public, _):
            root = parse_html((public / "index.html").read_text(encoding="utf-8"))
            script_srcs = [n.attrs.get("src", "") for n in find_nodes(root, tag="script") if n.attrs.get("src")]
            self.assertFalse(any("syna-portfolio" in src for src in script_srcs), script_srcs)

        with_modal_files = dict(linked_only_files)
        with_modal_files["content/_index/portfolio/item2.md"] = '+++\nweight = 20\ntitle = "Modal Item"\n+++\nModal body\n'
        with built_site(with_modal_files, minimal_assets=True) as (_, public, _):
            root = parse_html((public / "index.html").read_text(encoding="utf-8"))
            script_srcs = [n.attrs.get("src", "") for n in find_nodes(root, tag="script") if n.attrs.get("src")]
            self.assertTrue(any("syna-portfolio" in src for src in script_srcs), script_srcs)

    def test_toc_local_cross_page_index_md_section_id_omission_and_warnings(self):
        files = {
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
            "content/doc/body.md": (
                '+++\nfragment = "content"\nweight = 15\ntitle = "BODY"\n+++\n'
                "## Section One\n\nPara\n\n### Subsection Two\n\nPara\n"
            ),
            "content/doc/one_heading.md": (
                '+++\nfragment = "content"\nweight = 16\ntitle = "ONE"\n+++\n## Only One\n\nPara\n'
            ),
            "content/doc/out_of_range.md": (
                '+++\nfragment = "content"\nweight = 17\ntitle = "H5_ONLY"\n+++\n##### Single H5\n'
            ),
            "content/doc/my_toc.md": '+++\nfragment = "toc"\nweight = 20\ncontent = "body.md"\n+++\n',
            "content/doc/toc_index.md": '+++\nfragment = "toc"\nweight = 25\ncontent = "index.md"\n+++\n',
            "content/doc/toc_remote.md": '+++\nfragment = "toc"\nweight = 30\ncontent = "/other/body.md"\n+++\n',
            "content/doc/toc_single.md": '+++\nfragment = "toc"\nweight = 35\ncontent = "one_heading.md"\n+++\n',
            "content/doc/toc_h5.md": '+++\nfragment = "toc"\nweight = 40\ncontent = "out_of_range.md"\n+++\n',
        }
        with built_site(files, minimal_assets=True) as (_, public, _):
            html = (public / "doc" / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(html, "doc/index.html")
            dom = parse_html(html)

            # Section ID preserved and links parsed structurally
            my_toc = dom.root.find_one(tag="section", elem_id="my_toc")
            self.assertIsNotNone(my_toc)
            self.assertEqual(
                [(a.attrs.get("href"), a.text().strip()) for a in my_toc.find_all(tag="a")],
                [
                    ("https://example.test/doc/#section-one", "Section One"),
                    ("https://example.test/doc/#subsection-two", "Subsection Two"),
                ],
            )

            toc_index = dom.root.find_one(tag="section", elem_id="toc_index")
            self.assertIsNotNone(toc_index)
            self.assertIn("https://example.test/doc/#local-alpha", [a.attrs.get("href") for a in toc_index.find_all(tag="a")])

            toc_remote = dom.root.find_one(tag="section", elem_id="toc_remote")
            self.assertIsNotNone(toc_remote)
            self.assertIn("https://example.test/other/#remote-one", [a.attrs.get("href") for a in toc_remote.find_all(tag="a")])

            # Omitted when <= 1 heading link (single H2 OR out-of-range H5)
            self.assertIsNone(dom.root.find_one(tag="section", elem_id="toc_single"))
            self.assertIsNone(dom.root.find_one(tag="section", elem_id="toc_h5"))

        bad_toc_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/doc/index.md": '+++\ntitle = "Doc"\n+++\n',
            "content/doc/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "HERO"\n+++\n',
            "content/doc/toc.md": '+++\nfragment = "toc"\nweight = 20\ncontent = "hero.md"\n+++\n',
        }
        with built_site(bad_toc_files, expect_ok=False, minimal_assets=True) as (_, _, proc):
            self.assertNotEqual(proc.returncode, 0)
            self.assertIn("is not a content fragment", proc.stderr + proc.stdout)


if __name__ == "__main__":
    unittest.main(verbosity=2)
