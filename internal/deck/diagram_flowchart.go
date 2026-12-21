package deck

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Flowcharts (RULES §38, flowcharts and UML): `A → B` and `A → B: label`
// (`-->` dashed, `==>` thick, `↔` both ways), a box named alone on a line,
// shapes from the name (`?` a decision; Start, End, Done, Stop terminals)
// or from `· shape` after any name (box, decision, terminal, io, db, doc,
// sub, prep, note, manual, delay), `## Lane` lines for swimlanes, `group
// Name: A, B` for a dashed box around some, `fork A → B, C` and `join B,
// C → D` for the bars, `direction=down` on the fence, and `token A → B → C`
// steps. ```activity is the same with UML activity shapes: a filled dot to
// start, a bullseye to end, rounded actions.

var (
	fcArrowRE = regexp.MustCompile(`\s*(<->|↔|==>|-->|->|→)\s*`)
	fcForkRE  = regexp.MustCompile(`(?i)^fork\s+(.+?)\s*(?:-->|->|→)\s*(.+)$`)
	fcJoinRE  = regexp.MustCompile(`(?i)^join\s+(.+?)\s*(?:-->|->|→)\s*(.+)$`)
	fcGroupRE = regexp.MustCompile(`(?i)^group\s+(.+?)\s*:\s*(.+)$`)
	fcLaneRE  = regexp.MustCompile(`^##\s+(.+)$`)
	fcAtRE    = regexp.MustCompile(`^at\s+([1-9]\d*)\s*,\s*([1-9]\d*)$`)
	fcShapes  = map[string]bool{"box": true, "decision": true, "terminal": true, "io": true, "db": true, "doc": true, "sub": true, "prep": true, "note": true, "manual": true, "delay": true}
)

// fcName splits "Orders DB · db · at 3,1" into the name, its shape ("" none)
// and its cell (0,0 none). An unknown tail keeps the whole text as the name.
func fcName(s string) (name, shape string, col, row int) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, " · ")
	for _, p := range parts[1:] {
		p = strings.ToLower(strings.TrimSpace(p))
		if m := fcAtRE.FindStringSubmatch(p); m != nil {
			col, row = atoiDefault(m[1]), atoiDefault(m[2])
			continue
		}
		if !fcShapes[p] {
			return s, "", 0, 0
		}
		shape = p
	}
	return strings.TrimSpace(parts[0]), shape, col, row
}

func atoiDefault(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func parseFlowchart(attrs map[string]string, body string) (*Diagram, []string) {
	return parseFlow("flowchart", attrs, body)
}

func parseActivity(attrs map[string]string, body string) (*Diagram, []string) {
	return parseFlow("activity", attrs, body)
}

func parseFlow(kind string, attrs map[string]string, body string) (*Diagram, []string) {
	var probs []string
	g := &graph{down: attrs["direction"] == "down"}
	if d := attrs["direction"]; d != "" && d != "down" && d != "right" {
		probs = append(probs, fmt.Sprintf("%s: direction=%q: use right or down", kind, d))
	}
	var lanes []string
	lane := -1
	shapes := map[int]string{}
	var groups []struct {
		name  string
		nodes []int
	}
	node := func(raw string) int {
		name, sh, col, row := fcName(raw)
		_, seen := g.by[strings.ToLower(name)]
		i := g.node(name)
		if !seen {
			g.nodes[i].lane = lane
		}
		if col > 0 {
			g.nodes[i].col, g.nodes[i].row = col, row
		}
		if sh != "" {
			shapes[i] = sh
		}
		return i
	}
	bars := 0
	bar := func() int {
		bars++
		i := g.node(fmt.Sprintf("\x00bar%d", bars))
		g.nodes[i].lane, g.nodes[i].shape = lane, "bar"
		return i
	}
	var tokens [][]int
	for _, l := range diagramLines(body) {
		switch {
		case fcLaneRE.MatchString(l):
			lanes = append(lanes, strings.TrimSpace(fcLaneRE.FindStringSubmatch(l)[1]))
			lane = len(lanes) - 1
		case fcGroupRE.MatchString(l):
			mm := fcGroupRE.FindStringSubmatch(l)
			grp := struct {
				name  string
				nodes []int
			}{name: strings.TrimSpace(mm[1])}
			for _, n := range strings.Split(mm[2], ",") {
				grp.nodes = append(grp.nodes, node(n))
			}
			groups = append(groups, grp)
		case fcForkRE.MatchString(l):
			mm := fcForkRE.FindStringSubmatch(l)
			from, b := node(mm[1]), bar()
			g.edges = append(g.edges, gEdge{a: from, b: b})
			for _, n := range strings.Split(mm[2], ",") {
				g.edges = append(g.edges, gEdge{a: b, b: node(n)})
			}
		case fcJoinRE.MatchString(l):
			mm := fcJoinRE.FindStringSubmatch(l)
			b := bar()
			for _, n := range strings.Split(mm[1], ",") {
				g.edges = append(g.edges, gEdge{a: node(n), b: b})
			}
			g.edges = append(g.edges, gEdge{a: b, b: node(mm[2])})
		case tokenRE.MatchString(l):
			var path []int
			for _, n := range arrowRE.Split(tokenRE.FindStringSubmatch(l)[1], -1) {
				name, _, _, _ := fcName(n)
				i, ok := g.by[strings.ToLower(name)]
				if !ok {
					probs = append(probs, fmt.Sprintf("%s token: %q is not a box of the chart", kind, name))
					continue
				}
				path = append(path, i)
			}
			tokens = append(tokens, path)
		case fcArrowRE.MatchString(l):
			loc := fcArrowRE.FindStringSubmatchIndex(l)
			left, arrow, rest := l[:loc[0]], l[loc[2]:loc[3]], l[loc[1]:]
			right, label, _ := strings.Cut(rest, ": ")
			if strings.HasSuffix(strings.TrimSpace(rest), ":") {
				right = strings.TrimSuffix(strings.TrimSpace(rest), ":")
			}
			style := map[string]string{"-->": "dash", "==>": "thick", "↔": "both", "<->": "both"}[arrow]
			if strings.TrimSpace(left) == "" || strings.TrimSpace(right) == "" {
				probs = append(probs, fmt.Sprintf("%s %q: write A → B (or A → B: label)", kind, l))
				continue
			}
			g.edges = append(g.edges, gEdge{a: node(left), b: node(right), label: strings.TrimSpace(label), style: style})
		default:
			if strings.TrimSpace(l) != "" && !strings.ContainsAny(l, "→>") {
				node(l)
				continue
			}
			probs = append(probs, fmt.Sprintf("%s %q: write A → B (or A → B: label), ## Lane, group Name: A, B, fork A → B, C, join A, B → C, or token A → B → C", kind, l))
		}
	}
	if len(g.nodes) == 0 {
		return emptyDiagram(kind), append(probs, kind+": no boxes (Start → Check stock)")
	}
	for i, n := range g.nodes {
		if n.shape == "bar" {
			continue
		}
		low := strings.ToLower(n.name)
		switch sh := shapes[i]; {
		case sh == "decision" || (sh == "" && strings.HasSuffix(n.name, "?")):
			n.shape = "dia"
		case sh == "terminal" || (sh == "" && (low == "start" || low == "end" || low == "done" || low == "stop")):
			n.shape = "pill"
			if kind == "activity" {
				n.shape = map[bool]string{true: "start", false: "end"}[low == "start"]
			}
		case sh != "" && sh != "box":
			n.shape = sh
		}
	}
	mod := &DiagramModel{Lanes: lanes}
	for i, n := range g.nodes {
		sh := shapes[i]
		switch {
		case n.shape == "bar":
			sh = "bar"
		case sh == "" && n.shape == "dia":
			sh = "decision"
		case sh == "" && (n.shape == "pill" || n.shape == "start" || n.shape == "end"):
			sh = "terminal"
		case sh == "":
			sh = "box"
		}
		mod.Nodes = append(mod.Nodes, ModelNode{Name: n.name, Shape: sh, Lane: n.lane})
	}
	for _, e := range g.edges {
		mod.Edges = append(mod.Edges, ModelEdge{From: g.nodes[e.a].name, To: g.nodes[e.b].name, Label: e.label, Style: e.style})
	}
	for _, grp := range groups {
		mg := ModelGroup{Name: grp.name}
		for _, i := range grp.nodes {
			mg.Nodes = append(mg.Nodes, g.nodes[i].name)
		}
		mod.Groups = append(mod.Groups, mg)
	}
	for _, path := range tokens {
		var names []string
		for _, i := range path {
			names = append(names, g.nodes[i].name)
		}
		mod.Steps = append(mod.Steps, "token "+strings.Join(names, " → "))
	}
	m := graphMetric(kind, attrs)
	m.d.Model = mod
	top := 20.0
	if m.d.Title != "" {
		top += 22
	}
	nw, nh := 140.0, 46.0
	laneAt, laneSize := g.layoutLanes(len(lanes), nw, nh, 72, 40, top+34)
	m.d.W, m.d.H = g.bounds(nw, nh)
	m.d.W = math.Max(m.d.W, dgWidth(attrs, 0))
	m.d.Cell = g.cellAt
	// the lanes, then the groups, behind everything
	for i, name := range lanes {
		var st DState
		if g.down {
			st = DState{X: laneAt[i], Y: top, W: laneSize[i], H: m.d.H - top - 4, O: 1, T: strings.ToUpper(name)}
		} else {
			st = DState{X: 2, Y: laneAt[i], W: m.d.W - 4, H: laneSize[i], O: 1, T: strings.ToUpper(name)}
		}
		m.add(DEl{K: "box", C: "si-dg-swim"}, st)
	}
	for _, grp := range groups {
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, i := range grp.nodes {
			n := g.nodes[i]
			x0, y0 = math.Min(x0, n.x-n.w/2), math.Min(y0, n.y-n.h/2)
			x1, y1 = math.Max(x1, n.x+n.w/2), math.Max(y1, n.y+n.h/2)
		}
		m.add(DEl{K: "box", C: "si-dg-group", R: 10}, DState{X: x0 - 12, Y: y0 - 12, W: x1 - x0 + 24, H: y1 - y0 + 38, O: 1, T: grp.name})
	}
	below, above := m.d.H-30, top+10
	if g.down {
		below = m.d.W - 30 // back edges go round on the right
	}
	edgeAt, nodeAt := m.drawFlow(g, kind, below, above)
	n0 := g.nodes[0]
	tok := m.add(DEl{K: "dot", C: "si-dg-token"}, DState{X: n0.x, Y: n0.y - n0.h/2 - 10, W: 8})
	m.d.States = append(m.d.States, m.st0)
	for _, path := range tokens {
		for j, ni := range path {
			st := dsCopy(m.st0)
			n := g.nodes[ni]
			st[tok].O, st[tok].X, st[tok].Y = 1, n.x, n.y-n.h/2-10
			st[nodeAt[ni]].C = "is-on"
			if j > 0 {
				for ei, e := range g.edges {
					if e.a == path[j-1] && e.b == ni {
						st[edgeAt[ei]].C = "is-on"
					}
				}
			}
			m.d.States = append(m.d.States, st)
			m.d.Steps = append(m.d.Steps, n.name)
		}
	}
	m.d.In = dsCopy(m.st0)
	for _, i := range edgeAt {
		m.d.In[i].P = 0
	}
	for _, i := range nodeAt {
		m.d.In[i].O = 0
	}
	return m.d, probs
}

// layoutLanes places the nodes in layers (as layout does) and, with
// lanes, each lane in its own band: rows (direction right) or columns
// (down). It returns where each lane starts and its size.
func (g *graph) layoutLanes(lanes int, nw, nh, gapX, gapY, top float64) (laneAt, laneSize []float64) {
	defer g.pin()
	g.layout(nw, nh, gapX, gapY, top) // layers and sizes
	if lanes == 0 {
		g.cell = gGrid{x0: 12 + nw/2, y0: top + nh/2, dx: nw + gapX, dy: nh + gapY}
		if g.down {
			g.transpose(nw, nh, gapX, gapY, top)
			g.cell.dx = nw + gapX*0.6
		}
		for _, n := range g.nodes {
			n.setSize(nw, nh, g.down)
		}
		return nil, nil
	}
	for _, n := range g.nodes {
		if n.lane < 0 {
			n.lane = 0
		}
	}
	maxL := 0
	for _, n := range g.nodes {
		maxL = max(maxL, n.layer)
	}
	count := make([][]int, lanes) // count[lane][layer]
	for i := range count {
		count[i] = make([]int, maxL+1)
	}
	for _, n := range g.nodes {
		n.idx = count[n.lane][n.layer]
		count[n.lane][n.layer]++
	}
	span := make([]int, lanes)
	for i := range count {
		for _, c := range count[i] {
			span[i] = max(span[i], c)
		}
		span[i] = max(span[i], 1)
	}
	for _, n := range g.nodes { // a placed box widens its lane to its cell
		if n.col > 0 {
			span[n.lane] = max(span[n.lane], map[bool]int{true: n.col, false: n.row}[g.down])
		}
	}
	at := 0.0
	if g.down {
		at = 12
		for i := range span {
			laneAt = append(laneAt, at)
			laneSize = append(laneSize, float64(span[i])*(nw+gapX)-gapX+40)
			at += laneSize[i] + 8
		}
		g.cell = gGrid{x0: 20 + nw/2, y0: top + 22 + nh/2, dx: nw + gapX, dy: nh + gapY, laneAt: laneAt}
		for _, n := range g.nodes {
			c := float64(count[n.lane][n.layer])
			n.x = laneAt[n.lane] + 20 + nw/2 + (float64(span[n.lane])-c)*(nw+gapX)/2 + float64(n.idx)*(nw+gapX)
			n.y = top + 22 + nh/2 + float64(n.layer)*(nh+gapY)
			n.setSize(nw, nh, true)
		}
		return laneAt, laneSize
	}
	at = top - 6
	for i := range span {
		laneAt = append(laneAt, at)
		laneSize = append(laneSize, float64(span[i])*(nh+gapY)-gapY+40)
		at += laneSize[i] + 8
	}
	g.cell = gGrid{x0: 40 + nw/2, y0: 24 + nh/2, dx: nw + gapX, dy: nh + gapY, laneAt: laneAt}
	for _, n := range g.nodes {
		c := float64(count[n.lane][n.layer])
		n.x = 40 + nw/2 + float64(n.layer)*(nw+gapX)
		n.y = laneAt[n.lane] + 24 + nh/2 + (float64(span[n.lane])-c)*(nh+gapY)/2 + float64(n.idx)*(nh+gapY)
		n.setSize(nw, nh, false)
	}
	return laneAt, laneSize
}

// transpose turns a left-to-right layout top to bottom (no lanes).
func (g *graph) transpose(nw, nh, gapX, gapY, top float64) {
	per := map[int]int{}
	for _, n := range g.nodes {
		per[n.layer] = max(per[n.layer], n.idx+1)
	}
	cols := 0
	for _, c := range per {
		cols = max(cols, c)
	}
	for _, n := range g.nodes {
		c := float64(per[n.layer])
		n.x = 12 + nw/2 + (float64(cols)-c)*(nw+gapX*0.6)/2 + float64(n.idx)*(nw+gapX*0.6)
		n.y = top + nh/2 + float64(n.layer)*(nh+gapY)
		n.setSize(nw, nh, true)
	}
}

// setSize gives a node its size by shape; a bar lies across the flow.
func (n *gNode) setSize(nw, nh float64, down bool) {
	n.w, n.h = nw, nh
	switch n.shape {
	case "dia":
		n.w, n.h = nw*0.9, nh*1.45
	case "bar":
		if down {
			n.w, n.h = nw*1.2, 8
		} else {
			n.w, n.h = 8, nh*1.4
		}
	case "start", "end":
		n.w, n.h = 26, 26
	}
}

// bounds is the diagram's size around its nodes.
func (g *graph) bounds(nw, nh float64) (W, H float64) {
	for _, n := range g.nodes {
		W, H = math.Max(W, n.x+n.w/2+12), math.Max(H, n.y+n.h/2)
	}
	if g.down {
		return W + 70, H + 24 // room on the right for back edges
	}
	return W, H + 70 // room under for back edges
}

// edgePathDown is edgePath for a top-to-bottom flowchart.
func (g *graph) edgePathDown(e gEdge, right float64, head func(x, y, ang float64) string) (string, float64, float64) {
	a, b := g.nodes[e.a], g.nodes[e.b]
	switch {
	case e.a == e.b:
		x, y := a.x+a.w/2, a.y
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x, y-12, x+44, y-30, x+44, y+30, x, y+12) + head(x, y+12, math.Pi+0.5), x + 40, y
	case b.layer == a.layer:
		x1, x2 := a.x+a.w/2, b.x-b.w/2
		ang := 0.0
		if b.x < a.x {
			x1, x2, ang = a.x-a.w/2, b.x+b.w/2, math.Pi
		}
		return fmt.Sprintf("M%.1f %.1f L%.1f %.1f", x1, a.y, x2, b.y) + head(x2, b.y, ang), (x1 + x2) / 2, a.y - 8
	case b.layer > a.layer:
		x1, y1, x2, y2 := a.x, a.y+a.h/2, b.x, b.y-b.h/2
		my := (y1 + y2) / 2
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x1, y1, x1, my, x2, my, x2, y2) + head(x2, y2, math.Pi/2), (x1+x2)/2 + 26, my + 4
	default: // back up: round on the right
		x1, y1, x2, y2 := a.x+a.w/2, a.y, b.x+b.w/2, b.y
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x1, y1, right, y1, right, y2, x2, y2) + head(x2, y2, math.Pi), right - 14, (y1 + y2) / 2
	}
}

// drawFlow adds the edges (behind) and the nodes in their shapes.
func (m *metric) drawFlow(g *graph, kind string, below, above float64) (edgeAt, nodeAt []int) {
	for _, e := range g.edges {
		d, lx, ly := g.edgePath(e, below, above)
		c := "si-dg-edge"
		switch e.style {
		case "dash":
			c += " si-dg-dash"
		case "thick":
			c += " si-dg-thick"
		case "both": // a head at the start too
			a, b := g.nodes[e.a], g.nodes[e.b]
			ang := math.Atan2(a.y-b.y, a.x-b.x)
			x, y := a.x+math.Cos(ang+math.Pi)*a.w/2, a.y+math.Sin(ang+math.Pi)*a.h/2
			if !g.down && b.layer != a.layer {
				x, y, ang = a.x+a.w/2, a.y, math.Pi
			} else if g.down && b.layer != a.layer {
				x, y, ang = a.x, a.y+a.h/2, -math.Pi/2
			}
			s1, c1 := math.Sincos(ang + 2.6)
			s2, c2 := math.Sincos(ang - 2.6)
			d += fmt.Sprintf(" M%.1f %.1f L%.1f %.1f L%.1f %.1f", x+9*c1, y+9*s1, x, y, x+9*c2, y+9*s2)
		}
		edgeAt = append(edgeAt, m.add(DEl{K: "line", C: c, D: d, TX: lx, TY: ly}, DState{O: 1, P: 1, T: e.label}))
	}
	for _, n := range g.nodes {
		st := DState{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, O: 1, T: n.name}
		switch n.shape {
		case "dia":
			nodeAt = append(nodeAt, m.add(DEl{K: "dia", C: "si-dg-node si-dg-dec si-dg-mid"}, st))
		case "pill":
			nodeAt = append(nodeAt, m.add(DEl{K: "box", C: "si-dg-node si-dg-mid is-end", R: n.h / 2}, st))
		case "bar":
			st.T = ""
			nodeAt = append(nodeAt, m.add(DEl{K: "box", C: "si-dg-fork", R: 2}, st))
		case "box":
			r := 8.0
			if kind == "activity" || kind == "state" {
				r = 16
			}
			nodeAt = append(nodeAt, m.add(DEl{K: "box", C: "si-dg-node si-dg-mid", R: r}, st))
		default:
			nodeAt = append(nodeAt, m.add(DEl{K: "fig", C: "si-dg-node si-dg-mid si-dg-fig is-" + n.shape, D: figPath(n.shape, n.w, n.h)}, st))
		}
	}
	return edgeAt, nodeAt
}

// figPath is a flowchart shape's outline in a w × h box.
func figPath(shape string, w, h float64) string {
	f := func(format string, a ...any) string { return fmt.Sprintf(format, a...) }
	switch shape {
	case "io": // a parallelogram
		return f("M%g 0H%gL%g %gH0Z", w*0.14, w, w*0.86, h)
	case "db": // a cylinder
		ry := h * 0.14
		return f("M0 %gA%g %g 0 0 1 %g %gV%gA%g %g 0 0 1 0 %gZM0 %gA%g %g 0 0 0 %g %g", ry, w/2, ry, w, ry, h-ry, w/2, ry, h-ry, ry, w/2, ry, w, ry)
	case "doc": // a sheet with a wavy foot
		return f("M0 0H%gV%gQ%g %g %g %gT0 %gZ", w, h*0.82, w*0.75, h*0.62, w/2, h*0.82, h*0.82)
	case "sub": // a box with double sides
		return f("M0 0H%gV%gH0ZM%g 0V%gM%g 0V%g", w, h, w*0.08, h, w*0.92, h)
	case "prep": // a hexagon
		return f("M%g 0H%gL%g %gL%g %gH%gL0 %gZ", w*0.15, w*0.85, w, h/2, w*0.85, h, w*0.15, h/2)
	case "note": // a sheet with a folded corner
		return f("M0 0H%gL%g %gV%gH0ZM%g 0V%gH%g", w*0.85, w, h*0.25, h, w*0.85, h*0.25, w)
	case "manual": // a trapezoid
		return f("M0 0H%gL%g %gH%gZ", w, w*0.88, h, w*0.12)
	case "delay": // a D
		return f("M0 0H%gA%g %g 0 0 1 %g %gH0Z", w-h/2, h/2, h/2, w-h/2, h)
	case "start": // a filled dot
		return circ(w/2, h/2, w/2)
	case "end": // a bullseye (three rings, filled even-odd)
		return circ(w/2, h/2, w/2) + circ(w/2, h/2, w*0.38) + circ(w/2, h/2, w*0.24)
	}
	return f("M0 0H%gV%gH0Z", w, h)
}

// circ is a circle as path data.
func circ(cx, cy, r float64) string {
	return fmt.Sprintf("M%g %gA%g %g 0 1 1 %g %gA%g %g 0 1 1 %g %gZ", cx, cy-r, r, r, cx, cy+r, r, r, cx, cy-r)
}
