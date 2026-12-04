package deck

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Graphs (RULES §38): ```state (a state machine: `A → B on event`, then
// `event name` steps move the current state along), ```flowchart (`A → B:
// label`, a name ending in ? is a decision; `token A → B → C` steps move a
// token through it) and ```class (UML classes, `Name: field, method()`, and
// relations `A has many B`, `A is a B`, `A uses B`, `A → B`; one class per
// step). Nodes are laid out in layers left to right from the first one.

type gNode struct {
	name, shape string // shape: box, pill (start and end), dia (a decision); flowchart: io, db, doc, sub, prep, note, manual, delay, bar, start, end
	layer, idx  int
	x, y, w, h  float64 // centre and size
	lane        int     // a flowchart's swimlane (-1: none)
}

type gEdge struct {
	a, b  int
	label string
	style string // flowchart: "" solid, dash, thick, both (an arrowhead at each end)
}

var (
	stEdgeRE = regexp.MustCompile(`^(.+?)\s*(?:-->|->|→)\s*(.+?)(?:\s+on\s+(.+))?$`)
	fcEdgeRE = regexp.MustCompile(`^(.+?)\s*(?:-->|->|→)\s*(.+?)(?:\s*:\s*(.+))?$`)
	tokenRE  = regexp.MustCompile(`(?i)^token\s+(.+)$`)
	eventRE  = regexp.MustCompile(`(?i)^event\s+(.+)$`)
)

// graph holds nodes by name, in the order they appear.
type graph struct {
	nodes []*gNode
	by    map[string]int
	edges []gEdge
	down  bool // a flowchart with direction=down: layers top to bottom
}

func (g *graph) node(name string) int {
	name = strings.TrimSpace(name)
	k := strings.ToLower(name)
	if i, ok := g.by[k]; ok {
		return i
	}
	if g.by == nil {
		g.by = map[string]int{}
	}
	g.nodes = append(g.nodes, &gNode{name: name, shape: "box", lane: -1})
	g.by[k] = len(g.nodes) - 1
	return len(g.nodes) - 1
}

// layout places the nodes in layers (the shortest path from the first
// node; unreachable ones after) left to right, nw × nh each.
func (g *graph) layout(nw, nh, gapX, gapY, top float64) (W, H float64) {
	for _, n := range g.nodes {
		n.layer = -1
	}
	queue := []int{0}
	if len(g.nodes) > 0 {
		g.nodes[0].layer = 0
	}
	for len(queue) > 0 {
		a := queue[0]
		queue = queue[1:]
		for _, e := range g.edges {
			if e.a == a && g.nodes[e.b].layer < 0 {
				g.nodes[e.b].layer = g.nodes[a].layer + 1
				queue = append(queue, e.b)
			}
		}
	}
	maxL := 0
	for _, n := range g.nodes {
		if n.layer < 0 {
			n.layer = maxL + 1
		}
		maxL = max(maxL, n.layer)
	}
	per := make([]int, maxL+1)
	for _, n := range g.nodes {
		n.idx = per[n.layer]
		per[n.layer]++
	}
	rows := 0
	for _, c := range per {
		rows = max(rows, c)
	}
	H = top + float64(rows)*(nh+gapY) - gapY + 70 // room for back edges under
	W = 24 + float64(maxL+1)*(nw+gapX) - gapX
	for _, n := range g.nodes {
		n.w, n.h = nw, nh
		if n.shape == "dia" {
			n.w, n.h = nw*0.9, nh*1.45
		}
		col := per[n.layer]
		n.x = 12 + nw/2 + float64(n.layer)*(nw+gapX)
		n.y = top + nh/2 + (float64(rows-col)*(nh+gapY))/2 + float64(n.idx)*(nh+gapY)
	}
	return W, H
}

// edgePath is the path of edge e in absolute coordinates, where its label
// goes and the arrowhead at its end.
func (g *graph) edgePath(e gEdge, below, above float64) (d string, lx, ly float64) {
	a, b := g.nodes[e.a], g.nodes[e.b]
	head := func(x, y, ang float64) string {
		s1, c1 := math.Sincos(ang + 2.6)
		s2, c2 := math.Sincos(ang - 2.6)
		return fmt.Sprintf(" M%.1f %.1f L%.1f %.1f L%.1f %.1f", x+9*c1, y+9*s1, x, y, x+9*c2, y+9*s2)
	}
	if g.down {
		return g.edgePathDown(e, below, head)
	}
	switch {
	case e.a == e.b: // a loop on itself, over the node
		x, y := a.x, a.y-a.h/2
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x-14, y, x-30, y-44, x+30, y-44, x+14, y) + head(x+14, y, math.Pi/2+0.5), x, y - 40
	case b.layer == a.layer: // the same layer: straight up or down between them
		y1, y2 := a.y+a.h/2, b.y-b.h/2
		ang := math.Pi / 2
		if b.y < a.y {
			y1, y2, ang = a.y-a.h/2, b.y+b.h/2, -math.Pi/2
		}
		return fmt.Sprintf("M%.1f %.1f L%.1f %.1f", a.x, y1, b.x, y2) + head(b.x, y2, ang), a.x + 30, (y1 + y2) / 2
	case b.layer > a.layer:
		x1, y1, x2, y2 := a.x+a.w/2, a.y, b.x-b.w/2, b.y
		mx := (x1 + x2) / 2
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x1, y1, mx, y1, mx, y2, x2, y2) + head(x2, y2, 0), mx, (y1+y2)/2 - 9
	case b.idx == 0 && above > 0: // back to the top box of its layer: over the top
		x1, y1, x2, y2 := a.x, a.y-a.h/2, b.x, b.y-b.h/2
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x1, y1, x1, above, x2, above, x2, y2) + head(x2, y2, math.Pi/2), (x1 + x2) / 2, above + 4
	default: // back (or across) a layer: a curve under both
		x1, y1, x2, y2 := a.x, a.y+a.h/2, b.x, b.y+b.h/2
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x1, y1, x1, below, x2, below, x2, y2) + head(x2, y2, -math.Pi/2), (x1 + x2) / 2, below - 22
	}
}

// drawGraph adds the edges (behind) and the nodes; it returns their
// element indexes.
func (m *metric) drawGraph(g *graph, below, above float64) (edgeAt, nodeAt []int) {
	for _, e := range g.edges {
		d, lx, ly := g.edgePath(e, below, above)
		edgeAt = append(edgeAt, m.add(DEl{K: "line", C: "si-dg-edge", D: d, TX: lx, TY: ly}, DState{O: 1, P: 1, T: e.label}))
	}
	for _, n := range g.nodes {
		k, c := "box", "si-dg-node si-dg-mid"
		switch n.shape {
		case "dia":
			k, c = "dia", "si-dg-node si-dg-dec si-dg-mid"
		case "pill":
			c += " is-end"
		}
		r := 8.0
		if n.shape == "pill" {
			r = n.h / 2
		}
		nodeAt = append(nodeAt, m.add(DEl{K: k, C: c, R: r}, DState{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, O: 1, T: n.name}))
	}
	return edgeAt, nodeAt
}

func graphMetric(kind string, attrs map[string]string) *metric {
	m := &metric{d: &Diagram{Kind: kind, Title: attrs["title"]}}
	if m.d.Title != "" {
		m.add(DEl{K: "text", C: "si-dg-title"}, DState{X: 12, Y: 20, O: 1, T: strings.ToUpper(m.d.Title)})
	}
	return m
}

// ---------- state ----------

func parseState(attrs map[string]string, body string) (*Diagram, []string) {
	var probs []string
	g := &graph{}
	var events []string
	for _, l := range diagramLines(body) {
		switch {
		case eventRE.MatchString(l):
			events = append(events, strings.TrimSpace(eventRE.FindStringSubmatch(l)[1]))
		case stEdgeRE.MatchString(l):
			mm := stEdgeRE.FindStringSubmatch(l)
			from := strings.TrimSpace(mm[1])
			if from == "[*]" || strings.EqualFold(from, "start") {
				g.node(mm[2])
				continue
			}
			g.edges = append(g.edges, gEdge{a: g.node(from), b: g.node(mm[2]), label: strings.TrimSpace(mm[3])})
		default:
			probs = append(probs, fmt.Sprintf("state %q: write A → B on event, or event name for a step", l))
		}
	}
	if len(g.nodes) == 0 {
		return emptyDiagram("state"), append(probs, "state: no transitions (Placed → Paid on authorised)")
	}
	g.nodes[0].shape = "pill"
	m := graphMetric("state", attrs)
	top := 20.0
	if m.d.Title != "" {
		top += 22
	}
	m.d.W, m.d.H = g.layout(150, 46, 110, 34, top+34)
	m.d.W = math.Max(m.d.W, dgWidth(attrs, 0))
	edgeAt, nodeAt := m.drawGraph(g, m.d.H-30, top+10)
	cur := 0
	m.st0[nodeAt[cur]].C = "is-on"
	m.d.States = append(m.d.States, m.st0)
	for _, ev := range events {
		st := dsCopy(m.st0)
		found := -1
		for i, e := range g.edges {
			if e.a == cur && strings.EqualFold(e.label, ev) {
				found = i
				break
			}
		}
		if found < 0 {
			probs = append(probs, fmt.Sprintf("state: no transition from %s on %q", g.nodes[cur].name, ev))
		} else {
			cur = g.edges[found].b
			st[edgeAt[found]].C = "is-on"
		}
		st[nodeAt[0]].C = ""
		st[nodeAt[cur]].C = "is-on"
		m.d.States = append(m.d.States, st)
		m.d.Steps = append(m.d.Steps, ev+" → "+g.nodes[cur].name)
	}
	m.d.In = dsCopy(m.st0)
	for _, i := range edgeAt {
		m.d.In[i].P = 0
	}
	return m.d, probs
}

func arrowAt(x, y, ang float64) string {
	s1, c1 := math.Sincos(ang + 2.6)
	s2, c2 := math.Sincos(ang - 2.6)
	return fmt.Sprintf(" M%.1f %.1f L%.1f %.1f L%.1f %.1f", x+10*c1, y+10*s1, x, y, x+10*c2, y+10*s2)
}

// clipToBox is where the line from n's centre towards (tx, ty) leaves n.
func clipToBox(n *gNode, tx, ty float64) [2]float64 {
	dx, dy := tx-n.x, ty-n.y
	if dx == 0 && dy == 0 {
		return [2]float64{n.x, n.y}
	}
	sx, sy := math.Inf(1), math.Inf(1)
	if dx != 0 {
		sx = (n.w / 2) / math.Abs(dx)
	}
	if dy != 0 {
		sy = (n.h / 2) / math.Abs(dy)
	}
	s := math.Min(sx, sy)
	return [2]float64{n.x + dx*s, n.y + dy*s}
}
