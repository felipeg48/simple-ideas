---
type: diagram
title: A return, from the parcel to the refund
description: Who handles a returned parcel, and where it can stop
theme: studio
---

```flowchart direction=down title="Returns"
## Customer
Start → Label printed · doc
Label printed → Parcel sent
## Warehouse
Parcel sent → Damaged?
Damaged? → Inspect · manual: yes
Damaged? → Restock · db: no
Inspect --> Restock
## Finance
Restock ==> Refund
Refund → Receipt · io
Receipt → Done
group Back in stock: Restock, Refund
token Start → Label printed → Parcel sent → Damaged? → Restock → Refund → Receipt → Done
```
