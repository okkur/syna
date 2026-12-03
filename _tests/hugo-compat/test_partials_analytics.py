#!/usr/bin/env python3
"""Tests for Syna analytics partials: _analytics/matomo.html and _analytics/piwik.html."""

from __future__ import annotations

import sys
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from helpers import (  # noqa: E402
    assert_balanced_html,
    built_site,
    parse_html,
)

_MINIMAL_SITE = {
    "assets/scripts/syna-head.js": "window.syna=window.syna||{};\n",
    "content/_index.md": '+++\ntitle = "Home"\n+++\n',
    "content/_index/index.md": "+++\nheadless = true\n+++\n",
    "content/_index/hero.md": '+++\nfragment = "hero"\nweight = 10\ntitle = "MATOMO"\n+++\n',
}


class AnalyticsPartialsTests(unittest.TestCase):
    def _build_html(self, extra_config: str = "") -> str:
        with built_site(_MINIMAL_SITE, extra_config=extra_config, minimal_assets=True) as (_, public, _):
            html = (public / "index.html").read_text(encoding="utf-8")
            assert_balanced_html(html, "analytics/index.html")
            return html

    def test_matomo_defaults_sri_domains_noscript_and_privacy_order(self):
        cfg = (
            "\n[params.analytics.matomo]\n"
            '  url = "https://analytics.example.test/"\n'
            "  id = 7\n"
            '  domain = "*.example.test"\n'
            '  hash = "sha256-deadbeef"\n'
        )
        html = self._build_html(cfg)
        self.assertIn('var u="https:\\/\\/analytics.example.test/";', html)
        self.assertIn("_paq.push(['setTrackerUrl', u+'matomo.php']);", html)
        self.assertRegex(html, r"_paq\.push\(\['setSiteId',\s*7\s*\]\);")
        self.assertIn("g.src=u+'matomo.js';", html)
        self.assertNotIn("piwik.js", html)
        self.assertNotIn("piwik.php", html)
        self.assertNotIn("//matomo.php", html)
        self.assertIn('g.integrity="sha256-deadbeef";', html)
        self.assertIn('g.crossorigin="anonymous";', html)
        self.assertIn('_paq.push(["setCookieDomain", "*.example.test"]);', html)
        self.assertIn('_paq.push(["setDomains", ["*.example.test"]]);', html)
        self.assertIn("_paq.push(['enableLinkTracking']);", html)

        # Verify <noscript> tracking pixel DOM attributes
        dom = parse_html(html)
        noscript = dom.root.find_one(tag="noscript")
        self.assertIsNotNone(noscript)
        pixel = noscript.find_one(tag="img")
        self.assertIsNotNone(pixel)
        self.assertEqual(pixel.attrs.get("src"), "https://analytics.example.test/matomo.php?idsite=7")
        self.assertEqual(pixel.attrs.get("alt"), "")
        self.assertEqual(pixel.attrs.get("style"), "border:0;")

        # Default GDPR / cookieless & DNT must precede setCookieDomain and trackPageView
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

    def test_piwik_fallback_and_matomo_precedence(self):
        # Legacy [params.analytics.piwik] fallback even with empty [params.analytics.matomo]
        piwik_cfg = (
            "\n[params.analytics.matomo]\n"
            "\n[params.analytics.piwik]\n"
            '  url = "https://analytics.example.test"\n'
            "  id = 7\n"
        )
        html = self._build_html(piwik_cfg)
        self.assertIn("g.src=u+'matomo.js';", html)
        self.assertIn("_paq.push(['setTrackerUrl', u+'matomo.php']);", html)
        self.assertRegex(html, r"_paq\.push\(\['setSiteId',\s*7\s*\]\);")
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
        both_html = self._build_html(both_cfg)
        self.assertRegex(both_html, r"_paq\.push\(\['setSiteId',\s*11\s*\]\);")
        self.assertIn("https://matomo.example.test/matomo.php?idsite=11", both_html)
        self.assertNotIn("piwik.example.test", both_html)
        self.assertEqual(both_html.count("_paq.push(['trackPageView']);"), 1)

    def test_custom_and_split_tracker_script_filenames(self):
        cases = [
            (
                "legacy_piwik_filename",
                '\n[params.analytics.piwik]\n  url = "https://analytics.example.test"\n  id = 7\n  filename = "piwik"\n',
                "piwik.php",
                "piwik.js",
            ),
            (
                "suffix_normalized_filename",
                '\n[params.analytics.matomo]\n  url = "https://analytics.example.test"\n  id = 7\n  filename = "stats.js"\n',
                "stats.php",
                "stats.js",
            ),
            (
                "split_tracker_script_filename",
                (
                    '\n[params.analytics.matomo]\n  url = "https://analytics.example.test"\n  id = 7\n'
                    '  tracker_filename = "collect.php"\n  script_filename = "app.js"\n'
                ),
                "collect.php",
                "app.js",
            ),
            (
                "split_php_js_filename_aliases",
                (
                    '\n[params.analytics.matomo]\n  url = "https://analytics.example.test"\n  id = 7\n'
                    '  php_filename = "hit.php"\n  js_filename = "tracker.js"\n'
                ),
                "hit.php",
                "tracker.js",
            ),
        ]
        for label, cfg, tracker, script in cases:
            with self.subTest(case=label):
                html = self._build_html(cfg)
                self.assertIn(f"_paq.push(['setTrackerUrl', u+'{tracker}']);", html)
                self.assertIn(f"g.src=u+'{script}';", html)
                self.assertIn(f"https://analytics.example.test/{tracker}?idsite=7", html)
                if label == "legacy_piwik_filename":
                    self.assertNotIn("matomo.js", html)
                    self.assertNotIn("matomo.php", html)

    def test_privacy_flag_opt_outs_and_aliases(self):
        cases = [
            ("disable_cookies_false", "matomo", "  disable_cookies = false\n", False, True),
            ("disablecookies_alias_false", "matomo", "  disablecookies = false\n", False, True),
            ("dnt_false", "matomo", "  disable_cookies = true\n  dnt = false\n", True, False),
            ("do_not_track_false", "piwik", "  disable_cookies = false\n  do_not_track = false\n", False, False),
            ("donottrack_alias_false", "matomo", "  donottrack = false\n", True, False),
            ("set_do_not_track_alias_false", "matomo", "  set_do_not_track = false\n", True, False),
            ("setdonottrack_alias_false", "matomo", "  setdonottrack = false\n", True, False),
        ]
        for label, section, flags, expect_cookies, expect_dnt in cases:
            with self.subTest(case=label):
                cfg = (
                    f"\n[params.analytics.{section}]\n"
                    '  url = "https://analytics.example.test"\n'
                    "  id = 7\n"
                    f"{flags}"
                )
                html = self._build_html(cfg)
                self.assertIn("_paq.push(['trackPageView']);", html)
                self.assertRegex(html, r"_paq\.push\(\['setSiteId',\s*7\s*\]\);")
                if expect_cookies:
                    self.assertIn("_paq.push(['disableCookies']);", html)
                else:
                    self.assertNotIn("_paq.push(['disableCookies']);", html)
                if expect_dnt:
                    self.assertIn("_paq.push(['setDoNotTrack', true]);", html)
                else:
                    self.assertNotIn("_paq.push(['setDoNotTrack', true]);", html)

    def test_analytics_disabled_when_unconfigured_or_missing_url_or_id(self):
        cases = [
            ("absent", ""),
            (
                "privacy_flags_only",
                "\n[params.analytics.matomo]\n  disable_cookies = true\n  dnt = true\n"
                "\n[params.analytics.piwik]\n  disable_cookies = true\n  dnt = true\n",
            ),
            ("missing_id", '\n[params.analytics.matomo]\n  url = "https://analytics.example.test"\n'),
            ("missing_url", "\n[params.analytics.matomo]\n  id = 7\n"),
        ]
        for label, cfg in cases:
            with self.subTest(case=label):
                html = self._build_html(cfg)
                self.assertNotIn("matomo.js", html)
                self.assertNotIn("piwik.js", html)
                self.assertNotIn("_paq", html)


if __name__ == "__main__":
    unittest.main(verbosity=2)
