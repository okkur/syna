+++
fragment = "content"
weight = 100

title = "Deployment"

[sidebar]
  sticky = true
+++

In order to deploy your website using Syna follow the [Hugo documentation](https://gohugo.io/hosting-and-deployment/) which describes the process of deploying on various hosts or host agnostic approaches.

## Build Requirements

Syna processes its styles using Hugo's built-in Go asset pipeline (`resources.ExecuteAsTemplate`, `resources.Concat`, `resources.Minify`, `resources.Fingerprint`) with plain CSS and CSS Custom Properties. Standard **Hugo** `>= 0.158.0` is the only build requirement — no Dart Sass or Node.js installation is needed on Netlify or CI.

## Environment Variables

### HUGO_DEMO_MODE / DEMO_MODE
*type: boolean*  
*default: false*

If set to `true`, all Syna related build time error messages will be muted. Setting `HUGO_DEMO_MODE=true` is recommended on Hugo `>= 0.91` because `HUGO_*` environment variables are allowed by Hugo's default `getenv` security policy; `DEMO_MODE=true` also remains supported when allowlisted under `[security.funcs] getenv`.

## Configurations

### .Site.Params.debug
*type: boolean*  
*default: false*

If set to true, Syna related error messages will appear on the page.

### .Site.Params.analytics.matomo.filename
*type: string*  
*default: `"matomo"` (`"piwik"` for legacy `[params.analytics.piwik]`)*

Sets the base filename used for Matomo's tracker (`<filename>.php`) and script (`<filename>.js`) endpoints. `[params.analytics.matomo]` defaults to `"matomo"`, while legacy `[params.analytics.piwik]` configuration (used as a fallback when `[params.analytics.matomo]` is not configured) defaults to `"piwik"`. Optional `tracker_filename` / `script_filename` overrides can be set if the PHP and JS endpoints use different names.

### .Site.Params.analytics.matomo.disable_cookies
*type: boolean*  
*default: true*

Disables Matomo/Piwik tracking cookies (`_paq.push(['disableCookies']);`) before pageview tracking so sites can run cookieless analytics without requiring a cookie banner (§ 25(1) TDDDG / GDPR). When enabled, `setCookieDomain` is omitted while `setDomains` is still emitted for outlink tracking when `domain` is configured. Set to `false` to allow Matomo analytics cookies.

### .Site.Params.analytics.matomo.dnt
*type: boolean*  
*default: true*  
*alias: `do_not_track`*

Enables client-side Do Not Track detection (`_paq.push(['setDoNotTrack', true]);`) before pageview tracking. Set to `false` to disable client-side DNT enforcement.

### .Site.Params.analytics.matomo.require_consent
*type: string or boolean*  
*default: `"auto"`*

Controls whether Matomo/Piwik tracking is gated behind consent. In `"auto"` mode, cookieless Matomo (`disable_cookies = true`) loads immediately without a banner (Tier 0), while cookie-based Matomo (`disable_cookies = false`) is gated as a global `analytics` service (Tier 2) and omits its `<noscript>` tracking pixel until consent is granted. Set to `true` or `false` to override explicitly. See [Privacy & GDPR]({{< ref "../privacy" >}}).

### disableKinds
*type: array of strings*

Controls which Hugo page kinds are skipped during build. On Hugo (`0.173+`), `"taxonomy"` only disables taxonomy list pages (`/categories/`, `/tags/`), while `"term"` disables individual term pages (`/categories/<term>/`, `/tags/<term>/`). Setting `disableKinds = ["rss", "taxonomy"]` alone still generates term pages and keeps category badges linked; to disable taxonomies completely, include both:

```toml
disableKinds = ["rss", "taxonomy", "term"]
```

## Search Engine Optimization (SEO)

Syna automatically emits search-engine metadata in `<head>`:

- `<link rel="canonical">` on all indexable pages, plus `<link rel="alternate" hreflang="...">` and `hreflang="x-default"` links when multiple translations exist.
- `<meta name="robots" content="noindex">` on `404` pages.
- Schema.org JSON-LD (`<script type="application/ld+json">`): `WebSite` (with `SearchAction` when search is enabled) on the home page, `Article` or `WebPage` on inner/section pages, and `BreadcrumbList` when navbar breadcrumbs are enabled.
