+++
fragment = "content"
weight = 300
background = "light"

title = "Documentation"

[sidebar]
  sticky = true
+++

### Metrics Source

You can define KPI metrics in two ways:

1. **Inline `[[metrics]]`** in the `stats` fragment frontmatter (ideal for compact KPI strips).
2. **Subdirectory subitems** (one `.md` file per KPI in a directory matching the fragment name, sorted by `weight`, where the Markdown body is used as the description).

### Fragment Variables

#### columns
*type: integer (`1`–`4`)*  
*default: `4`*

Maximum number of columns on desktop viewports (`>= 992px`). Automatically shrinks to match the metric count when fewer metrics are provided. Renders as 2 columns on tablet (`576px`–`991px`) and 1 column on mobile (`< 576px`).

#### style
*type: string (`"card"` | `"flat"`)*  
*default: `"card"`*

`"card"` renders equal-height bordered KPI cards. `"flat"` renders a borderless strip with subtle vertical dividers on desktop.

#### align
*type: string (`"left"` | `"center"`)*  
*default: `"left"`*

Controls horizontal alignment of KPI content inside each column.

#### tile_background
*type: string (`"white"` | `"light"` | `"secondary"` | `"dark"` | `"primary"`)*  
*default: automatic based on section `background`*

Overrides the card surface color when `style = "card"`.

### Metric Variables (inline `[[metrics]]` or subitem frontmatter)

#### value
*type: string or number*  
Headline figure rendered with tabular numerals (`font-variant-numeric: tabular-nums`).

#### prefix / suffix
*type: string*  
Optional leading or trailing unit/symbol (e.g. `"$"`, `"%"`, `"+"`, `"ms"`).

#### label (or `title`)
*type: string*  
Metric label displayed in the card header. Supports inline Markdown.

#### trend
*type: string*  
Optional delta badge text (e.g. `"+18%"`, `"-12ms"`).

#### trend_direction
*type: string (`"up"` | `"down"` | `"neutral"`)*  
*default: `"neutral"`*  
Controls the arrow icon and localized screen-reader announcement.

#### trend_sentiment
*type: string (`"positive"` | `"negative"` | `"neutral"`)*  
*default: derived from `trend_direction` (`up → positive`, `down → negative`)*  
Overrides the trend badge color semantics (e.g. set `trend_direction = "down"` with `trend_sentiment = "positive"` for latency or error-rate reductions).

#### icon (or `asset.icon`)
*type: string*  
Optional FontAwesome icon class shown in the metric header.

#### description (or subitem body)
*type: string (Markdown)*  
Optional footnote or comparison timeframe.

#### url / url_ref / target
*type: string*  
Optional link destination (supports Hugo `relref` via `url_ref`, page anchors like `#docs`, and `target = "_blank"` with automatic `rel="noopener noreferrer"`).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
