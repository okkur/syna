import $ from './helpers/jq-helpers';

(function() {
  handleScroll();
  updateParallax();
  window.onscroll = handleScroll;
  window.addEventListener('resize', updateParallax);
  $('.scroll-to-top').on('click', scrollToTop);
  $('.scroll-to-top').on('keydown', (e) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault();
      scrollToTop();
    }
  });
})();

let parallaxScheduled = false;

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

function handleScroll() {
  scheduleParallax();
  if (window.scrollY > window.innerHeight / 2) {
    $('.scroll-to-top').removeClass('d-none');
  } else {
    $('.scroll-to-top').addClass('d-none');
  }

  const headerHeight = parseInt(getComputedStyle(document.documentElement).getPropertyValue('--header-height'), 10) || 0;
  const spyOffset = Math.max(64, headerHeight + 8);
  const headers = $(
    '.content-fragment h1, .content-fragment h2, .content-fragment h3, .content-fragment h4, .content-fragment h5, .content-fragment h6, .fragment',
  );
  for (let i = headers.length - 1; i >= 0; i--) {
    const bounds = headers[i].getBoundingClientRect();
    if (bounds.top < spyOffset) {
      $('.scroll-spy a:not(.default-active)').removeClass('active');
      $('.toc #TableOfContents li a').removeClass('active');
      if (headers[i].id) {
        const hashTarget = `#${headers[i].id}`;
        const relTarget = `${window.location.pathname}${hashTarget}`;
        const absTarget = `${window.location.origin}${relTarget}`;
        $(
          `.toc #TableOfContents li a[href="${hashTarget}"], .toc #TableOfContents li a[href="${relTarget}"], .toc #TableOfContents li a[href="${absTarget}"]`,
        ).addClass('active');
        $(
          `.scroll-spy a[href="${hashTarget}"], .scroll-spy a[href="${relTarget}"], .scroll-spy a[href="${absTarget}"]`,
        ).addClass('active');
      }
      break;
    }
  }
}

function scrollToTop() {
  $.scrollTo(document.scrollingElement, 0, 250);
}
