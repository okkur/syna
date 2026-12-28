+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

Use `fragment = "section_nav"` (or the `navigation` alias) to render previous and next navigation buttons between pages in a section. It can be used standalone or placed inside a slot such as `content/after-content`.

### Variables

#### section
*type: string*  
*default: current section*

Target section path relative to `content/` (for example `"docs"`). Defaults to the current page's section.

#### sort
*type: string*  
*accepted values: `"weight"`, `"date"`, `"PublishDate"`, `"title"`, or any Hugo page field*  
*default: `"weight"`*

Field used to order pages in the section.

#### sort_order
*type: string*  
*accepted values: `"asc"`, `"desc"`*  
*default: `"asc"`*

Sort direction.

#### subsections
*type: boolean*  
*default: false*

Whether nested child section pages are included in traversal.

#### prev_text / next_text
*type: string*

Custom button labels overriding the adjacent page's title.

#### button_color
*type: string*  
*default: `"primary"` (`"light"` on `primary` background)*

Bootstrap button color suffix.

#### aria_label
*type: string*  
*default: `"Section navigation"`*

Accessible `<nav>` `aria-label` attribute.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
