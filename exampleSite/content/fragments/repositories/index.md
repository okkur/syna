+++
fragment = "content"
weight = 100

title = "Repositories"
background = "light"
+++

Display public repositories from GitHub, GitLab, Codeberg, Forgejo, or Gitea (including self-hosted instances).

<!--more-->

The `repositories` fragment fetches repository lists at build time via Hugo's `resources.GetRemote`, normalizes fields across supported backends, and renders a responsive card grid.
