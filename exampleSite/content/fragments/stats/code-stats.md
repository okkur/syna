+++
fragment = "content"
weight = 121
+++

<details><summary>Code</summary>

```toml
+++
fragment = "stats"
weight = 120
background = "light"

title = "Platform KPIs"
subtitle = "Last 30 days overview"

columns = 4
style = "card"
align = "left"

[[metrics]]
  value = "99.98"
  suffix = "%"
  label = "Uptime"
  trend = "+0.04%"
  trend_direction = "up"
  icon = "fas fa-heartbeat"
  description = "Across all edge regions"

[[metrics]]
  value = "42"
  suffix = "ms"
  label = "Median Latency"
  trend = "-12ms"
  trend_direction = "down"
  trend_sentiment = "positive"
  icon = "fas fa-tachometer-alt"
  description = "vs. previous 30 days"

[[metrics]]
  value = "14.2k"
  label = "Active Users"
  trend = "+18%"
  trend_direction = "up"
  icon = "fas fa-users"
  url = "#docs"
  description = "Monthly active accounts"

[[metrics]]
  value = "0"
  label = "Critical Incidents"
  trend = "No change"
  trend_direction = "neutral"
  icon = "fas fa-shield-alt"
  description = "Zero sev-1 outages"
+++
```
</details>
