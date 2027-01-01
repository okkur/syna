+++
fragment = "content"
weight = 100

title = "Tier 2 Consent Banner Demo"

[sidebar]
  sticky = true
+++

This page runs a page-local `[[config]]` script classified under `analytics` (`Demo Analytics`). Because an optional non-facade script executes on this page, Syna automatically promotes **this page** to **Tier 2** and shows equal-prominence **Reject all**, **Customize**, and **Accept all** controls.

Meanwhile, clean pages elsewhere on the site stay at **Tier 0** (no upfront banner) while still listing `Demo Analytics` inside the site-wide Privacy Preferences dialog so visitors can review or revoke it from anywhere.

<div id="demo-tier2-status" class="bg-light border rounded p-3 mb-3 text-dark" role="status">Demo Analytics script is currently blocked (awaiting consent).</div>

<p>
  <button type="button" class="btn btn-primary mr-2 mb-2" data-demo-consent-reset>Reset &amp; Replay Tier 2 Banner</button>
  <a href="#consent-settings" class="btn btn-outline-dark mb-2">Open Privacy Preferences</a>
</p>

## Configuration Used

```toml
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
  html = '<script>/* ... */</script>'
```

## More Privacy Demos

- [Consent Examples (Tier 0 facades & floating button)]({{< ref "../examples" >}})
- [Tier 1 Privacy Notice Demo]({{< ref "../tier-1" >}})
- [Back to Privacy & GDPR docs]({{< ref ".." >}})
