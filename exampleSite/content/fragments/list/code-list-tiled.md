+++
fragment = "content"
weight = 121
+++

<details><summary>Code</summary>

```
+++
fragment = "list"
weight = 150

title = "List fragment with tiled layout"
subtitle = "Displays pages from blog section"
#title_align = "left" # Default is center, can be left, right or center

background = "secondary"
count = 5 # Default value is 10
section = "blog" # Default value is current section
#summary = false # Default value is true
#images = false # Default value is true
#read_more = true # Default value is empty (empty: show when content is truncated, false to never show, true to always show)
layout = "tiles" # Accepted values: list (default), tiles, compact
tile_background = "light" # Default is white (or dark when background is dark)
display_date = true # Default is false
#collapsible = true # Only supported with list or compact layouts

#subsections = true # Default to true. Shows subsection branch pages
#subsection_leaves = true # Default to false. Shows subsection leaf pages
+++

```
</details>
