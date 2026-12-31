+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `repositories` fragment fetches public repositories at build time using Hugo's `resources.GetRemote`, normalizes responses across supported codehosting backends, fetches up to the top 3 programming languages per rendered repository from each backend's `/languages` endpoint (including GitLab, with graceful fallback to the list response's primary language), and renders a 2-column card grid with linked repository titles, contrast language badges, star count buttons, and last-updated metadata.

### Supported Backends

| `backend` | Default `base_url` | Default `api_url` | Default `icon` |
| --- | --- | --- | --- |
| `github` *(default)* | `https://github.com` | `https://api.github.com` (or `<base_url>/api/v3` for GitHub Enterprise) | `fab fa-github` |
| `gitlab` | `https://gitlab.com` | `https://gitlab.com/api/v4` (or `<base_url>/api/v4` for self-hosted) | `fab fa-gitlab` |
| `codeberg` | `https://codeberg.org` | `https://codeberg.org/api/v1` | `fab fa-git-alt` |
| `forgejo` / `gitea` | *(required via `base_url`)* | `<base_url>/api/v1` | `fab fa-git-alt` |

### Variables

#### backend
*type: string*  
*default: `"github"`*

Codehosting API dialect to query (`github`, `gitlab`, `codeberg`, `forgejo`, or `gitea`).

#### base_url
*type: string*

Web root URL of the forge instance. Optional for `github`, `gitlab`, and `codeberg`; required for `forgejo` and `gitea`.

#### api_url
*type: string*

Optional API base URL override. Defaults are derived from `backend` and `base_url`.

#### icon
*type: string*

Optional Font Awesome icon class override for repository star buttons.

#### user
*type: string*

Username whose public repositories should be displayed.

#### org
*type: string*

Organization (GitHub, Forgejo, Gitea, Codeberg) or group/subgroup path (GitLab, e.g. `group/team`) whose public repositories should be displayed.

#### count
*type: number*  
*default: `4`*

Maximum number of repositories to render after filtering and sorting.

#### display_forks
*type: boolean*  
*default: `false`*

Whether forked repositories are included.

#### display_archived
*type: boolean*  
*default: `false`*

Whether archived repositories are included.

#### sort
*type: string*  
*default: `"stars"`*

Normalized sort order: `"stars"` (descending), `"updated"` (most recently updated first), or `"name"` (ascending).

#### allowlist
*type: array of strings*

Optional list of repository names (`name`) or full paths (`full_name`) to include.

### Self-Hosted Instances & Security

If your site restricts Hugo's `[security.http]` allowlist in `hugo.toml`, allow your forge hostname so build-time `resources.GetRemote` calls succeed for both repository lists and per-repository `/languages` lookups (host-level allowlists cover both endpoints; if `/languages` is blocked or rate-limited, cards fall back gracefully to the primary language from the list response):

```toml
[security.http]
  urls = ["^https://git\\.example\\.org/"]
```

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
