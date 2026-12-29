+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

No variable is needed for this fragment, except for global variables.

Pages containing at least one enabled, visible display fragment (`content`, `hero`, `header`, `item`, `items`, `faq`, `member`, `author`, `stats`, `portfolio`, `pricing`, `carousel`, `buttons`, `contact`, `table`) with non-empty text or subitem text are included in `index.json`. Disabled, hidden, slotted, and chrome/utility fragments (`nav`, `footer`, `copyright`, `cookie`, `config`, `404`, `search`, `toc`, `section_nav`, `list`, `embed`, `events_github`, `repositories_github`, `graph`, `editor`, `react-portal`, `stripe`, `bitcoin-lightning`) are excluded.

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
