# Syna Release Checklist

Follow this checklist when preparing a new release of Syna.

## 1. Version & Changelog Updates

1. Update `CHANGELOG.md` with all breaking changes, new features, bug fixes, and migration notes for the release.
2. Update the version number in:
   - `VERSION` (single source of truth, formatted as `vX.Y.Z`)
   - `.seed-config.yaml` (`version: 'vX.Y.Z'`)
   - `exampleSite/config.toml` (`version = "X.Y.Z"`)
   - `exampleSite/config-dev.toml` (`version = "X.Y.Z"`)
3. If the minimum supported Hugo version changed, update all three files in lockstep (enforced by `_tests/version_test.go`):
   - `hugo.toml` (`[module.hugoVersion] min`)
   - `theme.toml` (`min_version`)
   - `.github/workflows/e2e.yml` (`hugo-version` matrix)

## 2. Regenerate Fixtures & Run Automated Tests

1. Regenerate dev color and alignment pages if fragment examples changed:
   ```sh
   make gen
   ```
2. Run the full Go and headless Chromium test suite:
   ```sh
   make test
   ```
3. Run the local site speed and asset-size benchmark (`make perf`) to auto-compare build time, CSS/JS bundle sizes, and Web Vitals (`FCP`, `LCP`, `CLS`) against `_tests/perf-baseline.json` and record the commit-tagged run in `_tests/.perf-history.jsonl` (`make perf-history` prints the trend table). Refresh the committed baseline before cutting a release with `make perf-baseline`.

## 3. W3C HTML & CSS Conformance Check

Before tagging the final release, build the production demo site and verify W3C conformance on the generated HTML and CSS:

1. Build `exampleSite` in production mode:
   ```sh
   make build
   ```
2. Validate representative generated HTML pages (`/`, `/docs/`, `/fragments/*`, `/404.html`) under `exampleSite/public/` using the [W3C Nu HTML Checker](https://validator.w3.org/nu/) (or local `vnu` CLI) and confirm zero fatal HTML5 conformance errors.
3. Validate compiled stylesheets (`style.min.*.css` and `styles/syna/*.css`) under `exampleSite/public/` using the [W3C CSS Validation Service](https://jigsaw.w3.org/css-validator/) to catch syntax or property regressions.

## 4. Tag, Publish & Propagate

1. Create or update the stable release branch (`vX.Y`).
2. Test representative downstream/production sites against the release branch and tag pre-releases (`alpha`/`beta`/`rc`) if needed.
3. Create the final `vX.Y.Z` Git tag and publish the GitHub release with release notes.
4. Update the starter repository (`syna-start`), Hugo version in `netlify.toml`, and deploy the updated demo site.
