package deck

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Class diagrams (RULES §38, §43): `Name: field, method()` declares a class
// and its members (`+` public, `-` private, `#` protected, `~` package,
// `static` underlined, `abstract` in italics; fields above, methods below a
// rule); `interface`, `abstract`, `enum` or `«stereotype»` before a name
// sets its kind. Relations in words: `A has B` (an association, `has many`,
// `has one` or a written multiplicity such as `has 0..1`), `A owns 1..* B`
// (composition, a filled diamond), `A holds B` (aggregation, a hollow
// diamond), `A is a B` (inheritance), `A implements B` (dashed, a hollow
// triangle), `A uses B` (a dashed arrow); or in symbols: `<|--`, `<|..`,
// `*--`, `o--`, `-->`, `..>`, `--`. `package Name: A, B` draws a folder
// around those classes. One class per step; `· step 2` puts a class in a
// given step.

var (
	clsRelRE  = regexp.MustCompile(`(?i)^(.+?)\s+(has many|has one|has|owns|holds|is an?|implements|uses|→|->)\s+(?:(many|one|\*|\d+(?:\.\.(?:\d+|\*))?)\s+)?(.+)$`)
	clsSymRE  = regexp.MustCompile(`^(\S+)\s+(<\|--|<\|\.\.|\*--|o--|-->|\.\.>|--)\s+(\S+)$`)
	clsDeclRE = regexp.MustCompile(`^(?:(interface|abstract|enum|«[^»]+»|<<[^>]+>>)\s+)?([A-Za-z_]\w*(?:<[^>]*>)?)\s*(?::\s*(.*))?$`)
	clsPkgRE  = regexp.MustCompile(`(?i)^package\s+(.+?)\s*:\s*(.+)$`)
	clsStepRE = regexp.MustCompile(`\s*·\s*step\s+(\d+)\s*$`)
)

type clsRel struct {
	a, b       int
	kind, mult string // kind: has, owns, holds, is, implements, uses, link
}

// splitMembers splits "a, f(x: A, y: B): C" at the commas outside brackets.
func splitMembers(s string) []string {
	var out []string
	depth, from := 0, 0
	for i, r := range s {
		switch r {
		case '(', '<', '[':
			depth++
		case ')', '>', ']':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[from:i])
				from = i + 1
			}
		}
	}
	out = append(out, s[from:])
	var keep []string
	for _, m := range out {
		if m = strings.TrimSpace(m); m != "" {
			keep = append(keep, m)
		}
	}
	return keep
}

func parseClass(attrs map[string]string, body string) (*Diagram, []string) {
	var probs []string
	g := &graph{}
	members := map[int][]string{}
	kinds := map[int]string{}
	steps := map[int]int{}
	var rels []clsRel
	type pkg struct {
		name  string
		nodes []int
	}
	var pkgs []pkg
	decl := func(l string) bool {
		step := 0
		if mm := clsStepRE.FindStringSubmatch(l); mm != nil {
			step, _ = strconv.Atoi(mm[1])
			l = strings.TrimSpace(l[:len(l)-len(mm[0])])
		}
		mm := clsDeclRE.FindStringSubmatch(l)
		if mm == nil {
			return false
		}
		i := g.node(strings.TrimSpace(mm[2]))
		if mm[1] != "" {
			kinds[i] = strings.Trim(mm[1], "«»<>")
		}
		members[i] = append(members[i], splitMembers(mm[3])...)
		if step > 0 {
			steps[i] = step
		}
		return true
	}
	for _, l := range diagramLines(body) {
		switch {
		case clsPkgRE.MatchString(l):
			mm := clsPkgRE.FindStringSubmatch(l)
			p := pkg{name: mm[1]}
			for _, n := range strings.Split(mm[2], ",") {
				if n = strings.TrimSpace(n); n != "" {
					p.nodes = append(p.nodes, g.node(n))
				}
			}
			pkgs = append(pkgs, p)
		case strings.Contains(l, ":"):
			if !decl(l) {
				probs = append(probs, fmt.Sprintf("class %q: write Name: +field: Type, method(): Type", l))
			}
		case clsSymRE.MatchString(l):
			mm := clsSymRE.FindStringSubmatch(l)
			a, b := g.node(mm[1]), g.node(mm[3])
			r := map[string]clsRel{
				"<|--": {a: b, b: a, kind: "is"}, "<|..": {a: b, b: a, kind: "implements"},
				"*--": {a: a, b: b, kind: "owns"}, "o--": {a: a, b: b, kind: "holds"},
				"-->": {a: a, b: b, kind: "has"}, "..>": {a: a, b: b, kind: "uses"}, "--": {a: a, b: b, kind: "link"},
			}[mm[2]]
			rels = append(rels, r)
		case clsRelRE.MatchString(l):
			mm := clsRelRE.FindStringSubmatch(l)
			kind, mult := strings.ToLower(mm[2]), strings.ToLower(mm[3])
			switch kind {
			case "has many":
				kind, mult = "has", "*"
			case "has one":
				kind, mult = "has", "1"
			case "is a", "is an":
				kind = "is"
			case "→", "->":
				kind = "has"
			}
			if w, ok := map[string]string{"many": "*", "one": "1"}[mult]; ok {
				mult = w
			}
			rels = append(rels, clsRel{a: g.node(mm[1]), b: g.node(mm[4]), kind: kind, mult: mult})
		default:
			if !decl(l) {
				probs = append(probs, fmt.Sprintf("class %q: write Name: field, method(), or A has many B, A owns B, A holds B, A is a B, A implements B, A uses B", l))
			}
		}
	}
	if len(g.nodes) == 0 {
		return emptyDiagram("class"), append(probs, "class: no classes (Order: id, total())")
	}
	mod := &DiagramModel{}
	for i, n := range g.nodes {
		mod.Nodes = append(mod.Nodes, ModelNode{Name: n.name, Kind: kinds[i], Members: members[i], Lane: -1})
		if steps[i] > 0 {
			mod.Steps = append(mod.Steps, fmt.Sprintf("%s · step %d", n.name, steps[i]))
		}
	}
	for _, r := range rels {
		mod.Edges = append(mod.Edges, ModelEdge{From: g.nodes[r.a].name, To: g.nodes[r.b].name, Kind: r.kind, Mult: r.mult})
	}
	for _, p := range pkgs {
		mg := ModelGroup{Name: strings.TrimSpace(p.name)}
		for _, i := range p.nodes {
			mg.Nodes = append(mg.Nodes, g.nodes[i].name)
		}
		mod.Groups = append(mod.Groups, mg)
	}
	m := graphMetric("class", attrs)
	m.d.Model = mod
	top := 20.0
	if m.d.Title != "" {
		top += 22
	}
	// each card's lines: fields, a rule, methods (an enum: its values)
	lines := make([][]string, len(g.nodes))
	nw := 170.0
	for i, n := range g.nodes {
		var fields, methods []string
		for _, mb := range members[i] {
			if strings.Contains(mb, "(") && kinds[i] != "enum" {
				methods = append(methods, mb)
			} else {
				fields = append(fields, mb)
			}
		}
		lines[i] = fields
		if len(fields) > 0 && len(methods) > 0 {
			lines[i] = append(lines[i], "")
		}
		lines[i] = append(lines[i], methods...)
		for _, l := range lines[i] {
			nw = math.Max(nw, 6.6*float64(len([]rune(l)))+24)
		}
		nw = math.Max(nw, 8.4*float64(len([]rune(n.name)))+30)
	}
	nw = math.Min(nw, 360)
	cardH := func(i int) float64 {
		head, n, rules := 30.0, 0, 0
		if kinds[i] != "" && kinds[i] != "abstract" {
			head = 44
		}
		for _, l := range lines[i] {
			if l == "" {
				rules++
			} else {
				n++
			}
		}
		return head + 4 + 18*float64(max(1, n)) + 8*float64(rules) + 10
	}
	rowH := 0.0
	for i := range g.nodes {
		rowH = math.Max(rowH, cardH(i))
	}
	// layers by the relations, left to right (a parent before the classes
	// that extend or implement it)
	for _, r := range rels {
		g.edges = append(g.edges, gEdge{a: r.a, b: r.b})
		if r.kind == "is" || r.kind == "implements" {
			g.edges[len(g.edges)-1] = gEdge{a: r.b, b: r.a}
		}
	}
	gTop := top
	if len(pkgs) > 0 {
		gTop += 22
	}
	m.d.W, m.d.H = g.layout(nw, rowH, 110, 36, gTop)
	if len(pkgs) > 0 { // a package's classes first in each layer, layers from the top, so its folder holds only them
		inPkg := map[int]bool{}
		for _, p := range pkgs {
			for _, i := range p.nodes {
				inPkg[i] = true
			}
		}
		next := map[int]int{}
		for _, first := range []bool{true, false} {
			for i, n := range g.nodes {
				if inPkg[i] == first {
					n.idx = next[n.layer]
					next[n.layer]++
					n.y = gTop + rowH/2 + float64(n.idx)*(rowH+36)
				}
			}
		}
	}
	m.d.H -= 50
	m.d.W = math.Max(m.d.W, dgWidth(attrs, 0))
	for i, n := range g.nodes {
		h := cardH(i)
		n.y += (h - n.h) / 2
		n.h = h
	}
	// the steps: in order, or as written with · step N
	stepOf := make([]int, len(g.nodes))
	auto, last := 1, 1
	for i := range g.nodes {
		if s, ok := steps[i]; ok {
			stepOf[i] = s
		} else {
			stepOf[i] = auto
			auto++
		}
		last = max(last, stepOf[i])
	}
	// packages first (behind), then the relations, then the cards
	var pkgAt []int
	for _, p := range pkgs {
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, i := range p.nodes {
			n := g.nodes[i]
			x0, y0 = math.Min(x0, n.x-n.w/2), math.Min(y0, n.y-n.h/2)
			x1, y1 = math.Max(x1, n.x+n.w/2), math.Max(y1, n.y+n.h/2)
		}
		pkgAt = append(pkgAt, m.add(DEl{K: "box", C: "si-dg-pkg", R: 4}, DState{X: x0 - 14, Y: y0 - 30, W: x1 - x0 + 28, H: y1 - y0 + 44, O: 1, T: p.name}))
	}
	relAt := make([][]int, len(rels))
	seen := map[[2]int]int{}
	lane, side := 0.0, 0.0 // the lowest and rightmost detours so far; the drawing grows to hold them
	for j, r := range rels {
		a, b := *g.nodes[r.a], *g.nodes[r.b]
		pair := [2]int{min(r.a, r.b), max(r.a, r.b)}
		if k := seen[pair]; k > 0 { // the same two classes again: beside the first
			off := 14 * float64(k)
			ang := math.Atan2(b.y-a.y, b.x-a.x) + math.Pi/2
			dx, dy := off*math.Cos(ang), off*math.Sin(ang)
			a.x, a.y, b.x, b.y = a.x+dx, a.y+dy, b.x+dx, b.y+dy
		}
		seen[pair]++
		p1, p2 := clipToBox(&a, b.x, b.y), clipToBox(&b, a.x, a.y)
		pts := [][2]float64{p1, p2}
		if g.crosses(p1, p2, r.a, r.b) { // a card in the way: around it, through the gaps (DG-5)
			pts = g.around(&a, &b, &lane, len(seen))
			for _, q := range pts {
				side = math.Max(side, q[0])
			}
		}
		x1, y1, x2, y2 := pts[0][0], pts[0][1], pts[len(pts)-1][0], pts[len(pts)-1][1]
		angS := math.Atan2(pts[1][1]-y1, pts[1][0]-x1)
		ang := math.Atan2(y2-pts[len(pts)-2][1], x2-pts[len(pts)-2][0])
		c, cs := math.Cos(ang), math.Sin(ang)
		sc, ss := math.Cos(angS), math.Sin(angS)
		ck := r.kind
		if ck == "is" {
			ck = "inherit" // the class it always had
		}
		line, head, label := "si-dg-rel is-"+ck, "", r.mult
		lx, ly := x2-26*c+10*cs, y2-26*cs-10*c // a multiplicity near its end
		switch r.kind {
		case "is", "implements": // a hollow triangle at the parent
			s1, c1 := math.Sincos(ang + 2.7)
			s2, c2 := math.Sincos(ang - 2.7)
			head = fmt.Sprintf("M%.1f %.1f L%.1f %.1f L%.1f %.1f Z", x2+13*c1, y2+13*s1, x2, y2, x2+13*c2, y2+13*s2)
			x2, y2 = x2+11*math.Cos(ang+math.Pi), y2+11*math.Sin(ang+math.Pi)
		case "owns", "holds": // a diamond at the whole
			head = fmt.Sprintf("M%.1f %.1f L%.1f %.1f L%.1f %.1f L%.1f %.1f Z", x1, y1, x1+8*sc-5*ss, y1+8*ss+5*sc, x1+16*sc, y1+16*ss, x1+8*sc+5*ss, y1+8*ss-5*sc)
			x1, y1 = x1+16*sc, y1+16*ss
		case "has", "uses":
			head = strings.TrimSpace(arrowAt(x2, y2, ang))
			if r.kind == "uses" {
				mid := len(pts) / 2
				label, lx, ly = "«use»", (pts[mid-1][0]+pts[mid][0])/2, (pts[mid-1][1]+pts[mid][1])/2-8
				if pts[mid-1][0] == pts[mid][0] { // a detour's upright middle: beside it, not on it
					lx += 26
				}
			}
		}
		pts[0], pts[len(pts)-1] = [2]float64{x1, y1}, [2]float64{x2, y2}
		d := fmt.Sprintf("M%.1f %.1f", x1, y1)
		for _, q := range pts[1:] {
			d += fmt.Sprintf(" L%.1f %.1f", q[0], q[1])
		}
		relAt[j] = append(relAt[j], m.add(DEl{K: "line", C: line, D: d, TX: lx, TY: ly}, DState{O: 1, P: 1, T: label}))
		if head != "" {
			relAt[j] = append(relAt[j], m.add(DEl{K: "line", C: "si-dg-relhead is-" + ck, D: head}, DState{O: 1, P: 1}))
		}
	}
	if lane > 0 {
		m.d.H = math.Max(m.d.H, lane+16)
	}
	if side > 0 { // a detour beside the last column, and its «use» beside it
		m.d.W = math.Max(m.d.W, side+70)
	}
	var nodeAt []int
	for i, n := range g.nodes {
		c, st := "si-dg-cls", ""
		switch k := kinds[i]; k {
		case "":
		case "abstract":
			c += " is-abstract"
		case "enum":
			st = "enumeration"
		default:
			st = k
		}
		nodeAt = append(nodeAt, m.add(DEl{K: "card", C: c, R: 6, Lines: lines[i], Stereo: st}, DState{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, O: 1, T: n.name}))
	}
	// a class in its step, a relation once both of its ends are shown, a
	// package with its first class
	show := func(st []DState, k int) {
		for i := range g.nodes {
			if stepOf[i] > k {
				st[nodeAt[i]].O = 0
			}
		}
		for j, r := range rels {
			if stepOf[r.a] > k || stepOf[r.b] > k {
				for _, e := range relAt[j] {
					st[e].O, st[e].P = 0, 0
				}
			}
		}
		for j, p := range pkgs {
			first := last + 1
			for _, i := range p.nodes {
				first = min(first, stepOf[i])
			}
			if first > k {
				st[pkgAt[j]].O = 0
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
		var names []string
		for i, n := range g.nodes {
			if stepOf[i] == k {
				names = append(names, n.name)
			}
		}
		m.d.Steps = append(m.d.Steps, strings.Join(names, ", "))
	}
	m.d.In = dsCopy(m.st0)
	for i := range g.nodes {
		m.d.In[nodeAt[i]].O = 0
	}
	return m.d, probs
}

// crosses reports whether the segment p→q passes through a card other than
// a's and b's (checked every 4 units, with a little room around the card).
func (g *graph) crosses(p, q [2]float64, a, b int) bool {
	n := int(math.Hypot(q[0]-p[0], q[1]-p[1])/4) + 1
	for i, c := range g.nodes {
		if i == a || i == b {
			continue
		}
		for k := 0; k <= n; k++ {
			t := float64(k) / float64(n)
			x, y := p[0]+(q[0]-p[0])*t, p[1]+(q[1]-p[1])*t
			if math.Abs(x-c.x) < c.w/2+3 && math.Abs(y-c.y) < c.h/2+3 {
				return true
			}
		}
	}
	return false
}

// around is a relation's path that keeps off the other cards: through the
// gap beside a column (the same column), or down the gaps beside both
// columns to a lane under every card (different columns). k spreads the
// detours apart; *lane records the lowest one.
func (g *graph) around(a, b *gNode, lane *float64, k int) [][2]float64 {
	off := 16 + 6*float64(k%4)
	if a.layer == b.layer || math.Abs(a.x-b.x) < 1 {
		x := math.Max(a.x+a.w/2, b.x+b.w/2) + off
		return [][2]float64{{a.x + a.w/2, a.y}, {x, a.y}, {x, b.y}, {b.x + b.w/2, b.y}}
	}
	bottom := 0.0
	for _, n := range g.nodes {
		bottom = math.Max(bottom, n.y+n.h/2)
	}
	y := bottom + 14 + 8*float64(k%4)
	*lane = math.Max(*lane, y)
	sa, sb := 1.0, -1.0 // leave a on the side facing b, come into b on the side facing a
	if b.x < a.x {
		sa, sb = -1, 1
	}
	xa, xb := a.x+sa*(a.w/2+off), b.x+sb*(b.w/2+off)
	return [][2]float64{{a.x + sa*a.w/2, a.y}, {xa, a.y}, {xa, y}, {xb, y}, {xb, b.y}, {b.x + sb*b.w/2, b.y}}
}
