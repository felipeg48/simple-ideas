---
type: demo
title: Code that explains itself
app: 06-code/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org; nano = nah no; GIF = gif; PNG = P N G; HTML = H T M L; tips.py = tips dot pie; tips.md = tips dot M D; sed = said
intro: This is how `si` shows code that explains itself · Getting started, part 6
outro: This is how `si` shows code that explains itself · Free and open source
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 06-code/work && mkdir 06-code/work
cleanup: rm -rf 06-code/work
---

# Code that explains itself

Part 6 of the long series: code windows on slides and pages, a show whose
steps morph into each other, callouts, a window read from a real file, and
the GIF and pictures `si code` writes. Film it with
`SI_OPERATOR_TOKEN=film si demo run 06-code.md -o <dir> --with captions,chapters,subtitles`.
The prepared article and steps are in `06-code/start/`.

## Code people can read

What it does: a fenced code block becomes a real window, sharp at any size.

Say: Hello again! In this series we made slides, a class, mind maps, a book and architecture pages. Today is about code: how to show it so that people can actually read it, and follow how it changes.
- slide 1
- wait 1s

Say: You have seen it in a hundred talks. Somebody pastes a screenshot of their editor on a slide. On a big screen it is blurry. In dark mode the colours are wrong. And the day the code changes, the picture is out of date, and nobody remembers where the original was.
- slide 2
- wait 3s

Say: si does it the other way round. The code stays text, in your Markdown file, and si draws a window around it. The text is sharp at any size, it takes the colours of your theme, and you can still copy it, search it and run it.
- wait 3s

Say: Here is one. It is a normal fenced code block, with three back quotes and the word python. On the same line I added a few options: window equals mac, a title, a dark theme called night, a backdrop called dusk, and line numbers.
- slide 3
- wait 4s

Say: That is all it takes. The traffic lights, the title bar, the shadow and the gradient behind it are drawn by si, not pasted from somewhere. And the small yellow dot is a callout: one comment line under the block, with the line number and a short note. The dot sits on line two, and the note says what that line means: fifteen percent, always.
- wait 4s

Say: Callouts are the reason this is better than a screenshot. Instead of pointing at the screen with a laser and saying, this line here, the note is part of the slide, and it is there for everyone who opens the file later, too.
- wait 3s

Say: The window does not have to be a Mac. Window equals windows draws a title on the left, and the three buttons on the right, here on a light theme called paper. Window equals terminal draws a tab, like a shell, for commands and what they print. And window equals none gives a plain card with round corners, for when you want the code and nothing else.
- slide 4
- wait 4s

Say: So you pick the window that tells the truth about where the code lives. An editor for a file, a terminal for a command. The audience knows at once what they are looking at.
- wait 3s

## Code that grows

What it does: blocks with the same id are one show, and each step morphs into the next.

Say: Now the best part. Code is rarely written in one go. It grows, one small change at a time, and each change has a reason. That is exactly how you want to teach it.
- slide 5
- wait 2s

Say: In the file, I wrote four code blocks, one after the other, and gave them all the same id: tip. Same id means one show. si draws one window, and every block after the first is a step. On a slide, each step is one click.
- wait 4s

Say: Here is step one: the tip is the bill times fifteen percent. One line. Now the table asks: can we choose the percent? Click.
- next
- wait 2s

Say: Watch the lines. The ones that stay glide to their new place, and the new parts fade in. The highlighted line is the one that changed: percent is now a parameter, and the callout says it is fifteen, unless you say otherwise.
- wait 4s

Say: Next question at the table: how much does each of us pay? Click.
- next
- wait 2s

Say: A second function appears below the first: share. It adds the tip to the bill, divides by the number of people, and rounds to the cent. The first function did not move at all, so the eye goes straight to what is new.
- wait 4s

Say: And the last question, the one a reviewer always asks: what if people is zero? Click.
- next
- wait 2s

Say: Two lines slide in, in the middle: if people is less than one, raise an error, because somebody has to pay. Four steps, four questions, and you never had to say "now look at line seven". The code showed it.
- wait 4s

Say: Under the window, si writes the name of each step, and which step you are on. And if you go back, the code morphs backwards, line by line, so a question from the room is easy to answer.
- wait 3s

## The same show on a page

What it does: si serve shows the show in an article, with arrows and Play.

Say: A show works on slides, but it works just as well in a written article, a guide, a lab or a course page. Let's write one. I prepared the start of an article: a title, one paragraph, and the first step of the show.
- slide 6
- embed-terminal "Code" · opacity 95%
- run "cd work && cp ../start/tips.md ../start/tips.py . && ls"
- wait for output "tips.py"
- wait 1s

Say: We start a small server, on our own computer, that watches the folder, and open the page in a browser.
- run "si serve . --addr 127.0.0.1:7661"
- wait for output "live reload on"
- embed-browser "http://127.0.0.1:7661/tips.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: There it is: Splitting the bill, in the console theme, a lean one that looks like a code editor, with a dollar sign before the title. And our window, step one, with its callout. Now let's add the next two steps. I paste them from the folder, at the end of the file.
- embed-terminal "Grow" · split right
- run "cd work && cat ../start/step2.md >> tips.md"
- wait 3s

Say: The page reloaded by itself. It is still one window, because the new blocks have the same id. But now there are arrows under it, the step counter, and a Play button. And the last step, so nobody divides by zero.
- run "cat ../start/step4.md >> tips.md"
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7661/tips.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 2s
- scroll to "Next step" in embed-browser "http://127.0.0.1:7661/tips.html"
- wait 3s

Say: In a document there are no clicks to give, so the reader drives. When the window scrolls into view, it plays through its steps once. Then the arrows go back and forward, one step at a time.
- click button[data-a='next'] in embed-browser "http://127.0.0.1:7661/tips.html"
- wait 3s
- click button[data-a='next'] in embed-browser "http://127.0.0.1:7661/tips.html"
- wait 3s

Say: And Play steps through the whole show on its own, a little more than two seconds a step, like a short film of the code growing.
- click button[data-a='play'] in embed-browser "http://127.0.0.1:7661/tips.html"
- wait 9s
- click button[data-a='play'] in embed-browser "http://127.0.0.1:7661/tips.html"
- wait 1s

Say: Somebody reading this at home gets the same story you would tell in the room: one question, one change, one step.
- wait 2s

Say: And where do the callouts go? Next to the window, by default. If one is in the way, drag it to a better place while si play is running, and si writes the new place back into your file, as a small at option on the callout line.
- wait 3s
- embed-browser "http://127.0.0.1:7661/tips.html" close
- embed-terminal close

## One line changes the look

What it does: the options on the fence line change every window at once.

Say: Now, maybe the dark window is too heavy for this page. Every step has its options on the fence line, so one command in the terminal can change them all at once: a light theme called paper, on a backdrop called mint.
- slide 6
- embed-terminal "Look" · opacity 95%
- embed-browser "http://127.0.0.1:7661/tips.html" · at 380,10 · size 840x410 · zoom 50%
- scroll to "Next step" in embed-browser "http://127.0.0.1:7661/tips.html"
- wait 1s
- run "cd work && sed -i '' 's/theme=night/theme=paper/; s/backdrop=dusk/backdrop=mint/' tips.md"
- wait 4s

Say: Every step changed together, and the page redrew itself. You can try the four backdrops, dusk, ocean, mint and graphite, in a minute, and keep the one that fits the page. Or leave the theme on auto, and the window follows the page, light in light mode, dark in dark mode.
- wait 3s

Say: The code itself did not change at all. The look is one line, and the code is the code. That is the same rule as everywhere in si: you write the content, and the looks come from options and themes.
- wait 3s

Say: And if a reader opens the page on a phone, the window still fits. The code keeps its lines, and the callout notes move under the window as a numbered list, while the yellow dots stay on their lines. Nothing to set up, it simply follows the screen.
- wait 3s
- embed-browser "http://127.0.0.1:7661/tips.html" close
- embed-terminal close

## Real files, real terminals

What it does: an include shows a real file in a window, and follows it when it changes.

Say: So far the code lived inside the article. But often the code is a real file in your project, and copying it into a document means two copies that drift apart. So si can read the file itself. Let's add a section called Run it.
- slide 7
- embed-terminal "Files" · opacity 95%
- run "cd work && cat ../start/run.md >> tips.md && tail -4 tips.md"
- wait for output "include"
- wait 3s

Say: That comment line is an include. It names the file, tips dot pie, and takes the same options as a fence: a terminal window, shown as a file, with line numbers, and line eleven highlighted. And a callout under it, just like before.
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7661/tips.html" · at 170,30 · size 1260x790 · zoom 80%
- scroll to "Run it" in embed-browser "http://127.0.0.1:7661/tips.html"
- wait 3s

Say: Here it is: the terminal window, with a line that says cat tips dot pie, and then the whole file, highlighted, with the numbers in the gutter. The last line prints the share for three friends and a bill of eighty four.
- wait 4s

Say: Now, a fourth friend sits down at the table. Let's change the real file, not the article.
- embed-browser "http://127.0.0.1:7661/tips.html" · at 380,10 · size 840x410 · zoom 50%
- scroll to "Run it" in embed-browser "http://127.0.0.1:7661/tips.html"
- embed-terminal "Files"
- run "nano tips.py"
- wait 2s
- press ctrl+w
- type "print("
- press Enter
- press ctrl+k
- type "    print(share(84, 4))"
- press Enter
- press ctrl+o
- press Enter
- wait 3s
- press ctrl+x
- wait 1s

Say: Saved. And the window on the page shows four now, because the page reads the file every time. There is only one copy of the code, and it is the one that runs. Let's run it, to be sure.
- run "clear; python3 tips.py"
- wait for output "24.15"
- wait 3s

Say: Twenty four euros and fifteen cents each. The terminal and the page agree, because they read the same file.
- wait 2s

Say: An include can also show just a part of a long file: a range of lines, or a region you marked with a tag. So the article shows the twelve lines that matter, and the numbers in the gutter are the real numbers in the file.
- wait 3s
- embed-browser "http://127.0.0.1:7661/tips.html" close
- embed-terminal close

## Pictures and a GIF

What it does: si code writes a picture of every step and a GIF of the whole show.

Say: Last thing. You wrote a nice show, and now you want to post it: in a chat, in a pull request, on social media. si code turns a show into pictures and an animation. I ask for the show with the id tip, as a GIF and as pictures.
- slide 8
- embed-terminal "Share" · opacity 95%
- run "cd work && si code tips.md --id tip --gif --png"
- wait for output "tips-tip.gif" · within 90s
- wait 3s

Say: It opens the page in a hidden browser, on your own computer, and takes a picture of each step, with the backdrop and the callouts, at twice the size for sharp screens. And it writes the GIF of the whole show: a bit more than two seconds a step, with a short morph between them.
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7661/tips-tip.gif" · at 170,30 · size 1260x790 · zoom 45%
- wait 10s

Say: Here is the GIF. It plays anywhere a picture plays, it loops, and nobody needs si to watch it. If you prefer video, the same command with dash dash M P four writes a video file instead, ready for any social site.
- wait 6s

Say: And because the source is text, an AI assistant can write a show for you too: give it a function and ask for four steps, one change each, with a callout per step. Then run si check, which tells you about a callout on a line that does not exist, before anyone sees it.
- wait 3s
- embed-browser "http://127.0.0.1:7661/tips-tip.gif" close
- embed-terminal close

Say: Easy, right? A fence line with a few options gives you a real window. Blocks with the same id grow into a show, on a slide or a page. An include keeps one copy of the code. And si code makes the pictures and the GIF. It is free and open source, at simple-ideas.org. This is how si shows code that explains itself.
- slide 9
- wait 3s
