+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

Section pages without `_index` fragments (and no global `list` fragment) automatically render a default `list` fragment (`weight = 100`). Create a `list` fragment in `_index/` to customize its settings or opt out.

### Variables

#### count
*type: number*  
*default: 10*

Number of pages displayed in the list.  
If List fragment is registered in a list page, `count` will be used for pagination as well.

#### section
*type: string*  
*default: current section*

This value will be used for finding pages. The value by default is the path to the current section. If you want to change the default value, enter the path to the section relative to `content/` directory. For example to list pages from `content/blog` directory (`blog` section), the value would be `blog`.

#### layout
*type: string*  
*accepted values: list, tiles, compact*  
*default: list*

Controls the display layout and default visibility flags for each listed page:

| Option | `layout = "list"` (default) | `layout = "tiles"` | `layout = "compact"` |
| --- | --- | --- | --- |
| `summary` | `true` | `true` | `false` |
| `images` | `true` | `true` | `false` |
| `display_categories` | `true` | `true` | `false` |
| `display_date` | `false` | `false` | `false` |
| `read_more` | auto (when truncated) | auto (when truncated) | `false` |
| `collapsible` | supported | disallowed (forced `false`) | supported |
| Title size / spacing | `h4` / hairline dividers | `h4` (grid card) | `h5` / `mb-2` |

Setting `summary`, `images`, `display_categories`, `display_date`, or `read_more` explicitly overrides the selected layout's default. The legacy `tiled` boolean parameter was removed in `v0.19.0`; use `layout = "tiles"` instead.

#### summary
*type: boolean*  
*default: `true` (`false` when `layout = "compact"`)*

If set to `true`, shows the summary of the page from its primary `content` fragment (including a child section's `_index/content.md` when present). Setting `summary = false` only hides the summary text; it no longer alters heading size, spacing, or an explicit `read_more = true`.

#### sort
*type: string*
*accepted values: All Hugo [page variables](https://gohugo.io/variables/page/)*
*default: PublishDate*

Sets the sort property. Accepted values are all the public fields on the page variable. Please refer to [*Page variables*](https://gohugo.io/variables/page/) documentation page on Hugo.

#### sort_order
*type: string*
*accepted values: asc, desc*
*default: desc (asc alphabetically for taxonomy pages when `sort` is unset)*

Sets the sort order.

#### display_categories
*type: boolean*  
*default: `true` (`false` when `layout = "compact"`)*

Controls whether category badges are rendered for each listed page.

#### images
*type: boolean*  
*default: `true` (`false` when `layout = "compact"`)*

If set to `true`, it will show the image of the page. It works by looking for a Content fragment in the page and fetching the `image` value in it.

#### read_more
*type: boolean*  
*default: empty (`false` when `layout = "compact"`)*

- empty: show when content is truncated (`list` and `tiles` layouts)
- `false`: never show
- `true`: always show (including when `summary = false`)

#### tile_background
*type: string*  
*accepted values: white, light, secondary, dark, primary*  
*default: white (dark/black when background is dark/black)*

Sets the background color of the cards when `layout = "tiles"`. Defaults to `dark`/`black` when the list fragment's `background` is `dark`/`black`, and `white` otherwise.

#### display_date
*type: boolean*  
*default: false*

#### collapsible
*type: boolean*  
*default: false*

Content of each page (everything after the title) will be collapsible. Supported only with `layout = "list"` and `layout = "compact"` (disabled with a warning on `layout = "tiles"`). If there is no content after the title, then that item will not be collapsible and will not show the arrow indicating collapsible functionality.

#### subsections
*type: boolean*  
*default: true*

If enabled list pages from nested/child sections will be shown.

#### subsection_leaves
*type: boolean*  
*default: false*

Shows subsection leaf pages. Like `subsections` variable but will only show normal pages in nested sections.

### Taxonomies & Terms

When Hugo taxonomies (`categories`, `tags`, or custom `[taxonomies]`) are enabled (remove `"taxonomy"` and `"term"` from `disableKinds` in your site configuration), Syna automatically renders taxonomy index pages (such as `/categories/` and `/tags/`) and term pages (such as `/categories/<category>/` and `/tags/<tag>/`) using the `list` fragment with the page title as an `<h1>` heading and term page-count badges.

- Place `categories` and `tags` in the page's front matter (or `index.md` for leaf bundles) so Hugo indexes them in taxonomies.
- Customize any taxonomy or term page by adding `content/<taxonomy>/_global/` or `content/<taxonomy>/_index/` fragments (just like regular sections).
- When `categories` taxonomy pages are enabled, category badges rendered by `list` and `content` automatically link to their corresponding `/categories/<category>/` term page.
- To disable taxonomy pages completely on Hugo (`0.173+`), list **both** `"taxonomy"` and `"term"` in `disableKinds` (`disableKinds = ["rss", "taxonomy", "term"]`). Setting only `disableKinds = ["rss", "taxonomy"]` disables `/categories/` and `/tags/` index pages while still generating `/categories/<term>/` and `/tags/<term>/` term pages.

### Slots

The `list` fragment exposes two per-item slots that accept other fragments via `slot = "<fragment-name>/<slot>"`:

- `before-item`: Rendered immediately before each listed `<article>`.
- `after-item`: Rendered inside each item after its summary (inside the `.collapse` container when `collapsible = true`).

Each slot receives the uniform 4-key slot `data` map:

- `page`: the listed item `Page`.
- `content_fragment`: the listed item's primary `content` fragment `Page`, or `false` if none exists (for sections, includes `_index/content.md` fallback).
- `bg`: inherited surface background color (`tile_background` for `after-item` inside `layout = "tiles"`, consumed by `helpers/slot.html`).
- `parent_heading_level`: accessible heading baseline (consumed by `helpers/section-heading-level.html`).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
