+++
fragment = "content"
title = "Global Variables"
weight = 100

[sidebar]
  sticky = true
+++

Syna provides global frontmatter variables shared across fragments, reusable object types (`asset`, `background_asset`, and `consent`), page-level frontmatter controls, and site-wide `[params]` settings.

## fragment
*type: string*  
**Required for every fragment**

Selects the fragment template at `layouts/partials/fragments/<name>.html`—not the filename. The filename (or subdirectory name) identifies the fragment for `_global` overrides, [slot](#slot) targeting, subitem lookup, and the default HTML `id`. Subitem files inside `<fragment>/` subdirectories do **not** set `fragment`. Check out [Fragments Implementation]({{< ref "../fragments-implementation" >}}) for more info.

## weight
*type: number*  
**Recommended for every fragment**

Uses Hugo's `.Weight` (ascending) to order top-level fragments on a page, slotted fragments within a slot, and subitems inside collection fragments. Omitting `weight` defaults to `0`, which sorts before positive weights; `helpers/subitems.html` orders weighted subitems ascending first, followed by unweighted subitems alphabetically by slug.

Synthetic fallback `404` and section/taxonomy/term `list` fragments use `weight = 100`. `config` fragments have no visual page order.

## background
*type: string*  
*default: `"light"`*  
*accepted values: `white`, `light`, `primary`, `secondary`, `dark`, `black`, `success`, `info`, `warning`, `danger`*

Sets the background surface of the fragment. Values are sanitized via `helpers/safe-bg.html`; invalid or non-string values fall back to `"light"`.

Background also controls the fragment's foreground text color via `helpers/text-color.html`:

- `white` and `light`: dark body text (`text-body`).
- `dark` and `black`: light text (`text-white`, backed by `--syna-black` / `--syna-on-black` for `black`).
- `primary`, `secondary`, `success`, `info`, `warning`, `danger`: contrast-aware `text-on-<color>` (`--syna-on-<color>`), computed from `[params.colors]` using YIQ luminance with a `#000000` WCAG AA fallback when `#212529` falls short (overridable via `[params.colors] on_<color>`).

Buttons matching the fragment's background surface automatically flip contrast (for example `btn-light` or `btn-dark`). Fragments rendered inside a [slot](#slot) inherit their host's `background` (or `data.bg`). See [supported colors]({{< ref "../styling" >}}#supported-colors) for palette customization.

## title
*type: string*

Sets the fragment's heading (supports inline Markdown in `section-header.html` and `item`). Heading level (`<h1>`–`<h6>`) is computed dynamically by `helpers/section-heading-level.html`:

- Defaults to `<h2>` at top level.
- Automatically promotes the first visible top-level non-chrome titled fragment (excluding `footer`, `section_nav`, `navigation`, and `toc`) to `<h1>` when the page has no primary, explicit, or Markdown/HTML body `<h1>`.
- Steps down automatically when rendered inside a [slot](#slot).
- Can be overridden with [`title_page`](#title_page), [`heading`](#heading), or [`heading_level`](#heading_level).

On leaf bundles (`index.md`) and section landing pages (`_index.md`), a sole local untitled `content` fragment inherits `title` automatically unless another primary heading or body `<h1>` is present (set `title = ""` to suppress it).

## subtitle
*type: string*

Sets an optional subtitle below the title (supports inline Markdown). Rendered as `<div class="h5 mb-2">` in `section-header.html` so heading levels are never skipped. In `hero`, `subtitle` becomes the hero heading when `asset.image` is set or when no `title`/`title_page` is present.

## title_align
*type: string*  
*default: `"center"`*  
*accepted values: `left`, `center`, `right`, `justify`*

Aligns the fragment header in fragments using `section-header.html` (`"left"`, `"center"`, `"right"`, `"justify"`) and in `hero` (`"left"`, `"center"`, `"right"`, aligning `.jumbotron`, title, subtitle, image, and buttons). Invalid values fall back to `"center"`. Note that `item` uses its own `align` variable for media/content layout.

## title_page
*type: boolean*  
*default: `false`*

Supported by fragments using `helpers/section-heading-level.html` and by `hero`. Displays the parent page's title (`helpers/page-title.html` / `.root.Title`) when `title` is omitted (in `hero`, overrides `title` when `asset.image` is not set) and elevates the heading tag to `<h1>` unless another `<h1>` was already emitted or `heading`/`heading_level` overrides it.

## heading
*type: string*  
*accepted values: `h1`, `h2`, `h3`, `h4`, `h5`, `h6`*

Explicitly overrides the semantic heading tag for the fragment title (as well as `footer` column headings, `hero`, `author`, `member`, and `item`), cascading child item headings one level deeper (clamped at `<h6>`). Takes precedence over [`heading_level`](#heading_level) when both are set.

## heading_level
*type: number*  
*accepted values: `1`–`6`*

Numeric equivalent of [`heading`](#heading) (`1` = `<h1>` … `6` = `<h6>`) for configuring heading hierarchy numerically.

## padding
*type: string*  
*default: `"py-5"` (top-level), `"p-0"` (in slot)*  
*Experimental*

Overrides spacing classes on the inner `.container` for fragments using `helpers/container.html`. Accepts space-separated Bootstrap spacing utilities matching `^[pm][trblxy]?-(?:(?:sm|md|lg|xl)-)?(?:[0-5]|auto)$` (for example `"py-3"`, `"pt-4 pb-2"`, or `"py-md-5"`). Unrecognized tokens are rejected and fall back to the default. Emits a browser console warning when `[params] debug = true`.

## slot
*type: string*

Places the fragment inside a named slot exposed by a host fragment instead of top-level page flow. Format: `"<host-name>/<slot-name>"`, where `<host-name>` is the host's normalized name (filename without extension or language suffix, or directory name for `<dir>/index.md` hosts—not `index/<slot>`).

Built-in slot hosts:

- `content`: `before-content`, `after-content`, and `sidebar` (rendered only when `[sidebar]` is configured on the host).
- `list`: `before-item` and `after-item`.

Slotted fragments inherit their host's `background` (`data.bg`), switch default padding to `p-0`, step heading levels from `data.parent_heading_level`, sort by `weight`, and cap nesting at 2 levels (`nested_level < 2`). Setting `slot = ""` renders the fragment at top level. See [Slots]({{< ref "../fragments-implementation" >}}#slots) for details.

## asset
*type: asset object*

Reusable object type for **foreground** media across fragments (`asset.use_as_background` was removed—use [`background_asset`](#background_asset) for background images).

Any fragment that uses `[asset]` displays either an image or an icon using the same configuration shape. Hugo automatically resizes raster images (`jpeg`, `jpg`, `png`, `gif`, `webp`, `bmp`, `tiff`) stored in page/fragment bundles, `_global/`, or `assets/images/` to fit fragment layouts. *To skip resizing, store images in `static/images/`; SVGs are never resized.*

### asset.image
*type: string*

Image filename or URL. Supports Syna's built-in [image fallthrough]({{< ref "../image-fallthrough" >}}) (`fragment > page > default-language > _global > assets/images > static/images`), root-relative paths (`/images/...`), `data:` URIs, and external `http(s)://` / `//` URLs (self-hosted at build time by default). If `asset.image` is set, `asset.icon` is ignored.

On `hero` and `404`, `[asset]` also accepts validated CSS `width` and `height` values (or bare pixel numbers).

### asset.icon
*type: string*

Font Awesome icon class such as `fab fa-github`. Free subsets (`solid`, `regular`, `brands`) are enabled by default and can be trimmed or extended with `[params.fontawesome]`.

### asset.url
*type: string*

Action/clickable URL for linkable foreground assets (`item`, `items`, `footer`, and icon lists in `member`/`author`). Resolved via `helpers/url.html` for multilingual and `baseURL` subpath deployments; relative `#anchor` links stay on the current page and same-site hash URLs receive `.anchor` smooth scrolling.

### asset.url_ref
*type: string*

Hugo `relref` target page (for example `"docs/guide"` or `"about#section"`) resolved at build time. Takes precedence over `asset.url` when both are set and fails the build if the target page does not exist. Related fragment fields follow the same pattern (`item_url_ref`, `button_url_ref`, `redirect_url_ref`, `media_source_ref`).

### asset.target
*type: string*

Optional HTML link `target` attribute when `asset.url` or `asset.url_ref` is set (for example `"_blank"` to open in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is added automatically.

### asset.text
*type: string*

Alternative text (`alt`) for `asset.image` (Markdown stripped via `helpers/plain-text.html`), accessible `title`/screen-reader label for `asset.icon`, and visible brand/link fallback text when `asset.image` is omitted in `nav` and `footer`.

### asset.self_host
*type: boolean*  
*default: inherits `[params.privacy] self_host_media` (`true`)*

Controls whether an external `http://`, `https://`, or `//` `image` URL is downloaded and self-hosted at Hugo build time via `resources.GetRemote` (validating an `image/*` response). On failure, Syna logs a `syna-external-media-fetch` warning and omits the image. Set to `false` to emit the external URL directly (logs `syna-external-media`, silenceable via `ignoreLogs`). Same-origin, root-relative, and `data:` URLs are served directly without fetching. See [External Image URLs & Build-Time Self-Hosting]({{< ref "../image-fallthrough" >}}#external-image-urls--build-time-self-hosting).

## background_asset
*type: asset object*

Optional background image configuration supported across container fragments (`helpers/container.html`), `hero`, `404`, and `portfolio` subitems (ignored on slotted fragments except `portfolio` subitem cards). Supported keys:

- `image`: Background image path or URL (uses [image fallthrough]({{< ref "../image-fallthrough" >}}) and safe CSS `url(...)` escaping).
- `self_host`: Optional boolean overriding `[params.privacy] self_host_media`.
- `parallax`: Optional [`parallax`](#parallax) value (takes precedence over fragment top-level `parallax`).
- `text`: Optional `alt` text on `portfolio` subitems (propagated to detail modals).

Legacy `[header]` (`hero`) and `[background]` (`portfolio` subitems) remain supported as deprecated aliases and emit soft build warnings (`syna-hero-legacy-header`, `syna-portfolio-legacy-background`). See [Header & Background Image Readability]({{< ref "../styling" >}}#header--background-image-readability) for contrast tips.

## parallax
*type: boolean or number*  
*default: `false`*

Can be set inside `[background_asset]` (takes precedence) or at the fragment top level when a background image is configured:

- `true`: CSS fixed-attachment background (`background-attachment: fixed`, zero JS).
- `0`–`100+`: JavaScript-driven scroll-speed percentage via `.fragment-bg-layer` (`0` keeps the background stationary, `50` scrolls at half speed, `100` scrolls normally with no parallax layer, and values `> 100` scroll faster than the page).

When `disable_js = true` is active, `0` falls back to CSS fixed attachment and other numeric speeds render statically. Parallax is automatically disabled when `prefers-reduced-motion: reduce` is enabled.

## disabled
*type: boolean*  
*default: `false`*

If set to `true`, Syna skips registering the fragment completely (excluding it from `<head>` metadata, conditional CSS/JS, `index.json`, and RSS). Useful for drafting fragments.

**NOTE:** On regular fragments, `disabled = true` does **not** block ancestor `_global` fallthrough—use [`hide`](#hide) to hide a global fragment on a specific page or section. Exceptions:

- On subitems (`helpers/subitems.html`), `disabled = true` tombstones the subitem slug so ancestor subitems do not fall through.
- Declaring a `disabled = true` `404` or section `list` fragment suppresses Syna's synthetic fallback `404`/`list` fragment.
- On a page's `index.md`, `disabled = true` excludes the page from RSS feeds.

## hide
*type: boolean*  
*default: `false`*

If set to `true`, Syna claims the normalized fragment name to block ancestor `_global` or default-language fallthrough while suppressing output, conditional CSS/JS, `<head>` metadata/JSON-LD, search indexing (`index.json`), and deprecation warnings. Works on regular fragments, `config` fragments, slotted fragments, and subitems. For more information, check out [global fragments]({{< ref "../fragments" >}}#global-fragments).

## consent
*type: boolean, string, or table*

Unified privacy/consent control across gated fragments (`embed`, `stripe`, `contact`, `events`, `issues`) and `[[config]]` entries (`helpers/consent-parse.html`):

- `false`: Exempts the fragment or `[[config]]` entry from automatic gating.
- `true` or `"analytics"` / `"external"`: Explicitly requires consent under that category.
- `[consent]` table: Supports `enabled`, `category`, `service`, `provider`, and `label` (plus `[consent.preview]` on `embed` for poster images and click-to-load `enforce = true`).

See [Privacy & GDPR]({{< ref "../privacy" >}}) for full details and external CMP recipes.

## Page-Level Frontmatter Variables

These variables are set on page or section files (`index.md`, `_index.md`, or `_index/index.md` where noted) rather than individual fragment files.

### disable_js
*type: boolean*  
*default: `false`*

Set in site `[params]`, a page's `index.md` / `_index.md`, or a section's `_index/index.md`. Suppresses `window.syna`, `syna-head.js`, `syna-main.js`, fragment bundles, React root, consent scripts/CSS, analytics, debug deprecation `<script>` tags, and `config` `type = "js"` entries on affected pages. Interactive fragments degrade gracefully to static HTML fallbacks.

### privacy
*type: table (`[privacy]` / `[privacy.notice]`)*

Per-page Tier 1 informational privacy notice override on `index.md`, `_index.md`, or `_index/index.md` (accepts `[privacy] notice = true | false`, or `[privacy.notice]` with `enabled`, `title`, `message`, and `accept_text`). Automatically yields to Tier 2 if a global consent-requiring service is active on that page. See [Privacy & GDPR]({{< ref "../privacy" >}}).

### rss
*type: boolean*

On a page's `index.md` or subsection's `_index.md`, `rss = false` excludes the page (or entire subsection) from global, section, and term RSS feeds and suppresses `<head>` RSS autodiscovery. Setting `rss = true` opts a standalone page or section into `/index.xml`. See [RSS Feeds]({{< ref "../rss" >}}).

### rss_full_content
*type: boolean*

Overrides `[params.rss] full_content` per section or per page to enable or disable `<content:encoded>` HTML in RSS feeds.

### headless
*type: boolean*

Built-in Hugo bundle setting required (`headless = true`) on every `_global/index.md` and `_index/index.md` bundle so Hugo does not publish duplicate pages. Omitting it emits a `syna-non-headless-bundle` build warning.

## Site-Wide Configuration (`[params]`)

Common global configuration keys in `hugo.toml` / `config.toml`:

| Key | Default / Notes |
| --- | --- |
| `name` | Site/organization name used in `<meta name="author">`, JSON-LD, copyright, and RSS fallback |
| `description` | Default `<meta name="description">`, social card, and RSS channel description |
| `image` | Default Open Graph / Twitter social preview image URL |
| `debug` | Enables browser console deprecation/experimental warnings and inline demo error banners |
| `date_format` | Go time layout for `publish-date.html` and `repositories` (default `"2006-01-02"`) |
| `disable_js` | Site-wide switch for [`disable_js`](#disable_js) (`false`) |
| `unsafeEvents` | Allows unencoded `?event=...` URL events (`false`; see [Events]({{< ref "../events" >}})) |
| `urlEvents` | Set to `false` to disable all URL-originated events (`?e=` and `?event=`) |
| `DefaultContentLanguage` | Overrides default language for fragment/resource fallthrough (see [Multilingual Mode]({{< ref "../multilingual" >}})) |
| `[params.style]` | `background` sets `<body>` background class (default `"secondary"`) |
| `[params.colors]` | Theme palette hex colors and optional `on_<color>` overrides (see [Styling]({{< ref "../styling" >}}#supported-colors)) |
| `[params.privacy]` | Adaptive consent system, `self_host_media`, notices, and service overrides (see [Privacy & GDPR]({{< ref "../privacy" >}})) |
| `[params.rss]` | `sections`, `full_content`, and `[params.rss.author]` (see [RSS Feeds]({{< ref "../rss" >}})) |
| `[params.custom]` | `favicon`, `favicon_ico_sizes`, `favicon_png`, `favicon_svg` (see [Image Fallthrough]({{< ref "../image-fallthrough" >}})) |
| `[params.analytics.matomo]` | Cookieless-by-default Matomo config (`[params.analytics.piwik]` fallback) |
| `[params.fontawesome]` | `disabled`, `pro`, and `subsets` (see [Development]({{< ref "../development" >}}#fonts)) |
| `[params.search]` | `min_match_char_length` default for `search` and `nav` search (see [Search]({{< ref "../../fragments/search" >}})) |
