(function() {
  const memoryStore = {};
  const listeners = new Set();
  const facadeSnapshots = new WeakMap();
  const activatedScriptServices = new Set();

  function readManifest() {
    const el = document.getElementById('syna-consent-manifest');
    if (!el) {
      return null;
    }
    try {
      const parsed = JSON.parse(el.textContent || '{}');
      if (!parsed || typeof parsed !== 'object') {
        return null;
      }
      return {
        tier: Number(parsed.tier) || 0,
        policyVersion: Number(parsed.policyVersion) || 1,
        hash: String(parsed.hash || ''),
        storageKey: String(parsed.storageKey || 'syna-consent'),
        categories: Array.isArray(parsed.categories) ? parsed.categories : ['necessary', 'analytics', 'external'],
        services: Array.isArray(parsed.services) ? parsed.services : [],
        pageGlobalServices: Array.isArray(parsed.pageGlobalServices) ? parsed.pageGlobalServices.map(String) : null,
        i18n: parsed.i18n && typeof parsed.i18n === 'object' ? parsed.i18n : {},
      };
    } catch (_) {
      return null;
    }
  }

  function storageGet(key) {
    try {
      return window.localStorage.getItem(key);
    } catch (_) {
      return Object.prototype.hasOwnProperty.call(memoryStore, key) ? memoryStore[key] : null;
    }
  }

  function storageSet(key, val) {
    memoryStore[key] = val;
    try {
      window.localStorage.setItem(key, val);
    } catch (_) {
      // Ignore storage errors in restricted contexts
    }
  }

  function storageRemove(key) {
    delete memoryStore[key];
    try {
      window.localStorage.removeItem(key);
    } catch (_) {
      // Ignore storage errors in restricted contexts
    }
  }

  function readSaved(manifest) {
    if (!manifest) {
      return null;
    }
    const raw = storageGet(manifest.storageKey);
    if (!raw) {
      return null;
    }
    if (raw === 'accepted') {
      return manifest.tier <= 1
        ? {
            v: 1,
            tier: 1,
            policyVersion: manifest.policyVersion,
            hash: manifest.hash,
            updatedAt: '',
            categories: { necessary: true, analytics: false, external: false },
            services: {},
            knownGlobalServices: [],
          }
        : null;
    }
    try {
      const parsed = JSON.parse(raw);
      if (!parsed || typeof parsed !== 'object') {
        return null;
      }
      return {
        v: Number(parsed.v) || 2,
        tier: parsed.tier !== undefined && parsed.tier !== null && parsed.tier !== '' && Number.isFinite(Number(parsed.tier))
          ? Number(parsed.tier)
          : 1,
        policyVersion: Number(parsed.policyVersion) || 0,
        hash: String(parsed.hash || ''),
        updatedAt: String(parsed.updatedAt || ''),
        categories: Object.assign(
          { necessary: true, analytics: false, external: false },
          parsed.categories && typeof parsed.categories === 'object' ? parsed.categories : {},
          { necessary: true },
        ),
        services: parsed.services && typeof parsed.services === 'object' ? Object.assign({}, parsed.services) : {},
        knownGlobalServices: Array.isArray(parsed.knownGlobalServices) ? parsed.knownGlobalServices.slice() : [],
      };
    } catch (_) {
      return null;
    }
  }

  function globalServicesOf(manifest) {
    return manifest.services.filter((s) => s && s.scope === 'global');
  }

  function pageGlobalServicesOf(manifest) {
    if (Array.isArray(manifest.pageGlobalServices)) {
      return manifest.services.filter((s) => s && manifest.pageGlobalServices.includes(s.id));
    }
    return globalServicesOf(manifest);
  }

  function addedGlobalServices(manifest, saved) {
    if (!saved || saved.tier < 2) {
      return [];
    }
    const known = new Set(saved.knownGlobalServices || []);
    return pageGlobalServicesOf(manifest).filter((s) => !known.has(s.id));
  }

  function shouldShowBanner(manifest, saved) {
    if (!manifest || manifest.tier <= 0) {
      return false;
    }
    if (manifest.tier === 1) {
      return !saved || manifest.policyVersion > (saved.policyVersion || 0);
    }
    if (!saved || saved.tier < 2) {
      return true;
    }
    if (manifest.policyVersion > (saved.policyVersion || 0)) {
      return true;
    }
    return addedGlobalServices(manifest, saved).length > 0;
  }

  function moveFocusSafely(hiddenEl) {
    if (!hiddenEl) {
      return;
    }
    const hadFocus = hiddenEl.contains(document.activeElement);
    if (!hadFocus && document.activeElement !== document.body) {
      return;
    }
    const fallback = document.querySelector(
      '#syna-consent-revoke:not(.d-none), main, section.fragment, nav.fragment, a[href], button:not([disabled])',
    );
    if (fallback && typeof fallback.focus === 'function') {
      if (!fallback.hasAttribute('tabindex') && !fallback.matches('a[href], button, input, select, textarea')) {
        fallback.setAttribute('tabindex', '-1');
      }
      fallback.focus({ preventScroll: true });
    }
  }

  function revealFacade(facade, promoteNamedFn) {
    if (!facade || facade.getAttribute('data-consent-revealed') === 'true') {
      return;
    }
    const tpl = facade.querySelector('template[data-consent-template]');
    if (!tpl) {
      return;
    }
    if (!facadeSnapshots.has(facade)) {
      facadeSnapshots.set(facade, {
        html: facade.innerHTML,
        classes: facade.className,
      });
    }
    const service = facade.getAttribute('data-consent-service') || '';
    const category = facade.getAttribute('data-consent-category') || 'external';
    const scripts = facade.getAttribute('data-consent-scripts') || '';
    const fragment = tpl.content.cloneNode(true);
    facade.innerHTML = '';
    facade.appendChild(fragment);
    facade.setAttribute('data-consent-revealed', 'true');
    facade.classList.remove(
      'syna-consent-facade',
      'syna-consent-facade--has-preview',
      'syna-consent-facade--preview-only',
    );
    facade.classList.add('syna-consent-facade--revealed');

    const notify = () => {
      document.dispatchEvent(
        new CustomEvent('syna:consent:reveal', {
          detail: { container: facade, service, category },
        }),
      );
    };
    if (scripts && typeof promoteNamedFn === 'function') {
      promoteNamedFn(scripts).then(notify);
    } else {
      notify();
    }
  }

  function relockFacade(facade) {
    if (!facade || facade.getAttribute('data-consent-revealed') !== 'true') {
      return;
    }
    const snap = facadeSnapshots.get(facade);
    if (!snap) {
      return;
    }
    facade.innerHTML = snap.html;
    facade.className = snap.classes;
    facade.removeAttribute('data-consent-revealed');
    const service = facade.getAttribute('data-consent-service') || '';
    const category = facade.getAttribute('data-consent-category') || 'external';
    document.dispatchEvent(
      new CustomEvent('syna:consent:relock', {
        detail: { container: facade, service, category },
      }),
    );
  }

  function init() {
    const manifest = readManifest();
    if (!manifest) {
      document.addEventListener('click', (e) => {
        const target = e.target instanceof Element ? e.target : null;
        if (!target) {
          return;
        }
        const onceBtn = target.closest('[data-consent-load-once]');
        if (onceBtn) {
          const facade = onceBtn.closest('[data-consent-facade]');
          if (facade) {
            revealFacade(facade, null);
          }
        }
      });
      return;
    }

    const banner = document.getElementById('syna-consent-banner');
    const diffEl = banner ? banner.querySelector('[data-consent-diff]') : null;
    const dialog = document.getElementById('syna-consent-dialog');
    const revokeBtn = document.getElementById('syna-consent-revoke');
    const reloadBanner = dialog ? dialog.querySelector('[data-consent-reload-banner]') : null;
    const promotedScriptPromises = new Map();
    let lastTrigger = null;

    function getState() {
      return readSaved(manifest);
    }

    function hasConsent(categoryOrService) {
      if (!categoryOrService) {
        return false;
      }
      if (categoryOrService === 'necessary') {
        return true;
      }
      const saved = getState();
      if (!saved) {
        return false;
      }
      if (Object.prototype.hasOwnProperty.call(saved.services, categoryOrService)) {
        return Boolean(saved.services[categoryOrService]);
      }
      if (Object.prototype.hasOwnProperty.call(saved.categories, categoryOrService)) {
        return Boolean(saved.categories[categoryOrService]);
      }
      const svc = manifest.services.find((s) => s.id === categoryOrService);
      if (svc && Object.prototype.hasOwnProperty.call(saved.categories, svc.category)) {
        return Boolean(saved.categories[svc.category]);
      }
      return false;
    }

    function isResourceAllowed(serviceId, category) {
      if (serviceId === 'necessary' || category === 'necessary') {
        return true;
      }
      const saved = getState();
      if (!saved) {
        return false;
      }
      if (serviceId && Object.prototype.hasOwnProperty.call(saved.services, serviceId)) {
        return Boolean(saved.services[serviceId]);
      }
      return Boolean((serviceId && hasConsent(serviceId)) || (category && hasConsent(category)));
    }

    function hideBanner() {
      if (!banner) {
        return;
      }
      moveFocusSafely(banner);
      banner.classList.add('d-none');
      banner.setAttribute('aria-hidden', 'true');
    }

    function showBanner(added) {
      if (!banner) {
        return;
      }
      if (diffEl) {
        if (added && added.length > 0) {
          const names = added.map((s) => s.label || s.provider || s.id).join(', ');
          const tpl = manifest.i18n.diffNotice || 'Privacy settings updated — newly added: {services}. Please confirm your preferences.';
          diffEl.textContent = tpl.replace('{services}', names);
          diffEl.classList.remove('d-none');
        } else {
          diffEl.textContent = '';
          diffEl.classList.add('d-none');
        }
      }
      banner.classList.remove('d-none');
      banner.removeAttribute('aria-hidden');
    }

    function syncRevokeButton(saved) {
      if (!revokeBtn) {
        return;
      }
      const bannerVisible = banner && !banner.classList.contains('d-none');
      const show = Boolean(!bannerVisible && saved);
      revokeBtn.classList.toggle('d-none', !show);
    }

    function syncDialogControls() {
      if (!dialog) {
        return;
      }
      const saved = getState();
      dialog.querySelectorAll('[data-consent-category-toggle]').forEach((cb) => {
        const cat = cb.getAttribute('data-consent-category-toggle');
        cb.checked = Boolean(saved && saved.categories[cat]);
      });
      dialog.querySelectorAll('[data-consent-service-toggle]').forEach((cb) => {
        const svcId = cb.getAttribute('data-consent-service-toggle');
        cb.checked = hasConsent(svcId);
      });
    }

    function promoteScriptElement(orig) {
      if (!orig || orig.hasAttribute('data-consent-activated')) {
        return Promise.resolve();
      }
      orig.setAttribute('data-consent-activated', 'true');
      const svc = orig.getAttribute('data-consent-service') || '';
      if (svc) {
        activatedScriptServices.add(svc);
      }
      const el = document.createElement('script');
      if (orig.attributes) {
        for (let i = 0; i < orig.attributes.length; i++) {
          const attr = orig.attributes[i];
          const attrName = attr.name.toLowerCase();
          if (attrName === 'type' || attrName === 'id' || attrName.startsWith('data-consent-')) {
            continue;
          }
          el.setAttribute(attr.name, attr.value);
        }
      }
      const origType = orig.getAttribute('data-consent-type');
      if (origType) {
        el.type = origType;
      }
      const origId = orig.getAttribute('data-consent-id') || orig.getAttribute('id');
      if (origId) {
        if (orig.hasAttribute('id')) {
          orig.removeAttribute('id');
        }
        el.id = origId;
      }
      const src = orig.getAttribute('data-consent-src');
      const integrity = orig.getAttribute('data-consent-integrity');
      const crossorigin = orig.getAttribute('data-consent-crossorigin');
      const name = orig.getAttribute('data-consent-name');
      if (name) {
        el.setAttribute('data-consent-name', name);
      }
      if (integrity) {
        el.integrity = integrity;
      }
      if (crossorigin) {
        el.crossOrigin = crossorigin;
      }
      if (src) {
        el.src = src;
        el.async = orig.getAttribute('data-consent-async') === 'true';
        el.defer = orig.getAttribute('data-consent-defer') === 'true';
        const p = new Promise((resolve) => {
          el.onload = () => resolve();
          el.onerror = () => resolve();
          orig.parentNode.insertBefore(el, orig.nextSibling);
        });
        if (name) {
          promotedScriptPromises.set(name, p);
        }
        return p;
      }
      el.textContent = orig.textContent;
      orig.parentNode.insertBefore(el, orig.nextSibling);
      const resolved = Promise.resolve();
      if (name) {
        promotedScriptPromises.set(name, resolved);
      }
      return resolved;
    }

    function promoteNamedScripts(namesCsv) {
      if (!namesCsv) {
        return Promise.resolve();
      }
      const names = namesCsv.split(',').map((s) => s.trim()).filter(Boolean);
      const pending = [];
      names.forEach((n) => {
        const unactivated = document.querySelectorAll(`script[type="text/plain"][data-consent-name="${n}"]:not([data-consent-activated])`);
        if (unactivated.length > 0) {
          unactivated.forEach((s) => {
            pending.push(promoteScriptElement(s));
          });
        } else if (promotedScriptPromises.has(n)) {
          pending.push(promotedScriptPromises.get(n));
        }
      });
      return Promise.all(pending);
    }

    function promoteStylesheets() {
      const nodes = document.querySelectorAll(
        'link[rel="syna-consent-stylesheet"][data-consent-category]:not([data-consent-activated]), template[data-consent-stylesheet][data-consent-category]:not([data-consent-activated])',
      );
      nodes.forEach((node) => {
        const cat = node.getAttribute('data-consent-category') || '';
        const svc = node.getAttribute('data-consent-service') || '';
        if (!isResourceAllowed(svc, cat)) {
          return;
        }
        node.setAttribute('data-consent-activated', 'true');
        const href = node.getAttribute('data-consent-href');
        if (href) {
          const link = document.createElement('link');
          link.rel = 'stylesheet';
          link.href = href;
          node.parentNode.insertBefore(link, node.nextSibling);
        } else if (node.tagName === 'TEMPLATE') {
          node.parentNode.insertBefore(node.content.cloneNode(true), node.nextSibling);
        }
      });
    }

    function activateConsentedScripts() {
      const grouped = new Map();
      document.querySelectorAll('script[type="text/plain"][data-consent-category]:not([data-consent-activated])').forEach((s) => {
        const cat = s.getAttribute('data-consent-category') || '';
        const svc = s.getAttribute('data-consent-service') || '';
        if (!isResourceAllowed(svc, cat)) {
          return;
        }
        const key = svc || cat || '_default';
        if (!grouped.has(key)) {
          grouped.set(key, []);
        }
        grouped.get(key).push(s);
      });

      grouped.forEach((scripts) => {
        let chain = Promise.resolve();
        scripts.forEach((scriptEl) => {
          chain = chain.then(() => promoteScriptElement(scriptEl));
        });
      });
    }

    function syncFacades() {
      document.querySelectorAll('[data-consent-facade]').forEach((facade) => {
        if (facade.getAttribute('data-consent-preview-only') === 'true') {
          return;
        }
        const svc = facade.getAttribute('data-consent-service') || '';
        const cat = facade.getAttribute('data-consent-category') || 'external';
        const allowed = isResourceAllowed(svc, cat);
        const enforcePreview = facade.getAttribute('data-consent-enforce-preview') === 'true';
        if (enforcePreview) {
          if (allowed) {
            const gate = facade.querySelector('[data-consent-gate]');
            const play = facade.querySelector('[data-consent-enforced-play]');
            if (gate) gate.classList.add('d-none');
            if (play) play.classList.remove('d-none');
          } else {
            if (facade.getAttribute('data-consent-revealed') === 'true') {
              relockFacade(facade);
            }
            const gate = facade.querySelector('[data-consent-gate]');
            const play = facade.querySelector('[data-consent-enforced-play]');
            if (gate) gate.classList.remove('d-none');
            if (play) play.classList.add('d-none');
          }
          return;
        }
        if (allowed) {
          revealFacade(facade, promoteNamedScripts);
        } else if (facade.getAttribute('data-consent-revealed') === 'true') {
          relockFacade(facade);
        }
      });
    }

    function notifyChange(next, prev, source) {
      const added = [];
      const removed = [];
      manifest.services.forEach((s) => {
        const was = Boolean(prev && (prev.services[s.id] !== undefined ? prev.services[s.id] : prev.categories[s.category]));
        const now = Boolean(next.services[s.id] !== undefined ? next.services[s.id] : next.categories[s.category]);
        if (!was && now) added.push(s.id);
        if (was && !now) removed.push(s.id);
      });
      const detail = {
        categories: Object.assign({}, next.categories),
        services: Object.assign({}, next.services),
        added,
        removed,
        source: source || 'api',
      };
      listeners.forEach((fn) => {
        try {
          fn(detail);
        } catch (_) {
          // Isolate listener errors
        }
      });
      window.dispatchEvent(new CustomEvent('syna:consent:change', { detail }));
      return removed;
    }

    function setConsent(partial, source) {
      const prev = getState();
      const baseCategories = prev
        ? Object.assign({}, prev.categories)
        : { necessary: true, analytics: false, external: false };
      const nextCategories = Object.assign(
        baseCategories,
        partial && partial.categories && typeof partial.categories === 'object' ? partial.categories : {},
        { necessary: true },
      );
      const nextServices = Object.assign(
        prev ? Object.assign({}, prev.services) : {},
        partial && partial.services && typeof partial.services === 'object' ? partial.services : {},
      );
      const isFullDecision = source !== 'facade_allow' && source !== 'acknowledge';
      const siteGlobalIds = globalServicesOf(manifest).map((s) => s.id);
      const pageGlobalIds = pageGlobalServicesOf(manifest).map((s) => s.id);
      const knownIds = Array.from(
        new Set(
          (prev ? prev.knownGlobalServices : []).concat(
            isFullDecision ? siteGlobalIds : pageGlobalIds,
          ),
        ),
      );
      const prevPolicy = prev && typeof prev.policyVersion === 'number' ? prev.policyVersion : 0;
      const prevTier = prev && prevPolicy >= manifest.policyVersion && typeof prev.tier === 'number'
        ? prev.tier
        : 0;
      const effectiveTier = isFullDecision && siteGlobalIds.length > 0
        ? Math.max(manifest.tier, 2)
        : manifest.tier;
      const nextTier = Math.max(prevTier, effectiveTier);
      const nextPolicyVersion =
        !isFullDecision && manifest.tier === 0 && prev && prevPolicy < manifest.policyVersion
          ? prevPolicy
          : manifest.policyVersion;
      const record = {
        v: 2,
        tier: nextTier,
        policyVersion: nextPolicyVersion,
        hash: manifest.hash,
        updatedAt: new Date().toISOString(),
        categories: nextCategories,
        services: nextServices,
        knownGlobalServices: knownIds,
      };
      storageSet(manifest.storageKey, JSON.stringify(record));
      const removed = notifyChange(record, prev, source);
      hideBanner();
      syncRevokeButton(record);
      syncDialogControls();
      promoteStylesheets();
      syncFacades();
      activateConsentedScripts();
      if (reloadBanner && removed.some((id) => activatedScriptServices.has(id))) {
        reloadBanner.classList.remove('d-none');
      }
      return record;
    }

    function acceptAll(source) {
      const prev = getState();
      const services = {};
      if (prev && prev.services) {
        Object.keys(prev.services).forEach((id) => {
          services[id] = true;
        });
      }
      manifest.services.forEach((s) => {
        services[s.id] = true;
      });
      return setConsent({ categories: { necessary: true, analytics: true, external: true }, services }, source || 'accept_all');
    }

    function rejectAll(source) {
      const prev = getState();
      const services = {};
      if (prev && prev.services) {
        Object.keys(prev.services).forEach((id) => {
          services[id] = false;
        });
      }
      manifest.services.forEach((s) => {
        services[s.id] = false;
      });
      return setConsent({ categories: { necessary: true, analytics: false, external: false }, services }, source || 'reject_all');
    }

    function openPreferences(trigger) {
      if (!dialog) {
        return;
      }
      lastTrigger = trigger || document.activeElement;
      syncDialogControls();
      if (typeof dialog.showModal === 'function') {
        if (!dialog.open) {
          dialog.showModal();
        }
      } else {
        dialog.setAttribute('open', '');
      }
    }

    function closePreferences() {
      if (!dialog) {
        return;
      }
      if (typeof dialog.close === 'function' && dialog.open) {
        dialog.close();
      } else {
        dialog.removeAttribute('open');
      }
      if (lastTrigger && typeof lastTrigger.focus === 'function' && !lastTrigger.closest('.d-none')) {
        lastTrigger.focus({ preventScroll: true });
      }
      lastTrigger = null;
    }

    function reset() {
      const prev = getState();
      storageRemove(manifest.storageKey);
      syncDialogControls();
      if (manifest.tier > 0) {
        showBanner([]);
      }
      syncRevokeButton(null);
      syncFacades();
      notifyChange({ categories: { necessary: true, analytics: false, external: false }, services: {} }, prev, 'reset');
    }

    function onChange(fn) {
      if (typeof fn !== 'function') {
        return () => {};
      }
      listeners.add(fn);
      return () => {
        listeners.delete(fn);
      };
    }

    window.syna = window.syna || {};
    window.syna.consent = {
      get: getState,
      has: hasConsent,
      set: (p) => setConsent(p, 'api'),
      acceptAll: () => acceptAll('api'),
      rejectAll: () => rejectAll('api'),
      openPreferences: () => openPreferences(document.activeElement),
      closePreferences,
      reset,
      onChange,
    };

    if (dialog) {
      dialog.addEventListener('close', () => {
        if (lastTrigger && typeof lastTrigger.focus === 'function' && !lastTrigger.closest('.d-none')) {
          lastTrigger.focus({ preventScroll: true });
        }
        lastTrigger = null;
      });
      dialog.addEventListener('click', (e) => {
        if (e.target === dialog) {
          closePreferences();
        }
      });
      dialog.querySelectorAll('[data-consent-category-toggle]').forEach((cb) => {
        cb.addEventListener('change', () => {
          const cat = cb.getAttribute('data-consent-category-toggle');
          dialog.querySelectorAll(`[data-consent-service-toggle][data-parent-category="${cat}"]`).forEach((scb) => {
            scb.checked = cb.checked;
          });
        });
      });
      dialog.querySelectorAll('[data-consent-service-toggle]').forEach((scb) => {
        scb.addEventListener('change', () => {
          const cat = scb.getAttribute('data-parent-category');
          if (!cat) {
            return;
          }
          const siblings = Array.from(dialog.querySelectorAll(`[data-consent-service-toggle][data-parent-category="${cat}"]`));
          const catCb = dialog.querySelector(`[data-consent-category-toggle="${cat}"]`);
          if (catCb) {
            catCb.checked = siblings.some((el) => el.checked);
          }
        });
      });
    }

    document.addEventListener('click', (e) => {
      const target = e.target instanceof Element ? e.target : null;
      if (!target) {
        return;
      }
      const openEl = target.closest('[data-consent-open], a[href="#consent-settings"]');
      if (openEl) {
        if (openEl.tagName === 'A') {
          e.preventDefault();
        }
        openPreferences(openEl);
        return;
      }
      if (target.closest('[data-consent-close]')) {
        closePreferences();
        return;
      }
      if (target.closest('[data-consent-acknowledge]')) {
        setConsent({ categories: { necessary: true, analytics: false, external: false } }, 'acknowledge');
        return;
      }
      if (target.closest('[data-consent-accept]')) {
        acceptAll('banner_or_dialog');
        closePreferences();
        return;
      }
      if (target.closest('[data-consent-reject]')) {
        rejectAll('banner_or_dialog');
        closePreferences();
        return;
      }
      if (target.closest('[data-consent-save]') && dialog) {
        const categories = {};
        const services = {};
        dialog.querySelectorAll('[data-consent-category-toggle]').forEach((cb) => {
          const cat = cb.getAttribute('data-consent-category-toggle');
          categories[cat] = cb.checked;
        });
        dialog.querySelectorAll('[data-consent-service-toggle]').forEach((scb) => {
          const svc = scb.getAttribute('data-consent-service-toggle');
          services[svc] = scb.checked;
        });
        const wasReloadVisible = Boolean(reloadBanner && !reloadBanner.classList.contains('d-none'));
        setConsent({ categories, services }, 'save');
        const nowReloadVisible = Boolean(reloadBanner && !reloadBanner.classList.contains('d-none'));
        if (!nowReloadVisible || wasReloadVisible) {
          closePreferences();
        }
        return;
      }
      if (target.closest('[data-consent-reload]')) {
        window.location.reload();
        return;
      }
      const onceBtn = target.closest('[data-consent-load-once]');
      if (onceBtn) {
        const facade = onceBtn.closest('[data-consent-facade]');
        if (facade) {
          revealFacade(facade, promoteNamedScripts);
        }
        return;
      }
      const allowBtn = target.closest('[data-consent-allow-service]');
      if (allowBtn) {
        const facade = allowBtn.closest('[data-consent-facade]');
        const svc = allowBtn.getAttribute('data-consent-allow-service') || (facade && facade.getAttribute('data-consent-service')) || '';
        if (svc) {
          const services = {};
          services[svc] = true;
          setConsent({ services }, 'facade_allow');
          if (facade && facade.getAttribute('data-consent-enforce-preview') === 'true') {
            revealFacade(facade, promoteNamedScripts);
          }
        } else if (facade) {
          revealFacade(facade, promoteNamedScripts);
        }
      }
    });

    const saved = getState();
    const added = addedGlobalServices(manifest, saved);
    if (shouldShowBanner(manifest, saved)) {
      showBanner(added);
    } else {
      hideBanner();
    }
    syncRevokeButton(saved);
    promoteStylesheets();
    syncFacades();
    activateConsentedScripts();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
