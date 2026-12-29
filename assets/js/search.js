import Fuse from 'fuse.js';

import $ from './helpers/jq-helpers';

function selectSafe(selector) {
  if (!selector || typeof selector !== 'string') {
    return $();
  }
  const trimmed = selector.trim();
  if (!trimmed) {
    return $();
  }
  if (trimmed[0] === '#' && !/[\s>+~.[(:]/.test(trimmed.slice(1))) {
    return $(document.getElementById(trimmed.slice(1)));
  }
  try {
    return $(trimmed);
  } catch (_) {
    return $();
  }
}

const sharedIndexCache = new Map();
const sharedIndexPromises = new Map();

class SynaSearch {
  constructor({
    queryParam,
    searchInput,
    resultsContainer,
    template,
    noResults,
    empty,
    indexUrl,
    minMatchCharLength,
  }) {
    this.searchInput = selectSafe(searchInput);
    this.resultsContainer = selectSafe(resultsContainer);
    this.template = selectSafe(template);
    this.noResults = selectSafe(noResults);
    this.empty = selectSafe(empty);
    this.indexUrl = indexUrl;
    const parsedMinMatch = Number(minMatchCharLength);
    const effectiveMinMatch =
      Number.isFinite(parsedMinMatch) && parsedMinMatch >= 1
        ? Math.floor(parsedMinMatch)
        : 2;
    this.fuseOptions = {
      shouldSort: true,
      matchAllTokens: true,
      includeMatches: true,
      tokenize: true,
      threshold: 0.2,
      location: 0,
      distance: 100,
      ignoreLocation: true,
      maxPatternLength: 32,
      minMatchCharLength: effectiveMinMatch,
      keys: [
        { name: 'title', weight: 0.8 },
        { name: 'contents', weight: 0.5 },
        { name: 'tags', weight: 0.3 },
        { name: 'categories', weight: 0.3 },
      ],
    };

    this.summaryInclude = 60;
    this.latestSearchId = 0;

    const searchQuery = queryParam ? (this.param(queryParam) || '').trim() : '';
    if (queryParam) {
      this.searchInput.val(searchQuery);
    }
    this.searchInput.on('input', (e) => this.search(e.target.value.trim()));
    this.search(searchQuery);
  }

  escapeHTML(str) {
    return String(str == null ? '' : str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  safeURL(url) {
    const raw = String(url == null ? '' : url).trim();
    if (!raw || raw.startsWith('//') || raw.startsWith('/\\')) {
      return '#';
    }
    if (
      raw.startsWith('/') ||
      raw.startsWith('./') ||
      raw.startsWith('../') ||
      raw.startsWith('#')
    ) {
      return this.escapeHTML(raw);
    }
    try {
      const parsed = new URL(raw, window.location.origin);
      if (parsed.protocol === 'http:' || parsed.protocol === 'https:') {
        return this.escapeHTML(raw);
      }
    } catch (_) {
      return '#';
    }
    return '#';
  }

  resolveIndexUrl() {
    const ds =
      this.resultsContainer &&
      this.resultsContainer[0] &&
      this.resultsContainer[0].dataset
        ? this.resultsContainer[0].dataset
        : {};
    const attrUrl = ds.indexUrl || '';
    const relAttrUrl = ds.relIndexUrl || '';
    const formEl =
      this.searchInput && this.searchInput[0]
        ? this.searchInput[0].form || this.searchInput[0].closest('form')
        : null;
    const formAction = (formEl && formEl.getAttribute('action')) || '';
    const isRelativeBuild =
      formAction.startsWith('./') ||
      formAction.startsWith('../') ||
      attrUrl.startsWith('./') ||
      attrUrl.startsWith('../') ||
      Boolean(
        document.querySelector(
          'link[rel="stylesheet"][href^="./"], link[rel="stylesheet"][href^="../"], script[src^="./"], script[src^="../"], .navbar-brand[href^="./"], .navbar-brand[href^="../"]',
        ),
      );
    if (isRelativeBuild && relAttrUrl) {
      return relAttrUrl;
    }
    if (attrUrl && (attrUrl.startsWith('./') || attrUrl.startsWith('../'))) {
      return attrUrl;
    }
    if (this.indexUrl) {
      return this.indexUrl;
    }
    if (attrUrl) {
      return attrUrl;
    }

    const brand = document.querySelector('.navbar-brand[href]');
    if (brand && brand.origin === window.location.origin) {
      return `${brand.pathname.replace(/\/?$/, '/')}index.json`;
    }

    return '/index.json';
  }

  getIndex(callback) {
    const resolvedUrl = this.resolveIndexUrl();
    let cacheKey = resolvedUrl;
    try {
      cacheKey = new URL(resolvedUrl, window.location.href).href;
    } catch (_) {
      cacheKey = resolvedUrl;
    }
    if (sharedIndexCache.has(cacheKey)) {
      return callback(sharedIndexCache.get(cacheKey));
    }

    if (!sharedIndexPromises.has(cacheKey)) {
      const promise = $.ajax({ method: 'get', url: resolvedUrl })
        .then((data) => {
          sharedIndexPromises.delete(cacheKey);
          if (!Array.isArray(data)) {
            return [];
          }
          sharedIndexCache.set(cacheKey, data);
          return data;
        })
        .catch(() => {
          sharedIndexPromises.delete(cacheKey);
          return [];
        });
      sharedIndexPromises.set(cacheKey, promise);
    }

    sharedIndexPromises.get(cacheKey).then((data) => callback(data));
  }

  search(query) {
    const requestId = ++this.latestSearchId;
    if (!query) {
      return this.resultsContainer.html(
        window.syna.api.renderTemplate(this.empty.html(), {}),
      );
    }

    this.getIndex((data) => {
      if (requestId !== this.latestSearchId) {
        return;
      }
      const pages = (Array.isArray(data) ? data : []).filter(
        (entry) =>
          entry &&
          typeof entry.contents === 'string' &&
          entry.contents.trim().length > 0,
      );
      const fuse = new Fuse(pages, this.fuseOptions);
      const tokens = String(query || '').split(/\s+/).filter(Boolean);
      const fuseQuery =
        this.fuseOptions.tokenize && tokens.length > 1
          ? {
              $and: tokens.map((tok) => ({
                $or: this.fuseOptions.keys.map((k) => ({
                  [typeof k === 'string' ? k : k.name]: tok,
                })),
              })),
            }
          : query;
      const matches = fuse.search(fuseQuery);
      if (matches.length > 0) {
        this.populateResults(matches, query);
      } else {
        this.resultsContainer.html(
          window.syna.api.renderTemplate(this.noResults.html(), {}),
        );
      }
    });
  }

  populateResults(result, query) {
    let finalHTML = '';
    result.forEach((value, key) => {
      const contents = value.contents || (value.item && value.item.contents);
      if (typeof contents !== 'string' || contents.trim().length === 0) return;

      let snippet = '';
      const snippetHighlights = [];
      if (this.fuseOptions.tokenize) {
        const tokens = String(query || '').split(/\s+/).filter(Boolean);
        tokens.forEach((tok) => snippetHighlights.push(tok));
        if (tokens.length > 0) {
          const lowerContents = contents.toLowerCase();
          const firstTok = tokens.find((t) => lowerContents.includes(t.toLowerCase()));
          if (firstTok) {
            const idx = lowerContents.indexOf(firstTok.toLowerCase());
            const start = Math.max(0, idx - this.summaryInclude);
            const end = Math.min(contents.length, idx + firstTok.length + this.summaryInclude);
            snippet = contents.substring(start, end);
          }
        }
      } else {
        value.matches.forEach((mvalue) => {
          if (mvalue.key === 'tags' || mvalue.key === 'categories') {
            snippetHighlights.push(mvalue.value);
          } else if (mvalue.key === 'contents') {
            const start =
              mvalue.indices[0][0] - this.summaryInclude > 0
                ? mvalue.indices[0][0] - this.summaryInclude
                : 0;
            const end =
              mvalue.indices[0][1] + this.summaryInclude < contents.length
                ? mvalue.indices[0][1] + this.summaryInclude
                : contents.length;
            snippet += contents.substring(start, end);
            snippetHighlights.push(
              mvalue.value.substring(
                mvalue.indices[0][0],
                mvalue.indices[0][1] - mvalue.indices[0][0] + 1,
              ),
            );
          }
        });
      }

      if (snippet.length < 1) {
        snippet += contents.substring(0, this.summaryInclude * 2);
      }
      const formatList = (val) => {
        if (!val) return '';
        if (Array.isArray(val)) {
          return val.map((item) => this.escapeHTML(item)).join(', ');
        }
        return this.escapeHTML(val);
      };
      //pull template from hugo template definition
      const templateDefinition = this.template.html();
      let rawLink = value.item.permalink;
      if (value.item.relative_permalink) {
        const relPerm = String(value.item.relative_permalink).trim();
        if (relPerm.startsWith('//') || relPerm.startsWith('/\\')) {
          rawLink = '#';
        } else {
          try {
            const resolvedIdx = new URL(this.resolveIndexUrl(), window.location.href);
            const absPerm = new URL(String(rawLink || ''), window.location.href);
            const isRelativeIndex =
              this.resolveIndexUrl().startsWith('./') ||
              this.resolveIndexUrl().startsWith('../');
            if (isRelativeIndex || absPerm.origin !== window.location.origin) {
              const relResolved = new URL(relPerm, resolvedIdx);
              if (relResolved.origin === resolvedIdx.origin) {
                rawLink = relResolved.pathname + relResolved.search + relResolved.hash;
              } else {
                rawLink = '#';
              }
            }
          } catch (_) {
            // Keep original permalink on malformed URL.
          }
        }
      }
      //replace values
      let output = window.syna.api.renderTemplate(templateDefinition, {
        key: key,
        title: this.highlight(snippetHighlights, value.item.title || ''),
        link: this.safeURL(rawLink),
        tags: formatList(value.item.tags),
        categories: formatList(value.item.categories),
        snippet: this.highlight(snippetHighlights, snippet),
      });

      finalHTML += output;
    });

    if (!finalHTML) {
      this.resultsContainer.html(
        window.syna.api.renderTemplate(this.noResults.html(), {}),
      );
      return;
    }
    this.resultsContainer.html(finalHTML);
  }

  highlight(highlights, text) {
    const rawText = String(text == null ? '' : text);
    const terms = highlights
      .filter((term) => typeof term === 'string' && term.length > 0)
      .map((term) => term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
    if (!terms.length || !rawText.length) {
      return this.escapeHTML(rawText);
    }

    const ranges = [];
    terms.forEach((term) => {
      const match = new RegExp(term, 'i').exec(rawText);
      if (match && match[0].length > 0) {
        ranges.push([match.index, match.index + match[0].length]);
      }
    });
    if (!ranges.length) {
      return this.escapeHTML(rawText);
    }

    ranges.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
    const merged = [ranges[0]];
    for (let i = 1; i < ranges.length; i++) {
      const prev = merged[merged.length - 1];
      if (ranges[i][0] <= prev[1]) {
        prev[1] = Math.max(prev[1], ranges[i][1]);
      } else {
        merged.push(ranges[i]);
      }
    }

    let out = '';
    let cursor = 0;
    merged.forEach(([start, end]) => {
      if (start > cursor) {
        out += this.escapeHTML(rawText.slice(cursor, start));
      }
      out += `<mark>${this.escapeHTML(rawText.slice(start, end))}</mark>`;
      cursor = end;
    });
    if (cursor < rawText.length) {
      out += this.escapeHTML(rawText.slice(cursor));
    }
    return out;
  }

  param(name) {
    try {
      const val = new URLSearchParams(window.location.search).get(name);
      return val == null ? '' : val;
    } catch (_) {
      return '';
    }
  }
}

(window.syna.api.toArray('search') || []).forEach((search) => {
  new SynaSearch({
    queryParam: search.queryParam !== undefined ? search.queryParam : 's',
    searchInput: search.searchInput,
    resultsContainer: search.resultsContainer,
    template: search.template,
    noResults: search.noResults,
    empty: search.empty,
    indexUrl: search.indexUrl,
    minMatchCharLength: search.minMatchCharLength,
  });
});
