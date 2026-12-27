class Stream {
  constructor() {
    this._topics = {};
    this.subUid = -1;
    this._activeUrlEvent = null;
    this._pendingEvents = {};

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
    if (!this._topics[topic]) {
      this._topics[topic] = [];
    }
    const token = (++this.subUid).toString();
    this._topics[topic].push({ token, func });

    if (this._activeUrlEvent && this._activeUrlEvent.event === topic) {
      func.call(null, this._activeUrlEvent.args);
    } else if (Object.prototype.hasOwnProperty.call(this._pendingEvents, topic)) {
      const pending = this._pendingEvents[topic];
      delete this._pendingEvents[topic];
      func.call(null, pending);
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
          tmp[param.slice(0, idx)] = param.slice(idx + 1);
        }
        return tmp;
      }, {});
    }
    return {};
  }

  publish(topic, argsText) {
    const args = this._parseArgs(argsText);
    if (!this._topics[topic] || this._topics[topic].length === 0) {
      this._pendingEvents[topic] = args;
      return false;
    }
    delete this._pendingEvents[topic];
    setTimeout(() => {
      const subscribers = this._topics[topic];
      let len = subscribers ? subscribers.length : 0;
      while (len--) {
        subscribers[len].func.call(null, args);
      }
    }, 0);
    return true;
  }

  unsubscribe(token) {
    for (const topic in this._topics) {
      if (this._topics[topic]) {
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
    const { event, args } = this._updateActiveEvent(url);
    if (!event) {
      return false;
    }
    return this.publish(event, args);
  }

  _updateActiveEvent(url) {
    let params = this._translateUrlQuery(url);
    let event = null;
    if (!params.e && window.syna.enabledUnsafeEvents && params.event) {
      event = params.event;
    } else if (params.e) {
      let decoded = '';
      try {
        decoded = atob(params.e);
      } catch (_) {
        return {};
      }
      params = this._translateUrlQuery(decoded);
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

  _translateUrlQuery(url) {
    if (typeof url !== 'string') {
      return {};
    }
    const qIdx = url.indexOf('?');
    if (qIdx === -1) {
      return {};
    }
    let query = url.slice(qIdx + 1);
    const hashIdx = query.indexOf('#');
    if (hashIdx !== -1) {
      query = query.slice(0, hashIdx);
    }
    if (!query) {
      return {};
    }
    return query.split('&').reduce((tmp, pair) => {
      if (!pair) {
        return tmp;
      }
      const eqIdx = pair.indexOf('=');
      const rawKey = eqIdx === -1 ? pair : pair.slice(0, eqIdx);
      const rawValue = eqIdx === -1 ? '' : pair.slice(eqIdx + 1);
      try {
        tmp[decodeURIComponent(rawKey)] = decodeURIComponent(rawValue);
      } catch (_) {
        // Ignore malformed percent-encoding
      }
      return tmp;
    }, {});
  }
}

class SynaAPI {
  constructor() {
    this._registry = {};
    this.register = this.register.bind(this);
    this.update = this.update.bind(this);
    this.get = this.get.bind(this);
    this.getScope = this.getScope.bind(this);
    this.toArray = this.toArray.bind(this);
  }

  register(scope, id, value) {
    if (!this._registry[scope]) {
      this._registry[scope] = {};
    }

    this._registry[scope][id] = value;
  }

  update(scope, id, value) {
    if (!this._registry[scope] || !this._registry[scope][id]) {
      return null;
    }

    this._registry[scope][id] = value;
    return value;
  }

  get(scope, id) {
    if (!this._registry[scope]) {
      return null;
    }

    return this._registry[scope][id];
  }

  getScope(scope) {
    return this._registry[scope];
  }

  toArray(scope) {
    if (!this._registry[scope]) {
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
    //now any conditionals removed we can do simple substitution
    let key, find, re;
    for (key in data) {
      find = '\\$\\{\\s*' + key + '\\s*\\}';
      re = new RegExp(find, 'g');
      templateString = templateString.replace(re, () =>
        data[key] == null ? '' : String(data[key]),
      );
    }
    return templateString;
  }
}

window.syna = window.syna || {};
window.syna.api = new SynaAPI();
window.syna.stream = new Stream();
window.synaPortals = {};
