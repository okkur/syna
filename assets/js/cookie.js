(function() {
  const memoryStore = {};

  function getConsent(key) {
    try {
      return window.localStorage.getItem(key);
    } catch (e) {
      return Object.prototype.hasOwnProperty.call(memoryStore, key) ? memoryStore[key] : null;
    }
  }

  function setConsent(key, value) {
    memoryStore[key] = value;
    try {
      window.localStorage.setItem(key, value);
    } catch (e) {
      // Ignore storage errors in restricted contexts
    }
  }

  function hideBanner(banner) {
    banner.classList.add('d-none');
    banner.setAttribute('aria-hidden', 'true');
  }

  function showBanner(banner) {
    banner.classList.remove('d-none');
    banner.removeAttribute('aria-hidden');
  }

  function initCookieBanners() {
    const banners = document.querySelectorAll('[data-cookie-banner]');
    banners.forEach((banner) => {
      const storageKey = banner.getAttribute('data-storage-key') || 'syna-cookie-consent';
      const position = banner.getAttribute('data-position') || 'bottom';

      if (getConsent(storageKey) === 'accepted') {
        if (position !== 'static') {
          hideBanner(banner);
        }
      } else if (position !== 'static') {
        showBanner(banner);
      }

      const acceptButtons = banner.querySelectorAll('[data-cookie-accept]');
      acceptButtons.forEach((btn) => {
        btn.addEventListener('click', () => {
          setConsent(storageKey, 'accepted');
          document.querySelectorAll('[data-cookie-banner]').forEach((other) => {
            const otherKey = other.getAttribute('data-storage-key') || 'syna-cookie-consent';
            if (otherKey === storageKey) {
              hideBanner(other);
            }
          });
          window.dispatchEvent(new CustomEvent('cookie:accept', { detail: { storageKey } }));
        });
      });
    });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initCookieBanners);
  } else {
    initCookieBanners();
  }
})();
