+++
fragment = "content"
weight = 100

title = "Fragments Implementation"

[sidebar]
  sticky = true
+++

Fragments are [Hugo partials](https://gohugo.io/templates/partials/) stored in `layouts/partials/fragments/<name>.html`. Built-in fragments ship inside the theme's `layouts/partials/fragments/` directory, and any site can add new fragments or override existing ones using [Hugo's template lookup order](https://gohugo.io/templates/lookup-order/).

Each fragment content file selects its template via the `fragment` frontmatter field (not the filename). The filename (or subdirectory name) identifies the fragment for `_global` overrides, [slot](#slots) targeting, subitem lookup, and the default HTML `id`.

Syna's default layouts (`layouts/_default/baseof.html`, `single.html`, `list.html`, and `layouts/404.html`) wire the rendering pipeline automatically—**you do not need to set `layout` in page frontmatter**.

## Rendering Flow

Every page renders inside `layouts/_default/baseof.html`, which executes the `block "main"` template (`single.html`, `list.html`, or `404.html`) **before** rendering `<head>` so fragment discovery completes before styles, metadata, and scripts are emitted:

1. **Layout entry (`single.html`, `list.html`, `404.html`)**
   - `single.html` checks for non-headless `index.md` bundles placed directly inside `_index/` or `_global/` (emitting a `syna-non-headless-bundle` warning if `headless = true` is missing), writes `layout_info` to `.Store`, and calls `helpers/fragments.html`.
   - `list.html` resolves the sibling `_index/` bundle next to `_index.md` (with multilingual default-language fallback when translated `_index/` bundles are absent) as the fragment directory for homepage, section, taxonomy, and term pages, writes `layout_info`, and calls `helpers/fragments.html`.
   - `404.html` sets `is_404 = true` in `layout_info` and calls `helpers/fragments.html`.
2. **Discovery and deduplication (`helpers/fragments.html`)**
   - Walks `fragment_directories` from closest to furthest (the page or `_index/` bundle, then ancestor `_global/` directories up to `/_global/`), placing the active language before the default language. `404` pages inherit only `/_global/`.
   - Supports both translation-by-filename (`page.<lang>.md`) and `contentDir` multilingual layouts (see [Multilingual]({{< ref "../multilingual" >}})).
   - Deduplicates candidates by normalized name via `helpers/normalize-fragment-name.html` (stripping extensions, `/index`, and language suffixes). The closest declaration wins.
   - `disabled = true` skips a candidate completely and does **not** block ancestor fallthrough. `hide = true` still claims the normalized name to block fallthrough while suppressing output (see [Global Variables]({{< ref "../global-variables" >}})).
   - Separates `fragment = "config"` entries into `page_config` rather than `page_fragments`.
   - Collects deprecation and experimental warnings for active visible fragments (including active 2-level slots) into `experimentals_used_messages`.
   - Injects synthetic `404` or `list` fragments (`weight = 100`) when a `404` page or section/taxonomy/term page declares none.
   - Stores resolved slices and initial state (`fragment_directories`, `sections`, `page_fragments`, `page_config`, `experimentals_used_messages`, `js`, `react`, `page_slots`) on `.Store`, passed to partials as `.page_scratch`.
3. **Document head (`partials/head.html`)**
   - Computes visible fragments via `helpers/visible-fragments.html` and initializes pagination caching via `helpers/init-paginator.html`.
   - Emits SEO metadata, Open Graph / Twitter cards, canonical link, `hreflang` alternates, RSS autodiscovery, and JSON-LD structured data.
   - Builds the plain-CSS base bundle (`assets/styles/tokens.css`, active FontAwesome subsets, Bootstrap, `bootstrap-theme.css`, and core `styles/syna/{helpers,header,table,syna,modal}.css`) with no Node.js or Sass compiler required.
   - Builds the adaptive consent manifest via `helpers/consent-manifest.html` and stores it on `.Store`.
   - Emits conditional fragment stylesheets only when a visible fragment on the page requires them: `faq`, `form`, `portfolio`, `pricing`, `stripe`, `search`, `toc`, `consent`, `codehosting`, `carousel`, `bitcoin-lightning`, and `stats`.
   - Appends the site's `assets/styles/custom.css` last so user overrides always win.
   - Unless `disable_js = true` is active, defines `window.syna` and compiles `assets/js/head.js` via Hugo `js.Build` (`scripts/syna-head.js`).
   - Emits `:root { --header-height: ...; }` for sticky navbars and renders head-scoped `page_config` entries via `helpers/config.html`.
4. **Fragment rendering (`helpers/fragments-renderer.html`)**
   - Resets per-render tracking counters and ID sets on `.page_scratch` so Hugo paginator pages sharing `.Store` do not collide.
   - Reserves chrome IDs (`syna-react-root`, `syna-consent-banner`, `syna-consent-dialog`, `syna-consent-revoke`, `syna-consent-manifest`) before scanning fragments.
   - Detects `page_has_primary_h1` so `helpers/section-heading-level.html` can auto-promote the first titled fragment heading to `<h1>` when the page has no explicit `<h1>`.
   - Scans visible fragment and subitem headings, titles, subtitles, sidebars, messages, and list summaries into `page_heading_ids`.
   - Sorts `page_fragments` by `.Weight`, skipping fragments with `slot` set or `hide = true`.
   - Sanitizes each fragment's `background` with `helpers/safe-bg.html` (default `"light"`) and stores it on `$self.Store` under `"bg"`.
   - Deduplicates each fragment's HTML `id` against `page_heading_ids` and `rendered_fragment_ids` (appending `-fragment`, `-fragment-2`, ... on collision).
   - Invokes `partials/fragments/<fragment>.html` with the fragment context dictionary.
5. **Post-fragment page chrome (`baseof.html`)**
   - Emits `<div id="syna-react-root"></div>` only when `.Store.Get "react"` is `true` and JavaScript is enabled.
   - Renders `helpers/consent-ui.html` (adaptive Tier 1/2 banner, site-wide `<dialog>`, and revoke button when needed; see [Privacy & GDPR]({{< ref "../privacy" >}})).
   - Modal styles (`assets/styles/syna/modal.css`) and `window.syna.showModal(...)` (`assets/js/modal.js` via `syna-main.js`) are available site-wide on all JS-enabled pages; modals are **not** emitted statically in `baseof.html`—the modal DOM is created lazily on demand on the first `window.syna.showModal(...)` call.
6. **Scripts and footer config (`partials/js.html`)**
   - When JS is enabled, initializes `window.synaPortals` if React is active and iterates deduplicated `.Store.Get "js"` entries:
     - Local `file = "syna-<name>.js"` entries compile `assets/js/<name>.js` or `.jsx` via `helpers/js-build.html`.
     - External `url` entries render `<script>` tags—or consent-gated placeholders via `helpers/consent-script.html` when annotated with `consent`.
   - Renders configured analytics partials (Google Analytics, Matomo/Piwik), debug deprecation warnings (`helpers/deprecation-warning.html`), and body-scoped `page_config` entries (see [Config fragment]({{< ref "../../fragments/config" >}})).

![Syna page and fragment rendering pipeline from content bundles through baseof.html](./fragments-flow.svg)

## Fragment Context

`helpers/fragments-renderer.html` passes the following context dictionary (`.`) to every fragment partial:

| Key | Type | Description |
| --- | --- | --- |
| `.id` | `string` | Unique, sanitized HTML `id` for the fragment's `<section>` (deduplicated against page headings, chrome IDs, and other fragments). |
| `.Name` | `string` | Normalized fragment name (without file extension, `/index`, or language suffix), used for slot and subitem lookup. |
| `.self` | `Page` or `map` | The fragment's own Hugo page resource (or a synthetic map for fallback `404`/`list` fragments). Stores sanitized background in `.self.Store.Get "bg"`. |
| `.Params` | `map` | Frontmatter parameters of the fragment file. |
| `.root` | `Page` | The real page being rendered (e.g., `index.md`, `_index.md`, or taxonomy/term page). |
| `.page` | `Page` | The bundle directory holding local fragments (`index.md` for single pages, `_index/` bundle for list pages). |
| `.Site` | `Site` | Current Hugo site object (active language). |
| `.resources` | `Resources` | Page resources attached to `.root`. |
| `.page_scratch` | `Scratch` | Page-scoped `.Store` shared across discovery, rendering, slots, head, and JS registration. |
| `.file_path` | `string` | Repository-relative content path without `/index` or markup extension, used by `helpers/image.html` and diagnostics. |

### Additional Slot Context

When a fragment is rendered inside a slot by `helpers/slot.html`, three extra keys are added:

| Key | Type | Description |
| --- | --- | --- |
| `.in_slot` | `bool` | `true` when rendered inside a slot. `helpers/container.html` omits the outer `<div class="container-fluid ...">` wrapper and switches default padding from `py-5` to `p-0`. |
| `.nested_level` | `int` | Current slot nesting depth (capped at `2`; deeper nested slots are not rendered). |
| `.data` | `map` | Optional metadata passed by the host fragment (commonly `bg`, `parent_heading_level`, and host-specific objects such as `page` or `content_fragment`). |

## Creating Custom Fragments

Place custom fragment partials under `[project_root]/layouts/partials/fragments/<name>.html`.

For example, `exampleSite/layouts/partials/fragments/custom-callout.html` wraps `$self.Content` with Syna's container, section-header, safe-str, and text-color helpers (see the live rendered output below):

```html
{{- $self := .self -}}
{{- $bg := $self.Store.Get "bg" -}}
{{- $icon := partial "helpers/safe-str.html" (dict "value" .Params.icon "default" "fas fa-puzzle-piece") -}}

{{- partial "helpers/container.html" (dict "start" true "root" . "in_slot" .in_slot "bg" $bg "id" (.id | default .Name) "Params" .Params "section_class" "custom-callout-fragment") -}}
  {{- partial "helpers/section-header.html" (dict "self" $self "root" $.root "bg" $bg "params" .Params "in_slot" .in_slot "data" .data "page_scratch" .page_scratch) -}}
  <div class="row justify-content-center">
    <div class="col-lg-10">
      <div class="border rounded p-4 d-flex align-items-start
        {{- partial "helpers/text-color.html" (dict "self" $self) -}}
      ">
        <i class="{{ $icon }} fa-2x mr-3 mt-1 flex-shrink-0" aria-hidden="true"></i>
        <div class="content">
          {{- $self.Content -}}
        </div>
      </div>
    </div>
  </div>
{{- partial "helpers/container.html" (dict "end" true "in_slot" .in_slot) -}}
```

Then reference it from any content bundle with `fragment = "custom-callout"`:

```toml
+++
fragment = "custom-callout"
weight = 110
background = "secondary"

title = "Live Custom Fragment Example"
subtitle = "Rendered from layouts/partials/fragments/custom-callout.html"
icon = "fas fa-puzzle-piece"
+++
```

## Core Helper Partials

Reuse the built-in helpers under `layouts/partials/helpers/` so custom fragments stay consistent with Syna's layout, accessibility, contrast, and multilingual contracts.

### Layout, Headings, and Colors

- **`helpers/container.html`** — Wraps fragments in `<section id="..." class="fragment ...">`, optional full-width background container, `[background_asset]` / `parallax` layer, and validated `padding`. Pass `"start" true`, `"root" .`, `"in_slot" .in_slot`, `"bg" $bg`, `"id" (.id | default .Name)`, and `"Params" .Params`, then close with `"end" true` and `"in_slot" .in_slot`.
- **`helpers/section-header.html`** — Renders optional `title` and `subtitle` with validated `title_align`, contrast-aware text color, and computed heading level. Pass `"self"`, `"root"`, `"bg"`, `"params"`, `"in_slot"`, `"data"`, and `"page_scratch"`.
- **`helpers/section-heading-level.html`** — Computes the heading level (`h1`–`h6`) respecting `title_page`, slot `data.parent_heading_level`, explicit `heading`/`heading_level`, and automatic `h1` promotion when the page lacks a primary `<h1>`.
- **`helpers/text-color.html`** — Returns `text-on-<color>` for palette backgrounds (`primary`, `secondary`, `success`, `info`, `warning`, `danger`), `text-body` on `white`/`light`, and `text-white` on `dark`/`black`.
- **`helpers/safe-bg.html`** — Validates background names against Syna's allowed palette (see [Styling]({{< ref "../styling" >}})) with a safe fallback (`"light"` by default).
- **`helpers/safe-btn-color.html`** — Validates Bootstrap button color variants and optionally flips button color when it would match the section background.
- **`helpers/bg-is-light.html`** — Evaluates YIQ luminance of a background color (including `[params.colors]` and `on_<color>` overrides) to pick light vs. dark contrast pairings.

### IDs, Subitems, Media, and Links

- **`helpers/claim-id.html`** — Reserves a unique HTML `id` on `.page_scratch` against `rendered_fragment_ids`, `page_heading_ids`, and optional `extra` IDs (essential for multi-instance fragments with form inputs, accordions, carousels, or canvases).
- **`helpers/sanitize-id.html`** — Replaces non-`[A-Za-z0-9_-]` characters with `-` and trims leading/trailing hyphens (defaulting to `"fragment"`).
- **`helpers/subitems.html`** — Loads direct child pages from `<fragment>/` across active and ancestor bundles with multilingual fallback, tombstoning for `disabled`/`hide`, and deterministic `weight` ordering (unweighted last, then slug). **Do not re-sort the returned slice.**
- **`helpers/empty-subpath.html`** — Emits a consistent warning via `helpers/warning.html` when a subitem-based fragment has no configured subitems.
- **`helpers/image.html`** — Resolves foreground images using the [Image Fallthrough]({{< ref "../image-fallthrough" >}}) order (`fragment > page > default-language > _global > assets/images > static/images`), handles optional `resize`, and self-hosts external URLs when enabled.
- **`helpers/background-asset.html`** — Resolves `[background_asset]` (plus legacy aliases), safe CSS `url(...)` escaping, and fixed or scroll-speed `parallax` layers.
- **`helpers/fragment-json.html`** — Loads JSON config files (used by `graph`, `editor`, and `hero` particles) via page bundle `.Resources` first with multilingual isolation and default-language fallback.
- **`helpers/url.html`** — Resolves `url_ref` (`relref`) or `url` safely for multilingual and subpath deployments while leaving external, `#anchor`, and `?query` URLs intact.
- **`helpers/is-anchor.html`** — Detects anchor links so smooth-scroll styling/behavior is applied cleanly.
- **`helpers/safe-str.html`**, **`helpers/safe-markdown.html`**, **`helpers/plain-text.html`** — Type-guard frontmatter values against slices, maps, or booleans; `plain-text.html` renders Markdown and strips tags/whitespace for safe use inside `alt`, `title`, and `aria-label` attributes.

### Slots

Fragments declare extension points with `helpers/slot.html`:

```html
{{- $slot_data := dict "page" ($.page | default $.root) "parent_heading_level" $hdr.level -}}
{{- partial "helpers/slot.html" (dict "root" $ "slot" "before-content" "data" $slot_data) -}}
```

Content files target a slot by setting `slot = "<host-name>/<slot-name>"` in frontmatter (for example `slot = "content/sidebar"`). Built-in hosts expose:

- **`content`** (see [Content fragment]({{< ref "../../fragments/content" >}})): `before-content`, `after-content`, and `sidebar` (only rendered when `[sidebar]` is configured on the host).
- **`list`** (see [List fragment]({{< ref "../../fragments/list" >}})): `before-item` and `after-item`.

Slotted fragments inherit their host's background (overridable via `data.bg`), receive `data.parent_heading_level` for accessible heading progression, and are capped at **2 levels** of nesting (`nested_level < 2`).

## Stylesheets, JavaScript, and Privacy

### Styling a Fragment

- **Site-specific custom fragments:** Add rules to `assets/styles/custom.css` (loaded automatically after all theme and fragment stylesheets) or load a stylesheet via a [`config` fragment]({{< ref "../../fragments/config" >}}).
- **Built-in theme fragments:** Place fragment-specific CSS in `assets/styles/syna/<fragment>.css` and wire it conditionally in `layouts/partials/head.html` (both in the `$needed` conditional branch and in the fixed emission slice before `custom.css`). Keep shared design tokens in `assets/styles/tokens.css`.
- Use `--syna-*` tokens (including `var(--syna-focus-ring)` for focus outlines—avoid `var(--syna-primary)` outlines) and respect `@media (prefers-reduced-motion: reduce)`. See [Development]({{< ref "../development" >}}) and [Styling]({{< ref "../styling" >}}) for details.

### Registering JavaScript and React

Always guard script registration with `helpers/js-disabled.html` and wrap the dictionary in `(slice (dict ...))` with a unique `"name"` for deduplication:

```html
{{- if not (partial "helpers/js-disabled.html" .root) -}}
  {{- .page_scratch.Add "js" (slice (dict "file" "syna-my-fragment.js" "name" "syna-my-fragment")) -}}
{{- end -}}
```

- Local files named `syna-<name>.js` resolve to `assets/js/<name>.js` or `.jsx` and are compiled automatically with Hugo's `js.Build` via `helpers/js-build.html` (no Node.js or Webpack).
- External scripts use `"url"` and can attach a `"consent"` map (`category`, `service`, `scope`) so `partials/js.html` routes them through `helpers/consent-script.html`.
- For React fragments, register `syna-react.js` (`"async" false`), set `.page_scratch.Set "react" true`, and mount portals into `[data-portal]` elements via `window.synaPortals`.
- For decoupled fragment-to-fragment messaging, publish and subscribe on `window.syna.stream` (see [Events]({{< ref "../events" >}})).

### Privacy and Consent

Fragments that load third-party scripts, embeds, or remote media integrate with Syna's adaptive consent system (see [Privacy & GDPR]({{< ref "../privacy" >}})):

- **`helpers/consent-parse.html`** and **`helpers/consent-url-info.html`** parse per-fragment `consent` settings and classify external URLs.
- **`helpers/consent-script.html`** emits consent-gated `<script>` tags across `builtin`, `custom` (external CMP), and `off` modes while preserving attributes and `type="module"`.
- **`helpers/consent-facade.html`** renders inline two-click facades (`<template data-consent-template>`) and static fallbacks when `disable_js = true`.
- **`helpers/consent-page-services.html`** discovers active services per page so `helpers/consent-site-services.html` can populate the site-wide Preferences dialog.
- Remote images fetched through `helpers/image.html` or `helpers/background-asset.html` respect `[params.privacy] self_host_media` (enabled by default).

## Implementation Conventions and Pitfalls

When maintaining built-in fragments or mirroring theme conventions in custom code:

- **Modern Hugo APIs only:** Use `.Store` / `.page_scratch` (never `.Scratch`), `.Language.Name` / `.Language.Locale` (never `.Language.Lang`), `.Weight` (never `.Params.weight`), and wrap `urls.Parse` in `try (...)` or use `helpers/url-label.html`.
- **Valid HTML5 and accessibility:**
  - Never wrap `markdownify` or `.Content` directly inside `<p>` (use `<div>` to avoid nested `<p>` tags).
  - Never emit `<style>` inside `<noscript>` within `<body>`.
  - Avoid placeholder `href="#"` links (except Bootstrap dropdown toggles).
  - Mark decorative Font Awesome `<i>` icons with `aria-hidden="true"`.
  - Assign partial results to a variable before emitting them in HTML opening tags (avoids Go `html/template` sentinel escaping inside attribute contexts).
  - Use `helpers/plain-text.html` inside `alt`, `title`, `aria-label`, and `placeholder` attributes.
- **JavaScript hygiene:** Wrap inline `<script>` blocks in an IIFE so top-level `var` declarations do not leak onto `window`, and avoid `.closest('.bg-...')` selectors that can match `<body class="bg-...">`.
- **Adding a built-in fragment to Syna:**
  1. Add `layouts/partials/fragments/<name>.html` (plus optional conditional `assets/styles/syna/<name>.css` wired in `head.html` and `assets/js/<name>.js`).
  2. Add live examples, configuration snippets, and parameter docs under `exampleSite/content/fragments/<name>/` (with a standardized `index.md` overview).
  3. Add showcase coverage in `_tests/cmd/devgen/main.go` and regenerate dev fixtures with `make gen`.
  4. If adding, renaming, or removing i18n keys, update **all** locale files in `i18n/*.yaml` identically.
  5. Add partial, architecture/compatibility, and headless Chromium E2E tests under `_tests/`, update `CHANGELOG.md`, and verify `make build` and `make test` pass.

For repository guidelines and contributing workflows, visit [Syna](https://syna.okkur.org) and the [Fragments overview]({{< ref "../fragments" >}}).
