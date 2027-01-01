# Syna Go Test Suite (`_tests`)

This directory contains an isolated Go module (`_tests/go.mod`, zero external dependencies) that houses Syna's entire Go test suite and reusable test harness (`_tests/internal/testkit`).

## Why `_tests/go.mod` Is Isolated

Per the Go Module zip specification, any subdirectory containing its own `go.mod` is automatically excluded from the parent module's archive. Keeping `_tests/go.mod` separate ensures that downstream `hugo mod get` consumers never download test code or inherit test dependencies.

## Prerequisites

- **Go** `>= 1.23`
- **Hugo** `>= 0.170.1` (standard edition; validated with `0.170.1` and `0.174.0`, no Dart Sass required)
- **Chromium / Google Chrome** (`chromium`, `chromium-browser`, or `google-chrome` on `PATH`) for `_tests/e2e`

## Running the Suite

```sh
# Directly via Go
go -C _tests test -v ./...

# With Go's race detector
go -C _tests test -v -race -count=1 ./...

# Target a single package or partial test
go -C _tests test -v ./partials/fragments -run TestHero

# Via Make
make test
```

## Environment Variables

- `SYNA_TEST_HUGO_BIN`: Override the `hugo` binary path.
- `SYNA_TEST_CHROMIUM_BIN`: Override the `chromium` / `google-chrome` binary path.
- `SYNA_TEST_THEME_ROOT`: Override the Syna theme root directory being tested.
- `SYNA_TEST_ARTIFACTS_DIR`: Preserve generated Hugo fixture directories, `command.json`, `build.log`, and `build-result.json` for debugging.

## Architecture

- `_tests/version_test.go`: Enforces single-source-of-truth parity between `VERSION`, site configs, `.seed-config.yaml`, `hugo.toml`, `theme.toml`, CI matrix, and `layouts/partials/head.html`.
- `_tests/repo_hygiene_test.go`: Static repository hygiene checks (no soft-deprecated `.Language.Lang` / `.Scratch` APIs in `layouts/`, and vanity URL usage in docs/examples).
- `_tests/cmd/devgen`: Zero-dependency Go CLI replacing the legacy JS dev generators (`go -C _tests run ./cmd/devgen <colors|alignments|all> [--root <dir>] [--out <dir>]`; unit and byte-parity tests via `go -C _tests test -v ./cmd/devgen/...`).
- `_tests/cmd/perf`: Local site speed & asset-size benchmark CLI (`make perf`, `make perf-baseline`, `make perf-history`, or `go -C _tests run ./cmd/perf [...]`) measuring Hugo build time, CSS/JS/font/image bundle sizes, and headless Chromium CDP Web Vitals (`FCP`, `LCP`, `CLS`, transfer bytes, heap/layout metrics). Automatically compares against the committed `_tests/perf-baseline.json` and appends commit-tagged runs to gitignored `_tests/.perf-history.jsonl`.
- `_tests/internal/testkit`:
  - `hugo.go` / `hugo_test.go`: Hermetic Hugo build runner with zero `WARN`/`ERROR`/`deprecated` enforcement, optional artifact preservation, and offline `exampleSite` builders (`BuildOfflineExampleSite` / `BuildOfflineExampleSiteOpts`).
  - `site.go`: Synthetic Hugo site builder (`BuildSite`, `BuildSiteExpectError`), in-memory `PNG1x1`/`SVGSample` fixtures, and partial copy helpers.
  - `html.go` / `html_test.go`: Zero-dependency HTML5-void-and-rawtext-aware DOM parser (`ParseHTML`) and strict balanced-tag validator (`AssertBalancedHTML`).
  - `server.go`: Local `127.0.0.1` static HTTP server with offline mock endpoints for GitHub API and Stripe JS, plus `StartMockHTTPServer`.
  - `cdp.go`: Zero-dependency RFC 6455 WebSocket + Chrome DevTools Protocol 1.3 client driving headless Chromium with focus emulation, disabled cache, external URL blocking, and network/runtime event tracking.
  - `browser.go` / `browser_test.go`: Auto-retrying browser interaction and assertion helpers enforcing HTTP 200 (or `VisitStatus`) on page visits, zero failed document/subresource loads, and zero uncaught page JS exceptions or `console.error` logs (including post-command async errors drained on teardown).
- `_tests/partials/`: Modular per-partial Hugo rendering tests organized by partial directory:
  - `_tests/partials/chrome/`: `head_metadata_test.go`, `head_css_test.go`, `js_test.go`, `consent_ui_test.go`, and `baseof_404_test.go`.
  - `_tests/partials/analytics/`: `google_analytics`, `matomo`, and `piwik` analytics partial tests.
  - `_tests/partials/helpers/`: One test file per helper partial (`warning`, `deprecation-warning`, `empty-subpath`, `publish-date`, `categories`/`text-color`, `color-yiq`, `section-header`/`page-title`, `config`, `container_background`, `pagination`, `consent_parse`, `consent_manifest`, `consent_script`).
  - `_tests/partials/fragments/`: One test file per fragment partial (`config`, `header`, `buttons`, `nav`, `hero`, `footer`, `copyright`, `404`, `link_target`, `url_ref`, `content`, `author`, `section_nav`, `item`, `items`, `member`, `portfolio`, `pricing`, `faq`, `table`, `shortcodes`, `list`, `toc`, `contact`, `editor`, `react-portal`, `embed`, `graph`, `search`, `stripe`, `bitcoin-lightning`, `repositories`, `events`, `issues`, `carousel`).
- `_tests/architecture/`: Fragment fallthrough precedence, multilingual fallback, 3-tier image resource & subitem resolution, DOM slot injection & nesting depth limits, RSS 2.0 feed scoping/fragment extraction, and list pagination/collapsible/`index.json` filtering.
- `_tests/compat/`: Isolated Hugo compatibility regression tests covering language selection & all 7 `i18n/*.yaml` locale files, `_global` paths, multilingual navigation, plain-CSS & FontAwesome subset/Pro builds without `sass`, AsciiDoc rendering, Hugo module loading, GitHub repositories API sorting/error handling, and full-theme / `exampleSite` smoke builds (including generated taxonomy term pages).
- `_tests/e2e/`: Headless Chromium end-to-end tests covering the landing page (`landing_page_test.go`), built `exampleSite` dev sections, collapse (FAQ & docs list), contact validation & offline AJAX submission, adaptive consent UI tiers, zero-pre-consent analytics/config/facade gating, and facade WCAG AA contrast, carousel controls/indicators/keyboard/reduced-motion, client-side codehosting events & issues rendering/caching/SSR fallback, parallax background scrolling, Stripe Buy Button/Pricing Table embeds & `plan:select` events, Bitcoin Lightning (BOLT12, LNURL-pay, WebLN, LUD-21 verify, `pricing:change`), Markdown tables & mobile hiding, interactive JS bundles (`hero`, `graph`, `react-portal`, `editor`), `head.js`, `jq-helpers`, `main.js`, modals, navbar (including no-JS collapsed state and multiple navs), scroll/scroll-spy/sidebar behavior, search, sticky & stacked multi-sticky layouts, resource fallthrough, and multilingual switching & live search.
