+++
fragment = "content"
weight = 100

title = "React Portal"
background = "light"
+++

Mount custom React components inside any Syna page through a lightweight portal container loaded on demand.

<!--more-->

The `react-portal` fragment enables Syna's bundled React runtime only on pages that use it and creates a `[data-portal]` container for any component registered in `window.synaPortals`. Pair it with a [`config`]({{< ref "./config" >}}) fragment to load your component script (including Hugo-built `.jsx` assets).
