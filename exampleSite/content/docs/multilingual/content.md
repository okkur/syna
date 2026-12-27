+++
fragment = "content"
weight = 100

title = "MultiLingual Mode"

[sidebar]
  sticky = true
+++

<div class="alert alert-primary" role="alert">
{{% md %}}
Syna supports creating Multilingual websites using both Hugo's **[Translation by filename](https://gohugo.io/content-management/multilingual/#translation-by-filename)** (`page.<lang>.md`) and **[Translation by content directory](https://gohugo.io/content-management/multilingual/#translation-by-content-directory)** (`contentDir = "content/<lang>"`), including fragment, subitem, and image fallthrough from the default language.
{{% /md %}}
</div>

In order to make your website multilingual, you need to change your
configuration so Hugo will generate new pages for translated content in your
project.

The way Multilingual mode works is that Hugo generates a new website
for each language and add each page to the website of the same language. For 
example if your website has two languages, English and German, and each page
is translated for both languages, Hugo will generate two websites with 
same pages but in two languages. Hugo will not however generate English pages
for German website if those pages are not translated to German.

For more information on Hugo's Multilingual mode, please refer to [their documentation](https://gohugo.io/content-management/multilingual/).

### Multilingual website using Syna

Please read the documentation provided by [Hugo](https://gohugo.io/content-management/multilingual/). Both content organization modes work with Syna:

- **Translation by filename** (`page.<lang>.md` alongside `page.md` in `content/`)
- **Translation by content directory** (`languages.<lang>.contentDir = "content/<lang>"`)

Optionally set `DefaultContentLanguage` in `[params]` if you want to override Hugo's `defaultContentLanguage` for fragment fallback.

### Example

For example, to configure two languages, you need to update your main
configuration. Here's an example, derived from the official documentation:

```
DefaultContentLanguage = "en"

[languages]
  [languages.en]
    label = "English"
    title = "My blog"
    weight = 1
  [languages.fr]
    label = "Français"
    title = "Mon blogue"
    weight = 2

[params]
  DefaultContentLanguage = "en"
  ...
```

The `label` parameter is
used as text on the language switcher buttons in the navbar. If omitted, the
language code (such as `en` or `fr`) is displayed instead.

In the navbar, language switcher buttons are only shown for languages that have
a translation of the current page (excluding the currently active language), and
link directly to the translated version of the current page rather than
redirecting to the homepage.

Please note that these parameters are added outside of `params` variable, inside
your configuration file (`config.toml`, `config.yaml`, `config.json`). This will
let Hugo know that there are two languages for this project and the default 
language is English (`DefaultContentLanguage = "en"`). Since Hugo doesn't 
expose the default language to the themes, you need to add the parameter to
`params` as well:

```
[params]
  DefaultContentLanguage = "en"
```

With this, whenever you build your website or start the development server, for
each translated page you get `example.com/[page]` and `example.com/fr/[page]`.

<div class="alert alert-primary" role="alert">
{{% md %}}
#### Translation by content directory

You can also configure separate `contentDir` directories per language:

```toml
defaultContentLanguage = "en"

[languages]
  [languages.en]
    label = "English"
    contentDir = "content/en"
    weight = 1
  [languages.fr]
    label = "Français"
    contentDir = "content/fr"
    weight = 2
```

When a translated page in `content/fr/` omits shared fragments, `_global` overrides, subitems, or page/fragment images, Syna automatically falls back to the corresponding directory in the default language `contentDir`. Give translations the same logical path and use `url` or `slug` to translate URLs (Hugo v0.173+ deprecated `translationKey`).
{{% /md %}}
</div>

Syna allows for fragment overrides in translated pages. This means that when you
translate a page, the translated version will contain all the fragments from the
default language. This allows for fewer duplicated files in your project. This
works the same way as "Translation by filename". For example, let's assume we 
have an `contact` page in our project. The `content` directory might look 
somthing like this:

```
contact/index.md
contact/contact.md
contact/portfolio.md
contact/pricing.md
```

If you want to create a French translation for the `contact` page, and portfolio
fragment inside that page needs to be translated as well, you need to create a
copy from `index.md` and `portfolio.md` and name them `index.fr.md` and
`portfolio.fr.md`, respectively.

```
contact/index.md
contact/index.fr.md
contact/contact.md
contact/portfolio.md
contact/portfolio.fr.md
contact/pricing.md
```

A French version of the page will be generated, containing all your fragments
but the portfolio fragment will be the translated version. The page will have
not changed for the default language.

<div class="alert alert-danger" role="alert">
{{% md %}}
Multilingual mode is currently release as alpha. It is subject to changes and
may not be stable. Please follow the changelog and updates to this page for
more information and news about any changes. Please create issues and pull
requests and let us know what you think.
{{% /md %}}
</div>
