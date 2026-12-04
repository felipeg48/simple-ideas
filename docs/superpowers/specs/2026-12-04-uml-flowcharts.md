# UML and flowcharts (design, 2026-12-04)

Status: design, waiting for the founder's go. Mockup:
`docs/superpowers/specs/2026-12-04-uml-flowcharts-design.html`.

## Where we start

si already draws four of these, on the delivery diagram engine (RULES §38,
`internal/deck/diagram_graph.go`, `diagram_sequence.go`, `web/diagram.js`):
`flowchart`, `state`, `class`, `sequence`. One line per thing, a layered
auto-layout left to right, a state per build step (a token moving, one class
per click, one message per click), exports to PNG/SVG/GIF/MP4.

What they lack for real UML and real flowcharts:

| Fence | Missing |
|---|---|
| flowchart | shapes (input/output, database, document, subprocess, note), swimlanes, groups, direction (down), edge styles (dashed, thick), fork and join |
| class | visibility and types (`+id: UUID`), interface, abstract, enum, composition and aggregation, multiplicities (`1..*`), implements, packages |
| sequence | actors and databases as parties, activation bars, fragments (`alt`/`else`, `loop`, `opt`, `par`), async messages, create and destroy, numbered messages |
| state | final state, composite states, choice, fork and join, entry and exit actions |
| none yet | use case, entity-relationship, deployment and component |
| tools | no Studio editor, no terminal view, no Mermaid or PlantUML import or export |

## Principles

1. **One system.** Extend the four fences and add new ones on the same
   engine; no second diagram language. Everything keeps a state per step.
2. **Plain words first, symbols accepted.** `Order owns many LineItem` reads
   as English; `Order *-- LineItem` (PlantUML and Mermaid style) is accepted
   too, so people can paste what they know.
3. **The text is the source.** The Studio view edits the same lines; a drag
   writes `· at 3,1`, and Tidy removes it again.
4. **Themes decide the look.** Shapes take `--si-*` tokens; `look=sketch`
   and `look=blueprint` are looks, never layout.

## Rules (a new RULES §42, "Flowcharts and UML"; §38 keeps delivery)

### Flowchart (and activity)

```flowchart direction=down
## Customer
Start → Place order
Place order → Card ok?
Card ok? → Try again: no
Try again --> Place order
## Shop
Card ok? → Pick: yes
Pick → Orders DB · db
Pick ==> Ship
Ship → End
```

- A shape comes from the name (`?` ends a decision; `Start`, `End`, `Done`,
  `Stop` are terminals) or from `· shape`: `box` (default), `decision`,
  `terminal`, `io` (parallelogram), `db` (cylinder), `doc`, `sub`
  (subprocess, double sides), `manual`, `delay`, `prep` (hexagon), `note`.
- `## Lane` lines inside the fence start a swimlane; the boxes under it
  belong to it. `group Payment: Charge, Refund` draws a dashed box around
  them.
- Edges: `→` (or `->`) solid, `-->` dashed, `==>` thick, `↔` both ways;
  `A → B: label`. `fork A → B, C` and `join B, C → D` draw the bar.
- Fence options: `direction=right|down` (portrait pages default to down),
  `look=clean|sketch|blueprint`, and those of §38 (`steps=off`, `title=`,
  `width=`).
- Steps: `token A → B → C` as today; `show A, B` reveals boxes one line per
  step; with no step lines, one layer per step.
- ```activity is the same fence with UML activity shapes: rounded actions,
  a filled start dot, a bullseye end, fork and join bars.

### Class

```class
interface Payment: +charge(amount: Money): Receipt
abstract Shape
enum Status: PLACED, PAID, SHIPPED
Order: +id: UUID, -lines: List, +total(): Money, #recalc()
Order owns 1..* LineItem
Order has 0..1 Coupon
Order uses Payment
CardPayment implements Payment
package Shop: Order, LineItem, Coupon
```

- Members: `+` public, `-` private, `#` protected, `~` package;
  `name: Type` and `method(arg: Type): Type`; a member after `static` is
  underlined, after `abstract` in italics.
- Kinds: `interface`, `abstract`, `enum` (values in the box), `«stereo» Name`.
- Relations: `has` association, `owns` composition (filled diamond),
  `holds` aggregation (hollow diamond), `is a` inheritance, `implements`
  (dashed, hollow triangle), `uses` dependency (dashed arrow).
  Multiplicities: `many` = `*`, `one` = `1`, or written: `0..1`, `1..*`.
  Symbols accepted: `<|--`, `<|..`, `*--`, `o--`, `-->`, `..>`.
- `package Name: A, B` draws a folder around them.
- Steps: one class per step as today; `· step 2` puts a class in a given step.

### Sequence

```sequence numbers
actor Customer
database Orders
Customer → Shop: place order
Shop → Orders: insert · 12 ms
alt card accepted
  Shop → Payments: charge
  Payments --> Shop: ok
else declined
  Shop --> Customer: try another card
end
loop every 5 s
  Customer ->> Shop: status?
end
```

- Parties: `actor`, `database`, `queue`, `boundary`, `control`, `entity`
  draw their UML icons; others are boxes.
- `->>` async (open arrowhead), `-->` reply, `A x B` destroy, `create B`.
- Fragments: `alt …` / `else …` / `end`, `loop`, `opt`, `par`, `critical`,
  `break`; nested by indentation or by `end`.
- Activation bars are drawn from call to reply, with no extra syntax.
- `numbers` on the fence numbers the messages.
- Steps: one message per step as today; a fragment's frame appears with its
  first message.

### State

```state
[*] → Placed
Placed → Paid on authorised
Paid → Shipping on picked
state Shipping: Packed → Labelled → Handed over
Shipping → Delivered? on scanned
Delivered? → [*]: yes
Delivered? → Returned: no
Placed: entry / reserve stock
```

- `[*] → A` start, `A → [*]` final (bullseye), `A?` a choice (diamond),
  `state Name: A → B → C` a composite state, `fork`/`join` as in
  flowcharts, `A: entry / …`, `exit / …`, `do / …`.
- Steps: `event name` lines as today.

### New: use case

```usecase
actor Customer
actor Courier
system Parcel lockers: Send a parcel, Pay, Track, Pick up
Customer → Send a parcel, Track, Pick up
Courier → Track
Send a parcel includes Pay
Track extends Send a parcel
```

- Actors outside, use cases (ellipses) inside the system box; `includes` and
  `extends` are dashed with their «label». Steps: one actor and its cases per
  step.

### New: entity-relationship

```er
Customer: id PK, email UK, name
Order: id PK, customer_id FK, placed_at
LineItem: order_id FK, sku, qty
Customer 1 ── * Order: places
Order 1 ── 1..* LineItem: contains
```

- Crow's-foot ends from `1`, `0..1`, `*`, `1..*`; `PK`, `FK`, `UK` marks.
  Steps: one entity per step, a relation once both ends are shown.
  `si diagram import schema.sql` drafts it from `CREATE TABLE` (later).

### Later: deployment and component

```deployment
node Web server: Shop app
node Database server: Postgres · db
Shop app → Postgres: TCP 5432
```

## What si check says

- A box named in a `token` or `show` line that is not drawn; a decision with
  one way out; a box nothing reaches (`Backorder is never reached`).
- A relation to an unknown class; a member line that does not parse.
- `else` or `end` without an `alt`; a reply with no call before it.
- A use case outside every system; an entity relation to an unknown entity.

## The UI

### Studio: a Diagram view (like the Map view)

- Opens on any of these fences (cursor inside it) or a `type: diagram` page.
  The editor stays on the left; the canvas is on the right.
- **Canvas:** click to select, double-click to rename (writes the line),
  drag from a box's edge handle to another box to connect (`A → B`), drag a
  box to place it (`· at col,row`; Shift snaps), Delete removes the box and
  its lines. Tidy removes every `at`.
- **Palette** (left of the canvas): the kind's shapes (flowchart: box,
  decision, terminal, io, db, doc, sub, note, lane, group; class: class,
  interface, enum, package; sequence: party kinds and fragments).
- **Inspector** (right): the selection's shape, label, lane, members (class),
  edge label, style and multiplicity; every change is a text edit.
- **Steps bar** (bottom): the build steps as a scrubber with ▶ Play, the
  same frames as the deck.
- **Export:** PNG, SVG, GIF, MP4, and Mermaid or PlantUML to the clipboard.
- Ops applied server-side, like mind maps: `internal/diagram` (Parse /
  String round trip, Apply ops), `POST /api/diagram` in `internal/studio`,
  `web/studio/src/diagram-editor.tsx`. Undo goes through the editor.

### The terminal

- `si play --terminal`, `si view` and `si --terminal` draw diagrams with
  box-drawing characters from the same layout (columns and rows from the
  layer grid), the current step in the accent colour; sequence lifelines as
  `│`, messages as `──▶`.

### The command line

- `si diagram import flow.mmd|seq.puml|schema.sql` writes the fence.
- `si diagram export page.md --mermaid|--plantuml` writes each diagram.
- `si build page.md --svg --png --gif --mp4` as today.
- MCP: `si_diagram` (check one fence and return its SVG), so an agent can
  draw and look.

## Phases

1. **Rules for the four we have:** flowchart shapes, lanes, groups,
   direction, edge styles, fork/join, `activity`; class members, kinds,
   relations, multiplicities, packages; sequence parties, fragments,
   activation, async, numbers; state final, composite, choice, actions.
   RULES §42, `examples/diagrams/uml.md`, docs site page with live examples.
2. **New kinds:** `usecase`, `er`.
3. **Studio Diagram view.**
4. **Interchange and terminal:** Mermaid and PlantUML import and export,
   SQL import for `er`, terminal drawing, `look=sketch`.
5. **Deployment and component.**
