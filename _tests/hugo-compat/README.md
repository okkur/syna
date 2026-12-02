# Hugo compatibility regression tests

These tests use Python 3's standard library and an explicitly selected Hugo
binary (or `hugo` on `PATH`, with Dart Sass on `PATH` or installed in
`node_modules/sass-embedded-*/dart-sass`). They do not install dependencies,
rebuild JavaScript, or use any private website. All content, configuration, and
remote API responses are synthetic.

Run the complete suite:

```sh
python3 _tests/hugo-compat/test_compatibility.py --hugo /absolute/path/to/hugo
```

Use `--group language`, `paths`, `css`, `navigation`, `repositories`, or `smoke`
to review each fix separately. Use `--theme-root /path/to/unmodified/syna` to
check a regression against the original source. `--artifacts /new/output/path`
preserves generated fixtures, exact build commands, output, and build logs;
without it, temporary directories are removed at the end of each test.

The repository tests bind a short-lived HTTP server to `127.0.0.1` on an
automatically selected port. Only in the temporary fixture, they replace the
fixed GitHub API origin with this local origin. Hugo's HTTP allowlist is
restricted to that exact local endpoint. No requests are sent to GitHub.
Environments that prohibit binding or contacting localhost must allow this
group separately; such failures are environment errors, not passing tests.

Coverage:

- Language-specific page fragments, default-language global fallback, local
  precedence, the headless `_index/index` bundle, and global fragments on
  generated 404 pages that have no backing content file.
- The actual theme head partial in development and production, including Sass,
  minification, and fingerprint references. PostCSS is deliberately not enabled:
  it needs separately installed `postcss` / `postcss-cli` dependencies.
- Navigation with one and two languages.
- Repository sorting, count, fork exclusion, allowlist, empty results, HTTP
  404/500, and invalid JSON.
- A complete synthetic theme build with actual theme assets, HTML and search
  JSON, homepage and section fragments, a regular page, navigation, and a 404
  page with global navigation, a hero with an image and particles enabled,
  and the not-found fragment. A generated term page without file metadata is
  also built; this checks that it does not crash, not that it lists articles.
