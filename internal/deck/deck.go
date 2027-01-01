// Package deck parses a markdown slide deck into a model: front matter,
// slides, speaker notes, includes and per-slide directives. It does not
// render HTML; internal/render does that.
package deck

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/music"
	"github.com/felipeg48/simple-ideas/internal/tasks"
)

// Kind is the role of a slide in the deck.
type Kind string

// Slide kinds. The first `# H1` is the title slide; a later `# H1` (for
// example the first line of an included module) is a section slide; a deck
// that ends on a `# H1` closes with a closing slide.
const (
	KindTitle   Kind = "title"
	KindSection Kind = "section"
	KindClosing Kind = "closing"
	KindContent Kind = "content"
	// KindDocument is the single slide of a `type: lab` file: the whole body.
	KindDocument Kind = "document"
)

// Layouts and transitions accepted by the per-slide directives.
var (
	Layouts     = []string{"default", "center", "two-col", "split", "quote", "big-number", "image", "flashcard"}
	Transitions = []string{"fade", "slide", "zoom", "none", "morph", "cube", "flip", "iris", "wipe", "shatter", "depth", "blinds", "portal", "glitch", "stack"}
	// MotionTransitions are the transitions the runtime plays itself (Web
	// Animations), forward and mirrored back; they and morph take a length.
	MotionTransitions = []string{"cube", "flip", "iris", "wipe", "shatter", "depth", "blinds", "portal", "glitch", "stack"}
	// Animates are the `<!-- animate: -->` build animations (the next block).
	// Arranges are the arrangements of <!-- arrange: NAME [· one by one] -->.
	Arranges = []string{"fan", "stairs", "spiral", "iso", "zigzag", "ring", "flip", "ripple", "tunnel", "fold", "blinds", "fall"}
	Animates = []string{"type", "words", "highlight", "count", "draw", "decode", "confetti", "tilt", "explode", "flap", "flyin", "orbit"}
	// StepModes lead a `<!-- steps: -->` value on a list: how its items arrive.
	StepModes = []string{"focus", "deal", "reorder", "carousel"}
	// FooterPositions are the accepted footer-position values (long form plus short aliases).
	FooterPositions = []string{"bottom-right", "bottom-left", "bottom-center", "top-right", "top-left", "top-center", "br", "bl", "bc", "tr", "tl", "tc"}
	Modes           = []string{"auto", "light", "dark"}
	Aspects         = []string{"16:9", "16:10", "4:3", "1:1", "9:16"}
	// Mind maps (`type: mindmap` front matter and ```mindmap fence options).
	MapLayouts    = []string{"map", "right", "org", "radial"}
	MapLines      = []string{"curved", "straight", "orthogonal", "tapered"}
	MapNodes      = []string{"box", "pill", "underline"}
	MapThemes     = []string{"auto", "harbor", "blueprint", "ink", "garden"}
	WatermarkPos  = []string{"corner", "across"}
	MapViews      = []string{"2d", "3d"}
	MapCameras    = []string{"iso", "perspective"}
	MapKinds      = []string{"blocks", "bricks", "toy"}
	OnOff         = []string{"on", "off"}
	Features      = []string{"t2s", "none"}                          // feature: values (a list)
	T2SHighlights = []string{"sentence", "word", "paragraph", "off"} // t2s-highlight: values
)

// Directives lists every `<!-- name: value -->` directive. Slide-level ones
// are consumed by the parser; body-level ones stay in the markdown for the
// renderer.
var Directives = map[string]string{
	"include": "file", // splice another deck, or a code file as a code block
	"tabs":    "body", // the code blocks that follow become tabs
	"callout": "body", // a note on a code window line: <!-- callout: 3 text at=dx,dy -->
	"code":    "file", // a file from git (GitHub permalink, or repo= path= ref=) as a code block
	"diff":    "file", // a commit or compare diff from git as a diff block
	"slides":  "body", // documents: embed a deck, or some of its slides
	// plugins (documents and sites)
	"alert":       "body",  // a dismissable band, hidden after until=
	"badge":       "body",  // a small status pill
	"accordion":   "body",  // the ### sections that follow, one open at a time
	"modal":       "body",  // a dialog up to <!-- end -->, opened by a link to #id
	"end":         "body",  // ends a modal or a solution
	"solution":    "body",  // a lab's answer up to <!-- end -->: folded for learners, open for instructors
	"check":       "body",  // a lab step's self-check: <!-- check: command · expect "text" · exit 0 · as "what it checks" --> (si play runs it)
	"hint":        "body",  // a lab hint, folded until the learner opens it
	"open":        "body",  // a lab step opens this file in the workspace (si play, si lab)
	"shell":       "body",  // a lab step opens a named shell tab, and may run a command in it
	"carousel":    "body",  // the image paragraphs that follow
	"event":       "body",  // a countdown toast as a date nears
	"embed":       "body",  // a deck, document or guide/book/site, framed, as a card, in full or one section
	"logo":        "body",  // a logo lockup: [image] × partner name (slides, documents, sites)
	"qr":          "body",  // a QR code for a link or text (slides, documents, sites)
	"poll":        "body",  // a live poll: the room votes on their phones (si play --audience)
	"cloud":       "body",  // a word cloud: the room's short answers, sized by count (si play --audience)
	"cards":       "body",  // the ### headings that follow become a grid of cards (slides, documents)
	"process":     "body",  // numbered steps on a connected rail (slides, documents)
	"flashcard":   "body",  // a card of a flash card page here: file.md#3 (slides, documents)
	"greeting":    "body",  // a greeting card here: card.md (slides: opening it is a build step; documents)
	"layout":      "slide", // slide layout
	"transition":  "slide", // slide transition
	"background":  "slide", // slide background
	"footer":      "slide", // per-slide footer override (`off` hides it)
	"footer-band": "slide", // per-slide three-part branded footer override
	"labs":        "slide", // turn the slide into a lab slide (comma-separated lab URLs)
	"class":       "slide", // extra classes on the slide
	"eyebrow":     "slide", // small context label above the slide heading
	"svg":         "body",  // inline an animated SVG canvas
	"step":        "body",  // reveal the next block as one step
	"steps":       "body",  // reveal the next list item by item
	"column":      "body",  // start the next column
	"image":       "body",  // size and place the next image
	"id":          "body",  // name the next block, so transition: morph matches it on the next slide
	"animate":     "body",  // a build animation for the next block: type, words, highlight, count, draw, decode, confetti, tilt, explode, flap, flyin, orbit
	"stagger":     "body",  // reveal following blocks in order when a slide arrives (ms, or off)
	"arrange":     "body",  // lay the next list out as one of the Arranges, moving there from a stack
}

// Meta is the deck-level front matter.
type Meta struct {
	bookPage    bool   // a book's chapter (Guide.Defaults): the book numbers its sections
	Type        string // deck (default) | lab | article | guide
	Title       string
	Author      string
	Email       string // the author's address: a mailto: link in a document's byline
	Date        string
	Theme       string // a built-in theme (si theme list), a .css path or a URL
	Mode        string // auto | light | dark
	Accent      string // CSS colour
	Fonts       string // fonts: heading=Fraunces:600, body=Inter:400;700 (render/fonts.go)
	FontsSubset string // fonts-subset: latin, latin-ext, greek … (default latin, latin-ext)
	Transition  string // default slide transition
	Aspect      string // aspect hint for overview cards and print pages
	Mermaid     string // "" (CDN default), "off", or a script URL
	Typographer string // typographer: on — curly quotes, en/em dashes, ellipses (Markdown)
	Math        string // math: off — $ is only a dollar sign
	Background  string // default background of every slide
	Lang        string
	Status      string // optional course status badge on the index (e.g. beta, preview, new)
	Version     string // optional course version badge on the index (e.g. v1.2.0)
	Year        string // optional year shown in the title-slide copyright line
	Copyright   string // optional copyright holder shown on the title slide (© year holder)

	Footer           string // text shown in a corner of every slide; a slide's `footer:` overrides it, `footer: off` hides it
	FooterBand       string // left | center | right footer on every slide; {slide} and {total} are replaced
	Rail             string // on: a persistent slide navigation rail on wide screens
	MadeWith         string // off: no "Made with simple-ideas.org" badge in the deck bar
	FooterPos        string // footer corner: bottom-right (default), bottom-left, bottom-center, top-right, top-left, top-center
	Watermark        string // faint text, or an image path, shown across every slide
	WatermarkOpacity string // watermark opacity (a CSS number); default 0.06
	LabsLabel        string // heading on a lab slide (default "Now, let's do a Lab!")
	Runbook          string // path to a JSON runbook (command cheat-sheet); shown only in the `si play` terminal drawer
	Demos            string // demo scripts (markdown files or folders, comma-separated) for the `si play` terminal drawer
	Browser          string // `Name=URL, …` links for the `si play` floating browser windows (w)

	// documents (lab, article, guide)
	Description  string // one-sentence summary: an article's lede, a guide page's summary, <meta name="description">
	Repo         string // default repo of code: / diff: (OWNER/REPO on GitHub, or a local clone)
	Subtitle     string // book: the line under the title on the cover
	Edition      string // book: "2nd edition", on the cover and the book bar
	Session      string // demo: the session it belongs to
	SlidesRef    string // demo: the slides it runs on ("23, 24")
	Duration     string // demo: the live time ("14 min"); si check compares it with the script's (N min) steps
	Navigator    string // site: topbar (default), topbar-centred, sidebar, mega
	Logo         string // site: an image (or text) for the navigator
	CTA          string // site: a button in the navigator, "Label → href"
	EditURL      string // guide: base URL of "Edit this page" (the page path is appended)
	Header       string // guide page: "off" drops the guide's _header.md
	FooterPage   string // guide page: "off" drops the guide's _footer.md
	Unlisted     string // site/guide page: "true" builds the page and lets links to it resolve, but keeps it out of the navigator menu (no orphan warning)
	MapLayout    string // mindmap: map (default), right, org, radial
	MapLines     string // mindmap: curved (default), straight, orthogonal, tapered
	MapNodes     string // mindmap: box (default), pill, underline
	MapTheme     string // mindmap: auto (default, the deck theme), harbor, blueprint, ink, garden
	WatermarkPos string // watermark placement on a mind map: corner (default), across
	Favicon      string // the browser tab icon (an image file); none by default
	TouchIcon    string // apple-touch-icon (an image file)
	OGImage      string // og:image / twitter:image for link previews (an absolute URL)
	MapView      string // mindmap: 2d (default) or 3d
	MapCamera    string // mindmap in 3d: iso (default) or perspective
	MapFloors    string // mindmap in 3d: on (default, linked maps hover above their topic) or off
	MapKind      string // mindmap in 3d: blocks (default), bricks, toy
	MapFlow      string // mindmap: on draws flowing dots along the lines (2D default off, 3D on)
	Orientation  string // infographic: landscape (a slide) or portrait (a tall page)
	Sources      string // infographic: the sources line of the footer
	Steps        string // infographic: on reveals one block per click (a page shows them all by default)
	Animate      string // infographic: build (blocks build themselves once) | loop | off (the default)
	LinkedIn     string // si publish: the text of the LinkedIn post (default: description, then title)
	Tags         string // si publish: comma-separated tags for dev.to and Hashnode
	Canonical    string // si publish: the article's original URL (canonical_url; a LinkedIn link post)
	Poster       string // a video lesson's still (course): an image beside the deck, or off
	Cover        string // si publish: the picture of a LinkedIn link post (default: the article's first picture)
	Handout      string // si build --handout: points (default), lines or grid
	HandoutURL   string // si build --handout: a QR code to this address in the handout's header
	Speakers     string // speakers: Ana, Felipe — a talk given by more than one person (Notes[Name]:)
	App          string // web demo (type: demo): the app under test, a URL or a folder si serves (internal/webdemo)
	Viewport     string // web demo: WxH, phone, tablet or desktop
	Timeout      string // web demo: how long a step waits (5s)
	Setup        string // web demo: a shell command run before each feature
	Voice        string // web demo: engine:voice of the narration
	Voices       string // auto-play: voices: Ada=af_heart, Ravi=kokoro:am_michael (one voice per speaker)
	VoiceStyle   string // web demo: voice-style: (openai)
	Feature      string // document: feature: t2s (a Listen bar under the title; none turns an inherited one off)
	T2SHighlight string // t2s: what is lit while it reads: sentence (default), word, paragraph, off
	T2SRate      string // t2s: the starting speed, 0.5 to 2 (default 1)
	T2SVoice     string // t2s: the browser voice to prefer (part of its name, e.g. Samantha)
	Pronounce    string // web demo: pronounce: (the last one; internal/webdemo reads them all)
	Start        string // web demo: start: a background program (the last one; internal/webdemo reads them all)
	Stop         string // web demo: stop: a tear-down command
	Shell        string // web demo: shell: of the terminal steps
	With         string // web demo: with: what si demo run writes besides <script>.mp4
	Prepare      string // web demo: prepare: (or step:) a command run once before the first feature (the last one; Lifecycle has them all)
	Cleanup      string // web demo and deck: cleanup: a command run after the programs are stopped (the last one)

	// a lab's own Docker box (sandbox.go; run by internal/sandbox in si play)
	Sandbox        string // sandbox: the image
	SandboxFiles   string // sandbox-files: a folder copied into /lab
	SandboxSetup   string // sandbox-setup: a command run in the box once it is up
	SandboxCleanup string // sandbox-cleanup: a command run before the box is removed
	SandboxPorts   string // sandbox-ports: 15672 Console, 8080 App
	SandboxLimits  string // sandbox-limits: memory=2g cpus=2 pids=2048
	SandboxStart   string // sandbox-start: a command run each time a lab image starts (si lab)
	LabBase        string // lab-base: the image a lab image is built from (si dist --container --lab)
	LabLayout      string // lab-layout: split, focus, drawer or ide (where the workspace starts)
	LabTabs        string // lab-tabs: shell, shell Name · command, file path (the tabs opened first)

	// courses (_course.md, and the lessons it lists)
	Nav             string // nav: the navigator layout of a course, guide, book or site: left|right|top|bottom · sticky · accordion|tabs|collapsed · numbered
	Level           string // course: beginner, intermediate … (shown on the course home)
	InstructorDemos string // course: hide (default) or show-placeholder: what a learner build does with the instructor demos
	Certificate     string // course: on adds a printable certificate to the completion page
	Pass            string // quiz: the pass mark, "70%"
	Look            string // flashcard: the cards' look (Looks), lined by default
	Shuffle         string // flashcard: on mixes the cards each visit
	Pomodoro        string // flashcard: focus/break minutes, 25/5, or off
	Occasion        string // greeting: the card's look (Occasions); none takes the theme's colours
	To              string // greeting: who the card is for ("To Ada" over the front)
	From            string // greeting: who sends it (the signature inside)
	Print           string // greeting: flat (default) or fold: what si build --pdf prints
	Photo           string // greeting: a picture on the front, in place of the occasion's drawing
	Message         string // greeting: an address (a video message) as a QR code inside
	ScriptFormat    string // playscript: modern (default) or traditional manuscript layout
	Video           string // post: the video file to publish, beside the post
	Audio           string // transcript: the recording its times play
	PageLayout      string // documents: how the page is arranged (PageLayouts; "" = the theme's or classic)
	Subtitles       string // post: an .srt beside the post (YouTube)
	Publish         string // post: "2026-12-09 10:00" local time; YouTube schedules, Instagram waits
	Thumbnail       string // post: a .png or .jpg beside the post, the video's picture on YouTube
	YouTube         string // post: the video id si publish uploaded (written by si publish)
	Instagram       string // post: the media id si publish posted (written by si publish)
	YouTubeThumb    string // post: the uploaded thumbnail's SHA-256, first 12 letters (written by si publish)
	Captions        string // deck: words puts short-video captions, a word at a time, on --mp4 --voice
	Music           string // deck: "bed.mp3 · 15%": music under a narrated --mp4, ducked while the voice speaks
	Minutes         string // lesson: its length in minutes (else estimated)
	Prerequisites   string // course or lesson: what to know first (shown, not enforced)
	Instructor      string // lesson: a note only the instructor build shows, in a box above the lesson

	// course result events (_course.md; docs/superpowers/specs/2026-11-14-results-webhooks.md)
	Webhook        string // webhook: https://… or relay: where the course sends its events
	WebhookFormat  string // webhook-format: json (default), slack, teams, discord, xapi
	WebhookEvents  string // webhook-events: a comma list (default all)
	WebhookToken   string // webhook-token: json: "token" in every event (not a secret)
	WebhookAuth    string // webhook-auth: xapi: the Authorization header value
	WebhookLearner string // webhook-learner: random (default) or ask
	WebhookConsent string // webhook-consent: notice (default) or required
	WebhookNotice  string // webhook-notice: the text of the notice bar
	WebhookBase    string // webhook-base: https://…: where the course is published, for stable event ids (xAPI activity ids)

	// architecture and status pages (status.go)
	Number  string     // architecture: number the ## sections (on, the default, or off)
	Updated string     // status: the date of the board, the first pill of the meta row
	Lists   []MetaLine // status: the `- …` items under meta: and tiles: (Key is meta or tiles), in order

	Timeline TimelineMeta      // timeline: alternate, scale, orientation, closing, require, steps (timeline.go)
	Demo     map[string]string // a web demo's own keys (DemoKeys), read and checked by internal/webdemo

	// Lifecycle is every setup:, start:, prepare:, step:, stop: and cleanup:
	// line in the order written (they may repeat): a web demo reads its own,
	// a deck runs them in si play and si serve (internal/webdemo.ParseStage)
	Lifecycle []MetaLine
}

// DemoKeys are front matter keys only web demos (type: demo) read; si check
// leaves their values to internal/webdemo.
var DemoKeys = []string{"region", "header-offset", "intro", "outro", "music", "url", "vertical-fill"}

func init() { MetaKeys = append(MetaKeys, DemoKeys...) }

// MetaKeys are the accepted front matter keys.
// titleIDRE is a heading's own attributes at its end: "## Jitter {#jitter}",
// "## Cost {#cost .wide}", "## Two {.big .red}".
var titleIDRE = regexp.MustCompile(`\s*\{((?:#[\p{L}_][\p{L}\p{M}\p{N}_.:-]*|\.[\w-]+)(?:\s+(?:#[\p{L}_][\p{L}\p{M}\p{N}_.:-]*|\.[\w-]+))*)\}\s*$`)

var MetaKeys = []string{"title", "author", "email", "date", "theme", "mode", "accent", "transition", "aspect", "mermaid", "typographer", "math", "lang", "background", "status", "version", "year", "copyright", "footer", "footer-band", "footer-position", "rail", "made-with", "watermark", "watermark-opacity", "labs-label", "runbook", "demos", "browser", "type", "description", "edit-url", "header", "footer-page", "repo", "subtitle", "edition", "session", "slides", "duration", "navigator", "logo", "cta", "fonts", "fonts-subset", "layout", "lines", "nodes", "map-theme", "watermark-position", "favicon", "touch-icon", "og-image", "view", "camera", "floors", "kind", "flow", "linkedin", "tags", "canonical", "cover", "handout", "handout-url", "speakers", "app", "viewport", "timeout", "setup", "voice", "voices", "voice-style", "pronounce", "start", "stop", "shell", "with", "prepare", "step", "cleanup", "nav", "level", "instructor-demos", "certificate", "pass", "minutes", "prerequisites", "instructor", "webhook", "webhook-format", "webhook-events", "webhook-token", "webhook-auth", "webhook-learner", "webhook-consent", "webhook-notice", "webhook-base", "orientation", "sources", "steps", "animate", "files", "number", "updated", "meta", "tiles", "sandbox", "sandbox-files", "sandbox-setup", "sandbox-cleanup", "sandbox-ports", "sandbox-limits", "sandbox-start", "lab-base", "lab-layout", "lab-tabs", "feature", "features", "t2s-highlight", "t2s-rate", "t2s-voice", "look", "shuffle", "pomodoro", "occasion", "to", "from", "print", "script-format", "video", "subtitles", "publish", "captions", "music", "thumbnail", "youtube", "instagram", "youtube-thumbnail", "audio", "page-layout"}

// MetaLine is one front matter line kept as written: its key, its value and
// its line in the file.
type MetaLine struct {
	Key, Val string
	Line     int
}

// LifecycleKeys are the front matter keys that may repeat and run commands
// (si demo, si play, si serve).
var LifecycleKeys = map[string]bool{"setup": true, "start": true, "prepare": true, "step": true, "stop": true, "cleanup": true}

// Lab is one hands-on lab link on a lab slide: clickable Text opening URL.
type Lab struct {
	Text string
	URL  string
}

// Slide is one slide of a deck.
type Slide struct {
	Kind       Kind
	Title      string  // heading text (inline markdown), may be empty on a content slide
	HeadClass  string  // the heading's own classes ({.wide} after it), space-separated
	Anchor     string  // the heading's own id ({#id} after it; AsciiDoc section ids): links and xrefs reach the slide by it
	Body       string  // markdown below the heading, directives for the renderer included
	Notes      string  // markdown of the verbatim teleprompter script (every speaker's, joined)
	Points     string  // markdown of the concise speaker-notes talking points (every speaker's, joined)
	Voices     []Voice // a deck with `speakers:`: each Notes block, in speaking order
	Minutes    float64
	HasMinutes bool
	Layout     string
	Transition string
	// MorphDuration is the length of a morph or motion transition
	// (`transition: morph 0.8s`, `transition: cube 1.2s`).
	MorphDuration string
	Background    string
	Footer        string // per-slide footer override: text, or "off" to hide; empty inherits the deck footer
	FooterBand    string // per-slide footer-band override
	Labs          []Lab  // lab links; a non-empty list turns the slide into a lab slide
	Classes       []string
	Eyebrow       string // small context label above the heading; not part of the title
	Part          int    // section slides: 1-based number of the section in the deck
	Dir           string // directory of the source file: base for relative paths
	File          string // source file
	Line          int    // line of the slide's first line in File
	Lines         []int  // the source line in File of every Body line (AsciiDoc and includes skip lines)
}

// BodyLine is the source line of Body line i (0-based).
func (s *Slide) BodyLine(i int) int {
	if i >= 0 && i < len(s.Lines) && s.Lines[i] > 0 {
		return s.Lines[i]
	}
	return s.Line + i
}

// Voice is one speaker's part of a slide in a deck with `speakers:`: what
// they say (Notes[Name]:), their own points (Points[Name]:) and their minutes.
type Voice struct {
	Speaker    string
	Notes      string
	Points     string
	Minutes    float64
	HasMinutes bool
}

// SpeakerList is the names in `speakers:` (comma-separated), in order.
func (m Meta) SpeakerList() []string {
	var out []string
	for _, n := range strings.Split(m.Speakers, ",") {
		if n = strings.TrimSpace(n); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// Problem is a deck error (or warning) at a source position.
type Problem struct {
	File        string
	Line        int
	Col, EndCol int // 1-based character columns of the range, when known (lint findings); 0 otherwise
	Msg         string
}

func (p Problem) String() string {
	if p.Line > 0 && p.Col > 0 {
		return fmt.Sprintf("%s:%d:%d: %s", p.File, p.Line, p.Col, p.Msg)
	}
	if p.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Msg)
	}
	return fmt.Sprintf("%s: %s", p.File, p.Msg)
}

// Deck is a parsed deck.
type Deck struct {
	Path      string
	Name      string // file name without .md
	Meta      Meta
	tomlFront bool // the file opened with TOML front matter (+++): reported once, not again as a missing title
	// adocAttrs: an AsciiDoc deck's attributes; its included AsciiDoc files read them too
	adocAttrs map[string]string
	Slides    []*Slide
	Problems  []Problem
	Warnings  []Problem     // non-fatal (e.g. a slide directive in a lab)
	Post      *Post         // type: post: what si publish sends
	Timeline  *Timeline     // a timeline page (type: timeline), parsed
	Status    *Status       // a status board (type: status), parsed
	Script    []ScriptBlock // screenplay and playscript: semantic blocks for reading and print
	Includes  []string      // the files <!-- include: --> spliced in (Markdown and code), in order

	ctx    context.Context // ParseContext: the parse stops when it is done
	adoc   *adocShared     // what the deck's AsciiDoc files share (ids, xrefs); nil without any
	source string          // the deck's own text, as it was parsed (an editor's buffer may not be saved)
}

// SourceLine is line (1-based) of file as the deck read it: its own text for
// the deck's file, the file on disk for an included part; "" when there is
// none. It is for problems (where on its line a construct is), not for hot
// paths: nothing is cached.
func (d *Deck) SourceLine(file string, line int) string {
	text := d.source
	if file != d.Path || text == "" {
		b, err := os.ReadFile(file)
		if err != nil {
			return ""
		}
		text = string(b)
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if line < 1 || line > len(lines) {
		return ""
	}
	return lines[line-1]
}

// colsOf puts the columns of needle in its source line on p, when the line
// has it as written.
func (d *Deck) colsOf(p Problem, file, needle string) Problem {
	if l := d.SourceLine(file, p.Line); needle != "" {
		if at := strings.Index(l, needle); at >= 0 {
			p.Col, p.EndCol = Cols(l, at, at+len(needle))
		}
	}
	return p
}

// Types are the accepted values of the `type` front matter key.
var Types = []string{"deck", "lab", "article", "guide", "book", "demo", "site", "page", "mindmap", "quiz", "course", "timeline", "infographic", "video", "architecture", "status", "diagram", "task", "flashcard", "design", "greeting", "screenplay", "playscript", "post", "transcript", "notes"}

// TypeAliases are other names a `type:` may be written with.
var TypeAliases = map[string]string{"status-board": "status", "tasks": "task", "flashcards": "flashcard", "cards": "flashcard", "greeting-card": "greeting", "greetings": "greeting", "play": "playscript", "sticky": "notes", "sticky-notes": "notes", "stickies": "notes"}

// IsLab reports whether the file is a lab document (`type: lab`).
func (d *Deck) IsLab() bool { return d.Meta.Type == "lab" }

// IsDoc reports whether the file is a document (lab, article or guide page):
// one readable page, not slides.
func (d *Deck) IsDoc() bool {
	return d.Meta.Type == "lab" || d.Meta.Type == "article" || d.Meta.Type == "guide" || d.Meta.Type == "demo" || d.Meta.Type == "page" || d.Meta.Type == "mindmap" || d.Meta.Type == "quiz" || d.Meta.Type == "architecture" || d.Meta.Type == "status" || d.Meta.Type == "diagram" || d.Meta.Type == "task" || d.Meta.Type == "flashcard" || d.Meta.Type == "design" || d.Meta.Type == "greeting" || d.Meta.Type == "screenplay" || d.Meta.Type == "playscript" || d.Meta.Type == "post" || d.Meta.Type == "transcript" || d.Meta.Type == "notes" || d.isPoster() ||
		(d.Meta.Type == "infographic" && d.Meta.IGPortrait()) // a landscape infographic is a slide
}

// IsMindmap reports whether the file is a mind map page (`type: mindmap`).
func (d *Deck) IsMindmap() bool { return d.Meta.Type == "mindmap" }

// IsDemo reports whether the file is an instructor demo script (`type: demo`).
func (d *Deck) IsDemo() bool { return d.Meta.Type == "demo" }

// buildLab splits the expanded body into document parts, one per run of
// consecutive lines of one file, so each part resolves relative paths against
// its own file and Line+offset is the real source line of every body line.
// The renderer joins the parts into one page. `---` stays text; directives
// are reported as having no effect. The first part carries the title.
func (d *Deck) buildLab(lines []srcLine) {
	lines = trimBlank(lines)
	if len(lines) == 0 {
		d.problem(d.Path, 0, "empty lab: start with a `# Title` line")
		return
	}
	var s *Slide
	var text []string
	var nos []int
	flush := func() {
		if s != nil {
			s.Body = strings.Join(text, "\n")
			s.Lines = nos
			d.Slides = append(d.Slides, s)
		}
	}
	title := ""
	var ft fenceTracker
	for i, l := range lines {
		// a run continues on the next line of the same file, or on the same line
		// (a code include expands into several lines that all carry its line);
		// AsciiDoc lines carry their source line, which skips the lines the
		// conversion drops
		prev := lines[max(i-1, 0)]
		adoc := strings.HasSuffix(strings.ToLower(l.file), ".adoc") || strings.HasSuffix(strings.ToLower(l.file), ".asciidoc")
		if i == 0 || l.file != prev.file || (l.no != prev.no+1 && l.no != prev.no && !(adoc && l.no > prev.no)) {
			flush()
			s, text, nos = &Slide{Kind: KindDocument, File: l.file, Line: l.no, Dir: filepath.Dir(l.file)}, nil, nil
		}
		text = append(text, l.text)
		nos = append(nos, l.no)
		if ft.inFence(l.text) {
			continue
		}
		name, val, ok := ParseDirective(l.text)
		if ok && name == "image" {
			if _, err := ParseImageAttrs(val); err != nil {
				d.problem(l.file, l.no, "%v", err)
			}
		}
		if ok && name == "animate" { // played once when scrolled into view
			if msg := oneOf("animate", val, Animates); msg != "" {
				d.problem(l.file, l.no, "%s", msg)
			}
		}
		if ok && name == "arrange" { // played once when scrolled into view
			if _, _, err := ParseArrange(val); err != "" {
				d.problem(l.file, l.no, "%s", err)
			}
		}
		if f := strings.Fields(val); ok && name == "steps" && len(f) > 0 && contains(StepModes, f[0]) {
			// a list mode plays when scrolled into view; plain steps stay deck-only
		} else if ok && !docDirectives[name] && !(name == "svg" && d.Meta.Type == "flashcard") { // tabs, slides and the plugins work in documents; a card's front may be a canvas
			msg := fmt.Sprintf("%q has no effect in a %s document", name, d.Meta.Type)
			if _, known := Directives[name]; !known {
				msg = fmt.Sprintf("unknown directive %q", name)
			}
			d.Warnings = append(d.Warnings, Problem{File: rel(l.file), Line: l.no, Msg: msg})
		} else if title == "" && h1RE.MatchString(l.text) {
			title = h1RE.FindStringSubmatch(l.text)[1]
		}
	}
	flush()
	if d.Meta.Title != "" {
		title = d.Meta.Title
	}
	d.Slides[0].Title = title
}

// Title is the deck title: front matter title, else the title slide.
func (d *Deck) Title() string {
	if d.Meta.Title != "" {
		return d.Meta.Title
	}
	if len(d.Slides) > 0 && d.Slides[0].Title != "" {
		return d.Slides[0].Title
	}
	return d.Name
}

// Minutes is the planned length: the sum of every slide's `(N min)`.
func (d *Deck) Minutes() float64 {
	var m float64
	for _, s := range d.Slides {
		m += s.Minutes
	}
	return m
}

func (d *Deck) problem(file string, line int, format string, a ...any) {
	d.Problems = append(d.Problems, Problem{File: rel(file), Line: line, Msg: fmt.Sprintf(format, a...)})
}

var (
	fenceRE     = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	sepRE       = regexp.MustCompile(`^ {0,3}---\s*$`)
	h1RE        = regexp.MustCompile(`^ {0,3}#\s+(.+?)\s*#*\s*$`)
	h2RE        = regexp.MustCompile(`^ {0,3}##\s+(.+?)\s*#*\s*$`)
	notesRE     = regexp.MustCompile(`^Notes(?:\[([^\]]*)\])?:\s*(.*)$`)
	pointsRE    = regexp.MustCompile(`^Points(?:\[([^\]]*)\])?:\s*(.*)$`)
	minutesRE   = regexp.MustCompile(`\((\d+(?:\.\d+)?)\s*min\)`)
	directiveRE = regexp.MustCompile(`^\s*<!--\s*([a-z][a-z-]*)\s*(?::\s*(.*?))?\s*-->\s*$`)
	metaRE      = regexp.MustCompile(`^([a-z][a-z0-9-]*)\s*:\s*(.*?)\s*$`)
	colourRE    = regexp.MustCompile(`^(#[0-9a-fA-F]{3,8}|[a-zA-Z]+|(rgb|rgba|hsl|hsla|oklch|oklab|color-mix)\(.*\))$`)
	imageExtRE  = regexp.MustCompile(`(?i)\.(png|jpe?g|gif|webp|svg|avif)$`)
	labLinkRE   = regexp.MustCompile(`\[([^\]]+)\]\(\s*(https?://[^)\s]+)\s*\)`)
)

// ParseDirective reports whether line is a directive comment and returns its
// name and value. A comment whose first word is followed by anything but `:`
// or `-->` (`<!-- note to self -->`) is an ordinary comment.
func ParseDirective(line string) (name, value string, ok bool) {
	m := directiveRE.FindStringSubmatch(line)
	if m == nil {
		return "", "", false
	}
	return m[1], strings.TrimSpace(m[2]), true
}

type srcLine struct {
	file string
	no   int
	text string
}

// fenceTracker follows ``` and ~~~ fences so directives and separators inside
// code are left alone.
type fenceTracker struct{ open string }

// inFence updates the state with line and reports whether line belongs to a
// fence (opening and closing lines included).
func (f *fenceTracker) inFence(line string) bool {
	if f.open != "" {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, f.open) && strings.Trim(t, f.open[:1]) == "" {
			f.open = ""
		}
		return true
	}
	if m := fenceRE.FindStringSubmatch(line); m != nil {
		f.open = m[1]
		return true
	}
	return false
}

// Parse reads and parses the deck at path. Problems are collected in
// Deck.Problems; the error is only for an unreadable file.
func Parse(path string) (*Deck, error) { return ParseWith(path, Meta{Type: "deck"}) }

// ParseWith parses like Parse, starting from def instead of empty front matter:
// the file's own front matter overrides it key by key (a guide page inherits
// the guide's settings this way, see Guide.Defaults).
func ParseWith(path string, def Meta) (*Deck, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	return ParseSource(abs, string(raw), def)
}

// ParseContext is Parse that stops when ctx is done, with ctx's error (a
// cancelled preview of a long deck answers at once, issue #87).
func ParseContext(ctx context.Context, path string) (*Deck, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	d, err := parseSource(ctx, abs, string(raw), Meta{Type: "deck"})
	if cerr := ctx.Err(); cerr != nil {
		return nil, cerr
	}
	return d, err
}

// ParseSource parses a deck from text that may not be saved yet (an editor's
// buffer); path still names the file, for relative paths and includes.
func ParseSource(path, text string, def Meta) (*Deck, error) {
	return parseSource(nil, path, text, def)
}

// stopped reports whether the parse's context (ParseContext) is done.
func (d *Deck) stopped() bool { return d.ctx != nil && d.ctx.Err() != nil }

func parseSource(ctx context.Context, path, text string, def Meta) (*Deck, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	src := strings.TrimPrefix(text, "\uFEFF") // a BOM would hide the front matter
	var lineFrom []int                        // AsciiDoc: the source line of each Markdown line
	var adocWarns []Problem
	var adocAttrs map[string]string
	var sh *adocShared
	if ext := strings.ToLower(filepath.Ext(abs)); ext == ".adoc" || ext == ".asciidoc" {
		sh = newAdocShared()
		sh.noNums = def.bookPage
		r := adocConvertIn(src, abs, nil, (&Deck{Meta: def}).IsDoc(), sh, 0) // AsciiDoc decks feed the same Markdown pipeline
		src, lineFrom, adocWarns, adocAttrs = r.md, r.from, r.warns, r.attrs
	}
	d := &Deck{Path: abs, Name: strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs)), Meta: def, adocAttrs: adocAttrs, adoc: sh, source: text, ctx: ctx}
	for _, w := range adocWarns {
		w.File = rel(abs)
		d.Warnings = append(d.Warnings, w)
	}
	if d.Meta.Type == "" {
		d.Meta.Type = "deck"
	}
	lines := splitLines(src)
	start := d.frontMatter(abs, lines)
	d.lintPage(abs, text, frontKeys(lines, start, adocAttrs)) // si.conf lint.* rules, on the page's own text
	if d.Meta.Type == "task" {                                // a task list: its summary, boards and tables (internal/tasks)
		lines = splitLines(tasks.Page(src, time.Now().Format(tasks.DateFmt)))
	}
	out := make([]srcLine, 0, len(lines)-start)
	for i, t := range lines[start:] {
		out = append(out, srcLine{abs, sourceLine(lineFrom, start+i+1), t})
	}
	out = d.expandIncludes(abs, out, []string{abs})
	if d.stopped() {
		return d, nil
	}
	d.resolveAdocXrefs(out)
	if d.IsTimeline() {
		d.buildTimeline(out)
	} else if d.IsInfographic() {
		d.buildInfographic(out)
	} else if d.IsDoc() {
		d.buildLab(out)
		if d.Meta.Type == "screenplay" || d.Meta.Type == "playscript" {
			d.buildScript(out)
		}
		if d.IsStatus() {
			d.buildStatus(out)
		}
		if d.IsPost() {
			d.buildPost(out)
		}
		if d.IsDemo() {
			d.checkDemoMinutes(out)
		}
		if d.Meta.Type == "page" { // a site page with slide separators is probably a deck without its type
			var ft fenceTracker
			for _, l := range out {
				if !ft.inFence(l.text) && strings.TrimSpace(l.text) == "---" {
					d.Warnings = append(d.Warnings, Problem{File: rel(l.file), Line: l.no, Msg: "a --- line in a site page is a rule, not a slide break: a deck in a site says type: deck"})
					break
				}
			}
		}
	} else {
		d.buildSlides(out)
	}
	d.checkHeadingIDs(out)
	if d.Meta.Music != "" {
		if _, _, _, err := d.MusicFile(); err != nil {
			d.problem(abs, 0, "%v", err)
		}
	}
	return d, nil
}

// MusicFile is the deck's music: a file beside the deck, or a track of si's
// music library by name (file "" then, track its name), and its level under
// the voice (0.15 when none is given).
func (d *Deck) MusicFile() (file, track string, vol float64, err error) {
	name, lvl, _ := strings.Cut(d.Meta.Music, "·")
	name = strings.TrimSpace(name)
	file = name
	if !filepath.IsAbs(file) {
		file = filepath.Join(filepath.Dir(d.Path), file)
	}
	if !exists(file) {
		t := music.Find(name)
		if t == nil {
			return "", "", 0, fmt.Errorf("music: %s is neither a file beside the deck nor a track of si music list (%s)", name, strings.Join(music.Names(), ", "))
		}
		file, track = "", t.Name
	}
	vol = 0.15
	if lvl = strings.TrimSpace(lvl); lvl != "" {
		v, err := strconv.ParseFloat(strings.TrimSuffix(lvl, "%"), 64)
		if err != nil || v <= 0 {
			return "", "", 0, fmt.Errorf("music %q: after ·, the level under the voice: 15%% or 0.15", d.Meta.Music)
		}
		if strings.HasSuffix(lvl, "%") || v > 1 {
			v /= 100
		}
		vol = v
	}
	return file, track, vol, nil
}

// sourceLine maps a converted line number to its source line (from nil: the
// same number).
func sourceLine(from []int, n int) int {
	if n >= 1 && n <= len(from) {
		return from[n-1]
	}
	return n
}

func splitLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

// frontMatter parses `---` / `key: value` lines / `---` at the very top and
// returns the index of the first line after it (0 when there is none).
// metaCommentRE is a comment after a front matter value: two spaces (or a
// tab) and a #, as the examples in RULES.md write them; `title: Order #4711`
// keeps its #.
var metaCommentRE = regexp.MustCompile(`(?:\s{2,}|\t)#.*$|\s#(?:\s.*)?$`)

// metaValue is a front matter value as written after the colon: a quoted
// value up to its closing quote, else the text before a comment (` # …`,
// or two spaces and a #; `title: Order #4711` keeps its #).
func metaValue(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) > 1 && (raw[0] == '"' || raw[0] == '\'') {
		if end := strings.IndexByte(raw[1:], raw[0]); end >= 0 {
			return raw[1 : end+1]
		}
	}
	return strings.Trim(strings.TrimSpace(metaCommentRE.ReplaceAllString(raw, "")), `"'`)
}

// flowList reads YAML's flow list, `[a, "b c", d]`, into its items.
func flowList(v string) ([]string, bool) {
	v = strings.TrimSpace(v)
	if len(v) < 2 || v[0] != '[' || v[len(v)-1] != ']' {
		return nil, false
	}
	var out []string
	for _, it := range strings.Split(v[1:len(v)-1], ",") {
		if it = strings.Trim(strings.TrimSpace(it), `"'`); it != "" {
			out = append(out, it)
		}
	}
	return out, true
}

// Closest is the word of words nearest to w (2 edits off, or a third of its
// letters off, and never more than 3), or "".
func Closest(w string, words []string) string {
	best, bestD := "", min(3, max(2, len(w)/3))+1
	for _, c := range words {
		if d := editDistance(w, c); d < bestD {
			best, bestD = c, d
		}
	}
	return best
}

// editDistance is the Levenshtein distance between a and b.
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

func (d *Deck) frontMatter(file string, lines []string) int {
	if len(lines) >= 2 && strings.TrimSpace(lines[0]) == "+++" {
		d.problem(file, 1, "TOML front matter (+++) is not read: write it as --- with `key: value` lines")
		for i := 1; i < len(lines); i++ { // skip it, so its lines are not read as the first slide too
			if strings.TrimSpace(lines[i]) == "+++" {
				d.tomlFront = true
				return i + 1
			}
		}
		return 0
	}
	if len(lines) < 2 || strings.TrimSpace(lines[0]) != "---" {
		return 0
	}
	fm, end := frontLines(lines)
	if end < 0 {
		return 0
	}
	keyLine := map[string]int{}
	list := ""
	for _, f := range fm {
		t := f.t
		if f.nested {
			d.Warnings = append(d.Warnings, Problem{File: rel(file), Line: f.ln, Msg: fmt.Sprintf("nested YAML is not read (%q): si front matter is flat `key: value` lines, lists as `- item`, long text as `key: |`", t)})
			continue
		}
		if item, ok := strings.CutPrefix(t, "- "); ok && list != "" {
			d.Meta.Lists = append(d.Meta.Lists, MetaLine{list, strings.TrimSpace(item), f.ln})
			continue
		}
		m := metaRE.FindStringSubmatch(t)
		if m == nil {
			continue
		}
		list = ""
		if ListKeys[m[1]] {
			list = m[1]
			if _, flow := flowList(m[2]); m[2] != "" && !flow {
				d.problem(file, f.ln, "%s: write its items as `- …` lines under it", m[1])
			}
		}
		key, val := m[1], metaValue(m[2])
		if items, ok := flowList(val); ok { // tags: [a, b, c]: YAML's flow list
			if ListKeys[key] {
				for _, it := range items {
					d.Meta.Lists = append(d.Meta.Lists, MetaLine{key, it, f.ln})
				}
				list = ""
				continue
			}
			val = strings.Join(items, ", ")
		}
		if f.block {
			key, val = m[1], f.value // a block scalar's text, as written
		}
		keyLine[key] = f.ln
		if LifecycleKeys[key] {
			d.Meta.Lifecycle = append(d.Meta.Lifecycle, MetaLine{key, m[2], f.ln})
		}
		if !d.setMeta(key, val) {
			if near := Closest(key, MetaKeys); near != "" {
				d.problem(file, f.ln, "unknown front matter key %q: did you mean %q? (si rules front matter lists them all)", key, near)
			} else {
				d.problem(file, f.ln, "unknown front matter key %q (si rules front matter lists them all)", key)
			}
			continue
		}
		if key == "transition" || key == "layout" || key == "aspect" { // checked below, once the type is known (web demos, infographics)
			continue
		}
		if key == "theme" && assets.PrivateThemeLocked(val) {
			d.Warnings = append(d.Warnings, Problem{File: rel(file), Line: f.ln, Msg: fmt.Sprintf("theme %q is private and not switched on (SI_PRIVATE_THEMES or private-themes: in si.conf); using studio", val)})
		}
		if msg := validateMeta(key, val); msg != "" {
			d.problem(file, f.ln, "%s", msg)
			if key == "type" {
				d.Meta.Type = "article" // a type this si does not know (a newer one, a typo) still renders: as an article
			}
		}
		if key == "background" {
			d.checkBackground(file, f.ln, filepath.Dir(file), val)
		}
	}
	d.timelineMeta(file, keyLine)
	d.statusMeta(file, keyLine)
	d.webhookMeta(file, keyLine)
	d.sandboxMeta(file, keyLine)
	d.infographicMeta(file, keyLine)
	for _, k := range []string{"layout", "aspect"} {
		if ln, ok := keyLine[k]; ok {
			if msg := validateMeta(d.igKey(k), map[string]string{"layout": d.Meta.MapLayout, "aspect": d.Meta.Aspect}[k]); msg != "" {
				d.problem(file, ln, "%s", msg)
			}
		}
	}
	if !d.IsMindmap() {
		for _, k := range []string{"layout", "lines", "nodes", "map-theme", "view", "camera", "floors", "kind", "flow"} {
			if ln, ok := keyLine[k]; ok && !(k == "layout" && (d.IsTimeline() || d.IsInfographic())) {
				d.Warnings = append(d.Warnings, Problem{File: rel(file), Line: ln, Msg: fmt.Sprintf("front matter %q is for mind maps (type: mindmap); a ```mindmap fence takes it as an option", k)})
			}
		}
	}
	webDemo := d.IsDemo() && d.Meta.App != ""
	if ln, ok := keyLine["transition"]; ok && !webDemo {
		if msg := validateMeta("transition", d.Meta.Transition); msg != "" {
			d.problem(file, ln, "%s", msg)
		}
	}
	if d.IsDoc() {
		for _, k := range LabIgnoredKeys {
			if (k == "transition" && webDemo) || (k == "aspect" && d.IsInfographic()) {
				continue
			}
			if ln, ok := keyLine[k]; ok {
				d.Warnings = append(d.Warnings, Problem{File: rel(file), Line: ln, Msg: fmt.Sprintf("front matter %q has no effect in a %s document", k, d.Meta.Type)})
			}
		}
	}
	return end + 1
}

// fmLine is one logical line of front matter: a `key: value`, a `- item`,
// a block scalar (`key: |` / `key: >` and its indented lines, joined into
// value) or an indented `child: value` si does not read (nested).
type fmLine struct {
	t      string
	ln     int
	block  bool
	value  string
	nested bool
}

// frontLines reads the front matter after its opening --- into logical
// lines, and the index of the closing --- (-1: this is not front matter, the
// deck starts with a slide separator).
func frontLines(lines []string) ([]fmLine, int) {
	var out []fmLine
	inList := false // after `meta:` or `tiles:` with no value, `- …` lines are its items
	open := false   // the last key had no value: indented keys under it are YAML nesting
	var scalar *fmLine
	var style byte
	var buf []string
	flush := func() {
		if scalar == nil {
			return
		}
		for len(buf) > 0 && strings.TrimSpace(buf[len(buf)-1]) == "" {
			buf = buf[:len(buf)-1]
		}
		ind := -1 // the block's indentation: its first line's
		for _, b := range buf {
			if strings.TrimSpace(b) != "" {
				ind = len(b) - len(strings.TrimLeft(b, " \t"))
				break
			}
		}
		for i, b := range buf {
			if len(b) >= ind && ind > 0 {
				buf[i] = b[ind:]
			} else {
				buf[i] = strings.TrimSpace(b)
			}
		}
		if style == '>' { // folded: lines join with spaces, a blank line is a newline
			var parts []string
			para := []string{}
			for _, b := range buf {
				if strings.TrimSpace(b) == "" {
					parts = append(parts, strings.Join(para, " "))
					para = nil
					continue
				}
				para = append(para, b)
			}
			parts = append(parts, strings.Join(para, " "))
			scalar.value = strings.Join(parts, "\n")
		} else {
			scalar.value = strings.Join(buf, "\n")
		}
		out = append(out, *scalar)
		scalar, buf = nil, nil
	}
	for i := 1; i < len(lines); i++ {
		raw := lines[i]
		t := strings.TrimSpace(raw)
		if t == "---" {
			flush()
			return out, i
		}
		indented := raw != "" && (raw[0] == ' ' || raw[0] == '\t')
		if scalar != nil && (indented || t == "") {
			buf = append(buf, raw)
			continue
		}
		flush()
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		if strings.HasPrefix(t, "- ") {
			if !inList && !indented {
				return nil, -1
			}
			out = append(out, fmLine{t: t, ln: i + 1, nested: !inList})
			continue
		}
		m := metaRE.FindStringSubmatch(t)
		if m == nil {
			if indented && open {
				out = append(out, fmLine{t: t, ln: i + 1, nested: true})
				continue
			}
			return nil, -1
		}
		if indented && open { // child: value under a key with none: YAML nesting
			out = append(out, fmLine{t: t, ln: i + 1, nested: true})
			continue
		}
		v := m[2]
		open = v == "" && !ListKeys[m[1]]
		if v == "|" || v == ">" || v == "|-" || v == ">-" || v == "|+" || v == ">+" {
			scalar, style = &fmLine{t: t, ln: i + 1, block: true}, v[0]
			continue
		}
		inList = ListKeys[m[1]] && v == ""
		out = append(out, fmLine{t: t, ln: i + 1})
	}
	return nil, -1
}

// LabIgnoredKeys are the front matter keys a lab page does not use.
var LabIgnoredKeys = []string{"aspect", "transition", "background", "labs-label", "footer-position", "footer-band", "rail", "runbook", "demos", "browser"}

func (d *Deck) setMeta(key, val string) bool {
	m := &d.Meta
	if ListKeys[key] {
		return true // its items are collected into Meta.Lists
	}
	if key == "type" {
		if t, ok := TypeAliases[val]; ok {
			val = t
		}
	}
	ptr := map[string]*string{
		"title": &m.Title, "author": &m.Author, "email": &m.Email, "date": &m.Date, "theme": &m.Theme, "mode": &m.Mode,
		"accent": &m.Accent, "transition": &m.Transition, "aspect": &m.Aspect, "mermaid": &m.Mermaid, "typographer": &m.Typographer, "math": &m.Math, "lang": &m.Lang,
		"background": &m.Background, "status": &m.Status, "version": &m.Version, "year": &m.Year, "copyright": &m.Copyright,
		"footer": &m.Footer, "footer-band": &m.FooterBand, "footer-position": &m.FooterPos, "rail": &m.Rail, "made-with": &m.MadeWith, "watermark": &m.Watermark, "watermark-opacity": &m.WatermarkOpacity, "labs-label": &m.LabsLabel,
		"runbook": &m.Runbook, "demos": &m.Demos, "browser": &m.Browser, "type": &m.Type,
		"description": &m.Description, "edit-url": &m.EditURL, "header": &m.Header, "footer-page": &m.FooterPage, "unlisted": &m.Unlisted, "fonts": &m.Fonts, "fonts-subset": &m.FontsSubset, "repo": &m.Repo,
		"subtitle": &m.Subtitle, "edition": &m.Edition, "session": &m.Session, "slides": &m.SlidesRef, "duration": &m.Duration,
		"navigator": &m.Navigator, "logo": &m.Logo, "cta": &m.CTA,
		"linkedin": &m.LinkedIn, "tags": &m.Tags, "canonical": &m.Canonical, "cover": &m.Cover, "poster": &m.Poster, "handout": &m.Handout, "handout-url": &m.HandoutURL, "speakers": &m.Speakers, "app": &m.App, "viewport": &m.Viewport, "timeout": &m.Timeout, "setup": &m.Setup, "voice": &m.Voice, "voices": &m.Voices, "voice-style": &m.VoiceStyle, "pronounce": &m.Pronounce, "start": &m.Start, "stop": &m.Stop, "shell": &m.Shell, "with": &m.With, "prepare": &m.Prepare, "step": &m.Prepare, "cleanup": &m.Cleanup,
		"layout": &m.MapLayout, "lines": &m.MapLines, "nodes": &m.MapNodes, "map-theme": &m.MapTheme, "watermark-position": &m.WatermarkPos, "favicon": &m.Favicon, "touch-icon": &m.TouchIcon, "og-image": &m.OGImage,
		"nav": &m.Nav, "level": &m.Level, "instructor-demos": &m.InstructorDemos, "certificate": &m.Certificate, "pass": &m.Pass, "look": &m.Look, "shuffle": &m.Shuffle, "pomodoro": &m.Pomodoro, "occasion": &m.Occasion, "to": &m.To, "from": &m.From, "print": &m.Print, "photo": &m.Photo, "message": &m.Message, "script-format": &m.ScriptFormat, "video": &m.Video, "audio": &m.Audio, "page-layout": &m.PageLayout, "subtitles": &m.Subtitles, "publish": &m.Publish, "thumbnail": &m.Thumbnail, "youtube": &m.YouTube, "instagram": &m.Instagram, "youtube-thumbnail": &m.YouTubeThumb, "captions": &m.Captions, "music": &m.Music, "minutes": &m.Minutes, "prerequisites": &m.Prerequisites, "instructor": &m.Instructor,
		"webhook": &m.Webhook, "webhook-format": &m.WebhookFormat, "webhook-events": &m.WebhookEvents, "webhook-token": &m.WebhookToken, "webhook-auth": &m.WebhookAuth, "webhook-learner": &m.WebhookLearner, "webhook-consent": &m.WebhookConsent, "webhook-notice": &m.WebhookNotice, "webhook-base": &m.WebhookBase,
		"view": &m.MapView, "camera": &m.MapCamera, "floors": &m.MapFloors, "kind": &m.MapKind, "flow": &m.MapFlow,
		"orientation": &m.Orientation, "sources": &m.Sources, "steps": &m.Steps, "animate": &m.Animate,
		"number": &m.Number, "updated": &m.Updated,
		"sandbox": &m.Sandbox, "sandbox-files": &m.SandboxFiles, "sandbox-setup": &m.SandboxSetup, "sandbox-cleanup": &m.SandboxCleanup, "sandbox-ports": &m.SandboxPorts, "sandbox-limits": &m.SandboxLimits, "sandbox-start": &m.SandboxStart, "lab-base": &m.LabBase, "lab-layout": &m.LabLayout, "lab-tabs": &m.LabTabs,
		"feature": &m.Feature, "features": &m.Feature, "t2s-highlight": &m.T2SHighlight, "t2s-rate": &m.T2SRate, "t2s-voice": &m.T2SVoice,
	}[key]
	if ptr == nil {
		ptr = m.Timeline.field(key)
	}
	if ptr == nil && contains(DemoKeys, key) {
		if m.Demo == nil {
			m.Demo = map[string]string{}
		}
		m.Demo[key] = val
		return true
	}
	if ptr == nil {
		return false
	}
	*ptr = val
	return true
}

// PageLayouts arrange a document page (articles, guides, books, labs, pages):
// classic (contents beside the text), focus (one column, the contents tucked
// into the edge until pointed at), split (title and contents fixed on the
// left, text on the right), magazine (a big cover, contents as a strip,
// pictures wider than the text), cards (each section a card, the contents a
// bar along the top), dock (the contents a floating bar at the bottom that
// hides while you read down).
var PageLayouts = []string{"classic", "focus", "split", "magazine", "cards", "dock"}

func validateMeta(key, val string) string {
	switch key {
	case "theme":
		lower := strings.ToLower(val)
		if strings.HasSuffix(lower, ".css") || strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "community:") {
			return "" // a theme CSS file path or URL; resolved at render time
		}
		if _, ok := assets.Themes[assets.CanonicalTheme(val)]; ok {
			return "" // a built-in theme as typed: "acemq-pro", "AceMQ Pro", an alias
		}
		return oneOf("theme", val, assets.ThemeNames())
	case "type":
		if _, ok := TypeAliases[val]; ok {
			return ""
		}
		return oneOf("type", val, Types)
	case "number":
		return oneOf("number", val, []string{"on", "off", "true", "false"})
	case "nav":
		if _, err := ParseNav(val); err != nil {
			return err.Error()
		}
	case "instructor-demos":
		return oneOf("instructor-demos", val, []string{"hide", "show-placeholder"})
	case "certificate":
		return oneOf("certificate", val, []string{"on", "off"})
	case "look":
		return oneOf("look", val, Looks)
	case "page-layout":
		return oneOf("page-layout", val, PageLayouts)
	case "shuffle":
		return oneOf("shuffle", val, []string{"on", "off"})
	case "occasion":
		return oneOf("occasion", val, Occasions)
	case "captions":
		w, style, _ := strings.Cut(val, "·")
		if msg := oneOf("captions", strings.TrimSpace(w), []string{"words", "off"}); msg != "" {
			return msg
		}
		if style = strings.TrimSpace(style); style != "" && style != "bar" && style != "plain" {
			return fmt.Sprintf("captions: after ·, the look: bar (a dark bar, for any background) or plain, not %q", style)
		}
	case "print":
		return oneOf("print", val, []string{"flat", "fold"})
	case "script-format":
		return oneOf("script-format", val, []string{"modern", "traditional"})
	case "pomodoro":
		if val != "off" && !pomodoroRE.MatchString(val) {
			return fmt.Sprintf("pomodoro: want focus/break minutes, like 25/5, or off, not %q", val)
		}
	case "pass":
		if _, ok := ParsePass(val); !ok {
			return fmt.Sprintf("pass: want a mark from 0%% to 100%%, like 70%%, not %q", val)
		}
	case "minutes":
		if n, err := strconv.ParseFloat(val, 64); err != nil || n <= 0 {
			return fmt.Sprintf("minutes: want a number of minutes, like 12, not %q", val)
		}
	case "mode":
		return oneOf("mode", val, Modes)
	case "orientation":
		return oneOf("orientation", val, IGOrientations)
	case "steps":
		return oneOf("steps", val, append([]string{"eras"}, OnOff...)) // eras: a timeline's word for on
	case "ig-layout":
		return oneOf("infographic layout", val, IGLayouts)
	case "ig-aspect":
		if _, _, ok := IGSize(val); ok {
			return ""
		}
		if msg := oneOf("infographic aspect", val, IGAspects); msg != "" {
			return msg + " or an exact size (1080x1350)"
		}
		return ""
	case "animate":
		return oneOf("animate", val, IGAnimates)
	case "transition":
		return oneOf("transition", val, Transitions)
	case "aspect":
		return oneOf("aspect", val, Aspects)
	case "footer-position":
		return oneOf("footer-position", val, FooterPositions)
	case "footer-band":
		if val != "off" && len(strings.Split(val, "|")) != 3 {
			return "footer-band needs left | center | right, or off"
		}
	case "rail":
		return oneOf("rail", val, OnOff)
	case "made-with":
		return oneOf("made-with", val, OnOff)
	case "layout":
		if contains(TimelineLayouts, val) {
			return "" // a timeline's (timelineMeta checks it by type)
		}
		return oneOf("mind map layout", val, MapLayouts)
	case "lines":
		return oneOf("mind map lines", val, MapLines)
	case "nodes":
		return oneOf("mind map nodes", val, MapNodes)
	case "map-theme":
		return oneOf("map-theme", val, MapThemes)
	case "view":
		return oneOf("mind map view", val, MapViews)
	case "camera":
		return oneOf("mind map camera", val, MapCameras)
	case "kind":
		return oneOf("mind map kind", val, MapKinds)
	case "flow":
		return oneOf("mind map flow", val, OnOff)
	case "unlisted":
		return oneOf("unlisted", val, []string{"true", "false"})
	case "floors":
		return oneOf("mind map floors", val, OnOff)
	case "feature", "features":
		for _, f := range strings.Split(val, ",") {
			if msg := oneOf("feature", strings.TrimSpace(f), Features); msg != "" {
				return msg
			}
		}
	case "t2s-highlight":
		return oneOf("t2s-highlight", val, T2SHighlights)
	case "t2s-rate":
		if r, err := strconv.ParseFloat(val, 64); err != nil || r < 0.5 || r > 2 {
			return fmt.Sprintf("t2s-rate %q is not a speed from 0.5 to 2", val)
		}
	case "watermark-position":
		return oneOf("watermark-position", val, WatermarkPos)
	case "voices":
		return checkVoices(val)
	case "accent":
		if !colourRE.MatchString(val) {
			return fmt.Sprintf("accent %q is not a CSS colour", val)
		}
	}
	return ""
}

// IsMotionTransition reports whether name is one of the transitions the
// runtime plays with the Web Animations API (cube, flip, iris …).
func IsMotionTransition(name string) bool {
	for _, t := range MotionTransitions {
		if t == name {
			return true
		}
	}
	return false
}

func oneOf(what, val string, allowed []string) string {
	for _, a := range allowed {
		if val == a {
			return ""
		}
	}
	return fmt.Sprintf("unknown %s %q (use %s)", what, val, strings.Join(allowed, ", "))
}

// expandIncludes splices `<!-- include: x.md -->` lines; stack holds the
// files being expanded, to refuse cycles.
func (d *Deck) expandIncludes(file string, lines []srcLine, stack []string) []srcLine {
	out := make([]srcLine, 0, len(lines))
	var ft fenceTracker
	for _, l := range lines {
		if ft.inFence(l.text) {
			out = append(out, l)
			continue
		}
		name, val, ok := ParseDirective(l.text)
		if ok && (name == "code" || name == "diff") { // code and diffs from git, as code blocks
			block, warn, err := d.remoteBlock(name, val, l.file)
			if warn != "" {
				d.Warnings = append(d.Warnings, Problem{File: rel(l.file), Line: l.no, Msg: warn})
			}
			if err != nil {
				d.problem(l.file, l.no, "%s: %v", name, quoteHint(val, err))
				out = append(out, srcLine{l.file, l.no, ""}) // keeps the run: a lab part is lines in a row
				continue
			}
			out = append(out, srcLine{l.file, l.no, ""})
			for _, t := range block {
				out = append(out, srcLine{l.file, l.no, t})
			}
			out = append(out, srcLine{l.file, l.no, ""})
			continue
		}
		if !ok || name != "include" {
			out = append(out, l)
			continue
		}
		if val == "" {
			d.problem(l.file, l.no, "include needs a file: <!-- include: other.md -->")
			out = append(out, srcLine{l.file, l.no, ""})
			continue
		}
		if path, opts := splitIncludeValue(val); !isDeckFile(filepath.Base(path)) || opts["window"] != "" || opts["id"] != "" {
			// a code file (or Markdown shown in a code window): a fenced code block (lines=, tag=, lang=, title=, hl=, linenos, indent=keep, window options)
			block, err := codeInclude(filepath.Join(filepath.Dir(l.file), path), opts)
			d.Includes = append(d.Includes, filepath.Join(filepath.Dir(l.file), path))
			if err != nil {
				d.problem(l.file, l.no, "include %s: %v", path, quoteHint(val, err))
				out = append(out, srcLine{l.file, l.no, ""})
				continue
			}
			out = append(out, srcLine{l.file, l.no, ""})
			for _, t := range block {
				out = append(out, srcLine{l.file, l.no, t})
			}
			out = append(out, srcLine{l.file, l.no, ""})
			continue
		}
		off := 0 // an AsciiDoc part's leveloffset= (its include line's and the includer's :leveloffset:)
		if m := adocOffsetRE.FindStringSubmatch(val); m != nil {
			val = strings.TrimSpace(val[:len(val)-len(m[0])])
			off, _ = strconv.Atoi(m[1])
		}
		part := map[string]string{} // lines= / tag= of an include::part.adoc[tag=a]: a part of the page
		for m := includePartRE.FindStringSubmatch(val); m != nil; m = includePartRE.FindStringSubmatch(val) {
			part[m[1]], val = m[2], strings.TrimSpace(val[:len(val)-len(m[0])])
		}
		target := filepath.Join(filepath.Dir(l.file), val)
		if contains(stack, target) {
			chain := make([]string, 0, len(stack)+1)
			for _, s := range append(stack, target) {
				chain = append(chain, filepath.Base(s))
			}
			d.problem(l.file, l.no, "include cycle: %s", strings.Join(chain, " -> "))
			out = append(out, srcLine{l.file, l.no, ""})
			continue
		}
		raw, err := os.ReadFile(target)
		if err != nil {
			d.Problems = append(d.Problems, d.colsOf(Problem{File: rel(l.file), Line: l.no, Msg: "include not found: " + val}, l.file, val))
			out = append(out, srcLine{l.file, l.no, ""})
			continue
		}
		d.Includes = append(d.Includes, target)
		rawStr, partNos, missing := includePart(string(raw), part)
		for _, tag := range missing {
			d.Warnings = append(d.Warnings, Problem{File: rel(l.file), Line: l.no, Msg: fmt.Sprintf("include %s: tag %q not found (mark it with tag::%s[] ... end::%s[] in a comment)", val, tag, tag, tag)})
		}
		var lineFrom []int
		if ext := strings.ToLower(filepath.Ext(target)); ext == ".adoc" || ext == ".asciidoc" {
			if d.adoc == nil {
				d.adoc = newAdocShared()
			}
			x0 := len(d.adoc.xrefs)
			r := adocConvertIn(rawStr, target, d.adocAttrs, d.IsDoc(), d.adoc, off) // included AsciiDoc is converted too, with the including file's attributes
			for k := x0; k < len(d.adoc.xrefs); k++ {                               // a part of the page (tag=, lines=): its xrefs at their lines in the file
				d.adoc.xrefs[k].line = sourceLine(partNos, d.adoc.xrefs[k].line)
			}
			rawStr, lineFrom = r.md, r.from
			for _, w := range r.warns {
				w.File = rel(target)
				w.Line = sourceLine(partNos, w.Line)
				d.Warnings = append(d.Warnings, w)
			}
		}
		inc := splitLines(rawStr)
		// a module's own front matter is ignored: the including deck decides
		sub := &Deck{}
		start := sub.frontMatter(target, inc)
		var incLines []srcLine
		for i, t := range inc[start:] {
			incLines = append(incLines, srcLine{target, sourceLine(partNos, sourceLine(lineFrom, start+i+1)), t})
		}
		sep := "---" // a module is its own run of slides
		if d.IsDoc() {
			sep = "" // a lab is one document: a blank line, never an <hr> or a setext heading
		}
		out = append(out, srcLine{l.file, l.no, sep})
		out = append(out, d.expandIncludes(target, incLines, append(stack, target))...)
		out = append(out, srcLine{l.file, l.no, sep})
	}
	return out
}

var adocOffsetRE = regexp.MustCompile(`\s+leveloffset=(-?\d+)\s*$`)

var includePartRE = regexp.MustCompile(`\s+(lines|tag)=(\S+)$`)

// includePart keeps the lines= ranges (5-10,20-24, 5-) or the tag= regions
// of an included page, as Asciidoctor does for include::part.adoc[tag=a]
// anywhere in a page: the text, the line each kept line had in the file, and
// the tags the file does not have. With neither option the page is whole.
func includePart(raw string, opts map[string]string) (string, []int, []string) {
	if opts["lines"] == "" && opts["tag"] == "" {
		return raw, nil, nil
	}
	all := splitLines(raw)
	var keep, missing []string
	var nos []int
	add := func(i int) { keep, nos = append(keep, all[i-1]), append(nos, i) }
	if v := opts["lines"]; v != "" {
		for _, r := range strings.Split(v, ",") {
			a, b, rng := strings.Cut(strings.TrimSpace(r), "-")
			from, _ := strconv.Atoi(a)
			to := from
			if rng {
				if to = len(all); b != "" {
					to, _ = strconv.Atoi(b)
				}
			}
			for i := max(from, 1); i <= min(to, len(all)); i++ {
				add(i)
			}
		}
		return strings.Join(keep, "\n"), nos, nil
	}
	want := strings.Split(opts["tag"], ",")
	open, found := map[string]bool{}, map[string]bool{}
	for i, t := range all {
		if ms := tagMarkRE.FindAllStringSubmatch(t, -1); ms != nil { // marker lines are never shown
			for _, m := range ms {
				open[m[2]], found[m[2]] = m[1] == "tag", true
			}
			continue
		}
		if slices.ContainsFunc(want, func(name string) bool { return open[strings.TrimSpace(name)] }) {
			add(i + 1)
		}
	}
	for _, name := range want {
		if name = strings.TrimSpace(name); !found[name] {
			missing = append(missing, name)
		}
	}
	return strings.Join(keep, "\n"), nos, missing
}

// resolveAdocXrefs writes the links of the AsciiDoc xrefs in the expanded
// lines, against every anchor of the document (includer and includes), and
// reports the ones that name nothing at their own file and line.
func (d *Deck) resolveAdocXrefs(lines []srcLine) {
	if d.adoc == nil {
		return
	}
	seen := map[adocXref]bool{}
	for i := range lines {
		lines[i].text = d.adoc.resolve(lines[i].text, func(x adocXref) {
			x.text, x.plain = "", false
			if !seen[x] {
				seen[x] = true
				d.Warnings = append(d.Warnings, Problem{File: rel(x.file), Line: x.line, Col: x.col, EndCol: x.end, Msg: fmt.Sprintf("AsciiDoc: xref to %q: no anchor or section has that id", x.id)})
			}
		})
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

var headingRE = regexp.MustCompile(`^ {0,3}#{1,6}\s+(.+?)\s*#*\s*$`)

// checkHeadingIDs warns about an id written on two headings of the page
// ({#same} twice, or the same {#cols} on two slides): the page would hold the
// id twice and every link to it reaches the first. The range is the second
// one's #id.
func (d *Deck) checkHeadingIDs(lines []srcLine) {
	seen := map[string]int{}
	var ft fenceTracker
	for _, l := range lines {
		if ft.inFence(l.text) {
			continue
		}
		h := headingRE.FindStringSubmatch(l.text)
		if h == nil {
			continue
		}
		m := titleIDRE.FindStringSubmatch(h[1])
		if m == nil {
			continue
		}
		for _, a := range strings.Fields(m[1]) {
			if a[0] != '#' {
				continue
			}
			first, dup := seen[a]
			if !dup {
				seen[a] = l.no
				continue
			}
			p := Problem{File: rel(l.file), Line: l.no, Msg: fmt.Sprintf("duplicate id: {%s} is already on the heading at line %d, so links reach that one only; give this heading its own id", a, first)}
			if at := strings.LastIndex(l.text, a); at >= 0 && !strings.HasSuffix(strings.ToLower(l.file), "doc") { // AsciiDoc: the line read is not the line written
				p.Col = utf8.RuneCountInString(l.text[:at]) + 1
				p.EndCol = p.Col + utf8.RuneCountInString(a)
			}
			d.Warnings = append(d.Warnings, p)
		}
	}
}

// buildSlides splits on `---` outside fences and builds the slides.
func (d *Deck) buildSlides(lines []srcLine) {
	var chunks [][]srcLine // runs of lines between separators (capped: an append never reaches the next run)
	from := 0
	var ft fenceTracker
	for i, l := range lines {
		if !ft.inFence(l.text) && sepRE.MatchString(l.text) {
			chunks = append(chunks, lines[from:i:i])
			from = i + 1
		}
	}
	chunks = append(chunks, lines[from:len(lines):len(lines)])
	parts := 0
	for _, c := range chunks {
		if d.stopped() {
			return
		}
		c = trimBlank(c)
		if len(c) == 0 {
			continue
		}
		s := d.buildSlide(c, len(d.Slides) == 0)
		if s.Kind == KindSection {
			parts++
			s.Part = parts
		}
		d.Slides = append(d.Slides, s)
	}
	if len(d.Slides) == 0 {
		d.problem(d.Path, 0, "empty deck: start with a `# Title` line")
		return
	}
	if d.Slides[0].Kind != KindTitle && !d.tomlFront { // TOML front matter is reported once, above
		d.problem(d.Path, d.Slides[0].Line, "missing title: a deck starts with a `# H1` title slide")
	}
	if last := d.Slides[len(d.Slides)-1]; len(d.Slides) > 1 && last.Kind == KindSection {
		last.Kind = KindClosing
		last.Part = 0
	}
	d.checkSpeakers()
}

func trimBlank(c []srcLine) []srcLine {
	for len(c) > 0 && strings.TrimSpace(c[0].text) == "" {
		c = c[1:]
	}
	for len(c) > 0 && strings.TrimSpace(c[len(c)-1].text) == "" {
		c = c[:len(c)-1]
	}
	return c
}

func (d *Deck) buildSlide(c []srcLine, first bool) *Slide {
	s := &Slide{Kind: KindContent, File: c[0].file, Line: c[0].no, Dir: filepath.Dir(c[0].file)}
	var body, notes, points []string
	var nos []int // the source line of every body line
	// directives may come before the heading
	for len(c) > 0 {
		t := c[0].text
		if strings.TrimSpace(t) == "" {
			c = c[1:]
			continue
		}
		name, val, ok := ParseDirective(t)
		if !ok {
			break
		}
		if !d.slideDirective(s, c[0], name, val) {
			body, nos = append(body, t), append(nos, c[0].no)
		}
		c = c[1:]
	}
	defer func() { // "## Title {#id}": the id is the slide's anchor, not text
		if m := titleIDRE.FindStringSubmatch(s.Title); m != nil {
			s.Title = strings.TrimSpace(s.Title[:len(s.Title)-len(m[0])])
			var cls []string
			for _, a := range strings.Fields(m[1]) {
				if a[0] == '#' {
					s.Anchor = a[1:]
				} else if !slices.Contains(cls, a[1:]) {
					cls = append(cls, a[1:])
				}
			}
			s.HeadClass = strings.Join(cls, " ")
		}
	}()
	if len(c) > 0 {
		head := c[0].text
		switch {
		case h2RE.MatchString(head):
			s.Title = h2RE.FindStringSubmatch(head)[1]
			c = c[1:]
		case h1RE.MatchString(head):
			s.Title = h1RE.FindStringSubmatch(head)[1]
			s.Kind = KindSection
			if first {
				s.Kind = KindTitle
			}
			c = c[1:]
		}
	}
	// Notes: and Points: are trailing blocks in either order; once inside one,
	// the other's label switches capture so neither swallows the other.
	// Notes[Name]: / Points[Name]: belong to one speaker of `speakers:`.
	var blocks []noteBlock
	label := func(l srcLine) bool {
		if m := notesRE.FindStringSubmatch(l.text); m != nil {
			blocks = append(blocks, noteBlock{name: m[1], named: strings.HasPrefix(l.text, "Notes["), lines: []string{m[2]}, at: l})
			return true
		}
		if m := pointsRE.FindStringSubmatch(l.text); m != nil {
			blocks = append(blocks, noteBlock{points: true, name: m[1], named: strings.HasPrefix(l.text, "Points["), lines: []string{m[2]}, at: l})
			return true
		}
		return false
	}
	var ft fenceTracker
	for _, l := range c {
		if len(blocks) > 0 {
			if !label(l) {
				b := &blocks[len(blocks)-1]
				b.lines = append(b.lines, l.text)
			}
			continue
		}
		if ft.inFence(l.text) {
			body, nos = append(body, l.text), append(nos, l.no)
			continue
		}
		if label(l) {
			continue
		}
		if name, val, ok := ParseDirective(l.text); ok {
			if d.slideDirective(s, l, name, val) {
				continue // consumed
			}
		} else if h1RE.MatchString(l.text) && !strings.HasPrefix(strings.TrimSpace(l.text), "##") {
			d.problem(l.file, l.no, "a second `# H1` inside a slide; separate slides with `---`")
		}
		body, nos = append(body, l.text), append(nos, l.no)
	}
	for len(body) > 0 && strings.TrimSpace(body[0]) == "" { // as TrimSpace below, line by line
		body, nos = body[1:], nos[1:]
	}
	s.Body = strings.TrimSpace(strings.Join(body, "\n"))
	s.Lines = nos[:min(len(nos), strings.Count(s.Body, "\n")+1)]
	for _, b := range blocks {
		if !b.points {
			d.checkMinuteCue(b)
		}
	}
	if speakers := d.Meta.SpeakerList(); len(speakers) > 0 {
		d.voices(s, blocks, speakers)
		return s
	}
	for _, b := range blocks {
		if b.named {
			d.problem(b.at.file, b.at.no, "%s: a speaker's name needs `speakers:` in the front matter", strings.SplitN(b.at.text, ":", 2)[0])
		}
		if b.points {
			points = append(points, b.lines...)
		} else {
			notes = append(notes, b.lines...)
		}
	}
	if len(notes) > 0 {
		if m := minutesRE.FindStringSubmatch(notes[0]); m != nil {
			s.Minutes, _ = strconv.ParseFloat(m[1], 64)
			s.HasMinutes = true
			notes[0] = strings.TrimSpace(minutesRE.ReplaceAllString(notes[0], ""))
		}
	}
	s.Notes = strings.TrimSpace(strings.Join(notes, "\n"))
	s.Points = strings.TrimSpace(strings.Join(points, "\n"))
	return s
}

// noteBlock is one Notes: or Points: block of a slide, its label's name (if any).
type noteBlock struct {
	points bool
	named  bool
	name   string
	lines  []string
	at     srcLine
}

var leadingParentheticalRE = regexp.MustCompile(`^\s*(\([^)]*\))`)
var fullMinutesRE = regexp.MustCompile(`^\(\d+(?:\.\d+)?\s*min\)$`)

// checkMinuteCue catches a planned-time cue that Minutes cannot sum. A
// leading aside without "min" is ordinary narration, not a time cue.
func (d *Deck) checkMinuteCue(b noteBlock) {
	if len(b.lines) == 0 {
		return
	}
	m := leadingParentheticalRE.FindStringSubmatch(b.lines[0])
	if m == nil || !strings.Contains(strings.ToLower(m[1]), "min") || fullMinutesRE.MatchString(m[1]) {
		return
	}
	label := strings.SplitN(b.at.text, ":", 2)[0]
	d.Warnings = append(d.Warnings, Problem{File: rel(b.at.file), Line: b.at.no,
		Msg: fmt.Sprintf("%s: time cue %q cannot be summed; write (N min) with a number", label, m[1])})
}

// voices splits a slide's script by speaker: each Notes block is a voice in
// speaking order (plain Notes: is the first speaker's), each Points block
// joins that speaker's first voice.
func (d *Deck) voices(s *Slide, blocks []noteBlock, speakers []string) {
	who := func(b noteBlock) string {
		if !b.named || strings.TrimSpace(b.name) == "" {
			return speakers[0]
		}
		for _, n := range speakers {
			if strings.EqualFold(n, strings.TrimSpace(b.name)) {
				return n
			}
		}
		d.problem(b.at.file, b.at.no, "%s: %q is not in speakers: (%s)", strings.SplitN(b.at.text, ":", 2)[0], strings.TrimSpace(b.name), strings.Join(speakers, ", "))
		return strings.TrimSpace(b.name)
	}
	for _, b := range blocks {
		if b.points {
			continue
		}
		v := Voice{Speaker: who(b)}
		if m := minutesRE.FindStringSubmatch(b.lines[0]); m != nil {
			v.Minutes, _ = strconv.ParseFloat(m[1], 64)
			v.HasMinutes = true
			b.lines[0] = strings.TrimSpace(minutesRE.ReplaceAllString(b.lines[0], ""))
		}
		v.Notes = strings.TrimSpace(strings.Join(b.lines, "\n"))
		s.Voices = append(s.Voices, v)
	}
	for _, b := range blocks {
		if !b.points {
			continue
		}
		name, pts, i := who(b), strings.TrimSpace(strings.Join(b.lines, "\n")), 0
		for i < len(s.Voices) && s.Voices[i].Speaker != name {
			i++
		}
		if i == len(s.Voices) {
			s.Voices = append(s.Voices, Voice{Speaker: name})
		}
		s.Voices[i].Points = strings.TrimSpace(s.Voices[i].Points + "\n" + pts)
	}
	var notes, points []string
	for _, v := range s.Voices {
		s.Minutes += v.Minutes
		s.HasMinutes = s.HasMinutes || v.HasMinutes
		if v.Notes != "" {
			notes = append(notes, v.Notes)
		}
		if v.Points != "" {
			points = append(points, v.Points)
		}
	}
	s.Notes = strings.Join(notes, "\n\n")
	s.Points = strings.Join(points, "\n\n")
}

// checkSpeakers warns about a speaker of `speakers:` with no lines anywhere.
func (d *Deck) checkSpeakers() {
	for n := range d.Meta.VoiceMap() {
		found := false
		for _, s := range d.Meta.SpeakerList() {
			found = found || strings.EqualFold(s, n)
		}
		if !found {
			d.Warnings = append(d.Warnings, Problem{File: rel(d.Path), Msg: fmt.Sprintf("voices: %s is not in speakers: (%s)", n, d.Meta.Speakers)})
		}
	}
	for _, n := range d.Meta.SpeakerList() {
		said := false
		for _, s := range d.Slides {
			for _, v := range s.Voices {
				said = said || (v.Speaker == n && v.Notes != "")
			}
		}
		if !said {
			d.Warnings = append(d.Warnings, Problem{File: rel(d.Path), Msg: fmt.Sprintf("speakers: %s has no Notes[%s]: lines in the deck", n, n)})
		}
	}
}

// slideDirective applies a slide-level directive and validates body-level
// ones. It returns true when the line is consumed.
func (d *Deck) slideDirective(s *Slide, l srcLine, name, val string) bool {
	kind, known := Directives[name]
	if !known {
		d.problem(l.file, l.no, "unknown directive %q (known: %s)", name, strings.Join(directiveNames(), ", "))
		return true
	}
	switch name {
	case "layout":
		if msg := oneOf("layout", val, Layouts); msg != "" {
			d.problem(l.file, l.no, "%s", msg)
		}
		s.Layout = val
	case "transition":
		f := strings.Fields(val)
		if len(f) == 0 {
			f = []string{""}
		}
		if msg := oneOf("transition", f[0], Transitions); msg != "" {
			d.problem(l.file, l.no, "%s", msg)
		}
		s.Transition = f[0]
		if len(f) > 1 {
			if (f[0] != "morph" && !IsMotionTransition(f[0])) || len(f) > 2 || !morphDurRE.MatchString(f[1]) {
				d.problem(l.file, l.no, "transition: only morph and %s take a length, as in <!-- transition: cube 1.2s --> (s or ms)", strings.Join(MotionTransitions, ", "))
			} else {
				s.MorphDuration = f[1]
			}
		}
	case "background":
		d.checkBackground(l.file, l.no, s.Dir, val)
		s.Background = val
	case "footer":
		s.Footer = val
	case "footer-band":
		if msg := validateMeta("footer-band", val); msg != "" {
			d.problem(l.file, l.no, "%s", msg)
		}
		s.FooterBand = val
	case "labs":
		if m := labLinkRE.FindAllStringSubmatch(val, -1); len(m) > 0 {
			for _, g := range m {
				s.Labs = append(s.Labs, Lab{Text: strings.TrimSpace(g[1]), URL: g[2]})
			}
		} else {
			for _, u := range strings.Split(val, ",") {
				u = strings.TrimSpace(u)
				if u == "" {
					continue
				}
				if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
					d.problem(l.file, l.no, "labs: %q is not an http(s) URL or a [text](url) link", u)
					continue
				}
				s.Labs = append(s.Labs, Lab{URL: u})
			}
		}
		if len(s.Labs) == 0 {
			d.problem(l.file, l.no, "labs needs at least one lab: <!-- labs: [text](https://…) -->")
		}
	case "class":
		s.Classes = append(s.Classes, strings.Fields(val)...)
	case "eyebrow":
		s.Eyebrow = val
	case "svg":
		f := strings.Fields(val)
		if len(f) == 0 || !strings.HasSuffix(strings.ToLower(f[0]), ".svg") {
			d.problem(l.file, l.no, "svg needs a file: <!-- svg: assets/canvas.svg state words -->")
		} else if !exists(filepath.Join(s.Dir, f[0])) {
			d.problem(l.file, l.no, "missing file: %s", f[0])
		}
	case "image":
		if _, err := ParseImageAttrs(val); err != nil {
			d.problem(l.file, l.no, "%v", err)
		}
	case "column":
		if val != "" {
			d.problem(l.file, l.no, "column takes no value")
		}
	case "arrange":
		if _, _, err := ParseArrange(val); err != "" {
			d.problem(l.file, l.no, "%s", err)
		}
	case "animate":
		if msg := oneOf("animate", val, Animates); msg != "" {
			d.problem(l.file, l.no, "%s", msg)
		}
	case "stagger":
		if val != "off" {
			ms, err := strconv.Atoi(strings.TrimSuffix(val, "ms"))
			if err != nil || !strings.HasSuffix(val, "ms") || ms < 0 || ms > 1000 {
				d.problem(l.file, l.no, "stagger needs 0–1000ms or off")
			}
		}
	case "steps":
		if f := strings.Fields(val); len(f) > 0 && f[0] == "reorder" {
			for _, n := range f[1:] {
				if !reorderNumRE.MatchString(n) {
					d.problem(l.file, l.no, "steps: reorder takes the new order as item numbers, as in <!-- steps: reorder 2 4 1 3 -->")
					break
				}
			}
		}
	case "id":
		if !morphIDRE.MatchString(val) {
			d.problem(l.file, l.no, "id needs one name (letters, digits, - or _): <!-- id: warehouse -->")
		}
	}
	return kind == "slide"
}

// IsImagePath reports whether a background value is a relative image path
// rather than a colour or gradient.
func IsImagePath(v string) bool {
	return imageExtRE.MatchString(v) && !strings.ContainsAny(v, "() ")
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func directiveNames() []string {
	names := make([]string, 0, len(Directives))
	for k := range Directives {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// rel shortens an absolute path to one relative to the working directory.
// Rel is p relative to the working directory when it sits below it, else p:
// the file name problems are reported with.
func Rel(p string) string { return rel(p) }

func rel(p string) string {
	if wd, err := os.Getwd(); err == nil {
		if r, err := filepath.Rel(wd, p); err == nil && !strings.HasPrefix(r, "..") {
			return r
		}
	}
	return p
}

// isDeckFile reports whether a filename is a deck source (Markdown or AsciiDoc).
func isDeckFile(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".md") || strings.HasSuffix(l, ".adoc") || strings.HasSuffix(l, ".asciidoc")
}

// List returns the decks in dir: every *.md / *.adoc / *.asciidoc except
// README.md and files whose name starts with `_` or `.` (modules meant only for
// inclusion). A file path is returned as is.
func List(path string) ([]string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() {
		return []string{path}, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !isDeckFile(n) || strings.HasPrefix(n, "_") ||
			strings.HasPrefix(n, ".") || strings.EqualFold(n, "README.md") {
			continue
		}
		out = append(out, filepath.Join(path, n))
	}
	sort.Strings(out)
	return out, nil
}

var (
	demoStepRE = regexp.MustCompile(`^#{2,3}\s.*?\((\d+(?:\.\d+)?)\s*min\)`)
)

// checkDemoMinutes warns when the `### Slide N, "…" (M min)` steps of a demo
// script do not add up to its `duration:`.
func (d *Deck) checkDemoMinutes(lines []srcLine) {
	m := durationRE.FindStringSubmatch(d.Meta.Duration)
	if m == nil {
		return
	}
	want, _ := strconv.ParseFloat(m[1], 64)
	var got float64
	steps := 0
	var ft fenceTracker
	for _, l := range lines {
		if ft.inFence(l.text) {
			continue
		}
		if s := demoStepRE.FindStringSubmatch(strings.TrimSpace(l.text)); s != nil {
			v, _ := strconv.ParseFloat(s[1], 64)
			got += v
			steps++
		}
	}
	if steps > 0 && math.Abs(got-want) > 0.01 {
		d.Warnings = append(d.Warnings, Problem{File: rel(d.Path), Msg: fmt.Sprintf("demo: the script's steps add up to %s min, duration: says %s",
			strconv.FormatFloat(got, 'f', -1, 64), strconv.FormatFloat(want, 'f', -1, 64))})
	}
}

// morphDurRE is the length a morph transition takes (0.8s, 600ms);
// morphIDRE a name the id directive gives a block.
var (
	morphDurRE   = regexp.MustCompile(`^\d+(\.\d+)?m?s$`)
	morphIDRE    = regexp.MustCompile(`^[A-Za-z][\w-]*$`)
	reorderNumRE = regexp.MustCompile(`^[1-9]\d*$`)
)

var durationRE = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*min`)

// docDirectives are the directives a document uses (the rest are deck-only).
var docDirectives = map[string]bool{"tabs": true, "callout": true, "slides": true, "alert": true, "badge": true, "logo": true, "qr": true, "poll": true, "cloud": true, "cards": true, "process": true, "accordion": true,
	"modal": true, "solution": true, "check": true, "hint": true, "open": true, "shell": true, "end": true, "carousel": true, "event": true, "embed": true, "image": true, "animate": true, "arrange": true, "flashcard": true, "greeting": true}

// HasFeature reports whether the front matter's feature: list names f
// (none, anywhere in the list, turns every inherited feature off).
func (m Meta) HasFeature(f string) bool {
	on := false
	for _, v := range strings.Split(m.Feature, ",") {
		switch strings.TrimSpace(v) {
		case "none":
			return false
		case f:
			on = true
		}
	}
	return on
}

// ParseArrange reads an arrange directive's value: NAME, then optionally
// "· one by one" (each click places one more item). err is a problem.
func ParseArrange(val string) (kind string, each bool, err string) {
	f := strings.Fields(strings.ReplaceAll(val, "·", " "))
	if len(f) == 0 {
		return "", false, "arrange needs one of " + strings.Join(Arranges, ", ")
	}
	if msg := oneOf("arrange", f[0], Arranges); msg != "" {
		return "", false, msg
	}
	switch strings.Join(f[1:], " ") {
	case "":
	case "one by one":
		each = true
	default:
		return "", false, "arrange: after the name only \"· one by one\" (got " + strings.Join(f[1:], " ") + ")"
	}
	return f[0], each, ""
}
