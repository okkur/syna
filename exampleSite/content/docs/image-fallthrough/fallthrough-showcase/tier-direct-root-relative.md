+++
title = "Direct Root-Relative Path"
weight = 60

[asset]
  image = "/images/fallthrough-rootrel.svg"
  text = "Direct root-relative path /images/fallthrough-rootrel.svg bypassing fallthrough"
+++

A leading `/` bypasses fallthrough and resizing completely, serving `/images/fallthrough-rootrel.svg` directly with zero remote fetch or warning.
