# 11. Speaker notes and the teleprompter

```markdown
Notes: (1.5 min)
The token reaches payments and turns red: the bank declined the card.
Thirty seconds later one retry goes through, and the order is paid.

Points: What to cover, not a script
- Payments goes red: the retry kicks in after 30s
- Pause after the red tile; this is the moment to remember
```

- A line starting with `Notes:` starts the slide's **verbatim teleprompter
  script**: the words the speaker says to the audience, word for word, about
  what is on the slide. Write it as speech, never as instructions to the
  speaker: no "pause here", "mention X", "tell them", "press next", "this slide
  shows". Everything after it, to the end of the slide (or a `Points:` line),
  is the script (markdown).
- **`[CLICK]` cues (recommended on slides with build steps or animations).**
  Write `[CLICK]` in the script where the speaker advances: the next build
  step, a canvas or stage change, the next slide. It is the one mark in
  `Notes:` that is not read aloud: the teleprompter shows it as a ▶ CLICK
  badge, so the speaker knows when to press. Put one per build step, and at
  most one more for moving on to the next slide; `si check` warns when a slide
  has fewer cues than steps, or more than steps + 1. When a canvas, stage
  diagram or code window is already visible at step 0, `si check` also warns
  if the first cue comes before any spoken description of that initial state.
  A list hidden by `<!-- steps -->` can begin with a cue.

  ```markdown
  Notes: (1 min)
  The token reaches payments and turns red. [CLICK] Thirty seconds later one
  retry goes through. [CLICK] And the payment tile turns green.
  ```
- **Presenter-tool cues: `[TERM Name: command]` and `[BROWSER Name]`.** Where
  the script says them, `si play`'s own tools act (§14): `[TERM Lab 1:
  docker compose up -d]` opens the terminal drawer on the shell tab `Lab 1`
  (created when missing, raised when it is there) and runs the command;
  `[TERM Lab 1]` only opens the tab; `[TERM min]`, `[TERM max]` and
  `[TERM close]` set the drawer. Options after the name, each after a `·`:
  `· split right` (or `down`) opens a new tab beside (or under) the one in
  front, `· max` or `· min` sets the drawer once the tab is open,
  `· opacity N%` (40 % to 100 %) its opacity (the slide showing through),
  `· typing slow` or `· typing fast` how fast the command is typed (90 or
  20 ms a character; 45 by default): `[TERM Lab 2 · split right · typing
  slow: make up]`, `[TERM Lab 1 · max · opacity 80%: docker compose logs -f]`. `[BROWSER RabbitMQ]` opens the deck's
  `browser:` link named `RabbitMQ` (or a URL) in a window over the slides;
  after the name, `· at X,Y` (CSS pixels from the top left), `· size WxH`
  and `· zoom N%` (30 % to 300 %) place, size and zoom it, as a web demo's
  `embed-browser` does (§27): `[BROWSER RabbitMQ · at 560,40 · size
  1010x640 · zoom 125%]`; on a window already open they move it. `[BROWSER
  RabbitMQ: http://localhost:15672/#/queues]` takes the open window
  `RabbitMQ` to that page (an address relative to its page, `#/queues`,
  works too) instead of opening another; with no such window it opens the
  link, then goes there. `[BROWSER close]` closes every window. Closing the
  drawer or a window gives the keys back to the slides (→ moves on again).
  Like `[CLICK]` they are never read
  aloud: the teleprompter (and `si play --terminal --notes`) shows each as a
  badge with its text, auto-play in
  `si play` acts on them as it reaches them, and `si build talk.md --mp4
  --voice` films them at that point of the narration (without `--voice`,
  where the words before them would end read at auto-play's pace, 150 words
  a minute, fitted into the step's time; the deck then plays on
  `si play`'s page, the drawer and the windows in the video; the deck's
  `setup:` and `start:` run first, §14). They are no
  advance: they do not count as `[CLICK]` cues. `si check` reports a
  malformed cue (a window option it does not know too) and a `[BROWSER
  Name]` with no such `browser:` link (one
  with `/`, `.` or `:` is a URL). A cue ends at the first `]`.

  ```markdown
  Notes: (1 min)
  Let's see it in action. [TERM Lab 1: docker compose up -d --wait] The broker
  is up. [BROWSER RabbitMQ · at 560,40 · size 1010x640 · zoom 125%] Here is
  the queue, filling as the producer runs.
  [BROWSER RabbitMQ: http://localhost:15672/#/exchanges] And the exchange
  that feeds it. [TERM close] [BROWSER close] [CLICK]
  ```
- A line starting with `Points:` starts the slide's **speaker-notes talking
  points**: the main points of the topic as short bullets, to glance at if
  you'd rather talk than read. Reminders for the speaker (pace, emphasis,
  likely questions, what to skip) belong here, not in `Notes:`. Both
  blocks are optional and may appear in either order; neither swallows the other.
- `(N min)` on the `Notes:` line is the slide's planned time; the deck total is
  the sum, shown in the index, the build summary and the teleprompter.
  `si check` warns about a leading time-like cue it cannot sum, such as
  `(~1 min)` or `(1-2 min)`; write one numeric value instead.
- Both are hidden on the slides.

**Teleprompter (`p` or `Shift+S`).** A second window, synced with the
audience window over `BroadcastChannel`; it works in `si play` and in the
static HTML (`file://`), and either window drives both. It has two tabs:
**Teleprompter** (the verbatim `Notes:` script, with auto-scroll) and
**Speaker Notes** (the `Points:` talking points).

| In the teleprompter | |
|---|---|
| Tabs | `1` Teleprompter (script), `2` Speaker Notes (points); choice remembered per browser |
| Notes | large type for reading at a distance; a guide line at reading height while auto-scroll runs (teleprompter tab only) |
| Auto-scroll | `a` on/off, `+` / `-` speed 1 to 10 (lines per ten seconds, follows the text size) |
| Fit time | `k` (or **Fit time**): auto-scroll at the speed that brings the last line to the reading line as the slide's `Notes: (N min)` run out, worked out again all the time (a hand scroll or a paused timer is caught up); a slide with no minutes, or past them, scrolls at the `+` / `-` speed |
| Focus | `f` cycles the looks (or the **Focus** picker): **dim** (the line on the reading line and the lines before and after it stay bright, the rest dims, a soft band behind the line), **blur** (a clear window two lines tall, the script blurred above and below it), **studio** (light text on black with yellow cue arrows at both margins, the script fading out at the top and bottom), **line** (the line being read in the accent colour, lines already read grey, lines ahead plain); in every look the script starts on the reading line; with or without auto-scroll; then off again |
| Manual scroll | ↑ ↓, mouse wheel, trackpad; `r` back to the top (scrolls whichever tab is showing) |
| Text size | `[` / `]` (both tabs) |
| Mirror | `m` flips the script for teleprompter glass |
| Notes only | `x` hides the previews, the prompt fills the window |
| Previews | the current slide (with its step state) and the next step or slide |
| Clocks | time on this slide against its `(N min)` (amber when over, red at 1.5×), total against the deck plan, ahead/behind pace, wall clock |
| Rehearsal | the time you spent on each slide is recorded per run; next to the slide clock it shows `last M:SS` — your previous run's time for this slide, to pace against; and the whole talk against it: `vs last run 0:40 behind` (works without any `(N min)` plan) |
| Timer | `t` pause/resume, `0` reset (promotes this run to the `last` reference and starts fresh) |
| Record | **● Record** in the deck bar under `si play` (and in the Studio's Play, Rehearse, Present and Lab views), or in the teleprompter (Shift+R): records your voice from the microphone with every slide and step change; **❚❚** pauses and resumes (the pause is left out of the audio clock); Stop saves `recordings/<talk>-<date-time>/` beside the talk (`audio.webm`, `timeline.json`, `meta.json`, and `voice.m4a`, the same audio as a file every player opens, when ffmpeg is installed). With mlx-whisper or whisper.cpp installed, the teleprompter's **Transcript** tab (4) shows what you said about 20 seconds behind, made on this computer, and the folder gets `live.txt`. It feeds `--mp4 --narration` and `si rehearse` |
| Navigation | → ← Space PgDn PgUp Home End, buttons |

Settings (tab, size, speed, fit time, focus, mirror, notes only) are remembered per browser. The buttons speak English or Spanish: si.conf `ui.lang: es` (§16), or a deck with `lang: es`.

The teleprompter uses the deck's fonts and colours, as the slides show them,
even when a theme file sets its fonts on its own selectors. Another font for
it alone goes in si.conf:

```
teleprompter.font: system          # or serif, mono, or a font list: "Atkinson Hyperlegible", sans-serif
```

The font must be on the computer or in the deck. 3D models show in the Now
and Next previews as a picture of the model.

**Two (or more) presenters.** A talk given by two people names them in the
front matter and gives each one a script: `Notes[Name]:` is that speaker's
verbatim script (spoken sentences, `[CLICK]` cues included), `Points[Name]:`
their own talking points and reminders.

```markdown
---
title: The Thursday Promise
speakers: Ana, Felipe
---

# The Thursday Promise

---

## Payment: declined, then paid

<!-- steps: on -->
- The card fails a fraud check
- A retry thirty seconds later goes through

Notes[Ana]: (1 min)
The token reaches payments and turns red. [CLICK] Felipe built what happens next. [CLICK]

Notes[Felipe]: (0.5 min)
Thank you, Ana. One retry, thirty seconds later, and the order is paid.

Points[Felipe]:
- If asked: a real fraud decline is never retried
```

- `speakers:` lists the names, comma-separated, in any number. Plain `Notes:`
  and `Points:` belong to the first speaker, so a deck that gains a second
  speaker keeps working; names match without regard to case.
- Order on a slide is speaking order, and a speaker may come back
  (Ana, Felipe, Ana). Each `(N min)` is that speaker's time; the slide's
  planned time is their sum.
- A part starts on the build step after the `[CLICK]` cues before it: above,
  Ana speaks on steps 0 and 1, Felipe from step 2. Put a `[CLICK]` where the
  turn passes so the teleprompters know who is speaking. `si check` counts the
  cues of every speaker on a slide together.
- `si check` fails on a name that is not in `speakers:` (or `Notes[Name]:`
  without `speakers:`) and warns about a speaker with no lines in the deck.
- **The teleprompter** has a speaker picker (`s` cycles it; `?speaker=Ana`
  on a `?si-view=tp` or remote teleprompter link picks it): your own script in
  full, every other part as one quiet line with who, how long and their first
  words, so you know your cue. *Everyone* shows every part under its name.
  When the turn passes, every teleprompter shows **→ Felipe** for a few
  seconds. A clock beside the slide clock counts your own speaking time
  against your planned minutes. The Speaker Notes tab shows only your points.
- `si play talk.md --remote` prints one teleprompter link and QR code per
  speaker (`/tp?k=…&speaker=Ana`); `q` shows them too.
- `speakers.control: turn` in `si.conf` lets only the speaker whose turn it is
  advance from a teleprompter (the other's Prev and Next are greyed); the
  default `any` lets every teleprompter drive, as with one speaker.
- In the terminal: `si play talk.md --terminal --notes --speaker Ana`.
  Handouts with `--handout=notes` or `points` put each part under its
  speaker's name; `si rehearse` adds a planned against spoken line per speaker.

**Auto-play: the deck presents itself.** Your `Notes:` are already the exact
words and `[CLICK]` already marks every advance, so a deck can give the talk
by itself: press **▶ Auto-play** in the deck's buttons, or `v`. It reads the
slide's notes aloud, advances at each `[CLICK]` (a build step, a canvas
change or the next slide, the same as →), and after the last part moves to
the next slide. A slide with no notes stays its `(N min)` share, or 3 seconds
(`autoplay.dwell` in si.conf). The spoken line shows as a caption (CC hides
it); the bar pauses, resumes and stops. Any key that moves the deck, a click
on the slide, the pen or a teleprompter's Next takes control back: auto-play
pauses where you are, and Resume carries on from there: on the same slide
and build step it goes on mid-part, the voice file from the second it
stopped at and the browser's own voice from the sentence it was saying (it
speaks a part one sentence at a time), instead of starting the part over;
after a move to another slide or step, that part starts from its
beginning. The teleprompter shows *auto-play* beside the slide number and
follows along.

```markdown
---
title: The Thursday Promise
voice: kokoro:af_heart
speakers: Ada, Ravi
voices: Ada=af_heart, Ravi=am_michael
pronounce: SLA = service level agreement
---

## Payment: declined, then paid

<!-- steps -->
- Declined by the fraud check
- Paid on the retry

Notes[Ada]: (1 min) The token reaches payments and turns red. [CLICK]
Notes[Ravi]: Thirty seconds later the retry clears it. [CLICK]
```

Where the voice comes from:

- **`si play`** voices each part when the page asks for it
  (`GET /_si/voice/<slide>/<part>.wav`, slide from 1, part from 0), one part
  ahead, through the same cache as `si voice say` and `si demo run`: the
  second run is instant and only an edited part is voiced again. The voice is
  the front matter `voice:`, else si.conf `voice:`, else Kokoro `af_heart`
  when it is installed (`si voice install kokoro`), else the computer's own;
  `voices:` (or si.conf `voice.<Name>:`) gives each speaker theirs;
  `pronounce:` applies, the caption keeps the written words. Needs ffmpeg.
  `si play talk.md --autoplay` opens decks with the bar ready (`--open` starts
  at once where the browser lets a page speak).
- **`si build talk.md --autoplay`** voices every part at build time into
  `talk.voice/<slide>-<part>.m4a` beside the page, which plays them by
  relative URL (copy the folder with the page). `--autoplay=inline` puts
  them inside the page for a single file to share (a warning over 20 MB).
  `--voice kokoro:bf_emma` picks another voice for the build.
- **`si dist decks/`** is the build to hand out: `si build` into `dist/`
  (`-o` for another folder) with `--autoplay` on, so every deck speaks with
  real voice files, not the browser's. `--voice` picks the engine for all of
  them (`kokoro:af_heart`, `clone:felipe` for your own cloned voice in its
  language, `system`); without it each deck keeps its `voice:` or si.conf's.
  `--zip` also writes the folder as `dist-zip/decks.zip` beside `dist/`.
  `si build --zip` does the same for any build, as `<name>.zip` beside the
  output folder.
- **`si dist --container`** makes an image anyone runs with the tool they
  already have. Beside `dist/` it writes `dist-container/`: a plain
  `Containerfile` (`FROM scratch`: no operating system, nothing to patch),
  `site/` (a copy of `dist/`), `bin/si-linux-<arch>` (the Linux si of the
  same version, downloaded from its release and checked against
  `SHA256SUMS.txt`, cached in `~/.si/cache/dist/`) and a `README.md`; then it
  builds the image with the first engine that answers: Apple `container`
  (macOS 26), Docker, Podman, nerdctl. The image serves the site with `si
  serve` on port 7070, as a non-root user, with a `HEALTHCHECK` (`si health`,
  `/_si/health`); the presenter-only parts of si never answer through its
  port.

  ```bash
  si dist handbook/ --container            # dist/, dist-container/, image si/handbook
  docker run --rm -p 8080:7070 si/handbook # http://localhost:8080
  container run --rm -p 8080:7070 si/handbook
  ```

  | Option | What it does |
  |---|---|
  | `--tag NAME[:TAG]` | the image name (default `si/<folder>:<date>` and `:latest`) |
  | `--engine container\|docker\|podman\|nerdctl` | the engine; default the first that answers |
  | `--platform linux/amd64,linux/arm64` | the architectures (default this computer's; two need Docker's buildx) |
  | `--serve site\|live` | serve the built pages (default) or the Markdown, rendered per request |
  | `--files-only` | write `dist-container/` and build nothing (no engine needed) |
  | `--run` | start it on `localhost:8080` (as `si-<name>`) and say how to stop it |
  | `--si-binary FILE` | a Linux si to use instead of the release (one `--platform`) |

  When no engine answers, `dist-container/` is written anyway with the one
  command to build it. A development si with no release builds its Linux
  binary from si's own source folder when Go is installed.
- **Run si itself in a container.** The general-purpose
  `ghcr.io/felipeg48/si` image is separate from `si dist --container`: it
  works on a mounted workspace and starts Studio by default. Use a version
  tag for repeatable runs (`v5.15.2` here), then command-click the **open**
  link in the startup log. The link includes a one-time token. `-p
  8734:7070` publishes on all host interfaces; prefix it with
  `127.0.0.1:` to limit access to this machine.

  ```bash
  docker run --rm -p 8734:7070 \
    -v "$PWD:/workspace" ghcr.io/felipeg48/si:v5.15.2
  docker run --rm -v "$PWD:/workspace" \
    ghcr.io/felipeg48/si:v5.15.2 check /workspace
  docker run --rm -v "$PWD:/workspace" \
    ghcr.io/felipeg48/si:v5.15.2 build /workspace -o /workspace/html
  ```

  The image has a shell, Git, SSH and CA certificates, but no Chrome or
  ffmpeg for PDF and video exports. With another host port, set
  `-e SI_STUDIO_PUBLIC_PORT=PORT` so the printed link uses it. Studio's
  token, Host and Origin checks also apply in the container. The
  [Install page](https://simple-ideas.org/download.html) has the current
  version and the other ways to run si.
- **Incremental.** `si build` and `si dist` remember in
  `<out>/.si-build.json` what each output was made from: the si version,
  the flags, si.conf, the page, its includes and the Markdown it names, and
  the files around it. A second run builds only what changed: an unchanged
  guide, course or book is not built at all; a top-level page is rendered
  again (quick, so its search list and links stay right) but keeps its PDF,
  video, pictures and voice files. Running the same command again with
  `--zip` added just makes the zip. A progress bar shows on a terminal.
  `--force` builds everything again.

  ```bash
  si dist decks/ --voice kokoro:af_heart --zip   # dist/ and dist-zip/decks.zip
  si dist decks/ --voice clone:felipe            # your own voice
  ```
- **A deck with no audio** (a plain build, a part that failed) speaks with
  the browser's own voice (Web Speech), labelled *browser voice*, offline.

`#autoplay` at the end of the address (`talk.html#autoplay`) opens the deck
ready; browsers let a page speak only after a click or a key, so the first
one starts it. `si build talk.md --mp4 --voice kokoro` films the deck
narrated from its notes, each view held while its part is said (§14, Video).
Auto-play depends on the `[CLICK]` count: `si check` warns when it does not
fit the slide's steps.

**On another device (`si play --remote`).** Put the teleprompter on an iPad
(or any tablet or phone) and project from the laptop. `--remote` opens a
second listener on your network, next to the loopback one, and prints one
keyed URL and QR code per role:

```bash
si play talk.md --remote                    # every role (tp, draw, clicker, monitor)
si play talk.md --remote=tp                 # teleprompter only
si play talk.md --remote --remote-addr 0.0.0.0:9000
```

Press `q` on the deck (the laptop's window, the one you project) to show the
same links as QR codes, big enough to scan from the room; `q` or Esc closes
them (`keys.remote` in si.conf remaps it). When the laptop is on more than
one network (Wi-Fi and Ethernet, or a VPN such as Tailscale), the other
addresses are listed under the codes.

**The room follows along (`--audience`).** `si play talk.md --audience`
gives the audience their own link: their phones show the current slide as
you present, and nothing else. The audience key is separate from yours, so a
phone in the room can never drive the deck or open the teleprompter, and
their pages never carry your `Notes:` or `Points:` (not even in the page
source). Put the code on a slide:

```markdown
# The Thursday Promise

<!-- qr: audience · caption=Follow along on your phone · size=small -->
```

**Live polls.** A slide asks, the room votes on their phones, and the bars
grow on the projected slide:

```markdown
## Which habit would your team start with?

<!-- poll: first-habit · Follow one order end to end · Retry once, then tell the customer · Lend people before adding systems -->
```

The first part is the poll's id (lowercase letters, digits, `-`), then 2 to
6 options; `· multiple` lets a phone pick several, and `· hidden` keeps the
results for the next click: until then the slide and the phones show only how
many have voted (no bars, no counts), so the first votes do not sway the rest.
That click is a build step of the slide, so give it a `[CLICK]` in `Notes:`:

```markdown
<!-- poll: retry · Once, after 30 s · Three times, backing off · Never · hidden -->

Notes:
Which one would you ship? Take a moment. [CLICK] Here is the room.
```

A phone votes once per
poll and can change its mind (unpicking everything takes the vote back); it
sees the results after voting. Late phones get the current counts. Without
`si play --audience` (a built deck, a document) the poll is the plain list of
its options. Votes are kept in memory for the run.

**A remote audience (`--tunnel`).** For a talk on a video call, `si play
talk.md --tunnel` puts the audience side on a temporary public HTTPS address
through Cloudflare's free quick tunnel (install `cloudflared` once:
`brew install cloudflared`). Paste the printed link in the call's chat, or
show `<!-- qr: audience -->`, which then carries that link. Only the audience
side is reachable there (never your teleprompter or controls); votes and
questions still live on your laptop, and the address is gone when `si play`
stops. A quick tunnel carries no event stream, so audience pages there ask
for the current slide about once a second.

**Word clouds.** A slide asks for a few words; each phone sends up to three
answers (30 characters each, a fourth replaces the first) and the slide shows
them as a cloud, each word sized by how many people gave it (the same word in
any case counts once):

```markdown
## In one word, what makes a delivery late?

<!-- cloud: late -->
```

`· hidden` keeps the words for the next click, as for polls (or the control
room's **Reveal words**, below). Free text from
the room reaches the screen, so the teleprompter's **Q&A** tab lists the
words with *hide* beside each: a hidden word leaves the slide and every phone
at once (*show* brings it back). Without `si play --audience` the slide says
where the words will appear.

**Questions from the room.** Under `--audience` every phone has an *Ask a
question* button (500 characters, an optional name, one question per phone
every 20 seconds). Questions go to you only, never to the other phones: a
**Q&A** tab appears in the teleprompter (key `3`), newest first, each with
*Show on screen* (a band at the foot of the projected slide; Esc on the deck
takes it off), *Answered* and *Hide*. When `si play` stops, the poll counts
and the questions are saved beside the talk in
`.si/audience/<talk>-<date-time>.json` (keep `.si/` out of git);
`audience.save: off` in `si.conf` keeps nothing. The file holds the cloud
words too.

**The control room.** `si play` prints a keyed link to a web monitor
(`http://127.0.0.1:7070/_si/monitor?k=…`, this machine only; `--remote`
offers it to a tablet as the `monitor` role). It shows who is watching by
role, the slide and its timers, the links and their QR codes, and runs the
room: close, reopen or reset a poll and reveal a `· hidden` poll's results
without the click (the phones and the slide show them at once); approve a
question, put it on screen, mark it answered or hide it; hide a word from a
cloud, reveal a `· hidden` cloud's words without the click, or clear it. A closed poll takes no more votes; a reset starts a new
round and the phones' earlier picks are cleared. The states go into the
`.si/audience/` file.

The code appears only under `si play --audience` (in a built deck the figure
stays hidden). It works with `--remote` (your roles and theirs, two keys) and
`--https`, and `q` shows the audience code with the others.

`--https` serves the remote pages over HTTPS, so the phone keeps its screen
on and the notes are private on any network. si makes its own certificate
authority once (it can only vouch for local addresses) and each phone trusts
it once: scan the "first time on this phone" code, install the certificate,
and turn on full trust (iPhone: Settings › General › About › Certificate
Trust Settings; without that switch Safari still warns). `si ca trust` does
the same on the laptop. With Tailscale on the laptop and the phone,
`--https=tailscale` uses a real certificate for the machine's `ts.net` name
instead, with nothing to install. See `docs/remote.md`.

| Role | On the device | Drives the deck |
|---|---|---|
| `tp` | the teleprompter above: script, tabs, auto-scroll, clocks, previews, mirror; on a phone the script fills the screen (no previews, one clock line, big Prev / Next) | Prev / Next, keys |
| `draw` | the current slide with the pen always on (Apple Pencil pressure works); Prev / Next in the pen bar | the strokes appear on the projected slide live; Prev / Next |
| `clicker` | a phone remote: big Next and Prev, the slide and step (`2 / 22 · step 1/4`), its title, what comes next, and a stopwatch (tap it to reset) | Prev / Next |

- The deck on the laptop stays on `127.0.0.1`, so the terminal drawer keeps
  working. The remote listener (default: every interface, the play port + 1)
  serves the decks, their files and the sync, never the terminal.
- Pages sync through the server (server-sent events and small POSTs), the
  deck stays the source of truth, and a device that connects late jumps to
  the current slide. Ink is shared both ways in slide coordinates and clears
  when the slide changes, like the local pen (`a`). A phone that slept or
  left the browser reconnects when it is shown again and jumps to the
  current slide.
- A device page keeps its screen on (the browser's wake lock) where the
  browser allows it: on `localhost` or HTTPS. Over plain HTTP on the LAN
  (an iPhone or iPad at `http://192.168.…`) it cannot, so the page says so
  for a few seconds: set Auto-Lock to Never for the talk.
- The URL carries a random per-run key; the first visit stores it as a
  cookie, and anything without it gets 403. It is plain HTTP: use it on a
  network you trust.
- With a folder of decks the QR code opens a picker (deck × role).
- Play only: a built deck never contains any of it. See `docs/remote.md`.


**Teleprompter in a tab or frame.** Opening a deck page with `?si-view=tp`
(for example `talk.html?si-view=tp`) turns that page into the teleprompter of
the same deck open in another tab, window or frame of the same browser,
synced like the `p` window. `si --web` uses it for its Rehearse and Lab modes.
`?si-view=thumb` shows one slide as a still picture (every build step shown,
no sync, no live reload); the Studio storyboard uses it for its thumbnails.
