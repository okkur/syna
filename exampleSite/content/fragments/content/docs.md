+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

### Variables

#### summary
*type: string*

Ability to override the generated default summary by Hugo to be displayed in fragments such as List.

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*

This value will render an image on top of the content.

#### display_date
*type: boolean*  
*default: false*

#### sidebar
*type: object*

If this object is present in fragment configuration a sidebar would appear next to the fragment.

**NOTE:** If sidebar is active the `sidebar` slot would also be active.

##### sidebar.title
*type: string*

##### sidebar.sticky
*type: boolean*

Makes the sidebar stick to top of the page when user scrolls past it.

**NOTE:** Sticky sidebars will not be merged into one, when there are multiple content fragment in a page.

##### sidebar.align
*type: string*  
*accepted values: right, left*  
*default: left*

Sets the alignment on the page on `>= md` viewports. On mobile viewports (`< 768px`), the sidebar moves below the main article content by default so readers see the article first (configurable via `sidebar.mobile_order`).

##### sidebar.mobile_order
*type: string*  
*accepted values: bottom, top*  
*default: bottom*

Controls whether the sidebar appears below (`"bottom"`) or above (`"top"`) the main article content on mobile viewports (`< 768px`). Set to `"top"` when the sidebar holds primary metadata such as contact or imprint details that readers should see before scrolling past a long article.

##### sidebar.title_align
*type: string*  
*accepted values: left, center, right*  
*default: left*

Sets horizontal text alignment for the sidebar heading.

##### sidebar.content_align
*type: string*  
*accepted values: left, center, right*  
*default: left*

Sets horizontal text alignment for the sidebar body content.

##### sidebar.content
*type: string*

Markdown enabled content that would be rendered in the sidebar.

### Page Bundle Metadata

On leaf bundle pages (`index.md` + `content.md`), `title`, `date`, and `categories` fall back bidirectionally between `index.md` and `content.md` across both single-page and `list` views. On section landing pages (`_index.md` + untitled `_index/content.md`), `title` is also inherited from `_index.md` when the fragment is the sole visible local `content` fragment (`_global` fragments never inherit page/section titles, and `date`/`categories` remain leaf-bundle-only). Setting `title = ""` explicitly on `content.md` suppresses the fragment heading even when `index.md` or `_index.md` defines a `title`.

Markdown content bodies rendered under a titled fragment should start at `##` (not `#`). If a Markdown or raw HTML `<h1>` is present in a visible body-rendering fragment, Syna detects it via `helpers/has-body-h1.html` and suppresses automatic `<h1>` promotion and automatic `title` inheritance so pages do not emit duplicate `<h1>` headings.

### Markdown Tables & Shortcodes

Standard GitHub Flavored Markdown tables inside `content`, `item`, and other Markdown-capable fragments are automatically styled with Bootstrap's bordered, responsive table layout across all fragment background colors, with surface-scoped horizontal scroll shadows and smart wrapping for long code tokens and URLs. Use standard Markdown alignment markers (`:---`, `:---:`, `---:`) to align columns. See the full [Markdown Tables guide]({{< ref "../../docs/markdown-tables" >}}) for live examples, AsciiDoc table support, and migration notes.

Syna also provides inline shortcodes that can be used inside Markdown tables or prose:

- `button`: Renders a styled Bootstrap button (`color`, `url` or `url_ref`, `text` or inner content, optional `icon`, `size`, `class`, `target`, `title`, `aria_label`).
  - Example: `{{</* button url="#docs" color="success" */>}}Long Button{{</* /button */>}}` or `{{</* button text="Button" url="#docs" color="danger" /*/>}}`
- `icon`: Renders a FontAwesome icon (`icon` or `class`, optional `size`, `url`, `url_ref`, `title`, `target`).
  - Example: `{{</* icon icon="fas fa-download" size="2x" url="#docs" */>}}`
  - Use it without a closing tag (`{{</* icon ... */>}}`); the self-closing form is not supported.
- `hide-on-mobile`: Hides a column (when placed in a table header cell) or an individual cell/span on screens narrower than `768px`.
  - Example: `{{</* hide-on-mobile */>}}Header 3{{</* /hide-on-mobile */>}}`
- `align`: Wraps content in a `text-left`, `text-center`, or `text-right` container.
  - Example: `{{</* align "center" */>}}Centered content{{</* /align */>}}`

### Taxonomies & Categories

Add `categories` or `tags` to the page's front matter (or `index.md` for leaf bundles) so Hugo indexes them on `/categories/` and `/tags/` taxonomy pages. When `categories` taxonomy pages are enabled, category badges rendered by `content` automatically link to their `/categories/<category>/` term page. To disable both `/categories/` index pages and `/categories/<category>/` term pages on Hugo (`0.173+`), set `disableKinds = ["rss", "taxonomy", "term"]` — omitting `"term"` still generates individual term pages and keeps category badges linked.

### Slots

The `content` fragment exposes three slots that accept other fragments via `slot = "<fragment-name>/<slot>"`:

- `sidebar`: Rendered inside the sidebar column below `sidebar.content` (only active if `sidebar` is set).
- `before-content`: Rendered at the top of the article body before Markdown content.
- `after-content`: Rendered at the bottom of the article body after Markdown content.

Each slot passes the uniform slot `data` map:

- `page`: the current page.
- `content_fragment`: this `content` fragment `Page`.
- `bg`: inherited surface background color (consumed by `helpers/slot.html`).
- `parent_heading_level`: accessible heading baseline (consumed by `helpers/section-heading-level.html`).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
