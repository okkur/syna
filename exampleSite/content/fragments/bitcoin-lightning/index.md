+++
fragment = "content"
weight = 100

title = "Bitcoin Lightning"
background = "light"
+++

Accept client-side Bitcoin Lightning payments using dynamic Lightning Address or LNURL-pay invoices and static BOLT12 offers.

<!--more-->

The `bitcoin-lightning` fragment renders a self-contained payment card with an inline SVG QR code, copyable payment string, `lightning:` wallet URI, optional WebLN one-click payment, LUD-21 verification polling, and `pricing:change` event support (pairing cleanly with [`pricing`]({{< ref "./pricing" >}}))—with zero backend secrets required. When configured for static BOLT12 offers only, it ships a minimal zero-network JavaScript bundle.

- [Dynamic LNURL-pay / Lightning Address with BOLT12 fallback](#bitcoin-lightning)
- [Static BOLT12 offer](#bitcoin-lightning-bolt12)
