+++
fragment = "content"
weight = 111
+++

<details><summary>Code</summary>

```+++
fragment = "toc"
weight = 110
background = "secondary"
content = "content.md"
+++

```
</details>

<details><summary>Code (content.md)</summary>

```+++
fragment = "content"
weight = 112
+++

## Sample header 1

This sample content section provides real heading targets for the ToC fragment above.

### Sample subheader 1

Nested headings appear indented inside the generated table of contents.

## Sample header 2

Clicking any entry in the table of contents scrolls directly to its matching heading.

```
</details>
