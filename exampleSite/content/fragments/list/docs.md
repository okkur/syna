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

#### summary
*type: boolean*  
*default: true*

If set to `true`, it will show the summary of the page. It works by looking for a Content fragment in the page and fetching the summary, either by looking for a `summary` variable in that Content fragment or by using Hugo to summarize the content.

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
*default: true*

Controls whether category badges are rendered for each listed page.

#### images
*type: boolean*  
*default: true*

If set to `true`, it will show the image of the page. It works by looking for a Content fragment in the page and fetching the `image` value in it.

#### read_more
*type: boolean*
*default: empty*

- empty: show when content is truncated
- false: never show
- true: always show

#### tiled
*type: boolean*  
*default: false*

If set to `true`, the fragment will show each page as a card in a two column layout. By default, pages are listed below each other.

#### tile_background
*type: string*  
*accepted values: white, light, secondary, dark, primary*  
*default: white (dark when background is dark)*

Sets the background color of the cards when `tiled = true`. Defaults to `dark` when the list fragment's `background` is `dark`, and `white` otherwise.

#### display_date
*type: boolean*  
*default: false*

#### collapsible
*type: boolean*  
*default: false*

Content of each page (everything after the title) will be collapsible. If there is no content after the title, then that item will not be collapsible and will not show the arrow indicating collapsible functionlity.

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

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
