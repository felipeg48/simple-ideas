---
title: Decks
description: Talks that fill any screen, written in Markdown: layouts, build steps, animated canvases, a teleprompter, a remote on your phone, live polls and questions from the room.
---

# Decks

A talk is a Markdown file cut into slides by `---` lines. Every slide reflows
to the screen it is on, from a phone to a 4K projector, and `si` gives you
everything you need on the day: a teleprompter, a remote on your phone, and
the room voting on theirs.

```bash
si new talk --type deck       # talk.md, a starter deck
si play talk.md --open        # present it, live reload: p opens the teleprompter
si build talk.md -o html/     # one self-contained HTML file, ready to send
```

<!-- si-video: decks -->

<!-- embed: ../live/showcase.md 1-4 -->

**See it move:** [Transitions](transitions.md) (cube, flip, iris, portal,
morph and more), [Build animations](animations.md) (typing, counting, 3D
carousels, split-flap) and [Motion](motion.md) (canvases that change state,
scenes, racing charts), each with a deck you can click through.

## Write it in Markdown

```markdown
---
title: The Thursday Promise
---

# The Thursday Promise

How one order crosses five teams and still arrives on time.

---

## One promise, ==five hand-offs==

- The shop promises **Thursday** the moment the customer pays
- Payments, warehouse and courier each own one hand-off

Notes: (1 min)
Every order you place carries a promise: Thursday.
```

## Layouts

One line on a slide picks its layout; on a phone or a portrait screen the
columns stack by themselves.

<div class="dk-grid">
<figure><img src="img/decks/two-col.jpg" alt="Two columns: before and after" loading="lazy"><figcaption><code>layout: two-col</code></figcaption></figure>
<figure><img src="img/decks/split.jpg" alt="Text beside code" loading="lazy"><figcaption><code>layout: split</code>, text beside code</figcaption></figure>
<figure><img src="img/decks/big-number.jpg" alt="A big number" loading="lazy"><figcaption><code>layout: big-number</code></figcaption></figure>
<figure><img src="img/decks/quote.jpg" alt="A quote" loading="lazy"><figcaption><code>layout: quote</code></figcaption></figure>
<figure><img src="img/decks/image.jpg" alt="A full-bleed picture" loading="lazy"><figcaption><code>layout: image</code>, or <code>background:</code></figcaption></figure>
<figure><img src="img/decks/cards.jpg" alt="Three cards" loading="lazy"><figcaption><code>cards: 3</code></figcaption></figure>
</div>

## Pictures that move

One SVG canvas can change state slide after slide: parts appear, fail,
recover and travel as the story goes, and `si` animates every change.

<div class="dk-grid dk-3">
<figure><img src="img/decks/canvas-1.jpg" alt="The order is placed" loading="lazy"><figcaption><code>svg: journey.svg placed</code></figcaption></figure>
<figure><img src="img/decks/canvas-2.jpg" alt="The payment is declined, then paid" loading="lazy"><figcaption><code>+declined</code>, then <code>+paid</code></figcaption></figure>
<figure><img src="img/decks/canvas-3.jpg" alt="The parcel is delivered" loading="lazy"><figcaption><code>+delivered</code></figcaption></figure>
</div>

Or draw it in text: a `stage` flow, a Mermaid diagram, a mind map on a slide.

<div class="dk-grid dk-3">
<figure><img src="img/decks/stage.jpg" alt="A stage flow with a moving dot" loading="lazy"><figcaption><code>```stage</code></figcaption></figure>
<figure><img src="img/decks/mermaid.jpg" alt="A Mermaid flowchart" loading="lazy"><figcaption><code>```mermaid</code></figcaption></figure>
<figure><img src="img/decks/mindmap.jpg" alt="A mind map on a slide" loading="lazy"><figcaption><code>```mindmap</code></figcaption></figure>
</div>

`<!-- step -->` reveals the next block on a click, and `transition:` picks
fade, slide or zoom.

`transition: morph` moves anything two slides share: the same heading, the
same picture, the same words, or a block you name with `<!-- id: -->`. It
glides from its old place and size to the new one; the rest fades.

<div class="dk-grid">
<figure><img src="img/decks/morph-before.jpg" alt="A slide with a heading and a list" loading="lazy"><figcaption>Slide 2: the last line is one item in a list</figcaption></figure>
<figure><img src="img/decks/morph-after.jpg" alt="The same heading and line, centred" loading="lazy"><figcaption>Slide 3, <code>transition: morph</code>: the heading and the line glide to the middle</figcaption></figure>
</div>

## While you present

<!-- si-video: presenting -->

Every deck si builds answers these keys, in `si play` or opened from a file.

<div class="dk-grid">
<figure><img src="img/decks/overview.jpg" alt="The overview: every slide, one column per section" loading="lazy"><figcaption><kbd>o</kbd> <b>Overview</b>: the whole talk, one column per section; arrows move, Enter opens</figcaption></figure>
<figure><img src="img/decks/find.jpg" alt="Find: slides matching retry" loading="lazy"><figcaption><kbd>/</kbd> <b>Find</b>: type a word, or a number to jump to that slide</figcaption></figure>
<figure><img src="img/decks/draw.jpg" alt="A ring and an underline drawn on a slide" loading="lazy"><figcaption><kbd>a</kbd> <b>Draw</b>: drag, or hold <kbd>⌥ Option</kbd> and move, so one finger on the trackpad draws; <kbd>c</kbd> colour, <kbd>z</kbd> undo, <kbd>x</kbd> clear, <kbd>b</kbd> a board: white, chalk black or blueprint, on graph, dot or ruled paper; Copy pastes it anywhere</figcaption></figure>
<figure><img src="img/decks/timer.jpg" alt="A break timer counting down" loading="lazy"><figcaption><kbd>t</kbd> <b>Break timer</b>: pick the minutes, project the countdown</figcaption></figure>
<figure><img src="img/decks/autoplay.jpg" alt="The title slide with its notes as a caption and the auto-play bar" loading="lazy"><figcaption><kbd>v</kbd> <b>Auto-play</b>: the deck reads its notes aloud, with captions, and moves on at each <code>[CLICK]</code>; any key takes over</figcaption></figure>
</div>

**The board.** In draw mode, <kbd>b</kbd> puts a board over the slides:
<kbd>B</kbd> picks the paper, <kbd>g</kbd> the pattern, and **Copy** puts a
picture of it on the clipboard to paste into a chat, a doc or a ticket
(**PNG** saves one). The ink stays on the board as the slides move. [Draw and the board →](draw.md)

<div class="dk-grid">
<figure><img src="img/decks/board-white.jpg" alt="Three boxes joined by arrows, the middle one ringed in red, on a white board with graph paper" loading="lazy"><figcaption><b>Whiteboard</b> on graph paper</figcaption></figure>
<figure><img src="img/decks/board-black.jpg" alt="The same sketch in yellow, pink and green chalk on a blackboard" loading="lazy"><figcaption><b>Blackboard</b>: the pens turn to chalk</figcaption></figure>
<figure><img src="img/decks/board-blue.jpg" alt="The same sketch in white on a blue blueprint grid" loading="lazy"><figcaption><b>Blueprint</b>: white lines on a light grid</figcaption></figure>
</div>

**The deck presents itself.** Auto-play reads each slide's `Notes:` in the
deck's voice (Kokoro `af_heart` under `si play`, `voice:` and
`voices: Ada=af_heart, Ravi=am_michael` to choose) and advances where the
script says `[CLICK]`: a kiosk, a rehearsal to listen to, a talk to send.
`si build talk.md --autoplay` puts the voice beside the page, and
`si build talk.md --mp4 --voice kokoro` films it narrated.

<kbd>d</kbd> light or dark · <kbd>f</kbd> full screen · <kbd>?</kbd> every key.
Any key can be changed in `si.conf` (`keys.draw: w`), and the key that draws
with the cursor too (`draw.hold: shift`). `ui.lang: es` puts the buttons, the
help and the teleprompter in Spanish (a deck with `lang: es` does it alone).

## The teleprompter

<kbd>p</kbd> opens it in a second window: your `Notes:` script in large type,
`[CLICK]` cues where you advance, auto-scroll at your pace (`+` / `-`) or
Fit time (<kbd>k</kbd>: the speed that ends the script as the slide's
`Notes: (N min)` run out),
Focus (<kbd>f</kbd> cycles four looks for the line you are reading: dim the rest,
blur the rest, a studio prompter in light type on black with cue arrows, or the
line itself in colour with what you have read in grey), mirror for teleprompter glass, the clock for this slide and the whole talk, and the slide
now and next.

![The teleprompter with two speakers' parts](img/decks/teleprompter.jpg)

**Two presenters?** `speakers: Ada, Ravi` in front matter and `Notes[Ravi]:`
for his part: each opens a teleprompter for their own script, sees the other's
lines as cues and a banner when the turn passes, as in the picture above.

**Record your talk.** **● Record** in the teleprompter keeps your voice and
when each slide began, beside your talk. Then:

```bash
si build talk.md --narration latest   # talk.mp4: the deck, paced and voiced as you gave it
si rehearse talk.md                   # per slide: time planned, time spoken, words per minute
```

## Present from your phone

```bash
si play talk.md --remote --https
```

The laptop projects; your phone is the **clicker**, a tablet on the lectern
the **teleprompter**, and a tablet with a pen a **draw pad**. Press <kbd>q</kbd>
on the deck for their codes. [Presenting →](remote.md)

<div class="dk-grid dk-phones">
<figure><img src="img/decks/clicker.jpg" alt="The phone clicker: Prev and a big Next" loading="lazy"><figcaption>The clicker on a phone</figcaption></figure>
<figure><img src="img/decks/tablet.jpg" alt="The teleprompter on a tablet" loading="lazy"><figcaption>The teleprompter on a tablet</figcaption></figure>
</div>

## Your audience: polls and questions

```bash
si play talk.md --audience     # the room, in the room
si play talk.md --tunnel       # the room, on a video call
```

**Follow along.** Put the audience code on your first slide; everyone who
scans it sees your slides on their phone as you present, never your notes.

![A title slide with the audience QR code](img/decks/qr.jpg)

```md
<!-- qr: audience · caption=Follow along on your phone -->
```

**Live polls.** A slide asks, the phones turn the options into buttons, and
the bars grow on the projected slide. `· hidden` keeps them for your next
click, so the first votes do not sway the rest.

<div class="dk-grid dk-wide">
<figure><img src="img/decks/poll.jpg" alt="Poll results on the projected slide" loading="lazy"><figcaption>On the screen</figcaption></figure>
<figure><img src="img/decks/phone-poll.jpg" alt="The same poll on a phone" loading="lazy"><figcaption>On a phone</figcaption></figure>
</div>

```md
<!-- poll: first-habit · Follow one order end to end · Retry once · Lend people · hidden -->
```

**Word clouds.** Each phone sends a few words; the most given word is the
largest. Your teleprompter can hide any word from the screen.

<div class="dk-grid dk-wide">
<figure><img src="img/decks/cloud.jpg" alt="A word cloud on the projected slide" loading="lazy"><figcaption>On the screen</figcaption></figure>
<figure><img src="img/decks/phone-cloud.jpg" alt="The word box on a phone" loading="lazy"><figcaption>On a phone</figcaption></figure>
</div>

```md
<!-- cloud: late -->
```

**Questions.** Every phone has *Ask a question*. Questions reach only you, in
the teleprompter's **Q&A** tab; *Show on screen* puts one on the slide.

<div class="dk-grid dk-3">
<figure><img src="img/decks/phone-ask.jpg" alt="Asking a question on a phone" loading="lazy"><figcaption>Asked on a phone</figcaption></figure>
<figure><img src="img/decks/qa-tab.jpg" alt="The Q&A tab in the teleprompter" loading="lazy"><figcaption>In your Q&A tab</figcaption></figure>
<figure><img src="img/decks/qa-screen.jpg" alt="The question shown on the slide" loading="lazy"><figcaption>On the screen</figcaption></figure>
</div>

[Try it, as the room does](audience-demo.md) · [Audience →](audience.md)

## A talk that sets itself up

A talk that shows something live can set it up itself. Front matter
`setup:` (must finish) and `start:` (keeps running) run in the order
written, before the first page; `stop:` and `cleanup:` run when you stop:

```markdown
---
title: The orders broker, live
setup:   mkdir -p .live && echo 3 > .live/orders
start:   sh broker.sh as broker · wait for "ready"
stop:    echo "draining" > .live/state
cleanup: rm -rf .live
---
```

`si play` shows a **getting ready** page with each step while they run, then
the talk; the broker keeps running while you present (its log is in
`$SI_RUN_LOGS` in the terminal drawer), and Ctrl-C stops it and cleans up.
`si build` never runs them. A line can name a pinned script instead of a
command: `setup: github:acme/ops@v1.4/install-broker.sh`.

The talk itself can come from a repo or a URL, fetched once at its pin and
asked about once:

```bash
si play github:acme/talks@v2.1/orders/talk.md
si build github:acme/talks@v2.1/orders/ --trust     # CI
si play "https://example.com/talk.md · sha256 9f2a…"
```

Example: `examples/live/talk.md`.

## The presenter's workbench

<!-- si-video: workbench -->

Under `si play` the deck is also a workbench, on your own machine only:
<kbd>`</kbd> opens a drawer of real shells under the slides (tabs, a text
size per tab, a height you drag, minimise and maximise); a tools bar on its
right holds the `runbook:` and `demos:` commands, one click to run, and
Viewer tabs that read, follow and edit files; <kbd>w</kbd> opens web pages
(`browser:` links) in windows over the slides, each moved, resized and
zoomed on its own, with back and forward. Save the deck and all of it comes
back after the reload, the shells still running. Full list: [14. Presenting](../rules/14-presenting-keys-touch-overview-print.md).

## Share it

```bash
si build talk.md -o html/            # one HTML file: open it anywhere, offline
si build talk.md --pdf               # a PDF of every slide
si build talk.md --handout           # a handout for the room: slides, or =lines, =points, =notes
si build talk.md --mp4               # a video of every slide, with the real motion
si publish talk.md --to linkedin     # a document post people swipe through (a dry run first)
```

In a terminal, over SSH: `si play talk.md --terminal`
([Terminal](terminal.md)). In a window with a live preview: the
[Studio](studio.md).

<!-- si-deps: chrome ffmpeg cloudflared tailscale gh -->

## The rules

- [3. Slides and headings](../rules/03-slides-and-headings.md)
- [5. Layouts and columns](../rules/05-layouts-and-columns.md)
- [9. Build steps](../rules/09-build-steps.md)
- [10. Animated SVG canvases](../rules/10-animated-svg-canvases.md)
- [11. Speaker notes and the teleprompter](../rules/11-speaker-notes-and-the-teleprompter.md)
- [14. Presenting: keys, touch, overview, print](../rules/14-presenting-keys-touch-overview-print.md)

<style>
.dk-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,18em),1fr));gap:1.2em;margin:1.2em 0}
.dk-grid.dk-3{grid-template-columns:repeat(auto-fit,minmax(min(100%,14em),1fr))}
.dk-grid.dk-wide{grid-template-columns:minmax(0,2.6fr) minmax(0,1fr);align-items:start}
.dk-grid.dk-phones{grid-template-columns:minmax(0,1fr) minmax(0,1.6fr);align-items:start}
@container (max-width:40em){.dk-grid.dk-wide,.dk-grid.dk-phones{grid-template-columns:1fr}}
@media (max-width:40em){.dk-grid.dk-wide,.dk-grid.dk-phones{grid-template-columns:1fr}}
.dk-grid figure{margin:0}
.dk-wide figure:last-child img,.dk-phones figure:first-child img,.dk-3 img[src*="phone-"]{max-width:16em;margin-inline:auto}
.dk-grid img{display:block;width:100%;height:auto;border:1px solid var(--si-line);border-radius:var(--si-radius);box-shadow:0 .4em 1.2em -.6em rgb(0 0 0 / .25)}
.dk-grid figcaption{font-size:.85em;color:var(--si-muted);margin-top:.5em;line-height:1.45}
kbd{font-family:var(--si-font-mono);font-size:.85em;padding:.05em .4em;border:1px solid var(--si-line);border-bottom-width:2px;border-radius:.3em;background:var(--si-surface)}
</style>
