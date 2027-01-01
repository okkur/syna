+++
fragment = "content"
weight = 100

title = "Events"
background = "light"
+++

Stream recent public repository or user activity from GitHub, GitLab, Codeberg, Forgejo, or Gitea with normalized event types.

<!--more-->

The `events` fragment prepopulates slimmed activity cards (including self-hosted actor avatars) at Hugo build time (`prepopulate = true`) and supports self-hosted instances. It can optionally refresh live in the browser (`live = true`) with GDPR consent-gated live updates, `sessionStorage` caching, and stale-data fallback, or serve a zero-JS static snapshot (`live = false`).
