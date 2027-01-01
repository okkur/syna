+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

### Note

Use one instance of this fragment per page. Running more might lead to unexpected issues.

### Menus

- `.Site.Menus.main` (default, customizable per fragment via [`menu`](#menu))

  **Note:** Menus displayed in the nav fragment can be nested, in which case the nested menus are displayed in a dropdown. Please see "[nesting](https://gohugo.io/content-management/menus/#nesting)" section of Menus documentation in Hugo documentation.

  ```
  # config.toml

  [[menu.main]]
    url = "/about"
    name = "About"
    weight = 10
    identifier = "about"

  [[menu.main]]
    url = "/about/team"
    name = "Our team"
    weight = 10
    parent = "about"

  [[menu.main]]
    url = "/about/office"
    name = "Our office"
    weight = 20
    parent = "about"
  ```

  Menu items can also specify `[menu.main.params]` with `target = "_blank"` to open links in a new tab/window.

  **Anchor links:** Use `url = "#section"` to scroll to a section on the **current page**. Use `url = "/#section"` to target a section on the **homepage** — it navigates to `/#section` from subpages and `/404.html`, and smooth-scrolls in place when already on `/`.

### Multilingual

When [Multilingual Mode]({{< ref "../../docs/multilingual" >}}) is enabled, the `nav` fragment automatically displays language switcher buttons for available translations of the current page (excluding the active language), keeping visitors on the corresponding translated page when switching languages. No language switcher buttons are shown on pages without translations.

Button text uses each language's configured `label`, falling back to the language code (such as `en` or `fr`) when unset.

### Variables

#### menu
*type: string*  
*default: `"main"`*

Name of the Hugo menu under `[menu.<name>]` in `config.toml` to render as the primary navigation list.

#### search
*type: boolean*  
*default: false*

If set to `true`, search is enabled within the navbar.  
**Note:** The additional input field used for search will alter the menu layout.

#### sticky
*type: boolean*  
*default: false*

If set to `true`, navbar will stick to the top of the screen whenever page scrolls past it.

#### prepend, postpend
*type: array of objects*

Menu like objects that are used to add menus before and after the main menu.

##### prepend/postpend.url
*type: string*

##### prepend/postpend.url_ref
*type: string*

Hugo `relref` target page (for example `"docs/guide"` or `"about#section"`) resolved at build time as an alternative to `url`. Fails the build if the target page does not exist.

##### prepend/postpend.name
*type: string*

##### prepend/postpend.target
*type: string*

Optional HTML link `target` attribute (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

#### breadcrumb
*type: object*

Configures breadcrumbs displayed under the navbar when `breadcrumb.display = true` is set.

##### breadcrumb.display
*type: boolean*  
*default: false*

Set to `true` to render breadcrumbs and `BreadcrumbList` JSON-LD metadata.

##### breadcrumb.level
*type: number*  
*default: 1*

Define the section level the breadcrumb will start being shown.
 
The default value `1` would lead to the following being defined: 

```
content/_index # level 0, not shown
content/blog/_index # level 1, shown
content/blog/article-1 # level 2, shown
```

##### breadcrumb.background
*type:  string*  
*recommended: primary, secondary, white, light, dark*  
*accepted values: primary, secondary, white, light, dark, warning, success, danger, info, transparent*

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*

Asset will be shown as a clickable logo directing to the main page.

#### repo_button
*type: object*

Enable a button on the top right navbar. Usually used to link to your repository such as GitHub or GitLab.  
The icon can be customized via `repo_button.icon`.  
Configured `repo_button` and `buttons` items are grouped inside the navbar container with consistent spacing and remain accessible inside the collapsed mobile menu on smaller viewports.

##### repo_button.url
*type: string*

##### repo_button.url_ref
*type: string*

Hugo `relref` target page resolved at build time as an alternative to `repo_button.url`.

##### repo_button.text
*type: string*  
*default: star*

##### repo_button.icon
*type: string*  
*default: fab fa-github*

##### repo_button.no_text
*type: boolean*  
*default: false*

##### repo_button.target
*type: string*

Optional HTML link `target` attribute (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

#### buttons
*type: array of object*

This enables the addition of one or more buttons on the top right navbar, just like `repo_button`. It can be used in conjunction with `repo_button` or replace it entirely if required. Buttons are grouped inside the navbar container alongside `repo_button` and appear inside the mobile collapse menu below `992px`.

The following configuration mimics the behavior of `repo_button`:

```
[[buttons]] 
  url = "https://syna.okkur.org/code"
  text = "Star"
```

##### buttons.url
*type: string*  
*required unless `buttons.url_ref` is set*

##### buttons.url_ref
*type: string*

Hugo `relref` target page resolved at build time as an alternative to `buttons.url`.

##### buttons.target
*type: string*

Optional HTML link `target` attribute (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

##### buttons.title
*type: string*  
*default: GitHub*

Defines the title of the button. The title is used to define de default values for `buttons.text` and `buttons.icon`.

It uses the same base names of **Font Awesome** to display icons but in a case insensitive manner. For example, `GitHub` sets the default `buttons.text` to `GitHub` and the default `buttons.icon` to `fab fa-github`. If you set the title name to `fAcEbOoK`, the default `buttons.text` will be `fAcEbOoK` and the default `buttons.icon` will be `fab fa-facebook`.

##### buttons.text
*type: string*  
*default: The name of the profile* 

Sets the text to be displayed on the right of the icon in the button. If not set, it will try to use the default value. If set to "", the text will be removed and the icon centered within the button.

##### buttons.icon
*type: string*  
*default: The profile's default*

Sets the icon to be displayed on the left or center of the button. If unset or setted to "", the icon used will be the default icon defined by the profile.

Its actual value must be one of the styles defined by **Font Awesome**. For example `fab fa-accessible-icon` for `accessible-icon`, `fas fa-star` for `star`, etc.

Multiple `nav` fragments can be placed on the same page with distinct `menu` names. Multiple `sticky = true` navbars stack vertically in DOM order.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
