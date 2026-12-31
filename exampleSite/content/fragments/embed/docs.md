+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

### Variables

#### media
*type: string*

Custom HTML code for your `iframe` or embed objects. Any value overrides `media_source`.

#### media_source
*type: string*

URL to embed inside the fragment's `<iframe>`.

If `media` is set, this value is not used.

#### responsive
*type: boolean*  
*default: true*

Make the embed object or iframe responsive. It can be customized with the help of the `ratio` variable.

#### ratio
*type: string*  
*accepted values: 21by9, 16by9, 4by3, 1by1*  
*default: 4by3*

If `responsive` is set to `false`, this value is ignored.

#### size
*type: number*  
*default: 75*

Percentage value applied to the embed wrapper: adds `w-<size> h-<size>` when `responsive = true`, and `w-<size>` when `responsive = false`.

#### consent
*type: boolean, string, or table*  
*default: auto-detected from URL*

External embeds are auto-gated behind an inline two-click consent facade by default; same-origin and relative embeds load directly without consent. Set `consent = false` to exempt an embed, `consent = "external"` / `"analytics"` to opt in explicitly, or use a `[consent]` table (`enabled`, `category`, `service`, `provider`, `label`) to customize the facade label and ID. See [Privacy & GDPR]({{< ref "../../docs/privacy" >}}).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
