---
title: Simple Ideas, from install to your first slides
theme: series.css
mode: dark
aspect: 16:9
transition: fade
footer: simple-ideas.org
---

# Simple Ideas

<!-- badge: Getting started · Part 1 -->

Your ideas in a text file. Slides, ready to present.

---

<!-- layout: two-col -->
## A text file becomes a talk

```markdown
# Our garden plan

## Shade
Cool mornings all summer.

## Birds
Twelve kinds came back.
```

<!-- column -->

- Every `#` heading starts a slide
- Every line under it is what the slide says
- One command turns it into a talk you can present, share, or print

---

## One file, many things to make

<!-- cards: 3 · steps -->

### Slides · decks · teal
Talks with builds, transitions and a teleprompter.

### Articles and guides · docs
Readable pages with a sidebar and search.

### Books · print · orange
PDF, EPUB and Word from one folder.

### Mind maps · 2D and 3D
A list becomes a map you can explore.

### Flash cards · study · ok
Questions and answers, with spaced repetition.

### Code shows · hi
Code that changes step by step, with notes.

---

<!-- layout: big-number -->

**1 file**

one HTML page per talk: the slides, the pictures and the motion inside, and it works offline

---

## Why plain text?

<!-- steps -->

- It lasts: any editor opens it, today and in twenty years
- It works with git: every change has a history
- AI assistants write it well
- Free and open source

---

## Install it

<!-- cards: 2 -->

### macOS and Linux · brew · teal
`brew install felipeg48/tap/si`

### Windows · winget · orange
`winget install simple-ideas.si`

### Debian, Ubuntu, Fedora · deb and rpm
`sudo apt install ./simple-ideas_…deb`

### Anywhere · one file · hi
Download it, then `./si selfinstall`

---

## Check that it works

<p class="cmd">si --version</p>

---

## Your first talk

<p class="cmd">si new hello --type deck</p>

---

<!-- layout: split -->
## What is inside

<!-- steps -->

- **Front matter** between the two dashed lines: the title and the theme
- **`#` and `##`** headings: one slide each
- **`---`** on its own line: the next slide
- **`Notes:`** what you will say

<!-- column -->

```markdown
---
title: Hello
theme: studio
---

# Hello

The one sentence this talk leaves behind

Notes: Good evening.

---

## Why it matters
```

---

## Watch it change

<p class="cmd">si serve .</p>

---

## A layout for every idea

<!-- cards: 4 -->

### two-col · teal
Two ideas side by side.

### big-number · orange
One number, huge.

### quote
Words worth reading slowly.

### center · hi
One sentence, in the middle.

---

## One point at a time

<!-- steps -->

- Write `<!-- steps -->` above a list
- Each click shows the next point
- So the room listens to you, not reads ahead

---

## One word changes the look

<div class="shots">
<figure><img src="shots/studio.jpg" alt="The studio theme"><figcaption>studio</figcaption></figure>
<figure><img src="shots/forest.jpg" alt="The forest theme"><figcaption>forest</figcaption></figure>
<figure><img src="shots/neon.jpg" alt="The neon theme"><figcaption>neon</figcaption></figure>
<figure><img src="shots/sunrise.jpg" alt="The sunrise theme"><figcaption>sunrise</figcaption></figure>
<figure><img src="shots/newsprint.jpg" alt="The newsprint theme"><figcaption>newsprint</figcaption></figure>
<figure><img src="shots/twilight.jpg" alt="The twilight theme"><figcaption>twilight</figcaption></figure>
<figure><img src="shots/bistro.jpg" alt="The bistro theme"><figcaption>bistro</figcaption></figure>
<figure><img src="shots/playbill.jpg" alt="The playbill theme"><figcaption>playbill</figcaption></figure>
</div>

---

<!-- layout: two-col -->
## Notes and Points

### Notes:
What you say to the room, word for word. The teleprompter scrolls it for you.

<!-- column -->

### Points:
Your own reminders: the main points, the pace, the questions to expect.

---

## Check, then build

<p class="cmd">si check · si build</p>

---

## One build, many ways to share

<!-- cards: 4 -->

### A web page · teal
One HTML file. Email it, host it, open it offline.

### A PDF · orange
`--pdf` prints every slide.

### A handout
`--handout` for the audience.

### A video · hi
`--mp4` films the talk.

---

## The whole loop

<!-- steps -->

1. Install: `brew install felipeg48/tap/si`
2. Start: `si new hello --type deck`
3. Write, and watch: `si serve .`
4. Check and build: `si check`, `si build`

---

# Easy, right?

<!-- badge: Next: a class with motion -->

Free and open source, at simple-ideas.org
