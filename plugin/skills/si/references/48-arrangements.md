# 48. Arrangements

`<!-- arrange: NAME -->` above a list lays its items out as cards in one of
twelve arrangements. The cards start as a stack and move into place: on a
slide at its next click, in a document page when it is scrolled into view.

````markdown
## Five steps to launch

<!-- arrange: stairs -->
- Plan
- Design
- **Build**
- Test
- Ship

Notes: Five steps, [CLICK] each one a little higher than the last.
````

| Name | What it looks like |
|---|---|
| `fan` | cards spread like a hand of playing cards |
| `stairs` | each card a step up from the last: a progression |
| `spiral` | each card smaller by the golden ratio, turning inwards (a golden rectangle) |
| `iso` | flat layers stacked in an isometric view |
| `zigzag` | cards alternate up and down along a path |
| `ring` | the first item in the middle, the rest round it |
| `flip` | pages turning round their left edge, like an open book |
| `ripple` | a grid of round chips that lights up in a wave from the middle |
| `tunnel` | frames inside frames, the last item at the far end |
| `fold` | panels side by side, folded like a leaflet |
| `blinds` | tall slats side by side, turning open one after another |
| `fall` | blocks drop into rows and bounce |

**Items.** Each list item is one card: words, a picture (`![](plan.jpg)
Plan`), or both. An item written all in bold (`- **Build**`) is the
highlight, drawn in the theme's accent.

**Clicks.** The whole arrangement is one build step (one `[CLICK]` in
`Notes:`). Add `· one by one` for one click per item:

````markdown
<!-- arrange: fall · one by one -->
- Rows
- Indexes
- Plans
````

The arrangement is a box of 16:10 that reflows with the slide or page (its
sizes are fractions of the box); thumbnails, the overview, handouts and
print show the cards in place. Without JavaScript the list is a plain row
of cards. `si check` reports an unknown name, and an arrange that is not
followed by a list.
