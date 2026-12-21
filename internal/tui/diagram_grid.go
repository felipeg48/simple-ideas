package tui

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// dgHas reports whether a class list holds any of the classes.
func dgHas(cls string, any ...string) bool {
	for _, f := range strings.Fields(cls) {
		for _, a := range any {
			if f == a {
				return true
			}
		}
	}
	return false
}

// dgLabel is an element's text in a state: its first line and the second.
func dgLabel(s deck.DState) string {
	return strings.TrimSpace(stripMarks(s.T + " " + s.U))
}

// dgBoxy reports whether an element is drawn as a rectangle.
func dgBoxy(k string) bool {
	return k == "box" || k == "bar" || k == "card" || k == "dia" || k == "fig"
}

// containers hold other boxes and lines; their name sits on the border.
var dgContainers = []string{"si-dg-swim", "si-dg-pkg", "si-dg-frag", "si-dg-comp", "si-dg-sys", "si-dg-group", "si-dg-lane"}

var dgTokRE = regexp.MustCompile(`[MmLlHhVvCcSsQqTtAaZz]|-?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?`)

// dgPath reads an SVG path into its subpaths as absolute points; a curve
// keeps its control points, so the curved elbows of an edge stay elbows.
func dgPath(d string, ox, oy float64) [][][2]float64 {
	toks := dgTokRE.FindAllString(d, -1)
	var subs [][][2]float64
	var cur [][2]float64
	x, y, sx, sy := 0.0, 0.0, 0.0, 0.0
	cmd := ""
	add := func(px, py float64) { cur = append(cur, [2]float64{px + ox, py + oy}) }
	for i := 0; i < len(toks); {
		if _, err := strconv.ParseFloat(toks[i], 64); err != nil {
			cmd = toks[i]
			i++
			if cmd == "Z" || cmd == "z" {
				x, y = sx, sy
				add(x, y)
				continue
			}
		}
		n := map[string]int{"M": 2, "L": 2, "T": 2, "H": 1, "V": 1, "C": 6, "S": 4, "Q": 4, "A": 7}[strings.ToUpper(cmd)]
		if n == 0 || i+n > len(toks) {
			break
		}
		v := make([]float64, n)
		for j := range v {
			f, err := strconv.ParseFloat(toks[i+j], 64)
			if err != nil {
				return append(subs, cur)
			}
			v[j] = f
		}
		i += n
		bx, by := 0.0, 0.0
		if cmd == strings.ToLower(cmd) { // relative
			bx, by = x, y
		}
		switch strings.ToUpper(cmd) {
		case "M":
			if len(cur) > 0 {
				subs = append(subs, cur)
			}
			cur = nil
			x, y = bx+v[0], by+v[1]
			sx, sy = x, y
			add(x, y)
			cmd = map[bool]string{true: "L", false: "l"}[cmd == "M"]
		case "L", "T":
			x, y = bx+v[0], by+v[1]
			add(x, y)
		case "H":
			x = bx + v[0]
			add(x, y)
		case "V":
			y = by + v[0]
			add(x, y)
		case "A":
			x, y = bx+v[5], by+v[6]
			add(x, y)
		default: // C, S, Q: control points, then the end
			for j := 0; j+1 < n; j += 2 {
				add(bx+v[j], by+v[j+1])
			}
			x, y = bx+v[n-2], by+v[n-1]
		}
	}
	if len(cur) > 0 {
		subs = append(subs, cur)
	}
	return subs
}

// dgSpan is the larger side of the points' bounding box.
func dgSpan(pts [][2]float64) float64 {
	if len(pts) == 0 {
		return 0
	}
	x0, y0, x1, y1 := pts[0][0], pts[0][1], pts[0][0], pts[0][1]
	for _, p := range pts {
		x0, y0, x1, y1 = math.Min(x0, p[0]), math.Min(y0, p[1]), math.Max(x1, p[0]), math.Max(y1, p[1])
	}
	return math.Max(x1-x0, y1-y0)
}

// dgNear is how close a stroke comes to a point.
func dgNear(pts [][2]float64, p [2]float64) float64 {
	d := math.Inf(1)
	for _, q := range pts {
		d = math.Min(d, math.Hypot(q[0]-p[0], q[1]-p[1]))
	}
	return d
}

// dgEnd is where a drawn line ends: its cell and the way it was going.
type dgEnd struct {
	r, c, dr, dc int
	tone         uint8
}

// rune picks the rune for the way the line was going: up, down, left, right.
func (en dgEnd) rune(runes string) rune {
	rs := []rune(runes)
	switch {
	case en.dr < 0:
		return rs[0]
	case en.dr > 0:
		return rs[1]
	case en.dc < 0:
		return rs[2]
	}
	return rs[3]
}

// mark puts a rune at a line's end.
func (g *dgGrid) mark(en dgEnd, ch rune) {
	if cl := g.at(en.r, en.c); cl != nil {
		cl.ch, cl.tone = ch, max(cl.tone, en.tone)
	}
}

// dgRoute turns a polyline into grid cells, one step at a time: a slanted
// run becomes an elbow (down, across, down when it is taller than wide).
func dgRoute(pts [][2]float64, cx, cy func(float64) int) [][2]int {
	var cells [][2]int
	walk := func(r0, c0, r1, c1 int) { // straight: r0 == r1 or c0 == c1
		for {
			if n := len(cells); n == 0 || cells[n-1] != [2]int{r0, c0} {
				cells = append(cells, [2]int{r0, c0})
			}
			if r0 == r1 && c0 == c1 {
				return
			}
			switch {
			case r0 < r1:
				r0++
			case r0 > r1:
				r0--
			case c0 < c1:
				c0++
			default:
				c0--
			}
		}
	}
	for k := 1; k < len(pts); k++ {
		a, b := pts[k-1], pts[k]
		r0, c0, r1, c1 := cy(a[1]), cx(a[0]), cy(b[1]), cx(b[0])
		switch {
		case r0 == r1 || c0 == c1:
			walk(r0, c0, r1, c1)
		case math.Abs(b[1]-a[1]) >= math.Abs(b[0]-a[0]):
			m := (r0 + r1) / 2
			walk(r0, c0, m, c0)
			walk(m, c0, m, c1)
			walk(m, c1, r1, c1)
		default:
			m := (c0 + c1) / 2
			walk(r0, c0, r0, m)
			walk(r0, m, r1, m)
			walk(r1, m, r1, c1)
		}
	}
	return cells
}

type dgText struct {
	r, c   int
	s      string
	anchor byte // s start, m middle, e end
	tone   uint8
}

// dgAnchor is how the SVG anchors an element's text (diagram.css).
func dgAnchor(e deck.DEl) byte {
	switch {
	case dgHas(e.C, "is-self"):
		return 's'
	case dgHas(e.C, "si-dg-ylab", "si-dg-unit", "si-dg-pct", "si-dg-avg"):
		return 'e'
	case dgHas(e.C, "si-dg-tick", "si-dg-today", "si-dg-actor", "si-dg-msg", "si-dg-xlab", "si-dg-mid", "si-dg-edge", "si-dg-cls", "si-dg-erel", "si-dg-ucrel", "si-dg-ucactor", "si-dg-rel"):
		return 'm'
	}
	return 's'
}

// dgHidden: the SVG draws no text for these (diagram.css).
func dgHidden(e deck.DEl) bool {
	return dgHas(e.C, "si-dg-lane", "si-dg-key", "si-dg-ideal", "si-dg-col") || (e.K == "fig" && dgHas(e.C, "is-start", "is-end"))
}

// dgDraw lays a diagram's state on onto a grid w columns wide; nil when it
// does not fit (a list is drawn instead). prev, when set, is the state
// before: what is new since is in the accent colour.
func dgDraw(d *deck.Diagram, on int, prev []deck.DState, w int) *dgGrid {
	if w < 24 || d.W <= 0 || d.H <= 0 {
		return nil
	}
	st := d.States[on]
	vis := func(i int) bool { return i < len(st) && st[i].O > 0 }
	sx := float64(w-1) / d.W
	// a row per 16 units, more where a box needs room for its lines
	sy := 1 / 16.0
	for i, e := range d.Els {
		if !vis(i) || !dgBoxy(e.K) || st[i].H < 24 || dgHas(e.C, dgContainers...) {
			continue
		}
		need := 3.0
		if e.K == "card" {
			need = 4 + float64(len(e.Lines))
			if e.Stereo != "" {
				need++
			}
		}
		sy = math.Max(sy, (need-0.4)/st[i].H)
	}
	if d.H*sy > 160 {
		return nil
	}
	cx := func(x float64) int { return int(math.Round(x * sx)) }
	cy := func(y float64) int { return int(math.Round(y * sy)) }
	g := newDgGrid(w, cy(d.H)+1)
	tone := func(i int) uint8 {
		switch {
		case prev != nil && (i >= len(prev) || prev[i].O <= 0), dgHas(st[i].C, "is-on"):
			return toneAccent
		case st[i].O < 1:
			return toneMuted
		}
		return toneLine
	}
	textTone := func(i int) uint8 {
		if t := tone(i); t != toneLine {
			return t
		}
		return toneText
	}
	var texts []dgText
	add := func(r, c int, s string, anchor byte, t uint8) {
		if s != "" {
			texts = append(texts, dgText{r, c, s, anchor, t})
		}
	}
	fill := func(r0, r1, c0, c1 int, ch rune, t uint8) {
		for r := r0; r <= r1; r++ {
			for c := c0; c <= c1; c++ {
				if cl := g.at(r, c); cl != nil {
					cl.ch, cl.tone, cl.in = ch, t, true
				}
			}
		}
	}
	// boxes first: their borders, the cells inside kept clear of lines
	for i, e := range d.Els {
		if !vis(i) || !dgBoxy(e.K) {
			continue
		}
		s := st[i]
		c0, c1, r0, r1 := cx(s.X), cx(s.X+s.W), cy(s.Y), cy(s.Y+s.H)
		t, tt := tone(i), textTone(i)
		txt := dgLabel(s)
		if dgHidden(e) {
			txt = ""
		}
		switch {
		case e.K == "fig" && dgHas(e.C, "is-start", "is-end"), e.K == "box" && dgHas(e.C, "is-end") && txt == "":
			ch := '●'
			if dgHas(e.C, "is-end") {
				ch = '◉'
			}
			fill(cy(s.Y+s.H/2), cy(s.Y+s.H/2), cx(s.X+s.W/2), cx(s.X+s.W/2), ch, t)
			continue
		case dgHas(e.C, "si-dg-col", "si-dg-fork"): // solid: a column, a fork bar
			fill(r0, max(r0, r1-1), c0, max(c0, c1-1), '█', t)
			continue
		case dgHas(e.C, "si-dg-colhead"):
			add(cy(s.Y+s.H/2), c0+2, txt, 's', toneBold)
			continue
		case e.K == "bar":
			r, n := cy(s.Y+s.H/2), max(1, c1-c0)
			fill(r, r, c0, c0+n-1, '░', t)
			fill(r, r, c0, c0+int(math.Round(float64(n)*s.P))-1, '▓', t)
			add(r, c0+1, txt, 's', toneBold)
			continue
		}
		if txt == "" && c1-c0 < 3 && r1 > r0 { // narrow: an activation bar
			c := cx(s.X + s.W/2)
			for r := r0; r <= r1; r++ {
				if cl := g.at(r, c); cl != nil {
					cl.ch, cl.tone, cl.box = '┃', t, true
				}
			}
			continue
		}
		if r1-r0 < 2 || c1-c0 < 3 { // too low for a border: [label] on one row
			add(cy(s.Y+s.H/2), (c0+c1)/2, "["+ansi.Truncate(txt, max(1, c1-c0-2), "…")+"]", 'm', tt)
			continue
		}
		dash := dgHas(e.C, "si-dg-group")
		for c := c0; c < c1; c++ {
			g.link([2]int{r0, c}, [2]int{r0, c + 1}, dash, t)
			g.link([2]int{r1, c}, [2]int{r1, c + 1}, dash, t)
		}
		for r := r0; r < r1; r++ {
			g.link([2]int{r, c0}, [2]int{r + 1, c0}, dash, t)
			g.link([2]int{r, c1}, [2]int{r + 1, c1}, dash, t)
		}
		container := dgHas(e.C, dgContainers...)
		for r := r0; r <= r1; r++ {
			for c := c0; c <= c1; c++ {
				if cl := g.at(r, c); cl != nil {
					if r == r0 || r == r1 || c == c0 || c == c1 {
						cl.box, cl.tone = true, t
					} else if !container {
						cl.in = true
					}
				}
			}
		}
		fit := func(s string) string { return ansi.Truncate(s, max(1, c1-c0-3), "…") }
		fitMid := func(s string) string { return ansi.Truncate(s, max(1, c1-c0-1), "…") }
		switch {
		case container && dgHas(e.C, "si-dg-group"): // a group's name at its foot
			if txt != "" {
				add(r1, c0+2, " "+fit(txt)+" ", 's', tt)
			}
		case container:
			if txt != "" {
				add(r0, c0+2, " "+fit(txt)+" ", 's', tt)
			}
		case e.K == "card": // a title, a rule, then its lines
			r := r0 + 1
			if e.Stereo != "" {
				add(r, (c0+c1+1)/2, fitMid("«"+e.Stereo+"»"), 'm', toneMuted)
				r++
			}
			add(r, (c0+c1+1)/2, fitMid(stripMarks(s.T)), 'm', max(tt, toneBold))
			r++
			rule := func(r int) {
				for c := c0; c < c1; c++ {
					g.c[r][c].in, g.c[r][c+1].in = false, false
					g.link([2]int{r, c}, [2]int{r, c + 1}, false, t)
				}
			}
			if r < r1 {
				rule(r)
			}
			r++
			for k, l := range e.Lines {
				if r >= r1 {
					break
				}
				if r == r1-1 && k < len(e.Lines)-1 {
					add(r, c0+2, "…", 's', toneMuted)
					break
				}
				if l == "" {
					rule(r)
				} else {
					add(r, c0+2, fit(stripMarks(l)), 's', tt)
				}
				r++
			}
		default:
			if e.K == "dia" || dgHas(e.C, "is-decision", "is-choice") {
				txt = "◇ " + txt
			}
			if dgHas(e.C, "si-dg-mid", "si-dg-actor") || e.K == "dia" || e.K == "fig" {
				add((r0+r1)/2, (c0+c1+1)/2, fitMid(txt), 'm', tt)
			} else {
				add((r0+r1)/2, c0+2, fit(txt), 's', tt)
			}
		}
	}
	// then lines: orthogonal runs between their points, heads at their ends
	var ends []dgEnd
	var heads []int // elements that are only a head (a class relation's)
	for i, e := range d.Els {
		if !vis(i) || e.K != "line" || dgHas(e.C, "si-dg-grid") {
			continue
		}
		s := st[i]
		subs := dgPath(e.D, s.X, s.Y)
		var main [][2]float64
		var tips [][][2]float64
		for _, p := range subs {
			if main == nil && (dgSpan(p) > 22 || len(subs) == 1) {
				main = p
			} else {
				tips = append(tips, p)
			}
		}
		if main == nil || dgSpan(main) <= 22 {
			heads = append(heads, i)
			continue
		}
		t := tone(i)
		dash := dgHas(e.C, "is-reply", "si-dg-else", "si-dg-ideal", "si-dg-scope", "si-dg-pct", "si-dg-avg", "si-dg-dash", "si-dg-ucrel", "is-uses", "is-implements", "si-dg-release")
		cells := dgRoute(main, cx, cy)
		for k := 1; k < len(cells); k++ {
			g.link(cells[k-1], cells[k], dash, t)
		}
		if len(cells) >= 2 {
			// endAt: the last cell of the line outside the boxes it touches
			endAt := func(cs [][2]int) dgEnd {
				k := len(cs) - 1
				for k > 1 {
					if cl := g.at(cs[k][0], cs[k][1]); cl != nil && !cl.box && !cl.in {
						break
					}
					k--
				}
				return dgEnd{cs[k][0], cs[k][1], cs[k][0] - cs[k-1][0], cs[k][1] - cs[k-1][1], t}
			}
			rev := make([][2]int, len(cells))
			for k := range cells {
				rev[k] = cells[len(cells)-1-k]
			}
			a, b := endAt(rev), endAt(cells)
			ends = append(ends, a, b)
			for _, h := range tips {
				en := b
				if dgNear(h, main[0]) < dgNear(h, main[len(main)-1]) {
					en = a
				}
				g.mark(en, en.rune("▲▼◀▶"))
			}
		}
		if txt := dgLabel(s); txt != "" && !dgHidden(e) {
			r := cy(s.Y + e.TY)
			if dgHas(e.C, "si-dg-msg") && !dgHas(e.C, "is-self") && r == cy(s.Y) {
				r-- // a message's text over its arrow
			}
			add(r, cx(s.X+e.TX), txt, dgAnchor(e), textTone(i))
		}
	}
	for _, i := range heads { // a separate head: at the nearest line end
		e, s := d.Els[i], st[i]
		var pts [][2]float64
		for _, p := range dgPath(e.D, s.X, s.Y) {
			pts = append(pts, p...)
		}
		if dgHas(e.C, "si-dg-destroy") {
			add(cy(s.Y), cx(s.X), "✕", 'm', tone(i))
			continue
		}
		best, bd := -1, 3.0
		for k, en := range ends {
			for _, p := range pts {
				if dist := math.Hypot(p[0]*sx-float64(en.c), (p[1]*sy-float64(en.r))*2); dist < bd {
					best, bd = k, dist
				}
			}
		}
		if best < 0 {
			continue
		}
		en := ends[best]
		en.tone = max(en.tone, tone(i))
		switch {
		case dgHas(e.C, "si-dg-crow"): // an ER end: its line says enough
		case dgHas(e.C, "is-owns"):
			g.mark(en, '◆')
		case dgHas(e.C, "is-holds"):
			g.mark(en, '◇')
		case dgHas(e.C, "is-inherit", "is-implements"):
			g.mark(en, en.rune("△▽◁▷"))
		default:
			g.mark(en, en.rune("▲▼◀▶"))
		}
	}
	// text last, over everything
	for i, e := range d.Els {
		if !vis(i) || dgHidden(e) {
			continue
		}
		s := st[i]
		switch e.K {
		case "text":
			add(cy(s.Y), cx(s.X), dgLabel(s), dgAnchor(e), textTone(i))
		case "ms":
			add(cy(s.Y), cx(s.X), "◆", 'm', toneAccent)
		case "dot":
			add(cy(s.Y), cx(s.X), "●", 'm', tone(i))
		}
	}
	for _, l := range texts {
		n := ansi.StringWidth(l.s)
		c := l.c
		switch l.anchor {
		case 'm':
			c -= n / 2
		case 'e':
			c -= n
		}
		g.text(l.r, max(0, min(c, g.w-n)), l.s, l.tone)
	}
	return g
}

// dgList is a diagram as a list, for a grid too small: its boxes, then the
// steps shown (or its labelled lines when it has no steps).
func dgList(d *deck.Diagram, on, w int) []string {
	st := d.States[on]
	var boxes, lines []string
	for i, e := range d.Els {
		if i >= len(st) || st[i].O <= 0 || dgHidden(e) {
			continue
		}
		txt := dgLabel(st[i])
		switch {
		case txt == "":
		case dgBoxy(e.K):
			boxes = append(boxes, "▢ "+txt)
		case e.K == "line" && len(d.Steps) == 0:
			lines = append(lines, "→ "+txt)
		}
	}
	for k := 0; k < on && k < len(d.Steps); k++ {
		lines = append(lines, fmt.Sprintf("%d. %s", k+1, stripMarks(d.Steps[k])))
	}
	var out []string
	for _, l := range append(boxes, lines...) {
		out = append(out, ansi.Truncate(l, max(8, w), "…"))
	}
	return out
}
