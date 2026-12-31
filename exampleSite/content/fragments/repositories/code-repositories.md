+++
fragment = "content"
title = "Code Example"
weight = 120
+++

```toml
+++
fragment = "repositories"
weight = 110
background = "secondary"

title = "Open Source Repositories"
subtitle = "Top starred public repositories"

backend = "github" # "github" (default) | "gitlab" | "codeberg" | "forgejo" | "gitea"
# base_url = "https://git.example.org" # optional for github/gitlab/codeberg; required for forgejo/gitea
# api_url = "https://git.example.org/api/v1" # optional API base URL override
# icon = "fab fa-git-alt" # optional Font Awesome icon class override

# Set either `user` or `org`:
user = "okkur"
# org = "okkur"

count = 4 # default is 4
display_forks = false # default is false
display_archived = false # default is false
sort = "stars" # "stars" (default, desc) | "updated" (desc) | "name" (asc)
# allowlist = ["syna", "syna-start"]
+++
```
