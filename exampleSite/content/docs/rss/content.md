+++
fragment = "content"
weight = 100

title = "RSS Feeds"

[sidebar]
  sticky = true
+++

Syna provides a fragment-aware RSS 2.0 template (`layouts/_default/rss.xml`) with automatic `<head>` feed discovery. Because Syna sites typically combine landing pages, documentation, and blog sections, feeds are scoped cleanly using Hugo's native `[outputs]` configuration instead of dumping every static page into `/index.xml`.

## Enabling Feeds

### Site Configuration

Remove `"rss"` from `disableKinds` (if present), set an absolute `baseURL`, and declare which page kinds generate RSS outputs in your `hugo.toml`:

```toml
baseURL = "https://example.org/" # Required for valid absolute RSS URLs

[outputs]
  home = ["HTML", "JSON", "RSS"] # Omit "RSS" to disable the global /index.xml feed
  section = ["HTML"]             # Opt in specific sections individually
  taxonomy = ["HTML"]            # Taxonomy index pages list term names, not articles
  term = ["HTML", "RSS"]         # Optional per-category / per-tag feeds

[services.rss]
  limit = 20 # Optional cap on items per feed
```

RSS 2.0 requires absolute `http://` or `https://` URLs for `<link>`, `<guid>`, `<atom:link>`, and `<media:content>`. Syna emits a `syna-rss-baseurl` warning when `baseURL` resolves to a relative path (such as `"/"`). For Netlify/CI deployments, override the base URL dynamically with `-b "$URL"` in production and `-b "$DEPLOY_PRIME_URL"` for deploy previews and branch deploys.

### Enabling Per-Section Feeds

Enable RSS on any section by adding `outputs = ["HTML", "RSS"]` to its `_index.md`:

```toml
+++
title = "Blog"
outputs = ["HTML", "RSS"]
+++
```

Nested subsections are included recursively in the parent section's feed (for example `/blog/author-1/article-1` appears in `/blog/index.xml`).

To generate feeds for every section by default on a blog-first site, set `section = ["HTML", "RSS"]` under `[outputs]`.

## Global Feed Aggregation & Filtering

The global feed (`/index.xml`) selects regular pages using the following rules:

1. If `[params.rss] sections = [...]` (or explicit `[params] mainSections = [...]`) is set, regular pages belonging to those sections (top-level or nested, such as `"dev/blog"`) are included.
2. Otherwise, pages belonging to any section with RSS output enabled (or `rss = true`) are aggregated automatically.
3. Root standalone pages (such as `/about/` or `/search/`) are excluded unless `rss = true` is explicitly set in their frontmatter.
4. Internal Syna `_index/` and `_global/` bundles and pages with `disabled = true` are always excluded.

### Opting Out or Opting In Individual Pages

- Add `rss = false` to a page's `index.md` to exclude it from the global, section, and term feeds and suppress its `<head>` RSS link.
- Add `rss = false` to a nested subsection's `_index.md` to exclude all pages inside that subsection.
- Add `rss = true` to a standalone page's `index.md` to include it in `/index.xml`.

## Optional Settings (`[params.rss]`)

```toml
[params.rss]
  sections = ["blog"]  # Optional explicit section allowlist for /index.xml
  full_content = false # Emit <content:encoded> with full content fragment HTML

  [params.rss.author]
    name = "Your Name"
    email = "hello@example.org"
```

### Full-Content Feeds

When `full_content = true`, Syna emits `<content:encoded>` containing the concatenated HTML of all visible, non-slotted `content` fragments on each page (sorted by `weight`). You can override this setting per section or per page with `rss_full_content = true` or `rss_full_content = false`.

## Fragment-Aware Metadata

Syna resolves each RSS `<item>` from the parent page and its fragments:

- **`<link>` & `<guid>`**: Always point to the parent page URL (never an individual fragment file), setting `isPermaLink="true"` for absolute HTTP(S) URLs and `isPermaLink="false"` otherwise.
- **`<title>`**: Uses the page title, falling back to the primary visible `content` fragment title.
- **`<description>`**: Uses the page `description` if set, otherwise the primary `content` fragment's summary (supporting Syna's Markdown `summary` frontmatter and <code>&lt;!&#45;&#45;more&#45;&#45;&gt;</code>), falling back to the page summary.
- **`<pubDate>` & `<lastBuildDate>`**: Resolves `PublishDate` → `Date` → primary `content` fragment dates → `Lastmod`. `<pubDate>` is omitted for undated pages, and `<lastBuildDate>` is omitted on empty feeds.
- **`<author>` & `<dc:creator>`**: Resolves visible `author` fragments on the page, then page/fragment `author` frontmatter, then `[params.rss.author]`, `[params.author]`, and `params.name`. Emits `<author>email (name)</author>` when an email is configured, otherwise `<dc:creator>name</dc:creator>` (never both on the same item).
- **`<category>`**: Uses page `categories`, falling back to the primary `content` fragment's `categories`.
- **`<media:content>`**: Uses `asset.image` from the primary `content` fragment or page (resolved as an absolute HTTP(S) URL; protocol-relative `//...` URLs are normalized to `https:` or `http:` matching `baseURL`, and `data:` or non-absolute URLs are omitted).

## `<head>` Autodiscovery

Syna emits `<link rel="alternate" type="application/rss+xml" ...>` for the active RSS feed while intentionally ignoring `index.json`:

- Home, RSS-enabled sections, and RSS-enabled term pages link to their own `index.xml`.
- Regular pages inherit the closest RSS-enabled ancestor section feed, falling back to the home feed if none exists.
- `404.html` and pages with `rss = false` (or inside an `rss = false` subsection) omit the RSS link.

For more on Syna's page and fragment structure, see [Fragments]({{< ref "../fragments" >}}).
