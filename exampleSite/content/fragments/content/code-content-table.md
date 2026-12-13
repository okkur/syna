+++
fragment = "content"
weight = 141
+++

<details><summary>Code</summary>

```
+++
fragment = "content"
#disabled = false
date = "2017-10-10"
weight = 140
background = "secondary"

title = "Content with table"
subtitle = "Responsive Markdown tables with shortcode support"
#title_align = "left" # Default is center, can be left, right or center
+++

Markdown tables are automatically styled and wrapped in a responsive container. You can control column alignment with Markdown syntax and use inline shortcodes for buttons, icons, cell alignment, and hiding columns on mobile devices.

| Header 1 | Header 2 | {{</* hide-on-mobile */>}}Header 3{{</* /hide-on-mobile */>}} | {{</* hide-on-mobile */>}}Header 4{{</* /hide-on-mobile */>}} | Header 5 | Header 6 |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **Row 1** | Value | Long Value | Value | {{</* button url="#docs" color="success" */>}}Long Button{{</* /button */>}} | {{</* button text="Button" url="#docs" color="danger" /*/>}} |
| **Row 2** | Value | Value | Long Value | | {{</* icon icon="fas fa-download" size="2x" url="#docs" */>}} |
```
</details>
