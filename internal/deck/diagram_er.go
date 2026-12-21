package deck

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Entity-relationship diagrams (RULES §43): `Entity: id PK, customer_id FK,
// email UK, name` (an attribute's last words PK, FK, UK are its keys), and
// `A 1 ── * B: label` relations with crow's-foot ends for 1, 0..1, *, 0..*,
// 1..* (many and one too; ──, --, — or - between). One entity per step, a
// relation once both its ends are shown.

var (
	erRelRE  = regexp.MustCompile(`(?i)^(.+?)\s+(0\.\.1|1\.\.\*|0\.\.\*|1|\*|many|one)\s*(?:─+|-+|—+)\s*(0\.\.1|1\.\.\*|0\.\.\*|1|\*|many|one)\s+(.+?)(?:\s*:\s*(.+))?$`)
	erDeclRE = regexp.MustCompile(`^([A-Za-z_][\w ]*?)\s*:\s*(.*)$`)
)

// crowFoot is the end mark of a relation at (x, y) on an entity's edge,
// the line leaving it at angle ang (away from the entity).
func crowFoot(mult string, x, y, ang float64) string {
	c, s := math.Cos(ang), math.Sin(ang)
	at := func(d, p float64) (float64, float64) { return x + d*c - p*s, y + d*s + p*c } // d along the line, p across it
	bar := func(d float64) string {
		x1, y1 := at(d, -7)
		x2, y2 := at(d, 7)
		return fmt.Sprintf("M%.1f %.1f L%.1f %.1f", x1, y1, x2, y2)
	}
	crow := func() string {
		tx, ty := at(12, 0)
		a1, b1 := at(0, -8)
		a2, b2 := at(0, 8)
		return fmt.Sprintf("M%.1f %.1f L%.1f %.1f L%.1f %.1f M%.1f %.1f L%.1f %.1f", a1, b1, tx, ty, a2, b2, x, y, tx, ty)
	}
	ring := func(d float64) string {
		cx, cy := at(d, 0)
		return circ(cx, cy, 5)
	}
	switch mult {
	case "1":
		return bar(8) + " " + bar(14)
	case "0..1":
		return bar(8) + " " + ring(20)
	case "1..*":
		return crow() + " " + bar(18)
	default: // *, 0..*
		return crow() + " " + ring(22)
	}
}

func parseER(attrs map[string]string, body string) (*Diagram, []string) {
	var probs []string
	g := &graph{}
	attrsOf := map[int][]string{}
	type rel struct {
		a, b         int
		ma, mb, text string
	}
	var rels []rel
	norm := func(m string) string {
		switch strings.ToLower(m) {
		case "many":
			return "*"
		case "one":
			return "1"
		}
		return m
	}
	var relLines [][]string
	for _, l := range diagramLines(body) {
		switch {
		case erRelRE.MatchString(l):
			relLines = append(relLines, erRelRE.FindStringSubmatch(l))
		case erDeclRE.MatchString(l):
			mm := erDeclRE.FindStringSubmatch(l)
			i := g.node(strings.TrimSpace(mm[1]))
			attrsOf[i] = append(attrsOf[i], splitMembers(mm[2])...)
		default:
			probs = append(probs, fmt.Sprintf("er %q: write Entity: id PK, name, or A 1 ── * B: label", l))
		}
	}
	for _, mm := range relLines {
		a, okA := g.by[strings.ToLower(strings.TrimSpace(mm[1]))]
		b, okB := g.by[strings.ToLower(strings.TrimSpace(mm[4]))]
		for _, u := range []struct {
			ok   bool
			name string
		}{{okA, mm[1]}, {okB, mm[4]}} {
			if !u.ok {
				probs = append(probs, fmt.Sprintf("er: %q is not an entity (declare it: %s: id PK)", strings.TrimSpace(u.name), strings.TrimSpace(u.name)))
			}
		}
		if okA && okB {
			rels = append(rels, rel{a: a, b: b, ma: norm(mm[2]), mb: norm(mm[3]), text: strings.TrimSpace(mm[5])})
		}
	}
	if len(g.nodes) == 0 {
		return emptyDiagram("er"), append(probs, "er: no entities (Customer: id PK, email UK)")
	}
	mod := &DiagramModel{}
	for i, n := range g.nodes {
		mod.Nodes = append(mod.Nodes, ModelNode{Name: n.name, Members: attrsOf[i], Lane: -1})
	}
	for _, r := range rels {
		mod.Edges = append(mod.Edges, ModelEdge{From: g.nodes[r.a].name, To: g.nodes[r.b].name, MultFrom: r.ma, Mult: r.mb, Label: r.text})
	}
	m := graphMetric("er", attrs)
	m.d.Model = mod
	top := 20.0
	if m.d.Title != "" {
		top += 22
	}
	nw := 170.0
	for i, n := range g.nodes {
		nw = math.Max(nw, 8.4*float64(len([]rune(n.name)))+30)
		for _, a := range attrsOf[i] {
			nw = math.Max(nw, 6.6*float64(len([]rune(a)))+40)
		}
	}
	nw = math.Min(nw, 320)
	cardH := func(i int) float64 { return 30 + 4 + 18*float64(max(1, len(attrsOf[i]))) + 10 }
	rowH := 0.0
	for i := range g.nodes {
		rowH = math.Max(rowH, cardH(i))
	}
	for _, r := range rels {
		g.edges = append(g.edges, gEdge{a: r.a, b: r.b})
	}
	m.d.W, m.d.H = g.layout(nw, rowH, 130, 40, top)
	m.d.H -= 50
	m.d.W = math.Max(m.d.W, dgWidth(attrs, 0))
	for i, n := range g.nodes {
		h := cardH(i)
		n.y += (h - n.h) / 2
		n.h = h
	}
	relAt := make([][]int, len(rels))
	seen := map[[2]int]int{}
	for j, r := range rels {
		a, b := *g.nodes[r.a], *g.nodes[r.b]
		pair := [2]int{min(r.a, r.b), max(r.a, r.b)}
		if k := seen[pair]; k > 0 {
			off := 16 * float64(k)
			ang := math.Atan2(b.y-a.y, b.x-a.x) + math.Pi/2
			dx, dy := off*math.Cos(ang), off*math.Sin(ang)
			a.x, a.y, b.x, b.y = a.x+dx, a.y+dy, b.x+dx, b.y+dy
		}
		seen[pair]++
		p1, p2 := clipToBox(&a, b.x, b.y), clipToBox(&b, a.x, a.y)
		ang := math.Atan2(p2[1]-p1[1], p2[0]-p1[0])
		relAt[j] = append(relAt[j],
			m.add(DEl{K: "line", C: "si-dg-erel", D: fmt.Sprintf("M%.1f %.1f L%.1f %.1f", p1[0], p1[1], p2[0], p2[1]), TX: (p1[0] + p2[0]) / 2, TY: (p1[1]+p2[1])/2 - 9}, DState{O: 1, P: 1, T: r.text}),
			m.add(DEl{K: "line", C: "si-dg-crow", D: crowFoot(r.ma, p1[0], p1[1], ang)}, DState{O: 1, P: 1}),
			m.add(DEl{K: "line", C: "si-dg-crow", D: crowFoot(r.mb, p2[0], p2[1], ang+math.Pi)}, DState{O: 1, P: 1}))
	}
	var nodeAt []int
	for i, n := range g.nodes {
		nodeAt = append(nodeAt, m.add(DEl{K: "card", C: "si-dg-cls si-dg-ent", R: 6, Lines: attrsOf[i]}, DState{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, O: 1, T: n.name}))
	}
	show := func(st []DState, upto int) {
		for i := range g.nodes {
			if i >= upto {
				st[nodeAt[i]].O = 0
			}
		}
		for j, r := range rels {
			if r.a >= upto || r.b >= upto {
				for _, e := range relAt[j] {
					st[e].O, st[e].P = 0, 0
				}
			}
		}
	}
	base := dsCopy(m.st0)
	show(m.st0, 1)
	m.d.States = append(m.d.States, m.st0)
	for k := 2; k <= len(g.nodes); k++ {
		st := dsCopy(base)
		show(st, k)
		m.d.States = append(m.d.States, st)
		m.d.Steps = append(m.d.Steps, g.nodes[k-1].name)
	}
	m.d.In = dsCopy(m.st0)
	m.d.In[nodeAt[0]].O = 0
	return m.d, probs
}
