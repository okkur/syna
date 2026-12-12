+++
fragment = "content"
weight = 100

title = "Development"

[sidebar]
  sticky = true
+++

We develop our front-end code in the `assets/` directory and compile CSS and JavaScript/JSX (`js.Build`) directly through Hugo's built-in asset pipelines—with no Node.js, Yarn, or Webpack required.
To start the build process for development run the following commands:

```
make dev # Or make build for production build
```

*Prerequisites: Hugo (`>= 0.158.0`). No Node.js, Yarn, or Sass compiler is required.*

### Styles

Syna ships plain CSS with Bootstrap 4.5.1 compatibility and CSS Custom Properties (`--syna-*`) processed entirely by Hugo's built-in Go asset pipeline (no Sass compiler required).
You can customize theme colors by editing `[params.colors]` in `config.toml` (with automatic YIQ contrast text colors `--syna-on-*`, or optional explicit `on_<name>` overrides).
To add custom rules or override CSS variables (`--syna-primary`, `--syna-border-color`, `--syna-transition-base`, etc.), create `assets/styles/custom.css` in your site repository — Syna loads it automatically as a separate `custom.css` stylesheet after all theme styles, including fragment-specific stylesheets, so your rules override theme rules of equal specificity.
Built-in Syna styles live in `assets/styles/syna/*.css` and `assets/styles/bootstrap-theme.css`.

### Fonts

FontAwesome Free is supported by default and is used throughout built-in fragments. You can disable it by setting `fontawesome.disabled` in your `config.toml` to `true`.

If you want to add FontAwesome Pro to the theme, the following recipe may be helpful.

- Move all the files from `fontawesome-pro-[version]-web/webfonts/` (from the archive) to `static/fonts`[^1] directory.
- Move all the files from `fontawesome-pro-[version]-web/css/` (from the archive) to `assets/styles/fontawesome`[^1] directory. (Relative `../webfonts/` paths in stock FontAwesome CSS files are normalized automatically to `fonts/` at build time.)
- Set `fontawesome.pro` in your `config.toml` file to `true`.

After these steps, FontAwesome Pro will be loaded in every page of your website.

To load only specific FontAwesome style subsets (or a custom subsetted FontAwesome package placed in `static/fonts` and `assets/styles/fontawesome`), configure `fontawesome.subsets` in your `config.toml`:

```toml
[params.fontawesome]
  subsets = ["solid", "brands"] # List of used subsets such as ["brands", "regular", "solid", "light", "duotone"]
```

[^1]: Note that the mentioned directory in your website's root directory. If the directory doesn't exist, create it in that path.

### JavaScript

Syna uses code splitting to build a dedicated bundle for each fragment via Hugo's built-in `js.Build` (esbuild) pipeline.
This allows us to have lighter pages in most cases.
Within the `assets/js/` directory, `main.js` is the main script loaded on all pages, and `head.js` is loaded in `<head>`.
Every other script is loaded on demand by the fragment of the same name (for example, `hero.js` is loaded by the `hero` fragment, `cookie.js` by `cookie`, `events-github.js` by `events_github`, `carousel.js` by `carousel`, `bitcoin-lightning.js` / `bitcoin-lightning-bolt12.js` by `bitcoin-lightning`, and `react.jsx` by `react-portal`/`editor`).

If you want to add an extra script for a specific fragment, add `assets/js/<name>.js` (or `.jsx`) and register `(dict "file" "syna-<name>.js")` on `.page_scratch` inside the fragment partial.

#### React support

Syna has built-in support for React. We use React portal API inside the `react-portal` fragment. This allows us to render an empty container that is able to render components inside it.  
To use this feature you can add a new `react-portal` to your page, write your component in `assets/js/<component>.jsx`, and expose it inside the `window.synaPortals` object.

```jsx
import * as React from 'react';

class Hello extends React.Component {
  render() {
    return (
      <h1>Hello World</h1>
    );
  }
}

(window.synaPortals || (window.synaPortals = {})).hello = {
  component: Hello,
  container: '#hello [data-portal]',
};
```

The `#hello [data-portal]` is where your component renders. `[data-portal]` is a `div` tag inside your `react-portal` fragment and `hello` in this example, is the fragment's filename.

Load your `.jsx` file via a `config` fragment (`type = "js"`, `resource = "js/hello.jsx"`), and Hugo's `js.Build` will compile JSX and resolve `react` automatically with no Node/Webpack setup required.

### Release Cycle & Conformance

Before cutting a release, verify all unit, compatibility, and headless Chromium end-to-end tests pass (`make test`), build the production `exampleSite` (`make build`), and check the generated HTML (`/`, `/docs/`, `/fragments/*`, `/404.html`) and CSS (`style.min.*.css`, `styles/syna/*.css`) against the W3C Nu HTML Checker and W3C CSS Validation Service. See `docs/RELEASE.md` in the theme repository for the full release checklist.

### Performance & Bundle Regression Monitoring

Run the local site-speed and bundle-size benchmark CLI (`make perf` or `go -C _tests run ./cmd/perf`) to measure cold Hugo build duration, CSS/JS/font/image asset sizes, and headless Chromium Web Vitals (`FCP`, `LCP`, `CLS`, transfer bytes). By default, `make perf` auto-compares against the committed `_tests/perf-baseline.json` baseline and appends each commit-tagged run to the gitignored `_tests/.perf-history.jsonl` log:

```sh
make perf
make perf-history
make perf-baseline
make perf PERF_ARGS="--pages /,/docs/ --runs 3 --max-size-regression-pct 10"
```

Supported flags include `--pages`, `--runs`, `--config`, `--save-baseline` / `--out`, `--compare`, `--no-compare`, `--history`, `--no-history`, `--show-history`, `--history-limit`, `--max-size-regression-pct`, `--max-time-regression-pct`, `--no-browser`, and `--json`.
