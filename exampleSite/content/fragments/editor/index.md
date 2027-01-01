+++
fragment = "content"
weight = 100

title = "Editor"
background = "light"
+++

Render an interactive JSON Schema-driven form editor powered by React from local schema and UI definition files.

<!--more-->

The `editor` fragment builds on Syna's [`react-portal`]({{< ref "./react-portal" >}}) integration: place `schema.json` and `ui.json` files inside the fragment directory to render a structured client-side form without writing custom React glue code. React and editor bundles are loaded only on pages that use this fragment.
