+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

### Variables

#### Content
*type: string*  
*Default Hugo variable. Defined simply by entering it's value under the frontmatter section.*

This variable is optional. Markdown tables and inline shortcodes (`button`, `icon`, `hide-on-mobile`, `align`) are supported in the content body and are styled automatically (see the [content fragment docs]({{< ref "../content" >}}#markdown-tables--shortcodes)).

#### align
*type: string*  
*accepted values: right, center, left*  
*default: center*

Defines the layout of the fragment.

#### pre
*type: string*

The value shown before the sidebar content. This variable is optional.

#### post
*type: string*

The value shown after the sidebar content. This variable is optional.

#### buttons
*type: array of objects*

Buttons can be defined using the same [variables as buttons fragment]({{< ref "../buttons" >}}#buttons).

If an asset is defined or the fragment is centered, buttons are displayed in the main section of the fragment. If not, they're displayed in the siderbar.

This variable is optional.

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*

Either an image or an icon. The asset is displayed in the sidebar unless the fragment is centered.

#### header, rows (table fragment)
*type: [table object]({{< ref "../table" >}}#docs)*

**Deprecated:** Using `header` and `rows` frontmatter variables in the `item` fragment is deprecated and will be removed in a future release. Please write standard Markdown tables in `Content` instead.

A table can be added to the item fragment using the same variables as the table fragment. Please read more about tables in the [table fragment's docs]({{< ref "../table" >}}#docs).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
