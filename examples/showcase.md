---
title: The Thursday Promise
author: Ada Lindqvist, Operations
speakers: Ada, Ravi
voices: Ada=af_heart, Ravi=am_michael
date: Spring 2026
theme: studio
accent: "#3657d6"
transition: fade
aspect: 16:9
footer: Northwind Logistics
handout-url: https://simple-ideas.org/live/showcase.html
watermark: Confidential
watermark-opacity: 0.05
runbook: runbook.json
demos: demos/
linkedin: One order, five hand-offs, and a promise that still lands on Thursday. The talk from our operations review, slide by slide. #logistics #reliability
---

# The Thursday Promise

<!-- footer: off -->

<!-- logo: assets/northwind.svg × Operations · alt=Northwind Logistics -->

<!-- badge: Operations review · Spring 2026 -->

How one order crosses five teams, fails twice, and still arrives on time.

<!-- qr: audience · caption=Follow along on your phone · size=small -->

Notes: (0.5 min)
Welcome. This talk follows a single parcel, order #4711, from the click on "buy" to a doorstep, and the two moments it nearly broke the promise we print at checkout: delivered by Thursday.

---

<!-- eyebrow: Order #4711 · the promise -->
## One promise, ==five hand-offs==

<!-- steps -->
- The shop promises **Thursday** the moment the customer pays
- Payments, warehouse and courier each own one hand-off
- Every team hits its own target, and still one order in eleven arrives late
- Nobody owns the promise from end to end

Notes: (1 min)
Look at that last line: each team is green on its own dashboard, and the customer still waits. The promise lives between the teams, so today we follow one order across all of them.

Points: Talking points
- Three teams, three hand-offs, three separate dashboards
- Each hits its own target; one order in eleven is still late
- No single owner for the end-to-end promise

---

<!-- transition: morph -->
<!-- layout: center -->
## One promise, ==five hand-offs==

**Nobody owns the promise from end to end**

So today we follow one order across all of them.

Notes: (0.5 min)
Nobody owns the promise from end to end. That is the whole problem in one line, so today we follow one order across every team and watch where it slips.

Points:
- Let the line settle before speaking
- This is the question the rest of the talk answers

---

## The five hand-offs, start to finish

<!-- animate: draw -->
```stage
dir: LR
Order --> Payment --> Warehouse --> Courier --> Delivered
dot Order..Delivered 3s
```

- One order, three teams; the dot is the promise in flight

Notes: (0.5 min)
The same five stations the canvas uses next, drawn flat. The dot is the order moving Thursday-ward across every hand-off.

---

## The journey on one screen

<!-- svg: assets/journey.svg placed -->

- Five stations, one order, three tiles the customer sees on the tracking page

Notes: (1 min)
Here are the five stations. They never move; they light up, fail and recover. The token on the left is order #4711, placed at 21:03 on a Monday. The tiles at the bottom are exactly what the customer sees.

Points: Canvas
- This picture stays for the next three slides; only its state changes

---

## Payment: declined, then paid

<!-- svg: assets/journey.svg +declined -->
<!-- steps: . -declined,retry,paid -->
- 21:04: the card fails a fraud check, the tracking page says so
- 21:05: an automatic retry thirty seconds later goes through

Notes[Ada]: (1 min)
The token reaches payments and turns red: the bank's fraud check declined the card. [CLICK] First, the customer sees the honest status. Ravi built what happens next. [CLICK]

Notes[Ravi]: (0.5 min)
Thank you, Ada. This is the fix we shipped last quarter: one idempotent retry after thirty seconds. Most declines at night are timeouts, not fraud. And the tile goes from "payment failed" to "paid".

Points[Ravi]:
- The retry is keyed on the order number, so it can never charge twice
- If asked: a real fraud decline is never retried

---

## The warehouse falls behind

<!-- svg: assets/journey.svg +backlog -->
<!-- steps: -backlog,extra packed -->
- Tuesday 06:00: a promotion lands 1,200 orders on one picker, the promise slips to Friday
- 06:20: a second picker joins from returns, the queue drains in 40 minutes
- 07:10: order #4711 is packed, Thursday is back on the tile

Notes: (2 min)
The queue bar under the warehouse fills up and the promised tile turns to "Friday, late". Nobody broke a rule: the promotion simply landed on a shift planned for a normal Tuesday. The fix was a person, not a system: the returns desk lends a picker when the queue passes 500. Then the token moves on to packed.

---

## On the road

<!-- svg: assets/journey.svg +shipped -->
<!-- step: delivered -->

Notes: (1 min)
Route seven, Wednesday morning. Packets flow from the warehouse to the courier, and the van sets off. Thursday, 14:32: delivered to Mrs. Okafor's door, and the last tile turns green.

Points: Delivery
- One more step reveals the delivery; let the green tile land

---

## Who touches order #4711

<!-- animate: orbit -->
- Order #4711
- Payments
- Warehouse
- Courier
- Customer care

Notes: (0.5 min)
Four teams touch order 4711 on its way to Thursday, and each of them sees only its own part of it.

---

<!-- transition: cube -->
## What changed after #4711

<!-- layout: two-col -->

### Before

- Each team watched its own queue
- A declined card ended the order
- Promotions were planned by marketing alone

<!-- column -->

### After

- One tracking screen, owned by operations
- One automatic retry, then a message to the customer
- The returns desk lends a picker above 500 waiting orders

Notes: (1.5 min)
Three changes, none of them expensive. Left, what we did before; right, what we do now. The second column is the whole programme.

---

## The retry rule

<!-- layout: split -->

- One retry, thirty seconds later, with the **same** idempotency key
- A second decline is final: the customer gets a message, not silence
- The key makes a double charge impossible

```go id=charge window=mac title="charge.go" step="Before #4711"
// one try: a timeout became a "payment failed" email
func charge(ctx context.Context, o Order) error {
	return payments.Charge(ctx, o.Total, "order-"+o.ID)
}
```

```go id=charge window=mac title="charge.go" step="After #4711" hl=3-8
// retry once; the key makes a second charge a no-op
func charge(ctx context.Context, o Order) error {
	key := "order-" + o.ID
	err := payments.Charge(ctx, o.Total, key)
	if errors.Is(err, payments.ErrDeclined) {
		time.Sleep(30 * time.Second)
		err = payments.Charge(ctx, o.Total, key)
	}
	return err
}
```
<!-- callout: 3 The order id is the idempotency key -->
<!-- callout: 6 Thirty seconds: the bank's batch is done by then -->

Notes: (1 min)
Before the change, checkout called the bank once, and a timeout became a failed-payment email. [CLICK] After order 4711 it waits thirty seconds and tries again with the same key. The idempotency key is the order id, so the bank treats the retry as the same request: no double charge even if the first call did go through.

---

<!-- layout: big-number -->
<!-- background: linear-gradient(135deg, #1d2b64 0%, #3657d6 55%, #0b8a7a 100%) -->
<!-- transition: iris -->

<!-- animate: count -->
**98.7%**

of Thursday promises kept in the first month, up from 91%[^kept].

[^kept]: $\text{kept} = \frac{\text{delivered by Thursday 18:00}}{\text{promised for Thursday}}$, over 41,200 orders.

Notes: (0.5 min)
Ninety-eight point seven percent. We went from roughly one late order in eleven to about one in eighty.

Points: The number
- Say the number, then pause before the comparison

---

<!-- layout: quote -->
<!-- transition: depth -->

> The customer never saw the declined card or the queue. She saw Thursday.

Route 7 courier log, Thursday 14:32

Notes: (0.5 min)
The customer never saw the declined card or the queue. She saw Thursday. This is what success looks like from the outside: nothing to notice.

Points: Quote
- Read it slowly; it is the emotional end of the story

---

## The floor, after the change

<!-- image: width=46% align=right -->
![Warehouse floor plan](assets/floor.svg "Six aisles, one packing table, two pickers")

- The second picker starts at the packing end and works backwards
- Pickers meet in the middle aisle, so no order waits for a full walk
- The packing table moved next to the loading door

Notes: (1 min)
The floor plan explains why the second picker drains the queue so fast: two pickers walking towards each other halve the walk for every order.

---

<!-- layout: image -->
<!-- transition: wipe -->

## Wednesday, 05:40

![The district before sunrise](assets/dusk.jpg "Route 7 starts before sunrise")

The first vans leave while the city is still asleep.

Notes: (0.5 min)
Route seven leaves at 05:40, while the city is still asleep. A parcel packed by 07:10 on Tuesday rides Wednesday's first wave.

Points: Breather
- A quiet slide between the numbers; keep it short

---

## Every route, every morning

<!-- background: assets/dusk-pan.mp4 poster=assets/dusk.jpg opacity=0.85 overlay=dark -->

<!-- steps: focus -->
- 42 routes leave between 05:30 and 07:00
- Each van carries about 120 parcels
- Thursday promises ride on Wednesday's first wave

Notes: (0.5 min)
[CLICK] Forty-two routes leave between half past five and seven, [CLICK] each van with about a hundred and twenty parcels. [CLICK] Every Thursday promise rides on Wednesday's first wave.

---

## Monday night to Thursday afternoon

```scene title="Order #4711"
box Shop
box Customer
parcel flies Shop → Customer
```

Notes: (0.5 min)
Seen from far away, the whole promise is one trip. [CLICK] A parcel leaves the shop on Monday night and lands at Mrs. Okafor's door on Thursday afternoon. Everything we fixed happens somewhere along that curve.

Points: Scene
- The simple picture first; the next three slides open it up

---

## One order, three parcels

```scene title="Order #4712"
box Order #4712
column Berlin, Lyon, Milan
Order #4712 splits → Berlin, Lyon, Milan
parcels merge → Lyon · slow
```

Notes: (1 min)
Order #4712 had three items in three warehouses. [CLICK] So it split into three parcels, one from Berlin, one from Lyon, one from Milan. [CLICK] Since the change, they meet in Lyon and leave as one delivery, so the customer opens the door once.

Points:
- Consolidation in Lyon is the new rule since March
- If asked: it adds at most four hours, still inside the promise

---

## The orders queue

```scene title="orders.new"
queue orders 6 · Picker takes 3
Picker takes 2
```

Notes: (1 min)
Every new order joins one queue, and the picker always takes the oldest first. [CLICK] Six orders wait; the picker takes three and the line moves up. [CLICK] Two more go. On the Tuesday of the promotion this line was twelve hundred long.

Points:
- First in, first out: nobody jumps the line, not even a premium order
- Tie back to the warehouse slide: the second picker joins at 500

---

## Four layers keep the promise

```3d spin=slow
stack The Thursday promise · numbers
  - Checkout {note="Promise date shown"}
  - Payment {note="Bank answers in 2 s"}
  - Warehouse {note="Picked by 6 pm"}
  - Delivery {note="Dusk departure"}
step explode
step lift Warehouse
step packet Checkout -> Delivery
```

Notes: (1 min)
Every promise rests on four layers, and each one leans on the one below. [CLICK] Pulled apart, you can see them one by one. [CLICK] The warehouse is where Thursday is won or lost: if the order is picked by six, it makes the dusk van. [CLICK] And every order goes down through all four, from the checkout to the door.

Points: 3D model
- Drag it round if someone asks about a layer
- Warehouse is the layer we changed in March

---

## From a phone to the van

```3d camera=iso
phone Mrs. Okafor
server Shop
database Orders
container Dusk van
Mrs. Okafor -> Shop
Shop -> Orders
Orders -> Dusk van
step packet Mrs. Okafor -> Orders
step focus Orders
step packet Orders -> Dusk van
```

Notes: (1 min)
Here is the same trip as machines. [CLICK] Mrs. Okafor taps Buy now, and the order reaches the shop and lands in the orders database. [CLICK] That database is the one place that knows the promise date. [CLICK] At six it hands the picked orders to the dusk van.

Points:
- The database is the single source of the promise date
- If asked: the van's list is printed at 5:45

---

## Five stops before the door

<!-- arrange: stairs -->
- Basket
- Payment
- **Packing**
- Van
- Door

Notes: (0.5 min)
Every order climbs the same five stops. [CLICK] The basket, the payment, the packing table, the van and the door. Packing is the stop where Thursday promises are won or lost.

Points:
- Packing is the slowest stop on a Thursday; say why in one sentence
- Arrangement: stairs, one click

---

## Who hears about order.placed

```scene title="order.placed"
box Shop
box Exchange
column Email, Stock, Analytics
message flies Shop → Exchange · straight
Exchange fans out → Email, Stock, Analytics
```

Notes: (0.5 min)
When an order is placed, the shop says it once. [CLICK] The message goes to the exchange, [CLICK] and the exchange hands a copy to everyone who listens: the email that says thank you, the stock count, and analytics.

Points:
- The shop does not know who listens; adding a listener changes nothing in the shop

---

<!-- layout: center -->
## Where a promise breaks

```mindmap steps flow=on layout=right
# A late parcel
- Payment
  - Bank timeout
  - Fraud review
- Warehouse
  - One short-staffed shift
- Road
  - A cut-off that leaves too early
```

Notes: (1 min)
A late parcel almost always has one of three causes. [CLICK] Payment: a bank timeout, or a fraud review that holds the order overnight. [CLICK] The warehouse: one short-staffed shift is enough. [CLICK] And the road: a cut-off that leaves before the last parcels are packed.

Points: Three causes, one per click
- Payment and warehouse are the two we fixed
- The road cut-off is still open: ask ops

---

## Late orders by cause, quarter by quarter

```chart bar race unit=%
| Cause          | Q1 | Q2 | Q3 |
|----------------|----|----|----|
| Payment        | 41 | 14 | 9  |
| Warehouse      | 33 | 30 | 6  |
| Road cut-off   | 18 | 19 | 17 |
| Wrong address  | 8  | 7  | 5  |
```

Notes: (1 min)
In the first quarter, payment caused four in ten late orders, and the warehouse a third. [CLICK] In the second quarter the retry rule took payment from forty-one to fourteen percent, and the warehouse moved to the top. [CLICK] In the third, the second picker brought the warehouse down to six. Now the road cut-off leads, at seventeen percent, and that is the one still open.

Points: The race
- Let the bars move before speaking; the order change is the point
- Road cut-off barely moved: it is next quarter's work

---

## Thursday promises kept

```chart donut3d steps explode="Late" title="Orders delivered by Thursday"
| Status  | Q1 | Q2 | Q3 |
|---------|----|----|----|
| On time | 81 | 90 | 96 |
| Late    | 19 | 10 | 4  |
```

Notes: (1 min)
Eighty-one percent of Thursday promises were kept in the first quarter. [CLICK] Ninety in the second. [CLICK] Ninety-six in the third. [CLICK] And the four percent still late are the slice we are chasing now.

Points:
- 96% is the headline; the lifted slice is the open work
- Likely question: what counts as late? Delivered after Thursday 20:00

---

## In one word, what makes a delivery late?

<!-- cloud: late -->

Notes: (1 min)
Before we look at the fixes, one word from you: what makes a delivery late, in your experience? The bigger the word, the more of you said it.

Points:
- Read the two largest words aloud; link them to the payment and warehouse stories
- Hide anything off-topic from the Q&A tab before it lingers

---

## Which habit would your team start with?

<!-- poll: first-habit · Follow one order end to end · Retry once, then tell the customer · Lend people before adding systems · hidden -->

Notes: (1 min)
Before the last slide, a question for you. If your team could start one of these habits on Monday, which would it be? Take a moment and vote. [CLICK] And here is the room.

Points:
- Read the leading option aloud before moving on
- Without si play --audience the poll is a plain list: ask for hands

---

<!-- transition: slide -->
<!-- class: habits -->
## Before you go: the retry rule

```flashcard look=tile button="Show the rule" guess="Retry at once|Retry once, later|Tell the customer"
A payment times out. What does checkout do now?
?
Retry **once**, thirty seconds later, with the ==same idempotency key==. A second decline is final, and the customer gets a message.
```

Notes: (0.5 min)
One question before the habits. A payment times out: what does checkout do now? Vote on your phone. [CLICK] One retry, the same key, and a message if it fails again.

---

<!-- background: assets/dusk.jpg opacity=0.22 blur=6 -->

## Three habits to keep

1. Follow one order end to end every month
2. Retry once, then tell the customer
3. Lend people before you add systems

The numbers behind each habit are in the [appendix](appendix.md).

Notes: (1 min)
If you remember one slide, remember this one. The appendix carries the numbers for anyone who wants to check them.

---

<!-- include: appendix.md -->

---

<!-- labs: [Open the demo workspace](https://example.com/demo) -->

Notes: (1 min) Hands-on: open the sample workspace and send order #4711 through the two failure points yourself.

---

# Thank you

Questions about order #4711, the retry rule or the returns desk are welcome.

<!-- qr: https://simple-ideas.org/live/showcase.html · caption=These slides and the appendix · size=small · dots -->

Notes: (2 min)
Thank you. The code on the screen opens these slides and the appendix on your phone. I am happy to take questions: about order #4711, the retry rule or the returns desk.

Points: Likely questions
- Why only one retry: the fraud team asked for it
- Who pays for the lent picker: operations, from the late-delivery budget it saves
