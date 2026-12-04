---
type: design
title: The operator API
status: phase 1 DONE (v5.7.0, with the lab calls of phase 2); Ask for help and classes next; phase 4 is proctored exams
description: Whoever made a deck, a course or a lab and runs it in a container can look at it, fix it in place and look after a learner through a small, documented API, behind a token only the operator has. Learners and readers never see it.
tags: si serve · si lab · si class, operator token, Ask for help, si ops, 3 phases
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
| Lab: give the learner a file | `PUT /_si/ops/v1/lab/files/<path>` | the file written into the learner's `/lab` (owned by them); the lab page says "Your instructor added notes/todo.txt" |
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
si ops → Container: PUT files/unix-lab.md (port 7071)
Container → Container: re-render the page
Container --> Learner's browser: reload
Container --> si ops: 200 replaced
```

```sequence
Operator → si ops: push unix-lab.md
si ops → Container: PUT files/unix-lab.md (port 7071)
Container → Container: re-render the page
Container --> Learner's browser: reload
Container --> si ops: 200 replaced
```

## Help, when the lab runs on the learner's laptop

A learner who runs the lab on their own computer publishes it to `127.0.0.1` only, so the operator cannot reach it: that is on purpose. **Ask for help** opens a way in, only when the learner asks and only for a while.

```steps
The learner clicks Ask for help · `the lab page` · si lab opens a short-lived tunnel to the operator API alone (never the pages, never the shell)
They get a help link · `https://… /_si/ops/v1 · help code 4KXD-91QM` · one code, good for 30 minutes or until they click Stop helping
They send it to the operator · `chat, email` · the link and code are all the operator needs
The operator pushes the fix · `si ops <help link> --code 4KXD-91QM lab put todo.txt` · written into their /lab, a note on their page
- It closes by itself · · after 30 minutes, at Stop helping, or when the container stops
```

```console
$ si ops https://quiet-river.trycloudflare.com --code 4KXD-91QM lab put files/todo.txt
  todo.txt     written to the learner's /lab (3 lines); their page shows a note
  help         27 minutes left; the learner can stop it at any time
```

- The tunnel is a Cloudflare quick tunnel (as `si class --tunnel` and `si play --tunnel` use): `cloudflared` goes into a lab image when `lab-help: on` (about 30 MB).
- The help code is not the operator token: it opens only the lab calls (`lab/files`, `lab/progress`, `lab/reset`), and only during that help session.
- The learner sees every change the operator makes, as a note on the page.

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

**Decided (2026-12-04).** The operator API listens on **its own port, 7071**, never published unless the operator asks (`-p 127.0.0.1:7071:7071`); the learner's port 7070 has no operator calls at all, and Ask for help tunnels to 7071 alone. `si ops push` sends files **from the operator's own sources**, so the fix is already saved there; `si ops pull` brings back anything changed in the container.

## Phases

1. **Look and fix:** the token, `status`, `files` (`GET`, `PUT`), `content` and `undo`, `logs`; `si ops` with `status`, `push`, `pull`, `logs`; writable `/src` in the image.
2. **Labs:** `lab/files`, `lab/reset`, `lab/key`, `lab/progress` (with the progress file in `/lab`); **Ask for help** (`lab-help: on`, a quick tunnel, a help code, notes on the learner's page).
3. **Classes:** seats in the path; the planner and `si ops` share the calls.
4. **Proctored exams:** see `2026-12-04-proctored-exams.md`.
