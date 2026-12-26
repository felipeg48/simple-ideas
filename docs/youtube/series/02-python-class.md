---
type: demo
title: A class with motion, built live
app: 02-python-class/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; winget = win get; simple-ideas.org = simple ideas dot org; nano = nah no; HTML = H T M L; py = pie; python3 = python three
intro: This is how `si` builds a class with motion, live · Getting started, part 2
outro: This is how `si` builds a class with motion, live · Free and open source
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 02-python-class/work && cp -R 02-python-class/start 02-python-class/work
cleanup: rm -rf 02-python-class/work
---

# A class with motion, built live

Part 2 of the long series: a short Python class written while `si serve`
shows every change, its programs run for real in the drawer, then checked
and built. Film it with
`SI_OPERATOR_TOKEN=film si demo run 02-python-class.md -o <dir> --with captions,chapters,subtitles`.
The class starts from `02-python-class/start/` (its first slide, its parts,
the two programs), copied to `work/` for each run.

## What we will build

What it does: a real class, with motion, built live from a text file.

Say: Welcome back! In the first video, we installed Simple Ideas and made our very first slides. Today, we go one step further. We will build a real class, with motion, and we will watch it grow while we write it.
- slide 1
- wait 1s

Say: The class is called Python, your first steps. It is the kind of short lesson you could give at school, at a meetup, or to a friend who wants to learn to code. And why motion? Because a slide that moves at the right moment tells the room where to look. One idea arrives, people read it, and then the next one comes. That is how you keep a class with you.
- slide 2
- wait 500ms
- next

Say: It will move. Slides that turn like a cube, cards that pop in one by one, and code that changes in front of the students.
- next

Say: The programs will run for real, right here, and the results will be on the slides.
- next

Say: And we will keep si serve running the whole time, so every change shows up by itself. At the end, si build turns the class into one file to share.
- next
- wait 2s

Say: Here is the plan. First, check that Python is installed.
- slide 3
- wait 500ms
- next

Say: Then start the class, and serve it live.
- next

Say: Add the slides, one at a time.
- next

Say: Run the code, and show the results.
- next

Say: And finally, check it, and build it. Let's go.
- next
- wait 1s

## Is Python installed?

What it does: one command tells you whether Python is ready.

Say: Python may already be on your computer. Let's ask. Open a terminal and type python3, dash dash version.
- slide 4
- embed-terminal "Python" · opacity 95%
- run "python3 --version"
- wait for output "Python 3"
- wait 2s

Say: A version number means Python is ready. If you see an error instead, don't worry. We will put the install commands right in the class, for Mac, Windows and Linux. One small tip for Windows: there, the command is often just python, or py, instead of python3. Same program, a different name.
- wait 2s

Say: Let's also try Python itself, for a second. Type python3 alone, and you get a prompt where Python answers you right away.
- run "python3"
- wait for output ">>>"
- type "2 + 3"
- press Enter
- wait for output "5"
- wait 1s

Say: Two plus three is five. Python is a very good calculator. And print shows any text you give it.
- type "print('Hi from Python!')"
- press Enter
- wait for output "Hi from Python!"
- wait 2s

Say: To leave, type exit, with two round brackets.
- type "exit()"
- press Enter
- wait 1s
- embed-terminal close

## Start the class, and serve it

What it does: a class file with one slide, served with live reload.

Say: Now the class. I already started it: a folder with one file, class dot md, and two small Python programs that we will run later. Let's look at the class file.
- slide 5
- embed-terminal "Class" · opacity 95%
- run "cd work && ls"
- wait for output "class.md"
- run "clear; cat class.md"
- wait for output "Notes:"
- wait 3s

Say: It has the front matter at the top, with the title and a theme of its own, and one slide: the title, a badge, a subtitle, and the notes for the teacher.
- wait 2s

Say: The theme is a small file too. Let's peek at it.
- run "clear; cat class.css"
- wait for output "extends sunrise"
- wait 2s

Say: The first line says it starts from sunrise, one of the built-in themes, and the two rules after it make the code windows bigger, so the back row can read them. That's all. You change a theme, you never fight it. Now, let's serve the class.
- wait 3s
- run "clear; si serve . --addr 127.0.0.1:7621"
- wait for output "live reload on"
- wait 1s

Say: Live reload is on. Let's open the class in the browser.
- embed-browser "http://127.0.0.1:7621/class.html" · at 380,10 · size 840x410 · zoom 45%
- wait 3s

Say: That is our title slide, in a warm, light theme called sunrise, with bigger code windows for the classroom.
- wait 2s

Say: Let's make one small change before we start, to see live reload at work. The badge says twenty minutes. With the exercises, it is more like thirty. I open the file in nano, in a second tab.
- embed-terminal "Fix" · split right
- run "cd work && nano class.md"
- wait 2s
- press ctrl+w
- type "20 minutes"
- press Enter
- press Delete
- press Delete
- type "30"
- press ctrl+o
- press Enter
- wait 3s
- expect "30 minutes" visible in embed-browser "http://127.0.0.1:7621/class.html"

Say: Saved, and the badge already says thirty minutes. You never press refresh. Let's close nano.
- press ctrl+x
- wait 2s

## Add slides, and run the code

What it does: each part added to the file is a new slide with its own motion, and the programs run for real in the terminal.

Say: Now we add the slides. I prepared each one in a small file in the parts folder, so you can see exactly what goes in. Here is the first: what is Python?
- slide 5
- embed-browser "http://127.0.0.1:7621/class.html" · at 380,10 · size 840x410 · zoom 45%
- embed-terminal "Edit"
- run "cd work && cat parts/02-what.md"
- wait for output "Notes:"
- wait 3s

Say: Three dashes start the slide. The transition line says it will turn like a cube. And the cards line turns the three small headings into cards that pop in, one per click.
- wait 3s

Say: Let's add it to the end of the class.
- run "clear; cat parts/02-what.md >> class.md"
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7621/class.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 2s

Say: There it is, the cube! And now, click by click, the cards pop in. Easy to read,
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 1s

Say: runs everywhere,
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 1s

Say: and does a lot.
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 2s

Say: Next, how to install it. The same idea: three cards, but these rise up from below, and the slide flips in like a card.
- embed-browser "http://127.0.0.1:7621/class.html" · at 380,10 · size 840x410 · zoom 45%
- embed-terminal "Edit"
- run "clear; cat parts/03-install.md >> class.md"
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7621/class.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 2s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 2s

Say: Homebrew on a Mac, winget on Windows, and apt on Linux. One line each, and your students can copy them right off the slide. There are many more transitions to choose from: zoom, iris, shatter, blinds, glitch, even a portal. One word on the line above the slide, and that is how it arrives.
- wait 2s

Say: Now a slide with a terminal window on it, to show what checking the version looks like. This one opens like an iris.
- embed-browser "http://127.0.0.1:7621/class.html" · at 380,10 · size 840x410 · zoom 45%
- embed-terminal "Edit"
- run "clear; cat parts/04-check.md"
- wait for output "Notes:"
- wait 3s

Say: The code block says window equals terminal, so si draws it as a terminal, with a title bar. Let's add it.
- run "clear; cat parts/04-check.md >> class.md"
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7621/class.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: Now the best part: our first program. Let's look at it first, in the editor's tab.
- embed-browser "http://127.0.0.1:7621/class.html" · at 380,10 · size 840x410 · zoom 45%
- embed-terminal "Edit"
- run "clear; cat hello.py"
- wait for output "print"
- wait 2s

Say: Two lines. Input asks a question and waits for an answer. Print says hello with the name. Let's run it!
- run "python3 hello.py"
- wait for output "What is your name?"
- wait 1s

Say: It asks for my name. I'll type Ana.
- type "Ana"
- press Enter
- wait for output "Hello, Ana"
- wait 2s

Say: Hello, Ana! That is a real program, on a real computer, and the answer came back right away. This is the moment students love, so let's put it in the class, and let them see the program grow, step by step.
- run "clear; cat parts/05-hello.md"
- wait for output "Notes:"
- wait 3s

Say: The trick is two code blocks with the same id. si shows the first, and on the next click it changes into the second, and only the lines that change move. The callout lines add a small note to a line of code.
- wait 3s
- run "clear; cat parts/05-hello.md parts/05b-run-hello.md >> class.md"
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7621/class.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: First, one line: print shows text on the screen. Click,
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: and the code changes in front of us. Now it asks for a name. And on the next slide, the result, exactly what we saw in the terminal.
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: One more program: a loop. Let's run it first.
- embed-browser "http://127.0.0.1:7621/class.html" · at 380,10 · size 840x410 · zoom 45%
- embed-terminal "Edit"
- run "clear; cat loop.py"
- wait for output "Lift off"
- run "python3 loop.py"
- wait for output "Lift off!"
- wait 2s

Say: Three, two, one, lift off! It counts down, and then it says lift off, once. Let's add it to the class, with the same trick.
- run "clear; cat parts/06-loop.md parts/06b-run-loop.md >> class.md"
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7621/class.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: The first version cheers three times. Click,
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: and it becomes the countdown. Look at how the first line changes in place, while the last line slides in, and the yellow note points at it: after the loop, once. And the result.
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: Code on a slide is often a wall of text. Here, every step shows only what is new, so the class follows the idea, not the punctuation.
- wait 2s

Say: Last, a recap, and a big number to finish on.
- embed-browser "http://127.0.0.1:7621/class.html" · at 380,10 · size 840x410 · zoom 45%
- embed-terminal "Edit"
- run "clear; cat parts/07-recap.md >> class.md"
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7621/class.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 2s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 1s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 2s
- hover .si-deck in embed-browser "http://127.0.0.1:7621/class.html"
- hover .si-bar in embed-browser "http://127.0.0.1:7621/class.html"
- click "Next" in embed-browser "http://127.0.0.1:7621/class.html"
- wait 3s

Say: Three programs, in your very first class. And every slide showed up on its own, the moment we saved. That is what si serve does while you write.
- wait 2s
- embed-browser "http://127.0.0.1:7621/class.html" close
- embed-terminal close

## serve or play?

What it does: si serve for readers and writing, si play for presenting.

Say: You may wonder: when do I use serve, and when do I use play? si serve is for readers, and for you while you write. Any browser, live reload, and one address you can share on your network.
- slide 6
- wait 3s

Say: si play is for the moment you present. It adds the teleprompter with your notes, timers to keep your pace, the terminal drawer you have been watching in this video, and even your phone as a clicker.
- wait 4s

Say: It does more in the room, too. You can draw on a slide to circle a line of code, see every slide at once in the overview, and ask the class a quick question, with the answers coming in from their phones. Everything we wrote today works the same in both: same file, same slides.
- wait 4s

## Check it, build it

What it does: si check finds mistakes, si build writes the class as one file.

Say: The class is done. Let's check it, so we know it is clean before we share it.
- slide 7
- embed-terminal "Build" · opacity 95%
- run "cd work && si check class.md"
- wait for output "OK"
- wait 2s

Say: No warnings, no problems. Now we build it into a folder called out.
- run "si build class.md -o out"
- wait for output "class.html"
- wait 2s

Say: One file, class dot html, with the slides, the theme, the code and all the motion inside. Let's open what we built, on another port.
- run "si serve out --addr 127.0.0.1:7622"
- wait for output "serving"
- embed-browser "http://127.0.0.1:7622/class.html" · at 380,10 · size 840x410 · zoom 45%
- wait 3s

Say: Here it is. You can send this file to your students, put it on a website, or open it in a classroom with no internet at all. Add pdf, and you have every slide as a PDF. Add handout, and you have a page they can take home, with room for their own notes. And the students who missed the class can open the same file at home, and click through it at their own pace.
- wait 3s
- embed-browser "http://127.0.0.1:7622/class.html" close
- embed-terminal close

Say: Easy, right? A whole class with motion, from a text file, and you watched it grow live. Next time, try it with your own topic: a recipe, a history lesson, or the project you are working on. Start with one slide, serve it, and keep going. It is free and open source, at simple-ideas.org. This is how si builds a class with motion, live.
- slide 8
- wait 3s
