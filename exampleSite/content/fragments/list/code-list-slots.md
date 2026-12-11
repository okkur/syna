+++
fragment = "content"
weight = 141
+++

<details><summary>Code</summary>

```
# list-slots.md
+++
fragment = "list"
weight = 140

title = "List fragment with item slots"
subtitle = "Inject fragments before and after listed items"

background = "secondary"
section = "blog"
count = 1
images = false
display_date = true
+++

# slot-list-before.md
+++
fragment = "header"
slot = "list-slots/before-item"
weight = 10
background = "secondary"

subtitle = "Featured post (injected via list-slots/before-item)"
title_align = "left"
+++

# slot-list-after.md
+++
fragment = "buttons"
slot = "list-slots/after-item"
weight = 10
background = "secondary"

[[buttons]]
  text = "View All Posts"
  url = "/blog"
  color = "primary"
+++
```
</details>
