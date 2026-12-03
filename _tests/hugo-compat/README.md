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
  PR #900 regression checks (multilingual fragments, `_global` fallback,
  multilingual navbar current-page translation links, active-language exclusion,
  untranslated-page hiding, subpath URLs, configurable language labels,
  isolated/full-theme Dart Sass CSS builds including FontAwesome `disabled`,
  `pro` (`light` / `duotone`), and `subsets` SCSS builds, GitHub repository API
  handling and error reporting, `404.html` + taxonomy term pages without backing
  content files, and `index.json`).
- `architecture` ([test_architecture.py](test_architecture.py)): Fragment
  fallthrough precedence, `hide = true` vs `disabled = true`, deep section
  inheritance, `config` fragment overrides, multilingual branch fallthrough,
  3-tier image resource resolution and `.Fill` resizing, subitem ordering,
  slots, and list pagination vs `count` slicing.
- `partials` ([test_partials.py](test_partials.py)): Chrome (`head.html`,
  `js.html`), `_analytics/matomo.html` (`_analytics/piwik.html`), `extra/grid-css.html`, helper partials,
  and all 26 fragment partials.
- `browser` ([test_browser_e2e.py](test_browser_e2e.py)): Builds a temporary
  offline copy of `exampleSite` (with `config-dev.toml`, `enableGitInfo = false`,
  and local Stripe/GitHub mocks) plus a multilingual test site and tests
  interactive JS bundles and language switching in headless Chromium
  (`/usr/bin/chromium`, automatically skipped if unavailable).

Tracked pre-existing theme regressions (`@unittest.expectedFailure`):

1. `layouts/partials/helpers/fragments.html:94-96` (`test_intermediate_section_dir_without_index_global_fallthrough`)
2. `layouts/partials/helpers/fragments.html:123-125` (`test_multilingual_leaf_bundle_untranslated_fragment_fallback`)
3. `layouts/partials/helpers/fragments.html:196` (`test_config_directory_bundle_overrides_global_flat_config`)
4. `layouts/partials/fragments/toc.html:61` (`test_toc_preserves_section_id`)
   and `layouts/partials/fragments/repositories_github.html:25` (`test_repositories_github_preserves_section_id`)
5. `layouts/partials/fragments/toc.html:60` (`test_toc_omitted_when_only_out_of_range_headings_exist`)
6. `layouts/partials/helpers/slot.html:2` (`test_slot_with_host_directory_bundle`)

Requirements & enforcement:

- `theme.toml` sets `min_version = "0.141.0"`, and the suite is validated with
  Hugo `0.170.1` and Dart Sass.
- Every successful build asserts zero `WARN`, `ERROR`, or `deprecated` log lines
  in Hugo's output.
- Sites using `DEMO_MODE=true` instead of `HUGO_DEMO_MODE=true` require
  `[security.funcs] getenv = ["^HUGO_", "^CI$", "^DEMO_MODE$"]` in their Hugo
  configuration (as configured in `exampleSite/config*.toml`).
