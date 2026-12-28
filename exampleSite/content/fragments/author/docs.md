+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `author` fragment renders a slim horizontal profile card and works both as a standalone fragment and inside `content` slots (`slot = "content/after-content"`, `slot = "content/before-content"`, or `slot = "content/sidebar"`).

### Variables

#### name
*type: string*

Display name of the author (falls back to `title`).

#### position
*type: string*

Role or subtitle displayed beneath the author's name (falls back to `subtitle`).

#### Content
*type: string (Markdown body)*

Short author biography rendered below the name and role.

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*  
*size: 160x160*

Optional circular avatar image supporting [image fallthrough]({{< ref "../../docs/image-fallthrough" >}}).

#### icons
*type: array of [asset object]({{< ref "../../docs/global-variables" >}}#asset)s*

Social or profile links (`icon`, `url` or `url_ref`, optional `text` for accessible label/tooltip, and optional `target`).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
