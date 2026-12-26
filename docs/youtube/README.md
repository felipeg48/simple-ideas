# The si YouTube channel

Channel: [@si-simple-ideas](https://www.youtube.com/@si-simple-ideas)
(`https://www.youtube.com/channel/UCYTHWD7xdqFH1a9qAmF-ffA`).

Every video is a `type: demo` script (RULES §27), filmed by si itself with
the Kokoro voice, so a new release can re-film it in minutes. The intro
series reuses the scripts in `docs/demos/`; the Sunday features live here.

## Every video is a loop

Each video opens and closes on the same promise, so it comes back to where
it started:

```yaml
intro: This is how `si` helps you study with flash cards · One Markdown file, a deck of cards
outro: This is how `si` helps you study with flash cards · Free and open source
logo: ../brand/mark.svg
url: https://simple-ideas.org
```

and the last `Say:` line says the promise out loud ("This is how si helps
you study with flash cards."). Write `si` as `` `si` `` on every card (the
`intro:`, `outro:`, `## feature` titles and `What it does:` lines): it is
drawn in the accent blue, and chapter titles drop the backticks.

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

## Getting started, the long series (YouTube only, not Shorts)

About ten minutes each, always narrated by Kokoro `af_heart`. Each is a
`type: demo` script whose `app:` is a deck: the slides explain, and si
play's terminal drawer and browser windows (`embed-terminal`,
`embed-browser`) show the real commands over them. Film with
`SI_OPERATOR_TOKEN=film` so `si serve` prints no token.

| # | Video | Script |
|---|---|---|
| 1 | What Simple Ideas is, how to install it, and your first slides | `series/01-getting-started.md` (deck `series/01-getting-started/slides.md`) |
| 2 | A class with motion, built live: install Python, run programs, `si serve`, `si build` | `series/02-python-class.md` (deck and the class's start in `series/02-python-class/`) |

```bash
cd docs/youtube/series
SI_OPERATOR_TOKEN=film si demo run 01-getting-started.md \
  -o ~/Downloads/si-youtube/videos/series-01-getting-started --with captions,chapters,subtitles
```

## A new feature every Sunday

Every feature, a deck episode every other week. Script: `docs/youtube/<slug>.md`
unless another is named.

| Sunday | Feature | Script |
|---|---|---|
| 2026-12-06 | Flash cards from Markdown | `flash-cards.md` |
| 2026-12-13 | Deck: slide transitions, from cube to portal | to write |
| 2026-12-20 | Read Markdown and AsciiDoc in the terminal (`si view`) | to write |
| 2026-12-27 | Deck: build animations (type, count, reorder, focus) | to write |
| 2027-01-03 | Tasks and time from the command line (`si task`) | to write |
| 2027-01-10 | Deck: the teleprompter and the presenter keys | `docs/demos/presenting.md` |
| 2027-01-17 | Animated charts from a Markdown table | to write |
| 2027-01-24 | Deck: draw on the slides, and the board | to write |
| 2027-01-31 | Kanban, gantt and sequence diagrams that move | to write |
| 2027-02-07 | Deck: your phone as clicker and teleprompter | to write |
| 2027-02-14 | Code windows and code shows | to write |
| 2027-02-21 | Deck: live polls, questions and word clouds | to write |
| 2027-02-28 | Mind maps in 2D | `docs/demos/mindmaps.md` |
| 2027-03-07 | Deck: themes, and a theme from your logo | `docs/demos/themes.md` |
| 2027-03-14 | Mind maps in 3D | to write |
| 2027-03-21 | Deck: a canvas that changes step by step | to write |
| 2027-03-28 | Articles | to write |
| 2027-04-04 | Deck: auto-play reads your notes aloud | to write |
| 2027-04-11 | Tutorials and guides | to write |
| 2027-04-18 | Deck: record your talk, and rehearse | to write |
| 2027-04-25 | Books: PDF, EPUB and Word from one folder | to write |
| 2027-05-02 | Deck: handouts and PDF | to write |
| 2027-05-09 | A course from a folder of Markdown | to write |
| 2027-05-16 | Deck: two presenters, one teleprompter each | to write |
| 2027-05-23 | Timelines | to write |
| 2027-05-30 | Deck: scenes, objects that move | to write |
| 2027-06-06 | Infographics | to write |
| 2027-06-13 | Deck: a talk as MP4 and GIF | to write |
| 2027-06-20 | Architecture pages | to write |
| 2027-06-27 | Deck: from PowerPoint or reveal.js (`si migrate`) | to write |
| 2027-07-04 | Status boards from checklists | to write |
| 2027-07-11 | Deck: a live terminal inside the slides | to write |
| 2027-07-18 | A narrated video of your web app from one script | `docs/demos/webdemos.md` |
| 2027-07-25 | Deck: write it in the Studio | `docs/demos/studio.md` |
| 2027-08-01 | Video edits written as lines | to write |
| 2027-08-08 | Deck: present in the terminal | `docs/demos/terminal.md` |
| 2027-08-15 | The video player | to write |
| 2027-08-22 | Deck: publish to LinkedIn | to write |
| 2027-08-29 | A website from Markdown | to write |
| 2027-09-05 | Deck: Mermaid and stage diagrams | to write |
| 2027-09-12 | QR codes | to write |
| 2027-09-19 | Sandbox labs and classes | to write |
| 2027-09-26 | Your own voice: `si voice clone` | to write |
| 2027-10-03 | AI agents: the si skill and `si mcp` | to write |
| 2027-10-10 | si Studio for the Mac | to write |

## A Short every Wednesday

Each Sunday feature also gets a Short: `docs/youtube/shorts/<slug>.md`,
filmed in a phone-shaped viewport, 20 to 45 s, one thing shown, nothing else.
YouTube makes any vertical or square upload of 3 minutes or less a Short and
plays it in a loop, so the script is a loop too:

- the first line: "Did you know that with Simple Ideas you can <feature>?"
- the middle: the one thing, shown, in two or three short `Say:` lines
- the last line: "Easy, right? So, did you know that with Simple Ideas you can…"
  which runs straight back into the first line as the Short starts again.

Film it at the phone size; `finish.sh` scales the clip to 1080×1760 and
adds the band at the bottom: the si logo and https://simple-ideas.org
(si films at 2× and scales down to the viewport, so the text stays sharp):

```bash
cd docs/youtube/shorts
si demo run flash-cards.md -o ~/Downloads/si-youtube/videos/short-01-flash-cards --with clips,subtitles
./finish.sh <out>/<feature>.mp4 <out>/flash-cards-short.mp4
```

(`viewport: 540x880` in the script.) No intro or outro cards (they break the loop) and one feature only (no
chapters in Shorts). Title: `<the feature> in 30 seconds #Shorts`; the
description points to the Sunday video (links in a Short's description
cannot be clicked, so name it).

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
