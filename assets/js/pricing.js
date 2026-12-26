window.syna.stream.subscribe('plan:select', function(payload) {
  const plan = payload && payload.plan;
  if (!plan) {
    return;
  }
  const allPlans = document.querySelectorAll('.pricing-plan');
  allPlans.forEach((el) => el.classList.remove('selected'));

  const matches = Array.from(document.querySelectorAll('[data-pricing-plan]')).filter(
    (el) => el.getAttribute('data-pricing-plan') === plan,
  );
  if (!matches.length) {
    return;
  }
  const pricingPlanEl = matches[0];
  pricingPlanEl.classList.add('selected');

  const actionEl = pricingPlanEl.querySelector('[data-primary-action]');
  if (!actionEl) {
    return;
  }
  const action = actionEl.getAttribute('data-primary-action');
  setTimeout(() => {
    if (action && typeof actionEl[action] === 'function') {
      actionEl[action]();
    }
  }, 100);
});
