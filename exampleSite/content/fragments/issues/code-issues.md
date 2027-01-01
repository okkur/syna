+++
fragment = "content"
title = "Code Example"
weight = 120
+++

```toml
+++
fragment = "issues"
weight = 110
background = "light"

title = "Good First Issues"
subtitle = "Pick up an open task or report a bug"

backend = "github" # "github" (default) | "gitlab" | "codeberg" | "forgejo" | "gitea"
# base_url = "https://git.example.org" # optional for github/gitlab/codeberg; required for forgejo/gitea
# api_url = "https://git.example.org/api/v1" # optional API base URL override
# icon = "fab fa-git-alt" # optional Font Awesome icon class override

repo = "okkur/syna" # required ("owner/repo", or "group/subgroup/repo" on GitLab)

state = "open" # "open" (default; "opened" accepted as alias) | "closed" | "all"
labels = ["good first issue"] # optional label filter (AND semantics across all backends)
count = 5 # default is 5
cache_ttl = 300 # default is 300 seconds in sessionStorage; 0 disables cache
prepopulate = true # default is true (build-time SSR snapshot via resources.GetRemote)
live = true # default is true (browser refresh via fetch(); false serves SSR snapshot with zero JS)

new_issue_button = true # default is true
# new_issue_text = "Report an Issue" # defaults to i18n `codehosting.issues_new`
# new_issue_template = "bug_report.yml" # optional template query param
# button_color = "primary" # optional Bootstrap button color (auto-contrasts on matching background)
+++
```
