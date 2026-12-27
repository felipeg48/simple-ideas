---
type: demo
title: Mind maps from a list
app: 03-mind-maps/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org; nano = nah no; SVG = S V G; PNG = P N G; PDF = P D F; OPML = O P M L; XMind = ex mind
intro: This is how `si` turns a list into a mind map · Getting started, part 3
outro: This is how `si` turns a list into a mind map · Free and open source
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 03-mind-maps/work && mkdir 03-mind-maps/work
cleanup: rm -rf 03-mind-maps/work
---

# Mind maps from a list

Part 3 of the long series: a mind map from a list, watched live while it
grows, its layouts and looks, maps inside maps, maps on slides (in 3D too),
and its exports. Film it with full Chrome for the 3D slide:
`SI_CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" SI_OPERATOR_TOKEN=film si demo run 03-mind-maps.md -o <dir> --with captions,chapters,subtitles`.

## What a mind map is

What it does: a list in a text file becomes a map you can explore.

Say: Hi again! In this video, we make mind maps. And as always with Simple Ideas, we start from the simplest thing there is: a list in a text file.
- slide 1
- wait 1s

Say: Here is the whole idea. The title with one hash sign is the centre of the map. Every line that starts with a dash is a topic. And when you indent a line under another one, it becomes its child. If you can write a shopping list, you can make a mind map.
- slide 2
- wait 3s

Say: The best part: you never place a box, and you never draw a line. si lays the map out for you, picks the colours, and redraws everything when you change a word. You think, and si draws.
- wait 2s

Say: And because the map is only text, it lives happily next to your other files. You can keep it in git, see what changed from one week to the next, send it to a friend in a message, or let an AI assistant write the first draft for you. Nothing is locked inside an app.
- wait 2s

Say: So what are maps good for? Planning: a trip, a product launch, a birthday party.
- slide 3
- wait 500ms
- next

Say: Studying: one map for a chapter of a book, or a whole course on one screen.
- next

Say: And explaining: how a system fits together, or who does what on a team. Today we will plan a trip to Japan.
- next
- wait 2s

Say: Why Japan? Because a trip has everything a good map needs: a few big places, many small things to do in each one, some notes to remember, and a plan that changes every time a friend says, oh, you have to see this. Watch how easy it is to keep up.
- wait 2s

## Your first map

What it does: si new starts a map with a few topics to change.

Say: Let's start a new map. We ask si for a new file, of the type mind map, and we call it trip.
- slide 4
- embed-terminal "Map" · opacity 95%
- run "cd work && si new trip --type mindmap"
- wait for output "trip.md"
- wait 1s

Say: One command, and the file is there. Let's look inside.
- run "clear; cat trip.md"
- wait for output "Third idea"
- wait 3s

Say: At the top, the front matter: the type is mind map, and two lines choose the layout and the shape of the lines. Under it, the title, and three ideas, one with two details.
- wait 3s

Say: Two small extras are already here. A word in curly brackets, badge equals new, puts a little badge after a topic. And an exclamation mark sticky makes a sticky note, the kind you would put on a whiteboard.
- wait 3s

Say: Notice what is not here: no coordinates, no sizes, no colours. The file says only what you mean, and the drawing is si's job. That is why a map you wrote a year ago still opens and still looks good today.
- wait 3s
- embed-terminal close

## Watch it grow

What it does: si serve shows the map, and every save redraws it.

Say: Now let's see it. si serve starts a small web server on your computer, and it watches the file for changes.
- slide 5
- embed-terminal "Live" · opacity 95%
- run "cd work && si serve . --addr 127.0.0.1:7631"
- wait for output "live reload on"
- embed-browser "http://127.0.0.1:7631/trip.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: There is our map: the title in the middle, and the three ideas around it, each branch in its own colour. Let's make it ours. I open the file in nano, in a second tab, and change the first idea into Tokyo.
- embed-terminal "Edit" · split right
- run "cd work && nano trip.md"
- wait 2s
- press ctrl+w
- type "First idea"
- press Enter
- press ctrl+k
- type "- Tokyo"
- press Enter
- press ctrl+o
- press Enter
- wait 3s

Say: Saved, and the map already says Tokyo. No refresh, no export. Let's close nano.
- press ctrl+x
- wait 1s

Say: Typing a whole trip on camera would take a while, so I wrote the rest of it before. Let's copy it in, with a second small map about Osaka.
- run "cp ../start/japan.md trip.md && cp ../start/osaka.md ."
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7631/trip.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Let's peek at the small Osaka file before we look at the map. It is the same kind of list: a title, and a few topics. Any map can be its own file, and a big map can be split into small ones.
- embed-terminal "Edit"
- run "clear; cat osaka.md"
- wait for output "Castle"
- wait 4s
- embed-terminal min
- wait 1s

Say: Now that is a trip! Five places, and everything we want to see in each of them. Tokyo and Kyoto have badges with their days. Kyoto has a sticky note, so I don't forget to book the tea ceremony. And Nara has its two places to visit.
- wait 4s

Say: Every branch got its own colour, and every topic sits where it can be read, without overlapping its neighbours. I did not choose any of it.
- wait 2s

Say: Hokkaido shows a small plus two. Its branch starts folded, because I wrote collapsed after it. One click opens it.
- click g[data-id='r.4'] in embed-browser "http://127.0.0.1:7631/trip.html"
- wait 3s

Say: Snow festival and hot springs. Click again, and it folds away. On a big map, that keeps the screen calm.
- click g[data-id='r.4'] in embed-browser "http://127.0.0.1:7631/trip.html"
- wait 3s

Say: And Osaka has a little map chip. It points to its own map file. Click it, and we zoom into Osaka.
- click g[data-id='r.2'] in embed-browser "http://127.0.0.1:7631/trip.html"
- wait 3s

Say: Street food, Dotonbori at night, and the castle. A breadcrumb at the top takes you back out. Maps inside maps, and when you build the page, every linked map goes inside the same single file.
- wait 4s
- embed-browser "http://127.0.0.1:7631/trip.html" close
- embed-terminal close

## Layouts and looks

What it does: one word changes the layout, the lines and the shape of the topics.

Say: The same map can take four shapes. Map puts branches on both sides of the centre. Right grows a tree to the right. Org goes top down, like a team chart. And radial puts rings around the centre.
- slide 6
- wait 4s

Say: Let's try them on our trip. The page is still being served, so I open it again, and the file in nano.
- embed-browser "http://127.0.0.1:7631/trip.html" · at 380,10 · size 840x410 · zoom 50%
- embed-terminal "Looks" · opacity 95%
- run "cd work && nano trip.md"
- wait 2s

Say: The layout line says map. I change it to right.
- press ctrl+w
- type "layout: map"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- type "right"
- press ctrl+o
- press Enter
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7631/trip.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Now the trip reads from left to right, one stop under the other, almost like a list of days.
- wait 3s

Say: Let's try org, the top down layout.
- embed-browser "http://127.0.0.1:7631/trip.html" · at 380,10 · size 840x410 · zoom 50%
- embed-terminal "Looks"
- press ctrl+w
- type "layout: right"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- type "org"
- press ctrl+o
- press Enter
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7631/trip.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Top down. Each place has its things to see stacked under it, like cards on a board.
- wait 3s

Say: And radial, with rings around the centre.
- embed-browser "http://127.0.0.1:7631/trip.html" · at 380,10 · size 840x410 · zoom 50%
- embed-terminal "Looks"
- press ctrl+w
- type "layout: org"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- type "radial"
- press ctrl+o
- press Enter
- wait 2s
- embed-terminal min
- embed-browser "http://127.0.0.1:7631/trip.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Radial is lovely for brainstorming, when no idea comes first. Every topic gets the same distance from the centre, so nothing looks more important than anything else.
- wait 2s

Say: Let's go back to map, and change the lines too. Curved lines can become tapered: thick at the parent, thin at the child, like the branches of a tree.
- embed-browser "http://127.0.0.1:7631/trip.html" · at 380,10 · size 840x410 · zoom 50%
- embed-terminal "Looks"
- press ctrl+w
- type "layout: radial"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- type "map"
- press ctrl+w
- type "lines: curved"
- press Enter
- press End
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- press Backspace
- type "tapered"
- press ctrl+o
- press Enter
- wait 2s
- press ctrl+x
- embed-terminal min
- embed-browser "http://127.0.0.1:7631/trip.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Tapered lines, and the map feels hand drawn, a bit like a sketch on paper. There are boxes, pills or underlines for the topics, and map themes like blueprint or garden. All of it is one word in the front matter, and you can always change your mind.
- wait 4s

Say: One more thing on this page: press the slash key and type a word, and si finds it on the map and lights it up. And the Play button walks through the map one branch at a time, which is a nice way to show it to someone sitting next to you.
- wait 4s
- embed-browser "http://127.0.0.1:7631/trip.html" close
- embed-terminal close

## Maps on your slides

What it does: a mind map fence on a slide, one branch per click, in 2D and in 3D.

Say: Mind maps also live inside your talks. Put the same list in a code block marked mind map, on any slide. Add the word steps, and each branch arrives with a click, so you can tell the story one stop at a time.
- slide 7
- wait 2s

Say: Tokyo,
- next
- wait 1s

Say: Kyoto,
- next
- wait 1s

Say: Osaka,
- next
- wait 1s

Say: and Nara. The room follows you, branch by branch.
- next
- wait 2s

Say: This is great for a lesson, too: one branch is one idea, and the students get one idea at a time. And for a little wow, add view equals 3D. The same list becomes a small world: an island with the trip in the middle, and every place around it. You can turn it, zoom in, and click a topic, right during the talk.
- slide 8
- wait 6s

Say: There are other kinds of 3D maps, too: simple blocks, and studded bricks on a baseplate. And a topic can hold a picture, or a piece of code, highlighted just like on a slide. Everything you learned about the list still works.
- wait 3s

Say: A tip from experience: keep the map on a slide small. Four or five branches, with two or three topics each, read well from the back of a room. When the subject is bigger, put the big map on its own page, and link to it from the slide.
- wait 3s

## Or edit it with the mouse

What it does: the Studio's map editor writes the same list for you.

Say: Some people think better with a mouse in their hand, and that is fine too. Open the folder in si Studio, with si dash dash web, and the map has its own editor.
- slide 9
- wait 2s

Say: Select a topic, and press Tab: a new child appears, ready for its name.
- next

Say: Press Enter, and you get the next topic beside it.
- next

Say: Drag a topic onto another one, and the whole branch moves with it.
- next

Say: And Tidy puts everything back in order. Behind the scenes, the Studio writes the same simple list into your file, so you can switch between typing and clicking whenever you like.
- next
- wait 3s

Say: Undo works the way you expect, and you can copy a whole branch from one map and paste it into another. If you move a topic by hand to a special place, the Studio remembers that place in the file, so the next person who opens it sees exactly what you see.
- wait 3s

## Share it

What it does: one HTML file, or pictures and a PDF, and imports from other tools.

Say: When the map is ready, build it. Like every page in si, it becomes one HTML file, with every linked map inside. And for mind maps, you can ask for pictures too: PNG, SVG, and PDF.
- slide 10
- embed-terminal "Share" · opacity 95%
- run "cd work && si build trip.md -o out --png --svg"
- wait for output "Done" · within 90s
- wait 2s
- run "clear; ls out"
- wait for output "trip.html"
- wait 3s

Say: There they are: the page, a PNG for a chat or a document, and an SVG that stays sharp at any size. Already have maps in another tool? si mindmap import reads OPML, FreeMind, XMind and Mermaid, and export writes them back.
- wait 4s

Say: And the HTML page is a real file, not a link to a service. Put it on any web server, attach it to an email, or open it straight from your disk, even with no internet. It keeps working, years from now.
- wait 3s
- embed-terminal close

Say: Easy, right? A list, a few words in the front matter, and a map you can fold, zoom into, present one branch at a time, and share as one file. It is free and open source, at simple-ideas.org. This is how si turns a list into a mind map.
- slide 11
- wait 3s
