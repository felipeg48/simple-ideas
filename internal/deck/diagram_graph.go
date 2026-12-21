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
	col, row    int     // a flowchart box placed with `· at col,row` (1-based; 0: laid out)
}

type gEdge struct {
	a, b  int
	label string
	style string // flowchart: "" solid, dash, thick, both (an arrowhead at each end)
}

var (
	tokenRE = regexp.MustCompile(`(?i)^token\s+(.+)$`)
	eventRE = regexp.MustCompile(`(?i)^event\s+(.+)$`)
)

// graph holds nodes by name, in the order they appear.
type graph struct {
	nodes []*gNode
	by    map[string]int
	edges []gEdge
	down  bool // a flowchart with direction=down: layers top to bottom
	end   int  // a node laid out alone in the last layer (a final state), when > 0
	cell  gGrid
}

// gGrid is where `· at col,row` cells sit: cell 1,1 centred at x0,y0, the
// next ones dx, dy apart; with lanes, laneAt shifts the cross axis.
type gGrid struct {
	x0, y0, dx, dy float64
	laneAt         []float64
}

// cellOrigin is the centre of cell 1,1 for n (its lane's) and the cell size.
func (g *graph) cellOrigin(n *gNode) (x0, y0, dx, dy float64) {
	c := g.cell
	x0, y0, dx, dy = c.x0, c.y0, c.dx, c.dy
	if c.laneAt != nil && n.lane >= 0 && n.lane < len(c.laneAt) {
		if g.down {
			x0 += c.laneAt[n.lane]
		} else {
			y0 += c.laneAt[n.lane]
		}
	}
	return
}

// pin moves the boxes placed with `· at col,row` to their cells.
func (g *graph) pin() {
	for _, n := range g.nodes {
		if n.col > 0 {
			x0, y0, dx, dy := g.cellOrigin(n)
			n.x, n.y = x0+float64(n.col-1)*dx, y0+float64(n.row-1)*dy
		}
	}
}

// cellAt is the cell a box named name would sit in with its centre at x,y.
func (g *graph) cellAt(name string, x, y float64) (int, int) {
	n := &gNode{lane: -1}
	if i, ok := g.by[strings.ToLower(strings.TrimSpace(name))]; ok {
		n = g.nodes[i]
	}
	x0, y0, dx, dy := g.cellOrigin(n)
	return max(1, int(math.Round((x-x0)/dx))+1), max(1, int(math.Round((y-y0)/dy))+1)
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
	for _, n := range g.nodes { // `· at col,row`: the layer is the column (the row, down)
		if n.col > 0 {
			n.layer = n.col - 1
			if g.down {
				n.layer = n.row - 1
			}
			maxL = max(maxL, n.layer)
		}
	}
	if g.end > 0 {
		maxL++
		g.nodes[g.end].layer = maxL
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

// blocked reports whether a node sits on the straight row between a and b.
func (g *graph) blocked(a, b *gNode) bool {
	for _, n := range g.nodes {
		if n.layer > a.layer && n.layer < b.layer && math.Abs(n.y-a.y) < n.h/2+4 {
			return true
		}
	}
	return false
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
	case b.layer > a.layer+1 && (b.y != a.y || g.blocked(a, b)): // over a layer or more: under the chart, not through it
		x1, y1, x2, y2 := a.x, a.y+a.h/2, b.x, b.y+b.h/2
		return fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x1, y1, x1, below, x2, below, x2, y2) + head(x2, y2, -math.Pi/2), (x1 + x2) / 2, below - 22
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

func graphMetric(kind string, attrs map[string]string) *metric {
	m := &metric{d: &Diagram{Kind: kind, Title: attrs["title"]}}
	if m.d.Title != "" {
		m.add(DEl{K: "text", C: "si-dg-title"}, DState{X: 12, Y: 20, O: 1, T: strings.ToUpper(m.d.Title)})
	}
	return m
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
