+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

### Variables

#### config
*type: array of objects*

##### config.type
*type: string*  
*accepted values: meta, css, js, icon*

Type of the configuration.

##### config.block
*type: boolean*  
*default: false*

This value determines whether `css` or `js` configuration is added to the `<head>` tag or at the end of the `<body>` tag of the document. For `html` entries, it defaults to `false` (end of `<body>`). For `css` and `js` `resource` entries, resources default to `<head>` unless `block = false` is explicitly set (`.jsx` assets always load deferred in `<body>`). `meta` and `icon` entries always render in `<head>` only. If a url or code is added to the `<head>` or before any part of the HTML, it would block the render and runtime of the rest of the document.

##### config.resource
*type: string*

Path to the resource or external URL. Local paths resolve in fallthrough order: page bundle resource first, then global `assets/` resource (processed with `resources.Minify` + `resources.Fingerprint` in production for `css`, or built with `js.Build` for `js`/`.jsx`), and finally `static/` (`relURL`).

If `config.type` is set to any of `css`, `js` or `icon`, either `config.resource` or `config.html` should be provided.

##### config.html
*type: string*

HTML code injected directly to the page.

If `config.type` is set to any of `css`, `js` or `icon`, either `config.resource` or `config.html` should be provided.

##### config.consent
*type: boolean, string, or table*  
*default: auto-gated for external `js`/`css` resources*

Local and same-origin resources load ungated by default. External `js` and `css` entries auto-gate under `analytics` for recognized analytics hosts and `external` otherwise. Set `consent = false` to exempt an entry (for example, an external CMP loader script), `consent = "analytics"` / `"external"` to classify explicitly, or pass a map `{ enabled, category, service, provider, label }`. See [Privacy & GDPR]({{< ref "../../docs/privacy" >}}).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
