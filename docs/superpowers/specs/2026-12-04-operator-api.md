---
type: design
title: The operator API
status: si design · 2026-12-04 · waiting for review
description: Whoever made a deck, a course or a lab and runs it in a container can look at it, fix it in place and look after a learner through a small, documented API, behind a token only the operator has. Learners and readers never see it.
tags: si serve · si lab · si class, operator token, si ops, 3 phases
---

## Who it is for

Two people reach a running image, with two different secrets.

| | Learner or reader | Operator |
|---|---|---|
| Who | someone taking the lab, reading the site | whoever made it and runs the container |
| Secret | the learner key (`/go/<key>`, a lab only) | the operator token |
| Gets | the pages, the shell, Run, checks | status, in-place fixes, resets, keys, progress, logs |
| Where | the browser | `si ops` on the operator's computer, or `curl` |

The operator API is documented and versioned (`/_si/ops/v1/`): a contract other tools can rely on. It is not open to anyone: without the token every operator address answers 404, as if it did not exist.

## The token

```steps
Made at start · `si serve` / `si lab` print it once · a new one each start, like the learner key
Or fixed · `SI_OPERATOR_TOKEN=…` · the same token across restarts (a secret store, Kubernetes)
Sent as · `Authorization: Bearer <token>` · never in a URL, so it stays out of logs and history
Turned off · `--operator off` · no operator API at all
```

```console
$ docker run --rm -p 127.0.0.1:8080:7070 si/unix-lab
si lab 5.4.0 · Unix in ten minutes
  open         http://localhost:7070/go/SCW4-RAQX
  key          SCW4-RAQX
  operator     sio_3f9c…  (si ops, Authorization: Bearer; shown once)
```

## What it can do

| Need | Call | Answer |
|---|---|---|
| What is running | `GET /_si/ops/v1/status` | version, content fingerprint, uptime, mode (site, live, lab), learners and open shells |
| Fix one file in place | `PUT /_si/ops/v1/files/<path>` | the source replaced; the page re-renders and open browsers reload |
| Read a file | `GET /_si/ops/v1/files/<path>` | the source as it is now |
| Replace the content | `POST /_si/ops/v1/content` | a `.tar.gz` of the folder, checked, then swapped all at once |
| Undo the last change | `POST /_si/ops/v1/content/undo` | the content before the last `PUT` or `POST` |
| Lab: reset | `POST /_si/ops/v1/lab/reset` | `/lab` back to the image's copy, shells restarted, progress cleared |
| Lab: new key | `POST /_si/ops/v1/lab/key` | a new learner key (the old one stops working) |
| Lab: progress | `GET /_si/ops/v1/lab/progress` | each step's checks: passed, failed, not tried, and when |
| Logs | `GET /_si/ops/v1/logs?lines=200` | the last lines si wrote |

A change through the API lives as long as the container, or as long as its volume. The lasting fix is to change the sources and build the image again; `si ops` says so after each change.

## From the operator's computer

`si ops` is the client. The address and token come from flags, `SI_OPS_URL` and `SI_OPERATOR_TOKEN`, or a saved login (`si ops login`, kept in `~/.si/ops.json`, mode 0600).

```console
$ si ops http://lab.example.com:8080 status
  si 5.4.0 · lab · Unix in ten minutes · up 2 h 14 min
  content      7c1e…  (built 2026-12-04 09:12)
  learner      1 open shell, 3 of 5 steps passed
$ si ops http://lab.example.com:8080 push unix-lab.md
  unix-lab.md  replaced, re-rendered, 1 browser reloaded
# A lasting fix: si dist unix-lab.md --container --lab, then run the new image.
$ si ops http://lab.example.com:8080 lab reset
  /lab reset (5 files), 1 shell restarted, progress cleared
$ si ops http://lab.example.com:8080 lab key
  new key 7Q2M-4KXD: http://lab.example.com:8080/go/7Q2M-4KXD
```

## A fix during a class

```text
Operator → si ops: push unix-lab.md
si ops → Container: PUT files/unix-lab.md
Container → Container: re-render the page
Container --> Learner's browser: reload
Container --> si ops: 200 replaced
```

```sequence
Operator → si ops: push unix-lab.md
si ops → Container: PUT files/unix-lab.md
Container → Container: re-render the page
Container --> Learner's browser: reload
Container --> si ops: 200 replaced
```

## What changes in the image

For a fix in place to work, the content must be writable and must be the sources, not the built pages.

```tree
/src/  # the sources (--serve live, a lab): what the API edits
* /src/.si-ops/  # the content before each change (undo), the log
/site/  # the built pages (--serve site): only POST content replaces them
/lab/  # the learner's files; reset copies them back from /lab.orig/
~ /lab.orig/  # the image's copy of /lab, read-only
```

- `COPY --chown=65532:65532` (or the `learner` user in a lab) makes `/src` writable by si and nothing else.
- In `--serve site` mode there are no sources: `PUT files/` answers 409 and `POST content` takes a built folder instead.
- `si dist --container --operator off` builds an image whose API cannot be turned on.

## Classes

`si class` (many learners, a box each) gets the same API with a seat in the path: `POST /_si/ops/v1/seats/{code}/reset`, `POST /_si/ops/v1/seats/{code}/key`, `GET /_si/ops/v1/seats` (who joined, each seat's progress). The class planner already does these by hand; the API lets a script do them.

> [!WARNING]
> The operator token can replace the content and reset learners. Keep it out of chat messages and screenshots; set it with `SI_OPERATOR_TOKEN` from a secret store rather than typing it, and publish the port only where the operator can reach it.

> [!IMPORTANT]
> To decide: should the operator API listen on its own port (say 7071, never published to learners) instead of the same port behind the token? A separate port is harder to reach by mistake; one port is simpler to run.

> [!IMPORTANT]
> To decide: should `si ops push` also save the change back to the operator's own sources folder, so the lasting fix is never forgotten?

## Phases

1. **Look and fix:** the token, `status`, `files` (`GET`, `PUT`), `content` and `undo`, `logs`; `si ops` with `status`, `push`, `pull`, `logs`; writable `/src` in the image.
2. **Labs:** `lab/reset`, `lab/key`, `lab/progress` (with the progress file in `/lab`).
3. **Classes:** seats in the path; the planner and `si ops` share the calls.
