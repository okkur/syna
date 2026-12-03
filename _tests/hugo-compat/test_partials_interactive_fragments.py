#!/usr/bin/env python3
"""Tests for Syna interactive, form, media, and remote API fragment partials:
contact, stripe, search, editor, react-portal, embed, graph, repositories_github."""

from __future__ import annotations

import json
import re
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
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


class InteractiveFragmentPartialsTests(unittest.TestCase):
    _tmp: tempfile.TemporaryDirectory[str]
    pub: Path

    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory(prefix="syna-partials-interactive-")
        cls.addClassCleanup(cls._tmp.cleanup)
        site = Path(cls._tmp.name)

        cls.editor_ui = {"title": {"ui:placeholder": "Enter title"}}
        cls.editor_schema = {
            "type": "object",
            "title": "TestSchema",
            "properties": {"title": {"type": "string"}},
        }
        cls.graph_cfg = {
            "type": "bar",
            "data": {"labels": ["A", "B"], "datasets": [{"label": "Hits", "data": [3, 7]}]},
        }

        cfg = '\n[outputs]\n  home = ["HTML", "JSON"]\n'
        files = {
            "hugo.toml": base_config(extra=cfg),
            "assets/styles/index.scss": ".s{color:#000}\n",
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            # Standard contact form with custom fields, hidden site/page/custom, custom messages, primary bg
            "content/_index/contact.md": (
                '+++\nfragment = "contact"\nweight = 10\nbackground = "primary"\n'
                'title = "CONTACT_US"\nform_name = "custom-contact"\npost_url = "/submit"\nbutton_text = "SEND_NOW"\n'
                '[message]\n  success = "Custom **OK**"\n  error = "Custom **ERR**"\n'
                '[fields.name]\n  text = "Full Name"\n  error = "Name missing"\n'
                '[fields.email]\n  text = "Email Addr"\n  error = "Email invalid"\n'
                '[fields.phone]\n  text = "Phone Num"\n'
                '[fields.message]\n  text = "Your Msg"\n'
                '[[fields.custom]]\n  name = "company"\n  text = "Company"\n  validation = "regex"\n  validation_regex = "^[A-Z]+$"\n  required = true\n  error = "Company invalid"\n'
                '[[fields.hidden]]\n  name = "source"\n  value = "test"\n'
                '[[fields.hidden]]\n  name = "site"\n'
                '[[fields.hidden]]\n  name = "page"\n+++\n'
            ),
            # Netlify contact form
            "content/_index/contact_netlify.md": (
                '+++\nfragment = "contact"\nweight = 12\nnetlify = true\ntitle = "NETLIFY_CONTACT"\n+++\n'
            ),
            # reCAPTCHA contact form
            "content/_index/contact_recaptcha.md": (
                '+++\nfragment = "contact"\nweight = 14\ntitle = "CAPTCHA_CONTACT"\n'
                'post_url = "/captcha-submit"\n[recaptcha]\n  sitekey = "test-site-key"\n+++\n'
            ),
            # Editor with REAL ui.json and schema.json
            "content/_index/editor.md": '+++\nfragment = "editor"\nweight = 20\ntitle = "SCHEMA_EDITOR"\n+++\n',
            "content/_index/editor/ui.json": json.dumps(cls.editor_ui),
            "content/_index/editor/schema.json": json.dumps(cls.editor_schema),
            # React portal
            "content/_index/react.md": '+++\nfragment = "react-portal"\nweight = 25\ncomponent = "counter"\n+++\n',
            # Embed variants: custom iframe, default ratio/size with media HTML, responsive=false
            "content/_index/embed.md": (
                '+++\nfragment = "embed"\nweight = 30\ntitle = "EMBED_VIDEO"\n'
                'media_source = "https://example.test/video"\nratio = "16by9"\nsize = "100"\n+++\n'
            ),
            "content/_index/embed_default.md": (
                '+++\nfragment = "embed"\nweight = 32\ntitle = "EMBED_DEFAULT"\n'
                'media = "<video src=\\"/clip.mp4\\"></video>"\n+++\n'
            ),
            "content/_index/embed_static.md": (
                '+++\nfragment = "embed"\nweight = 34\ntitle = "EMBED_STATIC"\n'
                'responsive = false\nsize = "50"\nmedia = "<div class=\\"raw-embed\\">RAW</div>"\n+++\n'
            ),
            # Graph with custom width & height + config.json
            "content/_index/graph.md": (
                '+++\nfragment = "graph"\nweight = 40\ntitle = "METRICS_GRAPH"\nwidth = "80%"\nheight = "300px"\n+++\n'
            ),
            "content/_index/graph/config.json": json.dumps(cls.graph_cfg),
            # Search fragment
            "content/_index/search.md": '+++\nfragment = "search"\nweight = 50\ntitle = "SEARCH_PAGE"\n+++\n',
            # Stripe: 3 valid modes (multi + user_input, single-price only, user_input only)
            "content/_index/stripe_multi.md": (
                '+++\nfragment = "stripe"\nweight = 60\nbackground = "secondary"\ntitle = "CHECKOUT_MULTI"\n'
                'post_url = "/charge"\nstripe_token = "pk_test_123"\nproduct = "Widget"\n'
                '[user_input]\n  default = "15.00"\n  currencies = ["usd", "eur"]\n'
                '[[prices]]\n  text = "15.00$"\n  currency = "usd"\n'
                '[[prices]]\n  text = "30.00$"\n  currency = "usd"\n'
                '[fields.email]\n  text = "Billing Email"\n+++\n'
            ),
            "content/_index/stripe_single.md": (
                '+++\nfragment = "stripe"\nweight = 62\ntitle = "CHECKOUT_SINGLE"\n'
                'post_url = "/charge-single"\nstripe_token = "pk_test_456"\nproduct = "Single"\n'
                '[[prices]]\n  text = "9.99$"\n  currency = "usd"\n+++\n'
            ),
            "content/_index/stripe_custom_only.md": (
                '+++\nfragment = "stripe"\nweight = 64\ntitle = "CHECKOUT_CUSTOM"\n'
                'post_url = "/charge-custom"\nstripe_token = "pk_test_789"\nproduct = "Donation"\n'
                '[user_input]\n  default = "25.00"\n  currencies = ["eur", "usd"]\n+++\n'
            ),
        }
        write_files(site, files)
        run_hugo(site)
        cls.pub = site / "public"

    def test_contact_standard_netlify_recaptcha_custom_and_hidden_fields(self):
        html = (self.pub / "index.html").read_text(encoding="utf-8")
        assert_balanced_html(html, "interactive/index.html")
        dom = parse_html(html)

        # Standard form on primary bg -> btn-dark
        contact = dom.root.find_one(tag="section", elem_id="contact")
        self.assertIsNotNone(contact)
        form = contact.find_one(tag="form", elem_id="custom-contact")
        self.assertIsNotNone(form)
        self.assertEqual(form.attrs.get("action"), "/submit")
        inputs = {i.attrs.get("name"): i for i in form.find_all(tag="input")}
        self.assertEqual(inputs["name"].attrs.get("data-validation-error-msg"), "Name missing")
        self.assertEqual(inputs["email"].attrs.get("data-validation-error-msg"), "Email invalid")
        self.assertIn("phone", inputs)
        self.assertEqual(inputs["company"].attrs.get("data-validation"), "regex")
        self.assertEqual(inputs["company"].attrs.get("data-validation-regex"), "^[A-Z]+$")
        self.assertIn("required", inputs["company"].attrs)
        self.assertEqual(inputs["company"].attrs.get("data-validation-error-msg"), "Company invalid")
        self.assertEqual(inputs["source"].attrs.get("value"), "test")
        self.assertEqual(inputs["site"].attrs.get("value"), "https://example.test/")
        self.assertEqual(inputs["page"].attrs.get("value"), "/")
        self.assertIsNotNone(form.find_one(tag="textarea"))
        submit_btn = form.find_one(tag="button", cls="submit-btn")
        self.assertIn("btn-dark", submit_btn.classes)
        self.assertEqual(submit_btn.text().strip(), "SEND_NOW")
        self.assertIn("OK", form.find_one(tag="div", elem_id="generic-success").find_one(tag="strong").text())
        self.assertIn("ERR", form.find_one(tag="div", elem_id="generic-error").find_one(tag="strong").text())

        # Netlify form
        netlify_sec = dom.root.find_one(tag="section", elem_id="contact_netlify")
        netlify_form = netlify_sec.find_one(tag="form")
        self.assertEqual(netlify_form.attrs.get("data-has-netlify"), "true")
        self.assertIn("netlify", netlify_form.attrs)
        self.assertNotIn("action", netlify_form.attrs)
        self.assertIsNotNone(netlify_form.find_one(tag="div", attrs={"netlify-recaptcha": None}))

        # reCAPTCHA form + Google recaptcha script
        cap_sec = dom.root.find_one(tag="section", elem_id="contact_recaptcha")
        cap_btn = cap_sec.find_one(tag="button", cls="g-recaptcha")
        self.assertIsNotNone(cap_btn)
        self.assertEqual(cap_btn.attrs.get("data-sitekey"), "test-site-key")
        self.assertEqual(cap_btn.attrs.get("data-callback"), "onContactCaptcha")
        self.assertIn("disabled", cap_btn.attrs)
        scripts = [s.attrs.get("src", "") for s in dom.root.find_all(tag="script")]
        self.assertIn("https://www.google.com/recaptcha/api.js", scripts)
        self.assertTrue(any("syna-contact" in src for src in scripts))

    def test_editor_react_portal_embed_and_graph_partials(self):
        html = (self.pub / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        # Editor: verify [data-portal] AND parse emitted JSON.parse(...) for ui and schema
        editor = dom.root.find_one(tag="section", elem_id="editor")
        self.assertIsNotNone(editor)
        self.assertIsNotNone(editor.find_one(attrs={"data-portal": None}))
        ui_match = re.search(r"ui:\s*JSON\.parse\((.*?)\),\s*schema:\s*JSON\.parse\((.*?)\),\s*container:\s*\"#editor \[data-portal\]\"", html, re.S)
        self.assertIsNotNone(ui_match, "Expected valid editor ui/schema JSON.parse registration")
        self.assertEqual(json.loads(json.loads(ui_match.group(1))), self.editor_ui)
        self.assertEqual(json.loads(json.loads(ui_match.group(2))), self.editor_schema)

        # React portal
        react = dom.root.find_one(tag="section", elem_id="react")
        self.assertIsNotNone(react)
        self.assertIsNotNone(react.find_one(attrs={"data-portal": None}))
        self.assertTrue(any("syna-react" in (s.attrs.get("src") or "") for s in dom.root.find_all(tag="script")))

        # Embed: custom iframe (16by9, 100), default responsive media (4by3, 75), static responsive=false (w-50)
        embed = dom.root.find_one(tag="section", elem_id="embed")
        wrap = embed.find_one(tag="div", cls="embed-responsive-16by9")
        self.assertIsNotNone(wrap)
        self.assertIn("w-100", wrap.classes)
        self.assertIn("h-100", wrap.classes)
        iframe = wrap.find_one(tag="iframe", cls="embed-responsive-item")
        self.assertIsNotNone(iframe)
        self.assertEqual(iframe.attrs.get("src"), "https://example.test/video")
        self.assertIn("allowfullscreen", iframe.attrs)

        embed_def = dom.root.find_one(tag="section", elem_id="embed_default")
        def_wrap = embed_def.find_one(tag="div", cls="embed-responsive-4by3")
        self.assertIsNotNone(def_wrap)
        self.assertIn("w-75", def_wrap.classes)
        self.assertEqual(def_wrap.find_one(tag="video").attrs.get("src"), "/clip.mp4")

        embed_static = dom.root.find_one(tag="section", elem_id="embed_static")
        self.assertIsNone(embed_static.find_one(tag="div", cls="embed-responsive"))
        self.assertIsNone(embed_static.find_one(tag="iframe"))
        w50 = embed_static.find_one(tag="div", cls="w-50")
        self.assertIsNotNone(w50)
        self.assertEqual(w50.find_one(tag="div", cls="raw-embed").text().strip(), "RAW")

        # Graph: style width/height, canvas, and parsed JSON.parse(...) in syna.api.register
        graph = dom.root.find_one(tag="section", elem_id="graph")
        self.assertIsNotNone(graph)
        chart_box = graph.find_one(tag="div", cls="chart-container")
        self.assertIn("width: 80%;", chart_box.attrs.get("style", ""))
        self.assertIn("height: 300px;", chart_box.attrs.get("style", ""))
        self.assertIsNotNone(graph.find_one(tag="canvas", elem_id="chart-graph"))
        g_match = re.search(r'selector:\s*"#chart-graph",\s*config:\s*JSON\.parse\((.*?)\),', html, re.S)
        self.assertIsNotNone(g_match, "Expected graph config JSON.parse call")
        self.assertEqual(json.loads(json.loads(g_match.group(1))), self.graph_cfg)
        self.assertTrue(any("syna-graph" in (s.attrs.get("src") or "") for s in dom.root.find_all(tag="script")))

    def test_search_and_stripe_partials_modes_and_validation(self):
        html = (self.pub / "index.html").read_text(encoding="utf-8")
        dom = parse_html(html)

        # Search fragment: form, input, results container, 3 templates, API registration
        search = dom.root.find_one(tag="section", elem_id="search")
        self.assertIsNotNone(search)
        self.assertEqual(search.find_one(tag="form").attrs.get("action"), "https://example.test/search")
        self.assertIsNotNone(search.find_one(tag="input", elem_id="search-query-search"))
        self.assertIsNotNone(search.find_one(tag="div", elem_id="search-results-search"))
        for tpl_id in ("search-empty-template-search", "search-no-results-template-search", "search-result-template-search"):
            tpl = dom.root.find_one(tag="script", elem_id=tpl_id)
            self.assertIsNotNone(tpl, f"Missing {tpl_id}")
            self.assertEqual(tpl.attrs.get("type"), "text/x-js-template")
        self.assertIn("text-center mt-4", dom.root.find_one(tag="script", elem_id="search-empty-template-search").text())
        self.assertIn("window.syna.api.register('search', 'search-' + fragmentName", html)
        self.assertTrue(any("syna-search" in (s.attrs.get("src") or "") for s in dom.root.find_all(tag="script")))

        # Stripe multi-price + user_input on secondary bg -> btn-primary labels, toggle icon, custom_value="false"
        s_multi = dom.root.find_one(tag="section", elem_id="stripe_multi").find_one(tag="form", elem_id="payment-form-stripe_multi")
        self.assertEqual(s_multi.attrs.get("action"), "/charge")
        self.assertEqual(s_multi.find_one(tag="input", elem_id="email").attrs.get("placeholder"), "Billing Email")
        self.assertIsNotNone(s_multi.find_one(tag="div", elem_id="card-element"))
        self.assertEqual([i.attrs.get("value") for i in s_multi.find_all(tag="input", attrs={"name": "price_text"})], ["15.00$", "30.00$"])
        self.assertTrue(all("btn-primary" in lbl.classes for lbl in s_multi.find_all(tag="label")))
        self.assertEqual([d.attrs.get("data-value") for d in s_multi.find_all(tag="div", cls="dropdown-item")], ["usd", "eur"])
        self.assertIn("hidden", s_multi.find_one(tag="div", cls="price-input").classes)
        self.assertIsNotNone(s_multi.find_one(attrs={"data-action": "toggle-price-change"}))
        self.assertEqual(s_multi.find_one(tag="input", attrs={"name": "custom_value"}).attrs.get("value"), "false")
        self.assertIn("pk_test_123", html)

        # Stripe single-price only -> price selector row hidden, custom_value="false"
        s_single = dom.root.find_one(tag="section", elem_id="stripe_single").find_one(tag="form", elem_id="payment-form-stripe_single")
        self.assertEqual(s_single.find_one(tag="input", attrs={"name": "custom_value"}).attrs.get("value"), "false")
        self.assertIsNotNone(s_single.find_one(tag="div", cls="hidden"))
        self.assertIsNone(s_single.find_one(attrs={"data-action": "toggle-price-change"}))

        # Stripe user_input only -> custom_value="true", .price-input visible (not hidden), currency default €
        s_custom = dom.root.find_one(tag="section", elem_id="stripe_custom_only").find_one(tag="form", elem_id="payment-form-stripe_custom_only")
        self.assertEqual(s_custom.find_one(tag="input", attrs={"name": "custom_value"}).attrs.get("value"), "true")
        price_in = s_custom.find_one(tag="div", cls="price-input")
        self.assertIsNotNone(price_in)
        self.assertNotIn("hidden", price_in.classes)
        self.assertEqual(s_custom.find_one(tag="div", cls="currency-change").attrs.get("data-value"), "eur")
        self.assertEqual(s_custom.find_one(tag="div", cls="currency-change").text().strip(), "€")

        # Invalid single-price + user_input must fail build
        invalid_stripe_files = {
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index/index.md": "+++\nheadless = true\n+++\n",
            "content/_index/stripe.md": (
                '+++\nfragment = "stripe"\nweight = 10\n'
                'post_url = "/charge"\nstripe_token = "pk_test_123"\nproduct = "Widget"\n'
                '[user_input]\n  default = "15.00"\n  currencies = ["usd"]\n'
                '[[prices]]\n  text = "15.00$"\n  currency = "usd"\n+++\n'
            ),
        }
        with built_site(invalid_stripe_files, expect_ok=False, minimal_assets=True) as (_, _, proc):
            self.assertNotEqual(proc.returncode, 0)
            self.assertIn("You have configured both", proc.stderr + proc.stdout)

    def test_repositories_github_renders_cards_section_id_and_errors(self):
        with mock_github_server(mode="ok") as port:
            files = {
                "layouts/partials/fragments/repositories_github_local.html": (
                    (get_theme_root() / "layouts/partials/fragments/repositories_github.html")
                    .read_text(encoding="utf-8")
                    .replace("https://api.github.com/users/%s/repos", f"http://127.0.0.1:{port}/users/%s/repos")
                ),
                "content/_index.md": '+++\ntitle = "Home"\n+++\n',
                "content/doc/index.md": '+++\ntitle = "Doc"\n+++\n',
                "content/doc/repos.md": (
                    '+++\nfragment = "repositories_github_local"\nweight = 30\n'
                    'user = "okkur"\ndisplay_forks = false\n+++\n'
                ),
            }
            extra_cfg = '\n[security.http]\n  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n'
            with built_site(files, extra_config=extra_cfg, minimal_assets=True) as (_, public, _):
                html = (public / "doc" / "index.html").read_text(encoding="utf-8")
                assert_balanced_html(html, "doc/index.html")
                dom = parse_html(html)
                repos_sec = dom.root.find_one(tag="section", elem_id="repos")
                self.assertIsNotNone(repos_sec)
                cards = repos_sec.find_all(tag="div", cls="repository")
                self.assertEqual(len(cards), 1)
                card = cards[0]
                self.assertEqual(card.find_one(tag="h5", cls="card-title").text().strip(), "syna-core")
                star_link = card.find_one(tag="a")
                self.assertEqual(star_link.attrs.get("href"), "https://example.test/syna-core")
                self.assertEqual(star_link.attrs.get("target"), "_blank")
                self.assertIn("42", star_link.text())
                self.assertIn("Stars", star_link.text())
                self.assertIn("Last updated on: 15/01/2026", card.find_one(tag="h6", cls="card-subtitle").text())
                self.assertEqual(card.find_one(tag="p", cls="card-text").text().strip(), "Primary non-fork repo")
                self.assertNotIn("forked-repo", html)

        with mock_github_server(mode="error") as err_port:
            files = {
                "layouts/partials/fragments/repositories_github_local.html": (
                    (get_theme_root() / "layouts/partials/fragments/repositories_github.html")
                    .read_text(encoding="utf-8")
                    .replace("https://api.github.com/users/%s/repos", f"http://127.0.0.1:{err_port}/users/%s/repos")
                ),
                "content/_index.md": '+++\ntitle = "Home"\n+++\n',
                "content/_index/index.md": "+++\nheadless = true\n+++\n",
                "content/_index/repos.md": (
                    '+++\nfragment = "repositories_github_local"\nweight = 10\n'
                    'user = "okkur"\n+++\n'
                ),
            }
            extra_cfg = '\n[security.http]\n  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n'
            with built_site(files, extra_config=extra_cfg, expect_ok=False, minimal_assets=True) as (_, _, proc):
                self.assertNotEqual(proc.returncode, 0)
                self.assertIn("Unable to load GitHub repositories", proc.stderr + proc.stdout)


if __name__ == "__main__":
    unittest.main(verbosity=2)
