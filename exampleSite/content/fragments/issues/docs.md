+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `issues` fragment displays filtered repository issues across GitHub, GitLab, Codeberg, Forgejo, and Gitea, sorted by most recently updated (`updatedAt` descending), alongside a static **Open Issue** CTA button and a **View all issues** link below the list.

### Backend Dialects & Normalization

| Backend | Endpoint | Notes |
| --- | --- | --- |
| `github` | `<api_url>/repos/<owner>/<name>/issues?state=<state>&sort=updated&direction=desc&per_page=50` | Excludes items containing `pull_request` before slicing to `count`. |
| `gitlab` | `<api_url>/projects/<enc-repo>/issues?state=<opened\|closed\|all>&order_by=updated_at&sort=desc&with_labels_details=true&per_page=50` | Maps `open` → `opened`, uses `iid`, `web_url`, `user_notes_count`, and supports both `{name, color}` and bare string labels. |
| `codeberg` / `forgejo` / `gitea` | `<api_url>/repos/<owner>/<name>/issues?state=<state>&type=issues&sort=recentupdate&limit=50` | Uses `type=issues` (plus `pull_request` defense-in-depth) and applies case-insensitive logical **AND** label filtering on the fetched window. |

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

Optional Font Awesome icon class override for the CTA button and fallback link.

#### repo
*type: string* *(required)*

Target repository (`owner/name`, or `group/subgroup/repo` on GitLab).

#### state
*type: string*  
*default: `"open"`*

Issue state filter: `"open"` (`"opened"` is accepted as an alias), `"closed"`, or `"all"`.

#### labels
*type: array of strings*

Optional label names to filter by using logical **AND** semantics across all backends (an issue must carry every listed label).

#### count
*type: number*  
*default: `5`*

Maximum number of issues to display after filtering. Set to `0` to render the empty state with zero JavaScript shipped.

#### cache_ttl
*type: number*  
*default: `300`*

Cache lifetime in seconds (default 5 minutes) for `sessionStorage`. Raw unfiltered API payloads are cached per endpoint so multiple Forgejo fragments targeting the same repository with different labels share a single request. Set to `0` to disable client-side caching.

#### prepopulate
*type: boolean*  
*default: `true`*

When `true`, Hugo fetches issues best-effort at build time (`resources.GetRemote`), normalizes and filters them, and renders static HTML cards directly (no inline JSON `<script>`) alongside a snapshot date notice (`"Showing issues from {date}."`). Build-time requests send `Cache-Control: no-cache, no-store` so each build fetches fresh issue snapshots instead of reusing stale `caches.getresource` entries across builds (while still deduplicating identical endpoint calls within a build or `hugo server` session). Build failures are non-fatal.

#### live
*type: boolean*  
*default: `true`*

When `true`, `syna-issues.js` refreshes issues in the browser on page load (or after consent is granted on gated external APIs). While waiting for consent on a prepopulated fragment, SSR cards and static **Open Issue** / **View all issues** actions remain visible alongside a compact live-updates consent bar. If the live request fails, the SSR snapshot is preserved with a stale-data notice (`"Showing cached issues from {date} — live data unavailable."`). Set `live = false` to serve the build-time snapshot with zero browser network requests and zero JavaScript shipped.

#### new_issue_button
*type: boolean*  
*default: `true`*

Whether to render the static **Open Issue** CTA button below the list.

#### new_issue_text
*type: string*  
*default: i18n `codehosting.issues_new` ("Open Issue")*

Custom label for the **Open Issue** CTA button.

#### new_issue_template
*type: string*

Optional issue template query parameter appended to the new-issue URL (URL-encoded):
- **GitHub**: `?template=<filename>` (e.g. `bug_report.yml`)
- **GitLab**: `?issuable_template=<name>` (template name without `.md`, e.g. `Bug`)
- **Forgejo / Gitea / Codeberg**: `?template=<path>` (e.g. `.forgejo/issue_template/bug.yaml`)

#### button_color
*type: string*  
*default: `"primary"`*

Optional Bootstrap button color for the CTA button. Automatically switches to `btn-light` or `btn-dark` when it matches the fragment's background surface.

#### consent
*type: boolean, string, or table*  
*default: auto-gated for external `live = true` APIs*

Live requests (`live = true`) to external codehosting APIs are auto-gated by default; same-origin APIs remain ungated. When prepopulated issues are available (`prepopulate = true` and build-time fetch succeeded), SSR cards and static **Open Issue** / **View all issues** actions render immediately alongside a compact inline consent bar (`"Load live updates"` / `"Always allow {provider}"`) noting the snapshot date (in `provider = "custom"` mode, the snapshot notice is shown and live refresh is deferred until the external CMP activates the gated script). Revoking consent immediately restores the SSR snapshot and re-shows the consent bar. When `prepopulate = false` or the build-time fetch failed, the entire fragment is wrapped behind the full inline two-click consent facade. When `live = false`, static build-time SSR cards render immediately with zero consent facade and zero JavaScript shipped. Set `consent = false` to disable gating or pass a `[consent]` table (`enabled`, `category`, `service`, `provider`, `label`). See [Privacy & GDPR]({{< ref "../../docs/privacy" >}}).

### Self-Hosted Forgejo / Gitea CORS

Self-hosted Forgejo and Gitea instances disable CORS on `/api/v1` by default. Either enable CORS in `app.ini`:

```ini
[cors]
ENABLED = true
ALLOW_DOMAIN = *
```

or set `live = false` with `prepopulate = true` (and allow your forge hostname in `[security.http]` if customized).

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
