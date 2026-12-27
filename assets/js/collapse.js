import $ from './helpers/jq-helpers';

const collapse = $('[data-toggle="collapse"]:not(.navbar-toggler)');
const addCollapse = $('[data-toggle="collapse"][data-add-collapse]');

addCollapse.$nodes.forEach((collapsible) => {
  const target = $(collapsible.dataset.target);

  if (target && target[0] && target[0].children.length) {
    const node = $(collapsible.dataset.addCollapse);
    node.append('<i class="fas fa-chevron-down text-primary" aria-hidden="true"></i>');
  } else {
    collapsible.removeAttribute('role');
    collapsible.removeAttribute('tabindex');
    collapsible.removeAttribute('aria-expanded');
    collapsible.removeAttribute('aria-controls');
  }
});

function toggleCollapse(el) {
  const target = $(el).attr('data-target');
  if (!target) {
    return;
  }
  const targetEl = $(target);
  if (!targetEl[0]) {
    return;
  }
  const isOpen = targetEl.hasClass('show') || $(el).attr('aria-expanded') === 'true';

  if (isOpen) {
    hideCollapse(el, target);
  } else {
    showCollapse(el, target);
  }
}

collapse.on('click', function(e) {
  if (e.target instanceof Element && e.target.closest('a')) {
    return;
  }
  toggleCollapse(this);
});

collapse.on('keydown', function(e) {
  if (e.target instanceof Element && e.target.closest('a')) {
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

const hideCollapse = function(el, target) {
  $(el).attr('aria-expanded', 'false');
  $(el).addClass('collapsed');
  $(target).removeClass('show');
};

const showCollapse = function(el, target) {
  $(el).attr('aria-expanded', 'true');
  $(el).removeClass('collapsed');
  $(target).addClass('show');
};
