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
