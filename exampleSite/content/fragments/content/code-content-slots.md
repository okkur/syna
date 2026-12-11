+++
fragment = "content"
weight = 151
+++

<details><summary>Code</summary>

```
# content-slots.md
+++
fragment = "content"
weight = 150
background = "secondary"

title = "Content with slots"
subtitle = "Compose fragments inside sidebar, before-content, and after-content slots"

[sidebar]
  title = "Sidebar slot"
  align = "left"
+++

Any fragment can be injected into a `content` fragment's `sidebar`, `before-content`, or `after-content` slot by setting `slot = "<fragment-name>/<slot-name>"` in its frontmatter.

# slot-content-sidebar.md
+++
fragment = "content"
slot = "content-slots/sidebar"
weight = 10
background = "secondary"
+++

- Injected via `content-slots/sidebar`
- Supports any Syna fragment
- Ordered by `weight`

# slot-content-before.md
+++
fragment = "header"
slot = "content-slots/before-content"
weight = 10
background = "secondary"

subtitle = "Banner injected via content-slots/before-content"
title_align = "left"
+++

# slot-content-after.md
+++
fragment = "buttons"
slot = "content-slots/after-content"
weight = 10
background = "secondary"

[[buttons]]
  text = "Fragment Documentation"
  url = "#docs"
  color = "primary"
+++
```
</details>
