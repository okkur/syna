(function() {
  function escapeHtml(str) {
    return String(str == null ? '' : str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function safeUrl(url) {
    if (!url || typeof url !== 'string') {
      return '';
    }
    try {
      const parsed = new URL(url, window.location.origin);
      if (parsed.protocol === 'https:' || parsed.protocol === 'http:') {
        return parsed.href;
      }
    } catch (e) {
      return '';
    }
    return '';
  }

  function formatTpl(tpl, vars) {
    return String(tpl).replace(/\{(\w+)\}/g, (_, k) => (vars[k] != null ? vars[k] : ''));
  }

  function parseEventStrings(container) {
    const defaults = {
      push: 'Pushed {count}',
      push_branch: 'Pushed {count} to {ref}',
      commit: '{n} commit',
      commits: '{n} commits',
      changes: 'changes',
      pr: '{action} pull request',
      issue: '{action} issue',
      comment: 'Commented on {target}',
      release: 'Published release',
      create: 'Created {ref_type}',
      delete: 'Deleted {ref_type}',
      fork: 'Forked {repo}',
      watch: 'Starred {repo}',
      repository: 'repository',
      issue_noun: 'issue',
    };
    const raw = container && container.getAttribute('data-i18n-events');
    if (!raw) return defaults;
    try {
      const parsed = JSON.parse(raw);
      return (parsed && typeof parsed === 'object') ? Object.assign({}, defaults, parsed) : defaults;
    } catch (e) {
      return defaults;
    }
  }

  function formatEvent(ev, strings) {
    const t = strings || parseEventStrings(null);
    const type = ev.type || 'Event';
    const payload = ev.payload || {};
    const repoName = (ev.repo && ev.repo.name) ? ev.repo.name : '';
    const repoUrl = repoName ? `https://github.com/${repoName}` : '';

    switch (type) {
      case 'PushEvent': {
        const ref = (payload.ref || '').replace(/^refs\/heads\//, '');
        const commits = Array.isArray(payload.commits) ? payload.commits.length : (payload.size || 0);
        const countLabel = commits > 0
          ? formatTpl(commits === 1 ? t.commit : t.commits, { n: commits })
          : t.changes;
        return {
          icon: 'fas fa-code-branch',
          summary: ref
            ? formatTpl(t.push_branch, { count: countLabel, ref })
            : formatTpl(t.push, { count: countLabel }),
          url: repoUrl,
        };
      }
      case 'PullRequestEvent': {
        const pr = payload.pull_request || {};
        const action = payload.action || 'updated';
        const capAction = action.charAt(0).toUpperCase() + action.slice(1);
        const num = pr.number ? ` #${pr.number}` : '';
        const title = pr.title ? `: ${pr.title}` : '';
        return {
          icon: 'fas fa-code-branch',
          summary: `${formatTpl(t.pr, { action: capAction })}${num}${title}`,
          url: safeUrl(pr.html_url) || repoUrl,
        };
      }
      case 'IssuesEvent': {
        const issue = payload.issue || {};
        const action = payload.action || 'updated';
        const capAction = action.charAt(0).toUpperCase() + action.slice(1);
        const num = issue.number ? ` #${issue.number}` : '';
        const title = issue.title ? `: ${issue.title}` : '';
        return {
          icon: 'fas fa-exclamation-circle',
          summary: `${formatTpl(t.issue, { action: capAction })}${num}${title}`,
          url: safeUrl(issue.html_url) || repoUrl,
        };
      }
      case 'IssueCommentEvent': {
        const issue = payload.issue || {};
        const target = issue.number ? `#${issue.number}` : t.issue_noun;
        return {
          icon: 'far fa-comment',
          summary: formatTpl(t.comment, { target }),
          url: safeUrl((payload.comment && payload.comment.html_url) || issue.html_url) || repoUrl,
        };
      }
      case 'ReleaseEvent': {
        const rel = payload.release || {};
        const tag = rel.tag_name || rel.name || '';
        return {
          icon: 'fas fa-tag',
          summary: `${t.release}${tag ? ` ${tag}` : ''}`,
          url: safeUrl(rel.html_url) || repoUrl,
        };
      }
      case 'CreateEvent': {
        const refType = payload.ref_type || 'branch';
        const ref = payload.ref ? ` ${payload.ref}` : '';
        return {
          icon: 'fas fa-plus-circle',
          summary: `${formatTpl(t.create, { ref_type: refType })}${ref}`,
          url: repoUrl,
        };
      }
      case 'DeleteEvent': {
        const refType = payload.ref_type || 'branch';
        const ref = payload.ref ? ` ${payload.ref}` : '';
        return {
          icon: 'fas fa-trash-alt',
          summary: `${formatTpl(t.delete, { ref_type: refType })}${ref}`,
          url: repoUrl,
        };
      }
      case 'ForkEvent': {
        const forkee = payload.forkee || {};
        return {
          icon: 'fas fa-code-branch',
          summary: formatTpl(t.fork, { repo: repoName || t.repository }),
          url: safeUrl(forkee.html_url) || repoUrl,
        };
      }
      case 'WatchEvent':
        return {
          icon: 'far fa-star',
          summary: formatTpl(t.watch, { repo: repoName || t.repository }),
          url: repoUrl,
        };
      default:
        return {
          icon: 'fab fa-github',
          summary: type.replace(/Event$/, ''),
          url: repoUrl,
        };
    }
  }

  function renderEvents(container, events, allowlist, count) {
    let list = Array.isArray(events)
      ? events.filter((ev) => ev && typeof ev === 'object')
      : [];
    if (allowlist.length > 0) {
      list = list.filter((ev) => allowlist.indexOf(ev.type) !== -1);
    }
    list = list.slice(0, count);

    if (list.length === 0) {
      const emptyMsg = container.getAttribute('data-i18n-empty') || 'No recent GitHub activity found.';
      container.innerHTML = `<p class="github-events__empty mb-0">${escapeHtml(emptyMsg)}</p>`;
      return;
    }

    const eventStrings = parseEventStrings(container);
    const cards = list.map((ev) => {
      const info = formatEvent(ev, eventStrings);
      const actor = (ev.actor && (ev.actor.display_login || ev.actor.login)) || '';
      const avatar = ev.actor && safeUrl(ev.actor.avatar_url);
      const repoName = (ev.repo && ev.repo.name) || '';
      const dateStr = ev.created_at ? String(ev.created_at).slice(0, 10) : '';
      const targetUrl = safeUrl(info.url);

      const avatarHtml = avatar
        ? `<img src="${escapeHtml(avatar)}" alt="${escapeHtml(actor)}" class="github-event-card__avatar rounded-circle mr-3" width="32" height="32" loading="lazy">`
        : '';
      const summaryHtml = targetUrl
        ? `<a href="${escapeHtml(targetUrl)}" target="_blank" rel="noopener noreferrer" class="font-weight-bold ignore-color-change">${escapeHtml(info.summary)}</a>`
        : `<span class="font-weight-bold">${escapeHtml(info.summary)}</span>`;

      return (
        `<div class="card github-event-card">` +
          `<div class="card-body d-flex align-items-start">` +
            avatarHtml +
            `<div class="flex-grow-1">` +
              `<div class="d-flex justify-content-between align-items-baseline flex-wrap">` +
                `<div><i class="${escapeHtml(info.icon)} mr-2" aria-hidden="true"></i>${summaryHtml}</div>` +
                (dateStr ? `<small class="text-muted ml-2">${escapeHtml(dateStr)}</small>` : '') +
              `</div>` +
              `<div class="github-event-card__meta text-muted mt-1">` +
                (actor ? `<span>@${escapeHtml(actor)}</span>` : '') +
                (actor && repoName ? ` · ` : '') +
                (repoName ? `<span>${escapeHtml(repoName)}</span>` : '') +
              `</div>` +
            `</div>` +
          `</div>` +
        `</div>`
      );
    }).join('');

    container.innerHTML = `<div class="github-events__list">${cards}</div>`;
  }

  function renderError(container) {
    const errorMsg = container.getAttribute('data-i18n-error') || 'Unable to load GitHub activity right now.';
    const fallbackUrl = safeUrl(container.getAttribute('data-fallback-url'));
    const linkHtml = fallbackUrl
      ? ` <a href="${escapeHtml(fallbackUrl)}" target="_blank" rel="noopener noreferrer" class="font-weight-bold">GitHub</a>`
      : '';
    container.innerHTML = `<p class="github-events__error mb-0">${escapeHtml(errorMsg)}${linkHtml}</p>`;
  }

  function readCache(cacheKey, ttlSeconds) {
    if (ttlSeconds <= 0) {
      return null;
    }
    try {
      const raw = window.sessionStorage.getItem(cacheKey);
      if (!raw) {
        return null;
      }
      const parsed = JSON.parse(raw);
      if (parsed && typeof parsed.ts === 'number' && (Date.now() - parsed.ts) < ttlSeconds * 1000) {
        return parsed.data;
      }
    } catch (e) {
      return null;
    }
    return null;
  }

  function writeCache(cacheKey, ttlSeconds, data) {
    if (ttlSeconds <= 0) {
      return;
    }
    try {
      window.sessionStorage.setItem(cacheKey, JSON.stringify({ ts: Date.now(), data }));
    } catch (e) {
      // Ignore storage quota or security errors
    }
  }

  const inFlightRequests = new Map();

  function initGitHubEvents() {
    const containers = document.querySelectorAll('[data-github-events]');
    containers.forEach((container) => {
      const apiUrl = (container.getAttribute('data-api-url') || 'https://api.github.com').replace(/\/$/, '');
      const user = container.getAttribute('data-user') || '';
      const repo = container.getAttribute('data-repo') || '';
      const rawCount = container.getAttribute('data-count');
      const parsedCount = rawCount === null || rawCount === '' ? NaN : parseInt(rawCount, 10);
      const count = Number.isNaN(parsedCount) ? 5 : Math.max(0, parsedCount);
      const cacheTtl = Math.max(0, parseInt(container.getAttribute('data-cache-ttl') || '300', 10) || 0);
      const allowlistRaw = container.getAttribute('data-allowlist') || '';
      const allowlist = allowlistRaw
        ? allowlistRaw.split(',').map((s) => s.trim()).filter(Boolean)
        : [];

      let endpoint = '';
      if (repo) {
        const cleanRepo = repo.split('/').map((s) => encodeURIComponent(s)).join('/');
        endpoint = `${apiUrl}/repos/${cleanRepo}/events?per_page=30`;
      } else if (user) {
        endpoint = `${apiUrl}/users/${encodeURIComponent(user)}/events/public?per_page=30`;
      } else {
        renderError(container);
        return;
      }

      const cacheKey = `syna-gh-events:${endpoint}`;
      const cached = readCache(cacheKey, cacheTtl);
      if (cached) {
        renderEvents(container, cached, allowlist, count);
        return;
      }

      let req = inFlightRequests.get(endpoint);
      if (!req) {
        req = fetch(endpoint, { headers: { Accept: 'application/vnd.github+json' } })
          .then((res) => {
            if (!res.ok) {
              throw new Error(`HTTP ${res.status}`);
            }
            return res.json();
          })
          .then((data) => {
            if (!Array.isArray(data)) {
              throw new Error('Invalid events payload');
            }
            writeCache(cacheKey, cacheTtl, data);
            return data;
          })
          .finally(() => {
            inFlightRequests.delete(endpoint);
          });
        inFlightRequests.set(endpoint, req);
      }

      req
        .then((data) => {
          renderEvents(container, data, allowlist, count);
        })
        .catch(() => {
          renderError(container);
        });
    });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initGitHubEvents);
  } else {
    initGitHubEvents();
  }
})();
