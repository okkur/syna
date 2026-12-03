+++
fragment = "content"
weight = 100

title = "Installation"

[sidebar]
  sticky = true
+++

### Prerequisites

- **Hugo** `>= 0.141.0`
- **Dart Sass** (`sass` executable on `PATH`): Syna templates `assets/styles/index.scss` per site (using `.Site.Params.colors`) and compiles it with `css.Sass`. Because Hugo `0.170.0+` removed the `extended` edition and bundled LibSass, native Dart Sass must be installed alongside Hugo:

```bash
# Arch Linux
sudo pacman -S dart-sass

# macOS (Homebrew)
brew install sass/sass/sass

# Linux (Snap)
sudo snap install dart-sass

# Windows (Chocolatey)
choco install sass
```

Verify that Hugo detects Dart Sass:

```bash
hugo env | grep dart-sass
```

_See [Hugo's Dart Sass documentation](https://gohugo.io/functions/css/sass/#dart-sass) for additional installation methods._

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
git checkout v0.18.0 # Latest release as of now is v0.18.0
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
