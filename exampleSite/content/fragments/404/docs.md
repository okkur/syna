+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

404 fragment looks a lot like the `hero` fragment, with a default call to action button to return to the homepage and a description in addition to subtitle and title.

Syna renders a default `404` fragment (`weight = 100`) automatically when none is declared. To customize (or `disabled = true` disable) the fragment, place a `404` fragment in `/content/_global/`.

### Variables

#### redirect_text
*type: string*  
*default: i18n "404.direction"*

Description of the page.

#### button_text
*type: string*  
*default: i18n "404.button"*

Title of the call to action button.

#### redirect_url
*type: string*  
*default: "/"*

URL for the call to action button.

#### redirect_url_ref
*type: string*

Hugo `relref` target page resolved at build time as an alternative to `redirect_url`.

#### button_target
*type: string*

Optional HTML link `target` attribute for `redirect_url` (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*

The asset will be displayed on top of the fragment, before title and subtitle.

Asset in this fragment only support images that are supported in `img` tag (`.png`, `.jpg`, `.gif`, `.svg`, etc.).

#### background_asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#background_asset)*

Optional background image behind the 404 jumbotron content (supports optional `parallax` scroll speed).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
