+++
fragment = "content"
weight = 100

title = "Consent Examples"

[sidebar]
  sticky = true
+++

This page showcases Syna's adaptive privacy system in action across **Tier 0 inline facades**, the **site-wide Privacy Preferences dialog**, and the **floating Privacy Settings button**.

## Interactive Controls

Before you save any preference, the floating corner button stays hidden on Tier 0 pages. Open the Preferences dialog below or click **Always allow** on any inline facade below to save a choice — the floating **Privacy settings** button immediately appears across all pages.

<p>
  <a href="#consent-settings" class="btn btn-primary mr-2 mb-2">Open Privacy Preferences</a>
  <button type="button" class="btn btn-outline-dark mb-2" data-demo-consent-reset>Reset Consent</button>
</p>

<pre id="demo-consent-state" class="bg-light border rounded p-3 text-dark">No saved preferences yet (floating button hidden).</pre>

## Banner Mode Demos

- [Tier 1 Privacy Notice Demo]({{< ref "../tier-1" >}}) — Enforced informational notice using per-page `[privacy.notice]` front matter.
- [Tier 2 Consent Banner Demo]({{< ref "../tier-2" >}}) — Proactive Reject all / Customize / Accept all banner gating a page-local `analytics` script (`Demo Analytics`).
- [Back to Privacy & GDPR docs]({{< ref ".." >}})

## Live Tier 0 Inline Facades

The fragments below are gated behind inline two-click facades. They do **not** trigger an upfront Tier 2 page banner, while still appearing in the site-wide Preferences dialog across every page.
