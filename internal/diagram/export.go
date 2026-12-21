package diagram

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// writer writes one fence's model as Mermaid (plant false) or PlantUML.
type writer struct {
	kind, title string
	attrs       map[string]string
	plant       bool
	lines       []string
	warns       []string
	x           ids
}

func (w *writer) add(format string, a ...any) { w.lines = append(w.lines, fmt.Sprintf(format, a...)) }

func (w *writer) warn(format string, a ...any) {
	s := fmt.Sprintf(format, a...)
	for _, x := range w.warns {
		if x == s {
			return
		}
	}
	w.warns = append(w.warns, s)
}

func (w *writer) format() string { return map[bool]string{true: "PlantUML", false: "Mermaid"}[w.plant] }

func (w *writer) write(m *deck.DiagramModel) {
	if w.plant {
		w.add("@startuml")
		if w.title != "" {
			w.add("title %s", w.title)
		}
	} else if w.title != "" {
		w.add("---")
		w.add("title: %s", w.title)
		w.add("---")
	}
	switch w.kind {
	case "flowchart", "activity":
		if w.plant {
			w.flowPlant(m)
		} else {
			w.flowMermaid(m)
		}
	case "sequence":
		w.sequence(m)
	case "class":
		w.class(m)
	case "state":
		w.state(m)
	case "usecase":
		if w.plant {
			w.usecasePlant(m)
		} else {
			w.usecaseMermaid(m)
		}
	case "er":
		w.er(m)
	}
	if len(m.Steps) > 0 {
		w.warn("build steps are not written (%s has none): %s", w.format(), strings.Join(m.Steps, "; "))
	}
	if w.plant {
		w.add("@enduml")
	}
}

// mmLabel quotes a Mermaid label.
func mmLabel(s string) string { return `"` + strings.ReplaceAll(s, `"`, "#quot;") + `"` }

// pq quotes a PlantUML name when it is not one word.
func pq(s string) string {
	if nonWord.MatchString(s) {
		return `"` + strings.ReplaceAll(s, `"`, "'") + `"`
	}
	return s
}

// ---------- flowchart, activity ----------

var mmShapes = map[string][2]string{
	"box": {"[", "]"}, "decision": {"{", "}"}, "terminal": {"([", "])"}, "io": {"[/", "/]"}, "db": {"[(", ")]"},
	"sub": {"[[", "]]"}, "prep": {"{{", "}}"}, "manual": {`[\`, "/]"},
}

// mmNewShapes are drawn with Mermaid 11's @{ shape: … } syntax.
var mmNewShapes = map[string]string{"doc": "doc", "delay": "delay", "note": "comment"}

func barID(n string) string { return "bar" + n[4:] }

func (w *writer) flowMermaid(m *deck.DiagramModel) {
	dir := "LR"
	if w.attrs["direction"] == "down" {
		dir = "TD"
	}
	w.add("flowchart %s", dir)
	if w.kind == "activity" {
		w.warn("Mermaid has no activity diagram: written as a flowchart (Start and End as rounded boxes, fork and join as fork bars)")
	}
	id := func(n string) string {
		if deck.IsBar(n) {
			return barID(n)
		}
		return w.x.id(n)
	}
	for _, n := range m.Nodes {
		switch {
		case n.Shape == "bar":
			w.add("  %s@{ shape: fork }", id(n.Name))
		case mmNewShapes[n.Shape] != "":
			w.add("  %s@{ shape: %s, label: %s }", id(n.Name), mmNewShapes[n.Shape], mmLabel(n.Name))
		default:
			b := mmShapes[n.Shape]
			if b[0] == "" {
				b = mmShapes["box"]
			}
			w.add("  %s%s%s%s", id(n.Name), b[0], mmLabel(n.Name), b[1])
		}
	}
	inLane := map[string]bool{}
	for i, l := range m.Lanes {
		w.add("  subgraph lane%d[%s]", i+1, mmLabel(l))
		for _, n := range m.Nodes {
			if n.Lane == i {
				w.add("    %s", id(n.Name))
				inLane[n.Name] = true
			}
		}
		w.add("  end")
	}
	for i, g := range m.Groups {
		clash := false
		for _, n := range g.Nodes {
			clash = clash || inLane[n]
		}
		if clash {
			w.warn("group %s is not written: Mermaid puts a box in one subgraph, and its boxes are in lanes", g.Name)
			continue
		}
		w.add("  subgraph group%d[%s]", i+1, mmLabel(g.Name))
		for _, n := range g.Nodes {
			w.add("    %s", id(n))
		}
		w.add("  end")
	}
	for _, e := range m.Edges {
		arrow := map[string]string{"dash": "-.->", "thick": "==>", "both": "<-->"}[e.Style]
		if arrow == "" {
			arrow = "-->"
		}
		if e.Label != "" {
			arrow += "|" + strings.ReplaceAll(e.Label, "|", "/") + "|"
		}
		w.add("  %s %s %s", id(e.From), arrow, id(e.To))
	}
}

// flowPlant writes PlantUML's activity graph syntax ((*) --> "A"), the one
// that takes any arrows; Start and End become the start and end dots.
func (w *writer) flowPlant(m *deck.DiagramModel) {
	used := map[string]bool{}
	for _, e := range m.Edges {
		used[e.From], used[e.To] = true, true
	}
	var shapes []string
	for _, n := range m.Nodes {
		switch n.Shape {
		case "box", "decision", "terminal", "bar":
		default:
			shapes = append(shapes, n.Name+" ("+n.Shape+")")
		}
		if !used[n.Name] {
			w.warn("%s is not written: PlantUML's activity graph has no box without an arrow", n.Name)
		}
	}
	if len(shapes) > 0 {
		w.warn("shapes are drawn as plain activities: %s", strings.Join(shapes, ", "))
	}
	if len(m.Lanes) > 0 {
		w.warn("lanes are not written: %s", strings.Join(m.Lanes, ", "))
	}
	for _, g := range m.Groups {
		w.warn("group %s is not written", g.Name)
	}
	ref := func(n string, from bool) string {
		switch {
		case deck.IsBar(n):
			return "===B" + n[4:] + "==="
		case from && strings.EqualFold(n, "start"), !from && strings.EqualFold(n, "end"):
			return "(*)"
		}
		return `"` + strings.ReplaceAll(n, `"`, "'") + `"`
	}
	for _, e := range m.Edges {
		if e.Style != "" {
			w.warn("arrow styles (dashed, thick, both ways) are drawn as plain arrows")
		}
		arrow := "-->"
		if e.Label != "" {
			arrow = "-->[" + strings.ReplaceAll(e.Label, "]", ")") + "]"
		}
		w.add("%s %s %s", ref(e.From, true), arrow, ref(e.To, false))
	}
}

// ---------- sequence ----------

func (w *writer) sequence(m *deck.DiagramModel) {
	if !w.plant {
		w.add("sequenceDiagram")
	}
	if _, ok := w.attrs["numbers"]; ok {
		w.add("autonumber")
	}
	id := func(n string) string {
		if w.plant {
			return pq(n)
		}
		return w.x.id(n)
	}
	decl := func(n deck.ModelNode, create bool) {
		kw := n.Shape
		if kw == "" {
			kw = "participant"
		}
		if !w.plant && kw != "actor" && kw != "participant" {
			w.warn("Mermaid draws no %s icon: %s is a participant", kw, n.Name)
			kw = "participant"
		}
		pre := ""
		if create {
			pre = "create "
		}
		switch {
		case w.plant:
			w.add("%s%s %s", pre, kw, pq(n.Name))
		case id(n.Name) != n.Name:
			w.add("  %s%s %s as %s", pre, kw, id(n.Name), n.Name)
		default:
			w.add("  %s%s %s", pre, kw, n.Name)
		}
	}
	created := map[string]deck.ModelNode{}
	for _, n := range m.Nodes {
		if n.Created {
			created[n.Name] = n
			continue
		}
		decl(n, false)
	}
	ind := "  "
	if w.plant {
		ind = ""
	}
	var stack []string
	for _, it := range m.Msgs {
		switch it.Kind {
		case "msg":
			for _, p := range []string{it.From, it.To} {
				if n, ok := created[p]; ok {
					decl(n, true)
					delete(created, p)
				}
			}
			text := it.Text
			if it.Badge != "" {
				text += " · " + it.Badge
			}
			var arrow string
			switch {
			case it.Reply && w.plant:
				arrow = "-->"
			case it.Reply:
				arrow = "-->>"
			case it.Async && w.plant:
				arrow = "->>"
			case it.Async:
				arrow = "-)"
			case w.plant:
				arrow = "->"
			default:
				arrow = "->>"
			}
			if w.plant {
				l := fmt.Sprintf("%s %s %s", id(it.From), arrow, id(it.To))
				if text != "" {
					l += " : " + text
				}
				w.add("%s", l)
			} else {
				w.add("%s%s%s%s: %s", ind, id(it.From), arrow, id(it.To), text)
			}
		case "note":
			if w.plant {
				w.add("note over %s : %s", id(it.From), it.Text)
			} else {
				w.add("%sNote over %s: %s", ind, id(it.From), it.Text)
			}
		case "destroy":
			w.add("%sdestroy %s", ind, id(it.From))
		case "open":
			stack = append(stack, it.Op)
			w.add("%s%s %s", ind, it.Op, it.Text)
		case "else":
			kw := "else"
			if !w.plant && len(stack) > 0 {
				kw = map[string]string{"par": "and", "critical": "option"}[stack[len(stack)-1]]
				if kw == "" {
					kw = "else"
				}
			}
			w.add("%s%s %s", ind, kw, it.Text)
		case "end":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			w.add("%send", ind)
		}
	}
	for i := range w.lines {
		w.lines[i] = strings.TrimRight(w.lines[i], " ")
	}
}

// ---------- class ----------

var (
	mmGenericRE = regexp.MustCompile(`<([^<>]*)>`)
	retRE       = regexp.MustCompile(`\)\s*:\s*(.+)$`)
)

// member writes an si member (static / abstract first, name: Type,
// method(): Type) in Mermaid's or PlantUML's way.
func (w *writer) member(s string) string {
	static, abstract := strings.HasPrefix(s, "static "), strings.HasPrefix(s, "abstract ")
	s = strings.TrimPrefix(strings.TrimPrefix(s, "static "), "abstract ")
	if w.plant {
		switch {
		case static:
			return "{static} " + s
		case abstract:
			return "{abstract} " + s
		}
		return s
	}
	s = retRE.ReplaceAllString(s, ") $1")
	s = mmGenericRE.ReplaceAllString(s, "~$1~")
	if static {
		s += "$"
	}
	if abstract {
		s += "*"
	}
	return s
}

func (w *writer) className(n string) string {
	if w.plant {
		return n
	}
	return mmGenericRE.ReplaceAllString(n, "~$1~")
}

func (w *writer) class(m *deck.DiagramModel) {
	if !w.plant {
		w.add("classDiagram")
	}
	pkgOf := map[string]string{}
	for _, g := range m.Groups {
		for _, n := range g.Nodes {
			if p, ok := pkgOf[n]; ok {
				w.warn("%s is in packages %s and %s: written in %s only", n, p, g.Name, p)
				continue
			}
			pkgOf[n] = g.Name
		}
	}
	block := func(n deck.ModelNode, ind string) {
		var head string
		var annot string
		switch {
		case w.plant && n.Kind == "interface":
			head = "interface " + n.Name
		case w.plant && n.Kind == "abstract":
			head = "abstract class " + n.Name
		case w.plant && n.Kind == "enum":
			head = "enum " + n.Name
		case w.plant && n.Kind != "":
			head = "class " + n.Name + " <<" + n.Kind + ">>"
		case w.plant:
			head = "class " + n.Name
		default:
			head = "class " + w.className(n.Name)
			switch n.Kind {
			case "":
			case "enum":
				annot = "<<enumeration>>"
			default:
				annot = "<<" + n.Kind + ">>"
			}
		}
		if len(n.Members) == 0 && annot == "" {
			w.add("%s%s", ind, head)
			return
		}
		w.add("%s%s {", ind, head)
		if annot != "" {
			w.add("%s  %s", ind, annot)
		}
		for _, mb := range n.Members {
			w.add("%s  %s", ind, w.member(mb))
		}
		w.add("%s}", ind)
	}
	ind := "  "
	if w.plant {
		ind = ""
	}
	// a package where its first class was, so the classes keep their order
	written := map[string]bool{}
	for _, n := range m.Nodes {
		p := pkgOf[n.Name]
		if p == "" {
			block(n, ind)
			continue
		}
		if written[p] {
			continue
		}
		written[p] = true
		kw := "namespace"
		if w.plant {
			kw = "package"
		}
		w.add("%s%s %s {", ind, kw, map[bool]string{true: pq(p), false: w.x.id(p)}[w.plant])
		if !w.plant && w.x.id(p) != p {
			w.warn("package %q is written %s (Mermaid namespaces are one word)", p, w.x.id(p))
		}
		for _, c := range m.Nodes {
			if pkgOf[c.Name] == p {
				block(c, ind+"  ")
			}
		}
		w.add("%s}", ind)
	}
	for _, e := range m.Edges {
		mult := ""
		if e.Mult != "" {
			mult = `"` + e.Mult + `" `
		}
		a, b := w.className(e.From), w.className(e.To)
		switch e.Kind {
		case "is":
			w.add("%s%s <|-- %s", ind, b, a)
		case "implements":
			w.add("%s%s <|.. %s", ind, b, a)
		default:
			sym := map[string]string{"owns": "*--", "holds": "o--", "has": "-->", "uses": "..>", "link": "--"}[e.Kind]
			w.add("%s%s %s %s%s", ind, a, sym, mult, b)
		}
	}
}

// ---------- state ----------

func (w *writer) state(m *deck.DiagramModel) {
	if !w.plant {
		w.add("stateDiagram-v2")
	}
	ind := "  "
	if w.plant {
		ind = ""
	}
	id := func(n string) string {
		switch {
		case n == "[*]":
			return n
		case deck.IsBar(n):
			return "bar" + n[4:]
		}
		return w.x.id(strings.TrimSuffix(n, "?"))
	}
	inner := map[string]string{} // state → its composite
	for _, g := range m.Groups {
		for _, n := range g.Nodes {
			inner[n] = g.Name
		}
	}
	decl := func(n, ind string) {
		i := id(n)
		switch {
		case strings.HasSuffix(n, "?") && i+"?" == n:
			w.add("%sstate %s <<choice>>", ind, i)
		case i != n:
			w.add("%sstate %s as %s", ind, quoteOpt(n), i)
		}
	}
	for _, n := range m.Nodes {
		if inner[n.Name] == "" {
			decl(n.Name, ind)
		}
	}
	bars := map[string]bool{}
	for _, e := range m.Edges {
		for _, b := range []string{e.From, e.To} {
			if deck.IsBar(b) && !bars[b] {
				bars[b] = true
				in := 0
				for _, f := range m.Edges {
					if f.To == b {
						in++
					}
				}
				w.add("%sstate %s <<%s>>", ind, id(b), map[bool]string{true: "fork", false: "join"}[in == 1])
			}
		}
	}
	for _, g := range m.Groups {
		head := id(g.Name)
		if head != g.Name {
			w.add("%sstate %s as %s", ind, quoteOpt(g.Name), head)
		}
		w.add("%sstate %s {", ind, head)
		for _, n := range g.Nodes {
			decl(n, ind+"  ")
		}
		for i, n := range g.Nodes {
			from := "[*]"
			if i > 0 {
				from = id(g.Nodes[i-1])
			}
			w.add("%s  %s --> %s", ind, from, id(n))
		}
		w.add("%s}", ind)
	}
	for _, e := range m.Edges {
		label := e.Label
		if e.Guard != "" {
			label = strings.TrimSpace(label + " [" + e.Guard + "]")
		}
		l := fmt.Sprintf("%s%s --> %s", ind, id(e.From), id(e.To))
		if label != "" {
			l += " : " + label
		}
		w.add("%s", l)
	}
	for _, n := range m.Nodes {
		for _, a := range n.Members {
			w.add("%s%s : %s", ind, id(n.Name), a)
		}
	}
}

// ---------- usecase ----------

func (w *writer) usecaseMermaid(m *deck.DiagramModel) {
	w.warn("Mermaid has no use case diagram: written as a flowchart (actors as circles, use cases as rounded boxes, systems as subgraphs)")
	w.add("flowchart LR")
	inSys := map[string]bool{}
	for _, g := range m.Groups {
		for _, n := range g.Nodes {
			inSys[n] = true
		}
	}
	for _, n := range m.Nodes {
		if n.Shape == "actor" {
			w.add("  %s((%s))", w.x.id(n.Name), mmLabel(n.Name))
		} else if !inSys[n.Name] {
			w.add("  %s([%s])", w.x.id(n.Name), mmLabel(n.Name))
		}
	}
	for i, g := range m.Groups {
		w.add("  subgraph system%d[%s]", i+1, mmLabel(g.Name))
		for _, n := range g.Nodes {
			w.add("    %s([%s])", w.x.id(n), mmLabel(n))
		}
		w.add("  end")
	}
	for _, e := range m.Edges {
		if e.Kind == "link" {
			w.add("  %s --- %s", w.x.id(e.From), w.x.id(e.To))
		} else {
			w.add("  %s -.->|%s| %s", w.x.id(e.From), strings.TrimSuffix(e.Kind, "s"), w.x.id(e.To))
		}
	}
}

func (w *writer) usecasePlant(m *deck.DiagramModel) {
	w.add("left to right direction")
	inSys := map[string]bool{}
	for _, g := range m.Groups {
		for _, n := range g.Nodes {
			inSys[n] = true
		}
	}
	uc := func(n, ind string) { w.add("%susecase %s as %s", ind, quoteOpt(n), w.x.id(n)) }
	for _, n := range m.Nodes {
		switch {
		case n.Shape == "actor" && w.x.id(n.Name) == n.Name:
			w.add("actor %s", n.Name)
		case n.Shape == "actor":
			w.add("actor %s as %s", quoteOpt(n.Name), w.x.id(n.Name))
		case !inSys[n.Name]:
			uc(n.Name, "")
		}
	}
	for _, g := range m.Groups {
		w.add("rectangle %s {", quoteOpt(g.Name))
		for _, n := range g.Nodes {
			uc(n, "  ")
		}
		w.add("}")
	}
	for _, e := range m.Edges {
		if e.Kind == "link" {
			w.add("%s --> %s", w.x.id(e.From), w.x.id(e.To))
		} else {
			w.add("%s ..> %s : <<%s>>", w.x.id(e.From), w.x.id(e.To), strings.TrimSuffix(e.Kind, "s"))
		}
	}
}

// ---------- er ----------

var keyWords = map[string]bool{"PK": true, "FK": true, "UK": true}

// erAttr splits an si attribute ("id: int PK FK", "email UK") into its
// name, type and keys.
func erAttr(a string) (name, typ string, keys []string) {
	f := strings.Fields(a)
	for len(f) > 0 && keyWords[strings.ToUpper(f[len(f)-1])] {
		keys = append([]string{strings.ToUpper(f[len(f)-1])}, keys...)
		f = f[:len(f)-1]
	}
	name, typ, _ = strings.Cut(strings.Join(f, " "), ":")
	return strings.TrimSpace(name), strings.TrimSpace(typ), keys
}

func (w *writer) er(m *deck.DiagramModel) {
	if !w.plant {
		w.add("erDiagram")
	}
	ind := "  "
	if w.plant {
		ind = ""
	}
	ent := func(n string) string {
		i := w.x.id(n)
		if i != n {
			w.warn("entity %q is written %s", n, i)
		}
		return i
	}
	word := regexp.MustCompile(`\W+`)
	for _, n := range m.Nodes {
		if w.plant {
			w.add("entity %s {", ent(n.Name))
		} else {
			w.add("  %s {", ent(n.Name))
		}
		for _, a := range n.Members {
			name, typ, keys := erAttr(a)
			if w.plant {
				l := "  "
				for _, k := range keys {
					if k == "PK" {
						l += "* "
					}
				}
				l += name
				if typ != "" {
					l += " : " + typ
				}
				for _, k := range keys {
					l += " <<" + k + ">>"
				}
				w.add("%s", l)
				continue
			}
			if typ == "" {
				typ = "string"
			}
			l := "    " + word.ReplaceAllString(typ, "_") + " " + word.ReplaceAllString(name, "_")
			if len(keys) > 0 {
				l += " " + strings.Join(keys, ", ")
			}
			w.add("%s", l)
		}
		w.add("%s}", ind)
	}
	for _, e := range m.Edges {
		label := mmLabel(e.Label)
		if w.plant {
			label = e.Label
		}
		w.add("%s%s %s--%s %s : %s", ind, ent(e.From), leftCrow[e.MultFrom], rightCrow[e.Mult], ent(e.To), label)
	}
}
