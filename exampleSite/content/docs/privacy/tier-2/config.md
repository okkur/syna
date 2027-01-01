+++
fragment = "config"

[[config]]
  type = "js"
  block = false
  [config.consent]
    enabled = true
    category = "analytics"
    service = "demo-analytics"
    provider = "Syna Demo"
    label = "Demo Analytics"
  html = """
<script>
(function() {
  var status = document.getElementById('demo-tier2-status');
  if (status) {
    status.textContent = 'Demo Analytics script activated (consent granted).';
  }
})();
</script>
"""

[[config]]
  type = "js"
  block = false
  consent = false
  html = """
<script>
(function() {
  document.addEventListener('click', function(e) {
    if (e.target && e.target.closest && e.target.closest('[data-demo-consent-reset]')) {
      if (window.syna && window.syna.consent) {
        window.syna.consent.reset();
      }
    }
  });
  window.addEventListener('syna:consent:change', function(e) {
    var status = document.getElementById('demo-tier2-status');
    if (!status || !window.syna || !window.syna.consent) return;
    if (window.syna.consent.has('demo-analytics')) {
      status.textContent = 'Demo Analytics script activated (consent granted).';
    } else if (e.detail && e.detail.source === 'reset') {
      status.textContent = 'Demo Analytics script is currently blocked (awaiting consent).';
    } else {
      status.textContent = 'Demo Analytics consent withdrawn (reload page to stop already-executed scripts).';
    }
  });
})();
</script>
"""
+++
