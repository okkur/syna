let pendingPlanTimer = null;

window.syna.stream.subscribe('plan:select', function(payload) {
  const plan = payload && payload.plan;
  if (!plan) {
    return;
  }
  const matches = Array.from(document.querySelectorAll('[data-pricing-plan]')).filter(
    (el) => el.getAttribute('data-pricing-plan') === plan,
  );
  if (!matches.length) {
    return;
  }
  const pricingPlanEl = matches[0];
  const scope = pricingPlanEl.closest('.fragment') || document;
  scope.querySelectorAll('.pricing-plan').forEach((el) => el.classList.remove('selected'));
  pricingPlanEl.classList.add('selected');

  const actionEl = pricingPlanEl.querySelector('[data-primary-action]');
  if (!actionEl) {
    return;
  }
  const action = actionEl.getAttribute('data-primary-action');
  if (pendingPlanTimer !== null) {
    clearTimeout(pendingPlanTimer);
  }
  pendingPlanTimer = setTimeout(() => {
    pendingPlanTimer = null;
    if (action && typeof actionEl[action] === 'function') {
      actionEl[action]();
    }
  }, 100);
});
