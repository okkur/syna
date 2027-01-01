+++
fragment = "content"
weight = 100

title = "Search"
background = "light"
+++

Provide instant client-side fuzzy search across your site's content with highlighted result snippets and zero backend setup.

<!--more-->

The `search` fragment queries Hugo's generated `index.json` using Fuse.js with highlighted term matches in titles and excerpts, URL query support (`?s=...`), configurable `min_match_char_length`, and automatic exclusion of disabled, hidden, and utility fragments from the search index.
