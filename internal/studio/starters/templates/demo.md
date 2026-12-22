---
title: {{title}}
author:
date: {{date}}
theme: studio
---

# {{title}}

A live demo · ten minutes

Notes: Today you will not see slides about the product. You will see it run.

Points:
- Terminal drawer ready: press ` to check before you start
- Have the backup recording open in another tab

---

## What you will see

<!-- steps -->

- An order placed while the payment service is down
- The order waiting, not failing
- The payment arriving the moment the service is back

Notes: Here is what you will see. [CLICK] An order placed while payments are down. [CLICK] The order waits instead of failing. [CLICK] And the payment goes through the moment the service is back.

---

## Start the shop

```bash
docker compose up -d --wait
curl -s localhost:8080/health
```

Notes: First, the shop itself. [TERM Shop: docker compose up -d --wait] Three services, one command. When the health check answers, we are ready.

Points:
- If compose is slow, talk about the three services while it starts

---

## Break the payments service

```bash
docker compose stop payments
curl -s -X POST localhost:8080/orders -d '{"sku":"A-12"}'
```

Notes: Now let us break something on purpose. [TERM Shop: docker compose stop payments] Payments are down. And yet the order is accepted, and it says pending.

Points:
- Point at the word pending on the screen

---

## Bring it back

```bash
docker compose start payments
curl -s localhost:8080/orders/1
```

Notes: Now bring payments back. [TERM Shop: docker compose start payments] Give it a second, and the order is paid. Nobody retried by hand.

---

<!-- layout: big-number -->

**0**

orders lost while a service was down

Notes: Zero. Not one order lost while a service was down. That is the whole demo. Questions?
