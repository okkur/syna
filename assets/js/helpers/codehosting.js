export function escapeHtml(str) {
  return String(str == null ? '' : str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

export function safeUrl(url) {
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

export function formatTpl(tpl, vars) {
  return String(tpl).replace(/\{(\w+)\}/g, (_, k) => (vars[k] != null ? vars[k] : ''));
}

export function readCache(cacheKey, ttlSeconds) {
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

export function writeCache(cacheKey, ttlSeconds, data) {
  if (ttlSeconds <= 0) {
    return;
  }
  try {
    window.sessionStorage.setItem(cacheKey, JSON.stringify({ ts: Date.now(), data }));
  } catch (e) {
    // Ignore storage quota or security errors
  }
}
