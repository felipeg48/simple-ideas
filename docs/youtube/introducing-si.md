---
type: demo
title: Introducing Simple Ideas
app: https://simple-ideas.org
viewport: 1440x900
timeout: 20s
voice: kokoro:af_heart
pronounce: si = ess eye; AsciiDoc = ascii doc
intro: This is how `si` turns plain text into anything you present · Introducing Simple Ideas
outro: This is how `si` turns plain text into anything you present · Free and open source
logo: ../brand/mark.svg
url: https://simple-ideas.org
---

# Introducing Simple Ideas

A tour of simple-ideas.org: what si is, what it makes, and how to get it.

## What is `si`?

What it does: `si` turns plain text into a page that fills any screen.

Say: This is Simple Ideas, or si for short. You write a plain Markdown or AsciiDoc file, and si gives you back something you can present, publish or share.
- go /
- expect text "Write Markdown or AsciiDoc"
- wait 2s

Say: One file in, one HTML file out. No server, no account, no lock-in. It still opens from a USB stick in ten years.
- note "One Markdown file in, one HTML file out" · for 4s
- wait 3s

## What you can make

What it does: `si` makes decks, articles, guides, books, mind maps, code shows and more, from the same Markdown.

Say: And it is not only slides. The same Markdown becomes decks with a teleprompter, articles, tutorials, books with an index, and mind maps.
- scroll to "What you can make"
- wait 1s
- hover "Decks"
- wait 1s
- hover "Mind maps"
- wait 1s

Say: There are code windows whose lines glide from step to step, timelines, infographics, delivery diagrams, status boards, courses and flash cards.
- scroll to "Code windows and shows"
- wait 1s
- hover "Flash cards"
- wait 2s

Say: It even films narrated videos of your web app from one script. This video was made that way.
- scroll to "Web demos"
- note "This video was made with it" at "Web demos" · for 4s
- wait 3s

## Everything on the page is live

What it does: the examples on the site are the real thing, built by `si` and running in the page.

Say: Everything on this site runs in the page. Slides that turn like a cube, numbers that roll, cards that flip. Each one is a single line of Markdown.
- scroll to role=heading "See it move"
- wait 4s

Say: A mind map, and a code show, live too.
- scroll to role=heading "A mind map, live"
- wait 2s
- scroll to role=heading "A code show, live"
- wait 3s

## See it move

What it does: every `si` transition and build animation, playable.

Say: The motion page plays every transition and every build animation, so you can pick the one you want and copy its one line.
- go /motion.html
- expect text "See it move"
- wait 2s
- scroll to "Build animations"
- wait 3s

## Examples

What it does: full examples, a deck, an article, a tutorial, a book, a course, all made with `si`.

Say: The examples are full documents: a deck, an article, a tutorial, a book and a course, all built by si from Markdown.
- go /examples.html
- wait 3s

Say: Here is a deck. It fills any screen, from a phone to a 4K projector, and every slide turns its own way.
- go /features/showcase/transitions.html
- wait 2s
- press ArrowRight
- wait 2s
- press ArrowRight
- wait 2s
- press ArrowRight
- wait 2s

## Get `si`

What it does: `si` is one file for macOS, Linux and Windows; free and open source.

Say: si is one file for macOS, Linux and Windows. Install it with Homebrew, winget, Scoop, a deb or an rpm, or download it and run self install.
- go /download.html
- expect text "Install"
- wait 2s
- scroll to "One file, any system"
- wait 3s

Say: It is free and open source. And this is how si turns plain text into anything you present. Watch the next video to make your first deck, and every Sunday a new feature.
- go /
- wait 4s
