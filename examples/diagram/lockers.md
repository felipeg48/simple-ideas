---
type: diagram
title: Parcel lockers
description: Who uses the lockers, and for what
theme: studio
---

```usecase
actor Customer
actor Courier
system Parcel lockers: Send a parcel, Pay, Track, Pick up, Drop off
Customer → Send a parcel, Track, Pick up
Courier → Track, Drop off
Send a parcel includes Pay
Track extends Send a parcel
```
