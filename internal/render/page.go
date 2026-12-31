// The deck page: head, styles, scripts, chrome, live reload and the scripts
// si play injects.

package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/brand"
	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

var pageSizes = map[string]string{"16:9": "13.333in 7.5in", "16:10": "12in 7.5in", "4:3": "10in 7.5in", "1:1": "7.5in 7.5in", "9:16": "7.5in 13.333in"}

func (dr *deckRenderer) page(slides string, problems []deck.Problem, opt Options) []byte {
	d := dr.d
	m := d.Meta
	aspect := m.Aspect
	if aspect == "" {
		aspect = "16:9"
	}
	var b bytes.Buffer
	modeAttr := dr.head(&b)
	b.WriteString(`<style id="si-css">` + "\n" + assets.LayerOrder + assets.LayoutCSS + dr.themeCSS + assets.ThemeLooksCSS)
	b.WriteString(dr.helperCSS())
	fmt.Fprintf(&b, "@page{size:%s;margin:0}\n", pageSizes[aspect])
	b.WriteString(dr.accentCSS())
	if dr.mindmap {
		b.WriteString(assets.MindmapCSS)
	}
	if dr.infographic || dr.chart {
		b.WriteString(assets.InfographicCSS)
	}
	if dr.diagram {
		b.WriteString(assets.DiagramCSS)
	}
	if dr.flashcard {
		b.WriteString(assets.FlashcardCSS)
	}
	b.WriteString(dr.greetingCSS())
	b.WriteString(dr.adocCSS())
	if dr.scene {
		b.WriteString(assets.SceneCSS)
	}
	if dr.model3d {
		b.WriteString(assets.Model3DCSS)
	}
	if dr.arrange {
		b.WriteString(assets.ArrangeCSS)
	}
	b.WriteString("</style>\n")
	dr.codewinCSS(&b)
	dr.videoplayerCSS(&b)
	dr.timelineCSS(&b)
	if dr.wmImg != "" || d.Meta.WatermarkOpacity != "" {
		var decls []string
		if dr.wmImg != "" {
			decls = append(decls, `--si-wm-img:url("`+dr.wmImg+`")`)
		}
		if d.Meta.WatermarkOpacity != "" {
			decls = append(decls, "--si-wm-opacity:"+d.Meta.WatermarkOpacity)
		}
		fmt.Fprintf(&b, "<style id=\"si-wm\">.si-deck{%s}</style>\n", strings.Join(decls, ";"))
	}
	dr.userAndMode(&b, modeAttr)
	if m.Rail == "on" {
		b.WriteString("</head>\n<body class=\"si-has-rail\">\n")
	} else {
		b.WriteString("</head>\n<body>\n")
	}
	b.WriteString(dr.handoutHead(d))
	ratio := strings.Replace(aspect, ":", "/", 1)
	fmt.Fprintf(&b, "<main class=\"si-deck\" aria-label=\"%s\" style=\"--_aspect:%s\" data-si-tx=\"none\">\n", html.EscapeString(plain(d.Title())), ratio)
	slides, shared := shareMedia(slides)
	b.WriteString(slides)
	b.WriteString("</main>\n" + shared)
	if m.Rail == "on" { // after the deck: the runtime's slide copies never come first in the document
		b.WriteString(dr.rail())
	}
	if m.MadeWith == "off" {
		b.WriteString(chromeHTML)
	} else {
		b.WriteString(strings.Replace(chromeHTML, "<span class=\"si-controls\">", madeWithHTML+"\n<span class=\"si-controls\">", 1))
	}
	dr.problemsBanner(&b, problems)
	plan := make([]float64, len(d.Slides))
	for i, s := range d.Slides {
		plan[i] = s.Minutes
	}
	pd := map[string]any{
		"name": d.Name, "title": plain(d.Title()), "minutes": d.Minutes(), "plan": plan, "transition": m.Transition, "aspect": ratio,
	}
	if sp := m.SpeakerList(); len(sp) > 0 {
		pd["speakers"] = sp // the teleprompter's speaker picker
		mins := map[string]float64{}
		for _, s := range d.Slides {
			for _, v := range s.Voices {
				mins[v.Speaker] += v.Minutes
			}
		}
		pd["speakerMinutes"] = mins // each speaker's planned minutes, for their own clock
	}
	if !opt.NoSpeakerText {
		// auto-play: each slide's script split at its [CLICK] cues (deck.Parts)
		type sayPart struct {
			deck.Part
			Audio string `json:"a,omitempty"`
		}
		say, any := make([][]sayPart, len(d.Slides)), false
		for i, ps := range d.Parts() {
			say[i] = []sayPart{}
			for j, p := range ps {
				sp := sayPart{Part: p}
				if opt.VoiceAudio != nil && p.Text != "" {
					sp.Audio = opt.VoiceAudio(i, j)
				}
				say[i] = append(say[i], sp)
				any = true
			}
		}
		if any {
			pd["say"] = say
		}
	}
	data, _ := json.Marshal(pd)
	fmt.Fprintf(&b, "<script type=\"application/json\" id=\"si-data\">%s</script>\n", data)
	cfg, _ := json.Marshal(dr.siConfig())
	fmt.Fprintf(&b, "<script>window.SI_CONFIG=%s;</script>\n", cfg)
	dr.playScripts(&b)
	if len(dr.anims) > 0 {
		var js []string
		for _, a := range dr.anims {
			if a.kind == "js" {
				js = append(js, strconv.Quote(a.name)+":("+a.code+"\n)")
			} else {
				fmt.Fprintf(&b, "<template id=\"si-anim-svg-%s\">%s</template>\n", html.EscapeString(a.name), a.code)
			}
		}
		if len(js) > 0 {
			b.WriteString("<script>window.__siAnims={" + strings.Join(js, ",") + "};</script>\n")
		}
	}
	dr.mermaidScript(&b)
	presenter, _ := json.Marshal(assets.PresenterHTML)
	b.WriteString("<script>\nwindow.SI_PRESENTER = " + strings.ReplaceAll(string(presenter), "</", `<\/`) + ";\n")
	b.WriteString(assets.DeckJS)
	b.WriteString("</script>\n")
	if dr.mindmap {
		b.WriteString(dr.mindmapScripts())
	}
	dr.codewinJS(&b)
	dr.videoplayerJS(&b)
	dr.timelineJS(&b)
	dr.reload(&b)
	b.WriteString("</body>\n</html>\n")
	return b.Bytes()
}

// siConfig is window.SI_CONFIG: keys, features, the timer and what si play
// turns on (terminal, remote, live reload, voices).
func (dr *deckRenderer) siConfig() map[string]any {
	opt := dr.opt
	keys := map[string]string{}
	feats := map[string]bool{}
	var timer any
	if opt.Config != nil {
		if opt.Config.Keys != nil {
			keys = opt.Config.Keys
		}
		if opt.Config.Features != nil {
			feats = opt.Config.Features
		}
		t := opt.Config.Timer
		if len(t.Times) > 0 || t.Unit != "" || t.Face != "" || len(dr.anims) > 0 {
			names := make([]string, 0, len(dr.anims))
			kinds := map[string]string{}
			for _, a := range dr.anims {
				names = append(names, a.name)
				kinds[a.name] = a.kind
			}
			timer = map[string]any{"time": t.Times, "unit": t.Unit, "face": t.Face, "animations": names, "animKinds": kinds}
		}
	}
	conf := map[string]any{"keys": keys, "features": feats, "timer": timer, "terminal": opt.Terminal, "remote": opt.Remote, "pages": opt.Pages, "live": opt.LiveReload}
	if opt.Config != nil && opt.Config.DrawHold != "" {
		conf["drawHold"] = opt.Config.DrawHold // si.conf draw.hold; the runtime defaults to alt
	}
	if opt.Terminal && opt.Config != nil && opt.Config.TermOpacity > 0 {
		conf["termOpacity"] = opt.Config.TermOpacity // si.conf terminal.opacity / terminal.blur: the play drawer
		if opt.Config.TermBlur > 0 {
			conf["termBlur"] = opt.Config.TermBlur
		}
	}
	if opt.VoiceServer {
		conf["voice"] = true // si play voices the parts at /_si/voice/
	}
	if opt.Autoplay {
		conf["autoplay"] = true // si play --autoplay: the bar is ready when the page opens
	}
	if opt.Config != nil && opt.Config.AutoplayDwell > 0 {
		conf["dwell"] = opt.Config.AutoplayDwell // si.conf autoplay.dwell; the runtime defaults to 3 s
	}
	if l := uiLang(opt.Config, dr.d.Meta.Lang); l != "en" {
		conf["l10n"] = assets.L10n[l] // the buttons' phrasebook (ui.lang, or the deck's lang:)
	}
	if opt.Config != nil && opt.Config.TeleprompterFont != "" {
		conf["tpFont"] = opt.Config.TeleprompterFont // si.conf teleprompter.font
	}
	if opt.Config != nil && opt.Config.SpeakersTurn {
		conf["turn"] = true // si.conf speakers.control: turn; read by the teleprompter
	}
	return conf
}

// playScripts are the si play globals after SI_CONFIG: the remote relay, the
// QR links, the runbook, the browser windows and the demos (all off in a build).
func (dr *deckRenderer) playScripts(b *bytes.Buffer) {
	opt := dr.opt
	if opt.Remote {
		b.WriteString(RelayJS)
	}
	if opt.Terminal && opt.RemoteQR != nil { // loopback play only: the links carry the key
		j, _ := json.Marshal(opt.RemoteQR)
		fmt.Fprintf(b, "<script>window.SI_REMOTE_QR=%s;</script>\n", strings.ReplaceAll(string(j), "</", `<\/`))
	}
	// Runbook cheat-sheet: play-only + loopback-only, like the terminal it rides
	// in. Never injected into a built deck (opt.Terminal is false for build).
	if opt.Terminal && dr.runbookJSON != "" {
		fmt.Fprintf(b, "<script>window.SI_RUNBOOK=%s;</script>\n", strings.ReplaceAll(dr.runbookJSON, "</", `<\/`))
	}
	// Floating browser windows (w): play-only + loopback-only, like the terminal.
	if opt.Terminal {
		j, _ := json.Marshal(browserLinks(dr.d.Meta.Browser))
		fmt.Fprintf(b, "<script>window.SI_BROWSER=%s;</script>\n", strings.ReplaceAll(string(j), "</", `<\/`))
	}
	if opt.Terminal && dr.demosJSON != "" {
		fmt.Fprintf(b, "<script>window.SI_DEMOS=%s;</script>\n", strings.ReplaceAll(dr.demosJSON, "</", `<\/`))
	}
}

// rail gives a wide-screen deck a persistent slide navigator: a button per
// slide with its number and title. The runtime adds a copy of each slide at
// its last step (ids renamed, frames and media left out) and highlights the
// active button.
func (dr *deckRenderer) rail() string {
	var b strings.Builder
	b.WriteString(`<nav class="si-rail" aria-label="Slides"><div class="si-rail-list">`)
	for i, s := range dr.d.Slides {
		title := strings.TrimSpace(plain(s.Title))
		if title == "" {
			title = fmt.Sprintf("Slide %d", i+1)
		}
		fmt.Fprintf(&b, `<button type="button" data-si-rail-target="%d" aria-label="Slide %d: %s"><span class="si-rail-num">%02d</span><span class="si-rail-preview">%s</span></button>`,
			i, i+1, html.EscapeString(title), i+1, html.EscapeString(title))
	}
	b.WriteString(`</div><button type="button" class="si-rail-reset" data-si-rail-reset="" aria-label="Back to first slide">↺ Reset</button></nav>` + "\n")
	return b.String()
}

// head writes the page start up to <title> (shared by decks and labs) and
// returns the data-si-mode attribute pinned by front matter, if any.
func (dr *deckRenderer) head(b *bytes.Buffer) string {
	m := dr.d.Meta
	lang := m.Lang
	if lang == "" {
		lang = "en"
	}
	modeAttr := ""
	if m.Mode == "light" || m.Mode == "dark" {
		modeAttr = ` data-si-mode="` + m.Mode + `"`
	}
	fmt.Fprintf(b, "<!doctype html>\n<html lang=\"%s\" data-si-theme=\"%s\"%s>\n<head>\n", html.EscapeString(lang), dr.themeName, modeAttr)
	b.WriteString(`<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<meta name="color-scheme" content="light dark">
<meta name="generator" content="simple-ideas">
`)
	dr.icons(b)
	title := plain(dr.d.Title())
	if g := dr.opt.Guide; g != nil && g.Meta.Title != "" && g.Meta.Title != title {
		title += " · " + g.Meta.Title
	}
	fmt.Fprintf(b, "<title>%s</title>\n", html.EscapeString(title))
	if desc := strings.TrimSpace(dr.d.Meta.Description); desc != "" {
		fmt.Fprintf(b, "<meta name=\"description\" content=\"%s\">\n", html.EscapeString(desc))
	}
	return modeAttr
}

// accentCSS is the front matter accent override and the fonts: rules, or "".
func (dr *deckRenderer) accentCSS() string {
	if a := dr.d.Meta.Accent; a != "" {
		return fmt.Sprintf("@layer si.theme{:root,:root:not([data-si-mode]),:root[data-si-mode=\"dark\"]{--si-accent:%s}}\n", a) + dr.fontsCSS
	}
	return dr.fontsCSS
}

// userAndMode writes the --css user layer and the script that restores the
// viewer's light/dark choice before first paint (a mode pinned in front
// matter wins).
func (dr *deckRenderer) userAndMode(b *bytes.Buffer, modeAttr string) {
	if css := UserCSS(dr.opt.UserCSS); css != "" {
		b.WriteString(`<style id="si-user">` + "\n" + css + "</style>\n")
	}
	if modeAttr == "" {
		b.WriteString(`<script>try{var m=localStorage.getItem('si-mode');if(m)document.documentElement.setAttribute('data-si-mode',m)}catch(e){}</script>` + "\n")
	}
}

// problemsBanner lists the problems on the page (si play).
func (dr *deckRenderer) problemsBanner(b *bytes.Buffer, problems []deck.Problem) {
	if !dr.opt.ShowProblems || len(problems) == 0 {
		return
	}
	fmt.Fprintf(b, "<aside class=\"si-problems\"><b>%d problem(s) in this deck</b><ul>", len(problems))
	for _, p := range problems {
		fmt.Fprintf(b, "<li>%s</li>", html.EscapeString(p.String()))
	}
	b.WriteString("</ul></aside>\n")
}

// mermaidScript loads Mermaid when the page has a mermaid fence.
func (dr *deckRenderer) mermaidScript(b *bytes.Buffer) {
	if !dr.mermaid {
		return
	}
	src := MermaidURL
	if dr.d.Meta.Mermaid != "" {
		src = dr.d.Meta.Mermaid
	}
	fmt.Fprintf(b, "<script src=\"%s\"></script>\n", html.EscapeString(src))
}

// reload adds the si play reload client (hot reload with --dev).
func (dr *deckRenderer) reload(b *bytes.Buffer) {
	if dr.opt.Dev || dr.opt.LiveReload {
		b.WriteString(PositionJS) // first: the reload client reads SI_POS
	}
	if dr.opt.Dev {
		b.WriteString(DevReloadJS)
	} else if dr.opt.LiveReload {
		b.WriteString(LiveReloadJS)
	}
}

// PositionJS passes a terminal teleprompter's commands (next, prev, go) to the
// deck: si play / si serve only, like the reload client, never in a built deck.
// SI_STREAM opens a teleprompter window's reload stream (its role on the monitor).
const PositionJS = `<script>window.SI_LIVE=true;window.SI_POS=true;window.SI_STREAM=function(w,role){return new w.EventSource('/_si/events?role='+role)};</script>` + "\n"

// liveStreamJS opens the page's one stream to si play: reloads, and with
// PositionJS (window.SI_POS) the terminal teleprompter's commands for this
// page on the same connection (browsers allow six per host). A hidden tab
// closes it and opens it again when shown, so a Studio tab behind a Play tab
// leaves the connections to the page in front.
const liveStreamJS = `var es,pos=window.SI_POS&&!/[?&]si-view=/.test(location.search),url='/_si/events?role='+role+(pos?'&page='+encodeURIComponent(location.pathname):'');` +
	`var gen=null;function live(){es=new EventSource(url);es.addEventListener('reload',onReload);es.addEventListener('gen',function(e){if(gen!==null&&gen!==e.data)onReload();gen=e.data});if(pos)es.addEventListener('cmd',function(e){try{if(window.SI&&SI.cmd)SI.cmd(JSON.parse(e.data))}catch(x){}})}` +
	`document.addEventListener('visibilitychange',function(){if(document.hidden){if(es){es.close();es=null}}else if(!es)live()});if(!document.hidden)live();`

// madeWithHTML is the Stack logo at the left of the deck bar, a link to
// simple-ideas.org; front matter
// made-with: off leaves it out.
var madeWithHTML = `<a class="si-made" href="` + brand.Site + `" target="_blank" rel="noopener" title="Made with simple-ideas.org" aria-label="Made with simple-ideas.org"><svg viewBox="0 0 64 64" aria-hidden="true"><g fill="currentColor"><path d="M32 30l22 11-22 11-22-11z" opacity="0.55"/><path d="M10 41v5l22 11v-5z" opacity="0.4125"/><path d="M54 41v5L32 57v-5z" opacity="0.3025"/></g><g fill="currentColor"><path d="M32 19l22 11-22 11-22-11z" opacity="0.85"/><path d="M10 30v5l22 11v-5z" opacity="0.6375"/><path d="M54 30v5L32 46v-5z" opacity="0.4675"/></g><g fill="currentColor"><path d="M32 8l22 11-22 11-22-11z" opacity="1"/><path d="M10 19v5l22 11v-5z" opacity="0.75"/><path d="M54 19v5L32 35v-5z" opacity="0.55"/></g></svg></a>`

const chromeHTML = `<nav class="si-bar" aria-label="Deck controls">
<span class="si-controls">
<span class="si-counter" aria-live="polite"></span>
<button type="button" data-si-action="prev" aria-label="Previous"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M15 6l-6 6 6 6"/></svg></button><button type="button" data-si-action="next" aria-label="Next"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6l6 6-6 6"/></svg></button><span class="si-bar-sep" aria-hidden="true"></span>
<button type="button" data-si-action="overview" title="Overview (o)" aria-label="Overview"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><rect x="4" y="4" width="7" height="7" rx="1.5"/><rect x="13" y="4" width="7" height="7" rx="1.5"/><rect x="4" y="13" width="7" height="7" rx="1.5"/><rect x="13" y="13" width="7" height="7" rx="1.5"/></svg><span>Overview</span></button><button type="button" data-si-action="presenter" title="Presenter teleprompter (p)" aria-label="Presenter"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="4" width="18" height="12" rx="2"/><path d="M8 20h8M12 16v4"/></svg><span>Presenter</span></button><span class="si-bar-sep" aria-hidden="true"></span>
<button type="button" data-si-action="draw" title="Annotate (a)" aria-label="Draw"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 20l4-1L19 8l-3-3L5 16z"/><path d="M14 7l3 3"/></svg><span>Draw</span></button><button type="button" data-si-action="mode" title="Light / dark (d)" aria-label="Theme"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="8"/><path d="M12 4a8 8 0 0 1 0 16z" fill="currentColor"/></svg><span>Theme</span></button><button type="button" data-si-action="fullscreen" title="Full screen (f)" aria-label="Full screen"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5"/></svg><span>Full screen</span></button><button type="button" data-si-action="help" title="Keys (?)" aria-label="Keys">?</button>
<button type="button" data-si-action="autoplay" class="si-bar-main" title="Auto-play: the deck reads its notes aloud (v)" aria-label="Auto-play"><svg class="si-ic" viewBox="0 0 24 24" aria-hidden="true"><path d="M8 5l11 7-11 7z" fill="currentColor" stroke="none"/></svg><span>Auto-play</span></button>
</span>
</nav>
<div class="si-progress"></div>
<div class="si-help" role="dialog" aria-label="Keyboard shortcuts"><div>
<table>
<tr><td>&rarr; &darr; Space PgDn Enter</td><td>next step, then next slide</td></tr>
<tr><td>&larr; &uarr; Shift+Space PgUp</td><td>previous step or slide</td></tr>
<tr><td>Home / End</td><td>first / last slide</td></tr>
<tr><td>o</td><td>overview grid; click a slide to open it</td></tr>
<tr><td>p</td><td>presenter teleprompter: notes, timer, next slide; drives this window</td></tr>
<tr><td>t</td><td>break timer: pick minutes, countdown to project during a break</td></tr>
<tr><td>/</td><td>find a slide: search titles and text, or type a number to jump</td></tr>
<tr><td>d</td><td>light / dark</td></tr>
<tr><td>a</td><td>draw: pen over the slide (c colour, e erase, z undo, x clear, b board, B paper, g pattern, Esc off)</td></tr>
<tr><td>f</td><td>full screen</td></tr>
<tr><td>v</td><td>auto-play: the deck reads its notes aloud and advances at each click cue; any key, click or the pen takes over</td></tr>
<tr><td>swipe</td><td>next / previous on touch screens</td></tr>
<tr><td>#5 or #5.2</td><td>open slide 5 (at step 2)</td></tr>
<tr><td>print</td><td>one slide per page, every step shown</td></tr>
</table></div></div>
<div class="si-hud" role="dialog" aria-label="Break timer" aria-hidden="true"><div>
<div class="si-hud-time">0:00</div>
<svg class="si-hud-dial" viewBox="0 0 100 100" aria-hidden="true" fill="none" stroke="currentColor" hidden>
<circle cx="50" cy="50" r="44" stroke-width="3" opacity="0.18"></circle>
<circle cx="50" cy="50" r="44" stroke-width="3" stroke-linecap="round" transform="rotate(-90 50 50)"></circle>
<line x1="50" y1="50" x2="50" y2="9" stroke-width="2" stroke-linecap="round"></line>
<circle cx="50" cy="50" r="2.6" fill="currentColor" stroke="none"></circle>
<text x="50" y="50" fill="currentColor" stroke="none" text-anchor="middle" dominant-baseline="central">0:00</text>
</svg>
<div class="si-hud-presets"><button type="button" data-si-min="5">5</button><button type="button" data-si-min="10">10</button><button type="button" data-si-min="15">15</button><button type="button" data-si-min="20">20</button><button type="button" data-si-min="30">30</button><button type="button" data-si-min="45">45</button><button type="button" data-si-min="60">60</button></div>
<div class="si-hud-toggle"></div>
<p class="si-hud-hint">1-7 pick minutes · space pause · t / Esc close</p>
</div></div>
<div class="si-find" role="dialog" aria-label="Find slide" aria-hidden="true"><div>
<input class="si-find-input" type="text" autocomplete="off" spellcheck="false" placeholder="Search slides, or type a number to jump…" aria-label="Search slides or go to a number">
<ul class="si-find-list" role="listbox"></ul>
</div></div>
<div class="si-autoplay" role="region" aria-label="Narration" data-state="ready" hidden>
<p class="si-autoplay-cap" aria-live="polite"></p>
<div class="si-autoplay-bar"><span class="si-autoplay-state"></span><button type="button" data-si-ap="toggle">&#9654; Start</button><button type="button" data-si-ap="cc" aria-pressed="true" title="Captions">CC</button><button type="button" data-si-ap="stop" title="Stop (Esc)">Stop</button><span class="si-autoplay-pos"></span><span class="si-autoplay-voice"></span></div>
</div>
<svg class="si-draw" aria-hidden="true"></svg>
<div class="si-board" aria-hidden="true" hidden><svg class="si-board-paper"></svg><svg class="si-board-ink"><defs><filter id="si-chalk" x="-5%" y="-5%" width="110%" height="110%"><feTurbulence type="fractalNoise" baseFrequency="0.9" numOctaves="2" seed="7" result="n"></feTurbulence><feDisplacementMap in="SourceGraphic" in2="n" scale="2.5" xChannelSelector="R" yChannelSelector="G" result="d"></feDisplacementMap><feColorMatrix in="n" type="matrix" values="0 0 0 0 0  0 0 0 0 0  0 0 0 0 0  0 0 0 -2.4 1.75" result="g"></feColorMatrix><feComposite in="d" in2="g" operator="in"></feComposite></filter></defs></svg></div>
<div class="si-draw-bar" aria-label="Annotate">
<button type="button" class="si-swatch" data-si-pen="var(--si-accent)" title="Accent" style="--_c:var(--si-accent)"></button><button type="button" class="si-swatch" data-si-pen="var(--si-crit)" title="Red" style="--_c:var(--si-crit)"></button><button type="button" class="si-swatch" data-si-pen="var(--si-ok)" title="Green" style="--_c:var(--si-ok)"></button><button type="button" class="si-swatch" data-si-pen="var(--si-fg)" title="Ink" style="--_c:var(--si-fg)"></button>
<span class="si-draw-sep" aria-hidden="true"></span><button type="button" class="si-brush" data-si-size="2" title="Thin" style="--_s:2px"></button><button type="button" class="si-brush" data-si-size="5" title="Medium" style="--_s:5px"></button><button type="button" class="si-brush" data-si-size="9" title="Thick" style="--_s:9px"></button>
<span class="si-draw-sep" aria-hidden="true"></span><button type="button" data-si-draw="erase" title="Eraser (e)">Erase</button><button type="button" data-si-draw="undo" title="Undo (z)">Undo</button><button type="button" data-si-draw="clear" title="Clear all (x)">Clear</button><button type="button" data-si-draw="board" title="Board: a page over the slides to draw on (b)">Board</button><button type="button" data-si-draw="done" title="Done (Esc)">Done</button>
<span class="si-board-tools"><span class="si-draw-sep" aria-hidden="true"></span><button type="button" class="si-paper" data-si-paper="white" title="Whiteboard (B)"></button><button type="button" class="si-paper" data-si-paper="black" title="Blackboard (B)"></button><button type="button" class="si-paper" data-si-paper="blue" title="Blueprint (B)"></button>
<span class="si-draw-sep" aria-hidden="true"></span><button type="button" data-si-pattern="plain" title="Plain paper (g)">Plain</button><button type="button" data-si-pattern="grid" title="Graph paper (g)">Grid</button><button type="button" data-si-pattern="dots" title="Dot paper (g)">Dots</button><button type="button" data-si-pattern="lines" title="Ruled paper (g)">Lines</button>
<span class="si-draw-sep" aria-hidden="true"></span><button type="button" data-si-draw="copy" title="Copy the board as a picture, to paste anywhere">Copy</button><button type="button" data-si-draw="png" title="Save the board as a PNG">PNG</button></span>
</div>
`

// RelayJS defines window.SI_RELAY(), the `si play --remote` transport: a
// BroadcastChannel-shaped object ({postMessage, onmessage}) over the relay
// (POST /_si/remote/send, SSE /_si/remote/events). Play only, like
// LiveReloadJS; deck.js copies the tag into the remote teleprompter page.
// A phone that slept or left the browser reopens the stream when it is shown
// again (the relay replays the deck's last state), and a remote role page
// (?role=tp|draw|clicker) holds a screen wake lock so the phone stays on.
// The wake lock needs a secure context (localhost or HTTPS); a phone on
// http://<LAN address> has none, so the page says how to keep it awake.
const RelayJS = `<script id="si-relay">window.SI_RELAY=function(){var id=Math.random().toString(36).slice(2),c={onmessage:null},es=null,away=0;` +
	`function open(){if(es)es.close();es=new EventSource('/_si/remote/events?c='+id);es.onmessage=function(e){got=1;try{if(c.onmessage)c.onmessage({data:JSON.parse(e.data)})}catch(x){}}}open();` +
	// an audience page with no stream after 4 s (a Cloudflare quick tunnel carries none) asks once a second
	`var got=0;if(/[?&]role=audience(&|$)/.test(location.search))setTimeout(function(){if(got)return;es.close();es={readyState:1,close:function(){}};` +
	`setInterval(function(){fetch('/_si/audience/now',{cache:'no-store'}).then(function(r){return r.json()}).then(function(a){a.forEach(function(m){if(c.onmessage)c.onmessage({data:m})})}).catch(function(){})},1200)},4000);` +
	`document.addEventListener('visibilitychange',function(){if(document.hidden){away=Date.now();return}if(es.readyState===2||(away&&Date.now()-away>5000))open();away=0});` +
	`c.postMessage=function(m){fetch('/_si/remote/send?c='+id,{method:'POST',body:JSON.stringify(m),keepalive:true}).catch(function(){})};return c};` +
	`(function(){if(!/[?&]role=(tp|draw|clicker)(&|$)/.test(location.search))return;if(!navigator.wakeLock){addEventListener('DOMContentLoaded',function(){if(document.getElementById('si-awake'))return;var t=document.createElement('div');t.id='si-awake';` +
	`t.textContent='Keep this screen on: Settings › Display & Brightness › Auto-Lock › Never';t.setAttribute('style','position:fixed;left:50%;bottom:max(1rem,env(safe-area-inset-bottom));transform:translateX(-50%);z-index:2147483647;max-width:min(90vw,30rem);padding:.6em .9em;border-radius:.6em;background:var(--si-fg,#111);color:var(--si-bg,#fff);font:14px/1.35 system-ui,sans-serif;text-align:center;pointer-events:none');` +
	`document.body.appendChild(t);setTimeout(function(){t.remove()},8000)});return}var wl=null;function lock(){if(document.hidden||wl)return;wl={};` +
	`navigator.wakeLock.request('screen').then(function(l){wl=l;l.addEventListener('release',function(){wl=null})}).catch(function(){wl=null})}` +
	`lock();document.addEventListener('visibilitychange',lock);document.addEventListener('pointerdown',lock)})();</script>` + "\n"

// pageRoleJS names the page's role on the reload stream, for si play's
// monitor: a remote role (?role=draw), a deck, another page. A teleprompter
// (?role=tp, ?si-view=tp) opens its own stream once it is one (presenter.html).
const pageRoleJS = `var q=location.search,m=/[?&]role=(tp|draw|clicker|audience)(?:&|$)/.exec(q),role=m?m[1]:document.querySelector('.si-deck')?'deck':'page';if(role==='tp'||/[?&]si-view=tp(?:&|$)/.test(q))return;`

// LiveReloadJS reloads the page when si play reports a change; the URL hash
// keeps the slide and step.
const LiveReloadJS = `<script>(function(){if(!window.EventSource||/[?&]si-view=thumb/.test(location.search))return;` + pageRoleJS + `function onReload(){location.reload()}` + liveStreamJS + `})();</script>` + "\n"

// DevReloadJS is the si play --dev hot-reload client: on a change it fetches the
// re-rendered deck and morphs the slides in place (when the slide count is
// unchanged), so the current slide, step and overview are preserved with no
// full-page flash. It falls back to a full reload when the structure changes,
// and shows an overlay when the deck fails to render.
const DevReloadJS = `<script>(function(){
  if(!window.EventSource||/[?&]si-view=thumb/.test(location.search))return;
  ` + pageRoleJS + `
  var onReload=hot;
  ` + liveStreamJS + `
  function overlay(msg){
    var o=document.getElementById('si-dev-error');
    if(!msg){if(o)o.remove();return;}
    if(!o){o=document.createElement('div');o.id='si-dev-error';document.body.appendChild(o);}
    o.textContent=msg;
  }
  var NAV=/\bsi-(current|past|future|sel)\b/g;
  function hot(){
    fetch(location.href,{cache:'no-store'}).then(function(r){
      return r.text().then(function(t){return {ok:r.ok,status:r.status,t:t};});
    }).then(function(res){
      if(!res.ok){overlay('si play '+res.status+'\n'+res.t.replace(/<[^>]*>/g,' ').slice(0,1500).trim());return;}
      overlay(null);
      var doc=new DOMParser().parseFromString(res.t,'text/html');
      var nd=doc.querySelector('.si-deck'),od=document.querySelector('.si-deck');
      if(!nd||!od){location.reload();return;}
      var ns=nd.querySelectorAll('.si-slide'),os=od.querySelectorAll('.si-slide');
      if(ns.length!==os.length){location.reload();return;}
      ['si-css','si-user','si-wm','si-data'].forEach(function(id){
        var a=document.getElementById(id),b=doc.getElementById(id);
        if(b&&a)a.textContent=b.textContent;else if(b&&!a)document.head.appendChild(b.cloneNode(true));else if(a&&!b)a.remove();
      });
      for(var i=0;i<os.length;i++){
        var a=os[i],b=ns[i];
        if(a.innerHTML!==b.innerHTML)a.innerHTML=b.innerHTML;
        var nav=(a.className.match(NAV)||[]).join(' ');
        a.className=b.className+(nav?' '+nav:'');
        ['data-title','data-layout','data-topic','data-transition','data-minutes','style'].forEach(function(at){
          var v=b.getAttribute(at);if(v==null)a.removeAttribute(at);else a.setAttribute(at,v);
        });
      }
      if(window.SI&&window.SI.refresh)window.SI.refresh();else location.reload();
    }).catch(function(e){overlay('si play: '+((e&&e.message)||'reload failed'));});
  }
})();</script>
<style>#si-dev-error{position:fixed;left:1rem;right:1rem;bottom:1rem;z-index:9999;max-height:60vh;overflow:auto;white-space:pre-wrap;background:#7f1d1d;color:#fff;padding:1rem 1.2rem;border-radius:.5rem;font:13px/1.45 ui-monospace,SFMono-Regular,Menlo,monospace;box-shadow:0 10px 40px rgba(0,0,0,.45)}</style>
` + "\n"

// icons writes the tab icon (favicon:, else none, so a built page shows no
// browser default request), the home-screen icon (touch-icon:) and the link
// preview picture (og-image:, an absolute URL). They are opt-in: si puts no
// branding of its own on the pages people build.
func (dr *deckRenderer) icons(b *bytes.Buffer) {
	m := dr.d.Meta
	asset := func(v string) string {
		dir := filepath.Dir(dr.d.Path)
		if g := dr.opt.Guide; g != nil && !filepath.IsAbs(v) {
			if _, err := os.Stat(filepath.Join(dir, v)); err != nil {
				dir = g.Dir
			}
		}
		if uri, ok := dr.media(dir, v, nil); ok {
			return uri
		}
		dr.problem(nil, "missing file: %s", v)
		return ""
	}
	icon := "data:,"
	if v := strings.TrimSpace(m.Favicon); v != "" {
		if u := asset(v); u != "" {
			icon = u
		}
	}
	fmt.Fprintf(b, "<link rel=\"icon\" href=\"%s\">\n", html.EscapeString(icon))
	if v := strings.TrimSpace(m.TouchIcon); v != "" {
		if u := asset(v); u != "" {
			fmt.Fprintf(b, "<link rel=\"apple-touch-icon\" href=\"%s\">\n", html.EscapeString(u))
		}
	}
	if v := strings.TrimSpace(m.OGImage); v != "" {
		fmt.Fprintf(b, "<meta property=\"og:image\" content=\"%s\">\n<meta name=\"twitter:card\" content=\"summary_large_image\">\n", html.EscapeString(v))
	}
}

// uiLang is the language of the deck's and the teleprompter's buttons: si.conf
// ui.lang, else es for a deck whose lang: is Spanish, else en.
func uiLang(c *config.Config, lang string) string {
	if c != nil && c.UILang != "" {
		return c.UILang
	}
	if l := strings.ToLower(lang); l == "es" || strings.HasPrefix(l, "es-") {
		return "es"
	}
	return "en"
}
