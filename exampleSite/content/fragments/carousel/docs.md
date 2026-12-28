+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `carousel` fragment displays a slideshow of subitems (`carousel/*.md`). Visitors can navigate slides via previous/next controls, indicator dots, keyboard `ArrowLeft`/`ArrowRight` keys, or touch/pointer swipe gestures. Slides with an `[asset]` image render a high-contrast dark caption overlay, while text-only slides adapt to the fragment's `background` color. `carousel` can also be placed inside a slot (`in_slot`).

### Variables

#### interval
*type: number or boolean*  
*default: `5000`*

Autoplay interval in milliseconds. Set to `0` or `false` to disable automatic slide advancement. Autoplay automatically pauses on hover, focus, hidden tabs, or `prefers-reduced-motion: reduce`.

#### controls
*type: boolean*  
*default: `true` (when more than 1 slide)*

Show previous and next navigation controls.

#### indicators
*type: boolean*  
*default: `true` (when more than 1 slide)*

Show slide indicator dots.

#### fade
*type: boolean*  
*default: `false`*

Use a crossfade transition instead of horizontal sliding.

#### minHeight
*type: string*  
*default: `"360px"`*

Minimum height of each slide.

#### full_width
*type: boolean*  
*default: `false`*

Span the full viewport width when not inside a slot.

### Subitem Variables

Each slide file (`carousel/slide-*.md`) supports `weight`, `title`, `subtitle`, Markdown body content, `align` (`left`, `center`, `right`), `[asset]` (`image`, `text`), `button_text` / `button_url` / `button_url_ref` / `button_color` / `target`, and `[[buttons]]` arrays.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
