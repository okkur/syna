+++
fragment = "content"
weight = 100

title = "Graph"
background = "light"
+++

Visualize datasets in responsive, theme-aware charts and graphs configured via JSON and powered by Chart.js.

<!--more-->

Place a [Chart.js](https://www.chartjs.org/) `config.json` file inside the fragment directory and optionally customize `width` and `height`. Charts automatically adapt tick and gridline contrast to light or dark fragment backgrounds, respect `prefers-reduced-motion`, and pair cleanly with the [`stats`]({{< ref "./stats" >}}) fragment on dashboards.
