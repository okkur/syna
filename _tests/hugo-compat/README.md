# Hugo compatibility regression tests

These tests use Python 3's standard library and Hugo (with Dart Sass on `PATH` or
installed in `node_modules/sass-embedded-*/dart-sass`). They do not install
dependencies, rebuild JavaScript, or use any private website. All content,
configuration, and remote API responses are synthetic.

Run the complete suite:

```sh
python3 _tests/hugo-compat/test_compatibility.py
```

Optional flags:

- `--hugo /path/to/hugo` selects a specific Hugo binary (defaults to `hugo` on `PATH`).
- `--group language|paths|css|navigation|repositories|smoke|all` reviews a single group.
- `--theme-root /path/to/syna` tests another checkout of the theme.
- `--artifacts /new/output/path` preserves generated fixtures, `command.json`,
  `build.log`, `build-result.json`, and rendered `public/` output; without it,
  temporary directories are removed after each test.

The `repositories` tests bind a short-lived HTTP server to `127.0.0.1` on an
automatically selected port. Only in the temporary fixture, they replace the
fixed GitHub API origin with this local origin, and Hugo's `[security.http]`
allowlist is restricted to that exact local endpoint. No requests are sent to
GitHub.

Coverage:

- `language`: translated page fragments, shared fallback fragments, and
  multilingual navigation.
- `paths`: default-language `_global` fallback, local precedence, headless
  `_index/index` bundles, page-bundle image resources, global fragments on
  generated 404 pages without backing files, flat `list` fragment edge cases, and
  `HUGO_DEMO_MODE` warning vs. error behavior.
- `navigation`: single-language (no language switcher) and multi-language navbar
  rendering.
- `css`: isolated `head.html` partial and full-theme Dart Sass (`css.Sass`)
  builds in development (with source maps) and production (minified and
  fingerprinted), including FontAwesome `disabled`, `pro` (`light` / `duotone`),
  and `subsets` SCSS builds.
- `repositories`: sorting, `count`, fork exclusion, `display_forks` + `allowlist`,
  empty `[]` results, HTTP `404` / `500` errors, and invalid JSON.
- `smoke`: full synthetic theme build with `HTML` and `JSON` (`index.json`)
  outputs, home/page/section fragments, global nav, a hero with an image and
  particles enabled on a generated 404 page, and generated taxonomy term pages
  without backing files.

Requirements & enforcement:

- `theme.toml` sets `min_version = "0.141.0"`, and the suite is validated with
  Hugo `0.170.1` and Dart Sass.
- Every successful build (`expected == 0`) asserts zero `WARN`, `ERROR`, or
  `deprecated` log lines in Hugo's output.
- Sites using `DEMO_MODE=true` instead of `HUGO_DEMO_MODE=true` require
  `[security.funcs] getenv = ["^HUGO_", "^CI$", "^DEMO_MODE$"]` in their Hugo
  configuration (as configured in `exampleSite/config*.toml`).
- Optional `PostCSS`, JavaScript rebuilds, legacy Cypress tests, and browser
  behavior are outside the scope of this suite.
