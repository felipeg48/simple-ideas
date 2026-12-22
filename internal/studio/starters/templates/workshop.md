---
title: {{title}}
author:
date: {{date}}
theme: studio
---

# {{title}}

A hands-on workshop · three hours

Notes: Welcome. This is a workshop, so you will spend most of the next three hours with your hands on the keyboard.

Points:
- Wi-Fi name and password on the whiteboard
- Check everyone has the repository cloned

---

## Today

| Time | Part |
|---|---|
| 0:00 | Setup and the first run |
| 0:30 | Lab 1: your first pipeline |
| 1:15 | Break |
| 1:30 | Lab 2: tests that block a bad deploy |
| 2:30 | Show and tell, questions |

Notes: Here is the plan for today. Two labs, one break, and time at the end to show what you built.

Points:
- Breaks happen on time; people plan around them

---

## Setup

```bash
git clone https://example.com/workshop.git
cd workshop && make check
```

Notes: (15 min) Let us get everyone ready. Clone the repository and run make check. When it prints all green, raise your hand.

Points:
- Helpers walk the room
- Most common problem: an old Docker version

---

<!-- layout: center -->

# Lab 1

Your first pipeline

Notes: Lab one. You will build a pipeline that runs on every push.

---

## Lab 1: the steps

<!-- steps -->

1. Add the workflow file
2. Push and watch it run
3. Make it fail on purpose, then fix it

Notes: (40 min) Three steps. [CLICK] Add the workflow file. [CLICK] Push it and watch it run. [CLICK] Then break it on purpose and fix it. You have forty minutes.

Points:
- Step 3 is where people learn the most

---

<!-- layout: center -->

# Break

Back in fifteen minutes

Notes: (15 min) Take fifteen minutes. Coffee is outside on the left.

---

## Lab 2: tests that block a bad deploy

<!-- steps -->

1. Add a test that fails
2. Watch the deploy stop
3. Fix the code and watch it ship

Notes: (50 min) Lab two. [CLICK] Add a test that fails. [CLICK] Watch the deploy stop before it reaches anyone. [CLICK] Then fix the code and watch it ship.

---

## Show and tell

What did you build? What surprised you?

<!-- qr: https://example.com/workshop · caption=The labs, the answers and the slides -->

Notes: Who wants to show what they built? And while we talk, the labs, the answers and the slides are behind this code. Thank you all.
