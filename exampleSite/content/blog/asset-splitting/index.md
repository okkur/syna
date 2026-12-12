+++
fragment = "content"
weight = 100

title = "Zero-Bloat Per-Fragment Asset Loading"
title_align = "left"

display_date = true
date = "2026-02-01"
categories = ["Performance", "Assets"]
tags = ["performance", "assets"]

[sidebar]
  title = "Recent posts"
  align = "right"

[asset]
  image = "banner.svg"
+++

Pages only load the JavaScript bundles required by the fragments they actually render, keeping landing pages and documentation fast by default.

<!--more-->

### On-Demand Script Registration

Each fragment partial registers its own script via `.page_scratch.Add "js"` only when that fragment is rendered on the current page. If a page has no `graph`, `stripe`, or `editor` fragment, none of those bundles are included in the page's `<script>` tags.

### Clean Production Output

Hugo's built-in asset pipeline bundles, minifies, and fingerprints each fragment script automatically without requiring Node.js or external CSS post-processors.
