+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

### Extra Files

Hero fragment supports extra files to configure how it appears. Therefore you need
to create a directory for the hero fragment and name your fragment `index.md` inside that directory.

Extra files can be provided for background, logo and particles effect configuration.

#### [hero]/config.json

If `particles` variable is set to `true`, a default configuration for [tsParticles](https://particles.js.org) (`@tsparticles/slim` v3)
will be used. You can customize this configuration by providing a `config.json` file
inside the hero fragment's directory.

By default, Syna enables CPU and battery optimizations (`pauseOnOutsideViewport: true`, `pauseOnBlur: true`,
`fpsLimit: 60`, area-proportional density scaling, and static single-frame rendering when `prefers-reduced-motion: reduce` is active),
which can be overridden per hero in `config.json`.

**Backwards Compatibility (`particles.js` → `tsParticles`):** Upgrading is non-breaking. Existing `particles.js` v2 `config.json` files (using legacy keys such as `line_linked`, `value_area`, `onhover`, `onclick`, `particles_nb`, `out_mode`, `retina_detect`, or `anim`) continue to work unchanged, automatically gain the CPU/battery optimizations above, and can be migrated incrementally to modern tsParticles v3 options at your own pace. Legacy `window.particlesJS`, `window.pJSDom`, and `.particles-js-canvas-el` hooks are also preserved.

Modern `config.json` capabilities include:
- `responsive` breakpoints (e.g. lower `fpsLimit` or particle `number.value` on mobile widths)
- Hover `parallax` (`interactivity.events.onHover.parallax`)
- Shapes: `circle`, `square` / `edge`, `triangle`, `polygon`, `star`, `line`, `image`, and `emoji`
- Interaction modes: `grab`, `bubble`, `repulse`, `push`, `remove`, `connect`, `attract`, `bounce`, and `slow`
- Visual effects: `rotate`, `life`, `themes`, and color/opacity/size animations

### Variables

#### title_page
*type: boolean*  
*default: false*

If set to `true` and `asset` is not set, title will be the same as page title.

#### particles
*type: boolean*  
*default: false*

If set to `true`, tsParticles (`@tsparticles/slim`) is loaded on the page and rendered in the Hero fragment.

#### parallax
*type: boolean or number*  
*default: `false`*

If set to `true` alongside `background_asset`, fixes the background image to the viewport (`background-attachment: fixed`) to create a parallax scrolling effect. You can also pass a numeric scroll-speed percentage (`0`–`100+`) as `parallax` or `[background_asset] parallax`—see [Global Variables (`parallax`)]({{< ref "../../docs/global-variables" >}}#parallax).

**Note:** Because fixed backgrounds scale to cover the full browser viewport rather than just the hero banner, images with a standard landscape aspect ratio (such as `16:9` or `3:2`) and visual detail distributed vertically work best. Very wide panoramic banners may appear zoomed in or cropped.

#### minHeight
*type: string*  
*accepted values: css size values*  
*default: initial*

Sets minimum height of hero fragment.

#### background_asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#background_asset)*

Background image of the Hero fragment (supports optional `parallax`). Legacy `[header]` remains supported as a deprecated alias and emits a build warning (`syna-hero-legacy-header`); when both are set, `[background_asset]` takes precedence.

**Tip:** To keep hero titles and buttons readable over busy photography, use a **duotone image** or **tinted overlay** matched to your fragment's `background` (`light` vs. `dark`). See [Header & Background Image Readability]({{< ref "../../docs/styling" >}}#header--background-image-readability) for recommendations.

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*

The asset is displayed on the Hero fragment instead of the `title` and can be used to display a logo. 

**Note:** If set, title will not be shown and subtitle will be displayed in a bigger size.

#### buttons
*type: array of objects*

Call to action buttons displayed after title or asset and subtitle. 

Visit [Buttons fragment page (documentation section)]({{< ref "../buttons" >}}#docs) for documentation on which variables to use.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
