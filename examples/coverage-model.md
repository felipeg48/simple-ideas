---
title: One agreement, growing coverage
type: deck
theme: studio
mode: light
rail: on
footer-band: Northwind Engineering | Coverage model | {slide}/{total}
---

# One agreement.

An open source portfolio that grows with the work we actually run.

Notes:
One agreement covers the systems we run today and the ones we choose to add later.

Points:
- One agreement; additions follow the portfolio.

---

<!-- eyebrow: How it works -->
## We choose the order. Coverage follows.

<!-- process: 5 · stagger=120ms -->

### Start with the queue

RabbitMQ is covered from day one.

### Reserve capacity

Five onboarding slots are available each year.

### Pick a system

The platform team chooses the next priority.

### Onboard it

The build, tests and support path are prepared.

### Adjust the plan

The following year's choices can change.

Notes:
RabbitMQ starts immediately. Each year brings capacity for five more slots. We choose what matters next, onboard it, and review the plan again as our platform changes.

Points:
- Start now, choose additions over time.

---

<!-- eyebrow: The portfolio -->
## A foundation with room to grow.

<!-- cards: 3 · stagger=140ms · enter=rise -->

### RabbitMQ · Core · hi · span=2x2

The queue supports checkout and fulfilment. Its patches, tests and signed builds enter the shared support path first.

### PostgreSQL · Data

The order store follows when its upgrade window opens.

### Redis · Cache

The caching tier can join without a separate purchase.

### Prometheus · Signals

Monitoring stays part of the same coverage conversation.

Notes:
The queue is our foundation. We can add the data store, cache and monitoring when their schedules make sense, while keeping one support path.

Points:
- A featured core system and three smaller additions.

---

<!-- eyebrow: Every covered system -->
## Five things arrive together.

<!-- cards: 3 · stagger=110ms -->

### Source-level fixes

Patches are made against the versions we run.

### Regression tests

The known workflows are checked before release.

### Early warning

Relevant vulnerabilities reach the platform team promptly.

### Signed builds

Packages and images carry verifiable signatures.

### A build we can keep

The running build remains available after the support window.

<!-- stagger: 90ms -->

The same deliverables apply to every system we add.

The agreement remains simple as the portfolio changes.

<!-- stagger: off -->

Notes:
Coverage brings a source-level fix, regression tests, early warning, a signed build and the right to keep running that build. Those deliverables are the same for every system we add.

Points:
- One consistent set of deliverables.
