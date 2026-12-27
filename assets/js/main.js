import './helpers/bootstrap-helper';
import './scroll';
import './modal';

import $ from './helpers/jq-helpers';

function closeDropdowns(exceptParent) {
  document.querySelectorAll('.dropdown-menu.show').forEach((menu) => {
    const parent = menu.parentElement;
    if (exceptParent && parent === exceptParent) {
      return;
    }
    menu.classList.remove('show');
    if (parent) {
      parent.classList.remove('show');
      const toggle = parent.querySelector('.dropdown-toggle');
      if (toggle) {
        toggle.setAttribute('aria-expanded', 'false');
      }
    }
  });
}

$(document)
  .on('click', '.btn-group-toggle .btn', (e) => {
    const btn = e.target instanceof Element ? e.target.closest('.btn-group-toggle .btn') : null;
    if (!btn) {
      return;
    }
    const group = btn.closest('.btn-group-toggle');
    if (group) {
      $(group).$('label.btn.active').removeClass('active');
    }
    $(btn).addClass('active');
  })
  .on('click', '.dropdown-toggle', (e) => {
    const toggle = e.target.closest('.dropdown-toggle');
    if (!toggle) {
      return;
    }
    if (toggle.tagName === 'A' && toggle.getAttribute('href') === '#') {
      e.preventDefault();
    }
    const parent = toggle.parentElement;
    const dropdowns = $(parent).$('.dropdown-menu');
    const isOpen = parent.classList.contains('show');
    closeDropdowns(parent);
    if (isOpen) {
      parent.classList.remove('show');
      dropdowns.removeClass('show');
    } else {
      parent.classList.add('show');
      dropdowns.addClass('show');
    }
    toggle.setAttribute('aria-expanded', String(!isOpen));
  })
  .on('click', '.dropdown-item', (e) => {
    const item = e.target.closest('.dropdown-item');
    if (!item) {
      return;
    }
    const dropdown = item.parentElement;
    const button = $(dropdown.parentElement).$('.dropdown-toggle');
    if (button.$nodes[0] && !button.$nodes[0].classList.contains('nav-link')) {
      button.text(item.innerText);
      button.attr('data-value', item.dataset.value);
    }
    $(dropdown).removeClass('show');
    $(dropdown.parentElement).removeClass('show');
    if (button.$nodes[0]) {
      button.$nodes[0].setAttribute('aria-expanded', 'false');
    }
  })
  .on('click', 'a[href*="event="], a[href*="e="]', (e) => {
    const link = e.target instanceof Element ? e.target.closest('a[href*="event="], a[href*="e="]') : null;
    if (!link || !link.href) {
      return;
    }
    let parsed;
    try {
      parsed = new URL(link.href, window.location.href);
    } catch (_) {
      return;
    }
    const normPath = (p) => p.replace(/\/+$/, '') || '/';
    if (
      parsed.origin !== window.location.origin ||
      normPath(parsed.pathname) !== normPath(window.location.pathname)
    ) {
      return;
    }
    if (window.syna.stream._publishHashChange(link.href)) {
      e.preventDefault();
      return false;
    }
  });

document.addEventListener('click', (e) => {
  if (!e.target.closest || (!e.target.closest('.dropdown-menu') && !e.target.closest('.dropdown-toggle'))) {
    closeDropdowns(null);
  }
});

document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    const active = document.activeElement;
    const openDd = active && active.closest ? active.closest('.dropdown') : null;
    const hasOpenMenu = openDd && openDd.querySelector('.dropdown-menu.show');
    closeDropdowns(null);
    if (hasOpenMenu) {
      const toggle = openDd.querySelector('.dropdown-toggle');
      if (toggle && typeof toggle.focus === 'function') {
        toggle.focus();
      }
    }
  }
});

function updateStickyNavOffsets() {
  const stickyNavs = document.querySelectorAll('nav.fragment[data-sticky-nav="true"]');
  if (!stickyNavs.length) {
    return;
  }
  let cumulativeTop = 0;
  stickyNavs.forEach((nav) => {
    nav.style.setProperty('top', `${cumulativeTop}px`);
    const collapseMenu = nav.querySelector('.navbar-collapse.show');
    const navRect = nav.getBoundingClientRect();
    let h = Math.ceil(navRect.height) || 56;
    if (collapseMenu) {
      h = Math.max(56, h - Math.ceil(collapseMenu.getBoundingClientRect().height));
    }
    cumulativeTop += h;
  });
  const totalHeight = stickyNavs.length === 1 ? Math.max(56, cumulativeTop) : cumulativeTop;
  document.documentElement.style.setProperty('--header-height', `${totalHeight}px`);
}

if (document.readyState === 'loading') {
  document.addEventListener('DOMContentLoaded', updateStickyNavOffsets);
} else {
  updateStickyNavOffsets();
}
window.addEventListener('load', updateStickyNavOffsets);
window.addEventListener('resize', updateStickyNavOffsets);
