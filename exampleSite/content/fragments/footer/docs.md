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

- `.Site.Menus.footer` (default, customizable via [`menu`](#menu))
- `.Site.Menus.footer_social` (default, customizable via [`social_menu`](#social_menu))

Use `url = "#section"` for anchors on the current page, and `url = "/#section"` to link to a section on the homepage from any page.

### Variables

#### menu
*type: string*  
*default: `"footer"`*

Name of the Hugo menu under `[menu.<name>]` in `config.toml` to render in the footer link column.

#### social_menu
*type: string*  
*default: `"footer_social"`*

Name of the Hugo menu under `[menu.<name>]` in `config.toml` to render as social icon links.

#### menu_title
*type: string*

Title of the menu displayed in the footer.

#### asset
*type: [asset object]({{< ref "../../docs/global-variables" >}}#asset)*  
*size: 220x100*

The asset such as images or graphics is displayed on top left of the fragment and can be used for a logo.

The global variables `subtitle`, `title_align` are not supported in this fragment.

Multiple `footer` fragments can be placed on the same page using distinct filenames and `menu` / `social_menu` names.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
