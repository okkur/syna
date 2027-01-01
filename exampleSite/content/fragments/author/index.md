+++
fragment = "content"
weight = 100

title = "Author"
background = "light"
+++

Showcase an article or page author in a compact horizontal profile card with avatar, role, biography, and social links.

<!--more-->

The `author` fragment renders a circular avatar, name, role (`position`), Markdown biography, and social icon links. It works as a standalone page fragment or inside `content` slots (`content/before-content`, `content/after-content`, or `content/sidebar`), and automatically populates RSS `<dc:creator>` metadata.
