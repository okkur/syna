+++
fragment = "content"
weight = 100

title = "Stripe"
background = "light"
+++

Embed client-only Stripe Buy Buttons and Pricing Tables for one-time payments or subscriptions with no backend required.

<!--more-->

The `stripe` fragment embeds Stripe Dashboard-managed `<stripe-buy-button>` or `<stripe-pricing-table>` web components behind Syna's adaptive GDPR consent gating. Buy Button mode also subscribes to `pricing:change` events from the [`pricing`]({{< ref "./pricing" >}}) fragment or event URLs.

- [Stripe Buy Button](#stripe)
- [Stripe Pricing Table](#stripe-pricing-table)
