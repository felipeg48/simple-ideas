---
title: Native editor integration
description: si's versioned MCP tools preview unsaved Markdown and AsciiDoc, and provide rule help and insertable snippets to native editors.
---

# Native editor integration

The Mac editor runs `si mcp <workspace>` as a local helper. Its preview tool
accepts the text still in the editor, so typing can be previewed without
saving over the document. Includes and media still resolve from the chosen
workspace. The response carries a source revision and line-numbered
diagnostics; the helper writes neither the draft nor its HTML to the project.

```json
{"protocol_version":2,"path":"talk.md","source":"# New title\n","request_id":"edit-43"}
```

Protocol 1 returns self-contained HTML. Protocol 2 also keeps a private
bundle of copied media for the client to copy. The client checks the echoed
`request_id` and `revision` before showing a result, so an older preview
cannot replace newer text.

`si_native_catalog` gives the editor a versioned list of front-matter keys,
directives, allowed values, examples, document types and insertable snippets
with tab stops. It needs no workspace files or network access:

```json
{"protocol_version":1}
```

Hover help, completions and the insert menu can use the same catalog as the
engine bundled with the app. Its content hash lets the editor cache it until
the rules change. See the [complete native protocol](https://github.com/felipeg48/simple-ideas/blob/main/docs/native-preview.md)
for the response fields and cancellation rules.
