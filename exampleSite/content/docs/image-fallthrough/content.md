+++
fragment = "content"
weight = 100

title = "Image Resource Fallthrough"

[sidebar]
  sticky = true
+++

Some fragments may display images, if configured in their content files.
The configuration accepts a filename and will search for the actual image using a fallthrough mechanism. See the [live showcase](#fallthrough-showcase) below to compare every local tier and see automatic resizing in action.

## Lookup Order

The lookup order is shown below:

1. Fragment subdirectory (`content/[page]/[fragment]/<image>`) — Hugo resource (resizable).
2. Page directory (`content/[page]/<image>`) — Hugo resource (resizable).
3. Multilingual default-language fragment/page bundle fallback — Hugo resource (resizable).
4. Inherited `_global` fragment directories — Hugo resource (resizable).
5. Global `assets/images/<image>` — Hugo resource (resizable and processable).
6. Global `static/images/<image>` — unresized fallback (`relURL` / `absURL`).

So the fragment resolves in the order `fragment > page > default-language > _global > assets/images > static/images`. If you want a site-wide image to be resized automatically (for example in `portfolio`, `member`, `author`, or `items`), place it in `assets/images/`; use `static/images/` when you want to skip resizing.

![Syna image resource fallthrough lookup order and external URL self-hosting flow](./fallthrough-diagram.svg)

## External Image URLs & Build-Time Self-Hosting

When an `[asset]`, `[background_asset]`, or `[consent.preview]` specifies an external `https://` or `//` URL, Syna **self-hosts it at Hugo build time** by default (`[params.privacy] self_host_media = true`) via `resources.GetRemote` so visitors' browsers make zero third-party image requests.

- If the build-time fetch fails (for example, offline build or blocked by `[security.http]`), Syna logs a `syna-external-media-fetch` warning and **omits** the image rather than leaking an unconsented external request.
- Set `self_host = false` on an individual asset (or `[params.privacy] self_host_media = false` site-wide) to allow direct external loading. This logs a `syna-external-media` warning (silenceable via `ignoreLogs = ['syna-external-media']` in `hugo.toml`).
- `data:` URIs, root-relative paths (`/images/...`), and same-origin URLs are always served directly with no fetch and no warning.
- Inside `[consent.preview]` on `embed`, external image URLs are never passed through to the browser even when `self_host = false`.

## Custom Favicons

Syna supports custom favicons in `config.toml` allowing for ICO, PNG or SVG image formats. In order to use one of the custom favicon formats, you can specify the image file name in `config.toml` and save the image file in the `static/` directory.

Syna no longer ships default fallback `favicon.*` files in the theme's `static/` directory. Provide your own favicon files in your site's `static/` directory (matching `[params.custom]`), and run a clean Hugo build (`hugo --cleanDestinationDir` or `rm -rf public`) when upgrading from older releases so stale theme-copied favicons are removed.
