---
type: demo
title: Architecture and design pages
app: 05-architecture/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org; nano = nah no; PDF = P D F; HTML = H T M L; CLI = C L I
intro: This is how `si` writes down how a system works · Getting started, part 5
outro: This is how `si` writes down how a system works · Free and open source
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 05-architecture/work && mkdir 05-architecture/work
cleanup: rm -rf 05-architecture/work
---

# Architecture and design pages

Part 5 of the long series: an architecture page started with `si new`,
served live while its title, theme and sections change, then a design page
for one change, a diagram that arrives message by message on a slide, and the
PDFs. Film it with
`SI_OPERATOR_TOKEN=film si demo run 05-architecture.md -o <dir> --with captions,chapters,subtitles`.
The prepared sections are in `05-architecture/start/`.

## Two kinds of page

What it does: an architecture page for the whole system, a design page for one change.

Say: Hello again! So far in this series we made slides, a class, mind maps and a book. Today is for the people who build things: we write down how a system works. And, as always, we write it in plain text.
- slide 1
- wait 1s

Say: Every team has this problem. Somebody new joins, and asks: how does it all fit together? And the answer lives in a few heads, an old wiki page, and a diagram that nobody can edit anymore, because the file is lost.
- wait 2s

Say: si has two kinds of page for this. An architecture page describes the whole system: its shape, how a request flows through it, the data it keeps, what could go wrong, and the plan in phases.
- slide 2
- wait 3s

Say: And a design page describes one change, before you build it: what it does, what it adds, how it decides, and what the team still has to decide. You write it, the team reads it, and you talk about it before a single line of code exists.
- wait 3s

Say: Why both? Because they age differently. The architecture page is a map you keep for years, and it changes a little with every big decision. A design page is written for one change, read closely for a week, and then kept as the record of why the team chose what it chose.
- wait 3s

Say: Here is the trick. You write very little, and si gives each kind of line its own look. A short tag in back quotes, a word in bold and a dash become a card for a rule of the system.
- slide 3
- wait 500ms
- next

Say: A line of boxes and arrows becomes a diagram, drawn for you, with a dot running along it.
- next

Say: A numbered list becomes the phases of the plan, one card each, with the current phase marked.
- next

Say: And every section is numbered, on the page and in the PDF, so in a meeting you can say: look at section four.
- next
- wait 2s

## Start an architecture page

What it does: si new writes an architecture page to start from.

Say: Let's make one. We will describe a small online shop: how an order goes from the cart to the warehouse. We ask si for a new page, of the type architecture, and we call it orders.
- slide 4
- embed-terminal "Arch" · opacity 95%
- run "cd work && si new orders --type architecture"
- wait for output "orders.md"
- wait 1s

Say: One command, one file. Let's look inside.
- run "clear; cat orders.md"
- wait for output "Regions take writes"
- wait 3s

Say: At the top, the front matter: the type, the title, and a subtitle that says what the system is in one line. Then three sections, each one a heading with two hash signs.
- wait 3s

Say: The shape of it has three rules of the system. Each one starts with a tag, invariant or boundary, then the rule in bold, and a short reason. And a line that starts with a greater than sign is an honest note: what is not true yet.
- wait 4s

Say: How a request flows is a code block marked flow. Letters in square brackets are the boxes, and two dashes and an arrow join them. The last line says: send a dot from the browser to the warehouse, every two seconds. And the phases are a plain numbered list. The word now, in brackets, marks where we are today.
- wait 4s

Say: That is the whole file: about twenty lines. A new person on the team can read it in a minute, and change it in another one. There is no special tool to learn, and nothing to install for the people who only read it.
- wait 3s
- embed-terminal close

## Watch it take shape

What it does: si serve shows the page, and every save redraws it.

Say: Let's see it in the browser. si serve starts a small server, on your own computer, and watches the files for changes.
- slide 5
- embed-terminal "Live" · opacity 95%
- run "cd work && si serve . --addr 127.0.0.1:7651"
- wait for output "live reload on"
- embed-browser "http://127.0.0.1:7651/orders.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: There it is: the title, the numbered sections, the cards, and the flow. Now let's make it ours. In a second tab I open the file in nano, and give the page a real title.
- embed-terminal "Edit" · split right
- run "cd work && nano orders.md"
- wait 2s
- press ctrl+w
- type "title: Orders"
- press Enter
- press ctrl+k
- type "title: Parcel Orders"
- press Enter
- wait 1s

Say: A better subtitle too: how a parcel gets from the cart to the door.
- press ctrl+k
- type "subtitle: How a parcel gets from the cart to the door"
- press Enter
- wait 1s

Say: And a lean theme. Ledger is clean and quiet, with one sans serif font and thin lines, which is just right for technical pages.
- type "theme: ledger"
- press Enter
- press ctrl+o
- press Enter
- wait 3s

Say: Saved, and the page has its new name already. No refresh, no export, nothing to click.
- press ctrl+x
- wait 1s

Say: Because the theme is one line, a team can choose one look for all its pages, and keep every document in the company looking the same, without a template to copy around.
- wait 2s

Say: A real system has more to say. I wrote two more sections before: the data we keep, and the risks. Let's add them to the end of the file.
- run "cat ../start/data.md ../start/risks.md >> orders.md"
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7651/orders.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Now we can read it properly. Parcel Orders, how a parcel gets from the cart to the door. Section one, the shape of it: one writer, events instead of calls, and one public edge. And the honest note: the stream runs on a single broker today.
- wait 4s

Say: Section two is the flow, from the browser, through the gateway and the orders service, to the warehouse. The dot runs along the line, so even someone who has never seen the system can follow one checkout.
- scroll to "How a request flows" in embed-browser "http://127.0.0.1:7651/orders.html"
- wait 5s

Say: Section three, the phases. Phase one is marked now. Phase two adds a replica and a second region. Phase three lets each region take its own writes. Anyone can see where we are, and where we are going.
- scroll to "Phases" in embed-browser "http://127.0.0.1:7651/orders.html"
- wait 4s

Say: And here are the two new sections, numbered four and five without me asking. The data is a short glossary: order, parcel, customer, and a table of what each region handles in a day.
- scroll to "The data" in embed-browser "http://127.0.0.1:7651/orders.html"
- wait 4s

Say: And the risks, written the same way as the rules: a tag, a name and one sentence. One broker. Peak days, when Black Friday brings ten times a normal day. And the answer to both: every event can be replayed from the stream.
- scroll to "Risks" in embed-browser "http://127.0.0.1:7651/orders.html"
- wait 5s

Say: Notice that nobody drew anything. No boxes to move, no arrows to reconnect when the system changes. Change a line of text, and the page follows. That is what keeps documents like this one true, month after month.
- wait 3s
- embed-browser "http://127.0.0.1:7651/orders.html" close
- embed-terminal close

## A design for one change

What it does: a design page for one change, and a diagram that arrives message by message.

Say: Now the second kind of page. Say the team wants a new command: export, that sends a finished deck to the team's storage and prints the link. Before anyone builds it, we write a design.
- slide 6
- wait 2s

Say: A design often starts with a conversation between the parts of the system, and a sequence diagram shows it best. On a slide, each message arrives with a click. The developer runs si export.
- next

Say: The command line tool asks for a build of the page.
- next

Say: The build hands back the HTML file.
- next

Say: The tool uploads it to the storage.
- next

Say: And the storage gives the developer a link to share. Five lines of text, and the whole story is told, one step at a time, at the speed of the room.
- next
- wait 3s

Say: The same diagram fences work on a page, too, with flowcharts, class diagrams, states, and even a Gantt chart or a Kanban board. Now, the design page itself.
- wait 2s

## Start a design

What it does: si new writes a design page, served live while it changes.

Say: We ask si for a new page again, this time of the type design, and we call it export.
- slide 7
- embed-terminal "Design" · opacity 95%
- run "cd work && si new export --type design"
- wait for output "export.md"
- wait 1s
- embed-browser "http://127.0.0.1:7651/export.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: The server from before is still running, so the new page is there right away. At the top, a status line, design waiting for review, a description, and two tags. Let's give it a lean theme of its own: Swiss, with its big, calm numbers.
- run "nano export.md"
- wait 2s
- press ctrl+w
- type "tags:"
- press Enter
- press End
- press Enter
- type "theme: swiss"
- press ctrl+o
- press Enter
- wait 3s
- press ctrl+x
- wait 1s

Say: And one more section that I prepared: the files this change adds to the code.
- run "cat ../start/tree.md >> export.md"
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7651/export.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Here is the design. What it does, in one sentence, with the command and what it prints, in a console block.
- wait 4s

Say: What is uploaded is a code block marked layers. Every line is one layer: a name, a size, and what it is. si stacks them like the layers of a cake.
- scroll to "What is uploaded" in embed-browser "http://127.0.0.1:7651/export.html"
- wait 4s

Say: How it decides is a block marked steps: each line is one step, with the setting it reads, and a short note. Numbered, in order, easy to argue about in a review.
- scroll to "How it decides" in embed-browser "http://127.0.0.1:7651/export.html"
- wait 4s

Say: A flow, written as lines: the text on the left, and the flowchart si draws from it on the right. And an important note, the question the team still has to answer: does the link expire?
- scroll to "A flow, written as lines" in embed-browser "http://127.0.0.1:7651/export.html"
- wait 5s

Say: And at the end, our new section: the files it adds, as a tree. A plus sign marks a new file, shown in green, and a tilde marks one that will change. A reviewer sees the size of the change before reading any code.
- scroll to "The files it adds" in embed-browser "http://127.0.0.1:7651/export.html"
- wait 5s

Say: Because it is all text, the design can live right next to the code, in the same repository. The review happens in the same pull request, and when the plan changes, the design changes in the same commit. It never drifts away from the truth.
- wait 3s

Say: And when a review is done, change the status line from waiting for review to accepted, and the top of the page says so, for everyone who opens it later.
- wait 3s
- embed-browser "http://127.0.0.1:7651/export.html" close
- embed-terminal close

## Print it, share it

What it does: si build writes one HTML file per page, and a PDF of each.

Say: When the pages are ready, we build them. One command builds every page in the folder, and the PDF flag adds a printed copy of each one.
- slide 8
- embed-terminal "Share" · opacity 95%
- run "cd work && si build . -o out --pdf"
- wait for output "Done" · within 90s
- wait 2s
- run "clear; ls out out/pdfs"
- wait for output "orders.pdf"
- wait 3s

Say: And before you share, si check reads every page and tells you about anything it does not understand, on your own computer, before anyone else sees it.
- wait 2s

Say: Here they are. Each page is a single HTML file, with everything inside, so you can send it, put it on any web server, or open it from a disk with no internet. There is an index page that lists them, and a PDF of each, ready for a meeting or a printer.
- wait 4s

Say: And if your team prefers to read in a word processor, si can write the same page as a Word file, or as Markdown again, for a wiki.
- wait 3s

Say: And if you work with an AI assistant, these pages are a gift. The assistant can read the whole architecture in one go, write a first design for a new change in the same format, and run si check to make sure the page is right before anyone reads it.
- wait 3s
- embed-terminal close

Say: Easy, right? A few lines of plain text, and you have a page that explains how your system works, a design for the next change, diagrams that draw themselves, and PDFs for everyone. It is free and open source, at simple-ideas.org. This is how si writes down how a system works.
- slide 9
- wait 3s
