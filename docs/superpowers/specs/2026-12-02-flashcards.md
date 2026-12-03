# Flash cards: `type: flashcard` and the ```flashcard fence

Decided with the founder on 2026-12-01 (every phase approved; the default look
is **lined**) and started on 2026-12-02. Design mockup:
`2026-12-01-flashcards-design.html`.

## Goal

Cards to learn from, written in Markdown: a page to study a set alone
(spaced repetition, a grid of the set, a pomodoro timer, printable cards), and
the same cards on slides, where turning a card is a build step the clicker,
the teleprompter and `[CLICK]` count.

## The file

```markdown
---
type: flashcard
title: Postgres timeouts
look: lined            # lined (default) | grid | tile | sticky | chalk | blueprint
shuffle: on
pomodoro: 25/5         # focus/break minutes; off to hide
---

# Postgres timeouts

Text before the first card is the page's intro.

## What does `statement_timeout` cancel?
?
Any single query that runs longer than the limit.

## Give the reporting role a 30-second limit · look=tile · tag=Command
?
```sql
ALTER ROLE reporting SET statement_timeout = '30s';
```

## Fill the gaps
Set {{timeouts}} per {{role}}, not per cluster.
```

- One card per `##`. The heading is the front; lines under it before the `?`
  line are more front. A line with only `?` splits the front from the back.
- ` · look=… · tag=…` at the end of a heading set that card's look and its
  small label.
- A card with `{{gap}}` and no `?` is a **cloze** card: the gaps fill one at a
  time.
- `==text==` on a back is highlighted.

## On slides

- ```` ```flashcard look=tile button="Show answer" ```` holds one card
  (front, `?`, back) or several `##` cards. Each turn, and each cloze gap, is
  one build step.
- `<!-- layout: flashcard -->` makes the card fill the slide.
- `<!-- flashcard: cards.md#3 -->` puts card 3 of a flash card page here, so a
  deck and the study page share one source (also in documents).

## The study page

- One card at a time: Space or a click turns it. Keys 1–4 (or the buttons)
  rate it Again, Hard, Good, Easy.
- Spaced repetition: an SM-2-like schedule kept in localStorage per page and
  card. Cards due (and new ones) come first. Again brings the card back three
  cards later in the same session.
- `G` (or the button) switches to a grid of the whole set, with Turn all and
  Shuffle. `shuffle: on` mixes the order each visit.
- `pomodoro: 25/5`: focus minutes, then a break. After four rounds the break
  is 15 minutes. Cards are dimmed during a break. `off` hides it.
- Printing (`si build cards.md --pdf` or the browser): sheets of 8 cards,
  fronts then backs, the backs' columns swapped so they line up on long-edge
  double-sided paper, with dashed cut lines.

## Looks

lined (default), grid, tile follow the theme and dark mode; sticky, chalk,
blueprint keep their own colours.

## Phases

1. **Phase 1 (DONE v4.9.0):** the page, study mode, the fence, reuse, the
   full-slide layout, the turn and gaps as build steps, printing.
2. **Phase 2 (DONE v4.10.0):** the audience guesses first (`si play --audience` polls), read
   aloud with the voice engines, Anki TSV export/import, `si flashcard from
   talk.md` (drafts from `Points:`), a flash card page as a course lesson.
3. **Later (DONE v4.11.0):** terminal study, image or canvas fronts, `--mp4` reels.
