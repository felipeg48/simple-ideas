---
title: Architecture and design pages
theme: lean.css
mode: light
aspect: 16:9
transition: fade
footer: simple-ideas.org
---

# Architecture and design

<!-- badge: Getting started · Part 5 -->

How a system works, and how one change will work, in plain text

---

<!-- layout: two-col -->
## Two kinds of page

### Architecture

The whole system: its shape, how a request flows, the data, the risks, the phases.

<!-- column -->

### Design

One change: what it does, what it adds, how it decides, and what is still to decide.

---

## What you write, what you get

<!-- cards: 4 · steps · enter=rise -->

### A rule, as a card · teal
`` `invariant` **One writer** — … ``

### A flow, as a diagram · orange
`B[Browser] --> G[Gateway]`

### A plan, as phases
A numbered list, one card per phase.

### Numbers · hi
Every section numbered, in the text and the PDF.

---

## Start an architecture page

<p class="cmd">si new orders --type architecture</p>

---

## Watch it take shape

<p class="cmd">si serve . · nano orders.md</p>

---

## A design for one change

```sequence
Dev -> CLI: si export talk.md
CLI -> Build: build the page
Build --> CLI: talk.html
CLI -> Storage: upload
Storage --> Dev: the link
```

---

## Start a design

<p class="cmd">si new export --type design</p>

---

## Print it, share it

<p class="cmd">si build . -o out --pdf</p>

---

# Easy, right?

<!-- badge: Free and open source -->

simple-ideas.org
