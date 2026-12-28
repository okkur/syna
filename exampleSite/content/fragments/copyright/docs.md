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

- `.Site.Menus.copyright_footer` (default, customizable via [`menu`](#menu))

Use `url = "#section"` for anchors on the current page, and `url = "/#section"` to link to a section on the homepage from any page.

### Variables

#### menu
*type: string*  
*default: `"copyright_footer"`*

Name of the Hugo menu under `[menu.<name>]` in `config.toml` to render on the right side of the copyright bar.

#### copyright
*type: string*  
*default: Copyright {{ $Year }} {{ .Site.params.name }} (i18n enabled)*

#### attribution
*type: boolean*  
*default: false*

If set to true, the Syna theme name and link would be shown using the `attribution` snippet from `i18n`.

Multiple `copyright` fragments can be placed on the same page using distinct filenames and `menu` names.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
