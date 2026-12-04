---
type: diagram
title: Paying for an order
description: Who calls whom when the customer presses Pay, and what happens if the card is declined
orientation: portrait
theme: studio
---

```sequence numbers
actor Customer
database Orders
Customer → Shop: Pay €84
Shop → Orders: insert order · 12 ms
Orders --> Shop: #4711
alt card accepted
  Shop → Payments: charge €84
  Payments --> Shop: ok · 380 ms
  Shop ->> Warehouse: pick #4711
else declined
  Payments --> Shop: declined
end
Shop --> Customer: receipt
```
