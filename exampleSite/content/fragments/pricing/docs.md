+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

This fragment renders a row of pricing or subscription tier cards from a fragment directory (`index.md` with `fragment = "pricing"` plus one Markdown subitem file per plan).

For direct **1-click** checkout (one-time or recurring subscriptions), set `button_url` on each plan to a hosted checkout URL such as a Stripe Payment Link (`https://buy.stripe.com/...`) with zero fragment JavaScript required. Omit `button_url` only when you want plan clicks to publish `pricing:change` events to an on-page payment widget such as the [Bitcoin Lightning fragment]({{< ref "../bitcoin-lightning" >}}) or [Stripe fragment]({{< ref "../stripe" >}}) (Buy Button mode).

### Events

This fragment loads `syna-pricing.js` conditionally when at least one plan omits `button_url` (and `button_url_ref`), when `params.unsafeEvents = true`, or when `events = true` is set on `index.md`.

#### Subscribers

##### plan:select

Selects a plan column programmatically and triggers its primary action after `100ms`.

- `plan` (*type: string*): Content path of the target subitem matching `data-pricing-plan` (for example `fragments/pricing/pricing/plan-2.md`).

#### Publishers

##### pricing:change

Published when a visitor clicks a plan button that omits `button_url` (and `button_url_ref`). The JSON payload includes `title`, `price`, `currency`, `product` (the plan `title`), `description` (the plan `subtitle`), and any configured `buy_button_id` and `client_reference_id`. Consumed by the [Stripe fragment]({{< ref "../stripe" >}}#events) (Buy Button mode) and [Bitcoin Lightning fragment]({{< ref "../bitcoin-lightning" >}}#events).

### Variables

The controller `index.md` supports standard section header fields (`title`, `subtitle`, `title_align`), optional introductory Markdown body content rendered above the plan cards, `events`, and [Global variables]({{< ref "../../docs/global-variables" >}}). All remaining variables below are configured on plan subitem files.

#### events
*type: boolean*  
*default: false*

Configured on `index.md`. Set to `true` to load `syna-pricing.js` (`plan:select` subscriber) even when every plan configures a `button_url`.

#### title
*type: string*

Plan heading displayed in the card header (also sent as `title` and `product` in `pricing:change`).

#### subtitle
*type: string*

Optional Markdown-enabled subtitle displayed beneath the plan title in the card header (also sent as `description` in `pricing:change`).

#### price
*type: string*

Plan price displayed in the card header (unless overridden by `price_text`) and sent as `price` in `pricing:change`.

#### price_text
*type: string*

Optional display label overriding `price` in the card header (useful when `price` holds a raw numeric value for `pricing:change`, such as satoshis for `bitcoin-lightning`).

#### currency
*type: string*

Optional currency code (for example `"USD"`, `"SAT"`, or `"BTC"`) included in the `pricing:change` event payload.

#### highlight
*type: boolean*  
*default: false*

If set to `true`, the column receives elevated `z-index` and expanded highlight styling.

#### header_bg
*type: string*  
*default: "primary"*

Background color token for the plan card header (`white`, `light`, `secondary`, `dark`, `primary`, or semantic Bootstrap colors).

#### header_text_color
*type: string*

Optional text color token for the card header; defaults to an accessible contrast color derived automatically from `header_bg`.

#### bg
*type: string*  
*default: "light"*

Background color token for the plan card body (text contrast and button variant adapt automatically).

#### button_text
*type: string*

Label of the button on the plan card (falls back to an accessible `aria-label` using the plan `title` if empty).

#### button_url
*type: string*

Target URL of the plan button (for example, a direct Stripe Payment Link `https://buy.stripe.com/...` for one-time or subscription checkout, a Stripe Customer Portal link, or a page anchor).

##### Usage with events

- Omitting `button_url` (and `button_url_ref`) renders a `<button type="button">` that publishes `pricing:change` on the current page with `title`, `price`, `currency`, `product`, `description`, and any configured `buy_button_id` and `client_reference_id`.
- Setting `button_url` to an [event URL]({{< ref "../../docs/events" >}}#event-urls) navigates to another page and triggers the event on load. Use Base64 `?e=...` event URLs by default; unencoded `?event=pricing:change&...` query strings only execute when `params.unsafeEvents = true` is enabled in your site configuration.

#### button_url_ref
*type: string*

Hugo `relref` target page resolved at build time as an alternative to `button_url` (falls back to `url_ref`).

#### button_target
*type: string*

Optional HTML link `target` attribute for `button_url` (falls back to `target`). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

#### buy_button_id
*type: string*

Optional Stripe Buy Button ID (`buy_btn_...`). When `button_url` is omitted, this value is included in the `pricing:change` event payload so an on-page [Stripe fragment]({{< ref "../stripe" >}}) switches to that plan's Buy Button. (If Stripe is your only payment method, setting `button_url` directly to a Stripe Payment Link avoids a two-click checkout flow.)

#### client_reference_id
*type: string*

Optional static plan or campaign reference string included in the `pricing:change` event payload when `button_url` is omitted.

#### features
*type: array of objects*

Feature items displayed in the plan card body, listing what is available in the plan.

##### features.text
*type: string*

Markdown-enabled feature label.

##### features.icon
*type: string*

Optional Font Awesome icon class rendered next to the feature text.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
