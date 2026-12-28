+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

This fragment needs a fragment controller file and subitems. You need to create a directory for this fragment and put `index.md` with `fragment = "pricing"` and subitems next to that file.

### Events

Pricing fragment doesn't subscribe to any events by default and only publishes events in [special circumstances](#usage-with-events). Please checkout [usage with events](#usage-with-events) to learn more. The published event is listened to in the [Stripe fragment]({{< ref "../stripe" >}}) and will cause the Stripe fragment to change it's properties.

### Variables

`index.md` doesn't use any variables. Following variables are for subitems.

#### price
*type: string*

#### highlight
*type: boolean*  
*default: false*

If set to `true`, the column will have more `z-index`, width and stay a bit on top of other columns.

#### button_text
*type: string*

Title of the button on the column.

#### buy_button_id
*type: string*

Optional Stripe Buy Button ID (`buy_btn_...`). When `button_url` is omitted, this value is included in the `pricing:change` event payload so a [Stripe fragment]({{< ref "../stripe" >}}) can switch to that plan's Buy Button.

#### client_reference_id
*type: string*

Optional reference string included in the `pricing:change` event payload when `button_url` is omitted.

#### customer_email
*type: string*

Optional email address included in the `pricing:change` event payload when `button_url` is omitted.

#### button_url
*type: string*

URL of the button on the column (for example, a direct Stripe Payment Link `https://buy.stripe.com/...`).

#### button_url_ref
*type: string*

Hugo `relref` target page resolved at build time as an alternative to `button_url`.

#### button_target
*type: string*

Optional HTML link `target` attribute for `button_url` (for example `"_blank"` to open the link in a new tab/window). When set to `"_blank"`, `rel="noopener noreferrer"` is also added.

##### Usage with events

You can make use of the Events api through this variable.

- Not setting the `button_url` variable will publish a `pricing:change` event with `title`, `price`, `currency`, `product`, `description`, and any configured `buy_button_id`, `client_reference_id`, and `customer_email`.
- Setting it to an event url such as: `/fragments/stripe/?event=pricing:change&product=Starting plan&price=$9.99/mo&buy_button_id=buy_btn_1ExampleStarter` will redirect the page and publish a custom event.

#### features
*type: array of objects*

This array will be displayed on the pricing column, listing what is aviable in the current plan.

##### features.text
*type: string*

##### features.icon
*type: string*

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
