# si in the terminal

Everything si does in a browser, in a terminal: over SSH, in tmux, on a machine
with no desktop. It is the `internal/tui` package (Bubble Tea and Lip Gloss, a
documented exception to the stdlib-only rule; a built deck never uses it).

## Present: `si play talk.md --terminal`

The deck drawn with text and colour: the theme's palette, block-letter titles,
builds, every layout, code, tables, cards, badges, logos, images as half-block
pixels, stage diagrams as boxes, and diagram fences (§38, §43) on a character
grid. RULES.md §14 "In the terminal" lists what draws and what shows a
placeholder.

## Diagrams

`internal/tui/diagram.go` and `diagram_grid.go` draw a diagram fence from the
layout `deck.ParseDiagram` computes for the SVG: x scaled to the width, a row
per 16 viewBox units (more where a box needs rows for its lines). Boxes and
cards are box-drawing rectangles that keep lines out of their inside; line
paths become right-angled runs (a slanted or curved edge an elbow) whose
cells join into `├ ┬ ┼`; small head strokes become `▶ △ ◆ ◇` at the nearest
line end; text goes last by its CSS anchor. Each diagram step is a build
step; the elements new in the shown step are in the accent colour. Too
narrow (under 24 columns), or more than 160 rows: a list of boxes and steps.
`tui.DiagramText` is the same drawing as plain text (the MCP `si_diagram`
tool). Golden text: `internal/tui/testdata/diagram-*.txt` (`go test
./internal/tui -update`).

| Key | |
|---|---|
| → Space `n` `l` | next build or slide |
| ← `p` `h` | back (a slide shows whole when you come back to it) |
| `g` / `G` | first / last |
| `o` | overview |
| `t` | restart the timer |
| `?` | keys |
| `q` | quit |

The deck reloads when a file changes; resize the terminal and the slide reflows.

`--dump N --size WxH` prints one slide and exits (ANSI colours).

## Teleprompter: `si play talk.md --terminal --notes`

In a second terminal: the `Notes:` script, `[CLICK]` cues as badges, timers
with pace, NOW / NEXT, auto-scroll (`a`, `+` `-`), `Tab` for the `Points:`.
It follows the presenter over a Unix socket (`$TMPDIR/si-<hash>.sock`, one per
deck) and Space / ← drive it back. With no terminal presenter it follows the
same deck open in a browser through the `si play` server (`--addr`, default
`127.0.0.1:7070`): the page reports its position (`POST /_si/position`), the
teleprompter listens (`GET /_si/position/events`) and sends `next` / `prev` /
`go` back (`POST /_si/position/cmd`, same-origin only). Built decks never report.
In a deck with `speakers:`, `--speaker Ana` shows Ana's `Notes[Ana]:` in full
and every other part as one cue line (who, how long, their first words); cue
numbers count every speaker's `[CLICK]`. Without it, each part is under its
speaker's name.

## Animated canvases

`internal/tui/canvas.go` draws an `svg:` canvas on a character grid scaled from
its viewBox (cells are about twice as tall as wide): rounded or square boxes for
outlined rects, coloured bands for pills, tags and bars (their text sits on the
band), wires for lines, polylines and paths (curves sampled), `●` for circles,
and text by its anchor. Colours come from the CSS (`var(--si-…)` maps to the
theme's palette). The state is computed like the browser
(`canvasStates`: `render.ResolveState` / `render.ApplyOps` over the slides), and
the canvas's CSS is parsed for rules of the form
`.root[data-state~="w"] .part tag{…}` (descendant class and tag selectors).
The presenter redraws about ten times a second while a slide has a canvas or a
stage dot: packets ride their wires, `data-flow` dashes march, `data-alert`
pulses, and between two builds a moved part eases from its old place for 0.9 s.

## Pictures

Real pictures where the terminal can draw them (Kitty, Ghostty, WezTerm: Kitty
graphics; iTerm2, WezTerm: inline images), half-block pixels elsewhere and
inside tmux. The slide reserves the picture's cells with a private-use marker;
after the frame is on screen the presenter writes the picture there
(`tea.Raw`), clearing the screen on each slide change so nothing is left
behind. `SI_PICTURES=kitty|iterm|halfblock` overrides the guess.

## Read a file: `si view <file>`

`si view` reads one file in the terminal, the way `bat` does.

- An si file (front matter with `type:`, `theme:` or `speakers:`, or a
  `Notes:` script) opens with a card: kind, title, theme, slides and
  minutes, speakers, included files, the problems found while reading it.
  Below it, every slide with its script. `s` presents it here (`si play
  --terminal`), `p` plays it in the browser, `B` builds it.
- Plain Markdown and AsciiDoc read as one coloured page; other text files
  are highlighted with line numbers; a PNG, JPEG or GIF is drawn.
- `Tab` / `Shift+Tab` pick a link, `Enter` follows it: a local file opens in
  place (`Backspace` comes back), `#heading` jumps, a web address asks
  `y/n` and opens the browser.
- `/` search (`n`, `N`), `r` the source, `e` your `$EDITOR`, `q` quit. The
  page reloads when the file (or a file it includes) changes.
- Piped (`si view notes.md | less`), it prints the page as plain text.

## Studio: `si --terminal [dir]`

The Studio as a keyboard app, the twin of `si --web [dir]`.

| Key | |
|---|---|
| ↑ ↓ / j k | move in the focused pane |
| Tab | focus: files, preview, problems |
| Enter | open a folder, edit a file, go to a problem's line |
| ← → | slides, when the preview has focus |
| `e` | edit in `$VISUAL` / `$EDITOR` (vi when neither is set); inside tmux it opens in a pane beside, so the preview follows every save |
| `n` | new slides, article, guide, book, site, page, lab or demo (the same starters as the web Studio; it joins the guide or site it lands in) |
| `b` | build the folder to `html/` |
| `s` | storyboard: every slide with its minutes, layout, builds, and the ones without a script |
| `i` | inspector: layout, transition, background, classes, eyebrow, written into the slide as directives (empty removes) |
| `:` or Ctrl+K | files and commands, fuzzy |
| `1` Write, `2` Rehearse, `3` Present, `4` Lab | modes |
| `r` | check again |
| `?` / `q` | keys / quit |

- **Write:** files (kinds and titles, guide / book / site folders marked), the
  live preview (slides, or a document as one scrolling page, images as pixels),
  and the problems of the same whole-workspace check as `si check`.
- **Rehearse:** the slide and its script side by side; → steps through builds,
  the next `[CLICK]` highlighted.
- **Present:** hands the terminal to `si play --terminal` until you quit it;
  inside tmux the teleprompter opens in a pane beside.
- **Lab:** see below.
- **Mind maps:** with the preview focused, a mind map page becomes an editable
  tree: ↑ ↓ pick a topic, Enter renames it, `c` adds a child, `o` a sibling, `x`
  deletes, `[` `]` move it among its siblings, `>` puts it under the topic above,
  `<` takes it out a level, `u` undoes. Every edit is written through
  the same writer as the web Studio's Map view.
- **Code windows:** `:` lists, for every code block of the previewed file, its
  window style (macOS, Windows, Terminal, None), line numbers on/off and its
  title, written into the fence line like the web Studio's Window view.

## Lab (`4`)

The slide (← → step through builds), the commands of the deck, and a shell:

- **Commands** are the deck's runbook entries (`runbook:` JSON) and the shell
  blocks (`bash`, `sh`, `zsh`, `console`, `sql`, …) of its demo scripts
  (`demos:`), grouped by category and by demo, each with its heading.
- **Inside tmux** Lab opens a shell pane below (Ctrl+T opens another beside):
  Enter types the selected command into it, `x` types and runs it. The pane is
  your normal shell, so interactive tools (`psql`, `rabbitmqctl`) work
  there.
- **Outside tmux** Enter runs the command and streams its output into the
  Output pane (`c` clears it); `!` opens your shell full screen until you exit.
- **Placeholders** (`{{name}}`, `{{name:default}}`) ask for their values first,
  prefilled with the last value used this session, or the default.
- Tab switches between the commands and the slide; 1 2 3 leave Lab (and close
  its pane).

The shell pane runs your login shell: if your shell takes long to start (a heavy
`.zshrc`), wait for its prompt before running the first command.

It reuses the web Studio's backend (`studio.Workspace`: tree, kinds, titles,
check, starters) and the CLI's own entry point for Build.

## Class: `si play course/ --terminal --class`

A course served with the class on, and the class shown as text instead of
the browser dashboard (RULES.md §28): the links to share, the counts,
learners by lessons (✓ done, a quiz's best score, ✗ a failing check, ·
started; the lessons that fit the width, numbered and listed under the
grid), and who is stuck, fetched from the server's `/_si/class/data` every
two seconds. `r` refreshes, `q` quits and stops the server
(`internal/tui/class.go`).

## Testing it without a window

`go test ./internal/tui` renders slides, the teleprompter and the Studio at
fixed sizes. For a look, `si play x.md --terminal --dump N --size WxH` prints
ANSI that can be turned into HTML and screenshotted headless; a pty driver
(Python `pty`) can press keys in the real programs.
