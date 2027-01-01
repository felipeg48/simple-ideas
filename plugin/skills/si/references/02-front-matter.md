# 2. Front matter

Optional deck settings: `key: value` lines between two `---` lines at the very
top of the file. `#` starts a comment line, and ` # …` after a value is a
comment too (`lang: en # British spelling` is `en`; `title: Order #4711`
keeps its `#`, and a quoted value keeps everything inside its quotes). It
reads like YAML, but only this part of it: flat `key: value` lines, quoted
values, list keys with `- item` lines under them or a flow list on the line
(`tags: [retries, queues]`; a key that takes one value reads it as
`retries, queues`), and block scalars for long text (`description: |` keeps
the indented lines' breaks, `description: >` folds them into one paragraph).
Nested maps (`author:` with indented `name:` lines under it) are not read and
`si check` names each such line; TOML front matter (`+++`) is one problem
(its lines are skipped, not read as the first slide). A key si does not know
is a problem that names the nearest known key (`musci` → did you mean
`music`?).

```markdown
---
title: The Thursday Promise
author: Ada Lindqvist
date: Spring 2026
theme: studio
mode: auto
accent: "#3657d6"
transition: fade
aspect: 16:9
background: linear-gradient(160deg, #f6f5f1, #e9eefb)
mermaid: off
lang: en
---
```

| Key | Values | Default | Effect |
|---|---|---|---|
| `title` | text | the `# H1` | page title and index card |
| `author`, `date` | text | none | byline on the title slide |
| `email` | an address (`ada@example.com`) | none | documents: a `mailto:` link after the author in the byline; an AsciiDoc author line `Ada Reyes <ada@example.com>` sets it |
| `year`, `copyright` | text | none | a copyright line on the title slide: `© {year} {copyright}` (either alone works) |
| `theme` | `studio`, `paper`, `mono`, `slate`, `twilight`, `forest`, `sunrise`, `neon`, `newsprint`, `blueprint`, `folio`, … (`si theme list`) | `studio` | built-in look; pictures of each on [the Themes page](https://simple-ideas.org/themes.html) |
| `mode` | `auto`, `light`, `dark` | `auto` | `auto` follows `prefers-color-scheme`; `t` toggles while presenting |
| `accent` | CSS colour | theme accent | sets `--si-accent` |
| `transition` | `fade`, `slide`, `zoom`, `none` | `fade` | default slide transition |
| `aspect` | `16:9`, `16:10`, `4:3`, `1:1`, `9:16` | `16:9` | shape of overview tiles, teleprompter previews and printed pages; slides on screen always fill the window |
| `background` | as the [background directive](#7-backgrounds) | none | background of every slide without its own |
| `mermaid` | `off` or a script URL | pinned CDN URL | how Mermaid fences render |
| `typographer` | `on`, `off` | `off` (si.conf `markdown.typographer`) | curly quotes, `--` / `---` dashes, `...` ellipsis (§13) |
| `math` | `on`, `off` | `on` (si.conf `markdown.math`) | `$…$` and `$$…$$` drawn as MathML; `off`: `$` is only a dollar sign (§13) |
| `lang` | language tag | `en` | `<html lang>` |
| `status` | short text (`beta`, `preview`, `new`, `deprecated`, …) | none | a badge on the deck's index tile / list row; `beta`/`new`/`deprecated` are colour-coded |
| `version` | text (e.g. `v1.2.0`) | none | an outlined version badge on the index tile / list row |
| `footer` | text | none | small text in a corner of every slide; a slide's own `<!-- footer: … -->` overrides it, `<!-- footer: off -->` hides it (e.g. the title slide) |
| `footer-band` | `left \| center \| right` | none | a three-part footer across the bottom; `{slide}` and `{total}` become numbers. It replaces the single `footer`; `<!-- footer-band: … -->` changes one slide, and `off` hides it. On narrow and portrait screens the center line wraps below the outside labels. |
| `made-with` | `on`, `off` | `on` | the simple-ideas logo, a "Made with simple-ideas.org" link, at the left of the deck bar, beside the controls; `off` removes it. Pictures, films, thumbnails, handouts and print never show it. |
| `rail` | `on`, `off` | `off` | keep a slide navigator and Reset button beside the deck on wide landscape screens: a small picture of each slide at its last step, with its number and title. The rail hides on narrow or portrait displays, in print, and in audience/preview roles. The deck itself remains fluid. |
| `footer-position` | `bottom-right` (default), `bottom-left`, `bottom-center`, `top-right`, `top-left`, `top-center` (short: `br`, `bl`, `bc`, `tr`, `tl`, `tc`) | `bottom-right` | which corner the footer sits in |
| `watermark` | text, or an image path | none | a faint layer behind every slide — literal text (e.g. `Draft`) is drawn large and angled; an image path is inlined once and centred. In every document type too (labs, articles, guides, books, demos): a fixed layer over the page, on every printed page; a guide or book sets it once in `_nav.md`. |
| `watermark-opacity` | number `0`–`1` | `0.06` | how visible the watermark is |
| `labs-label` | text | `Now, let's do a Lab!` | the heading on every lab slide (see the `labs` directive) |
| `type` | `deck`, `lab` | `deck` | `lab` renders the file as a readable guide page instead of slides; see [Lab documents](#18-lab-documents). Anything else is a `si check` problem |
| `runbook` | path to a `.json` file | none | a command cheat-sheet shown in the **`si play` terminal drawer only** (never in a built deck); see §14 |
| `demos` | markdown files or folders, comma-separated | none | demo scripts shown in the **`si play` terminal drawer only**, with Copy / Run on every shell block; see §14 |
| `browser` | `Name=URL, …` | none | pages the presenter opens with **w** in floating browser windows over the slides (**`si play` only**); see §14 |
| `type` values | `deck`, `lab`, `article`, `guide`, `book`, `mindmap`, `architecture`, `status`, `screenplay`, `playscript` and other documented kinds | `deck` | `lab` §18, `article` §19, `guide` §20 (guide pages get it from `_nav.md`), `book` §21 (in `_nav.md` only), `mindmap` §24 (with `layout`, `lines`, `nodes`, `map-theme`, `watermark-position`), `architecture` §35, `status` (alias `status-board`) §36, `greeting` (alias `greeting-card`) §44, `screenplay` and `playscript` (`play` alias) §46. A type si does not know is a `si check` problem and the page renders as an article |
| `number` | `on`, `off` | `on` | architecture pages: number the `##` sections (§35) |
| `updated`, `meta`, `tiles` | a date; `- label: value \| tone` items; `- num: …; lbl: …; sub: …` items | none | status boards: the first pill, the pill row and the KPI tiles (§36) |
| `subtitle`, `edition` | text | none | books: the cover's subtitle and edition (§21) |
| `session`, `slides`, `duration` | text | none | demo scripts: the facts under the title; `duration: 14 min` is checked against the script's steps (§22) |
| `app`, `viewport`, `timeout`, `setup`, `voice` | URL or folder; WxH or phone, tablet, desktop; seconds; a shell command; engine:voice | none; desktop; 5s | web demos: `app:` turns a demo script into a script si runs against a web app (§27) |
| `setup`, `start`, `stop`, `cleanup` (each may repeat) | a command, or a source: `gist:ID@REV`, `github:owner/repo@REF/path`, `https://… · sha256 HEX` | none | a talk that sets up what it shows live: `si play` and `si serve` run `setup:` (must finish) and `start:` (keeps running, `· wait for "ready"`) in the order written before the first page, then `stop:`, the programs stopped, `cleanup:` when they quit; `si build` never runs them ([§14](#14-presenting-keys-touch-overview-print), A talk that sets itself up) |
| `files` | `path · sha256 HEX, …` | none | for a deck or a web demo opened from a pinned URL: the files beside it to fetch too (pictures, scripts, a theme), each relative to the URL and checked against its own fingerprint; ignored for a local file (§27, Scripts from anywhere) |
| `prepare`, `step`, `cleanup` | web demos: a command run once before the first feature (`step:` is its alias); a command run after every program stopped | none | §27, Before and after |
| `description` | text | none | documents: the lede under the title, the index tile subtitle and `<meta name="description">` (§19, §20) |
| `edit-url` | URL | none | guides: base of the "Edit this page" link (§20) |
| `header`, `footer-page` | `off` | on | a guide page without the guide's `_header.md` / `_footer.md` (§20) |
| `repo` | `OWNER/REPO`, a github.com URL, or a local clone folder | none | the default repo of `code:` and `diff:` (§13) |
| `voices` | `Name=voice, Name=voice` (`Ada=af_heart, Ravi=kokoro:am_michael`) | every speaker in `voice:` | auto-play in a deck with `speakers:`: each speaker's part in their own voice; a bare name is a voice of the deck's engine (§11, Auto-play) |
| `linkedin`, `tags`, `canonical`, `cover` | text; comma-separated tags; a URL; a picture | none | `si publish` (§26): the LinkedIn post text, dev.to / Hashnode tags, the article's original URL, the picture of a LinkedIn link post |
| `poster` | a picture beside the page, or `off` | the first slide (`<deck>.poster.jpg`) | a course video lesson's still (§28, Video lessons from a deck) |

An included module's own front matter is ignored; the including deck decides.

The generated `index.html` offers a **Tiles / List** toggle (top-right, remembered
per browser); list view is a table with Course, Status, Slides, Time and a PDF
column. `status`/`version` badges and the PDF column come from each deck's front
matter and `si build --pdf`. Building single files one after another into one
folder (`si build a.md -o out`, then `si build b.md -o out`) lists them all:
the index keeps the pages an earlier build listed while their HTML is still
there.
