+++
fragment = "content"
weight = 100

title = "Table"
background = "light"
+++

Deprecated: render frontmatter-defined responsive tables with icons and buttons; use Markdown tables in Content or Item instead.

<!--more-->

<div class="alert alert-warning" role="alert">
{{% md %}}
**Deprecated:** The `table` fragment is deprecated and will be removed in a future release. Please use standard Markdown tables inside [`content`]({{< ref "./content" >}}) or [`item`]({{< ref "./item" >}}) fragments instead.
{{% /md %}}
</div>

The legacy `table` fragment renders responsive frontmatter-defined rows and columns supporting text, icons, buttons, links, cell alignment, and mobile-hidden columns.
