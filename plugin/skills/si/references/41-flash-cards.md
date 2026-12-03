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
and `[CLICK]` (§11) count them. `look=` sets the look; `button="Show the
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

**The room guesses first.** ` · guess=Once|Twice|Never` on a card's heading
(or `guess="…"` on a one-card fence) gives the card 2 to 6 choices. Under
`si play --audience` (§11) the room votes on their phones while the front
is up; the click that turns the card shows the answer and the votes
together. A built deck shows the choices as a list.

````markdown
```flashcard look=tile button="Show the rule" guess="Retry at once|Retry once, later|Tell the customer"
A payment times out. What does checkout do now?
?
Retry **once**, thirty seconds later, with the ==same idempotency key==.
```
````

**Read aloud.** On the page, **R** (or Read aloud) reads each side as it
comes up, the front, then the answer when the card turns, and a gap not
opened yet as "blank". `si play` reads with the page's voice (`voice:`, the
same voices as §26); a built page uses the browser's own voice.

**In a course** (§28) a flash card page is a lesson of the kind *Flash
cards*: half a minute a card, done once the set has been studied through.

**Anki and drafts.**

```bash
si flashcard from talk.md            # talk.cards.md: a card per slide with Points:, the title as the front
si flashcard export cards.md         # cards.anki.txt: Anki's File > Import (Basic and Cloze notes, tags)
si flashcard import notes.txt -o cards.md --title "Postgres timeouts"
```

`from` is a draft: every slide with `Points:` gives a card (slides built
over several with the same title give one), its title on the front and its
points on the back; turn each heading into a question. `export` writes the
cards as Anki's "Notes in Plain Text" (HTML fields, each gap of a cloze card
its own `{{c1::…}}`, a card's tag as its Anki tag). `import` reads that file,
or any tab-separated front/back file, into a `type: flashcard` page.

**Pictures and canvases on a card.** A card's front or back takes a
picture (`![Route 7](route.png)`) or a canvas in one of its states (§10):
`<!-- svg: waits.svg +lock -->` on its own line draws `waits.svg` with the
`lock` state on, from the card file's folder, so a card can ask about a part
of a diagram. The picture fills the card's width.

````markdown
## Which limit ends the part in red? · tag=Picture
<!-- svg: waits.svg +lock -->
?
`lock_timeout`. Time spent ==running== is `statement_timeout`'s.
````

**In the terminal.** `si play cards.md --terminal` studies the page in the
terminal: Space turns (a cloze card opens its next gap), 1–4 rate it on the
same schedule as the page, `s` shuffles, `a` starts over once all are done.
The schedule is kept in `~/.si/cards/`. On a deck's slides in the terminal a
card is a box whose turn is a build step, like in the browser.

**A video of the cards.** `si build cards.md --mp4` films the set: each
card's front, its turn, its back (`--dwell 2` holds each side two seconds).
`--size story` (or `portrait`, `phone`) films it 1080×1920 for a phone,
`--size square` 1080×1080; the default is 1920×1080. It needs Chrome and
ffmpeg, like any `--mp4` (§14).
