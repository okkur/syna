+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `events` fragment displays recent public activity across GitHub, GitLab, Codeberg, Forgejo, and Gitea using a normalized event taxonomy.

### Normalized Event Categories

Use canonical lowercase categories in `allowlist` (`"mr"` is accepted as an alias for `"pr"`):

| Category | GitHub | GitLab | Forgejo / Gitea / Codeberg |
| --- | --- | --- | --- |
| `push` | `PushEvent` | `push_data` branch push | `commit_repo`, `mirror_sync_push` |
| `pr` (`mr`) | `PullRequestEvent` | `MergeRequest` | `*_pull_request` |
| `issue` | `IssuesEvent` | `Issue`, `WorkItem` | `create_issue`, `close_issue`, `reopen_issue` |
| `comment` | `IssueCommentEvent`, `PullRequestReviewCommentEvent`, `CommitCommentEvent` | `Note`, `DiffNote`, `DiscussionNote` | `comment_issue`, `comment_pull` |
| `release` | `ReleaseEvent` | `Release` or tag push | `publish_release`, `push_tag` |
| `create` | `CreateEvent` | `created` action / push | `create_repo`, `mirror_sync_create` |
| `delete` | `DeleteEvent` | `removed` push action | `delete_branch`, `delete_tag`, `mirror_sync_delete` |
| `fork` | `ForkEvent` | `forked` action | `transfer_repo` |
| `star` | `WatchEvent` | *(not emitted)* | `star_repo` |

### Push Event Details & Timestamps

With zero extra API requests, `push` events render:

- **Direct diff/commit links**: GitHub (`/compare/<before>...<head>` or `/commit/<head>`), GitLab (`/-/compare/<commit_from>...<commit_to>` or `/-/commit/<commit_to>`), and Forgejo/Gitea/Codeberg (`CompareURL` or `/commit/<sha>`), rejecting non-HTTP(S) and unsafe relative URLs.
- **Short SHA / range badge**: Monospace badge showing `<before7>…<head7>` (or `<head7>` for single/initial pushes) when valid non-zero commit SHAs are present.
- **Commit subject excerpt**: First non-empty line of the commit message whenever included in the payload (GitLab `push_data.commit_title`, Forgejo/Gitea/Codeberg `HeadCommit.Message` / `Commits[0].Message`, and GitHub `payload.commits`). When commit count is omitted (as in GitHub's slim `PushEvent` payload), the summary reads `"Pushed to <ref>"` (`codehosting.events.push_ref`) instead of `"Pushed changes to <ref>"`.
- **UTC minute-precision timestamps**: Events with a time component display `YYYY-MM-DD HH:MM` in UTC wrapped in `<time datetime="YYYY-MM-DDTHH:MM:SSZ" title="YYYY-MM-DD HH:MM UTC">`. Date-only timestamps display `YYYY-MM-DD`.

### Variables

#### backend
*type: string*  
*default: `"github"`*

Codehosting API dialect (`github`, `gitlab`, `codeberg`, `forgejo`, or `gitea`).

#### base_url
*type: string*

Web root URL of the forge instance. Optional for `github`, `gitlab`, and `codeberg`; required for `forgejo` and `gitea`.

#### api_url
*type: string*

Optional API base URL override.

#### icon
*type: string*

Optional Font Awesome icon class override for fallback links and generic events.

#### repo / user / org
*type: string*

Target repository (`owner/name`, or `group/subgroup/repo` on GitLab), user, or organization. On GitLab, `org` is unsupported by the REST v4 events API (use `user` or `repo`). On Forgejo/Gitea/Codeberg, `repo = "owner/name"` fetches the latest 50 owner events (`/users/<owner>/activities/feeds?limit=50`) and filters client-side by repository name.

#### count
*type: number*  
*default: `5`*

Maximum number of events to display after filtering. Events are stably sorted newest-first by timestamp before applying `count` (with ties and missing/invalid timestamps preserving API order, and invalid/missing timestamps placed last).

#### cache_ttl
*type: number*  
*default: `300`*

Cache lifetime in seconds (default 5 minutes) for `sessionStorage`. Set to `0` to disable client-side caching.

#### prepopulate
*type: boolean*  
*default: `true`*

When `true`, Hugo fetches the API best-effort during build time (`resources.GetRemote`), filters and slices down to `count` slimmed items, and renders them directly into static HTML (including for `disable_js = true`, `<noscript>`, and pre-JS initial paint) alongside a cached-snapshot staleness date notice. Build-time requests send `Cache-Control: no-cache, no-store` so each build fetches fresh activity instead of reusing stale `caches.getresource` entries across builds (while still deduplicating identical endpoint calls within a build or `hugo server` session). When JavaScript is enabled, the slimmed JSON payload is also embedded so cards stay visible if live requests fail or while waiting for consent. When `[params.privacy] self_host_media = true` (default), external actor `avatar_url` images are downloaded, resized to `64×64` for raster formats, and self-hosted at build time so snapshot cards render avatars with zero external browser requests (fetch failures and non-image responses are silently stripped). When `self_host_media = false` and gating applies, external avatars are stripped. Build failures are non-fatal (offline builds simply skip prepopulation).

#### live
*type: boolean*  
*default: `true`*

When `true`, `syna-events.js` refreshes events in the browser on page load (or after consent is granted on gated external APIs). While waiting for consent on a prepopulated fragment, the cached snapshot remains visible with a compact live-updates consent bar. If a live request fails (rate limit, offline, or blocked CORS) and prepopulated items exist, the fragment keeps showing those items alongside a stale-data notice (`"Showing cached activity from {date} — live data unavailable."`). Set `live = false` on self-hosted Forgejo/Gitea instances without CORS enabled to serve the build-time snapshot with a cached-date notice and zero browser network requests.

#### allowlist
*type: array of strings*

Optional list of normalized event categories to include.

#### consent
*type: boolean, string, or table*  
*default: auto-gated for external `live = true` APIs*

Live requests (`live = true`) to external codehosting APIs are auto-gated by default; same-origin APIs remain ungated. When prepopulated items are available (`prepopulate = true` and build-time fetch succeeded), cards render immediately alongside a compact inline consent bar (`"Load live updates"` / `"Always allow {provider}"`) noting the snapshot date (in `provider = "custom"` mode, the cached-date notice is shown and live refresh is deferred until the external CMP activates the gated script). With `[params.privacy] self_host_media = true` (default), prepopulated actor avatars are self-hosted at build time and remain visible with zero external browser requests; when `self_host_media = false` or fetching fails, external avatars are stripped while gated. Revoking consent immediately restores the prepopulated cards (keeping same-origin/self-hosted avatars and stripping external ones) and re-shows the consent bar. When `prepopulate = false` or the build-time fetch failed, the entire fragment is wrapped behind the full inline two-click consent facade. When `live = false`, the build-time snapshot renders directly without a consent wall (self-hosting or stripping external `avatar_url` images per `self_host_media` and gating). Set `consent = false` to disable gating or pass a `[consent]` table (`enabled`, `category`, `service`, `provider`, `label`). See [Privacy & GDPR]({{< ref "../../docs/privacy" >}}).

### Self-Hosted Forgejo / Gitea CORS

Self-hosted Forgejo and Gitea instances disable CORS on `/api/v1` by default. Either enable CORS in `app.ini`:

```ini
[cors]
ENABLED = true
ALLOW_DOMAIN = *
```

or set `live = false` with `prepopulate = true` (and allow your forge hostname in `[security.http]` if customized).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
