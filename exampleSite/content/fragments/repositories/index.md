+++
fragment = "content"
weight = 100

title = "Repositories"
background = "light"
+++

Showcase public repositories from GitHub, GitLab, Codeberg, Forgejo, or Gitea in a zero-JS, build-time card grid.

<!--more-->

The `repositories` fragment fetches repository lists at build time via Hugo's `resources.GetRemote` (including self-hosted instances), normalizes fields across supported backends, supports fork/archive filtering, sorting, and allowlists, and renders a responsive card grid featuring linked repository titles, top programming language badges, star counts, and last-updated dates.
