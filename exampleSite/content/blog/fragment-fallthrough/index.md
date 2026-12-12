+++
fragment = "content"
weight = 100

title = "Global and Section Fragment Fallthrough"
title_align = "left"

display_date = true
date = "2026-02-15"
categories = ["Guides", "Configuration"]
tags = ["guides", "fragments"]

[sidebar]
  title = "Recent posts"
  align = "right"

[asset]
  image = "banner.svg"
+++

Shared fragments such as navigation bars, footers, and sidebars only need to be defined once in `_global/` directories and automatically cascade to child pages.

<!--more-->

### Root and Section `_global` Directories

Syna walks from the current page up through every parent section's `_global/` directory. Fragments closer to the page override identically named fragments higher up in the tree, allowing a blog or docs section to customize its sidebar or header without affecting the rest of the site.

### Disabling or Overriding Per Page

To suppress a global fragment on a single page, add a fragment file with the same name and set `disabled = true` (or `hide = true`). You can also override individual slots such as `index/sidebar` at the section level.
