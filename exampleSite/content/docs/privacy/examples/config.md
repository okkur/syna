+++
fragment = "config"

[[config]]
  type = "js"
  block = false
  consent = false
  html = """
<script>
(function() {
  function renderState() {
    var out = document.getElementById('demo-consent-state');
    if (!out || !window.syna || !window.syna.consent) return;
    var state = window.syna.consent.get();
    out.textContent = state
      ? JSON.stringify(state, null, 2)
      : 'No saved preferences yet (floating button hidden).';
  }
  document.addEventListener('click', function(e) {
    if (e.target && e.target.closest && e.target.closest('[data-demo-consent-reset]')) {
      if (window.syna && window.syna.consent) {
        window.syna.consent.reset();
        renderState();
      }
    }
  });
  window.addEventListener('syna:consent:change', renderState);
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', renderState);
  } else {
    renderState();
  }
})();
</script>
"""
+++
