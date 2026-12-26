---
type: demo
title: Simple Ideas, from install to your first slides
app: 01-getting-started/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; winget = win get; selfinstall = self install; simple-ideas.org = simple ideas dot org; nano = nah no; HTML = H T M L; PDF = P D F
intro: This is how `si` takes you from install to your first slides · Getting started, part 1
outro: This is how `si` takes you from install to your first slides · Next: a class with motion
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 01-getting-started/work && mkdir 01-getting-started/work
cleanup: rm -rf 01-getting-started/work
---

# Simple Ideas, from install to your first slides

Part 1 of the long series: what Simple Ideas is, how to install it, and a
first talk written, watched live, checked and built. Film it with
`SI_OPERATOR_TOKEN=film si demo run 01-getting-started.md -o <dir> --with captions,chapters,subtitles`
(the token from the environment is never printed in the drawer).

## What Simple Ideas is

What it does: a text file becomes a talk you can present, share and print.

Say: Hi, and welcome! In the next few minutes, we will go from nothing at all to your very first slides. No design tool, no dragging boxes around. Just a text file, and a few friendly commands. This is Simple Ideas.
- slide 1
- wait 1s

Say: So what is it, exactly? Simple Ideas, or si for short, is a small program that reads a text file and turns it into a presentation. You write a heading, and that heading starts a slide. You write a few lines under it, and that is what the slide says. That's really it.
- slide 2
- wait 2s

Say: The text is Markdown, the same simple format you may already know from notes apps, from GitHub, or from chat. A hash sign for a heading, a dash for a bullet, and that is most of what you need today.
- wait 1s

Say: Who is it for? Teachers who prepare a class every week. Students with a presentation due on Friday. Developers who want their talk next to their code. And teams who want every deck to look the same, without fighting a template. If you can write a list, you can make a talk.
- wait 2s

Say: And slides are just the beginning. From the same kind of text file, si makes talks with builds and transitions,
- slide 3
- wait 500ms
- next

Say: articles and guides with a sidebar and search,
- next

Say: whole books, as a PDF, an EPUB or a Word file,
- next

Say: mind maps, in two and even three dimensions,
- next

Say: flash cards to study with,
- next

Say: and code shows, where code changes step by step while you explain it.
- next
- wait 1s

Say: Here is the part I love most. Every talk you build is one single file. One web page, with the slides, the pictures and all the motion inside it. You can email it, put it on any website, or open it on a plane with no internet at all.
- slide 4
- wait 2s

Say: Why plain text, and not a big presentation app? First, it lasts. Any editor opens it, today, and in twenty years.
- slide 5
- wait 500ms
- next

Say: It works with git, so every change you make has a history, and you can always go back.
- next

Say: AI assistants are great at writing it, so they can draft a talk with you.
- next

Say: And it is free and open source. Now, let's install it.
- next
- wait 1s

## Install it

What it does: one command on macOS, Linux and Windows, or one file anywhere.

Say: Installing si takes one line. On a Mac, or on Linux with Homebrew, type brew install, and the name you see here.
- slide 6
- wait 2s

Say: On Windows, it is one line with winget, the package manager that comes with Windows. Scoop works too, if you prefer it.
- wait 1s

Say: On Debian, Ubuntu or Fedora, download the package from the releases page and install it with apt or dnf. And anywhere else, there is one single file to download. Run it once with selfinstall, and it puts itself in the right place for you.
- wait 2s

Say: And if you would rather not use a terminal at all, there is si Studio: an editor with a live preview, in a window on your Mac, or in your browser with si dash dash web. Today we will use the terminal, because it shows exactly what happens, step by step.
- wait 2s

Say: Let's make sure it worked. Open a terminal, and ask si for its version.
- slide 7
- embed-terminal "Install" · opacity 95%
- run "si --version"
- wait for output "si "
- wait 1s

Say: It answers with its version number, so we are ready. And if you ever forget a command, just ask for help.
- run "si --help | head -12"
- wait for output "si check"
- wait 2s

Say: Each line is one command, with a short sentence that says what it does. New starts a talk, play presents it, build makes the files you share. We will use a few of these today.
- wait 3s
- embed-terminal close

## Your first talk

What it does: a starter talk in one command, and what is inside the file.

Say: Now, the fun part. Let's start our first talk. We ask si for a new deck, and we call it hello.
- slide 8
- embed-terminal "Talk" · opacity 95%
- run "cd work && si new hello --type deck"
- wait for output "hello.md"
- wait 1s

Say: One command, and the file is there. si even tells us what to do next. By the way, the type can be other things too: an article, a guide, a book, a mind map, or flash cards. Each one starts with a small example you change into your own. Today we stay with a deck. Let's look inside.
- run "clear; cat hello.md | head -24"
- wait for output "Why it matters"
- wait 4s

Say: At the very top, between the two lines of dashes, is the front matter. It holds the title, the date and the theme.
- wait 2s

Say: Then comes a heading with one hash sign. That is the title slide. The line under it is its subtitle.
- wait 2s

Say: The line that starts with Notes is what you will say when you present. And three dashes on their own line start the next slide.
- wait 3s
- embed-terminal close

Say: Here is the same thing, side by side. The front matter, the headings, the three dashes between slides,
- slide 9
- wait 500ms
- next
- next
- next

Say: and your notes. Four ideas, and you already know how to write a whole talk.
- next
- wait 2s

## Watch every change live

What it does: si serve shows the talk in the browser, and every save changes the page by itself.

Say: Writing is much nicer when you can see the result while you type. So let's serve the talk. si serve starts a small web server on your own computer, and it watches the files.
- slide 10
- embed-terminal "Live" · opacity 95%
- run "cd work && si serve . --addr 127.0.0.1:7611"
- wait for output "live reload on"
- wait 1s

Say: It says live reload is on. Let's open the talk in the browser.
- embed-browser "http://127.0.0.1:7611/hello.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: There it is, our first slide, already looking good. Now let's open the file in an editor, in a second tab. Any editor works. I will use nano, because it comes with almost every computer.
- embed-terminal "Edit" · split right
- run "cd work && nano hello.md"
- wait 2s

Say: First, a better title. I find the word Hello, and change it to My first talk.
- press ctrl+w
- type "# Hello"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- type "My first talk"
- wait 1s

Say: Now I save the file. Watch the browser.
- press ctrl+o
- press Enter
- wait 2s
- expect "My first talk" visible in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 2s

Say: Did you see that? The slide changed by itself. No refresh, no export, no copy and paste. You save, and the talk follows. This is the loop you will use every day: the editor on one side, the talk on the other, and every save shows you the result.
- wait 2s

Say: Let's change the sentence under the title too. Something that says what this talk is about.
- press ctrl+w
- type "The one sentence"
- press Enter
- press ctrl+k
- type "Plain text, ready to present"
- press Enter
- press ctrl+o
- press Enter
- wait 2s
- expect "Plain text, ready to present" visible in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 2s

Say: And now, the magic trick. One word in the front matter changes the whole look of the talk. The theme is studio. Let's make it forest.
- press ctrl+w
- type "theme: studio"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- type "forest"
- press ctrl+o
- press Enter
- wait 3s

Say: Forest. Dark green, with a different feel. Try neon, or sunrise, or newsprint. Every theme works in light and in dark.
- wait 3s

Say: One more change, on a slide further in. The starter talk ends with a big number, three times. Let's make it ten times, and then walk through the talk to see it.
- press ctrl+w
- type "3×"
- press Enter
- press Delete
- type "10"
- press ctrl+o
- press Enter
- wait 2s

Say: Saved. Now let's move through the talk. The second slide has build steps, so each click shows one more point.
- hover .si-bar in embed-browser "http://127.0.0.1:7611/hello.html"
- click "Next" in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 2s
- hover .si-bar in embed-browser "http://127.0.0.1:7611/hello.html"
- click "Next" in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 1500ms
- hover .si-bar in embed-browser "http://127.0.0.1:7611/hello.html"
- click "Next" in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 1500ms
- hover .si-bar in embed-browser "http://127.0.0.1:7611/hello.html"
- click "Next" in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 1500ms

Say: The problem, what it costs, and what changes. And the last slide, with our new number.
- hover .si-bar in embed-browser "http://127.0.0.1:7611/hello.html"
- click "Next" in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 2s
- expect "10×" visible in embed-browser "http://127.0.0.1:7611/hello.html"
- wait 2s

Say: Ten times, huge, in the accent colour. That slide uses the big number layout, and we will see more layouts in a moment. Let's close the editor.
- press ctrl+x
- wait 1s
- embed-browser "http://127.0.0.1:7611/hello.html" close
- embed-terminal close

## Layouts, builds and themes

What it does: a layout for every kind of slide, one point per click, and more than thirty themes.

Say: Slides are not all the same, so si has layouts. One line above a slide picks one. Two columns, to put two ideas side by side.
- slide 11
- wait 2s

Say: A big number, for the one figure you want the room to remember, like the ten times we just saw. A quote, for words worth reading slowly, with the name of the person who said them. And center, for one sentence in the middle of the screen, when you want silence and attention.
- wait 3s

Say: There are more: a split layout for text next to code, an image layout where a picture fills the slide, and cards, like the ones on this very slide. You never draw a box. You say what the slide is, and si lays it out, on a laptop, a phone or a big screen.
- wait 3s

Say: Builds are just as simple. Write steps above a list,
- slide 12
- wait 500ms
- next

Say: and every click shows the next point,
- next

Say: so the room listens to you, instead of reading ahead.
- next
- wait 2s

Say: And here are a few of the themes. The same slide, in studio, forest, neon, sunrise, newsprint, twilight, bistro and playbill. There are more than thirty, and you can make your own from a few colours, or even from your logo.
- slide 13
- wait 4s

## Notes and the teleprompter

What it does: Notes is what you say, Points are your own reminders.

Say: Every slide can carry two kinds of notes. Notes is what you say to the room, word for word. When you present with si play, the teleprompter shows it in large letters, and scrolls it for you, at the speed you choose.
- slide 14
- wait 3s

Say: Points are only for you. The main ideas, the pace, a reminder of the question someone always asks. Nobody in the room ever sees them.
- wait 3s

Say: And because the notes are your real words, si can even read them aloud, and turn the talk into a narrated video. This video was made exactly that way: slides, notes, and one command.
- wait 3s

## Check, then build

What it does: si check finds mistakes, si build writes one page you can share.

Say: Before you share a talk, ask si to check it. It looks for typos in directives, missing pictures and broken links, and it tells you the file and the line.
- slide 15
- embed-terminal "Build" · opacity 95%
- run "cd work && si check hello.md"
- wait for output "OK"
- wait 2s

Say: All good. Now we build it. Build writes the talk as one HTML file, into a folder called out.
- run "si build hello.md -o out"
- wait for output "out"
- wait 2s

Say: Let's open what it built, with a quick server on another port.
- run "si serve out --addr 127.0.0.1:7612"
- wait for output "serving"
- embed-browser "http://127.0.0.1:7612/hello.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: That is the finished talk, in a single file. It fills any screen, from a phone to a big projector, and it works without internet.
- wait 3s
- embed-browser "http://127.0.0.1:7612/hello.html" close
- embed-terminal close

Say: And the same build can make more. Add pdf for a PDF of every slide, handout for a page the audience takes home, and mp4 to film the whole talk as a video, with a voice, just like this one.
- slide 16
- wait 4s

## The whole loop

What it does: install, start, write and watch, check and build.

Say: So let's put it all together. One: install si with one line.
- slide 17
- wait 500ms
- next

Say: Two: start a talk with si new.
- next

Say: Three: write, and watch every change live with si serve.
- next

Say: And four: check it, and build it, and share it with anyone.
- next
- wait 2s

Say: Whenever you want to learn more, si help lists every topic, and the website has a page for every rule, each with an example you can copy. Start small: one heading, three bullets, and your notes. You will be surprised how far that takes you.
- wait 3s

Say: Easy, right? In the next video, we will build a real class with motion: how to install Python and run your first programs, with the results right on the slides. It is free and open source, at simple-ideas.org. This is how si takes you from install to your first slides.
- slide 18
- wait 3s
