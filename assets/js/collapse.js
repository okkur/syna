import $ from './helpers/jq-helpers';

function querySelectorSafe(selector) {
  if (!selector || typeof selector !== 'string') {
    return null;
  }
  const trimmed = selector.trim();
  if (!trimmed) {
    return null;
  }
  if (trimmed[0] === '#') {
    if (!/[\s>+~.[(:]/.test(trimmed.slice(1))) {
      return document.getElementById(trimmed.slice(1));
    }
    const match = trimmed.match(/^#([^\s>+~]+)(\s+[\s\S]+)$/);
    if (match) {
      const root = document.getElementById(match[1]);
      if (!root) {
        return null;
      }
      try {
        return root.querySelector(match[2].trim());
      } catch (_) {
        return null;
      }
    }
  }
  try {
    return document.querySelector(trimmed);
  } catch (_) {
    return null;
  }
}

const collapse = $('[data-toggle="collapse"]:not(.navbar-toggler)');
const addCollapse = $('[data-toggle="collapse"][data-add-collapse]');

addCollapse.$nodes.forEach((collapsible) => {
  const targetEl = querySelectorSafe(collapsible.dataset.target);

  if (targetEl && targetEl.children.length) {
    const nodeEl = querySelectorSafe(collapsible.dataset.addCollapse);
    if (nodeEl) {
      $(nodeEl).append('<i class="fas fa-chevron-down text-primary" aria-hidden="true"></i>');
    }
  } else {
    collapsible.removeAttribute('role');
    collapsible.removeAttribute('tabindex');
    collapsible.removeAttribute('aria-expanded');
    collapsible.removeAttribute('aria-controls');
    collapsible.removeAttribute('data-toggle');
    collapsible.dataset.collapseEmpty = 'true';
    if (collapsible.tagName === 'BUTTON') {
      collapsible.classList.add('d-none');
    }
  }
});

function toggleCollapse(el) {
  if (el.dataset && el.dataset.collapseEmpty === 'true') {
    return;
  }
  const target = $(el).attr('data-target');
  if (!target) {
    return;
  }
  const targetEl = querySelectorSafe(target);
  if (!targetEl) {
    return;
  }
  const isOpen = targetEl.classList.contains('show') || $(el).attr('aria-expanded') === 'true';

  if (isOpen) {
    hideCollapse(el, targetEl);
  } else {
    showCollapse(el, targetEl);
  }
}

collapse.on('click', function(e) {
  if (e.target instanceof Element && e.target.closest('a')) {
    return;
  }
  if (this.dataset && this.dataset.collapseEmpty === 'true') {
    return;
  }
  toggleCollapse(this);
});

collapse.on('keydown', function(e) {
  if (e.target instanceof Element && e.target.closest('a')) {
    return;
  }
  if (this.dataset && this.dataset.collapseEmpty === 'true') {
    return;
  }
  if (
    (e.key === 'Enter' || e.key === ' ') &&
    this.getAttribute('role') === 'button'
  ) {
    e.preventDefault();
    toggleCollapse(this);
  }
});

const hideCollapse = function(el, targetEl) {
  $(el).attr('aria-expanded', 'false');
  $(el).addClass('collapsed');
  targetEl.classList.remove('show');
};

const showCollapse = function(el, targetEl) {
  $(el).attr('aria-expanded', 'true');
  $(el).removeClass('collapsed');
  targetEl.classList.add('show');
};
