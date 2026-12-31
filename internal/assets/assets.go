// Package assets holds the embedded web files (layout CSS, theme CSS, deck
// runtime, presenter window) and the styling contract: the --si-* tokens,
// the .si-* hooks and the built-in theme values.
package assets

import (
	"embed"
	"encoding/json"
	"io/fs"
	"sort"
	"strings"
)

// LayoutCSS is the unlayered layout mechanics (fluid sizing, slides,
// transitions, steps, overview, print, reduced motion), after BuildCSS so
// its print and overview rules win.
var LayoutCSS = BuildCSS + layoutCSS

//go:embed web/layout.css
var layoutCSS string

// BuildCSS and BuildJS are the build animations (animate:, steps:
// focus|deal|reorder|carousel), shared by decks and documents; a document
// page carries them only when it has one (render/document.go).
//
//go:embed web/build.css
var BuildCSS string

//go:embed web/build.js
var BuildJS string

// ThemeLooksCSS is the built-in look in the si.theme layer.
//
//go:embed web/theme.css
var ThemeLooksCSS string

// DeckJS is the deck runtime.
//
// It lives in web/deck/ as one file per feature (core and steps, navigation
// and overview, modes and find, presenter and code tabs, annotate, the
// terminal hook and keys, media and print), joined in name order into one script: the parts are pieces of one
// function, so the joined text is exactly the runtime the page gets.
var DeckJS = BuildJS + joinParts(deckFS, "web/deck")

//go:embed web/deck/*.js
var deckFS embed.FS

// joinParts concatenates the files of dir in name order.
func joinParts(fsys embed.FS, dir string) string {
	ents, err := fs.ReadDir(fsys, dir)
	if err != nil {
		panic(err)
	}
	var b strings.Builder
	for _, e := range ents { // ReadDir returns names sorted
		raw, err := fs.ReadFile(fsys, dir+"/"+e.Name())
		if err != nil {
			panic(err)
		}
		b.Write(raw)
	}
	return b.String()
}

// MindmapCSS and MindmapJS draw mind maps (a `type: mindmap` page or a
// ```mindmap fence): layouts, lines, drill-down, search and Play.
//
//go:embed web/mindmap.css
var MindmapCSS string

// InfographicCSS draws infographics (a `type: infographic` page or an
// ```infographic fence); only pages with one carry it.
//
//go:embed web/infographic.css
var InfographicCSS string

// InfographicJS shrinks a block's text until it fits its cell.
//
//go:embed web/infographic.js
var InfographicJS string

// ChartJS animates ```chart fences: steps, rows that re-sort, a show's
// frames (render/chart.go); their looks are in infographic.css.
//
//go:embed web/chart.js
var ChartJS string

// SceneCSS and SceneJS draw and play ```scene fences (render/scene.go):
// blocks and small objects that fly, hop, morph, split, merge, swap, queue.
// Only pages with one carry them.
//
//go:embed web/scene.css
var SceneCSS string

//go:embed web/scene.js
var SceneJS string

// Model3DCSS and Model3DJS draw and play ```3d fences (render/model3d.go):
// stacks, houses, buildings and small models in three.js (ThreeJS), with
// explode, lift, packet, focus and spin steps. Only pages with one carry them.
//
//go:embed web/model3d.css
var Model3DCSS string

//go:embed web/model3d.js
var Model3DJS string

// ArrangeCSS and ArrangeJS lay a list out as one of twelve arrangements
// (<!-- arrange: fan --> …, render/arrange.go): the items move from a stack
// into place. Only pages with one carry them.
//
//go:embed web/arrange.css
var ArrangeCSS string

//go:embed web/arrange.js
var ArrangeJS string

// DiagramCSS and DiagramJS draw and play the delivery diagrams (```kanban,
// ```gantt, ```sequence; render/diagram.go): elements that glide, grow and
// draw between steps. Only pages with one carry them.
//
//go:embed web/diagram.css
var DiagramCSS string

//go:embed web/diagram.js
var DiagramJS string

// DesignCSS is the look of a design page (type: design, RULES §42); only
// design pages carry it, with the three faces below (SIL OFL 1.1, the
// licenses beside them in web/fonts/).
//
//go:embed web/design.css
var DesignCSS string

//go:embed web/fonts/inter.woff2
var Inter []byte

//go:embed web/fonts/space-grotesk.woff2
var SpaceGrotesk []byte

//go:embed web/fonts/jetbrains-mono.woff2
var JetBrainsMono []byte

// TranscriptCSS and TranscriptJS are transcript pages and sticky notes
// (RULES §45): the audio bar, the time buttons, the board of notes; the
// script plays from a time and marks the line being heard.
//
//go:embed web/transcript.css
var TranscriptCSS string

//go:embed web/transcript.js
var TranscriptJS string

// FlashcardCSS and FlashcardJS are flash cards (RULES §41): the looks and
// the turn, and the study page (spaced repetition, grid, pomodoro). Only
// pages with a card carry them; a slide turns its cards by build steps.
//
//go:embed web/flashcard.css
var FlashcardCSS string

//go:embed web/flashcard.js
var FlashcardJS string

// GreetingCSS and GreetingJS are greeting cards (RULES §44): the occasion
// looks, the opening, the motion of each occasion and the printed sides.
// Only pages with a card carry them, with the faces of the occasions it
// uses from GreetingFonts (SIL OFL 1.1, the licenses beside them).
//
//go:embed web/greeting.css
var GreetingCSS string

//go:embed web/greeting.js
var GreetingJS string

//go:embed web/fonts/greeting
var GreetingFonts embed.FS

//go:embed web/mindmap.js
var MindmapJS string

// CodewinCSS and CodewinJS draw code windows and code shows (a fence with
// window= or id=): chrome, backdrops, callouts, the morph between steps.
//
//go:embed web/codewin.css
var CodewinCSS string

//go:embed web/codewin.js
var CodewinJS string

// VideoplayerCSS and VideoplayerJS draw the video player (a ```video fence):
// an inline <video>, a click-to-open modal lightbox, or a lazy poster facade
// that swaps in the <video> on click. Only pages with one carry them.
//
//go:embed web/videoplayer.css
var VideoplayerCSS string

//go:embed web/videoplayer.js
var VideoplayerJS string

// DiagramEditJS is the Studio Diagram view inside its canvas (si --web only).
//
//go:embed web/diagram-edit.js
var DiagramEditJS string

// MindmapEditJS is the Studio map editor inside its canvas (si --web only).
//
//go:embed web/mindmap-edit.js
var MindmapEditJS string

// Mindmap3DJS draws mind maps in 3D with three.js (r128, MIT, vendored as
// ThreeJS and ThreeOrbitJS); inlined only into pages with a 3D map.
//
//go:embed web/mindmap3d.js
var Mindmap3DJS string

//go:embed web/three.min.js
var ThreeJS string

//go:embed web/three-orbitcontrols.js
var ThreeOrbitJS string

// ThreeLicense is three.js's MIT license, written beside the shared copy.
//
//go:embed web/THREE-LICENSE
var ThreeLicense string

// AdocCSS gives the AsciiDoc blocks that keep Asciidoctor's class names
// (exampleblock, sidebarblock, tableblock, toc …) their looks; only pages
// written in AsciiDoc carry it.
//
//go:embed web/adoc.css
var AdocCSS string

// DocCSS styles a lab document (type: lab): unlayered page mechanics plus
// its looks in the si.theme layer, all reading the --si-* tokens.
//
//go:embed web/doc.css
var DocCSS string

// ScriptCSS gives screenplays and stage plays their own reading and print
// geometry. ScriptFonts contains Courier Prime (SIL OFL 1.1; license beside
// the four faces), inlined only into these document types.
//
//go:embed web/script.css
var ScriptCSS string

//go:embed web/fonts/script
var ScriptFonts embed.FS

// CourseCSS and CourseJS are a course's shell (navigator layouts, home,
// completion page) and its runtime (menus, progress in localStorage).
//
//go:embed web/course.css
var CourseCSS string

//go:embed web/course.js
var CourseJS string

// WebhookJS sends a course's result events (webhook: in _course.md): the
// formats, the queue, the notice. Only in a course with a webhook.
//
//go:embed web/webhook.js
var WebhookJS string

// DocJS is the lab document runtime: copy buttons, d for light/dark, the
// table of contents highlight, Mermaid.
//
//go:embed web/doc.js
var DocJS string

// T2SJS is the Listen bar of feature: t2s (text to speech with the
// browser's voice). Only in a document page that turns it on.
//
//go:embed web/t2s.js
var T2SJS string

// PresenterHTML is the presenter window document; __CSS__, __TITLE__ and
// __DATA__ are filled in by DeckJS when the window opens.
//
//go:embed web/presenter.html
var PresenterHTML string

// L10n are the phrasebooks for the deck's and the teleprompter's buttons, by
// language (ui.lang): English text → that language; a key's * stands for any text.
var L10n = func() map[string]map[string]string {
	out := map[string]map[string]string{}
	ents, _ := l10nFS.ReadDir("web/l10n")
	for _, e := range ents {
		b, _ := l10nFS.ReadFile("web/l10n/" + e.Name())
		m := map[string]string{}
		if err := json.Unmarshal(b, &m); err != nil {
			panic("assets: web/l10n/" + e.Name() + ": " + err.Error())
		}
		out[strings.TrimSuffix(e.Name(), ".json")] = m
	}
	return out
}()

//go:embed web/l10n/*.json
var l10nFS embed.FS

// MonitorHTML is si play's web monitor, the control room at /_si/monitor:
// the server fills in {{TITLE}} and /*SI-THEME*/. Play only (a loopback page
// behind the run's key), never in a built deck.
//
//go:embed web/monitor.html
var MonitorHTML string

// LayerOrder declares the cascade layers; user CSS goes in si.user.
const LayerOrder = "@layer si.theme, si.user;\n"

// animFS holds the built-in timer animations (web/anim/<name>.js|.svg).
//
//go:embed web/anim
var animFS embed.FS

// termEmbed holds the play-terminal web assets: vendored xterm.js + its CSS,
// the fit addon, and the drawer runtime term.js. Served by si play under
// /_si/term/assets/. Play-only — a built, self-contained deck never references
// these (see internal/serve/terminal.go for why this is a documented exception
// to rules #2 and #7).
//
//go:embed web/term
var termEmbed embed.FS

// TermFS is web/term rooted so files serve as xterm.js, term.js, ... .
var TermFS, _ = fs.Sub(termEmbed, "web/term")

// Animation returns the code and kind ("js" or "svg") of a built-in timer
// animation by name (file stem), or ok=false if there is no such built-in.
func Animation(name string) (code, kind string, ok bool) {
	for _, k := range []string{"js", "svg"} {
		if b, err := animFS.ReadFile("web/anim/" + name + "." + k); err == nil {
			return string(b), k, true
		}
	}
	return "", "", false
}

// AnimationNames lists the built-in timer animation names, sorted.
func AnimationNames() []string {
	var names []string
	entries, _ := fs.ReadDir(animFS, "web/anim")
	for _, e := range entries {
		n := e.Name()
		if i := strings.LastIndexByte(n, '.'); i > 0 {
			names = append(names, n[:i])
		}
	}
	sort.Strings(names)
	return names
}

// studioEmbed holds the built Studio UI served by si --web.
//
//go:embed web/studio
var studioEmbed embed.FS

// StudioFS is web/studio rooted so files serve as index.html, assets/... .
var StudioFS, _ = fs.Sub(studioEmbed, "web/studio")
