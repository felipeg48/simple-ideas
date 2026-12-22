package docsite

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/examples"
)

// A feature page shows one kind of si document: what it is for, the example
// running live, the Markdown behind it (read from examples/, so the page
// cannot drift from the files si ships), its key options, the commands and
// the rules pages that cover it.
type feature struct {
	Slug, Title, Lede, What string
	Live                    func() string // the live part, relative to features/
	Open                    string        // the whole example, built in the site
	Source                  string        // the example file whose Markdown is shown
	Lines                   int           // how much of it (0: all)
	Options                 [][2]string
	Commands                string
	Rules                   []string // RULES.md section numbers
}

// Features are the main kinds of document, in the order the site lists them.
var Features = []feature{
	// decks: hand-written, docs/site/features/decks.md (a visual page)
	{Slug: "screenplays", Title: "Screenplays",
		Lede: "Film and television scenes with character cues, dialogue, action and transitions in a printable manuscript.",
		What: "A screenplay is a Markdown file with `type: screenplay`. Write scene headings with `##`, a character cue with `@NAME`, dialogue on the lines below, and transitions with `>`. The page carries Courier Prime in its self-contained HTML and prints on US Letter paper.",
		Live: func() string { return "<!-- embed: ../live/screenplay/last-bus.md full -->" }, Open: "../live/screenplay/last-bus.md",
		Source: "screenplay/last-bus.md",
		Options: [][2]string{
			{"`type: screenplay`", "film or television script layout"},
			{"`## INT. KITCHEN - DAWN`", "scene heading"},
			{"`@NORA`", "character cue followed by dialogue"},
			{"`(quietly)`", "parenthetical within a speaker turn"},
			{"`> CUT TO:`", "transition"},
		},
		Commands: "si new film --type screenplay\nsi check film.md\nsi build film.md --pdf",
		Rules:    []string{"46"}},
	{Slug: "playscripts", Title: "Stage plays",
		Lede: "Acts, scenes, dialogue and stage directions in a modern or traditional printable layout.",
		What: "A stage play is a Markdown file with `type: playscript` (or `type: play`). Use `##` for acts, `###` for scenes, `@NAME` for character cues and brackets for stage directions. Choose `script-format: traditional` for centered cues or `modern` for left-aligned cues. Courier Prime is included in the HTML and PDF.",
		Live: func() string { return "<!-- embed: ../live/playscript/last-bus.md full -->" }, Open: "../live/playscript/last-bus.md",
		Source: "playscript/last-bus.md",
		Options: [][2]string{
			{"`type: playscript`", "stage-play layout (`play` is an alias)"},
			{"`script-format: traditional`", "centered character cues; `modern` is left-aligned"},
			{"`## Act One` `### Scene One`", "act and scene headings"},
			{"`[The bus approaches.]`", "stage direction"},
		},
		Commands: "si new stage --type playscript\nsi check stage.md\nsi build stage.md --pdf",
		Rules:    []string{"46"}},
	{Slug: "articles", Title: "Articles",
		Lede: "One readable page: a header, a table of contents, code with copy buttons, callouts, mind maps and code windows in the text.",
		What: "An article is a Markdown file with `type: article`. It reads like a blog post, prints well, publishes to LinkedIn, dev.to or Hashnode with `si publish`, and can hold anything a slide can: canvases, mind maps, code shows.",
		Live: func() string { return "<!-- embed: ../live/article/retry.md full -->" }, Open: "../live/article/retry.md",
		Source: "article/retry.md", Lines: 40,
		Options: [][2]string{
			{"`type: article`", "a page with a header, a lede and a table of contents"},
			{"`description:`", "the lede under the title, and the search snippet"},
			{"`> [!TIP]`", "callouts: note, tip, important, warning, caution"},
			{"`cover:` `tags:`", "the picture and tags `si publish` sends"},
		},
		Commands: "si new post --type article\nsi play post.md --open\nsi build post.md\nsi publish post.md --to devto     # a dry run until you add --yes",
		Rules:    []string{"19", "13", "26"}},
	{Slug: "guides", Title: "Tutorials and guides",
		Lede: "A folder of pages with a sidebar, steps you can tick, a runbook of commands, and AsciiDoc pages next to Markdown ones.",
		What: "A guide is a folder with a `_nav.md`: its list is the sidebar, every page gets a breadcrumb and a pager, and a `## Step 3:` heading becomes a numbered step. Pages can be Markdown or AsciiDoc (`.adoc`); both feed the same renderer.",
		Live: func() string { return "<!-- embed: ../live/guide/ -->" }, Open: "../live/guide/",
		Source: "guide/_nav.md",
		Options: [][2]string{
			{"`_nav.md`", "the sidebar: a nested list of pages and sections"},
			{"`## Step 1: …`", "numbered steps with a badge"},
			{"`_header.md` `_footer.md`", "shared header and footer"},
			{"`.adoc` pages", "AsciiDoc pages in the same guide"},
			{"`nav:`", "the menu left, right, top or bottom · accordion, collapsed, numbered"},
		},
		Commands: "si new tutorial --type guide\nsi play tutorial/ --open\nsi build tutorial/",
		Rules:    []string{"20", "18", "12"}},
	{Slug: "mindmaps", Title: "Mind maps",
		Lede: "A nested list becomes a map you can fold, search and fly into: 2D or 3D, with linked maps one click away.",
		What: "A mind map is a Markdown list under a `# Title`, as a page (`type: mindmap`) or a ```` ```mindmap ```` fence anywhere. A topic written `→ payments.md` opens that map with a zoom; `view: 3d` builds the same list in blocks, bricks or toy shapes.",
		Live: func() string {
			return mapFence("mindmap/warehouse.md", "") + "\n\n" + mapFence("mindmap/thursday.md", "") + "\n\n" + mapFence("mindmap/payments.md", "")
		},
		Open:   "../live/mindmap/thursday.md",
		Source: "mindmap/thursday.md",
		Options: [][2]string{
			{"`layout:`", "map, right, org, radial"},
			{"`lines:`", "curved, straight, orthogonal, tapered"},
			{"`view: 3d` `kind:`", "blocks, bricks or toy, iso or perspective camera"},
			{"`→ other.md`", "a linked map: drill-down, inlined in the page"},
			{"`[!sticky]` ```` ```go ````", "sticky notes and code topics"},
		},
		Commands: "si new ideas --type mindmap\nsi --web .                       # the Studio's Map view: Tab, Enter, drag\nsi build ideas.md --svg --png --pdf --mp4   # view: 3d: PNG/PDF of the 3D view\nsi mindmap import notes.opml     # also FreeMind, XMind, Mermaid\nsi mindmap export ideas.md --to xmind8   # also opml, freemind, xmind, mermaid",
		Rules:    []string{"24"}},
	{Slug: "timelines", Title: "Timelines",
		Lede: "Eras, dates, pictures and sources on one 16:9 page: an infographic you can present, print and check against a rubric.",
		What: "A timeline is a page with `type: timeline`: `## Era` headings give the colour bands, `### date · title` lines the milestones, each with a short description and a picture medallion. Landscape it is a slide (one era per click, a teleprompter script in `Notes:`); portrait it is a scrolling poster; a ```` ```timeline ```` fence puts one in any slide or page.",
		Live: func() string { return "<!-- embed: ../live/timeline/timeline.md -->" }, Open: "../live/timeline/timeline.md",
		Source: "timeline/timeline.md", Lines: 40,
		Options: [][2]string{
			{"`layout:`", "snake (rows; 30 milestones fit 16:9), line, vertical, eras (a column per era), cards (picture cards on a dated rail)"},
			{"`orientation:`", "landscape (a slide), portrait (a poster)"},
			{"`## Era · color=#hex`", "an era's band; without it, a palette from the theme"},
			{"`![caption](pic \"credit\")`", "a picture, local or https://, inlined at build"},
			{"`require: 20 dates, 15 images`", "a rubric si check verifies"},
		},
		Commands: "si new history --type timeline\nsi play history/timeline.md --open\nsi check history/timeline.md      # counts, order, rubric\nsi build history/timeline.md --png --pdf --svg",
		Rules:    []string{"29"}},
	{Slug: "infographics", Title: "Infographics",
		Lede: "One page of numbers that tell a story: big stats, before and after, steps, flows, quotes and charts drawn to scale, as a slide, a poster or an animation that builds itself.",
		What: "An infographic is a Markdown file with `type: infographic`: every `## heading · kind` is a block of a bento grid, and a Markdown table of numbers becomes a bar, donut, line or progress chart. A landscape one is a 16:9 slide you present with `si play`, one block per click; a portrait one is a tall poster. A block's text shrinks to fit it. Both export to PNG, PDF and SVG. With `animate: build` it builds itself: numbers count up, charts grow, a `flow` block of `A -> B` paths draws its boxes and arrows and sends packets along them; `aspect: phone` (or story, portrait, square, 1080x1350) makes an exact frame, and `si build --gif --mp4` films it.",
		Live: func() string {
			return "![An animated infographic: how a message travels through a broker, building itself](img/infographics/broker-flow.gif)\n\n<!-- embed: ../live/infographic/broker-flow.md -->\n\n<!-- embed: ../live/infographic/checkout.md -->\n\n<!-- embed: ../live/infographic/algorithms.md full -->"
		},
		Open:   "../live/infographic/checkout.md",
		Source: "infographic/checkout.md",
		Options: [][2]string{
			{"`## 2.4 s · stat`", "a big number; also compare, steps, quote, icons, list, text, image, sources"},
			{"`· chart=`", "bar, donut, line, progress, drawn from the block's table"},
			{"`· wide` `· tall` `· accent`", "two columns, two rows, the accent colour"},
			{"`orientation:` `aspect:`", "landscape (a slide) or portrait (a poster) · 16:9, 4:3, 9:16, a4; exact frames: phone, story, portrait, square, landscape, 1080x1350"},
			{"`animate:` `duration:`", "build (once) or loop · 12s; per block `· enter=fade|rise|grow|count · at=3s`"},
			{"`## The path · flow`", "boxes and numbered arrows from `A -[label]-> B` paths, drawn and travelled by packets"},
			{"`layout:`", "grid (bento), columns, flow"},
		},
		Commands: "si new poster --type infographic\nsi play poster.md --open\nsi build poster.md --png --pdf --svg    # --scale 3 for print\nsi build flow.md --gif --mp4 --size phone,square",
		Rules:    []string{"30"}},
	{Slug: "architecture", Title: "Architecture pages",
		Lede: "A design document from one Markdown file: numbered sections, cards, a flow diagram, notes, a table and the phases, in the theme, light and dark.",
		What: "An architecture page is a Markdown file with `type: architecture`. Each `## section` is numbered and its first paragraph is its lead; a list of `` `tag` **Title** — body `` items is a grid of cards, a quote a note, a ```` ```flow ```` fence a stage diagram, `**Name** — what` lines a definition list and the ordered list of a Phases section a row of phase cards with the current one marked `(now)`.",
		Live: func() string { return "<!-- embed: ../live/architecture/labs.md full -->" }, Open: "../live/architecture/labs.md",
		Source: "architecture/labs.md",
		Options: [][2]string{
			{"`type: architecture`", "numbered sections, leads, cards, notes, phases"},
			{"`subtitle:`", "the line under the title"},
			{"`number: off`", "sections without numbers"},
			{"`` - `tag` **Title** — body ``", "a card; every item of the list must read that way"},
			{"```` ```flow ````", "the stage fence: boxes, arrows, a travelling dot"},
		},
		Commands: "si new design --type architecture\nsi serve design.md --open\nsi build design.md --pdf",
		Rules:    []string{"35"}},
	{Slug: "design", Title: "Design pages",
		Lede: "A design spec from one Markdown or AsciiDoc file: a status line and chips over the title, dark code, the source beside the drawing it makes, an image's layers, numbered steps, a file tree and a console, in the theme, light and dark.",
		What: "A design page is a file with `type: design`. `status:`, `description:` and `tags:` make the header; each `## section` sits under a rule with its first paragraph as its lead; a code fence followed at once by a diagram, chart or flow becomes a pair, the source on the left and the drawing on the right; ```` ```layers ````, ```` ```steps ````, ```` ```tree ```` and ```` ```console ```` draw a stack, numbered steps, a file tree and a terminal; `> [!WARNING]` and `> [!IMPORTANT]` are the notes. Space Grotesk, Inter and JetBrains Mono ship with si, so the page looks the same offline.",
		Live: func() string { return "<!-- embed: ../live/design/container.md full -->" }, Open: "../live/design/container.md",
		Source: "design/container.md",
		Options: [][2]string{
			{"`type: design`", "the header, leads, pairs, dark code, the design fences"},
			{"`status:` `tags:`", "the line over the title; the chips"},
			{"a code fence, then a diagram fence", "a pair: the source beside the drawing"},
			{"```` ```layers ```` `Name · size · note · ok`", "an image's layers, top first"},
			{"```` ```steps ```` ``Title · `command` · text``", "numbered steps; `- ` for one without a number"},
			{"```` ```tree ```` ```` ```console ````", "a file tree (`*` `+` `~` marks, `# notes`); a terminal (`$` `#` `>` `!`)"},
		},
		Commands: "si new spec --type design\nsi serve spec.md --open\nsi --export example --type design   # Markdown and AsciiDoc\nsi build spec.md --pdf",
		Rules:    []string{"42"}},
	{Slug: "status", Title: "Status boards",
		Lede: "A project status board from a checklist: pills, KPI tiles, the overall progress and one card per area with Done, Missing and Improve, every bar counted from the lists.",
		What: "A status board is a Markdown file with `type: status`. `meta:` and `tiles:` in the front matter give the pill row and the tiles; each `## Area` with `### Done`, `### Missing` and `### Improve` lists is a card with its own bar; `## Shipped` is the chips row. % done is done ÷ (done + missing), computed when the page is built, so it cannot drift; trailing code spans mark priorities (`P0`), badges (`partial`, `gated`, `improvement`) and a version · hash.",
		Live: func() string { return "<!-- embed: ../live/status/labs.md full -->" }, Open: "../live/status/labs.md",
		Source: "status/labs.md",
		Options: [][2]string{
			{"`type: status`", "also `status-board`"},
			{"`meta:` `- label: value | ok`", "a pill: ok, warn or plain"},
			{"`tiles:` `- num: …; lbl: …; sub: …`", "a tile; `gate:` for the highlight tile; `{open}`, `{pct}`, `{done}` … are the board's own numbers"},
			{"`### Done` `### Missing` `### Improve`", "an area's columns"},
			{"`` `P0` `` `` `partial` `` `` `improvement` ``", "a priority, an in-progress badge, a shipped improvement"},
		},
		Commands: "si new board --type status\nsi serve board.md --open\nsi check board.md     # unknown columns, stray items\nsi build board.md --pdf",
		Rules:    []string{"36"}},
	{Slug: "video", Title: "Video edits",
		Lede: "The finishing touches of a recording, written beside it: callouts in your theme, a blurred password, a pause, a zoom, a cut, new narration, a feature filmed again.",
		What: "A video edit is a Markdown file with `type: video`: `source:` the recording, then one line per touch, `- 1:34 · bubble \"Log in\" · to 820,410`. Every time is the source's, so editing one line never moves another. Callouts (titles, text, speech bubbles, arrows, boxes, spotlights, keys, badges, lower thirds) are drawn in the theme; blur and pixelate really remove the pixels; the camera zooms and pans; cuts, freezes, speed, replaced and inserted clips and cards change the timeline; `say`, `music` and `captions on` (or `captions words`, the word being said marked) change the sound; `refilm feature` runs one feature of the demo script again and splices the new take in. A callout can move along a path. `si play` previews it live over the source; in the Studio's Video view you drag callouts into place and press ⌘B; `si build` writes the video, and `--with highlight` a reel of the lines you marked.",
		Live: func() string {
			return "![A finished recording: a bubble points at the open order](img/video/bubble.jpg)\n\n![The same recording zoomed on the total, a thought bubble on gift wrap and the total underlined](img/video/edit.jpg)"
		},
		Open:   "../live/video/shop.mp4",
		Source: "video/edit.md",
		Options: [][2]string{
			{"`- 1:34 · bubble \"…\" · to 820,410`", "a line: a source time, an action, its options; ranges `1:36–1:46`, `end`, `at said \"words\"`, `at chapter \"Name\" + 2s`"},
			{"`cut` `trim start` `freeze 2s` `speed 2x`", "edit the timeline; `replace with`, `insert clip|image|card`, `mute`; `· fade|dissolve|wipe|slide`"},
			{"`title` `text` `bubble` `arrow` `box` `spotlight` `keys` `badge` `lower-third`", "callouts in the theme; `· pop|fade|slide-in|type`, `· 3s`, `· at top-right`"},
			{"`blur RECT` `pixelate RECT`", "hide a place: the pixels are gone"},
			{"`zoom to RECT` `pan to` `zoom out`", "the camera, eased"},
			{"`· to 100,200 → 400,300 over 2s` `· path A B C`", "a moving callout or blur: a bubble's tail, an arrow's head, a text, a rectangle (its size too: `→ 400,300 300x90`)"},
			{"`captions words` `· highlight`", "the word being said marked; the lines `--with highlight` joins into a reel"},
			{"`say \"…\" · duck 30%` `music` `captions on` `refilm feature \"Name\"`", "new narration, music, captions moved by the edits, a feature filmed again"},
		},
		Commands: "si check edit.md\nsi play edit.md --open\nsi build edit.md --with captions,vertical,highlight\nsi --web .            # the Video view: drag callouts, ⌘B",
		Rules:    []string{"32"}},
	{Slug: "books", Title: "Books",
		Lede: "A reference with numbered chapters, figures and tables, an index, a glossary, PDFs and an audiobook from the written content.",
		What: "A book is a folder whose `_nav.md` says `type: book`: chapters become numbered, figures and tables get numbers you can cross-reference, and `((term))` builds the index. Print the whole volume, selected chapters, or one PDF per chapter, each with contents and page numbers for what it includes. Or use `--audio` for a chapter-indexed M4B narrated from the book's text; `--chapters` and `--split-chapters` work for audio too.",
		Live: func() string { return "<!-- embed: ../live/book/ -->" }, Open: "../live/book/",
		Source: "book/01-journey.md",
		Options: [][2]string{
			{"`type: book`", "in `_nav.md`: chapters, numbering, a cover"},
			{"`((term))`", "an index entry"},
			{"`[](#fig-…)`", "a numbered cross-reference"},
			{"`a-glossary.md`", "appendices with letters"},
			{"`--audio` `--voice`", "an M4B audiobook voiced from headings and prose"},
			{"`--chapters A,B` `A..B`", "one PDF or M4B of selected chapters, in book order"},
			{"`--split-chapters`", "one PDF or M4B per chapter"},
		},
		Commands: "si new manual --type book\nsi play manual/ --open\nsi build manual/ --pdf\nsi build manual/ --pdf --chapters 01..03\nsi build manual/ --audio --voice kokoro:af_heart\nsi build manual/ --audio --chapters 01..03\nsi build manual/ --audio --split-chapters",
		Rules:    []string{"21"}},
	{Slug: "courses", Title: "Courses",
		Lede: "Readings, slides that present themselves, videos, labs, instructor demos and quizzes, in modules, with progress and a certificate.",
		What: "A course is a folder with a `_course.md`: its top-level items are modules, the links under them lessons, and each lesson's kind comes from what it links to. `si build` makes a website bundle with a home page and Continue; the learner's progress stays in their browser. `--instructor` builds the instructor's edition with the demos, the teleprompter and the lab solutions. `--scorm` packs it for any learning platform, `--pdf` prints a workbook (or, for the instructor, a guide), and `si publish --to skilljar` sends it to SkillJar. With `webhook:` the course tells your team how the class is doing (Slack, Teams, Discord, JSON or xAPI), lab steps can check themselves, and `si serve --class` shows the trainer the class live: learners by lessons, who is stuck, the quiz questions most got wrong, CSV.",
		Live: func() string { return "<!-- embed: ../live/course/ -->" }, Open: "../live/course/",
		Source: "course/_course.md",
		Options: [][2]string{
			{"`_course.md`", "modules, then lessons: a page, a deck, a `.mp4`, a lab, a demo, a quiz"},
			{"`· kind=video · pdf · handout · slides`", "a deck lesson as its narrated video with captions, a Download the slides (PDF) button, the handout, a link to the slides"},
			{"`nav:`", "left, right, top, bottom · sticky · accordion, collapsed (guides, books and sites too)"},
			{"`type: quiz` `pass: 70%`", "questions, `- [x]` right answers, `> Explanation:`"},
			{"`<!-- solution -->`", "a lab's answer, folded for learners"},
			{"`<!-- check: cmd · expect \"text\" -->`", "a lab step that checks itself: Run this to check, and a ✓ Check button in si play"},
			{"`webhook:` `webhook-format:`", "results to your team: lessons done, quiz scores, lab checks, videos watched, as JSON, Slack, Teams, Discord or xAPI"},
			{"`webhook-consent:` `webhook-learner:`", "required: nothing sent before the learner's OK; ask: the learner types a name"},
			{"`si serve --class`", "the live class view at /_si/class: learners by lessons, who's stuck, per-lesson and per-question summaries, live, CSV; events kept in .si/class/"},
			{"`instructor-demos:` `certificate:`", "show-placeholder for demos; on for a printable certificate"},
			{"`--scorm` `--scorm=single`", "a SCORM 1.2 zip for any LMS: one SCO per lesson, or one for the course"},
			{"`--pdf`", "the learner workbook; with `--instructor` the instructor guide"},
			{"`si publish --to skilljar`", "sections, HTML, video and SCORM lessons, updated in place; `--domain` publishes it there"},
			{"`si skilljar list|get|publish|unpublish|rm`", "see and manage the courses in Skilljar from CI; writes need `--yes`"},
		},
		Commands: "si new web-course --type course\nsi serve web-course/ --open        # the learner's course\nsi serve web-course/ --class --addr 0.0.0.0:8000   # a class: the live class view\nsi play web-course/                # the instructor's\nsi build web-course/ -o html/ --zip\nsi build web-course/ -o teach/ --instructor\nsi build web-course/ -o html/ --scorm --pdf\nsi publish web-course/ --to skilljar --yes",
		Rules:    []string{"28", "20"}},
	{Slug: "flashcards", Title: "Flash cards",
		Lede: "A page of cards to study with spaced repetition, the same cards turning on a slide, printed double-sided, or filmed as a reel.",
		What: "A flash card page is a Markdown file with `type: flashcard`: each `##` heading is a card's front, a `?` line starts its back, and `{{gap}}` makes a fill-in card. The page studies them with spaced repetition (the ones you missed come back first), in a grid or one at a time, with shuffle, a pomodoro and Read aloud. On a slide the same cards turn as build steps, and `guess=` asks the room first.",
		Live: func() string { return "<!-- embed: ../live/flashcard/timeouts.md full -->" }, Open: "../live/flashcard/timeouts.md",
		Source: "flashcard/timeouts.md", Lines: 40,
		Options: [][2]string{
			{"`type: flashcard`", "a study page: spaced repetition, grid, shuffle, progress kept in the browser"},
			{"`## Front` `?` back", "a card; `{{gap}}` in the front makes a fill-in card"},
			{"`· look= · tag= · guess=A\\|B\\|C`", "per card: lined, grid, tile, sticky, chalk, blueprint · a label · a poll before the turn"},
			{"`pomodoro: 25/5` `shuffle:`", "a study timer; the order of the cards"},
			{"```` ```flashcard ```` `<!-- flashcard: file.md#3 -->`", "cards on a slide or in any page, each turn a build step"},
			{"`<!-- svg: file +words -->`", "a picture or an animated canvas on a card"},
		},
		Commands: "si play timeouts.md --open\nsi play timeouts.md --terminal        # study in the terminal\nsi build timeouts.md --pdf            # fronts, then backs, for double-sided print\nsi build timeouts.md --mp4 --size story\nsi flashcard from talk.md             # draft a card per slide from its Points:\nsi flashcard export timeouts.md       # Anki notes in plain text\nsi flashcard import notes.txt",
		Rules:    []string{"41"}},
	{Slug: "tasks", Title: "Task lists",
		Lede: "A task list in plain Markdown, kept from the command line with si task: projects, priorities, due dates and a timer, drawn as boards and tables.",
		What: "A task list is a Markdown file with `type: task`: a task is a checklist line with a number, a project a `##` heading with its number, and every detail a ` · ` piece on the line (priority, who, due, estimate, time spent, tags). It reads well on GitHub and diffs cleanly in git. `si task` adds, edits, times and closes tasks without touching any other line; `si task list` prints the open ones in colour in the terminal, or writes the page, a kanban or gantt fence for a deck, Markdown, AsciiDoc or JSON. `si play` and `si build` draw the file as a page: a summary, then per project a board (To do, Doing, Done) and a table with late dates marked.",
		Live: func() string { return "<!-- embed: ../live/task/tasks.md full -->" }, Open: "../live/task/tasks.md",
		Source: "task/tasks.md",
		Options: [][2]string{
			{"`type: task`", "also `tasks`: the file is drawn as a page of boards and tables"},
			{"`- [ ] #N text`", "a task; `[x]` is done; tasks above the first project are the Inbox"},
			{"`## Name · project N`", "a project"},
			{"`· high · doing · @who`", "priority (high, medium, low), in progress, who has it"},
			{"`· due 2026-12-08 · est 4h · spent 1h45m`", "a due date (late ones marked), an estimate, the time logged"},
			{"`· started … · done … · added … · #tag`", "a running timer, the day it was done and added, tags"},
		},
		Commands: "si task add \"Receipts in Spanish\" --project 1 --priority low\nsi task add project \"Warehouse\"\nsi task modify \"Receipts in Spanish and Portuguese\" --task 4 --due tomorrow\nsi task start 3                    # the timer; si task stop adds the time\nsi task done 3\nsi task list                       # the open tasks by project, in colour\nsi task list --output html --open  # the page of boards and tables\nsi task list --output kanban       # a kanban fence to paste into a deck; also gantt, md, adoc, json",
		Rules:    []string{"40", "38"}},
	{Slug: "greetings", Title: "Greeting cards",
		Lede: "Holiday, birthday and thank-you cards from a few lines of Markdown: eleven occasion looks, each with its own colours, face, drawing and motion, that open on a click, print on A5 or fold from A4, and go on a slide.",
		What: "A greeting card is a Markdown file with `type: greeting`: `## Front`, `## Inside`, and optionally `## Left` and `## Back`, with `to:` and `from:` in the front matter. `occasion:` picks the look: snow for Christmas, bats crossing the moon for Halloween, confetti for a birthday, fireworks at midnight for the New Year, falling leaves for a thank-you, petals for a wedding, twinkling stars for a new baby, rising gold for a graduation. The faces are inlined, so the card works offline. On its own page the card opens on a click; on a slide opening it is a build step; `si build --pdf` prints it flat on A5 sheets or as an A4 sheet you fold.",
		Live: func() string {
			return "<!-- embed: ../live/greeting/christmas.md full -->\n\nThe other ten looks, live: [Hollow, Halloween](../live/greeting/halloween.md) · [Confetti, a birthday](../live/greeting/birthday.md) · [Midnight, New Year](../live/greeting/new-year.md) · [Harvest, thanks](../live/greeting/thanks.md) · [Linen, a wedding](../live/greeting/wedding.md) · [Cloud, a new baby](../live/greeting/baby.md) · [Laurel, a graduation](../live/greeting/graduation.md) · [Rose, Valentine's Day](../live/greeting/valentine.md) · [Sunny, get well](../live/greeting/get-well.md) · [Harbour, a farewell](../live/greeting/farewell.md)"
		}, Open: "../live/greeting/christmas.md",
		Source: "greeting/christmas.md",
		Options: [][2]string{
			{"`type: greeting`", "a card on its own page; it opens on a click"},
			{"`occasion:`", "christmas, halloween, birthday, new-year, thanks, wedding, baby, graduation, valentine, get-well, farewell, or none for the theme's colours"},
			{"`photo:` `message:`", "a picture on the front; a QR code to a video message inside"},
			{"`--for names.csv`", "a card per line of a CSV file (to, from, occasion, photo, message, name)"},
			{"`--png` `--mp4` `--gif`", "the front and the inside as pictures, a film of the card opening, for a post (`--size square` or `story`)"},
			{"`to:` `from:`", "the To line over the front, the signature inside"},
			{"`## Front` `## Inside` `## Left` `## Back`", "the parts; the left page has the occasion's drawing and word unless you write it; the back only prints"},
			{"`print: fold` `--pdf=fold`", "an A4 sheet folded across instead of A5 sheets"},
			{"`<!-- greeting: card.md -->`", "the card on a slide (opening it is a build step) or in any page"},
		},
		Commands: "si new holidays --type greeting\nsi play holidays.md --open\nsi build holidays.md --pdf          # pdfs/holidays.pdf: front, inside, back on A5\nsi build holidays.md --pdf=fold     # one A4 sheet, printed both sides, folded\nsi build holidays.md --png --mp4    # pictures and a film for a post\nsi build holidays.md --for team.csv # a card per person\nsi --export example --type greeting # the eleven cards",
		Rules:    []string{"44"}},
	{Slug: "code", Title: "Code windows and shows",
		Lede: "Code in a macOS, Windows or terminal window, with callouts you place by hand and lines that glide from one step to the next.",
		What: "Any code fence becomes a window with `window=mac`. Fences that share an `id=` become one show: the lines that stay glide to their new place, new ones fade in. On a slide each step is a click; in a page it gets ← → and Play.",
		Live: func() string { return "<!-- embed: ../live/code/retry.md full -->" }, Open: "../live/code/retry.md",
		Source: "code/retry.md", Lines: 60,
		Options: [][2]string{
			{"`window=`", "mac, windows, terminal, none"},
			{"`theme=` `backdrop=`", "night, paper, dusk · dusk, ocean, mint, graphite"},
			{"`numbers` `hl=4,9`", "line numbers, highlighted lines"},
			{"`id=retry` `transition=`", "a show: morph, fade, slide"},
			{"`<!-- callout: 9 text at=60,30 -->`", "a numbered note placed by hand"},
			{"`<!-- include: compose.yaml window=mac -->`", "a real file in the window, every option; `as=cat` for a script"},
		},
		Commands: "si --web .                       # the Studio's Window view\nsi code retry.md --png --scale 2\nsi code retry.md --gif --mp4",
		Rules:    []string{"25", "13"}},
}

// writeFeatures writes features/<slug>.md for every feature.
func writeFeatures(write func(rel, text string) error, refs map[string]Section) error {
	for _, f := range Features {
		src, err := fs.ReadFile(examples.FS, f.Source)
		if err != nil {
			return fmt.Errorf("feature %s: %w", f.Slug, err)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "---\ntitle: %s\ndescription: %s\n---\n\n# %s\n\n%s\n\n", f.Title, f.Lede, f.Title, f.What)
		b.WriteString(tour(f.Slug))
		fmt.Fprintf(&b, "\n## Try it live\n\n%s\n\n[Open the whole example](%s)\n\n", f.Live(), f.Open)
		fmt.Fprintf(&b, "## The Markdown behind it\n\n`examples/%s`%s:\n\n%s\n\n", f.Source, partOf(f.Lines, string(src)), withAdoc(fence("markdown", excerpt(string(src), f.Lines)), nil))
		b.WriteString("## Key options\n\n| Write | What it does |\n|---|---|\n")
		for _, o := range f.Options {
			fmt.Fprintf(&b, "| %s | %s |\n", o[0], o[1])
		}
		fmt.Fprintf(&b, "\n## Commands\n\n%s\n\n%s\n## The rules\n\n", fence("bash", f.Commands), depsSection(featureDeps[f.Slug]))
		for _, n := range f.Rules {
			if s, ok := refs[n]; ok {
				fmt.Fprintf(&b, "- [%s. %s](../rules/%s.md)\n", s.N, s.Title, s.Slug)
			}
		}
		if err := write("features/"+f.Slug+".md", b.String()); err != nil {
			return err
		}
	}
	return nil
}

func partOf(lines int, src string) string {
	if lines > 0 && strings.Count(src, "\n") > lines {
		return fmt.Sprintf(", its first %d lines", lines)
	}
	return ""
}

func excerpt(src string, lines int) string {
	ls := strings.Split(strings.TrimRight(src, "\n"), "\n")
	if lines > 0 && len(ls) > lines {
		ls = append(ls[:lines], "…")
	}
	return strings.Join(ls, "\n")
}

// fence wraps text in a code fence longer than any backtick run inside it.
func fence(lang, text string) string {
	n := 3
	for _, m := range regexp.MustCompile("`+").FindAllString(text, -1) {
		n = max(n, len(m)+1)
	}
	t := strings.Repeat("`", n)
	return t + lang + "\n" + text + "\n" + t
}

var (
	fmKeyRE    = regexp.MustCompile(`(?m)^(layout|lines|nodes|map-theme|view|camera|floors|kind|flow):\s*(\S+)\s*$`)
	mapLinkRE  = regexp.MustCompile(`→\s*(slides:\s*)?([^\s#{][^\s{]*)`)
	mapImageRE = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
)

// mapFence turns an example mind map page into a ```mindmap fence for a
// feature page: its front matter options on the fence line, its relative
// links and pictures rebased from examples/<dir> to features/.
func mapFence(file, extra string) string {
	raw, _ := fs.ReadFile(examples.FS, file)
	text := string(raw)
	fm, body := "", text
	if strings.HasPrefix(text, "---\n") {
		if end := strings.Index(text[4:], "\n---\n"); end >= 0 {
			fm, body = text[4:4+end], text[4+end+5:]
		}
	}
	var opts []string
	for _, m := range fmKeyRE.FindAllStringSubmatch(fm, -1) {
		k := m[1]
		if k == "map-theme" {
			k = "theme"
		}
		opts = append(opts, k+"="+m[2])
	}
	if extra != "" {
		opts = append(opts, extra)
	}
	base := "../live/" + path.Dir(file)
	rebase := func(p string) string {
		if strings.Contains(p, "://") || strings.HasPrefix(p, "#") {
			return p
		}
		return path.Join(base, p)
	}
	body = mapLinkRE.ReplaceAllStringFunc(body, func(s string) string {
		m := mapLinkRE.FindStringSubmatch(s)
		return "→ " + m[1] + rebase(m[2])
	})
	body = mapImageRE.ReplaceAllStringFunc(body, func(s string) string {
		m := mapImageRE.FindStringSubmatch(s)
		return "![" + m[1] + "](" + rebase(m[2]) + ")"
	})
	return fence("mindmap "+strings.Join(opts, " "), strings.TrimSpace(body))
}
