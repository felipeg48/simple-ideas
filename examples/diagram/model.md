---
type: diagram
title: The order model
description: What an order is made of, and who it talks to
theme: studio
---

```class
«entity» Order: +id: UUID, +status: Status, -placedAt: Instant, +total(): Money, #recalc()
LineItem: +sku: String, +qty: int
Coupon: +code: String, +percent: int
interface Payment: +charge(amount: Money): Receipt
CardPayment: -last4: String, +charge(amount: Money): Receipt
enum Status: PLACED, PAID, SHIPPED
Order owns 1..* LineItem
Order has 0..1 Coupon
Order uses Payment
CardPayment implements Payment
package Shop: Order, LineItem, Coupon
```
