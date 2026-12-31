+++
fragment = "content"
weight = 100

title = "Events"
background = "light"
+++

Display recent public activity from GitHub, GitLab, Codeberg, Forgejo, or Gitea (including self-hosted instances) with normalized event categories.

<!--more-->

The `events` fragment prepopulates matching slimmed items at Hugo build time (`prepopulate = true`), refreshes live in the browser (`live = true`) with `sessionStorage` caching, and gracefully falls back to the prepopulated snapshot with a stale-data notice when live requests fail (for example on rate limits or unconfigured CORS).
