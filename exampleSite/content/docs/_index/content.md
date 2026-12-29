+++
fragment = "content"
weight = 100
title = "Documentation"

[sidebar]
  sticky = true
+++

Highly customizable open source theme for Hugo based static websites

Syna is a Hugo theme built to be fast, modular, and easy to customize.
Instead of rigid page templates, every page in a Syna website is composed from declarative building blocks called fragments.

## Fragment Architecture

Pages and sections combine local fragment files with inherited `_global` fragments (such as navigation, footers, and copyright notices) and per-fragment or per-page image resources.

## Built-In Runtime Performance

Syna is designed to keep generated pages fast without extra build tooling:

- **No external runtime requests by default:** All theme assets are self-hosted, minified, and fingerprinted in production.
- **On-demand CSS and JS:** Fragment-specific stylesheets and JavaScript bundles are loaded only on pages that use those fragments.
- **Asset optimization:** Supports Hugo image resizing, FontAwesome subsetting (`[params.fontawesome] subsets`), and optional disabling of unused assets.

## Customization

Customize colors via `[params.colors]` with automatic WCAG contrast tokens (`--syna-on-*`), override styles in `assets/styles/custom.css`, or extend fragments via resource fallthrough and slots—all with standard Hugo and no Node.js or Sass compiler required.

If anything is not documented or needs more details, feel free to open an issue or contribute by opening a pull request.

*See how you can contribute with our [contribution guide](https://syna.okkur.org/code/blob/master/CONTRIBUTING.md).*
