(function() {
  const SWIPE_THRESHOLD = 40;

  function initCarousel(root) {
    const slides = Array.from(root.querySelectorAll('.carousel-item'));
    if (slides.length <= 1) {
      return;
    }

    const indicators = Array.from(root.querySelectorAll('.carousel-indicators li'));
    const prevBtn = root.querySelector('[data-slide="prev"]');
    const nextBtn = root.querySelector('[data-slide="next"]');
    const intervalMs = Math.max(0, parseInt(root.getAttribute('data-interval') || '0', 10) || 0);
    const reducedMotionQuery = window.matchMedia
      ? window.matchMedia('(prefers-reduced-motion: reduce)')
      : null;
    let reducedMotion = Boolean(reducedMotionQuery && reducedMotionQuery.matches);

    let activeIndex = Math.max(0, slides.findIndex((s) => s.classList.contains('active')));
    let timerId = null;
    let isHoverPaused = false;
    let isFocusPaused = false;
    let touchStartX = null;

    function goTo(index) {
      const nextIndex = ((index % slides.length) + slides.length) % slides.length;
      if (nextIndex === activeIndex) {
        return;
      }
      slides[activeIndex].classList.remove('active');
      slides[nextIndex].classList.add('active');

      if (indicators[activeIndex]) {
        indicators[activeIndex].classList.remove('active');
        const btn = indicators[activeIndex].querySelector('button');
        if (btn) btn.removeAttribute('aria-current');
      }
      if (indicators[nextIndex]) {
        indicators[nextIndex].classList.add('active');
        const btn = indicators[nextIndex].querySelector('button');
        if (btn) btn.setAttribute('aria-current', 'true');
      }
      activeIndex = nextIndex;
    }

    function stopAutoplay() {
      if (timerId !== null) {
        window.clearInterval(timerId);
        timerId = null;
      }
    }

    function startAutoplay() {
      stopAutoplay();
      if (intervalMs <= 0 || reducedMotion || isHoverPaused || isFocusPaused || document.hidden) {
        return;
      }
      timerId = window.setInterval(() => {
        goTo(activeIndex + 1);
      }, intervalMs);
    }

    if (prevBtn) {
      prevBtn.addEventListener('click', (e) => {
        e.preventDefault();
        goTo(activeIndex - 1);
        startAutoplay();
      });
    }

    if (nextBtn) {
      nextBtn.addEventListener('click', (e) => {
        e.preventDefault();
        goTo(activeIndex + 1);
        startAutoplay();
      });
    }

    indicators.forEach((ind, idx) => {
      ind.addEventListener('click', (e) => {
        e.preventDefault();
        goTo(idx);
        startAutoplay();
      });
    });

    root.addEventListener('keydown', (e) => {
      if (e.altKey || e.ctrlKey || e.metaKey) {
        return;
      }
      const tag = e.target && e.target.tagName;
      if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || (e.target && e.target.isContentEditable)) {
        return;
      }
      if (e.key === 'ArrowLeft') {
        e.preventDefault();
        goTo(activeIndex - 1);
        startAutoplay();
      } else if (e.key === 'ArrowRight') {
        e.preventDefault();
        goTo(activeIndex + 1);
        startAutoplay();
      }
    });

    root.addEventListener('mouseenter', () => {
      isHoverPaused = true;
      stopAutoplay();
    });
    root.addEventListener('mouseleave', () => {
      isHoverPaused = false;
      startAutoplay();
    });
    root.addEventListener('focusin', () => {
      isFocusPaused = true;
      stopAutoplay();
    });
    root.addEventListener('focusout', (e) => {
      if (!root.contains(e.relatedTarget)) {
        isFocusPaused = false;
        startAutoplay();
      }
    });

    document.addEventListener('visibilitychange', () => {
      if (document.hidden) {
        stopAutoplay();
      } else {
        startAutoplay();
      }
    });

    root.addEventListener('touchstart', (e) => {
      if (e.touches && e.touches.length === 1) {
        touchStartX = e.touches[0].clientX;
      }
    }, { passive: true });
    root.addEventListener('touchcancel', () => {
      touchStartX = null;
    }, { passive: true });
    root.addEventListener('touchend', (e) => {
      if (touchStartX === null || !e.changedTouches || !e.changedTouches.length) {
        return;
      }
      const dx = e.changedTouches[0].clientX - touchStartX;
      touchStartX = null;
      if (Math.abs(dx) >= SWIPE_THRESHOLD) {
        goTo(dx < 0 ? activeIndex + 1 : activeIndex - 1);
        startAutoplay();
      }
    });

    if (reducedMotionQuery) {
      const onMotionChange = (e) => {
        reducedMotion = Boolean(e.matches);
        startAutoplay();
      };
      if (typeof reducedMotionQuery.addEventListener === 'function') {
        reducedMotionQuery.addEventListener('change', onMotionChange);
      } else if (typeof reducedMotionQuery.addListener === 'function') {
        reducedMotionQuery.addListener(onMotionChange);
      }
    }

    root.addEventListener('pointerdown', (e) => {
      if (e.isPrimary === false) {
        return;
      }
      if (e.pointerType === 'touch' || e.button === 0) {
        touchStartX = e.clientX;
      }
    });
    root.addEventListener('pointercancel', () => {
      touchStartX = null;
    });
    root.addEventListener('pointerleave', () => {
      touchStartX = null;
    });
    window.addEventListener('pointerup', () => {
      touchStartX = null;
    });
    root.addEventListener('pointerup', (e) => {
      if (touchStartX === null) {
        return;
      }
      const dx = e.clientX - touchStartX;
      touchStartX = null;
      if (
        e.pointerType !== 'touch' &&
        window.getSelection &&
        window.getSelection().toString().length > 0
      ) {
        return;
      }
      if (Math.abs(dx) >= SWIPE_THRESHOLD) {
        goTo(dx < 0 ? activeIndex + 1 : activeIndex - 1);
        startAutoplay();
      }
    });

    startAutoplay();
  }

  function initAllCarousels() {
    document.querySelectorAll('[data-syna-carousel]').forEach(initCarousel);
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initAllCarousels);
  } else {
    initAllCarousels();
  }
})();
