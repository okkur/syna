# v0.19.0

_2026_

- [Downloads for v0.19.0](https://syna.okkur.org/releases/v0.19.0)
- [Changelog since v0.18.0](#changes-since-v0180)

## Documentation for v0.19.0

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.18.0

- fix(modal,styles): Bundle `assets/styles/syna/modal.css` into the base `style.css` stylesheet (immediately after `styles/syna/syna.css`) so `window.syna.showModal(...)` works site-wide on every JS-enabled page (matching `assets/js/modal.js` in `syna-main.js`), remove the portfolio-only `modal.css` conditional check and unused head variables in `layouts/partials/head.html` while keeping `syna-portfolio.js` conditional via `helpers/portfolio-has-modal.html`, update docs, and add `TestModalWorksSiteWideWithoutPortfolio` E2E coverage.

- fix(list): Extract list-specific styles (including `.list-tiled-grid`, `.article-title.syna-collapse-row`, and `.collapse-toggle`) into a conditional `assets/styles/syna/list.css` loaded only on pages rendering a `list` fragment (including slotted and synthetic default section/taxonomy/term lists), add subtle adaptive hairline dividers (`color-mix(in srgb, currentColor 18%, transparent)` with `forced-colors: active` fallback) and symmetric vertical breathing room on `layout = "list"` (tighter `1rem` padding/margin when `collapsible = true`), add `1.5rem` top spacing below section headers/subtitles across all layouts (including `layout = "compact"` without dividers), tighten internal summary/`Read more...` grouping (`list-item-summary` / `list-item-read-more`), and improve stacked mobile tile spacing (`1rem` below `992px` excluding the last tile, uniform `0.5rem` on desktop).

- BREAKING: table, item, docs: Remove the deprecated `table` fragment (`layouts/partials/fragments/table.html`, `exampleSite/content/fragments/table/`, generated `dev/{colors,alignments}/dev-table/`, search indexing in `layouts/_default/index.json` and `layouts/partials/helpers/index-fragment-text.html`) and removed deprecated `header`/`rows` frontmatter table support in the `item` fragment (`layouts/partials/fragments/item.html`, `layouts/partials/helpers/table.html`, debug deprecation messages in `layouts/partials/helpers/fragments.html`), and add dedicated Markdown Tables documentation at `/docs/markdown-tables/` with cross-links from `/fragments/content/`, `/fragments/item/`, and `/docs/fragments/` [399](https://github.com/okkur/syna/issues/399):
  - Migrate `fragment = "table"` files to `fragment = "content"` (or `fragment = "item"`) using standard GitHub Flavored Markdown tables and inline shortcodes (`button`, `icon`, `hide-on-mobile`, `align`).
  - Remaining `header`/`rows` frontmatter keys on `item` fragments no longer render a table and emit a `syna-item-removed-table` Hugo build warning; move table markup into the fragment's Markdown content body.
  - Markdown table rendering (`layouts/_default/_markup/render-table.html`), smart cell wrapping (`layouts/partials/helpers/table-cell.html`), responsive scroll shadows (`assets/styles/syna/table.css`), and inline shortcodes remain unchanged.

- fix(modal,portfolio): Align modal images edge-to-edge for `background_asset`, `image_fit = "cover"`, and direct `showModal()` calls (and center foreground-only `image_fit = "contain"` images with padding and without upscaling via `.modal-background-contain`), remove the stray `pt-4` offset and set `line-height: 1` on `.modal-asset-icon.icon-container` so icons stay vertically centered, set `width: 100%` on `.modal .badge-container` to override the card-scoped `calc(100% - 16px)` rule, and add `TestModalImageAndIconAlignment` E2E coverage.

- fix(list,toc): Restore full-row click toggling, a larger toggle hit area (`1.75rem`), initial `.collapsed` state synchronization, and 180° chevron rotation (respecting `prefers-reduced-motion`) on collapsible `list` items (`layouts/partials/helpers/list-item-row.html`, `assets/js/collapse.js`, `assets/styles/syna/syna.css`), and add native zero-JS collapsible mode (`collapsible`, `open`, `label`) to the `toc` fragment using `<details>`/`<summary>` (`layouts/partials/fragments/toc.html`, `assets/styles/syna/toc.css`), enabled by default (collapsed) on `exampleSite/content/docs/_global/content-toc.md` with a live showcase and documentation under `exampleSite/content/fragments/toc/`.

- fix(nav): Group `repo_button` and `buttons` inside `.container` / `.navbar-collapse` (`.nav-buttons`) with uniform flex spacing (`0.5rem` between buttons, `0.75rem` before the group), replace `justify-content-between` with `mr-lg-auto` on `.navbar-nav` when search is enabled, allow `.search-container` to shrink cleanly at `992px–1199px`, eliminate stray whitespace between button icons and labels via `inline-flex` + `0.375rem` `gap` with `text-nowrap` and uniform `38px` minimum button dimensions, and keep nav buttons accessible inside the collapsed mobile menu below `992px`.

- fix(exampleSite): Reorder the `/docs/` documentation hierarchy to progress logically from installation and configuration through inner workings to development and implementation details (`installation`, `fragments`, `global-variables`, `styling`, `privacy`, `multilingual`, `rss`, `deployment`, `image-fallthrough`, `events`, `development`, `fragments-implementation` at weights `10`–`120`), configure `sort = "Weight"` and `sort_order = "asc"` in `exampleSite/content/docs/_global/sidebar.md` so the sidebar no longer defaults to git commit `PublishDate` descending order, and add static hygiene and E2E regression tests (`TestDocsHierarchyWeightsAndSidebarSort` and `TestDocsSidebarOrder`).

- docs(exampleSite): Update `/docs/installation/` with Go `1.23+` / Git prerequisites, Hugo Modules fetch/pin/isolation details, Git submodule `git init` and `theme = "syna"` activation fixes, minimal `hugo.toml` and fragment bundle structure (`headless = true`), upgrade steps (`--cleanDestinationDir`, legacy SCSS warnings), `[security.exec]` allowlist guidance for AsciiDoc, and cross-linked next steps; add E2E anchor and content assertions in `_tests/e2e/fragment_structure_test.go`.

- fix(exampleSite): Escape the inline `<!--more-->` mention in `exampleSite/content/docs/rss/content.md` as `<code>&lt;!&#45;&#45;more&#45;&#45;&gt;</code>` so Hugo does not treat it as a manual summary divider (which split the "Fragment-Aware Metadata" list across stray backticks and inflated `/docs/rss/`'s `<meta name="description">`), and add static Markdown summary-divider hygiene, built-HTML stray-backtick, and headless Chromium E2E regression tests (`_tests/repo_hygiene_test.go`, `_tests/e2e/site_invariants_test.go`).

- docs(exampleSite): Add a visual SVG resolution pipeline diagram (`fallthrough-diagram.svg`) and a live 6-card `items` showcase (`#fallthrough-showcase`) to `/docs/image-fallthrough/` demonstrating fragment subdirectory shadowing, page directory, inherited `docs/_global/`, global `assets/images/` auto-resizing (`450×250` → `300×110`), unresized `static/images/` fallback (`450×250`), and direct root-relative (`/images/...`) bypass; replace the legacy `[header]` reference with `[consent.preview]`; and add E2E coverage in `TestDocsImageFallthroughShowcase` (`_tests/e2e/resource_fallthrough_test.go`).

- fix(styles,scroll): Offset anchor scrolling and scroll-spy for sticky navbars so `#hash` targets (including direct URL loads, plain `#hash` links, TOC clicks, and no-JS navigation) are no longer hidden behind sticky navbars or marked active under the wrong adjacent heading. Add `html { scroll-padding-top: var(--header-height); }` and zero-specificity `:where(.fragment :is(h1, h2, h3, h4, h5, h6)[id], .content-body [id]) { scroll-margin-top: 1rem; }` in `assets/styles/syna/syna.css` (leaving full-bleed `<section class="fragment">` anchors flush below the navbar), export `handleScroll()` in `assets/js/scroll.js` using computed `scrollPaddingTop + scrollMarginTop + 12` per element, and update `updateStickyNavOffsets()` in `assets/js/main.js` to realign untouched initial `#hash` targets and refresh scroll-spy when the measured sticky navbar height differs from the SSR estimate.

- feat(events): Enrich `push` event cards with zero extra API requests across GitHub, GitLab, and Forgejo/Gitea/Codeberg — link directly to compare/commit URLs (validating Forgejo `CompareURL` values), display a monospace short SHA / range badge (`<before7>…<head7>` or `<head7>`), show the first-line commit subject when present in the payload (stripping raw PGP signatures and `AuthorEmail` from slimmed Forgejo prepopulated JSON), add localized `codehosting.events.push_ref` (`"Pushed to {ref}"` across all 7 `i18n/*.yaml` locales) for pushes without commit counts, and render minute-precision UTC timestamps (`YYYY-MM-DD HH:MM` inside `<time datetime="..." title="...">`) with full SSR/live parity, WCAG AA light-surface card styling, and mobile layout containment.

- fix(events): Stably sort events newest-first by parsed UTC timestamp before slicing to `count` in both build-time prepopulation (`helpers/codehosting/events-prepopulate.html`) and live browser rendering (`assets/js/events.js`), handling timezone offsets, tie-breaking by original API order, and sorting missing/invalid timestamps last so out-of-order GitHub API responses display chronologically and no longer drop newer events past `count`.

- docs(exampleSite): Update `/docs/global-variables/` to reflect current global fragment variables (`title_page`, `heading`, `heading_level`, `slot`, `consent`, plus refined `weight`, `background`/`text-on-*`, `title`, `subtitle`, `title_align`, `padding`, foreground-only `asset`, `background_asset`, `parallax`, `disabled`, and `hide` behavior), add page-level frontmatter (`disable_js`, `privacy`, `rss`, `rss_full_content`, `headless`) and site-wide `[params]` reference sections, fix the `fab fab-github` typo to `fab fa-github`, and add E2E anchor assertions in `_tests/e2e/fragment_structure_test.go`.

- docs(exampleSite): Update `/docs/fragments-implementation/` to document Syna's current rendering pipeline (`baseof.html`, `single.html`/`list.html`/`404.html`, `helpers/fragments.html`, `partials/head.html`, `helpers/fragments-renderer.html`, lazy modals, `helpers/consent-ui.html`, and `partials/js.html`), fragment and slot context keys, core helper partials, conditional CSS, `js.Build`, privacy/consent helpers, and implementation conventions; replace the outdated `fragments-01.png` diagram with `fragments-flow.svg` (asserted in `_tests/e2e/fragment_structure_test.go`); and update `exampleSite/layouts/partials/fragments/custom-callout.html` to use `helpers/safe-str.html`, `.id | default .Name`, and `flex-shrink-0` for contrast-safe icon inheritance.

- fix(table,styles): Prevent long unbroken `<code>`, URL, and plain-text tokens in Markdown and legacy tables from overflowing `.table-responsive` containers on desktop and tablet viewports without splitting short tokens mid-word. Add `layouts/partials/helpers/table-cell.html` (wired into `layouts/_default/_markup/render-table.html` and `layouts/partials/helpers/table.html`) to insert `<wbr>` after URL/path/query/operator delimiters (and `snake_case`/`CamelCase` boundaries for chunks over 24 runes) and apply `syna-code-wrap` / `syna-wrap-anywhere` (`overflow-wrap: anywhere`) only to remaining undelimited runs over 24 runes. Polish `.table-responsive` in `assets/styles/syna/table.css` with surface-scoped pure-CSS horizontal edge scroll shadows, `scrollbar-width: thin`, and bottom margin moved from `table` to `.table-responsive` so horizontal scrollbars sit flush against the table.

- fix(exampleSite): Resolve the `weight = 160`/`161` collision between `item-parallax.md` and `item_button-left.md` on `/fragments/item/` by moving `item-parallax.md` to `weight = 200` and `code-item-parallax.md` to `weight = 201` (with `weight = 200` in its displayed TOML snippet), and add fragment showcase weight/order regression tests in `_tests/repo_hygiene_test.go` (`TestFragmentShowcaseUniqueWeights`) and `_tests/e2e/site_invariants_test.go`.

- fix(exampleSite): Switch `background` to `"light"` on `header.jpg`-backed showcases (`exampleSite/content/fragments/item/item-parallax.md`, `exampleSite/content/fragments/hero/hero/index.md`, matching `code-*.md` snippets, and regenerated `dev/alignments/dev-hero`) so foreground text and inline code meet WCAG AA contrast over the bright background image, and add background-image contrast and snippet-parity assertions in `_tests/e2e/site_invariants_test.go` and `_tests/e2e/dev_sections_test.go`.

- test(e2e): Assert rendered fragment docs intro header parity (no `.subtitle-container` inside `section#index.content-fragment`, while preserving live demo subtitles on `#graph` and `#stats`) in `TestExampleSiteFragmentPagesLoadCleanly` (`_tests/e2e/site_invariants_test.go`).

- docs(exampleSite): Standardize and optimize overview descriptions across all 33 built-in fragment pages (`exampleSite/content/fragments/<name>/index.md`) with uniform `background = "light"` frontmatter (removing redundant `subtitle` entries on `graph` and `stats`), concise single-sentence plain-prose summaries (80–155 characters) above `<!--more-->` for `/fragments/` showcase cards and `<meta name="description">`, updated v0.19.0 feature details and section jump lists (fixing the duplicate `#logos-no-content` anchor to `#logos-only`, upgrading the Chart.js link to `https://`, and fixing typos), and add automated overview hygiene and E2E regression checks (`TestFragmentOverviewDescriptions`, `TestFragmentShowcaseSortedAlphabetically`, and `TestExampleSiteFragmentPagesLoadCleanly`).

- feat(privacy): Aggregate consent-gated services site-wide across all HTML pages via cached `helpers/consent-site-services.html` and `helpers/consent-page-services.html` so `#syna-consent-dialog` lists every service used anywhere on the site (including clean pages and `/imprint/`), while keeping upfront Tier 2 banners scoped to pages where global services are actually active; add per-page `[privacy] notice` frontmatter overrides for Tier 1 notices; hide the floating `#syna-consent-revoke` button on all Tier 0 pages until a decision is saved (appearing across all pages afterward); emit a `reset` change notification from `window.syna.consent.reset()`; and add `exampleSite` Imprint (`/imprint/#data-privacy`), footer `#consent-settings` link, recommended trigger docs, and live Tier 0/1/2 showcase pages under `/docs/privacy/`.

- fix(exampleSite): Restrict the `events` showcase (`exampleSite/content/fragments/events/events.md`, `code-events.md`, and generated `dev/{colors,alignments}/dev-events/`) to `allowlist = ["release", "comment", "issue"]` and verify filtering of `push`/`pr`/`star` events in `_tests/e2e/events_fragment_test.go`.

- fix(exampleSite): Color the custom inline SVG cursor red (`#dc1200`) in `exampleSite/content/fragments/config/` (`config.md` and `code-config.md`) and assert the rendered red cursor and code snippet parity in `_tests/e2e/site_invariants_test.go`.

- fix(events,issues): Send `Cache-Control: no-cache, no-store` on build-time `resources.GetRemote` calls in `helpers/codehosting/events-prepopulate.html` and `helpers/codehosting/issues-prepopulate.html` so each build fetches fresh data instead of serving stale `caches.getresource` entries across builds (while preserving intra-build and `hugo server` deduplication and preventing transient 403 rate-limit caching), fix missing trailing space after `·` in SSR `helpers/codehosting/issues-cards.html` metadata, and align SSR/live normalization across GitHub (case-insensitive issue URL check and separate comment URL `safeUrl()` fallback), GitLab (`push_data` defaulting and empty-object handling), and Forgejo (whitespace-only titles after `|`), plus simplify `stripHeads()` in `assets/js/events.js`.

- feat(events,privacy): Self-host prepopulated `events` actor avatars at build time via `helpers/codehosting/resolve-avatar.html` when `[params.privacy] self_host_media = true` (default), resizing raster images to `64×64` and rendering them in SSR event cards with `decoding="async"` (matching `assets/js/events.js`) so snapshot cards display avatars with zero external browser requests; silently strip external avatars when `self_host_media = false` while gating applies or when remote fetches fail / return non-images.

- fix(rss): Replace `baseurl = "/"` and legacy `RelativeURLs = true` / `CanonifyURLs = true` in `exampleSite/config-dev.toml` with `baseURL = "https://example.org/"`, pass Netlify's `$DEPLOY_PRIME_URL` / `$URL` via `-b` in `netlify.toml`, and harden `layouts/_default/rss.xml` for W3C Feed Validator compliance (emit a `syna-rss-baseurl` warning when `baseURL` is non-absolute, set `<guid isPermaLink="false">` for relative links, normalize protocol-relative `//...` `<media:content>` URLs and omit non-absolute ones, and emit either `<author>` or `<dc:creator>` per item instead of both).

- feat(issues,privacy): Showcase prepopulated `issues` SSR cards and static **Open Issue** / **View all issues** actions immediately under GDPR auto-gating alongside a compact `"Load live updates"` consent bar and snapshot date (`codehosting.issues_live_consent_notice`, `codehosting.issues_load_live` across all 7 locales), show `.codehosting-issues__snapshot` for initial ungated `live = true` SSR and `provider = "custom"` deferred refresh, fall back to the full consent facade when prepopulation is off/unavailable, and restore the cached SSR snapshot on `syna:consent:relock` without inline `<script>` JSON or in-flight fetch races.

- feat(events,privacy): Render prepopulated `events` cards directly in build-time HTML (including `disable_js = true`, `<noscript>`, and initial paint) with normalized GitHub/GitLab/Forgejo summaries, distinct cached-snapshot vs. live-unavailable staleness notices (`codehosting.events_cached`, `codehosting.events_live_consent_notice`, `codehosting.events_load_live` across all 7 locales), and GDPR-gated live-update showcasing (showing cached cards immediately with external avatars stripped alongside a compact `"Load live updates"` consent bar, deferring refresh in `provider = "custom"` mode, falling back to the full consent facade when prepopulation is off/unavailable, and restoring the snapshot on `syna:consent:relock` without in-flight fetch races).

- fix(exampleSite): Sort the Fragment showcase (`/fragments/`) alphabetically by title ascending (`sort = "Title"`, `sort_order = "asc"`) in `exampleSite/content/fragments/_index/list.md`.

- fix(e2e,testkit): Add `BrowserSession.VisitURL`/`VisitURLStatus` and fall back to checking `CDPDriver.ActiveLoaderID()` during `BrowserSession.teardown()`, and migrate E2E test servers from `defer` to `t.Cleanup` (registered before `testkit.NewSession`, enforced by `TestE2EServerCleanupAndNavigationHygiene`) so deferred browser requests such as `/favicon.ico` do not hit closed sockets (`net::ERR_CONNECTION_REFUSED`).

- fix(analytics): JSON-encode `$cfg.id` with `jsonify` inside the consent-gated Matomo inline script (`layouts/partials/_analytics/matomo.html`) so non-numeric, leading-zero, or special-character site IDs render safely as valid JS literals.

- fix(head): Use null-prototype maps (`Object.create(null)`) and `Array.isArray` / `hasOwnProperty` guards in `Stream` and `SynaAPI` (`assets/js/head.js`), and skip `__proto__` keys in `_parseArgs()` / `_parseQueryString()` to prevent `Object.prototype` collisions on hash events and registry scopes.

- fix(events,stripe,bitcoin-lightning): Add `params.urlEvents = false` to disable all URL-originated events (`?e=` and `?event=`), pass `{ source: 'url' | 'publish' }` metadata to `window.syna.stream` subscribers, add Stripe `allow_url_events`, `allowed_buy_button_ids`, and static `client_reference_id` URL-override protection (`allow_client_reference_override`), ignore URL-originated price overrides on fixed single-preset `bitcoin-lightning` fragments unless `allow_url_events = true`, enforce `[user_input]` `min`/`max` bounds on `dynamicPriceOverride`, and clarify in `docs/events` that Base64 `?e=` URLs are encoded rather than encrypted or authenticated.

- fix(contact): Load Google reCAPTCHA with `?render=explicit` (`layouts/partials/fragments/contact.html`) and synchronize explicit `grecaptcha.render()` through `grecaptcha.ready()` for both consent-facade and ungated/custom-CMP forms (`assets/js/contact.js`) so out-of-order multi-form reveals always record exact widget IDs.

- fix(bitcoin-lightning): Replace global digit stripping in `parseIncomingAmount()` (`assets/js/bitcoin-lightning.js`) with unit-anchored single-number parsing supporting US/EU thousands and decimal separators, `₿` (`\u20bf`) prefixes, exact `.00` satoshi integers, and explicit rejection of negative, fractional-satoshi, malformed, and ambiguous multi-number price labels.

- fix(consent): Scan all quoted and unquoted `src`/`href` attributes in `helpers/config.html`, `helpers/consent-manifest.html`, and `fragments/embed.html` so same-origin-first multi-URL snippets and unquoted attributes cannot bypass auto-gating, register all external services found in `[[config]] html` with per-script classification, and gate non-`<script>` markup inside `type = "js"` entries via an inline consent injector instead of emitting raw HTML.

- fix(consent): Preserve custom `<script>` attributes (`data-domain`, `data-website-id`, `data-api`, `referrerpolicy`, `nomodule`, etc.), original `type` (including `type="module"`), and `id` (via `data-consent-id` to avoid duplicate IDs after promotion) across `helpers/config.html`, `helpers/consent-script.html` (`builtin`, `custom`, and `off` modes), and `promoteScriptElement()` in `assets/js/consent.js`.

- fix(consent): Apply `acceptAll()` and `rejectAll()` in `assets/js/consent.js` across previously stored per-service decisions in `localStorage` so services configured on other pages are also updated.

- fix(consent): Preserve stored consent `tier` (when `policyVersion` is current) and unrendered category choices when saving preferences on pages with fewer categories or lower tiers (`assets/js/consent.js`), without suppressing re-consent prompts after a `policy_version` bump.

- fix(consent): Enforce explicit per-service consent denials over category opt-ins across `promoteStylesheets()`, `activateConsentedScripts()`, and `syncFacades()` in `assets/js/consent.js` via `isResourceAllowed()`, while still honoring category-level consent for services without an explicit per-service decision.

- feat(issues): Add unified multi-backend `issues` fragment supporting `github`, `gitlab`, `codeberg`, `forgejo`, and `gitea` (including self-hosted instances) with logical AND label filtering, updated-descending sorting, build-time SSR prepopulation (`prepopulate = true`), optional live browser refresh (`live = true`) with adaptive GDPR consent facade gating, raw-payload `sessionStorage` caching, and stale-data fallback, zero-JS static mode (`live = false`), WCAG-AA neutral label pills with sanitized color swatches, and a static **Open Issue** CTA + **View all issues** actions bar below the list; add `codehosting.issues_*` translations across all 7 `i18n/*.yaml` locales.

- feat(rss): Add fragment-aware RSS 2.0 template (`layouts/_default/rss.xml`), shared `helpers/rss-pages.html` filtering/sorting helper, and `<head>` RSS autodiscovery (ignoring `index.json`, `404.html`, and `rss = false` pages/subsections). Supports per-section opt-in via Hugo `outputs = ["HTML", "RSS"]`, automatic global `/index.xml` aggregation (plus `[params.rss] sections` / `[params] mainSections`), recursive subsections, term feeds, optional full-content `<content:encoded>` (`[params.rss] full_content` / `rss_full_content`), `<dc:creator>` from `author` fragments, `<media:content>` thumbnails from `asset.image`, and documentation under `exampleSite/content/docs/rss/` [262](https://github.com/okkur/syna/issues/262), [403](https://github.com/okkur/syna/pull/403).

- fix(testkit): Trigger a renderer-initiated `window.location.replace('about:blank')` before `Page.navigate("about:blank")` during `BrowserSession` teardown so `beforeunload` exceptions are captured reliably on Chrome for Testing as well as Chromium.

- chore(ci): Upgrade `.github/workflows/e2e.yml` actions (`actions/checkout@v7`, `actions/setup-go@v7`, `browser-actions/setup-chrome@v2`) to Node.js 24 with `contents: read` permissions and a 15-minute job timeout, enforced by `TestGitHubWorkflowHygiene`.

- test(suite): Isolate Hugo test builds from live external HTTP requests by defaulting `testkit.BaseConfig` `[security.http]` to localhost mocks, extracting reusable `testkit.PatchOfflineThemePartials` (used in `TestExampleSiteFragmentDemosSubpathEmbedNoAmbiguousOrRootRefs`), and reporting Chromium `stderr` on CDP startup timeouts.

- fix(hero): Support `title_align` (`"left"`, `"center"`, `"right"`, defaulting to `"center"`) across `.jumbotron` and hero title, subtitle, image, and button rows in `layouts/partials/fragments/hero.html` and `assets/styles/syna/header.css`.

- fix(styles,graph): Replace flex `.row` with a block wrapper on `.chart-container` in `layouts/partials/fragments/graph.html` and `assets/styles/syna/syna.css` so Chart.js shrinks cleanly on narrow viewports, and add `position: relative` on `.table-responsive` (`assets/styles/syna/table.css`) plus `min-width: 0` on fragment grid columns (`assets/styles/syna/syna.css`) so `.sr-only` labels inside wide Markdown tables do not overflow mobile viewports.

- test(dev,e2e): Exclude non-alignable `footer` and include `repositories` in `dev/alignments` (`_tests/cmd/devgen`), repair and expand Dev Section showcase fixtures (`blog`, `toc`, `fragment-fallthrough`, `missing-images`, `unconfigured-images`, `image-sizes`, `resource-fallthrough`), enforce duplicate-ID and local-anchor invariants across all handwritten `/dev/` subsections, and add headless Chromium E2E tests for Dev Section alignment, layout, and mobile viewport containment.

- feat(repositories): Make repository card titles clickable links to each repository alongside the star count button, fetch up to the top 3 programming languages by usage per rendered repository from the backend `/languages` endpoint (including GitLab, with graceful fallback on error or rate limit) and render them as contrast badges (`badge-primary`) directly under the title using the normalized `languages` slice, and style "Last updated" metadata smaller in a WCAG-AA-safe secondary color (`--syna-secondary-on-light`) laid back at the bottom of the card.

- feat(privacy): Add map-only `[consent.preview]` configuration on `embed` (`image`, `text`, `enforce`, `self_host`) with click-to-load `enforce = true` performance mode (works both behind consent and on ungated/`provider = "off"`/same-origin embeds with zero consent banner, dialog, manifest JSON, or storage) and automatic build-time YouTube/Vimeo thumbnail self-hosting (falling back to the plain text facade with a `syna-external-media-fetch` warning on failure). Explicit remote preview images are never leaked directly inside consent facades.

- feat(images): Add global `assets/images/` fallthrough (resizable via Hugo) before `static/images/` in `helpers/image.html` and build-time remote image self-hosting enabled by default via `[params.privacy] self_host_media = true` (with per-asset `self_host` boolean overrides and `syna-external-media` / `syna-external-media-fetch` warnings; failed fetches omit the image unless direct loading is explicitly allowed). Ensure `helpers/image.html` returns a plain Go `string` across all code paths so `helpers/safe-str.html` preserves resolved URLs.

- BREAKING: privacy: Replace the unreleased `cookie` fragment (`layouts/partials/fragments/cookie.html`, `assets/js/cookie.js`, `assets/styles/syna/cookie.css`, `cookie.*` i18n keys [385](https://github.com/okkur/syna/issues/385)) with a site-wide adaptive GDPR consent system (`[params.privacy]`, `helpers/consent-{parse,url-info,manifest,script,ui,facade}.html`, `assets/js/consent.js`, `assets/styles/syna/consent.css`, `consent.*` i18n keys across all 7 locales) [386](https://github.com/okkur/syna/issues/386):
  - Remove `content/_global/cookie.md` (and any per-page `cookie` fragments) and configure `[params.privacy]` in `hugo.toml` / `config.toml` instead (set `notice = true` or `[params.privacy.notice]` for a Tier 1 informational notice on clean static sites, or rely on automatic Tier 2 consent when optional global services are present).
  - Privacy-by-default auto-gating (`auto_gate = "auto"`) is now enabled by default for Google Analytics, cookie-based Matomo (`disable_cookies = false` or `require_consent = true`, also omitting `<noscript>` tracking pixels when gated), external `config` JS/CSS resources, external `embed` iframes/media, `stripe` Buy Buttons & Pricing Tables, `contact` Google reCAPTCHA, and external live `events` feeds (`live = false` strips external `avatar_url` images when gated so build-time snapshots render without a consent wall).
  - To exempt an individual fragment or `[[config]]` entry (such as an external CMP loader), set `consent = false`; to disable automatic gating site-wide, set `[params.privacy] auto_gate = "off"` or `provider = "off"`; to integrate an external CMP (Usercentrics, Cookiebot, Klaro, etc.), set `provider = "custom"` and configure `[params.privacy.external]`.

- fix(contrast): Add `helpers/btn-state-mix.html` and per-color `--syna-<color>-state-mix` tokens in `assets/styles/tokens.css` so `.btn-<color>` hover, focus, and active states in `assets/styles/bootstrap-theme.css` lighten instead of darkening mid-light button colors (such as `#868e96` and `#0095b6`) whose darkened state would drop below WCAG AA 4.5:1 contrast.

- fix(search): Block protocol-relative (`//...`, `/\...`) and cross-origin `relative_permalink` URLs in `assets/js/search.js` `safeURL`/`populateResults`, falling back to `"#"` instead of resolving external origins.

- test(suite): Add dynamic fragment, conditional-stylesheet, and locale discovery helpers in `_tests/internal/testkit/discover.go`, generalize cross-fragment contracts across partial, architecture, compatibility, and headless Chromium E2E suites (including digit-leading IDs for all JS-bearing fragments, all slottable fragments, all subitem/fragment-JSON consumers, all conditional stylesheets, all `i18n` locales, and `oklab`/`oklch` WCAG contrast parsing), and replace tautological, vacuous, and weak assertions across `_tests/`.

- test(invariants): Add generalized, fragment-agnostic static contract invariants in `_tests/repo_hygiene_test.go`, dynamic all-fragments matrix tests (in-slot rendering, type/class-injection fuzzing, Markdown attribute stripping, multilingual collection weight sorting, direct partial invocation with omitted `.id`), a 3-language `contentDir` `fragment-json.html` isolation test, global-leak assertions across exampleSite routes, and multi-palette (light & dark custom) WCAG AA E2E contrast checks.

- fix(contrast): Add adaptive light/dark palette tokens (`--syna-accent-on-light`, `--syna-accent-on-light-hover`, `--syna-outline-primary-on-light`, `--syna-outline-secondary-on-light`, `--syna-focus-ring`) in `assets/styles/tokens.css`, apply them across `syna.css`, `faq.css`, `stats.css`, `portfolio.css`, and `modal.css`, tighten dark-surface primary/secondary mix ratios to `28%`, and switch un-framed `portfolio.html` icons on `white`/`light` surfaces to `text-dark` when `primary` is light.

- fix(templates): Remove redundant `.Params.weight` re-sorting in `portfolio`, `carousel`, `pricing`, and `stats` (and match unweighted-last ordering in `index-fragment-text.html`), add `$foreign_lang` guard to the default-language fallback in `helpers/fragment-json.html`, fix the missing `$self.id` fallback in `list.html`, wrap `deprecation-warning.html` inline script in an IIFE, remove placeholder `href="#"` from `bitcoin-lightning.html` (clearing via `removeAttribute('href')` in `bitcoin-lightning.js`), wrap `.Add "js"` / `.Add "page_slots"` dicts in `slice` for direct-partial compatibility, finish stripping Markdown via hardened `helpers/plain-text.html` across all `alt`/`title`/`aria-label`/`placeholder` sites, and introduce shared `safe-str.html`, `safe-markdown.html`, `safe-bg.html`, and `safe-btn-color.html` helpers to eliminate non-string crashes and CSS class-injection bugs across all fragments.

- fix(js): Wrap `graph.html` and `hero.html` inline registration scripts in IIFEs to avoid leaking global `window.fragmentName`; update `contact:update` in `assets/js/contact.js` to accept `fragment`/`target` routing keys and reset prior `.success`/`.error`/`.should-fade` `inert` state before populating and focusing; and preserve multiple checked checkboxes with the same `name` as an array in `serializeJSON` (`assets/js/helpers/serialize.js`).

- fix(contrast): Stop `assets/js/graph.js` from matching `<body class="bg-secondary">` or outer dark hosts across light surfaces and pick gridline contrast from resolved foreground luminance; unify `helpers/bg-is-light.html` button flips across `404`, `contact`, `nav`, `search`, `pricing`, `buttons`, `hero`, and `item` (default dark `#00838F` primary now uses `btn-light`); unify `fa-stack` colors via `helpers/fa-stack-colors.html` (using `text-on-primary` on light/white surfaces and single-member `.card`); add `--syna-on-primary` focus-visible overrides in `portfolio.css` and `syna.css`; adapt `form.css` `.form-error` and `stats.css` trend pill colors to custom light/dark `--syna-primary` / `--syna-secondary` via `tokens.css`; and move `.faq .collapse` rules into conditional `assets/styles/syna/faq.css`.

- fix(a11y): Replace `<p class="lead">` with `<div class="lead">` in `carousel.html` to prevent invalid nested `<p>`, guard empty `[[menu.main]]` URLs in `nav.html` so they do not mark themselves `active` on Home or emit dead `href="#"` links (rendering disabled `<span>` items instead), use inherited `$header_params.title` for leaf-bundle `content.html` image `alt`, respect `Site.Params.date_format` (default ISO `2006-01-02`) and guard `user`/`sort` strings in `repositories_github.html`, localize `pricing.select_plan` across all 7 `i18n/*.yaml` locales, generalize `helpers/empty-subpath.html` wording, and strip Markdown syntax in `alt`/`title`/`aria-label` attributes via `helpers/plain-text.html`.

- fix(headings): Include synthetic `404` and taxonomy/term `list` pages when calculating `page_has_primary_h1` so `_global` titled fragments no longer steal `<h1>`, scan leaf-bundle child `content` fragment summaries for heading ID collisions in `fragments-renderer.html`, validate `item.html` `align` and claim unique IDs for `pre`/`post` across mobile/desktop copies and multiple instances, add `.id | default .Name` fallbacks in `cookie`, `editor`, `faq`, `graph`, `pricing`, and `search`, and adapt non-`container.html` fragments (`404`, `cookie`, `copyright`, `hero`, `nav`) cleanly when rendered inside slots.

- fix(multilingual): Resolve `graph`, `editor`, and `hero` particle JSON config files via page bundle `.Resources` first (`helpers/fragment-json.html`) so per-language `contentDir` mounts stay isolated with default-language fallback, always register `hero` particles even when `.self.File` is nil, and sort collection subitems deterministically by `weight` in `helpers/subitems.html` (fixing `faq`, `items`, and `member` ordering).

- fix(templates): Guard subpage `breadcrumb.level` in `head.html` JSON-LD (and clamp negative values in both `head.html` and `nav.html`), guard `toc.html` non-string `content`, wrap all `urls.Parse` calls via a shared `helpers/url-label.html` helper (and `helpers/url.html`), use `$fa_cfg` consistently for missing Font Awesome stylesheets in `head.html`, and enforce string/int guards on `Site.Params.image`, `Site.Params.custom.favicon*`, `events_github` (`user`, `repo`, `api_url`, `cache_ttl`), and `bitcoin-lightning` (`address`, `lnurl`, `offer`, `prices[].currency`).

- BREAKING: repositories: Replace `repositories_github` with unified multi-backend `repositories` fragment supporting `github`, `gitlab`, `codeberg`, `forgejo`, and `gitea` (including self-hosted instances) [902](https://github.com/okkur/syna/issues/902):
  - Rename `fragment = "repositories_github"` to `fragment = "repositories"` and set `backend = "github"` (default), `"gitlab"`, `"codeberg"`, `"forgejo"`, or `"gitea"` (with required `base_url` for `forgejo`/`gitea`).
  - Update `sort = "stargazers_count"` to normalized values `"stars"` (default, descending), `"updated"` (descending), or `"name"` (ascending).
  - Replace i18n keys `github.stars` and `github.last_updated` with `codehosting.stars` and `codehosting.last_updated` across all locales.
- BREAKING: hygiene, favicons: Move Syna's default favicons (`favicon.ico`, `favicon.png`, `favicon.svg`) from theme `static/` to `exampleSite/static/` and remove the empty `static` mount from `hugo.toml` so downstream sites do not inherit Syna's default favicons:
  - Run a clean Hugo build (`hugo --cleanDestinationDir` or `rm -rf public`) after upgrading so stale theme-copied `favicon.ico`, `favicon.png`, and `favicon.svg` files are removed from your output directory.
  - If your site previously relied on Syna's theme-provided fallback favicons (either via `[params.custom]` keys pointing to `favicon.*` or an empty `[params.custom]` block emitting default `favicon.png`/`favicon.svg` links), place your own favicon files in your site's `static/` directory or remove unused `[params.custom]` favicon entries.
- BREAKING: build: Raise minimum Hugo version from `0.141.0` to `0.170.1` across module config, theme metadata, and docs to match `.Site.Language.Locale`, `.Language.Label`, `.RawSummary`, and partial `return` control flow usage (CI tests both `0.170.1` and `0.174.0`):
  - Upgrade Hugo to `>= 0.170.1` before updating to `v0.19.0`.
- BREAKING: analytics: Migrate Piwik tracking to modern Matomo defaults (`[params.analytics.matomo]`, with `[params.analytics.piwik]` kept as a fallback):
  - `[params.analytics.matomo]` defaults to `matomo.php` and `matomo.js`, while legacy `[params.analytics.piwik]` continues to default to `piwik.php` and `piwik.js` (overridable via `filename`, `tracker_filename`, or `script_filename`).
  - Cookieless tracking (`disable_cookies = true`) and client-side Do Not Track (`dnt = true`) are now enabled by default. Set `disable_cookies = false` and/or `dnt = false` to restore the previous behavior.
  - Both `url` and `id` are now required for the tracking snippet to render. Ensure both fields are configured in `[params.analytics.matomo]` or `[params.analytics.piwik]`.
- BREAKING: styles: Migrate theme styles from Dart Sass/SCSS to plain CSS and CSS custom properties, remove built-in PostCSS, and load fragment-specific stylesheets conditionally:
  - `assets/styles/index.scss` and all `.scss` theme, Bootstrap, and Font Awesome partials were removed (Dart Sass is no longer required). Migrate custom SCSS overrides to `assets/styles/custom.css` (loaded last after all theme and fragment stylesheets) and `--syna-*` CSS custom properties (`assets/styles/tokens.css`).
  - Font Awesome Pro (`params.fontawesome.pro = true`) now requires plain CSS files `assets/styles/fontawesome/light.css` and `assets/styles/fontawesome/duotone.css` (instead of `light.scss`) and fails the build if either is missing. Use `params.fontawesome.subsets` to select specific Font Awesome stylesheets.
  - Sites using custom `assets/styles/fontawesome/*.scss` overrides (such as subsetted Font Awesome Pro packages or trimmed `_icons.scss`) must migrate them to plain CSS: legacy `.scss` files are no longer compiled (emitting a `syna-legacy-fa-scss` build warning and falling back to Syna's full Free `fontawesome.css`, which drops Pro-only icons). Override both `assets/styles/fontawesome/fontawesome.css` (base rules plus subsetted icon codepoints) and `assets/styles/fontawesome/<subset>.css` (`@font-face` rules referencing `fonts/<file>.woff2` or `../webfonts/<file>.woff2`), and place `.woff2` font files in `static/fonts/` or `assets/fonts/`.
  - Built-in `postcss` (`params.postcss` / `css.PostCSS` / `resources.PostProcess`) was removed in favor of Hugo's built-in CSS minifier (`resources.Minify`). Run CSS post-processing (e.g. PurgeCSS or RTLCSS) manually in your own pipeline if needed.
  - Fragment-specific stylesheets (`faq`, `form`, `portfolio`, `modal`, `pricing`, `stripe`, `search`, `toc`, `cookie`, `codehosting`, `carousel`, `bitcoin-lightning`, `stats`) now load conditionally only on pages using the corresponding built-in fragment. If custom fragments or raw HTML rely on those styles on pages without that built-in fragment, copy the needed rules into `assets/styles/custom.css`.
  - `assets/styles/bootstrap-theme.css` uses CSS `color-mix(in srgb, ...)` (requires Chrome 111+, Firefox 113+, Safari 16.2+).
- BREAKING: js, build: Replace Webpack/Yarn and prebuilt `assets/scripts/syna-*.js` bundles with Hugo's `js.Build` (`es2020`):
  - `package.json`, `webpack.config.js`, and prebuilt `assets/scripts/syna-*.js` files were removed. Custom templates calling `resources.Get "scripts/syna-*.js"` directly will now receive `nil`; register scripts via `.page_scratch.Add "js"` or call `partial "helpers/js-build.html"` instead.
  - The `editor` bundle was split out of `syna-react.js` into `syna-editor.js`. Custom templates loading the editor must now load both `syna-react.js` and `syna-editor.js`.
  - Vendored JS libraries moved from `assets/js/vendor/` to `assets/js/thirdparty/` so Go module zip archives do not strip them. Update any custom JS imports or asset overrides referencing `js/vendor/...` to `js/thirdparty/...`.
  - Custom `.jsx` scripts built via the `config` fragment (`helpers/js-build.html`) now shim `react` and `react-dom` against `window.React` / `window.ReactDOM` exposed by `syna-react.js` instead of bundling duplicate React runtimes.
  - Hugo's `js.Build` automatically generates `assets/jsconfig.json` in your site repository on every build; add `assets/jsconfig.json` to your site's `.gitignore`.
- BREAKING: templates: Migrate internal template state from `.Scratch` to `.Store` and replace `.Language.Lang` with `.Language.Name`:
  - Theme layouts and partials now store `bg`, `page_fragments`, `page_config`, `page_description`, `js`, `react`, and `layout_info` in `.Store` instead of `.Scratch`. Custom fragments using the passed `.page_scratch` dict parameter continue to work unchanged (it now holds `$.Store`), but custom fragments or overridden layouts calling `.self.Scratch.Get "bg"` or `.Scratch.Get` directly must switch to `.Store.Get`.
  - Theme templates now use `.Language.Name` (and `.Language.Locale`) instead of soft-deprecated `.Language.Lang`; update custom partials or overrides accordingly.
- BREAKING: slots: Directory-bundle slot host fragments (`<dir>/index.md`) now use their resolved fragment name (`<dir>/<slot>`) instead of `index/<slot>`:
  - Update slot child fragments targeting directory-bundle hosts (`<dir>/index.md`) from `slot = "index/<slot>"` to `slot = "<dir>/<slot>"`.
- BREAKING: nav: Stay on current page when switching languages, improve button alignment, and support configurable language labels [740](https://github.com/okkur/syna/pull/740):
  - The language switcher now iterates `.Page.Translations` instead of `hugo.Sites`, showing only other languages that have a translation of the current page. Add page translations where you want the switcher shown, or override `layouts/partials/fragments/nav.html` for site-wide links.
- BREAKING: build: Ship only woff2 Font Awesome fonts and isolate exampleSite as its own Go module to cut the theme module archive size by over 80%:
  - Legacy `.eot`, `.woff`, `.ttf`, and `.svg` Font Awesome font files were removed from `static/fonts/`; update any custom CSS or HTML referencing those files directly to use `.woff2`.
- BREAKING: templates, a11y: Update heading hierarchy, scroll-to-top markup, `config` resource lookup, `<title>` escaping, and `404.html` layout inheritance:
  - Accessibility heading & markup updates: `section-header` subtitle changed from `<h5>` to `<div class="h5 mb-2">` and `title_page = true` now emits `<h1>` instead of `<h2>`; `404` subtitle/redirect text changed from `<h3>`/`<h5>` to `<h2>`/`<p>`; `content` sidebar title becomes `<h2>` when the page heading is `<h1>`; `footer` column headings changed from `<h4>` to uppercase `<h2>` (`<h2 class="h5 text-uppercase">`, adapting dynamically when slotted) with `brightness(110%)` [656](https://github.com/okkur/syna/issues/656), [657](https://github.com/okkur/syna/issues/657), [661](https://github.com/okkur/syna/issues/661); `items` item titles changed from `<h4>` to `<h3 class="h4">`; `member` name headings now derive dynamically from `helpers/section-heading-level.html` (emitting `<h1>` for the first untitled single-member card when the page has no other `<h1>`, `<h2 class="h1">` when another `<h1>` exists, or `<h3 class="h1">` under a `<h2>` fragment title) and metadata uses `<div class="h5">`/`<div class="h6">`; `list` item titles derive from `section-heading-level` (`h2`/`h3`/`h4`) with `.h4`/`.h5` styling; `portfolio` item titles derive from `section-heading-level` with `.h5.title` and subtitles use `<div class="h6 subtitle">`; `item` titles support `title_page`/`heading`/`heading_level` and subtitles use `<div class="h5">`; the scroll-to-top button replaced `.has-font-icon` and `<i>` with an inline `<svg>`. Update custom CSS selectors targeting those elements if needed.
  - `config` fragment `resource` lookup now resolves page bundle resources (`$.root.Resources.Get`) first, then global `assets/` resources (`resources.Get`, supporting `js`, `css`, and `icon` [438](https://github.com/okkur/syna/issues/438)), and finally `static/` via `relURL` instead of `fileExists "content/..."` with `relLangURL`. Move non-bundle sibling assets into the page bundle, `assets/`, or `static/`.
  - `<title>` in `head.html` no longer pipes through `safeHTML`; remove raw HTML tags/entities from page or site titles.
  - `layouts/404.html` now extends `layouts/_default/baseof.html` instead of rendering a standalone HTML document; custom `baseof.html` overrides now also apply to 404 pages.
- BREAKING: defaults: Render automatic default `404` and section `list` fragments, inherit leaf-bundle metadata in `content` fragments, and disable `enableGitInfo` in `exampleSite` configs [277](https://github.com/okkur/syna/issues/277), [297](https://github.com/okkur/syna/issues/297), [632](https://github.com/okkur/syna/issues/632), [655](https://github.com/okkur/syna/issues/655):
  - `404` pages without a declared `404` fragment now automatically render a default `404` fragment (`weight = 100`). To render a blank 404 body instead, add a `content/_global/404.md` fragment with `disabled = true`.
  - Section pages without any `_index` fragments (and without a global `list` fragment) now automatically render a default `list` fragment (`weight = 100`). To suppress the default listing on an empty section, add your own fragment(s) or a `list` fragment with `disabled = true` in the section's `_index/` directory.
  - Leaf-bundle `content` fragments without a `title` front-matter key inherit `title` from the bundle's `index.md` when they are the sole visible top-level `content` fragment on a page without a `hero`, `header`, or `title_page = true` fragment (alongside bidirectional `date` and `categories` fallback). Set `title = ""` explicitly in the `content` fragment if you want to suppress the inherited heading.
  - `enableGitInfo` was removed from `exampleSite/config.toml` and `exampleSite/config-dev.toml` so copied configs build cleanly outside Git repositories. Pass `--enableGitInfo` on the Hugo CLI or set `enableGitInfo = true` in your config after initializing Git if you rely on Git `lastmod` dates.
- BREAKING: stripe, pricing: Replace the server-backed `stripe` card form (`post_url`, `stripe_token`, `prices`, `user_input`) with client-only Stripe `<stripe-buy-button>` (`buy_button_id`) and `<stripe-pricing-table>` (`pricing_table_id`) web components supporting one-time and recurring subscription payments, requiring `publishable_key` and optional `client_reference_id` [477](https://github.com/okkur/syna/issues/477), [470](https://github.com/okkur/syna/issues/470), [471](https://github.com/okkur/syna/issues/471):
  - Migrate existing `stripe` fragments from `post_url`/`stripe_token` to `publishable_key` + `buy_button_id` (or `pricing_table_id`).
  - `pricing` plans can pass `buy_button_id` and `client_reference_id` via `pricing:change` events, or set `button_url` directly for Stripe Payment Links.
  - Documented one-time and recurring subscription setup, Payment Link vs. embed integration choices, client-only customer creation, backend webhook correlation, and hosted Customer Portal guidance in the Stripe and Pricing fragment docs.
  - Removed `assets/js/helpers/parse-price.js`, the `stripe` dependency on `form.css`, and legacy `stripe.*` form i18n keys (replaced by `stripe.js_required`).
- BREAKING: urls, scroll: Preserve relative `#...` links on the current page everywhere and emit `.anchor` for all same-site hash URLs:
  - `#section` now stays on the current page across all fragments, shortcodes, and Hugo menus (`[menu.main]`, `[menu.footer]`, `[menu.copyright_footer]`) instead of being rewritten through `relLangURL`. Migrate site-wide menu links targeting homepage sections from `url = "#section"` to `url = "/#section"` so they navigate back to the homepage from subpages and `/404.html` while smooth-scrolling in place on `/`.
  - All same-site hash URLs (`#id`, `/#id`, `/page/#id`, `url_ref = "page#id"`) now receive `.anchor` (evaluated against the resolved URL via `helpers/is-anchor.html`), external/scheme-prefixed hash links do not, dropdown parents with `url = "#"` keep `dropdown-toggle`, dropdown-child hash links do not receive `active`, scroll-spy matches relative `#id` anchors, and `bootstrap-helper.js` checks origin, normalized path (`/index.html` and trailing slashes), query strings, modifier keys, and `target`.
- BREAKING: list, toc: Replace the `tiled` parameter with `layout = "list" | "tiles" | "compact"`, disallow `collapsible = true` on `tiles`, decouple `summary = false` from compact styling, unify section `_index/content.md` resolution, decompose `list`/`toc` into focused helpers, and formalize an explicit-first slot `data` contract [493](https://github.com/okkur/syna/issues/493):
  - Migrate `tiled = true` to `layout = "tiles"` and remove `tiled = false` (`syna-list-removed-tiled` warning is emitted if `tiled` is still set, and `list` falls back to default `layout = "list"`).
  - Sidebar and minimal lists can replace `summary = false`, `images = false`, `display_categories = false`, and `display_date = false` with `layout = "compact"` (all visibility flags remain overridable per fragment).
  - Remove `collapsible = true` from `layout = "tiles"` fragments (`syna-list-tiles-collapsible` warning is emitted and `collapsible` is forced to `false`).
  - `summary = false` now only hides the summary text; it no longer shrinks headings (`h4` → `h5`), tightens spacing (`mb-4` → `mb-2`), or suppresses an explicit `read_more = true`.
  - On `toc`, explicit `content` now always takes precedence over ambient slot `data.content_fragment`, standalone `toc` without `content` is a silent no-op, temporary `.page_scratch` state is removed via `helpers/resolve-toc-target.html`, and paginated `list/after-item` ToC links now preserve each listed item's permalink instead of rewriting to `/page/<n>/`.
- nav, fragments: Support configurable link `target` attribute across navbar and fragments [846](https://github.com/okkur/syna/issues/846)
- cookie: Add dismissible `cookie` banner fragment with `bottom`/`top`/`static` positions, `[link]`/`[[buttons]]` actions, `localStorage` persistence, and `cookie:accept` event [385](https://github.com/okkur/syna/issues/385)
- bitcoin-lightning: Add client-side Bitcoin Lightning payment fragment supporting dynamic Lightning Address / LNURL-pay (with WebLN, LUD-21 verification, and `pricing:change` events) and static BOLT12 offers [26](https://github.com/okkur/syna/issues/26)
- events: Add unified multi-backend `events` fragment supporting `github`, `gitlab`, `codeberg`, `forgejo`, and `gitea` (including self-hosted instances) with normalized event categories (`push`, `pr`/`mr`, `issue`, `comment`, `release`, `create`, `delete`, `fork`, `star`), build-time slim prepopulation (`prepopulate = true`), live browser refresh (`live = true`) with stale-data fallback notice, `allowlist`, `count`, and `sessionStorage` caching (`cache_ttl = 300`) [602](https://github.com/okkur/syna/issues/602), [902](https://github.com/okkur/syna/issues/902)
- multilingual: Support language-specific `contentDir` directories (`content/<lang>/`) alongside translation-by-filename (`page.<lang>.md`) across `_global`, `_index`, leaf bundles, standalone pages, subitems, `translationKey` mappings, `404`, and image fallthrough [690](https://github.com/okkur/syna/issues/690)
- taxonomies: Support Hugo `taxonomy` and `term` pages with automatic `list` fragment rendering, `<h1>` headings, term count badges, `content/<taxonomy>/{_global,_index}` overrides, and clickable category badge links [828](https://github.com/okkur/syna/issues/828)
- carousel: Add responsive `carousel` slideshow fragment with subitem slides, controls, indicators, keyboard/swipe support, and reduced-motion-aware autoplay [839](https://github.com/okkur/syna/issues/839)
- stats: Add responsive 4-column KPI `stats` fragment supporting inline `[[metrics]]` and subitems, `card`/`flat` styles, trend badges with configurable sentiment, and zero-JS conditional CSS [600](https://github.com/okkur/syna/issues/600)
- i18n: Add Russian (`ru`) language translation [890](https://github.com/okkur/syna/issues/890)
- fragments: Style Markdown tables via a render hook, add `button`, `icon`, `hide-on-mobile` and `align` shortcodes, and deprecate the `table` fragment and `header`/`rows` in `item` [399](https://github.com/okkur/syna/issues/399)
- tests: Add Hugo compatibility, partial, architecture, and browser E2E regression test suites [900](https://github.com/okkur/syna/pull/900) and local `cmd/perf` (`make perf`, `make perf-baseline`, `make perf-history`) site speed, committed baseline (`_tests/perf-baseline.json`), and commit-tagged history monitor [71](https://github.com/okkur/syna/issues/71)
- hero, 404, portfolio: Unify background images on `[background_asset]` (including `hero`, `404`, and `portfolio` subitems) via a shared `helpers/background-asset.html` helper with configurable parallax scroll speeds (`0`–`100+` or `true`), keep `[asset]` strictly for foreground media (removing `asset.use_as_background`), and keep legacy `hero` `[header]` and `portfolio` `[background]` as deprecated aliases emitting soft build warnings (`syna-hero-legacy-header`, `syna-portfolio-legacy-background`) [877](https://github.com/okkur/syna/pull/877), [814](https://github.com/okkur/syna/issues/814)
- templates: Guard front-matter map/slice/scalar types across fragments, `assets/styles/tokens.css`, and Font Awesome subset config, handle case-insensitive `minHeight`, preserve hero heading strings, and avoid leaking root `config.json` in `hero`, `graph`, and `editor`
- slots, styles: Inherit host surface background inside slots (`slot`, `faq`, `list`), reset `.card` foregrounds, fix dark/black/primary/secondary contrast (`.bg-black`, `form.contact span.help`, `button.btn-link`, inline `code`, `.blockquote-footer`, `.figure-caption`, table captions, `.breadcrumb`, self-on-self buttons, badges, `carousel` indicators, `collapse` chevrons)
- architecture, urls: Fix `_global` `toc` and `subitems` fallthrough, multilingual `_index` merging and `hide = true` tombstones, subdirectory slot CSS loading, `relativeURLs` search index resolution (`data-rel-index-url`), and multi-`list` pagination state
- js, styles: Fix no-JS `carousel`/`contact`/`head`/`nav`/`pricing` degradation, empty tiled `list` `.card-content`, `portfolio` modal URL resolution, React `config.html` defer, scroll-spy/stream/form-validator/collapse/modal/mobile overflow edge cases, and Fuse v6 multi-token and `ignoreLocation` search matching
- a11y, i18n, html: Fix heading hierarchy across untitled `content`/`list` slots, `react-portal`, `section_nav`, `editor`/`toc` `title_page`, `footer` slots, `404` `page_has_h1`, and single-`member` explicit headings; fix HTML5 nesting in `item`/`pricing`/`stats`/`hide-on-mobile`; allowlist alignment classes; guard empty `href=""`; add `url_ref` support to `button`/`icon` shortcodes; add listbox `role="option"` and empty-button `aria-label` fallbacks; prioritize `[asset] text` for `member`/`list` `alt`; claim DOM IDs across `search`, `bitcoin-lightning`, and `contact` plus scan non-paginated `list` summaries; add localized `list.toggle_item`, `graph.default_aria_label`, and `contact.default*Label` keys across all 7 locales
- styles: Strip non-pixel Photoshop ICC/XMP metadata from embedded validation-icon PNGs in `form.css` (~29.5 KB saved) and compact repeated selectors in `table.css` and `syna.css`
- hero: Upgrade `particles = true` from `particles.js` to `@tsparticles/slim` v3 via a non-breaking migration path—existing `particles.js` `config.json` files, `window.particlesJS`/`window.pJSDom`, and `.particles-js-canvas-el` keep working unchanged while automatically gaining off-screen and background-tab pausing, `fpsLimit` throttling, and `prefers-reduced-motion` static rendering, and unlocking modern tsParticles v3 `config.json` features (multi-shape, hover parallax, responsive breakpoints, themes) [517](https://github.com/okkur/syna/issues/517)
- author: Add standalone and slot-compatible `author` bio fragment [652](https://github.com/okkur/syna/issues/652)
- section_nav: Add `section_nav` fragment (with `navigation` alias) for previous/next page traversal within a section [326](https://github.com/okkur/syna/issues/326)
- fragments: Support Hugo `relref` front-matter links (`url_ref`, `item_url_ref`, `button_url_ref`, `redirect_url_ref`) across fragments and buttons [574](https://github.com/okkur/syna/issues/574)
- nav, footer, copyright: Support configurable menu names via `menu` and `social_menu` front-matter attributes [491](https://github.com/okkur/syna/issues/491) and multiple `nav`, `footer`, and `copyright` fragments per page with unique IDs and stacked sticky navbars [492](https://github.com/okkur/syna/issues/492)
- build, js: Add `disable_js` site and page option to suppress all theme, fragment, `config`, and analytics scripts [870](https://github.com/okkur/syna/issues/870)
- markup, styles: Support AsciiDoc (`.adoc`) pages, fragments, and subitems, and add base styles for AsciiDoc blocks and tables [742](https://github.com/okkur/syna/issues/742)
- seo, head: Add canonical URLs, multilingual `hreflang` (with `x-default`) links, `noindex` on 404 pages, and Schema.org JSON-LD structured data (`WebSite`, `Article`/`WebPage`, `BreadcrumbList`) [121](https://github.com/okkur/syna/issues/121)
- list: Support configurable `tile_background` (defaulting to `dark` on dark backgrounds) in tiled `list` fragments [886](https://github.com/okkur/syna/issues/886)
- styles: Support Font Awesome subsetting via `params.fontawesome.subsets`
- styles: Enable tabular numerals (`tnum`) in tables [659](https://github.com/okkur/syna/issues/659), lighten Font Awesome icon colors with `brightness(110%)` [658](https://github.com/okkur/syna/issues/658), and apply `object-fit: cover` to portfolio backgrounds (`.portfolio-background`) and circular member/author images [660](https://github.com/okkur/syna/issues/660)
- styles, a11y: Redesign inline `<code>` snippets and `<pre>` code blocks as rounded, hairline-bordered chips and panels using `--syna-code-*`/`--syna-pre-*` tokens with WCAG AA/AAA contrast across all section backgrounds and nested cards, distinct underlined `a > code` link states, `box-decoration-break: clone` line wrapping, `prefers-reduced-motion`, and `forced-colors` support
- i18n: Complete all 7 locales (`de`, `en`, `es`, `fr`, `nl`, `pt`, `ru`), wire remaining hardcoded template UI/ARIA labels (`contact.return`, `github.last_updated`, `navbar.toggle_navigation`, `navbar.breadcrumb`, `search.tags`, `search.categories`, `carousel.slideshow`, `carousel.slide`, `section_nav.aria_label`) through `i18n`, and fix untranslated or misspelled locale entries
- docs, exampleSite: Rework landing page [752](https://github.com/okkur/syna/issues/752), highlight runtime speed and asset splitting [761](https://github.com/okkur/syna/issues/761), document hero duotone/overlay readability [662](https://github.com/okkur/syna/issues/662), add W3C HTML/CSS conformance release checklist [636](https://github.com/okkur/syna/issues/636), and use `syna.okkur.org` vanity URLs [616](https://github.com/okkur/syna/issues/616)
- content: Support optional `sidebar.mobile_order = "top"` to render left or right sidebars above the main article on mobile viewports (`< 768px`)
- fragments: Flatten and optimize `layouts/partials/helpers/fragments.html` (eliminating nested `if` blocks, replacing `O(N²)` `where`/`in` scans with `O(1)` `newScratch` lookups, building `fragment_directories` directly in child-to-root order, and skipping redundant default-site `GetPage`/`AllTranslations` calls)
- release: Bump `VERSION` and `<meta name="theme-version">` to `v0.19.0-dev` on `master` to distinguish unreleased `v0.19.0` breaking changes from `v0.18.0`

## Fixes since v0.18.0

- styles, a11y: Add surface-aware `--syna-btn-outline-*` foreground, border, and hover contrast overrides in `syna.css` and `bootstrap-theme.css` so all `.btn-outline-*` variants maintain WCAG AA contrast (`>= 4.5:1` text, `>= 3.0:1` border) across `.bg-white`, `.bg-light`, `.bg-secondary`, `.bg-primary`, `.bg-dark`, `.bg-black`, and nested light `.card` elements
- styles, a11y: Fall back to `#000000` in `helpers/color-yiq.html` when `#212529` beats `#ffffff` against a mid-luminance background color (such as `#0095b6`) but fails WCAG AA `4.5:1`, and treat `#000000` as dark ink in `helpers/bg-is-light.html` and `assets/styles/tokens.css`
- search: Lower `minMatchCharLength` default in `assets/js/search.js` from `4` to `2` so short queries (`dns`, `api`, `git`, `ssl`, `toc`, `faq`, `go`) return matches, and allow overriding it via `min_match_char_length` (fragment / `[params.search]`) or `search_min_match_char_length` (`nav`)
- search: Extend `layouts/_default/index.json` (via `helpers/index-fragment-text.html`) to index visible text fields and subitems from display fragments (`hero`, `header`, `item`, `items`, `faq`, `member`, `author`, `stats`, `portfolio`, `pricing`, `carousel`, `buttons`, `contact`, `table`) alongside `content`, while keeping disabled, hidden, slotted, and chrome/utility fragments excluded
- a11y: Default fenced code block Chroma syntax highlighting from Hugo's low-contrast inline `monokai` (`#75715e` on `#272822`, `3.03:1`) to WCAG-AA `github-dark` (comment contrast `6.15:1`) via `layouts/_default/_markup/render-codeblock.html` and `helpers/highlight-default-style.html` when `[markup.highlight]` is left at Hugo's defaults (preserving explicit `style`, `noClasses = false`, `codeFences = false`, and per-block options), set `[markup.highlight] style = "github-dark"` in `exampleSite/config*.toml`, and document accessible highlight configuration in `docs/styling/`
- content: Allow untitled local `_index/content.md` fragments on section landing pages (`Kind == "section"`, excluding homepage and `_global/` fragments) to inherit `title` from `_index.md` when they are the sole visible `content` fragment without a body `<h1>` or primary heading, while keeping `date`/`categories` inheritance restricted to leaf bundle pages
- a11y: Add `helpers/has-body-h1.html` and inspect rendered/Markdown body `<h1>` headings across visible body-rendering fragments (including active slotted fragments) in `fragments-renderer.html`, `member.html`, and `content.html` before auto-promoting fragment titles to `<h1>` or inheriting leaf-bundle `title`, preventing duplicate `<h1>` headings on pages whose Markdown body starts with `# Heading` or raw HTML `<h1>`
- a11y: Automatically promote the first visible top-level non-chrome titled fragment heading to `<h1>` in `helpers/section-heading-level.html` when a page has no `<h1>` and no primary/explicit `<h1>` elsewhere (fixing `/search/` and standalone `content`/`docs`/`fragments` pages), add `title = "Documentation"` and shift body headings up one level on `exampleSite` docs/blog pages, and tighten `site_invariants_test.go` to require `h1Count == 1`
- exampleSite: Enable `exampleSite/content/fragments/toc/content.md` with `##`/`###` headings (matching `code-toc.md` and keeping `toc/content.md` copied as a companion in `devgen`) to fix broken in-page anchors on `/fragments/toc/` and remove the `isDemoTOC` exemption from `site_invariants_test.go`; replace the hardcoded root-relative `button_url` in `exampleSite/content/fragments/pricing/pricing/plan-2.md` with `#docs` and regenerate `dev/` fixtures

- docs, taxonomy: Document that disabling taxonomies completely on Hugo (`0.173+`) requires listing both `"taxonomy"` and `"term"` in `disableKinds` (`disableKinds = ["rss", "taxonomy", "term"]`) since omitting `"term"` still generates `/categories/<term>/` and `/tags/<term>/` pages

- exampleSite: Replace hardcoded root-relative links and ambiguous `url_ref` targets in `carousel`, `cookie`, `list`, `author`, `hero`, `item`, `member`, and `config` fragment demos with self-contained `#docs`/`#list` anchors, and convert root-anchored/ambiguous `{{< ref >}}` links across `exampleSite/content/{docs,fragments}` to relative refs so demos and docs embed cleanly under subpaths (such as `/syna/`) alongside host site pages

- a11y: Add `aria-hidden="true"` to all remaining decorative Font Awesome `<i>` icons across `nav`, `repositories_github`, `search`, `item`, `items`, `pricing`, and the `button` shortcode, and add explicit `aria-label` attributes to icon-only search, `repo_button`, and navbar custom buttons

- a11y, fragments: Emit `<h1 class="sr-only">` (or `<h1>` subtitle) in `hero` when `asset.image` is set without `subtitle` or when `title`/`title_page` are omitted, track page-level `<h1>` state so untitled single-`member` cards emit `<h1>` only when no primary page heading exists, and add `helpers/section-heading-level.html` so `member`, `list`, `portfolio`, `item`, and `content` sidebar slots never skip heading levels
- styles: Constrain Markdown and content images across all `.fragment img` and `.modal .content img` containers with `max-width: 100%` (and zero-specificity `:where(...[width][height]) { height: auto; }`) instead of scoping only to `article .content img`, preventing wide images from overflowing tiled `list` cards, `item` fragments, sidebars, and modals without affecting navbar logos or full-bleed background images

- urls, shortcodes: Resolve leading-slash `url` values relative to the site `baseURL` subpath in `helpers/url.html` and the `button`/`icon` shortcodes (while leaving `#...` current-page, external/scheme/protocol-relative URLs, and `lang_url = false` untouched), so `url = "/#section"` and `url = "/about"` behave consistently across menus, fragments, `404`, and shortcodes on subpath-hosted sites
- urls, nav, footer, copyright: Strip the `baseURL` subpath prefix before calling `relLangURL` on `[menu.*]` URLs (via `helpers/menu-url.html`) so subpath-hosted multilingual sites emit `/<subpath>/<lang>/...` instead of `/<lang>/<subpath>/...` or `/<lang>/<subpath>/<lang>/...`, and match the resolved URL for active-state highlighting in `nav`
- styles: Load site `assets/styles/custom.css` as a separate `custom.css` stylesheet after all theme and fragment-specific stylesheets so custom overrides keep precedence, and emit fragment stylesheets in a stable order
- exampleSite: Use `https://example.org/` as default `baseURL` in `exampleSite/config.toml` [893](https://github.com/okkur/syna/issues/893), [896](https://github.com/okkur/syna/issues/896)
- content: Move content sidebar below main article on mobile viewports (`< 768px`) [651](https://github.com/okkur/syna/issues/651)
- items, member, list: Align multi-column card and grid subsections when sibling titles wrap across multiple lines [654](https://github.com/okkur/syna/issues/654)
- nav: Close open dropdown menus on outside click, `Escape`, or opening another dropdown [826](https://github.com/okkur/syna/issues/826), fix mobile navbar collapse transition, default collapse state, brand home link, anchor link classes, and breadcrumb escaping and `aria-current` state
- nav: Fix invalid `ZgotmplZ` attribute on sticky navbars, move `--header-height` CSS into `<head>`, fix nil `[repo_button]` default icon formatting, apply `relLangURL` and `anchor` class to dropdown children, fix breadcrumb contrast class and taxonomy term crumbs, respect leaf-bundle `disable_js` in nav search scripts, and make `.scroll-to-top` keyboard-accessible (and omitted when JS is disabled)
- config: Emit `css` and non-JSX `js` `resource` entries once in `<head>` or `<body>` (respecting explicit `block = false`), keep `meta` HTML entries strictly inside `<head>`, and guard nil `resource` values
- graph, editor, hero, search: Fix invisible `text-white` title on `graph` fragments by passing `.self` to `section-header`, use sanitized `.id` selectors across `graph`, `editor`, `hero`, and `search`, resolve co-located JSON configs from the fragment's own directory (fixing `_global/` graphs/heroes/editors), assign unique `idPrefix` for secondary `editor` instances, avoid `alt="<nil>"` and empty `asset`/`header` tags in `hero`, and guard undefined `graph` API scopes in `graph.js`
- pricing: Render fragment Markdown intro body (`.self.Content`), properly HTML-escape `data-event-args` and emit structured JSON `data-event-payload` (fixing quotes, commas, colons, and numeric prices), use sanitized `.id` in click listener selector, and guard unknown plans in `pricing.js`
- search, head: Escape search result HTML and validate result URLs to prevent XSS, escape regex metacharacters in search highlighting, use `URLSearchParams` in `search.js` `param()`, coalesce stale async searches and handle missing `index.json`, scope search result `#summary-<name>-<key>` IDs, fix `window.onhashchange` `this` binding, guard malformed base64/percent-encoding and `=` splitting in `head.js`, avoid `$` corruption in `renderTemplate`, and index section `_index/` content fragments (skipping `disabled`/`hide` and special bundles) in `index.json`
- styles, a11y: Fix button and contextual link WCAG color contrast across fragment backgrounds [819](https://github.com/okkur/syna/issues/819), fix `404` dark-background heading contrast, and add accessible names to `member` and `author` social icon links
- urls, paths: Ensure header background images, stylesheets, and links obey `relativeURLs` [850](https://github.com/okkur/syna/issues/850), normalize Windows backslash `.File` paths in image and fragment helpers [630](https://github.com/okkur/syna/issues/630), remove hardcoded `content/` paths in `image`, `config`, and `404`, and fix subpage `index.json` search resolution
- fragments, multilingual: Fix intermediate section `_global` fallthrough without `_index.md`, untranslated fragment fallback on multilingual leaf bundles, subitem image resource fallthrough on `_index` headless bundles, and directory-bundle override precedence over flat `config` fragments
- modal, portfolio: Prevent modal top clipping on short viewports, avoid empty `img src` in modal template, skip loading `syna-portfolio.js` when no portfolio items use a modal, fix invisible icon contrast on `white`/`light` portfolio backgrounds, and stack icon-based portfolio cards cleanly so icons never overlap badges or descriptions
- head, markup: Guard empty description and social image meta tags, fix duplicate page key in Open Graph image resolution, prefer page `.Description` and collapse whitespace, fix double-escaped middot in `twitter:title`, replace deprecated `apple-mobile-web-app-capable` meta tag, fix invalid closing `img` tags and duplicate `class` attributes, HTML-escape extra table attributes with `<th scope="col">`, and respect Goldmark `unsafe` HTML setting in shortcodes
- contact, toc, js: Guard reCAPTCHA polling when no contact form is mounted, fix custom field fallback i18n key and phone `data-validation` quoting in `contact`, count ToC anchor links and match absolute `href`s in scroll highlighting, pass fragment `id` to container helper in `toc` and `repositories_github`, and deduplicate fragment script registrations
- particles: Translate legacy `particles.js` config options (`retina_detect`, `line_linked`, `value_area`, `out_mode`, `detect_on`, `onhover`, `onclick`, `grab.line_linked`, `push.particles_nb`, `remove.particles_nb`) before merging default tsParticles options so legacy values actually take effect
- list: Filter special `_index`/`_global` pages (including root-level) and sort globally in UTC before paginating, remove 10-item paginator truncation, guard nonexistent sections and negative `count`, honor explicit `section = ""`, fix duplicate `page` key in list item image dict, and generate unique collapsible IDs for flat files and repeated lists
- image, head, baseof: Enable monolingual `_global/` image resource lookup and prefer fragment-specific image paths, avoid overwriting `$page` to nil in `image.html`, pass `Site` for multilingual Open Graph image fallback, exclude `hide`/`disabled` fragments from `<head>` metadata and JSON-LD, replace `page-title.html` `.Store` mutation with local slice and inspect `_index/` bundles for untitled sections, and fall back to `.Site.Language.Name` in `<html lang>`
- templates: Move `deprecation-warning.html` `<script>` inside `<body>` (via `js.html`) and skip warnings for `hide = true` fragments, prioritize active language `_global/` on multilingual 404 pages, match BCP 47 regional language suffixes in `fragments.html`, allow `slot = ""` to render top-level and prefer `$real_page` language trimming in `fragments-renderer.html`, skip `hide = true` and deduplicate repeated slot fragment IDs in `slot.html`, exclude controller `index`/`_index` files in `subitems.html`, and safely format `errorf "%s"` in `warning.html`
- analytics: Fix Matomo SRI `g.crossOrigin` property casing and append `&rec=1` to the `<noscript>` tracking pixel URL
- contact, forms: Always scope form control, error, and status element IDs with `-<fragment-id>` (and disambiguate `form_id` and fragment container IDs against Markdown heading IDs via `-fragment`) to eliminate duplicate DOM IDs on pages with headings such as `## Name`, `## Email`, `## Copyright`, or `#### buttons`, and style/target `.generic-success`, remove invalid `type="text"` on `<textarea>`, strip HTML from `placeholder`, avoid duplicate `data-validation` attributes on custom fields, guard empty contact `email` in fallback errors, use `<button type="button">` for return-form, clone `validatorConfig` per form, fix `contact:update` to update live `.value` and re-validate, avoid re-disabling valid submit buttons during reCAPTCHA polling, widen email regex for `+` subaddressing and modern TLDs, escape validation error text, and serialize HTML5 input types while skipping disabled controls
- js: Fix `jq-helpers` event delegation with `.closest()`, guard null/empty selections and empty class tokens, honor `prefers-reduced-motion` in `$.scrollTo`, handle `204`/empty/non-JSON `200 OK` responses in `$.ajax`, restrict `main.js` event-link interception to same-origin/same-pathname links, ignore open mobile collapse when measuring sticky nav height, close dropdown menus on resize in `bootstrap-helper.js`, support multiple sticky sidebars in `content.js`, and guard empty array/container entries in `react.jsx`
- modal, collapse, scroll, carousel: Register `window.syna.showModal` synchronously on the appended modal element, guard empty `size`, manage `aria-hidden`, dismiss on `Escape`, move focus to close button (fixing `.modal` `visibility` transition timing) and restore trigger focus before hiding; add keyboard activation on portfolio modals; guard missing collapse targets and nested anchor clicks, derive open state from `.show` or `aria-expanded`, and add keyboard toggle support for `role="button"`; use passive scroll listeners and URL-based origin/path/decoded-hash matching in scroll-spy/TOC highlighting; track hover and focus pause independently, clear swipe state on `touchcancel`/`pointercancel`, and ignore mouse drags with active text selection in carousels
- bitcoin-lightning: Guard `user_input` with `reflect.IsMap` so `user_input = false` cleanly disables custom amount input, cancel stale verify poll loops with a monotonic run ID, fall back to `data-i18n-default-error` on non-JSON HTTP error responses, strip `lightning:` prefix from returned invoices, uncheck preset radios on `pricing:change`, recognize ISO fiat codes in `parseIncomingAmount`, and support optional `fragment`/`target` event routing
- fragments, helpers, shortcodes: Forward `bg` and `root` to `section-header.html`, emit RFC 3339 `<time datetime>` in `publish-date.html`, add `aria-current="page"`/`sr-only` and `aria-disabled="true"` in `pagination.html`, guard missing/short `table` headers and empty icon links with accessible labels, guard missing positional args in `align`/`icon`/`button` shortcodes, remove double `markdownify` on member `.Content` (fixing default `unsafe = false`) with accessible multi-member icons/border/visible-count filtering, match `item.html` closing `</a>` and wrap mobile assets without dead buttons, add missing space before `style=` and fallback `alt`/`role="button" tabindex="0"` in `portfolio.html`, guard nil targets and deduplicate `#TableOfContents` IDs across multiple TOCs while styling `.toc nav`, clean FAQ slugs/fix `data-parent="#..."`/add keyboard attrs and no-JS `.show`, guard nil `Site.Params.name` and replace `text-lg-none` in `copyright.html`, guard empty footer titles/URLs with `justify-content-start` and `bg = "black"`, add `<iframe>` `title` and guard empty `media_source` in `embed.html`, add `rel="noopener noreferrer"` and missing `user` warning in `repositories_github.html`, skip empty `items` asset links, remove dead vars in `header.html`, and omit carousel controls/indicators when `disable_js = true`
- styles: Fix `.modal:not(.show) .modal-dialog` descendant selector and preserve `:focus-visible` outline; move mobile `.search-results-container.show` hide rule into `search.css` after `.show` with high-contrast headings/links on dark/primary/secondary backgrounds; exclude dropdown/page/alert links from `.fragment.bg-*` overrides, fix nested card link cascade, remove redundant bare `pre`, narrow `.items-column` `display: contents` selector, hide collapsed `.faq`/`.list` panels with `visibility: hidden`, use `--syna-on-primary` on `.scroll-to-top`, remove dead `.currency-*` rules, and disable transitions/fixed parallax under `prefers-reduced-motion`; tokenize `.table-dark`, protect `events-github` light-card links and dark empty/error contrast, reset light-card table text inside `.bg-dark`, raise `.cookie-banner` `z-index` to `10010`, align pricing highlight negative margin to `992px`, remove stray row-2+ `border-left` and improve primary `:focus-visible` in `stats.css`, and improve `.form-error` and primary active carousel indicator contrast
- i18n, docs, exampleSite: Fix Dutch (`op, op` → `op via`), French (`contacté` → `contactés`), and English (`can not` → `cannot`) translation typos and normalize `GitHub`/`JavaScript` capitalization across all 7 `i18n/*.yaml` files; remove redundant `fa-stack-2x` from `footer_social` GitHub icon class in `exampleSite` configs; fix missing `https://` on `base64encode.org` and `formspree.io` links, fix `disabled`/`hide`/`contact.defaultMessageError` doc references, and add `stats` to `exampleSite/content/dev/empty-subitems/`
- test-harness: Reset cookies, emulated media, and origin storage in `testkit` browser sessions, set `hasVisited` before status checks in `VisitStatus`, scroll elements into view in `ClickTopLeft`, and enable CDP `Log.enable`; nil-guard `(*HTMLNode).ID()` and parse `<textarea>`/`<title>` as RCDATA; walk upward for `theme.toml`+`layouts/` in `RepoRoot()` and `devgen`; match `loaderId`, enforce HTTP 2xx and zero browser errors, compute per-visit `LayoutCount`/`TaskDuration` deltas, and check `FCPMS` regressions in `perf`; strip whitespace-trimmed Go template comments, scan `.json`/`.xml`/`.html` under `layouts/`, and assert zero `ZgotmplZ` in `repo_hygiene_test.go`
- audit, js: Harden mobile dropdown toggles, scroll-spy hidden fragments and sticky `.content-sidebar` exclusion (including slotted sidebar fragments), `hero.js` null guards, and CSS selector escaping; harden `contact` reCAPTCHA/validator/serialization, `head` `Stream`/template helpers, `bitcoin-lightning`, `pricing`, `stripe`, `events-github`, `modal` (collapsing empty `.modal-background`), `carousel`, and `cookie` scripts
- audit, templates, urls: Reset paginator counters and local vars in `list-pages`, fix slot/react ID collisions and paginated background `relpath`, enforce 2-level active host checks for hidden/disabled/slotted fragments in `head.html` and `fragments.html`, unify `url`/`menu-url`/`image`/`config`/`embed`/`footer`/`nav`/`table` helpers with `is-anchor.html` across fragments, remove `"lang_url" false` callers, escape script attributes, guard bool-vs-map params and falsy `0` values, sanitize inline CSS values, handle root `.File.Dir`, and standardize `container.html` `id` fallbacks
- audit, a11y, i18n: Unify heading hierarchy across all remaining fragments with pure `section-heading-level.html` and accurate `page_has_h1` tracking; move `<article>` before `.content-sidebar` in `content.html` across all `align`/`mobile_order` combinations; add sibling `<button class="collapse-toggle">` in `list.html` and accessible names/labels/FA6 skiplist across `embed`, `nav`, `search`, `contact`, `toc`, `pagination`, `table`, `buttons`, `author`, `member`, `items`, `section_nav`, `graph`, and shortcodes; harden `disable_js = true` fallbacks across interactive fragments; add `embed.default_title`, `list.pagination_aria_label`, `toc.aria_label`, and `modal.close` across all 7 `i18n/*.yaml` locales
- audit, styles: Enforce WCAG 2.1 AA contrast across primary/secondary/dark surfaces (adding `.text-on-primary`, darkening links, `.btn-link`, `.btn-success`, `.badge-success`, feedback/alert/muted tokens, and avoiding matching button/badge colors on matching fragment backgrounds) and across `member`, `author`, `item`, `items`, `copyright`, `pricing`, `stats`, `table`, `portfolio`, `carousel`, `faq`, `events-github`, `search`, and `form`; compact nested surface/table selectors with `:is()`; fix `bitcoin-lightning` `.d-flex`/`.d-none` conflict, scope `form.css` rules to `form.contact`, keep `cookie-banner--static` in normal flow (`z-index: auto`) below sticky nav (`10000`) < fixed cookie (`10010`) < `.modal` (`10020`), fix scrollable mobile navbars, `prefers-reduced-motion` fixed parallax/layer resets, `faq` expanded `max-height`, `pricing` `min-height`, `portfolio` overlays, `stats` minified column classes, `carousel` mobile padding, `767.98px` breakpoints, `tfoot` borders, and hero/stats/carousel mobile word-wrapping
- audit, tests: Expand `TestExampleSiteBuiltHTMLInvariants` (heading hierarchy, single-`<h1>`, accessible names, `target="_blank"` `rel`, FA6 `aria-hidden`), upgrade `TestDevColorsButtonAndFragmentContrast` to WCAG 2.1 AA across all `dev/colors/` fragment pages and `/404.html`, extend `TestMobileWordWrapLongUnbreakableTokens` and reduced-motion checks, add bare/compound `.bg-*` scans and `TestFragmentTemplateContracts`, expand `js_test`/`head_css_test`/`head_metadata_test` coverage matrices, and add E2E regressions for `bitcoin-lightning` coexistence, z-index stacking, minified flat `stats`, `search.js` `javascript:` blocking, and multi-instance fragment isolation
- tests: Add partial tests for `relpath`, `js-disabled`, `filter-special-pages`/`list-pages`, `table` helper, and `slot`/`subitems`; expand `head_css_test.go` (`bitcoin-lightning.css`, `stats.css`, missing FontAwesome subset error) and `js_test.go` (`syna-bitcoin-lightning`, `syna-bitcoin-lightning-bolt12`, `syna-carousel`, `syna-cookie`, `syna-events-github`); add E2E `404_test.go` covering `/404.html` and `redirect_url`
- portfolio: Keep foreground `.portfolio-image` assets contained without cropping or upscaling (`object-fit: contain`) while scoping `object-fit: cover` to `.portfolio-background` and opt-in `image_fit = "cover"`
- analytics: Omit `setCookieDomain` in Matomo/Piwik tracking when `disable_cookies = true` (keeping `setDomains` for outlink tracking), and preserve `piwik.php`/`piwik.js` default filenames for legacy `[params.analytics.piwik]` configs
- portfolio, modal: Propagate `.portfolio-image` and `.portfolio-background` `alt` text into modals (and clear stale `alt` attributes when hidden), and support optional `modal = false` on portfolio fragments and items to render static unlinked cards without loading `syna-portfolio.js`
- nav, scroll: Collapse the mobile `.navbar-collapse` menu synchronously (temporarily disabling its CSS transition and forcing reflow) before calling `scrollIntoView` on same-page `.anchor` clicks so target headings do not overshoot above the viewport when the menu finishes collapsing
- portfolio, styles: Wrap badges inside `.badge-container` (`flex-wrap: wrap; gap: 4px 8px`, removing `margin-right: 8px`) so narrow cards no longer clip badges horizontally, and place `.badge-container` in flex flow on icon-based portfolio cards so wrapped badge rows never overlap `.portfolio-icon`
- portfolio, styles: Load `styles/syna/modal.css` only when at least one `portfolio` fragment on the page has a modal-enabled item (sharing `helpers/portfolio-has-modal.html` with `syna-portfolio.js` loading)
- fonts: Move theme Font Awesome `.woff2` files from `static/fonts/` to `assets/fonts/` and publish only the subsets referenced by active Font Awesome stylesheets to `public/fonts/` (omitting all theme font files when `params.fontawesome.disabled = true`), while preserving site `static/fonts/` and `assets/fonts/` overrides
- portfolio, styles: Emit `has-image` on portfolio cards with `[asset]` images and lay out labeled contained foreground-image cards and `.has-background` cards with foreground images or icons using CSS Grid so wrapped `.badge-container` rows (and descriptions) never overlap the foreground logo or icon while keeping `image_fit = "cover"` and background-only cards overlaid
- search: Pipe `.Plain` through `htmlUnescape` in `index.json` so HTML entities (`->`, `"`, `&`) are not double-escaped by `search.js` `escapeHTML()` in rendered snippets or Fuse.js matching
- content: Restrict automatic leaf-bundle `index.md` title inheritance in untitled `content` fragments to pages with a single visible top-level `content` fragment and no `hero`, `header`, or `title_page = true` fragment (and never inside slots)
- stripe, pricing: Skip loading `styles/syna/stripe.css` in `head.html` when a `stripe` fragment has invalid configuration (e.g. under `HUGO_DEMO_MODE=true`), emit `<button type="button">` instead of `<a href="">` for event-only `pricing` plan buttons, and include a v0.19.0 migration hint in `stripe.html` errors when legacy `post_url` or `stripe_token` keys are present
- styles, a11y: Darken default `--syna-secondary` from `#868e96` to `#5a626a` for reliable WCAG AA contrast across text, `.btn-outline-light`, and `.text-secondary`, emit `.text-on-secondary` (`var(--syna-on-secondary)`) in `text-color.html` on `bg-secondary`, remove dark `--syna-primary` mixing on `.bg-secondary` links and adapt `.bg-secondary .nav-link`/navbar luminance and `.bg-dark .text-secondary` contrast to theme tokens
- nav, scroll: Close any open mobile `.navbar-collapse.show` when clicking a same-page `#hash` link outside `.navbar-collapse` (such as TOC or content anchor links)
- templates: Emit a `syna-non-headless-bundle` build warning via `warnidf` when an `_index/index.md` or `_global/index.md` bundle lacks `headless = true` (which otherwise silently publishes duplicate `/.../_index/` or `/.../_global/` pages)
- item: Remove invalid nested `.row` wrappers around desktop `pre`/`post` captions in `item.html`, switch them to `d-lg-block`, and add `text-center` to the desktop media `.row` so single- and multi-line captions center cleanly
- styles, a11y: Scope `.bg-dark`, `.bg-primary`, and `.bg-secondary` rules in `search.css`, `events-github.css`, `stats.css`, `form.css`, and `carousel.css` to `.fragment` (`.fragment.bg-*` / `.fragment .bg-*`) so `<body class="bg-*">` (default `bg-secondary`) no longer leaks white or dark-surface styles onto light/white fragments, and apply `--syna-on-*` colors to `a.result` in dark/colored `search` fragments
- templates, search: Prevent auto-generated sections (where `.File` is nil) from inheriting homepage `_index` content in `index.json` and `helpers/page-title.html`, exclude `hide`/`disabled` content fragments from `page-title.html`, and migrate shortcode helpers from `.Scratch` to `.Store`
- fragments: Guard missing `config.json`/`ui.json`/`schema.json` in `graph` and `editor` (avoiding `JSON.parse("")`), validate `recaptcha` as a table with `sitekey` and deduplicate duplicate `form_name` IDs in `contact`, render `company` in multi-member grids, remove the redundant `-index` filename filter in `member`/`items`/`faq`, validate CSS lengths and escape background URLs in `portfolio`/`carousel`/`helpers/container`, omit empty portfolio label icons, preserve `price = 0` and digit-leading IDs in `pricing`, and honor custom fragment `.id` in `404`
- a11y, templates: Add accessible names and `aria-hidden="true"` icons in `buttons`, `footer`, `nav`, and the `icon` shortcode; add Escape/focusout closing and `aria-expanded`/`aria-live` to nav search using `document.getElementById`; add `role="button"`, `tabindex="0"`, `aria-controls`, and `aria-expanded` to collapsible `list` items (stripping them in `collapse.js` when empty)
- js: Add modal focus trap and `aria-modal`/`aria-labelledby` support, discard stale in-flight Bitcoin Lightning invoice responses on amount change, deduplicate concurrent `index.json` fetches and highlight raw text before escaping in `search.js`, scope reCAPTCHA calls per widget and reset after submit in `contact.js`, buffer unpublished `Stream` events for late async bundles in `head.js`, restore focus on cookie banner dismissal and dropdown Escape (in both `bootstrap-helper.js` and `main.js`), and move `parallaxScheduled` above the IIFE in `scroll.js`
- docs, tests: Fix unclosed `<details>` in `exampleSite/content/fragments/graph/code-stats.md`; update `embed`, `nav`, `list`, `contact`, `content`, `cookie`, and `multilingual` docs; expand unit/E2E coverage, tighten repo hygiene/version/i18n/CHANGELOG invariants, and add site-wide built `exampleSite` HTML invariant and fragment crawl tests
- nav, search, styles: Pass `background = "white"` from `nav.html` to `helpers/search-result-template.html`, forward `.background` into `helpers/text-color.html`, and reset `.text-secondary` inside `.search-results-container` on dark navbars so navbar search dropdown snippets render with WCAG AA contrast across all navbar backgrounds
- styles: Apply `overflow-wrap: break-word` to `.content-body`, `.fragment p`, and `.fragment li` (and clamp prose flex/grid wrappers with `min-width: 0` / `max-width: 100%` / `minmax(0, 1fr)`) so long unbreakable tokens (FQDNs, URLs, hashes) wrap cleanly on narrow viewports without affecting normal word wrapping
- search: Omit pages without non-empty, enabled, visible `content` fragments from `index.json` (scanning all visible `content` fragments instead of only the first), filter entries without usable `contents` and fall back to the `noResults` template in `search.js` so blank search result containers are never rendered, and add `[build] list = "never"` to `exampleSite/content/search/index.md`
- exampleSite: Replace the dead external `http://wiki-devel.sugarlabs.org/images/e/e2/Arrow.cur` cursor URL in `exampleSite/content/fragments/config/` (`config.md` and `code-config.md`) with a self-contained inline SVG `data:` URI so the config showcase works offline without mixed-content requests or E2E load timeouts
- exampleSite: Replace external Bootswatch CSS in `exampleSite/content/fragments/config/` with a local page-bundle stylesheet (`custom-theme.css`) overriding `--syna-primary`, and remove the Bootswatch resource-error exemption from E2E fragment crawl tests
- exampleSite: Replace the external MailerLite iframe in `exampleSite/content/fragments/embed/` and generated `dev-embed` fixtures with a self-hosted static HTML demo (`/embeds/newsletter.html`), and remove the double-escaped `&amp;showinfo=0` query parameter from the YouTube embed example
- ids, js: Add shared `helpers/sanitize-id.html` and `helpers/claim-id.html` helpers to sanitize whitespace/metacharacters and deduplicate IDs across fragments, slots, subitems, headings, `contact` forms/fields, `faq`, `list`, `editor`, `toc`, and companion elements; make the React portal mount conditional and reserved as `#syna-react-root`; move hidden `portfolio` modal HTML into `<template class="content">` to avoid duplicate DOM IDs; add `safeQueryAll` guards in `jq-helpers.js`
- templates, i18n: Add `helpers/normalize-fragment-name.html` and `helpers/visible-fragments.html`; strip explicit default-language suffixes on secondary-locale fallthrough; keep raw HTML `type = "icon"`/`"css"` entries in `<head>` in `helpers/config.html`; remove remaining `safeHTMLAttr` wrappers in `js.html`, `head.html`, and `list.html`; add `reflect.IsMap`/`reflect.IsSlice`, nil `[asset]`, and negative/zero `count` guards across fragments; filter `hide`/`disabled` subitems consistently; warn on legacy non-FontAwesome `.scss` files even when Font Awesome is disabled; gate conditional JS loading in `faq` and `pricing`; localize remaining strings in `nav`, `carousel`, `bitcoin-lightning`, and `events_github` across all 7 `i18n/*.yaml` locales and fix `Javascript` typo in `de.yaml`
- a11y, fragments: Propagate `in_slot`/`data`/`page_scratch` across all `section-header.html` callers; fix `author`, `cookie`, `editor`, `react-portal`, and `hero` heading/contrast handling; mount modals lazily with semantic heading tags; replace built-in UI chrome Font Awesome icons with inline SVGs (removing legacy `fa fa-search` in `search.html`); fix accessible names, `role="combobox"`/`aria-live`/`aria-describedby`/`aria-invalid`, `aria-current="page"`, native `<button class="portfolio-trigger">` in `portfolio`, focus restoration in `scroll`/`contact`/`bitcoin-lightning`, `disable_js = true` fallbacks (`nav` `<details>`, stacked `carousel`, `search`/`graph`/`editor`/`react-portal` notices), and HTML5/grid nesting in `copyright`, `item`, and `stats`
- urls, styles, js: Support `relativeURLs = true` search index links via `data-index-url` and `relative_permalink`; pass `site_rel = true` in `embed`; normalize `helpers/container.html` fallback and `nav` dropdown active state; add `url_ref`/`button_target` aliases in `carousel`; harden `search.js` (`//` and `/\` URL blocking, shared index cache, `queryParam`), `events-github.js` (in-flight fetch coalescing), `bootstrap-helper.js` (live queries), `form-validator.js` (multi-listener `addEventListener`), `stripe.js` (`targetFragment` trim), `jq-helpers.js` (empty `.serialize(true)`), and `head.js` (`SynaAPI.update` falsy values); add `helpers/bg-is-light.html`, `.bg-black`/`--syna-black`/`--syna-on-black`, `.text-on-{success,info,warning,danger}` utilities, adaptive inline-code pill tokens (`--syna-{primary,secondary,dark}-code-bg`), and `:is()`-compacted `syna.css` link/code/table/overflow-wrap rules; qualify `exampleSite` `ref` links, replace bare `#` demo links, fix `embed_subscribe` to use `media_source`, fix typos, and regenerate `exampleSite/content/dev/`
- tests: Tighten `testkit/html.go` to reject closing void tags, duplicate attributes, and unclosed comments; replace raw `AllowWarnings: true` callers with `ExpectedWarnings`; add repo hygiene, offline Go module zip proxy loading, shared normal/`--minify` site invariants (IDREFs, URL syntax, nested interactive, heading-in-`[role="button"]`, bare `<input aria-expanded>`), full 31-page `dev-colors` contrast sweep, dynamic all-34-fragment and fuzz matrices, paginator `.Store` isolation, `disable_js` and multi-instance E2E coverage, JS hardening and responsive/reduced-motion/table-cascade E2E tests, and partial edge-case unit tests

---

# v0.18.0

_2026-12-02_

- [Downloads for v0.18.0](https://syna.okkur.org/releases/v0.18.0)
- [Changelog since v0.17.4](#changes-since-v0174)

## Documentation for v0.18.0

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.17.4

- BREAKING: build: Restore compatibility with modern Hugo (`>= 0.141.0`, tested with `v0.170.1`), Dart Sass (`sass-embedded`), and Webpack 5:
  - Minimum Hugo version in `theme.toml` was raised from `0.76` to `0.141.0`; `resources.ToCSS` / `resources.PostCSS` were replaced with `css.Sass` / `css.PostCSS`, and templates use Hugo's `try` and `.Site.Language.Locale`. Upgrade Hugo to `>= 0.141.0`.
  - `node-sass` was replaced with Dart Sass (`sass-embedded`), and Webpack was upgraded from v4 to v5. Ensure Dart Sass (`sass`) is installed on `PATH` and update local Node build dependencies if building theme assets.
- BREAKING: contact: Remove Formspree-specific POST URL handling [837](https://github.com/okkur/syna/pull/837):
  - The `contact` fragment no longer auto-generates `action="https://formspree.io/<email>"` or sets `data-has-formspree="true"` from `email`. Set `post_url` explicitly to your full form endpoint URL (e.g. `https://formspree.io/f/<form-id>`).
- BREAKING: repositories_github: Migrate from removed `getJSON` to `resources.GetRemote`:
  - Failed or unreachable requests to `https://api.github.com/users/<user>/repos` now fail the build with `errorf` instead of silently falling back to an empty list. Ensure network access (or cached resources) is available when building sites using `repositories_github`.
- BREAKING: analytics: Replace removed `_internal/google_analytics_async.html` with `_internal/google_analytics.html` [895](https://github.com/okkur/syna/pull/895):
  - Legacy Universal Analytics (`googleAnalytics = "UA-..."`) async tracking is no longer supported; migrate your site configuration to GA4 (`[services.googleAnalytics] id = "G-..."`).
- BREAKING: build: Support `HUGO_DEMO_MODE` environment variable alongside `DEMO_MODE`:
  - Modern Hugo's default `security.funcs.getenv` allowlist blocks `DEMO_MODE`; use `HUGO_DEMO_MODE=true` instead (or explicitly allowlist `DEMO_MODE` in `[security.funcs] getenv`).
- nav: Support `buttons` fragment usage within navbar [864](https://github.com/okkur/syna/pull/864)
- pricing: Add red icons CSS support with example [866](https://github.com/okkur/syna/pull/866)
- i18n: Add missing English and French translation strings [853](https://github.com/okkur/syna/pull/853), [854](https://github.com/okkur/syna/pull/854), [855](https://github.com/okkur/syna/pull/855)
- Update GitHub issue templates to YAML forms [876](https://github.com/okkur/syna/pull/876)

## Fixes since v0.17.4

- Keep consistent color for code block background [897](https://github.com/okkur/syna/pull/897)
- Fix deprecated `taxonomyTerm` usage [894](https://github.com/okkur/syna/pull/894)
- search: Fix search for websites using subpaths in `baseURL` [883](https://github.com/okkur/syna/pull/883), [889](https://github.com/okkur/syna/pull/889)
- list: Fix pagination and guard nil `.File` / empty content fragments [888](https://github.com/okkur/syna/pull/888)
- footer: Fix social footer links [873](https://github.com/okkur/syna/pull/873)
- fragments: Replace invalid template function usage for Hugo `v0.92.2+` [869](https://github.com/okkur/syna/pull/869)
- contact: Display configured error message on contact page [856](https://github.com/okkur/syna/pull/856)
- Fix typo in `CHANGELOG.md` [841](https://github.com/okkur/syna/pull/841)

---

# v0.17.4

_2020-10-23_

- [Downloads for v0.17.4](https://syna.okkur.org/releases/v0.17.4)
- [Changelog since v0.17.3](#changes-since-v0173)

## Documentation for v0.17.4

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.17.3

- Global variable hide similar to "disabled" [817](https://github.com/okkur/syna/pull/817)
- repositories_github: Add allow list attribute [815](https://github.com/okkur/syna/pull/815)

## Fixes since v0.17.3

- Fix "read more" link on tiled list [832](https://github.com/okkur/syna/pull/832)
- Fix disabled attribute on subitems [829](https://github.com/okkur/syna/pull/829)

---

# v0.17.3

_2020-07-25_

- [Downloads for v0.17.3](https://syna.okkur.org/releases/v0.17.3)
- [Changelog since v0.17.2](#changes-since-v0172)

## Documentation for v0.17.3

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.17.2

- list: Update whitespace in list mode [776](https://github.com/okkur/syna/pull/776)
- portfolio: Add support for background image on portfolio overlays [802](https://github.com/okkur/syna/pull/802)
- repositories_hithub: Added new fragment to fetch and display user repositories from Github [803](https://github.com/okkur/syna/pull/803)
- Update documentation
- Added more tests

## Fixes since v0.17.2

- nav: Add support for nested menus by adding dropdowns [781](https://github.com/okkur/syna/pull/781)
- nav: Fix the bug that prevented search from working if there were multiple nav fragments in one page [782](https://github.com/okkur/syna/pull/782)
- content: Fix sticky sidebar issues [788](https://github.com/okkur/syna/pull/788)
- items: Fix overflowing image issue [794](https://github.com/okkur/syna/pull/794)
- Fix multilingual pages not showing subitems of fragments in non default language page [800](https://github.com/okkur/syna/pull/800)

---

# v0.17.2

_2020-06-01_

- [Downloads for v0.17.2](https://syna.okkur.org/releases/v0.17.2)
- [Changelog since v0.17.1](#changes-since-v0171)

## Documentation for v0.17.2

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.17.1

- Spanish translation (now supporting Spanish, French, Dutch, English, German and Portuguese) [772](https://github.com/okkur/syna/pull/772)

## Fixes since v0.17.1

- Fix faulty conditional that broke compatibility with Hugo v0.72.0 [774](https://github.com/okkur/syna/pull/774)

---

# v0.17.1

_2020-05-23_

- [Downloads for v0.17.1](https://syna.okkur.org/releases/v0.17.1)
- [Changelog since v0.17.0](#changes-since-v0170)

## Documentation for v0.17.1

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.17.0

- Allow custom inputs in the contact form [754](https://github.com/okkur/syna/pull/754)

## Fixes since v0.17.0

- Fix duplicate section pages in list fragment [755](https://github.com/okkur/syna/pull/755)
- Fix a bug that caused subsections be shown if the config was set to not show them or show duplicate subsections if config was set to show them.
- hero: Fix image.height and image.width [768](https://github.com/okkur/syna/pull/768)
- contact: Fix alignment of contact fragment's submit button when recaptcha is not fully loaded [767](https://github.com/okkur/syna/pull/767)
- config: Fix duplicated output [765](https://github.com/okkur/syna/pull/765)

---

# v0.17.0

_2020-04-24_

- [Downloads for v0.17.0](https://syna.okkur.org/releases/v0.17.0)
- [Changelog since v0.16.2](#changes-since-v0162)

## Documentation for v0.17

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.16.2

- Dutch translation (now supporting French, Dutch, English, German and Portuguese)

## Fixes since v0.16.2

- Fix date_format not being used [738](https://github.com/okkur/syna/pull/738)
- Remove relLangURL for assets [732](https://github.com/okkur/syna/pull/732)
- Fix list section path in exampleSite [726](https://github.com/okkur/syna/pull/726)

---

# v0.16.2

_2020-03-23_

- [Downloads for v0.16.2](https://syna.okkur.org/releases/v0.16.1)
- [Changelog since v0.16.1](#changes-since-v0161)

## Documentation for v0.16

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.16.1

- `portfolio`: Add support for icons
- `hero`: Remove leftover particle code, when disabled
- `item`: Images and icons can now have urls
- Add linter and fixer for JS files
- Migrate to Hugo's internal [opengraph template](https://gohugo.io/templates/internal/#open-graph)

## Fixes since v0.16.1

- Fix release links

---

# v0.16.1

_2020-01-24_

- [Downloads for v0.16.1](https://syna.okkur.org/releases/v0.16.1)
- [Changelog since v0.16.0](#changes-since-v0160)

## Documentation for v0.16

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.16.0

- Add alpha support for multilingual websites [687](https://github.com/okkur/syna/pull/687)
- Add e2e tests via Cypress

## Fixes since v0.16.0

- `contact`: formspree forms now work synchronously [689](https://github.com/okkur/syna/pull/689)
- `list`: Fix list fragment not working on some sections [688](https://github.com/okkur/syna/pull/688)
- Fix language code prefix of static assets [680](https://github.com/okkur/syna/issues/680)
- Fix incorrect language config key [684](https://github.com/okkur/syna/pull/684)
- Fix events not firing [681](https://github.com/okkur/syna/pull/681)
- Fix FAQ card width overflow on mobile [673](https://github.com/okkur/syna/pull/673)

---

# v0.16.0

_2019-12-31_

- [Downloads for v0.16.0](https://syna.okkur.org/releases/v0.16.0)
- [Changelog since v0.15.0](#changes-since-v0150)

## Documentation for v0.16

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.15.0

- Support Hugo v0.61
- Move skeleton css to theme side
- Helper classes for each section and containers #665
- Add Cypress based tests using Github actions #647 #666
- Use unsafe markdown configuration due to Hugo change #645
- Bootstrap update to v4.4.1
- `content`: Added defaulting for page title from content fragment #670
- `content`: Add addtional content fragment documentation #668
- `content`: Content fragment now supports `padding` variable like other fragments using container helper
- `hero`: Add minHeight parameter
- `list`: Add optional sort order to lists

## Fixes since v0.15.0

- Fix default list order #669
- Remove unnencessary markdownify calls #646
- Refactor modal html into js code #643
- Fix \_index being added into lists #610
- Fix subdirecotry fragments not working #588
- Remove extra space before codeblocks #605
- `events`: Fix missing character issue in published events with question marks in arguments #608
- `list`: Fix child depth #606
- `404`: Fix fragments not showing on 404 page #589

---

# v0.15.2

_2019-10-16_

- [Downloads for v0.15.2](https://syna.okkur.org/releases/v0.15.2)
- [Changelog since v0.15.1](#changes-since-v0151)

## Documentation for v0.15.2

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.15.1

- Add support for sort order in the list fragment #583
- Add minHeight param to hero fragment #571
- Bump Hugo's minimum required version to v0.58 #588

## Fixes since v0.15.1

- Fix fragments not showing in the 404 page #575
- Fix global fragments with subitems showing warning #582
- Fix toc list displaying pagination in docs
- Fix extra padding on code blocks #603
- Filter special pages out of list fragment's displayed pages #595
- Fix children deptch in toc #596
- Fix bad split in event params (pubsub) #594

---

# v0.15.1

_2019-05-27_

- [Downloads for v0.15.1](https://syna.okkur.org/releases/v0.15.1)
- [Changelog since v0.15.0](#changes-since-v0150)

## Documentation for v0.15.1

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.15.0

## Fixes since v0.15.0

- Add the new auto generated files (have been missed in a previous commit)
- Move syna-grid.css from user side to theme side (bad approach, removes it from user side at least)
- Fix the .Dir deprecation warning, I have no idea how these are popping up

---

# v0.15.0

_2019-05_

- [Downloads for v0.15.0](https://syna.okkur.org/releases/v0.15.0)
- [Changelog since v0.14.0](#changes-since-v0140)

## Documentation for v0.15

[Documentation](https://syna.okkur.org/docs) _Documentation defaults to latest release_

## Changes since v0.14.0

- BREAKING: `item`: Item URL configuration is now `item_url` instead of `url`
- BREAKING: Custom JS and CSS within config.toml are replaced by `config` fragment
- Huge documentation overhaul
- Accesibility improvements via `alt` and `sr-only` tags
- Code snippets and inline code are more readable (invert background)
- Contrast improvements for text, buttons and backgrounds
- Add Title_align for better control of headers
- Enable and document usage of FontAwesome Pro
- Upgrade FontAwesome
- Show scrollspy and active page to navbar and sidebar based navbars
- Resize images automatically with the exception of `static/` based ones
- Use favicon.svg and favicon.png, if defined
- Add slot feature to combine various fragments
- Add support for social media cards
- Ability to create documentation via `content` and `list` using sidebar slots
- `list`: Add collapsible items
- `nav`: Add sticky option
- `hero`: Ability to customize particle.js
- `pricing`: Add plan:change event
- New: `events`: Client side pubsub like event framework including triggering events via URL
- `events`: Base64 obfuscated event URLs
- New: `stripe`: Add payments fragment based on stripe
- `stripe`: Prevent double charges by disabling button
- `stripe`: Add multiple price option
- `stripe`: Add custom price option
- New: `graph`: Add chart.js fragment
- New: `TOC`: Add table of contents fragment
- New: `config`: New config fragment to inject custom assets such as `meta`, `link` or `script`
- New: `header`: Add separate header fragment

## Fixes since v0.14.0

- Fix consistency of header margins
- Retriggering an event will clear fields
- `stripe`: Fix multiple Stripe fragments on a single page
- `contact`: Fix Recaptcha positioning
- `contact`: Make contact form async even within Firefox
- `table`: Optimize darker background colors
- `content`: Sidebar margin fixes
- `404`: Fix layout issues
- `editor`: Fix editor not always loading
- `react-portal`: Fix portal not always loading

---

# v0.14.0

_2018-10-15_

- [Downloads for v0.14.0](https://syna.okkur.org/releases/v0.14.0)
- [Changelog since v0.13.0](#changes-since-v0130)

## Documentation for v0.14

[Documentation](/tree/v0.14/docs)

## Changes since v0.13.0

- BREAKING: Fragment lookup order was broken in v0.13. Please check your fragments are overwritten as expected.
- BREAKING: `item`: Icons should be placed under `asset` table
- BREAKING: `items`: Icon for each column should be placed under `asset` table
- BREAKING: `logos`: Deprecated `logos` fragment in favor of `items` fragment
- BREAKING: `header`: `align` variable is changed to `header_align`
- Some colors have slightly changed. The change is a major internal overall. It's not considered a breaking change but please review your design.
- `nav`: Breadcrumb support added using `breadcrumb: false/true` and `breadcrumb_level: 1`
- `table`/`item`: Extract table into its own helper
- `list`: Display date and category for pages
- `list`: Pagination is now supported
- `list`: Change page title size based on visibility of summary
- `list`: Add ability to use a custom summary using `.Params.summary`
- `content`: `.Params.summary` added with markdown support
- `content`: Display date
- `content`: Fix max-width of images in the content
- `pricing`: Add warning message in case there are no items available
- `global`: All fragments now support alignment of the title and subtitle
- `faq`: Add `faq` fragment to list questions and answers
- Header (title and subtitle) code extracted into helper partial
- Text-color code extracted into helper partial
- Theme colors are now customizable through `config.toml`
- Hugo resource pipelines now builds sass files instead of Webpack
- Make build command minify by default

## Fixes since v0.13.0

- `contact`: Fix contact form not submitting data to Netlify

---

# v0.13.0

_2018-09-10_

- [Downloads for v0.13.0](https://syna.okkur.org/releases/v0.13.0)
- [Changelog since v0.12.0](#changes-since-v0120)

## Documentation for v0.13.0

[Documentation](/tree/v0.13.0/docs)

## Changes since v0.12.0

- BREAKING: Page declaration from `_index/index.md` needs to be moved to `content/_index.md`
- BREAKING: Page declaration for `_index/index.md` needs to be set to `headless = true`
- BREAKING: Image declaration changed from `[branding]`, `image = ""` to `[asset]` using consistent asset declaration
- BREAKING: Image declaration changed from `header = ""` to `[header]` using consistent asset declaration
- BREAKING: Image declaration changed from `[[logos]]` to `[[assets]]` using consistent asset declaration
- Hugo resource pipelines now builds sass files instead of Webpack
- Theme colors are now customizable through `config.toml`
- New: `list` fragment for section pages and page lists
- New: `pricing` fragment to show pricing and features
- New: `react-portal` fragment to embed react based features
- New: `editor` fragment to create an editor from JSON schemas
- New: `search` fragment enabling search as part of a page
- `navbar`: Support search in navbar
- `content`: Optionally show date and category in content fragment
- `footer`: `asset.title` is moved to `.Params.title`
- `portfolio`: Support image fallthrough
- `404`: Add ability to change and resize image
- `member`, `items`, `portfolio`: Display error messages, when no item is configured
- Refactor fragment lookup strategy
- Restructure exampleSite (showcase fragments and use as actual page for Syna)
- Add `/dev/` section to exampleSite for testing and development
- Extract code into helper partials

## Fixes since v0.12.0

- `footer`: Subtitle is now linked when there is no logo
- Use relLangURL for all links
- Fix recaptcha support for Netlify contact form
- Optimize asset sizes in exampleSite

---

# v0.12.0

_2018-08-06_

- [Downloads for v0.12.0](https://syna.okkur.org/releases/v0.12.0)
- [Changelog since v0.11.0](#changes-since-v0110)

## Documentation for v0.12.0

[Documentation](/tree/v0.12.0/docs)
[Getting started](/tree/v0.12.0/docs#using-starter)

## Changes since v0.11.0

- BREAKING: `content-single` and `content-split` merged into `content` fragment
- BREAKING: Moving to `_index` and `_global` as special directories and headless bundles
- BREAKING: Subpath handling made consistent with Hugo
- New: `header` fragment for easier section bundling and linking
- New: `portfolio` fragment to showcase projects etc.
- New: Categories for `content` fragment
- `member`: Company affiliation for single member mode
- `member`: Redesign single member mode
- Getting started guide
- Update documentation
- Bundle JS files and register them within each fragment
- `404`: Refactor 404 to be fragment based

## Fixes since v0.11.0

- Improve naming consistency
- Cleanup bootstrap files
- Add attribution for inspiration
- `table`: Align table cells using `align` variable
- `items`: Remove icon, if not set
- `item/table`: Fix icon + url
- `item`: Fix align = center

---

# v0.11.0

> Note: This version includes major breaking changes.
> With v0.11.0 most breaking changes are already settled.
> We expect a few more breaking changes in the coming releases, but nothing major.
> Our recommendation is to build your side from our release tags instead of master.

_2018-06-06_

- [Downloads for v0.11.0](https://syna.okkur.org/releases/v0.11.0)
- [Changelog since v0.10.0](#changes-since-v0100)

## Documentation

[Documentation](/tree/v0.11.0/docs)
[Examples](/tree/v0.11.0/exampleSite)

## Changes since v0.10.0

- BREAKING: Remove split layout in favour of content-split fragment
- BREAKING: Change all frontmatter variables named `link` to `url`
- BREAKING: Contact fragment configuration are loaded within the fragment controller
- NOTE: jQuery and jQuery Form Validator and BootstrapJS have been replaced with much smaller replacements
- NOTE: Nav and Footer are now fragments and should be configured
- Full rework of contact fragment
- Add support for global fragments
- Scroll to top button
- Netlify contact form support
- Use snake_case variable names
- Use nesting for frontmatter variables
- Default attribution to opt-in
- Settable jumbotron background
- Auto hide navbar (no menu items) with optional overwrite
- Single member mode for Member fragment
- Makefile to build and run a development server
- Add resource fallthrough to all images
- Remove extra whitespace in layout files
- Automatically set lastmod for content files
- Upgrade to Bootstrap v4
- Load all assets locally and remove usage of CDNs
- Introduce webpack for development
- Upgrade to latest Bootstrap v4.1
- Auto hide empty navigation bar

## Fixes since v0.10.0

- Recaptcha support
- Jumbotron corners
- Add links support for logo in footer fragment
- Fix full width coverage for particle.js
- Fontawesome icons now need to declare the full icon class: `fab fa-facebook` instead of `fa-facebook`
- Fix the default hidden contact fields.
- ParticleJS fixes

---

# v0.10.0

_2018-03-09_

- [Downloads for v0.10.0](https://syna.okkur.org/releases/v0.10.0)
- [Changelog since v0.9.0](#changes-since-v090)

## Documentation

[Examples](/tree/v0.10.0/exampleSite)

Notes: This version includes a major breaking change.

## Changes since v0.9.0

- Migrate data files to Page Bundles
- Use individual content files for member fragment
- Use individual content files for items fragment
- Reorganize Content structure

## Fixes since v0.9.0

- Split up member files into individual files (#13)
- Move from `<p>` to `<div>` for anything that could contain markdown content (#31)

---

# v0.9.0

_2017-12-08_

- [Downloads for v0.9.0](https://syna.okkur.org/releases/v0.9.0)
- [Changelog since v0.8.0](#changes-since-v080)

## Documentation

[Examples](/tree/v0.9.0/exampleSite)

Notes: Member and Footer fragments only support brand icons for now.

## Changes since v0.8.0

- Subscribe fragment reusing embed fragment
- Pre and Post subtitle for item for item fragment
- Migrate to Fontawesome v5
- Unchanged bootstrap v4 scss files
- Syna specific color overwrite

## Fixes since v0.8.0

- Page-top anchor (#20)

---

# v0.8.0

_2017-10-23_

- [Downloads for v0.8.0](https://syna.okkur.org/releases/v0.8.0)
- [Changelog since v0.7.0](#changes-since-v070)

## Documentation

[Examples](/tree/v0.8.0/exampleSite)

## Changes since v0.7.0

- Add icons to member fragment
- Color option for hero
- Item fragment with button and image/icon
- Cleanup example data
- Automatic push to demo via gitlab ci
- Update basefiles via reposeed

## Fixes since v0.7.0

- Member icon hover
- Print error on captcha inaccessible

---

# v0.7.0

_2017-10-18_

- [Downloads for v0.7.0](https://syna.okkur.org/releases/v0.7.0)
- [Changelog since v0.6.0](#changes-since-v060)

## Documentation

[Examples](/tree/v0.7.0/exampleSite)

## Changes since v0.6.0

- Option to hide unimportant columns on smaller devices
- Option to center table headers
- German translation
- Member fragment
- Source code note about syna
- Visual attribution

## Fixes since v0.6.0

- Table responsiveness
- Alignment legal footer
- Improve readability on mobile

---

# v0.6.0

_2017-10-08_

- [Downloads for v0.6.0](https://syna.okkur.org/releases/v0.6.0)
- [Changelog since v0.5.0](#changes-since-v050)

## Documentation

[Examples](/tree/v0.6.0/exampleSite)

## Changes since v0.5.0

- Merge item based fragments into item fragment
- Restructure example data
- Optional table for item fragment
- Table fragment

## Fixes since v0.5.0

- Alignment improvements for item fragment
- Responsiveness for item images

---

# v0.5.0

_2017-10-08_

- [Downloads for v0.5.0](https://syna.okkur.org/releases/v0.5.0)
- [Changelog since v0.4.0](#changes-since-v040)

## Documentation

[Examples](/tree/v0.5.0/exampleSite)

## Changes since v0.4.0

- Height and width option to hero logo
- Bind hero background image position to bottom
- Button fragment for call to action
- Reorganize fragments
- Cleanup data files
- Item fragment with cal to action

## Fixes since v0.4.0

- Fragment include conditionals

---

# v0.4.0

_2017-10-07_

- [Downloads for v0.4.0](https://syna.okkur.org/releases/v0.4.0)
- [Changelog since v0.3.0](#changes-since-v030)

## Documentation

[Examples](/tree/v0.4.0/exampleSite)

## Changes since v0.3.0

- Background color for body
- 404 page
- Multiple button option for hero
- Embed fragment for videos or other media

---

# v0.3.0

_2017-10-05_

- [Downloads for v0.3.0](https://syna.okkur.org/releases/v0.3.0)
- [Changelog since v0.2.0](#changes-since-v020)

## Documentation

[Examples](/tree/v0.3.0/exampleSite)

## Changes since v0.2.0

- Cleanup exampleSite
- Two column single page
- More example navigation

---

# v0.2.0

_2017-10-05_

- [Downloads for v0.2.0](https://syna.okkur.org/releases/v0.2.0)
- [Changelog since v0.1.0](#changes-since-v010)

## Documentation

[Examples](/tree/v0.2.0/exampleSite)

## Changes since v0.1.0

- Background color options
- Simple one column single page

---

# v0.1.0

_2017-10-04_

- [Downloads for v0.1.0](https://syna.okkur.org/releases/v0.1.0)
- [Changelog since v0.0.0](#changes-since-v000)

## Documentation

[Examples](/tree/v0.1.0/exampleSite)

## Changes since v0.0.0

- Bootstrap 4 support
- Logo fragment
- Contact fragment
- Legal footer fragment
- Footer fragment
- Hero fragment
- Row based item fragment
- Column based item fragment
