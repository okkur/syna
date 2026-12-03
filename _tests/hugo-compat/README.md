# Hugo compatibility & end-to-end tests

These tests use Python 3's standard library and Hugo (with Dart Sass on `PATH` or
installed in `node_modules/sass-embedded-*/dart-sass`), plus optional headless
Chromium for interactive browser tests. They do not install dependencies,
rebuild JavaScript, or use any private website.

Run the complete suite:

```sh
yarn test:dev-compat
# or directly:
python3 _tests/hugo-compat/test_compatibility.py
```

Optional flags:

- `--hugo /path/to/hugo` selects a specific Hugo binary (defaults to `hugo` on `PATH`).
- `--group language|paths|css|navigation|repositories|smoke|architecture|partials|browser|all` runs a subset.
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
  configurable language labels, isolated/full-theme Dart Sass CSS builds
  including `[params.colors]` theme overrides and FontAwesome `disabled`, `pro`
  (`light` / `duotone`), and `subsets` SCSS builds, GitHub repository API
  handling/sorting/rendering/error reporting, `404.html` + balanced HTML +
  taxonomy term pages without backing content files, `index.json` schema, and
  dev colors/alignments generator unit & byte-parity tests via
  `_tests/lib/dev-generator.js` (`--root` / `--out`)).
- `architecture` ([test_architecture.py](test_architecture.py)): Fragment
  fallthrough precedence, `hide = true` vs `disabled = true`, deep section
  inheritance, `config` fragment overrides, multilingual branch fallthrough,
  3-tier image resource resolution and `.Fill` resizing, subitem ordering,
  scoped DOM slot injection (`in_slot = true`), and modular list pagination,
  `count` slicing, collapsible DOM attributes, and `index.json` filtering tests.
- `partials` ([test_partials.py](test_partials.py)): Chrome (`head.html`,
  `js.html`), `_analytics/matomo.html` (`_analytics/piwik.html`),
  `extra/grid-css.html`, helper partials (`config.html`, `deprecation-warning.html`,
  `empty-subpath.html`, `warning.html`, `publish-date.html`, `categories.html`,
  `text-color.html`), and modular tests for all 26 fragment partials (including
  cross-page and `index.md` `toc`).
- `browser` ([test_browser_e2e.py](test_browser_e2e.py)): Uses a process-cached
  offline build of `exampleSite` (`helpers.get_shared_offline_example_site()`,
  with `config-dev.toml`, `enableGitInfo = false`, and local Stripe/GitHub
  mocks) plus a multilingual test site to test interactive JS bundles
  (including offline AJAX POST verification for contact & Stripe forms,
  `plan:select`, modal open/dismiss/backdrop close, FAQ & list collapse,
  scroll-to-top, sidebar overflow & sticky padding, multi-nav search isolation,
  `?s=` search highlighting & no-matches state, and language switching) in
  headless Chromium (`/usr/bin/chromium`, automatically skipped if unavailable),
  enforcing zero uncaught JS exceptions and zero `console.error` calls.

Tracked pre-existing theme regressions (`@unittest.expectedFailure`):

1. `layouts/partials/helpers/fragments.html:94-96` (`test_intermediate_section_dir_without_index_global_fallthrough`)
2. `layouts/partials/helpers/fragments.html:123-125` (`test_multilingual_leaf_bundle_untranslated_fragment_fallback`)
3. `layouts/partials/helpers/fragments.html:196` (`test_config_directory_bundle_overrides_global_flat_config`)
4. `layouts/partials/fragments/toc.html:61` (`test_toc_preserves_section_id`)
   and `layouts/partials/fragments/repositories_github.html:25` (`test_repositories_github_preserves_section_id`)
5. `layouts/partials/fragments/toc.html:60` (`test_toc_omitted_when_only_out_of_range_headings_exist`)
6. `layouts/partials/helpers/slot.html:2` (`test_slot_with_host_directory_bundle`)
7. `assets/js/search.js:51` (`test_navbar_live_search_on_subpage_fetches_root_index_json`)

Requirements & enforcement:

- `theme.toml` sets `min_version = "0.141.0"`, and the suite is validated with
  Hugo `0.170.1` and Dart Sass.
- Every successful build asserts zero `WARN`, `ERROR`, or `deprecated` log lines
  in Hugo's output.
- Sites using `DEMO_MODE=true` instead of `HUGO_DEMO_MODE=true` require
  `[security.funcs] getenv = ["^HUGO_", "^CI$", "^DEMO_MODE$"]` in their Hugo
  configuration (as configured in `exampleSite/config*.toml`).
