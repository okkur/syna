+++
fragment = "content"
weight = 100

title = "Development"

[sidebar]
  sticky = true
+++

We develop our front-end code in the `assets/` directory which allows us to have a development directory that would be built to be production ready and put inside the `static/` and `resources/` directories (which are the directories Hugo looks into for front-end files) using [Webpack](https://webpack.js.org/) and Hugo's own resource pipelines.
To start the build process for development run the following commands:

```
make dep
make dev # Or make build for production build
```

*Prerequisites: Hugo (`>= 0.141.0`), Node, and Yarn (only needed when rebuilding JavaScript bundles).*

### Styles

Syna ships plain CSS with Bootstrap 4.5.1 compatibility and CSS Custom Properties (`--syna-*`) processed entirely by Hugo's built-in Go asset pipeline (no Sass compiler required).
You can customize theme colors by editing `[params.colors]` in `config.toml` (with automatic YIQ contrast text colors `--syna-on-*`, or optional explicit `on_<name>` overrides).
To add custom rules or override CSS variables (`--syna-primary`, `--syna-border-color`, `--syna-transition-base`, etc.), create `assets/styles/custom.css` in your site repository — Syna concatenates it automatically at the end of `style.css`.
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

Syna uses code spliting to get bundles for each fragment.
This allows us to have lighter pages in most cases.
Within the `assets/js/` directory there is an `index.js` file that is the main script, which is necessary on all pages.
Every other script is needed by the fragment of the same name.
For example `hero.js` is needed by the `hero` fragment.

If you want to add an extra script for a specific fragment, you need to add that script as an entry point in the [webpack configuration file](https://github.com/okkur/syna/blob/master/webpack.config.js).
Then import that script inside the fragment (using the `script` tag).

Transpiled and bundled JS files are located inside `assets/scripts/` directory and are generated using Webpack.

#### React support

Syna has built-in support for React. We use React portal API inside the `react-portal` fragment. This allows us to render an empty container that is able to render components inside it.  
To use this feature you can add a new `react-portal` to your page, write your component and expose it inside the `window.synaPortals` object.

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

Keep in mind that JSX is not supported by browsers. Please checkout our [example Webpack config](https://github.com/okkur/syna/blob/master/exampleSite/webpack.config.js) and the required [dependencies and commands](https://github.com/okkur/syna/blob/master/exampleSite/package.json).
