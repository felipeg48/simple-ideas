package diagram

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Mermaid import: flowchart / graph, sequenceDiagram, classDiagram,
// stateDiagram(-v2) and erDiagram.

// srcLine is a line with its 1-based number.
type srcLine struct {
	n int
	s string
}

// mermaidLines drops %% comments, blank lines and a --- front matter
// (its title: kept).
func mermaidLines(src string) (lines []srcLine, title string) {
	raw := strings.Split(src, "\n")
	i := 0
	for i < len(raw) && strings.TrimSpace(raw[i]) == "" {
		i++
	}
	if i < len(raw) && strings.TrimSpace(raw[i]) == "---" {
		for i++; i < len(raw) && strings.TrimSpace(raw[i]) != "---"; i++ {
			if k, v, ok := strings.Cut(raw[i], ":"); ok && strings.TrimSpace(k) == "title" {
				title = unquote(strings.TrimSpace(v))
			}
		}
		i++
	}
	for ; i < len(raw); i++ {
		l := strings.TrimSpace(raw[i])
		if l == "" || strings.HasPrefix(l, "%%") {
			continue
		}
		lines = append(lines, srcLine{i + 1, strings.TrimSuffix(l, ";")})
	}
	return lines, title
}

func fromMermaid(src string) (*Imported, error) {
	lines, title := mermaidLines(src)
	if len(lines) == 0 {
		return nil, errors.New("empty")
	}
	head := strings.Fields(lines[0].s)
	im := &Imported{Title: title}
	body := lines[1:]
	switch kw := strings.ToLower(head[0]); {
	case kw == "flowchart" || kw == "graph":
		dir := ""
		if len(head) > 1 {
			dir = strings.ToUpper(head[1])
		}
		mmFlowchart(im, dir, body)
	case kw == "sequencediagram":
		mmSequence(im, body)
	case kw == "classdiagram" || kw == "classdiagram-v2":
		mmClass(im, body)
	case kw == "statediagram" || kw == "statediagram-v2":
		mmState(im, body, false)
	case kw == "erdiagram":
		mmER(im, body, false)
	case kw == "mindmap":
		return nil, errors.New("a Mermaid mindmap: use si mindmap import")
	default:
		return nil, fmt.Errorf("Mermaid %q diagrams are not read (flowchart, graph, sequenceDiagram, classDiagram, stateDiagram, erDiagram)", head[0])
	}
	return im, nil
}

// dropped warns about a line that has no si equivalent.
func (im *Imported) dropped(l srcLine, why string) {
	im.warn("line %d: %q dropped (%s)", l.n, l.s, why)
}

// ---------- flowchart ----------

var (
	mmLinkRE    = regexp.MustCompile(`^\s*(<?)(?:(--|==|-\.)\s+([^|>]*?)\s+)?(-{2,}|={2,}|-?\.+-)(>|x|o)?\s*(?:\|([^|]*)\|)?\s*`)
	mmIDRE      = regexp.MustCompile(`^\s*(\w+)`)
	mmSubRE     = regexp.MustCompile(`^subgraph\s+(.+)$`)
	mmStyleRE   = regexp.MustCompile(`^(classDef|class|style|linkStyle|click|direction)\b`)
	mmNewRE     = regexp.MustCompile(`(\w+)\s*:\s*("[^"]*"|[\w-]+)`)
	mmNewShapeS = map[string]string{"doc": "doc", "lin-doc": "doc", "docs": "doc", "document": "doc", "delay": "delay", "fork": "bar", "join": "bar",
		"comment": "note", "brace": "note", "brace-l": "note", "braces": "note", "trap-t": "manual", "manual": "manual", "cyl": "db", "db": "db", "database": "db",
		"diam": "decision", "decision": "decision", "stadium": "terminal", "terminal": "terminal", "pill": "terminal", "sm-circ": "terminal", "start": "terminal",
		"fr-circ": "terminal", "framed-circle": "terminal", "stop": "terminal", "dbl-circ": "terminal", "circle": "terminal", "hex": "prep", "prepare": "prep",
		"lean-r": "io", "lean-l": "io", "in-out": "io", "fr-rect": "sub", "subprocess": "sub", "subroutine": "sub", "rect": "box", "rounded": "box", "process": "box"}
)

// mmBrackets are Mermaid's node shapes, longest opening first.
var mmBrackets = []struct{ open, close, shape string }{
	{"(((", ")))", "terminal"}, {"([", "])", "terminal"}, {"[[", "]]", "sub"}, {"[(", ")]", "db"}, {"((", "))", "terminal"},
	{"{{", "}}", "prep"}, {"[/", "/]", "io"}, {`[\`, `\]`, "io"}, {"[/", `\]`, "manual"}, {`[\`, "/]", "manual"},
	{"{", "}", "decision"}, {"(", ")", "box"}, {"[", "]", "box"}, {">", "]", "box"},
}

// mmText cleans a Mermaid label: quotes, entities, line breaks.
func mmText(s string) string {
	s = strings.Trim(unquote(s), "`")
	s = strings.NewReplacer("#quot;", `"`, "<br>", " ", "<br/>", " ", "<br />", " ", "\\n", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// mmNode reads one node at the start of s: its id, label, shape and what
// follows.
func mmNode(s string, im *Imported, l srcLine) (id, label, shape, rest string, ok bool) {
	m := mmIDRE.FindStringSubmatch(s)
	if m == nil {
		return "", "", "", s, false
	}
	id, rest = m[1], s[len(m[0]):]
	if strings.HasPrefix(rest, "@{") {
		end := strings.Index(rest, "}")
		if end < 0 {
			return id, "", "", "", true
		}
		for _, kv := range mmNewRE.FindAllStringSubmatch(rest[2:end], -1) {
			switch kv[1] {
			case "shape":
				shape = mmNewShapeS[unquote(kv[2])]
				if shape == "" {
					im.warn("line %d: shape %s is drawn as a box", l.n, kv[2])
					shape = "box"
				}
			case "label":
				label = mmText(kv[2])
			}
		}
		if lm := regexp.MustCompile(`label\s*:\s*"([^"]*)"`).FindStringSubmatch(rest[2:end]); lm != nil {
			label = mmText(lm[1])
		}
		return id, label, shape, rest[end+1:], true
	}
	for _, b := range mmBrackets {
		if !strings.HasPrefix(rest, b.open) {
			continue
		}
		in := rest[len(b.open):]
		from := 0
		if strings.HasPrefix(in, `"`) {
			if q := strings.Index(in[1:], `"`); q >= 0 {
				from = q + 2
			}
		}
		end := strings.Index(in[from:], b.close)
		if end < 0 {
			continue
		}
		end += from
		label, rest = mmText(in[:end]), in[end+len(b.close):]
		shape = b.shape
		break
	}
	if c := strings.Index(rest, ":::"); c == 0 {
		im.warn("line %d: class styles (:::) dropped", l.n)
		rest = strings.TrimLeft(rest[3:], "\t _-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	}
	return id, label, shape, rest, true
}

func mmFlowchart(im *Imported, dir string, lines []srcLine) {
	im.Kind = "flowchart"
	switch dir {
	case "TD", "TB":
		im.Opts = append(im.Opts, "direction=down")
	case "BT":
		im.Opts = append(im.Opts, "direction=down")
		im.warn("direction BT is drawn top to bottom")
	case "RL":
		im.warn("direction RL is drawn left to right")
	}
	g := newFlowGraph()
	var subs []int // open subgraphs (group indexes)
	inGroup := map[string]bool{}
	see := func(id, label, shape string) {
		g.node(id, label, shape)
		if len(subs) > 0 && !inGroup[id] {
			k := subs[len(subs)-1]
			g.groups[k].Nodes = append(g.groups[k].Nodes, id)
			inGroup[id] = true
		}
	}
	openWarned := false
	for _, l := range lines {
		switch {
		case mmSubRE.MatchString(l.s):
			t := strings.TrimSpace(mmSubRE.FindStringSubmatch(l.s)[1])
			if i := strings.IndexAny(t, "[\""); i >= 0 {
				t = mmText(strings.TrimSuffix(strings.TrimSpace(t[i:]), "]")[map[bool]int{true: 1, false: 0}[t[i] == '[']:])
			}
			if len(subs) > 0 {
				im.warn("line %d: nested subgraph %s is drawn as its own group", l.n, t)
			}
			g.groups = append(g.groups, deck.ModelGroup{Name: t})
			subs = append(subs, len(g.groups)-1)
			continue
		case l.s == "end":
			if len(subs) > 0 {
				subs = subs[:len(subs)-1]
			}
			continue
		case mmStyleRE.MatchString(l.s):
			im.dropped(l, "si themes draw the looks")
			continue
		}
		// a chain: nodes (A & B) joined by links
		rest := l.s
		var prev []string
		var link *deck.ModelEdge
		bad := false
		for strings.TrimSpace(rest) != "" && !bad {
			var group []string
			for {
				id, label, shape, r, ok := mmNode(rest, im, l)
				if !ok {
					bad = true
					break
				}
				see(id, label, shape)
				group = append(group, id)
				rest = strings.TrimSpace(r)
				if !strings.HasPrefix(rest, "&") {
					break
				}
				rest = rest[1:]
			}
			if bad {
				break
			}
			if link != nil {
				for _, a := range prev {
					for _, b := range group {
						e := *link
						e.From, e.To = a, b
						g.edges = append(g.edges, e)
					}
				}
			}
			prev, link = group, nil
			if strings.TrimSpace(rest) == "" {
				break
			}
			m := mmLinkRE.FindStringSubmatch(rest)
			if m == nil {
				bad = true
				break
			}
			rest = rest[len(m[0]):]
			e := deck.ModelEdge{Label: mmText(m[3] + m[6])}
			switch {
			case m[1] == "<" && m[5] == ">":
				e.Style = "both"
			case strings.Contains(m[4], "="):
				e.Style = "thick"
			case strings.Contains(m[4], "."):
				e.Style = "dash"
			}
			if m[5] != ">" && !openWarned {
				im.warn("line %d: links without an arrowhead (---, x, o) are drawn as arrows", l.n)
				openWarned = true
			}
			link = &e
		}
		if bad {
			im.dropped(l, "not a node or a link si reads")
		}
	}
	im.Lines = g.flowLines(im)
}

// ---------- sequence ----------

var (
	mmPartRE  = regexp.MustCompile(`(?i)^(create\s+)?(participant|actor)\s+(\S+?)(?:@\{(.*)\})?(?:\s+as\s+(.+))?$`)
	mmMsgRE   = regexp.MustCompile(`^(.+?)\s*(<<-->>|<<->>|-->>|->>|--\)|-\)|--x|-x|-->|->)([+-]?)\s*(.+?)\s*:\s*(.*)$`)
	mmNoteRE  = regexp.MustCompile(`(?i)^note\s+(?:right of|left of|over)\s+([^:]+?)\s*:\s*(.*)$`)
	mmFragRE  = regexp.MustCompile(`(?i)^(alt|opt|loop|par|critical|break)\b\s*(.*)$`)
	mmElseRE  = regexp.MustCompile(`(?i)^(else|and|option)\b\s*(.*)$`)
	mmTypeRE  = regexp.MustCompile(`"type"\s*:\s*"(\w+)"`)
	seqIcons  = map[string]bool{"actor": true, "database": true, "queue": true, "boundary": true, "control": true, "entity": true}
	mmDropSeq = regexp.MustCompile(`(?i)^(activate|deactivate|links?|properties|details)\b`)
)

// seqBuilder collects a sequence diagram's parties and lines.
type seqBuilder struct {
	alias   map[string]string // id → name
	order   []string
	icon    map[string]string
	created map[string]bool
	body    []string
}

func newSeq() *seqBuilder {
	return &seqBuilder{alias: map[string]string{}, icon: map[string]string{}, created: map[string]bool{}}
}

func (b *seqBuilder) party(id string) string {
	id = unquote(id)
	if n, ok := b.alias[id]; ok {
		return n
	}
	b.alias[id] = id
	b.order = append(b.order, id)
	return id
}

func (b *seqBuilder) declare(id, name, icon string) {
	name = unquote(name)
	if name == "" {
		name = unquote(id)
	}
	if _, ok := b.alias[unquote(id)]; !ok {
		b.order = append(b.order, unquote(id))
	}
	b.alias[unquote(id)] = name
	if seqIcons[icon] {
		b.icon[name] = icon
	}
}

func (b *seqBuilder) msg(from, to, kind, text string) {
	arrow := map[string]string{"call": "→", "async": "->>", "reply": "-->"}[kind]
	b.body = append(b.body, b.party(from)+" "+arrow+" "+b.party(to)+": "+text)
}

func (b *seqBuilder) lines() []string {
	var out []string
	for _, id := range b.order {
		n := b.alias[id]
		kw := b.icon[n]
		if kw == "" {
			kw = "participant"
		}
		out = append(out, kw+" "+n)
		if b.created[n] {
			out = append(out, "create "+n)
		}
	}
	return append(out, b.body...)
}

func mmSequence(im *Imported, lines []srcLine) {
	im.Kind = "sequence"
	b := newSeq()
	var stack []string // fragments si draws, and rect / box blocks it does not
	for _, l := range lines {
		s := l.s
		switch {
		case strings.EqualFold(s, "autonumber") || strings.HasPrefix(strings.ToLower(s), "autonumber "):
			im.Opts = append(im.Opts, "numbers")
		case strings.HasPrefix(strings.ToLower(s), "title "):
			im.Title = strings.TrimSpace(s[6:])
		case mmPartRE.MatchString(s):
			m := mmPartRE.FindStringSubmatch(s)
			icon := strings.ToLower(m[2])
			if t := mmTypeRE.FindStringSubmatch(m[4]); t != nil {
				icon = strings.ToLower(t[1])
			}
			b.declare(m[3], m[5], icon)
			if m[1] != "" {
				b.created[b.party(m[3])] = true
			}
		case strings.HasPrefix(strings.ToLower(s), "destroy "):
			b.body = append(b.body, "destroy "+b.party(strings.TrimSpace(s[8:])))
		case mmNoteRE.MatchString(s):
			m := mmNoteRE.FindStringSubmatch(s)
			who := strings.Split(m[1], ",")
			if len(who) > 1 {
				im.warn("line %d: a note over several parties is drawn on %s", l.n, strings.TrimSpace(who[0]))
			}
			b.body = append(b.body, "note "+b.party(strings.TrimSpace(who[0]))+": "+mmText(m[2]))
		case mmFragRE.MatchString(s):
			m := mmFragRE.FindStringSubmatch(s)
			stack = append(stack, "frag")
			b.body = append(b.body, strings.ToLower(m[1])+" "+m[2])
		case mmElseRE.MatchString(s):
			b.body = append(b.body, "else "+mmElseRE.FindStringSubmatch(s)[2])
		case strings.EqualFold(s, "end"):
			if len(stack) > 0 && stack[len(stack)-1] == "frag" {
				b.body = append(b.body, "end")
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case strings.HasPrefix(s, "rect ") || strings.HasPrefix(s, "box "):
			im.dropped(l, "background boxes")
			stack = append(stack, "block")
		case mmDropSeq.MatchString(s):
			im.dropped(l, "si draws activation from calls and replies")
		case mmMsgRE.MatchString(s):
			m := mmMsgRE.FindStringSubmatch(s)
			kind := map[string]string{"->>": "call", "->": "call", "-x": "call", "-)": "async", "-->>": "reply", "-->": "reply", "--x": "reply", "--)": "reply", "<<->>": "call", "<<-->>": "reply"}[m[2]]
			if strings.Contains(m[2], "x") || strings.HasPrefix(m[2], "<<") {
				im.warn("line %d: %s arrows are drawn as plain messages", l.n, m[2])
			}
			if m[3] != "" {
				im.warn("line %d: activation marks (+/-) dropped: si draws activation from calls and replies", l.n)
			}
			b.msg(m[1], m[4], kind, mmText(m[5]))
		default:
			im.dropped(l, "not a sequence line si reads")
		}
	}
	im.Lines = b.lines()
}

// ---------- class ----------

var (
	mmClassRE    = regexp.MustCompile(`^class\s+([\w~]+)(?:\["[^"]*"\])?\s*(\{)?\s*(?:\{\s*\})?$`)
	mmAnnotRE    = regexp.MustCompile(`^<<\s*([^>]+?)\s*>>\s*(\w+)?$`)
	mmMemberRE   = regexp.MustCompile(`^([\w~]+)\s*:\s*(.+)$`)
	mmNSRE       = regexp.MustCompile(`^namespace\s+([\w.]+)\s*\{$`)
	relRE        = regexp.MustCompile(`^("[^"]*"|[\w~.<>]+)\s*(?:"([^"]*)"\s*)?(<\|--|--\|>|<\|\.\.|\.\.\|>|\*--|--\*|o--|--o|-->|<--|\.\.>|<\.\.|--|\.\.)\s*(?:"([^"]*)"\s*)?("[^"]*"|[\w~.<>]+)\s*(?::\s*(.*))?$`)
	mmTildeRE    = regexp.MustCompile(`~([^~]*)~`)
	fieldRE      = regexp.MustCompile(`^([+\-#~]?)([\w<>\[\],.~]+)\s+(\w+)$`)
	methodRetRE  = regexp.MustCompile(`^(.*\))\s+([^:\s].*)$`)
	multRE       = regexp.MustCompile(`^(many|one|\*|\d+(?:\.\.(?:\d+|\*))?)$`)
	mmClassDrops = regexp.MustCompile(`^(note|style|classDef|cssClass|link|click|callback|direction)\b`)
)

// classBuilder collects classes, members, kinds, packages and relations.
type classBuilder struct {
	order   []string
	members map[string][]string
	kind    map[string]string
	pkgs    []deck.ModelGroup
	rels    []string
}

func newClasses() *classBuilder {
	return &classBuilder{members: map[string][]string{}, kind: map[string]string{}}
}

func (c *classBuilder) class(n string) string {
	n = mmTildeRE.ReplaceAllString(unquote(n), "<$1>")
	if _, ok := c.members[n]; !ok {
		c.order = append(c.order, n)
		c.members[n] = nil
	}
	return n
}

func (c *classBuilder) setKind(n, k string) {
	switch k = strings.ToLower(strings.TrimSpace(k)); k {
	case "interface", "abstract":
	case "enumeration", "enum":
		k = "enum"
	default:
		k = strings.TrimSpace(k)
	}
	c.kind[c.class(n)] = k
}

// member turns a Mermaid or PlantUML member into si's way: static and
// abstract first, name: Type, method(): Type.
func member(s string) string {
	s = strings.TrimSpace(s)
	pre := ""
	for _, mod := range []struct{ tag, word string }{{"{static}", "static "}, {"{classifier}", "static "}, {"{abstract}", "abstract "}, {"{field}", ""}, {"{method}", ""}} {
		if strings.HasPrefix(s, mod.tag) {
			pre += mod.word
			s = strings.TrimSpace(s[len(mod.tag):])
		}
	}
	if strings.HasSuffix(s, "$") {
		pre, s = "static "+pre, strings.TrimSuffix(s, "$")
	}
	if strings.HasSuffix(s, "*") {
		pre, s = "abstract "+pre, strings.TrimSuffix(s, "*")
	}
	s = mmTildeRE.ReplaceAllString(s, "<$1>")
	s = regexp.MustCompile(`\s+:\s*`).ReplaceAllString(s, ": ")
	if strings.Contains(s, "(") {
		if m := methodRetRE.FindStringSubmatch(s); m != nil {
			s = m[1] + ": " + m[2]
		}
	} else if m := fieldRE.FindStringSubmatch(s); m != nil && !strings.Contains(s, ":") {
		s = m[1] + m[3] + ": " + m[2]
	}
	return pre + s
}

// relation reads a class relation (Mermaid and PlantUML share the arrows).
func (c *classBuilder) relation(s string, im *Imported, l srcLine) bool {
	m := relRE.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	a, b := c.class(m[1]), c.class(m[5])
	ma, mb := m[2], m[4]
	from, to, kind := a, b, ""
	switch m[3] {
	case "<|--":
		from, to, kind = b, a, "is"
	case "--|>":
		kind = "is"
	case "<|..":
		from, to, kind = b, a, "implements"
	case "..|>":
		kind = "implements"
	case "*--":
		kind = "owns"
	case "--*":
		from, to, kind = b, a, "owns"
	case "o--":
		kind = "holds"
	case "--o":
		from, to, kind = b, a, "holds"
	case "-->":
		kind = "has"
	case "<--":
		from, to, kind = b, a, "has"
	case "..>":
		kind = "uses"
	case "<..":
		from, to, kind = b, a, "uses"
	case "--":
		kind = "link"
	case "..":
		kind = "link"
		im.warn("line %d: a dashed link (..) is drawn solid", l.n)
	}
	near, far := mb, ma // the multiplicity at To, and the one at From
	if to == a {
		near, far = ma, mb
	}
	if far != "" {
		im.warn("line %d: multiplicity %q at %s dropped (si writes the one at the far end)", l.n, far, from)
	}
	near = strings.ReplaceAll(strings.TrimSpace(near), "n", "*")
	if near != "" && !multRE.MatchString(near) {
		im.warn("line %d: multiplicity %q dropped", l.n, near)
		near = ""
	}
	if t := strings.TrimSpace(m[6]); t != "" {
		im.warn("line %d: relation label %q dropped (si draws none)", l.n, t)
	}
	var line string
	switch kind {
	case "is":
		line = from + " is a " + to
	case "implements", "uses":
		line = from + " " + kind + " " + to
	case "link":
		line = from + " -- " + to
	default:
		line = from + " " + kind + " " + to
		if near != "" {
			line = from + " " + kind + " " + near + " " + to
		}
	}
	if near != "" && (kind == "is" || kind == "implements" || kind == "uses" || kind == "link") {
		im.warn("line %d: multiplicity %q dropped (si draws it on has, owns and holds)", l.n, near)
	}
	c.rels = append(c.rels, line)
	return true
}

func (c *classBuilder) lines() []string {
	var out []string
	for _, n := range c.order {
		l := n
		switch k := c.kind[n]; k {
		case "":
		case "interface", "abstract", "enum":
			l = k + " " + n
		default:
			l = "«" + k + "» " + n
		}
		if ms := c.members[n]; len(ms) > 0 {
			l += ": " + strings.Join(ms, ", ")
		}
		out = append(out, l)
	}
	out = append(out, c.rels...)
	for _, p := range c.pkgs {
		if len(p.Nodes) > 0 {
			out = append(out, "package "+p.Name+": "+strings.Join(p.Nodes, ", "))
		}
	}
	return out
}

func mmClass(im *Imported, lines []srcLine) {
	im.Kind = "class"
	c := newClasses()
	open := "" // the class whose { … } block we are in
	ns := -1
	for _, l := range lines {
		s := l.s
		if open != "" {
			switch {
			case s == "}":
				open = ""
			case mmAnnotRE.MatchString(s):
				c.setKind(open, mmAnnotRE.FindStringSubmatch(s)[1])
			default:
				c.members[open] = append(c.members[open], member(s))
			}
			continue
		}
		switch {
		case mmNSRE.MatchString(s):
			c.pkgs = append(c.pkgs, deck.ModelGroup{Name: mmNSRE.FindStringSubmatch(s)[1]})
			ns = len(c.pkgs) - 1
		case s == "}" && ns >= 0:
			ns = -1
		case mmClassRE.MatchString(s):
			m := mmClassRE.FindStringSubmatch(s)
			n := c.class(m[1])
			if ns >= 0 {
				c.pkgs[ns].Nodes = append(c.pkgs[ns].Nodes, n)
			}
			if m[2] == "{" {
				open = n
			}
		case mmAnnotRE.MatchString(s):
			m := mmAnnotRE.FindStringSubmatch(s)
			if m[2] == "" {
				im.dropped(l, "an annotation outside a class")
				continue
			}
			c.setKind(m[2], m[1])
		case c.relation(s, im, l):
		case mmMemberRE.MatchString(s):
			m := mmMemberRE.FindStringSubmatch(s)
			n := c.class(m[1])
			c.members[n] = append(c.members[n], member(m[2]))
		case mmClassDrops.MatchString(s):
			im.dropped(l, "notes, styles and links are not drawn")
		default:
			im.dropped(l, "not a class line si reads")
		}
	}
	im.Lines = c.lines()
}

// ---------- state (Mermaid and PlantUML) ----------

var (
	stArrowRE  = regexp.MustCompile(`^(\S+|"[^"]+")\s*-[\w\[\]#,]*-?>\s*(\S+|"[^"]+")\s*(?::\s*(.*))?$`)
	stAliasRE  = regexp.MustCompile(`^state\s+"([^"]+)"\s+as\s+(\w+)\s*(<<\w+>>)?\s*(\{)?$`)
	stAlias2RE = regexp.MustCompile(`^state\s+(\w+)\s+as\s+"([^"]+)"\s*(<<\w+>>)?\s*(\{)?$`)
	stDeclRE   = regexp.MustCompile(`^state\s+(\w+)\s*(<<\w+>>)?\s*(\{)?$`)
	stDescRE   = regexp.MustCompile(`^(\w+)\s*:\s*(.+)$`)
	stDropRE   = regexp.MustCompile(`(?i)^(direction|hide|skinparam|classDef|class|scale|!)\b`)
)

// stateImport reads Mermaid's stateDiagram and PlantUML's state diagrams.
func mmState(im *Imported, lines []srcLine, plant bool) {
	im.Kind = "state"
	g := newFlowGraph()
	choice := map[string]bool{}
	acts := map[string][]string{}
	inner := map[string][]deck.ModelEdge{}
	var comps []string // open composites
	note := false
	decl := func(id, label, stereo string, open bool) {
		g.node(id, label, "")
		switch strings.ToLower(strings.Trim(stereo, "<>")) {
		case "choice":
			choice[id] = true
		case "fork", "join":
			g.shape[id] = "bar"
		case "":
		default:
			im.warn("state %s: <<%s>> is drawn as a plain state", id, strings.Trim(stereo, "<>"))
		}
		if open {
			if len(comps) > 0 {
				im.warn("composite state %s inside %s: drawn as its own composite", id, comps[len(comps)-1])
			}
			g.groups = append(g.groups, deck.ModelGroup{Name: id})
			comps = append(comps, id)
		}
	}
	for _, l := range lines {
		s := l.s
		if note {
			note = !strings.EqualFold(s, "end note")
			continue
		}
		switch {
		case strings.HasPrefix(strings.ToLower(s), "note "):
			im.dropped(l, "notes are not drawn")
			note = !strings.Contains(s, ":")
		case plant && strings.HasPrefix(strings.ToLower(s), "title "):
			im.Title = strings.TrimSpace(s[6:])
		case s == "}":
			if len(comps) > 0 {
				comps = comps[:len(comps)-1]
			}
		case s == "--" || s == "||":
			im.dropped(l, "concurrent regions are not drawn")
		case stAliasRE.MatchString(s):
			m := stAliasRE.FindStringSubmatch(s)
			decl(m[2], m[1], m[3], m[4] == "{")
		case stAlias2RE.MatchString(s):
			m := stAlias2RE.FindStringSubmatch(s)
			decl(m[1], m[2], m[3], m[4] == "{")
		case stDeclRE.MatchString(s):
			m := stDeclRE.FindStringSubmatch(s)
			decl(m[1], "", m[2], m[3] == "{")
		case stArrowRE.MatchString(s):
			m := stArrowRE.FindStringSubmatch(s)
			from, to := unquote(m[1]), unquote(m[2])
			for _, n := range []string{from, to} {
				if n != "[*]" {
					g.node(n, "", "")
				}
			}
			e := deck.ModelEdge{From: from, To: to, Label: strings.TrimSpace(m[3])}
			if len(comps) > 0 {
				c := comps[len(comps)-1]
				inner[c] = append(inner[c], e)
				continue
			}
			g.edges = append(g.edges, e)
		case stDropRE.MatchString(s):
			im.dropped(l, "looks and layout are si's")
		case stDescRE.MatchString(s):
			m := stDescRE.FindStringSubmatch(s)
			if a := actionRE.FindStringSubmatch(strings.TrimSpace(m[2])); a != nil {
				g.node(m[1], "", "")
				acts[m[1]] = append(acts[m[1]], strings.ToLower(a[1])+" / "+strings.TrimSpace(a[2]))
				continue
			}
			im.dropped(l, "si writes a state's entry / exit / do actions, not its description")
		default:
			im.dropped(l, "not a state line si reads")
		}
	}
	im.Lines = g.stateLines(im, inner, acts, choice)
}

// ---------- er (Mermaid and PlantUML) ----------

var (
	mmEntRE  = regexp.MustCompile(`^("[^"]+"|[\w-]+)(?:\["[^"]*"\])?\s*\{$`)
	mmAttrRE = regexp.MustCompile(`^([\w\-\[\]\(\),]+)\s+(\*?[\w-]+)((?:\s*(?:PK|FK|UK)\s*,?)*)\s*(".*")?$`)
	puEntRE  = regexp.MustCompile(`^entity\s+("[^"]+"|[\w-]+)(?:\s+as\s+(\w+))?\s*(?:<<\w+>>)?\s*\{$`)
	puAttrRE = regexp.MustCompile(`^\*?\s*([\w-]+)\s*(?::\s*([^<]+?))?\s*((?:<<\w+>>\s*)*)$`)
)

func mmER(im *Imported, lines []srcLine, plant bool) {
	im.Kind = "er"
	var order []string
	attrs := map[string][]string{}
	alias := map[string]string{}
	ent := func(raw string) string {
		if a, ok := alias[raw]; ok {
			raw = a
		}
		n := erName(raw, im)
		if _, ok := attrs[n]; !ok {
			order = append(order, n)
			attrs[n] = nil
		}
		return n
	}
	var rels []string
	open := ""
	for _, l := range lines {
		s := l.s
		if open != "" {
			if s == "}" {
				open = ""
				continue
			}
			if plant {
				if s == "--" || s == ".." || s == "==" || s == "__" {
					continue
				}
				m := puAttrRE.FindStringSubmatch(s)
				if m == nil {
					im.dropped(l, "not an attribute si reads")
					continue
				}
				a := m[1]
				if t := strings.TrimSpace(m[2]); t != "" {
					a += ": " + t
				}
				for _, k := range regexp.MustCompile(`<<(\w+)>>`).FindAllStringSubmatch(m[3], -1) {
					if keyWords[strings.ToUpper(k[1])] {
						a += " " + strings.ToUpper(k[1])
					} else {
						im.warn("line %d: <<%s>> dropped", l.n, k[1])
					}
				}
				attrs[open] = append(attrs[open], a)
				continue
			}
			m := mmAttrRE.FindStringSubmatch(s)
			if m == nil {
				im.dropped(l, "not an attribute si reads")
				continue
			}
			a := strings.TrimPrefix(m[2], "*") + ": " + m[1]
			for _, k := range strings.FieldsFunc(m[3], func(r rune) bool { return r == ',' || r == ' ' }) {
				a += " " + k
			}
			if m[4] != "" {
				im.warn("line %d: comment %s dropped", l.n, m[4])
			}
			attrs[open] = append(attrs[open], a)
			continue
		}
		switch {
		case plant && strings.HasPrefix(strings.ToLower(s), "title "):
			im.Title = strings.TrimSpace(s[6:])
		case plant && puEntRE.MatchString(s):
			m := puEntRE.FindStringSubmatch(s)
			name := unquote(m[1])
			if m[2] != "" {
				alias[m[2]] = name
			}
			open = ent(name)
		case !plant && mmEntRE.MatchString(s):
			open = ent(unquote(mmEntRE.FindStringSubmatch(s)[1]))
		default:
			s = regexp.MustCompile(`-(?:up|down|left|right|u|d|l|r)-`).ReplaceAllString(s, "--")
			if r, ok := erRel(s, ent, im); ok {
				rels = append(rels, r)
				continue
			}
			im.dropped(l, "not an entity or a relation si reads")
		}
	}
	for _, n := range order {
		im.Lines = append(im.Lines, strings.TrimSpace(n+": "+strings.Join(attrs[n], ", ")))
	}
	im.Lines = append(im.Lines, rels...)
}
