+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The Stripe fragment embeds Stripe's client-only checkout web components (`<stripe-buy-button>` or `<stripe-pricing-table>`) without requiring a backend server.

Both components are configured and branded in your Stripe Dashboard (colors, corner radius, fonts, CTA text, and Buy Button **Button** vs. **Card** layout). Stripe renders each component inside a Shadow DOM so theme CSS only controls outer layout and alignment.

> **Tip:** If you only need plain Stripe Payment Links (`https://buy.stripe.com/...`), set `button_url` directly on your [Pricing fragment]({{< ref "../pricing" >}}) plans instead of adding a Stripe fragment.

### Modes

Set `publishable_key` together with **either** `buy_button_id` **or** `pricing_table_id` (not both):

1. **Buy Button (`buy_button_id`)**: Renders a `<stripe-buy-button>` component and subscribes to `pricing:change` events from the [Pricing fragment]({{< ref "../pricing" >}}) or [event URLs]({{< ref "../../docs/events" >}}#event-urls).
2. **Pricing Table (`pricing_table_id`)**: Renders a full-width `<stripe-pricing-table>` subscription/tier grid managed directly in your Stripe Dashboard.

### Customers & Billing Portal

Because this fragment is completely client-side and requires no backend server, customer handling follows Stripe's client-only security model:

- **Customer creation**: Subscriptions create a Stripe Customer automatically. One-time Buy Buttons and Payment Links typically default to guest checkout unless configured in your Stripe Dashboard to create a Customer.
- **Correlating existing customers**: Safely binding a checkout to an *existing* Stripe Customer (`cus_...`) requires a trusted backend holding your Stripe secret key (for example, to mint a short-lived `CustomerSession`). Pure static sites cannot do this client-side; use `client_reference_id` if you need to tag a checkout with a page, campaign, or external reference for webhook reconciliation.
- **Self-service billing management**: To let returning customers view invoices, update cards, or manage subscriptions without a backend, enable Stripe's hosted Customer Portal login link (`https://billing.stripe.com/p/login/...`) in your Stripe Dashboard and link to it from any navbar item, button, or [Pricing fragment]({{< ref "../pricing" >}}) `button_url`.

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

Optional reference string (up to 200 characters) passed to Stripe Checkout as `client-reference-id`.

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

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
