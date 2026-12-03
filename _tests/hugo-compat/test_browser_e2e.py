#!/usr/bin/env python3
"""Headless Chromium CDP E2E tests against an offline built copy of exampleSite."""

from __future__ import annotations

import json
import shutil
import sys
import tempfile
import unittest
import urllib.parse
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    DEFAULT_CHROMIUM,
    ChromiumDriver,
    LocalTestServer,
    base_config,
    get_shared_offline_example_site,
    run_hugo,
    write_files,
)


def _has_chromium() -> bool:
    p = Path(DEFAULT_CHROMIUM)
    return p.is_file() or shutil.which(DEFAULT_CHROMIUM) is not None


@unittest.skipUnless(_has_chromium(), "Chromium binary not found for browser E2E tests")
class SynaBrowserE2ETests(unittest.TestCase):
    pub_dir: Path
    server: LocalTestServer
    browser: ChromiumDriver

    @classmethod
    def setUpClass(cls) -> None:
        cls.pub_dir, cls.server = get_shared_offline_example_site()
        cls.browser = ChromiumDriver()
        cls.addClassCleanup(cls.browser.close)
        cls.browser.start()

    def setUp(self) -> None:
        self.server.captured_posts.clear()
        self.browser.set_viewport(1280, 900)
        self.browser.clear_errors()

    def tearDown(self) -> None:
        self.assertEqual(self.browser.exceptions, [], f"Uncaught page JS exceptions: {self.browser.exceptions}")
        self.assertEqual(self.browser.console_errors, [], f"Unexpected console.error logs: {self.browser.console_errors}")

    def test_syna_head_stream_and_api_registry(self):
        self.browser.navigate(self.server.url("/dev/js-helpers/"))
        res = self.browser.eval(
            """(async () => {
              const events = [];
              const token = window.syna.stream.subscribe('e2e:topic', (v) => events.push(v));
              window.syna.stream.publish('e2e:topic', { ok: true, count: 1 });
              await new Promise((r) => setTimeout(r, 20));
              window.syna.stream.unsubscribe(token);
              window.syna.stream.publish('e2e:topic', { ok: true, count: 2 });
              await new Promise((r) => setTimeout(r, 20));

              const strEvents = [];
              const strTok = window.syna.stream.subscribe('e2e:str', (v) => strEvents.push(v));
              window.syna.stream.publish('e2e:str', 'plan:pro,currency:eur');
              await new Promise((r) => setTimeout(r, 20));
              window.syna.stream.unsubscribe(strTok);

              window.syna.api.register('e2escope', 'k1', { val: 'initial' });
              const initial = window.syna.api.get('e2escope', 'k1');
              window.syna.api.update('e2escope', 'k1', { val: 'updated' });
              const updated = window.syna.api.get('e2escope', 'k1');
              const missingGet = window.syna.api.get('nonexistent', 'k1');
              const missingUpdate = window.syna.api.update('nonexistent', 'k1', { val: 'x' });
              const scope = window.syna.api.getScope('e2escope');
              const arr = window.syna.api.toArray('e2escope');

              const tpl = '<span>Hello ${name}</span>\\n${ isset flag }YES${ end }\\n${ isset nope }NO${ end }';
              const rendered = window.syna.api.renderTemplate(tpl, { name: 'Syna', flag: true });

              return {
                eventsLen: events.length,
                firstEventCount: events[0] && events[0].count,
                strPayload: strEvents[0] || null,
                initialVal: initial && initial.val,
                updatedVal: updated && updated.val,
                missingGet,
                missingUpdate,
                hasScopeKey: Boolean(scope && scope.k1),
                isArr: Array.isArray(arr) && arr.length > 0,
                rendered: rendered,
              };
            })()"""
        )
        self.assertEqual(res["eventsLen"], 1)
        self.assertEqual(res["firstEventCount"], 1)
        self.assertEqual(res["strPayload"], {"plan": "pro", "currency": "eur"})
        self.assertEqual(res["initialVal"], "initial")
        self.assertEqual(res["updatedVal"], "updated")
        self.assertIsNone(res["missingGet"])
        self.assertIsNone(res["missingUpdate"])
        self.assertTrue(res["hasScopeKey"])
        self.assertTrue(res["isArr"])
        self.assertEqual(res["rendered"].strip(), "<span>Hello Syna</span>\nYES")

    def test_jq_helpers_dom_and_form_serialization(self):
        self.browser.navigate(self.server.url("/dev/js-helpers/jq-helpers/"))
        self.browser.wait_for("typeof window.jqHelpers === 'function'")
        res = self.browser.eval(
            """(async () => {
              const $ = window.jqHelpers;
              const node = $('#empty-content h2');
              node.addClass('e2e-cls').attr('data-e2e', 'v1');
              const hasClsBefore = node.$nodes[0].classList.contains('e2e-cls');
              const attrVal = node.attr('data-e2e');
              node.removeClass('e2e-cls').removeAttr('data-e2e');
              const hasClsAfter = node.$nodes[0].classList.contains('e2e-cls');
              const attrAfter = node.attr('data-e2e');

              const body = $('#empty-content .content-body');
              const initialHtml = body.html();
              body.html('<b>One</b>').append('<i>Two</i>');
              const afterAppend = body.html();
              body.text('PlainText');
              const textVal = body.text();

              let multiAttrErr = '';
              try { $('div').attr('class'); } catch (e) { multiAttrErr = e.message; }
              let multiHtmlErr = '';
              try { $('div').html(); } catch (e) { multiHtmlErr = e.message; }

              const f = document.createElement('form');
              f.innerHTML =
                '<input name="alpha" value="1">' +
                '<input name="beta" value="two">' +
                '<input type="checkbox" name="chk" value="yes" checked>' +
                '<input type="checkbox" name="unchk" value="no">' +
                '<select name="sel"><option value="opt1">1</option><option value="opt2" selected>2</option></select>';
              document.body.appendChild(f);
              const qStr = $(f).serialize();
              const qJson = $(f).serialize(true);
              f.remove();

              const postResp = await $.post('/__test__/echo', JSON.stringify({ ping: 'pong' }));
              return {
                hasClsBefore, attrVal, hasClsAfter, attrAfter,
                initialHtml, afterAppend, textVal,
                multiAttrErr, multiHtmlErr,
                qStr, qJson, postResp,
              };
            })()"""
        )
        self.assertTrue(res["hasClsBefore"])
        self.assertEqual(res["attrVal"], "v1")
        self.assertFalse(res["hasClsAfter"])
        self.assertIsNone(res["attrAfter"])
        self.assertEqual(res["initialHtml"], "")
        self.assertEqual(res["afterAppend"], "<b>One</b><i>Two</i>")
        self.assertEqual(res["textVal"], "PlainText")
        self.assertIn("several nodes", res["multiAttrErr"])
        self.assertIn("several nodes", res["multiHtmlErr"])
        self.assertIn("alpha=1", res["qStr"])
        self.assertIn("chk=yes", res["qStr"])
        self.assertNotIn("unchk=", res["qStr"])
        self.assertIn("sel=opt2", res["qStr"])
        self.assertEqual(
            json.loads(res["qJson"]),
            {"alpha": "1", "beta": "two", "chk": "yes", "sel": "opt2"},
        )
        self.assertEqual(res["postResp"], {"ok": True})
        self.assertEqual(len(self.server.captured_posts), 1)
        self.assertEqual(self.server.captured_posts[0]["path"], "/__test__/echo")
        self.assertEqual(json.loads(self.server.captured_posts[0]["body"]), {"ping": "pong"})

    def test_general_dropdown_and_button_group_controls(self):
        self.browser.navigate(self.server.url("/dev/js-helpers/general/"))
        self.browser.wait_for("Boolean(document.querySelector('#dropdown .dropdown-toggle'))")
        initial_dd = self.browser.eval(
            """(() => {
              const toggle = document.querySelector('#dropdown .dropdown-toggle');
              return {
                text: toggle.textContent.trim(),
                value: toggle.getAttribute('data-value'),
                parentShow: toggle.parentElement.classList.contains('show'),
              };
            })()"""
        )
        self.assertEqual(initial_dd["text"], "$")
        self.assertFalse(initial_dd["parentShow"])

        self.browser.eval("document.querySelector('#dropdown .dropdown-toggle').click()")
        self.browser.wait_for(
            "document.querySelector('#dropdown .currency-menu').classList.contains('show')"
        )
        self.browser.eval(
            "document.querySelector('#dropdown .currency-menu .dropdown-item:nth-child(2)').click()"
        )
        after_dd = self.browser.eval(
            """(() => {
              const toggle = document.querySelector('#dropdown .dropdown-toggle');
              const menu = document.querySelector('#dropdown .currency-menu');
              return {
                text: toggle.textContent.trim(),
                value: toggle.getAttribute('data-value'),
                parentShow: toggle.parentElement.classList.contains('show'),
                menuShow: menu.classList.contains('show'),
              };
            })()"""
        )
        self.assertEqual(after_dd["text"], "€")
        self.assertEqual(after_dd["value"], "eur")
        self.assertFalse(after_dd["parentShow"])
        self.assertFalse(after_dd["menuShow"])

        before_btns = self.browser.eval(
            "Array.from(document.querySelectorAll('#button-group .btn-group .btn')).map(b => b.classList.contains('active'))"
        )
        self.assertTrue(before_btns[0])
        self.assertFalse(before_btns[1])

        self.browser.eval("document.querySelectorAll('#button-group .btn-group .btn')[1].click()")
        after_btns = self.browser.eval(
            "Array.from(document.querySelectorAll('#button-group .btn-group .btn')).map(b => b.classList.contains('active'))"
        )
        self.assertFalse(after_btns[0])
        self.assertTrue(after_btns[1])
        self.assertEqual(sum(1 for x in after_btns if x), 1)

    def test_search_navbar_and_dedicated_search_fragment(self):
        # Dedicated search page (/search/)
        self.browser.navigate(self.server.url("/search/"))
        self.browser.wait_for("Boolean(document.querySelector('#search-query-index'))")
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#search-query-index');
              inp.value = 'hero';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelectorAll('#search-results-index .result').length > 0",
            timeout=10.0,
        )
        count_found = self.browser.eval(
            "document.querySelectorAll('#search-results-index .result').length"
        )
        self.assertGreater(count_found, 0)

        # Home navbar live search
        self.browser.navigate(self.server.url("/"))
        self.browser.wait_for("Boolean(document.querySelector('#search-query-nav'))")
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#search-query-nav');
              inp.value = 'portfolio';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelectorAll('#search-results-nav .result').length > 0",
            timeout=10.0,
        )
        self.assertTrue(
            self.browser.eval("document.querySelector('.search-results-container').classList.contains('show')")
        )

    def test_portfolio_modal_and_faq_collapse(self):
        self.browser.navigate(self.server.url("/fragments/portfolio/"))
        self.browser.wait_for("Boolean(document.querySelector('.portfolio-item.has-modal'))")
        item_info = self.browser.eval(
            """(() => {
              const item = document.querySelector('.portfolio-item.has-modal');
              return {
                title: item.querySelector('.title')?.textContent?.trim() || '',
                subtitle: item.querySelector('.subtitle')?.textContent?.trim() || '',
                bodyModalOpen: document.body.classList.contains('modal-open'),
              };
            })()"""
        )
        self.assertTrue(len(item_info["title"]) > 0)
        self.assertFalse(item_info["bodyModalOpen"])

        self.browser.eval("document.querySelector('.portfolio-item.has-modal').click()")
        self.browser.wait_for("Boolean(document.querySelector('.modal.show'))")
        modal_state = self.browser.eval(
            """(() => {
              const dialog = document.querySelector('.modal.show .modal-dialog');
              return {
                bodyModalOpen: document.body.classList.contains('modal-open'),
                isMd: dialog.classList.contains('md'),
                title: dialog.querySelector('.title')?.textContent?.trim() || '',
                subtitle: dialog.querySelector('.subtitle')?.textContent?.trim() || '',
                contentHidden: dialog.querySelector('.modal-body .content')?.classList.contains('hidden'),
              };
            })()"""
        )
        self.assertTrue(modal_state["bodyModalOpen"])
        self.assertTrue(modal_state["isMd"])
        self.assertEqual(modal_state["title"], item_info["title"])
        self.assertEqual(modal_state["subtitle"], item_info["subtitle"])
        self.assertFalse(modal_state["contentHidden"])

        # Dismiss via close button and verify modal actually closes
        self.browser.eval("document.querySelector('.modal.show [data-dismiss=\"modal\"]').click()")
        self.browser.wait_for(
            "!document.querySelector('.modal.show') && !document.body.classList.contains('modal-open')"
        )

        # Reopen and dismiss via backdrop click outside .modal-dialog
        self.browser.eval("document.querySelector('.portfolio-item.has-modal').click()")
        self.browser.wait_for("Boolean(document.querySelector('.modal.show'))")
        self.browser.eval("document.querySelector('.modal.show').click()")
        self.browser.wait_for(
            "!document.querySelector('.modal.show') && !document.body.classList.contains('modal-open')"
        )

        # FAQ collapse: target FAQ toggle specifically (not navbar-toggler) and test open + close
        self.browser.navigate(self.server.url("/fragments/faq/"))
        self.browser.wait_for("Boolean(document.querySelector('.faq [data-toggle=\"collapse\"]'))")
        faq_state_js = """(() => {
          const btn = document.querySelector('.faq [data-toggle="collapse"]');
          const target = document.querySelector(btn.getAttribute('data-target'));
          return {
            ariaExpanded: btn.getAttribute('aria-expanded'),
            hasCollapsed: btn.classList.contains('collapsed'),
            targetShow: target.classList.contains('show'),
          };
        })()"""
        faq_before = self.browser.eval(faq_state_js)
        self.assertEqual(faq_before["ariaExpanded"], "false")
        self.assertFalse(faq_before["targetShow"])

        self.browser.eval("document.querySelector('.faq [data-toggle=\"collapse\"]').click()")
        faq_open = self.browser.eval(faq_state_js)
        self.assertEqual(faq_open["ariaExpanded"], "true")
        self.assertFalse(faq_open["hasCollapsed"])
        self.assertTrue(faq_open["targetShow"])

        self.browser.eval("document.querySelector('.faq [data-toggle=\"collapse\"]').click()")
        faq_closed = self.browser.eval(faq_state_js)
        self.assertEqual(faq_closed["ariaExpanded"], "false")
        self.assertTrue(faq_closed["hasCollapsed"])
        self.assertFalse(faq_closed["targetShow"])

        # Collapsible list chevron injection via data-add-collapse
        self.browser.navigate(self.server.url("/docs/"))
        self.browser.wait_for(
            "Boolean(document.querySelector('[data-toggle=\"collapse\"][data-add-collapse] .fa-chevron-down'))"
        )

    def test_contact_validation_and_payment_url_events(self):
        # Contact form client validation + full offline AJAX submission
        self.browser.navigate(self.server.url("/fragments/contact/"))
        self.browser.wait_for(
            "document.querySelector('#contact form button.submit-btn')?.disabled === true"
        )
        self.browser.eval(
            """(() => {
              const nameInp = document.querySelector('#contact input[name="name"]');
              nameInp.value = '';
              nameInp.dispatchEvent(new Event('input', { bubbles: true }));
              const emailInp = document.querySelector('#contact input[name="email"]');
              emailInp.value = 'not-an-email';
              emailInp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelector('#name-error')?.classList.contains('has-error') && "
            "document.querySelector('#email-error')?.classList.contains('has-error') && "
            "document.querySelector('#contact form button.submit-btn')?.disabled === true"
        )
        self.browser.eval(
            """(() => {
              const setVal = (sel, val) => {
                const el = document.querySelector(sel);
                el.value = val;
                el.dispatchEvent(new Event('input', { bubbles: true }));
                el.dispatchEvent(new Event('input', { bubbles: true }));
              };
              setVal('#contact input[name="name"]', 'Alice Tester');
              setVal('#contact input[name="email"]', 'alice@example.test');
              setVal('#contact input[name="phone"]', '1234567');
              setVal('#contact textarea[name="message"]', 'Hello from E2E');
              document.querySelector('#contact form').setAttribute('action', '/__submit__/contact');
            })()"""
        )
        self.browser.wait_for(
            "document.querySelector('#contact form button.submit-btn')?.disabled === false && "
            "document.querySelectorAll('#contact .has-error').length === 0"
        )
        self.browser.eval("document.querySelector('#contact form button.submit-btn').click()")
        self.browser.wait_for(
            "document.querySelector('#contact form').classList.contains('success') && "
            "!document.querySelector('#contact #generic-success').classList.contains('hidden')"
        )
        self.assertEqual(len(self.server.captured_posts), 1)
        self.assertEqual(self.server.captured_posts[0]["path"], "/__submit__/contact")
        parsed_form = urllib.parse.parse_qs(self.server.captured_posts[0]["body"])
        self.assertEqual(parsed_form.get("name"), ["Alice Tester"])
        self.assertEqual(parsed_form.get("email"), ["alice@example.test"])
        self.assertEqual(parsed_form.get("someID"), ["example.com"])

        self.browser.eval("document.querySelector('#contact #generic-success [data-action=\"return-form\"]').click()")
        self.browser.wait_for(
            "document.querySelector('#contact #generic-success').classList.contains('hidden') && "
            "!document.querySelector('#contact form').classList.contains('success')"
        )

        # Payment URL query event (pricing:change -> stripe) + Stripe AJAX submission
        self.browser.navigate(
            self.server.url(
                "/dev/events/payment/?event=pricing:change&product=Starting%20plan&price=$9.99/mo&currency=usd"
            )
        )
        self.browser.wait_for("Array.isArray(window.__stripeCalls) && window.__stripeCalls.length >= 2")
        stripe_state = self.browser.eval(
            """(() => ({
              price: document.querySelector('#stripe .price-display')?.textContent?.trim() || '',
              payBtnPrice: document.querySelector('#stripe [data-render="price-value"]')?.textContent?.trim() || '',
              product: document.querySelector('#stripe [data-render="product"]')?.textContent?.trim() || '',
              emailFocused: document.activeElement === document.querySelector('#stripe input[name="email"]'),
            }))()"""
        )
        self.assertIn("$9.99/mo", stripe_state["price"])
        self.assertEqual(stripe_state["payBtnPrice"], "$9.99/mo")
        self.assertIn("Starting plan", stripe_state["product"])
        self.assertTrue(stripe_state["emailFocused"])

        self.browser.eval(
            """(() => {
              const form = document.querySelector('#stripe form');
              form.setAttribute('action', '/__submit__/stripe');
              const email = form.querySelector('input[name="email"]');
              email.value = 'buyer@example.test';
              email.dispatchEvent(new Event('input', { bubbles: true }));
              email.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for("document.querySelector('#stripe form button.submit-btn')?.disabled === false")
        self.browser.eval("document.querySelector('#stripe form button.submit-btn').click()")
        self.browser.wait_for("document.querySelector('#stripe form').classList.contains('success')")
        stripe_post = self.server.captured_posts[-1]
        self.assertEqual(stripe_post["path"], "/__submit__/stripe")
        stripe_payload = json.loads(stripe_post["body"])
        self.assertEqual(stripe_payload["stripeToken"], "tok_test_mock")
        self.assertEqual(stripe_payload["email"], "buyer@example.test")
        self.assertEqual(stripe_payload["currency"], "usd")
        self.assertEqual(stripe_payload["price"], 999)
        self.assertEqual(stripe_payload["metadata"]["product"], "Starting plan")

        # plan:select event selects pricing card via syna-pricing.js
        plan_id = self.browser.eval(
            "document.querySelector('[data-pricing-plan]')?.getAttribute('data-pricing-plan') || ''"
        )
        self.assertTrue(len(plan_id) > 0)
        self.browser.eval(f"window.syna.stream.publish('plan:select', {{ plan: {json.dumps(plan_id)} }})")
        self.browser.wait_for(
            f"document.querySelector('[data-pricing-plan=' + {json.dumps(plan_id)} + ']')?.classList.contains('selected')"
        )

        # Stripe custom price toggle on /fragments/stripe/
        self.browser.navigate(self.server.url("/fragments/stripe/"))
        self.browser.wait_for("Boolean(document.querySelector('#payment-form-stripe-multi-price [data-action=\"toggle-price-change\"]'))")
        self.browser.eval("document.querySelector('#payment-form-stripe-multi-price [data-action=\"toggle-price-change\"]').click()")
        self.browser.wait_for(
            "document.querySelector('#payment-form-stripe-multi-price input[name=\"custom_value\"]').value === 'true'"
        )
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#payment-form-stripe-multi-price input[name="custom_price_text"]');
              inp.value = '42.50';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        custom_price = self.browser.eval(
            "document.querySelector('#payment-form-stripe-multi-price [data-render=\"price-value\"]').textContent.trim()"
        )
        self.assertIn("42.50", custom_price)

        # Base64 encoded event (?e= -> contact:update)
        b64 = (
            "P2V2ZW50PWNvbnRhY3Q6dXBkYXRlJm1lc3NhZ2U9VGl0bGU6IExldCdzIG5lZ290aWF0ZQpQbGFuOiBFbnRlcnByaXNlIHBsYW4KWW91ciBtZXNzYWdlOgo="
        )
        self.browser.navigate(self.server.url(f"/dev/events/payment/?e={b64}"))
        self.browser.wait_for(
            "(document.querySelector('#contact textarea[name=\"message\"]')?.value || '').includes('Enterprise plan')"
        )

    def test_interactive_bundles_hero_graph_react_portal_and_editor(self):
        self.browser.navigate(self.server.url("/fragments/hero/"))
        self.browser.wait_for(
            "Boolean(document.querySelector('#hero-particles-js canvas.particles-js-canvas-el'))"
        )

        self.browser.navigate(self.server.url("/fragments/graph/"))
        self.browser.wait_for(
            "Boolean(document.querySelector('#chart-graph') && document.querySelector('#chart-graph').width > 0)"
        )

        self.browser.navigate(self.server.url("/fragments/react-portal/"))
        self.browser.wait_for("Boolean(document.querySelector('#counter [data-portal] button'))")
        before_txt = self.browser.eval("document.querySelector('#counter [data-portal]').textContent")
        self.assertIn("0", before_txt)
        self.browser.eval("document.querySelector('#counter [data-portal] button').click()")
        self.browser.wait_for("document.querySelector('#counter [data-portal]').textContent.includes('1')")
        self.browser.eval("document.querySelector('#counter [data-portal] button').click()")
        self.browser.wait_for("document.querySelector('#counter [data-portal]').textContent.includes('2')")

        self.browser.navigate(self.server.url("/fragments/editor/"))
        self.browser.wait_for("Boolean(document.querySelector('#editor [data-portal] form'))")
        editor_fields = self.browser.eval(
            "document.querySelectorAll('#editor [data-portal] form input, #editor [data-portal] form label').length"
        )
        self.assertGreater(editor_fields, 0)

    def test_scroll_to_top_sidebar_and_multi_nav_search(self):
        # Scroll-to-top visibility and smooth scroll back to 0
        self.browser.navigate(self.server.url("/"))
        self.browser.wait_for("Boolean(document.querySelector('.scroll-to-top'))")
        self.assertTrue(
            self.browser.eval("document.querySelector('.scroll-to-top').classList.contains('d-none')")
        )
        self.browser.eval("window.scrollTo(0, 600); window.dispatchEvent(new Event('scroll'));")
        self.browser.wait_for("!document.querySelector('.scroll-to-top').classList.contains('d-none')")
        self.browser.eval("document.querySelector('.scroll-to-top').click()")
        self.browser.wait_for(
            "window.scrollY === 0 && document.querySelector('.scroll-to-top').classList.contains('d-none')"
        )

        # Sidebar overflow behavior
        self.browser.set_viewport(1200, 1200)
        self.browser.navigate(self.server.url("/dev/sidebar-behavior/"))
        tall = self.browser.eval(
            """(() => {
              const el = document.querySelector('#content .content-sidebar-body');
              return { client: el.clientHeight, scroll: el.scrollHeight };
            })()"""
        )
        self.assertGreaterEqual(tall["client"], tall["scroll"])

        self.browser.set_viewport(1200, 400)
        short = self.browser.eval(
            """(() => {
              const el = document.querySelector('#content .content-sidebar-body');
              return { client: el.clientHeight, scroll: el.scrollHeight };
            })()"""
        )
        self.assertLess(short["client"], short["scroll"])

        # Sticky sidebar dynamic padding adjustment on scroll (content.js)
        self.browser.set_viewport(1280, 900)
        self.browser.navigate(self.server.url("/dev/sticky/nav-sticky/"))
        self.browser.eval("window.scrollTo(0, 500); document.dispatchEvent(new Event('scroll'));")
        sticky_pad = self.browser.eval(
            "parseInt(getComputedStyle(document.querySelector('.content-sidebar .sticky-top')).paddingTop, 10)"
        )
        self.assertEqual(sticky_pad, 72)

        # Multiple navbars search isolation & outside-click clear
        self.browser.navigate(self.server.url("/dev/nav-multiple/"))
        self.browser.wait_for("Boolean(document.querySelector('#nav-1 .search-container input'))")
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#nav-1 .search-container input');
              inp.value = 'nav';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelector('#nav-1 .search-results-container').classList.contains('show') && "
            "!document.querySelector('#nav-2 .search-results-container').classList.contains('show') && "
            "document.querySelectorAll('#search-results-nav-1 .result').length > 0"
        )
        self.browser.eval("document.body.click()")
        self.browser.wait_for(
            "!document.querySelector('#nav-1 .search-results-container').classList.contains('show') && "
            "document.querySelector('#nav-1 .search-container input').value === ''"
        )
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#nav-2 .search-container input');
              inp.value = 'nav';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelector('#nav-2 .search-results-container').classList.contains('show') && "
            "!document.querySelector('#nav-1 .search-results-container').classList.contains('show') && "
            "document.querySelectorAll('#search-results-nav-2 .result').length > 0"
        )
        self.browser.eval("document.body.click()")
        self.browser.wait_for(
            "!document.querySelector('#nav-2 .search-results-container').classList.contains('show') && "
            "document.querySelector('#nav-2 .search-container input').value === ''"
        )

        # Search URL query parameter (?s=hero), <mark> highlight, and no-results state
        self.browser.navigate(self.server.url("/search/?s=hero"))
        self.browser.wait_for(
            "document.querySelector('#search-query-index')?.value === 'hero' && "
            "document.querySelectorAll('#search-results-index .result').length > 0",
            timeout=10.0,
        )
        has_mark = self.browser.eval("Boolean(document.querySelector('#search-results-index .result mark'))")
        self.assertTrue(has_mark)
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#search-query-index');
              inp.value = 'zzzznonexistentquery';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelectorAll('#search-results-index .result').length === 0 && "
            "document.querySelector('#search-results-index').textContent.includes('No matches found')"
        )

    def test_navbar_live_search_on_subpage_fetches_root_index_json(self):
        """Regression test: live search on subpages fetches root index.json instead of <subpage>/index.json."""
        self.browser.navigate(self.server.url("/about/"))
        self.browser.wait_for("Boolean(document.querySelector('#search-query-nav'))")
        self.browser.eval(
            """(() => {
              window.__xhrUrls = [];
              const origOpen = XMLHttpRequest.prototype.open;
              XMLHttpRequest.prototype.open = function(method, url, ...rest) {
                window.__xhrUrls.push(String(url));
                return origOpen.call(this, method, url, ...rest);
              };
              const inp = document.querySelector('#search-query-nav');
              inp.value = 'hero';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelectorAll('#search-results-nav .result').length > 0",
            timeout=10.0,
        )
        self.assertTrue(
            self.browser.eval("document.querySelector('.search-results-container').classList.contains('show')")
        )
        about_urls = self.browser.eval("window.__xhrUrls")
        self.assertIn("/index.json", about_urls)
        self.assertFalse(any(u.endswith("/about/index.json") for u in about_urls), about_urls)

        # Dedicated search fragment on a subpage (/fragments/search/) must also fetch /index.json
        self.browser.navigate(self.server.url("/fragments/search/"))
        self.browser.wait_for("Boolean(document.querySelector('#search-query-search'))")
        self.browser.eval(
            """(() => {
              window.__xhrUrls = [];
              const origOpen = XMLHttpRequest.prototype.open;
              XMLHttpRequest.prototype.open = function(method, url, ...rest) {
                window.__xhrUrls.push(String(url));
                return origOpen.call(this, method, url, ...rest);
              };
              const inp = document.querySelector('#search-query-search');
              inp.value = 'hero';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelectorAll('#search-results-search .result').length > 0",
            timeout=10.0,
        )
        frag_urls = self.browser.eval("window.__xhrUrls")
        self.assertIn("/index.json", frag_urls)
        self.assertFalse(any(u.endswith("/fragments/index.json") for u in frag_urls), frag_urls)

    def test_sticky_nav_sidebar_and_fallthrough_pages_in_browser(self):
        # Sticky nav vs non-sticky nav
        self.browser.navigate(self.server.url("/dev/sticky/nav-sticky/"))
        nav_pos = self.browser.eval("getComputedStyle(document.querySelector('#nav')).position")
        self.assertEqual(nav_pos, "sticky")

        self.browser.navigate(self.server.url("/dev/sticky/nav-not-sticky/"))
        nav_pos_not = self.browser.eval("getComputedStyle(document.querySelector('#nav')).position")
        self.assertNotEqual(nav_pos_not, "sticky")

        # Fragment fallthrough page + config hide = true
        self.browser.navigate(self.server.url("/dev/fragment-fallthrough/"))
        h2_color = self.browser.eval(
            "getComputedStyle(document.querySelector('#content .title-container h2')).color"
        )
        self.assertNotEqual(h2_color, "rgb(255, 0, 0)")
        self.assertIn(
            "Content fragment from Page",
            self.browser.eval("document.body.innerText"),
        )
        self.assertNotIn("If you're seeing this", self.browser.eval("document.body.innerText"))

        # Resource fallthrough images all load cleanly in browser
        for subpath in (
            "/dev/resource-fallthrough/fragment/",
            "/dev/resource-fallthrough/page/",
            "/dev/resource-fallthrough/global/",
        ):
            self.browser.navigate(self.server.url(subpath))
            img_stats = self.browser.eval(
                """(() => {
                  const imgs = Array.from(document.querySelectorAll('img'))
                    .filter(img => Boolean(img.getAttribute('src')));
                  return {
                    total: imgs.length,
                    broken: imgs
                      .filter(img => !img.complete || img.naturalWidth === 0)
                      .map(img => img.getAttribute('src')),
                  };
                })()"""
            )
            self.assertGreater(img_stats["total"], 0, f"Expected loaded images on {subpath}")
            self.assertEqual(img_stats["broken"], [], f"Broken images on {subpath}: {img_stats['broken']}")

    def test_navbar_collapse_initial_state_toggle_and_brand_link(self):
        state_js = """(() => {
          const menu = document.querySelector('#navbarCollapse');
          const btn = document.querySelector('.navbar-toggler');
          const brand = document.querySelector('.navbar-brand');
          const menuStyle = getComputedStyle(menu);
          const btnStyle = getComputedStyle(btn);
          const brandUrl = new URL(brand.href);
          return {
            hasShow: menu.classList.contains('show'),
            ariaExpanded: btn.getAttribute('aria-expanded'),
            menuDisplay: menuStyle.display,
            menuHeight: menu.getBoundingClientRect().height,
            btnDisplay: btnStyle.display,
            brandPath: brandUrl.pathname,
            brandHash: brandUrl.hash,
          };
        })()"""

        self.browser.set_viewport(375, 800)

        # Before JS runs (script execution disabled), mobile navbar must render collapsed.
        self.browser.send_cmd("Emulation.setScriptExecutionDisabled", {"value": True})
        try:
            self.browser.navigate(self.server.url("/about/"))
            no_js = self.browser.eval(state_js)
        finally:
            self.browser.send_cmd("Emulation.setScriptExecutionDisabled", {"value": False})

        self.assertFalse(no_js["hasShow"])
        self.assertEqual(no_js["ariaExpanded"], "false")
        self.assertEqual(no_js["menuDisplay"], "none")
        self.assertEqual(no_js["menuHeight"], 0)
        self.assertEqual(no_js["brandPath"], "/")
        self.assertEqual(no_js["brandHash"], "")

        # With JS enabled, toggling must work both on pages with syna-collapse.js (/) and without (/about/).
        for subpath in ("/", "/about/"):
            self.browser.navigate(self.server.url(subpath))
            initial = self.browser.eval(state_js)
            self.assertFalse(initial["hasShow"], f"Expected collapsed initial menu on {subpath}")
            self.assertEqual(initial["ariaExpanded"], "false")
            self.assertEqual(initial["menuDisplay"], "none")
            self.assertEqual(initial["menuHeight"], 0)
            self.assertEqual(initial["brandPath"], "/")
            self.assertEqual(initial["brandHash"], "")

            self.browser.eval("document.querySelector('.navbar-toggler').click()")
            opened = self.browser.eval(state_js)
            self.assertTrue(opened["hasShow"], f"Expected expanded menu after click on {subpath}")
            self.assertEqual(opened["ariaExpanded"], "true")
            self.assertEqual(opened["menuDisplay"], "block")
            self.assertGreater(opened["menuHeight"], 0)

            self.browser.eval("document.querySelector('.navbar-toggler').click()")
            closed = self.browser.eval(state_js)
            self.assertFalse(closed["hasShow"], f"Expected collapsed menu after second click on {subpath}")
            self.assertEqual(closed["ariaExpanded"], "false")
            self.assertEqual(closed["menuDisplay"], "none")
            self.assertEqual(closed["menuHeight"], 0)

        # Desktop viewport (>= 992px) must show #navbarCollapse via CSS without .show.
        self.browser.set_viewport(1280, 900)
        self.browser.navigate(self.server.url("/about/"))
        desktop = self.browser.eval(state_js)
        self.assertFalse(desktop["hasShow"])
        self.assertEqual(desktop["menuDisplay"], "flex")
        self.assertGreater(desktop["menuHeight"], 0)
        self.assertEqual(desktop["btnDisplay"], "none")


@unittest.skipUnless(_has_chromium(), "Chromium binary not found for browser E2E tests")
class MultilingualBrowserE2ETests(unittest.TestCase):
    _tmp: tempfile.TemporaryDirectory[str]
    server: LocalTestServer
    browser: ChromiumDriver

    @classmethod
    def setUpClass(cls) -> None:
        cls._tmp = tempfile.TemporaryDirectory()
        cls.addClassCleanup(cls._tmp.cleanup)
        tmp_path = Path(cls._tmp.name)
        pub_dir = tmp_path / "public"
        pub_dir.mkdir(parents=True, exist_ok=True)

        cls.server = LocalTestServer(pub_dir)
        port = cls.server.start()
        cls.addClassCleanup(cls.server.stop)

        site_dir = tmp_path / "site"
        lang_cfg = (
            "\n[outputs]\n"
            '  home = ["HTML", "JSON"]\n'
            "\n[languages]\n"
            "  [languages.en]\n"
            '    label = "English"\n'
            '    locale = "en-US"\n'
            "    weight = 1\n"
            "  [languages.de]\n"
            '    label = "Deutsch"\n'
            '    locale = "de-DE"\n'
            "    weight = 2\n"
            "  [languages.fr]\n"
            '    locale = "fr-FR"\n'
            "    weight = 3\n"
        )
        files = {
            "hugo.toml": base_config(extra=lang_cfg, base_url=f"http://127.0.0.1:{port}/"),
            "content/_global/index.md": "+++\nheadless = true\n+++\n",
            "content/_global/nav.md": '+++\nfragment = "nav"\nweight = 10\nsearch = true\n[asset]\n  text = "BRAND"\n+++\n',
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index.de.md": '+++\ntitle = "Start"\n+++\n',
            "content/_index.fr.md": '+++\ntitle = "Accueil"\n+++\n',
            "content/about/index.md": '+++\ntitle = "About"\n+++\n',
            "content/about/index.de.md": '+++\ntitle = "Ueber"\n+++\n',
            "content/about/index.fr.md": '+++\ntitle = "A propos"\n+++\n',
            "content/about/content.md": '+++\nfragment = "content"\nweight = 10\ntitle = "ABOUT_EN"\n+++\nUniqueEnglishAboutTerm\n',
            "content/about/content.de.md": '+++\nfragment = "content"\nweight = 10\ntitle = "ABOUT_DE"\n+++\nEinzigartigerDeutscherBegriff\n',
            "content/about/content.fr.md": '+++\nfragment = "content"\nweight = 10\ntitle = "ABOUT_FR"\n+++\n',
            "content/only-en/index.md": '+++\ntitle = "Only EN"\n+++\n',
            "content/only-en/content.md": '+++\nfragment = "content"\nweight = 10\ntitle = "ONLY_EN"\n+++\n',
        }
        write_files(site_dir, files)
        run_hugo(site_dir, args=["--destination", str(pub_dir)])

        cls.browser = ChromiumDriver()
        cls.addClassCleanup(cls.browser.close)
        cls.browser.start()

    def setUp(self) -> None:
        self.browser.set_viewport(1280, 900)
        self.browser.clear_errors()

    def tearDown(self) -> None:
        self.assertEqual(self.browser.exceptions, [], f"Uncaught page JS exceptions: {self.browser.exceptions}")
        self.assertEqual(self.browser.console_errors, [], f"Unexpected console.error logs: {self.browser.console_errors}")

    def test_language_switcher_stays_on_page_labels_and_hides_untranslated(self):
        self.browser.navigate(self.server.url("/about/"))
        self.browser.wait_for("Boolean(document.querySelector('.navbar-nav.mr-2'))")
        btns = self.browser.eval(
            """Array.from(document.querySelectorAll('#navbarCollapse a.btn.btn-secondary.mr-1.my-2'))
              .map(a => ({ text: a.textContent.trim(), href: a.getAttribute('href') }))"""
        )
        self.assertEqual(
            btns,
            [
                {"text": "Deutsch", "href": "/de/about/"},
                {"text": "fr", "href": "/fr/about/"},
            ],
        )

        self.browser.eval(
            "document.querySelector('#navbarCollapse a.btn.btn-secondary[href=\"/de/about/\"]').click()"
        )
        self.browser.wait_for("window.location.pathname === '/de/about/'")
        de_btns = self.browser.eval(
            """Array.from(document.querySelectorAll('#navbarCollapse a.btn.btn-secondary.mr-1.my-2'))
              .map(a => ({ text: a.textContent.trim(), href: a.getAttribute('href') }))"""
        )
        self.assertEqual(
            de_btns,
            [
                {"text": "English", "href": "/about/"},
                {"text": "fr", "href": "/fr/about/"},
            ],
        )
        self.assertIn("ABOUT_DE", self.browser.eval("document.body.innerText"))

        self.browser.navigate(self.server.url("/only-en/"))
        only_en_btns = self.browser.eval(
            "document.querySelectorAll('#navbarCollapse a.btn.btn-secondary').length"
        )
        self.assertEqual(only_en_btns, 0)

    def test_multilingual_subpage_live_search_fetches_language_index_json(self):
        self.browser.navigate(self.server.url("/de/about/"))
        self.browser.wait_for("Boolean(document.querySelector('#search-query-nav'))")
        self.browser.eval(
            """(() => {
              window.__xhrUrls = [];
              const origOpen = XMLHttpRequest.prototype.open;
              XMLHttpRequest.prototype.open = function(method, url, ...rest) {
                window.__xhrUrls.push(String(url));
                return origOpen.call(this, method, url, ...rest);
              };
              const inp = document.querySelector('#search-query-nav');
              inp.value = 'Einzigartiger';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelectorAll('#search-results-nav .result').length > 0",
            timeout=10.0,
        )
        xhr_urls = self.browser.eval("window.__xhrUrls")
        self.assertIn("/de/index.json", xhr_urls)
        self.assertFalse(any(u.endswith("/de/about/index.json") for u in xhr_urls), xhr_urls)
        results_text = self.browser.eval("document.querySelector('#search-results-nav').textContent")
        self.assertIn("Ueber", results_text)


if __name__ == "__main__":
    unittest.main(verbosity=2)
