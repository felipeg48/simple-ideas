<p align="center">
  <a href="https://simple-ideas.org/"><img src="docs/brand/mark.svg" width="88" alt="simple-ideas"></a>
</p>

<h1 align="center">simple-ideas</h1>

<p align="center"><b>Markdown in. Talks, articles, guides, books, mind maps, timelines, code shows and whole websites out.</b><br>
Fluid on every screen, one self-contained HTML file each, with a real teleprompter.</p>

<p align="center">
<a href="https://github.com/felipeg48/simple-ideas/actions/workflows/ci.yml"><img src="https://github.com/felipeg48/simple-ideas/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
<a href="https://github.com/felipeg48/simple-ideas/releases/latest"><img src="https://img.shields.io/github/v/release/felipeg48/simple-ideas?sort=semver" alt="Release"></a>
<a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/felipeg48/simple-ideas" alt="Go"></a>
<a href="https://goreportcard.com/report/github.com/felipeg48/simple-ideas"><img src="https://goreportcard.com/badge/github.com/felipeg48/simple-ideas" alt="Go Report Card"></a>
<a href="LICENSE"><img src="https://img.shields.io/github/license/felipeg48/simple-ideas" alt="License"></a>
<a href="https://buymeacoffee.com/felipeg48"><img src="https://img.shields.io/badge/Buy%20me%20a%20coffee-ffdd00?logo=buymeacoffee&logoColor=black" alt="Buy me a coffee"></a>
</p>

<p align="center">
<a href="https://simple-ideas.org/"><b>simple-ideas.org</b></a> ·
<a href="https://simple-ideas.org/examples.html">Live examples</a> ·
<a href="https://simple-ideas.org/rules/">The rules</a> ·
<a href="https://simple-ideas.org/themes.html">Themes</a> ·
<a href="FEATURES.md">Every feature</a> ·
<a href="CHANGELOG.md">Changelog</a>
</p>

![A deck in si: one canvas that changes state slide by slide](docs/screenshots/readme/canvas-declined.png)

## Install

```bash
brew install felipeg48/tap/si                    # macOS, Linux (brew upgrade si later)
brew install --cask felipeg48/tap/si-studio      # si Studio, the Mac app
sudo apt install ./simple-ideas_<version>-1_amd64.deb    # Debian, Ubuntu
sudo dnf install ./simple-ideas-<version>-1.x86_64.rpm   # Fedora, RHEL
winget install simple-ideas.si                   # Windows
scoop bucket add simple-ideas https://github.com/felipeg48/scoop-bucket; scoop install si
```

The `.deb` and `.rpm` (amd64 and arm64) are on the
[releases page](https://github.com/felipeg48/simple-ideas/releases/latest), with
**a plain binary** for every system (no Go needed):

```bash
chmod +x si_* && ./si_* selfinstall                 # macOS / Linux: asks where (~/.local/bin), checks your PATH
# Windows: .\si_*.exe selfinstall                     # %LOCALAPPDATA%\Programs\si
si selfupdate                                         # later: update in place, checksum-verified
```

**Or from source** (Go 1.26+): `go install github.com/felipeg48/simple-ideas/cmd/si@latest`,
or `make install` from a clone. On a Mac, **si Studio.app** is on the same
releases page.

**Container:** the versioned `ghcr.io/felipeg48/si:vX.Y.Z` image runs Studio
or any `si` command with a mounted workspace. See the
[container guide](docs/container-image.md).

## Thirty seconds

```bash
si new talk --type deck     # talk.md, a starter deck
si play talk.md --open      # present it, live reload; p opens the teleprompter
si build talk.md -o html/   # one self-contained HTML file, ready to send
```

```markdown
---
title: The Thursday Promise
---

# The Thursday Promise

How one order crosses five teams and still arrives on time.

---

## Payment: declined, then paid

<!-- svg: assets/journey.svg +declined -->
<!-- steps: . -declined,retry,paid -->
- 21:04: the card fails a fraud check
- 21:05: an automatic retry goes through

Notes: (1.5 min)
The order reaches payments and turns red. [CLICK] One retry later, it is paid.
```

Prefer AsciiDoc? Name the file `.adoc`: every feature works the same
([docs/asciidoc.md](docs/asciidoc.md)), and every example on the site has an
AsciiDoc tab.

## What's new in si 7

**3D models (7.0.0).** A ```` ```3d ```` fence draws the OSI layers that pull
apart, a house of white blocks and blue glass, a building with floors and
trees, or servers and databases joined by arrows, with steps you click
through. See [3D models](docs/RULES.md#47-3d-models).

**Card styles (7.1.0).** `<!-- cards: 3 · style=ticket -->` (or `### Team ·
style=glow` on one card) gives cards one of fifteen looks: outline, accent,
stacked, floating, fold, ticket, glass, glow and more.

**Arrangements (7.1.0).** `<!-- arrange: fan -->` above a list lays its
items out as cards that move from a stack into one of twelve arrangements:
a hand of cards, steps that climb, a golden spiral, a team round its lead,
falling blocks. Also in 7.1: a Rotate / Stop button on 3D models and
lighter deck controls. See [Arrangements](docs/RULES.md#48-arrangements).

## What's new in si 6

**Audiobooks (6.1.0).** `si build book/ --audio` narrates the
book's written content into a chapter-indexed M4B. Use `--chapters` for one
chapter or a range, `--split-chapters` for separate files, and `--voice` to
choose the narrator. It does not need `Notes:` or the HTML Listen feature.

**Recording in the terminal (6.9).** `si record` records the microphone
with ● REC, a level meter, a live transcript, marks and typed notes beside
your folder's files; `--notes` turns it into a transcript page whose times
play the audio, and your notes into a board of sticky notes.

**Meetings (6.0).** Record a meeting in the Studio (consent first; the
microphone only; every second kept in the browser until you save it), add
parts after a break, keep a whole course of sessions in one `--recordings`
folder, and listen to or delete them from the list. `si meeting transcribe`
turns a recording into a timestamped transcript on your own computer
(Whisper large-v3-turbo through MLX, or whisper.cpp), then an AI command you
name drafts notes, decisions, actions and open questions, each citing the
transcript lines it came from. Nothing is approved until you review it.
[Meetings →](docs/meetings.md)

## What's new in si 4

**Listen (4.4).** `feature: t2s` in a guide, book, article or site page adds
a Listen bar under the title: the page is read aloud by the browser's own
voice, and the sentence (or word, or paragraph) being read is lit.

**Delivery diagrams (4.1).** Kanban boards, gantt plans and sequence
diagrams in plain lines, animated: cards glide between columns, bars fill as
the today line moves, messages draw themselves. In decks, in documents, or as
pages of their own exported as PNG, JPG, PDF, SVG, GIF and MP4.

**Classes on your computer (4.0).** Teach a course with a `sandbox:` to a
whole class from your own machine: `si class` plans it (seats from a roster
CSV, a code and a QR code per learner), `si class start <id> --tunnel` shares
it, and each learner gets their own Docker box beside the lesson: a terminal
in it, ✓ Check run in it, its ports in their browser. They reach nothing of
your computer. The planner shows every box live; Reset gives a learner a
fresh one. [Classes →](https://simple-ideas.org/rules/37-sandbox-labs.html)

## What's new in si 3

**Books for publishers (3.41).** `si build book/ --pdf` prints a real book:
cover and title page, a contents page with page numbers, part pages,
running chapter titles and page numbers. `--docx` writes a Word document
(styles, pictures, a contents field), `--md` clean Markdown (one file and
one per chapter, pictures beside), `--rtf` and `--epub` the rest. From
Markdown or AsciiDoc chapters alike.

**3D models (7.0).** A ```` ```3d ```` fence draws lit 3D models from plain
lines: `stack The OSI model` with one `- Layer` line each, a `house` built
from `block 3x2x1 · window · door` lines, `building Town hall · floors=3
windows=4 entrance trees`, and servers, databases, routers, firewalls,
clouds and more joined by `A -> B` arrows. Steps are clicks: `explode`,
`lift Transport`, `packet A -> B`, `focus Orders`, `spin`.

**Scenes (3.39).** A ```` ```scene ```` fence moves things between blocks,
one click per line, in plain words: `parcel flies Shop → Customer`,
`token hops Shop → Payments → Courier`, `Order splits → Berlin, Lyon`,
`queue orders · Billing takes 3`, `Exchange fans out → Email, Stock`,
`Warehouse opens → Pick, Pack, Ship`, `route Depot → Stop 1 → Stop 2`,
and morph, merge, swap, assemble, scatter, drop into. One SVG in the
theme's colours; pictures of each step with `--png` / `--svg`.

**Charts and motion, finished (3.38).** `--png` / `--svg` pictures of
every chart and each of its steps, bars that fold into a donut's arcs,
3D charts in infographics, build animations that play as you scroll an
article, and jumps that play the slide's own transition.

**Motion (3.36).** Ten slide transitions the page plays itself (`cube`,
`flip`, `iris`, `wipe`, `shatter`, `depth`, `blinds`, `portal`, `glitch`,
`stack`), mirrored when you go back, and build animations that run as a step
arrives: `<!-- animate: type|words|highlight|count|draw|decode|confetti -->`
and lists that arrive in focus, dealt like cards or re-sorted
(`<!-- steps: focus|deal|reorder -->`), and six in 3D: `tilt`, a `carousel`
of cards, `explode`, `flap`, `flyin` and `orbit`. No library; reduced motion,
print and PDF show the final state.

**Decks that present themselves, demos that film themselves.** One Markdown
script drives a web app, a terminal or a deck, checks every step as a test,
and comes out as a narrated video: transitions between scenes, camera moves
(`zoom to`, `pan to`), a `spotlight` on what matters, popups like the
teleprompter, drawing with the mouse, Kokoro's voice, captions, chapters.
Decks read their own notes aloud (`v`, auto-play). The whole story:
[What's new in si 3](https://simple-ideas.org/whats-new.html).

## Watch it

Short narrated videos of si itself, filmed from scripts in
[`docs/demos/`](docs/demos) by `si demo run` on every minor release (they are
si's own end-to-end tests too). Click a picture to watch it on the site.

| | | |
|---|---|---|
| [![A deck from the command line to the room](docs/screenshots/readme/demo-decks.jpg)](https://simple-ideas.org/features/decks.html) | [![Presenting: overview, search, a break, light and dark](docs/screenshots/readme/demo-presenting.jpg)](https://simple-ideas.org/features/decks.html#while-you-present) | [![The Studio: live preview, problems as you type, a theme from a logo](docs/screenshots/readme/demo-studio.jpg)](https://simple-ideas.org/features/studio.html) |
| **Decks:** new, play, check, build, PDF | **Presenting:** keys, overview, find | **Studio:** write, check, theme |
| [![Nine themes and a theme from a logo](docs/screenshots/readme/demo-themes.jpg)](https://simple-ideas.org/themes.html) | [![Mind maps in 2D and 3D](docs/screenshots/readme/demo-mindmaps.jpg)](https://simple-ideas.org/features/mindmaps.html) | [![si in the terminal](docs/screenshots/readme/demo-terminal.jpg)](https://simple-ideas.org/features/terminal.html) |
| **Themes:** 38, community ones, and your logo's | **Mind maps:** a list, 2D, 3D | **Terminal:** slides and the Studio |

## Features

### Decks

Talks that fill any screen, from a phone to a 4K projector. Layouts, build
steps, an SVG canvas whose parts appear, fail and move slide after slide,
`stage` flow diagrams, Mermaid, highlighted code, backgrounds and video.
Present with overview (`o`), find (`/`), a break timer (`t`) and a pen (`a`;
hold ⌥ Option and the cursor draws). Film it with `--mp4`, print it with
`--pdf`, hand out `--handout`.
[Decks →](https://simple-ideas.org/features/decks.html)

<table><tr>
<td width="50%"><img src="docs/screenshots/readme/showcase-title.jpg" alt="The title slide of a deck"></td>
<td width="50%"><img src="docs/screenshots/readme/showcase-dark.jpg" alt="A canvas slide in dark mode"></td>
</tr></table>

**A real teleprompter** (`p`): your `Notes:` script in large type, auto-scroll,
Fit time (it scrolls to end with the slide's minutes), Focus (the line you
read bright, the rest dimmed), mirror, buttons in English or Spanish
(`ui.lang: es`), per-slide and total clocks with pace, previews of now and next.
**Two presenters?** `speakers: Ana, Felipe` and `Notes[Ana]:`: a teleprompter
each, with the hand-over. **Record your talk** with one button, then
`si build --narration latest` makes the narrated video and `si rehearse`
shows where you ran long. **Auto-play** (`v`): the deck presents itself,
reading its `Notes:` aloud in the deck's voice and advancing at each
`[CLICK]`; `si build --autoplay` ships the voice with the page, and
`si dist decks/ --voice kokoro:af_heart --zip` makes the folder to hand out,
and `--container` an image anyone runs: `docker run -p 8080:7070 si/decks`;
`--container --lab` turns a lab into an image with its own shell, Run
buttons and checks inside.

![The teleprompter](docs/screenshots/readme/teleprompter.jpg)

**Present from your phone** (`si play --remote --https`): your phone is the
clicker, a tablet the teleprompter or a pen pad.
**Your audience** (`--audience`): the room follows on their phones, votes in
live polls, answers in a word cloud and sends you questions; `--tunnel` does
the same on a video call. No accounts, no server in the middle.
[Presenting →](https://simple-ideas.org/features/remote.html) ·
[Audience →](https://simple-ideas.org/features/audience.html)

<p align="center"><img src="docs/screenshots/readme/audience-phone.jpg" width="300" alt="What a phone in the room shows: a poll and a word cloud"></p>

### Articles

One readable page: a lede, reading time, a contents column, code with copy
buttons, callouts, tables. `si publish` sends it to LinkedIn, dev.to,
Hashnode, Ghost or WordPress, always as a dry run first.
[Articles →](https://simple-ideas.org/features/articles.html)

![An article](docs/screenshots/readme/article.jpg)

### Guides

A folder of pages with a sidebar, breadcrumbs, Previous / Next, progress and
checked links: tutorials, labs and docs.
[Guides →](https://simple-ideas.org/features/guides.html)

![A guide](docs/screenshots/readme/guide.jpg)

### Books

Chapters and parts, a cover, numbered figures and tables, cross-references,
an index, and a one-file edition and PDF.
[Books →](https://simple-ideas.org/features/books.html)

![A book cover page](docs/screenshots/readme/book.jpg)

### Courses

Modules of readings, slides, videos, labs, instructor demos and quizzes, with
progress kept in the learner's browser, Continue, and a certificate; one
`si build` makes the website bundle, `--instructor` the teacher's edition,
`--scorm` a package for any learning platform, `--pdf` a workbook, and
`si publish --to skilljar` sends it to SkillJar (preview it first, as
learners will see it there, with `si play --skilljar course/`).
[Courses →](https://simple-ideas.org/features/courses.html)

![A course lesson with its module menu](docs/screenshots/readme/course.jpg)

### Mind Maps

A nested list becomes a map: four layouts, line and topic styles, badges,
pictures, sticky notes, code, links that drill into other maps, folding,
search and Play. In 3D too, with floors for the maps a topic links to.
[Mind Maps →](https://simple-ideas.org/features/mindmaps.html)

![A 3D mind map](docs/screenshots/readme/mindmap.jpg)

### Timelines

Eras, dates, pictures and sources on one 16:9 page: `## Era` headings become
colour bands, `### date · title` lines milestones with picture medallions. A
landscape timeline is a slide (one era per click), a portrait one a poster;
five layouts (`snake`, `line`, `vertical`, `eras` columns, picture `cards`);
`si check` verifies a rubric (`require: 20 dates, 15 images`), `si build
--png --pdf --svg` exports it.
[Timelines →](https://simple-ideas.org/features/timelines.html)

![A 30-milestone timeline on one page](docs/screenshots/readme/timeline.jpg)
### Infographics

One page of numbers that tell a story: every `##` heading is a block (a big
stat, a before/after, steps, a quote, icons) and every Markdown table of
numbers becomes a chart drawn to scale (bars, donut, line, progress). A
landscape one is a 16:9 slide you present; a portrait one a poster.
Text shrinks to fit each block; `si build --png --pdf --svg` exports both.
With `animate: build` it builds itself (numbers count up, charts grow, a
`flow` block of `A -> B` paths draws boxes and arrows and sends packets
along them) in an exact frame (`aspect: phone`, `square`, `1080x1350`), and
`si build --gif --mp4` films it.
[Infographics →](https://simple-ideas.org/features/infographics.html)

![An infographic: a web performance story on one slide](docs/screenshots/readme/infographic.jpg)

![An animated infographic: how a message travels through a broker, building itself](docs/screenshots/readme/infographic-animated.gif)

### Animated charts

A ```` ```chart ```` fence turns a Markdown table into a chart that moves:
bars, columns, a line, an area, a donut, a pie, progress bars, or solid 3D
bars, a 3D donut and a 3D funnel, all on the theme's colours. With `steps`
every number column is one click: bars grow and shrink, arcs sweep, lines
bend and the numbers count. `race` keeps the bars in order of value, so
they glide past each other quarter by quarter; charts with the same `id=`
turn bars into a donut on a click.
[Animated charts →](https://simple-ideas.org/rules/33-animated-charts.html)

![A bar chart race: late orders by cause, the road cut-off now in the lead](docs/screenshots/readme/chart-race.jpg)

### Design pages

`type: design` turns a Markdown or AsciiDoc file into a design spec that
looks like a designer made it: a status line and chips over the title, dark
code beside the drawing it makes, an image's layers, numbered steps with
their commands, a file tree and a console, in the theme, light and dark.
[Design pages →](https://simple-ideas.org/features/design.html)

### Architecture pages and status boards

`type: architecture` turns a design doc into numbered sections with leads,
cards from `` `tag` **Title** — body `` lists, notes, a flow diagram and a
row of phases. `type: status` turns a checklist into a status board: pills,
tiles, then one card per area with Done, Missing and Improve columns, every
percentage and bar counted from the lists so it cannot drift.
[Architecture →](https://simple-ideas.org/features/architecture.html) ·
[Status boards →](https://simple-ideas.org/features/status.html)

### Delivery diagrams

A board whose cards move from column to column, a plan whose bars fill as
the today line moves, a request that travels from party to party: written in
plain lines (```` ```kanban ````, ```` ```gantt ````, ```` ```sequence ````),
animated one click at a time in a deck or on scroll in a page, or a page of
their own (`type: diagram`) exported as PNG, JPG, PDF, SVG, GIF or MP4. si
works out the critical path and flags a column over its WIP limit. Flow
metrics too: cumulative flow, burndown, cycle time and throughput, revealed
day by day with the throughput, the pace and the percentiles worked out.
And UML state machines (start and end, choices, composite states),
flowcharts with a moving token (swimlanes, shapes,
groups, forks and joins, top to bottom or left to right), UML activity
diagrams, UML sequence diagrams (actors, activation bars, alt/loop
frames), use case and entity-relationship diagrams, UML class diagrams (members, kinds, composition, multiplicities,
packages), work breakdowns and story maps, all editable in the Studio's Diagram view.
[Delivery diagrams →](https://simple-ideas.org/features/diagrams.html)

### Sandbox labs

A lab can bring its own machine. `sandbox: docker:28-dind` gives each run
of the lab a Docker box with Docker inside it: the lab's files in `/lab`,
the terminal drawer's shells inside the box, ✓ Check run in it, and
`[Shop](sandbox:8080)` links to its ports. The boxes run on a Colima VM of
their own (`si sandbox host init`), unprivileged under sysbox, with none of
your folders in reach, and go when `si play` stops. A lab page gets the
drawer and a Run button on each shell block; `si class` gives a whole class
a box each (see What's new in si 4).
[Sandbox labs →](https://simple-ideas.org/rules/37-sandbox-labs.html)

### Video edits

The finishing touches of a recording, written beside it: one line per
touch, at the source's own times (`- 1:34 · bubble "Log in" · to
820,410`). Callouts in your theme (titles, bubbles, arrows, boxes,
spotlights, keys, lower thirds), blur that really removes a password, a
freeze, a zoom, cuts, speed, replaced or inserted clips and cards, new
narration, music, captions moved by the edits, and `refilm feature` to film
one feature of a demo again and splice it in. `si play edit.md` previews it
live; `si build edit.md` writes the video.
[Video edits →](https://simple-ideas.org/features/video.html)

![A recording finished from Markdown: zoomed on the total, a thought bubble, the total underlined](docs/screenshots/readme/video-edit.jpg)

### Code

Code in a window (macOS, Windows, terminal), on a backdrop, with numbered
callouts and highlighted lines; a show that morphs from one step to the next.
Export PNG, SVG, GIF or MP4 with `si code`.
[Code →](https://simple-ideas.org/features/code.html)

![A code show with a callout](docs/screenshots/readme/code.jpg)

### Website

A folder with a `_site.md` is a whole website: a top bar or sidebar menu,
pages, blog posts, talks and guides inside it, search, light and dark.
`si new mysite --type website`, then `si build` and upload.
[Website →](https://simple-ideas.org/features/website.html)

![A website built with si](docs/site/features/img/site-home.jpg)

One project, many outputs: a `structure:` block in si.conf puts each kind in
its own folder (decks in `slides/`, their PDFs in `slides/pdf/` and
`html/pdfs/`, the site in `html/`, zips in `dist/`), links rewritten, with
`si new <name> --structure` to start one.
[Project structure →](https://simple-ideas.org/rules/31-project-structure.html)

### Studio

Write, preview, rehearse and present in one window, in the browser
(`si --web .`) or as **si Studio.app** on a Mac: a live preview at any
screen size, `si check` as you type, a map editor, a code window builder,
History (git: commit, branches, pull, push) and reviews.
[Studio →](https://simple-ideas.org/features/studio.html)

![The Studio](docs/site/features/img/studio-write-light.jpg)

### Terminal

The same deck in a terminal, over SSH or in tmux: block-letter titles,
animated canvases, real pictures, a teleprompter in a second pane, and the
Studio as a keyboard app (`si --terminal .`).
[Terminal →](https://simple-ideas.org/features/terminal.html)

![A deck in the terminal](docs/site/features/img/term-title.jpg)

### QR Codes

`<!-- qr: https://… -->` on a slide or a page, or `si qr` for a PNG, JPG,
SVG or PDF with your logo in the middle, a Wi-Fi network or a contact.
[QR Codes →](https://simple-ideas.org/features/qr.html)

### Web demos

One Markdown script performs each feature of your web app the way a person
would. `si demo test` checks it (a report, JUnit for CI); `si demo run` films
it with a cursor, callouts and a narrated voice: one video with a chapter per
feature, and on request captions, subtitles, a transcript and a clip per
feature (`--with`). It can start your server in the background and type
commands into a real terminal on camera, check their output, then switch to
the browser. For a promo of a site, `si demo draft <url>` writes a first
script from the site's own words, and the film can carry your intro and outro
cards, music under the voice, name captions, and a vertical and a one-minute
cut from the same take; `si publish --to youtube` uploads it to your channel,
scheduled, with its subtitles, and `si publish --to instagram` posts the
vertical cut as a Reel; one `post.md` (`type: post`, `to: youtube, instagram`)
says what each platform shows. A deck with `aspect: 9:16`, `captions: words`
and `music:` films as a Short or a Reel ([examples/reel](examples/reel/)). [Web demos →](https://simple-ideas.org/features/webdemos.html)

![A frame of a web demo video](docs/site/features/img/webdemos/film.jpg)

## Themes

Thirty-eight built-in themes, each in light and dark: colour themes, lean
themes (thin lines and real type), topic themes for a subject (a restaurant, a
memoir, a shop, DevOps, containers, databases, code, reports, theatre, a
classroom) and lean themes made for a page layout (`page-layout: focus`,
`split`, `magazine`, `cards`, `dock`). `theme: twilight` in front matter, a
shared one from the [community themes](https://github.com/felipeg48/simple-ideas-themes)
(`theme: community:bistro`), or your own: a CSS file of `--si-*` tokens, made in
the Studio's Theme view or straight from your logo with `si theme from logo.svg`.
Click one to see it on [simple-ideas.org](https://simple-ideas.org/themes.html).

<table>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#studio"><img src="docs/site/themes/studio.jpg" width="250" alt="studio"></a><br><code>studio</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#paper"><img src="docs/site/themes/paper.jpg" width="250" alt="paper"></a><br><code>paper</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#mono"><img src="docs/site/themes/mono.jpg" width="250" alt="mono"></a><br><code>mono</code></td>
</tr>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#slate"><img src="docs/site/themes/slate.jpg" width="250" alt="slate"></a><br><code>slate</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#twilight"><img src="docs/site/themes/twilight.jpg" width="250" alt="twilight"></a><br><code>twilight</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#forest"><img src="docs/site/themes/forest.jpg" width="250" alt="forest"></a><br><code>forest</code></td>
</tr>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#sunrise"><img src="docs/site/themes/sunrise.jpg" width="250" alt="sunrise"></a><br><code>sunrise</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#neon"><img src="docs/site/themes/neon.jpg" width="250" alt="neon"></a><br><code>neon</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#newsprint"><img src="docs/site/themes/newsprint.jpg" width="250" alt="newsprint"></a><br><code>newsprint</code></td>
</tr>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#blueprint"><img src="docs/site/themes/blueprint.jpg" width="250" alt="blueprint"></a><br><code>blueprint</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#cyanotype"><img src="docs/site/themes/cyanotype.jpg" width="250" alt="cyanotype"></a><br><code>cyanotype</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#monograph"><img src="docs/site/themes/monograph.jpg" width="250" alt="monograph"></a><br><code>monograph</code></td>
</tr>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#swiss"><img src="docs/site/themes/swiss.jpg" width="250" alt="swiss"></a><br><code>swiss</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#ledger"><img src="docs/site/themes/ledger.jpg" width="250" alt="ledger"></a><br><code>ledger</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#folio"><img src="docs/site/themes/folio.jpg" width="250" alt="folio"></a><br><code>folio</code></td>
</tr>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#specification"><img src="docs/site/themes/specification.jpg" width="250" alt="specification"></a><br><code>specification</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#memo"><img src="docs/site/themes/memo.jpg" width="250" alt="memo"></a><br><code>memo</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#atelier"><img src="docs/site/themes/atelier.jpg" width="250" alt="atelier"></a><br><code>atelier</code></td>
</tr>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#plain"><img src="docs/site/themes/plain.jpg" width="250" alt="plain"></a><br><code>plain</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#index"><img src="docs/site/themes/index.jpg" width="250" alt="index"></a><br><code>index</code></td>
<td align="center"><a href="https://simple-ideas.org/themes.html#wayfinding"><img src="docs/site/themes/wayfinding.jpg" width="250" alt="wayfinding"></a><br><code>wayfinding</code></td>
</tr>
<tr>
<td align="center"><a href="https://simple-ideas.org/themes.html#notebook"><img src="docs/site/themes/notebook.jpg" width="250" alt="notebook"></a><br><code>notebook</code></td>
<td></td>
<td></td>
</tr>
</table>

## External dependencies

`si` is one program and needs nothing else for writing, presenting, building
HTML, checking, the Studio, the teleprompter, the phone remote and the
audience. A few features use a program you install once; **`si doctor`**
lists them all, found or not, with the command for your computer.

| Program | Used for | macOS | Linux (Debian, Ubuntu) | Windows |
|---|---|---|---|---|
| Chrome or Chromium | `--pdf`, `--png`, `--svg`, `--handout`, `--mp4`, `si demo` | `brew install --cask google-chrome` | `sudo apt install chromium` | `winget install Google.Chrome` |
| chrome-headless-shell (optional) | the same jobs as Chrome with about half the memory, and on macOS nothing left behind in WindowServer; si uses it instead of Chrome when found | `npx @puppeteer/browsers install chrome-headless-shell@stable --path ~/.si/chrome-headless-shell` | same | same |
| ffmpeg | `--mp4`, `--narration`, `--autoplay` voices, `si code --gif`, `si demo run` | `brew install ffmpeg` | `sudo apt install ffmpeg` | `winget install Gyan.FFmpeg` |
| git | the Studio's History | `xcode-select --install` | `sudo apt install git` | `winget install Git.Git` |
| tmux | shell panes in `si --terminal` | `brew install tmux` | `sudo apt install tmux` | in WSL: `sudo apt install tmux` |
| cloudflared | `si play --tunnel` | `brew install cloudflared` | [pkg.cloudflare.com](https://developers.cloudflare.com/cloudflare-one/connections/connect-networks/downloads/) | `winget install --id Cloudflare.cloudflared` |
| Tailscale | `--https=tailscale` | `brew install --cask tailscale` | `curl -fsSL https://tailscale.com/install.sh \| sh` | `winget install Tailscale.Tailscale` |
| GitHub CLI | code from private GitHub repos | `brew install gh` | `sudo apt install gh` | `winget install GitHub.cli` |
| Kokoro | `si demo run`'s natural local voice | `si voice install kokoro` | `si voice install kokoro` | `si voice install kokoro` |
| eSpeak NG | `si demo run`'s computer voice on Linux | not needed (`say`) | `sudo apt install espeak-ng` | not needed |

Fedora and Arch commands are on each feature page of
[simple-ideas.org](https://simple-ideas.org/), and in `si doctor`.

## With your AI agent

si ships an Agent Skill (how to write si documents, every rule on demand) and
an MCP server (`si mcp`: check, rules, new, build, QR, a screenshot of a
slide, and a [native protocol](docs/native-preview.md) for desktop clients:
self-contained HTML previews with their media, in-memory Motion, Map, Theme,
outline and slide inspector edits, and a [native review host](docs/native-review.md)
that runs a keyed review link from files a sandboxed app sends; none of them
writes to the project). In Claude Code:

```text
/plugin marketplace add felipeg48/simple-ideas
/plugin install si@simple-ideas
```

Other agents: `si --export skill`, `si --export agent-rules` (AGENTS.md), or
`claude mcp add si -- si mcp` / `codex mcp add si -- si mcp`.
[AI agents →](https://simple-ideas.org/agents.html)

## Commands

| | |
|---|---|
| `si new <name> --type deck\|article\|guide\|book\|course\|website\|lab\|mindmap\|codeshow` | a starter |
| `si play <dir\|file>` | present with live reload (`--remote`, `--audience`, `--tunnel`, `--review`, `--https`) |
| `si build <dir\|file> -o html/` | self-contained HTML (`--pdf`, book `--audio`, `--mp4`, `--handout`, `--narration`, `--autoplay`, `--voice`) |
| `si new <name> --structure` | a project whose si.conf maps each kind of output to a folder (`structure:`) |
| `si check <dir\|file>` | every problem, with file and line |
| `si task add "text"` · `si task list` | a task list in `tasks.md`: projects, priority, due dates, time per task; a page with boards, kanban and gantt fences |
| `si view <file>` | read it in the terminal, like `bat`: an si file's card, Markdown and AsciiDoc in colour, links followed |
| `si new cards.md --type flashcard` | flash cards: study one at a time with spaced repetition and a pomodoro timer, print them to cut out, or turn them on a slide |
| `si new holidays --type greeting` | a greeting card: Christmas, Halloween, birthday, New Year, thanks, wedding, baby or graduation, with its own motion; opens on a click, prints on A5 or to fold, goes on a slide, and by email moving in the mail (`si publish card.md --to email --mail-to ana@acme.test --gif`; [setup](https://simple-ideas.org/features/email.html)) |
| `si --web [dir]` · `si --terminal [dir]` | the Studio, in the browser or the terminal |
| `si demo test\|run <script>` | a web app's features as a test, or as narrated videos |
| `si publish <file> --to linkedin\|devto\|hashnode\|ghost\|wordpress` | post it (a dry run unless `--yes`) |
| `si code`, `si qr`, `si rehearse`, `si mcp`, `si rules`, `si manual` | code exports, QR codes, a recording's pace, the MCP server, the format, the manual |

**Terminal looks.** On a terminal, `si play`, `si serve`, `si build` and
`si check` print in colour, in one of four looks: `ledger` (the default),
`badges`, `checklist` or `steps`. Pick one with `--view`, `SI_VIEW` or
`ui.view:` in si.conf. In `si play`, `m` opens a live monitor: CPU, memory,
shells, links, the pages open by role (deck, teleprompter, remote roles,
audience phones), the current slide with its timers and recent reloads; `p`
shows the network and audience links as QR codes. Piped or with
`NO_COLOR=1`, the output stays plain.

**The control room.** `si play` also prints a keyed link to a web monitor
(`http://127.0.0.1:7070/_si/monitor?k=…`, this machine only; a tablet gets it
with `--remote`): the same numbers, live, and the room's controls under
`--audience`: close or reset a poll, reveal its results, approve a question
and put it on screen, hide a word from a cloud.

```text
$ si build talks --view steps
◆ si build talks/ → html/
│
├─ ✓ showcase.html          813 KB  ▇▇▇▇     0.4s
├─ ✓ guide/ 7 pages         876 KB  ▇▇▇      0.3s
│
└─ done 2 outputs · 1.7 MB · 0.7s
```

`si` (or `si help`) lists every command, grouped, one line each; `si help
build` shows one command in full, and `si help all` lists every option. In a terminal,
`si help --pretty` opens a searchable viewer (`/` to search, `n`/`N` for
matches, `q` to quit). `si help --format json|tab|html` exports the same
reference for tools or a browser. See [CLI help](https://simple-ideas.org/help.html),
[the rules](https://simple-ideas.org/rules/) (also `si rules`), and the
[user manual](docs/reference/user-manual.md).

**Presentation objects (6.3.0).** `<!-- process: 5 -->` makes a
connected sequence, cards can feature one item with `span=2x2`, and
`stagger=120ms` brings cards in automatically. `footer-band:` aligns brand,
section and slide number. See [the coverage model example](examples/coverage-model.md).

## Development

```bash
make test           # go vet + go test ./...
make build          # bin/si
make docs-site      # the simple-ideas.org site, built with si itself
```

Go standard library plus goldmark; see [CLAUDE.md](CLAUDE.md) for the code
layout and the [developer reference](docs/reference/developer-reference.md).

## Support si

si is free and open source. If it saves you time,
[buy me a coffee](https://buymeacoffee.com/felipeg48).

## License

Apache License 2.0, see [LICENSE](LICENSE). © 2026 Felipe Gutierrez.

Product and company names are trademarks of their respective owners. si is an
independent project, not affiliated with or endorsed by them. See
[TRADEMARKS.md](TRADEMARKS.md).
