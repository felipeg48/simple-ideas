---
type: demo
title: Numbers that move
app: 07-charts/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org; nano = nah no; PNG = P N G; SVG = S V G; 3D = three D; bakery.md = bakery dot M D; Café = cafe
intro: This is how `si` makes numbers move · Getting started, part 7
outro: This is how `si` makes numbers move · Free and open source
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 07-charts/work && mkdir 07-charts/work
cleanup: rm -rf 07-charts/work
---

# Numbers that move

Part 7 of the long series: a small bakery's year told with animated charts
(a bar chart race, a column chart that folds into a donut, 3D bars and a
funnel) and scenes (a split, a queue, a delivery route), then the same
fences on a page served live, a number changed in nano, and the pictures
`si build --png` writes. Film it with
`SI_OPERATOR_TOKEN=film si demo run 07-charts.md -o <dir> --with captions,chapters,subtitles`.
The prepared article and scene are in `07-charts/start/`.

## A table, or a story

What it does: a Markdown table in a chart fence becomes a chart that moves.

Say: Hello again! In this series we made slides, a class, mind maps, a book, architecture pages, and code that explains itself. Today is about numbers, and how to make them tell a story.
- slide 1
- wait 1s

Say: Our example is a small corner bakery. It bakes four kinds of bread, sells coffee and cakes, and has one delivery bike. And like every small business, it has a spreadsheet full of numbers that nobody looks at.
- wait 3s

Say: Here is one of those numbers: how many loaves of each bread it sold, season by season. It is a plain Markdown table, with a line of names at the top and a line per bread. It is correct, and it is boring. Your eyes jump from cell to cell, and the story is hiding.
- slide 2
- wait 4s

Say: Which bread sold best in summer? Which one grew the most in winter? You can find out, but you have to work for it. A chart does that work for you, and with si, the chart is the same table.
- wait 3s

Say: You put the same four lines in a fenced block, and write the word chart after the three back quotes. Then a type, like bar, and an option or two. That is all. There is no spreadsheet program, no export, and no picture to paste. When a number changes, you change the table, and the chart follows.
- wait 4s

## A bar chart race

What it does: every number column is a step, and the bars change places.

Say: Here is the table again, as a chart, with the option race. Race means two things. Every column of numbers is one step, one click. And the bars are sorted, so when the order changes, they glide to their new place.
- slide 3
- wait 4s

Say: We start in spring. The croissant is the clear winner, with sourdough second. The big word in the corner tells us which column we are looking at. Now, summer.
- next
- wait 4s

Say: Look at that. Focaccia jumps to the top! In summer people buy it for picnics and the garden. The bars swap places, each one keeping its colour, so you can follow your favourite. And the numbers count up and down as they move. Autumn.
- next
- wait 4s

Say: Sourdough is back in front, and rye is waking up, because the evenings are getting colder. And winter.
- next
- wait 4s

Say: Sourdough wins the year, rye nearly triples from summer, and focaccia goes back to the bottom until the sun returns. Four clicks, and the room remembers the whole year. Nobody remembers a table.
- wait 3s

## One chart becomes another

What it does: charts with the same id are one show, and the type changes on a click.

Say: Sometimes you want two views of the same numbers. Here is where the bakery's money came from this year: bread, cakes, coffee and catering, as columns. Columns are good for comparing: bread is clearly the biggest.
- slide 4
- wait 4s

Say: But the question in the meeting is often a different one: what share of the whole is bread? For that, a donut is better. So under the first fence I wrote a second one, with the same table, the type donut, and the same id. Same id means one show. Click.
- next
- wait 4s

Say: Each column bends round the ring into its own slice. And in the middle, the first share: bread is fifty one percent of everything the bakery earns. Same numbers, a second story, and not a single picture made by hand.
- wait 4s

Say: The same works between other types too: a line becomes an area, and bars become a pie. When the type stays the same and only the numbers change, the bars simply grow and shrink.
- wait 3s

Say: And when you want something a little more impressive, there are three charts in 3D. On the left, bar three D: mornings and evenings, one row of solid bars per column, like a small city on a floor. Croissants are a morning thing, as you can see.
- slide 5
- wait 4s

Say: On the right, a funnel in 3D: of every hundred people who walk past the window, forty six look inside, twenty eight come in, and twenty four buy something. Each layer drops in on top of the last. That one is a great slide for the day you ask: should we redo the shop window?
- wait 4s

Say: And the colours come from the theme. This is wayfinding, a lean theme, with black, grey, a dark green and a gold, and big condensed headings, like signs in a train station. Switch the theme, and every chart takes its new colours. And it works in dark mode too.
- wait 3s

## Things that move: scenes

What it does: a scene fence names a few blocks and moves things between them, one click at a time.

Say: Charts are for numbers. But a lot of what we explain is not a number, it is a movement: something goes from here to there. For that, si has scenes. A scene is a fenced block marked scene, written in plain words.
- slide 6
- wait 3s

Say: Saturday, six in the morning. The first line says box Oven. The second line says column, and three names: Shop, Café and Market. Those are the blocks. Every line after that is one step. The next line says: Oven splits to Shop, Café and Market. Click.
- next
- wait 4s

Say: The bread leaves the oven in three directions, one parcel to each place. And the last line says: parcels merge into Shop, slowly. Because at the end of the morning, whatever is left comes back to the shop. Click.
- next
- wait 4s

Say: Now the queue at the counter, at nine. The line says: queue orders, eight, and the counter takes three. Click.
- slide 7
- wait 2s
- next
- wait 4s

Say: Eight orders wait in a lane, and the counter takes three from the front, while the rest shuffle forward. Counter takes two more. Click.
- next
- wait 3s

Say: And three more. Click.
- next
- wait 3s

Say: Anyone who has ever explained a queue, at a bakery or in a computer system, knows how hard it is with only words. Here it is three lines of text.
- wait 3s

Say: That is the same picture a software team draws for a message queue: producers put messages in, and a consumer takes them out, a few at a time. The bakery and the server room have more in common than you would think.
- wait 3s

Say: And the delivery bike. The blocks are in a row: bakery, café, school, office. The step says route, with the stops in order, joined by arrows. Click.
- slide 8
- wait 2s
- next
- wait 5s

Say: A road draws itself under the blocks, with the bike riding its tip, and it drops a pin at every stop. There are more verbs: a parcel can fly, a token can hop, a block can open to show its parts, or change its shape. They are all listed in the rules, with an example each.
- wait 4s

## A chart on a page

What it does: si serve shows the charts in an article, and a changed number redraws the chart.

Say: Charts and scenes are not only for slides. They work in an article, a guide, a book, or a report, exactly the same way. I prepared a short article about the bakery: a column chart of loaves a day, and a line of coffee, month by month.
- slide 9
- embed-terminal "Numbers" · opacity 95%
- run "cd work && cp ../start/bakery.md . && si serve . --addr 127.0.0.1:7671"
- wait for output "live reload on"
- embed-browser "http://127.0.0.1:7671/bakery.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 3s

Say: Here it is, in the wayfinding theme again. On a page there are no clicks, so a chart starts when you scroll to it.
- scroll to role=heading "Loaves a day" in embed-browser "http://127.0.0.1:7671/bakery.html"
- wait 4s

Say: Notice the contents on the right side. Wayfinding numbers every section, like the platforms in a station, and lists them beside the text, so a long report is easy to find your way in.
- wait 3s

Say: The columns grow from zero. Saturday is the big day, Sunday the quiet one. And below, the coffee: lots in January, a dip in summer, and back up in November, when it gets cold.
- scroll to role=heading "Coffee, month by month" in embed-browser "http://127.0.0.1:7671/bakery.html"
- wait 4s

Say: Now, the Christmas market is on, and last Saturday the bakery sold three hundred and forty loaves. Let's change that one number.
- embed-browser "http://127.0.0.1:7671/bakery.html" · at 380,10 · size 840x410 · zoom 50%
- scroll to role=heading "Loaves a day" in embed-browser "http://127.0.0.1:7671/bakery.html"
- embed-terminal "Edit" · split right
- run "cd work && nano bakery.md"
- wait 2s
- press ctrl+w
- type "| Saturday"
- press Enter
- press ctrl+k
- type "| Saturday  | 340    |"
- press Enter
- wait 1s

Say: I found the line with nano's search, cut it, and typed it again with the new number. Now save.
- press ctrl+o
- press Enter
- wait 3s
- press ctrl+x
- wait 1s

Say: The page reloaded, and the chart grew again, with Saturday now far above the rest. One number in a text file, and the chart in the report is right. If you keep the report next to the data, nobody ever pastes an old picture into it again.
- wait 3s
- embed-browser "http://127.0.0.1:7671/bakery.html" close
- embed-terminal close

## A scene on a page

What it does: a scene in an article plays when it is scrolled into view, with arrows and Play.

Say: Let's add the delivery round to the article, as a scene. I wrote the section before: a heading, the four blocks in a row, and the route. I paste it at the end.
- slide 9
- embed-terminal "Scene" · opacity 95%
- embed-browser "http://127.0.0.1:7671/bakery.html" · at 380,10 · size 840x410 · zoom 50%
- run "cd work && cat ../start/scene.md >> bakery.md"
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7671/bakery.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 2s
- scroll to role=heading "The Saturday round" in embed-browser "http://127.0.0.1:7671/bakery.html"
- wait 5s

Say: In a document, a scene plays once when it scrolls into view. And under it there are arrows and a Play button, so the reader can go through it again, at their own speed.
- wait 3s

Say: Printing works too: in a PDF, or on paper, every chart and every scene shows its last step, so nothing is lost. And readers who asked their computer for less motion get the last step straight away, with no animation at all.
- wait 3s
- embed-browser "http://127.0.0.1:7671/bakery.html" close
- embed-terminal close

## Pictures for the report

What it does: si build --png writes a picture of every chart and scene.

Say: Last thing. Sometimes the chart has to go somewhere that is not a web page: a slide in another tool, a chat, or an email to the bank. si build with dash dash P N G writes a picture of every chart and every scene on the page.
- slide 10
- embed-terminal "Pictures" · opacity 95%
- run "cd work && si build bakery.md -o out --png"
- wait for output "Done" · within 120s
- wait 2s
- run "clear; ls out"
- wait for output "bakery-scene-1.png"
- wait 3s

Say: Here they are: the page, the two charts, and the scene, numbered in page order. A chart with steps also gets one picture per step. And dash dash S V G writes the same charts as vector pictures, with real text, sharp at any size.
- wait 4s
- embed-terminal min
- embed-browser "http://127.0.0.1:7671/out/bakery-chart-1.png" · at 170,30 · size 1260x790 · zoom 60%
- wait 6s

Say: The Saturday of the Christmas market, as a picture, ready for the email. Each picture has twice the pixels of the chart on screen, so it stays sharp on a big display, and dash dash scale three makes it sharper still. And if you present from a terminal with si play dash dash terminal, the same chart is drawn as bars of text.
- wait 3s

Say: And if you work with an AI assistant, ask it to turn your spreadsheet into a chart fence, or to write a scene for a process you keep explaining. Then run si check: it tells you about a cell that is not a number, or a scene that names a block it never made, before anyone sees it.
- wait 3s
- embed-browser "http://127.0.0.1:7671/out/bakery-chart-1.png" close
- embed-terminal close

Say: Easy, right? A table in a chart fence becomes a chart that moves. The same id turns one chart into another. A few plain words make a scene. And the same fences work on slides, on pages, and as pictures. It is free and open source, at simple-ideas.org. This is how si makes numbers move.
- slide 11
- wait 3s
