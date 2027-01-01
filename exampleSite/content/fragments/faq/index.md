+++
fragment = "content"
weight = 100

title = "FAQ"
background = "light"
+++

Organize frequently asked questions into an accessible collapsible accordion built from individual Markdown subitem files.

<!--more-->

Place one `.md` file per question inside the fragment's subdirectory (ordered by `weight`), putting the question in `title` and the Markdown answer in the body. Items toggle smoothly with keyboard-accessible accordion controls and remain expanded gracefully when JavaScript is disabled.
