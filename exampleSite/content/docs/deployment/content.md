+++
fragment = "content"
weight = 100

title = "Deployment"

[sidebar]
  sticky = true
+++

In order to deploy your website using Syna follow the [Hugo documentation](https://gohugo.io/hosting-and-deployment/) which describes the process of deploying on various hosts or host agnostic approaches.

### Build Requirements

If your CI or hosting environment builds with Hugo `>= 0.170.0`, it must also provide native **Dart Sass** (`sass` on `PATH`), because Hugo `0.170.0+` dropped bundled LibSass and Syna compiles site-specific SCSS via `css.Sass`:

- **Netlify**: Set `DART_SASS_VERSION` alongside `HUGO_VERSION` under `[context.*.environment]` in `netlify.toml` (for example `HUGO_VERSION = "0.170.1"` and `DART_SASS_VERSION = "1.108.2"`).
- **Other CI providers**: Install `dart-sass` (or add an unpacked official Dart Sass release to `PATH`) before running `hugo`.

### Environment Variables

#### HUGO_DEMO_MODE / DEMO_MODE
*type: boolean*  
*default: false*

If set to `true`, all Syna related build time error messages will be muted. Setting `HUGO_DEMO_MODE=true` is recommended on Hugo `>= 0.91` because `HUGO_*` environment variables are allowed by Hugo's default `getenv` security policy; `DEMO_MODE=true` also remains supported when allowlisted under `[security.funcs] getenv`.

### Configurations

#### .Site.Params.debug
*type: boolean*  
*default: false*

If set to true, Syna related error messages will appear on the page.

#### .Site.Params.analytics.matomo.filename
*type: string*  
*default: `"matomo"`*

Sets the base filename used for Matomo's tracker (`<filename>.php`) and script (`<filename>.js`) endpoints (for example `"piwik"` for legacy Piwik installs). Legacy `[params.analytics.piwik]` configuration is also supported as a fallback when `[params.analytics.matomo]` is not configured. Optional `tracker_filename` / `script_filename` overrides can be set if the PHP and JS endpoints use different names.

#### .Site.Params.analytics.matomo.disable_cookies
*type: boolean*  
*default: true*

Disables Matomo/Piwik tracking cookies (`_paq.push(['disableCookies']);`) before pageview tracking so sites can run cookieless analytics without requiring a cookie banner (§ 25(1) TDDDG / GDPR). Set to `false` to allow Matomo analytics cookies.

#### .Site.Params.analytics.matomo.dnt
*type: boolean*  
*default: true*  
*alias: `do_not_track`*

Enables client-side Do Not Track detection (`_paq.push(['setDoNotTrack', true]);`) before pageview tracking. Set to `false` to disable client-side DNT enforcement.
