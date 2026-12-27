---
title: Numbers that move
theme: lean.css
mode: light
aspect: 16:9
transition: fade
footer: simple-ideas.org
---

# Numbers that move

<!-- badge: Getting started · Part 7 -->

Charts and scenes, written as text, that move one click at a time

---

## A table, or a story

| Bread     | Spring | Summer | Autumn | Winter |
|-----------|--------|--------|--------|--------|
| Sourdough | 420    | 380    | 510    | 640    |
| Croissant | 610    | 450    | 520    | 560    |
| Rye       | 180    | 140    | 260    | 390    |
| Focaccia  | 230    | 520    | 300    | 210    |

Put the same four lines in a fence marked chart, and the numbers move.

---

## The best seller, season by season

```chart bar race
| Bread     | Spring | Summer | Autumn | Winter |
|-----------|--------|--------|--------|--------|
| Sourdough | 420    | 380    | 510    | 640    |
| Croissant | 610    | 450    | 520    | 560    |
| Rye       | 180    | 140    | 260    | 390    |
| Focaccia  | 230    | 520    | 300    | 210    |
```

---

## Where the year's money came from

```chart column id=money
| Shop part  | Euros  |
|------------|--------|
| Bread      | 48,000 |
| Cakes      | 21,000 |
| Coffee     | 17,000 |
| Catering   | 9,000  |
```

```chart donut id=money
| Shop part  | Euros  |
|------------|--------|
| Bread      | 48,000 |
| Cakes      | 21,000 |
| Coffee     | 17,000 |
| Catering   | 9,000  |
```

---

<!-- layout: two-col -->
## In three dimensions

```chart bar3d
| Bread     | Mornings | Evenings |
|-----------|----------|----------|
| Sourdough | 64       | 22       |
| Croissant | 81       | 9        |
| Rye       | 30       | 18       |
```

<!-- column -->

```chart funnel3d unit=%
| Step         | Share |
|--------------|-------|
| Walk past    | 100   |
| Look inside  | 46    |
| Come in      | 28    |
| Buy          | 24    |
```

---

## Saturday morning

```scene title="Saturday, 6 am"
box Oven
column Shop, Café, Market
Oven splits → Shop, Café, Market
parcels merge → Shop · slow
```

---

## The queue at the counter

```scene title="Saturday, 9 am"
queue orders 8 · Counter takes 3
Counter takes 2
Counter takes 3
```

---

## The delivery bike

```scene title="Round 1"
row Bakery, Café, School, Office
route Bakery → Café → School → Office
```

---

## A chart on a page

<p class="cmd">si serve . · bakery.md</p>

---

## Pictures for the report

<p class="cmd">si build bakery.md --png</p>

---

# Easy, right?

<!-- badge: Free and open source -->

simple-ideas.org
