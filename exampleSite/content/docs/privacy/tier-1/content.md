+++
fragment = "content"
weight = 100

title = "Tier 1 Privacy Notice Demo"

[sidebar]
  sticky = true
+++

This page enables an enforced **Tier 1 informational notice** solely on this page using per-page `[privacy.notice]` front matter. Other pages without global optional services remain at Tier 0 with no upfront banner.

Notice that Tier 1 displays a single acknowledgement button (**Got it**) rather than Accept/Reject controls. Acknowledging Tier 1 does **not** suppress Tier 2 banners on pages that run optional analytics or external `[[config]]` resources.

<p>
  <button type="button" class="btn btn-primary mr-2 mb-2" data-demo-consent-reset>Reset &amp; Replay Tier 1 Banner</button>
  <a href="#consent-settings" class="btn btn-outline-dark mb-2">Open Privacy Preferences</a>
</p>

## Configuration Used

```toml
[privacy.notice]
  enabled = true
  title = "Tier 1 Privacy Notice"
  message = "This page demonstrates an enforced Tier 1 informational notice using per-page front matter."
  accept_text = "Got it"
```

## More Privacy Demos

- [Consent Examples (Tier 0 facades & floating button)]({{< ref "../examples" >}})
- [Tier 2 Consent Banner Demo]({{< ref "../tier-2" >}})
- [Back to Privacy & GDPR docs]({{< ref ".." >}})
