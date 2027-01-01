+++
fragment = "content"
weight = 100

title = "Privacy & GDPR"

[sidebar]
  sticky = true
+++

Syna provides a zero-dependency, privacy-by-default consent system configured site-wide under `[params.privacy]`. Third-party analytics, external `[[config]]` resources, and external interactive embeds are gated automatically so the browser makes **zero** third-party network requests before consent.

## Adaptive 3-Tier Consent Architecture

Syna evaluates each page at Hugo build time and renders only the minimal UI required:

- **Tier 0 (default):** Clean static pages, cookieless Matomo (`disable_cookies = true`), and `[[params.privacy.necessary]]`-only sites emit **no banner** and **zero bytes** of consent CSS or JavaScript when no page on the site uses a gated service. When *any* page on the site uses a gated service, clean pages stay banner-free (Tier 0) while still emitting the site-wide Preferences `<dialog>` and `syna-consent.js` so `#consent-settings` and revocation work everywhere.
- **Tier 1 (opt-in notice):** Enabled solely when you explicitly set `[params.privacy] notice = true` / `[params.privacy.notice]` site-wide, or `[privacy] notice = true` / `[privacy.notice]` in an individual page's front matter. Displays an informational notice with an acknowledgement button (`data-consent-acknowledge`). Automatically yields to Tier 2 if any global consent-requiring service is detected on that page.
- **Tier 2 (full granular consent):** Triggered automatically on pages where any global optional service is active (`google-analytics`, cookie-based or `require_consent = true` `matomo`, gated external `[[config]]` JS/CSS, or custom `[params.privacy.services.<id>]`). Renders equal-prominence **Reject all**, **Customize**, and **Accept all** buttons, a native `<dialog>` preferences modal listing **all** gated services discovered across the site, a floating revoke button (shown once any decision is saved), `#consent-settings` / `[data-consent-open]` triggers, and change-diff reconfirmation hashing when global services on that page or `policy_version` change.

## Live Examples

Explore the interactive demos built directly into this documentation section:

- [Consent Examples (Tier 0 facades & floating button)]({{< ref "../examples" >}}) — Test inline two-click facades (`embed`, `stripe`, `events`), open the site-wide Preferences dialog, inspect saved consent state, and see the floating **Privacy settings** button appear after saving.
- [Tier 1 Privacy Notice Demo]({{< ref "../tier-1" >}}) — Enforced informational notice activated per page via `[privacy.notice]` front matter.
- [Tier 2 Consent Banner Demo]({{< ref "../tier-2" >}}) — Proactive Reject all / Customize / Accept all banner gating a page-local `analytics` script (`Demo Analytics`).

## Categories

Syna organizes optional services into three simple categories:

- **`necessary`:** Strictly necessary storage required for core functionality and storing consent choices. Always active.
- **`analytics`:** Site-wide usage analytics (`google-analytics`, consent-requiring `matomo`, recognized analytics hosts such as `plausible.io` and `umami.is`).
- **`external`:** Catch-all category for third-party embeds, interactive widgets, and external scripts or stylesheets.

## Auto-Gated Integrations & Inline Facades

| Integration | Default behavior (`auto_gate = "auto"`) | Opt-out / Notes |
| --- | --- | --- |
| Google Analytics | Global `analytics` (Tier 2); `gtag/js` and init IIFE gated | Disable via `[privacy.googleAnalytics] disable = true`, or bypass via `auto_gate = "off"` / `provider = "off"` |
| Matomo / Piwik | Ungated when `disable_cookies = true` (Tier 0); global `analytics` (Tier 2) when `disable_cookies = false` or `require_consent = true` | Omits `<noscript>` tracking pixel when gated; override via `require_consent = true` / `false` / `"auto"` |
| `[[config]]` JS/CSS | Local/same-origin ungated; external auto-gated (`analytics` for recognized hosts, else `external`) | Use `consent = false` to exempt external CMP loaders |
| `embed` | External `iframe`/media gated behind an inline two-click facade (stays Tier 0); same-origin/relative ungated | Set `consent = false` or `[consent]` table to customize |
| `stripe` | Scripts and web components gated behind an inline two-click facade; `.syna-stripe-summary` stays visible immediately | Pre-consent `pricing:change` events update the summary and mount on reveal |
| `contact` reCAPTCHA | `recaptcha/api.js` and submit button gated behind a compact inline facade; form fields remain fillable immediately | Netlify forms (`netlify = true`) are unaffected |
| `events` | Live external API calls auto-gated; same-origin APIs ungated. With `prepopulate = true` (default), build-time snapshot cards render immediately (with self-hosted avatars when `self_host_media = true`, else external avatars stripped) alongside a compact live-updates consent bar and snapshot date; revoking consent restores the snapshot | Falls back to a full consent facade when `prepopulate = false` or build fetch failed; `provider = "custom"` defers live refresh while showing cached cards; `live = false` renders without a facade (self-hosting or stripping external `avatar_url` images per `self_host_media` and gating) |
| `issues` | Live external API calls auto-gated; same-origin APIs ungated. With `prepopulate = true` (default), build-time SSR cards and static **Open Issue** / **View all issues** actions render immediately with a compact live-updates consent bar and snapshot date; revoking consent restores the SSR snapshot | Falls back to a full consent facade when `prepopulate = false` or build fetch failed; `provider = "custom"` defers live refresh while showing SSR cards; `live = false` renders static SSR cards without a facade or JS |

When `disable_js = true` is active on a site or page, JavaScript-only services emit nothing, while external `embed` fragments render a static notice with a direct external link instead of a live `<iframe>`.

## Site-Wide Configuration (`[params.privacy]`)

```toml
[params.privacy]
  provider = "builtin"           # "builtin" (default) | "custom" | "off"
  auto_gate = "auto"             # "auto" (default) | "off"
  self_host_media = true         # Self-host remote images, prepopulated event avatars & YouTube/Vimeo thumbnails at build time
  policy_version = 1             # Bump to re-prompt visitors with existing consent
  storage_key = "syna-consent"   # localStorage key
  position = "bottom"            # "bottom" (default) | "top"
  background = "dark"            # Any theme background color
  revoke_button = true           # Show floating revoke button after saving preferences
  revoke_position = "bottom-left" # "bottom-left" (default) | "bottom-right" | "none"
  privacy_policy_url = "/privacy/"
  # privacy_policy_ref = "privacy/index.md"

  # Optional Tier 1 informational notice (only shown when no Tier 2 services exist)
  # [params.privacy.notice]
  #   enabled = true
  #   title = "Privacy notice"
  #   message = "This site uses only strictly necessary local storage."
  #   accept_text = "Got it"

  # Optional strictly necessary entries displayed inside the Preferences dialog
  [[params.privacy.necessary]]
    id = "consent-storage"
    label = "Consent preferences"
    description = "Stores your privacy choices in local storage."

  # Override metadata for auto-discovered services OR register custom site-wide services
  [params.privacy.services.my-chat]
    category = "external"
    label = "Support Chat"
    provider = "Example Chat"
    description = "Interactive live support widget."
```

### Configuration Variables

#### provider
*type: string*  
*default: `"builtin"`*  
*accepted values: `"builtin"`, `"custom"`, `"off"`*

Selects Syna's built-in consent manager (`"builtin"`), attribute-only output for an external CMP (`"custom"`), or disables consent gating completely (`"off"`).

#### auto_gate
*type: string or boolean*  
*default: `"auto"`*  
*accepted values: `"auto"`, `"off"`, `true`, `false`*

Automatically gates supported third-party integrations and external `[[config]]` resources. When set to `"off"`, individual fragments or `[[config]]` entries can still opt in explicitly via `consent = "external"` or `consent = "analytics"`.

#### self_host_media
*type: boolean*  
*default: `true`*

Downloads and self-hosts external images (`[asset]`, `[background_asset]`, `[header]`, and `[consent.preview].image`), prepopulated `events` actor avatars (resized to `64×64` for raster formats), and automatic YouTube/Vimeo embed preview thumbnails at Hugo build time using `resources.GetRemote`.

- You can override this per asset with `self_host = false` (or `self_host = true` when `self_host_media = false`).
- If a remote image fails to fetch (or is not an image), Syna emits a `syna-external-media-fetch` warning and omits the image (or falls back to a plain text facade for automatic YouTube/Vimeo thumbnails). Prepopulated `events` avatars are silently stripped on fetch failure or non-image responses without emitting a warning.
- When `self_host = false` or `self_host_media = false` allows direct external loading for normal image assets, Syna emits a `syna-external-media` warning. Inside a consent preview facade (`[consent.preview].image`), external URLs are **never** leaked directly—Syna warns with `syna-external-media` and omits the preview image. Gated prepopulated `events` cards silently strip external avatars when `self_host_media = false`.
- To silence expected warnings in offline or CI environments, add `"syna-external-media-fetch"` or `"syna-external-media"` to Hugo's `ignoreLogs`.

#### policy_version
*type: integer*  
*default: `1`*

Incrementing `policy_version` changes the global manifest hash and prompts returning visitors to reconfirm their consent preferences.

#### storage_key
*type: string*  
*default: `"syna-consent"`*

`localStorage` key used to persist consent choices (with in-memory fallback when storage is unavailable).

#### position / background
*type: string*  
*defaults: `"bottom"` / `"dark"`*

Controls banner placement (`"bottom"` or `"top"`) and surface background color (automatically maintaining WCAG AA contrast across theme palettes).

#### revoke_button / revoke_position
*type: boolean / string*  
*defaults: `true` / `"bottom-left"`*

Displays a floating button to reopen preferences across all pages once any consent decision has been saved (including via **Always allow** on an inline facade). Before a decision is saved, the floating button stays hidden on Tier 0 pages. Set `revoke_button = false` or `revoke_position = "none"` to hide it completely and trigger the dialog via `<a href="#consent-settings">` or `[data-consent-open]`.

Good places to include a persistent `<a href="#consent-settings">` trigger are your **site footer** (via `[[menu.footer]]` or `[[menu.copyright_footer]]` with `url = "#consent-settings"`) and your **Imprint / Data Privacy** page (under the data privacy section), so visitors can open Preferences and adjust consent from any page even before saving a choice.

#### privacy_policy_url / privacy_policy_ref
*type: string*

Links your privacy policy inside the consent banner, preferences dialog, and inline facades.

#### notice
*type: boolean or table*  
*default: `false`*

Enables the Tier 1 informational notice when no global Tier 2 services are present on a page. Accepts `true` or a table with `enabled`, `title`, `message`, and `accept_text`. You can also set `[privacy] notice = true` or `[privacy.notice]` in an individual page's front matter to enforce (or suppress) the Tier 1 notice on that page alone.

#### necessary
*type: array of tables*

Documents strictly necessary storage items (`id`, `label`, `description`) inside the Preferences `<dialog>` without raising the page tier.

#### services
*type: map of tables*

Centralized registry keyed by service ID (`label`, `provider`, `description`, `category`, `scope`, `always`). Overrides display metadata for auto-discovered services or declares custom site-wide services managed via `window.syna.consent.has('<id>')`.

#### external
*type: table*

Adapter options for `provider = "custom"`: `script_type` (default `"text/plain"`), `script_attr`, `src_attr` (`"src"` or `"data-src"`), `value_mode` (`"service"` or `"category"`), and `value_map`.

## Per-Fragment & `[[config]]` `consent` Parameter

Any gated fragment (`embed`, `stripe`, `contact`, `events`, `issues`) and any `[[config]]` entry accepts the unified `consent` parameter:

```toml
# Exempt an entry (for example, an external CMP loader or a trusted resource)
consent = false

# Explicitly require consent under a category
consent = "analytics" # or "external"

# Full table form with custom ID, provider name, and label
[consent]
  enabled = true
  category = "external"
  service = "calendly"
  provider = "Calendly"
  label = "Booking Widget"
```

### Embed Preview & Click-to-Load (`[consent.preview]`)

`embed` fragments support an optional map-only `[consent.preview]` table to display a self-hosted preview image behind a high-contrast scrim and/or enforce click-to-load behavior for performance:

```toml
[consent.preview]
  image = "poster.jpg"   # Optional: local bundle / assets/images/ / static/images/ or remote URL (self-hosted)
  text = "Video preview" # Optional alt text for the preview image
  enforce = true         # Optional: always show click-to-load preview even after consent or when ungated
  self_host = true       # Optional: overrides [params.privacy] self_host_media for this preview image
```

- **Automatic YouTube & Vimeo thumbnails:** When `image` is omitted on a gated YouTube or Vimeo embed and `self_host` is enabled (default), Syna fetches and self-hosts the video thumbnail at build time (`maxresdefault.jpg` with `hqdefault.jpg` fallback for YouTube, oEmbed JSON for Vimeo). If fetching fails, Syna logs `syna-external-media-fetch` and falls back to the plain text consent facade. To replace an automatic thumbnail, provide your own `image`.
- **Zero-leak guarantee:** Explicit remote `image` URLs inside `[consent.preview]` are never rendered directly in the browser—even when `self_host = false` or `self_host_media = false`. On failure or opt-out, Syna emits a warning (`syna-external-media-fetch` / `syna-external-media`) and omits the preview image.
- **Click-to-load performance mode (`enforce = true`):**
  - On **gated** embeds, visitors see the full consent gate before consenting. After choosing **Always allow**, the embed stays lazy on subsequent page loads behind a single **Load {provider}** button until clicked.
  - On **ungated** embeds (same-origin URLs, `consent = false`, `auto_gate = "off"`, or `provider = "off"`), Syna renders a single **Load content** click-to-load button with **no** consent banner, dialog, manifest JSON, or `localStorage` usage.

## External CMP Recipes (`provider = "custom"`)

Syna ships no vendor SDKs or presets. To use an external Consent Management Platform, load the CMP script via a global `config` fragment with `block = true` and **`consent = false`** (so Syna does not gate the CMP loader itself):

```toml
# content/_global/config.md
+++
fragment = "config"

[[config]]
  type = "js"
  block = true
  consent = false
  html = '<script async src="https://example-cmp.test/loader.js"></script>'
+++
```

### Usercentrics

```toml
[params.privacy]
  provider = "custom"

[params.privacy.external]
  script_type = "text/plain"
  script_attr = "data-usercentrics"
  src_attr = "src"
  value_mode = "service"

  [params.privacy.external.value_map]
    google-analytics = "Google Analytics"
    matomo = "Matomo"
    stripe = "Stripe"
    recaptcha = "Google reCAPTCHA"
```

### Cookiebot

```toml
[params.privacy]
  provider = "custom"

[params.privacy.external]
  script_type = "text/plain"
  script_attr = "data-cookieconsent"
  src_attr = "src"
  value_mode = "category"

  [params.privacy.external.value_map]
    analytics = "statistics"
    external = "marketing"
```

### Klaro

```toml
[params.privacy]
  provider = "custom"

[params.privacy.external]
  script_type = "text/plain"
  script_attr = "data-name"
  src_attr = "data-src"
  value_mode = "service"
```

## Client-Side JavaScript API & Events

When the built-in consent manager is active (`provider = "builtin"` and either Tier > 0 or inline facades exist), Syna exposes `window.syna.consent`:

- `get()` — Returns the saved consent record or `null`.
- `has(categoryOrService)` — Returns `true` if the category or service ID is currently allowed.
- `set({ categories, services })` — Updates and persists preferences, activates consented scripts/stylesheets/facades, and emits change events.
- `acceptAll()` / `rejectAll()` — Grants or denies all optional categories and services.
- `openPreferences()` / `closePreferences()` — Opens or closes `#syna-consent-dialog`.
- `reset()` — Clears saved consent and re-opens the banner.
- `onChange(fn)` — Subscribes to preference changes and returns an unsubscribe function.

DOM events and triggers:

- `syna:consent:change` (dispatched on `window`) with `{ categories, services, added, removed, source }`.
- `syna:consent:reveal` (dispatched on `document`) with `{ container, service, category }` when an inline facade reveals its `<template>`.
- Any element with `data-consent-open` or `<a href="#consent-settings">` opens the preferences dialog without jumping the URL hash.

## Migrating from the Removed `cookie` Fragment

The unreleased `cookie` fragment (`content/_global/cookie.md`) was removed and replaced by `[params.privacy]`:

1. Delete `content/_global/cookie.md` (and any per-page `cookie` fragment files).
2. If your site has no optional global trackers and you still want an informational notice, enable Tier 1 in `hugo.toml` / `config.toml`:

   ```toml
   [params.privacy]
     notice = true
     privacy_policy_url = "/privacy/"
   ```

3. If your site uses Google Analytics, cookie-based Matomo, or external `[[config]]` resources, Tier 2 activates automatically with no extra fragment needed.
4. Set `consent = false` on individual fragments or `[[config]]` entries that should remain ungated, or set `auto_gate = "off"` to restore manual opt-in gating.
