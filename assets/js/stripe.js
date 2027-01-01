function hasOwn(obj, key) {
  return Object.prototype.hasOwnProperty.call(obj, key);
}

function updateSummaryField(el, value) {
  if (!el) {
    return '';
  }
  const text = value == null ? '' : String(value);
  el.textContent = text;
  el.classList.toggle('d-none', text === '');
  return text;
}

function syncStripeMount(container, mount, clearOnEmpty) {
  if (!mount) {
    return;
  }
  const publishableKey = container.dataset.publishableKey || '';
  const nextBuyButtonId = container.dataset.buyButtonId || '';
  const nextClientRef = container.dataset.clientReferenceId || '';
  if (clearOnEmpty && !nextBuyButtonId) {
    mount.textContent = '';
    return;
  }
  if (!nextBuyButtonId || !publishableKey) {
    return;
  }
  const current = mount.querySelector('stripe-buy-button');
  const changed =
    !current ||
    (current.getAttribute('buy-button-id') || '') !== nextBuyButtonId ||
    (current.getAttribute('publishable-key') || '') !== publishableKey ||
    (current.getAttribute('client-reference-id') || '') !== nextClientRef;

  if (changed) {
    // Stripe web components only initialize in connectedCallback, so re-mount on attribute changes.
    mount.textContent = '';
    const el = document.createElement('stripe-buy-button');
    el.setAttribute('buy-button-id', nextBuyButtonId);
    el.setAttribute('publishable-key', publishableKey);
    if (nextClientRef) {
      el.setAttribute('client-reference-id', nextClientRef);
    }
    mount.appendChild(el);
  }
}

function updateStripeFragments(args = {}, meta = {}) {
  if (!args || typeof args !== 'object') {
    return;
  }

  const isUrlEvent = Boolean(meta && meta.source === 'url');
  const targetFragment = String(args.fragment || args.target || '').trim();
  const hasProduct = hasOwn(args, 'product') || hasOwn(args, 'title');
  const nextProduct = hasOwn(args, 'product') ? args.product : args.title;
  const hasPrice = hasOwn(args, 'price');
  const hasBuyButtonId = hasOwn(args, 'buy_button_id') || hasOwn(args, 'buyButtonId');
  const incomingBuyButtonId = hasOwn(args, 'buy_button_id')
    ? args.buy_button_id
    : args.buyButtonId;
  const hasClientRef =
    hasOwn(args, 'client_reference_id') || hasOwn(args, 'clientReferenceId');
  const incomingClientRef = hasOwn(args, 'client_reference_id')
    ? args.client_reference_id
    : args.clientReferenceId;

  const containers = document.querySelectorAll(
    '.syna-stripe[data-stripe-mode="buy-button"]',
  );
  let firstUpdated = null;

  containers.forEach((container) => {
    if (isUrlEvent && container.dataset.allowUrlEvents === 'false') {
      return;
    }
    const section = container.closest('section.fragment');
    if (
      targetFragment &&
      container.dataset.stripeFragment !== targetFragment &&
      (!section || section.id !== targetFragment)
    ) {
      return;
    }

    const summaryEl = container.querySelector('[data-stripe-summary]');
    const productEl = container.querySelector('[data-render="product"]');
    const priceEl = container.querySelector('[data-render="price-value"]');

    const productText = hasProduct
      ? updateSummaryField(productEl, nextProduct)
      : productEl
        ? productEl.textContent
        : '';
    const priceText = hasPrice
      ? updateSummaryField(priceEl, args.price)
      : priceEl
        ? priceEl.textContent
        : '';

    if (summaryEl) {
      summaryEl.classList.toggle('d-none', productText === '' && priceText === '');
    }

    let applyBuyButtonId = hasBuyButtonId;
    if (hasBuyButtonId && container.dataset.allowedBuyButtonIds) {
      try {
        const allowlist = JSON.parse(container.dataset.allowedBuyButtonIds);
        const candidateId = String(incomingBuyButtonId || '');
        if (Array.isArray(allowlist) && candidateId && !allowlist.includes(candidateId)) {
          applyBuyButtonId = false;
        }
      } catch (_) {
        applyBuyButtonId = false;
      }
    }
    const applyClientRef =
      hasClientRef && !(isUrlEvent && container.dataset.staticClientReference === 'true');

    const nextBuyButtonId = applyBuyButtonId
      ? String(incomingBuyButtonId || '')
      : container.dataset.buyButtonId || '';
    const nextClientRef = applyClientRef
      ? String(incomingClientRef || '')
      : container.dataset.clientReferenceId || '';

    container.dataset.buyButtonId = nextBuyButtonId;
    if (nextClientRef) {
      container.dataset.clientReferenceId = nextClientRef;
    } else {
      delete container.dataset.clientReferenceId;
    }

    const mount = container.querySelector('[data-stripe-mount]');
    if (mount) {
      syncStripeMount(container, mount, applyBuyButtonId);
    } else {
      const tpl = container.querySelector('template[data-consent-template]');
      const tplMount = tpl && tpl.content ? tpl.content.querySelector('[data-stripe-mount]') : null;
      if (tplMount) {
        syncStripeMount(container, tplMount, applyBuyButtonId);
      }
    }

    if (!firstUpdated) {
      firstUpdated = container;
    }
  });

  if (firstUpdated && typeof firstUpdated.scrollIntoView === 'function') {
    const reduce =
      window.matchMedia &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    firstUpdated.scrollIntoView({
      behavior: reduce ? 'auto' : 'smooth',
      block: 'center',
    });
  }
}

document.addEventListener('syna:consent:reveal', (e) => {
  const root = e && e.detail && e.detail.container;
  if (!root || typeof root.closest !== 'function') {
    return;
  }
  const container = root.closest('.syna-stripe[data-stripe-mode="buy-button"]');
  if (container) {
    syncStripeMount(container, container.querySelector('[data-stripe-mount]'), false);
  }
});

window.syna.stream.subscribe('pricing:change', updateStripeFragments);
