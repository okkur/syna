+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The Stripe fragment embeds Stripe's client-only checkout web components (`<stripe-buy-button>` or `<stripe-pricing-table>`) without requiring a backend server. Both **one-time payments and recurring subscriptions** are supported out of the box—billing intervals, free trials, promo codes, and tax settings are configured on the Product and Price in your Stripe Dashboard rather than in Syna front matter.

Both components are configured and branded in your Stripe Dashboard (colors, corner radius, fonts, CTA text, and Buy Button **Button** vs. **Card** layout). Stripe renders each component inside a Shadow DOM so theme CSS only controls outer layout and alignment.

### Choosing an Approach

Syna supports three client-only Stripe integration patterns for both one-time and recurring subscription payments:

1. **[Pricing fragment]({{< ref "../pricing" >}}) + `button_url` (`https://buy.stripe.com/...` Payment Links)**: Best when you want Syna-styled tier cards with direct **1-click** redirect to hosted Stripe Checkout and zero Stripe JavaScript on the page.
2. **`stripe` fragment — Pricing Table (`pricing_table_id`)**: Best when you want your Stripe Dashboard to manage multi-tier grids, Monthly/Yearly interval toggles, trial badges, and localized pricing automatically.
3. **`stripe` fragment — Buy Button (`buy_button_id`)**: Best for a standalone single-product, subscription, or donation CTA (in Stripe's **Button** or **Card** layout), or as an on-page payment option driven by `pricing:change` alongside other payment methods such as the [Bitcoin Lightning fragment]({{< ref "../bitcoin-lightning" >}}). *(Because `<stripe-buy-button>` redirects to hosted Stripe Checkout on click, pairing `pricing` with `stripe` for Stripe-only plans adds an extra click compared to setting `button_url` directly to a Payment Link.)*

### Modes

Set `publishable_key` together with **either** `buy_button_id` **or** `pricing_table_id` (not both):

1. **Buy Button (`buy_button_id`)**: Renders a `<stripe-buy-button>` component (supporting one-time or recurring Prices) and subscribes to `pricing:change` events from the [Pricing fragment]({{< ref "../pricing" >}}) or [event URLs]({{< ref "../../docs/events" >}}#event-urls).
2. **Pricing Table (`pricing_table_id`)**: Renders a full-width `<stripe-pricing-table>` tier grid (supporting recurring subscription tiers and/or one-time Prices) managed directly in your Stripe Dashboard.

### Subscriptions, Customers & Billing Portal

Because this fragment is completely client-side and requires no backend server, subscription and customer handling follows Stripe's client-only security model:

- **Subscriptions & customer creation**: Any recurring Price attached to a Payment Link, Buy Button, or Pricing Table creates a Stripe `Customer` (`cus_...`) and `Subscription` (`sub_...`) automatically at checkout. One-time Buy Buttons and Payment Links typically default to guest checkout unless configured in your Stripe Dashboard to create a Customer.
- **Correlating existing customers**: Safely binding a checkout to an *existing* Stripe Customer (`cus_...`) requires a trusted backend holding your Stripe secret key (for example, to mint a short-lived `CustomerSession`). Pure static sites cannot do this client-side.
- **Correlating subscriptions with external app accounts**: If your static Syna site fronts a separate backend application, configure a post-checkout redirect URL in Stripe (`https://app.example.com/welcome?session_id={CHECKOUT_SESSION_ID}`) and/or pass a `client_reference_id` (on the fragment, via `pricing:change` / event URLs, or as a `?client_reference_id=...` Payment Link query parameter), then handle Stripe webhooks (`checkout.session.completed`, `customer.subscription.updated`, `customer.subscription.deleted`) on your backend to store `cus_...` and `sub_...` in your database and track active subscription status via the Stripe API.
- **Self-service billing management**: To let returning customers view invoices, update cards, or cancel/switch subscriptions without a backend, enable Stripe's hosted Customer Portal login link (`https://billing.stripe.com/p/login/...`) in your Stripe Dashboard and link to it from any navbar item, button, or [Pricing fragment]({{< ref "../pricing" >}}) `button_url`.

> **Note:** Stripe's client-only components, defaults, and Dashboard settings evolve over time. Always check the current [Stripe documentation](https://docs.stripe.com/) before relying on specific customer creation or portal behaviors.

### Events

In Buy Button mode, this fragment subscribes to the [Events]({{< ref "../../docs/events" >}}) API by default.

#### Subscribers

##### pricing:change

This event is published by the [Pricing fragment]({{< ref "../pricing" >}}#events) or via [event URLs]({{< ref "../../docs/events" >}}#event-urls). When received, the fragment updates its summary and re-mounts `<stripe-buy-button>` with the updated attributes.

###### buy_button_id
*type: string*

Overrides the configured `buy_button_id` (`buy_btn_...`) and re-mounts `<stripe-buy-button>`.

###### product
*type: string*

Overrides the displayed product name above the Buy Button. Falls back to `title` if `product` is omitted.

###### price
*type: string*

Overrides the displayed price label above the Buy Button.

###### client_reference_id
*type: string*

Passes a custom reference string (such as a user or plan ID) to the Checkout Session.

###### fragment
*type: string*

Optional fragment filename/ID when multiple Buy Button fragments appear on the same page; only the matching fragment updates.

### Variables

#### publishable_key
*type: string, required*

Your Stripe publishable API key (`pk_live_...` or `pk_test_...`).

#### buy_button_id
*type: string*

The Buy Button ID (`buy_btn_...`) from your Stripe Dashboard. Mutually exclusive with `pricing_table_id`.

#### pricing_table_id
*type: string*

The Pricing Table ID (`prctbl_...`) from your Stripe Dashboard. Mutually exclusive with `buy_button_id`.

#### client_reference_id
*type: string*

Optional static reference string (up to 200 characters, such as a plan, page, or campaign tag) passed to Stripe Checkout as `client-reference-id`. Per-visitor references can be supplied dynamically at runtime via `pricing:change` or [event URLs]({{< ref "../../docs/events" >}}#event-urls) in Buy Button mode.

#### product
*type: string*

Optional product heading displayed above `<stripe-buy-button>` (Buy Button mode only).

#### price
*type: string*

Optional price label displayed above `<stripe-buy-button>` (Buy Button mode only).

#### consent
*type: boolean, string, or table*  
*default: auto-gated (`external` / `stripe`)*

Stripe scripts and web components are auto-gated behind an inline two-click consent facade by default while `.syna-stripe-summary` (product and price) stays visible immediately. Set `consent = false` to load Stripe without a facade, or pass a `[consent]` table (`enabled`, `category`, `service`, `provider`, `label`). See [Privacy & GDPR]({{< ref "../../docs/privacy" >}}).

#### allow_url_events
*type: boolean*  
*default: true*

Set to `false` to ignore URL-originated `pricing:change` events (`?e=` / `?event=`) on this Buy Button fragment while continuing to accept in-page `window.syna.stream.publish()` events.

#### allowed_buy_button_ids
*type: array of strings*

Optional allowlist of Stripe Buy Button IDs accepted from `pricing:change` events (your configured `buy_button_id` is always included automatically). Incoming `buy_button_id` values outside this list are ignored.

#### allow_client_reference_override
*type: boolean*  
*default: false*

When a static `client_reference_id` is configured on the fragment, URL-originated `pricing:change` events cannot override it unless `allow_client_reference_override = true` is explicitly set.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
