---
title: What's new in si 7
description: si 7 draws 3D models from plain text: network layers, houses, buildings, servers and databases. si 6 records meetings and talks with a live transcript, turns written books into chaptered audiobooks and meetings into cited notes and actions. si 5 writes design specs; si 4 taught classes; si 3 finished web demos.
---

# What's new in si 7

## Steadier previews, quicker books (7.2.2)

A book chapter previews in about 16 ms even after you edit another
document, and a 200-chapter AsciiDoc book checks in about a second. Unsaved
text stays with the document it belongs to. AsciiDoc reads tagged includes
anywhere, attributes from the line they are set on, and cross-references to
titled blocks; every link problem points at its own file, line and columns.
Word exports carry real equations, and `si check` warns about a repeated
`{#id}` or a formula that never closes.

## Faster again, and closer to Asciidoctor (7.2.1)

Decks render as fast as they did before 7.2.0. AsciiDoc pages match
Asciidoctor in more places: deep lists, includes with `leveloffset` and
`opts=optional`, ids and cross-references across included parts, index
terms and collapsible blocks. Prices such as `$5` stay text instead of
starting a formula, and book exports keep math, footnotes and anchors. In
the Mac app, a quick outline no longer waits behind a long preview, cancel
stops a render at once, and an edited book chapter previews in about 20 ms.

## AsciiDoc and Markdown as their specs read them (7.2.0)

Markdown is one dialect on every page: footnotes, definition lists, heading
ids and attributes, and math drawn as MathML, on slides too. AsciiDoc pages
read the way Asciidoctor reads them, from attributes and conditionals to
tables with spans and cell styles. Every push checks si against the
CommonMark and GFM spec examples and against Asciidoctor's own output, and
`si check` names any AsciiDoc it does not convert. A project's si.conf can
add house-style lint rules (or read a Vale project's) and its own AsciiDoc
macros and block styles.

The Mac app previews a deck in a few milliseconds after the first, updates
only the slides you changed, plays the preview it already shows, and gets
go to definition, find references and rename across a whole book.

## Faster books, examples that show what they make (7.1.2)

Books and guides render about three times faster, so the first page of a big
book in `si play` or `si serve` opens sooner, also after each edit. On this
site, every example's Result shows what that example makes: an example of
settings alone shows its title slide in its theme, and fragments and
templates show only their code.

## A clearer teleprompter (7.1.1)

The teleprompter reads in the deck's own fonts and colours, also with a theme
file that sets its fonts on its own selectors. `teleprompter.font: system`
(or `serif`, `mono`, or a font list) in si.conf gives it a font of its own.
3D models now show in the Now and Next previews.

Big books open fast in `si play` and `si serve`: the book renders once, and
every other chapter comes from that render until you change a file.

## Card styles (7.1.0)

`style=NAME` gives cards one of fifteen looks: `simple`, `outline`,
`accent`, `stacked`, `floating`, `split`, `fold`, `ticket`, `dashed`,
`offset`, `glass`, `gradient`, `inset`, `cut` and `glow`. Put it on the grid
(`<!-- cards: 3 · style=ticket -->`) or on one card (`### Team · style=glow`).

## Arrangements (7.1.0)

`<!-- arrange: NAME -->` above a list lays its items out as cards in one of
twelve arrangements, and they move there from a stack on a click (or one
click per item with `· one by one`): `fan`, `stairs`, `spiral`, `iso`,
`zigzag`, `ring`, `flip`, `ripple`, `tunnel`, `fold`, `blinds`, `fall`. An
all-bold item is the highlight. See [Arrangements](features/arrangements.md).

````markdown
<!-- arrange: stairs -->
- Plan
- Design
- **Build**
- Test
- Ship
````

## Lighter deck controls (7.1.0)

The deck's controls are one rounded, see-through bar at the bottom right:
the slide counter, ← →, Overview and Presenter, Draw, Theme, Full screen and
the keys, each with an icon, and Auto-play as the filled main button. It
keeps out of the way while you present: it shows when the mouse moves or the
screen is tapped and fades again, and a key press hides it at once. On a
narrow screen it shows only the icons. The pen tools that Draw opens match it. It is in the theme's body font (a theme sets
`--si-font-ui` for another). At the left of the bar the simple-ideas logo
links to simple-ideas.org; `made-with: off` in the front matter removes it.
Pictures, films and print leave it out.

## Stop the turning (7.1.0)

Move the pointer over a 3D model, or tap it, and a Rotate / Stop button
shows in the middle of the scene; it hides again 5 seconds after the pointer
stops. `controls=` puts it elsewhere (`top`, `bottom`, a corner such as
`bottom-right`) or leaves it out (`off`).

````markdown
```3d spin=slow controls=bottom-right
building Town hall · floors=3 windows=4 entrance trees
```
````

## 3D models in plain text (7.0.0)

A ```` ```3d ```` fence draws lit 3D models that turn slowly and that you
can drag round, and its steps are clicks: the OSI layers pull apart and
Transport lifts out with its note, a house of white blocks and blue glass
comes apart floor by floor, a packet travels from the browser to the
database.

````markdown
```3d spin=slow
stack The OSI model · numbers
  - Application {note="HTTP, DNS"}
  - Transport {note="TCP, UDP"}
  - Physical
step explode
step lift Transport
step packet Application -> Physical
```
````

`stack`, `house` (blocks, doors, windows, glass, bays, lattices, a water
tank), `building` (floors, windows, an entrance, trees) and 20 small models,
from servers and firewalls to clouds, people and trees, joined by arrows.
See them move: [3D models](features/models3d.md).

# What's new in si 6

## Send it by email (6.12.0)

Any page goes by email: its text in the mail itself, its Markdown attached,
and `--pdf` adds the PDF. A greeting card with `--gif` moves in the mail: its
opening, filmed as a looping GIF. The page itself goes as a link (`--upload`).

```bash
si publish login email --provider gmail --user me@gmail.com      # or --url smtp.host:587 --user … --token "<app password>"
si publish talk.md --to email --mail-to ben@acme.test --pdf --yes
si publish card.md --to email --for people.csv --subject "For {name}" --yes   # everyone their own card
si publish card.md --to email --mail-to ben@acme.test --gif --yes             # the card opening, moving in the mail
si publish talk.md --to email --mail-to ben@acme.test --upload s3 --yes      # a signed link for a big deck
```

Setting up Gmail, Outlook, iCloud, Yahoo, Fastmail or any server, and the
buckets, step by step: [Send by email](features/email.md).

Logins are a plain app password or XOAUTH2 (Gmail, Microsoft 365 / Outlook),
in `~/.si/si.conf` or `SI_EMAIL_*` variables. Over 25 MB, `--upload
s3|gcs|azure` sends a link from your own bucket that lasts up to 7 days.

## Skilljar behind a company proxy, cards that move on film (6.11.1)

A course publishes to Skilljar from a private bucket: `--file-urls` gives
each file its own signed address, so no tunnel and no public folder are
needed, behind a company proxy or in CI:

```bash
si publish web-course --to skilljar --file-urls urls.txt --yes   # "<file> <signed url>" lines
```

A greeting card on a slide is filmed with its snow, confetti or fireworks
moving (`si build --mp4`), and the New Year fireworks are bigger and
brighter.

## Cards for everyone, decks from templates (6.11.0)

A greeting card can now carry a photo and a QR code to a video message, and
one card becomes a card per person from a CSV file. Pictures and a film of
the card opening are ready for a post. Three new looks: valentine,
get-well and farewell.

```bash
si build card.md --for team.csv --pdf          # a card per line: to, from, occasion, photo, message
si build card.md --png --mp4 --size square     # the front, the inside, and the card opening
```

In the Studio a card opens in its own **Card** view: pick the look, type the
names and the words, choose a photo, and export pictures, a film or a PDF
from there.

Start a deck from the shape of a talk, a lesson, a live demo, a workshop or a
pitch, with every slide's script ready to rewrite (also in the Studio's
start gallery):

```bash
si new q3-review --template pitch
```

## Diagrams that travel, books with every picture (6.10.0)

Bring a diagram from Mermaid, PlantUML or a SQL schema, and take it back out:

```bash
si diagram import flow.mmd -o flow.md        # Mermaid, PlantUML or CREATE TABLE → an si fence
si diagram export flow.md --plantuml         # each diagram as .puml (or --mermaid)
```

Diagrams draw in the terminal too, and the Studio's Diagram view places a
box where you drop it, exports pictures and video, and copies the diagram as
Mermaid or PlantUML. Book, guide and article exports now carry charts,
scenes, mind maps and diagrams as pictures in Word, RTF, EPUB and Markdown,
and `book.paper: letter` in si.conf prints them on US Letter.

Courses can now be published into an existing Skilljar course, keeping its
address, domains and learning paths:

```bash
si publish web-course/ --to skilljar --course-id 1abc23def --yes
```

## Deck videos on a small CI runner (6.9.7)

A narrated deck video now renders on a standard 7 GB CI runner. ffmpeg
encodes it a minute at a time, so memory stays flat however long the talk,
and `--size 720p` halves it again:

```bash
si build module-1.md --mp4 --voice kokoro:af_heart --size 720p
```

## Run Skilljar from CI (6.9.6)

`si skilljar` sees and manages the courses in Skilljar with only si and the
API key, so a pipeline can publish a course end to end:

```bash
si publish web-course/ --to skilljar --domain academy.example.com --slug web-101 --catalog --yes
si skilljar get web-course/ --json        # its lessons, and each domain it is on
si skilljar unpublish web-course/ --domain academy.example.com --yes
si skilljar rm web-course/ --yes          # deletes the course; cannot be undone
```

`si skilljar list` shows every course. The writes are dry runs until
`--yes`. A re-run also recovers when a course or lesson was deleted in the
dashboard, or a lesson changed kind (6.9.5).

## Publish a course to Skilljar in one command, PDFs for every page (6.9.3)

`si publish --to skilljar` now uploads the course's videos and SCORM
packages itself, so nothing has to be put online first:

```bash
si publish web-course/ --to skilljar --yes
```

`--pdf` prints articles, labs, and guide and site pages on A4, with page
numbers, and a deck printed from any WebKit app comes out one slide per
page. A chapter of a book previews in the native app with the whole book
around it.

## See a course as Skilljar shows it (6.9.2)

Before you publish a course to Skilljar, look at it the way your learners
will:

```bash
si play --skilljar web-course/
```

The course page, the curriculum, every lesson with Previous and Next, videos
that play and quizzes that count. Nothing in the course is written and
nothing is sent.

## Themes for every subject, and pages arranged your way (6.9.1)

Ten topic themes bring colour and one signature look each: a menu card for
a restaurant, a framed memoir, a shop window, a delivery pipeline, a
container yard, a database on grid paper, a code editor, a board report, a
theatre programme and a classroom. Name the theme or the topic:

```markdown
---
title: Spring menu
theme: restaurant
---
```

A document page can now be arranged five new ways with `page-layout:`:
`focus`, `split`, `magazine`, `cards` and `dock`, and six lean themes are
made for them. Themes people share live in the community repository; use
one with `theme: community:bistro`.

## Record meetings and talks (6.9.0)

`si record` turns the terminal into a recorder: a big clock, a level meter,
pause and resume, marks (`m`) and typed notes (`n`), your folder's files with
a preview, and the words you say appearing about 20 seconds later, made on
your own computer. `--notes` writes a transcript page when you quit:

```markdown
---
type: transcript
audio: recording.ogg
---

## Decisions

- Launch in February · [0:42]

## Transcript

[0:00] **Ana:** Let's start with the launch date.
```

Every time is a button that plays the recording from there. `type: notes`
draws a list as sticky notes (`- Call the bakery · yellow`).

Presenting? **● Record** sits in the deck bar under `si play` and in the
Studio, with pause and stop, and the teleprompter's **Transcript** tab shows
what you said.

## Thirteen lean themes (6.9.0)

Thin lines, greys and black, real type: Blueprint, Cyanotype, Monograph,
Swiss, Ledger, Folio, Specification, Memo, Atelier, Plain, Index, Wayfinding
and Notebook, for decks, articles, guides and books alike. `theme: folio`
and the fonts come inside the page.

## Fill in LinkedIn articles and Medium posts (6.9.0)

`si publish post.md --to medium` (or `--to linkedin --assist`) opens a
window you log in to once, types the title, pastes the article with its
headings and lists, and leaves **Publish** to you. si never asks for your
password.

## Help that is easy to read (6.8.1 to 6.8.3)

`si` on its own lists every command in groups, one line each. `si help
build` shows one command with its options one by one, written as sentences;
`si help --pretty` and `si help --format html` (a reference page made by si,
with `/` search) read the same way. A typo gets a suggestion: `si buidl`
answers *Did you mean si build?*

## Thumbnails, and a post that remembers (6.8.0)

`thumbnail: cover.png` in a video's `post.md` sets its picture on YouTube.
Forgot it? Add the line and run `si publish` again: the post knows the video
is already up (si wrote its link into the file) and sends only the
thumbnail.

## Music for your videos (6.7.0)

`si music list` shows a small library of tracks that are free to use, with
their style and license; `si music play hackbeat` plays a preview. Name one
in a reel (`music: hackbeat · 12%`) and si fetches it once, lays it under the
voice, and adds the credit line to your post when you publish. Slides that
animate (a file typing itself, cards swiping, a map growing) are now filmed
as they move.

## Short videos from a deck (6.6.0)

A vertical deck becomes a Short or a Reel: `aspect: 9:16` films it at
1080×1920, every `[CLICK]` in the script is a beat where the next card pops
in, `captions: words` writes the words on the picture as they are said, and
`music:` plays under the voice.

```markdown
---
theme: reel.css
aspect: 9:16
captions: words
music: bed.mp3 · 12%
---
```

`si build reel.md --mp4 --voice kokoro:af_heart` films it. `examples/reel/`
has the light look with floating cards, chips and big numbers.

## One post for every platform (6.5.0)

A video's `post.md` says where it goes and what each platform shows: the
title, the text they share, and a `## YouTube` or `## Instagram` section for
the words only one of them needs. `si publish videos/flash-cards` posts it
to every platform in `to:`, and `si check` catches a caption that is too
long before anything is sent.

```markdown
---
type: post
to: youtube, instagram
video: flash-cards-short.mp4
publish: 2026-12-09 10:00
---

# Flash cards from one Markdown file in 30 seconds

Write the cards in one Markdown file, turn one, say how well you knew it.

## YouTube

#Shorts #markdown
```

## Reels to Instagram (6.4.0)

The video folder that goes to YouTube now goes to Instagram too.
`si publish videos/one-file --to instagram` posts its 9:16 video as a Reel,
captioned from an `instagram.txt` or the `youtube.txt` description. Like
every `si publish`, it prints the requests first and sends nothing until you
add `--yes`.

## Lighter exports and films (6.3.1)

PDFs, pictures and videos use about half the memory. si picks
`chrome-headless-shell` when it is installed, which renders the same pages
(3D maps included) faster, and on a Mac it no longer leaves about 400 MB per
film inside WindowServer until you log out. Video encoding uses at most 8
threads. `si doctor` shows how to install the shell; `SI_CHROME=/path` and
`SI_FFMPEG=/path` name the programs to use.

## Professional slide objects (6.3.0)

Numbered process rails, featured cards that span several grid cells, timed
object entrances and a three-part footer make coverage plans and similar
business decks possible in Markdown. `rail: on` adds a numbered slide
navigator with Reset on wide screens. The content becomes a vertical reading
order on a phone or portrait display.

```markdown
---
title: Coverage model
footer-band: Northwind | Coverage model | {slide}/{total}
---

<!-- process: 5 · stagger=120ms -->

### Start with RabbitMQ
Support begins here.

### Add the next system
We choose what matters next.

<!-- cards: 3 -->

### Core technology · span=2x2 · hi
The foundation of the portfolio.
```

[See the example deck](https://github.com/felipeg48/simple-ideas/blob/main/examples/coverage-model.md) ·
[Read the rules](rules/)

## Find the command you need (6.2.0)

`si help` starts with a short index, and `si help build` narrows the reference
to one topic. In a terminal, `si help --pretty` opens a scrollable viewer with
`/` search and `n`/`N` to move between results. JSON, tab-separated text and a
self-contained HTML page are available for scripts and browsers:

```bash
si help --pretty
si help voice --format json
si help --format html > help.html
```

`si help all` and `si --help` still print the complete reference.
[See CLI help](help.md)

## Audiobooks (6.1.0)

A book's written text can become a chapter-indexed M4B audiobook. The same
chapter selection used for PDF can export one chapter, a range, or one file
per chapter. Headings, prose and captions are read aloud; navigation and code
are skipped. A voice can be selected without writing a separate script:

```bash
si build book/ --audio --voice kokoro:af_heart
si build book/ --audio --chapters 01..03
si build book/ --audio --split-chapters
```

[See books](features/books.md)

## Better authoring and chapter PDFs (6.0.1)

The native Mac editor can preview unsaved Markdown or AsciiDoc without saving
it first. Its versioned authoring catalog supplies directive help, values,
snippets and document starters from si's rules. In `si play`, the terminal
drawer keeps its newest prompt row visible across text sizes and drawer
heights. A book can now print one chapter, a list or range of chapters, or
one PDF per chapter, each with its own contents and page numbers:

```bash
si build manual/ --pdf --chapters 02-promises
si build manual/ --pdf --chapters 01..03
si build manual/ --pdf --split-chapters
```

[See books](features/books.md) · [Native editor integration](native-editor.md)

## Meetings (6.0)

Record a meeting in the Studio, keep a whole course of sessions in one
`--recordings` folder, listen to them, add parts after a break, and delete
them with a confirmation. `si meeting transcribe` makes a timestamped
transcript on your own computer (about 15% word error on a real 51-minute
meeting, in 78 seconds), and an AI command you name drafts notes, decisions,
actions and open questions that cite the transcript lines they came from.
[See meetings](features/meetings.md)

# What's new in si 5

## More reliable demos and Windows builds (5.15.2)

A web demo that opens a deck keeps its page steady while terminal commands
write beside the deck. `si check` points out early `[CLICK]` cues on a visible
first step and time cues it cannot total. On Windows, deck demos start
reliably and local videos carry their captions and chapters into the page.

## Run si without installing it (5.15.1)

The [versioned container image](download.md#run-with-docker-without-installing-si)
opens Studio for a mounted folder, or runs `si check` and `si build` with
arguments. Its startup log gives a link to command-click. GitHub Actions
publishes Linux amd64 and arm64 images on each change to `main` (`:latest`)
and on version tags (`:vX.Y.Z`). This is the tool itself; `si dist
--container` still packages one finished project.

## Greeting cards (5.15)

Just in time for the holidays: a [greeting card](features/greetings.md) is a
Markdown or AsciiDoc file with `type: greeting`, a front, an inside and the
names it goes to and from. Eight occasion looks each bring their own colours,
face, drawing and motion: snow for Christmas, bats crossing the moon for
Halloween, confetti for a birthday, fireworks for the New Year, falling leaves
for a thank-you, petals for a wedding, twinkling stars for a new baby, rising
gold for a graduation. The card opens on a click; `--pdf` prints it on A5
sheets, `--pdf=fold` on one A4 sheet you fold; and on a slide, opening it is
a build step. See [§44](rules/44-greeting-cards.md) and
[all eight, live](live/greeting/christmas.md).

## si play shows the PDFs (5.14.1)

The index `si play` serves links every PDF already in `pdfs/`, and
`si play decks/ --pdf` builds the missing ones, and those older than their
deck, in the background with a progress line per deck.

## Web demos you can see (5.14)

The [web demos page](features/webdemos.md) now opens on what they are for, with
the film playing: the Northwind shop, redesigned as a real back office,
filmed and narrated from a 40-line script that passes as a test too. Beside
the film, its **transcript**: a new `transcript` flag on the ```` ```video ````
fence lists what is said, marks the line being said, and plays from any line
you click. `si demo test` reports open on the verdict and show each feature
as a **strip of pictures**, the page after every step, so a failure is seen
before it is read. And no example on the site is followed by a "Result"
that a demo script cannot have.

## The Diagram view in the Studio (5.13)

Put the cursor in any diagram fence and choose **Diagram**: click a box to
select it, drag from one box to another to connect them, add shapes from the
kind's palette, rename with F2, delete with Delete, and set the title,
direction or numbers. It all writes the same lines you would type, so ⌘Z
and the Text view work as usual. Tested on macOS and Windows.

## Use case and ER diagrams (5.12)

Two new fences. ```` ```usecase ````: `actor` lines, a `system` box of use
cases, `Customer → Send a parcel, Track`, and «include» / «extend» arrows,
one actor per click. ```` ```er ````: `Customer: id PK, email UK`, and
`Customer 1 ── * Order: places` with crow's-foot ends for 1, 0..1, * and
1..*, one table per click. See [§43](rules/43-flowcharts-and-uml.md),
[a use case diagram](live/diagram/lockers.md) and
[a schema in AsciiDoc](live/diagram/schema.adoc).

## UML state machines (5.11)

A ```` ```state ```` draws the rest of UML now: `[*]` for the start dot and
the end bullseye, `A?` choices with `[guard]` labels, `state Shipping:
Packed → Labelled` composite states, `fork` and `join` bars, and `entry /`,
`exit /`, `do /` actions under a name. `event` lines still walk it one
transition per click, through choices and composites. See
[§43](rules/43-flowcharts-and-uml.md) and [a live example](live/diagram/lifecycle.md).

## UML sequence diagrams (5.10)

A ```` ```sequence ```` is real UML now: `actor`, `database`, `queue` and
the other parties draw their icons, calls have filled heads and `->>` async
messages open ones, activation bars grow from a call to its reply, `alt` /
`else` / `end`, `loop`, `opt` and `par` frames hold their messages,
`create` and `destroy` start and end a lifeline, and `numbers` numbers the
messages. Still one message per click. See
[§43](rules/43-flowcharts-and-uml.md) and [a live example](live/diagram/checkout.md).

## UML class diagrams (5.9)

A ```` ```class ```` reads UML now: `+id: UUID` and `+total(): Money` in
their compartments, `interface`, `abstract`, `enum` and `«stereotype»`
kinds, `owns 1..*` (composition), `holds` (aggregation), `implements`,
`uses`, multiplicities at the ends, and `package Name: A, B`. The PlantUML
and Mermaid arrows (`<|--`, `*--`, `o--`, `..>`) work too. See
[§43](rules/43-flowcharts-and-uml.md) and [a live example](live/diagram/model.md).

## Flowcharts with lanes, shapes and forks (5.8)

A ```` ```flowchart ```` now draws the whole whiteboard: `## Lane` lines for
who does what, `· db`, `· doc`, `· io` and five more shapes, `-->` dashed and
`==>` thick arrows, `group Name: A, B`, `fork` and `join` bars, and
`direction=down`. ```` ```activity ```` is the same with UML activity looks.
The `token` still walks through it one click at a time. See
[§43](rules/43-flowcharts-and-uml.md) and [a live example](live/diagram/returns.md).

## Design pages (5.0)

`type: design` turns a Markdown or AsciiDoc file into a design spec: a
status line and chips over the title, each section under a rule with its
lead, dark code, and a code fence beside the drawing it makes (any diagram,
chart or flow). Four fences of its own draw an image's layers, numbered
steps with their commands, a file tree and a console; `> [!WARNING]` and
`> [!IMPORTANT]` are its notes. Space Grotesk, Inter and JetBrains Mono ship
with si, so it looks the same offline, in the theme, light and dark. `si new
spec --type design` starts one. See [§42](rules/42-design-pages.md) and
[a live example](live/design/container.md).

## Hand it out: si dist (4.14)

`si dist decks/ --voice kokoro:af_heart --zip` is the build to give away:
`dist/` with every deck voiced for auto-play, and `dist-zip/decks.zip`.

## Videos to YouTube (4.13)

`si publish <video folder> --to youtube` uploads a filmed demo with the
title, description, tags and publish date from a `youtube.txt` beside it,
and its subtitles.

## Install in one command (4.12)

A downloaded si installs itself: `./si selfinstall` asks where, copies
itself there and says how to put it on your `PATH`. `si selfupdate` shows a
progress bar.

# si 4

## Listen to a page (4.4)

`feature: t2s` puts a Listen bar under a page's title: guides, tutorials,
books, articles and site pages are read aloud by the browser's own voice,
offline, with the sentence, the word or the paragraph lit as it goes. Pause,
skip a sentence, change the speed and the voice; click a paragraph to read
from there. Scroll away and the bar follows you as a mini player at the
bottom of the window. See [§39](rules/39-listen-text-to-speech.md).

## Graphs, trees and maps (4.3)

A ```` ```state ```` machine whose current state follows each event, a
```` ```flowchart ```` with a token moving box by box, a ```` ```class ````
diagram that grows class by class, a ```` ```wbs ```` that unfolds level by
level with its estimates added up, and a ```` ```storymap ```` sliced release
by release. See [§38](rules/38-delivery-diagrams.md).

## Flow metrics (4.2)

A team's numbers, drawn and revealed day by day: a ```` ```cfd ```` whose
bands fill as the days pass, a ```` ```burndown ```` against its ideal line,
a ```` ```cycle-time ```` scatter with its percentiles, a ```` ```throughput ````
column per week. Under each, what it says: the throughput, the time from
start to done, the day the pace points to, "85% within 7 days". See
[§38](rules/38-delivery-diagrams.md).

## Delivery diagrams (4.1)

The diagrams a team draws every week, in plain lines, and moving. A
```` ```kanban ```` board whose cards glide from column to column day by day,
with a column over its WIP limit turning amber. A ```` ```gantt ```` plan si
schedules itself, the critical path outlined, the today line moving as the
bars fill and late tasks turn amber. A ```` ```sequence ```` of calls and
replies that draw themselves one click at a time. In a deck, in an article,
or a page of their own (`type: diagram`), exported as PNG, JPG, PDF, SVG,
GIF or MP4. See [§38](rules/38-delivery-diagrams.md) and the
[delivery diagrams](features/diagrams.md) page.

## Classes on your computer (4.0)

A course with a `sandbox:` can now be taught to a whole class from your own
machine. `si class` opens the planner: pick the course and the image, give
each box its memory and CPUs, add seats from a roster CSV (or a count), and
print the codes sheet, one QR code per learner. Start it with `--tunnel` (a
public HTTPS address) or `--https` (your network). A learner opens their
link and gets their own Docker box beside the lesson: the terminal drawer's
shells are in it, every ✓ Check runs in it, its ports open in their
browser. They reach nothing of your computer: not a shell, not a file, not
si's own pages.

While it runs the planner shows every box (starting, ready, its memory),
**Reset** gives a learner a fresh box from the image, seats can be added on
the day, and **Progress** opens the live class view. A memory budget keeps
the class inside what the sandbox host can hold: on a 128 GB Mac, about 38
learners at 2 GB each. See [§37](rules/37-sandbox-labs.md).

```bash
si class new docker-course --name "Docker basics" --roster people.csv
si class start docker-basics --tunnel
```

## si 3

si 3 brings together a month of work on one idea: **decks that present
themselves, demos that film themselves.** One Markdown script drives a web
app, a terminal or a deck, checks every step as a test, and comes out as a
narrated video you would publish.

<!-- si-video: presenting -->

## Sandbox labs (3.44)

A lab can bring its own machine. Name a Docker image in `sandbox:` and
`si play` starts a box from it before the lab opens: Docker inside, the
lab's files in `/lab`, the terminal drawer's shells in the box, and every
✓ Check run there, so "three containers are running" is checked where they
run. Links written `sandbox:8080` open the box's own ports. The boxes live
in a Colima VM of their own, unprivileged under sysbox and with none of
your folders mounted, and they are gone when si play stops. See
[§37](rules/37-sandbox-labs.md).

```bash
si sandbox host init          # once
si new web-lab --type sandbox
si play web-lab/lab.md --open
```

## Architecture pages and status boards (3.43)

Two documents that were kept by hand as hundreds of lines of HTML are now
one Markdown file each. `type: architecture` numbers the sections, makes
the first paragraph of each its lead, turns a list of `` `tag` **Title** —
body `` items into cards, a quote into a note, a ```` ```flow ```` fence
into a diagram and the Phases list into a row of phase cards.
`type: status` draws a status board from a checklist: pills and tiles from
the front matter, then one card per area with Done, Missing and Improve
columns. Every percentage and bar is counted from the lists when the page
is built, so the board never says 80% when the lists say 60%. See
[§35](rules/35-architecture-pages.md) and [§36](rules/36-status-boards.md).

```bash
si new design --type architecture
si new board --type status
si build board.md --pdf
```

## Books for publishers (3.41)

Publishers each want their own format: Word, Markdown, PDF. A book in si now
builds into all of them from the same chapters. `--pdf` prints it as a
book: a cover and title page, contents with the page of every chapter and
section, a page for each part, the chapter's title at the top of each page
and the number at the bottom. `--docx` writes a Word document with real
styles (headings, code, captions, lists, quotes, tables), the pictures in
it and a contents field Word fills when it opens. `--md` writes clean
Markdown, the whole book and one file per chapter, with the pictures
beside; `--rtf` and `--epub` cover the rest. Numbers, cross-references and
index terms come out as the HTML book shows them. See
[§21](rules/21-books-references.md).

```bash
si build book/ -o out/ --pdf --docx --md --rtf --epub
```

## Scenes: objects that move (3.39)

A `scene` fence names a few blocks and then, one line per click, moves
things between them, in words anyone can read: a parcel flies from the
shop to the customer, a token hops down the line, an order splits into
parcels that merge again at the door, two blocks swap, tiles assemble or
scatter, a queue fills and its consumer takes from the front, a message
fans out to every subscriber, a block opens on its parts, a route draws
itself and drops pins, a parcel drops into a locker. si lays the blocks out
for you, draws them in the theme's colours and shows the end of a step at
once for print, reduced motion and jumps. Every verb is in
[§34](rules/34-scenes-objects-that-move.md).

```scene title="order.placed"
box Shop
box Exchange
column Email, Stock, Analytics
message flies Shop → Exchange · straight
Exchange fans out → Email, Stock, Analytics
```

## Charts and motion, finished (3.38)

A chart show whose kind changes now folds: each bar bends round the ring
into its own slice of the donut, and unrolls back into a bar the other
way. `si build talk.md --png --svg` writes every chart as a picture,
`talk-chart-1.png` for its last step and `talk-chart-1-step-2.png` for each
step, the SVG with real text. Infographic blocks take the 3D charts
(`chart=donut3d`). In an article, guide or book, `animate:` blocks and the
`steps: deal`, `focus`, `reorder` and `carousel` lists play once as you
scroll to them. A jump to another slide, from a link or the overview, plays
the transition of the slide it lands on.

```chart bar id=region title="Orders by region"
| Region | Orders |
|--------|--------|
| North  | 1,200  |
| South  | 860    |
| East   | 1,540  |
```

```chart donut id=region
| Region | Orders |
|--------|--------|
| North  | 1,200  |
| South  | 860    |
| East   | 1,540  |
```

## Charts that move (3.37)

A ```` ```chart ```` fence draws a Markdown table as bars, columns, a line,
an area, a donut, a pie, progress bars, or solid 3D bars, a 3D donut and a
3D funnel, on the theme's colours. With `steps` each number column is one
click: bars grow and shrink, arcs sweep, lines bend and the numbers count.
`race` keeps the bars in order of value, so they glide past each other.
Charts with the same `id=` in a row are one show: a click turns the bars
into a donut, and the same `id=` on the next slide carries on.

```chart bar race unit=% title="Late orders by cause"
| Cause     | Q1 | Q2 | Q3 |
|-----------|----|----|----|
| Carrier   | 34 | 22 | 12 |
| Warehouse | 18 | 25 | 9  |
| Payment   | 9  | 14 | 21 |
| Address   | 25 | 11 | 6  |
```

[The rules for charts →](rules/33-animated-charts.md)

## Motion (3.36)

Ten new slide transitions, played by the page itself with no library:
`cube`, `flip`, `iris` (it opens from where you clicked), `wipe`, `shatter`,
`depth`, `blinds`, `portal` (the camera flies into a picture on the slide,
and the picture becomes the next slide), `glitch` and `stack`. Each one
plays in reverse when you go back, and a length sets it per slide:

```markdown
<!-- transition: portal 1.4s -->
## The receipt
```

Build animations run as their step arrives: `type`, `words`, `highlight`
(the marker of a `==mark==` paints in), `count` (an odometer), `draw` (an SVG
canvas or stage diagram draws itself on), `decode` and `confetti`. A list
can arrive in focus (`steps: focus`), dealt like cards (`steps: deal`), or
shown as written and then re-sorted by its numbers (`steps: reorder`).

Since 3.36.1, six more give a slide depth with CSS 3D: `tilt` turns the slide into layers
that follow the pointer, `steps: carousel` stands a list's items in a ring
and turns one to the front per click, `explode` pulls a list apart into
plates, `orbit` circles the first item with the rest, `flap` shows a word
on split-flap tiles, and `flyin` brings words from far behind the slide.

Reduced motion, print, PDF, the overview and the teleprompter previews show
the final state.

## The control room (3.34)

`si play` prints a keyed link to a **web monitor** at `/_si/monitor`: uptime,
CPU and memory, who is watching by role (the deck, the teleprompter, the
remote teleprompter, draw pad and clicker, the audience's phones, review and
class pages), the slide with its timers, the links with their QR codes, and
the recent reloads. Under `--audience` it runs the room: close, reopen or
reset a poll and reveal a hidden poll's results; approve the questions,
put one on screen, mark it answered or hide it; hide a word from a cloud or
clear it. It answers on this machine only, with the run's key; `--remote`
offers it to a tablet as the `monitor` role. In the terminal monitor, `p`
shows the network and audience links as QR codes and `w` opens the page.

## Terminal looks (3.32)

`si play`, `si serve`, `si build` and `si check` print in colour on a
terminal, in one of four looks: **ledger** (the default), **badges**,
**checklist** or **steps**. Pick one with `--view`, `SI_VIEW` or `ui.view:` in
si.conf. In `si play`, press `m` for a live monitor: CPU, memory, shells,
links, open pages, the current slide and the recent reloads. Piped output and
`NO_COLOR=1` stay plain.

```text
$ si play talk.md --view checklist

🎬  si play 3.32.0  serving talk.md · theme studio

✅  Deck     The Thursday Promise  (26 slides)
✅  Live     live reload on  (163 files watched)

👉  Open     http://127.0.0.1:7070/talk.html

m monitor · p codes · w web monitor · o open · q quit
```

## Demos edited like a video

- **Transitions** at every scene change: `fade` by default, or `slide`,
  `wipe`, `pop`, `zoom`, `circle`, per script or per step.
- **Camera moves:** `zoom to "Agents panel"`, `pan to`, `zoom out`, and a
  region that opens wide and zooms in.
- **Spotlight** (`focus`): everything but one element dims, with a label.
- **Windows and dragging:** film a popup such as the teleprompter, and draw
  on a slide with the mouse.

```markdown
Say: The script is in large type, with the clocks and the next slide beside it.
- press p
- window "si-presenter" · pop
- spotlight #prompt · label "What you say, word for word"
```

## A voice, and decks that present themselves

- **Kokoro `af_heart`**, an open-source voice that runs on your computer, is
  si's voice: `si voice install kokoro` sets it up in one command and makes it
  the default in `~/.si/si.conf`. The computer's own voice and cloud voices
  work too.
- **Auto-play** (`v` or ▶ Auto-play): a deck reads its `Notes:` aloud and
  clicks at every `[CLICK]`. `si build --mp4 --voice af_heart` turns the same
  notes into a narrated video.

## Demos of anything on screen

- **Web apps** (`app:`), **terminals** (`terminal`, `run`, `expect output`)
  and programs in the background (`start:`, `start … as`), in one script.
- **A test as well as a video:** `si demo test` checks every step, writes a
  report and JUnit for CI; `si demo run` films the same steps.
- **One file by default** (`<script>.mp4`), the rest with `--with captions,
  subtitles, transcript, clips, report…`; crop to a region with `--region`.

## si's own videos

Every video on this site is a demo script in `docs/demos/`, tested on every
push and filmed with Kokoro on every release.

<!-- si-video: studio -->

[Web demos, in full](features/webdemos.md) · [Decks](features/decks.md) ·
[The changelog](https://github.com/felipeg48/simple-ideas/blob/main/CHANGELOG.md)
