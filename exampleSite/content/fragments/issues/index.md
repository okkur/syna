+++
fragment = "content"
weight = 100

title = "Issues"
background = "light"
+++

Showcase open or labeled repository issues from GitHub, GitLab, Codeberg, Forgejo, or Gitea (including self-hosted instances) alongside an **Open Issue** call-to-action button and a link to the repository's issue tracker.

<!--more-->

The `issues` fragment renders server-side prepopulated issue cards at Hugo build time (`prepopulate = true`), optionally refreshes them live in the browser (`live = true`) with `sessionStorage` caching and stale-data fallback, and keeps the static **Open Issue** CTA and **View all issues** link below the list. Set `live = false` to serve the build-time snapshot with zero JavaScript shipped.
