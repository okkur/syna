class Stream {
  constructor() {
    this._topics = Object.create(null);
    this.subUid = -1;
    this._activeUrlEvent = null;
    this._pendingEvents = Object.create(null);
    this._pendingClearTimers = Object.create(null);

    this._updateActiveEvent(window.location.href);
    window.addEventListener('hashchange', ({ newURL }) => {
      this._publishHashChange(newURL);
    });

    this.subscribe = this.subscribe.bind(this);
    this.publish = this.publish.bind(this);
    this.unsubscribe = this.unsubscribe.bind(this);
    this._publishHashChange = this._publishHashChange.bind(this);
    this._translateUrlQuery = this._translateUrlQuery.bind(this);
    this._updateActiveEvent = this._updateActiveEvent.bind(this);
  }

  subscribe(topic, func) {
    if (!Array.isArray(this._topics[topic])) {
      this._topics[topic] = [];
    }
    const token = (++this.subUid).toString();
    this._topics[topic].push({ token, func });

    if (this._activeUrlEvent && this._activeUrlEvent.event === topic) {
      func.call(null, this._activeUrlEvent.args, { source: 'url' });
    } else if (Object.prototype.hasOwnProperty.call(this._pendingEvents, topic)) {
      const pending = this._pendingEvents[topic];
      func.call(null, pending.args, pending.meta);
      if (!this._pendingClearTimers[topic]) {
        this._pendingClearTimers[topic] = setTimeout(() => {
          delete this._pendingEvents[topic];
          delete this._pendingClearTimers[topic];
        }, 0);
      }
    }
    return token;
  }

  _parseArgs(argsText) {
    if (argsText && typeof argsText === 'object') {
      return argsText;
    }
    if (typeof argsText === 'string' && argsText.length > 0) {
      return argsText.split(',').reduce((tmp, param) => {
        const idx = param.indexOf(':');
        if (idx !== -1) {
          const key = param.slice(0, idx);
          if (key !== '__proto__') {
            tmp[key] = param.slice(idx + 1);
          }
        }
        return tmp;
      }, {});
    }
    return {};
  }

  publish(topic, argsText, meta = { source: 'publish' }) {
    const args = this._parseArgs(argsText);
    const eventMeta = meta && typeof meta === 'object' ? meta : { source: 'publish' };
    if (!Array.isArray(this._topics[topic]) || this._topics[topic].length === 0) {
      this._pendingEvents[topic] = { args, meta: eventMeta };
      return false;
    }
    delete this._pendingEvents[topic];
    if (this._pendingClearTimers && this._pendingClearTimers[topic]) {
      clearTimeout(this._pendingClearTimers[topic]);
      delete this._pendingClearTimers[topic];
    }
    setTimeout(() => {
      const subscribers = Array.isArray(this._topics[topic]) ? this._topics[topic].slice() : [];
      for (let len = subscribers.length - 1; len >= 0; len--) {
        subscribers[len].func.call(null, args, eventMeta);
      }
    }, 0);
    return true;
  }

  unsubscribe(token) {
    for (const topic in this._topics) {
      if (Array.isArray(this._topics[topic])) {
        for (let i = 0, j = this._topics[topic].length; i < j; i++) {
          if (this._topics[topic][i].token === token) {
            this._topics[topic].splice(i, 1);
            return token;
          }
        }
      }
    }
    return false;
  }

  _publishHashChange(url) {
    const { event, args } = this._updateActiveEvent(url, { hashOnly: true });
    if (!event) {
      return false;
    }
    return this.publish(event, args, { source: 'url' });
  }

  _decodeBase64UTF8(raw) {
    const normalized = String(raw).replace(/-/g, '+').replace(/_/g, '/');
    const binary = atob(normalized);
    if (typeof TextDecoder !== 'undefined') {
      const bytes = Uint8Array.from(binary, (c) => c.charCodeAt(0));
      return new TextDecoder('utf-8').decode(bytes);
    }
    return binary;
  }

  _updateActiveEvent(url, opts = {}) {
    if (window.syna && window.syna.disableUrlEvents) {
      return {};
    }
    let params = this._translateUrlQuery(url, Boolean(opts.hashOnly));
    let event = null;
    if (!params.e && window.syna.enabledUnsafeEvents && params.event) {
      event = params.event;
    } else if (params.e) {
      let decoded = '';
      try {
        decoded = this._decodeBase64UTF8(params.e);
      } catch (_) {
        return {};
      }
      params = this._parseQueryString(decoded);
      event = params.event;
    } else {
      return {};
    }

    if (!event) {
      return {};
    }
    delete params.event;
    this._activeUrlEvent = { event, args: params };
    return this._activeUrlEvent;
  }

  _parseQueryString(raw) {
    if (typeof raw !== 'string') {
      return {};
    }
    const query = raw.startsWith('?') ? raw.slice(1) : raw;
    if (!query) {
      return {};
    }
    return query.split('&').reduce((tmp, pair) => {
      if (!pair) {
        return tmp;
      }
      const eqIdx = pair.indexOf('=');
      const rawKey = (eqIdx === -1 ? pair : pair.slice(0, eqIdx)).replace(/\+/g, '%20');
      const rawValue = (eqIdx === -1 ? '' : pair.slice(eqIdx + 1)).replace(/\+/g, '%20');
      try {
        const key = decodeURIComponent(rawKey);
        if (key !== '__proto__') {
          tmp[key] = decodeURIComponent(rawValue);
        }
      } catch (_) {
        // Ignore malformed percent-encoding
      }
      return tmp;
    }, {});
  }

  _translateUrlQuery(url, hashOnly = false) {
    if (typeof url !== 'string') {
      return {};
    }
    const hashIdx = url.indexOf('#');
    if (hashIdx !== -1) {
      const hashPart = url.slice(hashIdx + 1);
      const hashQIdx = hashPart.indexOf('?');
      if (hashQIdx !== -1) {
        return this._parseQueryString(hashPart.slice(hashQIdx + 1));
      }
    }
    if (hashOnly) {
      return {};
    }
    const withoutHash = hashIdx === -1 ? url : url.slice(0, hashIdx);
    const qIdx = withoutHash.indexOf('?');
    if (qIdx === -1) {
      return {};
    }
    return this._parseQueryString(withoutHash.slice(qIdx + 1));
  }
}

class SynaAPI {
  constructor() {
    this._registry = Object.create(null);
    this.register = this.register.bind(this);
    this.update = this.update.bind(this);
    this.get = this.get.bind(this);
    this.getScope = this.getScope.bind(this);
    this.toArray = this.toArray.bind(this);
  }

  register(scope, id, value) {
    if (!Object.prototype.hasOwnProperty.call(this._registry, scope)) {
      this._registry[scope] = Object.create(null);
    }

    this._registry[scope][id] = value;
  }

  update(scope, id, value) {
    if (
      !Object.prototype.hasOwnProperty.call(this._registry, scope) ||
      !Object.prototype.hasOwnProperty.call(this._registry[scope], id)
    ) {
      return null;
    }

    this._registry[scope][id] = value;
    return value;
  }

  get(scope, id) {
    if (!Object.prototype.hasOwnProperty.call(this._registry, scope)) {
      return null;
    }

    return this._registry[scope][id];
  }

  getScope(scope) {
    return Object.prototype.hasOwnProperty.call(this._registry, scope)
      ? this._registry[scope]
      : undefined;
  }

  toArray(scope) {
    if (!Object.prototype.hasOwnProperty.call(this._registry, scope)) {
      return null;
    }

    return Object.values(this._registry[scope]);
  }

  renderTemplate(templateString, data) {
    let conditionalMatches, conditionalPattern, copy;
    conditionalPattern = /\$\{\s*isset ([a-zA-Z]*) \s*\}([\s\S]*?)\$\{\s*end\s*\}/g;
    //since loop below depends on re.lastIndex, we use a copy to capture any manipulations whilst inside the loop
    copy = templateString;
    while (
      (conditionalMatches = conditionalPattern.exec(templateString)) !== null
    ) {
      if (data[conditionalMatches[1]]) {
        //valid key, remove conditionals, leave contents.
        copy = copy.replace(conditionalMatches[0], () => conditionalMatches[2]);
      } else {
        //not valid, remove entire section
        copy = copy.replace(conditionalMatches[0], '');
      }
    }
    templateString = copy;
    // Single-pass substitution so interpolated values containing ${...} are never re-expanded.
    return templateString.replace(/\$\{\s*([a-zA-Z0-9_.-]+)\s*\}/g, (match, key) => {
      if (!Object.prototype.hasOwnProperty.call(data, key)) {
        return match;
      }
      return data[key] == null ? '' : String(data[key]);
    });
  }
}

window.syna = window.syna || {};
window.syna.api = new SynaAPI();
window.syna.stream = new Stream();
window.synaPortals = {};
