---
title: A book from a folder of text files
theme: lean.css
mode: light
aspect: 16:9
transition: fade
footer: simple-ideas.org
---

# Books

<!-- badge: Getting started · Part 4 -->

A folder of text files becomes a real book

---

<!-- layout: two-col -->
## A folder becomes a book

```text
garden/
  _nav.md          the title and the order
  preface.md
  chapters/
    basics.md
    soil.md
    water.md
  a-glossary.md
```

<!-- column -->

- One file per chapter
- `_nav.md` says the title, the parts and the order
- si does the numbers, the contents and the index

---

## What you get

<!-- cards: 4 · steps · enter=rise -->

### A cover · teal
Title, subtitle, edition.

### Contents · orange
Parts and chapters, numbered.

### An index
Every marked word, A to Z.

### One file · hi
The whole book, on one page, and as a PDF.

---

## Start a book

<p class="cmd">si new garden --type book</p>

---

## Watch it take shape

<p class="cmd">si serve garden</p>

---

## Numbers, for free

<!-- cards: 4 -->

### Chapters · teal
1, 2, 3, and A, B for appendices.

### Sections · orange
2.1, 2.2, in the text and the contents.

### Figures and tables
Figure 2.1, Table 2.1, with captions.

### Cross-references · hi
`[](#tbl-…)` writes "Table 2.1" for you.

---

<!-- layout: two-col -->
## An index, as you write

```markdown
Good ((soil)) is dark and crumbly.

| Greens | ((compost)) | two buckets |
```

<!-- column -->

- Two round brackets around a word
- It stays in the text, lightly marked
- And it goes to the index, with its section

---

## Print it, publish it

<p class="cmd">si build garden --pdf --epub --docx</p>

---

<!-- layout: big-number -->

**--audio**

the same book as an audiobook, with a chapter for every chapter

---

# Easy, right?

<!-- badge: Free and open source -->

simple-ideas.org
