+++
fragment = "content"
weight = 100

title = "Supported Colors"

[sidebar]
  sticky = true
+++

## Supported Colors

Fragments and various elements can be customized further using Bootstrap color classes.
These colors are customized within `config.toml` to fit the Syna theme.

| class     | colors  |
| --------- | ------- |
| primary   | #00838F |
| secondary | #5a626a |
| success   | #008f54 |
| info      | #00c9dc |
| warning   | #fdf314 |
| danger    | #dc1200 |
| light     | #f8f9fa |
| dark      | #343a40 |

In order to change the primary color, you can update the primary color within your `config.toml` file:

```toml
[params]
  [params.colors]
      primary = "#00838F"
```

Please note that `colors` is under `params` section of your configuration.

These colors are mainly used for backgrounds and button colors.  
By changing the colors, all fragment colors and backgrounds will be changed to the new colors. Links, inline code and other elements will also be changed.  
These colors can also be overwritten for more details see our [style documentation]({{< ref "../development" >}}#styles).

**Important:** Syna automatically computes WCAG 2.1 contrast foreground tokens (`--syna-on-primary`, `--syna-on-secondary`, etc.) for buttons and contextual elements from `[params.colors]`, and you can override any of them explicitly with `on_<name>` (such as `on_primary = "#ffffff"`). When customizing `primary` or other background colors, keep enough contrast between `background` and text colors (`text-body` / `text-white`).

## Header & Background Image Readability

Hero, 404, and generic fragment background images (`[background_asset]` with optional `parallax` scroll speed) sit behind titles, subtitles, and action buttons. High-detail or uneven photos can make text hard to read, especially across different screen sizes where `background-size: cover` crops the image.

- **Choose clean photography:** Start with high-resolution images that have consistent, low-clutter areas behind the text (for example from [Unsplash](https://unsplash.com)).
- **Use duotone images:** Converting a photo to a two-tone palette (for example using [Duotone by ShapeFactory](https://duotone.shapefactory.co)) keeps visual texture while flattening harsh highlights and shadows. Pair light duotone images with `background = "light"` (dark text) and dark duotone images with `background = "dark"` (light text).
- **Apply a color overlay:** Darkening or lightening the image with a semi-transparent overlay ensures predictable contrast regardless of the underlying photo. You can bake the overlay into the image file or add one in `assets/styles/custom.css`.

## CSS Minification & Post-Processing

Syna uses Hugo's built-in CSS minifier (`resources.Minify`) in production, bundles core styles (including `modal.css` for site-wide `window.syna.showModal(...)` support) in `style.css`, and loads fragment-specific stylesheets (`faq`, `form`, `portfolio`, `pricing`, `stripe`, `search`, `toc`, `consent`, `codehosting`, `carousel`, `bitcoin-lightning`, `stats`) conditionally only on pages that use those fragments.

Built-in `postcss` (`css.PostCSS` / `resources.PostProcess`) integration was removed as a simplification. If you still need custom CSS post-processing (such as PurgeCSS or RTLCSS), you can run PostCSS manually against the built output or override `layouts/partials/head.html` in your site.

## Syntax Highlighting

Hugo's built-in default Chroma theme (`monokai`) uses inline styles whose comment color (`#75715e` on `#272822`) has a contrast ratio of `3.03:1`, which fails WCAG AA (`4.5:1`). Because inline styles cannot be overridden cleanly from theme CSS, Syna automatically upgrades fenced code blocks to `github-dark` (comment contrast `6.15:1`) whenever `[markup.highlight]` is left at Hugo's default inline `monokai` setting.

To also apply `github-dark` to `{{</* highlight */>}}` shortcodes, add it explicitly to your site's `config.toml`:

```toml
[markup.highlight]
  style = "github-dark"
```

Alternatively, emit CSS classes instead of inline styles and supply your own accessible Chroma stylesheet in `assets/styles/custom.css`:

```toml
[markup.highlight]
  noClasses = false
```
