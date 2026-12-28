import serialize, { serializeJSON } from './serialize';

function safeQueryAll(root, selector) {
  if (!root || typeof selector !== 'string') {
    return [];
  }
  const trimmed = selector.trim();
  if (!trimmed) {
    return [];
  }
  if (trimmed[0] === '#') {
    const match = trimmed.match(/^#([^\s>+~.\[:]+)(?:\s+([\s\S]+))?$/);
    if (match) {
      const byId = document.getElementById(match[1]);
      if (!byId || (root !== document && !root.contains(byId))) {
        return [];
      }
      if (!match[2]) {
        return [byId];
      }
      try {
        return Array.from(byId.querySelectorAll(match[2]));
      } catch (_) {
        return [];
      }
    }
  }
  try {
    return root.querySelectorAll ? Array.from(root.querySelectorAll(trimmed)) : [];
  } catch (_) {
    return [];
  }
}

function $(selector) {
  let nodes = [];
  if (typeof selector === 'string') {
    const root =
      this && Array.isArray(this) ? (this.length > 0 ? this[0] : null) : document;
    nodes = safeQueryAll(root, selector);
  } else if (selector != null) {
    nodes = [selector];
  }

  const splitClasses = (className) =>
    typeof className === 'string' ? className.split(/\s+/).filter(Boolean) : [];

  const _returnee = {
    $nodes: nodes,
    $: $.bind(nodes),
    on: (event, selector, callback) => {
      if (typeof callback === 'undefined') {
        callback = selector;
        selector = null;
      }

      if (selector) {
        nodes.forEach((node) => {
          node.addEventListener(event, (e) => {
            let matched = null;
            if (e.target instanceof Element) {
              try {
                matched = e.target.closest(selector);
              } catch (_) {
                matched = null;
              }
            }
            if (matched && node.contains(matched)) {
              callback.call(matched, e);
            }
          });
        });
      } else {
        nodes.forEach((node) => node.addEventListener(event, callback));
      }
      return _returnee;
    },
    addClass: (className) => {
      const classes = splitClasses(className);
      if (classes.length) {
        nodes.forEach((node) => node.classList.add(...classes));
      }
      return _returnee;
    },
    removeClass: (className) => {
      const classes = splitClasses(className);
      if (classes.length) {
        nodes.forEach((node) => node.classList.remove(...classes));
      }
      return _returnee;
    },
    hasClass: (className) =>
      nodes.length > 0 && Boolean(className) && nodes[0].classList.contains(className),
    attr: (attribute, value) => {
      if (value === undefined && nodes.length > 1) {
        throw new Error("Can't access value of several nodes' attributes");
      }

      if (value === undefined) {
        return nodes.length > 0 ? nodes[0].getAttribute(attribute) : undefined;
      } else if (value !== null) {
        nodes.forEach((node) => node.setAttribute(attribute, value));
      }
      return _returnee;
    },
    removeAttr: (attribute) => {
      nodes.forEach((node) => node.removeAttribute(attribute));
      return _returnee;
    },
    append: (innerHTML) => {
      nodes.forEach((node) => node.insertAdjacentHTML('beforeend', innerHTML));
      return _returnee;
    },
    html: (innerHTML) => {
      if (innerHTML === undefined) {
        if (nodes.length > 1) {
          throw new Error("Can't get several nodes innerHTML at once");
        }

        return nodes.length > 0 ? nodes[0].innerHTML : '';
      }

      nodes.forEach((node) => (node.innerHTML = innerHTML));
      return _returnee;
    },
    text: (innerText) => {
      if (innerText === undefined) {
        if (nodes.length > 1) {
          throw new Error("Can't get several nodes innerText at once");
        }

        return nodes.length > 0 ? nodes[0].innerText : '';
      }

      if (innerText !== null) {
        nodes.forEach((node) => (node.innerText = innerText));
      }
      return _returnee;
    },
    val: (value) => {
      if (value === undefined) {
        if (nodes.length > 1) {
          throw new Error("Can't get several nodes value at once");
        }

        return nodes.length > 0 ? nodes[0].value : undefined;
      }

      nodes.forEach((node) => (node.value = value));
      return _returnee;
    },
    submit: () => nodes.forEach((node) => node.submit()),
    serialize: (json = false) => {
      if (nodes.length > 1) {
        throw new Error("Can't serialize multiple forms at once");
      }
      if (nodes.length === 0) {
        return json ? '{}' : '';
      }

      if (json) {
        return serializeJSON(nodes[0]);
      }

      return serialize(nodes[0]);
    },
    length: nodes.length,
  };

  nodes.forEach((node, index) => (_returnee[index] = node));

  return _returnee;
}

$.scrollTo = function scrollTo(element, to, duration) {
  if (!element || duration <= 0) return;
  const reduced =
    window.matchMedia &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  element.scrollTo({ top: to, behavior: reduced ? 'auto' : 'smooth' });
};

$.ajax = async function ajax({
  method,
  url,
  data,
  options = { contentType: 'application/json;charset=UTF-8' },
}) {
  const upperMethod = method.toUpperCase();
  const init = {
    method: upperMethod,
  };
  if (data != null || (upperMethod !== 'GET' && upperMethod !== 'HEAD')) {
    init.headers = {
      'Content-Type':
        options.contentType || 'application/json;charset=UTF-8',
    };
  }
  if (data != null) {
    init.body = data;
  }
  const res = await fetch(url, init);
  if (!res.ok) {
    throw new Error(res.statusText || `HTTP ${res.status}`);
  }
  if (res.status === 204) {
    return null;
  }
  const text = await res.text();
  if (!text) {
    return '';
  }
  const contentType = (res.headers && res.headers.get('content-type')) || '';
  if (contentType.includes('application/json') || contentType.includes('+json')) {
    return JSON.parse(text);
  }
  try {
    return JSON.parse(text);
  } catch (_) {
    return text;
  }
};

$.post = (url, data, options) => $.ajax({ method: 'post', url, data, options });

if (window && window.testingMode) {
  window.jqHelpers = $
}

export default $;
