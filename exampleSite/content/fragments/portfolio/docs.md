+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

This fragment needs a fragment controller file and subitems. You need to create a directory for this fragment and put `index.md` with `fragment = "portfolio"` and subitems next to that file.

### Variables

`index.md` supports [global variables]({{< ref "global-variables" >}}) as well as `height`, `image_fit`, and `modal` defaults for its items. Following variables are for subitems.

#### title
*type: string*

Title of the portfolio item. Will appear in the modal (after clicking the item) as well.

#### subtitle
*type: string*

Subtitle of the portfolio item. Will appear in the modal (after clicking the item) as well.

#### item_url
*type: string*

URL of the portfolio item. If set, then clicking the portfolio item would open the URL and modal will not be opened.

#### item_url_ref
*type: string*

Hugo `relref` target page resolved at build time as an alternative to `item_url`.

**NOTE:** This variable may be deprecated in the future and be renamed to `url`.

#### item_target
*type: string*

Optional HTML link `target` attribute when `item_url` is set (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

#### background
*type: [asset object]({{< ref "global-variables" >}}#asset)*  
*size: 500x380*

The background image that is shown on the portfolio item.

#### asset
*type: [asset object]({{< ref "global-variables" >}}#asset)*  
*size: 500x380*

The image that is shown on the portfolio item.

#### image_fit
*type: string*  
*accepted values: contain, cover*  
*default: contain*

Controls how foreground `[asset]` images are fitted inside the portfolio card when no `[background]` image is set. Defaults to `"contain"` so logos, wordmarks, and graphics scale down without cropping or upscaling. Set to `"cover"` on `index.md` or an individual subitem to opt into full-bleed `object-fit: cover` cropping for foreground photos.

#### modal
*type: boolean*  
*default: true*

Controls whether unlinked portfolio items (without `item_url` / `item_url_ref`) open a detail modal on click/keyboard activation. Set `modal = false` on `index.md` or an individual subitem to render static cards without modal interaction, hover overlays, or loading `syna-portfolio.js`.

[Global variables]({{< ref "global-variables" >}}) are documented as well and have been omitted from this page.
