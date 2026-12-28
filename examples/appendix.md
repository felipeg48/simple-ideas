---
title: The Thursday Promise, appendix
background: linear-gradient(160deg, #f6f5f1 0%, #e9eefb 100%)
---

# Appendix: the numbers

Where the time goes, and what each change bought.

Notes: (0.5 min)
Three slides of evidence: where an order spends its time, what each change bought, and the route at both ends of the morning.

Points: Appendix
- Optional: skip in a short slot, keep for the questions

---

## Where an order spends its time

```mermaid
flowchart LR
  shop[Shop] --> pay[Payments]
  pay -- declined --> retry{{Retry in 30 s}}
  retry --> pay
  pay --> wh[Warehouse]
  wh --> courier[Courier]
  courier --> door[Doorstep]
```

Notes: (1 min)
The only loop in the journey is the payment retry. Everything else moves forward or waits.

---

## Hand-off times, median

| Hand-off | Before | After |
|---|---:|---:|
| Paid to picked | 9 h 40 min | 3 h 05 min |
| Picked to packed | 35 min | 22 min |
| Packed to on a van | 14 h | 13 h 30 min |
| Declined payments recovered | 0% | 61% |

Notes: (1 min)
The big win is paid to picked: the lent picker. Packed to van barely moves because routes leave at fixed times.

---

## Where the waiting went

```chart column stacked id=wait unit=" h"
| Hand-off        | Before | After |
|-----------------|--------|-------|
| Paid to picked  | 9.7    | 3.1   |
| Picked to van   | 14.6   | 13.9  |
```

```chart bar3d id=wait unit=" h"
| Hand-off        | Before | After |
|-----------------|--------|-------|
| Paid to picked  | 9.7    | 3.1   |
| Picked to van   | 14.6   | 13.9  |
```

Notes: (1 min)
Stacked up, an order used to wait about twenty-four hours between payment and the van. [CLICK] Seen as solid bars, before at the back and after in front, the picture is clear: paid to picked fell from nearly ten hours to three, while picked to van stayed near fourteen, because the vans leave at fixed times.

---

## From basket to Thursday

```chart funnel3d title="Orders in one week"
| Step              | Orders |
|-------------------|--------|
| Baskets           | 2,400  |
| Checkouts         | 1,300  |
| Paid              | 1,180  |
| Delivered Thursday| 1,130  |
```

Notes: (1 min)
Of two thousand four hundred baskets in a week, thirteen hundred reach checkout and eleven hundred and eighty are paid. Eleven hundred and thirty arrive by Thursday: almost every paid order keeps its promise.

---

## Three changes that ==held==

<!-- cards: 3 · steps · enter=pop · focus · style=floating -->

### Retry once, after 30 s · Payments · teal

A declined card waits half a minute and tries again, once.

### Pick by evening wave · Warehouse

Orders paid before 18:00 are picked the same night.

### One dusk departure · Courier · hi · enter=slide-right

Vans leave at 21:40 with every parcel picked that day.

Notes:
Three changes, one per team, and each one is still in place a year later. [CLICK]
Payments retry a declined card once after half a minute. [CLICK]
Warehouse picks orders paid before six that evening. [CLICK]
The single dusk departure moved Thursday from a hope to a promise.

---

## The way back

```stage
dir: RL
Customer -->|parcel back| Courier
Courier -->|still sealed| Warehouse[Back on the shelf]
Courier -->|damaged| Refund[Refund in a day]
```

Notes: (0.5 min)
Returns run the route backwards. The courier collects the parcel, and one look decides where it goes: a sealed parcel goes back on the shelf, a damaged one turns into a refund the next day.

---

## Two views of route 7

<!-- layout: two-col -->

<!-- image: ratio=4:3 fit=cover position=left-bottom -->
![Route 7 at dusk, left](assets/dusk.jpg "Depot side")

<!-- column -->

<!-- image: ratio=4:3 fit=cover position=right-bottom -->
![Route 7 at dusk, right](assets/dusk.jpg "Residential side")

Notes: (0.5 min)
Same morning, two ends of the route.
