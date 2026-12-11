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

If `particles` variable is set to true, a default configuration for the `particles-js` library
will be used. You can customize this configuration by providing a `config.json` file
inside the hero fragment's directory.

### Variables

#### title_page
*type: boolean*  
*default: false*

If set to `true` and `asset` is not set, title will be the same as page title.

#### particles
*type: boolean*  
*default: false*

If set to `true`, Particles.js would be added to the page and displayed in the Hero fragment. 

#### parallax
*type: boolean or number*  
*default: `false`*

If set to `true` alongside `header`, fixes the background image to the viewport (`background-attachment: fixed`) to create a parallax scrolling effect. You can also pass a numeric scroll-speed percentage (`0`–`100+`) as `parallax` or `[header] parallax`—see [Global Variables (`parallax`)]({{< ref "global-variables" >}}#parallax).

**Note:** Because fixed backgrounds scale to cover the full browser viewport rather than just the hero banner, images with a standard landscape aspect ratio (such as `16:9` or `3:2`) and visual detail distributed vertically work best. Very wide panoramic banners may appear zoomed in or cropped.

#### minHeight
*type: string*  
*accepted values: css size values*  
*default: initial*

Sets minimum height of hero fragment.

#### header
*type: [asset object]({{< ref "global-variables" >}}#asset)*

Background image of the Hero fragment.

**Tip:** To keep hero titles and buttons readable over busy photography, use a **duotone image** or **tinted overlay** matched to your fragment's `background` (`light` vs. `dark`). See [Header & Background Image Readability]({{< ref "styling" >}}#header--background-image-readability) for recommendations.

#### asset
*type: [asset object]({{< ref "global-variables" >}}#asset)*

The asset is displayed on the Hero fragment instead of the `title` and can be used to display a logo. 

**Note:** If set, title will not be shown and subtitle will be displayed in a bigger size.

#### buttons
*type: array of objects*

Call to action buttons displayed after title or asset and subtitle. 

Visit [Buttons fragment page (documentation section)]({{< ref "buttons" >}}#docs) for documentation on which variables to use.

[Global variables]({{< ref "global-variables" >}}) are documented as well and have been omitted from this page.
