---
type: demo
title: Flash cards in 30 seconds
app: http://127.0.0.1:7397
viewport: 540x880
timeout: 20s
voice: kokoro:af_heart
pronounce: si = ess eye
prepare: rm -rf cards && mkdir cards && cp ../../../examples/flashcard/timeouts.md ../../../examples/flashcard/waits.svg cards/
start: si play cards/timeouts.md --addr 127.0.0.1:7397 · wait for "serving"
cleanup: rm -rf cards
---

# Flash cards in 30 seconds

A YouTube Short: a loop that opens with "Did you know" and ends leading back into it.

## Study with flash cards

Say: Did you know that with Simple Ideas you can study with flash cards, written in one Markdown file?
- go /timeouts.html
- expect text "Postgres timeouts"
- wait 1s

Say: Turn the card.
- press Space
- wait 1500ms

Say: Say how well you knew it, and the ones you missed come back first.
- press 3
- wait 1s
- press Space
- wait 1s
- press 1
- wait 1s

Say: Easy, right? So, did you know that with Simple Ideas you can…
- wait 500ms
