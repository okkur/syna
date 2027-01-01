+++
fragment = "content"
weight = 100

title = "ToC"
background = "light"
+++

Generate an automatic table of contents from any content fragment's headings, standalone or inside a content or list slot.

<!--more-->

When placed inside a slot (such as `content/sidebar`), `toc` automatically renders the host content fragment's headings whenever more than one heading link is present. To use it standalone or override slot context, point `content` at a fragment relative to the current page:

```toml
content = "content.md"
```

Or relative to the `content/` directory:

```toml
content = "fragments/hero/index.md"
```
