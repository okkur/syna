+++
fragment = "content"
weight = 100

title = "Installation"

[sidebar]
  sticky = true
+++

### Prerequisites

- **Hugo** `>= 0.158.0` (standard edition — Syna uses plain CSS + CSS Custom Properties processed by Hugo's built-in Go asset pipeline, with no Dart Sass or Node.js required)

### Adding Syna to your site

#### Option 1: Hugo Modules (Recommended)

Initialize Hugo Modules in your site (requires Go) and import Syna in your `hugo.toml`:

```bash
hugo mod init github.com/<your-org>/<your-site>
```

```toml
[module]
  [[module.imports]]
    path = "github.com/okkur/syna"
```

#### Option 2: Git Submodule

You can also use Syna by adding it as a submodule to your website repository and pointing the submodule to the latest release.
This way whenever you want to update the theme you can just pull the updates and checkout to the latest tag.

```bash
git submodule init # If you haven't initialized before
git submodule add https://git.okkur.org/syna themes/syna
cd themes/syna
git checkout <latest-tag> # Replace with the latest release tag
```

_You can visit [Hugo's documentation](https://gohugo.io/themes/installing-and-using-themes/) on installing themes for more information._

### Using starter

If you don't have a site yet, you can use our [starter](https://git.okkur.org/syna-start).
Using the starter you will have a sample page with several fragment examples and you can use them to start building your own website.

```bash
git clone --recurse-submodules https://git.okkur.org/syna-start # --recurse-submodules will clone the theme
cd syna-start
hugo server -D # to build your website, run hugo instead
```

### Git Ignore

Hugo's `js.Build` automatically writes `assets/jsconfig.json` in your site repository on every build. Add it to your `.gitignore` alongside standard Hugo build outputs:

```gitignore
public/
resources/_gen/
.hugo_build.lock
assets/jsconfig.json
```

### AsciiDoc Support

Syna supports `.adoc` (AsciiDoc) content pages and fragment files alongside Markdown. Install `asciidoctor` on your `PATH` and allow it in your site's `hugo.toml`:

```toml
[security.exec]
  allow = ['^go$', '^asciidoctor$'] # Omit '^go$' if not using Hugo Modules
```
