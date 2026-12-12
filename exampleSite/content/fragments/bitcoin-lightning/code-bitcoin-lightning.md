+++
fragment = "content"
weight = 111
+++

<details><summary>Code</summary>

```toml
+++
fragment = "bitcoin-lightning"
weight = 110
background = "secondary"

title = "Bitcoin Lightning Payment"
subtitle = "Dynamic LNURL-pay / Lightning Address with BOLT12 fallback"

product = "Syna Supporter"
address = "tips@example.com"
offer = "lno1qgsqvgnwgcg35z6ee2h3yczraddm72xrfua9uve2rlrm9deu7xyfzrcgqgn3qzsyvfkx26"
allow_comment = true

[[prices]]
  text = "1,000 sats"
  amount = 1000

[[prices]]
  text = "5,000 sats"
  amount = 5000

[user_input]
  default = 2100
  min = 100
  max = 1000000
+++

Pay via Lightning Address / LNURL-pay or switch to the static BOLT12 offer tab.
```

</details>
