---
title: Mind maps from a list
theme: lean.css
mode: light
aspect: 16:9
transition: fade
footer: simple-ideas.org
---

# Mind maps

<!-- badge: Getting started · Part 3 -->

A list in a text file becomes a map you can explore

---

<!-- layout: two-col -->
## A list becomes a map

```markdown
# Trip to Japan

- Tokyo
  - Shibuya crossing
- Kyoto
  - Golden Pavilion
- Osaka
```

<!-- column -->

- The `#` title is the centre
- Every `-` is a topic
- Indent it, and it becomes a child

---

## What maps are good for

<!-- cards: 3 · steps · enter=pop -->

### Plan · teal
A trip, a launch, a party.

### Study · orange
A topic, a book, a whole course.

### Explain · hi
A system, a process, a team.

---

## Your first map

<p class="cmd">si new trip --type mindmap</p>

---

## Watch it grow

<p class="cmd">si serve .</p>

---

## Four layouts, one word

<!-- cards: 4 -->

### map · teal
Branches on both sides.

### right · orange
A tree that grows to the right.

### org
Top down, like a team chart.

### radial · hi
Rings around the centre.

---

## One branch per click

```mindmap steps layout=right flow=on
# Trip to Japan
- Tokyo
  - Shibuya crossing
- Kyoto
  - Golden Pavilion
- Osaka
  - Street food
- Nara
  - Deer park
```

Notes: [CLICK] Tokyo. [CLICK] Kyoto. [CLICK] Osaka. [CLICK] Nara.

---

## Now in 3D

```mindmap view=3d kind=toy
# Trip to Japan
- Tokyo
- Kyoto
- Osaka
- Nara
- Hokkaido
```

---

## Or edit it with the mouse

<!-- cards: 4 · steps · enter=pop -->

### Tab · teal
Adds a child topic.

### Enter · orange
Adds the next topic beside it.

### Drag
Moves a topic, or a whole branch.

### Tidy · hi
Puts everything back in order.

---

## Share it

<p class="cmd">si build trip.md --png --svg --pdf</p>

---

# Easy, right?

<!-- badge: Free and open source -->

simple-ideas.org
