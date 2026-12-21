package deck

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Use case diagrams (RULES §43): `actor Name`, `system Name: case, case`
// (a box of use cases), `Actor → case, case` (who takes part), `A includes
// B` and `A extends B` (dashed, «include» / «extend»). Actors stand on the
// left and right, use cases are ellipses inside their system. One actor and
// its use cases per step.

var (
	ucActorRE  = regexp.MustCompile(`(?i)^actor\s+(.+)$`)
	ucSystemRE = regexp.MustCompile(`(?i)^system\s+(.+?)\s*:\s*(.+)$`)
	ucRelRE    = regexp.MustCompile(`(?i)^(.+?)\s+(includes|extends)\s+(.+)$`)
	ucLinkRE   = regexp.MustCompile(`^(.+?)\s*(?:-->|->|→|--|—)\s*(.+)$`)
)

// stick is an actor's figure in a 30 × 50 box.
const stick = "M15 1a7 7 0 1 1 0 14a7 7 0 1 1 0-14ZM15 15V34M3 22H27M15 34L5 49M15 34L25 49"

func ellipse(w, h float64) string {
	return fmt.Sprintf("M0 %gA%g %g 0 1 1 %g %gA%g %g 0 1 1 0 %gZ", h/2, w/2, h/2, w, h/2, w/2, h/2, h/2)
}

func parseUseCase(attrs map[string]string, body string) (*Diagram, []string) {
	var probs []string
	var actors, cases []string
	actorOf, caseOf := map[string]int{}, map[string]int{}
	actor := func(n string) int {
		n = strings.TrimSpace(n)
		if i, ok := actorOf[strings.ToLower(n)]; ok {
			return i
		}
		actors = append(actors, n)
		actorOf[strings.ToLower(n)] = len(actors) - 1
		return len(actors) - 1
	}
	sysOf := map[int]int{} // case → system
	ucase := func(n string) int {
		n = strings.TrimSpace(n)
		if i, ok := caseOf[strings.ToLower(n)]; ok {
			return i
		}
		cases = append(cases, n)
		caseOf[strings.ToLower(n)] = len(cases) - 1
		sysOf[len(cases)-1] = -1
		return len(cases) - 1
	}
	var systems []string
	type link struct{ a, c int }
	var links []link
	type rel struct {
		a, b int
		kind string
	}
	var rels []rel
	for _, l := range diagramLines(body) {
		switch {
		case ucActorRE.MatchString(l):
			actor(ucActorRE.FindStringSubmatch(l)[1])
		case ucSystemRE.MatchString(l):
			mm := ucSystemRE.FindStringSubmatch(l)
			systems = append(systems, strings.TrimSpace(mm[1]))
			for _, c := range strings.Split(mm[2], ",") {
				if c = strings.TrimSpace(c); c != "" {
					sysOf[ucase(c)] = len(systems) - 1
				}
			}
		case ucRelRE.MatchString(l):
			mm := ucRelRE.FindStringSubmatch(l)
			rels = append(rels, rel{ucase(mm[1]), ucase(mm[3]), strings.ToLower(mm[2])})
		case ucLinkRE.MatchString(l):
			mm := ucLinkRE.FindStringSubmatch(l)
			a := actor(mm[1])
			for _, c := range strings.Split(mm[2], ",") {
				if c = strings.TrimSpace(c); c != "" {
					links = append(links, link{a, ucase(c)})
				}
			}
		default:
			probs = append(probs, fmt.Sprintf("usecase %q: write actor Name, system Name: case, case, Actor → case, case, or A includes B / A extends B", l))
		}
	}
	if len(cases) == 0 {
		return emptyDiagram("usecase"), append(probs, "usecase: no use cases (system Shop: Pay, Track)")
	}
	if len(systems) > 0 {
		for i, c := range cases {
			if sysOf[i] < 0 {
				probs = append(probs, fmt.Sprintf("usecase: %q is outside every system (add it to a system line)", c))
			}
		}
	}
	mod := &DiagramModel{}
	for _, a := range actors {
		mod.Nodes = append(mod.Nodes, ModelNode{Name: a, Shape: "actor", Lane: -1})
	}
	for _, c := range cases {
		mod.Nodes = append(mod.Nodes, ModelNode{Name: c, Shape: "case", Lane: -1})
	}
	for si, s := range systems {
		mg := ModelGroup{Name: s}
		for ci, c := range cases {
			if sysOf[ci] == si {
				mg.Nodes = append(mg.Nodes, c)
			}
		}
		mod.Groups = append(mod.Groups, mg)
	}
	for _, l := range links {
		mod.Edges = append(mod.Edges, ModelEdge{From: actors[l.a], To: cases[l.c], Kind: "link"})
	}
	for _, r := range rels {
		mod.Edges = append(mod.Edges, ModelEdge{From: cases[r.a], To: cases[r.b], Kind: r.kind})
	}
	m := graphMetric("usecase", attrs)
	m.d.Model = mod
	top := 20.0
	if m.d.Title != "" {
		top += 22
	}
	// the systems stacked in the middle, their cases in one or two columns
	const cw, ch, gap, pad = 180.0, 46.0, 18.0, 22.0
	left := 0
	if len(actors) > 0 {
		left = (len(actors) + 1) / 2
	}
	sideW := 0.0
	if len(actors) > 0 {
		sideW = 130
	}
	cols := 1
	if len(cases) > 6 || len(actors) > 1 {
		cols = 2
	}
	// a case's side: its first actor's (left actors are the first half);
	// one nobody uses goes beside its include or extend partner
	side := make([]int, len(cases))
	for i := range side {
		side[i] = -1
	}
	for _, l := range links {
		if side[l.c] < 0 {
			side[l.c] = map[bool]int{true: 0, false: 1}[l.a < left]
		}
	}
	for _, r := range rels {
		if side[r.b] < 0 && side[r.a] >= 0 {
			side[r.b] = side[r.a]
		}
		if side[r.a] < 0 && side[r.b] >= 0 {
			side[r.a] = side[r.b]
		}
	}
	sysW := float64(cols)*cw + float64(cols-1)*28 + 2*pad
	x0 := 12 + sideW
	groups := make([][]int, len(systems)+1) // the last: cases in no system
	for i := range cases {
		s := sysOf[i]
		if s < 0 {
			s = len(systems)
		}
		groups[s] = append(groups[s], i)
	}
	type box struct{ x, y, w, h float64 }
	at := make([]box, len(cases))
	y := top + 8
	var sysAt []int
	for s, g := range groups {
		if len(g) == 0 {
			continue
		}
		head := 0.0
		if s < len(systems) {
			head = 30
		}
		rows := (len(g) + cols - 1) / cols
		h := head + float64(rows)*(ch+gap) - gap + 2*pad
		var col [2][]int
		for k, i := range g {
			c := k % cols
			if cols == 2 && side[i] >= 0 && len(actors) > 1 {
				c = side[i]
			}
			col[c] = append(col[c], i)
		}
		rows = max(len(col[0]), len(col[1]))
		h = head + float64(rows)*(ch+gap) - gap + 2*pad
		for c := range col {
			off := float64(rows-len(col[c])) * (ch + gap) / 2 // a shorter column centred
			for r, i := range col[c] {
				at[i] = box{x0 + pad + float64(c)*(cw+28), y + head + pad + off + float64(r)*(ch+gap), cw, ch}
			}
		}
		if s < len(systems) {
			sysAt = append(sysAt, m.add(DEl{K: "box", C: "si-dg-sys", R: 6}, DState{X: x0, Y: y, W: sysW, H: h, O: 1, T: systems[s]}))
		}
		y += h + 24
	}
	bottom := y - 24
	m.d.W = math.Max(x0+sysW+sideW+12, dgWidth(attrs, 0))
	m.d.H = bottom + 16
	// actors: the first half on the left, the rest on the right
	type pt struct{ x, y float64 }
	actAt := make([]pt, len(actors))
	place := func(from, to int, x float64) {
		n := to - from
		for k := from; k < to; k++ {
			actAt[k] = pt{x, top + (bottom-top)*(float64(k-from)+.5)/float64(n)}
		}
	}
	place(0, left, 12+sideW/2)
	place(left, len(actors), x0+sysW+sideW/2)
	// steps: an actor and its cases; a case nobody uses comes with the first
	stepA := func(a int) int { return a + 1 }
	stepC := make([]int, len(cases))
	for i := range stepC {
		stepC[i] = math.MaxInt
	}
	for _, l := range links {
		stepC[l.c] = min(stepC[l.c], stepA(l.a))
	}
	for changed := true; changed; { // included and extending cases come with their partner
		changed = false
		for _, r := range rels {
			for _, p := range [][2]int{{r.a, r.b}, {r.b, r.a}} {
				if stepC[p[0]] < stepC[p[1]] && stepC[p[1]] == math.MaxInt {
					stepC[p[1]], changed = stepC[p[0]], true
				}
			}
		}
	}
	last := max(1, len(actors))
	for i := range stepC {
		if stepC[i] == math.MaxInt {
			stepC[i] = 1
		}
	}
	centre := func(b box) (float64, float64) { return b.x + b.w/2, b.y + b.h/2 }
	onEllipse := func(b box, tx, ty float64) (float64, float64) {
		cx, cy := centre(b)
		dx, dy := tx-cx, ty-cy
		t := 1 / math.Sqrt(dx*dx/(b.w*b.w/4)+dy*dy/(b.h*b.h/4))
		return cx + dx*t, cy + dy*t
	}
	linkAt := make([]int, len(links))
	for k, l := range links {
		p := actAt[l.a]
		bx, _ := centre(at[l.c])
		sx := p.x + math.Copysign(18, bx-p.x)
		ex, ey := onEllipse(at[l.c], sx, p.y)
		linkAt[k] = m.add(DEl{K: "line", C: "si-dg-uclink", D: fmt.Sprintf("M%.1f %.1f L%.1f %.1f", sx, p.y, ex, ey)}, DState{O: 1, P: 1})
	}
	relAt := make([][]int, len(rels))
	for k, r := range rels {
		a, b := at[r.a], at[r.b]
		ax, ay := centre(a)
		bx, by := centre(b)
		var d string
		var lx, ly, hx, hy, ang float64
		if math.Abs(ax-bx) < 1 { // the same column: a curve on the right
			x1, x2 := a.x+a.w, b.x+b.w
			bend := x1 + 50
			d = fmt.Sprintf("M%.1f %.1f C%.1f %.1f %.1f %.1f %.1f %.1f", x1, ay, bend, ay, bend, by, x2, by)
			hx, hy, ang = x2, by, math.Pi
			lx, ly = bend+4, (ay+by)/2
		} else {
			sx, sy := onEllipse(a, bx, by)
			hx, hy = onEllipse(b, ax, ay)
			d = fmt.Sprintf("M%.1f %.1f L%.1f %.1f", sx, sy, hx, hy)
			ang = math.Atan2(hy-sy, hx-sx)
			lx, ly = (sx+hx)/2, (sy+hy)/2-8
		}
		label := "«include»"
		if r.kind == "extends" {
			label = "«extend»"
		}
		relAt[k] = append(relAt[k],
			m.add(DEl{K: "line", C: "si-dg-ucrel", D: d, TX: lx, TY: ly}, DState{O: 1, P: 1, T: label}),
			m.add(DEl{K: "line", C: "si-dg-relhead is-uses", D: strings.TrimSpace(arrowAt(hx, hy, ang))}, DState{O: 1, P: 1}))
	}
	caseAt := make([]int, len(cases))
	for i, c := range cases {
		b := at[i]
		caseAt[i] = m.add(DEl{K: "fig", C: "si-dg-node si-dg-mid si-dg-fig is-case", D: ellipse(b.w, b.h)}, DState{X: b.x, Y: b.y, W: b.w, H: b.h, O: 1, T: c})
	}
	actAtEl := make([][2]int, len(actors))
	for i, a := range actors {
		p := actAt[i]
		actAtEl[i] = [2]int{
			m.add(DEl{K: "shape", C: "si-dg-picon is-actor", D: stick}, DState{X: p.x - 15, Y: p.y - 34, O: 1}),
			m.add(DEl{K: "text", C: "si-dg-ucactor"}, DState{X: p.x, Y: p.y + 32, O: 1, T: a}),
		}
	}
	show := func(st []DState, k int) {
		for i := range actors {
			if stepA(i) > k {
				st[actAtEl[i][0]].O, st[actAtEl[i][1]].O = 0, 0
			}
		}
		for i := range cases {
			if stepC[i] > k {
				st[caseAt[i]].O = 0
			}
		}
		for j, l := range links {
			if stepA(l.a) > k || stepC[l.c] > k {
				st[linkAt[j]].O, st[linkAt[j]].P = 0, 0
			}
		}
		for j, r := range rels {
			if stepC[r.a] > k || stepC[r.b] > k {
				for _, e := range relAt[j] {
					st[e].O, st[e].P = 0, 0
				}
			}
		}
	}
	base := dsCopy(m.st0)
	show(m.st0, 1)
	m.d.States = append(m.d.States, m.st0)
	for k := 2; k <= last; k++ {
		st := dsCopy(base)
		show(st, k)
		m.d.States = append(m.d.States, st)
		m.d.Steps = append(m.d.Steps, actors[k-1])
	}
	m.d.In = dsCopy(m.st0)
	for _, i := range caseAt {
		m.d.In[i].O = 0
	}
	for _, i := range sysAt {
		m.d.In[i].O = 0
	}
	return m.d, probs
}
