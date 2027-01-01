+++
fragment = "content"
weight = 100

title = "Installation"

[sidebar]
  sticky = true
+++

Install Syna as a Hugo Module (recommended), as a Git submodule, or from the starter repository, then configure `hugo.toml` and your first fragment bundle.

## Prerequisites

- **Hugo** `>= 0.170.1` (standard edition — no Hugo Extended, Dart Sass, Node.js, or Webpack required; Syna compiles plain CSS with CSS Custom Properties through Hugo's built-in Go asset pipeline and bundles JavaScript/JSX with Hugo's built-in `js.Build`).
- **Go** `1.23+` — required only when installing via Hugo Modules (recommended).
- **Git** — required for Hugo Modules, Git Submodule, or cloning the starter repository.

## Adding Syna to Your Site

If you don't have a Hugo site yet, create one with `hugo new site my-site && cd my-site`, or jump straight to [Using the Starter](#using-the-starter).

### Option 1: Hugo Modules (Recommended)

Initialize Hugo Modules in your site repository and import Syna in your `hugo.toml`:

```bash
hugo mod init github.com/<your-org>/<your-site>
```

```toml
[module]
  [[module.imports]]
    path = "github.com/okkur/syna"
```

Fetch the theme module (or pin a specific release tag) and tidy `go.mod`:

```bash
hugo mod get github.com/okkur/syna
# Or pin a specific release tag:
# hugo mod get github.com/okkur/syna@<latest-tag>
hugo mod tidy
```

- Do **not** set `theme = "syna"` when importing Syna as a Hugo Module.
- Syna's test suite (`_tests/go.mod`) and `exampleSite` (`exampleSite/go.mod`) live in isolated Go modules, so `hugo mod get` downloads only the theme files (`assets/`, `layouts/`, `i18n/`, and `VERSION`).
- You can confirm the loaded theme version on any built page via the `<meta name="theme-version" ...>` tag in `<head>`.

### Option 2: Git Submodule

If you prefer not to install Go or want a vendored checkout under `themes/syna`, add Syna as a Git submodule and check out the latest release tag:

```bash
git init # If this directory is not already a Git repository
git submodule add https://git.okkur.org/syna themes/syna
cd themes/syna
git checkout <latest-tag> # Replace with the latest release tag
cd ../..
```

Enable the theme in your site's `hugo.toml`:

```toml
theme = "syna"
```

When cloning your site repository later (or in CI), clone with `--recurse-submodules` or run `git submodule update --init --recursive`.

_See [Hugo's Hugo Modules guide](https://gohugo.io/hugo-modules/use-modules/) for additional module configuration details._

## Using the Starter

If you don't have a site yet, start from our [starter repository](https://syna.okkur.org/start), which comes pre-configured with sample pages and fragment examples:

```bash
git clone --recurse-submodules https://git.okkur.org/syna-start # --recurse-submodules clones the theme
cd syna-start
hugo server -D # Run `hugo --minify` for a production build
```

## Minimal Site Configuration

Below is a minimal `hugo.toml` (`config.toml` is also supported) tailored for Syna:

```toml
baseURL = "https://example.org/" # Use an absolute URL for canonical links, Open Graph, and RSS
title = "My Syna Site"
locale = "en-us"
defaultContentLanguage = "en"

# Use [module] for Hugo Modules (omit `theme = "syna"`),
# OR remove [module] and set `theme = "syna"` when using a Git Submodule.
[module]
  [[module.imports]]
    path = "github.com/okkur/syna"

[outputs]
  home = ["HTML", "JSON", "RSS"] # "JSON" powers built-in search (index.json)
  section = ["HTML"]             # Opt sections into RSS individually in _index.md
  taxonomy = ["HTML"]
  term = ["HTML", "RSS"]

[markup.highlight]
  style = "github-dark" # WCAG AA accessible syntax highlighting (also applies to highlight shortcodes)

[params]
  name = "My Organization"
  description = "A fast, modular website built with Syna"

  [params.colors]
    primary = "#00838F" # Automatic WCAG contrast tokens (--syna-on-*) are computed from these

  [params.custom]
    # Place your own favicon files in static/ (Syna does not ship default favicons)
    favicon = "favicon.ico"
    favicon_png = "favicon.png"
    favicon_svg = "favicon.svg"

[[menu.main]]
  name = "Home"
  url = "/"
  weight = 10

[[menu.main]]
  name = "About"
  url = "/about/"
  weight = 20
```

- **Absolute `baseURL`:** Required for canonical URLs, Open Graph / Twitter cards, and valid RSS feeds (non-absolute URLs trigger a `syna-rss-baseurl` warning when RSS is enabled; see [RSS Feeds]({{< ref "../rss" >}})).
- **Search index (`JSON`):** Including `"JSON"` in `[outputs] home` generates `index.json` for the [`search` fragment]({{< ref "../../fragments/search" >}}) and navbar search.
- **Favicons:** Syna does not bundle default `favicon.*` files in its `static/` directory—place your own files in your site's `static/` directory and reference them under `[params.custom]` (see [Image Resource Fallthrough]({{< ref "../image-fallthrough" >}})).
- **Raw HTML in Markdown:** Hugo's Goldmark renderer omits raw HTML by default (`unsafe = false`). Only enable `[markup.goldmark.renderer] unsafe = true` if you intentionally embed trusted raw HTML inside Markdown content.
- **Privacy by default:** `[params.privacy]` automatically self-hosts remote images at build time (`self_host_media = true`) and gates optional third-party services without requiring extra fragments (see [Privacy & GDPR]({{< ref "../privacy" >}})).

## Minimal Content Structure

Syna composes pages from fragment files inside page bundles and inherited `_global` directories:

```text
content/
├── _global/
│   ├── index.md    # headless = true (required)
│   ├── nav.md      # fragment = "nav"
│   └── footer.md   # fragment = "footer"
├── _index.md       # Homepage metadata (title, outputs, etc.)
├── _index/
│   ├── index.md    # headless = true (required)
│   └── hero.md     # fragment = "hero"
└── about/
    ├── index.md    # Single page metadata
    └── content.md  # fragment = "content"
```

Every `_global/index.md` and `_index/index.md` **must** set `headless = true` in frontmatter so Hugo does not publish duplicate pages (omitting it emits a `syna-non-headless-bundle` build warning):

```toml
+++
headless = true
+++
```

Start the local development server with `hugo server -D`, or build an optimized production site (with minified, fingerprinted CSS and JS) using `hugo --minify`.

## Updating Syna

Before upgrading across minor versions, review the [release notes](https://syna.okkur.org/releases) for breaking changes and migration steps.

- **Hugo Modules:**

  ```bash
  hugo mod get -u github.com/okkur/syna   # Update to the latest release
  # Or target a specific tag:
  # hugo mod get github.com/okkur/syna@<latest-tag>
  hugo mod tidy
  ```

- **Git Submodule:**

  ```bash
  cd themes/syna
  git fetch --tags
  git checkout <latest-tag>
  cd ../..
  git add themes/syna
  git commit -m "chore: update Syna theme to <latest-tag>"
  ```

- **Clean build after upgrading:** Run `hugo --cleanDestinationDir --minify` (or remove `public/`) so stale assets from earlier releases (such as previously theme-copied `favicon.*` files) are cleared. Legacy `assets/styles/*.scss` and `assets/styles/fontawesome/*.scss` overrides are ignored with build warnings (`syna-legacy-scss`, `syna-legacy-fa-scss`) and should be migrated to plain CSS (see [Development]({{< ref "../development" >}}#styles)).

## Git Ignore

Hugo's `js.Build` automatically writes `assets/jsconfig.json` in your site repository on every build. Add it to your `.gitignore` alongside standard Hugo build outputs:

```gitignore
public/
resources/_gen/
.hugo_build.lock
assets/jsconfig.json
```

## AsciiDoc Support

Syna supports `.adoc` and `.asciidoc` content pages, fragment files, directory bundles, subitems, and multilingual translations alongside Markdown—with built-in styling for admonitions and tables. Install `asciidoctor` on your `PATH` and allow it under `[security.exec]` in your site's `hugo.toml`:

```toml
[security.exec]
  allow = ['^go$', '^git$', '^asciidoctor$'] # Omit '^go$' without Hugo Modules, or '^git$' without --enableGitInfo
```

Setting `[security.exec] allow` replaces Hugo's default allowlist, so keep `'^go$'` when using Hugo Modules and `'^git$'` if you build with `--enableGitInfo`.

## Next Steps

- [Fragments]({{< ref "../fragments" >}}) — Organize pages, sections, `_global` inheritance, and subitems.
- [Global Variables]({{< ref "../global-variables" >}}) — Reference for shared fragment frontmatter, page-level controls, and `[params]`.
- [Styling]({{< ref "../styling" >}}) — Customize `[params.colors]`, contrast tokens, syntax highlighting, and `assets/styles/custom.css`.
- [Privacy & GDPR]({{< ref "../privacy" >}}) — Configure adaptive consent banners, inline facades, and remote media self-hosting.
- [RSS Feeds]({{< ref "../rss" >}}) — Scope global, section, and term feeds.
- [Multilingual Mode]({{< ref "../multilingual" >}}) — Translate pages by filename or per-language `contentDir`.
- [Deployment]({{< ref "../deployment" >}}) — Build requirements, environment variables, `disableKinds`, and SEO metadata.
