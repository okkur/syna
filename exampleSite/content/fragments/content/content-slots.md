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
