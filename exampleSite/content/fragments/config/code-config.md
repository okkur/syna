+++
fragment = "content"
weight = 110
+++

<details><summary>Code</summary>

```
+++
fragment = "config"

[[config]]
  type = "css" # Acceptable values are icon, meta, link, css, js. Default is empty. Would not add anything on empty.
  # block = true # If set to true, would inject the code to the <head> tag. Default is false
  html = "<link rel='stylesheet' href='https://bootswatch.com/4/united/bootstrap.min.css'>" # HTML code injected directly to the page. Default is empty.
  # file = "" # Path to file, can be on page or in static/ directory. Default is empty.

[[config]]
  type = "js"
  # block = true # Default is false
  html = """
  <script>
    document.body.style.cursor = 'url("data:image/svg+xml,%3Csvg xmlns=%27http://www.w3.org/2000/svg%27 width=%2724%27 height=%2724%27 viewBox=%270 0 24 24%27%3E%3Cpolygon points=%272,2 2,20 7,15 11,22 14,20 10,13 17,13%27 fill=%27%23222%27 stroke=%27%23fff%27 stroke-width=%271.5%27/%3E%3C/svg%3E") 2 2, auto';
  </script>
  """
+++
```
</details>
