import { escapeHtml, safeUrl, formatTpl, readCache, writeCache } from './helpers/codehosting';

const DEFAULT_EVENT_STRINGS = {
  push: 'Pushed {count}',
  push_branch: 'Pushed {count} to {ref}',
  push_ref: 'Pushed to {ref}',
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
  star: 'Starred {repo}',
  repository: 'repository',
  issue_noun: 'issue',
};

function parseEventStrings(container) {
  const raw = container && container.getAttribute('data-i18n-events');
  if (!raw) return DEFAULT_EVENT_STRINGS;
  try {
    const parsed = JSON.parse(raw);
    return (parsed && typeof parsed === 'object')
      ? Object.assign({}, DEFAULT_EVENT_STRINGS, parsed)
      : DEFAULT_EVENT_STRINGS;
  } catch (e) {
    return DEFAULT_EVENT_STRINGS;
  }
}

function cap(str) {
  const s = String(str || 'updated');
  return s.charAt(0).toUpperCase() + s.slice(1);
}

function countLabel(n, t) {
  const num = Number(n) || 0;
  return num > 0
    ? formatTpl(num === 1 ? t.commit : t.commits, { n: num })
    : t.changes;
}

function stripHeads(ref) {
  return String(ref || '').replace(/^refs\/(heads|tags)\//, '');
}

function validSha(raw) {
  if (raw == null) return '';
  const s = String(raw).trim().toLowerCase();
  if (!/^[0-9a-f]{4,64}$/.test(s) || /^0+$/.test(s)) return '';
  return s;
}

function formatShaBadge(before, head) {
  if (before && head && before !== head) {
    return `${before.slice(0, 7)}\u2026${head.slice(0, 7)}`;
  }
  return head ? head.slice(0, 7) : '';
}

function firstLine(raw) {
  if (raw == null) return '';
  const s = String(raw).replace(/\r\n/g, '\n').replace(/\r/g, '\n').replace(/^\s+/, '');
  return s.split('\n')[0].trim();
}

function formatPushSummary(commits, ref, t) {
  const num = Number(commits) || 0;
  if (num > 0) {
    const label = countLabel(num, t);
    return ref
      ? formatTpl(t.push_branch, { count: label, ref })
      : formatTpl(t.push, { count: label });
  }
  if (ref) {
    return formatTpl(t.push_ref, { ref });
  }
  return formatTpl(t.push, { count: t.changes });
}

function safeCompareUrl(raw, webUrl) {
  if (raw == null) return '';
  const s = String(raw).trim();
  if (!s || /\s/.test(s)) return '';
  if (/^https?:\/\//i.test(s)) {
    return safeUrl(s);
  }
  if (webUrl && /^https?:\/\//i.test(webUrl) && !s.startsWith('//') && !/^[^/:]*:/.test(s)) {
    return safeUrl(`${webUrl}/${s.replace(/^\/+/, '')}`);
  }
  return '';
}

function pad2(n) {
  return String(n).padStart(2, '0');
}

function parseEventTimestamp(raw) {
  if (raw == null) return { ms: null, date: '', timestamp: '', dateTitle: '' };
  const s = String(raw).trim();
  const m = s.match(/^(\d{4})-(\d{2})-(\d{2})(?:[T ](\d{2}):(\d{2})(?::(\d{2})(\.\d+)?)?(Z|[+-]\d{2}:?\d{2})?)?$/i);
  if (!m) return { ms: null, date: '', timestamp: '', dateTitle: '' };
  const yr = Number(m[1]);
  const mo = Number(m[2]);
  const da = Number(m[3]);
  const check = new Date(Date.UTC(yr, mo - 1, da));
  if (check.getUTCFullYear() !== yr || check.getUTCMonth() !== mo - 1 || check.getUTCDate() !== da) {
    return { ms: null, date: '', timestamp: '', dateTitle: '' };
  }
  if (m[4] != null) {
    const hr = Number(m[4]);
    const mi = Number(m[5]);
    const sc = m[6] != null ? Number(m[6]) : 0;
    if (hr > 23 || mi > 59 || sc > 59) return { ms: null, date: '', timestamp: '', dateTitle: '' };
    const sec = m[6] != null ? m[6] : '00';
    const frac = m[7] || '';
    let tz = m[8] ? m[8].toUpperCase() : 'Z';
    if (/^[+-]\d{4}$/.test(tz)) {
      tz = `${tz.slice(0, 3)}:${tz.slice(3)}`;
    }
    const iso = `${m[1]}-${m[2]}-${m[3]}T${m[4]}:${m[5]}:${sec}${frac}${tz}`;
    const ms = Date.parse(iso);
    if (Number.isNaN(ms)) return { ms: null, date: '', timestamp: '', dateTitle: '' };
    const d = new Date(ms);
    const ymd = `${d.getUTCFullYear()}-${pad2(d.getUTCMonth() + 1)}-${pad2(d.getUTCDate())}`;
    const hm = `${pad2(d.getUTCHours())}:${pad2(d.getUTCMinutes())}`;
    const hms = `${hm}:${pad2(d.getUTCSeconds())}`;
    return {
      ms,
      date: `${ymd} ${hm}`,
      timestamp: `${ymd}T${hms}Z`,
      dateTitle: `${ymd} ${hm} UTC`,
    };
  }
  const ymd = `${m[1]}-${m[2]}-${m[3]}`;
  const ms = Date.parse(`${ymd}T00:00:00Z`);
  if (Number.isNaN(ms)) return { ms: null, date: '', timestamp: '', dateTitle: '' };
  return { ms, date: ymd, timestamp: ymd, dateTitle: '' };
}

function normalizeGitHubEvent(ev, ctx, t) {
  const type = ev.type || 'Event';
  const payload = ev.payload || {};
  const repoName = (ev.repo && ev.repo.name) ? ev.repo.name : '';
  const repoUrl = repoName && ctx.webUrl ? `${ctx.webUrl}/${repoName}` : '';
  const actor = (ev.actor && (ev.actor.display_login || ev.actor.login)) || '';
  const avatar = ev.actor && safeUrl(ev.actor.avatar_url);
  const tsInfo = parseEventTimestamp(ev.created_at);
  const { date, timestamp, dateTitle } = tsInfo;
  const ts = tsInfo.ms;

  let category = 'other';
  let icon = ctx.defaultIcon || 'fab fa-github';
  let summary = type.replace(/Event$/, '');
  let url = repoUrl;
  let sha = '';
  let detail = '';

  switch (type) {
    case 'PushEvent': {
      category = 'push';
      icon = 'fas fa-code-branch';
      const ref = stripHeads(payload.ref);
      const commits = Array.isArray(payload.commits)
        ? payload.commits.length
        : (payload.commits_count != null ? payload.commits_count : (payload.size || 0));
      summary = formatPushSummary(commits, ref, t);
      const before = validSha(payload.before);
      let head = validSha(payload.head);
      if (Array.isArray(payload.commits)) {
        for (let i = payload.commits.length - 1; i >= 0; i--) {
          const c = payload.commits[i];
          if (!c || typeof c !== 'object') continue;
          if (!head) head = validSha(c.sha);
          if (!detail) detail = firstLine(c.message);
          if (head && detail) break;
        }
      }
      if (!detail && payload.commit_message) {
        detail = firstLine(payload.commit_message);
      }
      sha = formatShaBadge(before, head);
      if (repoUrl) {
        if (before && head && before !== head) {
          url = `${repoUrl}/compare/${before}...${head}`;
        } else if (head) {
          url = `${repoUrl}/commit/${head}`;
        }
      }
      break;
    }
    case 'PullRequestEvent': {
      category = 'pr';
      icon = 'fas fa-code-branch';
      const pr = payload.pull_request || {};
      const num = pr.number ? ` #${pr.number}` : '';
      const title = pr.title ? `: ${pr.title}` : '';
      summary = `${formatTpl(t.pr, { action: cap(payload.action) })}${num}${title}`;
      url = safeUrl(pr.html_url) || repoUrl;
      break;
    }
    case 'IssuesEvent': {
      category = 'issue';
      icon = 'fas fa-exclamation-circle';
      const issue = payload.issue || {};
      const num = issue.number ? ` #${issue.number}` : '';
      const title = issue.title ? `: ${issue.title}` : '';
      summary = `${formatTpl(t.issue, { action: cap(payload.action) })}${num}${title}`;
      url = safeUrl(issue.html_url) || repoUrl;
      break;
    }
    case 'IssueCommentEvent':
    case 'PullRequestReviewCommentEvent':
    case 'CommitCommentEvent': {
      category = 'comment';
      icon = 'far fa-comment';
      const issue = payload.issue || {};
      const target = issue.number ? `#${issue.number}` : t.issue_noun;
      summary = formatTpl(t.comment, { target });
      url = safeUrl(payload.comment && payload.comment.html_url) || safeUrl(issue.html_url) || repoUrl;
      break;
    }
    case 'ReleaseEvent': {
      category = 'release';
      icon = 'fas fa-tag';
      const rel = payload.release || {};
      const tag = rel.tag_name || rel.name || '';
      summary = `${t.release}${tag ? ` ${tag}` : ''}`;
      url = safeUrl(rel.html_url) || repoUrl;
      break;
    }
    case 'CreateEvent': {
      category = 'create';
      icon = 'fas fa-plus-circle';
      const refType = payload.ref_type || 'branch';
      const ref = payload.ref ? ` ${payload.ref}` : '';
      summary = `${formatTpl(t.create, { ref_type: refType })}${ref}`;
      break;
    }
    case 'DeleteEvent': {
      category = 'delete';
      icon = 'fas fa-trash-alt';
      const refType = payload.ref_type || 'branch';
      const ref = payload.ref ? ` ${payload.ref}` : '';
      summary = `${formatTpl(t.delete, { ref_type: refType })}${ref}`;
      break;
    }
    case 'ForkEvent': {
      category = 'fork';
      icon = 'fas fa-code-branch';
      const forkee = payload.forkee || {};
      summary = formatTpl(t.fork, { repo: repoName || t.repository });
      url = safeUrl(forkee.html_url) || repoUrl;
      break;
    }
    case 'WatchEvent': {
      category = 'star';
      icon = 'far fa-star';
      summary = formatTpl(t.star, { repo: repoName || t.repository });
      break;
    }
    default:
      break;
  }

  return { category, icon, summary, url, actor, avatar, repo: repoName, date, timestamp, dateTitle, sha, detail, ts };
}

function normalizeGitLabEvent(ev, ctx, t) {
  const action = String(ev.action_name || '').toLowerCase();
  const tt = ev.target_type || '';
  const pd = (ev.push_data && typeof ev.push_data === 'object' && Object.keys(ev.push_data).length > 0) ? ev.push_data : null;
  const authorObj = (ev.author && typeof ev.author === 'object') ? ev.author : {};
  const actor = authorObj.username || ev.author_username || '';
  const avatar = safeUrl(authorObj.avatar_url);
  const repoName = ctx.repo || '';
  const repoUrl = repoName && ctx.webUrl ? `${ctx.webUrl}/${repoName}` : (ctx.fallbackUrl || '');
  const tsInfo = parseEventTimestamp(ev.created_at);
  const { date, timestamp, dateTitle } = tsInfo;
  const ts = tsInfo.ms;
  const iid = ev.target_iid ? ` #${ev.target_iid}` : '';
  const title = ev.target_title ? `: ${ev.target_title}` : '';

  let category = 'other';
  let icon = ctx.defaultIcon || 'fab fa-gitlab';
  let summary = ev.action_name || tt || 'Event';
  let url = repoUrl;
  let sha = '';
  let detail = '';

  if (pd) {
    const pdRefType = String(pd.ref_type || 'branch').toLowerCase();
    const pdAction = String(pd.action || 'pushed').toLowerCase();
    const ref = stripHeads(pd.ref);
    if (pdAction === 'removed') {
      category = 'delete';
      icon = 'fas fa-trash-alt';
      summary = `${formatTpl(t.delete, { ref_type: pdRefType })}${ref ? ` ${ref}` : ''}`;
    } else if (pdRefType === 'tag' && pdAction === 'pushed') {
      category = 'release';
      icon = 'fas fa-tag';
      summary = `${t.release}${ref ? ` ${ref}` : ''}`;
      if (repoUrl && ref) url = `${repoUrl}/-/tags/${encodeURIComponent(ref)}`;
    } else if (pdAction === 'created') {
      category = 'create';
      icon = 'fas fa-plus-circle';
      summary = `${formatTpl(t.create, { ref_type: pdRefType })}${ref ? ` ${ref}` : ''}`;
    } else {
      category = 'push';
      icon = 'fas fa-code-branch';
      summary = formatPushSummary(pd.commit_count || 0, ref, t);
      const before = validSha(pd.commit_from);
      const head = validSha(pd.commit_to);
      detail = firstLine(pd.commit_title);
      sha = formatShaBadge(before, head);
      if (repoUrl) {
        if (before && head && before !== head) {
          url = `${repoUrl}/-/compare/${before}...${head}`;
        } else if (head) {
          url = `${repoUrl}/-/commit/${head}`;
        }
      }
    }
  } else if (tt === 'MergeRequest') {
    category = 'pr';
    icon = 'fas fa-code-branch';
    const act = action === 'accepted' ? 'merged' : (action || 'updated');
    summary = `${formatTpl(t.pr, { action: cap(act) })}${iid}${title}`;
    if (repoUrl && ev.target_iid) url = `${repoUrl}/-/merge_requests/${ev.target_iid}`;
  } else if (tt === 'Issue' || tt === 'WorkItem') {
    category = 'issue';
    icon = 'fas fa-exclamation-circle';
    summary = `${formatTpl(t.issue, { action: cap(action || 'updated') })}${iid}${title}`;
    if (repoUrl && ev.target_iid) url = `${repoUrl}/-/issues/${ev.target_iid}`;
  } else if (tt === 'Note' || tt === 'DiffNote' || tt === 'DiscussionNote') {
    category = 'comment';
    icon = 'far fa-comment';
    const note = ev.note || {};
    const target = note.noteable_iid ? `#${note.noteable_iid}` : (ev.target_iid ? `#${ev.target_iid}` : t.issue_noun);
    summary = formatTpl(t.comment, { target });
  } else if (tt === 'Release') {
    category = 'release';
    icon = 'fas fa-tag';
    summary = `${t.release}${ev.target_title ? ` ${ev.target_title}` : ''}`;
  } else if (action === 'forked') {
    category = 'fork';
    icon = 'fas fa-code-branch';
    summary = formatTpl(t.fork, { repo: repoName || t.repository });
  } else if (action === 'created') {
    category = 'create';
    icon = 'fas fa-plus-circle';
    summary = formatTpl(t.create, { ref_type: tt ? tt.toLowerCase() : t.repository });
  }

  return { category, icon, summary, url, actor, avatar, repo: repoName, date, timestamp, dateTitle, sha, detail, ts };
}

function parseForgejoContent(content) {
  if (!content || typeof content !== 'string') return null;
  const trimmed = content.trim();
  if (!trimmed.startsWith('{')) return null;
  try {
    return JSON.parse(trimmed);
  } catch (e) {
    return null;
  }
}

function normalizeForgejoEvent(ev, ctx, t) {
  const op = String(ev.op_type || '').toLowerCase();
  const repoObj = (ev.repo && typeof ev.repo === 'object') ? ev.repo : {};
  const repoName = repoObj.full_name || '';
  const repoUrl = safeUrl(repoObj.html_url) || (repoName && ctx.webUrl ? `${ctx.webUrl}/${repoName}` : '');
  const userObj = (ev.act_user && typeof ev.act_user === 'object') ? ev.act_user : {};
  const actor = userObj.login || '';
  const avatar = safeUrl(userObj.avatar_url);
  const tsInfo = parseEventTimestamp(ev.created);
  const { date, timestamp, dateTitle } = tsInfo;
  const ts = tsInfo.ms;
  const ref = stripHeads(ev.ref_name);
  const parsedContent = parseForgejoContent(ev.content);

  let category = 'other';
  let icon = ctx.defaultIcon || 'fab fa-git-alt';
  let summary = op.replace(/_/g, ' ') || 'Event';
  let url = repoUrl;
  let sha = '';
  let detail = '';

  if (op === 'commit_repo' || op === 'mirror_sync_push') {
    category = 'push';
    icon = 'fas fa-code-branch';
    let commits = 0;
    let before = '';
    let head = '';
    let compareUrl = '';
    if (parsedContent && typeof parsedContent === 'object') {
      if (typeof parsedContent.Len === 'number') commits = parsedContent.Len;
      else if (Array.isArray(parsedContent.Commits)) commits = parsedContent.Commits.length;
      const hc = (parsedContent.HeadCommit && typeof parsedContent.HeadCommit === 'object')
        ? parsedContent.HeadCommit
        : (Array.isArray(parsedContent.Commits) && parsedContent.Commits[0] && typeof parsedContent.Commits[0] === 'object' ? parsedContent.Commits[0] : null);
      if (hc) {
        head = validSha(hc.Sha1 != null ? hc.Sha1 : hc.id);
        detail = firstLine(hc.Message != null ? hc.Message : hc.message);
      }
      compareUrl = safeCompareUrl(parsedContent.CompareURL, ctx.webUrl);
      if (compareUrl) {
        const cm = compareUrl.match(/\/compare\/([0-9a-f]{4,64})\.\.\.?([0-9a-f]{4,64})(?:[?#].*)?$/i);
        if (cm) {
          before = validSha(cm[1]);
          if (!head) head = validSha(cm[2]);
        }
      }
    }
    summary = formatPushSummary(commits, ref, t);
    sha = formatShaBadge(before, head);
    if (compareUrl) {
      url = compareUrl;
    } else if (repoUrl && head) {
      url = `${repoUrl}/commit/${head}`;
    }
  } else if (
    op === 'create_pull_request' || op === 'merge_pull_request' ||
    op === 'close_pull_request' || op === 'reopen_pull_request' ||
    op === 'approve_pull_request' || op === 'reject_pull_request' ||
    op === 'auto_merge_pull_request'
  ) {
    category = 'pr';
    icon = 'fas fa-code-branch';
    const actMap = {
      create_pull_request: 'Opened',
      merge_pull_request: 'Merged',
      close_pull_request: 'Closed',
      reopen_pull_request: 'Reopened',
      approve_pull_request: 'Approved',
      reject_pull_request: 'Rejected',
      auto_merge_pull_request: 'Updated',
    };
    const parts = typeof ev.content === 'string' ? ev.content.split('|') : [];
    const num = parts[0] && /^\d+$/.test(parts[0].trim()) ? ` #${parts[0].trim()}` : '';
    const rawTitle = parts[1] ? parts[1].trim() : '';
    const title = rawTitle ? `: ${rawTitle}` : '';
    summary = `${formatTpl(t.pr, { action: actMap[op] || 'Updated' })}${num}${title}`;
    if (repoUrl && num) url = `${repoUrl}/pulls/${num.slice(2)}`;
  } else if (op === 'create_issue' || op === 'close_issue' || op === 'reopen_issue') {
    category = 'issue';
    icon = 'fas fa-exclamation-circle';
    const actMap = { create_issue: 'Opened', close_issue: 'Closed', reopen_issue: 'Reopened' };
    const parts = typeof ev.content === 'string' ? ev.content.split('|') : [];
    const num = parts[0] && /^\d+$/.test(parts[0].trim()) ? ` #${parts[0].trim()}` : '';
    const rawTitle = parts[1] ? parts[1].trim() : '';
    const title = rawTitle ? `: ${rawTitle}` : '';
    summary = `${formatTpl(t.issue, { action: actMap[op] || 'Updated' })}${num}${title}`;
    if (repoUrl && num) url = `${repoUrl}/issues/${num.slice(2)}`;
  } else if (op === 'comment_issue' || op === 'comment_pull') {
    category = 'comment';
    icon = 'far fa-comment';
    const parts = typeof ev.content === 'string' ? ev.content.split('|') : [];
    const target = parts[0] && /^\d+$/.test(parts[0].trim()) ? `#${parts[0].trim()}` : t.issue_noun;
    summary = formatTpl(t.comment, { target });
  } else if (op === 'publish_release' || op === 'push_tag') {
    category = 'release';
    icon = 'fas fa-tag';
    const tag = ref || (typeof ev.content === 'string' ? ev.content.split('|')[0].trim() : '');
    summary = `${t.release}${tag ? ` ${tag}` : ''}`;
  } else if (op === 'create_repo' || op === 'mirror_sync_create') {
    category = 'create';
    icon = 'fas fa-plus-circle';
    summary = `${formatTpl(t.create, { ref_type: op === 'create_repo' ? t.repository : 'branch' })}${ref ? ` ${ref}` : ''}`;
  } else if (op === 'delete_branch' || op === 'delete_tag' || op === 'mirror_sync_delete') {
    category = 'delete';
    icon = 'fas fa-trash-alt';
    const refType = op === 'delete_tag' ? 'tag' : 'branch';
    summary = `${formatTpl(t.delete, { ref_type: refType })}${ref ? ` ${ref}` : ''}`;
  } else if (op === 'transfer_repo') {
    category = 'fork';
    icon = 'fas fa-code-branch';
    summary = formatTpl(t.fork, { repo: repoName || t.repository });
  } else if (op === 'star_repo') {
    category = 'star';
    icon = 'far fa-star';
    summary = formatTpl(t.star, { repo: repoName || t.repository });
  }

  return { category, icon, summary, url, actor, avatar, repo: repoName, date, timestamp, dateTitle, sha, detail, ts };
}

function normalizeEvent(ev, ctx, t) {
  if (!ev || typeof ev !== 'object') return null;
  if (ctx.dialect === 'gitlab') return normalizeGitLabEvent(ev, ctx, t);
  if (ctx.dialect === 'forgejo') return normalizeForgejoEvent(ev, ctx, t);
  return normalizeGitHubEvent(ev, ctx, t);
}

function getContentTarget(container) {
  return (container && container.querySelector('.codehosting-events__content')) || container;
}

function renderEvents(container, events, ctx, opts) {
  const target = getContentTarget(container);
  const strings = parseEventStrings(container);
  let list = Array.isArray(events) ? events : [];

  if (ctx.dialect === 'forgejo' && ctx.repo) {
    const want = ctx.repo.toLowerCase();
    list = list.filter((ev) => ev && ev.repo && String(ev.repo.full_name || '').toLowerCase() === want);
  }

  let normalized = list
    .map((ev, idx) => {
      const item = normalizeEvent(ev, ctx, strings);
      if (item) item._idx = idx;
      return item;
    })
    .filter(Boolean);
  if (ctx.allowlist.length > 0) {
    normalized = normalized.filter((item) => ctx.allowlist.indexOf(item.category) !== -1);
  }
  normalized.sort((a, b) => {
    const aHas = a.ts !== null;
    const bHas = b.ts !== null;
    if (aHas !== bHas) return aHas ? -1 : 1;
    if (aHas && b.ts !== a.ts) return b.ts - a.ts;
    return a._idx - b._idx;
  });
  normalized = normalized.slice(0, ctx.count);

  if (normalized.length === 0) {
    const emptyMsg = container.getAttribute('data-i18n-empty') || 'No recent activity found.';
    target.innerHTML = `<p class="codehosting-events__empty mb-0">${escapeHtml(emptyMsg)}</p>`;
    return;
  }

  const stripExternalAvatars = Boolean(
    (opts && opts.forceStripExternalAvatars) ||
    container.getAttribute('data-strip-external-avatars') === 'true'
  );
  const cards = normalized.map((item) => {
    let avatar = safeUrl(item.avatar);
    if (stripExternalAvatars && avatar) {
      try {
        if (new URL(avatar, window.location.origin).origin !== window.location.origin) {
          avatar = '';
        }
      } catch (e) {
        avatar = '';
      }
    }
    const targetUrl = safeUrl(item.url);

    const avatarHtml = avatar
      ? `<img src="${escapeHtml(avatar)}" alt="${escapeHtml(item.actor)}" class="codehosting-event-card__avatar rounded-circle mr-3" width="32" height="32" loading="lazy" decoding="async">`
      : '';
    const summaryHtml = targetUrl
      ? `<a href="${escapeHtml(targetUrl)}" target="_blank" rel="noopener noreferrer" class="font-weight-bold">${escapeHtml(item.summary)}</a>`
      : `<span class="font-weight-bold">${escapeHtml(item.summary)}</span>`;

    const shaHtml = item.sha
      ? `<code class="codehosting-event-card__sha ml-2">${escapeHtml(item.sha)}</code>`
      : '';
    const dateHtml = item.date
      ? `<small class="ml-2 codehosting-event-card__date"><time datetime="${escapeHtml(item.timestamp || item.date)}"${item.dateTitle ? ` title="${escapeHtml(item.dateTitle)}"` : ''}>${escapeHtml(item.date)}</time></small>`
      : '';
    const detailHtml = item.detail
      ? `<div class="codehosting-event-card__detail mt-1">${escapeHtml(item.detail)}</div>`
      : '';

    return (
      `<div class="card codehosting-event-card">` +
        `<div class="card-body d-flex align-items-start">` +
          avatarHtml +
          `<div class="flex-grow-1">` +
            `<div class="d-flex justify-content-between align-items-baseline flex-wrap codehosting-event-card__header">` +
              `<div class="codehosting-event-card__title"><i class="${escapeHtml(item.icon)} mr-2" aria-hidden="true"></i>${summaryHtml}${shaHtml}</div>` +
              dateHtml +
            `</div>` +
            detailHtml +
            `<div class="codehosting-event-card__meta text-muted mt-1">` +
              (item.actor ? `<span>@${escapeHtml(item.actor)}</span>` : '') +
              (item.actor && item.repo ? ` · ` : '') +
              (item.repo ? `<span>${escapeHtml(item.repo)}</span>` : '') +
            `</div>` +
          `</div>` +
        `</div>` +
      `</div>`
    );
  }).join('');

  let bannerHtml = '';
  if (opts && opts.stale) {
    const staleTpl = opts.staleMode === 'cached'
      ? (container.getAttribute('data-i18n-cached') || 'Showing cached activity from {date}.')
      : (container.getAttribute('data-i18n-stale') || 'Showing cached activity from {date} — live data unavailable.');
    const staleText = formatTpl(staleTpl, { date: opts.staleDate || '' });
    const fallbackUrl = safeUrl(ctx.fallbackUrl);
    const linkHtml = fallbackUrl
      ? ` <a href="${escapeHtml(fallbackUrl)}" target="_blank" rel="noopener noreferrer" class="font-weight-bold">${escapeHtml(ctx.label)}</a>`
      : '';
    bannerHtml = `<p class="codehosting-events__stale mb-2">${escapeHtml(staleText)}${linkHtml}</p>`;
  }

  target.innerHTML = `${bannerHtml}<div class="codehosting-events__list">${cards}</div>`;
}

function renderError(container, ctx) {
  const target = getContentTarget(container);
  const errorMsg = container.getAttribute('data-i18n-error') || 'Unable to load recent activity right now.';
  const fallbackUrl = safeUrl(ctx.fallbackUrl);
  const linkHtml = fallbackUrl
    ? ` <a href="${escapeHtml(fallbackUrl)}" target="_blank" rel="noopener noreferrer" class="font-weight-bold">${escapeHtml(ctx.label)}</a>`
    : '';
  target.innerHTML = `<p class="codehosting-events__error mb-0">${escapeHtml(errorMsg)}${linkHtml}</p>`;
}

function readPrepopulated(container) {
  const el = container.querySelector('script[data-events-prepopulate]');
  if (!el) return null;
  try {
    const parsed = JSON.parse(el.textContent || '');
    return Array.isArray(parsed) && parsed.length > 0 ? parsed : null;
  } catch (e) {
    return null;
  }
}

function readContext(container) {
  const dialect = container.getAttribute('data-dialect') || 'github';
  const label = container.getAttribute('data-label') || 'GitHub';
  const defaultIcon = container.getAttribute('data-icon-class') || 'fab fa-github';
  const webUrl = (container.getAttribute('data-web-url') || '').replace(/\/$/, '');
  const endpoint = container.getAttribute('data-endpoint') || '';
  const repo = container.getAttribute('data-repo') || '';
  const fallbackUrl = container.getAttribute('data-fallback-url') || '';
  const rawCount = container.getAttribute('data-count');
  const parsedCount = rawCount === null || rawCount === '' ? NaN : parseInt(rawCount, 10);
  const count = Number.isNaN(parsedCount) ? 5 : Math.max(0, parsedCount);
  const allowlistRaw = container.getAttribute('data-allowlist') || '';
  const allowlist = allowlistRaw
    ? allowlistRaw.split(',').map((s) => {
        const v = s.trim().toLowerCase();
        return v === 'mr' ? 'pr' : v;
      }).filter(Boolean)
    : [];
  return { dialect, label, defaultIcon, webUrl, endpoint, repo, fallbackUrl, count, allowlist };
}

const inFlightRequests = new Map();
const containerGenerations = new WeakMap();

function currentGen(container) {
  return containerGenerations.get(container) || 0;
}

function nextGen(container) {
  const g = currentGen(container) + 1;
  containerGenerations.set(container, g);
  return g;
}

function initEventsContainer(container) {
  if (!container) {
    return;
  }
  const liveFacade = container.querySelector('[data-consent-facade][data-events-live-facade]');
  if (liveFacade && liveFacade.getAttribute('data-consent-revealed') === 'true') {
    container.removeAttribute('data-consent-defer');
  }
  if (
    container.getAttribute('data-events-initialized') === 'true' ||
    container.getAttribute('data-consent-defer') === 'true'
  ) {
    return;
  }
  container.setAttribute('data-events-initialized', 'true');
  const ctx = readContext(container);
  const { dialect, endpoint, count } = ctx;
  const cacheTtl = Math.max(0, parseInt(container.getAttribute('data-cache-ttl') || '300', 10) || 0);
  const live = container.getAttribute('data-live') !== 'false';
  const prepopulateDate = container.getAttribute('data-prepopulate-date') || '';
  const prepopulated = readPrepopulated(container);
  const gen = nextGen(container);

  if (count === 0) {
    renderEvents(container, [], ctx, { stale: false });
    return;
  }

  if (!live) {
    if (prepopulated) {
      renderEvents(container, prepopulated, ctx, { stale: true, staleMode: 'cached', staleDate: prepopulateDate });
    } else {
      renderError(container, ctx);
    }
    return;
  }

  if (!endpoint) {
    if (prepopulated) {
      renderEvents(container, prepopulated, ctx, { stale: true, staleMode: 'unavailable', staleDate: prepopulateDate });
    } else {
      renderError(container, ctx);
    }
    return;
  }

  const cacheKey = `syna-events:${dialect}:${endpoint}`;
  const cached = readCache(cacheKey, cacheTtl);
  if (cached) {
    renderEvents(container, cached, ctx, { stale: false });
    return;
  }

  if (prepopulated && !getContentTarget(container).querySelector('.codehosting-events__list')) {
    renderEvents(container, prepopulated, ctx, { stale: true, staleMode: 'cached', staleDate: prepopulateDate });
  }

  const reqKey = `${dialect}:${endpoint}`;
  let req = inFlightRequests.get(reqKey);
  if (!req) {
    const accept = dialect === 'github' ? 'application/vnd.github+json' : 'application/json';
    req = fetch(endpoint, { headers: { Accept: accept } })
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
        inFlightRequests.delete(reqKey);
      });
    inFlightRequests.set(reqKey, req);
  }

  req
    .then((data) => {
      if (currentGen(container) !== gen) {
        return;
      }
      renderEvents(container, data, ctx, { stale: false });
    })
    .catch(() => {
      if (currentGen(container) !== gen) {
        return;
      }
      if (prepopulated) {
        renderEvents(container, prepopulated, ctx, { stale: true, staleMode: 'unavailable', staleDate: prepopulateDate });
      } else {
        renderError(container, ctx);
      }
    });
}

function initCodehostingEvents() {
  document.querySelectorAll('[data-codehosting-events]').forEach((container) => {
    initEventsContainer(container);
  });
}

document.addEventListener('syna:consent:reveal', (e) => {
  const root = e && e.detail && e.detail.container;
  if (!root || typeof root.querySelectorAll !== 'function') {
    return;
  }
  if (root.matches && root.matches('[data-codehosting-events]')) {
    root.removeAttribute('data-consent-defer');
    initEventsContainer(root);
  }
  const host = root.closest && root.closest('[data-codehosting-events]');
  if (host && host !== root) {
    host.removeAttribute('data-consent-defer');
    initEventsContainer(host);
  }
  root.querySelectorAll('[data-codehosting-events]').forEach((el) => {
    el.removeAttribute('data-consent-defer');
    initEventsContainer(el);
  });
});

document.addEventListener('syna:consent:relock', (e) => {
  const root = e && e.detail && e.detail.container;
  if (!root || !root.hasAttribute || !root.hasAttribute('data-events-live-facade')) {
    return;
  }
  const host = root.closest && root.closest('[data-codehosting-events]');
  if (!host) {
    return;
  }
  nextGen(host);
  host.removeAttribute('data-events-initialized');
  host.setAttribute('data-consent-defer', 'true');
  const prepopulated = readPrepopulated(host);
  if (prepopulated) {
    renderEvents(host, prepopulated, readContext(host), {
      stale: false,
      forceStripExternalAvatars: true,
    });
  }
});

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', initCodehostingEvents);
} else {
  initCodehostingEvents();
}
