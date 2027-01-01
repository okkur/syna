import { escapeHtml, safeUrl, formatTpl, readCache, writeCache } from './helpers/codehosting';

const HEX_COLOR_RE = /^#?([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/;
const DATE_PREFIX_RE = /^[0-9]{4}-[0-9]{2}-[0-9]{2}/;

function sanitizeColor(raw) {
  if (typeof raw !== 'string') {
    return '';
  }
  const trimmed = raw.trim();
  const match = HEX_COLOR_RE.exec(trimmed);
  if (!match) {
    return '';
  }
  return `#${match[1]}`;
}

function parseLabelsAttr(container) {
  const raw = container.getAttribute('data-labels');
  if (!raw) {
    return [];
  }
  try {
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) {
      return [];
    }
    return parsed
      .map((item) => (typeof item === 'string' ? item.trim().toLowerCase() : ''))
      .filter(Boolean);
  } catch (e) {
    return [];
  }
}

function normalizeLabels(rawLabels) {
  if (!Array.isArray(rawLabels)) {
    return [];
  }
  const out = [];
  for (const lbl of rawLabels) {
    if (lbl && typeof lbl === 'object') {
      const name = typeof lbl.name === 'string' ? lbl.name.trim() : '';
      if (!name) {
        continue;
      }
      out.push({ name, color: sanitizeColor(lbl.color) });
    } else if (typeof lbl === 'string') {
      const name = lbl.trim();
      if (!name) {
        continue;
      }
      out.push({ name, color: '' });
    }
  }
  return out;
}

function parseNonNegInt(val) {
  if (typeof val === 'number' && Number.isFinite(val) && val > 0) {
    return Math.floor(val);
  }
  if (typeof val === 'string' && /^[0-9]+$/.test(val.trim())) {
    const n = parseInt(val.trim(), 10);
    return Number.isFinite(n) && n > 0 ? n : 0;
  }
  return 0;
}

function normalizeIssue(raw, ctx) {
  if (!raw || typeof raw !== 'object') {
    return null;
  }
  if (raw.pull_request != null) {
    return null;
  }

  const isGitLab = ctx.dialect === 'gitlab';
  const labels = normalizeLabels(raw.labels);
  const number = parseNonNegInt(isGitLab ? raw.iid : raw.number);
  const title = typeof raw.title === 'string' ? raw.title.trim() : '';
  const url = safeUrl(isGitLab ? raw.web_url : raw.html_url);
  const rawState = typeof raw.state === 'string' ? raw.state.trim().toLowerCase() : 'open';
  const state = rawState === 'closed' ? 'closed' : 'open';
  const comments = parseNonNegInt(isGitLab ? raw.user_notes_count : raw.comments);

  let author = '';
  if (isGitLab) {
    if (raw.author && typeof raw.author === 'object' && typeof raw.author.username === 'string') {
      author = raw.author.username.trim();
    }
  } else if (raw.user && typeof raw.user === 'object' && typeof raw.user.login === 'string') {
    author = raw.user.login.trim();
  }

  let updatedAt = '';
  if (typeof raw.updated_at === 'string') {
    const m = DATE_PREFIX_RE.exec(raw.updated_at.trim());
    if (m) {
      updatedAt = m[0];
    }
  }

  return { number, title, url, state, labels, comments, author, updatedAt };
}

function filterAndNormalize(rawList, ctx) {
  const list = Array.isArray(rawList) ? rawList : [];
  const out = [];
  for (const raw of list) {
    if (out.length >= ctx.count) {
      break;
    }
    const item = normalizeIssue(raw, ctx);
    if (!item) {
      continue;
    }
    if (ctx.dialect === 'forgejo' && ctx.labels.length > 0) {
      const present = new Set(item.labels.map((l) => l.name.toLowerCase()));
      const hasAll = ctx.labels.every((want) => present.has(want));
      if (!hasAll) {
        continue;
      }
    }
    out.push(item);
  }
  return out;
}

function getStrings(container) {
  return {
    empty: container.getAttribute('data-i18n-empty') || 'No matching issues found.',
    error: container.getAttribute('data-i18n-error') || 'Unable to load issues right now.',
    stale: container.getAttribute('data-i18n-stale') || 'Showing cached issues from {date} — live data unavailable.',
    stateOpen: container.getAttribute('data-i18n-state-open') || 'Open',
    stateClosed: container.getAttribute('data-i18n-state-closed') || 'Closed',
    comment: container.getAttribute('data-i18n-comment') || '{n} comment',
    comments: container.getAttribute('data-i18n-comments') || '{n} comments',
  };
}

function renderCards(bodyEl, items, t) {
  if (items.length === 0) {
    bodyEl.innerHTML = `<p class="codehosting-issues__empty mb-0">${escapeHtml(t.empty)}</p>`;
    return;
  }

  const cards = items.map((item) => {
    const isClosed = item.state === 'closed';
    const stateIcon = isClosed
      ? 'far fa-check-circle codehosting-issue-card__state--closed'
      : 'far fa-dot-circle codehosting-issue-card__state--open';
    const stateLabel = isClosed ? t.stateClosed : t.stateOpen;

    const titleHtml = item.url
      ? `<a href="${escapeHtml(item.url)}" target="_blank" rel="noopener noreferrer" class="font-weight-bold">${escapeHtml(item.title)}</a>`
      : `<span class="font-weight-bold">${escapeHtml(item.title)}</span>`;

    const dateHtml = item.updatedAt
      ? `<small class="ml-2 codehosting-issue-card__date">${escapeHtml(item.updatedAt)}</small>`
      : '';

    let labelsHtml = '';
    if (item.labels.length > 0) {
      const pills = item.labels.map((lbl) => {
        const dot = lbl.color
          ? `<span class="codehosting-label__dot" style="background-color: ${escapeHtml(lbl.color)};" aria-hidden="true"></span>`
          : '';
        return `<span class="codehosting-label">${dot}${escapeHtml(lbl.name)}</span>`;
      }).join('');
      labelsHtml = `<div class="codehosting-issue-card__labels mt-2">${pills}</div>`;
    }

    const metaParts = [];
    if (item.number > 0) {
      metaParts.push(`<span>#${escapeHtml(item.number)}</span>`);
    }
    if (item.author) {
      metaParts.push(`<span>@${escapeHtml(item.author)}</span>`);
    }
    if (item.comments > 0) {
      const cTpl = item.comments === 1 ? t.comment : t.comments;
      const cAria = formatTpl(cTpl, { n: item.comments });
      metaParts.push(
        `<span class="codehosting-issue-card__comments" title="${escapeHtml(cAria)}">` +
          `<i class="far fa-comment mr-1" aria-hidden="true"></i>` +
          `<span aria-hidden="true">${escapeHtml(item.comments)}</span>` +
          `<span class="sr-only">${escapeHtml(cAria)}</span>` +
        `</span>`
      );
    }
    const metaHtml = metaParts.length > 0
      ? `<div class="codehosting-issue-card__meta mt-2">${metaParts.join(' · ')}</div>`
      : '';

    return (
      `<div class="card codehosting-issue-card">` +
        `<div class="card-body">` +
          `<div class="d-flex justify-content-between align-items-baseline flex-wrap codehosting-issue-card__header">` +
            `<div class="codehosting-issue-card__title">` +
              `<i class="${stateIcon} mr-2" aria-hidden="true"></i>` +
              `<span class="sr-only">${escapeHtml(stateLabel)}: </span>` +
              titleHtml +
            `</div>` +
            dateHtml +
          `</div>` +
          labelsHtml +
          metaHtml +
        `</div>` +
      `</div>`
    );
  }).join('');

  bodyEl.innerHTML = `<div class="codehosting-issues__list">${cards}</div>`;
}

function prependStaleBanner(bodyEl, staleTpl, staleDate) {
  const existingSnapshot = bodyEl.querySelector('.codehosting-issues__snapshot');
  if (existingSnapshot) {
    existingSnapshot.remove();
  }
  const staleText = formatTpl(staleTpl, { date: staleDate || '' });
  const existingStale = bodyEl.querySelector('.codehosting-issues__stale');
  if (existingStale) {
    existingStale.textContent = staleText;
    return;
  }
  const p = document.createElement('p');
  p.className = 'codehosting-issues__stale mb-2';
  p.textContent = staleText;
  bodyEl.insertBefore(p, bodyEl.firstChild);
}

function renderError(bodyEl, message) {
  bodyEl.innerHTML = `<p class="codehosting-issues__error mb-0">${escapeHtml(message)}</p>`;
}

const inFlightRequests = new Map();
const containerGenerations = new WeakMap();
const ssrSnapshots = new WeakMap();

function currentGen(container) {
  return containerGenerations.get(container) || 0;
}

function nextGen(container) {
  const g = currentGen(container) + 1;
  containerGenerations.set(container, g);
  return g;
}

function initIssuesContainer(container) {
  if (!container) {
    return;
  }
  const liveFacade = container.querySelector('[data-consent-facade][data-issues-live-facade]');
  if (liveFacade && liveFacade.getAttribute('data-consent-revealed') === 'true') {
    container.removeAttribute('data-consent-defer');
  }
  if (
    container.getAttribute('data-issues-initialized') === 'true' ||
    container.getAttribute('data-consent-defer') === 'true'
  ) {
    return;
  }
  const bodyEl = container.querySelector('.codehosting-issues__body');
  if (!bodyEl) {
    return;
  }

  const rawCount = container.getAttribute('data-count');
  const parsedCount = rawCount === null || rawCount === '' ? NaN : parseInt(rawCount, 10);
  const count = Number.isNaN(parsedCount) ? 5 : Math.max(0, parsedCount);
  const live = container.getAttribute('data-live') !== 'false';
  if (count === 0 || !live) {
    return;
  }

  const prepopulated = container.getAttribute('data-prepopulated') === 'true';
  if (prepopulated && !ssrSnapshots.has(container)) {
    ssrSnapshots.set(container, bodyEl.innerHTML);
  }

  container.setAttribute('data-issues-initialized', 'true');
  const gen = nextGen(container);

  const dialect = container.getAttribute('data-dialect') || 'github';
  const endpoint = container.getAttribute('data-endpoint') || '';
  const cacheTtl = Math.max(0, parseInt(container.getAttribute('data-cache-ttl') || '300', 10) || 0);
  const prepopulateDate = container.getAttribute('data-prepopulate-date') || '';
  const labels = parseLabelsAttr(container);
  const ctx = { dialect, endpoint, count, labels };
  const t = getStrings(container);

  if (!endpoint) {
    if (prepopulated) {
      prependStaleBanner(bodyEl, t.stale, prepopulateDate);
    } else {
      renderError(bodyEl, t.error);
    }
    return;
  }

  const cacheKey = `syna-issues:${dialect}:${endpoint}`;
  const cached = readCache(cacheKey, cacheTtl);
  if (cached) {
    renderCards(bodyEl, filterAndNormalize(cached, ctx), t);
    return;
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
          throw new Error('Invalid issues payload');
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
      renderCards(bodyEl, filterAndNormalize(data, ctx), t);
    })
    .catch(() => {
      if (currentGen(container) !== gen) {
        return;
      }
      if (prepopulated) {
        prependStaleBanner(bodyEl, t.stale, prepopulateDate);
      } else {
        renderError(bodyEl, t.error);
      }
    });
}

function initCodehostingIssues() {
  document.querySelectorAll('[data-codehosting-issues]').forEach((container) => {
    initIssuesContainer(container);
  });
}

document.addEventListener('syna:consent:reveal', (e) => {
  const root = e && e.detail && e.detail.container;
  if (!root || typeof root.querySelectorAll !== 'function') {
    return;
  }
  if (root.matches && root.matches('[data-codehosting-issues]')) {
    root.removeAttribute('data-consent-defer');
    initIssuesContainer(root);
  }
  const host = root.closest && root.closest('[data-codehosting-issues]');
  if (host && host !== root) {
    host.removeAttribute('data-consent-defer');
    initIssuesContainer(host);
  }
  root.querySelectorAll('[data-codehosting-issues]').forEach((el) => {
    el.removeAttribute('data-consent-defer');
    initIssuesContainer(el);
  });
});

document.addEventListener('syna:consent:relock', (e) => {
  const root = e && e.detail && e.detail.container;
  if (!root || !root.hasAttribute || !root.hasAttribute('data-issues-live-facade')) {
    return;
  }
  const host = root.closest && root.closest('[data-codehosting-issues]');
  if (!host) {
    return;
  }
  nextGen(host);
  host.removeAttribute('data-issues-initialized');
  host.setAttribute('data-consent-defer', 'true');
  const bodyEl = host.querySelector('.codehosting-issues__body');
  if (bodyEl && ssrSnapshots.has(host)) {
    bodyEl.innerHTML = ssrSnapshots.get(host);
  }
});

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', initCodehostingIssues);
} else {
  initCodehostingIssues();
}
