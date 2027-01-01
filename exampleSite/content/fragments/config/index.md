+++
fragment = "content"
weight = 100

title = "Config"
background = "light"
+++

Inject custom meta tags, icons, stylesheets, and scripts into a page, section, or entire site without rendering visible content.

<!--more-->

Unlike most fragments, `config` renders no visible section (so it does not require a `weight`). Supported entry types are `meta`, `icon`, `css`, and `js`, accepting either a `resource` (page-bundle file, `assets/` path, `static/` path, or URL) or inline `html` (`meta` accepts `html` only).

`meta` and `icon` entries always inject into `<head>`. For `css` and `js`, `resource` entries default to `<head>` (`block = true`), while inline `html` entries default to before `</body>` (`block = false`). External `css` and `js` resources are automatically gated under Syna's GDPR consent system unless `consent = false` is set.

This example loads a local page-bundle stylesheet (`custom-theme.css`) overriding the primary color token (`--syna-primary`) and injects an inline `<script>` setting a custom red SVG cursor. You can apply `config` per page, per section, or site-wide through [`_global`]({{< ref "../docs/fragments" >}}#global-fragments) directories.
