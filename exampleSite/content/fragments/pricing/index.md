+++
fragment = "content"
weight = 100

title = "Pricing"
background = "light"
+++

Compare product plans or subscription tiers in responsive columns with highlighted options, feature lists, and checkout actions.

<!--more-->

Create one subitem `.md` file per tier inside a dedicated fragment directory. Link plan buttons directly to hosted checkout URLs (such as Stripe Payment Links) with zero JavaScript, or omit `button_url` to publish `pricing:change` events to on-page [`stripe`]({{< ref "./stripe" >}}) or [`bitcoin-lightning`]({{< ref "./bitcoin-lightning" >}}) fragments.
