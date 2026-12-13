+++
fragment = "content"
weight = 131
+++

<details><summary>Code</summary>

```
+++
fragment = "item"
#disabled = false
date = "2017-10-04"
weight = 130
background = "secondary"
align = "left"

title = "Item Fragment Image Table Left"
#subtitle = ""

# Subtitle pre and post item
#pre = ""
#post = ""

[asset]
  image = "screenshot.png"
+++

| Header 1 | Header 2 | Header 3 | Header 4 | Header 5 | Header 6 |
| :--- | :---: | :--- | :--- | :---: | :--- |
| **Row 1** | Value | Value | Value | {{</* button text="Button" url="#docs" color="success" /*/>}} | {{</* button text="Long Button" url="#docs" color="danger" /*/>}} |
| **Row 2** | Value | Long Value | Long Value | | {{</* align "center" */>}}{{</* icon icon="fas fa-download" size="2x" url="#docs" */>}}{{</* /align */>}} |
```
</details>
