# The si YouTube channel

Channel: [@si-simple-ideas](https://www.youtube.com/@si-simple-ideas)
(`https://www.youtube.com/channel/UCYTHWD7xdqFH1a9qAmF-ffA`).

Every video is a `type: demo` script (RULES §27), filmed by si itself with
the Kokoro voice, so a new release can re-film it in minutes. The intro
series reuses the scripts in `docs/demos/`; the Sunday features live here.

## Film one

```bash
cd docs/youtube        # or docs/demos for the intro series
si demo test flash-cards.md                       # the checks alone, quick
si demo run flash-cards.md -o ~/Downloads/si-youtube/videos/sunday-01-flash-cards \
  --with captions,chapters,subtitles
```

Upload `<name>.mp4` (or `<name>.captions.mp4` with the captions burnt in),
add `<name>.srt` as subtitles, paste `chapters.txt` at the end of the
description, and schedule it for Sunday 10:00.

## Intro series (publish first, all at once)

| # | Video | Script |
|---|---|---|
| 0 | Introducing Simple Ideas: a tour of simple-ideas.org (the channel trailer) | `docs/youtube/introducing-si.md` |
| 1 | Getting started: a deck from the command line to the room | `docs/demos/decks.md` |
| 2 | Presenting: teleprompter, keys, drawing, breaks | `docs/demos/presenting.md` |
| 3 | The Studio: write with a live preview | `docs/demos/studio.md` |
| 4 | Mind maps in 2D and 3D | `docs/demos/mindmaps.md` |
| 5 | Themes, and a theme from your logo | `docs/demos/themes.md` |
| 6 | si in the terminal | `docs/demos/terminal.md` |

## A new feature every Sunday

| Sunday | Feature | Script |
|---|---|---|
| 2026-12-06 | Flash cards from Markdown | `flash-cards.md` |
| 2026-12-13 | Read Markdown and AsciiDoc in the terminal (`si view`) | to write |
| 2026-12-20 | Tasks and time from the command line (`si task`) | to write |
| 2026-12-27 | Animated charts from a Markdown table | to write |
| 2027-01-03 | Kanban, gantt and sequence diagrams that move | to write |
| 2027-01-10 | Code windows and code shows | to write |
| 2027-01-17 | A course from a folder of Markdown | to write |
| 2027-01-24 | Live polls and questions from the audience | to write |
| 2027-01-31 | A narrated video of your web app from one script | `docs/demos/webdemos.md` |
| 2027-02-07 | Video edits written as lines | to write |
| 2027-02-14 | Status boards from checklists | to write |
| 2027-02-21 | Timelines and infographics | to write |

## Description template

```
<one sentence: what the feature does>

<the commands shown, one per line>

Chapters:
<chapters.txt>

Install: https://simple-ideas.org/download.html
Docs: https://simple-ideas.org
Source: https://github.com/felipeg48/simple-ideas

#markdown #presentations #opensource
```
