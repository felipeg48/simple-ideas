package deck

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// State machines (RULES §38, §43): `A → B on event` transitions, `[*] → A`
// the start (a filled dot), `A → [*]` the end (a bullseye), `A?` a choice
// (a diamond) left by `A? → B: guard`, `state Name: A → B → C` a composite
// state (a box around its states; a transition to it enters its first, one
// from it leaves from any of them), `fork A → B, C` and `join B, C → D` the
// bars, `A: entry / text` (or `exit /`, `do /`) actions under a name.
// `event name` lines are the steps: the current state follows the
// transition taken on that event (or that guard), which lights up.

var (
	stEdgeRE   = regexp.MustCompile(`^(.+?)\s*(?:-->|->|→)\s*(.+?)(?:\s+on\s+(.+?))?(?:\s*:\s*(.+))?$`)
	stActRE    = regexp.MustCompile(`(?i)^(.+?)\s*:\s*((?:entry|exit|do)\s*/\s*.+)$`)
	stCompRE   = regexp.MustCompile(`(?i)^state\s+(.+?)\s*:\s*(.+)$`)
	stStart    = "[*]"
	stFinalKey = "\x00final"
)

func parseState(attrs map[string]string, body string) (*Diagram, []string) {
	var probs []string
	lines := diagramLines(body)
	// composites first: a transition can name one before it is written
	type comp struct {
		name  string
		inner []string
	}
	var comps []comp
	compOf := map[string]int{} // lower-case name → composite
	for _, l := range lines {
		if mm := stCompRE.FindStringSubmatch(l); mm != nil {
			c := comp{name: strings.TrimSpace(mm[1])}
			for _, n := range arrowRE.Split(mm[2], -1) {
				if n = strings.TrimSpace(n); n != "" {
					c.inner = append(c.inner, n)
				}
			}
			compOf[strings.ToLower(c.name)] = len(comps)
			comps = append(comps, c)
		}
	}
	g := &graph{}
	type tr struct {
		ev, guard string
		comp      int // a transition from a composite: from any state in it
	}
	var trs []tr
	actions := map[int][]string{}
	var events []string
	started, startAt := false, -1
	final := -1
	bars := 0
	// a name to its node: a composite enters at its first state, leaves
	// from its last
	node := func(raw string, leaving bool) (int, int) {
		name := strings.TrimSpace(raw)
		if name == stStart {
			if final < 0 {
				final = g.node(stFinalKey)
				g.nodes[final].shape = "end"
			}
			return final, -1
		}
		if c, ok := compOf[strings.ToLower(name)]; ok {
			in := comps[c].inner
			if leaving {
				return g.node(in[len(in)-1]), c
			}
			return g.node(in[0]), -1
		}
		return g.node(name), -1
	}
	edge := func(a, b int, t tr) {
		g.edges = append(g.edges, gEdge{a: a, b: b, label: strings.TrimSpace(strings.Join([]string{t.ev, map[bool]string{true: "[" + t.guard + "]", false: ""}[t.guard != ""]}, " "))})
		trs = append(trs, t)
	}
	mod := &DiagramModel{}
	medge := func(e ModelEdge) {
		for _, n := range []*string{&e.From, &e.To} {
			if *n = strings.TrimSpace(*n); strings.EqualFold(*n, "start") && n == &e.From {
				*n = stStart
			}
		}
		mod.Edges = append(mod.Edges, e)
	}
	bar := func() int {
		bars++
		i := g.node(fmt.Sprintf("\x00bar%d", bars))
		g.nodes[i].shape = "bar"
		return i
	}
	for _, l := range lines {
		switch {
		case eventRE.MatchString(l):
			events = append(events, strings.TrimSpace(eventRE.FindStringSubmatch(l)[1]))
			mod.Steps = append(mod.Steps, "event "+events[len(events)-1])
		case stCompRE.MatchString(l):
			c := comps[compOf[strings.ToLower(strings.TrimSpace(stCompRE.FindStringSubmatch(l)[1]))]]
			prev := -1
			for _, n := range c.inner {
				i := g.node(n)
				if prev >= 0 {
					edge(prev, i, tr{comp: -1})
				}
				prev = i
			}
		case fcForkRE.MatchString(l):
			mm := fcForkRE.FindStringSubmatch(l)
			from, _ := node(mm[1], true)
			b := bar()
			edge(from, b, tr{comp: -1})
			bn := g.nodes[b].name
			medge(ModelEdge{From: mm[1], To: bn})
			for _, n := range strings.Split(mm[2], ",") {
				to, _ := node(n, false)
				edge(b, to, tr{comp: -1})
				medge(ModelEdge{From: bn, To: n})
			}
		case fcJoinRE.MatchString(l):
			mm := fcJoinRE.FindStringSubmatch(l)
			b := bar()
			bn := g.nodes[b].name
			for _, n := range strings.Split(mm[1], ",") {
				from, _ := node(n, true)
				edge(from, b, tr{comp: -1})
				medge(ModelEdge{From: n, To: bn})
			}
			to, _ := node(mm[2], false)
			edge(b, to, tr{comp: -1})
			medge(ModelEdge{From: bn, To: mm[2]})
		case stActRE.MatchString(l) && !strings.ContainsAny(l, "→>"):
			mm := stActRE.FindStringSubmatch(l)
			i, _ := node(mm[1], false)
			actions[i] = append(actions[i], strings.Join(strings.Fields(mm[2]), " "))
		case stEdgeRE.MatchString(l):
			mm := stEdgeRE.FindStringSubmatch(l)
			from := strings.TrimSpace(mm[1])
			medge(ModelEdge{From: from, To: mm[2], Label: strings.TrimSpace(mm[3]), Guard: strings.TrimSpace(mm[4])})
			if from == stStart || strings.EqualFold(from, "start") {
				to, _ := node(mm[2], false)
				if !started {
					started, startAt = true, to
				}
				s := g.node("\x00start")
				g.nodes[s].shape = "start"
				edge(s, to, tr{comp: -1})
				continue
			}
			a, c := node(from, true)
			b, _ := node(mm[2], false)
			edge(a, b, tr{ev: strings.TrimSpace(mm[3]), guard: strings.TrimSpace(mm[4]), comp: c})
		default:
			probs = append(probs, fmt.Sprintf("state %q: write A → B on event, [*] → A, A? → B: guard, state Name: A → B, A: entry / text, or event name for a step", l))
		}
	}
	for i, n := range g.nodes {
		if !strings.HasPrefix(n.name, "\x00") {
			mod.Nodes = append(mod.Nodes, ModelNode{Name: n.name, Members: actions[i], Lane: -1})
		}
	}
	for _, c := range comps {
		mod.Groups = append(mod.Groups, ModelGroup{Name: c.name, Nodes: c.inner})
	}
	if len(g.nodes) == 0 {
		return emptyDiagram("state"), append(probs, "state: no transitions (Placed → Paid on authorised)")
	}
	if s, ok := g.by[strings.ToLower("\x00start")]; ok && s != 0 { // the start dot first: layers from it
		g.nodes[0], g.nodes[s] = g.nodes[s], g.nodes[0]
		for k, n := range g.nodes {
			g.by[strings.ToLower(n.name)] = k
		}
		swap := func(i int) int {
			switch i {
			case 0:
				return s
			case s:
				return 0
			}
			return i
		}
		for k := range g.edges {
			g.edges[k].a, g.edges[k].b = swap(g.edges[k].a), swap(g.edges[k].b)
		}
		na := map[int][]string{}
		for k, v := range actions {
			na[swap(k)] = v
		}
		actions = na
		startAt, final = swap(startAt), swap(final)
	}
	for _, n := range g.nodes {
		if n.shape == "box" && strings.HasSuffix(n.name, "?") {
			n.shape = "dia"
		}
	}
	cur := startAt
	if !started { // no [*]: the first state written is where it starts, a pill
		cur = 0
		g.nodes[0].shape = "pill"
	}
	if final > 0 {
		g.end = final
	}
	m := graphMetric("state", attrs)
	top := 20.0
	if m.d.Title != "" {
		top += 22
	}
	nh := 46.0
	if len(actions) > 0 {
		nh = 56
	}
	g.layoutLanes(0, 150, nh, 110, 34, top+34+map[bool]float64{true: 20, false: 0}[len(comps) > 0])
	m.d.W, m.d.H = g.bounds(150, nh)
	m.d.W = math.Max(m.d.W, dgWidth(attrs, 0))
	for _, c := range comps { // a composite: a box around its states, its name on top
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, n := range c.inner {
			nd := g.nodes[g.by[strings.ToLower(n)]]
			x0, y0 = math.Min(x0, nd.x-nd.w/2), math.Min(y0, nd.y-nd.h/2)
			x1, y1 = math.Max(x1, nd.x+nd.w/2), math.Max(y1, nd.y+nd.h/2)
		}
		m.add(DEl{K: "box", C: "si-dg-comp", R: 14}, DState{X: x0 - 14, Y: y0 - 30, W: x1 - x0 + 28, H: y1 - y0 + 44, O: 1, T: c.name})
	}
	edgeAt, nodeAt := m.drawFlow(g, "state", m.d.H-30, top+10)
	for i, a := range actions {
		m.st0[nodeAt[i]].U = strings.Join(a, " · ")
	}
	if cur >= 0 {
		m.st0[nodeAt[cur]].C = "is-on"
	}
	m.d.States = append(m.d.States, m.st0)
	inComp := func(c, i int) bool {
		for _, n := range comps[c].inner {
			if g.by[strings.ToLower(n)] == i {
				return true
			}
		}
		return false
	}
	for _, ev := range events {
		st := dsCopy(m.st0)
		found := -1
		for i, e := range g.edges {
			t := trs[i]
			from := e.a == cur || (t.comp >= 0 && inComp(t.comp, cur))
			if from && (strings.EqualFold(t.ev, ev) || strings.EqualFold(t.guard, ev)) {
				found = i
				break
			}
		}
		if found < 0 && cur >= 0 { // an unnamed step inside: the one way on
			var only []int
			for i, e := range g.edges {
				if e.a == cur && trs[i].ev == "" && trs[i].guard == "" {
					only = append(only, i)
				}
			}
			if len(only) == 1 && strings.EqualFold(g.nodes[g.edges[only[0]].b].name, ev) {
				found = only[0]
			}
		}
		if found < 0 {
			name := "nowhere"
			if cur >= 0 {
				name = g.nodes[cur].name
			}
			probs = append(probs, fmt.Sprintf("state: no transition from %s on %q", name, ev))
		} else {
			cur = g.edges[found].b
			st[edgeAt[found]].C = "is-on"
		}
		for _, i := range nodeAt {
			if st[i].C == "is-on" {
				st[i].C = ""
			}
		}
		to := "the end"
		if cur >= 0 {
			st[nodeAt[cur]].C = "is-on"
			if cur != final {
				to = g.nodes[cur].name
			}
		}
		m.d.States = append(m.d.States, st)
		if strings.EqualFold(ev, to) { // a step named by where it goes
			m.d.Steps = append(m.d.Steps, to)
		} else {
			m.d.Steps = append(m.d.Steps, ev+" → "+to)
		}
	}
	m.d.In = dsCopy(m.st0)
	for _, i := range edgeAt {
		m.d.In[i].P = 0
	}
	m.d.Model = mod
	return m.d, probs
}
