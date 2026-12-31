+++
fragment = "content"
title = "Code Example"
weight = 120
+++

```toml
+++
fragment = "events"
weight = 110
background = "secondary"

title = "Recent Activity"
subtitle = "Latest public activity"

backend = "github" # "github" (default) | "gitlab" | "codeberg" | "forgejo" | "gitea"
# base_url = "https://git.example.org" # optional for github/gitlab/codeberg; required for forgejo/gitea
# api_url = "https://git.example.org/api/v1" # optional API base URL override
# icon = "fab fa-git-alt" # optional Font Awesome icon class override

# Target (at least one of `repo`, `user`, or `org`):
repo = "okkur/syna"
# user = "stp-ip"
# org = "okkur"

count = 5 # default is 5
cache_ttl = 300 # default is 300 seconds (5 minutes) in sessionStorage; 0 disables cache
prepopulate = true # default is true (slim build-time snapshot via resources.GetRemote)
live = true # default is true (refresh on page load via fetch(); false serves prepopulated snapshot only)
allowlist = ["push", "pr", "release", "issue", "comment"]
+++
```
