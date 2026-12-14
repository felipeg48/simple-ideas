# Native review host protocol

`si mcp` offers `si_native_review` for a sandboxed native app that wants the
live review link of `si serve --review` without giving the bundled `si` access
to the project folder. The app owns the folder: it sends the files, persists
the comments, and decides when a listener exists. The helper owns rendering,
the keyed listener and the comment rules (the same page, comment box, limits
and validation as `--review`).

The protocol is **1**, separate from the MCP transport version and from the
[native preview protocol](native-preview.md). Every result's
`structuredContent` has `ok`, `protocol_version`, `engine_version`, the echoed
`request_id`, `action`, `diagnostics`, and on failure
`error: {code, message}`. A request with another `protocol_version` returns
`incompatible_protocol`.

```json
{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"si_native_review","arguments":{
  "protocol_version":1,"request_id":"start-1","action":"start","revision":1,
  "files":{"talk.md":{"text":"# Talk\n..."},"img/logo.png":{"base64":"iVBOR..."},
           ".si/review/talk.md.json":{"text":"[...]"}}}}}
```

## Actions

**`start`** creates a private temporary snapshot from `files` only, then opens
the listener. Nothing listens before a `start`.

- `bind`: `127.0.0.1` (the default), `lan` (every interface, so other devices
  on the network can open the link), or an explicit `host` / `host:port`. No
  port means a free one.
- `https`: `true` serves HTTPS with si's local certificate authority (as
  `--https`); the result then has `ca_url`, the plain-HTTP page where a
  reviewer's device trusts it once. Otherwise plain HTTP.
- `revision`: the snapshot's revision (default 0).
- Returns `session_id`, `url` (with `?k=<key>`), `key`, `bind` (the real
  address and port), `scheme`, `revision`, `cursor: 0`.

**`update`** `{session_id, revision, files, deleted}` writes changed files and
removes deleted ones; open review pages reload. `revision` must be greater
than the session's last one, else `stale_revision` with the current
`revision` in the result (resend from that point). Paths are workspace-relative
with `/`; an absolute path, `..`, `.git/` or any `.si/` path other than
`.si/review/<page>.json` returns `outside_workspace` / `invalid_path`. A
Markdown, AsciiDoc or `si.conf` file whose local references (includes,
images, themes, fonts) leave the snapshot is refused with a diagnostic, and
the whole request is rolled back. Returns `revision` and `conflicts`.

**`events`** `{session_id, since}` returns every event after cursor `since`
(0 for all) and the new `cursor`. Poll it; keep the last cursor you persisted.
Each event:

```json
{"cursor":3,"kind":"reply","page":"talk.md","comment_id":"a1b2c3d4e5f6","rev":4,
 "comment":{"id":"a1b2c3d4e5f6","page":"talk.md","anchor":"slide:3","name":"Ana","text":"...",
            "time":"2026-12-14T10:00:00Z","replies":[...],"rev":4,"x_app":{"read":true}}}
```

`kind` is `comment` (new), `reply`, `resolve`, `reopen` or `update`.
`comment` is the whole comment object after the change, every field kept,
including fields si does not know. `comment_id` is stable for the life of the
comment.

**`stop`** `{session_id}` closes the listener and every open connection (the
key stops working at once) and removes the snapshot. When the host closes
`si mcp`'s stdin, every session stops the same way.

## Comments and conflicts

Comments live in `.si/review/<page>.json`, `<page>` the source path with `/`
written `__` (`notes/intro.md` → `notes__intro.md.json`), a JSON array of
comments. Each comment carries `rev`: 1 when written, one more on every reply
or resolve (`0` or absent on comments from older si).

- **Seed at start, and send your changes with `update`**: put the project's
  `.si/review/*.json` in `files`. They are merged by comment, not written over:
  an incoming comment with a higher `rev` replaces the helper's, one the
  helper does not have is added, one with the same `rev` and the same JSON is
  ignored, anything else keeps the helper's copy and its ID is returned in
  `conflicts`. The helper never drops a comment the host left out. When the
  app changes a comment itself (a reply or a resolve from its own UI), it
  must raise that comment's `rev` by one. Changes the host sends produce no
  events.
- **Persist events in the project**: for each event, read the page's file,
  find the comment by `comment_id`, and replace it with the event's `comment`
  only when the event's `rev` is greater than the stored one (add it when
  absent). Write the file atomically; leave every other comment and field as
  it is. A stored `rev` equal or greater means a concurrent edit on the app's
  side: keep the stored one and send it back with `update`, which reports a
  conflict if the two still differ.

## Privacy

The helper writes nothing in the project, never reads the app's folder, and
logs no document or comment content. The snapshot is a private temporary
directory (0700) removed on `stop` and on exit. A killed helper can leave its
temporary directory behind; the listener dies with the process.
