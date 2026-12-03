#!/usr/bin/env python3
"""Headless Chromium CDP E2E tests against an offline built copy of exampleSite."""

from __future__ import annotations

import shutil
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    DEFAULT_CHROMIUM,
    ChromiumDriver,
    LocalTestServer,
    base_config,
    get_theme_root,
    run_hugo,
    write_files,
)


def _has_chromium() -> bool:
    p = Path(DEFAULT_CHROMIUM)
    return p.is_file() or shutil.which(DEFAULT_CHROMIUM) is not None


@unittest.skipUnless(_has_chromium(), "Chromium binary not found for browser E2E tests")
class SynaBrowserE2ETests(unittest.TestCase):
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

        theme_root = get_theme_root()
        site_dir = tmp_path / "exampleSite"
        shutil.copytree(theme_root / "exampleSite", site_dir)

        gh_tpl = (theme_root / "layouts/partials/fragments/repositories_github.html").read_text(encoding="utf-8")
        gh_tpl = gh_tpl.replace(
            "https://api.github.com/users/%s/repos",
            f"http://127.0.0.1:{port}/__mock__/github/users/%s/repos",
        )
        stripe_tpl = (theme_root / "layouts/partials/fragments/stripe.html").read_text(encoding="utf-8")
        stripe_tpl = stripe_tpl.replace("https://js.stripe.com/v3/", "/__mock__/stripe.js").replace(
            "https://js.stripe.com/v3",
            "/__mock__/stripe.js",
        )

        frag_dir = site_dir / "layouts" / "partials" / "fragments"
        frag_dir.mkdir(parents=True, exist_ok=True)
        (frag_dir / "repositories_github.html").write_text(gh_tpl, encoding="utf-8")
        (frag_dir / "stripe.html").write_text(stripe_tpl, encoding="utf-8")

        override_cfg = tmp_path / "test-override.toml"
        override_cfg.write_text(
            f'baseURL = "http://127.0.0.1:{port}/"\n'
            f'theme = "{theme_root.name}"\n'
            'canonifyURLs = false\n'
            'relativeURLs = false\n'
            'enableGitInfo = false\n'
            '[security.http]\n'
            '  urls = ["^http://127\\\\.0\\\\.0\\\\.1:[0-9]+/"]\n',
            encoding="utf-8",
        )

        run_hugo(
            site_dir,
            args=["--config", f"{site_dir / 'config-dev.toml'},{override_cfg}", "--destination", str(pub_dir)],
            extra_env={"HUGO_DEMO_MODE": "true"},
        )

        cls.browser = ChromiumDriver()
        cls.addClassCleanup(cls.browser.close)
        cls.browser.start()

    def setUp(self) -> None:
        self.browser.set_viewport(1280, 900)
        self.browser.clear_errors()

    def tearDown(self) -> None:
        self.assertEqual(self.browser.exceptions, [], f"Uncaught page JS exceptions: {self.browser.exceptions}")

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

              window.syna.api.register('e2escope', 'k1', { val: 'initial' });
              const initial = window.syna.api.get('e2escope', 'k1');
              window.syna.api.update('e2escope', 'k1', { val: 'updated' });
              const updated = window.syna.api.get('e2escope', 'k1');
              const scope = window.syna.api.getScope('e2escope');
              const arr = window.syna.api.toArray('e2escope');

              const tpl = '<span>Hello ${name}</span>';
              const rendered = window.syna.api.renderTemplate(tpl, { name: 'Syna' });

              return {
                eventsLen: events.length,
                firstEventCount: events[0] && events[0].count,
                initialVal: initial && initial.val,
                updatedVal: updated && updated.val,
                hasScopeKey: Boolean(scope && scope.k1),
                isArr: Array.isArray(arr) && arr.length > 0,
                rendered: rendered,
              };
            })()"""
        )
        self.assertEqual(res["eventsLen"], 1)
        self.assertEqual(res["firstEventCount"], 1)
        self.assertEqual(res["initialVal"], "initial")
        self.assertEqual(res["updatedVal"], "updated")
        self.assertTrue(res["hasScopeKey"])
        self.assertTrue(res["isArr"])
        self.assertIn("Hello Syna", res["rendered"])

    def test_jq_helpers_dom_and_form_serialization(self):
        self.browser.navigate(self.server.url("/dev/js-helpers/jq-helpers/"))
        self.browser.wait_for("typeof window.jqHelpers === 'function'")
        res = self.browser.eval(
            """(() => {
              const $ = window.jqHelpers;
              const node = $('#empty-content h2');
              node.addClass('e2e-cls').attr('data-e2e', 'v1');
              const hasClsBefore = node.$nodes[0].classList.contains('e2e-cls');
              const attrVal = node.attr('data-e2e');
              node.removeClass('e2e-cls').removeAttr('data-e2e');
              const hasClsAfter = node.$nodes[0].classList.contains('e2e-cls');

              const f = document.createElement('form');
              f.innerHTML = '<input name="alpha" value="1"><input name="beta" value="two">';
              document.body.appendChild(f);
              const qStr = $(f).serialize();
              const qJson = $(f).serialize(true);
              f.remove();
              return { hasClsBefore, attrVal, hasClsAfter, qStr, qJson };
            })()"""
        )
        self.assertTrue(res["hasClsBefore"])
        self.assertEqual(res["attrVal"], "v1")
        self.assertFalse(res["hasClsAfter"])
        self.assertIn("alpha=1", res["qStr"])
        self.assertEqual(res["qJson"], '{"alpha":"1","beta":"two"}')

    def test_general_dropdown_and_button_group_controls(self):
        self.browser.navigate(self.server.url("/dev/js-helpers/general/"))
        self.browser.wait_for("Boolean(document.querySelector('#dropdown .dropdown-toggle'))")
        self.browser.eval("document.querySelector('#dropdown .dropdown-toggle').click()")
        self.browser.wait_for(
            "document.querySelector('#dropdown .currency-menu').classList.contains('show')"
        )
        self.browser.eval(
            "document.querySelector('#dropdown .currency-menu .dropdown-item:nth-child(2)').click()"
        )
        toggle_val = self.browser.eval(
            "document.querySelector('#dropdown .dropdown-toggle').getAttribute('data-value') || "
            "document.querySelector('#dropdown .dropdown-toggle').textContent.trim()"
        )
        self.assertTrue(toggle_val)

        self.browser.eval("document.querySelectorAll('#button-group .btn-group .btn')[1].click()")
        active_cnt = self.browser.eval(
            "document.querySelectorAll('#button-group .btn-group .btn.active').length"
        )
        self.assertEqual(active_cnt, 1)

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
        self.browser.eval("document.querySelector('.portfolio-item.has-modal').click()")
        self.browser.wait_for("Boolean(document.querySelector('.modal.show'))")
        modal_title = self.browser.eval(
            "document.querySelector('.modal.show .modal-title, .modal.show h5, .modal.show h4')?.textContent?.trim() || ''"
        )
        self.assertTrue(len(modal_title) > 0)
        self.browser.eval(
            "document.querySelector('.modal.show .close, .modal.show [data-dismiss]')?.click()"
        )

        self.browser.navigate(self.server.url("/fragments/faq/"))
        self.browser.wait_for("Boolean(document.querySelector('[data-toggle=\"collapse\"]'))")
        self.browser.eval("document.querySelector('[data-toggle=\"collapse\"]').click()")
        self.browser.wait_for("document.querySelectorAll('.collapse.show').length > 0")
        self.browser.eval("document.querySelector('.faq [data-toggle=\"collapse\"]').click()")
        self.browser.wait_for("document.querySelectorAll('.faq .collapse.show').length > 0")

    def test_contact_validation_and_payment_url_events(self):
        # Contact form client validation
        self.browser.navigate(self.server.url("/fragments/contact/"))
        self.browser.wait_for(
            "document.querySelector('#contact form button.submit-btn')?.disabled === true"
        )
        self.browser.eval(
            """(() => {
              const nameInp = document.querySelector('#contact input[name="name"]');
              nameInp.value = '';
              nameInp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "document.querySelector('#name-error')?.classList.contains('has-error') && "
            "document.querySelector('#contact input[name=\"name\"]')?.classList.contains('error')"
        )
        self.browser.eval(
            """(() => {
              const nameInp = document.querySelector('#contact input[name="name"]');
              nameInp.value = 'Alice Tester';
              nameInp.dispatchEvent(new Event('input', { bubbles: true }));
            })()"""
        )
        self.browser.wait_for(
            "!document.querySelector('#name-error')?.classList.contains('has-error') && "
            "document.querySelector('#contact input[name=\"name\"]')?.classList.contains('valid')"
        )

        # Payment URL query event (pricing:change -> stripe)
        self.browser.navigate(
            self.server.url(
                "/dev/events/payment/?event=pricing:change&product=Starting%20plan&price=$9.99/mo&currency=usd"
            )
        )
        self.browser.wait_for("Array.isArray(window.__stripeCalls) && window.__stripeCalls.length >= 2")
        price_val = self.browser.eval(
            "document.querySelector('#stripe .price-display')?.textContent?.trim() || ''"
        )
        self.assertIn("$9.99/mo", price_val)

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
        self.browser.eval("document.querySelector('#counter [data-portal] button').click()")
        self.browser.wait_for(
            f"document.querySelector('#counter [data-portal]').textContent !== {before_txt!r}"
        )

        self.browser.navigate(self.server.url("/fragments/editor/"))
        self.browser.wait_for("Boolean(document.querySelector('#editor [data-portal] form'))")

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
            "content/_global/nav.md": '+++\nfragment = "nav"\nweight = 10\n[asset]\n  text = "BRAND"\n+++\n',
            "content/_index.md": '+++\ntitle = "Home"\n+++\n',
            "content/_index.de.md": '+++\ntitle = "Start"\n+++\n',
            "content/_index.fr.md": '+++\ntitle = "Accueil"\n+++\n',
            "content/about/index.md": '+++\ntitle = "About"\n+++\n',
            "content/about/index.de.md": '+++\ntitle = "Ueber"\n+++\n',
            "content/about/index.fr.md": '+++\ntitle = "A propos"\n+++\n',
            "content/about/content.md": '+++\nfragment = "content"\nweight = 10\ntitle = "ABOUT_EN"\n+++\n',
            "content/about/content.de.md": '+++\nfragment = "content"\nweight = 10\ntitle = "ABOUT_DE"\n+++\n',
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


if __name__ == "__main__":
    unittest.main(verbosity=2)
