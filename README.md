<a href='https://syna.okkur.org'><img src='https://raw.githubusercontent.com/okkur/syna/master/exampleSite/static/images/logo.svg?sanitize=true' width='500'/></a>

Highly customizable open source theme for Hugo based static websites

 [![state](https://img.shields.io/badge/state-stable-green.svg)]() [![release](https://img.shields.io/github/release/okkur/syna.svg)](https://syna.okkur.org/releases) [![license](https://img.shields.io/github/license/okkur/syna.svg)](LICENSE)



# Syna Theme
Create your next website with Syna.  

![Syna Theme screenshot](https://raw.githubusercontent.com/okkur/syna/master/images/screenshot.png)

## Why Syna?

Syna is engineered for both **fast runtime page loads** and **declarative, modular flexibility**:

- **Zero external runtime requests by default:** Styles, scripts, and fonts are self-hosted, minified, and fingerprinted in production—avoiding third-party CDN latency so sites score highly in Lighthouse, PageSpeed Insights, GTmetrix, and Pingdom.
- **GDPR-ready privacy by default:** Built-in adaptive consent gating blocks third-party analytics, external `config` JS/CSS, external embeds, Stripe, reCAPTCHA, and live external `events` / `issues` until consented—emitting zero bytes of consent assets on clean static sites.
- **Conditional CSS & on-demand code splitting:** Fragment-specific stylesheets (`faq`, `form`, `portfolio`, `modal`, `pricing`, `stripe`, `search`, `toc`, `consent`, `codehosting`, `carousel`, `bitcoin-lightning`, `stats`) and fragment JavaScript bundles (`hero`, `graph`, `react-portal`, `editor`, `search`, `collapse`, `contact`, `stripe`, `consent`, `events`, `issues`, `carousel`, `bitcoin-lightning`, `bitcoin-lightning-bolt12`) are only loaded on pages that actually use those fragments.
- **Responsive image resizing & icon subsetting:** Page/fragment images are resized via Hugo's image pipeline, and FontAwesome can be trimmed to only the subsets your site uses via `[params.fontawesome] subsets` (or disabled entirely).
- **Zero Node.js, Webpack, or Sass required:** Builds directly with standard Hugo (`>= 0.170.1`) using plain CSS custom properties (`--syna-*`) and Hugo's built-in `js.Build`.
- **Modular fragment architecture:** Compose pages from 25+ reusable fragments with `_global` section inheritance, fragment/image resource fallthrough, slots, multilingual support, and built-in React portals.

## Using Syna Theme
Start exploring [Syna](https://syna.okkur.org/demo).

Or get started creating your own page with our [starter repo](https://syna.okkur.org/start).

### Prerequisites

- **Hugo** `>= 0.170.1` (standard edition; no Dart Sass or Node.js required)

## Documentation
Take a look at our full [documentation](https://syna.okkur.org/docs).

## Changelog
Detailed changes for each release are documented in the [release notes](https://syna.okkur.org/releases).

## Support
For detailed information on support options see our [support guide](/SUPPORT.md).

## Helping out
Best place to start is our [contribution guide](/CONTRIBUTING.md).

----

*Code is licensed under the [Apache License, Version 2.0](/LICENSE).*  
*Documentation/examples are licensed under [Creative Commons BY-SA 4.0](/docs/LICENSE).*  
*Illustrations, trademarks and third-party resources are owned by their respective party and are subject to different licensing.*

*The Syna logo was created by [Florin Luca](https://99designs.com/profiles/florinluca)*

*The Syna theme originated from [David Miller](https://github.com/davidtmiller) Startbootstrap's Agency theme  and [Digitalcraftsman](https://github.com/digitalcraftsman) Hugo-Agency-theme*

---

Copyright 2017 - The Syna Theme Authors
