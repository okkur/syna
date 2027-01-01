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

This variable is optional. Markdown tables and inline shortcodes (`button`, `icon`, `hide-on-mobile`, `align`) are supported in the content body and are styled automatically (see the [Markdown Tables guide]({{< ref "../../docs/markdown-tables" >}}) and [content fragment docs]({{< ref "../content" >}}#markdown-tables--shortcodes)). Legacy `header`/`rows` frontmatter table parameters were removed; see [Migrating from the Removed table Fragment]({{< ref "../../docs/markdown-tables" >}}#migrating-from-the-removed-table-fragment).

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

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
