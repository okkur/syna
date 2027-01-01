+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

This fragment renders the table of contents of a content fragment. It can be used standalone or inside a slot exposed by `content` or `list`.

- **Precedence**: When `content` is explicitly set, it always takes precedence over slot context (even inside a `content` or `list` slot).
- **Slot fallback**: When `content` is omitted inside a slot that exposes `data.content_fragment` and `data.page`, `toc` renders that fragment's table of contents. If `data.content_fragment` is `false` (for example, a listed page with no `content` fragment), nothing is rendered.
- **Standalone with no `content`**: If `content` is omitted outside a slot (or set to a non-string value), `toc` renders nothing without failing the build.
- **Heading threshold**: A table of contents is rendered only when it contains more than 1 heading link.
- **Section header**: Supports optional `title` and `subtitle` front-matter variables via the standard section header helper.

### Variables

#### content
*type: string*  
*optional in slots; otherwise required to render*

Path to the content fragment whose table of contents should be rendered. This path can be relative to the current page or relative to the `content/` directory. Always overrides slot context when set.

#### collapsible
*type: boolean*  
*default: false*

Wraps the generated table of contents in a native HTML `<details>`/`<summary>` disclosure so it can be expanded and collapsed with zero JavaScript (including when `disable_js = true`).

#### open
*type: boolean*  
*default: false*

When `collapsible = true`, sets the initial state to expanded (`open` attribute on `<details>`). Ignored when `collapsible` is `false`.

#### label
*type: string*  
*default: localized `toc.aria_label` (`"Table of contents"`)*

Custom summary label displayed on the toggle when `collapsible = true`. Empty or non-string values fall back to the localized `toc.aria_label` string.

### Slot Data Contract

Host fragments (`content`, `list`, and custom slot hosts) expose a uniform 4-key `data` map to slotted fragments:

- `page`: host page (`content`) or listed item page (`list`).
- `content_fragment`: host/primary content fragment `Page`, or `false` if none exists.
- `bg`: inherited surface background color (consumed by `helpers/slot.html`).
- `parent_heading_level`: accessible heading baseline (consumed by `helpers/section-heading-level.html`).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
