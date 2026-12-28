// Updated the script from https://stackoverflow.com/questions/43417452/animate-navbar-collapse-using-pure-js-css/43434017#43434017
import $ from './jq-helpers';

const toggle = document.querySelectorAll('.navbar-toggler');
const collapse = document.querySelectorAll('.navbar-collapse');
const dropdowns = document.querySelectorAll('.dropdown') || [];
const NAVBAR_BREAKPOINT = 992;

function resolveTargetElement(selector, root) {
  if (!selector || typeof selector !== 'string') {
    return null;
  }
  const trimmed = selector.trim();
  if (!trimmed) {
    return null;
  }
  if (trimmed[0] === '#' && !/[\s>+~.[(:]/.test(trimmed.slice(1))) {
    const idEl = document.getElementById(trimmed.slice(1));
    if (idEl && (!root || root.contains(idEl))) {
      return idEl;
    }
    return idEl || null;
  }
  try {
    return (root && root.querySelector(trimmed)) || document.querySelector(trimmed);
  } catch (_) {
    return null;
  }
}

function toggleMenu(node) {
  const nav = node.closest('nav');
  const menu = resolveTargetElement(node.dataset.target, nav);
  if (!menu) {
    return;
  }
  const isExpanded = menu.classList.toggle('show');
  menu.classList.toggle('in', isExpanded);
  node.classList.toggle('collapsed', !isExpanded);
  node.setAttribute('aria-expanded', isExpanded ? 'true' : 'false');
}

function closeMenus() {
  Array.from(dropdowns || []).forEach((node) => {
    const dropdownToggle = node.querySelector('.dropdown-toggle');
    if (dropdownToggle) {
      dropdownToggle.classList.remove('dropdown-open');
      dropdownToggle.setAttribute('aria-expanded', 'false');
    }
    const menu = node.querySelector('.dropdown-menu');
    if (menu) {
      menu.classList.remove('show');
    }
    node.classList.remove('open', 'show');
  });
}

function closeCollapse(menu, immediate) {
  const menus = menu ? [menu] : Array.from(collapse || []);
  menus.forEach((node) => {
    if (immediate) {
      const prevTransition = node.style.transition;
      node.style.transition = 'none';
      node.classList.remove('in', 'show');
      void node.offsetHeight;
      node.style.transition = prevTransition;
    } else {
      node.classList.remove('in', 'show');
    }
    const nav = node.closest('nav');
    Array.from(toggle || []).forEach((btn) => {
      const target = btn.dataset.target;
      const btnNav = btn.closest('nav');
      const btnMenu = target ? resolveTargetElement(target, btnNav) : null;
      if (!menu || btnMenu === node || (nav && btnNav === nav && !target)) {
        btn.classList.add('collapsed');
        btn.setAttribute('aria-expanded', 'false');
      }
    });
  });
}

function closeMenusOnResize() {
  if (window.innerWidth >= NAVBAR_BREAKPOINT) {
    closeMenus();
    closeCollapse();
  }
}

window.addEventListener('resize', closeMenusOnResize, false);
Array.from(toggle || []).forEach((node) =>
  node.addEventListener('click', (e) => toggleMenu(node), false),
);

document.addEventListener('click', (e) => {
  const link = e.target.closest && e.target.closest('a');
  if (!link) {
    return;
  }
  const menu = link.closest('.navbar-collapse');
  const closeMobile = (immediate, closeAnyOpen = false) => {
    if (window.innerWidth >= NAVBAR_BREAKPOINT) {
      return;
    }
    if (menu) {
      closeMenus();
      closeCollapse(menu, immediate);
    } else if (closeAnyOpen) {
      const openMenus = Array.from(
        document.querySelectorAll('.navbar-collapse.show, .navbar-collapse.in'),
      );
      if (openMenus.length) {
        closeMenus();
        openMenus.forEach((openMenu) => closeCollapse(openMenu, immediate));
      }
    }
  };
  const isToggle =
    link.classList.contains('dropdown-toggle') || link.hasAttribute('data-toggle');

  if (
    !isToggle &&
    !e.defaultPrevented &&
    e.button === 0 &&
    !e.metaKey &&
    !e.ctrlKey &&
    !e.shiftKey &&
    !e.altKey &&
    (!link.target || link.target === '_self')
  ) {
    let url;
    try {
      url = new URL(link.href, window.location.href);
    } catch (_) {
      url = null;
    }
    const normPath = (p) => p.replace(/\/index\.html$/, '/').replace(/\/+$/, '') || '/';
    let id = '';
    if (url && url.hash.length > 1) {
      try {
        id = decodeURIComponent(url.hash.slice(1));
      } catch (_) {
        id = '';
      }
    }
    const target = id && !id.includes('=') ? document.getElementById(id) : null;
    if (
      url &&
      target &&
      url.origin === window.location.origin &&
      normPath(url.pathname) === normPath(window.location.pathname) &&
      (!url.search || url.search === window.location.search)
    ) {
      if (link.classList.contains('anchor')) {
        e.preventDefault();
        closeMobile(true, true);
        const reduce =
          window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
        target.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' });
        if (window.location.hash !== url.hash) {
          window.history.pushState(null, '', url.hash);
        }
        return;
      }
      closeMobile(true, true);
      return;
    }
  }
  if (menu && !isToggle) {
    closeMobile();
  }
});
