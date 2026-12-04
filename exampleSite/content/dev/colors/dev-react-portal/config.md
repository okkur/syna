+++
fragment = "config"

[[config]]
  type = "js"
  resource = "js/counter.jsx"

[[config]]
  type = "js"
  html = '''
  <script>
    document.addEventListener('DOMContentLoaded', function() {
      if (window.synaPortals && window.synaPortals.counter && window.synaPortals.counter.component) {
        var CounterComponent = window.synaPortals.counter.component;
        window.synaPortals.counter = ["white","light","secondary","dark","primary"].map(function(bg) {
          return { component: CounterComponent, container: "#counter-" + bg + " [data-portal]" };
        });
        if (typeof window.synaRenderPortals === 'function') {
          window.synaRenderPortals();
        }
      }
    });
  </script>
  '''
+++
