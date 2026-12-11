# Syna Agent Requirements

Follow these requirements for every change in this repository.

## 1. Commits, Issues & PRs

- Keep each feature or bug fix in a **separate, atomic commit** using conventional commit prefixes (`feat(<scope>): ...`, `fix(<scope>): ...`, `docs(<scope>): ...`, `chore(<scope>): ...`).
- Close every resolved GitHub issue or superseded PR in the commit trailer using `Closes #<num>` (one trailer per issue/PR).
- Keep changes minimal and focused. Ask for clarification before implementing ambiguous requirements.

## 2. Architecture & Hygiene Invariants

- **Plain CSS & Hugo `js.Build` only**: Do not reintroduce Node, Webpack, or Dart Sass. Place shared tokens in `assets/styles/tokens.css`, fragment-specific styles in `assets/styles/syna/<fragment>.css` (loaded conditionally only on pages using that fragment), and fragment scripts in `assets/js/` registered via `.page_scratch.Add "js"`.
- **No soft-deprecated Hugo APIs in `layouts/`** (enforced by `_tests/repo_hygiene_test.go`):
  - Use `.Language.Name` / `.Language.Locale` — never `.Language.Lang`.
  - Use `.Store` / `.page_scratch` — never `.Scratch` (except in shortcode helpers where required).
- **Vanity URLs** (enforced by `_tests/repo_hygiene_test.go`): Use `https://syna.okkur.org` vanity URLs in `README.md`, `CONTRIBUTING.md`, `SUPPORT.md`, `.seed-config.yaml`, `.github/ISSUE_TEMPLATE/*`, and `exampleSite/content/**` instead of `https://github.com/okkur/syna` (`CHANGELOG.md` issue/PR links are exempt).
- **Version parity** (enforced by `_tests/version_test.go`): Keep `VERSION`, `exampleSite/config.toml`, `exampleSite/config-dev.toml`, `.seed-config.yaml`, `hugo.toml`, `theme.toml`, and `.github/workflows/e2e.yml` in sync when updating release or minimum Hugo versions.
- **Accessibility & HTML5**: Emit valid HTML5 (unique IDs when multiple instances of a fragment appear on one page, no `<style>` inside `<noscript>` in `<body>`), preserve WCAG AA color contrast across all fragment backgrounds, and support keyboard navigation and `prefers-reduced-motion`.
- **Module archive isolation**: Keep test tooling, fixtures, and baselines under `_tests/` (which has its own `go.mod`) so downstream `hugo mod get` consumers do not download them.

## 3. Translations (`i18n/`)

- Every locale file in `i18n/` (`en.yaml`, `de.yaml`, `es.yaml`, `fr.yaml`, `nl.yaml`, `pt.yaml`, `ru.yaml`) **must** have identical keys (enforced by `_tests/compat/language_test.go`).
- Whenever adding, renaming, or removing an i18n key, update **all** `i18n/*.yaml` files with proper translations.

## 4. `exampleSite`, Docs & Dev Fixtures

- Every new fragment or user-facing feature must include:
  - Working live examples, configuration snippets, and parameter documentation under `exampleSite/content/fragments/<name>/` (or the relevant existing fragment/docs page).
  - Updated user/developer documentation (`exampleSite/content/docs/...`, `README.md`, `_tests/README.md`, `docs/RELEASE.md`) where applicable.
- For new fragments, add dev showcase coverage in `_tests/cmd/devgen/main.go` and regenerate `exampleSite/content/dev/{colors,alignments}` with `make gen` (byte parity is enforced by `_tests/cmd/devgen/main_test.go`).

## 5. Changelog (`CHANGELOG.md`)

- Update the top unreleased release section of `CHANGELOG.md` for every user-facing feature, bug fix, breaking change, or tooling change, linking the related GitHub issue/PR number(s).
- Prefix breaking changes with `BREAKING:` and include concise migration instructions.

## 6. Testing & Verification

Every feature or bug fix must include detailed tests that catch regressions and edge cases:

- **Partial / unit tests** (`_tests/partials/`): verify rendered HTML, attributes, conditional CSS/JS inclusion, defaults, and edge/error cases.
- **Architecture & compatibility tests** (`_tests/architecture/`, `_tests/compat/`): update or add tests when changing fragment resolution, fallthrough, slots, multilingual behavior, or i18n.
- **Headless Chromium E2E tests** (`_tests/e2e/`): add E2E coverage for interactive JS, layout/sticky/scroll behavior, and visual states, asserting zero console errors and zero failed subresource loads.

Before finalizing commits, run and confirm both pass with zero warnings/errors:

```sh
make build
make test
```

## 7. Performance & Bundle Tracking

- Run `make perf` on changes affecting Hugo build speed, CSS/JS bundles, fonts, images, or runtime page rendering.
- `make perf` automatically compares against the committed `_tests/perf-baseline.json` and appends commit-tagged metrics to the gitignored `_tests/.perf-history.jsonl` log (`make perf-history` prints the trend table).
- Investigate unexpected CSS/JS size or load-time regressions. Only refresh `_tests/perf-baseline.json` via `make perf-baseline` when an intentional baseline shift (such as a new fragment or release) is justified.
