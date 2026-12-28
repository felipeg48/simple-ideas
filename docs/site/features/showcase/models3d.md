---
title: Models in 3D
theme: studio
transition: fade
---

# Models in 3D

---

## Seven layers, three clicks

```3d spin=slow
stack The OSI model · numbers
  - Application {note="HTTP, DNS"}
  - Presentation {note="TLS, JSON"}
  - Session {note="Sockets"}
  - Transport {note="TCP, UDP"}
  - Network {note="IP, routers"}
  - Data link {note="Ethernet, Wi-Fi"}
  - Physical {note="Cables, radio"}
step explode
step lift Transport
step packet Application -> Physical
```

Notes: Seven layers, from the cable up to your app. [CLICK] Pulled apart, each one is easy to see. [CLICK] Transport is where TCP and UDP live. [CLICK] And every message goes down through all of them.

---

## A house, built from blocks

```3d camera=iso spin=slow ground=plate
house Studio
  block 3x2x1 · window · door
  block 1x2x1 shift=-1,0 · glass
  block 1x2x1 on=1 shift=-1,0 · lattice
  block 3x2x1 on=1 · window · bay right
  block 2x2x1 on=2 shift=1,0 · glass · glass right
  tank on=2 at=back-left
step explode
```

Notes: Six blocks and a water tank, written as text. [CLICK] Pull the floors apart to see how it stacks.

---

## A building in one line

```3d camera=iso spin=slow controls=bottom-right
building Town hall · floors=3 windows=4 entrance trees
```

Notes: One line: three floors, four windows each, an entrance and trees.

---

## A request, end to end

```3d
laptop Browser
server API
database Orders
cloud Backup
Browser -> API
API -> Orders
Orders -> Backup
step packet Browser -> Orders
step focus Orders
step packet Orders -> Backup
```

Notes: The browser asks the API, [CLICK] and the order lands in the database. [CLICK] That is where it lives. [CLICK] Every night, it is copied to the backup.
