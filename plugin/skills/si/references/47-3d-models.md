# 47. 3D models

A ```` ```3d ```` fence draws lit 3D models from a few plain lines: a stack
of layers that pulls apart, a house built from blocks, a building with
floors and trees, servers and databases joined by arrows. It turns slowly if
you ask, the reader can drag it round, and its steps are clicks, in a slide
or a document page.

````markdown
## Where TCP lives

```3d spin=slow
stack The OSI model · numbers
  - Application {note="HTTP, DNS"}
  - Presentation
  - Session
  - Transport {note="TCP, UDP"}
  - Network {note="IP"}
  - Data link
  - Physical
step explode
step lift Transport
step packet Application -> Physical
```

Notes: Seven layers, from the cable up to your app. [CLICK] Pull them
apart, [CLICK] and here is where TCP lives. [CLICK] Every message goes
down through all of them.
````

**Every line is a model, a part, an arrow or a step.** A model line is the
model's kind and its name, then options after `·`. An indented line is a
part of the model above it. `A -> B` draws an arrow between two models.
`step …` is one click. Lines that start with `//` are comments.

| Fence option | Values | Default |
|---|---|---|
| `camera` | `perspective` (depth), `iso` (a flat, technical look) | `perspective` |
| `spin` | `off`, `slow`, `on` (faster) | `off` |
| `ground` | `shadow` (only the shadow), `plate` (a white base plate), `none` | `shadow` |
| `controls` | where the Rotate / Stop button shows when the pointer is over the model: `center`, `top`, `bottom`, `top-left`, `top-right`, `bottom-left`, `bottom-right`, or `off` (no button) | `center` |
| `title` | a caption under the figure | none |

**Models.**

| Model | Parts and options |
|---|---|
| `stack Name · numbers` | one `- Layer {note="…" color=…}` line per layer, top first; `numbers` counts them from the bottom (Physical is 1) |
| `house Name` | `block WxDxH` lines (a volume in floor units: wide, deep, high), with `on=1` (the floor it sits on) and `shift=x,z` (moved sideways), then its faces after `·`: `door`, `window`, `glass`, `bay` (glass that juts out), `lattice` (a screen of holes), each with a side (`front` by default, `back`, `left`, `right`); `tank on=2 at=back-left` puts a water tank on a roof (`back-right`, `front-left`, `front-right`) |
| `building Name · floors=3 windows=4 entrance trees` | a classic building, ready made: floors (1 to 12), windows per floor, an entrance with columns and steps, trees and hedges around it |
| `laptop`, `monitor`, `phone` | screens in the theme's accent |
| `server`, `rack`, `router`, `switch`, `firewall`, `antenna` | network and data-centre models, with their lights |
| `database`, `cloud`, `container`, `lock`, `person`, `tree` | more small models |
| `box` (or `cube`), `sphere`, `cylinder`, `cone`, `pyramid` | plain shapes |

Every model takes `color=` (a `#hex` colour, `red`, `blue`, `amber`,
`green`, `orange`, `teal`, `purple`, `pink`, `ink`, `white`, `grey`, or the
theme's `accent` and `accent-2`); a layer and a block take it too. Small
models stand in a row in the order they are written, with their names on
tags; more than six wrap into rows. The camera is fitted to the whole scene.

````markdown
```3d camera=iso spin=slow ground=plate
house Studio
  block 3x2x1 · window · door
  block 1x2x1 on=1 shift=-1,0 · lattice
  block 3x2x1 on=1 · window · bay right
  block 2x2x1 on=2 shift=1,0 · glass · glass right
  tank on=2 at=back-left
```
````

**Steps, one click each** (one `[CLICK]` per step in `Notes:`):

| Step | What happens |
|---|---|
| `step explode` | layers, floors and blocks move apart, by level |
| `step lift Name` | that layer or part comes out towards you, the rest dims, its note shows |
| `step packet A -> B` | a glowing packet travels from A to B, along the arrows when there is a path, else straight |
| `step focus Name` | the camera flies to that model and closes in |
| `step spin` | starts or stops the turning |

Names are the models', a stack's layers, `block 1` … for a house's blocks,
`tank`, and `floor 1` … and `roof` for a building. Steps add up: after
`step explode` and `step lift Transport`, both hold.

On a slide the steps are the slide's build steps. In a document the model
plays its steps once when it is scrolled into view, then ← →, Play and Spin
sit under it. The model is drawn only while it is on screen (on a slide,
while that slide is the current one), so a deck with many 3D slides keeps
one WebGL context at a time. Move the pointer over a model (or tap it) and a
Rotate / Stop button shows where `controls=` puts it; it hides 5 seconds after
the pointer stops, and pressing it never changes the slide; thumbnails, handouts and print get a still
picture of the last step. Without JavaScript the figure is the list it was
written as. three.js (r128, MIT) is inlined only into pages that have a
3D fence or a 3D mind map (`--share-assets` writes it once into `_si/`).

`si check` reports unknown models, faces, sides, options and steps, a step
or an arrow that names nothing, and the `[CLICK]` count, each with its line
in the fence.
