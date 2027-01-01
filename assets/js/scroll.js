import $ from './helpers/jq-helpers';

let parallaxScheduled = false;

(function() {
  handleScroll();
  updateParallax();
  window.addEventListener('scroll', handleScroll, { passive: true });
  window.addEventListener('resize', updateParallax);
  $('.scroll-to-top').on('click', scrollToTop);
  $('.scroll-to-top').on('keydown', (e) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      scrollToTop();
      const topTarget = document.querySelector('main, header, section.fragment, nav');
      if (topTarget && typeof topTarget.focus === 'function') {
        if (!topTarget.hasAttribute('tabindex')) {
          topTarget.setAttribute('tabindex', '-1');
        }
        topTarget.focus({ preventScroll: true });
      }
    }
  });
})();

function scheduleParallax() {
  if (parallaxScheduled) {
    return;
  }
  parallaxScheduled = true;
  window.requestAnimationFrame(() => {
    parallaxScheduled = false;
    updateParallax();
  });
}

function updateParallax() {
  const containers = document.querySelectorAll('[data-parallax]');
  if (!containers.length) {
    return;
  }
  const reducedMotion =
    window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const vh = window.innerHeight || document.documentElement.clientHeight || 0;

  containers.forEach((el) => {
    const layer = el.querySelector('.fragment-bg-layer');
    if (!layer) {
      return;
    }
    const ratio = parseFloat(el.getAttribute('data-parallax'));
    if (reducedMotion || Number.isNaN(ratio) || ratio === 100) {
      layer.style.transform = '';
      layer.style.top = '';
      layer.style.bottom = '';
      return;
    }
    const factor = 1 - ratio / 100;
    const rect = el.getBoundingClientRect();
    const offset = (vh / 2 - (rect.top + rect.height / 2)) * factor;
    const bleed = Math.ceil(Math.abs(factor) * (vh + rect.height) * 0.55) + 20;
    layer.style.top = `-${bleed}px`;
    layer.style.bottom = `-${bleed}px`;
    layer.style.transform = `translate3d(0, ${offset.toFixed(2)}px, 0)`;
  });
}

export function handleScroll() {
  scheduleParallax();
  if (window.scrollY > window.innerHeight / 2) {
    $('.scroll-to-top').removeClass('d-none');
  } else {
    $('.scroll-to-top').addClass('d-none');
  }

  const rootStyle = getComputedStyle(document.documentElement);
  const headerHeight = parseFloat(rootStyle.getPropertyValue('--header-height')) || 0;
  const rawScrollPadding = parseFloat(rootStyle.scrollPaddingTop);
  const scrollPaddingTop = Number.isNaN(rawScrollPadding) ? headerHeight : rawScrollPadding;
  const headers = $(
    '.content-fragment h1[id], .content-fragment h2[id], .content-fragment h3[id], .content-fragment h4[id], .content-fragment h5[id], .content-fragment h6[id], .fragment:not(nav)',
  );
  for (let i = headers.length - 1; i >= 0; i--) {
    if (headers[i].classList.contains('syna-consent-banner')) {
      continue;
    }
    if (headers[i].closest('.content-sidebar')) {
      continue;
    }
    const cs = getComputedStyle(headers[i]);
    if (cs.display === 'none' || cs.visibility === 'hidden' || cs.position === 'fixed' || cs.position === 'sticky') {
      continue;
    }
    const bounds = headers[i].getBoundingClientRect();
    if (bounds.width === 0 && bounds.height === 0) {
      continue;
    }
    const scrollMarginTop = parseFloat(cs.scrollMarginTop) || 0;
    const spyOffset = scrollPaddingTop + scrollMarginTop + 12;
    if (bounds.top < spyOffset) {
      $('.scroll-spy a:not(.default-active)').removeClass('active');
      $('.toc nav li a').removeClass('active');
      if (headers[i].id) {
        const normPath = (p) => p.replace(/\/index\.html$/, '/').replace(/\/+$/, '') || '/';
        const currentPath = normPath(window.location.pathname);
        const matchesHeading = (anchor) => {
          const href = anchor.getAttribute('href');
          if (!href || !href.includes('#')) {
            return false;
          }
          let url;
          try {
            url = new URL(href, window.location.href);
          } catch (_) {
            return false;
          }
          if (url.origin !== window.location.origin) {
            return false;
          }
          if (normPath(url.pathname) !== currentPath) {
            return false;
          }
          const rawHash = url.hash.slice(1);
          let decodedHash = rawHash;
          try {
            decodedHash = decodeURIComponent(rawHash);
          } catch (_) {
            decodedHash = rawHash;
          }
          return decodedHash === headers[i].id;
        };
        document.querySelectorAll('.toc nav li a[href*="#"]').forEach((a) => {
          if (matchesHeading(a)) {
            a.classList.add('active');
          }
        });
        document.querySelectorAll('.scroll-spy a[href*="#"]').forEach((a) => {
          if (matchesHeading(a)) {
            a.classList.add('active');
          }
        });
      }
      break;
    }
  }
}

function scrollToTop() {
  $.scrollTo(document.scrollingElement, 0, 250);
}
