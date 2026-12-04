# 42. Design pages

`type: design` is a design spec: the page a team reviews before building
something. The header shows a status line, the title, the description and a
row of chips; each `##` is a section under a rule, its first paragraph the
lead; code is dark; a code fence followed at once by a drawing becomes a
pair, the source on the left and what it draws on the right; four fences of
its own draw an image's layers, numbered steps, a file tree and a console.
It looks the same in Markdown and in AsciiDoc, follows the theme and dark
mode, and builds to one self-contained page. `si new spec --type design`
starts one; `si --export example --type design` writes this example in both
formats.

````markdown
---
type: design
title: si dist --container
status: si design · 2026-12-04 · waiting for review
description: Hand anyone a site as one image they run with the tool they already have.
tags: builds on si dist, docker · podman, Kubernetes
---

## What is inside the image

si is one static program, so the image needs no operating system.

```layers
site/ · 15 MB · the built pages · ok
/si · 42 MB · the Linux si · accent
scratch · 0 MB · no operating system · dim
```

## Finding the engine

```steps
Apple container · `container system status` · macOS 26 on Apple Silicon.
Docker · `docker info` · Docker Desktop, OrbStack, Colima, Linux.
- None answers · · si writes the files and prints the command.
```

## A lab, step by step

```text
Start → Publish
Publish → Done
```

```flowchart
Start → Publish
Publish → Done
```

```tree
* dist-container/
  Containerfile  # a plain Dockerfile
  + k8s/  # with --k8s
```

```console
$ docker run -p 8080:7070 si/my-tutorial
> open http://localhost:8080
```

> [!WARNING]
> `--push si/x` would go to Docker Hub's `si` namespace, which is not yours.
````

| Front matter | What it shows |
|---|---|
| `status:` | the small line over the title (who, when, the state) |
| `description:` (or `subtitle:`) | the paragraph under the title |
| `tags:` | the chips, comma-separated; the first in the accent |
| `fonts:` | other faces; without it, Space Grotesk, Inter and JetBrains Mono, shipped with si (SIL Open Font License) and inlined, so the page looks the same offline |

| Block | How to write it | What it draws |
|---|---|---|
| a lead | the first paragraph after a `##` | the section's summary, muted |
| a pair | a code fence (` ```markdown `, ` ```text `, any language) followed directly by a drawing fence: a diagram (§38), `chart`, `mindmap`, `scene`, `flow`, `mermaid`, `timeline`, `infographic` | the source beside the drawing; on a phone they stack. Diagrams in a pair are laid out narrower (`width=600` unless set) |
| ` ```layers ` | one layer per line, top first: `Name · size · note · ok\|accent\|dim` | a stack, each layer tinted by its look |
| ` ```steps ` | one step per line: ``Title · `command` · what happens``; a line starting with `- ` has no number | numbered cards, the command under the title |
| ` ```tree ` | indented names; `  # note` after two spaces; `* ` highlights a line, `+ ` marks a new one, `~ ` dims it | a file tree |
| ` ```console ` | `$ ` a command, `# ` a comment, `> ` a good line, `! ` a bad one, the rest output | a dark terminal |
| a table | any Markdown table | a panel with small capital headers |
| an alert | `> [!WARNING]` / `> [!CAUTION]` | a warning note; `> [!IMPORTANT]` is a dashed "to decide" box; `> [!NOTE]`, `> [!TIP]` as usual |
| `flow` | ` ```flow ` (the stage fence, as on architecture pages) | a flow of boxes |

**AsciiDoc.** The same page in AsciiDoc: the header attributes `:type:
design`, `:status:`, `:description:`, `:tags:`; the fences are source
blocks (`[source,layers]`, `[source,steps]`, `[source,tree]`,
`[source,console]`, `[source,flowchart]` …, each between `----` lines);
`WARNING:` and `IMPORTANT:` lines are the notes; a source block followed by
a diagram block is a pair.

```asciidoc
= si dist --container
:type: design
:status: si design · 2026-12-04 · waiting for review
:tags: builds on si dist, Kubernetes

== What is inside the image

[source,layers]
----
site/ · 15 MB · the built pages · ok
/si · 42 MB · the Linux si · accent
----

WARNING: `--push si/x` would go to Docker Hub's `si` namespace.
```

The four design fences draw only on design pages; elsewhere they stay code.
A design page has no contents column; its sections are not numbered (use
`type: architecture` for a numbered design doc with cards and phases).
