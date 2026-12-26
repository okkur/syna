import Fuse from 'fuse.js';

import $ from './helpers/jq-helpers';

class SynaSearch {
  constructor({
    queryParam,
    searchInput,
    resultsContainer,
    template,
    noResults,
    empty,
    indexUrl,
  }) {
    this.searchInput = $(searchInput);
    this.resultsContainer = $(resultsContainer);
    this.template = $(template);
    this.noResults = $(noResults);
    this.empty = $(empty);
    this.indexUrl = indexUrl;
    this.fuseOptions = {
      shouldSort: true,
      matchAllTokens: true,
      includeMatches: true,
      tokenize: true,
      threshold: 0.2,
      location: 0,
      distance: 100,
      maxPatternLength: 32,
      minMatchCharLength: 4,
      keys: [
        { name: 'title', weight: 0.8 },
        { name: 'contents', weight: 0.5 },
        { name: 'tags', weight: 0.3 },
        { name: 'categories', weight: 0.3 },
      ],
    };

    this.summaryInclude = 60;
    this.indexCache = null;
    this.latestSearchId = 0;

    const searchQuery = this.param(queryParam) || '';
    this.searchInput.val(searchQuery.trim());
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
    if (!raw) {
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
    if (this.indexUrl) {
      return this.indexUrl;
    }

    const brand = document.querySelector('.navbar-brand[href]');
    if (brand && brand.origin === window.location.origin) {
      return `${brand.pathname.replace(/\/?$/, '/')}index.json`;
    }

    return '/index.json';
  }

  getIndex(callback) {
    if (this.indexCache) {
      return callback(this.indexCache);
    }

    $.ajax({ method: 'get', url: this.resolveIndexUrl() })
      .then((data) => {
        if (!Array.isArray(data)) {
          return callback([]);
        }
        this.indexCache = data;
        callback(data);
      })
      .catch(() => {
        callback([]);
      });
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
      const pages = Array.isArray(data) ? data : [];
      const fuse = new Fuse(pages, this.fuseOptions);
      const matches = fuse.search(query);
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
      if (!contents) return;

      let snippet = '';
      const snippetHighlights = [];
      if (this.fuseOptions.tokenize) {
        snippetHighlights.push(query);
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
      //replace values
      let output = window.syna.api.renderTemplate(templateDefinition, {
        key: key,
        title: this.highlight(snippetHighlights, value.item.title || ''),
        link: this.safeURL(value.item.permalink),
        tags: formatList(value.item.tags),
        categories: formatList(value.item.categories),
        snippet: this.highlight(snippetHighlights, snippet),
      });

      finalHTML += output;
    });

    this.resultsContainer.html(finalHTML);
  }

  highlight(highlights, text) {
    const escapedText = this.escapeHTML(text);
    const escapedTerms = highlights
      .filter((term) => typeof term === 'string' && term.length > 0)
      .map((term) =>
        this.escapeHTML(term).replace(/[.*+?^${}()|[\]\\]/g, '\\$&'),
      );
    if (!escapedTerms.length) {
      return escapedText;
    }
    return escapedTerms.reduce((tmp, term) => {
      return tmp.replace(
        new RegExp(term, 'i'),
        (match) => `<mark>${match}</mark>`,
      );
    }, escapedText);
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
    queryParam: 's',
    searchInput: search.searchInput,
    resultsContainer: search.resultsContainer,
    template: search.template,
    noResults: search.noResults,
    empty: search.empty,
    indexUrl: search.indexUrl,
  });
});
