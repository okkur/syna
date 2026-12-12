import { bindCopyButtons, initBolt12Panel } from './helpers/bitcoin-lightning-core';

document.querySelectorAll('[data-bitcoin-lightning]').forEach((rootEl) => {
  initBolt12Panel(rootEl);
  bindCopyButtons(rootEl);

  const fragName = rootEl.dataset.fragmentName || rootEl.id;
  if (window.syna && window.syna.api) {
    window.syna.api.register('bitcoin-lightning', `bitcoin-lightning-${fragName}`, {
      id: fragName,
      mode: 'bolt12',
      offer: rootEl.dataset.offer || '',
    });
  }
});
