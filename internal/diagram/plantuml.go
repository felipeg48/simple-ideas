package diagram

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// PlantUML import: sequence, class, activity (the new syntax and the (*)
// graph syntax), use case, state and entity (IE) diagrams, between
// @startuml and @enduml.

var (
	puBlockCommentRE = regexp.MustCompile(`(?s)/'.*?'/`)
	puDirRE          = regexp.MustCompile(`-(?:up|down|left|right|u|d|l|r)-`)
	puColorRE        = regexp.MustCompile(`\[[^\]]*#[^\]]*\]`)
)

func plantLines(src string) []srcLine {
	src = puBlockCommentRE.ReplaceAllStringFunc(src, func(c string) string { return strings.Repeat("\n", strings.Count(c, "\n")) })
	var out []srcLine
	for i, l := range strings.Split(src, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "'") || strings.HasPrefix(strings.ToLower(l), "@start") || strings.HasPrefix(strings.ToLower(l), "@end") {
			continue
		}
		out = append(out, srcLine{i + 1, l})
	}
	return out
}

// plantKind guesses which PlantUML diagram the lines are.
func plantKind(lines []srcLine) string {
	has := func(re string) bool {
		r := regexp.MustCompile(re)
		for _, l := range lines {
			if r.MatchString(l.s) {
				return true
			}
		}
		return false
	}
	switch {
	case has(`\(\*\)`):
		return "graph"
	case has(`^(start|stop|fork|endif|endwhile|end fork)$|^:.*;$|^if\s*\(|^while\s*\(|^\|[^|]+\|$`):
		return "activity"
	case has(`\[\*\]|^state\s`):
		return "state"
	case has(`^entity\s.*\{$`):
		return "er"
	case has(`^usecase\s|^\(.+\)|-+>?\s*\(|^rectangle\s|^left to right direction$`):
		return "usecase"
	case has(`^(abstract\s+class|abstract|class|interface|enum)\s+\S|<\|--|--\|>|\*--|o--|\.\.\|>`):
		return "class"
	}
	return "sequence"
}

func fromPlantUML(src string) (*Imported, error) {
	lines := plantLines(src)
	if len(lines) == 0 {
		return nil, errors.New("empty")
	}
	im := &Imported{}
	var rest []srcLine
	for _, l := range lines {
		if strings.HasPrefix(strings.ToLower(l.s), "title ") {
			im.Title = strings.TrimSpace(l.s[6:])
			continue
		}
		if regexp.MustCompile(`(?i)^(skinparam|!|hide|show|scale|caption|header|footer|legend|endlegend|autoactivate)\b`).MatchString(l.s) {
			im.dropped(l, "looks and page furniture are si's")
			continue
		}
		rest = append(rest, l)
	}
	switch plantKind(rest) {
	case "graph":
		puGraph(im, rest)
	case "activity":
		puActivity(im, rest)
	case "state":
		mmState(im, rest, true)
	case "er":
		mmER(im, rest, true)
	case "usecase":
		puUsecase(im, rest)
	case "class":
		puClass(im, rest)
	default:
		puSequence(im, rest)
	}
	return im, nil
}

// ---------- sequence ----------

var (
	puPartRE  = regexp.MustCompile(`(?i)^(create\s+)?(participant|actor|boundary|control|entity|database|collections|queue)\s+("[^"]+"|\S+)(?:\s+as\s+("[^"]+"|\S+))?(?:\s+order\s+\d+)?(?:\s+#\S+)?$`)
	puMsgRE   = regexp.MustCompile(`^("[^"]+"|[^\s<>\-]+)\s*(<?-{1,2}[>\\/ox]*>?[>\\/]*|<<?-{1,2})\s*("[^"]+"|[^\s:]+)\s*(?::\s*(.*))?$`)
	puNoteRE  = regexp.MustCompile(`(?i)^[hr]?note\s+(?:left|right|over)(?:\s+of)?\s+([^:]+?)\s*(?::\s*(.*))?$`)
	puFragRE  = regexp.MustCompile(`(?i)^(alt|opt|loop|par|critical|break|group)\b\s*(.*)$`)
	puDropSeq = regexp.MustCompile(`(?i)^(activate|deactivate|return|ref\b|\.\.\.|\|\|\||==|newpage|box|end box|delay)`)
)

func puSequence(im *Imported, lines []srcLine) {
	im.Kind = "sequence"
	b := newSeq()
	note := ""
	noteOn := ""
	for _, l := range lines {
		s := l.s
		if noteOn != "" {
			if strings.EqualFold(s, "end note") || strings.EqualFold(s, "endnote") {
				b.body = append(b.body, "note "+noteOn+": "+strings.TrimSpace(note))
				noteOn, note = "", ""
			} else {
				note += " " + s
			}
			continue
		}
		s = puColorRE.ReplaceAllString(s, "")
		switch {
		case strings.HasPrefix(strings.ToLower(s), "autonumber"):
			im.Opts = append(im.Opts, "numbers")
		case puPartRE.MatchString(s):
			m := puPartRE.FindStringSubmatch(s)
			name, id := m[3], m[4] // participant "Long Name" as L, participant Alice as A
			switch {
			case id == "":
				id = name
			case strings.HasPrefix(id, `"`): // participant L as "Long Name"
				name, id = id, name
			}
			icon := strings.ToLower(m[2])
			if icon == "collections" {
				im.warn("line %d: collections are drawn as a participant", l.n)
			}
			b.declare(id, name, icon)
			if m[1] != "" {
				b.created[b.party(id)] = true
			}
		case strings.HasPrefix(strings.ToLower(s), "create "):
			b.created[b.party(strings.TrimSpace(s[7:]))] = true
		case strings.HasPrefix(strings.ToLower(s), "destroy "):
			b.body = append(b.body, "destroy "+b.party(strings.TrimSpace(s[8:])))
		case puNoteRE.MatchString(s):
			m := puNoteRE.FindStringSubmatch(s)
			who := strings.Split(m[1], ",")
			if len(who) > 1 {
				im.warn("line %d: a note over several parties is drawn on %s", l.n, strings.TrimSpace(who[0]))
			}
			on := b.party(strings.TrimSpace(who[0]))
			if !strings.Contains(s, ":") {
				noteOn = on
				continue
			}
			b.body = append(b.body, "note "+on+": "+m[2])
		case puFragRE.MatchString(s):
			m := puFragRE.FindStringSubmatch(s)
			op := strings.ToLower(m[1])
			if op == "group" {
				im.warn("line %d: group is drawn as an opt frame", l.n)
				op = "opt"
			}
			b.body = append(b.body, op+" "+m[2])
		case regexp.MustCompile(`(?i)^else\b`).MatchString(s):
			b.body = append(b.body, "else "+strings.TrimSpace(s[4:]))
		case strings.EqualFold(s, "end"):
			b.body = append(b.body, "end")
		case puDropSeq.MatchString(s):
			im.dropped(l, "si draws activation and spacing itself")
		case puMsgRE.MatchString(s):
			m := puMsgRE.FindStringSubmatch(s)
			from, arrow, to := m[1], m[2], m[3]
			if strings.HasPrefix(arrow, "<") {
				from, to = to, from
			}
			kind := "call"
			switch {
			case strings.Contains(arrow, "--"):
				kind = "reply"
			case strings.Contains(arrow, ">>") || strings.Contains(arrow, "<<") || strings.ContainsAny(arrow, `\/`):
				kind = "async"
			}
			if strings.ContainsAny(arrow, "ox") {
				im.warn("line %d: %s arrows are drawn as plain messages", l.n, arrow)
			}
			b.msg(from, to, kind, m[4])
		default:
			im.dropped(l, "not a sequence line si reads")
		}
	}
	im.Lines = b.lines()
}

// ---------- class ----------

var (
	puClassRE = regexp.MustCompile(`^(abstract\s+class|abstract|class|interface|enum|annotation|entity)\s+("[^"]+"|[\w.<>,]+)(?:\s+as\s+(\w+))?\s*(?:<<\s*([^>]+?)\s*>>)?\s*(\{)?\s*\}?$`)
	puPkgRE   = regexp.MustCompile(`^(?:package|namespace)\s+("[^"]+"|[\w.]+)(?:\s+as\s+\w+)?\s*(?:<<\w+>>)?\s*\{$`)
)

func puClass(im *Imported, lines []srcLine) {
	im.Kind = "class"
	c := newClasses()
	open, isEnum := "", false
	var pkgs []int
	for _, l := range lines {
		s := l.s
		if open != "" {
			switch {
			case s == "}":
				open = ""
			case regexp.MustCompile(`^(--|\.\.|==|__)(.*?)(--|\.\.|==|__)?$`).MatchString(s):
			case isEnum:
				for _, v := range strings.Split(s, ",") {
					if v = strings.TrimSpace(v); v != "" {
						c.members[open] = append(c.members[open], v)
					}
				}
			default:
				c.members[open] = append(c.members[open], member(s))
			}
			continue
		}
		s = puDirRE.ReplaceAllString(s, "--")
		s = regexp.MustCompile(`\.(?:up|down|left|right|u|d|l|r)\.`).ReplaceAllString(s, "..")
		switch {
		case puPkgRE.MatchString(s):
			c.pkgs = append(c.pkgs, deck.ModelGroup{Name: unquote(puPkgRE.FindStringSubmatch(s)[1])})
			pkgs = append(pkgs, len(c.pkgs)-1)
		case s == "}" && len(pkgs) > 0:
			pkgs = pkgs[:len(pkgs)-1]
		case puClassRE.MatchString(s):
			m := puClassRE.FindStringSubmatch(s)
			name := unquote(m[2])
			if m[3] != "" {
				im.warn("line %d: %s is drawn by its alias %s", l.n, name, m[3])
				name = m[3]
			}
			n := c.class(name)
			kw := strings.Fields(m[1])[0]
			switch kw {
			case "interface", "abstract", "enum":
				c.setKind(n, kw)
			case "annotation", "entity":
				c.setKind(n, kw)
			}
			if m[4] != "" {
				c.setKind(n, m[4])
			}
			if len(pkgs) > 0 {
				p := pkgs[len(pkgs)-1]
				c.pkgs[p].Nodes = append(c.pkgs[p].Nodes, n)
			}
			if m[5] == "{" {
				open, isEnum = n, kw == "enum"
			}
		case c.relation(s, im, l):
		case mmMemberRE.MatchString(s):
			m := mmMemberRE.FindStringSubmatch(s)
			n := c.class(m[1])
			c.members[n] = append(c.members[n], member(m[2]))
		case strings.HasPrefix(strings.ToLower(s), "note"):
			im.dropped(l, "notes are not drawn")
		default:
			im.dropped(l, "not a class line si reads")
		}
	}
	im.Lines = c.lines()
}

// ---------- activity (new syntax) ----------

// end is a way out of the part read so far: a node and the label of the
// arrow that will leave it.
type end struct{ id, label string }

func puActivity(im *Imported, lines []srcLine) {
	im.Kind = "activity"
	g := newFlowGraph()
	lane := ""
	n := 0
	newNode := func(name, shape string) string {
		n++
		id := name
		if shape == "bar" {
			id = fmt.Sprintf("\x00bar%d", n)
		}
		if _, seen := g.label[id]; !seen && lane != "" {
			g.lane[id] = lane
		}
		return g.node(id, name, shape)
	}
	var prev []end
	link := func(to string) {
		for _, p := range prev {
			g.edges = append(g.edges, deck.ModelEdge{From: p.id, To: to, Label: p.label})
		}
		prev = []end{{id: to}}
	}
	type frame struct {
		kind   string // if, fork, while, repeat, partition
		at     string // the decision, the fork bar, the repeat start
		ends   []end
		firsts bool // a fork branch has not started yet
		elseOK bool
		nodes  int
	}
	var stack []*frame
	ifRE := regexp.MustCompile(`(?i)^(?:if|elseif)\s*\((.*?)\)\s*(?:then\s*(?:\((.*?)\))?)?\s*$`)
	elseRE := regexp.MustCompile(`(?i)^else\s*(?:\((.*?)\))?\s*$`)
	whileRE := regexp.MustCompile(`(?i)^while\s*\((.*?)\)\s*(?:is\s*\((.*?)\))?\s*$`)
	endwhileRE := regexp.MustCompile(`(?i)^end\s?while\s*(?:\((.*?)\))?\s*$`)
	repeatWhileRE := regexp.MustCompile(`(?i)^repeat\s+while\s*\((.*?)\)\s*(?:is\s*\((.*?)\))?\s*(?:not\s*\((.*?)\))?\s*$`)
	question := func(s string) string {
		s = strings.TrimSpace(s)
		if !strings.HasSuffix(s, "?") {
			s += "?"
		}
		return s
	}
	var parts []deck.ModelGroup
	var inPart []int
	action := ""
	for _, l := range lines {
		s := l.s
		if action != "" {
			action += " " + s
			if !strings.HasSuffix(s, ";") {
				continue
			}
			s, action = action, ""
		}
		low := strings.ToLower(s)
		switch {
		case strings.HasPrefix(s, ":") && !strings.HasSuffix(s, ";") && !strings.HasSuffix(s, "|") && !strings.HasSuffix(s, ">") && !strings.HasSuffix(s, "]"):
			action = s
		case strings.HasPrefix(s, ":"):
			name := strings.TrimSpace(strings.TrimRight(s[1:], ";|<>/]}"))
			id := newNode(strings.Join(strings.Fields(name), " "), "")
			if len(stack) > 0 && stack[len(stack)-1].kind == "fork" && stack[len(stack)-1].firsts {
				f := stack[len(stack)-1]
				g.edges = append(g.edges, deck.ModelEdge{From: f.at, To: id})
				f.firsts = false
				prev = []end{{id: id}}
			} else {
				link(id)
			}
			for _, p := range inPart {
				parts[p].Nodes = append(parts[p].Nodes, id)
			}
		case low == "start":
			prev = []end{{id: newNode("Start", "")}}
		case low == "stop" || low == "end":
			link(newNode("End", ""))
			prev = nil
		case low == "detach" || low == "kill":
			im.dropped(l, "a flow that ends nowhere")
			prev = nil
		case strings.HasPrefix(s, "|") && strings.HasSuffix(s, "|"):
			lane = strings.TrimSpace(strings.Trim(s, "|"))
			if i := strings.LastIndex(lane, "|"); i >= 0 {
				lane = strings.TrimSpace(lane[i+1:])
			}
			found := false
			for _, x := range g.lanes {
				found = found || x == lane
			}
			if !found {
				g.lanes = append(g.lanes, lane)
			}
		case ifRE.MatchString(s) && strings.HasPrefix(low, "if"):
			m := ifRE.FindStringSubmatch(s)
			d := newNode(question(m[1]), "")
			link(d)
			stack = append(stack, &frame{kind: "if", at: d})
			prev = []end{{id: d, label: m[2]}}
		case ifRE.MatchString(s):
			m := ifRE.FindStringSubmatch(s)
			f := stack[len(stack)-1]
			f.ends = append(f.ends, prev...)
			d := newNode(question(m[1]), "")
			g.edges = append(g.edges, deck.ModelEdge{From: f.at, To: d})
			f.at = d
			prev = []end{{id: d, label: m[2]}}
		case elseRE.MatchString(s) && len(stack) > 0 && stack[len(stack)-1].kind == "if":
			f := stack[len(stack)-1]
			f.ends = append(f.ends, prev...)
			f.elseOK = true
			prev = []end{{id: f.at, label: elseRE.FindStringSubmatch(s)[1]}}
		case low == "endif" || low == "end if":
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			prev = append(f.ends, prev...)
			if !f.elseOK {
				prev = append(prev, end{id: f.at})
			}
		case whileRE.MatchString(s):
			m := whileRE.FindStringSubmatch(s)
			d := newNode(question(m[1]), "")
			link(d)
			stack = append(stack, &frame{kind: "while", at: d})
			prev = []end{{id: d, label: m[2]}}
		case endwhileRE.MatchString(s):
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			link(f.at)
			prev = []end{{id: f.at, label: endwhileRE.FindStringSubmatch(s)[1]}}
		case low == "repeat":
			stack = append(stack, &frame{kind: "repeat", nodes: len(g.order)})
		case repeatWhileRE.MatchString(s):
			m := repeatWhileRE.FindStringSubmatch(s)
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			d := newNode(question(m[1]), "")
			link(d)
			if f.nodes < len(g.order) {
				g.edges = append(g.edges, deck.ModelEdge{From: d, To: g.order[f.nodes], Label: m[2]})
			}
			prev = []end{{id: d, label: m[3]}}
		case low == "fork" || low == "split":
			b := newNode("", "bar")
			link(b)
			stack = append(stack, &frame{kind: "fork", at: b, firsts: true})
		case low == "fork again" || low == "split again":
			f := stack[len(stack)-1]
			f.ends = append(f.ends, prev...)
			f.firsts = true
		case strings.HasPrefix(low, "end fork") || low == "end merge" || low == "end split" || low == "join":
			f := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			ends := append(f.ends, prev...)
			b := newNode("", "bar")
			prev = ends
			link(b)
		case strings.HasPrefix(low, "partition ") && strings.HasSuffix(s, "{"):
			name := unquote(strings.TrimSpace(strings.TrimSuffix(s[10:], "{")))
			parts = append(parts, deck.ModelGroup{Name: name})
			inPart = append(inPart, len(parts)-1)
		case s == "}" && len(inPart) > 0:
			inPart = inPart[:len(inPart)-1]
		case strings.HasPrefix(low, "note") || low == "end note":
			im.dropped(l, "notes are not drawn")
		default:
			im.dropped(l, "not an activity line si reads")
		}
	}
	for _, p := range parts {
		if len(g.lanes) > 0 {
			im.warn("partition %s is not drawn: the activity has lanes", p.Name)
			continue
		}
		g.groups = append(g.groups, p)
	}
	im.Lines = g.flowLines(im)
}

// ---------- activity, the (*) graph syntax ----------

var puGraphRE = regexp.MustCompile(`^(.*?)\s*-+(?:\[([^\]]*)\])?-*>(?:\[([^\]]*)\])?\s*(.+)$`)

func puGraph(im *Imported, lines []srcLine) {
	im.Kind = "activity"
	g := newFlowGraph()
	last := ""
	ref := func(s string, from bool) string {
		s = strings.TrimSpace(s)
		if i := strings.Index(s, `" as `); i >= 0 {
			im.warn("aliases (as) are drawn by their text")
			s = s[:i+1]
		}
		switch {
		case s == "(*)" && from:
			return g.node("Start", "", "")
		case s == "(*)":
			return g.node("End", "", "")
		case strings.HasPrefix(s, "===") && strings.HasSuffix(s, "==="):
			return g.node("\x00bar"+strings.Trim(s, "= "), "", "bar")
		}
		return g.node(strings.Join(strings.Fields(unquote(s)), " "), "", "")
	}
	for _, l := range lines {
		s := puDirRE.ReplaceAllString(l.s, "--")
		m := puGraphRE.FindStringSubmatch(s)
		if m == nil {
			im.dropped(l, "not an arrow si reads")
			continue
		}
		from := last
		if strings.TrimSpace(m[1]) != "" {
			from = ref(m[1], true)
		}
		if from == "" {
			im.dropped(l, "an arrow from nowhere")
			continue
		}
		to := ref(m[4], false)
		g.edges = append(g.edges, deck.ModelEdge{From: from, To: to, Label: strings.TrimSpace(m[2] + m[3])})
		last = to
	}
	im.Lines = g.flowLines(im)
}

// ---------- use case ----------

var (
	puActorRE  = regexp.MustCompile(`^(?:actor\s+("[^"]+"|[\w]+)(?:\s+as\s+("[^"]+"|\w+))?|:([^:]+):(?:\s+as\s+(\w+))?)\s*(?:<<\w+>>)?$`)
	puUCRE     = regexp.MustCompile(`^(?:usecase\s+("[^"]+"|\w+)|\(([^)]+)\))(?:\s+as\s+("[^"]+"|\w+))?\s*(?:<<\w+>>)?$`)
	puSysRE    = regexp.MustCompile(`^(?:rectangle|package|frame|node|cloud|folder)\s+("[^"]+"|[\w]+)(?:\s+as\s+\w+)?\s*\{$`)
	puUCLinkRE = regexp.MustCompile(`^(\([^)]+\)|:[^:]+:|"[^"]+"|\w+)\s*(<?[-.]+>?)\s*(\([^)]+\)|:[^:]+:|"[^"]+"|\w+)\s*(?::\s*(.*))?$`)
)

func puUsecase(im *Imported, lines []srcLine) {
	im.Kind = "usecase"
	actors := map[string]string{} // id → name
	cases := map[string]string{}
	var actorOrder, caseOrder []string
	sysOf := map[string]string{}
	var systems []string
	var open []string
	addActor := func(id, name string) {
		if _, ok := actors[id]; !ok {
			actorOrder = append(actorOrder, id)
		}
		actors[id] = name
	}
	addCase := func(id, name string) {
		if _, ok := cases[id]; !ok {
			caseOrder = append(caseOrder, id)
		}
		cases[id] = name
		if len(open) > 0 && sysOf[id] == "" {
			sysOf[id] = open[len(open)-1]
		}
	}
	// a link end: (case), :actor:, or an id / name declared before
	endOf := func(s string) (id string, isActor bool) {
		switch {
		case strings.HasPrefix(s, "("):
			n := strings.TrimSpace(strings.Trim(s, "()"))
			for k, v := range cases {
				if v == n {
					return k, false
				}
			}
			addCase(n, n)
			return n, false
		case strings.HasPrefix(s, ":"):
			n := strings.TrimSpace(strings.Trim(s, ":"))
			addActor(n, n)
			return n, true
		}
		s = unquote(s)
		if _, ok := actors[s]; ok {
			return s, true
		}
		if _, ok := cases[s]; ok {
			return s, false
		}
		for k, v := range cases {
			if v == s {
				return k, false
			}
		}
		addActor(s, s)
		return s, true
	}
	var links, rels []string
	for _, l := range lines {
		s := puDirRE.ReplaceAllString(l.s, "--")
		switch {
		case s == "left to right direction" || s == "top to bottom direction":
		case puSysRE.MatchString(s):
			n := unquote(puSysRE.FindStringSubmatch(s)[1])
			systems = append(systems, n)
			open = append(open, n)
		case s == "}":
			if len(open) > 0 {
				open = open[:len(open)-1]
			}
		case puActorRE.MatchString(s):
			m := puActorRE.FindStringSubmatch(s)
			name, id := unquote(m[1]+m[3]), unquote(m[2]+m[4])
			if id == "" {
				id = name
			}
			addActor(id, name)
		case puUCRE.MatchString(s):
			m := puUCRE.FindStringSubmatch(s)
			name, id := unquote(m[1]+m[2]), unquote(m[3])
			if id == "" {
				id = name
			}
			addCase(id, name)
		case puUCLinkRE.MatchString(s):
			m := puUCLinkRE.FindStringSubmatch(s)
			a, arrow, b, label := m[1], m[2], m[3], strings.ToLower(m[4])
			if strings.HasPrefix(arrow, "<") {
				a, b = b, a
			}
			ia, aActor := endOf(a)
			ib, bActor := endOf(b)
			switch {
			case strings.Contains(label, "include"):
				rels = append(rels, cases[ia]+" includes "+cases[ib])
			case strings.Contains(label, "extend"):
				rels = append(rels, cases[ia]+" extends "+cases[ib])
			case aActor && !bActor:
				links = append(links, actors[ia]+" → "+cases[ib])
			case bActor && !aActor:
				links = append(links, actors[ib]+" → "+cases[ia])
			default:
				im.dropped(l, "si links an actor to a use case, or a case that includes or extends another")
			}
			if label != "" && !strings.Contains(label, "include") && !strings.Contains(label, "extend") {
				im.warn("line %d: label %q dropped", l.n, m[4])
			}
		case strings.HasPrefix(strings.ToLower(s), "note"):
			im.dropped(l, "notes are not drawn")
		default:
			im.dropped(l, "not a use case line si reads")
		}
	}
	for _, id := range actorOrder {
		im.Lines = append(im.Lines, "actor "+actors[id])
	}
	for _, sys := range systems {
		var names []string
		for _, id := range caseOrder {
			if sysOf[id] == sys {
				names = append(names, cases[id])
			}
		}
		if len(names) > 0 {
			im.Lines = append(im.Lines, "system "+sys+": "+strings.Join(names, ", "))
		}
	}
	if len(systems) > 0 {
		var loose []string
		for _, id := range caseOrder {
			if sysOf[id] == "" {
				loose = append(loose, cases[id])
			}
		}
		if len(loose) > 0 {
			im.warn("use cases outside every system are put in a system of their own: %s", strings.Join(loose, ", "))
			im.Lines = append(im.Lines, "system Other: "+strings.Join(loose, ", "))
		}
	}
	im.Lines = append(im.Lines, links...)
	im.Lines = append(im.Lines, rels...)
}
