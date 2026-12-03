# Syna Go Test Suite (`_tests`)

This directory contains an isolated Go module (`_tests/go.mod`, zero external dependencies) that houses Syna's Go-based end-to-end tests and reusable test harness (`_tests/internal/testkit`).

## Why `_tests/go.mod` Is Isolated

Per the Go Module zip specification, any subdirectory containing its own `go.mod` is automatically excluded from the parent module's archive. Keeping `_tests/go.mod` separate ensures that when Syna adopts Hugo Modules at the repository root, downstream `hugo mod get` consumers never download test code or inherit test dependencies.

## Prerequisites

- **Go** `>= 1.23`
- **Hugo** `>= 0.141.0` (validated with `0.170.1`)
- **Chromium / Google Chrome** (`chromium`, `chromium-browser`, or `google-chrome` on `PATH`)

## Running the Suite

```sh
# Directly via Go
go -C _tests test -v ./...

# With Go's race detector
go -C _tests test -v -race -count=1 ./...

# Via Make
make test
```

## Environment Variables

- `SYNA_TEST_HUGO_BIN`: Override the `hugo` binary path.
- `SYNA_TEST_CHROMIUM_BIN`: Override the `chromium` / `google-chrome` binary path.
- `SYNA_TEST_THEME_ROOT`: Override the Syna theme root directory being tested.

## Architecture

- `_tests/version_test.go`: Enforces single-source-of-truth parity between `VERSION`, site configs, `hugo.toml`, and `layouts/partials/head.html`.
- `_tests/cmd/devgen`: Zero-dependency Go CLI replacing the legacy JS dev generators (`go -C _tests run ./cmd/devgen <colors|alignments|all> [--root <dir>] [--out <dir>]`; unit and byte-parity tests via `go -C _tests test -v ./cmd/devgen/...`).
- `_tests/internal/testkit`:
  - `hugo.go`: Hermetic Hugo build runner with zero `WARN`/`ERROR`/`deprecated` enforcement and offline `exampleSite` builder.
  - `server.go`: Local `127.0.0.1` static HTTP server with offline mock endpoints for GitHub API and Stripe JS.
  - `cdp.go`: Zero-dependency RFC 6455 WebSocket + Chrome DevTools Protocol 1.3 client driving headless Chromium with focus emulation and external URL blocking.
  - `browser.go`: Auto-retrying browser interaction and assertion helpers that automatically fail any test producing uncaught page JS exceptions or `console.error` logs.
- `_tests/e2e`: Full end-to-end browser test suite covering events, form validation, fragment & resource fallthrough, `head.js`, `jq-helpers`, lists, `main.js`, modals, navbar, scroll/scroll-spy/sidebar behavior, search, and sticky layouts.
