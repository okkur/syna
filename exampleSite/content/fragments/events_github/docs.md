+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `events_github` fragment renders recent public GitHub activity in the browser using client-side JavaScript, without requiring build-time API calls.

### Variables

#### user
*type: string*

GitHub username whose public events (`/users/<user>/events/public`) will be fetched. Used when `repo` is not set.

#### repo
*type: string*

GitHub repository in `owner/name` format whose events (`/repos/<owner>/<name>/events`) will be fetched. Takes precedence over `user`.

#### count
*type: number*  
*default: `5`*

Maximum number of events to render after filtering.

#### allowlist
*type: array of strings*

Optional list of GitHub event types to include. Built-in formatting is provided for `PushEvent`, `PullRequestEvent`, `IssuesEvent`, `IssueCommentEvent`, `ReleaseEvent`, `CreateEvent`, `DeleteEvent`, `ForkEvent`, and `WatchEvent` (other event types render with a generic summary).

#### cache_ttl
*type: number*  
*default: `300`*

Cache lifetime in seconds for `sessionStorage` to avoid redundant GitHub API requests and rate-limit hits across page views. Set to `0` to disable client-side caching. When JavaScript is disabled or an API request fails, the fragment renders a localized fallback link to the user or repository on GitHub.

#### api_url
*type: string*  
*default: `"https://api.github.com"`*

Optional GitHub API base URL override (for example a GitHub Enterprise API endpoint).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
