+++
fragment = "config"

[[config]]
  type = "js"
  block = false
  consent = false
  html = """
<script>
document.addEventListener('click', function(e) {
  if (e.target && e.target.closest && e.target.closest('[data-demo-consent-reset]')) {
    if (window.syna && window.syna.consent) {
      window.syna.consent.reset();
    }
  }
});
</script>
"""
+++
