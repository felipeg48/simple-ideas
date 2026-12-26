# 27. Web demos

A demo script (§22) with an `app:` in its front matter is a **web demo**: si
opens the web app in headless Chrome and performs each feature the way a
person would, step by step, checking what the page shows. `si demo test`
runs it as a test, with a report and an exit code for CI; `si demo run`
performs the same steps on film and narrates them: one video per feature, one
with chapters, captions and the report.

```markdown
---
type: demo
title: Northwind Shop, from sign-in to receipt
app: app                # a URL (a ?token=… is kept), or the app's folder next to the script
viewport: desktop       # 1440x900; also phone (400x800), tablet (820x1180), WxH
timeout: 5s             # how long a step waits for its element
setup: ./seed.sh        # optional: run before each feature, in the script's folder
voice: kokoro:af_heart  # si demo run: engine:voice (see Voices below)
pronounce: si = ess eye # what the voice says for a word (captions keep the word)
---

## Pay for an order

What it does: a customer picks Express shipping and pays with a card.

Say: Sign in with the demo account.
- go /
- type "demo" into "Username"
- type $SHOP_PASSWORD into "Password"
- click "Sign in"
- expect text "Welcome back, demo"

Say: A test card goes through in a second.
- click "Order #4711"
- select "Express" in "Shipping"
- check "Gift wrap"
- click role=button "Pay"
- type "4242 4242 4242 4242" into "Card number"
- click "Confirm"
- wait for "Paid"
- expect url /receipt.html?order=4711
- expect no errors
```

- Each `##` heading is a **feature**: one test case, run in a fresh browser
  (no cookies or storage from the one before; `session: keep` keeps one
  profile for the whole run, see Promo kit), after `setup:` and with the
  app's first page open; a feature whose first page step is a `go` opens on a
  plain page instead, so the video goes straight to that page. A folder `app:`
  never lists its files: a folder without `index.html` is a plain page (show
  files in a `terminal` with `ls` when they matter).
- `What it does:` describes the feature (the report's summary). Each `Say:`
  line is the narration of the steps under it, up to the next `Say:`.
  `Notes:` and `Points:` keep their usual meaning and are not steps.
- Steps are list items. A step waits up to `timeout:` for its element or
  condition, then fails with what it expected, what it found and the closest
  elements it saw.

| Step | What it does |
|---|---|
| `go /path` (or a full URL) | open a page of the app and wait for it to load |
| `click "Pay"` | a real mouse click at the element's centre |
| `type "text" into "Field"` · `type $VAR into "Field"` | replace the field's text; `$VAR` comes from the environment and is never printed (`••••` in the report) |
| `type "text"` | type where the focus is, replacing nothing: after a `click` in an editor, `press End`, then `type ", live"`. Inside quotes only `\"` and `\\` are escapes, so a shell command's `\n` stays as written |
| `press Enter` · `press cmd+k` | a key or a shortcut (alt, ctrl, cmd, shift) |
| `select "Express" in "Shipping"` | an option of a `<select>` (or a listbox) |
| `check "Gift wrap"` · `uncheck …` | a checkbox or switch |
| `hover "Help"` · `scroll to "Footer"` | move the mouse over it; scroll it into view |
| `wait 1s` · `wait for "Saved"` | a pause; or until something appears (`· within 40s` for longer than `timeout:`, also in a film, where steps otherwise give up after 3 s) |
| `note "Username: demo" at "Username"` | a callout in the video: a bubble pointing at the element, ringed, on screen to the end of its `Say:` block (`· for 3s` for less; `· position top\|right\|bottom\|left`, else where it fits; no `at` = a note at the top); a test checks its element is there |
| `expect text "Paid"` | the page shows these words |
| `expect url /orders/4711/receipt` | the address (a path, or a full URL; a `?…` or `#…` after it is fine) |
| `expect "Pay" disabled` | `visible`, `hidden`, `enabled`, `disabled`, `checked`, `unchecked` |
| `expect no errors` | no console errors and no failed requests (HTTP 400 and above) so far |
| `screenshot receipt` | a named picture in the report |
| `zoom to "Total"` · `pan to "…"` · `zoom out` | camera moves in the video (see Transitions, camera, spotlight, windows and drag below) |
| `spotlight "Pay"` (alias `focus`) | dims the rest of the page around the element; `· circle`, `· blur`, `· label "…"`, `· for 3s`, `spotlight off` |
| `window "si-presenter"` · `window 2` · `window main` | perform and film a popup or tab the app opened, then come back |
| `drag from "A" to "B"` · `drag by 300,80` | a real drag, the drawn cursor gliding with the button held |
| `lower-third "Ana Ruiz" · "Head of Support"` | a name caption at the bottom left of the video from this step on, 4 s (`· for 6s`); nothing in a test (see Promo kit) |
| `click "Buy" in frame .preview` | any element step reaches into an iframe: `in frame` and the iframe's CSS selector, or its `"name"` (name, title or id); same-origin and cross-origin frames |

**Elements** are found the way a person names them: `"Pay"` matches visible
text, a `<label>`, an `aria-label`, a placeholder, a title or an alt text
(exact first, then any case, then a part). An element that starts with `#`,
`.` or `[`, or with a tag followed by CSS (`button.pay`, `li:first-child`,
`nav > a`, `form .name input`, `main #cart button`), or with two HTML tags
(`form input`, `nav a`), is a CSS selector, spaces included (plain words that
are not tags, `Pay now`, stay a name to quote): it runs to ` · `, to the end
of the step, to `in frame`, or to the word that follows an element (`to` in a
drag, the state in `expect`). `role=button "Pay"` narrows by role. Visible,
enabled elements come first; text inside a button means the button. An
element is scrolled into view only when it is not in view already, and then
below the site's fixed or sticky header (`header-offset:`, see Promo kit).

```markdown
- click .hm-eng.big .hm-open
- type "Ada" into form .name input
- expect #cart .total visible
- drag from .lane .card to #done .column
- wait for .toast .msg · within 10s
- type "3" into "Quantity" in frame .preview
- expect "Bought 3" visible in frame "Shop"
```

```bash
SHOP_PASSWORD=shop-demo si demo test shop.md
si demo test shop.md --feature "Pay for an order" --junit junit.xml -o out/
```

```text
Pay for an order
  ✓ go /  0.06s
  ✓ type "demo" into "Username"  0.01s
  ✓ type $SHOP_PASSWORD into "Password"  0.02s
  ✗ expect text "10% off"  5.07s
      expected: the page shows "10% off"
      found:    the page shows: Northwind Shop ? Order #4711 … That coupon is not valid. …
si demo: 0 passed, 1 failed in 6.9s; report: demo-out/shop/report.html
```

- `si demo test` writes `report.html` (one page, every picture inlined) and
  `report.json` into `demo-out/<script>/`, exits 1 when a feature failed,
  and with `--junit file.xml` writes JUnit XML (one test case per feature).
  The report opens on the verdict, and each feature shows a strip of small
  pictures of the page after every step that can change it (not after an
  `expect`, a `note` or a `screenshot`), the failed one last and marked; a
  click opens one large. Each picture is that step's `frame` in
  `report.json` (a file in `shots/`).
  `--viewport phone|tablet|WxH` overrides the script's size (both commands).
- `--webhook URL` posts one summary when the run ends (a script or a folder),
  so the team sees it in its channel; `--webhook-format json` (default),
  `slack`, `teams` or `discord`. json is `{"version": 1, "event":
  "demo.test", "title", "passed", "failed", "skipped", "seconds", "ok",
  "report", "failures": [{"script", "feature", "step"}], "si", "time"}`; the
  chat formats are one sentence ("si demo test docs/demos: 5 passed, 1 failed
  in 42.0 s. Failed: studio.md › Open a file › click "Open". Report: …").
  `report` is the report's path, or `$SI_REPORT_URL` when the CI job sets
  one. With `webhook-secret:` in your own si.conf (or `SI_WEBHOOK_SECRET`) the
  post carries `X-Si-Timestamp` and `X-Si-Signature: sha256=<HMAC-SHA256 of
  "<timestamp>.<body>">` (refuse a timestamp over 5 minutes off). A post
  that fails is a warning; it never changes the exit code.

```text
si demo test docs/demos/ --junit junit.xml --webhook "$SLACK_HOOK" --webhook-format slack
```
- A failed step stops its feature; the report shows expected and found, the
  closest elements, a screenshot, and the page's console errors and failed
  requests.
- `si check` reports a bad step with its line, and warns about a `$VAR` that
  is not set. The script can also be AsciiDoc, or JSON for tools:
  `{"type": "demo", "app": "…", "features": [{"name": "…", "what": "…",
  "blocks": [{"say": "…", "steps": ["go /", "click \"Pay\""]}]}]}`.
- Needs Google Chrome or Chromium (`si doctor`).

### The videos: `si demo run`

```bash
SHOP_PASSWORD=shop-demo si demo run shop.md
si demo run shop.md --feature "Pay for an order" --viewport phone
si demo run shop.md --voice system:Samantha -o videos/
si demo run broker.md --fast-forward 5s --with captions,subtitles
si demo run shop.md --with clips,report --with readme
```

The same steps, filmed: a drawn cursor glides to each element and clicks
ripple, `note` steps point at elements, text is typed at a person's pace, and a
field typed from a `$VAR` is blurred. **The narration sets the pace:** every
`Say:` line is voiced first and measured, the block's steps are spread over its
words, and a block whose steps need longer than its words waits for them. A
failing step ends that feature's clip there (in a run a step waits at most 3 s)
and goes into the report; the other features still run.

**One file by default:** `demo-out/<script>/<script>.mp4` (or `-o dir`), every
feature after a title card (the feature and its `What it does:`, as written;
a `` `code` `` span there shows in the accent colour, or `--si-code`, with no
backticks, and `` \` `` is a literal backtick), picture and
voice (H.264 + AAC, 30 fps), a chapter per feature embedded. The run still
checks every step, prints ✓ / ✗ and exits 1 when one failed. Anything else is
asked for with `--with`, a comma list that may repeat (`--with captions
--with subtitles` is `--with captions,subtitles`):

| `--with` | Writes |
|---|---|
| `captions` | `<script>.captions.mp4`: picture, voice and captions; the picture shrinks (aspect kept) into the top of the same frame, centered on a near-black backdrop, and the captions (white, two lines at most) sit in a band under it, so they never cover the picture |
| `silent` | `<script>.silent.mp4`: the picture alone, no sound (chapters kept) |
| `audio` | `<script>.m4a`: the narration alone, on the video's clock |
| `subtitles` | `<script>.srt` + `<script>.vtt`: the `Say:` lines timed, SubRip, and WebVTT for a web page's `<track>` |
| `transcript` | `<script>.txt`: each feature's name, then what its `Say:` lines say as one paragraph (the words as written, not as `pronounce:` makes the voice say them) |
| `chapters` | `chapters.txt`: YouTube chapter lines, `0:00 Sign in` |
| `clips` | the same per feature: `<feature>.mp4` always, plus `<feature>.captions.mp4`, `.silent.mp4`, `.m4a`, `.srt`, `.vtt` for the kinds asked for |
| `report` | `report.html` + `report.json` (and `shots/`): the run, linked to the videos it made |
| `readme` | `README.md` + `README.html`: the files made, the video in the page, the script, how it was made |
| `vertical` | `<script>.vertical.mp4`: 1080×1920 for phones and reels, the film across the middle over a blurred copy of itself (or a colour: `vertical-fill:`), the captions large under it (see Promo kit) |
| `highlight` | `<script>.highlight.mp4`: about 60 s, the first sentence of each feature with a breath around it, between the brand's cards (see Promo kit) |
| `words` | per-word captions: `captions` (turned on by it) shows the word being said marked in the accent colour, a picture per word, and the `.vtt` carries a time before each word (si's player marks the word too); word times share each caption's time by letters |
| `all` | all of the above but `words` (a look, not a file) |

```markdown
---
type: demo
app: app
with: captions, subtitles
---
```

`with:` in the script's front matter, or `demo.with:` in a si.conf (§16), sets
what a run makes when `--with` is not given: `--with` (or `--captions`, the
same as `--with captions`), else `with:`, else the si.conf beside the script,
else your own si.conf, else nothing. `si check` reports an unknown name with
its line. Only what is asked for is made: a run without captions renders no
captions, and the work in between stays in a temporary folder that goes away.
Captions, audio, subtitles and the transcript need `Say:` lines; a feature
without them has none. `<feature>` is the heading in lower case with dashes
(`pay-for-an-order`). `--no-captions`, from v2.38.0, is gone: captions are
made only when asked for.

**Long waits play faster.** A step that waits (`run … · wait`, `stop … ·
wait`, `wait for output`, `expect output … within`, `wait for "…"`, `start … ·
wait for …`) plays at speed for its first 3 s; the rest plays faster, so it
lasts 2 s at most, with a ⏩ 6× badge at the top right. The narration never
speeds up: a stretch under a `Say:` voice stays at speed, and the captions and
chapters are timed on the faster video. `--fast-forward 5s` changes the 3 s;
`--no-fast-forward` keeps every wait at speed.

**A region, not the whole page.** By default a clip is the whole viewport. To
film one feature of the page — a console's Agents panel, the topology lanes —
crop every clip to it:

```bash
si demo run console.md --region "#agents-panel"
si demo run console.md --crop 40,80,900,600
```

- `--region "<css selector>"` crops each feature's clip to that element's
  bounding box, measured on the page (if it moved, its box at the end of the
  take is used). The drawn cursor, the clicks and the `note` bubbles still play
  as before; only the output frame is cropped, so the clip is the element's
  size. `--crop x,y,w,h` crops to a fixed box in pixels instead (no element).
  Give one or the other, not both. A `--region` that matches no element fails
  the clip with a clear error.
- Different features can crop to different regions in one run: a `Region:` line
  under a `##` feature (beside its `What it does:`) crops that feature's clip,
  and `region:` in the front matter is the default for the features that have
  no `Region:` of their own. Quote a selector that has spaces (`region:
  ".lane .agents"`): in front matter, a space followed by `#` starts a comment,
  so an unquoted descendant selector would be cut short.
- Precedence, most specific first: a feature's `Region:`, then `--region` /
  `--crop`, then the front matter `region:`, then the whole page.
- The captions variant shrinks the cropped region (its aspect kept) into the
  top of the frame with the captions in the band below, as it does the whole
  page. In `<script>.mp4` the region clips are centered and letterboxed to the
  viewport so the features join. The `screenshot` step crops to the same region
  (it keeps the whole page only if the region cannot be measured). The
  fast-forward ⏩ badge sits at the frame's top right, so a region that does not
  include that corner does not show it.

```markdown
---
type: demo
app: app
region: "#console"          # the default region for every feature
---

## Agents fill the registry

What it does: the agents panel fills as workers register.
Region: ".agents-lane"      # this feature crops to the lane instead

Say: Three workers register and the panel lists them.
- go /
- expect text "3 agents"
```

**Voices.** `voice: engine:name` in front matter, or `--voice` (a Kokoro voice name alone, `--voice af_heart`, means `kokoro:af_heart`):

| Engine | What | Default voice |
|---|---|---|
| `kokoro` | open source (Apache 2.0), local, natural: si's own voice | `af_heart` |
| `clone` | open source (Chatterbox, MIT), local: **your own voice**, cloned from a recording of you (`si voice clone`); Spanish, English and 21 more languages | a name you gave: `clone:myvoice` |
| `system` | the computer's own: `say` on macOS, espeak-ng on Linux, Windows' voices | the system's (`system:Samantha`) |
| `elevenlabs` | cloud, an API key (`si voice login elevenlabs`) | a voice id (`elevenlabs:21m00Tcm4TlvDq8ikWAM`) |
| `openai` | cloud, an API key (`si voice login openai`); `gpt-4o-mini-tts`, a tone from `voice-style: calm, friendly` | `alloy` |

Which voice: `--voice`, else the script's `voice:`, else `voice:` in the
`si.conf` beside the script, else `voice:` in your own si.conf (§16), else
`kokoro:af_heart` when Kokoro is installed, else `system`. The tone likewise:
`voice-style:` in the script, else `voice.style:` in a si.conf.

Kokoro installs with one command:

```
si voice install kokoro
```

It makes a Python venv with `kokoro-onnx` in the folder `si doctor` names
(`~/.si/kokoro`, or `SI_KOKORO_DIR`) and downloads the model files
`kokoro-v1.0.onnx` and `voices-v1.0.bin` (about 350 MB, checked by SHA-256).
It needs Python 3.10 to 3.13 and changes nothing else on the computer; run it
again to repair, `si voice uninstall kokoro` to remove it. si uses that venv
on its own (`SI_KOKORO_PYTHON` picks another Python), and when your
`~/.si/si.conf` names no voice yet it writes `voice: kokoro:af_heart` there,
so every demo, auto-play and `si voice say` uses Kokoro by default.

**Your own voice, offline.** Chatterbox (Resemble AI, MIT) speaks in a voice
cloned from a short recording, on your computer: no account, no API key, no
calls per line. Set it up once, then make a voice from any recording of you
speaking alone, clean, without music (an m4a, a WAV, a voice memo):

```
si voice install chatterbox
si voice clone myvoice ~/Voice/me.m4a --at 30
si voice say "Hola, esta es mi voz." --voice clone:myvoice
```

`install chatterbox` makes a Python venv with `chatterbox-tts` and PyTorch (a
few GB) in `~/.si/chatterbox`; the model downloads into the same folder on the
first line it says. `si voice clone NAME RECORDING` keeps 15 seconds of the
recording from `--at` seconds (`--length` 5 to 60; 10 to 20 works best) as
`~/.si/voices/NAME.wav`, its loudness evened out. Then `voice: clone:NAME`
works wherever a voice does: demos, auto-play, `--mp4 --voice`, Listen.

Each line's language is guessed from its words, Spanish or English, so one
voice says a Spanish deck and an English one; `clone:myvoice@es` fixes the
language (any of `ar da de el en es fi fr he hi it ja ko ms nl no pl pt ru sv
sw tr zh`). A voice cloned from Spanish speaks English with your Spanish
accent; record yourself in English too and keep it beside the other with
`si voice clone myvoice english.m4a --lang en` (`myvoice.en.wav`): English lines
use it, the rest keep `myvoice.wav`. A new recording under the same name voices
every line again.

A Spanish line often carries English terms ("Esto es lo que te da statement
timeout"). Read with Spanish sounds they come out wrong, so `clone:` says
them in English, in the same voice, and splices them into the line: the
common English terms of software talks (statement timeout, cluster, query,
deploy, pull request, node, timeout and more; words Spanish shares, like
error, local or total, stay Spanish) and any `snake_case` or `camelCase` word
(`statement_timeout` is said "statement timeout"). Mark any other term with
`[en: …]` (or `[fr: …]`, any language above), best in `pronounce:` so the
teleprompter never shows it:

```markdown
pronounce: Acme Cloud = [en: Acme Cloud]
```

The other engines say what is inside a mark and ignore the brackets.

Every take is random, so the same line can come out better or worse.
`voice-style:` in the script (or `voice.style:` in si.conf, `si voice say
--style`) tunes it: `seed=3` picks another take and keeps it (default 1),
`temperature=0.6` makes the voice steadier (default 0.8), `exaggeration` and
`cfg` (default 0.5 each) set how lively and how close to the text it reads.
Words without `=` are left for the cloud engines' tone. Try a few seeds on one
line with `si voice say "…" --voice clone:myvoice --style "seed=2"` and keep the
one you like.

It is slower than Kokoro (about 20 to 60 seconds a line on
a recent Mac, using its GPU), and every line is cached, so only changed lines
cost that. `si voice list clone` lists your voices; `si voice uninstall
chatterbox` removes the engine and keeps them. Chatterbox marks its audio with
an inaudible watermark.

The cloud engines need an API key. `si voice login openai` (or `elevenlabs`)
asks for it without echo and keeps it in your own si.conf, readable by you
only; `si voice logout openai` removes it. `OPENAI_API_KEY` and
`ELEVENLABS_API_KEY` in the environment still win. A key is never read from a
project's si.conf, which goes to git (§16).

Try a voice before a take: `si voice say "Every order, one journey" --voice
kokoro:bf_emma` says the line aloud (`-o line.wav` saves it), and `si voice list
kokoro` lists the voices. Each line is cached by its engine, voice, style and
words (in the user cache folder), so a re-run only voices the lines that
changed; a cloud call sends nothing but the `Say:` text.

`pronounce: word = how to say it` (several lines, or pairs split by `;`)
changes what the voice says, whole words in any case; the captions keep the
written word:

```markdown
pronounce: si = ess eye
pronounce: kubectl = cube control; YAML = yammel
```

`si demo run` needs Chrome and ffmpeg, and the voice's engine (`si doctor`).

### Terminals and programs

Many apps are a terminal and a web page together: start a broker, send it a
message, see it in the console. A web demo can start programs in the
background, type commands into a terminal the viewer sees, check what they
print, and switch between the terminal and the browser.

```markdown
---
type: demo
title: A message broker, from the terminal to its console
app: http://127.0.0.1:7310
shell: bash
start: go run ./broker serve --port 7310 as broker · wait for port 7310 · within 120s
setup: go run ./broker reset --port 7310
stop: go run ./broker reset --port 7310
---

## Send a message from the terminal

What it does: a client sends one message, and the console shows it waiting.

Say: From a terminal, we send the broker one message.
- terminal "Client" · backdrop=ocean
- run "go run ./broker send hello from the terminal" · wait
- expect output "sent 1 message"
- note "One message, sent" at line "sent 1 message"

Say: The broker's console shows it, waiting in the queue.
- browser
- expect text "1 message waiting"

## Watch a workload fill the queue

What it does: a load generator sends thirty messages while the console counts them.

Say: A load generator sends thirty messages.
- start "go run ./broker load --count 30" as load · wait for "sending"
- expect load running
- wait for "30 messages waiting"
- stop load · wait
- expect load exited 0
- expect output of load "sent 30 messages"
```

| Front matter | What it does |
|---|---|
| `start: <command> · wait for "text"` | runs the command in the background, in the script's folder, before the first feature, and waits until its output shows the text (or `· wait for port 5672`: a TCP port on 127.0.0.1 accepts; or `· wait 5s`); `· within 60s` gives it longer than 30 s. Several `start:` lines start in order, in order with `prepare:` and `step:` (see Before and after). `as NAME` (after the command) names it for the steps below; else it is `start-1`, `start-2` … Its output goes to `<name>.log` beside the report. When one does not come up, every feature fails with its last lines. Not filmed. |
| `prepare: <command>` (alias `step:`) | runs once before the first feature, in the order written among the `start:` lines, and must exit 0 within `timeout:` (`· within 5m` for longer); a failed one fails every feature with its output |
| `setup: <command>` | before each feature, in order when there are several; must exit 0 |
| `stop: <command>` | after the last feature (passed, failed or interrupted), in order, while the programs still run, e.g. `make demo-down` |
| `cleanup: <command>` | last, in order, after si has stopped every program, e.g. `rm -rf data/` |
| `shell: bash` | the shell of the terminals: `sh`, `bash` or `zsh` (default `$SHELL`, else `sh`); on Windows `pwsh`, `powershell` or `cmd` (default PowerShell, else `cmd`) |
| `app: none` | a terminal-only demo: no browser; every feature begins with `terminal` |

| Step | What it does |
|---|---|
| `terminal "Name"` | opens a terminal named Name (or brings it back): a real shell in the script's folder, filmed as a code window (§25). Options after `·`: `window=terminal\|mac\|windows\|none` (default `terminal`), `title="…"` (default the name), `theme=night\|dusk\|paper\|auto` (default `night`), `backdrop=graphite\|ocean\|dusk\|mint\|none` (default `graphite`), `size=100x30` (columns x rows; default: as many as fit) |
| `run "command"` | types the command into the terminal in front (at a person's pace in `si demo run`, at once in `si demo test`) and presses Enter. It does not wait: a broker never ends; the next `expect output` is the wait |
| `run "command" · wait` | the same, and waits until it ends (up to a minute, `· within 5m` for longer); fails when it exits non-zero |
| `run "command" · exit 1` · `run "command" · fails` | a failure on purpose: waits until it ends, and passes only when it exits with that status (`· exit 2`) or with any non-zero one (`· fails`); exit 0 is then the failure. Show what the error says with `expect output "…"` after it |
| `press ctrl+c` | in a terminal, sends the key to the shell: `ctrl+<letter>`, Enter, Tab, Escape, Backspace, arrows, one character |
| `expect output "text"` | the terminal's output since its last `run` shows the text, within `timeout:` (`· within 30s` for longer); white space matches any white space, colours do not count |
| `expect no output "text"` | the text never appears from there to the end of the `Say:` block |
| `wait for output "text"` | like `expect output`, as a pause before what comes next |
| `browser` | brings the app back in front |
| `terminal split right` · `terminal split down` | splits the terminal in front in two: a second shell beside it (right) or under it (down) in the same window, both filmed; the new pane takes the focus. Once per terminal (two panes) |
| `focus 1` · `focus 2` | the pane that `run`, `press` and `expect output` go to from then on (the other one dims a little on camera) |
| `run "command" in 2` · `expect output "text" in 2` | that pane for this step only, the focus stays (`wait for output "…" in 1` too); `in 2` before `·`: `run "make" in 1 · wait` |
| `note "…" at line "text"` | in a terminal, a callout under the line that shows the text, ringed |
| `start "command" as NAME` | runs a program in the background for the rest of the feature (not filmed); `· wait for "text"`, `· wait for port N` or `· wait 3s` before going on |
| `stop NAME` | stops it now; `· wait` waits for it to end on its own instead (a workload of a fixed length) |
| `expect output of NAME "text"` | a background program's output shows the text |
| `expect NAME running` · `expect NAME exited 0` | its state |

**Three lifetimes.** A product demo needs traffic on screen: a load generator
running while the console's charts move. Programs live for the whole run, one
feature, or some blocks:

| Lifetime | How | Example |
|---|---|---|
| the whole run | front matter `start:` (and `stop:`, `cleanup:` to tear down), or `start … as NAME` in `## Before` | the broker, the cluster |
| one feature | `setup:` (must exit) for state; a `start` step at the top of the feature for a program, stopped when the feature ends | a seed, a steady workload |
| some blocks | `start "…" as NAME` … `stop NAME` | a burst, a second workload |

A program can also be shown: `terminal "Load"` then `run "…"` (no `wait`)
puts its scrolling output on camera, and `browser` goes back to the console
while it keeps running.

- **Stopped, always.** Each program runs in its own process group, so
  stopping it stops what it started too: SIGTERM, then SIGKILL after 5 s.
  That happens when its feature (a `start` step) or the run (a `start:`, or
  a `start` step in `## Before`) ends, passed or failed, and on Ctrl-C, after
  the `stop:` lines and before the `cleanup:` lines. A terminal hangs up its shell and
  everything running in it when its feature ends.
- **The terminal scene** is a page si serves on 127.0.0.1 with a random key:
  xterm.js inside the code window frame. It opens in its own tab, and the
  video follows the tab in front; the cursor, clicks, notes and captions of
  `si demo run` work on it as on the app. `si demo test` opens it too
  (nothing is filmed), so `expect output` is a real check either way.
- **si's prompt.** The shell starts without your own rc files: the prompt is
  the folder's name and `$`, history expansion (`!`) is off, and job control
  is off (a program run in a terminal stops with it). Commands are typed as
  written: a `$VAR` is expanded by the shell, so its value is never typed on
  screen, and the values of the `$VAR`s a command uses are masked (`••••`) in
  the logs and the report.
- On a failure the report and the JUnit case show the terminal's (or the
  program's) last 40 lines.
- `si check` follows the scenes: a browser step while a terminal is in front
  (write `- browser` first), a terminal step with no terminal, and a program
  name no `start` gave are problems, with their line.
- **On Windows** (10 1809 or later) a terminal is PowerShell (`pwsh`, else
  `powershell.exe`) under ConPTY, Windows' pseudo console: colours, full-screen
  programs and `run … · wait` as on a Mac. si's prompt is the folder's name
  and `$` (no profile, no PSReadLine), and each command's exit status reaches
  si through the window title, never shown. `shell: cmd` runs on pipes: no
  colours, the prompt is the starting folder's name and `$`, and si asks for
  the exit status after each command. `run … · wait`, `terminal split right`
  and `down`, `run … in 2`, `expect output … in 2` and the rest work the same
  (each pane its own shell; CI runs a split demo under ConPTY and cmd, and the
  `si play` drawer's split view, on Windows).

A server in one pane and its client in the other:

```markdown
- terminal "API" · window=mac
- run "./bin/api --port 8080"
- expect output "listening"
- terminal split right
- run "curl -s localhost:8080/orders/42" · wait
- expect output "paid"
- expect output "GET /orders/42" in 1
```

Examples: `examples/webdemo/` (a small shop, `shop.md`, and `broken.md`,
whose coupon does not work; `broker.md`, a tiny broker in Go started with
`go run`, filmed in a terminal and in its console; `morning.md`, seeded and
cleaned up around its feature).

### The deck on stage: embed-terminal and embed-browser

A course video often wants the slides on screen with `si play`'s own tools
over them: the terminal drawer running the lab's commands and a console in a
browser window over the slide, as the presenter would show them. With
`app:` a deck (a `.md` path next to the script), `si demo test` and `si demo
run` start `si play <deck> --addr 127.0.0.1:<free port> --no-reload` themselves (with
the `start:` programs, first; `shell:` is the drawer's shell) and stop it at
the end; its drawer's shells start with a clean prompt (the folder's name and
`$`, none of your rc files), so no account, host or cloud name gets filmed.
The demo's running programs may write beside the deck: `--no-reload` keeps
those writes from replacing the page during an embed call. For example, a
terminal command that writes `out.txt` every second can run while the demo
switches terminal tabs. `si play talk.md --no-reload` is also available for
manual runs. To film live reload itself, start `si play` separately and use
its URL as `app:`; `si play` watches files by default.

When the deck has its own `setup:` and `start:` lines (§14), `si play` shows
its getting-ready page while they run; the demo waits until the talk itself
is served, then runs its own `start:`, `prepare:` and `step:` lines and the
features. So the deck sets up, the demo only adds to it: a demo's
`prepare:` never runs beside the deck's `setup:`, and needs no wait of its
own for what the deck starts. When a deck's `setup:` fails, the run fails
with its error (`getting ready failed: setup: …`). Give the stack to one of
them, not both: the deck's `setup:` when the talk needs it live, the demo's
`prepare:` when only the video does.

```markdown
---
title: The broker
setup: docker compose up -d --wait
---
```

```markdown
---
type: demo
app: talk.md
prepare: rabbitmqadmin declare queue name=orders   # after the deck's setup:
---
```

These steps drive the tools by name, through the page's public API
`window.siPlay` (§14), never through si's markup:

| Step | What it does |
|---|---|
| `embed-terminal "Lab 1"` | opens the drawer on the shell tab `Lab 1` (created when missing, raised when it is there); the `run`, `type` (with no field), `press`, `expect output` and `wait for output` steps after it go to that tab |
| `embed-terminal "Server" · split right` | the tab `Server` in a pane beside the tab in front (`split down`: below it); the steps after it go to `Server` |
| `embed-terminal "Lab 1" · opacity 80%` | the drawer at 80 % opacity (40 % to 100 %): the slide shows through, the text stays opaque; with `split` too |
| `embed-terminal min` · `max` · `restore` · `close` | the drawer: hidden (its shells run on), the whole window, back to its size, hidden and restored; after `min` or `close` the steps act on the page again |
| `embed-browser "RabbitMQ"` | opens the deck's `browser:` link `RabbitMQ` (or a URL, `embed-browser "http://localhost:15672/#/queues"`) in a window over the slides; an open one comes to the front |
| `embed-browser "RabbitMQ" · at 80,60 · size 1100x700 · zoom 125%` | places it (CSS pixels from the top left; zoom 30% to 300%), the same on every take |
| `embed-browser "RabbitMQ" close` · `min` | closes or minimises it |
| `click "Queues" in embed-browser "RabbitMQ"` | a step inside the window's page: any element step takes `in embed-browser "Name"` as it takes `in frame` |
| `slide 4` · `next` · `prev` | moves the deck (slide numbers from 1; `next` and `prev` step through the build steps, as → and ← do) |

```markdown
---
type: demo
title: The broker on stage
app: onstage/talk.md
shell: sh
start: si serve onstage/console --addr 127.0.0.1:7421 as console · wait for port 7421
---

## The queue fills

What it does: the drawer starts a producer under the slide, and the console shows the queue grow.

Say: Here is the slide about the queue. Let's see it in action.
- slide 2
- embed-terminal "Lab 1"
- run "echo sending 3 orders"
- expect output "sending 3 orders"

Say: And the console, right over the slide.
- embed-browser "Console" · at 700,60 · size 640x420 · zoom 110%
- click "Queues" in embed-browser "Console"
- expect "orders: 3 messages" visible in embed-browser "Console"
- embed-browser "Console" close
- embed-terminal close
- next
```

In a take, `run` and `type` type at a person's pace. A tab of the drawer is
not a `terminal` step's window: `run … · wait`, `· exit`, `· fails`, `expect
no output`, `in 2` and `note … at line` are for `terminal` steps, and `si
check` says so; follow a long command with `wait for output "…"`. The same
moments can live in a deck's own `Notes:` instead, as `[TERM Lab 1: make up]`
and `[BROWSER RabbitMQ]` cues (§11), filmed by `si build talk.md --mp4
--voice` with no demo script. Example: `examples/webdemo/onstage.md`.

### Before and after

A real demo needs more than one program and one command: start a broker,
create its queues, load data, start a consumer, and clean all of it up
afterwards, every time, even when a step fails.

```markdown
---
type: demo
app: http://127.0.0.1:8080
start:   make demo-single-insecure · wait for port 22310   # keeps running
prepare: ./scripts/create-queues.sh                         # must finish, exit 0
step:    workloads run -f seed.yaml · within 5m             # step: is prepare:
start:   ./consumer · wait for "listening"                  # a second program, after the seed
setup:   mqctl queue purge orders                           # before EACH feature
stop:    make demo-down                                     # while the programs still run
cleanup: rm -rf data/ tmp/                                  # always last
---

## Before
- terminal "Ops"
- run "mqctl queue create audit" · wait
- expect output "created"

## Orders flow through
…

## After
- terminal "Ops"
- run "mqctl queue delete audit" · wait
```

The order of a run:

1. `start:`, `prepare:` and `step:` lines, **interleaved in the order written**, once;
2. `## Before`;
3. for each feature: its `setup:` lines, then the feature;
4. `## After`;
5. `stop:` lines (the programs still run), then every program stopped (SIGTERM,
   SIGKILL after 5 s), then `cleanup:` lines.

- **Always.** `stop:` and `cleanup:` run after a pass, a failure, a failed
  `prepare:`, a failed `## Before`, and on Ctrl-C (a `prepare:` still running
  is stopped first). Their output goes to the report and to `lifecycle.log`
  beside it, never on film. One that fails is reported and makes the exit code
  1; the features keep their results.
- **`## Before` and `## After`** (any case) are not features: no clip, no
  chapter, no narration, no title card, never filmed, not counted and not in
  `--feature`. Any step works there (`terminal`, `run`, `start … as`, `expect
  output`, `go`, `click`, `expect text` …). A failed step in `## Before` fails
  the run: every feature is skipped and the report says why. `## After`
  always runs; its failures are reported but do not change the features'
  results (the exit code is 1). Programs started in `## Before` with
  `start … as NAME` live for the whole run.
- **The report** shows two extra parts, *Before the features* (the
  `start:`/`prepare:` lines and `## Before`) and *After the features*
  (`## After`, `stop:`, `cleanup:`); JUnit adds a test case for one that
  failed.
- **Many scripts at once.** `si demo test docs/demos/` and `si demo run
  docs/demos/` run every demo script in the folder (`type: demo` with `app:`,
  Markdown, AsciiDoc or JSON, in name order), one after another, each in its
  own folder (`demo-out/<script>/`), with one combined `report.html` and
  `report.json` in `demo-out/` and, with `--junit`, one JUnit file with a test
  suite per script.
- In JSON, `prepare`, `setup`, `stop` and `cleanup` take a string or a list;
  the `start` programs come before the `prepare` lines (JSON keeps no order
  between keys), and a feature named `Before` or `After` is that section.

Example: `examples/webdemo/morning.md` seeds the shop's orders with
`prepare:` and `step:`, checks them in `## Before`, copies them before each
feature with `setup:`, and removes everything with `cleanup:`.

### Scripts from anywhere

Each `start:`, `prepare:`, `step:`, `setup:`, `stop:` and `cleanup:` line takes
a command, or a script from elsewhere with its arguments after it:

| Write | Means |
|---|---|
| `./seed.sh` (any command) | run in the script's folder (`· in <dir>` for another, relative to it) |
| `gist:abc123@4f2e9c1` | a GitHub gist at that revision: its one file, or `gist:abc123@4f2e9c1/seed.sh` |
| `github:owner/repo@v1.2/scripts/seed.sh` | one file of a repo at a tag or commit |
| `github:owner/repo@v1.2/scripts/` | every script in that folder (`.sh`, `.py`, `.js` … or no extension), in name order |
| `https://…/seed.sh · sha256 9f2a…` | a plain URL, with the SHA-256 of the file (`shasum -a 256 seed.sh`) |

```markdown
prepare: github:acme/ops@v1.4/scripts/seed.sh --orders 50
setup:   gist:abc123@4f2e9c1/purge.sh orders
cleanup: https://example.com/ops/down.sh · sha256 9f2a…
```

- **Pinned only.** A `gist:` without `@revision`, a `github:` without
  `@tag` or `@commit`, or a URL without `· sha256` is a `si check` problem. A
  URL whose file no longer has that fingerprint, or a pin whose contents
  changed since you trusted it (a tag moved), stops the run.
- **Asked the first time.** Before running code from elsewhere si shows each
  source (where it comes from, its size, its first lines) and asks once; a yes
  is remembered for that pin in `~/.si/trusted`. `--trust` answers yes for
  one run, remembered nowhere (CI). Without a terminal to ask in and without
  `--trust`, si refuses and says why.
- **Cached by pin** in `~/.si/cache/scripts`: a pin is fetched once, then
  runs offline. `github:` uses GitHub's API (`$GITHUB_TOKEN` or `$GH_TOKEN`
  when set, sent only to the API and never printed), and `gh` when it is
  there for a private repo. A fetched script runs as a program (its `#!` line
  picks the interpreter; `sh` without one), in the script's folder.

**Demos from anywhere.** `si demo test` and `si demo run` take the same
places as a file or a folder:

| Write | Means |
|---|---|
| `si demo test github:owner/repo@v2/demos/` | the repo at that pin, fetched once into `~/.si/cache/repos` with its layout kept; every demo script in the folder |
| `si demo test github:owner/repo@v2/demos/shop.md` | one script of the repo, its folder and the rest of the repo alongside (`../../examples/…` resolves) |
| `si demo test "https://…/shop.md · sha256 …"` | one script from the web, its fingerprint checked, with the files its `files:` key lists beside it |
| `si demo test gist:abc123@4f2e9c1/shop.md` | one script of a gist at that revision, the gist's other files beside it (a gist is flat and pinned whole) |

The same trust rules hold (the repo's or the gist's pin, or the URL and the
files it lists, are asked about once, with the scripts they will run); the
output folder is local, `demo-out/<repo>/<script>/`.

A script from a URL names the files it needs beside it (`prepare:` scripts,
pictures, a theme) in `files:`, each with its own fingerprint; they are
fetched from the URL's folder, keep their folders, and a file whose
fingerprint no longer matches stops the run:

```markdown
---
type: demo
app: none
prepare: ./seed.sh
files: seed.sh · sha256 9f2a…, brand/logo.png · sha256 41c0…
---
```

A JSON script lists them as `"files"`, one string or a list of them:
`"files": ["seed.sh · sha256 9f2a…", "brand/logo.png · sha256 41c0…"]`.

```bash
si demo test github:acme/shop@v2.0/demos/ --trust --junit junit.xml   # CI
```

### Transitions, camera, spotlight, windows and drag

A demo video cuts where the scene changes: a `go` that loads a page, a
`terminal` or `browser` switch, a `window` switch, and between features in
`<script>.mp4` (title card → clip → next card). Each of those cuts is a
**transition**, `fade 0.4s` unless the script says otherwise; while a page
loads, the old scene's last frame holds, so the video never shows a blank
page. The transitions are drawn when the video is encoded, from the take's own
frames: the length of the video never changes, so the voice is never cut or
sped up and the captions, badges and chapters keep their times.

```markdown
---
type: demo
app: app
transition: slide 0.6s      # every cut of this script (cut = the old hard cuts)
---

## Pay for an order

Say: The order page loads.
- go /order.html?id=4711 · fade
- terminal "Client" · pop
- run "curl -s localhost:8080/orders/4711"
- browser · wipe
```

| Transition | What it looks like |
|---|---|
| `cut` | no transition (before v3) |
| `fade` | the old scene dissolves into the new (the default, 0.4 s) |
| `slide` (`slide-left`), `slide-right`, `slide-up`, `slide-down` | the new scene pushes the old one out, moving that way |
| `wipe` (`wipe-left`), `wipe-right`, `wipe-up`, `wipe-down` | an edge sweeps across, showing the new scene behind it |
| `pop` | the new scene grows in from 92 % as it fades in |
| `zoom` | the old scene grows and fades into the new |
| `circle` | the new scene opens in a circle from the cursor |

- The length follows the name (`fade 0.8s`, `slide 500ms`; 0.1 s to 5 s).
- Which one: the step's own (`- go /orders · slide`, after `go`, `browser`,
  `terminal "…"` and `window …`), else `--transition`, else `transition:`
  in front matter, else `fade 0.4s`. Between features `<script>.mp4` uses the
  script's (or `--transition`'s): ffmpeg's `xfade`, `pop` there is a fade and
  `circle` opens from the centre. Each card and clip still starts where it
  would with cuts, so the chapters do not move.
- `si check` reports an unknown name with its line.

**Camera moves.** The picture can glide closer to what the narration is
about, and back:

```markdown
Say: The total updates as you choose.
- select "Express" in "Shipping"
- zoom to #total                # glide in to the element (with a margin), and stay
- pan to "Gift wrap" · 1.2s     # glide across at the same zoom
- zoom out                      # back to the whole page
```

| Step | What it does |
|---|---|
| `zoom to "Element"` | the picture glides from where it is to the element's box with a margin, grown to the video's shape (never closer than 3×), and stays there |
| `pan to "Element"` | glides to the element at the current zoom |
| `zoom out` | back to the whole picture |
| `… · 0.8s` | the move's length (default 0.8 s, eased at both ends); the next step waits for it |

- The box is measured on the page when the step runs (the element is
  scrolled into view first). The move is a crop of each frame, scaled back
  to the frame's size, so the video keeps its size; the drawn cursor, notes
  and spotlight are in the page and zoom with it.
- The take is supersampled: the page, its terminals and windows are filmed
  at 2 device pixels per CSS pixel (2880×1800 for a 1440×900 viewport), and
  every video is scaled back down to the viewport's size at the end
  (lanczos), so text stays crisp, even 3× zoomed. `--scale 1` (or
  `scale: 1` in front matter) films at the viewport's size: a little faster,
  less temporary disk, softer zooms.
- A scene change (`terminal`, `browser`, `window`) starts the new scene
  zoomed out.
- With a region (`--region`, `Region:`, `region:`) the camera works inside
  it: `zoom to` frames an element in the region at the region's shape, and
  `zoom out` comes back to the region. `Region: ".agents" · zoom` (and
  `region: … · zoom`, `--region ".agents · zoom"`) instead opens the clip on
  the whole page and, a second in, zooms into the region (measured as a
  crop is, at the end of the take) and stays there.
- The camera works with fast-forward (a move keeps its length wherever it
  falls), the transitions and the captions band.
- In `si demo test` a camera step checks its element is there; nothing moves.

**Spotlight** (alias `focus`) dims the rest of the page around one element:

```markdown
- spotlight "Pay"                                 # the rest dimmed to 60 %, a rounded box around Pay
- spotlight "Pay" · circle                        # a round cut-out
- spotlight "Agents panel" · label "Focus" · for 3s
- focus "Pay" · blur                              # blur the rest instead of darkening it
- spotlight off
```

- The dark layer fades in and the cut-out shrinks from the whole screen onto
  the element, then follows it (it scrolls, it grows). `· label "…"` puts a
  tag on the cut-out's edge, in the notes' style. The ring and the label take
  the accent colour (`--si-accent`) and the dark layer the text colour
  (`--si-fg`) of si's studio theme.
- It ends at `spotlight off`, after `· for 3s`, or with its `Say:` block;
  `note` bubbles and the cursor stay above it.
- In `si demo test` it checks the element is there and draws nothing.

**Windows.** An app may open a popup or a tab: si's own teleprompter (`p` in
a deck), a sign-in window, a print preview. `window` moves the performing and
the filming to it:

```markdown
- press p
- window "si-presenter" · pop     # by window name, title or address (a part of it, any case)
- expect text "Teleprompter"
- window main                     # back to the app's page (window 1)
- window 2                        # the first page the app opened, 3 the next …
```

The page is found among the pages the feature has open (up to `timeout:`),
given the video's viewport, and filmed from then on, with the cursor, notes
and spotlight. A window that never shows fails with the names, titles and
addresses that were open. Works in `si demo test` as well.

**Drag.** A real press, move and release, with the drawn cursor gliding and
the button held: drawing on a slide (`a` in a deck), moving map topics,
sliders, sortable lists:

```markdown
- drag from "Shop" to "Doorstep"      # element to element (their centres)
- drag from 400,300 to 900,420        # points, in CSS pixels of the viewport
- drag by 300,80                      # from where the cursor is
```

The pointer moves in 30 small steps (about a second on film), so a page that
follows `pointermove` sees a stroke, not a jump.

**Title cards** show `What it does:` as written: `si reads the notes…` stays
lower case.

### Promo kit

A promo of a public site is a web demo too, with a few things more: the
browser kept between features, sticky headers left clear, steps inside framed
pages, a first script read from the site, the brand around the film, and short
cuts made from the same take. Every one of them is off unless asked for.

```markdown
---
type: demo
title: Harbor
app: https://harbor.example
session: keep               # one browser profile for the whole run
header-offset: auto         # auto (the default), none, or the header's height: 72px
intro: Harbor · Every order out the door on time
outro: Start free · A hundred orders a month, on us
logo: brand/logo.svg        # on the intro and outro cards
url: https://harbor.example # the address the cards show
music: brand/bed.mp3 · 20%  # under the whole film, ducked while the voice speaks
theme: forest               # a built-in theme for every card (or brand/harbor.css)
vertical-fill: theme        # the vertical cut over the theme's background (blur, color #hex)
---

## Before

- go /
- click "Accept all"

## One queue for every shop

Lower-third: Ana Ruiz · Head of Operations, Harbor

Say: Harbor puts the orders from every shop into one queue.
- go /
- spotlight #queue-title · label "One queue"
- type "3" into "Quantity" in frame .preview
- click "Buy" in frame .preview
```

- **`session: keep`**: every feature (and `## Before`) runs in one browser
  profile, so a cookie banner accepted once, a sign-in or a language picked
  stays for the run: accept the banner in `## Before` (never filmed) and no
  chapter opens on it. The profile is si's own, never your Chrome's, and is
  removed when the run ends; each feature still opens in a new tab. `fresh`
  (the default) is a new profile per feature.
- **`header-offset:`** an element a step scrolls to (a click, `scroll to`,
  `spotlight`, `zoom to`, a note) lands below the site's fixed or sticky
  header, not under it: `auto` finds the bar fixed across the top of the page,
  `72px` gives its height, `none` turns it off. An element taller than the
  space below the header is put with its top just under it. An element in view
  already is not scrolled at all, so a spotlight on what shows never nudges the
  page.
- **`… in frame <css>`** (or `in frame "name"`) after any element: the step
  looks inside that iframe, same-origin or cross-origin; clicks, typing and
  the spotlight land where the element is in the page.
- **`intro:` / `outro:`** `Title · line under it` (or `on`: the script's
  title) are cards before the first chapter and after the last (3.5 s and
  4.5 s), with `logo:` above the title and `url:` under it, large on the
  outro. They belong to the first and last chapters, so chapters still start
  at 0:00. `theme:` (a built-in theme: `forest`, `slate`, …, or a theme
  `.css` file next to the script, `theme: brand/harbor.css`: the built-in it
  `extends`, under its own light tokens, §15) dresses them, the feature title
  cards and the lower thirds.
- **`music: file · 20%`** is looped under the whole film (and the vertical
  and highlight cuts) at that level (25% when not given), fading in and out,
  and pressed down while the voice speaks (a sidechain compressor keyed by the
  narration). `<script>.m4a` stays the narration alone. In place of a file,
  name a track of `si music list` (`music: carefree · 7%`), as a deck does:
  fetched once and checked, and its credit written to `<script>.credits.txt`
  beside the film, for `si publish` to add to the post.
- **`Lower-third: Name · Role`** under a feature heading puts a name caption
  at the bottom left for its first 4 s; the `lower-third` step puts one at that
  moment. With `--region` (or `region:`) a lower third is drawn at the
  region's size, after the crop, so it is never cut off.
- **`--with vertical`** writes `<script>.vertical.mp4` (1080×1920), **`--with
  highlight`** `<script>.highlight.mp4` (each feature's first spoken sentence,
  about 60 s in all, between the intro and outro cards).
- **`vertical-fill:`** what fills the vertical cut around the film: `blur` (a
  blurred, darkened copy of the film, the default), `theme` (the background
  of `theme:`), or `color #0b1020`.

**A first script from the site:** `si demo draft` reads a site in headless
Chrome and writes a promo script to start from.

```bash
si demo draft https://harbor.example --out harbor.md --pages 6
si demo test harbor.md
```

It stays on the site's own origin, obeys `robots.txt` (`Disallow`, `Allow`,
`Crawl-delay`, a group for `si` first), reads at most `--pages` pages (6), and
only loads them: nothing is clicked, typed or submitted. The script has
`session: keep`, a `## Before` that accepts a cookie banner when there is one,
a feature for the home page's hero and for each of its sections, one for each
other page, and a closing call to action (the hero's button, also the
`outro:`). Its `Say:` lines are the page's own words (a heading and its key
sentence), each under a `<!-- draft: polish this line -->` mark; its steps
use selectors that match one element each, so `si demo test` passes on the
site as it was read. Without `--out` it prints the script.

### Publish a video: `type: post`

A filmed video goes to your YouTube channel and your Instagram account from
one post file beside it, `post.md` (or `post.adoc`). The front matter says
where it goes and what to send; the text says what the platforms show.

```markdown
---
type: post
to: youtube, instagram
video: flash-cards-short.mp4
subtitles: flash-cards-short.srt
thumbnail: cover.png
tags: markdown, flash cards, study
publish: 2026-12-09 10:00
---

# Flash cards from one Markdown file in 30 seconds

Write the cards in one Markdown file, turn one, say how well you knew it.

simple-ideas.org

## YouTube

#Shorts #markdown #flashcards

## Instagram

#markdown #opensource #studytips
```

| Key | Values | Default | What it does |
|---|---|---|---|
| `to:` | `youtube`, `instagram`, comma-separated | (required) | the platforms `si publish` posts to |
| `video:` | a file beside the post | (required) | the video to upload (9:16 for a Reel or a Short) |
| `subtitles:` | an `.srt` beside the post | none | YouTube's subtitles |
| `tags:` | comma-separated words | none | YouTube's tags |
| `publish:` | `2026-12-09 10:00` (local time) or a date | now | YouTube keeps it private until then; Instagram waits |
| `thumbnail:` | a `.png` or `.jpg` beside the post, at most 2 MB | YouTube's pick | the video's picture on YouTube (1080×1920 for a Short; custom thumbnails need a verified channel). Instagram takes a cover only from a public address: pick it in the app |

- **The `# Title`** is YouTube's title (100 characters at most). Instagram
  has no title.
- **The text under it** goes to every platform: YouTube's description,
  Instagram's caption. Write it as it should show: plain lines, hashtags,
  addresses.
- **`## YouTube` and `## Instagram`** sections add text for that platform
  only, after the shared text: `#Shorts` and chapters for YouTube, other
  hashtags for Instagram. Other `##` headings are ordinary text.
- **`si check`** holds the post to every platform in `to:`: the video and
  subtitles are there, a title for YouTube, a description of 5,000 bytes
  without `<` or `>`, a caption of 2,200 characters and 30 hashtags at most,
  a date si can read (a past date is a warning).

```bash
si publish videos/flash-cards                       # a dry run for every platform in to:
si publish videos/flash-cards --yes                 # post to all of them
si publish videos/flash-cards --to instagram --yes  # only Instagram, now
```

`si publish <folder>` reads the folder's `post.md` or `post.adoc` (or give
the file). `--to` names the platforms for this run, whatever `to:` says. A
platform that fails does not stop the others; si says which ones failed.
Instagram's API cannot schedule: with a `publish:` date still ahead, si
posts it to YouTube (scheduled) and tells you to run `--to instagram --yes`
on the day.

**The post remembers what is up.** After a platform takes the video, si
writes its link into the front matter (`youtube: https://youtu.be/…`,
`instagram: https://www.instagram.com/reel/…/`, and `youtube-thumbnail:`, a
fingerprint of the picture it sent). Run `si publish` again and a platform
already in the post gets only what is new: forgot the thumbnail, add
`thumbnail:` and publish again, and si sets it on the YouTube video without
uploading the video twice. Instagram's API cannot change a posted Reel, so
si gives its link. `--again` posts the video once more, as new.

```bash
si publish videos/flash-cards --to youtube --yes   # the first time: the video, and the post records its link
si publish videos/flash-cards --to youtube --yes   # later: only the new thumbnail
```

A folder written before posts existed, with a `youtube.txt` or an
`instagram.txt`, still publishes with `--to youtube` or `--to instagram`.

### Publish to YouTube: `si publish --to youtube`

The older form, before posts: a `youtube.txt` beside the video says what
YouTube shows:

```text
TITLE
Flash cards from Markdown

DESCRIPTION
One Markdown file becomes a deck of flash cards.

Chapters:
0:00 Write the cards

TAGS
markdown, flash cards, study

FILES
Video: flash-cards.mp4
Subtitles: flash-cards.srt

PUBLISH
Sunday 2026-12-06 10:00
```

```bash
si publish login youtube                                  # once: Google's consent page, a loopback answer
si publish videos/flash-cards --to youtube                 # a dry run: the requests, the token masked
si publish videos/flash-cards --to youtube --yes           # upload, schedule, add the subtitles
si publish videos/flash-cards --to youtube --private --yes # private, whatever PUBLISH says
```

- **Sections** are the capitalised lines `TITLE`, `DESCRIPTION`, `TAGS`
  (comma-separated), `FILES` (`Video:` and `Subtitles:`, the first word after
  the colon, next to `youtube.txt`) and `PUBLISH`. A title is at most 100
  characters, a description 5000 bytes, neither with `<` or `>`.
- **PUBLISH** with a `2026-12-06 10:00` date (your local time) uploads it
  private and YouTube makes it public then; without a date it is public at
  once; a date in the past is refused. `--private` keeps it private.
- **The login** uses your own Google Cloud project: the YouTube Data API v3
  turned on, a Desktop app OAuth client whose JSON is in
  `~/.si/youtube-client.json` (or `--client-file`), the scopes
  `youtube.upload` and `youtube.force-ssl` (the subtitles need the second).
  si keeps the refresh token in your `~/.si/si.conf` (0600).
- **Until your project passes YouTube's API audit**, YouTube keeps every
  video it uploads private (locked); that is Google's rule, not si's.

### Publish to Instagram: `si publish --to instagram`

The same folder goes to Instagram as a Reel. An `instagram.txt` beside the
video gives the caption; without one, si uses the `youtube.txt` and its
`DESCRIPTION` becomes the caption:

```text
CAPTION
One Markdown file in, a deck, a PDF and a video out.
simple-ideas.org

#markdown #opensource

FILES
Video: one-file-short.mp4
```

```bash
si publish login instagram --user-id 1784… --token EAA…    # once: checked against Instagram, kept in ~/.si/si.conf
si publish videos/one-file --to instagram                  # a dry run: the requests, the token masked
si publish videos/one-file --to instagram --yes            # upload the MP4, wait for Instagram, post the Reel
```

- **The video** is a 9:16 MP4 (`--size story`, 1080×1920), 3 seconds to 15
  minutes, H.264 with AAC sound, as si films it.
- **The caption** is at most 2,200 characters and 30 hashtags.
- **Instagram's API posts at once**: `PUBLISH` is not used for Instagram.
- **The login** is an access token from Facebook Login for Business (it works
  on `graph.facebook.com`) for an Instagram professional account, and that
  account's id. si sends the token only to `graph.facebook.com` and to the
  `rupload.facebook.com` address Instagram answers with.
