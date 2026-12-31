package studio

import (
	"net/http"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// help is the one-line help the editor shows beside a completion: what the
// directive or front-matter key does, with its shape. RULES.md has the rest.
var help = map[string]string{
	// directives
	"include":     "splice another deck or section file, or a code file as a code block",
	"tabs":        "the code blocks that follow become tabs",
	"callout":     "a note on a code window line, right after the fence: LINE text at=dx,dy",
	"code":        "a file from git: a GitHub permalink, or repo= path= ref=",
	"diff":        "a commit or compare diff from git",
	"slides":      "documents: a deck's slides, live (path 2-4); a demo's front matter: its slides (6-9)",
	"alert":       "a dismissible band: text · info|ok|warn|crit · until=YYYY-MM-DD",
	"badge":       "a status pill: text · info|ok|warn|crit (a · part that is no kind stays text)",
	"logo":        "a logo lockup: [path/to/logo.svg] × Partner · alt=Brand (no image: the theme's logo); in _site.md: the site's logo, text or an image",
	"poll":        "a live poll the room answers on their phones (si play --audience): id · option · option … · multiple · hidden",
	"cloud":       "a word cloud of the room's short answers (si play --audience): id · hidden",
	"flashcard":   "a card of a flash card page: cards.md#3 · #2-4 · #1,3 · no # for all of them",
	"greeting":    "a greeting card (type: greeting): card.md; on a slide the next click opens it",
	"qr":          "a QR code for a link or text: https://… · caption=The slides · size=small|medium|large · dots · logo=path/mark.svg · ec=L|M|Q|H",
	"cards":       "the ### headings that follow become cards; span=2x2 features one, stagger=120ms reveals them on entry",
	"process":     "the following ### headings become a connected numbered sequence (2–6 steps; stagger=120ms reveals them on entry)",
	"stagger":     "reveal successive slide body blocks on entry: 0–1000ms, or off to stop",
	"arrange":     "lay the next list out as cards: fan, stairs, spiral, iso, zigzag, ring, flip, ripple, tunnel, fold, blinds or fall; add · one by one for a click per item",
	"accordion":   "the ### questions that follow, one open at a time",
	"modal":       "a dialog (id) up to <!-- end -->, opened by a link to #id",
	"end":         "ends a modal or a solution",
	"solution":    "a lab's answer up to <!-- end -->: folded behind Show the solution for learners, open in an instructor build",
	"check":       "a lab step's self-check: <!-- check: command · expect \"text\" · exit 0 · as \"what it checks\" -->; si play adds a ✓ Check button",
	"hint":        "a lab hint, folded until opened: <!-- hint: Folder names are case sensitive. -->",
	"open":        "a lab step opens a file in a tab: <!-- open: todo.txt -->",
	"shell":       "a lab step opens a shell tab, maybe running a command: <!-- shell: Logs · tail -f app.log -->",
	"carousel":    "the image paragraphs that follow slide one at a time (auto=6s)",
	"event":       "a countdown toast: YYYY-MM-DDTHH:MM text · Label → link",
	"embed":       "a document as a card, #section, full; a deck's slides; a guide folder",
	"layout":      "slide layout",
	"transition":  "slide transition (morph glides what two slides share; cube, flip, iris, wipe, shatter, depth, blinds, portal, glitch, stack; a length: cube 1.2s)",
	"id":          "name the next block so transition: morph matches it",
	"background":  "slide background: a colour, gradient, image or video",
	"footer":      "this slide's footer (off hides it)",
	"footer-band": "three-part footer: Brand | Section | {slide}/{total}, or off to hide it on this slide",
	"labs":        "make this a lab slide (comma-separated lab links)",
	"class":       "extra classes on the slide",
	"eyebrow":     "a small label above the slide heading",
	"svg":         "an animated SVG canvas: path and state words",
	"step":        "reveal the next block as one build step",
	"steps":       "reveal the next list item by item (steps: focus, deal, reorder, carousel)",
	"animate":     "a build animation for the next block: type, words, highlight, count, draw, decode, confetti; 3D: tilt, explode, flap, flyin, orbit",
	"column":      "start the next column",
	"image":       "size and place the next image (width=40% right …)",
	// front matter
	"title":             "the title (else the first # heading)",
	"type":              "deck, lab, article, guide, book, demo, site, page, architecture or status (alias status-board)",
	"theme":             "a built-in theme, a .css file or an https:// URL",
	"fonts":             "web fonts: heading=Fraunces:600, body=Inter:400;700, mono=…",
	"fonts-subset":      "character sets kept from a split web font (default latin, latin-ext): greek, cyrillic, vietnamese …",
	"description":       "the one-sentence lede and card text",
	"navigator":         "a site's menu: topbar, topbar-centred, mega or sidebar",
	"nav":               "the navigator of a course, guide, book or site: left, right, top or bottom · sticky · accordion, tabs or collapsed · numbered",
	"level":             "course: beginner, intermediate … on the course home",
	"instructor-demos":  "course: hide (default) or show-placeholder for the instructor demos in a learner build",
	"certificate":       "course: on adds a printable certificate to the completion page",
	"webhook":           "course: https://… (or relay) where the course sends its result events: lessons done, quiz scores, lab checks",
	"webhook-format":    "course: json (default), slack, teams, discord or xapi",
	"webhook-events":    "course: which events to send (default all): lesson.completed, quiz.submitted, lab.step.checked, demo.watched, course.completed",
	"webhook-token":     "course: json: a \"token\" in every event, to tell classes apart (not a secret)",
	"webhook-auth":      "course: xapi: the Authorization header for the learning record store",
	"webhook-learner":   "course: random (default) learner ids, or ask: the learner types a name",
	"webhook-consent":   "course: notice (default) or required: nothing is sent before the learner's OK",
	"webhook-notice":    "course: the text of the bar that says results are sent",
	"webhook-base":      "course: https://… where the course is published: event and xAPI activity ids under it",
	"pass":              "quiz: the pass mark, 70%",
	"minutes":           "lesson: its length in minutes (else estimated)",
	"prerequisites":     "course or lesson: what to know first (shown, not enforced)",
	"instructor":        "lesson: a note only the instructor build shows",
	"cta":               "a site's highlighted button: Label → page",
	"favicon":           "the browser tab icon: an image file (none by default)",
	"touch-icon":        "the home-screen icon (apple-touch-icon): an image file",
	"og-image":          "the link preview picture (og:image): an https:// URL",
	"watermark":         "a faint mark on every slide or page: text or an image",
	"runbook":           "the JSON cheat-sheet in the si play terminal",
	"demos":             "demo scripts for the si play ▶ Demos panel (files or folders)",
	"mode":              "pin light or dark",
	"accent":            "the accent colour",
	"aspect":            "aspect for overview cards and print pages",
	"made-with":         "off removes the small Made with simple-ideas.org link at the left of the deck controls",
	"typographer":       "on turns straight quotes into curly ones, -- and --- into dashes and ... into an ellipsis (Markdown pages)",
	"math":              "off makes $ only a dollar sign; on (default) draws $…$ and $$…$$ as MathML",
	"rail":              "on adds a numbered slide navigator and Reset on wide landscape screens; off hides it",
	"duration":          "a demo's planned length (minutes)",
	"session":           "a demo's session",
	"header":            "off leaves out _header.md",
	"footer-page":       "off leaves out _footer.md",
	"edit-url":          "base of the Edit this page link",
	"repo":              "the default repo for code: and diff:",
	"watermark-opacity": "watermark opacity (default 0.06)",
	"linkedin":          "si publish: the text of the LinkedIn post",
	"tags":              "si publish: comma-separated tags for dev.to and Hashnode",
	"canonical":         "si publish: the article's original URL",
	"cover":             "si publish: the picture of a LinkedIn link post (default: the article's first picture)",
	// mind maps (type: mindmap)
	"lines":              "mind map lines: curved, straight, orthogonal or tapered",
	"nodes":              "mind map topics: box, pill or underline",
	"map-theme":          "mind map look: auto (the theme), harbor, blueprint, ink or garden",
	"watermark-position": "a mind map watermark: corner or across",
	"view":               "a mind map in 2d or 3d (viewers can switch)",
	"camera":             "the 3D camera: iso or perspective",
	"kind":               "the 3D look: blocks (pills), bricks (studded bricks on a baseplate) or toy (cartoon shapes on an island)",
	"floors":             "3D: linked maps hover above their topic (on) or not (off)",
}

// values lists what a directive or key accepts, for completion after its colon.
var values = map[string][]string{
	"type":        deck.Types,
	"mode":        {"light", "dark"},
	"aspect":      deck.Aspects,
	"navigator":   {"topbar", "topbar-centred", "mega", "sidebar"},
	"cards":       {"2", "3", "4"},
	"process":     {"3", "4", "5"},
	"stagger":     {"120ms", "off"},
	"arrange":     {"fan", "stairs", "spiral", "iso", "zigzag", "ring", "flip", "ripple", "tunnel", "fold", "blinds", "fall", "fan · one by one"},
	"rail":        deck.OnOff,
	"typographer": deck.OnOff,
	"math":        deck.OnOff,
	"made-with":   deck.OnOff,
	"header":      {"off"},
	"footer":      {"off"},
	"fonts": {"heading=Fraunces:600", "body=Inter:400;700", "mono=JetBrains Mono", "body=bunny:Inter",
		"heading=fontshare:Satoshi:700", "mono=fontsource:Fira Code", "off"},
	"kinds":              {"info", "ok", "warn", "crit"}, // alert and badge, after a ·
	"lines":              deck.MapLines,
	"nodes":              deck.MapNodes,
	"map-theme":          deck.MapThemes,
	"watermark-position": deck.WatermarkPos,
	"view":               deck.MapViews,
	"camera":             deck.MapCameras,
	"kind":               deck.MapKinds,
	"floors":             deck.OnOff,
	"steps":              deck.StepModes,
	"animate":            deck.Animates,
}

// paths are the directives and keys whose value is a workspace path.
var paths = []string{"include", "svg", "embed", "slides", "code", "runbook", "demos", "logo", "watermark", "theme", "favicon", "touch-icon"}

func (a *api) rules(w http.ResponseWriter, r *http.Request) {
	v := map[string][]string{"theme": assets.ThemeNames()}
	for k, l := range values {
		v[k] = l
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"directives":  deck.Directives,
		"layouts":     deck.Layouts,
		"transitions": deck.Transitions,
		"metaKeys":    deck.MetaKeys,
		"help":        help,
		"values":      v,
		"paths":       paths,
	})
}
