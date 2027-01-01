+++
fragment = "content"
weight = 100

title = "Markdown Tables"

[sidebar]
  sticky = true
+++

Standard GitHub Flavored Markdown (GFM) tables are automatically styled across `content`, `item`, and other Markdown-rendering fragments via `layouts/_default/_markup/render-table.html` and `assets/styles/syna/table.css`. Markdown tables replace the removed `table` fragment and the removed `header`/`rows` frontmatter variables in `item`.

## Basic Syntax and Column Alignment

Every GFM table is automatically:

- Wrapped in `<div class="table-responsive">` for internal horizontal scrolling on narrow screens.
- Styled with Bootstrap's `.table.table-bordered` layout and tabular numerals (`font-variant-numeric: tabular-nums`).
- Emitted with `<th scope="col">` header cells for screen-reader accessibility.
- Contrast-adapted across all fragment background colors (`white`, `light`, `secondary`, `dark`, `black`, `primary`, and palette surfaces — see [Styling]({{< ref "../styling" >}})).

Use standard GFM alignment markers in the separator row to align columns (`:---` adds `.text-left`, `:---:` adds `.text-center`, and `---:` adds `.text-right`).

```markdown
| Column | Alignment | Value |
| :--- | :---: | ---: |
| Alpha | Centered | 42 |
| Beta | Centered | 108 |
```

| Column | Alignment | Value |
| :--- | :---: | ---: |
| Alpha | Centered | 42 |
| Beta | Centered | 108 |

### Optional Block Attributes

When Goldmark block attributes are enabled in your site's `hugo.toml`:

```toml
[markup.goldmark.parser.attribute]
  block = true
```

you can append extra classes or attributes directly after a table (for example `{class="table-striped"}`), and `render-table.html` merges them onto `<table>`.

## Inline Shortcodes

Syna provides four inline shortcodes designed to work inside Markdown table cells (and regular prose). They are safe under Hugo's default Goldmark configuration (`unsafe = false`) and can be nested inside one another.

### button

Renders a styled Bootstrap button link (`a.btn.ignore-color-change`).

- **Content:** `text` parameter, inner content (paired form), or first positional argument.
- **Navigation:** `url` or `url_ref` (Hugo `relref` target). Same-page `#` links automatically receive the `.anchor` smooth-scroll class.
- **Appearance:** `color` (defaults to `"primary"`), `icon` (Font Awesome classes), `size` (`"sm"` or `"lg"`), `class` (extra CSS classes).
- **Accessibility & linking:** `target` (setting `"_blank"` automatically adds `rel="noopener noreferrer"`), `title`, and `aria_label` (used for icon-only buttons).

Paired, self-closing, and positional forms are all supported:

```markdown
{{</* button url="#inline-shortcodes" color="success" */>}}Paired Button{{</* /button */>}}
{{</* button text="Self-Closing" url="#migrating-from-the-removed-table-fragment" color="danger" /*/>}}
{{</* button "Positional" "#basic-syntax-and-column-alignment" /*/>}}
```

### icon

Renders a Font Awesome icon, optionally wrapped in a link.

- **Parameters:** `icon` (or `class`), `size` (for example `"2x"`), `url`, `url_ref`, `title`, and `target` (`"_blank"` adds `rel="noopener noreferrer"`).
- **Accessible names:** Linked icons get `aria-label` plus `.sr-only` text (from `title`, the icon name, or the link host); titled unlinked icons get `role="img"` and `aria-label`; untitled unlinked icons are marked `aria-hidden="true"`.
- **Syntax:** Use the non-self-closing form (`{{</* icon ... */>}}`); self-closing syntax is not supported.

```markdown
{{</* icon icon="fas fa-download" size="2x" url="#basic-syntax-and-column-alignment" title="Download" */>}}
```

### hide-on-mobile

Hides content on viewports narrower than `768px`.

- Placed inside a `<thead>` header cell, it hides the **entire column** (for columns 1–16) using CSS `:has(> .hide-on-mobile)`.
- Placed inside a body cell or prose, it hides only that individual cell span or block.

```markdown
| Header 1 | {{</* hide-on-mobile */>}}Details{{</* /hide-on-mobile */>}} | Action |
```

### align

Wraps cell content in a horizontal alignment container (`text-left`, `text-center`, or `text-right`). Accepts positional or named `align` values (`"left"` / `"start"`, `"center"`, `"right"` / `"end"`).

```markdown
{{</* align "center" */>}}{{</* icon icon="fas fa-download" size="2x" url="#inline-shortcodes" title="Jump to shortcodes" */>}}{{</* /align */>}}
```

### Live Example

```markdown
| Feature | Support | {{</* hide-on-mobile */>}}Notes{{</* /hide-on-mobile */>}} | Action | Icon |
| :--- | :---: | :--- | :---: | :---: |
| **Buttons** | Yes | Paired and self-closing forms | {{</* button url="#inline-shortcodes" color="success" */>}}Shortcodes{{</* /button */>}} | {{</* button text="Migrate" url="#migrating-from-the-removed-table-fragment" color="danger" /*/>}} |
| **Icons** | Yes | Auto accessible labels | {{</* icon icon="fas fa-check" title="Supported" */>}} | {{</* align "center" */>}}{{</* icon icon="fas fa-download" size="2x" url="#basic-syntax-and-column-alignment" title="Basic syntax" */>}}{{</* /align */>}} |
```

| Feature | Support | {{< hide-on-mobile >}}Notes{{< /hide-on-mobile >}} | Action | Icon |
| :--- | :---: | :--- | :---: | :---: |
| **Buttons** | Yes | Paired and self-closing forms | {{< button url="#inline-shortcodes" color="success" >}}Shortcodes{{< /button >}} | {{< button text="Migrate" url="#migrating-from-the-removed-table-fragment" color="danger" />}} |
| **Icons** | Yes | Auto accessible labels | {{< icon icon="fas fa-check" title="Supported" >}} | {{< align "center" >}}{{< icon icon="fas fa-download" size="2x" url="#basic-syntax-and-column-alignment" title="Basic syntax" >}}{{< /align >}} |

## Responsive Scrolling and Smart Cell Wrapping

Wide tables inside `.table-responsive` scroll horizontally within their container instead of overflowing the page. Syna enhances this behavior in two ways:

- **Surface-scoped scroll shadows:** Pure CSS gradients (`--syna-table-scroll-bg` and `--syna-table-scroll-shadow`) fade left and right edges whenever additional columns are scrolled out of view, and `scrollbar-width: thin` keeps scrollbars unobtrusive. Scroll edge gradients are disabled automatically over fragment background images.
- **Smart token wrapping (`layouts/partials/helpers/table-cell.html`):**
  - Short inline `<code>` tokens (16 runes or fewer) stay intact and never break mid-word.
  - Longer tokens receive `<wbr>` break opportunities after URL, path, query, and operator delimiters (`://`, `:`, `/`, `.`, `&`, `=`, `|`, `?`, `,`), as well as `snake_case` and `CamelCase` boundaries for chunks over 24 runes — without modifying `href` attributes or HTML entities.
  - Remaining undelimited runs over 24 runes receive `.syna-code-wrap` or `.syna-wrap-anywhere` (`overflow-wrap: anywhere`) so long hashes or tokens never push table columns past desktop viewports.

See live fragment showcases in the [Content fragment]({{< ref "../../fragments/content" >}}#content-table) and [Item fragment]({{< ref "../../fragments/item" >}}#item_image-table-left).

## AsciiDoc Tables

When using `.adoc` or `.asciidoc` content files (see [Installation]({{< ref "../installation" >}}#asciidoc-support)), Syna styles AsciiDoc `table.tableblock` elements along with `.halign-left`, `.halign-center`, `.halign-right`, `.valign-top`, `.valign-middle`, and `.valign-bottom` cell alignment classes automatically.

## Migrating from the Removed `table` Fragment

The standalone `table` fragment (`fragment = "table"`) and the `header`/`rows` frontmatter table parameters on `item` have been removed. Remaining `header` or `rows` keys on an `item` fragment no longer render a table and emit a `syna-item-removed-table` Hugo build warning.

| Legacy frontmatter | Markdown replacement |
| :--- | :--- |
| `fragment = "table"` | `fragment = "content"` (or `fragment = "item"`) with a GFM table in the body |
| `[header]` / `[[header.values]]` | Header row and separator row (`\| Col 1 \| Col 2 \|` + `\| :--- \| :---: \|`) |
| `align = "left" / "center" / "right"` | Separator alignment (`:---`, `:---:`, `---:`) or `{{</* align "center" */>}}...{{</* /align */>}}` |
| `hide_on_mobile = true` | `{{</* hide-on-mobile */>}}Header{{</* /hide-on-mobile */>}}` in the header cell |
| `header = "Row 1"` | Bold label in the first column (`**Row 1**`) |
| `button`, `url` / `url_ref`, `color`, `target` | `{{</* button text="..." url="..." color="success" target="_blank" /*/>}}` |
| `icon`, `url` / `url_ref`, `target` | `{{</* icon icon="fas fa-download" size="2x" url="..." */>}}` |

### Before (removed `table` fragment)

```toml
+++
fragment = "table"
weight = 110
background = "secondary"
title = "Downloads"

[header]
  [[header.values]]
    text = "Item"
  [[header.values]]
    text = "Details"
    hide_on_mobile = true
  [[header.values]]
    text = "Action"

[[rows]]
  [[rows.values]]
    header = "Row 1"
  [[rows.values]]
    text = "Release archive"
  [[rows.values]]
    button = "Download"
    url = "#inline-shortcodes"
    color = "success"
+++
```

### After (`content` fragment with Markdown table)

```markdown
+++
fragment = "content"
weight = 110
background = "secondary"
title = "Downloads"
+++

| Item | {{</* hide-on-mobile */>}}Details{{</* /hide-on-mobile */>}} | Action |
| :--- | :--- | :---: |
| **Row 1** | Release archive | {{</* button url="#inline-shortcodes" color="success" */>}}Download{{</* /button */>}} |
```
