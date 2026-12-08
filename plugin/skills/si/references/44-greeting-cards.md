# 44. Greeting cards

`type: greeting` is a greeting card: a front, an inside and a back, in one of
eight occasion looks. Each look brings its colours, a display face, a drawing
and one motion. The page shows the card alone, and a click opens it. On a
slide, opening the card is a build step. `si build --pdf` prints it on A5
landscape sheets (210 × 148 mm), or on one A4 sheet folded across.

````markdown
---
type: greeting
title: Happy Holidays
occasion: christmas      # the look: christmas, halloween, birthday, new-year,
                         # thanks, wedding, baby, graduation, or none
to: Ada                  # "To Ada" over the front's words
from: The Northwind team # the signature inside
print: flat              # flat (default) or fold: what --pdf prints
---

## Front

# Happy Holidays

## Inside

Thank you for a year of Thursday promises kept. Rest well, eat well,
and see you in January.

## Left

# Merry Christmas

## Back

Printed for the Northwind operations team · December 2026
````

- **The parts** are `##` headings: `## Front` (the big words; any lines
  before the first part belong to it too), `## Inside` (the right page),
  `## Left` (the inside's left page; without it, the occasion's drawing and
  word: *Merry Christmas*, *Boo!*, *Make a wish*, *Happy New Year*,
  *Thank you*, *With love*, *Hello, little one*, *Well done*) and `## Back`
  (only printed). Each part is any Markdown.
- **The occasions:**

  | `occasion:` | Look | Face | Motion |
  |---|---|---|---|
  | `christmas` | Evergreen: pine green, berry red, gold | Fraunces | snow drifting |
  | `halloween` | Hollow: night violet, pumpkin orange | Creepster | bats crossing the moon |
  | `birthday` | Confetti: sky blue, coral, sun yellow | Fredoka | confetti falling |
  | `new-year` | Midnight: navy and gold | Poiret One | fireworks |
  | `thanks` | Harvest: rust, ochre, sage | DM Serif Display | leaves falling |
  | `wedding` | Linen: blush, eucalyptus, gold rings | Great Vibes | petals drifting |
  | `baby` | Cloud: mint, lilac, a sleepy moon | Quicksand | stars twinkling |
  | `graduation` | Laurel: ink blue and gold | Cinzel | gold sparkles rising |
  | `none` | the theme's colours and heading face | the theme's | none |

  The faces are inlined into the page (SIL Open Font License), so a card
  works offline. Reduced motion stops the motion; print leaves it out.
- **On a slide** `<!-- greeting: card.md -->` puts the card here, at its
  front; the next click opens it (one build step, so one `[CLICK]` in
  `Notes:`). In an article or any other page the card opens on a click.
- **Printed:** `si build card.md --pdf` writes `pdfs/card.pdf`: the front,
  then the inside, then the back when the card has one, each on a 210 × 148
  mm sheet. `--pdf=fold` (or `print: fold`) prints an A4 portrait sheet
  folded across into an A5 landscape card: sheet 1 has the back upside
  down over the front, sheet 2 the inside's left page over its right page.
  Print both sheets on one piece of paper, flipped on the long edge.
- **Your colours:** a theme or user CSS can set the card tokens:
  `--si-gc-bg`, `--si-gc-ink`, `--si-gc-accent`, `--si-gc-accent-2`,
  `--si-gc-paper`, `--si-gc-ink-2`, `--si-gc-mark`, `--si-gc-font`,
  `--si-gc-weight`, `--si-gc-size` (on `.si-gc[data-occasion="…"]`).

```css
.si-gc[data-occasion="christmas"] {
  --si-gc-bg: #0b3d2e;
  --si-gc-accent: #e4002b;
}
```

In **AsciiDoc** the attributes and parts are the same, with `==` for the
parts. The document title is the front's words unless `== Front` has its
own:

```asciidoc
= Happy Halloween
:type: greeting
:occasion: halloween
:to: Ada
:from: The Northwind team

== Inside

Costumes at 4 pm in the loading bay. The best one picks the music for the
night shift.
```

```bash
si new holidays --type greeting                 # holidays.md, ready to edit
si --export example --type greeting             # the eight example cards
si play holidays.md --open                      # the card, live
si build holidays.md --pdf                      # pdfs/holidays.pdf, A5 sheets
si build holidays.md --pdf=fold                 # an A4 sheet to fold
```

The eight example cards are in `examples/greeting/`; the showcase talk
thanks the night shift with `examples/greeting/thanks.md` on a slide.
