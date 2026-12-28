+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `cookie` fragment renders a dismissible cookie notice banner. It is typically placed in `content/_global/cookie.md` with `position = "bottom"` or `"top"`, or inline inside a page with `position = "static"`. Use `hide = true` in a page's `cookie.md` to suppress a global banner on that page.

### Variables

#### title
*type: string*

Optional heading displayed above the banner message.

#### description / Content
*type: string (Markdown)*

Banner message text (uses Markdown body `Content` first, falling back to `description`, then i18n `cookie.message`).

#### position
*type: string*  
*default: `"bottom"`*  
*accepted values: `bottom`, `top`, `static`*

Controls whether the banner is fixed to the bottom or top of the viewport, or rendered inline (`static`; alias `inline`). `static` banners remain visible on page load, while fixed `bottom`/`top` banners remain hidden once accepted (and stay hidden when `disable_js = true` so an undismissible fixed overlay cannot obscure page content).

#### storage_key
*type: string*  
*default: `"syna-cookie-consent"`*

`localStorage` key used to remember when a visitor has dismissed the banner. When accepted, Syna also dispatches a `cookie:accept` `CustomEvent` on `window` with `detail.storageKey`.

#### accept_text
*type: string*  
*default: i18n `cookie.accept`*

Label for the default dismiss button when `buttons` is not specified.

#### button_color
*type: string*

Bootstrap color name for the accept button (defaults to `light` on `primary` backgrounds and `primary` otherwise).

#### link
*type: object*

Optional link rendered after the message (`text`, `url` or `url_ref`, and optional `target`).

#### buttons
*type: array of objects*

Optional custom action buttons (`text`, `color`, `url` or `url_ref`, `target`, and `dismiss = true` to dismiss and persist consent).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
