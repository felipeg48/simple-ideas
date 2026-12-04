---
type: design
title: A lab in the image, written in Markdown
status: si design · labs in the image · ideas welcome
description: What an author writes for a tiny Unix lab that ships as one image: the document on one side, a terminal and an editor on the other, each step checked. Most of it is the lab syntax si already reads; the new keys are marked.
tags: phase 2 of si dist --container, Markdown and AsciiDoc, 7 new keys
---

## The whole lab, one file

A learner opens it, reads a step, runs it in the terminal (or presses Run), and the step's check turns green. Everything below is one Markdown file next to a `files/` folder.

````markdown
---
type: lab
title: Unix in ten minutes
description: Move around, make files, find things. No experience needed.
sandbox: ubuntu:24.04
sandbox-files: files
sandbox-setup: apt-get update && apt-get install -y tree less
lab-layout: split
lab-editor: on
lab-progress: on
---

# Unix in ten minutes

## Where am I?

Every shell starts in a folder. `pwd` prints it, `ls` lists what is in it.

```bash
pwd
ls
```

<!-- check: test -f /lab/todo.txt · as "You can see todo.txt" -->

## Make a folder

```bash
mkdir notes
cd notes
```

<!-- check: test -d /lab/notes · as "The folder notes exists" -->
<!-- hint: Folder names are case sensitive: notes, not Notes. -->

## Write a file

`echo` prints a line; `>` sends it into a file instead.

```bash
echo "hello from the lab" > today.txt
cat today.txt
```

<!-- check: grep -q hello /lab/notes/today.txt · as "today.txt says hello" -->

## Edit a file

<!-- open: todo.txt -->

The editor beside the terminal has `todo.txt` open. Add a line, `buy milk`,
and save it (⌘S).

<!-- check: grep -qx "buy milk" /lab/todo.txt · as "todo.txt has buy milk" -->

## Find things

```bash
grep -n milk ../todo.txt
wc -l ../todo.txt
```

<!-- check: test "$(wc -l < /lab/todo.txt)" -ge 4 · as "todo.txt has four lines or more" -->

<!-- solution -->
```bash
cd /lab && echo "buy milk" >> todo.txt
```
````

```text
files/
  todo.txt     # three lines to start with
```

## How the steps flow

Each `##` is a step; its checks gate the progress strip, never the learner: every step stays open.

```text
Where am I? → Make a folder
Make a folder → Write a file
Write a file → Edit a file
Edit a file → Find things
Find things → Done
```

```flowchart
Where am I? → Make a folder
Make a folder → Write a file
Write a file → Edit a file
Edit a file → Find things
Find things → Done
token Where am I? → Make a folder → Write a file → Edit a file → Find things → Done
```

## What is already si, and what is new

| Line | Today | In the lab image |
|---|---|---|
| `type: lab` | a lab page | the same |
| `sandbox: ubuntu:24.04` | a Docker box on the host | the base of the image (`FROM`) |
| `sandbox-files: files` | copied into `/lab` | copied into the image's `/lab` |
| `sandbox-setup:` | run when the box starts | run once, when the image is built |
| ```` ```bash ```` + Run | types it into the drawer | the same, in the container's shell |
| `<!-- check: … -->` | **✓ Check** runs it | the same, plus the progress strip |
| `<!-- solution -->` | hidden until asked (courses) | the same |
| `lab-layout:` | **new** | `split`, `ide` or `drawer` |
| `lab-editor:` | **new** | the editor tab beside the terminal |
| `lab-progress:` | **new** | the strip of steps and checks over the page |
| `· as "…"` on a check | **new** | the sentence the learner sees, not the command |
| `<!-- hint: … -->` | **new** | a hint the learner opens if stuck |
| `<!-- open: file -->` | **new** | opens that file in the editor when the step is reached |
| `sandbox-start:` | **new** | run each time the container starts |

## Build it, run it

```console
$ si dist unix-lab.md --container --lab
  image si/unix-lab:2026-12-04   docker (OrbStack), 2 platforms, 96 MB
$ docker run --rm -p 127.0.0.1:8080:7070 si/unix-lab
> open http://localhost:8080/go/7Q2M-4KXD
# Ctrl-C ends the lab; -v unix-work:/lab keeps the learner's files
```

```layers
site/ · 1 MB · the lab page, built · ok
/lab · 4 KB · files/ and the learner's work · ok
/usr/local/bin/si · 42 MB · serves the page, the terminal and the checks · accent
tree, less · 2 MB · sandbox-setup, at build time
ubuntu:24.04 · 78 MB · lab-base · dim
```

## What the learner does

```steps
Open the link · `http://localhost:8080/go/<key>` · the key is in the container's log
Read a step · `## Where am I?` · the page on the left, the terminal on the right
Run it · `▶ Run` · or type it; both go to the same shell, as the learner
See the check · `✓ You can see todo.txt` · the strip moves on; nothing is locked
Edit a file · `⌘S` · the editor saves into /lab, the check reads it
- Stuck · · open the hint, then the solution
```

## Questions to decide

> [!IMPORTANT]
> Should a check run by itself after every command (watching), or only when the learner presses ✓ Check? Watching feels magical; pressing is quieter and cheaper.

> [!IMPORTANT]
> Reset: per step (put `/lab` back as it was before this step) or only the whole lab? Per step needs a snapshot of `/lab` at each step.

> [!IMPORTANT]
> Progress: kept in the browser (as courses do) or in `/lab/.si-progress` so it survives a new browser with the same volume?

> [!IMPORTANT]
> Should a step be able to say which pane it needs (`<!-- terminal: 2 -->` for a second shell, a broker log in a tab)?

> [!WARNING]
> The terminal is a real shell in the container. The key, the local-only port and a normal user (no sudo unless `lab-sudo: on`) are what keep it safe.
