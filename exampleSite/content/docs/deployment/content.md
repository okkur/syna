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
