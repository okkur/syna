+++
fragment = "content"
weight = 300

title = "Documentation"

[sidebar]
  sticky = true
+++

The `bitcoin-lightning` fragment provides purely client-side Bitcoin Lightning payments with no backend secrets or third-party QR APIs required.

### Modes

1. **Dynamic mode (`address` or `lnurl`)**: Resolves a Lightning Address (`user@domain`) or LNURL-pay (`lnurl1...`, `lnurlp://`, or `https://`) endpoint in the browser, lets visitors choose preset or custom satoshi amounts, fetches a fresh BOLT11 invoice on submit, renders an inline SVG QR code, exposes a `lightning:` wallet link, and optionally supports WebLN (`window.webln`) and LUD-21 `verify` polling.
2. **Static mode (`offer`)**: Renders a zero-network BOLT12 Offer (`lno1...`) QR code, copy button, and `lightning:` link. Pages that only configure BOLT12 (`offer` without `address` or `lnurl`) load only the minimal `syna-bitcoin-lightning-bolt12.js` bundle.
3. **Combined mode**: When both `address`/`lnurl` and `offer` are configured, the card renders an accessible tab switcher between **Lightning Invoice** and **BOLT12 Offer**.

> **CORS requirement:** Dynamic LNURL-pay requests run directly from the visitor's browser. Your Lightning Address / LNURL-pay provider must return `Access-Control-Allow-Origin` headers allowing your site's origin.

### Events

In dynamic mode, this fragment uses Syna's [Events]({{< ref "../../docs/events" >}}) API by default.

#### Subscribers

##### pricing:change

Published by the [Pricing fragment]({{< ref "../pricing" >}}#events) or via [event URLs]({{< ref "../../docs/events" >}}#event-urls).

- `product`: Overrides the displayed product title.
- `price` & `currency`: Supports `SAT` / `SATS` (default) and `BTC` (automatically converted to satoshis). If a fiat currency (such as `USD` or `EUR`) is received, the fragment displays a notice asking the visitor to enter a satoshi amount rather than silently converting rates.

### Variables

#### address
*type: string*

Public Lightning Address (e.g. `tips@example.com`).

#### lnurl
*type: string*

Bech32-encoded LNURL-pay string (`lnurl1...`), `lnurlp://` URI, or direct `https://` LNURL-pay endpoint URL.

#### offer
*type: string*

Static BOLT12 Offer string (`lno1...`).

#### product
*type: string*

Optional product or campaign label displayed at the top of the card.

#### allow_comment
*type: boolean*

When `true`, displays an optional payer note input (forwarded as `comment` when the LNURL-pay provider advertises `commentAllowed > 0`).

#### prices
*type: array of objects*

Optional preset amount buttons (`text`, `amount`, and `currency` defaulting to `"SAT"`, or `"BTC"`). If a single entry is configured without `user_input`, the amount selector row is hidden.

#### user_input
*type: object*

Enables a custom satoshi input (`default`, `min`, `max`). Cannot be combined with a single `[[prices]]` entry.

#### message
*type: object*

Optional `success` and `error` Markdown strings overriding the default alert messages.

#### allow_url_events
*type: boolean*  
*default: true (false for fixed single-preset fragments without `user_input`)*

Controls whether URL-originated `pricing:change` events (`?e=` / `?event=`) may update this fragment. Fixed single-preset fragments (exactly one `[[prices]]` entry and no `[user_input]`) ignore URL-originated overrides by default unless `allow_url_events = true` is set. When `[user_input]` `min`/`max` bounds are configured, dynamic `pricing:change` overrides are validated against those bounds.

[Global variables]({{< ref "../../docs/global-variables" >}}) are documented as well and have been omitted from this page.
