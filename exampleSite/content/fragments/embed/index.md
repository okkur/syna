+++
fragment = "content"
weight = 100

title = "Embed"
background = "light"
+++

Embed external videos, slides, forms, or custom iframes with responsive aspect ratios and built-in GDPR consent facades.

<!--more-->

The `embed` fragment accepts either a `media_source` URL or custom `media` iframe HTML with configurable aspect ratios and sizes. External origins are automatically gated behind a privacy consent facade with optional `[consent.preview]` thumbnails (including automatic build-time YouTube and Vimeo thumbnail self-hosting and click-to-load `enforce = true` mode), while same-origin embeds load directly.

- [External video embed (auto-gated behind consent facade)](#embed_video)
- [Same-domain newsletter embed (loads directly without consent)](#embed_subscribe)
