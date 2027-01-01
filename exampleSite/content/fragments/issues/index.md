+++
fragment = "content"
weight = 100

title = "Issues"
background = "light"
+++

Showcase open or labeled issues from GitHub, GitLab, Codeberg, Forgejo, or Gitea alongside an Open Issue call-to-action.

<!--more-->

The `issues` fragment renders build-time SSR prepopulated issue cards (`prepopulate = true`) with logical AND label filtering and updated-descending sorting (including self-hosted instances), plus static **Open Issue** and **View all issues** actions below the list. It optionally refreshes live in the browser (`live = true`) with GDPR consent-gated live updates, `sessionStorage` caching, and stale-data fallback. Set `live = false` to serve the build-time snapshot with zero JavaScript shipped.
