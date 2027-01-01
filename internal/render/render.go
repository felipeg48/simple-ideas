// Package render turns a parsed deck into one self-contained HTML page:
// CSS, JS, SVG canvases and images are inlined; the only optional network
// resource is the Mermaid script, loaded when a deck has a mermaid fence.
package render

import (
	"context"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mdx"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
)

// MermaidURL is the default Mermaid script (pinned); `mermaid:` in front
// matter overrides it, `mermaid: off` keeps mermaid fences as code.
const MermaidURL = "https://cdn.jsdelivr.net/npm/mermaid@11.4.1/dist/mermaid.min.js"

// Options control a render.
type Options struct {
	// Ctx, when set, stops a render early once it is done (a preview its
	// client cancelled or a newer request superseded): slides, document parts,
	// guide pages, code blocks and diagrams check it. The result of a stopped
	// render is incomplete; the caller drops it.
	Ctx context.Context
	// partials memoises the guide partials (_header.md, _footer.md,
	// _cover.md) read during one RenderGuide: every page asks for them.
	partials *sync.Map
	// LiveReload adds the si play reload client (EventSource on /_si/events).
	LiveReload bool
	// Dev upgrades the reload client to an in-place hot reload (si play --dev):
	// it morphs the changed slides without a full-page refresh, preserving the
	// current slide, step and overview, and shows a parse-error overlay.
	Dev bool
	// ShowProblems shows a banner listing the deck problems (si play).
	ShowProblems bool
	// UserCSS is extra CSS loaded in the si.user layer, after the theme.
	UserCSS []Stylesheet
	// Media says how images, videos and background files are referenced.
	Media MediaMode
	// SharedAssets (si build --share-assets, or --no-inline-media) links the
	// large libraries of a folder or site build (three.js for 3D mind maps)
	// from ShareDir, written once, instead of inlining them into every page;
	// a page then needs that folder beside it. AssetPrefix is set per page
	// ("../" for each folder level below the build's root).
	SharedAssets bool
	AssetPrefix  string
	// ThemeCSS, when set, is the theme as CSS text (a theme file being edited
	// in the Studio): it wins over Theme and the front matter.
	ThemeCSS string
	// Theme overrides the deck's `theme:` front matter; empty keeps it.
	Theme string
	// Config is an optional si.conf: default theme, key remaps, feature toggles.
	Config *config.Config
	// Terminal enables the play terminal drawer in the page (SI_CONFIG.terminal).
	// Set only by si play on a loopback address; always false for build/export,
	// so a self-contained deck never loads the terminal runtime.
	Terminal  bool
	LabServer bool // si lab: the page is one learner's lab (the workspace starts split)
	// Checks shows a lab check's ✓ Check button (POST /_si/check). Set only
	// by si play on a loopback address with the terminal on.
	Checks bool
	// Relay sends a course's result events through the si server's
	// /_si/relay (signed there, the webhook URL kept off the page).
	Relay bool
	// Class sends every course result event, as JSON, to the si server's
	// live class view (si serve --class, POST /_si/class/event), beside any
	// webhook the course has.
	Class bool
	// Remote joins the page to the `si play --remote` relay (SI_CONFIG.remote):
	// presenter state, commands and ink also travel over /_si/remote/*.
	// Play only; a built deck keeps BroadcastChannel alone.
	Remote bool
	// RemoteQR is what the q key shows on the presenting laptop under
	// si play --remote: the role links and their QR codes. Loopback play pages
	// only (it carries the remote key), never the remote listener or a build.
	RemoteQR *RemoteQR
	// NoSpeakerText leaves every Notes: and Points: out of the page: the
	// audience's view of a deck (si play --audience).
	NoSpeakerText bool
	// VoiceServer: the page asks si play for each part of the script it
	// auto-plays (GET /_si/voice/<slide>/<part>.wav). Play only.
	VoiceServer bool
	// VoiceAudio, when set, is the audio of one part of a slide's script
	// (slide and part from 0) for auto-play: a relative URL or a data URI,
	// "" for none (si build --autoplay).
	VoiceAudio func(slide, part int) string
	// Autoplay primes the Auto-play bar when the page opens (si play --autoplay).
	Autoplay bool
	// Pages are the other pages find (/) offers (see Pages); nil offers none.
	Pages []Page
	// Prev and Next link a lab to its neighbours built from the same
	// directory (si build); empty Href means no link.
	Prev, Next DocLink
	// Guide is the guide a page belongs to (its _nav.md); nil for a page
	// outside a guide. It gives the sidebar, breadcrumb, Prev / Next (which
	// then replace Prev and Next), the edit link and the shared partials.
	Guide *deck.Guide
	// Chapter is a book page's number ("3", "A"; "" for front matter) and
	// ChapterKind its kind ("Chapter", "Appendix"): sections, figures and
	// tables are numbered from it. Set by RenderGuide for a book.
	Chapter, ChapterKind string
	// BookPDF is the href of the book's PDF, shown on the cover and the bar.
	BookPDF  string
	bookPage string // a generated book page: "cover", "contents", "index", "book"
	// Instructor builds a course for the instructor (si build --instructor,
	// si play): the instructor demos, the decks' speaker notes, the
	// instructor notes and the lab solutions open. False is the learner's.
	Instructor bool
	coursePage string // a generated course page: "home", "complete"; "" for a lesson
}

// DocLink is a link to another lab page.
type DocLink struct{ Href, Title string }

// Result is a rendered deck.
type Result struct {
	HTML     []byte
	Problems []deck.Problem // deck problems plus render problems (missing images, ...)
	Warnings []deck.Problem // non-fatal: large inlined files
	Media    []MediaFile    // files to copy next to the HTML (MediaCopy)
	Steps    int
	Canvases int
	// SlideSteps is each slide's build step count (the runtime's last step),
	// in slide order: a deck only.
	SlideSteps []int
	// CanvasFiles are the SVG files the page inlines as canvases (absolute
	// paths, in order of first use): si build copies them into a project
	// structure's animation folder.
	CanvasFiles []string

	// documents: what a whole-book pass needs after the page is rendered
	body   string            // the page's text (the main column's content)
	toc    []tocEntry        // its h2 / h3 headings
	labels map[string]string // id -> "Section 1.2", "Figure 1.1", "Table 1.1"
}

// mathErrRE is a formula si could not draw: its error and its LaTeX.
var mathErrRE = regexp.MustCompile(`(?s)<math data-si-math-error="([^"]*)".*?<annotation encoding="application/x-tex">(.*?)</annotation>`)

// mathOpenRE is a $$ block that was never closed: the line of its $$ in the text read.
var mathOpenRE = regexp.MustCompile(`<math [^>]*` + mdx.Unclosed + `="(\d+)"`)

// findTeX is where a formula's LaTeX is in file, at line from or below: its
// line, its 1-based character columns (the $ signs included, end
// exclusive) and the line to look from for the next one. Not found (an
// include, AsciiDoc written otherwise): line def, no columns.
func (dr *deckRenderer) findTeX(file string, from int, tex string, def int) (line, col, end, next int) {
	if dr.srcLines == nil {
		dr.srcLines = map[string][]string{}
	}
	lines, ok := dr.srcLines[file]
	if !ok {
		if b, err := os.ReadFile(file); err == nil {
			lines = strings.Split(string(b), "\n")
		}
		dr.srcLines[file] = lines
	}
	first := strings.TrimSpace(strings.SplitN(tex, "\n", 2)[0])
	if first == "" {
		return def, 0, 0, from
	}
	for i := max(from, 1) - 1; i < len(lines); i++ {
		l := lines[i]
		at := strings.Index(l, first)
		if at < 0 {
			continue
		}
		stop := at + len(first)
		if s := strings.LastIndex(l[:at], "$"); s >= 0 && strings.TrimSpace(strings.Trim(l[s:at], "$")) == "" {
			at = s
		}
		if e := strings.Index(l[stop:], "$"); e >= 0 && strings.TrimSpace(l[stop:stop+e]) == "" {
			stop += e
			for stop < len(l) && l[stop] == '$' {
				stop++
			}
		}
		return i + 1, utf8.RuneCountInString(l[:at]) + 1, utf8.RuneCountInString(l[:stop]) + 1, i + 1
	}
	return def, 0, 0, from
}

// headAttrs are a slide heading's class and id attributes: si-heading plus
// its own {.class}, and its own {#id}, else a slug of its title (rendered
// already as title) unique in the deck (#slug opens that slide).
func (dr *deckRenderer) headAttrs(s *deck.Slide, title string) string {
	if dr.deckSlugs == nil {
		dr.deckSlugs = newSlugger()
	}
	a := ` class="si-heading"`
	if s.HeadClass != "" {
		a = ` class="si-heading ` + html.EscapeString(s.HeadClass) + `"`
	}
	id := s.Anchor
	if id != "" {
		dr.deckSlugs[id] = true
	} else if s.Title != "" {
		id = dr.deckSlugs.slug(html.UnescapeString(plain(title)))
	} else {
		return a
	}
	return a + ` id="` + html.EscapeString(id) + `"`
}

type deckRenderer struct {
	srcLines      map[string][]string  // source files' lines, read once, for diagnostics at a line and column
	post          []config.Postprocess // the project's postprocess.NAME rules (nil: not read yet)
	d             *deck.Deck
	opt           Options
	md            goldmark.Markdown
	deckSlugs     slugger // heading ids across a deck's slides
	fnSeq         int     // slide bodies rendered: each one's footnote id prefix
	lastState     map[string][]string
	words         map[string]bool
	files         map[string]string
	svgN          int
	stageN        int
	quizN         int               // quizzes on the page, for unique input names
	fcDir         string            // the folder of the flash card file being drawn (<!-- flashcard: other.md#3 -->)
	flashcard     bool              // flash cards on the page: flashcard.css (and flashcard.js in a document)
	greeting      map[string]bool   // greeting cards on the page, by occasion: greeting.css, greeting.js and the occasions' faces
	callouts      map[ast.Node]bool // fenced code blocks followed by a <N> callout list
	sec, fig, tbl int               // book: section, figure and table counters of the chapter
	labels        map[string]string // book: id -> label of numbered sections, figures, tables
	cur           *slideCtx         // the slide being rendered, for the stage fence's steps
	mermaid       bool
	mindmap       bool                    // a ```mindmap fence: the page loads mindmap.css and mindmap.js
	infographic   bool                    // an infographic: the page loads infographic.css
	codewin       bool                    // a code window: the page loads codewin.css and codewin.js
	videoplayer   bool                    // a ```video fence: the page loads videoplayer.css and videoplayer.js
	timeline      bool                    // a timeline: the page loads timeline.css and timeline.js
	chart         bool                    // a ```chart fence: the page loads infographic.css and chart.js
	motion        bool                    // a document with animate: or a steps: list mode: the page loads build.css and build.js
	charts        map[ast.Node][]chartSrc // the first fence of each chart show and its fences
	scene         bool                    // a ```scene fence: the page loads scene.css and scene.js
	model3d       bool                    // a ```3d fence: the page loads model3d.css, three.js and model3d.js
	arrange       bool                    // an arrange directive: the page loads arrange.css and arrange.js
	diagram       bool                    // a ```kanban, ```gantt or ```sequence fence: diagram.css and diagram.js
	dgN           int                     // diagrams drawn so far (their clip ids)
	dgWidth       string                  // a portrait diagram page lays its diagrams out this wide (width=)
	cw            map[ast.Node]*cwShow    // the first fence of each code window and its steps
	mindmap3d     bool                    // a map starts in 3D: three.js and mindmap3d.js are inlined too
	mmN           int                     // ```mindmap fences so far (ids of their fallback lists, their build steps)
	curDir        string                  // directory of the part being rendered (fences resolve paths against it)
	themeName     string                  // resolved theme name (or "custom" for a CSS-file theme)
	themeCSS      string                  // the si.theme layer CSS for this deck
	fontsCSS      string                  // fonts: inlined @font-face rules and font tokens (fonts.go)
	designPics    map[ast.Node]bool       // design pages: the drawings of pairs (design.go)
	designEmbed   bool                    // a design page is embedded here: carry its CSS
	fontSubsets   []string                // fonts-subset: the subsets kept from a split family
	anims         []animEntry             // resolved break-timer animations (empty if none)
	problems      []deck.Problem
	warnings      []deck.Problem
	wmDone        bool   // watermark resolved once (deck-level)
	wmKind        string // "" | "text" | "img"
	wmText        string // watermark text
	wmImg         string // watermark image as a data URI (inlined once)
	runbookJSON   string // window.SI_RUNBOOK payload (play terminal drawer); "" if no runbook
	demosJSON     string // window.SI_DEMOS payload (play terminal drawer); "" if no demos
	doc           bool   // rendering a lab document (type: lab), not slides
}

// animEntry is one resolved break-timer animation: its name, kind ("js"/"svg")
// and source. timer.animation may name several (comma-separated), which the HUD
// offers as a toggle.
type animEntry struct{ name, kind, code string }

func (dr *deckRenderer) at(sc *slideCtx, format string, a ...any) deck.Problem {
	p := deck.Problem{File: dr.d.Path, Msg: fmt.Sprintf(format, a...)}
	if sc != nil {
		p.File, p.Line = sc.s.File, sc.s.Line
		if n := refLine(strings.Split(sc.s.Body, "\n"), p.Msg); n > 0 { // the line that names the file
			p.Line = sc.s.BodyLine(n)
		}
		if ref := refFile(p.Msg); ref != "" { // and where on it (an AsciiDoc :imagesdir: is not in the line)
			l := dr.d.SourceLine(sc.s.File, p.Line)
			for {
				if at := strings.Index(l, ref); at >= 0 {
					p.Col, p.EndCol = deck.Cols(l, at, at+len(ref))
					break
				}
				_, rest, ok := strings.Cut(ref, "/")
				if !ok {
					break
				}
				ref = rest
			}
		}
	}
	if wd, err := os.Getwd(); err == nil {
		if r, err := filepath.Rel(wd, p.File); err == nil && !strings.HasPrefix(r, "..") {
			p.File = r
		}
	}
	return p
}

func (dr *deckRenderer) problem(sc *slideCtx, format string, a ...any) {
	dr.problems = append(dr.problems, dr.at(sc, format, a...))
}

func (dr *deckRenderer) warn(sc *slideCtx, format string, a ...any) {
	dr.warnings = append(dr.warnings, dr.at(sc, format, a...))
}

// Deck renders a parsed deck.
func Deck(d *deck.Deck, opt Options) Result {
	if d.IsDoc() {
		return Document(d, opt)
	}
	dr := &deckRenderer{d: d, opt: opt, lastState: map[string][]string{}, words: map[string]bool{}, files: map[string]string{}}
	dr.md = dr.markdown()
	var slides strings.Builder
	res := Result{}
	dr.resolveTheme()
	dr.resolveAnim()
	dr.resolveRunbook()
	dr.resolveDemos()
	topics := Topics(d)
	for i, s := range d.Slides {
		if opt.stopped() {
			return res
		}
		sh, sc := dr.slide(s, i+1, topics[i])
		slides.WriteString(sh)
		res.Steps += sc.steps
		res.SlideSteps = append(res.SlideSteps, sc.steps)
		res.Canvases += len(sc.canvases)
		for _, c := range sc.canvases {
			if p := filepath.Join(s.Dir, c.path); !slices.Contains(res.CanvasFiles, p) {
				res.CanvasFiles = append(res.CanvasFiles, p)
			}
		}
	}
	if opt.stopped() {
		return res
	}
	dr.finish(&res)
	res.HTML = dr.page(slides.String(), res.Problems, opt)
	return res
}

// stopped reports whether the render's context is done.
func (o *Options) stopped() bool { return o.Ctx != nil && o.Ctx.Err() != nil }

// finish collects the parser and render problems, warnings and media files.
func (dr *deckRenderer) finish(res *Result) {
	res.Problems = append(append([]deck.Problem{}, dr.d.Problems...), dr.problems...)
	res.Warnings = append(append([]deck.Problem{}, dr.d.Warnings...), dr.warnings...)
	for src, rel := range dr.files {
		res.Media = append(res.Media, MediaFile{Src: src, Rel: rel})
	}
	sort.Slice(res.Media, func(i, j int) bool { return res.Media[i].Rel < res.Media[j].Rel })
}

func (dr *deckRenderer) slide(s *deck.Slide, n, topic int) (string, *slideCtx) {
	sc := &slideCtx{s: s}
	body := dr.postprocess(dr.toHTML(s.Body, sc), s.Dir, sc)
	// remember where this slide leaves each canvas, for relative states
	for _, c := range sc.canvases {
		state := c.base
		for _, ops := range sc.ops {
			state = applyOps(state, ops)
		}
		dr.lastState[c.path] = state
	}
	classes := []string{"si-slide", "si-" + string(s.Kind)}
	bgClasses, style, layer := dr.background(s, sc)
	if s.MorphDuration != "" {
		style = strings.TrimSuffix(style, ";")
		if style != "" {
			style += ";"
		}
		if s.Transition == "morph" {
			style += "--si-morph-duration:" + s.MorphDuration
		} else {
			style += "--si-tx-duration:" + s.MorphDuration
		}
	}
	classes = append(classes, bgClasses...)
	classes = append(classes, s.Classes...)
	layout := s.Layout
	if layout == "" {
		layout = "default"
	}
	if len(s.Labs) > 0 {
		classes = append(classes, "si-lab")
		layout = "center"
	}
	title := dr.inline(s.Title) // data-title is its text: a formula as its LaTeX, no $ or markup
	var b strings.Builder
	fmt.Fprintf(&b, `<section class="%s" id="s%d" data-title="%s" data-layout="%s"`,
		html.EscapeString(strings.Join(classes, " ")), n, html.EscapeString(html.UnescapeString(plain(title))), layout)
	fmt.Fprintf(&b, ` data-topic="%d"`, topic)
	if s.Transition != "" {
		fmt.Fprintf(&b, ` data-transition="%s"`, s.Transition)
	}
	if s.HasMinutes {
		fmt.Fprintf(&b, ` data-minutes="%s"`, strconv.FormatFloat(s.Minutes, 'f', -1, 64))
	}
	if style != "" {
		fmt.Fprintf(&b, ` style="%s"`, html.EscapeString(style))
	}
	fmt.Fprintf(&b, ` data-src="%s:%d">`+"\n", html.EscapeString(filepath.Base(s.File)), s.Line)
	b.WriteString(layer)
	b.WriteString(dr.watermark(sc))
	b.WriteString(`<div class="si-inner">` + "\n")
	bodyClass := "si-body"
	if sc.cols {
		bodyClass += " si-cols"
	}
	eyebrow := ""
	if s.Eyebrow != "" {
		eyebrow = `<p class="si-kicker">` + html.EscapeString(s.Eyebrow) + "</p>\n"
	}
	switch {
	case len(s.Labs) > 0:
		b.WriteString(dr.labSlide(s))
	case s.Kind == deck.KindTitle || s.Kind == deck.KindClosing:
		b.WriteString(eyebrow)
		b.WriteString(dr.userPost(fmt.Sprintf(`<h1%s>%s</h1>`, dr.headAttrs(s, title), title)) + "\n")
		if body != "" {
			fmt.Fprintf(&b, `<div class="si-sub %s">%s</div>`+"\n", bodyClass, body)
		}
		if s.Kind == deck.KindTitle {
			if by := strings.Trim(dr.d.Meta.Author+" · "+dr.d.Meta.Date, " ·"); by != "" {
				fmt.Fprintf(&b, `<p class="si-byline">%s</p>`+"\n", html.EscapeString(by))
			}
			if notice := copyrightLine(dr.d.Meta.Year, dr.d.Meta.Copyright); notice != "" {
				fmt.Fprintf(&b, `<p class="si-colophon">%s</p>`+"\n", html.EscapeString(notice))
			}
		}
	case s.Kind == deck.KindSection:
		if eyebrow == "" {
			eyebrow = fmt.Sprintf(`<p class="si-kicker">Part %d</p>`+"\n", s.Part)
		}
		b.WriteString(eyebrow)
		b.WriteString(dr.userPost(fmt.Sprintf(`<h1%s>%s</h1>`, dr.headAttrs(s, title), title)) + "\n")
		if body != "" {
			fmt.Fprintf(&b, `<div class="si-sub %s">%s</div>`+"\n", bodyClass, body)
		}
	default:
		if s.Title != "" || eyebrow != "" {
			h := ""
			if s.Title != "" {
				h = dr.userPost(`<h2` + dr.headAttrs(s, title) + `>` + title + `</h2>`) // the project's postprocessors see slide titles too
			}
			fmt.Fprintf(&b, `<header class="si-head">%s%s</header>`+"\n", strings.TrimSuffix(eyebrow, "\n"), h)
		}
		fmt.Fprintf(&b, `<div class="%s">%s</div>`+"\n", bodyClass, body)
	}
	b.WriteString("</div>\n")
	b.WriteString(dr.footer(s))
	if (s.Notes != "" || s.HasMinutes) && !dr.opt.NoSpeakerText {
		// [CLICK] in the script marks where the speaker advances (a build step,
		// a canvas change, the next slide): a cue in the teleprompter, never read aloud
		clicks := 0
		script := func(md string) string {
			md, cues := dr.toolCues(sc, md)
			h := dr.postprocess(dr.toHTML(md, nil), s.Dir, sc)
			clicks += len(clickCueRE.FindAllStringIndex(h, -1))
			return cues.Replace(clickCueRE.ReplaceAllString(h, `<span class="si-cue">click</span>`))
		}
		var notes string
		if len(s.Voices) == 0 {
			notes = script(s.Notes)
		}
		// two presenters: one part per voice; data-step is the build step it starts on
		for _, v := range s.Voices {
			if v.Notes != "" {
				notes += fmt.Sprintf(`<div class="si-voice" data-speaker="%s" data-minutes="%s" data-step="%d">`, html.EscapeString(v.Speaker), strconv.FormatFloat(v.Minutes, 'f', -1, 64), clicks) + script(v.Notes) + "</div>"
			}
		}
		if clicks > 0 && (clicks < sc.steps || clicks > sc.steps+1) {
			dr.warnings = append(dr.warnings, dr.at(sc, "notes: %d [CLICK] cue(s) for %d build step(s): one per step, plus at most one for the next slide (auto-play advances at each cue)", clicks, sc.steps))
		}
		if sc.steps > 0 && (len(sc.canvases) > 0 || strings.Contains(body, `class="si-stage`) || strings.Contains(body, `class="si-cw"`)) && firstClickBeforeNarration(s) {
			dr.warn(sc, "notes: [CLICK] comes before narration of the visible step 0; speak about the initial state before advancing")
		}
		fmt.Fprintf(&b, `<aside class="si-notes" hidden>%s</aside>`+"\n", notes)
	}
	if s.Points != "" && !dr.opt.NoSpeakerText {
		points := ""
		if len(s.Voices) == 0 {
			points = dr.postprocess(dr.toHTML(s.Points, nil), s.Dir, sc)
		}
		for _, v := range s.Voices {
			if v.Points != "" {
				points += fmt.Sprintf(`<div class="si-voice" data-speaker="%s">`, html.EscapeString(v.Speaker)) + dr.postprocess(dr.toHTML(v.Points, nil), s.Dir, sc) + "</div>"
			}
		}
		fmt.Fprintf(&b, `<aside class="si-points" hidden>%s</aside>`+"\n", points)
	}
	b.WriteString("</section>\n")
	return b.String(), sc
}

// firstClickBeforeNarration uses the same spoken parts as auto-play, so
// presenter-tool badges and Markdown formatting do not count as words.
func firstClickBeforeNarration(s *deck.Slide) bool {
	spoken := false
	for _, p := range s.Parts() {
		if p.Click {
			return !spoken
		}
		spoken = spoken || p.Text != ""
	}
	return false
}

var (
	imgSrcRE   = regexp.MustCompile(`(<img\b[^>]*?\ssrc=")([^"]+)"`)
	clickCueRE = regexp.MustCompile(`\[(?i:click)\]`)
	mdLinkRE   = regexp.MustCompile(`(href=")([^"#:]+)\.(?:md|adoc|asciidoc)(#[^"]*)?"`)
	tagRE      = regexp.MustCompile(`<[^>]+>|[*_` + "`" + `]`)
)

// postprocess resolves relative images (data URI, link or copy) and points
// .md links at the generated .html pages.
// labPillRE is a link to tab:Name or file:path[#line].
var labPillRE = regexp.MustCompile(`<a href="(tab|file):([^"]*)">(.*?)</a>`)

func (dr *deckRenderer) postprocess(h, dir string, sc *slideCtx) string {
	if strings.Contains(h, "data-si-math-error") { // a formula with LaTeX si does not draw
		from := 0 // the same formula twice on a slide: the second is further down
		for _, m := range mathErrRE.FindAllStringSubmatch(h, -1) {
			p := dr.at(sc, "math: %s (drawn in red; see si rules math)", html.UnescapeString(m[1]))
			if sc != nil {
				p.Line, p.Col, p.EndCol, from = dr.findTeX(sc.s.File, max(sc.s.Line, from), html.UnescapeString(m[2]), p.Line)
			}
			dr.warnings = append(dr.warnings, p)
		}
	}
	if strings.Contains(h, mdx.Unclosed) { // a $$ with no closing $$: the rest of the text became its formula
		for _, m := range mathOpenRE.FindAllStringSubmatch(h, -1) {
			p := dr.at(sc, "math: this $$ has no closing $$, so everything below it is read as one formula (close it with a $$ line)")
			if sc != nil {
				n, _ := strconv.Atoi(m[1])
				if lines := strings.Split(sc.s.Body, "\n"); n < len(lines) {
					if at := strings.Index(lines[n], "$$"); at >= 0 {
						p.Line, p.Col = sc.s.BodyLine(n), utf8.RuneCountInString(lines[n][:at])+1
						p.EndCol = p.Col + 2
					}
				}
			}
			dr.warnings = append(dr.warnings, p)
		}
	}
	// a lab's pills: [SQL](tab:SQL) jumps to a shell tab, [the editor](file:app.py#33) opens a file at a line
	h = labPillRE.ReplaceAllString(h, `<a class="si-lab-pill" data-kind="$1" data-target="$2" href="#" role="button">$3</a>`)
	h = videoImgRE.ReplaceAllString(h, `<video controls preload="metadata" playsinline src="$1"></video>`)
	h = imgSrcRE.ReplaceAllStringFunc(h, func(s string) string {
		m := imgSrcRE.FindStringSubmatch(s)
		src := html.UnescapeString(m[2])
		if isExternal(src) {
			return s
		}
		uri, ok := dr.media(dir, src, sc)
		if !ok {
			dr.problem(sc, "missing file: %s", src)
			return s
		}
		return m[1] + html.EscapeString(uri) + `"`
	})
	h = mediaTagRE.ReplaceAllStringFunc(h, func(tag string) string {
		extra := "" // a document's ![](x.mp4) plays in the si player, with the captions and chapters beside it
		if m := videoSrcRE.FindStringSubmatch(tag); m != nil && dr.doc && strings.HasPrefix(tag, docVideoTag) && !isExternal(m[1]) {
			video := filepath.Join(dir, filepath.FromSlash(cleanSrc(html.UnescapeString(m[1]))))
			capFile, chapFile := vpSidecars(video, "", "")
			tracks, chapters := vpTrack(capFile, dr.d.Meta.Lang, false), vpChapters(chapFile)
			tag = strings.Replace(tag, `<video `, `<video data-si-player`+chapters+` `, 1)
			extra = tracks
			dr.videoplayer = true
		}
		if m := videoSrcRE.FindStringSubmatch(tag); m != nil && !strings.Contains(tag, ` poster="`) && !strings.Contains(tag, "si-bg-media") && !isExternal(m[1]) {
			// a video without a still gets its first frame (<video>.poster.jpg)
			if still := autoPoster(filepath.Join(dir, filepath.FromSlash(cleanSrc(html.UnescapeString(m[1]))))); still != "" {
				if r, err := filepath.Rel(dir, still); err == nil {
					tag = strings.Replace(tag, `<video `, `<video poster="`+html.EscapeString(filepath.ToSlash(r))+`" `, 1)
				}
			}
		}
		tag = mediaSrcRE.ReplaceAllStringFunc(tag, func(attr string) string {
			m := mediaSrcRE.FindStringSubmatch(attr)
			src := html.UnescapeString(m[3])
			if isExternal(src) || src == "" {
				return attr
			}
			var uri string
			var ok bool
			if m[2] == "poster" {
				uri, ok = dr.media(dir, src, sc)
			} else {
				uri, ok = dr.fileLink(dir, src, sc)
			}
			if !ok {
				dr.problem(sc, "missing file: %s", src)
				return attr
			}
			return m[1] + m[2] + `="` + html.EscapeString(uri) + `"`
		})
		return tag + extra
	})
	h = hrefRE.ReplaceAllStringFunc(h, func(s string) string {
		m := hrefRE.FindStringSubmatch(s)
		href := html.UnescapeString(m[1])
		if !linkedFile(href) {
			return s
		}
		uri, ok := dr.fileLink(dir, href, sc)
		if !ok {
			if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(cleanSrc(href)))); err != nil {
				dr.problem(sc, "missing file: %s", href)
			}
			return s // or a folder: a sub-guide, served as it is
		}
		if i := strings.IndexAny(href, "?#"); i >= 0 {
			uri += href[i:]
		}
		return strings.Replace(s, `href="`+m[1]+`"`, `href="`+html.EscapeString(uri)+`"`, 1)
	})
	return mdLinkRE.ReplaceAllString(h, `${1}${2}.html${3}"`)
}

var (
	// videoImgRE is an <img> whose src is a video: it becomes a player.
	videoImgRE = regexp.MustCompile(`<img\b[^>]*?\ssrc="([^"]+\.(?i:mp4|webm|mov|m4v|ogv))"[^>]*>`)
	// mediaTagRE is a <video>, <audio> or <source> start tag; mediaSrcRE its
	// src and poster attributes.
	mediaTagRE = regexp.MustCompile(`<(?:video|audio|source)\b[^>]*>`)
	mediaSrcRE = regexp.MustCompile(`(\s)(src|poster)="([^"]*)"`)
	videoSrcRE = regexp.MustCompile(`^<video\s[^>]*?\bsrc="([^"]+)"`)
)

// rendered are the extensions of pages si renders itself (or writes): a link
// to one is a page link, checked with the guide, never copied.
var rendered = map[string]bool{"": true, ".md": true, ".adoc": true, ".asciidoc": true, ".html": true, ".htm": true}

// linkedFile reports whether href is a relative link to a local file the
// build copies beside the page (a PDF, a zip, a video), not a page or anchor.
func linkedFile(href string) bool {
	p := cleanSrc(href)
	if p == "" || isExternal(href) || strings.HasPrefix(p, "/") || strings.HasSuffix(p, "/") {
		return false
	}
	return !rendered[strings.ToLower(filepath.Ext(p))]
}

func plain(s string) string {
	if strings.Contains(s, "<math ") { // a formula is its LaTeX, once: not its MathML's letters and then the LaTeX
		s = mathTextRE.ReplaceAllString(s, "$1")
	}
	return strings.TrimSpace(markRE.ReplaceAllString(tagRE.ReplaceAllString(s, ""), "$1"))
}

// mathTextRE is a drawn formula and the source it keeps in its annotation.
var mathTextRE = regexp.MustCompile(`(?s)<math [^>]*>.*?<annotation encoding="[^"]*">(.*?)</annotation></semantics></math>`)

// markRE is a ==highlight== mark, dropped from plain text (titles, search).
var markRE = regexp.MustCompile(`==([^=\n]+?)==`)

// Topics numbers the overview column of every slide: 0 for the framing slides
// at the start of the deck (title, agenda), then a new topic at each section
// slide or at each included file that has no section slide of its own, so a
// deck split into `## …` modules still gets one column per module.
func Topics(d *deck.Deck) []int {
	out := make([]int, len(d.Slides))
	topic, n, prevFile, prevSection := 0, 0, "", false
	for i, s := range d.Slides {
		switch {
		case s.Kind == deck.KindSection:
			n++
			topic = n
		case s.File != prevFile && s.File != d.Path && !prevSection:
			n++ // an included module that starts without a section slide
			topic = n
		}
		out[i] = topic
		prevFile, prevSection = s.File, s.Kind == deck.KindSection
	}
	return out
}

// RemoteQR is the q overlay of si play --remote: one card per role link.
type RemoteQR struct {
	Links    []RemoteLink `json:"links"`
	Audience *RemoteLink  `json:"audience,omitempty"` // si play --audience: fills <!-- qr: audience --> (SVG in currentColor)
	Also     []string     `json:"also,omitempty"`     // other addresses of this machine the links work on
}

// RemoteLink is one role (or the deck picker) and its QR code as SVG.
type RemoteLink struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	SVG  string `json:"svg"`
}
