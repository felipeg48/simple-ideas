---
type: design
title: {{title}}
status: design · waiting for review
description: Send a finished deck to the team's storage with one command, and keep the link in the deck.
tags: new command, phase 1 of 2
---

## What it does

One command uploads the built deck and prints the link.

```console
$ si export talk.md --to storage
> uploaded: https://files.example.com/talk.html
```

## What is uploaded

```layers
talk.html · 2 MB · the page, self-contained · ok
talk.voice/ · 6 MB · the auto-play voice, when there is one · accent
```

## How it decides

```steps
Read the target · `si.conf export.to` · or --to on the command line
Build · `si build talk.md` · the same page as a local build
Upload · `PUT` · one request per file
```

## A flow, written as lines

```text
Write → Build
Build → Upload
Upload → Share
```

```flowchart
Write → Build
Build → Upload
Upload → Share
```

> [!IMPORTANT]
> To decide: whether the link expires.

## Phases

1. Upload and print the link.
2. Keep the link in the deck's front matter.
