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

function updateStripeFragments(args = {}) {
  if (!args || typeof args !== 'object') {
    return;
  }

  const targetFragment = String(args.fragment || args.target || '').trim();
  const hasProduct = hasOwn(args, 'product') || hasOwn(args, 'title');
  const nextProduct = hasOwn(args, 'product') ? args.product : args.title;
  const hasPrice = hasOwn(args, 'price');
  const hasBuyButtonId = hasOwn(args, 'buy_button_id') || hasOwn(args, 'buyButtonId');
  const incomingBuyButtonId = hasOwn(args, 'buy_button_id')
    ? args.buy_button_id
    : args.buyButtonId;
  const hasCustomerEmail =
    hasOwn(args, 'customer_email') ||
    hasOwn(args, 'customerEmail') ||
    hasOwn(args, 'email');
  const incomingCustomerEmail = hasOwn(args, 'customer_email')
    ? args.customer_email
    : hasOwn(args, 'customerEmail')
      ? args.customerEmail
      : args.email;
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

    const publishableKey = container.dataset.publishableKey || '';
    const nextBuyButtonId = hasBuyButtonId
      ? String(incomingBuyButtonId || '')
      : container.dataset.buyButtonId || '';
    const nextCustomerEmail = hasCustomerEmail
      ? String(incomingCustomerEmail || '')
      : container.dataset.customerEmail || '';
    const nextClientRef = hasClientRef
      ? String(incomingClientRef || '')
      : container.dataset.clientReferenceId || '';

    container.dataset.buyButtonId = nextBuyButtonId;
    if (nextCustomerEmail) {
      container.dataset.customerEmail = nextCustomerEmail;
    } else {
      delete container.dataset.customerEmail;
    }
    if (nextClientRef) {
      container.dataset.clientReferenceId = nextClientRef;
    } else {
      delete container.dataset.clientReferenceId;
    }

    const mount = container.querySelector('[data-stripe-mount]');
    if (mount && hasBuyButtonId && !nextBuyButtonId) {
      mount.textContent = '';
    } else if (mount && nextBuyButtonId && publishableKey) {
      const current = mount.querySelector('stripe-buy-button');
      const changed =
        !current ||
        (current.getAttribute('buy-button-id') || '') !== nextBuyButtonId ||
        (current.getAttribute('publishable-key') || '') !== publishableKey ||
        (current.getAttribute('customer-email') || '') !== nextCustomerEmail ||
        (current.getAttribute('client-reference-id') || '') !== nextClientRef;

      if (changed) {
        // Stripe web components only initialize in connectedCallback, so re-mount on attribute changes.
        mount.textContent = '';
        const el = document.createElement('stripe-buy-button');
        el.setAttribute('buy-button-id', nextBuyButtonId);
        el.setAttribute('publishable-key', publishableKey);
        if (nextCustomerEmail) {
          el.setAttribute('customer-email', nextCustomerEmail);
        }
        if (nextClientRef) {
          el.setAttribute('client-reference-id', nextClientRef);
        }
        mount.appendChild(el);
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

window.syna.stream.subscribe('pricing:change', updateStripeFragments);
