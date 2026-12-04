---
type: demo
title: Northwind Shop, from sign-in to receipt
app: app
viewport: 1280x800
timeout: 10s
voice: kokoro:af_heart
pronounce: Northwind = north wind
transition: fade 0.4s
---

# Northwind Shop, from sign-in to receipt

## Pay for an order

What it does: a customer signs in, adds Express shipping and gift wrap, and pays with a card.

Say: Northwind keeps every order behind one sign-in.
- go /
- type "demo" into "Username"
- type $SHOP_PASSWORD into "Password"
- click "Sign in"
- expect text "Your orders"
- wait 1s

Say: Order 4711 is still waiting for payment.
- click "Order #4711"
- select "Express" in "Shipping"
- check "Gift wrap"
- expect text "Total: €54.90"

Say: Express shipping and gift wrap are in the total already.
- zoom to #total · 1s
- wait 1500ms
- zoom out

Say: Paying takes one tap.
- scroll to [data-testid=pay]
- spotlight [data-testid=pay] · circle · label "One tap to pay"
- wait 1500ms
- spotlight off
- click role=button "Pay"
- type "4242 4242 4242 4242" into "Card number"
- click "Confirm"

Say: Paid, and on its way from Rotterdam today.
- wait for "Paid"
- expect url /receipt.html?order=4711
- expect no errors
- wait 2s
