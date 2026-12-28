+++
fragment = "content"
weight = 100

title = "Fragments Implementation"

[sidebar]
  sticky = true
+++

Fragments themselves are [Hugo partials](https://gohugo.io/templates/partials/) that are located in `layouts/partials/fragments/`.
Partials built into Syna are stored within the theme's layout directory.
Hugo enables local or per website overwrites of layouts and partials.
For more details checkout [Hugo's template lookup order](https://gohugo.io/templates/lookup-order/).

The default layout `single.html` is used to render each page. For list pages we use `list.html` layout.
**These layouts don't need to be explicitly mentioned**

The rendering code flow of Syna would do the following:

- `single.html` or `list.html` layout is called
  - The layout decides where the page directory is located (for list pages, it would be a `_index` directory next to `index.md`)
  - `helpers/fragments.html` would find all the global fragments and all the local fragments
    - The process of finding all the fragments involved destructing the path to the page
    - Locating all the `_global/` directories in the parent directories and the current directory if the current page is a list page
    - Sorting the said directories from the closest to the page to the furthest, making the local fragments and nearest `_global` directories more important
  - The helper would then remove duplicate fragments (fragments with the same name or the same directory name)
  - All the page fragments are registered in a Scratch and can later be used for various reasons
- `head.html` partial is rendered from `baseof.html` layout
- `helpers/fragments-renderer.html` is called
  - Fragments are ordered based on their `weight` attribute
  - Fragments that are not disabled are rendered (404 fragment would not be rendered in any other page than 404)
- A container for modal and React is added to the page in case there is any need for them
- `js.html` partial is rendered from `baseof.html` layout

![This is how fragments are rendered in the single layout](./fragments-01.png)

### Creating new fragments

In order to create a custom fragment for your website create a new layout file named after your fragment and place it under `[project_root]/layouts/partials/fragments/`.
Fragments are partials and follow the same rules. If you are not familiar with partials more details are available in the [Hugo documentation](https://gohugo.io/templates/partials/).

For example, `exampleSite/layouts/partials/fragments/custom-callout.html` wraps `$self.Content` with Syna's container, section-header, and text-color helpers (see the live rendered output below):

```html
{{- $self := .self -}}
{{- $bg := $self.Store.Get "bg" -}}
{{- $icon := .Params.icon | default "fas fa-puzzle-piece" -}}

{{- partial "helpers/container.html" (dict "start" true "root" . "in_slot" .in_slot "bg" $bg "id" .id "Params" .Params "section_class" "custom-callout-fragment") -}}
  {{- partial "helpers/section-header.html" (dict "self" $self "root" $.root "bg" $bg "params" .Params "in_slot" .in_slot "data" .data "page_scratch" .page_scratch) -}}
  <div class="row justify-content-center">
    <div class="col-lg-10">
      <div class="border rounded p-4 d-flex align-items-start
        {{- partial "helpers/text-color.html" (dict "self" $self) -}}
      ">
        <i class="{{ $icon }} fa-2x text-primary mr-3 mt-1" aria-hidden="true"></i>
        <div class="content">
          {{- $self.Content -}}
        </div>
      </div>
    </div>
  </div>
{{- partial "helpers/container.html" (dict "end" true "in_slot" .in_slot) -}}
```

Then reference it from any content bundle with `fragment = "custom-callout"`:

```toml
+++
fragment = "custom-callout"
weight = 110
background = "secondary"

title = "Live Custom Fragment Example"
subtitle = "Rendered from layouts/partials/fragments/custom-callout.html"
icon = "fas fa-puzzle-piece"
+++
```
