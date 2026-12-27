---
type: demo
title: A book from a folder of text files
app: 04-book/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org; nano = nah no; PDF = P D F; EPUB = ee pub; docx = doc x; HTML = H T M L; _nav.md = nav dot M D
intro: This is how `si` turns a folder of text files into a book · Getting started, part 4
outro: This is how `si` turns a folder of text files into a book · Free and open source
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 04-book/work && mkdir 04-book/work
cleanup: rm -rf 04-book/work
---

# A book from a folder of text files

Part 4 of the long series: a book started with `si new`, served live while
its title, theme and chapters change, its numbers, cross-references and
index, then built to PDF, EPUB and Word. Film it with
`SI_OPERATOR_TOKEN=film si demo run 04-book.md -o <dir> --with captions,chapters,subtitles`.
The prepared chapters are in `04-book/start/`.

## What a book is

What it does: a folder of chapters becomes a book with a cover, contents and an index.

Say: Hello again! In the last videos we made slides, a class and mind maps. Today we write a book. Not a slide deck, a real book, with a cover, chapters, page numbers and an index. And yes, it still starts with plain text files.
- slide 1
- wait 1s

Say: Here is the idea. A book is a folder. Each chapter is one text file. And one small file, called nav dot M D, says the title of the book, its parts, and the order of the chapters. That's the whole structure.
- slide 2
- wait 3s

Say: Who is this for? Teachers writing a course handbook. Teams writing the manual for their product. A grandmother writing down the family recipes. Anyone with more to say than fits on a slide. You write the words. si does the boring parts: the chapter numbers, the section numbers, the contents, the index, and the links between them. You never renumber anything by hand again.
- wait 3s

Say: Why not a word processor? You can, of course. But a big document in one file gets slow, it breaks when two people edit it, and the numbers drift the moment you move a chapter. With text files, each chapter is small, the history is in git, and the numbers are never wrong, because nobody types them.
- wait 3s

Say: Here is what you get. A cover, with the title, the subtitle and the edition.
- slide 3
- wait 500ms
- next

Say: A contents page, with every part and chapter, numbered.
- next

Say: An index, with every word you marked, from A to Z.
- next

Say: And the whole book in one file, to read on any screen, or to print as a PDF. Let's make one.
- next
- wait 2s

## Start a book

What it does: si new writes a small book to start from.

Say: We ask si for a new book, and we call it garden. It will be a little handbook for a small vegetable garden.
- slide 4
- embed-terminal "Book" · opacity 95%
- run "cd work && si new garden --type book"
- wait for output "garden"
- wait 1s

Say: Let's see which files it made.
- run "clear; find garden -type f"
- wait for output "basics.md"
- wait 3s

Say: Three files: the nav file, a preface, and a first chapter called the basics, in a chapters folder. You can name and arrange the files any way you like. Only the nav file decides the order. Let's look at it.
- run "clear; cat garden/_nav.md"
- wait for output "The basics"
- wait 3s

Say: At the top, the front matter says this is a book, with its title, subtitle, edition, year and theme. Under it, a simple list: the preface first, then Part one, with the basics as its first chapter. The list is the table of contents. Move a line up, and the chapter moves up in the book, with all its numbers.
- wait 4s

Say: And here is the first chapter, so you can see how little a chapter needs.
- run "clear; cat garden/chapters/basics.md"
- wait for output "numbered for you"
- wait 3s

Say: A title, one paragraph, and a section. The word this, in two round brackets, is already marked for the index. We will come back to that. Everything else is ordinary text.
- wait 4s
- embed-terminal close

## Watch it take shape

What it does: si serve shows the book live, and every save changes it.

Say: Let's serve the book. si serve numbers the whole book again on every change, so what you see is always up to date.
- slide 5
- embed-terminal "Live" · opacity 95%
- run "cd work && si serve garden --addr 127.0.0.1:7641"
- wait for output "live reload on"
- embed-browser "http://127.0.0.1:7641/index.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: Here is the cover. The title is just Garden, and the theme is paper. Let's give the book a better title, and a lean book theme called folio, which looks like a printed page.
- embed-terminal "Edit" · split right
- run "cd work && nano garden/_nav.md"
- wait 2s
- press ctrl+w
- type "title: Garden"
- press Enter
- press ctrl+k
- type "title: The Little Garden Handbook"
- press Enter
- press ctrl+o
- press Enter
- wait 2s

Say: The title is now The Little Garden Handbook. Now the theme: paper becomes folio.
- press ctrl+w
- type "theme: paper"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- type "folio"
- press ctrl+o
- press Enter
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7641/index.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: That is a book cover! A big serif title, the edition, and buttons for the contents, the first chapter, and the whole book on one page. And we only changed two lines. At the top, a bar takes you to the cover, the contents and the index from any page, and the search box finds any word in the book as you type.
- wait 4s

Say: The round button beside the search switches between light and dark, and the book remembers which one your reader likes. On a phone, the same pages fit the small screen, and the text stays easy to read.
- wait 3s
- embed-terminal "Edit"
- press ctrl+x
- wait 1s
- embed-browser "http://127.0.0.1:7641/index.html" close
- embed-terminal close

## Add chapters

What it does: chapters written in Markdown, listed in the nav file, numbered by si.

Say: Now the chapters. I wrote two before the video: one about soil, one about water, and a short glossary. Let's copy them in, with a picture for the first one.
- slide 5
- embed-browser "http://127.0.0.1:7641/index.html" · at 380,10 · size 840x410 · zoom 50%
- embed-terminal "Chapters" · opacity 95%
- run "cd work && cp -R ../start/chapters ../start/images ../start/a-glossary.md garden/"
- wait 2s
- run "clear; cat garden/chapters/soil.md"
- wait for output "What each bed needs"
- wait 3s

Say: If you already write in AsciiDoc, chapters in AsciiDoc work just as well, and you can mix both in one book. A chapter is a normal Markdown file. The title with one hash sign, sections with two. A picture with a title in quotes becomes a figure with a caption. A line that starts with Table, right under a table, is its caption. And the empty link points to the table: si fills in its number.
- wait 5s

Say: The water chapter is even shorter. Look at its second section: the link points to the three beds section of the soil chapter. In the book, si writes the section number in its place, and the link takes you there.
- run "clear; cat garden/chapters/water.md"
- wait for output "small garden"
- wait 5s

Say: Now we add the new chapters to the nav file. Soil goes into Part one. Then a Part two, with water. And the glossary, as an appendix.
- run "clear; nano garden/_nav.md"
- wait 2s
- press ctrl+w
- type "chapters/basics.md"
- press Enter
- press End
- press Enter
- type "  - [Soil](chapters/soil.md)"
- press Enter
- type "- Part II"
- press Enter
- type "  - [Water](chapters/water.md)"
- press Enter
- type "- Appendices"
- press Enter
- type "  - [Glossary](a-glossary.md)"
- press ctrl+o
- press Enter
- wait 2s
- press ctrl+x
- wait 1s

Say: Saved. Let's open the contents page.
- embed-browser "http://127.0.0.1:7641/index.html" close
- embed-terminal min
- embed-browser "http://127.0.0.1:7641/contents.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Look at that. We added five lines to one file, and the whole book changed shape. Part one, with chapter one, the basics, and chapter two, soil. Part two with chapter three, water. And the glossary as appendix A, with a letter instead of a number. Every chapter lists its sections, two point one, two point two, and how many minutes it takes to read.
- wait 5s
- embed-browser "http://127.0.0.1:7641/contents.html" close

Say: Let's open the soil chapter.
- embed-browser "http://127.0.0.1:7641/chapters/soil.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: While we wait for it, a word on pictures. The picture here is an SVG file, so it stays sharp at any size, on a big screen and in the printed PDF. Photos work too, and so do diagrams written as text, right inside the chapter.
- wait 2s

Say: Chapter two, soil. A breadcrumb at the top says where we are: the book, Part one, Soil. The sections are numbered, the first letter of the section is a big drop cap, like in a printed book, and the picture became Figure two point one, with its caption under it.
- wait 3s
- scroll to "What each bed needs" in embed-browser "http://127.0.0.1:7641/chapters/soil.html"
- wait 3s

Say: Further down, the table is Table two point one. And the sentence above it says, see Table two point one. I never typed that number. If I add a table before it tomorrow, every number and every link changes by itself.
- wait 4s

Say: At the bottom of every chapter, a pager takes you to the previous and the next chapter, so a reader can go through the whole book without ever going back to the contents.
- wait 3s
- embed-browser "http://127.0.0.1:7641/chapters/soil.html" close

## Numbers and the index

What it does: chapters, sections, figures, tables and cross-references numbered for you, and an index from marked words.

Say: So here is everything si numbers for you. Chapters, one, two, three, and letters for appendices. Sections, like two point one. Figures and tables, with their captions. And cross-references: an empty link to a table, a section or a chapter, and si writes its label.
- slide 6
- wait 4s

Say: This matters most on the day you reorganise. Move a chapter from Part two to Part one, and every chapter number, every section number, every figure, every table and every link that points to them is right again on the next save. That is hours of careful, boring work, gone for good.
- wait 3s

Say: And the index. Put two round brackets around a word, like soil or compost. The word stays in the text, lightly marked, and it goes to the index, with the section where it appears.
- slide 7
- wait 3s

Say: Here is the index page of our book.
- embed-browser "http://127.0.0.1:7641/book-index.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Compost in two point two, rain barrel in three point two, and soil in chapter two. There is even this, from the starter chapter, a little reminder of how it works. Every entry is a link to the exact spot. You can mark sub entries too, with a comma, like promise, then computed at checkout, and index a word without showing it, with three brackets.
- wait 4s

Say: The letters at the top jump to their part of the index. On a long book with hundreds of terms, that is how a reader finds what they need in two clicks.
- wait 3s
- embed-browser "http://127.0.0.1:7641/book-index.html" close

## Print it, publish it

What it does: one build writes the web book, a PDF, an EPUB and a Word file.

Say: The book is ready to share. One build writes the book as web pages, the whole book on one page, and, with a few words more, a PDF, an EPUB for e-readers, and a Word file for a publisher.
- slide 8
- embed-terminal "Publish" · opacity 95%
- run "cd work && si build garden -o out --pdf --epub --docx"
- wait for output "Done" · within 120s
- wait 2s
- run "clear; ls out"
- wait for output "book.pdf"
- wait 3s

Say: There they are: book dot PDF, printed on A4, or US Letter with one line in si.conf. Each part gets a page of its own, each chapter starts on a new page, the chapter title runs along the top of every page, and the contents shows the page number of every section. Book dot EPUB, for an e-reader or a phone. And book dot docx, which opens in Word with real headings and styles. Let's open the one-page book.
- run "si serve out --addr 127.0.0.1:7642"
- wait for output "serving"
- embed-terminal min
- embed-browser "http://127.0.0.1:7642/book.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 4s

Say: The cover, the contents, every chapter and the index, in one single file. Links between chapters jump inside the page, and the search still works. Send it to anyone, and it opens in any browser, with no internet.
- wait 4s

Say: Let's scroll down to the water chapter. The link to the three beds now reads Section two point one. Click it, and you land on that exact section, inside the same file.
- scroll to "Catching the rain" in embed-browser "http://127.0.0.1:7642/book.html"
- wait 5s
- embed-browser "http://127.0.0.1:7642/book.html" close
- embed-terminal close

Say: A tip for the EPUB: it carries the cover, the contents and the index too, and the links between chapters work on the e-reader, just like on the web.
- wait 3s

Say: And one more thing. Add audio, and si reads the book aloud into an audiobook, with a chapter marker for every chapter. Your book, in a podcast app, from the same text files. It reads the titles, the paragraphs, the lists and the captions, and skips the code and the tables, so it sounds like a person reading, not a machine.
- slide 9
- wait 4s

Say: One last tip. You can print only some chapters, a range of them, or one PDF per chapter, which is handy when you send the next chapter to a reviewer. Easy, right? A folder of text files, one nav file, and you get a cover, numbered chapters, an index, a PDF, an EPUB and a Word file. It is free and open source, at simple-ideas.org. This is how si turns a folder of text files into a book.
- slide 10
- wait 3s
