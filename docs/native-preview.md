# Native document preview protocol

`si mcp <workspace>` offers `si_native_preview` over its existing newline-delimited
JSON-RPC stdio transport. It opens no network listener. Start one helper per
selected workspace; the workspace root is the `si mcp` argument, not a path
supplied by an untrusted tool request.

The native preview protocol is **1**, separate from the MCP transport version
(2 adds a media bundle, 3 a long-lived session with incremental previews:
see [Sessions](#sessions-protocol-3)).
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
and `--offline`. The helper keeps a copy of the workspace in a private
temporary folder for as long as it runs, brings it up to date before each
preview (only files whose size or modification time changed are copied
again; removed files go), renders there and reads the resulting HTML. The
folder goes when the helper ends. It never places generated output in the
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

A `source` lives for the request that carries it and for no other.
The next request, for this document or any other, sees the saved file
unless it sends `source` itself: a deck that includes the file, another
chapter of its book and a bundle made later never show unsaved text left
by an earlier request, and a save always wins. To keep previewing an
unsaved buffer, send its text with every request for it.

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

Cancellation returns `ok: false` with `error.code: "cancelled"` and stops that
request only: other requests on the helper keep running. A new preview
request for the same document also supersedes older requests for it: an
older one still rendering stops and answers `error.code: "superseded"`.
Newer means written later: the helper numbers requests as it reads them from
stdin, so of two previews of one document written back to back the second
one is never the superseded one, whichever starts first.
Previews of other documents are not superseded. Rendering can finish before a
cancellation is observed, so the client must still display a result only when
its echoed `request_id` equals the latest edit's ID. Responses can arrive out
of order. The caller should use a new JSON-RPC ID and `request_id` for each
edit. Close stdin and wait for the helper to exit when closing the workspace.

**Limits of the transport.** One JSON-RPC request is one line of at most
64 MiB (`mcp.MaxRequest`), room for several unsaved buffers at the 8 MiB
per-source limit (`source`, each of `si_native_index`'s `buffers`). A longer
line is read to its end and answered with a JSON-RPC error, and the session
goes on:

```json
{"jsonrpc":"2.0","id":7,"error":{"code":-32600,"message":"request too large: a request line is at most 67108864 bytes","data":{"code":"request_too_large","limit":67108864}}}
```

`id` is the request's when it comes before `params` in the line, else
`null`. A request whose JSON-RPC `id` is still in flight (no answer sent yet)
is refused with `-32600` and `data.code: "duplicate_id"`; the first request
keeps running and keeps its cancellation. An id can be used again once its
answer has arrived.

**Columns.** Every range the native tools send or take (diagnostics, index
definitions and references, rename edits, lint findings, the `column` of a
request) is 1-based with the end exclusive. By default columns count Unicode
scalar values (`position_encoding: "utf-32"`, Go runes): `🎉` is one column,
`é` written as `e` plus a combining accent two. Send
`"position_encoding": "utf-16"` in a call's arguments to count UTF-16 code
units instead, as NSString, NSTextView and LSP clients do (`🎉` two columns, a
combining accent and a CJK character one each); every column in and out of
that call uses it. Every answer of every native tool says which unit it used
in `position_encoding` (the ones with no columns too: the catalog, release,
invalidate and review answers say `utf-32`, or `utf-16` when asked); any
other value is `invalid_request`. An answer echoes `request_id` and
`position_encoding` also when another argument has the wrong JSON type
(`"protocol_version": "3"`): the error is `invalid_request`.

The snapshot copies regular files only, and leaves out `.git`,
`node_modules`, si build output folders (those holding `.si-build.json`) and
media files of 8 MiB or more (video, audio, pictures) until a document names
them (a reference, or only the file's name, in the document or its
includes): a folder of recordings is not copied until a page uses one. The
first preview walks the workspace once; later previews do not walk it (see
[What the session keeps](#sessions-protocol-3)).
References requiring an uncached remote asset fail under `--offline` rather
than downloading during preview. The helper rejects local references that
escape the workspace in the selected source and included documents.

For a live, keyed review link over files the app sends (comments back as
events), see the [native review host protocol](native-review.md).

## Sessions (protocol 3)

`si mcp <workspace>` is meant to stay running for as long as the workspace is
open: start it once, send every call over the same stdin, read answers from
stdout, and close stdin when the workspace closes. One-shot use (one line in,
stdin closed, wait for the answer) still works for every protocol.

**Many requests at once.** Each request is answered in its own goroutine and
matched to its question by the JSON-RPC `id`: answers can arrive in any
order. Renders run side by side (7.3): none reads the helper's working
folder, and the quick tools (`si_native_outline`, `si_native_slide`,
`si_native_mindmap`, `si_native_theme_preview`, index, catalog) share no lock
with a preview, so an outline answers in about a millisecond while a
3,000-slide deck or a book chapter renders. Previews of one workspace share
its snapshot: a preview whose refresh copies a changed file (or writes the
editor's new text) waits for the renders reading the snapshot to finish,
and a newer request for the same document stops the older one's render at
once. Only a preview that needs a whole `si build` (a project `structure:`,
a video edit) runs alone.

**Cancel.** `notifications/cancelled` with a request's JSON-RPC id stops that
request only. The render itself checks for cancellation (between slides,
document parts and guide pages, before each code block and diagram), so it
stops within a few milliseconds and frees the snapshot for the next preview
(`BenchmarkNativeCancel`: under 1 ms after a cancel 50 ms into a 3,000-slide
preview; parsing, at most about 20 ms for 3,000 slides, runs to its end). A
cancelled or superseded request publishes no bundle and leaves no files: its
working folder is removed before it answers.

**What the session keeps.** The workspace copy, the reference check of
every file (by size and modification time), each media file's SHA-256,
every theme `.css` file's CSS (by path, size and time), the authoring
catalog, the stills ffmpeg could not make of a video, what each book or
guide page gives the others (below), and the last four pages answered per
document: the page memory. A patch can start from any of those four
(`base_revision`); a client that shows an older page, because it skipped
four or more answers, gets `full_load: "base"` and loads the whole page.

The copy is refreshed without walking the workspace: a preview lists again
the folders whose modification time changed (a file added, removed or
renamed there) and reads the size and time of the source files (`.md`,
`.adoc`, `.asciidoc`, `.conf`, `.css`, `.svg`, `.csv`, `.tsv`, `.json`,
`.yml`, `.yaml`), of every file the document and its includes reference,
and of the media its last render used; a changed one is copied again. With
20,000 small files beside a one-slide deck a warm preview takes about 1 ms
(`BenchmarkNativePreviewManyFiles`); the first one still copies them. A file
of another kind changed in place, one no document references, and a file
whose content changed while size and time did not (a tool that restores
times) need `si_native_invalidate`:

```json
{"protocol_version":3,"paths":["parts/text.md","theme/"],"request_id":"inv-1"}
```

`paths` are workspace-relative files or folders; none (or `[]`) forgets
everything. Answers `{ok, protocol_version: 3, engine_version, request_id}`;
a path outside the workspace is `outside_workspace`.

**Bundles in a session.** A protocol-3 preview answers the protocol-2 bundle
with two changes:

1. A newer bundle of the same document replaces the older one (it is
   removed when the newer one is published), so one document has one bundle
   at a time, however many previews it gets; protocol-2 bundles keep their
   own rule (the four newest). Release a bundle sooner with `release` on the
   next preview or with `si_native_release`:
   ```json
   {"protocol_version":3,"bundles":["b8120-42"],"request_id":"rel-1"}
   ```
   `released` in the answer is how many bundles were removed: an unknown or
   already removed id counts none.
2. Media is content-addressed. Every copied file (video, audio, captions,
   linked file) is stored once in the session's `media_dir` under its
   SHA-256 and extension (`3f9c….mp4`) and hard-linked into the bundle (a
   copy where the file system has no hard links). Unchanged media is never
   copied or hashed again; its manifest entry carries `media` (that file
   name), so a client that already has `media_dir/<media>` can skip it:
   ```json
   {"path":"m/clip.mp4","size":3000000,"sha256":"3f9c…","media":"3f9c….mp4"}
   ```
   `bundle.media_dir` is the folder. A media file stays there as long as a
   kept bundle links it: when the last bundle that uses a version is
   released or replaced, that version is removed (copy what you need from
   `media_dir` before releasing the bundle). The folder goes when the helper
   ends.

Disk use stays bounded: one bundle per document, media once per content and
only while a kept bundle uses it, no request folders left
(`TestNativeSessionThousandPreviews`: 1,000 previews of one document, one
bundle, one media file; `TestNativeSessionMediaVersions`).

**Private folders.** A helper's folders in the system temporary folder carry
its process id: `si-native-session-p<pid>-…`, `si-native-bundles-p<pid>-…`,
`si-native-home-p<pid>-…`. When a helper starts its first session it removes
the folders of helpers that are gone (killed outright, so nothing removed
them): those whose process is not running (checked on macOS, Linux and
Windows). A folder with no process id in its name belongs to a helper
before 7.2.1, which may still be running whatever the folder's age: it is
never removed by another helper, only by its own or by the system's
cleaning of the temporary folder. A helper stopped by SIGTERM or SIGINT
removes its folders first, also in the middle of a render.

### Sections, hashes and patches

A protocol-3 answer adds `page_revision` (`sha256:<hex>` of the answered
HTML) and `sections`, one per slide of a deck or per section of a document
(an article, lab, guide, site or book page: the run of top-level elements of
the main column from one `h2` to the next; the part before the first `h2` is
the first section):

```json
"sections":[{"id":"s1","key":"7c1e0a9b2d44","hash":"616c26b51cbcc4c2","index":0}, …]
```

- `id` is where it is in the page: `s<N>` (the slide's `<section>` id) or
  `d<N>` (the document section's number).
- `key` stays the same while the slide's file and title (a section's heading
  id) stay, wherever it moves or whatever else changes.
- `hash` is the content: the same `hash` is the same HTML (a slide's
  `data-src` source line is left out, so a line typed above it changes no
  later slide's hash). A picture that repeats in the page is embedded once
  and each use names it by its content (`data-si-m-src="<id>"`), so
  changing which picture one slide shows changes that slide's hash alone.

The protocol-3 HTML carries them: a slide's `<section>` gets
`data-si-key="…" data-si-hash="…"`; every top-level element of a document
section gets `data-si-sec="d<N>"`, its first one the key and hash too.
Protocols 1 and 2 answer the build's bytes, without these marks.

Send `base_revision` (the `page_revision` of the page the client shows) and
the answer also says how to get from that page to this one: either
`patch` or `full_load` (the reason a patch is not enough):

| `full_load` | Why |
|---|---|
| `base` | the session does not have that page (it keeps the last four per document) |
| `count` | slides or sections were added or removed |
| `order` | slides or sections changed places |
| `theme` | the theme's CSS changed (`theme:`, the theme file, user CSS) |
| `head` | anything else outside the parts: the title, fonts, scripts, a document's contents list (a heading changed) |
| `layout` | a `page-layout: cards` page (doc.js regroups its sections) |
| `unsupported` | a page with no slides or main column (a mind map page, a status board's own frame) |

On `full_load`, load `html` (or the bundle's page) as before. A `patch` is:

```json
{"slides":[{"id":"s2","key":"…","hash":"…","html":"<section class=\"si-slide …\" …>…</section>"}],
 "removed":[], "src":{"s3":"talk.md:31"}, "data":"{…}"}
```

`slides` lists the changed parts with their new HTML (a slide's whole
`<section>`; a document section's run of elements); `src` the slides whose
only change is their source line; `data` (only when it changed) the new
`si-data` text (notes, timings, auto-play script). `removed` is always empty
in si's own answers (a removed part is a `count` change) but the page
accepts it.

**`SI.patch(patch)`** is in every built deck and document page. Call it in
the page with the answer's `patch`:

```js
SI.patch({slides:[{id:"s2", html:"<section …>…</section>"}], removed:[], src:{}, data:null})
```

- Decks: each slide named by `id` takes the new section's attributes and
  content in place (the same element; the current slide, build step and
  overview stay, `#N.K` in the address too); the build steps, canvases and
  counters of the current slide are applied again and it is fitted again.
- Documents: each section's run of elements is replaced; the scroll
  position stays; the contents highlight follows the new headings.
- Both: Mermaid renders the new diagrams, and the page sends `si-patched`
  (a `CustomEvent` on `document`, `detail.ids` the patched ids): charts,
  delivery diagrams, scenes, code windows, 3D models, arrangements,
  timelines, infographics, mind maps and video players start the figures
  they find new. Highlighting is done by si, in the HTML: nothing to run.
  Returns the number of parts patched.

The thumbnail view can keep a picture per `hash` and draw again only the
slides whose hash changed.

### Speed

Go benchmarks in `cmd/si/mcp_native_bench_test.go` (generated workspaces: a
40-slide deck with code and pictures, a 30-chapter book with six sections a
chapter), Apple M3 Max, protocol 1, each preview of the unchanged document:

| | 7.1.2: one process per preview | 7.2.0: one process per preview | 7.2.0: second and later previews in one session |
|---|---|---|---|
| 40-slide deck | 30–35 ms | 29–34 ms | 4 ms |
| 30-chapter book page | 74 ms | 75 ms | 55–61 ms |

In process (no process start), 7.1.2 took 21–27 ms for the deck and 57–84 ms
for the book page on every preview; a 7.2.0 session takes 9 ms for its first
deck preview and 3.5 ms after, 59 ms and 51 ms for the book page (the whole
book is rendered for its numbers and links: that is most of what is left).
The deck gains most: no workspace copy, one render instead of two (the
diagnostics and the build were separate renders), no second process start.
Run them
with `go test ./cmd/si -run '^$' -bench 'NativePreview|NativeProcess'`.

7.3 (issues #80, #81), same machine, in process: the 30-chapter book page
takes 2.4 ms warm (only that page is rendered), the 40-slide deck 2.8 ms.
`cmd/si/mcp_native_perf_test.go` measures the rest: a one-slide outline
answers in 0.6 ms (p95) while 3,000-slide previews run back to back
(`BenchmarkNativeOutlineDuringPreview`; 7.2: 332 ms), a cancel 50 ms into a
3,000-slide preview frees the snapshot in 0.1 ms (`BenchmarkNativeCancel`;
7.2: 261 ms), an edited chapter of a 200-chapter book answers in about 20 ms
(`BenchmarkNativeBookPageEdit`; 7.2: 671 ms), and a one-slide deck beside
20,000 small files in about 1 ms warm (`BenchmarkNativePreviewManyFiles`;
7.2: 76 ms). Rendering a 3,000-slide deck itself fell from 371 ms to about
70 ms: a page without extensions no longer looks for the project's si.conf
once per block.

## Books, guides and sites (6.9.3)

A file inside a folder with `_nav.md` or `_site.md` previews as `si build
<folder>` writes it: the book, guide or site chrome, the contents, chapter
numbers and cross-references. The answer is byte for byte that page of the
folder build (`data-si-doc` is the page kind; a book chapter carries its
number and the book navigation). Previewing `_nav.md` or `_site.md` itself
returns the book's cover (`index.html`) or the guide's first page; a bundle's
`page` names that page (`ch03.html`, `index.html`). Unsaved `source` works as
for any page: it replaces that file in the snapshot before the folder
renders. The first preview renders every page; later previews render only
the page asked for and take the rest from what the session remembers of each
page (its numbered labels, index terms, section titles and snippets, anchors
and links), read again only for the pages whose files changed: the page's
cross-references, index term numbers, search data and the book's link
checks come out as the whole folder build writes them. A chapter of a
200-chapter book answers an edit in about 20 ms (`BenchmarkNativeBookPageEdit`;
7.2 rendered the whole book, about 700 ms). A changed include renders the
pages that include it again. A change to another file the book reads
(`_nav.md`, a partial, `si.conf`, a style sheet, a picture or data file in
the book's folder, a file outside it that a page names) renders every page
again once. A file the book does not read changes nothing: another
document saved or previewed with an edited buffer, a new file elsewhere in
the workspace, a new document in the book's folder that `_nav.md` does not
list, a `.DS_Store` (`BenchmarkNativeBookPageAfterChange`). A file outside
the book's folder counts as read when a page, an include, `_nav.md` or
`si.conf` holds its name; `si_native_invalidate` reads everything again.
Previewing `_nav.md` (the cover) renders the whole book. Every page of the folder is checked for references outside the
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
   leaves its `si-native-bundles-p<pid>-*` folder; the next helper's first
   session removes it (see Private folders).

Copy the files named by the manifest into your own preview folder right after
the answer arrives and verify `size`/`sha256` if you need to. `supported_protocols`
in every answer lists `[1, 2, 3]`; any other version returns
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
- Media the bundle's page inlined (data URIs of 1 KB or more: pictures,
  posters, fonts) is taken out of the play page and served at
  `/_si/bundle-media/<sha256><ext>` (the 64 hex characters of the medium's
  SHA-256), so the page is about the size si play's
  own is, not twice it.
- A native preview bundle holds `.si-bundle.json` (`{"user_conf":false}`): it
  was drawn with the project's `si.conf` alone. si play keeps those settings
  after the first change too, so the look does not change mid-talk; a folder
  without it (si build output) renders with your own `si.conf` as usual.
- `--ready` prints the `si-ready` line on stdout once pages are served (after
  a deck's `setup:` steps, if it has any). It is the first and only line on
  stdout: with `--ready` every other line si play prints goes to stderr, so a
  client reads stdout's first line. `GET /_si/ready` answers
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
`{"protocol_version":1}` (and an optional `request_id`, echoed like every
native tool's) and needs no source or network. The answer has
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

### `si_native_index` and `si_native_rename` (7.2.0)

A project index for go to definition, find references and rename, over
every `.md`, `.adoc` and `.asciidoc` file of the workspace, with unsaved
`buffers` (path to text) read in place of the saved files. Protocol 1:
`protocol_version: 1` and a `request_id`, echoed back.

`si_native_index` answers `definitions` and `references`, each with `kind`,
`file`, `line`, `column`, `end_line` and `end_column` (1-based, the end
exclusive; columns in Unicode scalar values, or UTF-16 code units with
`position_encoding: "utf-16"`: see Columns above):

| Definitions | References |
|---|---|
| `heading`: a title and its id (`auto: true` when si makes the id from the title) | `xref`: `<<id>>`, `xref:file.adoc#id[]`, `[text](#id)`, `[text](file.md#id)` |
| `anchor`: `[[id]]`, `[#id]`, `anchor:id[]`, `{#id}`, `id="…"` | `attribute`: `{name}`, `ifdef::name[]` |
| `attribute`: `:name: value` | `footnote`: `[^x]`, `footnote:x[]` |
| `footnote`: `[^x]: text`, `footnote:x[text]` | `linkref`: `[text][x]` |
| `linkref`: `[x]: url` | `include` and `image`, by `target` (includes inside listings too) |

An anchor line above a heading (`[[id]]` or `[#id]`, then `== Title`) gives two
definitions of that id: the `anchor` and the `heading`, whose `id_range` is
where the anchor writes the id. Go to definition, find references and rename
work from either; a rename edits the anchor. Ids take Unicode letters, as
Asciidoctor's do (`[[début]]`, `<<début>>`; `{#début}` in Markdown), and si
draws and resolves them.

Code is text, not source: nothing inside a fenced block or a Markdown inline
code span (`` `[code](#intro)` ``) is indexed, so find references does not
list it and a rename leaves it as written.

A name defined in several documents (an attribute as `:prod:`, an id)
resolves, for a use in a file that defines none, to the document that
includes that file (directly or through other includes), then to a file
that document includes (a shared attributes file), and only then to another
document of the workspace.

A reference that names a definition carries it as `definition`. With `file`,
`line` and `column`, the answer is only the symbol there: its `definition`
and every reference to it. The index stays in memory for the life of
`si mcp`: a file is read again only when its size or time changes, a buffer
when its text does. Send `changed: [path]` after a typing pause to re-read
that one buffer and trust the rest: about 1 ms in a 200-file book. `read`
says how many files the call read.

`si_native_rename` takes `file`, `line`, `column` (a definition or a use of
it) and `new_name`, and answers `edits` (`file`, the range, `new_text`) for
the definition and every reference in every file. It writes nothing; every
other byte stays as it is. An attribute set in several files is renamed in
all of them. Codes: `not_renamable` (a heading id made from its title: give
the heading an explicit id first), `invalid_name`, `name_taken`,
`nothing_here`, `outside_workspace`, `incompatible_protocol`.

Every diagnostic of the native tools now has a range: `line`, `column`,
`end_line` and `end_column`. A lint finding has its own columns; any other
problem covers its line's text. A problem in an included file names that
file and its line, in `si_native_outline` and `si_native_slide` as in
`si_native_preview`: the same workspace-relative file, line and range from
every tool, whatever folder the helper was started in (an app launched from
the Finder runs it in `/`).

Limits: the index reads lines, not the converted page (a code span that
wraps onto a second line is not seen as one). An AsciiDoc heading's
id uses the `:idprefix:` and `:idseparator:` of its own file, not those of a
file that includes it.
