+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

No variable is needed for this fragment, except for global variables.

Only pages that contain at least one enabled, visible `content` fragment with non-empty body text are included in `index.json`.

For dedicated search pages (such as `content/search/index.md`), you can optionally add Hugo's `[build]` front matter to keep `/search/` out of `sitemap.xml` and section `list` fragments:

```toml
[build]
  list = "never"
```

### Variables

#### min_match_char_length
*type: integer*  
*default: 2*

Minimum character length required for a search match (controls short queries such as `go`, `dns`, `api`, `toc`, or `faq`). Can also be set site-wide in `hugo.toml` under `[params.search]`:

```toml
[params.search]
  min_match_char_length = 3
```

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
