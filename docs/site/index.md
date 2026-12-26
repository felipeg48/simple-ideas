---
title: Write Markdown or AsciiDoc, present anything
description: si turns plain Markdown or AsciiDoc into fluid slide decks, articles, tutorials, books, mind maps and code shows: one self-contained HTML file each, no build server, no lock-in.
---

You write a Markdown or AsciiDoc file. si gives you back a deck that fills any
screen, a teleprompter that scrolls with you, an article with a table of
contents, a tutorial with steps you can tick, a book with an index, a mind map
you can fly into, or a code window whose lines glide from one step to the
next. One file in, one HTML file out, and it still opens from a USB stick in
ten years.

## What you can make

<!-- cards: 3 -->

### Decks · talks · hi

Talks that fill any screen, with build steps, animated canvases and a
teleprompter. [See decks](features/decks.md)

### Articles · posts · teal

One readable page with a table of contents, code, callouts and mind maps in
the text. [See articles](features/articles.md)

### Tutorials and guides · courses · ok

A folder of pages with a sidebar, numbered steps and a runbook, in Markdown or
AsciiDoc. [See guides](features/guides.md)

### Mind maps · 2D and 3D · orange

A nested list you can fold, search and fly into, as boxes, bricks or toys.
[See mind maps](features/mindmaps.md)

### Books · references · teal

Chapters, numbered figures and tables, an index and a glossary. Print a whole
volume or selected chapters, or narrate the written content as an audiobook.
[See books](features/books.md)

### Code windows and shows · code · hi

Code in a macOS, Windows or terminal window, with callouts and lines that
glide between steps. [See code](features/code.md)

### Timelines · eras · orange

Eras, dates and pictures on one 16:9 page you present, print or scroll as a
poster. [See timelines](features/timelines.md)

### Infographics · numbers · ok

Big stats, flows and charts drawn to scale, a slide or a poster that builds
itself, filmed as GIF or MP4. [See infographics](features/infographics.md)

### Delivery diagrams · kanban · teal

Kanban boards, gantt plans, burndowns and flow metrics in plain lines,
moving one step at a time. [See diagrams](features/diagrams.md)

### Flowcharts and UML · uml · orange

Flowcharts, state machines, class and sequence diagrams, one line per box
or message, built one click at a time.
[See flowcharts and UML](features/diagrams.md#states-flows-classes-work-and-stories)

### Architecture pages · design docs · hi

A design document from one file: numbered sections, cards, a flow, notes and
phases. [See architecture pages](features/architecture.md)


### Design pages · specs · teal

A design spec in Markdown or AsciiDoc: a status line and chips, dark code
beside the drawing it makes, layers, steps, trees and consoles.
[See design pages](features/design.md)
### Status boards · progress · ok

Pills, tiles and one card per area, every bar counted from your checklists.
[See status boards](features/status.md)

### Courses · lessons · orange

Readings, slides, videos, labs and quizzes in modules, with progress, SCORM
and a certificate. [See courses](features/courses.md)

### Flash cards · study · teal

Cards to study with spaced repetition, turning on a slide, printed
double-sided or filmed as a reel. [See flash cards](features/flashcards.md)

### Task lists · si task · ok

A task list in plain Markdown, kept from the command line: projects, due
dates, a timer, boards and tables. [See task lists](features/tasks.md)

### Greeting cards · holidays · orange

Christmas, Halloween, birthday and thank-you cards that move, open on a
click, print to fold and go on a slide. [See greeting cards](features/greetings.md)

### View Markdown and AsciiDoc · si view · hi

Any Markdown or AsciiDoc file read in the terminal, in colour, with pictures
and links you can follow. [See si view](features/terminal.md#read-any-file-si-view)

### Web demos · videos · teal

One script drives your web app in a browser: a narrated video, and the same
script as a test. [See web demos](features/webdemos.md)

### Video edits · recordings · hi

Callouts, blur, zooms, cuts and new narration, written as lines beside the
recording. [See video edits](features/video.md)

### Meetings · record and transcribe · teal

Record a meeting, transcribe it on your own computer, and get notes and
actions that cite the transcript. [See meetings](features/meetings.md)

### Animated charts · tables · ok

A Markdown table becomes bars, a line or a donut that grow, re-sort and
count up, step by step. [See animated charts](rules/33-animated-charts.md)

## A deck, live

<!-- embed: live/showcase.md 1-3 -->

## See it move

Slides that turn like a cube, numbers that roll like an odometer, 3D
carousels, split-flap boards, parcels that fly from the shop to the door.
Each one is a single line of Markdown, played by the page itself. Click the
deck, then →.

<!-- slides: features/showcase/animations.md -->

[Every transition and animation, playable →](motion.md)

## A mind map, live

```mindmap
# The Thursday Promise

- Checkout
  - Cart & address
  - Payment
- Warehouse
  - Picking
  - Packing
- Delivery
  - Route 7
  - Doorstep photo
```

## A code show, live

```go id=send window=mac title="send.go" step="One attempt"
func send(order Order) error {
    return client.Post(url, order)
}
```

```go id=send step="Retry"
func send(order Order) error {
    var last error
    for try := 1; try <= 5; try++ {
        if last = client.Post(url, order); last == nil {
            return nil
        }
    }
    return last
}
```

And one that explains itself as it goes:

```python id=quote window=mac title="quote.py" theme=night backdrop=dusk numbers transition=morph step="A flat price"
def quote(parcel):
    return 4.90
```
<!-- callout: 2 Every parcel costs the same. at=60,-40 -->

```python id=quote window=mac title="quote.py" theme=night backdrop=dusk numbers transition=morph step="By weight" hl=2
def quote(parcel):
    price = 4.90 + 0.80 * parcel.kg
    return round(price, 2)
```
<!-- callout: 2 Each kilo adds 80 cents. at=60,-46 -->

```python id=quote window=mac title="quote.py" theme=night backdrop=dusk numbers transition=morph step="Rush orders" hl=3-4
def quote(parcel):
    price = 4.90 + 0.80 * parcel.kg
    if parcel.rush:
        price *= 1.5
    return round(price, 2)
```
<!-- callout: 3 Same-day delivery: half again. at=140,6 -->
<!-- callout: 5 Rounded once, at the end. at=50,36 -->

## Around them

<!-- cards: 4 -->

### Studio · web and desktop

Write, preview, rehearse and present in the browser or the Mac app, with a
map editor and a code window builder. [The Studio](features/studio.md)

### Terminal · si play --terminal

The same deck in the terminal, with real pictures, animated canvases and a
teleprompter in a second pane. [Terminal](features/terminal.md)

### Draw and the board · present

Draw on any slide, or open a whiteboard, a chalk blackboard or a blueprint,
then copy it as a picture. [Draw and the board](features/draw.md)

### Presenting · from your phone

Your phone as the clicker, an iPad as the teleprompter, over HTTPS after a
one-time setup. [Present from your phone](features/remote.md)

### Website · si new --type website

A folder of Markdown becomes a whole site: a menu, pages, posts, talks and
guides inside it, ready to upload anywhere. [Website](features/website.md)

### Your audience · polls and questions

The room follows on their phones, votes in live polls and sends you
questions, in the room or on a video call. [Your audience](features/audience.md)

### Exports · PDF PNG SVG GIF MP4

Every deck, map and code show as a file you can send, print or post.

### Publish · email, LinkedIn, dev.to, Hashnode, Ghost, WordPress

A deck, a flash card or a greeting card goes by email, its text in the mail
and its PDF attached; a deck becomes a carousel post, an article a post or a
full article, always a dry run first.

### Themes and fonts · your look

Nine built-in themes in light and dark, your own CSS, fonts from Google,
Bunny, Fontshare or a file. [See the themes](themes.md)

### Sites · many pages

A folder becomes a site with a navigator, cards, embeds and search, decks and
articles side by side.

### QR codes · si qr

A code on a slide, or as PNG, SVG or PDF with your logo in the middle.
[See QR codes](features/qr.md)

### Checks · si check

Broken links, missing files, click cues that do not match, and pages over
their size budget.

## Do you have an AI agent?

Ask it for the talk. With the si skill it writes the Markdown, runs
`si check`, fixes what it finds and looks at the result. In Claude Code:
`/plugin marketplace add felipeg48/simple-ideas`, then
`/plugin install si@simple-ideas`. [Codex, Cursor and the others](agents.md)

## Where to go next

- [See it move](motion.md): every transition, animation and moving picture, each one line of Markdown, each playable.
- [The features](features/decks.md): each kind of document with its example running and the Markdown behind it.
- [The rules](rules/): every directive, front matter key and fence option, each with an example.
- [The manual](manual.md): the same, as a deck you can present.
- [Install](download.md): Docker, Homebrew, .deb, .rpm, winget, Scoop, the Mac app.
