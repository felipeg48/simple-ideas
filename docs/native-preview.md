# Native document preview protocol

`si mcp <workspace>` offers `si_native_preview` over its existing newline-delimited
JSON-RPC stdio transport. It opens no network listener. Start one helper per
selected workspace; the workspace root is the `si mcp` argument, not a path
supplied by an untrusted tool request.

The native preview protocol is **1**, separate from the MCP transport version.
The client must compare `protocol_version` and `engine_version` before using
HTML. An incompatible protocol request returns `ok: false` and
`error.code: "incompatible_protocol"` with the helper's supported version.

```json
{"jsonrpc":"2.0","id":41,"method":"tools/call","params":{"name":"si_native_preview","arguments":{"protocol_version":1,"path":"chapters/intro.md","request_id":"edit-41"}}}
```

The successful `structuredContent` has `ok: true`, `protocol_version`,
`engine_version`, the echoed `request_id`, `html`, and `diagnostics`. HTML is
the self-contained page produced by the regular `si build` path with inline
media and offline pinned references. For deterministic, workspace-confined
results, preview uses an empty personal `si.conf` profile while retaining the
project's own `si.conf`; compare it with a normal build using the same profile
and `--offline`. The helper copies the workspace into a
private temporary directory, renders there, reads the resulting HTML, and
removes the temporary directory. It never places generated output in the
source project. Normal relative includes and media are included in the copy.
Symlinks are not followed; a document selected through a symlink that leaves
the workspace is refused.

Both protocols accept optional `source` (up to 8 MiB): the editor's current
Markdown or AsciiDoc text. When present, it replaces `path` only inside the
private snapshot. The saved file and its modification time stay untouched;
relative includes and media still resolve from the workspace. The result adds
`revision: "sha256:<hex>"` for that source. Diagnostics use line numbers in
the supplied text, and unsafe references in it are refused. With `source`
omitted, the saved file is used as before.

```json
{"protocol_version":2,"path":"talk.md","source":"# Unsaved title\n","request_id":"edit-43"}
```

Each diagnostic is `{ "file": "chapters/intro.md", "line": 12,
"severity": "error", "message": "..." }`. Files are workspace-relative;
line 0 means the error has no more precise source line. Warnings use severity
`warning`. Invalid documents return `ok: false`, diagnostics, and an `error`
object with `code` and `message`; they do not return partial HTML. Other error
codes include `outside_workspace`, `invalid_path`, `snapshot_error`, and
`build_failed`.

Send `notifications/cancelled` with the JSON-RPC `requestId` when an edit makes
a preview obsolete:

```json
{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":41,"reason":"superseded"}}
```

Cancellation returns `ok: false` with `error.code: "cancelled"`. A new preview
request also supersedes older requests on the same helper; their result has
`error.code: "superseded"` if they finish later. Rendering can finish before a
cancellation is observed, so the client must still display a result only when
its echoed `request_id` equals the latest edit's ID. Responses can arrive out
of order. The caller should use a new JSON-RPC ID and `request_id` for each
edit. Close stdin and wait for the helper to exit when closing the workspace.

The snapshot copies regular files only. For a large workspace, startup time
and temporary disk use scale with its contents. The helper excludes `.git`.
References requiring an uncached remote asset fail under `--offline` rather
than downloading during preview. The helper rejects local references that
escape the workspace in the selected source and included documents.

For a live, keyed review link over files the app sends (comments back as
events), see the [native review host protocol](native-review.md).

## Books, guides and sites (6.9.3)

A file inside a folder with `_nav.md` or `_site.md` previews as `si build
<folder>` writes it: the book, guide or site chrome, the contents, chapter
numbers and cross-references. The answer is byte for byte that page of the
folder build (`data-si-doc` is the page kind; a book chapter carries its
number and the book navigation). Previewing `_nav.md` or `_site.md` itself
returns the book's cover (`index.html`) or the guide's first page; a bundle's
`page` names that page (`ch03.html`, `index.html`). Unsaved `source` works as
for any page: it replaces that file in the snapshot before the folder
renders. The whole folder is rendered (numbering and links need every page)
but only the one page is written: a 30-chapter book answers well under a
second. Every page of the folder is checked for references outside the
workspace, not only the selected one. A course folder (`_course.md`) still
previews page by page. `si check book/_nav.md` checks the whole book.

## Printing a built page yourself

A sandboxed client that cannot start Chrome can print si's HTML with WebKit
(`NSPrintOperation`, `WKWebView.printOperation(with:)`):

- **Decks:** set the paper to the deck's size (16:9: 13.333 × 7.5 in; 4:3:
  10 × 7.5 in) or any landscape paper, all margins 0, horizontal pagination
  fit; load the page with `#print` (or rely on `beforeprint`) so every slide
  is in its final step. One slide per page, as Chrome prints it.
- **Documents** (articles, labs, guide and site pages): A4 or Letter portrait
  with about 20 mm margins; the page's print styles hide the navigation.

## Asset bundles (protocol 2)

Canonical build HTML links copied files by relative URL: a video, a raw
`<audio>`/`<source>`, captions and chapters beside a video, a linked PDF or
ZIP. A client that writes only the HTML somewhere else loses them. Send
`protocol_version: 2` to receive the same HTML plus a **bundle**:

```json
{"protocol_version":2,"path":"talk.md","request_id":"edit-42","release":["b8120-41"]}
```

The answer carries everything protocol 1 does (the `html` is byte for byte
the same) and `bundle`:

```json
{"id":"b8120-42","dir":"/private/var/.../si-native-bundles-123/b8120-42","page":"talk.html",
 "files":[{"path":"talk.html","size":104117,"sha256":"…"},{"path":"m/clip.mp4","size":3000000,"sha256":"…"}]}
```

`dir` is a private folder of the helper holding the build output: the page at
`page` and every copied file at the relative path the HTML uses. `files` is
the manifest (slash paths, never absolute, never `..`; only regular files).
Large media stay files: nothing is put inside the JSON. The bundle is built
from the private workspace snapshot, so it cannot hold a file from outside
the workspace, and a reference that leaves the workspace is refused as in
protocol 1.

**Lifetime.** A bundle is published only by the request that is still the
newest when it finishes: a superseded or cancelled request removes its own
output and never answers a bundle, so an older bundle can never replace a
newer one. A published bundle stays until the first of:

1. the client lists its `id` in `release` on a later `si_native_preview`
   call (do this as soon as the copy is done);
2. four newer bundles have been published (the oldest is removed);
3. the helper ends: stdin closed, SIGINT or SIGTERM. A helper killed outright
   leaves its `si-native-bundles-*` folder for the system's temporary-file
   cleanup.

Copy the files named by the manifest into your own preview folder right after
the answer arrives and verify `size`/`sha256` if you need to. `supported_protocols`
in every answer lists `[1, 2]`; any other version returns
`incompatible_protocol`.

## Play from the preview (7.2.0)

Starting Play used to load the preview bundle in the window, then start `si
play`, which drew the same deck again, then reload the window from it: two
page loads before the talk. Instead, start si play on the bundle and load its
page once:

```text
si play talk.md --bundle <bundle.dir> --ready --addr 127.0.0.1:0
si-ready {"bundle":true,"url":"http://127.0.0.1:52144/talk.html"}
```

- `--bundle <dir>` serves the bundle's page for the deck (`<dir>/talk.html`
  for `talk.md`; the `page` of the bundle) as the play page: si play adds
  only its own settings and scripts (live reload, the terminal drawer, the
  remote relay, the runbook, voices), the slides are not drawn again. Every
  other file is looked up in the bundle first, then beside the deck, so a
  media path the bundle does not hold still works.
- The bundle is the play page until the first change on disk (a reload
  sent) and only while neither the deck nor an include is newer than the
  bundle's page; after that si play renders the deck itself, as without
  `--bundle`. A bundle removed meanwhile (released, or four newer ones
  published) is the same: si play renders. Copy it first and pass the copy
  if the files it alone holds must stay.
- Slide decks only. Articles, guide and book pages, and the `--audience`
  page (which must not carry the notes) are rendered as before.
- `--ready` prints the `si-ready` line on stdout once pages are served (after
  a deck's `setup:` steps, if it has any). `GET /_si/ready` answers
  `{"ready":true,"url":…,"bundle":true}`, `"ready":false` with the steps while
  they run. Start si play when the deck opens (warm) and the Play button only
  loads the URL.

Time from Play to the first slide on screen, a generated 40-slide deck (10
svg canvases, 10 code windows, 10 build-step lists, 10 tables; a 400 KB page),
headless Chromium 1440×900 on an Apple-silicon Mac, median of 7:

| Flow | Page loads | Play to first slide |
|---|---|---|
| Before: bundle in the window, start si play, wait for it, reload from it | 2 | 169 ms |
| `si play --bundle --ready` started at Play, page loaded on the `si-ready` line | 1 | 91 ms |
| Warm: the same started before Play, Play only loads the page | 1 | 57 ms |

si play draws this deck in about 10 ms, so most of the saving is the second
page load and waiting for the server; the warm start also takes the process
start off the Play button.

## Native editing tools (protocol 1)

`si_native_catalog` is a read-only authoring catalog. It takes only
`{"protocol_version":1}` and needs no source or network. The answer has
`engine_version`, a content hash `revision`, and ordered `properties`,
`directives`, `blocks`, and `types` arrays. Properties and directives carry
names, descriptions, examples, applicable document types, and enumerable
values; properties include defaults where specified. Blocks have insertable
`${1:placeholder}` tab stops. Types include starter text. Descriptions draw
from the format text printed by `si rules` and the Studio help beside it.


The same `si mcp <workspace>` process offers editors for the native Studio's
views. They share the preview's envelope: `protocol_version` must be 1;
`request_id` is echoed; every answer has `ok`, `protocol_version`,
`engine_version`, `request_id`, `diagnostics` and, on failure,
`error: {code, message}` with no partial result. `path` is workspace-relative
(no hidden segment, nothing outside the workspace, symlinks resolved) and need
not be saved yet. `source` is the editor's current text, at most 8 MiB
(`source_too_large`). They open no listener and write nothing: an edit answers
the new `source` and its `revision` (`sha256:<hex>` of the text); the native
editor saves it through its own conflict guard. Common error codes:
`invalid_request`, `incompatible_protocol`, `outside_workspace`,
`invalid_path`, `source_too_large`, `cancelled`, `internal`.

### `si_native_motion`

A Motion canvas (`.svg`), as the web Studio's Motion view. Without `op`, the
frame model of the source; with `op` (`internal/motion.Op`: `kind`
`blank|add-frame|del-frame|look|timing|name|add-shape|del-shape`, `frame`,
`part`, `index`, `look`, `dur`, `ease`, `name`, `shape`), that op applied.
Answers `source`, `revision`, `model` (frames and parts) and `snippet` (the
lines that put the animation on a slide). A bad op is `invalid_operation`.

### `si_native_mindmap`

A `type: mindmap` page, or with `line` the ```` ```mindmap ```` fence holding
that line in any `.md`/`.adoc`, as the web Studio's map editor. Without `op`,
the model; with `op` (`internal/mindmap.Op`: `add-child`, `add-sibling`,
`delete`, `delete-many`, `rename`, `set` with `field` text, badge, collapsed,
sticky, target, img, imgAlt, lang or code, `move`, `up`, `down`, `pos`, `tidy`,
`meta`, `add-map`, `copy`), that op applied to that map only: other maps,
fences, comments and unknown text are kept. Answers `source`, `revision`,
`maps` (topics with paths, text, attributes, positions, code), `front` (map
settings), `fence`, `fence_line`, `fences` (the first line of every mindmap
fence in the source), `select` (the topic to select after the edit), `data`
and `opts` (what the canvas draws) and `problems`. `copy` answers `copy`, the
selected branches as Markdown, and leaves the source alone. Codes:
`invalid_selector` (no fence at `line`), `invalid_operation`.

### `si_native_theme_preview`

A theme `.css` file, as the web Studio's Theme view: `source` is the unsaved
CSS; optional `op` is `{token, mode: light|dark, value}` or
`{field: name|extends, value}`. Answers `source`, `revision`, `html` (the
specimen deck drawn with the theme, self-contained), `name`, `extends`, the
declared `light`/`dark` tokens, `effective_light`/`effective_dark` (with the
extended built-in underneath), `issues` (the theme checks, contrast included)
and `extra_css`. `url(...)` references must stay in the workspace
(`outside_workspace`). A newer request supersedes an older one still running
(`superseded`). Codes: `invalid_operation`, `invalid_theme`.

### `si_native_outline`

The presenter outline of one slide deck (`source` optional: the saved file
when absent; includes and AsciiDoc work). Answers `title`, `slides` and
`positions`. Each slide: `id` (`s<N>`, the `<section>` id in the page), `key`
(a hash of file, title and its occurrence: stable across edits elsewhere),
`index`, `title`, `file`, `line`, `steps` (the runtime's last build step),
`minutes`, `notes` (the `Notes:` script), `points`, `voices` (per speaker in a
deck with `speakers:`), `cues` (`[CLICK]` count), `positions` and `exit_say`
(words after the last step's cue, before the next slide). `positions` lists
every place the deck can be, in order: `{index, slide, step, hash, say}`,
one per slide plus one per build step, the same count as the built deck's
navigation; `say` is the script between that position's cue and the next.

To show a position, set the page's `location.hash` to its `hash` (`#N` for
step 0, `#N.K` otherwise): the runtime goes there on `hashchange` and on load,
so reload keeps the place. Moving forward and back is moving through
`positions`; the runtime writes the same hash back as it navigates. Documents
that are not slide decks are `unsupported_document`.

### `si_native_slide`

The web Studio's slide inspector. Without `edit`, `slides` (every slide's
`index`, `file`, `line`, `title`, `topic`, `minutes`, `layout`, `transition`,
`background`, `class`, `eyebrow`, `words`, `clicks`, `steps`), `revision` and
`diagnostics`. With `edit: {field, value}` and `slide: {line, revision}`,
`source` with that one directive set on that slide (`<!-- field: value -->`
replaced, removed when `value` is empty, or added under the heading): every
other byte is kept, CRLF included. `field` is `layout`, `transition`,
`background`, `class` or `eyebrow`; `layout` and `transition` take the values
`si rules` lists. Answers `source`, `revision`, `slides`, `slide` (the edited
slide's facts) and `diagnostics`.

`slide.line` is the slide's first line in `path` as the facts gave it, and
`slide.revision` the revision of the source those facts came from: another
revision is `stale_revision`. A slide that comes from an included file is
`included_slide`: send that file as `path` and `source`. The edit is checked
by parsing the result: it must keep the slide count, set the field on that
slide and add no error, else `unsupported` or `invalid_value` (with the
diagnostics). Other codes: `invalid_locator`, `ambiguous_locator`,
`invalid_field`.
