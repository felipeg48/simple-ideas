# 43. Flowcharts and UML

A process drawn the way a team draws it on a whiteboard: who does each part
(swimlanes), what kind of step it is (a shape), where it splits and joins,
and which way it runs. One line per arrow, as in §38; a flowchart is still
animated, its `token` steps moving through it one click at a time.

````markdown
```flowchart direction=down title="Returns"
## Customer
Start → Label printed · doc
Label printed → Parcel sent
## Warehouse
Parcel sent → Damaged?
Damaged? → Inspect · manual: yes
Damaged? → Restock · db: no
Inspect --> Restock
## Finance
Restock ==> Refund
Refund → Receipt · io
Receipt → Done
group Back in stock: Restock, Refund
token Start → Label printed → Parcel sent → Damaged? → Restock → Refund
```
````

| Line | What it draws |
|---|---|
| `A → B` (or `->`) | an arrow; `A → B: yes` labels it |
| `A --> B` | a dashed arrow (optional, async, "later") |
| `A ==> B` | a thick arrow (the main path) |
| `A ↔ B` (or `<->`) | an arrow with a head at each end |
| `Name` alone | a box with no arrow yet |
| `## Lane` | a swimlane: the boxes named first under it are in it (rows; columns with `direction=down`) |
| `group Name: A, B` | a dashed box around those boxes, its name at its foot |
| `fork A → B, C` | a bar after A that splits into B and C (they run at once) |
| `join B, C → D` | a bar where B and C wait for each other before D |
| `token A → B → C` | build steps: a dot moves box by box, lighting the box and the arrow |

**Shapes.** A name ending in `?` is a decision (a diamond); `Start`,
`End`, `Done` and `Stop` are rounded terminals; any other box is a
rectangle. Write `· shape` after a name, the first time or any time, for
another shape:

| Shape | Means |
|---|---|
| `io` | data in or out (a parallelogram) |
| `db` | stored data (a cylinder) |
| `doc` | a document (a sheet with a wavy foot) |
| `sub` | a process defined elsewhere (double sides) |
| `prep` | a preparation step (a hexagon) |
| `note` | a comment (a sheet with a folded corner) |
| `manual` | a step done by hand (a trapezoid) |
| `delay` | a wait (a D) |
| `box`, `decision`, `terminal` | the three default shapes, by name |

**Places.** Write `· at col,row` after a name (after its shape, if any) to
put that box in a cell of the layout grid: columns and rows count from 1 at
the top left (with lanes, inside the box's lane). Boxes without one keep
their automatic place, so a placed box can sit on another; the Studio's
Diagram view writes it when a box is dragged, and Tidy takes every `at`
away. Flowcharts and activity diagrams only.

````markdown
```flowchart
Start → Check stock
Check stock → Backorder · db · at 2,3
```
````

**Direction.** `direction=right` (the default) lays the layers left to
right; `direction=down` top to bottom, lanes then side by side. Any other
value is a `si check` problem.

**Activity diagrams.** ` ```activity ` is the same with the UML activity
looks: `Start` is a filled dot, `End` (and `Done`, `Stop`) a bullseye,
actions are rounded, and `fork` / `join` draw the black bars.

````markdown
```activity title="Packing"
Start → Order picked
fork Order picked → Print label, Wrap items
join Print label, Wrap items → Seal parcel
Seal parcel → Hand to courier
Hand to courier → End
```
````

### Class diagrams

````markdown
```class
«entity» Order: +id: UUID, -placedAt: Instant, +total(): Money, #recalc()
LineItem: +sku: String, +qty: int
interface Payment: +charge(amount: Money): Receipt
abstract Shape: abstract area(): double, static +count(): int
enum Status: PLACED, PAID, SHIPPED
Order owns 1..* LineItem
Order has 0..1 Coupon
Order uses Payment
CardPayment implements Payment
package Shop: Order, LineItem, Coupon
```
````

**Classes.** `Name: member, member` declares a class (a name alone on a
line is a class with no members). Members are written as in UML: `+`
public, `-` private, `#` protected, `~` package, `name: Type`,
`method(arg: Type): Type`; commas inside `( )` or `< >` stay in one member.
Fields go above a rule, methods (anything with `(`) below it. A member
starting with `static ` is underlined, with `abstract ` in italics.

| Before the name | Draws |
|---|---|
| `interface Payment` | «interface» over the name |
| `abstract Shape` | the name in italics |
| `enum Status: A, B` | «enumeration», its values in the box |
| `«entity» Order` (or `<<entity>>`) | any stereotype over the name |

**Relations.**

| Words | Symbols | Draws |
|---|---|---|
| `A has B` | `A --> B` | an association, an arrow to B |
| `A owns B` | `A *-- B` | composition: a filled diamond at A |
| `A holds B` | `A o-- B` | aggregation: a hollow diamond at A |
| `A is a B` | `B <\|-- A` | inheritance: a hollow triangle at B |
| `A implements B` | `B <\|.. A` | dashed, a hollow triangle at B |
| `A uses B` | `A ..> B` | a dependency, dashed, «use» |
| | `A -- B` | a plain line |

A multiplicity goes before the second class and is drawn at its end: `has
many` (`*`), `has one` (`1`), or written: `owns 1..*`, `has 0..1`, `holds
many`. The symbols are the ones PlantUML and Mermaid use, so a pasted
diagram mostly works as it is.

**Packages and steps.** `package Name: A, B` draws a folder around those
classes. One class per step, in the order they are first named; `· step 2`
at the end of a class line puts it in that step (two classes can share
one). A relation appears once both of its classes are shown.

### Sequence diagrams

````markdown
```sequence numbers
actor Customer
database Orders
Customer → Shop: Pay €84
Shop → Orders: insert order · 12 ms
Orders --> Shop: #4711
alt card accepted
  Shop → Payments: charge €84
  Payments --> Shop: ok · 380 ms
  Shop ->> Warehouse: pick #4711
else declined
  Payments --> Shop: declined
end
Shop --> Customer: receipt
```
````

**Parties.** `actor`, `database`, `queue`, `boundary`, `control` or
`entity` before a name draws its UML icon over the party; `participant
Name` (or a `participants:` line) only sets the order. Others appear as
they are first named.

| Line | Draws |
|---|---|
| `A → B: text` | a call: a filled arrowhead |
| `A ->> B: text` | an async message: an open arrowhead |
| `A --> B: text` | a reply: dashed |
| `A → A: text` | a call to itself |
| `· 380 ms` after the text | a timing badge |
| `note A: text` | a note on A's lifeline |
| `create B` | B's head drawn where B first takes part, not at the top |
| `destroy B` | an X that ends B's lifeline (a step of its own) |
| `alt cond` … `else cond` … `end` | a frame with its operator, its conditions and a dashed line between the branches |
| `loop`, `opt`, `par`, `critical`, `break` | the other frames (`par` branches with `else` or `and`); frames nest |

**Activation bars** need no syntax: a call opens a bar on the party it
calls, and that party's reply (`-->`) to the caller closes it. The bar grows
step by step while the call is open; calls inside it stack a second bar.
Async messages and calls to oneself open none.

`numbers` on the fence numbers the messages (`1. Pay €84`), in the steps
too. A frame appears with its first message. An `else` or `end` with no
frame before it, and a frame never closed, are `si check` problems.

### State machines

````markdown
```state
[*] → Placed
Placed: entry / reserve stock
Placed → Paid on authorised
Placed → Cancelled on timeout
Paid → Shipping on picked
state Shipping: Packed → Labelled → Handed over
Shipping → Delivered? on scanned
Delivered? → [*]: yes
Delivered? → Returned: no
Returned → Refunded on received
Cancelled → [*]
event authorised
event picked
event Labelled
event scanned
event yes
```
````

| Line | Draws |
|---|---|
| `[*] → A` | the start: a filled dot, an arrow to A |
| `A → [*]` | the end: a bullseye, in a column of its own at the right |
| `A → B on event` | a transition, labelled with its event |
| `A? → B: guard` | a choice (a name ending in `?` is a diamond); its ways out carry `[guard]` |
| `state Name: A → B → C` | a composite state: a box named Name around A, B, C. A transition *to* Name enters A; one *from* Name leaves from whichever of them is current |
| `fork A → B, C` / `join B, C → D` | the bars, as in flowcharts |
| `A: entry / text` | an action under A's name (also `exit /` and `do /`; several join with ·) |

**Steps.** Each `event name` line moves the current state along the
transition from it on that event; on a choice, name the guard (`event
yes`). Inside a composite state, a transition with no event is taken by
naming the state it goes to (`event Labelled`). An event with no
transition from the current state is a `si check` problem. Arrows that skip
a column go under the diagram instead of through the states between.

### Use case diagrams

````markdown
```usecase
actor Customer
actor Courier
system Parcel lockers: Send a parcel, Pay, Track, Pick up, Drop off
Customer → Send a parcel, Track, Pick up
Courier → Track, Drop off
Send a parcel includes Pay
Track extends Send a parcel
```
````

| Line | Draws |
|---|---|
| `actor Name` | a stick figure; the first half of the actors stand on the left, the rest on the right |
| `system Name: case, case` | a box named Name with those use cases (ellipses) in it; several systems stack |
| `Actor → case, case` | a line from the actor to each case (an actor not declared yet is one now) |
| `A includes B` / `A extends B` | a dashed arrow from A to B with «include» or «extend» |

With actors on both sides, each case sits in the column of the first actor
that uses it. One actor per step, with its cases and their lines; a case
used by nobody comes with the case it is included by or extends. A case in
no system, when the diagram has systems, is a `si check` problem.

### Entity-relationship diagrams

````markdown
```er
Customer: id PK, email UK, name
Order: id PK, customer_id FK, placed_at
LineItem: order_id PK FK, sku PK, qty
Customer 1 ── * Order: places
Order 1 ── 1..* LineItem: contains
```
````

**Entities.** `Name: attribute, attribute`; the last words `PK`, `FK`, `UK`
of an attribute are its keys, drawn on the right (a primary key is also
underlined).

**Relations.** `A 1 ── * B: label`: a multiplicity at each end, and `──`,
`--`, `—` or `-` between. The ends are crow's feet:

| End | Means | Drawn |
|---|---|---|
| `1` (or `one`) | exactly one | two bars |
| `0..1` | zero or one | a bar and a ring |
| `1..*` | one or more | a crow's foot and a bar |
| `*`, `0..*` (or `many`) | zero or more | a crow's foot and a ring |

Entities are laid out left to right by their relations, one per step; a
relation appears once both its entities are shown. A relation to an entity
that is not declared is a `si check` problem.

**AsciiDoc.** The same lines in a source block: `[source,flowchart,
direction=down]`, `[source,activity]`, `[source,class]`,
`[source,sequence,numbers]`, `[source,state]`, `[source,usecase]` or
`[source,er]`, between `----` lines.

```asciidoc
[source,activity,title="Packing"]
----
Start → Order picked
fork Order picked → Print label, Wrap items
join Print label, Wrap items → Seal parcel
----
```

**In the Studio** (`si --web`), a diagram fence under the cursor offers a
**Diagram** view: click a box to select it, drag from one box to another to
connect them, add from the kind's palette, rename, change a shape, edit the
lines about the selection, and set the title, direction or numbers. Every
change is a change to these lines, so Undo and the Text view work as usual.

Both kinds work everywhere a §38 diagram does: a slide (a build step per
`token` step), an article or guide page (← → Play), a `type: diagram` page
(`examples/diagram/returns.md`, `examples/diagram/packing.adoc`,
`examples/diagram/model.md`, `examples/diagram/checkout.md`, `examples/diagram/lifecycle.md`,
`examples/diagram/lockers.md`, `examples/diagram/schema.adoc`), and the
picture and video exports of `si build --png --gif --mp4`. The looks are
the `.si-dg-swim`, `.si-dg-group`, `.si-dg-fork`, `.si-dg-dash`,
`.si-dg-thick`, `.si-dg-fig.is-<shape>`, `.si-dg-cls`, `.si-dg-rel`,
`.si-dg-relhead`, `.si-dg-pkg`, `.si-dg-activation`, `.si-dg-frag`,
`.si-dg-else`, `.si-dg-destroy`, `.si-dg-picon.is-<icon>`, `.si-dg-comp`,
`.si-dg-sys`, `.si-dg-uclink`, `.si-dg-ucrel`, `.si-dg-ent`, `.si-dg-erel`
and `.si-dg-crow` hooks (`si --export
css-rules`).

**In the terminal** the same diagrams are drawn with box-drawing characters
(§38): flowchart and state boxes with right-angled edges and `▶` heads (a
decision or choice marked `◇`, start `●`, end `◉`), class and entity cards
with their members under a rule and `◆` `◇` `△` `▶` at the ends of their
relations, sequence lifelines as `│`, activation bars as `┃` and messages as
`──▶` with their text over them (replies dashed, `╌╌▶`). Long names are cut
with `…` to fit the boxes; ER crow's feet show as plain line ends.

### Mermaid, PlantUML and SQL

Diagrams written elsewhere come in as these lines, and go out again, with
`si diagram`:

```bash
si diagram import checkout.mmd            # the fence on stdout
si diagram import model.puml -o model.md  # a type: diagram page
si diagram import schema.sql -o schema.md # CREATE TABLE → an er fence
si diagram export model.md --mermaid      # model-1.mmd, model-2.mmd … beside it
si diagram export model.md --plantuml -o diagrams/
```

A schema such as

```sql
CREATE TABLE customers (id SERIAL PRIMARY KEY, email TEXT UNIQUE);
CREATE TABLE orders (id BIGINT PRIMARY KEY,
  customer_id INT NOT NULL REFERENCES customers(id));
```

comes in as

````markdown
```er
customers: id: serial PK, email: text UK
orders: id: bigint PK, customer_id: int FK
customers 1 -- * orders: customer_id
```
````

| From | Reads |
|---|---|
| Mermaid (`.mmd`) | `flowchart` / `graph` (shapes, `-.->`, `==>`, `<-->`, labels, `&`, `subgraph` as a group, `@{ shape: … }`), `sequenceDiagram` (`actor`, aliases, `->>` calls, `-)` async, `-->>` replies, notes, frames, `autonumber`, `create` / `destroy`), `classDiagram` (members, `<<interface>>`, generics, relations with multiplicities, `namespace` as a package), `stateDiagram-v2` (`[*]`, `<<choice>>`, `<<fork>>` / `<<join>>`, composites, `entry /` actions), `erDiagram` (crow's feet, attributes with their keys) |
| PlantUML (`.puml`) | sequence, class (`package` too), activity (`start`, `:action;`, `if` / `else`, `while`, `repeat`, `fork`, `\|lanes\|`, `partition`; also the older `(*) -->` arrows), use case (`actor`, `(case)`, `rectangle` as the system, `<<include>>` / `<<extend>>`), state, entity (IE) diagrams |
| SQL (`.sql`) | `CREATE TABLE` columns, types, `PRIMARY KEY`, `UNIQUE`, `REFERENCES` and `FOREIGN KEY` (in the table or by `ALTER TABLE … ADD`): a relation per foreign key, `1 -- *` (`0..1` at the parent when the key may be null, at the child when it is unique) |

Export writes flowchart, activity, class, sequence, state, usecase and er
fences (Mermaid has no activity or use case diagram: both are written as a
flowchart). Every line si cannot read, and everything the other format
cannot say, is named on stderr and left out, never lost in silence: styles
and notes coming in; build steps (`token`, `event`, `· step N`), lanes and
shapes in PlantUML's activity arrows, party icons other than `actor` in
Mermaid, going out.
