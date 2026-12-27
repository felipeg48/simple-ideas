---
type: demo
title: A card for the new year
app: 08-cards/slides.md
viewport: 1600x900
timeout: 30s
voice: kokoro:af_heart
pronounce: si = ess eye; simple-ideas.org = simple ideas dot org; nano = nah no; PDF = P D F; PNG = P N G; CSV = C S V; MP4 = M P four; A4 = A four; A5 = A five; garden.md = garden dot M D
intro: This is how `si` makes a card for the new year · Getting started, part 8
outro: This is how `si` makes a card for the new year · Free and open source
logo: ../../brand/mark.svg
url: https://simple-ideas.org
music: carefree · 7%
prepare: rm -rf 08-cards/work && mkdir 08-cards/work
cleanup: rm -rf 08-cards/work
---

# A card for the new year

Part 8 of the long series: a greeting card started with `si new`, served live
while its look, words and parts change, other occasions tried with one line,
a card for every volunteer from a CSV file, and the folded PDF and pictures.
Film it with
`SI_OPERATOR_TOKEN=film si demo run 08-cards.md -o <dir> --with captions,chapters,subtitles`.
The volunteers' CSV file is in `08-cards/start/`.

## A card in plain text

What it does: one text file is a card with a front, an inside, a left page and a back.

Say: Hello again! In this series we made slides, a class, mind maps, a book, architecture pages, code, and charts. Today is a little lighter, because the year is almost over. We are going to make a greeting card. A real one, that opens, that moves, and that you can print and fold.
- slide 1
- wait 1s

Say: Our example is a small community garden on Elm Street. Every Saturday, a few volunteers weed, water and harvest, and at the end of the year the garden wants to send each of them a card for the new year.
- wait 3s

Say: Why not a card from a website? Because those cards look like everybody else's, they often want your address book, and they disappear when the site does. A card you write yourself is a small file that is yours. You can keep it, change it next year, and send it again.
- wait 3s

Say: A card, in si, is one text file with four parts. Each part is a heading with two hash signs. Front: the big words on the cover.
- slide 2
- wait 500ms
- next

Say: Inside: the message, on the right-hand page, and who it is from.
- next

Say: Left: the left-hand page inside the card. And if you leave it out, si puts a drawing and a word there for you.
- next

Say: And Back: a small line on the back, which you only see on paper. That is the whole card.
- next
- wait 2s

Say: Then one line chooses the look. si has eleven of them, one for each occasion: Christmas, Halloween, a birthday, the new year, thank you, a wedding, a baby, a graduation, Valentine's Day, get well soon, and farewell.
- slide 3
- wait 4s

Say: Each look brings its own colours, a font for the big words, a drawing, and one motion: snow drifting for Christmas, confetti for a birthday, fireworks for the new year. The fonts are inside the file, so the card works with no internet at all.
- wait 4s

Say: And a card can live on a slide, too. Imagine the last slide of the garden's end of year meeting. Here is a thank you card, on its front, with leaves falling.
- slide 4
- wait 4s

Say: One click, and the card opens. Forty Saturdays, two hundred kilos of tomatoes, and soup is on us in January. On a slide, opening the card is a build step, like any other.
- next
- wait 5s

## Start a card

What it does: si new writes a card to start from, and si serve shows it.

Say: Let's make the new year card. We ask si for a new file, of the type greeting, and we call it garden.
- slide 5
- embed-terminal "Card" · opacity 95%
- run "cd work && si new garden --type greeting"
- wait for output "garden.md"
- wait 1s
- run "clear; cat garden.md"
- wait for output "Printed for"
- wait 3s

Say: At the top, the front matter. The type is greeting. The occasion is Christmas, with all the others listed in a comment, so you never have to look them up. To says who it is for, and From says who signs it. Below, the four parts, with a message to start from.
- wait 5s

Say: Let's see it. We start a small server, on our own computer, that watches the folder.
- run "clear; si serve . --addr 127.0.0.1:7681"
- wait for output "live reload on"
- embed-browser "http://127.0.0.1:7681/garden.html" · at 380,10 · size 840x410 · zoom 50%
- wait 3s

Say: There it is: a green card, with snow drifting, and the words To Ada above the title. It is still a Christmas card, and it still says Garden. Let's make it ours.
- wait 3s

Say: The card sits alone on the page, in the middle, on a soft background. It fills a phone screen just as well as a big monitor, because everything in si is fluid: it fits the screen it is on.
- wait 3s

## Make it yours

What it does: a few lines in nano change the look, the words and the parts.

Say: I open the file in nano, and keep the card in view above it. First, the title of the page: Happy New Year.
- slide 6
- embed-terminal "Edit" · opacity 95%
- embed-browser "http://127.0.0.1:7681/garden.html" · at 380,10 · size 840x410 · zoom 50%
- run "cd work && nano garden.md"
- wait 2s
- press ctrl+w
- type "title:"
- press Enter
- press ctrl+k
- type "title: Happy New Year"
- press Enter
- wait 1s

Say: Then the line that matters most: the occasion. New year.
- press ctrl+w
- type "occasion:"
- press Enter
- press ctrl+k
- type "occasion: new-year"
- press Enter
- wait 1s

Say: Who signs it: the Elm Street garden.
- press ctrl+w
- type "from:"
- press Enter
- press ctrl+k
- type "from: The Elm Street garden"
- press Enter
- wait 1s

Say: And the big words on the front.
- press ctrl+w
- type "# Garden"
- press Enter
- press ctrl+k
- type "# Happy New Year"
- press Enter
- press ctrl+o
- press Enter
- wait 4s

Say: Saved, and look at the card. Navy and gold, a thin, elegant font, a clock at midnight, and fireworks over the words. Nothing to export, and no refresh: the page follows the file.
- wait 4s

Say: Notice that we never touched a colour, a font size or a margin. The occasion carries all of that. You only write what the card says, and to whom. That is why a card takes five minutes, not an afternoon.
- wait 3s

Say: Now the inside. The message starts with Dear Ada, but we will send this card to everyone, so: Dear friend.
- press ctrl+w
- type "Dear Ada"
- press Enter
- press ctrl+k
- type "Dear friend,"
- press Enter
- wait 1s

Say: And the message itself, in one line: thank you for every Saturday of weeding, watering and soup.
- press ctrl+w
- type "Thank you for"
- press Enter
- press ctrl+k
- press ctrl+k
- type "Thank you for every Saturday of weeding, watering and soup."
- press Enter
- wait 1s

Say: On the left page, instead of Merry Christmas, the new year itself: twenty twenty seven.
- press ctrl+w
- type "# Merry Christmas"
- press Enter
- press ctrl+k
- type "# 2027"
- press Enter
- wait 1s

Say: And the small line on the back.
- press ctrl+w
- type "Printed for"
- press Enter
- press ctrl+k
- type "The Elm Street community garden · December 2026"
- press Enter
- press ctrl+o
- press Enter
- wait 3s
- press ctrl+x
- wait 1s
- embed-terminal min
- embed-browser "http://127.0.0.1:7681/garden.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 4s

Say: Let's look at it properly. The front: To Ada, Happy New Year, and the fireworks. Now we open it, with the button under the card, or a click on the card itself.
- click .si-gc-open in embed-browser "http://127.0.0.1:7681/garden.html"
- wait 5s

Say: The front swings open like a real card. On the left page, twenty twenty seven. On the right, Dear friend, our thank you, and the signature: the Elm Street garden. One more click closes it again.
- wait 4s
- click .si-gc-open in embed-browser "http://127.0.0.1:7681/garden.html"
- wait 3s

Say: Every part is ordinary Markdown, so you can use bold words, a list, or a picture. With photo in the front matter, a picture of the garden goes on the front, framed and a little tilted, in place of the drawing. And with message, and a link, a QR code goes inside, under the signature, for a short video message.
- wait 4s
- embed-browser "http://127.0.0.1:7681/garden.html" close
- embed-terminal close

## Eleven looks, one line

What it does: one line changes the occasion, and the card takes its colours, font and motion.

Say: Because the look is one line, trying another one takes a second. Let's turn our card into a birthday card, with one command in the terminal.
- slide 6
- embed-terminal "Looks" · opacity 95%
- embed-browser "http://127.0.0.1:7681/garden.html" · at 380,10 · size 840x410 · zoom 50%
- wait 2s
- run "cd work && sed -i '' 's/^occasion: .*/occasion: birthday/' garden.md"
- wait 5s

Say: Sky blue and coral, a round, friendly font, and confetti falling. The words did not change, only the look. Now, thank you.
- run "sed -i '' 's/^occasion: .*/occasion: thanks/' garden.md"
- wait 5s

Say: Rust, ochre and sage, a serif font, and autumn leaves falling. And just for fun, Halloween.
- run "sed -i '' 's/^occasion: .*/occasion: halloween/' garden.md"
- wait 5s

Say: Night violet, pumpkin orange, and bats crossing the moon. Perhaps not for the new year. Let's go back.
- run "sed -i '' 's/^occasion: .*/occasion: new-year/' garden.md"
- wait 4s

Say: The motion is gentle on purpose: it never covers the words. And for someone who asked their computer for less motion, the card stays still. On paper, the motion is simply left out.
- wait 3s

Say: And if none of the eleven fits, occasion none uses the colours and the heading font of your theme. A theme can even set the card's own colours, with a few lines of CSS, so a company's cards look like the company.
- wait 4s
- embed-browser "http://127.0.0.1:7681/garden.html" close
- embed-terminal close

## A card for everyone

What it does: si build --for makes one card per line of a CSV file.

Say: Now, the garden has volunteers, not just one. We want a card for each of them, with their own name on the front. For that, we need a list, and a spreadsheet is perfect. Saved as a CSV file, it looks like this.
- slide 7
- embed-terminal "Everyone" · opacity 95%
- run "cd work && cat ../start/volunteers.csv"
- wait for output "Mina"
- wait 3s

Say: The first line names the columns: to, and occasion. Then one line per person: Ada, Grace, Linus and Mina. The occasion is empty for most of them, which means: keep the card's own. But Mina was born on the first of January, so Mina gets a birthday card.
- wait 5s

Say: Then we build the card with dash dash for, and the file.
- run "clear; si build garden.md --for ../start/volunteers.csv -o out"
- wait for output "mina" · within 90s
- wait 2s
- run "clear; ls out"
- wait for output "garden-mina.html"
- wait 3s

Say: Four cards, one file each, named after each person. All of it happened on this computer: the list never went to a website, and nobody's name was uploaded anywhere. Let's open Grace's.
- embed-terminal min
- embed-browser "http://127.0.0.1:7681/out/garden-grace.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 5s

Say: To Grace, Happy New Year, with the same fireworks, and the same message inside. Every card is a single file with everything in it, so you can send it as an attachment, and it opens in any browser, even with no internet. And Mina's.
- embed-browser "http://127.0.0.1:7681/out/garden-grace.html" close
- embed-browser "http://127.0.0.1:7681/out/garden-mina.html" · at 170,30 · size 1260x790 · zoom 80%
- wait 5s

Say: To Mina, with confetti, from the same text file. The list can also hold a photo for each person, a link to a video message, and an email address. And with si publish, and the same list, each person gets their own card by email.
- wait 4s
- embed-browser "http://127.0.0.1:7681/out/garden-mina.html" close
- embed-terminal close

## Print it, post it

What it does: si build writes a PDF to fold and pictures for a post.

Say: Some people still like a card they can hold, and put on the shelf. So si prints it. The PDF flag prints each part on its own small sheet. With fold, it prints one A four sheet that you fold in half into a card. And the P N G flag adds two pictures: the front, and the card open.
- slide 8
- embed-terminal "Print" · opacity 95%
- run "cd work && si build garden.md -o out --pdf=fold --png"
- wait for output "garden-inside.png" · within 120s
- wait 2s
- run "clear; ls out out/pdfs"
- wait for output "garden.pdf"
- wait 3s

Say: Print both sides on one sheet, flipped on the long edge, fold it across, and the front, the inside and the back all land in the right place. No ruler, and no guessing which way up the paper goes.
- wait 4s

Say: And the dash dash for list works here too: one PDF per person, each with their own name on the front, ready to print in one go and hand out on the last Saturday.
- wait 3s
- embed-terminal min
- embed-browser "http://127.0.0.1:7681/out/garden-inside.png" · at 170,30 · size 1260x790 · zoom 30%
- wait 6s

Say: And here is the picture of the card open, ready for a chat or a social post. The left page shows twenty twenty seven, and the right page our message, exactly as on the screen. If you want it moving, dash dash M P four films the front with its fireworks, and then the card opening, in seven seconds. Dash dash size square makes it the right shape for a post, and size story for a phone.
- wait 4s

Say: And if you work with an AI assistant, ask it for a card: tell it who it is for, and what you want to say. It writes the four parts in plain text, and si check tells you about a missing photo before anyone sees it.
- wait 3s
- embed-browser "http://127.0.0.1:7681/out/garden-inside.png" close
- embed-terminal close

Say: Easy, right? One text file with four parts, one line for the look, a list for everyone, and a PDF to fold. It is free and open source, at simple-ideas.org. This is how si makes a card for the new year. Happy new year!
- slide 9
- wait 3s
