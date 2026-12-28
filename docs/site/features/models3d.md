---
title: 3D models
description: Lit 3D models from a few lines of plain text in an si deck or page. Network layers that pull apart, a house built from blocks, a building with floors and trees, servers and databases joined by arrows, with steps you click through.
---

# 3D models

A ```` ```3d ```` fence turns a few lines into lit 3D models that turn
slowly and that you can drag round. Its steps are clicks: pull the layers
apart, lift one out, send a packet down, fly the camera to a model. Click
the deck below and step through it with → and ←.

<!-- slides: showcase/models3d.md -->

## Written as

````markdown
## Where TCP lives

```3d spin=slow
stack The OSI model · numbers
  - Application {note="HTTP, DNS"}
  - Transport {note="TCP, UDP"}
  - Network {note="IP"}
  - Physical
step explode
step lift Transport
step packet Application -> Physical
```

Notes: Four layers. [CLICK] Apart. [CLICK] Here is TCP. [CLICK] And down.
````

A house is made of blocks in floor units, set on a floor and shifted
sideways, with short words for its faces:

````markdown
```3d camera=iso spin=slow ground=plate
house Studio
  block 3x2x1 · window · door
  block 3x2x1 on=1 · window · bay right
  block 2x2x1 on=2 shift=1,0 · glass · glass right
  tank on=2 at=back-left
```
````

| Models | |
|---|---|
| `stack`, `house`, `building` | layers, blocks, a classic building with floors, windows, an entrance and trees |
| `laptop`, `monitor`, `phone` | screens in the theme's accent |
| `server`, `rack`, `router`, `switch`, `firewall`, `antenna` | a network, with its lights |
| `database`, `cloud`, `container`, `lock`, `person`, `tree` | everything around it |
| `box`, `sphere`, `cylinder`, `cone`, `pyramid` | plain shapes |

| Steps, one click each | |
|---|---|
| `step explode` | layers and floors move apart |
| `step lift Name` | one part comes out, the rest dims, its note shows |
| `step packet A -> B` | a packet travels along the arrows |
| `step focus Name` | the camera flies to one model |
| `step spin` | starts or stops the turning |

While the model is on screen, move the pointer over it (or tap it) for a
Rotate / Stop button; it hides 5 seconds after the pointer stops.
`controls=top`, `bottom`, a corner (`bottom-right`) or `off` moves or
removes it.

Every rule, with every option: [3D models](../rules/47-3d-models.md).
