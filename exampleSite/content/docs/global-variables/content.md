+++
fragment = "content"
title = "Global Variables"
weight = 100

[sidebar]
  sticky = true
+++

There are a few frontmatter variables that can be used for all fragments. The
variables are as follows:

## fragment
*type: string*  
**Required for every fragment**

Specifies what fragment the current file controls. Checkout [Fragment Implementation]({{< ref "../fragments-implementation" >}}) for more info.

## weight
*type: number*  
**Required for every fragment**

This variable is used for ordering fragments in a page. It can be empty but it would cause the fragment to be sorted in an unexpected manner.

## background
Set the background of the fragment.

Background also affects the text color of the fragment's content.
For `white` and `light` backgrounds, dark body text (`text-body`) is used. For palette backgrounds (`primary`, `secondary`, `success`, `info`, `warning`, `danger`, `dark`, `black`), Syna automatically applies the contrast-aware `text-on-<color>` class computed from your theme colors (`--syna-on-<color>`) using YIQ luminance (with optional `on_<color>` overrides).

List of all supported colors can be found in [supported colors]({{< ref "../styling" >}}#supported-colors) section of the docs.

## title
*type: string*

Set title of the fragment

## subtitle
*type: string*

Set subtitle of the fragment

## title_align
*type: string*  
*accepted values: right, left, center*

Change alignment of fragment's header

## padding
*type: string*  
*Experimental* 

Changes the padding of fragment's container

## asset
*type: asset object*

This variable is not a global variable but a variable type that is used in a lot of fragments for foreground media.

Any fragment that uses this variable type would show either an image or an icon.

The type is introduced to make configuring images and icons same between different fragments.

Some fragments automatically resize images to better fit the layout. For the best result use the documented size of each fragment's asset object.
*To disable image resizing use assets stored within `static/` as these are excluded from auto resizing.*
Please make sure to provide the correct size as documented for each fragment's asset object.

### asset.image
*type: string*

Link to an image file. `asset.image` supports the build in [image fallthrough mechanism]({{< ref "../image-fallthrough" >}}).
If `asset.image` is set, `asset.icon` will be ignored.

### asset.icon
*type: string*

Icon class powered by FontAwesome such as `fab fab-github`.

### asset.url
*type: string*

Action/clickable URL of the image or the icon.

### asset.url_ref
*type: string*

Hugo `relref` target page (for example `"docs/guide"` or `"about#section"`) resolved at build time as an alternative to `asset.url`. Fails the build if the target page does not exist.

### asset.target
*type: string*

Optional HTML link `target` attribute when `asset.url` is set (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

### asset.text
*type: string*

If `asset.image` is set, `text` will be used as alternative text (alt-text) of the image.

### asset.self_host
*type: boolean*  
*default: inherits `[params.privacy] self_host_media` (`true`)*

Controls whether an external `https://` / `//` `image` URL is downloaded and self-hosted at Hugo build time via `resources.GetRemote`. Set to `false` to emit the external URL directly (logs a `syna-external-media` build warning).

## background_asset
*type: asset object*

Optional background image configuration supported across container fragments, `hero`, `404`, and `portfolio` subitems (useful alongside foreground `[asset]` media). Supports `image` (with [image fallthrough]({{< ref "../image-fallthrough" >}})), optional `self_host`, optional `parallax` on fragments, and optional `text` alt text on `portfolio` subitems.

## parallax
*type: boolean or number*

Can be set inside `[background_asset]` or at the fragment top level when a background image is configured:
- `true`: fixed-attachment background (`background-attachment: fixed`).
- `0`–`100+`: scroll-speed percentage (`0` keeps the background stationary, `50` scrolls at half speed, `100` scrolls normally, and values `> 100` scroll faster than the page).

## disabled
*type: boolean*

If set to `true`, Syna will not register the fragment. This is useful for drafting fragments.

**NOTE:** `disabled` doesn't register the fragment at all. This means you cannot remove a global fragment in a specific page by a duplicate disabled fragment. In order to hide a global fragment in a page, use [`hide`](#hide).

## hide
*type: boolean*

If set to `true`, Syna will not call the fragment and will hide it. Useful for hiding a global fragment in the page. For more information, please checkout [global fragments]({{< ref "../fragments" >}}#global-fragments).

## disable_js
*type: boolean*

If set to `true` in site `[params]` or in a page's front matter, Syna suppresses all theme, fragment, `config`, and analytics `<script>` tags on the affected pages.
