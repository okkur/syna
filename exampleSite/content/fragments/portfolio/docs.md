+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

This fragment needs a fragment controller file and subitems. You need to create a directory for this fragment and put `index.md` with `fragment = "portfolio"` and subitems next to that file.

### Variables

`index.md` supports [global variables]({{< ref "../../docs/global-variables" >}}) as well as `height`, `image_fit`, and `modal` defaults for its items. Following variables are for subitems.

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

Hugo `relref` target page resolved at build time as an alternative to `item_url`. `url_ref` is also supported as a fallback alias (`item_url_ref` takes precedence over `url_ref`).

**NOTE:** This variable may be deprecated in the future and be renamed to `url`.

#### item_target
*type: string*

Optional HTML link `target` attribute when `item_url`, `item_url_ref`, or `url_ref` is set (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added. `target` is also supported as a fallback alias (`item_target` takes precedence over `target`).

#### background_asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#background_asset)*  
*size: 500x380*

The background image that is shown on the portfolio item. `background_asset.text` sets optional alt text (falling back to `title` and propagated to the detail modal). Legacy `[background]` remains supported as a deprecated alias and emits a build warning (`syna-portfolio-legacy-background`); when both are set, `[background_asset]` takes precedence.

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*  
*size: 500x380*

Foreground media shown on the portfolio item:

- `asset.image`: Foreground image resized to `500x380`.
- `asset.icon`: Font Awesome icon class rendered when `asset.image` is not set.
- `asset.text`: Alt text for `asset.image`, or accessible `title`/screen-reader label for `asset.icon` (falling back to `title` and propagated to the detail modal).

#### labels
*type: array of objects (`[[labels]]`)*

Optional badges displayed on the portfolio card and inside the detail modal. On contained foreground image cards (default `image_fit = "contain"`), icon-only cards, and background cards that also display a foreground image or icon, `.badge-container` is placed in layout flow above the foreground asset so wrapped badges do not overlap it. On `image_fit = "cover"` and background-only cards, badges overlay the image directly.

- `labels.title` (*type: string*): Badge label text.
- `labels.icon` (*type: string*): Optional Font Awesome icon class rendered alongside `labels.title`.

#### image_fit
*type: string*  
*accepted values: contain, cover*  
*default: contain*

Controls how foreground `[asset]` images are fitted inside the portfolio card when no `[background_asset]` image is set, and inside the detail modal. Defaults to `"contain"` so logos, wordmarks, and graphics scale down without cropping or upscaling (keeping `.badge-container` in layout flow above the asset on cards when labels are present, and centering foreground-only images inside the modal with padding). Set to `"cover"` on `index.md` or an individual subitem to opt into full-bleed `object-fit: cover` cropping for foreground photos with overlaid badges on cards and edge-to-edge rendering in the modal.

#### modal
*type: boolean*  
*default: true*

Controls whether unlinked portfolio items (without `item_url` / `item_url_ref` / `url_ref`) open a detail modal on click/keyboard activation. Set `modal = false` on `index.md` or an individual subitem to render static cards without modal interaction or hover overlays; when no item on the page uses a modal, neither `syna-portfolio.js` nor `styles/syna/modal.css` is loaded.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
