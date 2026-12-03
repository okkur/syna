# Hugo compatibility & end-to-end tests

These tests use Python 3's standard library and Hugo (no Dart Sass required),
plus optional headless Chromium for interactive browser tests. They do not
install dependencies, rebuild JavaScript, or use any private website.

Run the complete suite:

```sh
make test-compat
# or directly:
python3 _tests/hugo-compat/test_compatibility.py
```

Optional flags:

- `--hugo /path/to/hugo` selects a specific Hugo binary (defaults to `hugo` on `PATH`).
- `--group language|paths|css|navigation|repositories|smoke|architecture|partials|partials-chrome|partials-analytics|partials-helpers|partials-layout|partials-content|partials-interactive|browser|all` runs a subset.
- `--theme-root /path/to/syna` tests another checkout of the theme.
- `--artifacts /new/output/path` preserves generated fixtures, `command.json`,
  `build.log`, `build-result.json`, and rendered `public/` output; without it,
  temporary directories are removed after each test.

The `repositories` and `browser` tests bind a short-lived HTTP server to
`127.0.0.1` on an automatically selected port. Only in temporary fixtures, they
redirect GitHub API and Stripe script URLs to local mock endpoints, with Hugo's
`[security.http]` allowlist restricted to `127.0.0.1`. No external network
requests are sent.

Coverage:

- `language`, `paths`, `css`, `navigation`, `repositories`, `smoke`
  ([test_compatibility.py](test_compatibility.py)): Core Hugo compatibility and
  PR #900 regression checks (multilingual fragments, all 7 i18n locale files
  validation, `_global` fallback, multilingual navbar current-page translation
  links, active-language exclusion, untranslated-page hiding, subpath URLs,
  configurable language labels, isolated/full-theme plain CSS builds (with
  `sass` absent from `PATH`) including `[params.colors]` CSS custom property
  and YIQ contrast overrides, `assets/styles/custom.css`, and FontAwesome
  `disabled`, `pro` (`light` / `duotone` with `../webfonts/` normalization),
  and `subsets` CSS builds, GitHub repository API
  handling/sorting/rendering/error reporting, `404.html` + balanced HTML +
  taxonomy term pages without backing content files, `index.json` schema, and
  dev colors/alignments generator unit & byte-parity tests via
  `_tests/cmd/devgen` (`--root` / `--out`)).
- `architecture` ([test_architecture.py](test_architecture.py)): Fragment
  fallthrough precedence, `hide = true` vs `disabled = true`, deep section
  inheritance, `config` fragment overrides, multilingual branch fallthrough,
  3-tier image resource resolution and `.Fill` resizing, subitem ordering,
  scoped DOM slot injection (`in_slot = true`), and modular list pagination,
  `count` slicing, collapsible DOM attributes, and `index.json` filtering tests.
- `partials` (split into 6 standalone-runnable files):
  - `partials-chrome` ([test_partials_chrome.py](test_partials_chrome.py)):
    `head.html` (dev/prod Sass, favicons & fallbacks, `unsafeEvents`, `author`
    meta, title `·` separator, social/description guards), `js.html` (`async`/
    `defer`, `window.synaPortals` guard), `extra/grid-css.html`, `baseof.html`,
    and `404.html` doctype/balance checks.
  - `partials-analytics` ([test_partials_analytics.py](test_partials_analytics.py)):
    `_analytics/matomo.html` and `_analytics/piwik.html` (defaults, SRI,
    `<noscript>` pixel attributes, DNT/cookieless ordering, all privacy &
    filename aliases, matomo-over-piwik precedence, disabled guards).
  - `partials-helpers` ([test_partials_helpers.py](test_partials_helpers.py)):
    `warning.html` (`HUGO_DEMO_MODE` & `DEMO_MODE` + `debug` toggle),
    `deprecation-warning.html` (parsed JSON messages), `container.html` custom
    `padding`, `empty-subpath.html` across all 5 collection fragments,
    `config.html` head/body/icon/inline-HTML placement, `section-header.html` &
    `page-title.html` fallback, `publish-date.html` (`Lastmod`, `date_format`,
    `badge=false`), `categories.html`, `text-color.html`, and `pagination.html`
    sliding window + `(current)` sr-only.
  - `partials-layout` ([test_partials_layout_fragments.py](test_partials_layout_fragments.py)):
    `nav` (menus, dropdowns, sticky, `repo_button`, `[[buttons]]`, breadcrumbs,
    SVG `.scroll-to-top`), `hero` (asset vs text-only, `title_page`, parsed
    `config.json` particles), `header`, `buttons`, `config`, `footer`,
    `copyright`, `404`, and cross-fragment `target`/`rel` security attributes.
  - `partials-content` ([test_partials_content_fragments.py](test_partials_content_fragments.py)):
    `content`, `toc`, `list`, `item`, `items`, `member`, `portfolio`, `pricing`,
    `faq`, and `table`, plus Markdown table render hook, `button`/`icon`/`hide-on-mobile`/`align` shortcodes with Goldmark `unsafe = false`, and `table`/`item` `rows` deprecation messages.
  - `partials-interactive` ([test_partials_interactive_fragments.py](test_partials_interactive_fragments.py)):
    `contact` (standard, Netlify, reCAPTCHA, custom & hidden fields), `stripe`
    (all 3 valid modes + invalid-config error), `search`, `editor` (parsed
    `ui.json` & `schema.json`), `react-portal`, `embed`, `graph` (parsed
    `config.json`), and `repositories_github`.
- `browser` ([test_browser_e2e.py](test_browser_e2e.py)): Uses a process-cached
  offline build of `exampleSite` (`helpers.get_shared_offline_example_site()`)
  and a shared headless Chromium CDP driver (`helpers.get_shared_chromium_driver()`)
  plus a multilingual test site to test interactive JS bundles (including
  Contact & Stripe HTTP 200 and HTTP 500 `.catch()` AJAX paths, `plan:select`
  -> `#stripe` cascade, modal content/labels/inner-click/dismiss/backdrop close,
  FAQ & `/docs/` collapsible list toggles, `scroll-to-top` & `scroll-spy`,
  sidebar overflow & sticky padding, mobile navbar resize auto-close, multi-nav
  search isolation, subpage & multilingual live search `index.json` resolution,
  `?s=` search highlighting & empty/no-matches states, `graphCharts`, JSONSchema
  editor fields, and language switching), enforcing zero uncaught JS exceptions
  and zero `console.error` calls.

Requirements & enforcement:

- `theme.toml` sets `min_version = "0.141.0"`, and the suite is validated with
  Hugo `0.170.1` (without Dart Sass).
- Every successful build asserts zero `WARN`, `ERROR`, or `deprecated` log lines
  in Hugo's output.
- Sites using `DEMO_MODE=true` instead of `HUGO_DEMO_MODE=true` require
  `[security.funcs] getenv = ["^HUGO_", "^CI$", "^DEMO_MODE$"]` in their Hugo
  configuration (as configured in `exampleSite/config*.toml`).
