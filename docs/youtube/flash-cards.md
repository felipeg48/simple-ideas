---
type: demo
title: Flash cards from Markdown
app: http://127.0.0.1:7396
viewport: 1440x900
timeout: 20s
voice: kokoro:af_heart
pronounce: si = ess eye; Anki = an-key
intro: This is how `si` helps you study with flash cards · One Markdown file, a deck of cards
outro: This is how `si` helps you study with flash cards · Free and open source
logo: ../brand/mark.svg
url: https://simple-ideas.org
setup: rm -rf cards && mkdir cards && cp ../../examples/flashcard/timeouts.md ../../examples/flashcard/waits.svg cards/
---

# Flash cards from Markdown

One Markdown file becomes a deck of flash cards you study with spaced
repetition: in the browser, in the terminal, or in Anki.

## Write the cards

What it does: each heading is a card, a question mark starts its back.

Say: A flash card page is one Markdown file. Each heading is the front of a card.
- terminal "si" · window=mac theme=night backdrop=graphite
- run "clear; sed -n '1,26p' cards/timeouts.md" · wait
- expect output "type: flashcard"
- note "The front" at line "## What does"
- wait 2s

Say: A line with a question mark starts the back. Two equals signs highlight what matters.
- note "The back" at line "Any single statement"
- wait 3s

## Study with spaced repetition

What it does: turn a card, say how well you knew it, and the ones you missed come back first.

Say: Play serves it as a study page.
- terminal "play" · window=mac theme=night backdrop=graphite
- run "si play cards/timeouts.md --addr 127.0.0.1:7396"
- wait for output "serving"
- browser
- go /timeouts.html
- expect text "Postgres timeouts"
- wait 2s

Say: Turn the card, then say how well you knew it. Good sends it a few days away.
- press Space
- wait 2500ms
- press 3
- wait 2s

Say: Again keeps it close. The cards you miss come back first.
- press Space
- wait 2500ms
- press 1
- wait 2s

Say: Grid shows every card at once, and Turn all shows every answer.
- click "Grid"
- wait 2s
- click "Turn all"
- wait 3s

## Study in the terminal

What it does: the same cards and the same schedule, without a browser.

Say: The same cards study in the terminal, on a server, or over SSH.
- terminal "si"
- run "clear; si play cards/timeouts.md --terminal"
- wait 4s
- press Space
- wait 2500ms
- press 3
- wait 2s
- press q
- wait 1s

## Take them to Anki

What it does: one command writes Anki's plain-text notes, and another reads them back.

Say: And one command exports the cards for Anki. This is how si helps you study with flash cards.
- terminal "si"
- run "clear; si flashcard export cards/timeouts.md -o - | head -6" · wait
- expect output "#separator:tab"
- note "Ready for File, Import" at line "#separator:tab"
- wait 3s
