# 41. Flash cards

`type: flashcard` (or `flashcards`) is a set of cards to learn from: one card
per `##` heading, the heading is the question, and a line with only `?`
splits it from the answer. The page shows one card at a time to study, and
the same cards go on slides, where turning a card is a build step.

````markdown
---
type: flashcard
title: Postgres timeouts
look: lined            # lined (default), grid, tile, sticky, chalk, blueprint
shuffle: on            # a new order each visit (off by default)
pomodoro: 25/5         # focus/break minutes (25/5 by default); off hides it
---

# Postgres timeouts

What the checkout database runs with.

## What does `statement_timeout` cancel?
?
Any single statement that runs longer than the limit. The server
==cancels it and hands its resources back==.

## Give the reporting role a 30-second limit · look=tile · tag=Command
?
```sql
ALTER ROLE reporting SET statement_timeout = '30s';
```

## Fill the gaps
Set {{timeouts}} per {{role}}, not per cluster.
````

- **A card:** the `##` heading and any lines under it are the front; the
  lines after `?` are the back (any Markdown: lists, code, images).
  `==text==` highlights the words that matter.
- **Options on a heading:** ` · look=tile` (that card's look) and
  ` · tag=Command` (the small label over the front, *Question* by default).
- **Cloze:** a card with `{{gaps}}` and no `?` line. Its gaps open one at a
  time.
- **Looks:** `lined` (an index card: red margin, blue rules), `grid` (graph
  paper) and `tile` (the accent colour, a dark back for code) follow the
  theme and dark mode; `sticky`, `chalk` and `blueprint` keep their own
  colours.
- Text before the first card is the page's intro.

**The page** shows one card at a time. Space or a click turns it; then
**Again**, **Hard**, **Good** or **Easy** (keys 1–4) says how well you knew
it. The next time it comes back follows a spaced-repetition schedule kept in
the browser (no server, no account): cards that are due and new ones come
first, and Again brings a card back three cards later. **G** (or Grid) shows
the whole set to turn by hand, with Shuffle and Turn all. The pomodoro timer
dims the cards during a break, and the fourth break is 15 minutes.

**Printing** the page (`si build cards.md --pdf`, or the browser's print)
gives sheets of eight cards with dashed cut lines: a sheet of fronts, then a
sheet of backs with each row's two cards swapped, so on paper printed
double-sided (turned on the long edge) every answer is behind its question.

**On slides** a ```` ```flashcard ```` fence holds one card (front, `?`,
back, no heading needed) or several `##` cards. Turning a card is one build
step, and each gap of a cloze card is one, so the clicker, the teleprompter
and `[CLICK]` (§7) count them. `look=` sets the look; `button="Show the
rule"` names the button (`button=off` hides it). A click on the card or the
button turns it too.

````markdown
## Before you go: the retry rule

```flashcard look=tile button="Show the rule"
A payment times out. What does checkout do now?
?
Retry **once**, thirty seconds later, with the ==same idempotency key==.
```

Notes: One question before the habits. What does checkout do now? [CLICK] One retry, the same key.
````

- `<!-- layout: flashcard -->` makes the slide's card fill the slide (the
  title stays as a small heading above it).
- `<!-- flashcard: timeouts.md#3 -->` puts card 3 of a flash card page here
  (`#2-4` or `#1,3` for several, no `#` for all), so a deck and its study page
  share one source. It works in documents too.
