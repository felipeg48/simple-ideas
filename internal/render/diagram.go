package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"slices"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/assets"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Delivery diagrams (RULES §38): a ```kanban, ```gantt or ```sequence fence
// (deck.ParseDiagram) is one inline SVG, every element drawn in its first
// state on a slide (its last in a document or printed), every state as JSON
// for web/diagram.js, which tweens one step to the next. On a slide each
// step is a build step (.si-dg-mark); in a page the diagram plays when it is
// scrolled into view, with ← → and Play under it. What si worked out (the
// critical path, a column over its WIP limit) is the caption.

func dgElSVG(b *strings.Builder, i int, e deck.DEl, s deck.DState, clip string) {
	if e.K == "clip" { // the revealed part of a metric: shapes with Clip are drawn through it
		fmt.Fprintf(b, `<clipPath id="%s"><rect data-e="%d" x="%g" y="%g" width="%g" height="%g"/></clipPath>`, clip, i, s.X, s.Y, s.W, s.H)
		return
	}
	cls := strings.TrimSpace("si-dg-e " + e.C + " " + s.C)
	fmt.Fprintf(b, `<g class="%s" data-e="%d" transform="translate(%g %g)"`, html.EscapeString(cls), i, s.X, s.Y)
	if e.Clip && clip != "" {
		fmt.Fprintf(b, ` clip-path="url(#%s)"`, clip)
	}
	if s.O < 1 {
		fmt.Fprintf(b, ` opacity="%g"`, s.O)
	}
	b.WriteString(">")
	label := func(x, y float64) {
		if s.T == "" && s.U == "" {
			fmt.Fprintf(b, `<text class="t" x="%g" y="%g"></text>`, x, y)
			return
		}
		fmt.Fprintf(b, `<text class="t" x="%g" y="%g">%s`, x, y, html.EscapeString(s.T))
		if s.U != "" {
			fmt.Fprintf(b, `<tspan class="u" dx="6">%s</tspan>`, html.EscapeString(s.U))
		}
		b.WriteString(`</text>`)
	}
	switch e.K {
	case "box":
		fmt.Fprintf(b, `<rect width="%g" height="%g" rx="%g"/>`, s.W, s.H, e.R)
		ty := s.H / 2
		if s.U != "" {
			ty -= 8
		}
		if strings.Contains(e.C, "si-dg-swim") || strings.Contains(e.C, "si-dg-pkg") || strings.Contains(e.C, "si-dg-frag") || strings.Contains(e.C, "si-dg-comp") || strings.Contains(e.C, "si-dg-sys") { // a lane's or package's name at its top, a group's at its foot
			ty = 14
		} else if strings.Contains(e.C, "si-dg-group") {
			ty = s.H - 8
		}
		tx := 10.0
		if strings.Contains(e.C, "si-dg-actor") || strings.Contains(e.C, "si-dg-mid") { // a name in the middle of its box
			tx = s.W / 2
		}
		fmt.Fprintf(b, `<text class="t" x="%g" y="%g">%s</text>`, tx, ty, html.EscapeString(s.T))
		ux := 10.0
		if strings.Contains(e.C, "si-dg-mid") {
			ux = tx
		}
		fmt.Fprintf(b, `<text class="u" x="%g" y="%g">%s</text>`, ux, s.H/2+10, html.EscapeString(s.U))
	case "bar":
		fmt.Fprintf(b, `<rect class="b" width="%g" height="%g" rx="%g"/><rect class="q" width="%g" height="%g" rx="%g"/>`, s.W, s.H, e.R, s.W*s.P, s.H, e.R)
	case "ms":
		b.WriteString(`<path d="M0 -9L9 0L0 9L-9 0Z"/>`)
	case "card": // a title over a rule and fixed lines (a class: its members, "" a rule)
		head := 30.0
		fmt.Fprintf(b, `<rect width="%g" height="%g" rx="%g"/>`, s.W, s.H, e.R)
		if e.Stereo != "" {
			head = 44
			fmt.Fprintf(b, `<text class="s" x="%g" y="15">«%s»</text>`, s.W/2, html.EscapeString(e.Stereo))
		}
		fmt.Fprintf(b, `<text class="t" x="%g" y="%g">%s</text><path class="r" d="M0 %gH%g"/>`, s.W/2, head-13, html.EscapeString(s.T), head, s.W)
		y := head + 16
		for _, l := range e.Lines {
			if l == "" {
				fmt.Fprintf(b, `<path class="r" d="M0 %gH%g"/>`, y-9, s.W)
				y += 8
				continue
			}
			c := "m"
			for _, k := range []string{"static", "abstract"} {
				if rest, ok := strings.CutPrefix(l, k+" "); ok {
					c, l = "m is-"+k, rest
				}
			}
			if strings.Contains(e.C, "si-dg-ent") { // an attribute's keys (PK, FK, UK) at the right
				f := strings.Fields(l)
				k := len(f)
				for k > 1 && (f[k-1] == "PK" || f[k-1] == "FK" || f[k-1] == "UK") {
					k--
				}
				if k < len(f) {
					l = strings.Join(f[:k], " ")
					c += " is-" + strings.ToLower(f[k])
					fmt.Fprintf(b, `<text class="k" x="%g" y="%g">%s</text>`, s.W-10, y, strings.Join(f[k:], " "))
				}
			}
			fmt.Fprintf(b, `<text class="%s" x="10" y="%g">%s</text>`, c, y, html.EscapeString(l))
			y += 18
		}
	case "dia":
		fmt.Fprintf(b, `<path d="M%g 0L%g %gL%g %gL0 %gZ"/><text class="t" x="%g" y="%g">%s</text>`, s.W/2, s.W, s.H/2, s.W/2, s.H, s.H/2, s.W/2, s.H/2, html.EscapeString(s.T))
	case "shape":
		fmt.Fprintf(b, `<path d="%s"/>`, e.D)
	case "fig": // a flowchart shape (its outline in e.D) with a name in the middle
		fmt.Fprintf(b, `<path d="%s"/><text class="t" x="%g" y="%g">%s</text>`, e.D, s.W/2, s.H/2, html.EscapeString(s.T))
	case "dot":
		fmt.Fprintf(b, `<circle r="%g"/>`, s.W)
	case "line":
		if s.P >= 1 { // whole: its own dash pattern (pathLength would scale it)
			fmt.Fprintf(b, `<path d="%s"/>`, e.D)
		} else {
			fmt.Fprintf(b, `<path d="%s" pathLength="1" stroke-dasharray="1 1" stroke-dashoffset="%g"/>`, e.D, 1-s.P)
		}
		label(e.TX, e.TY)
	case "text":
		label(0, 0)
	}
	b.WriteString("</g>")
}

// diagramFence writes a diagram of kind: the SVG, its states and, on a
// slide, a build step per step.
func (dr *deckRenderer) diagramFence(kind string, attrs map[string]string, body string, problem func(string)) string {
	if dr.opt.stopped() {
		return ""
	}
	sc := dr.cur
	dr.diagram = true
	if attrs["width"] == "" && dr.dgWidth != "" {
		attrs["width"] = dr.dgWidth
	}
	d, probs := deck.ParseDiagram(kind, attrs, body)
	for _, p := range probs {
		problem(p)
	}
	if attrs["steps"] == "off" && len(d.States) > 1 { // the last state only
		d.States, d.Steps = d.States[len(d.States)-1:], nil
	}
	if len(d.In) != len(d.Els) {
		d.In = nil
	}
	on := 0
	if dr.doc || sc == nil {
		on = len(d.States) - 1
	}
	data, _ := json.Marshal(map[string]any{"e": d.Els, "s": d.States, "in": d.In, "l": d.Steps})
	label := firstNonEmpty(plain(d.Title), strings.ToUpper(kind[:1])+kind[1:])
	var b strings.Builder
	cls := kind
	if kind == "activity" { // .si-dg-activity is a story map's activity
		cls = "uml-activity"
	}
	fmt.Fprintf(&b, `<figure class="si-figure si-dg si-dg-%s" aria-label="%s" data-on="%d" data-dg="%s"`, cls, html.EscapeString(label), on, html.EscapeString(string(data)))
	if (dr.doc || sc == nil) && len(d.Steps) > 0 {
		b.WriteString(` data-dg-nav`)
	}
	fmt.Fprintf(&b, `><svg class="si-dg-svg" viewBox="0 0 %g %g" role="img" aria-label="%s">`, d.W, d.H, html.EscapeString(label))
	dr.dgN++
	clip := fmt.Sprintf("si-dgc-%d", dr.dgN)
	if len(d.States) > 0 {
		for i, e := range d.Els {
			if i < len(d.States[on]) {
				dgElSVG(&b, i, e, d.States[on][i], clip)
			}
		}
	}
	b.WriteString(`</svg>`)
	if len(d.Facts) > 0 && attrs["facts"] != "off" {
		b.WriteString(`<figcaption class="si-dg-facts">`)
		for _, f := range d.Facts {
			fmt.Fprintf(&b, `<span>%s</span>`, html.EscapeString(f))
		}
		b.WriteString(`</figcaption>`)
	}
	if sc != nil && !dr.doc {
		for i := range d.Steps {
			fmt.Fprintf(&b, `<span class="si-step si-dg-mark" data-step="%d" hidden></span>`, sc.steps+i+1)
			sc.ops = append(sc.ops, "")
		}
		sc.steps += len(d.Steps)
	}
	b.WriteString("</figure>\n")
	return b.String()
}

// DiagramPage renders a `type: diagram` file: one frame (orientation:
// landscape, 16:9, or portrait, 3:4) with the title and description over
// the diagrams of its body. The frame carries .si-ig-frame, so si build's
// pictures, PDF, GIF and MP4 cut and film it as they do an infographic.
func DiagramPage(d *deck.Deck, opt Options) Result {
	dr := &deckRenderer{d: d, opt: opt, doc: true, lastState: map[string][]string{}, words: map[string]bool{}, files: map[string]string{}}
	dr.md = dr.markdown()
	dr.resolveTheme()
	if d.Meta.Orientation == "portrait" {
		dr.dgWidth = "600"
	}
	var body strings.Builder
	for _, s := range d.Slides {
		sc := &slideCtx{s: s}
		body.WriteString(dr.postprocess(dr.toHTML(s.Body, sc), s.Dir, sc))
	}
	dr.diagram = true
	res := Result{}
	dr.finish(&res)
	orient := "landscape"
	if d.Meta.Orientation == "portrait" {
		orient = "portrait"
	}
	var b bytes.Buffer
	modeAttr := dr.head(&b)
	b.WriteString(`<style id="si-css">` + "\n" + assets.LayerOrder + assets.DocCSS + dr.themeCSS + dr.accentCSS() + assets.DiagramCSS)
	if dr.chart || dr.infographic {
		b.WriteString(assets.InfographicCSS)
	}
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
	dr.userAndMode(&b, modeAttr)
	fmt.Fprintf(&b, "</head>\n<body class=\"si-doc si-dg-page\" data-si-doc=\"diagram\">\n<main>\n<div class=\"si-ig-frame si-dg-frame\" data-orient=\"%s\">\n", orient)
	if t := d.Title(); t != "" {
		fmt.Fprintf(&b, "<header class=\"si-dg-head\"><h1>%s</h1>", dr.inline(t))
		if desc := strings.TrimSpace(firstNonEmpty(d.Meta.Subtitle, d.Meta.Description)); desc != "" {
			fmt.Fprintf(&b, "<p>%s</p>", dr.inline(desc))
		}
		b.WriteString("</header>\n")
	}
	inner := body.String()
	if t := d.Title(); t != "" { // an AsciiDoc page's = Title is the header already
		if i := strings.Index(inner, "<h1"); i >= 0 && strings.TrimSpace(inner[:i]) == "" {
			if j := strings.Index(inner, "</h1>"); j > i && strings.Contains(inner[i:j], dr.inline(t)) {
				inner = inner[j+5:]
			}
		}
	}
	b.WriteString(`<div class="si-dg-body">` + inner + "</div>\n</div>\n</main>\n")
	dr.problemsBanner(&b, res.Problems)
	dr.timelineJS(&b)
	dr.reload(&b)
	b.WriteString("</body>\n</html>\n")
	res.HTML, res.body = b.Bytes(), body.String()
	return res
}

// DiagramEdit is one diagram fence drawn for the Studio's Diagram view: the
// figure (every state, ending on the last) and its problems.
func DiagramEdit(d *deck.Deck, lang, info, body string, opt Options) (string, []string) {
	dr := &deckRenderer{d: d, opt: opt, doc: true, lastState: map[string][]string{}, words: map[string]bool{}, files: map[string]string{}}
	dr.md = dr.markdown()
	dr.resolveTheme()
	var probs []string
	html := dr.diagramFence(lang, fenceAttrs(strings.TrimLeft(strings.TrimSpace(info), "`~")), body, func(p string) { probs = append(probs, p) })
	return html, probs
}

// DiagramCanvas is the Diagram view's canvas page: the theme, the diagram
// look and runtime, and the editing script; the Studio sends the figure.
func DiagramCanvas(d *deck.Deck, opt Options) []byte {
	dr := &deckRenderer{d: d, opt: opt, doc: true, lastState: map[string][]string{}, words: map[string]bool{}, files: map[string]string{}}
	dr.md = dr.markdown()
	dr.resolveTheme()
	var b bytes.Buffer
	modeAttr := dr.head(&b)
	b.WriteString(`<style id="si-css">` + "\n" + assets.LayerOrder + assets.DocCSS + dr.themeCSS + dr.accentCSS() + assets.DiagramCSS + "</style>\n")
	dr.userAndMode(&b, modeAttr)
	b.WriteString("</head>\n<body class=\"si-doc si-dg-edit\" data-si-doc=\"diagram\">\n<main id=\"si-dg-host\"></main>\n")
	b.WriteString("<script>\n" + assets.DiagramJS + "</script>\n<script>\n" + assets.DiagramEditJS + "</script>\n</body>\n</html>\n")
	return b.Bytes()
}

// FenceOptions are a fence opening line's options (title, direction, numbers …).
func FenceOptions(info string) map[string]string {
	return fenceAttrs(strings.TrimLeft(strings.TrimSpace(info), "`~"))
}

// DiagramSVG is one diagram fence as a standalone SVG file (its own style:
// a built-in theme's tokens and the diagram look), in its first state or
// its last, with the laid-out diagram and the problems si check reports.
func DiagramSVG(lang, info, body, theme string, last, dark bool) (string, *deck.Diagram, []string) {
	attrs := FenceOptions(info)
	d, probs := deck.ParseDiagram(lang, attrs, body)
	if attrs["steps"] == "off" && len(d.States) > 1 {
		d.States, d.Steps = d.States[len(d.States)-1:], nil
	}
	on := 0
	if last {
		on = len(d.States) - 1
	}
	cls := "si-dg si-dg-" + lang
	if lang == "activity" {
		cls = "si-dg si-dg-uml-activity"
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" class="%s si-dg-svg" viewBox="0 0 %g %g" width="%g" height="%g" role="img">`, cls, d.W, d.H, d.W, d.H)
	light, darkTok, ok := assets.ThemeTokens(theme)
	if !ok {
		light, darkTok, _ = assets.ThemeTokens("studio")
	}
	if dark {
		maps.Copy(light, darkTok)
	}
	b.WriteString("<style>svg{")
	for _, k := range slices.Sorted(maps.Keys(light)) {
		fmt.Fprintf(&b, "%s:%s;", k, light[k])
	}
	fmt.Fprintf(&b, "font-size:13px;font-family:var(--si-font-body)}\n%s</style>", assets.DiagramCSS)
	b.WriteString(`<rect width="100%" height="100%" fill="var(--si-bg)"/>`)
	if on >= 0 {
		for i, e := range d.Els {
			if i < len(d.States[on]) {
				dgElSVG(&b, i, e, d.States[on][i], "si-dgc-1")
			}
		}
	}
	b.WriteString("</svg>\n")
	return b.String(), d, probs
}
