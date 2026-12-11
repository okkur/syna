+++
fragment = "custom-callout"
weight = 110
background = "secondary"

title = "Live Custom Fragment Example"
subtitle = "Rendered from layouts/partials/fragments/custom-callout.html"
icon = "fas fa-puzzle-piece"
+++

This section is rendered by `exampleSite/layouts/partials/fragments/custom-callout.html` using Syna's `helpers/container.html`, `helpers/section-header.html`, and `helpers/text-color.html` partials. Any site can add custom fragments in the same directory and invoke them with `fragment = "<name>"`.
