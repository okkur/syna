+++
fragment = "content"
weight = 100

title = "Composing Modular Pages with Fragments"
title_align = "left"

display_date = true
date = "2026-03-01"
categories = ["Architecture", "Fragments"]
tags = ["architecture", "fragments"]

summary = """
Build flexible Hugo pages by combining reusable **fragment** partials such as
headers, content blocks, feature grids, and call-to-action sections.
"""

[sidebar]
  title = "Recent posts"
  align = "right"

[asset]
  image = "banner.svg"
+++

Every page in Syna is assembled from independent fragments stored alongside the page's `index.md` (or inside `_index/` for section pages). Instead of maintaining monolithic templates for each route, you declare the fragments you need and order them with `weight`.

### Separating Structure from Content

Each fragment file declares `fragment = "<name>"` in its frontmatter along with layout options such as `background`, `title_align`, and fragment-specific parameters. Markdown body content is rendered cleanly inside the fragment's container.

### Reusing Page Bundles

Because each page or section is a Hugo page bundle, images and subitems live right next to the fragment configuration. Moving a section or duplicating a page layout requires copying a single folder without hunting across `static/` directories.
