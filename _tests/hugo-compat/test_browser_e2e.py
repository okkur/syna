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
    get_shared_chromium_driver,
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
        cls.browser = get_shared_chromium_driver()

    def setUp(self) -> None:
        self.server.captured_posts.clear()
        self.browser.send_cmd("Emulation.setScriptExecutionDisabled", {"value": False})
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
              const missingToArray = window.syna.api.toArray('nonexistent');
              const unsubMissing = window.syna.stream.unsubscribe('999999');
              const pubUnsubscribed = window.syna.stream.publish('e2e:nobody', { x: 1 });
              const scope = window.syna.api.getScope('e2escope');
              const arr = window.syna.api.toArray('e2escope');

              // Verify enabledUnsafeEvents gating and _publishHashChange base64 dispatch
              const prevUnsafe = window.syna.enabledUnsafeEvents;
              window.syna.enabledUnsafeEvents = false;
              const unsafeBlocked = window.syna.stream._publishHashChange('http://127.0.0.1/?event=e2e:unsafe&k=v');
              const b64Events = [];
              const b64Tok = window.syna.stream.subscribe('e2e:b64', (v) => b64Events.push(v));
              const b64Published = window.syna.stream._publishHashChange(
                'http://127.0.0.1/#?e=' + btoa('?event=e2e:b64&plan=starter')
              );
              await new Promise((r) => setTimeout(r, 20));
              window.syna.stream.unsubscribe(b64Tok);
              window.syna.enabledUnsafeEvents = prevUnsafe;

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
                missingToArray,
                unsubMissing,
                pubUnsubscribed,
                scope,
                arr,
                unsafeBlocked,
                b64Published,
                b64Payload: b64Events[0] || null,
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
        self.assertIsNone(res["missingToArray"])
        self.assertFalse(res["unsubMissing"])
        self.assertFalse(res["pubUnsubscribed"])
        self.assertEqual(res["scope"], {"k1": {"val": "updated"}})
        self.assertEqual(res["arr"], [{"val": "updated"}])
        self.assertFalse(res["unsafeBlocked"])
        self.assertTrue(res["b64Published"])
        self.assertEqual(res["b64Payload"], {"plan": "starter"})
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
        search_res = self.browser.eval(
            """Array.from(document.querySelectorAll('#search-results-index .result')).map(a => ({
              href: a.getAttribute('href') || '',
              title: a.querySelector('h5')?.textContent?.trim() || '',
              marks: Array.from(a.querySelectorAll('mark')).map(m => m.textContent.toLowerCase()),
            }))"""
        )
        self.assertGreater(len(search_res), 0)
        self.assertTrue(all(r["href"].startswith("http://127.0.0.1:") and len(r["title"]) > 0 for r in search_res))
        self.assertTrue(any("hero" in r["marks"] for r in search_res))

        # Clearing input on /search/ restores empty-query template
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#search-query-index');
              inp.value = '';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelector('#search-results-index').textContent.includes('Please enter a word or phrase above')"
        )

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
        nav_res = self.browser.eval(
            """({
              shown: document.querySelector('.search-results-container').classList.contains('show'),
              results: Array.from(document.querySelectorAll('#search-results-nav .result')).map(a => ({
                href: a.getAttribute('href') || '',
                marks: Array.from(a.querySelectorAll('mark')).map(m => m.textContent.toLowerCase()),
              })),
            })"""
        )
        self.assertTrue(nav_res["shown"])
        self.assertTrue(any("portfolio" in r["marks"] and "/portfolio" in r["href"].lower() for r in nav_res["results"]))

        # Clearing navbar input hides .search-results-container
        self.browser.eval(
            """(() => {
              const inp = document.querySelector('#search-query-nav');
              inp.value = '';
              inp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.assertFalse(
            self.browser.eval("document.querySelector('.search-results-container').classList.contains('show')")
        )

    def test_markdown_tables_styling_responsive_and_mobile_hiding(self):
        # Content fragment Markdown table, code example escaping, and responsive mobile hiding
        self.browser.navigate(self.server.url("/fragments/content/"))
        self.browser.wait_for("Boolean(document.querySelector('#content-table table.table.table-bordered'))")
        desktop = self.browser.eval(
            """(() => {
              const wrap = document.querySelector('#content-table .table-responsive');
              const table = wrap.querySelector('table.table.table-bordered');
              const th1 = table.querySelector('thead th:nth-child(1)');
              const th3 = table.querySelector('thead th:nth-child(3)');
              const th4 = table.querySelector('thead th:nth-child(4)');
              const td3 = table.querySelector('tbody tr:first-child td:nth-child(3)');
              const td4 = table.querySelector('tbody tr:first-child td:nth-child(4)');
              const codeEl = document.querySelector('#code-content-table details code');
              return {
                overflowX: getComputedStyle(wrap).overflowX,
                padTop: parseFloat(getComputedStyle(th1).paddingTop),
                th3Display: getComputedStyle(th3).display,
                th4Display: getComputedStyle(th4).display,
                td3Display: getComputedStyle(td3).display,
                td4Display: getComputedStyle(td4).display,
                codeText: codeEl ? codeEl.textContent : '',
                codeBtnCount: codeEl ? codeEl.querySelectorAll('a.btn').length : -1,
              };
            })()"""
        )
        self.assertEqual(desktop["overflowX"], "auto")
        self.assertGreater(desktop["padTop"], 0)
        self.assertEqual(desktop["th3Display"], "table-cell")
        self.assertEqual(desktop["th4Display"], "table-cell")
        self.assertEqual(desktop["td3Display"], "table-cell")
        self.assertEqual(desktop["td4Display"], "table-cell")
        self.assertIn("{{< button", desktop["codeText"])
        self.assertEqual(desktop["codeBtnCount"], 0)

        self.browser.set_viewport(375, 812)
        mobile = self.browser.eval(
            """(() => {
              const table = document.querySelector('#content-table table');
              return {
                th1: getComputedStyle(table.querySelector('thead th:nth-child(1)')).display,
                th2: getComputedStyle(table.querySelector('thead th:nth-child(2)')).display,
                th3: getComputedStyle(table.querySelector('thead th:nth-child(3)')).display,
                th4: getComputedStyle(table.querySelector('thead th:nth-child(4)')).display,
                td1: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(1)')).display,
                td3: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(3)')).display,
                td4: getComputedStyle(table.querySelector('tbody tr:first-child td:nth-child(4)')).display,
              };
            })()"""
        )
        self.assertEqual(mobile["th1"], "table-cell")
        self.assertEqual(mobile["th2"], "table-cell")
        self.assertEqual(mobile["td1"], "table-cell")
        self.assertEqual(mobile["th3"], "none")
        self.assertEqual(mobile["th4"], "none")
        self.assertEqual(mobile["td3"], "none")
        self.assertEqual(mobile["td4"], "none")

        # Item fragment Markdown table
        self.browser.set_viewport(1280, 900)
        self.browser.navigate(self.server.url("/fragments/item/"))
        self.browser.wait_for("Boolean(document.querySelector('#item_image-table-left .table-responsive > table.table.table-bordered'))")
        item_code = self.browser.eval(
            """(() => {
              const codeEl = document.querySelector('#code-item_image-table-left details code');
              return {
                text: codeEl ? codeEl.textContent : '',
                btnCount: codeEl ? codeEl.querySelectorAll('a.btn').length : -1,
              };
            })()"""
        )
        self.assertIn("{{< button", item_code["text"])
        self.assertEqual(item_code["btnCount"], 0)

        # Dark background contrast on content and item Markdown tables
        self.browser.navigate(self.server.url("/dev/colors/dev-content/"))
        self.browser.wait_for("Boolean(document.querySelector('#content-table-dark table'))")
        content_dark_color = self.browser.eval(
            "getComputedStyle(document.querySelector('#content-table-dark table')).color"
        )
        self.assertEqual(content_dark_color, "rgb(255, 255, 255)")

        self.browser.navigate(self.server.url("/dev/colors/dev-item/"))
        self.browser.wait_for("Boolean(document.querySelector('#item_image-table-left-dark table'))")
        item_dark_color = self.browser.eval(
            "getComputedStyle(document.querySelector('#item_image-table-left-dark table')).color"
        )
        self.assertEqual(item_dark_color, "rgb(255, 255, 255)")

        # Deprecated table fragment still renders with warning notice
        self.browser.navigate(self.server.url("/fragments/table/"))
        self.browser.wait_for("Boolean(document.querySelector('#table table.table.table-bordered'))")
        alert_text = self.browser.eval(
            "document.querySelector('.alert.alert-warning')?.textContent || ''"
        )
        self.assertIn("Deprecated", alert_text)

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
                bgImgSrc: dialog.querySelector('.modal-background-image')?.getAttribute('src') || '',
                badges: Array.from(dialog.querySelectorAll('.badge-container .badge')).map(b => b.textContent.trim()),
                contentText: dialog.querySelector('.modal-body .content')?.textContent?.trim() || '',
                contentHidden: dialog.querySelector('.modal-body .content')?.classList.contains('hidden'),
              };
            })()"""
        )
        self.assertTrue(modal_state["bodyModalOpen"])
        self.assertTrue(modal_state["isMd"])
        self.assertEqual(modal_state["title"], item_info["title"])
        self.assertEqual(modal_state["subtitle"], item_info["subtitle"])
        self.assertTrue(len(modal_state["bgImgSrc"]) > 0)
        self.assertEqual(modal_state["badges"], ["Animal", "Cat"])
        self.assertIn("Ante in nibh", modal_state["contentText"])
        self.assertFalse(modal_state["contentHidden"])

        # Clicking inside .modal-dialog must NOT dismiss the modal
        self.browser.eval("document.querySelector('.modal.show .modal-dialog .modal-body').click()")
        self.assertTrue(self.browser.eval("Boolean(document.querySelector('.modal.show'))"))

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

        # Collapsible list chevron injection + toggle + anchor click pass-through (collapse.js:16)
        self.browser.navigate(self.server.url("/docs/"))
        self.browser.wait_for(
            "Boolean(document.querySelector('[data-toggle=\"collapse\"][data-add-collapse] .fa-chevron-down'))"
        )
        list_toggle = self.browser.eval(
            """(() => {
              const titleEl = document.querySelector('[data-toggle="collapse"][data-add-collapse]');
              const target = document.querySelector(titleEl.getAttribute('data-target'));
              const before = target.classList.contains('show');
              titleEl.click();
              const afterOpen = target.classList.contains('show');
              const anchor = titleEl.querySelector('a');
              anchor.addEventListener('click', (e) => e.preventDefault(), { once: true });
              anchor.click();
              const afterAnchorClick = target.classList.contains('show');
              titleEl.click();
              const afterClose = target.classList.contains('show');
              return { before, afterOpen, afterAnchorClick, afterClose };
            })()"""
        )
        self.assertFalse(list_toggle["before"])
        self.assertTrue(list_toggle["afterOpen"])
        self.assertTrue(list_toggle["afterAnchorClick"])
        self.assertFalse(list_toggle["afterClose"])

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
        # First test HTTP 500 AJAX error path (.catch()) on contact form
        self.browser.eval("document.querySelector('#contact form').setAttribute('action', '/__submit__/contact/fail')")
        self.browser.eval("document.querySelector('#contact form button.submit-btn').click()")
        self.browser.wait_for(
            "document.querySelector('#contact form').classList.contains('error') && "
            "!document.querySelector('#contact #generic-error').classList.contains('d-none')"
        )
        self.assertEqual(self.server.captured_posts[-1]["path"], "/__submit__/contact/fail")

        # Now submit to succeeding endpoint
        self.browser.eval("document.querySelector('#contact form').setAttribute('action', '/__submit__/contact')")
        self.browser.eval("document.querySelector('#contact form button.submit-btn').click()")
        self.browser.wait_for(
            "document.querySelector('#contact form').classList.contains('success') && "
            "!document.querySelector('#contact #generic-success').classList.contains('hidden')"
        )
        self.assertEqual(self.server.captured_posts[-1]["path"], "/__submit__/contact")
        parsed_form = urllib.parse.parse_qs(self.server.captured_posts[-1]["body"])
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

        # Stripe HTTP 500 error path (.catch())
        self.browser.eval("document.querySelector('#stripe form').setAttribute('action', '/__submit__/stripe/fail')")
        self.browser.eval("document.querySelector('#stripe form button.submit-btn').click()")
        self.browser.wait_for(
            "document.querySelector('#stripe form').classList.contains('error') && "
            "!document.querySelector('#stripe #generic-error').classList.contains('d-none')"
        )

        # Stripe success path + return-form reset
        self.browser.eval("document.querySelector('#stripe form').setAttribute('action', '/__submit__/stripe')")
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
        self.browser.eval("document.querySelector('#stripe #generic-success [data-action=\"return-form\"]').click()")
        self.browser.wait_for(
            "document.querySelector('#stripe #generic-success').classList.contains('hidden') && "
            "!document.querySelector('#stripe form').classList.contains('success')"
        )

        # plan:select event selects pricing card AND triggers primary action cascade (100ms) -> #stripe update
        plan_info = self.browser.eval(
            """(() => {
              const card = document.querySelectorAll('[data-pricing-plan]')[1] || document.querySelector('[data-pricing-plan]');
              return {
                id: card?.getAttribute('data-pricing-plan') || '',
                title: card?.querySelector('h4')?.textContent?.trim() || '',
              };
            })()"""
        )
        self.assertTrue(len(plan_info["id"]) > 0 and len(plan_info["title"]) > 0)
        self.browser.eval(f"window.syna.stream.publish('plan:select', {{ plan: {json.dumps(plan_info['id'])} }})")
        self.browser.wait_for(
            f"document.querySelector('[data-pricing-plan=' + {json.dumps(plan_info['id'])} + ']')?.classList.contains('selected') && "
            f"(document.querySelector('#stripe [data-render=\"product\"]')?.textContent || '').includes({json.dumps(plan_info['title'])})"
        )

        # Stripe custom price toggle ON and back OFF on /fragments/stripe/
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
        self.browser.eval("document.querySelector('#payment-form-stripe-multi-price [data-action=\"toggle-price-change\"]').click()")
        self.browser.wait_for(
            "document.querySelector('#payment-form-stripe-multi-price input[name=\"custom_value\"]').value === 'false' && "
            "!document.querySelector('#payment-form-stripe-multi-price .price-display').classList.contains('hidden') && "
            "document.querySelector('#payment-form-stripe-multi-price .price-input').classList.contains('hidden')"
        )

        # Base64 encoded event (?e= -> contact:update) populates message and focuses name input
        b64 = (
            "P2V2ZW50PWNvbnRhY3Q6dXBkYXRlJm1lc3NhZ2U9VGl0bGU6IExldCdzIG5lZ290aWF0ZQpQbGFuOiBFbnRlcnByaXNlIHBsYW4KWW91ciBtZXNzYWdlOgo="
        )
        self.browser.navigate(self.server.url(f"/dev/events/payment/?e={b64}"))
        self.browser.wait_for(
            "(document.querySelector('#contact textarea[name=\"message\"]')?.value || '').includes('Enterprise plan') && "
            "document.activeElement === document.querySelector('#contact input[name=\"name\"]')"
        )

    def test_interactive_bundles_hero_graph_react_portal_and_editor(self):
        self.browser.navigate(self.server.url("/fragments/hero/"))
        self.browser.wait_for(
            "Boolean(document.querySelector('#hero-particles-js canvas.particles-js-canvas-el'))"
        )
        hero_styles = self.browser.eval(
            """(() => {
              const defEl = document.querySelector('#hero .header-image');
              const parEl = document.querySelector('#hero-parallax .header-image');
              const defStyle = getComputedStyle(defEl);
              const parStyle = getComputedStyle(parEl);
              return {
                defaultAttachment: defStyle.backgroundAttachment,
                hasParallaxClass: parEl.classList.contains('parallax'),
                parallaxAttachment: parStyle.backgroundAttachment,
                parallaxPosition: parStyle.backgroundPosition,
              };
            })()"""
        )
        self.assertEqual(hero_styles["defaultAttachment"], "scroll")
        self.assertTrue(hero_styles["hasParallaxClass"])
        self.assertEqual(hero_styles["parallaxAttachment"], "fixed")
        self.assertEqual(hero_styles["parallaxPosition"], "50% 50%")

        self.browser.navigate(self.server.url("/fragments/graph/"))
        self.browser.wait_for(
            "Boolean(document.querySelector('#chart-graph') && document.querySelector('#chart-graph').width > 0)"
        )
        chart_info = self.browser.eval(
            """(() => {
              const charts = window.syna.api.toArray('graphCharts') || [];
              const first = charts[0];
              return {
                count: charts.length,
                type: first?.config?.type || '',
                datasets: first?.config?.data?.datasets?.length || 0,
              };
            })()"""
        )
        self.assertGreater(chart_info["count"], 0)
        self.assertTrue(len(chart_info["type"]) > 0)
        self.assertGreater(chart_info["datasets"], 0)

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
        editor_info = self.browser.eval(
            """(() => ({
              legend: document.querySelector('#editor [data-portal] form legend')?.textContent?.trim() || '',
              hasFirstName: Boolean(document.querySelector('#editor [data-portal] #root_firstName')),
              hasLastName: Boolean(document.querySelector('#editor [data-portal] #root_lastName')),
              hasPassword: Boolean(document.querySelector('#editor [data-portal] input[type="password"]')),
              hasTel: Boolean(document.querySelector('#editor [data-portal] input[type="tel"]')),
            }))()"""
        )
        self.assertEqual(editor_info["legend"], "A registration form")
        self.assertTrue(editor_info["hasFirstName"])
        self.assertTrue(editor_info["hasLastName"])
        self.assertTrue(editor_info["hasPassword"])
        self.assertTrue(editor_info["hasTel"])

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
            menuVisibility: menuStyle.visibility,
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
        # Collapsed via max-height/visibility (display: block keeps the transition animatable).
        self.assertEqual(no_js["menuDisplay"], "block")
        self.assertEqual(no_js["menuVisibility"], "hidden")
        self.assertEqual(no_js["menuHeight"], 0)
        self.assertEqual(no_js["brandPath"], "/")
        self.assertEqual(no_js["brandHash"], "")

        # With JS enabled, toggling must work both on pages with syna-collapse.js (/) and without (/about/).
        for subpath in ("/", "/about/"):
            self.browser.navigate(self.server.url(subpath))
            initial = self.browser.eval(state_js)
            self.assertFalse(initial["hasShow"], f"Expected collapsed initial menu on {subpath}")
            self.assertEqual(initial["ariaExpanded"], "false")
            self.assertEqual(initial["menuDisplay"], "block")
            self.assertEqual(initial["menuVisibility"], "hidden")
            # Disable transitions so geometry assertions are deterministic.
            self.browser.eval(
                "(() => { const st = document.createElement('style');"
                " st.textContent = '.navbar-collapse{transition:none !important}';"
                " document.head.appendChild(st); })()"
            )
            self.assertEqual(initial["menuHeight"], 0)
            self.assertEqual(initial["brandPath"], "/")
            self.assertEqual(initial["brandHash"], "")

            self.browser.eval("document.querySelector('.navbar-toggler').click()")
            opened = self.browser.eval(state_js)
            self.assertTrue(opened["hasShow"], f"Expected expanded menu after click on {subpath}")
            self.assertEqual(opened["ariaExpanded"], "true")
            self.assertEqual(opened["menuDisplay"], "block")
            self.assertEqual(opened["menuVisibility"], "visible")
            self.assertGreater(opened["menuHeight"], 0)

            self.browser.eval("document.querySelector('.navbar-toggler').click()")
            closed = self.browser.eval(state_js)
            self.assertFalse(closed["hasShow"], f"Expected collapsed menu after second click on {subpath}")
            self.assertEqual(closed["ariaExpanded"], "false")
            self.assertEqual(closed["menuVisibility"], "hidden")
            self.assertEqual(closed["menuHeight"], 0)

        # Scroll-spy highlights matching .scroll-spy anchor when scrolling past a fragment
        self.browser.set_viewport(1280, 900)
        self.browser.navigate(self.server.url("/"))
        self.browser.wait_for("Boolean(document.querySelector('.scroll-spy'))")
        scroll_spy_res = self.browser.eval(
            """(() => {
              const target = Array.from(document.querySelectorAll('.fragment[id]')).find(
                el => el.id && el.getBoundingClientRect().top > 200
              );
              if (!target) return null;
              const spy = document.querySelector('.scroll-spy');
              const link = document.createElement('a');
              link.setAttribute('href', window.location.pathname + '#' + target.id);
              const stale = document.createElement('a');
              stale.setAttribute('href', window.location.pathname + '#other');
              stale.classList.add('active');
              spy.appendChild(link);
              spy.appendChild(stale);
              window.scrollTo(0, target.getBoundingClientRect().top + window.scrollY - 20);
              window.dispatchEvent(new Event('scroll'));
              const result = {
                targetActive: link.classList.contains('active'),
                staleCleared: !stale.classList.contains('active'),
              };
              link.remove();
              stale.remove();
              return result;
            })()"""
        )
        self.assertIsNotNone(scroll_spy_res)
        self.assertTrue(scroll_spy_res["targetActive"])
        self.assertTrue(scroll_spy_res["staleCleared"])

        # Desktop viewport (>= 992px) must show #navbarCollapse via CSS without .show,
        # and resizing an expanded mobile navbar to >= 992px must reset .show and aria-expanded="false".
        self.browser.set_viewport(375, 800)
        self.browser.navigate(self.server.url("/about/"))
        self.browser.eval("document.querySelector('.navbar-toggler').click()")
        self.assertTrue(self.browser.eval("document.querySelector('#navbarCollapse').classList.contains('show')"))
        self.browser.set_viewport(1280, 900)
        self.browser.eval("window.dispatchEvent(new Event('resize'))")
        desktop = self.browser.eval(state_js)
        self.assertFalse(desktop["hasShow"])
        self.assertEqual(desktop["ariaExpanded"], "false")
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

        cls.browser = get_shared_chromium_driver()

    def setUp(self) -> None:
        self.browser.send_cmd("Emulation.setScriptExecutionDisabled", {"value": False})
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
