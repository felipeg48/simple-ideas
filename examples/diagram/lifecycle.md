---
type: diagram
title: An order's life
description: Every state an order can be in, from the click on Pay to a refund
theme: studio
---

```state
[*] → Placed
Placed: entry / reserve stock
Placed → Paid on authorised
Placed → Cancelled on timeout
Paid → Shipping on picked
state Shipping: Packed → Labelled → Handed over
Shipping → Delivered? on scanned
Delivered? → [*]: yes
Delivered? → Returned: no
Returned → Refunded on received
Cancelled → [*]
Refunded → [*]
event authorised
event picked
event Labelled
event Handed over
event scanned
event yes
```
