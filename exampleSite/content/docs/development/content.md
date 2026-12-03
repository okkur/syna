+++
fragment = "content"
weight = 100

title = "Development"

[sidebar]
  sticky = true
+++

We develop our front-end code in the `assets/` directory and compile both SCSS (`css.Sass`) and JavaScript/JSX (`js.Build`) directly through Hugo's built-in asset pipelines—with no Node.js, Yarn, or Webpack required.
To start the build process for development run the following commands:

```
make dev # Or make build for production build
```

*Prerequisites: Hugo (`>= 0.141.0`) and standalone Dart Sass (`sass` on `PATH`) need to be installed on your system.*

### Styles

Syna is using Bootstrap v4.1 with a customized set of colors.
You can change these colors by editing them in `config.toml`.
Change other Bootstrap variables using `assets/styles/bootstrap/_variables.scss`.
Syna customizes some parts of the theme via custom css, which is available in the `assets/styles` directory.

### Fonts

FontAwesome Free is supported by default and is used throughout built-in fragments. You can disable it by setting `fontawesome.disabled` in your `config.toml` to `true`.

If you want to add FontAwesome Pro to the theme, the following recipe may be helpful.

- Move all the files from `fontawesome-pro-[version]-web/webfonts/` (from the archive) to `static/fonts`[^1] directory.
- Move all the files from `fontawesome-pro-[version]-web/scss/` (from the archive) to `assets/styles/fontawesome`[^1] directory.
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
Every other script is loaded on demand by the fragment of the same name (for example, `hero.js` is loaded by the `hero` fragment, and `react.jsx` by `react-portal`/`editor`).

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
