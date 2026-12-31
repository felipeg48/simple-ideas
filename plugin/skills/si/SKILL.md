---
name: si
description: "Write, check and build slide decks, talks and presentations in Markdown with si (simple-ideas), and its other documents: articles, tutorials and guides, books, labs, sites, mind maps (2D and 3D), code windows and code shows, QR codes. Use it when the user asks for a deck, slides, a talk, a presentation, speaker notes or a teleprompter script from notes or an outline; mentions si, simple-ideas or `si play` / `si build` / `si check`; works in a folder with si.conf, _nav.md or _site.md; or wants an existing deck (PowerPoint, reveal.js, AsciiDoc) moved to Markdown."
---

# si: talks and documents from Markdown

si turns Markdown (or AsciiDoc) into fluid, animated, self-contained HTML:
decks with a teleprompter, articles, guides, books, mind maps, code shows.

## Before you start

- `si --version` must work. If it does not, tell the user to install si:
  https://simple-ideas.org/download.html (or `go install github.com/felipeg48/simple-ideas/cmd/si@latest`).
- Read the guide below once. For a directive or option, open the matching
  file in references/ (listed at the end) or run `si rules`; never guess
  syntax.

## The loop, every time

1. Write or edit the Markdown.
2. `si check <file or folder>`, and fix every problem it reports.
3. Look at it: `si build <file> -o <tmp dir>` and a headless screenshot
   (or ask the user to run `si play <file> --open`). A deck that passes
   `si check` can still look wrong.
4. Only then say it is done, with the command that shows it.

This project writes talks as markdown and turns them into animated, fluid HTML
slide decks with `si` (simple-ideas). These instructions are for the AI agent
that writes or edits the decks. The full, authoritative format is printed by
`si rules`; read it before your first edit and whenever a directive is unclear.

## Commands

```bash
si rules                        # the complete markdown format (RULES.md)
si check <dir|file.md>          # validate; fix every problem before you finish
si check <dir> --budget         # also fail pages over 1 MB (3D maps: 1.5 MB); budget.* in si.conf
                                # si.conf lint.* rules (house style, RULES §49) report as problems or warnings: fix them too
si doctor                       # which optional programs (Chrome, ffmpeg, git, …) are installed, and how to add one
si serve <dir> --review         # a keyed link where reviewers comment on slides and sections (--https: over HTTPS)
si play <dir|file.md> --open    # live preview with reload (http://127.0.0.1:7070/)
si build <dir> -o html/         # one self-contained HTML file per deck + index.html
si build <dir> -o html/ --pdf   # also a PDF per deck (needs headless Chrome)
si build <dir> --handout        # handouts/<deck>.pdf for the audience: slides only (=points / =notes add speaker text)
si build talk.md --narration latest  # talk.mp4 paced and voiced by a teleprompter recording (● Record in si play)
si build talk.md --autoplay     # auto-play (v) voiced: talk.voice/<slide>-<part>.m4a beside the page (=inline: inside it)
si dist decks/ --voice kokoro:af_heart --zip   # the build to hand out: dist/ voiced, dist-zip/decks.zip
si build talk.md --mp4 --voice kokoro  # talk.mp4 narrated from its own Notes: (needs ffmpeg)
si new course --structure       # a project with a structure map in si.conf: folders per kind, sources in md/
si rehearse talk.md             # a recording's pace: planned vs spoken per slide, words per minute
si theme list                   # built-in themes for theme: / --theme
si theme check themes/acme.css  # a .css theme: wrong values, WCAG contrast light and dark (with a passing colour)
                                # (a theme file starting /* si theme: Acme · extends paper */ sets only what it changes)
si theme from logo.svg --use    # a theme from a logo's colours (themes/<name>.css), light and dark, AA; then pick fonts
si new <name>                   # a scaffold deck that uses every rule
si --export example             # the showcase decks, to copy patterns from
si play talk.md --remote --https  # teleprompter / draw pad / clicker on a tablet or phone (keyed LAN port, HTTPS)
si qr https://… --png --svg     # a QR code file (on a slide: <!-- qr: https://… · caption=… -->)
si play talk.md --audience      # the room follows on their phones; <!-- qr: audience --> shows the code,
                                # <!-- poll: id · option · option --> asks them (live bars; · hidden: on the next click);
                                # <!-- cloud: id --> collects a few words each, shown as a word cloud;
                                # their questions arrive in the teleprompter's Q&A tab
si play talk.md --tunnel        # the same for a remote audience (a video call): a temporary public link
si demo test shop.md            # a web demo script (type: demo + app:) run against the web app in headless Chrome:
                                # report.html + report.json in demo-out/shop/, exit 1 on a failure, --junit junit.xml for CI,
                                # --webhook URL [--webhook-format slack|teams|discord|json]: the summary to the team
si demo run shop.md             # the same steps filmed and narrated: ONE file, demo-out/shop/shop.mp4 (title cards,
                                # chapters); more only with --with (comma list, may repeat; or with: in front matter,
                                # demo.with: in si.conf): captions, silent, audio, subtitles (.srt + .vtt), transcript
                                # (.txt), chapters (chapters.txt), clips (per feature), report, readme, vertical
                                # (9:16), highlight (about 60 s), all;
                                # long waits play faster (--fast-forward 3s, --no-fast-forward); --voice, --viewport
si demo draft https://site --out site.md   # a first promo script read from a site (same origin, robots.txt
                                # obeyed, nothing clicked): the site's own words, marked to polish; then si demo test
si demo test docs/demos/        # every demo script in a folder: demo-out/<script>/ each, one combined report, one --junit
si demo test github:owner/repo@v2/demos/ --trust   # demos from a repo at a pin (or "https://…/x.md · sha256 HEX", gist:ID@REV/x.md);
                                # --trust only in CI: a person is shown new code and asked once per pin
si play github:owner/repo@v2/talks/talk.md         # a talk from a repo (si build and si serve too)
si build edit.md                # a video edit (type: video, RULES.md §32): cuts, freezes, speed, inserts, callouts
                                # (bubble, arrow, blur, zoom …), say/music/captions, refilm feature "Name"; times
                                # are the source's; si check edit.md reports lines; si play edit.md previews live
```

## A deck

```markdown
---
title: The promise we print at checkout
author: Ada Lovelace
theme: studio
---

# The promise we print at checkout

Following one parcel, order #4711.

Notes: (0.5 min)
Welcome. This talk follows a single parcel from the click on "buy" to a
doorstep, and the two moments it nearly broke the promise: delivered by Thursday.

---

## Three teams, one promise

- Warehouse, payments and courier each hit their own target
- One order in eleven is still late

Notes: (1 min)
Each team is green on its own dashboard, and the customer still waits. The
promise lives between the teams, so today we follow one order across all of them.

Points: Talking points
- Three hand-offs, three dashboards, no end-to-end owner
- One order in eleven late: the number to remember
```

- `---` on its own line separates slides; front matter comes first.
- A deck shows the simple-ideas logo (a "Made with simple-ideas.org" link) at
  the left of its controls; `made-with: off` in the front matter removes it (for a client deck,
  ask or follow the owner's habit).
- `# H1` makes a title or section slide; `## H2` starts a content slide.
- Directives are HTML comments on their own line: `<!-- layout: two-col -->`,
  `<!-- column -->`, `<!-- steps -->`, `<!-- svg: assets/flow.svg words -->`,
  `<!-- background: … -->`, `<!-- class: … -->`, `<!-- eyebrow: … -->`,
  `<!-- footer: off -->`, `<!-- include: sections/01-intro.md -->`. An unknown
  directive is an error in `si check`; `si rules` lists them all.
- `<!-- transition: morph -->` moves what two slides in a row share (the same
  heading, picture or words, or a block named with `<!-- id: name -->` on
  both) from its old place to its new one; use it to show one idea growing or
  moving, not on every slide.
- Ten motion transitions: `<!-- transition: cube|flip|iris|wipe|shatter|depth|blinds|portal|glitch|stack -->`
  (a length may follow: `cube 1.2s`); going back plays the mirror. `portal`
  flies into the block named `<!-- id: x -->` (or the first picture) on the
  slide before. Pick one or two for a talk, for the moments that earn them.
- Build animations on the next block: `<!-- animate: type|words|highlight|count|draw|decode|confetti -->`
  (with its `<!-- step -->`, else when the slide arrives; `highlight` paints
  `==marks==`, `count` rolls the digits, `draw` strokes an `svg:` canvas or
  stage diagram). Lists: `<!-- steps: focus -->`, `<!-- steps: deal -->`,
  `<!-- steps: reorder -->` (one step that re-sorts by each item's last
  number, highest first, or `reorder 2 3 1`). Each is one more `[CLICK]` only
  when it has a step.
- In 3D, sparingly: `<!-- animate: tilt -->` (layers that follow the pointer),
  `<!-- steps: carousel -->` (a ring of cards, one turn per step),
  `<!-- animate: explode -->` and `<!-- animate: orbit -->` on a list (plates
  pulling apart; the first item orbited by the rest), `<!-- animate: flap -->`
  (split-flap letters), `<!-- animate: flyin -->` (words from far behind).
- In an article, guide or book, `animate:` and `steps: focus|deal|reorder|carousel`
  play once when scrolled into view (no `[CLICK]`; `tilt` is slide-only).
- A jump (link, overview, find) plays the target slide's transition.
- A long talk is a thin main deck plus one file per section under
  `sections/`, pulled in with `<!-- include: -->`.

## Teleprompter vs Speaker Notes: the most important rule

Every slide can carry two blocks. They are different things.

**`Notes:` is the teleprompter.** It is what the speaker says to the public,
word for word, about what is on the slide. The speaker reads it aloud from the
teleprompter, so write it exactly as it will be spoken: full sentences, in the
speaker's voice, addressed to the audience.

- Never put instructions to the speaker in `Notes:`. No "pause here",
  "mention the retry", "tell them about…", "explain that…", "press next",
  "click to reveal", "skip this in a short slot", "read slowly".
- Never describe the slide or the tool: no "this slide shows…", "on the left
  you can see the layout…", "the canvas stays on screen", "on a phone the
  columns stack".
- Talk about the content itself. Bad: `Mention that the retry fixed most
  declines.` Good: `One retry thirty seconds later fixed most of the declines.`
- `(N min)` after `Notes:` is the slide's planned time: `Notes: (1.5 min)`.
  Give every slide one; the deck total is their sum.
- **`[CLICK]` is the one exception (recommended):** on a slide with build
  steps, a canvas or a stage animation, write `[CLICK]` in the script exactly
  where the speaker advances, one per step (and at most one more for the next
  slide). The teleprompter shows it as a ▶ CLICK badge; it is never read
  aloud. `The token turns red. [CLICK] Thirty seconds later the retry goes
  through.` Auto-play (`v`, `si build --autoplay`) reads the script aloud
  and advances at each cue, so the cues must match the steps (`si check`
  warns when they do not); that is one more reason the script must be words
  a voice can say, with no stage directions.
- **`[TERM Name: command]` and `[BROWSER Name]` are the other allowed marks**
  (RULES.md §11), for a talk that shows `si play`'s own tools: where the
  script says them, the drawer's shell tab `Name` opens and runs the command,
  or the `browser:` link `Name` opens in a window over the slides (`[TERM
  close]`, `[BROWSER close]` put them away). They are never read aloud, are no
  `[CLICK]` (no advance), and `si build --mp4 --voice` films them where they
  are said, after running the deck's `setup:` / `start:` (`--no-live` skips
  them). A `[BROWSER Name]` needs a `browser:` link with that name;
  `· at X,Y · size WxH · zoom N%` after the name place the window (a filmed
  console at `zoom 125%` is readable at 1080p), and `[BROWSER Name: URL]`
  takes the open window to another page instead of opening a second one.
  `[TERM Name · opacity 80%]` (40 % to 100 %) lets the slide show through
  the drawer while the commands run (si.conf `terminal.opacity: 85%` sets
  the default); `· split right|down`, `· max|min` and `· typing
  slow|fast` after the name split the drawer, size it and pace the typing.

**`Points:` is the Speaker Notes tab.** It holds the main points of the
topic, as short bullets the speaker glances at to talk freely instead of
reading. Reminders meant only for the speaker (pace, emphasis, what to skip,
likely questions and their answers) go here, never in `Notes:`.

```markdown
Notes: (1.5 min)
The token reaches payments and turns red: the bank declined the card.
Thirty seconds later one retry goes through, and the order is paid.

Points: Payment retry
- Declined at 21:03, paid at 21:05: one idempotent retry
- Most night-time declines are timeouts, not fraud
- Pause after the red tile
```

Both blocks are hidden on the slides and run to the end of the slide (or to
the other block's line).

**Two or more presenters.** List them in the front matter (`speakers: Ana,
Felipe`) and give each one a script: `Notes[Name]:` is that speaker's
verbatim script (spoken sentences, `[CLICK]` included, the same rules as
`Notes:`), `Points[Name]:` their own points and reminders. Plain `Notes:` is
the first speaker's. Order on a slide is speaking order; put a `[CLICK]` where
the turn passes, and count the cues of every speaker together (one per build
step, plus at most one for the next slide). Each teleprompter shows its
speaker's script, the others as cue lines.

```markdown
Notes[Ana]: (1 min)
The token reaches payments and turns red. [CLICK] Felipe built what happens next. [CLICK]

Notes[Felipe]: (0.5 min)
Thank you, Ana. One retry, thirty seconds later, and the order is paid.

Points[Felipe]:
- If asked: a real fraud decline is never retried
```

## Video and linked files

`![Caption](clip.mp4)` (also `.webm`, `.mov`, `.m4v`, `.ogv`) is a player on a
slide or a page, never an `<img>`; `<!-- image: poster=still.jpg -->` before it
gives it a still. Videos, linked local files (`[The slides (PDF)](talk.pdf)`,
`.zip`, `.csv`) and the `src` of raw `<video>`/`<source>`/`<audio>` are copied
beside the built page, never inlined; a missing one fails `si check`.

For a real player (si's own controls, captions, chapters, a dialog over the
dimmed page) use the `video` fence; the body is the caption:

````markdown
```video src="clips/intro.mp4" mode=modal title="The complete film"
The whole story, end to end.
```
````

`mode=inline|modal|facade`, `captions=x.vtt`, `chapters=x.txt` (`0:00 Title`
lines; default: `<video>.vtt` and `<video>.chapters.txt` beside the video),
`group=` (modal players with the same group share ‹ ›), `start=1:05`,
`hud=on|native|off`, `poster=`, `width=`, `aspect=`, `autoplay`, `loop`,
`muted`. `![](x.mp4)` in a document and a course's video lessons use the same
player. For a page si did not build: `si --export player` (two files; any
element with `data-video="clip.mp4"` becomes a player).

## Video edits

A `type: video` file finishes a recording: `source:` the video, then one line
per touch under `## Timeline`, `- TIME · action · option`, at source times
(`1:34`, `1:36–1:46`, `end`, `at said "words"`, `at chapter "Name" + 2s`).
Positions are source pixels (`820,410`), percentages or words (`top-right`);
rectangles `X,Y WxH`. Blur anything secret (`blur RECT`), it is removed by
ffmpeg. A callout or a blur can move (`· to 100,200 → 400,300 over 2s`,
`· path A B C`; a rectangle's place may carry a size, `→ 400,300 300x90`);
`captions words` marks the word being said; `--with highlight` cuts a reel
of the lines marked `· highlight` (else each chapter's first sentence).
Run `si check edit.md`, then `si build edit.md`, then look at frames
(`ffmpeg -ss T -i out.mp4 -frames:v 1 f.png`) before you report it done.

## Documents: articles, guides, labs

Not everything is a slide deck. Pick the type by what the reader does:

| They will | Write | How |
|---|---|---|
| watch a talk | a deck | the default; `---` between slides |
| read one long piece | an article | `type: article`, a `description:` lede, `##` sections |
| follow steps over several pages | a guide | a folder with `_nav.md` (the page order), one topic per page |
| do hands-on work on one page | a lab | `type: lab`, `## Step N:` headings |
| look things up, read cover to cover | a book | a guide folder whose `_nav.md` says `type: book`: parts, chapters, appendices |
| run a live demo (the presenter) | a demo script | `type: demo`, `> Say:` lines, every command followed by its expected output |
| show and test a web app, feature by feature | a web demo | `type: demo` with `app:` (a URL or the app's folder), `## Feature`, `What it does:`, `Say:` lines, then steps as list items (`go`, `click "Pay"`, `type "…" into "Field"`, `expect text "Paid"`); run `si demo test` |
| browse several kinds of content | a site | a folder with `_site.md` (a `navigator:`, a menu list; `logo:`, `favicon:`, `touch-icon:`, `og-image:` are opt-in branding), plain pages, plus articles, talks and guide folders |
| a résumé, a portfolio, a product or event page | a site of that kind | start with `si new <name> --type website --kind resume\|portfolio\|landing`, then replace the content; a landing hero is the page's title, `description:` and its own `cta:` |
| show code changing, step by step, in a window | a code show | fences with `window=mac` and the same `id=`, one per step, `<!-- callout: LINE text -->` after a fence |
| explore a topic and how its parts connect | a mind map | `type: mindmap`, a `# Title`, then a nested list of topics; or a ```` ```mindmap ```` fence on a slide or in a document; `view: 3d` (or `view=3d`) for pills on a floor with linked maps as floors above; `kind: bricks` (studded bricks) or `kind: toy` (cartoon island) for other 3D looks |
| show numbers changing (a ranking over quarters, a share that grows, one table seen as bars then a donut) | an animated chart (RULES.md §33) | a ```` ```chart bar\|column\|line\|area\|donut\|pie\|progress\|bar3d\|donut3d\|funnel3d ```` fence on a slide or in a document, its body a Markdown table (labels, then number columns); `steps` (each number column is one click, the header shown big), `sort`, `race` (sort + steps, each step rescaled), `stacked`, `title=`, `unit=%`, `explode="Label"` (donut, pie, donut3d: the slice lifts out on its own click); fences with the same `id=` in a row are one show that turns one kind into the next (bars fold into a donut's arcs, a line becomes an area), and the same `id=` on the next slide carries on; one `[CLICK]` per step in `Notes:`; `si build x.md --png --svg` writes `x-chart-1.png` per chart and `x-chart-1-step-2.png` per step (3D: PNG only) |
| show things moving between parts of a system (an order travelling, a token passed down a line, a queue and its consumer, a message fanned out) | a scene (RULES.md §34) | a ```` ```scene ```` fence on a slide or in a document: first name the blocks (`box Shop`, `row A, B, C`, `column …`, `grid …`, optional `at 30,60` in percent; unplaced blocks are laid out for you), then one line per click: `parcel flies A → B` (`· straight`), `token hops A → B → C`, `X morphs → Event circle → Message diamond`, `X splits → A, B, C`, `parcels merge → D`, `swap A ↔ B`, `tiles assemble 3×3`, `tiles scatter` / `X scatters`, `queue orders · Billing takes 3`, `Billing takes 2`, `X fans out → A, B`, `X opens → Pick, Pack, Ship`, `route A → B → C`, `parcel drops into X`; `->` works too; `· slow`, `· fast`, `· 2s`; one `[CLICK]` per line in `Notes:`; `si check` names unknown verbs and blocks with the fence line; `si build x.md --png --svg` writes `x-scene-1-step-1.png` per step |
| show something in 3D (network layers that pull apart, a house or a building, servers, databases and clouds joined by arrows) | a 3D model (RULES.md §47) | a ```` ```3d ```` fence (`camera=iso`, `spin=slow`, `ground=plate`, `controls=bottom-right` for the Rotate / Stop button shown on hover, `off` for none): `stack Name · numbers` with indented `- Layer {note="…" color=…}` lines (top first); `house Name` with `block WxDxH on=1 shift=x,z · window · door · glass right · bay · lattice` and `tank on=2 at=back-left`; `building Name · floors=3 windows=4 entrance trees`; small models `laptop monitor phone server rack router switch firewall antenna database cloud container lock person tree box sphere cylinder cone pyramid` (`· color=`); `A -> B` arrows; one click per `step explode`, `step lift Name`, `step packet A -> B`, `step focus Name`, `step spin`, one `[CLICK]` each in `Notes:` |
| lay a few items out as moving cards (steps that climb, a hand of cards, a team round its lead, falling blocks) | an arrangement (RULES.md §48) | `<!-- arrange: fan\|stairs\|spiral\|iso\|zigzag\|ring\|flip\|ripple\|tunnel\|fold\|blinds\|fall -->` above a list, one card per item (words, a picture, or both); an all-bold item is the highlight; one click for the whole list, or `· one by one` for one per item, one `[CLICK]` each in `Notes:` |
| give cards a look (a ticket, a glowing plan, a stacked group) | a card style | `<!-- cards: 3 · style=NAME -->` for the grid, or `### Title · style=NAME` for one card: `simple outline accent stacked floating split fold ticket dashed offset glass gradient inset cut glow` |
| take in a story's numbers at a glance (a report, a class, one slide) | an infographic | `type: infographic`, `title:`, `subtitle:`, `orientation: landscape` (a 16:9 slide, `Notes:` after the last block, `steps: on` for a block per click) or `portrait` (a tall poster); each `## heading · kind` is a block: `stat` (the number is the heading), `compare` and `chart=bar\|column\|line\|area\|donut\|pie\|progress\|bar3d\|donut3d\|funnel3d` (from a Markdown table of numbers; a line chart places years and dates at their real value), `steps`, `quote`, `icons`, `image`, `sources`; `wide`, `tall`, `accent` for the grid; or an ```` ```infographic ```` fence on a slide; text shrinks to fit a block down to 60% (`si check` warns past that: shorten the block); `si build x.md --png --pdf --svg` |
| show a system or a process moving (a request's path, a message through a broker) as a GIF or video for social posts | an animated infographic | `type: infographic`, `animate: build` (once) or `loop`, `duration: 12s`, `aspect: phone\|story\|portrait\|square\|landscape\|1080x1350`; a `## The path · flow` block of paths (`Client -> API -[SQL]-> Database`, one per line, an arrow back is fine; icons `[user] Client`, `[db] Orders`; `· dir=lr\|tb`); per block `· enter=fade\|rise\|grow\|count · at=3s`; `si build x.md --gif --mp4 --png` (`--size phone,square` for several); look at frames of the GIF, not only the page |

- **Guides:** write `_nav.md` first (front matter for the guide-wide
  settings, then a nested list: `- [Title](page.md)` pages, plain items as
  section headings). Each page has its own `# Title` and a one-sentence
  `description:`. Link to other pages by their `.md` file, with an anchor when
  useful (`install.md#step-2-start-the-stack`). Shared bands go in
  `_header.md` / `_footer.md`. Run `si check <guide>`: it reports missing
  pages, broken links and anchors, and pages `_nav.md` forgot.
- **Navigator layout:** `nav:` in `_nav.md`, `_site.md` or `_course.md` (or
  si.conf) places the menu: `left` (default), `right`, `top`, `bottom`, plus
  `sticky` / `not-sticky`, `accordion`, `collapsed`, `numbered` (RULES.md §20,
  §28). Do not hand-style the menu: themes draw it from the `--si-*` tokens.
- **Courses** (RULES.md §28): a folder with `_course.md`; top-level items are
  modules (`- Module 1: Title`), the links under them lessons. A lesson's kind
  comes from its target: a page is a reading, `type: deck` slides, a `.mp4` (or
  a `type: demo` with `app:`) a video, `type: lab` a lab, `type: demo` without
  `app:` an instructor demo, `type: quiz` a quiz; a filmed demo (`app:`) with
  `· kind=demo` is a learner lesson labelled Demo (its video, like Video); `· kind=…`, `· minutes=…`,
  `· prerequisites=…` after a link override. A deck lesson for self-paced
  learners can be its narrated video: `[Title](03/deck.md) · kind=video · pdf`
  (`· handout`, `· slides` too); `si build` films `deck.mp4` with `.vtt`
  captions, a `deck.poster.jpg` still (the first slide; `· poster=cover.jpg` or
  `· poster=off` to change it) and `deck.pdf` beside the deck when missing or
  older than the deck or any file it includes; commit them so builds never
  film. In a course, `nav: … numbered` numbers lessons 1.1, 1.2 in each
  module. Give each lesson a one-sentence
  `description:` and, when the estimate is wrong, `minutes:`. Quizzes: `## `
  questions, `- [x]` right answers, `> Explanation: …`, `pass: 70%`; a
  ```` ```quiz ```` fence works in any lesson. A lab's answer goes between
  `<!-- solution -->` and `<!-- end -->`. A note only the instructor sees is
  `instructor: …` in a lesson's front matter, never in its text. Learner build
  `si build course/`, instructor build `--instructor`; `si check course/`.
  For an LMS `--scorm` (one SCO per lesson) or `--scorm=single`; printed
  handouts `--pdf` (workbook) and `--instructor --pdf` (instructor guide);
  `si publish course/ --to skilljar --base-url URL` (a dry run without
  `--yes`). A quiz is a self-check, not a secure exam: never promise learners
  it is graded securely.
- **Course results** (RULES.md §28): `webhook: https://…` in `_course.md` (or
  si.conf `course.webhook:`) sends `lesson.completed`, `quiz.submitted`,
  `lab.step.checked`, `demo.watched`, `course.completed` from the learner's
  browser; `webhook-format: json|slack|teams|discord|xapi`, `webhook-events:`,
  `webhook-learner: ask`, `webhook-consent: required`, `webhook-notice:`,
  `webhook-base: https://…` (where the course is published: stable xAPI
  activity ids; without it a course opened from disk uses `urn:si:course:…`).
  Only `https://` (or `relay`: `si serve --relay` forwards and signs with
  `webhook-secret:` from the user's own si.conf / `SI_WEBHOOK_SECRET`:
  `X-Si-Timestamp` + `X-Si-Signature` over `"<timestamp>.<body>"`; tell
  receivers to refuse a timestamp over 5 minutes off). Never
  put a secret in `_course.md`: `webhook-token:` and `webhook-auth:` are
  visible in the page. A lab step can check itself: `<!-- check: command ·
  expect "text" · exit 0 -->` (a ✓ Check button in `si play`, a "Run this to
  check" box in every build). CI: `si demo test … --webhook URL
  --webhook-format slack` posts the run's summary. A live class: `si serve
  course/ --class --addr 0.0.0.0:8000` (no `webhook:` needed) shows the
  trainer learners by lessons, who's stuck, quiz questions most got wrong
  (by title) and a CSV at `/_si/class` (loopback, or the keyed link si
  prints); events are kept in `.si/class/<date>.jsonl` and earlier days
  open from its Day picker. The Studio's Class mode starts it from the editor
  (dashboard, link and QR inside); `si play course/ --terminal --class`
  shows it as text in the terminal.
- **Project structure** (RULES.md §31): when a project has many kinds of
  output (decks, labs, a site, videos, zips), a `structure:` block in the
  project's si.conf maps each to a folder: one folder per line, nested by
  indentation, names ending in `/`, then the kinds (`deck`, `lab`, `site`,
  `image`, `video`, `deck:pdf`, `course:scorm`, `deck:zip`, `html/:zip`).
  `si build <project>` writes each kind there and rewrites the links; keep
  sources in the `markdown` folder and link between sources as usual (by
  `.md` file and relative picture paths), never to built paths. Run `si
  check <project>`: it warns about empty folder bundles, kinds with no folder
  and sources in the wrong folder (a kind bundle with no source yet, such as
  `course:scorm` before the course, is only a note). `deck:zip` carries the
  pages the decks link to (index, labs) and what those link to, so every
  link in the zip works. `si build md/talk.md` (or a guide folder) inside such
  a project builds the whole project with its map. No block: the flat layout.
- **Steps:** in a lab or a guide, `## Step 1: Start the stack` shows a
  numbered badge. Put the time and prerequisites in a key/value table at the
  top (`| | |` header, then `| **Time** | 10 minutes |`).
- **Every command block** is followed by what the reader should see, in a
  `text` block.
- **Code:** include real files instead of pasting them
  (`<!-- include: src/App.java tag=retry -->`; add `lang=xml` when the file's
  name does not say its language, e.g. `NuGet.config`; mark the region with
  `// tag::retry[]` … `// end::retry[]`; quote a title with spaces:
  `title="Retry (part one)"`), prefer `tag=` over `lines=`, explain
  lines with `<1>` callouts (a `// <1>` marker on the line, a `<1> text` line
  after the block) instead of prose about line numbers, highlight what matters
  with `hl=`, and put the same code in several languages in `<!-- tabs -->`.
  Code that lives in a repo comes from the repo: paste a GitHub **permalink**
  (`<!-- code: https://github.com/OWNER/REPO/blob/COMMIT/path#L5-L10 -->`), pin
  a commit (never `main`), and show a change with
  `<!-- diff: https://github.com/OWNER/REPO/commit/SHA path=src/x.go -->`.
  `si check --offline` in CI proves the page builds from the cache.
- **No raw HTML for common pieces:** a highlighted phrase is `==text==`; a
  status pill is `<!-- badge: text · ok -->`; a logo lockup is
  `<!-- logo: path/logo.svg × Partner -->` (or `<!-- logo: × Partner -->` for
  the theme's own logo); a QR code is `<!-- qr: https://… · caption=… -->`
  (never a pasted QR picture); a card grid is `<!-- cards: 2 -->` then `### Title · tag ·
  teal` per card. They work on slides and in documents (RULES.md §13, §23).
  `si fix <dir>` converts existing raw HTML.
- **Fonts:** never link a font stylesheet; set `fonts: heading=Family:600,
  body=Family:400;700` (Google by default; `bunny:`, `fontshare:`,
  `fontsource:` or a local `.woff2`) and si inlines it (RULES.md §15).
- **Sites:** pages are plain pages (no `---` slides); a talk inside a site
  says `type: deck`. Use the plugins (`alert`, `badge`, `event`, `accordion`,
  `modal` … `end`, `carousel`, `embed`) for interaction instead of raw HTML or
  script, and `embed:` to show an article, deck slides or a guide on a page.
  A `·` in a plugin's text starts an option; reword instead (RULES.md §23).
- **Books:** number nothing by hand: si numbers chapters, sections, figures
  (an image with a title) and tables (a `Table: caption` line after the
  table). Refer with empty links (`[](#fig-…)`, `[](02-x.md#section-id)`) so the
  numbers stay right, and mark index terms with `((term))` / `(((term)))`.
  For a publisher: `si build book/ --pdf` (paginated, contents with page
  numbers), `--docx` (Word), `--md` (one file and one per chapter),
  `--rtf`, `--epub` (RULES.md §21).
- **Mind maps** (RULES.md §24): one list item per topic, nested lists for
  children, short topic text (a few words). Link maps with `→ other.md` (one
  file per map; they are inlined and open with a zoom) or, in one file,
  `---` + `# Title {#id}` and `→ #id`. `→ slides: talk.md#7` opens a slide,
  `→ https://…` a page. Options go in braces at the end:
  `{badge=Thu collapsed pos=40,-12 branch-pos=0,30}`; `[!sticky] text` is a
  sticky note; a fenced code block inside an item is a code topic; `![alt](img)`
  puts a picture in a topic. Look: `layout:` map/right/org/radial, `lines:`
  curved/straight/orthogonal/tapered, `nodes:` box/pill/underline, `map-theme:`
  auto/harbor/blueprint/ink/garden, `flow: on` for dots along the lines (a
  fence: `layout= lines= nodes= theme= flow=`). On a slide, ```` ```mindmap steps ````
  reveals one first-level branch per click: write one `[CLICK]` per branch in
  `Notes:`. Exports: `si build map.md --svg --png --pdf` (a `view: 3d` map:
  PNG and PDF of the 3D view, plus `map-<id>.png` per map on a page of several;
  3D has no SVG, `--svg` writes the 2D map); other tools:
  `si mindmap import file.opml|.mm|.xmind|.mmd`, `si mindmap export map.md --to
  opml|freemind|xmind|xmind8|mermaid` (`xmind8`: the legacy XMind 8 file). The Studio edits maps visually (Map view);
  the Markdown it writes is the same you would write by hand.
  Keep one idea per branch and at most about seven branches per map; move
  detail into a linked map instead of a deep tree.
- **Architecture pages** (RULES.md §35): `type: architecture`, `subtitle:`;
  each `## section` is numbered and its first paragraph is the lead; a list
  whose every item is `` - `tag` **Title** — body `` becomes cards, `> …` a
  note, a ```` ```flow ```` fence the stage diagram, `**Name** — what` lines
  a definition list, and the ordered list of a `## Phases` section phase
  cards (end the current one with `(now)`). Keep the author's sections; do
  not invent numbers or decisions.
- **Design pages** (RULES.md §42): `type: design`, `status:`, `description:`,
  `tags:`; each `## section` under a rule with its first paragraph as lead;
  a code fence followed directly by a diagram/chart/flow fence is a pair
  (source beside drawing); ```` ```layers ```` `Name · size · note · ok`,
  ```` ```steps ```` ``Title · `command` · text``, ```` ```tree ```` and
  ```` ```console ```` draw a stack, numbered steps, a file tree and a
  terminal; `> [!WARNING]` and `> [!IMPORTANT]` are notes. Same in AsciiDoc.
- **Greeting cards** (RULES.md §44): `type: greeting`, `occasion:` (one of
  christmas, halloween, birthday, new-year, thanks, wedding, baby,
  graduation, valentine, get-well, farewell, none), `to:`, `from:`, optional `print: fold`; the parts are
  `## Front` (one `# ` heading: the big words), `## Inside` (a few short
  sentences), optional `## Left` and `## Back`. Write the message the person
  asked for; never invent names. On a slide `<!-- greeting: card.md -->` is
  one build step (one `[CLICK]`). Same in AsciiDoc (`:occasion:`, `== Inside`).
- **Status boards** (RULES.md §36): `type: status`; `updated:`, `meta:` items
  `- label: value | ok|warn|plain`, `tiles:` items `- num: …; lbl: …; sub: …`
  (`gate:` for the one gate, `{open}` `{pct}` `{done}` `{missing}`
  `{improve}` for counted numbers, never a hand-typed percentage); one
  `## Area` per subsystem with `### Done`, `### Missing`, `### Improve`
  lists; trailing `` `P0` ``, `` `partial` ``, `` `gated` ``,
  `` `improvement` `` or a `` `v1.2 · hash` ``; `## Shipped` for the chips.
  A partial or gated item stays in Missing. Ground every item in the repo.
- **Sandbox labs** (RULES.md §37): a `type: lab` with `sandbox: image:tag`
  (pinned; `docker:28-dind` or an image built from it), `sandbox-files:` (a
  folder copied into `/lab`), `sandbox-setup:` / `sandbox-cleanup:`,
  `sandbox-ports: 8080 Shop` and `sandbox-limits:`; link a port as
  `[Shop](sandbox:8080)`; checks run in the box's `/lab`. Write the steps for
  the box (paths under `/lab`, `docker compose` there), never for the
  author's own machine. Put commands in ```` ```bash ```` fences (each gets a
  Run button that types it into the drawer). Needs `si sandbox host init`
  once. For a class (each learner their own box): `si class new <course>
  --roster people.csv`, then `si class start <id> --tunnel`; never put a seat
  code in a page or commit `.si/classes/`.
- **Delivery diagrams** (RULES.md §38): ```` ```kanban ```` (`columns:`,
  cards `ID Title · Column · @who`, `wip: Doing 2`, then `day N` steps with
  `ID → Column`, `ID blocked: why`, `+ ID Title · Column`), ```` ```gantt
  start=YYYY-MM-DD ```` (`Task · 5d · after A`, `milestone`, `section`,
  `today DATE · Task 60%` steps) and ```` ```sequence ```` (`A → B: call`,
  `A --> B: reply`, `note A: text`; §43: `actor`/`database`/`queue` parties,
  `->>` async, `alt …`/`else …`/`end`, `loop`, `opt`, `par`, `create`,
  `destroy`, `numbers` on the fence; activation bars are automatic). One step
  = one `[CLICK]` in `Notes:`.
  `type: diagram` for a page of its own. Use the team's real ids and dates;
  never invent progress. Flow metrics: ```` ```cfd ```` / ```` ```burndown ```` /
  ```` ```throughput ```` from a table of the team's real counts, ```` ```cycle-time ````
  one `ID · YYYY-MM-DD · days` line per finished item; never make numbers up.
  Graphs and maps: ```` ```state ```` (`A → B on event`, `event` steps;
  §43: `[*] → A` start, `A → [*]` end, `A? → B: guard` choices, `state Name:
  A → B` composites, `fork`/`join`, `A: entry / text`),
  ```` ```flowchart ```` (`A → B: label`, `Ready?` decisions, `token` steps;
  RULES.md §43: `## Lane` swimlanes, `· db|io|doc|sub|prep|note|manual|delay`
  shapes, `-->` dashed, `==>` thick, `↔` both ways, `group Name: A, B`,
  `fork A → B, C`, `join B, C → D`, `direction=down`; ```` ```activity ```` for
  UML activity looks),
  ```` ```class ```` (`Name: +id: UUID, +total(): Money`, `A has many B`,
  `A is a B`; §43: `interface`/`abstract`/`enum`/`«x»` kinds, `owns 1..*`
  composition, `holds` aggregation, `implements`, `uses`, `package Name: A, B`,
  the PlantUML symbols `<|--` `*--` `o--` `..>`),
  ```` ```usecase ```` (`actor A`, `system S: case, case`, `A → case, case`,
  `X includes Y`, `X extends Y`), ```` ```er ```` (`Entity: id PK, x_id FK`,
  `A 1 ── * B: label` with 1, 0..1, *, 1..* ends),
  ```` ```wbs ```` (an indented list, `· 3d`), ```` ```storymap ````
  (`## Activity | …`, `release MVP: …`).
- **Listen** (RULES.md §39): `feature: t2s` in a document's front matter (or
  `_nav.md` / `_site.md` for every page) adds a Listen bar under the title
  that reads the page aloud (si build voices it with Kokoro or `voice:` into
  `<page>.voice/`; ship that folder with the page); `t2s-highlight:
  sentence|word|paragraph|off`, `t2s-rate:`, `t2s-voice:`. Code, tables and
  figures are not read; `class="si-t2s-skip"` leaves out more. For
  documents only (decks have auto-play).
- **Timelines** (RULES.md §29): `type: timeline`, then `## Era` headings
  (`· color=#hex` optional) and `### date · title` milestones, each with a
  one- or two-line description and at most one `![caption](img "credit")`
  (a local file or an `https://` picture, inlined at build). Keep dates as the
  source writes them (`c. 300 a.C.`, `2022–2024`) and in chronological order;
  never invent or drop a milestone. `## Fuentes · sources` holds the sources;
  `closing:` the last line; `require: 20 dates, 15 images` lets `si check`
  verify a rubric. `layout: snake` (landscape default, 30 milestones fit
  16:9), `line`, `vertical` (portrait default), `eras` (a column per era with
  a coloured header; 30 fit 16:9), `cards` (picture cards on a dated rail);
  `orientation: portrait` makes a scrolling poster. A landscape page is one slide with one build step per
  era after the first: write one `[CLICK]` per era step in `Notes:`. Export
  with `si build x.md --png --pdf --svg`; credit every picture's licence.
- **Code windows** (RULES.md §25): `window=mac|windows|terminal|none` on a
  code fence draws it as a window (`title="file.go"`, `theme=night|paper|dusk`,
  `backdrop=dusk|ocean|mint|graphite`, `numbers`, `start=N` for the gutter's
  first number, `hl=`); callouts go right
  after the fence, one per line: `<!-- callout: LINE text at=dx,dy -->`. Fences
  in a row with the same `id=` (and `step="name"`) are a show whose steps morph;
  on a slide each extra step is a click (one `[CLICK]` each), and the same id on
  consecutive slides morphs between them. Keep each step small (what changed is
  the point) and use callouts for the why, not to repeat the code.
  A file on disk takes the same options on its include, so the window shows
  the real file: `<!-- include: compose.yaml window=mac numbers hl=3 -->`
  (also `<!-- code: -->`, `id=` shows across files or versions, callouts after
  it; the title is the file name; `as=cat` shows a script under `$ cat`;
  `lines=40-52` numbers the gutter 40 to 52).
  `si code file.md --png --svg --gif` exports them. Leave `at=` out unless the
  author placed the note: dragging it in `si play` or the Studio writes it.
- **Publishing** (RULES.md §26): `linkedin:` (the post text), `tags:`,
  `canonical:` and `cover:` (a link post's picture) in front matter feed `si publish` (LinkedIn, dev.to, Hashnode, Ghost, WordPress); `si publish page.md --to email --mail-to a@x` (or `--for people.csv`, `--pdf`, `--upload s3|gcs|azure`) mails the page's text in the body with its .md (and PDF) attached; it is a dry run unless `--yes`.
  Never run it with `--yes` for the author.
- **Web demos** (RULES.md §27): each `##` is a feature run in a fresh browser; steps
  name elements as a person reads them (`click "Sign in"`, `type "demo" into
  "Username"`, `#id`, `[data-testid=pay]`, `role=button "Pay"`). Every feature
  ends with an `expect` (`text`, `url`, `"X" visible|hidden|disabled|enabled|checked`,
  `no errors`). Secrets are `$VAR` from the environment, never written in the
  script. `Say:` is narration spoken to the viewer (the teleprompter rule), never
  a direction. Run `si demo test <script>`; when a step fails, read expected,
  found and the closest elements in the output, and fix the step or the app.
  `si demo run <script>` films the same steps: keep each `Say:` short (one or
  two sentences: the words set the pace), use `note "…" at "Field"` for what
  the viewer must read (a demo login), and `pronounce: word = how to say it`
  for names the voice gets wrong. It writes one file, `<script>.mp4`; add
  `--with` (or `with:`) only for what the author asked for (`captions`,
  `subtitles`, `clips`, `report`…), and `--with report` when you need the
  report to debug a run. To film one panel, not the page, add `region:
  ".panel"` (or a feature's `Region:` line, `--region`, `--crop x,y,w,h`);
  keep notes inside that region, or they are cut. Leave `voice:` out unless the author asks for
  one (si picks Kokoro af_heart, else the computer's voice); never put an API
  key in the script or in a project si.conf (si ignores it there): the author
  runs `si voice login openai|elevenlabs`. Kokoro installs with `si voice
  install kokoro`; `si voice say "line" --voice kokoro:af_heart` tries a voice.
  The speaker's own voice, offline: `voice: clone:<name>` after `si voice
  install chatterbox` and `si voice clone <name> <recording>`.
- **Web demos with a terminal** (RULES.md §27, Terminals and programs): a
  server the app needs goes in front matter `start: <command> · wait for
  "ready text"` (or `· wait for port N`), never in a `run` step of a feature
  the others depend on. Show a command with `terminal "Name"` then `run
  "command"` (`· wait` when it must finish first; `· exit 1` or `· fails` when
  it must fail, an error on purpose) and check it with `expect output "text"`; write `- browser` before any browser step that follows a
  terminal. A workload for one feature is `start "…" as NAME`, then `stop NAME`
  and `expect NAME exited 0`. A server and its client side by side:
  `terminal split right` (or `down`), then `run "…" in 2` / `expect output
  "…" in 1` or `focus 2`. Every program is stopped for you; do not add
  `kill` steps. Run `si check` (it follows the scenes), then `si demo test`;
  a failed `expect output` shows the terminal's last 40 lines.
- **Web demos on the deck itself** (RULES.md §27, The deck on stage): to film
  the slides with `si play`'s drawer and browser windows over them, set
  `app: talk.md` (si demo starts and stops `si play`, and waits past the
  deck's own `setup:` before the demo's `prepare:`: give a stack to one of
  them, not both), then `embed-terminal
  "Lab 1"` + `run "…"` / `expect output "…"`, `embed-browser "Console" · at
  700,60 · size 640x420`, `click "Queues" in embed-browser "Console"`, `slide
  3`, `next`, `prev`, `embed-terminal close`; `embed-terminal "Lab 1" ·
  opacity 80%` keeps the slide visible through the drawer. Never drive the drawer with
  si's CSS classes (`.si-term`, `[data-act=…]`): they are not a contract;
  `window.siPlay` (RULES.md §14) is.
- **Web demo selectors** (RULES.md §27): name elements the way a person
  does, `"Pay"`; when a selector is needed, `form .name input`, `nav a`,
  `#cart .total` and `button.pay` are read as CSS. On Windows the terminal
  scenes run PowerShell under ConPTY (`shell: cmd` on pipes): write commands
  for the shell the demo names.
- **Web demos, before and after** (RULES.md §27, Before and after; Scripts
  from anywhere): the run's own set-up goes in front matter, in the order it
  must happen: `start:` (a program), `prepare:` (alias `step:`, a command that
  must exit 0; `· within 5m` when it is slow), more `start:` lines; `setup:`
  runs before each feature, `stop:` after the last (programs still up),
  `cleanup:` last (removes what was made). They always run, so never add
  clean-up steps to a feature. Checks before or after the features go in `##
  Before` and `## After` (never filmed, not features: no `Say:` there). A
  script from elsewhere is always pinned: `gist:ID@REV`,
  `github:owner/repo@TAG/path.sh`, `https://… · sha256 HEX`; never write one
  without its pin, and never add `--trust` to a command a person runs (CI
  only). A demo or deck shared as a URL lists the files it needs beside it in
  `files: path · sha256 HEX, …` (each with its own fingerprint); a gist
  (`gist:ID/demo.md`) brings all its files.
- **A talk that sets itself up** (RULES.md §14): a deck that shows something
  live sets it up in front matter, `setup:` (must finish) and `start: <cmd> as
  NAME · wait for "ready"` in the order needed, `stop:` and `cleanup:` to tear
  down; `si play` and `si serve` run them, `si build` never does. Keep them
  local commands unless the author names a pinned source.
- **Web demo videos that edit themselves** (RULES.md §27, Transitions, camera,
  spotlight, windows and drag): every scene change already fades (0.4 s); set
  `transition: slide` (or `cut`) in front matter, or `· pop` after one `go`,
  `browser`, `terminal "…"` or `window …` step, only when the author asks.
  Use `zoom to "Element"` … `zoom out` for the one or two moments the viewer
  must read something small, and `spotlight "Element"` (`· label "…"`) when
  the narration points at one control; both are checks in `si demo test`.
  `window "name"` films a popup or tab the app opened (`window main` comes
  back); `drag from "A" to "B"` (or `from X,Y to X,Y`, `by DX,DY`) is a real
  drag. `What it does:` is shown as written: start it lower case only when the
  word is (si).
- **Web demo promos** (RULES.md §27, Promo kit): for a public site, start from
  `si demo draft <url> --out promo.md`, then rewrite every `Say:` under a
  `<!-- draft: polish this line -->` mark as narration (keep to what the site
  itself says: no figures, customers or claims it does not state) and delete
  the marks. Put `session: keep` in front matter and accept a cookie banner in
  `## Before`, never in a feature. Leave `header-offset:` out (auto finds a
  sticky header) unless a step lands under it. Reach into an iframe with
  `… in frame .selector`. Brand only with what the author gives you: `intro:`,
  `outro:`, `logo:`, `url:`, `music:` (a file they own), `theme:` (a
  built-in, or their theme `.css` file), `vertical-fill:` (blur, theme or
  color #hex),
  `Lower-third: Name · Role` for a real person who agreed; never invent a
  logo, a name or music. Add `--with vertical` or `--with highlight` only when
  asked.
- **Sites** take opt-in branding in `_site.md`: `logo: brand/mark.svg Name` (a
  picture with the name), `favicon:`, `touch-icon:`, `og-image:` (an https URL)
  and `version: v1.2.0 → <release notes URL>`. Never add si's own logo to a
  page you build for someone. A page only a button or a link should reach (a
  contact page behind `cta:`) takes `unlisted: true`: built as a full site page
  (same navigator, header, footer, shell and theme as the listed pages),
  linkable, only kept out of the menu; a page in no menu and not unlisted is an
  orphan and is not built.
- Problems with si itself: `si report` prints a prefilled GitHub issue link;
  `si --version --verbose` shows the build, links and credits.
- `si --export example --type guide` (or `article`, `lab`, `book`, `course`, `infographic`, `all`)
  writes a working example to copy from.

## Slide content

- Slides carry content, never instructions: no "press the arrow", "this slide
  demonstrates the two-column layout". A deck is a real talk.
- One idea per slide; a claim as the heading beats a topic label. No wall of
  text: prefer a layout (`two-col`, `big-number`, `quote`), an inline SVG
  diagram coloured with `--si-*` tokens, a `stage` flow, or a short code block.
- Keep it fluid: image sizes in `%`, `em` or `cqi` (never `px`); SVGs need a
  `viewBox`. The layout reflows from a phone to 4K by itself.
- A deck is self-contained: local images, fonts and media are inlined at
  build time. Do not link external scripts, fonts or images.
- Do not edit the generated HTML; change the markdown and rebuild.

## Before you finish

1. `si check <dir>` reports no problems.
2. Look at the result: `si build` and screenshot a few slides headless
   (`chrome-headless-shell --screenshot=out.png --window-size=1440,900
   file://…/deck.html#3`; it uses half the memory of `chrome --headless=new`), at a wide and a narrow size. A deck that passes
   `si check` can still look wrong.
3. Read the `Notes:` of every slide you touched aloud in your head: if a line
   tells the speaker what to do instead of saying something to the audience,
   rewrite it, or move it to `Points:`.

## References (one per section of the full rules)

- [Overview](references/00-overview.md)
- [1. Decks and files](references/01-decks-and-files.md)
- [2. Front matter](references/02-front-matter.md)
- [3. Slides and headings](references/03-slides-and-headings.md)
- [4. Directives](references/04-directives.md)
- [5. Layouts and columns](references/05-layouts-and-columns.md)
- [6. Transitions](references/06-transitions.md)
- [7. Backgrounds](references/07-backgrounds.md)
- [8. Images](references/08-images.md)
- [9. Build steps](references/09-build-steps.md)
- [10. Animated SVG canvases](references/10-animated-svg-canvases.md)
- [11. Speaker notes and the teleprompter](references/11-speaker-notes-and-the-teleprompter.md)
- [12. Includes](references/12-includes.md)
- [13. Code, Mermaid, stage diagrams, tables, links](references/13-code-mermaid-stage-diagrams-tables-links.md)
- [14. Presenting: keys, touch, overview, print](references/14-presenting-keys-touch-overview-print.md)
- [15. Styling: themes and your own CSS](references/15-styling-themes-and-your-own-css.md)
- [16. Configuring keys and features (si.conf)](references/16-configuring-keys-and-features-si-conf.md)
- [17. What si check reports](references/17-what-si-check-reports.md)
- [18. Lab documents](references/18-lab-documents.md)
- [19. Articles](references/19-articles.md)
- [20. Guides (tutorials)](references/20-guides-tutorials.md)
- [21. Books (references)](references/21-books-references.md)
- [22. Demo scripts](references/22-demo-scripts.md)
- [23. Sites](references/23-sites.md)
- [24. Mind maps](references/24-mind-maps.md)
- [25. Code windows and code shows](references/25-code-windows-and-code-shows.md)
- [26. Publishing](references/26-publishing.md)
- [27. Web demos](references/27-web-demos.md)
- [28. Courses](references/28-courses.md)
- [29. Timelines](references/29-timelines.md)
- [30. Infographics](references/30-infographics.md)
- [31. Project structure](references/31-project-structure.md)
- [32. Video edits](references/32-video-edits.md)
- [33. Animated charts](references/33-animated-charts.md)
- [34. Scenes: objects that move](references/34-scenes-objects-that-move.md)
- [35. Architecture pages](references/35-architecture-pages.md)
- [36. Status boards](references/36-status-boards.md)
- [37. Sandbox labs](references/37-sandbox-labs.md)
- [38. Delivery diagrams](references/38-delivery-diagrams.md)
- [39. Listen: text to speech](references/39-listen-text-to-speech.md)
- [40. Task lists](references/40-task-lists.md)
- [41. Flash cards](references/41-flash-cards.md)
- [42. Design pages](references/42-design-pages.md)
- [43. Flowcharts and UML](references/43-flowcharts-and-uml.md)
- [44. Greeting cards](references/44-greeting-cards.md)
- [45. Meetings: evidence before follow-up](references/45-meetings-evidence-before-follow-up.md)
- [46. Screenplays and stage plays](references/46-screenplays-and-stage-plays.md)
- [47. 3D models](references/47-3d-models.md)
- [48. Arrangements](references/48-arrangements.md)
- [49. House style and extensions](references/49-house-style-and-extensions.md)
