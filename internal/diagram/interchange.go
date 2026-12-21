package diagram

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/codeshow"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Diagram interchange (RULES §43, "Mermaid, PlantUML and SQL"): Import
// turns a Mermaid (.mmd), PlantUML (.puml) or SQL (.sql) file into an si
// diagram fence; Export writes a page's UML fences as Mermaid or PlantUML,
// read through deck.ParseDiagram's model. What a format cannot say is
// dropped with a warning that names it, never silently.

// Imported is an si diagram fence read from another format.
type Imported struct {
	Kind, Title string
	Opts        []string // fence options after the kind (direction=down, numbers)
	Lines       []string
	Warnings    []string
}

// Fence is the fenced block: ```kind opts … ```.
func (im *Imported) Fence() string {
	head := "```" + im.Kind
	for _, o := range im.Opts {
		head += " " + o
	}
	if im.Title != "" {
		head += " title=" + quoteOpt(im.Title)
	}
	return head + "\n" + strings.Join(im.Lines, "\n") + "\n```\n"
}

// Page is a type: diagram page holding the fence.
func (im *Imported) Page(fallback string) string {
	t := im.Title
	if t == "" {
		t = fallback
	}
	return "---\ntype: diagram\ntitle: " + t + "\n---\n\n" + im.Fence()
}

func quoteOpt(s string) string { return `"` + strings.ReplaceAll(s, `"`, "'") + `"` }

func (im *Imported) warn(format string, a ...any) {
	w := fmt.Sprintf(format, a...)
	for _, x := range im.Warnings {
		if x == w {
			return
		}
	}
	im.Warnings = append(im.Warnings, w)
}

// Import reads a Mermaid (.mmd, .mermaid), PlantUML (.puml, .plantuml,
// .pu, .uml) or SQL (.sql) file into an si diagram fence.
func Import(name string, data []byte) (*Imported, error) {
	src := strings.ReplaceAll(string(data), "\r\n", "\n")
	var im *Imported
	var err error
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mmd", ".mermaid":
		im, err = fromMermaid(src)
	case ".puml", ".plantuml", ".pu", ".uml", ".iuml", ".wsd":
		im, err = fromPlantUML(src)
	case ".sql":
		im, err = fromSQL(src)
	default:
		return nil, fmt.Errorf("%s: unknown format (use .mmd, .puml or .sql)", name)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(im.Lines) == 0 {
		return nil, fmt.Errorf("%s: nothing to draw", name)
	}
	return im, nil
}

// Exported is one fence of a page written in another format.
type Exported struct {
	N    int    // the fence's number on the page, from 1
	Kind string // its si kind
	Text string
}

// ExportFormats are the formats Export writes, by file extension.
var ExportFormats = map[string]string{"mermaid": ".mmd", "plantuml": ".puml"}

// Export writes every UML diagram fence of a page (flowchart, activity,
// class, sequence, state, usecase, er) as Mermaid or PlantUML. Warnings name
// the fence and what its format cannot say.
func Export(src, format string) ([]Exported, []string, error) {
	if ExportFormats[format] == "" {
		return nil, nil, fmt.Errorf("unknown format %q (mermaid or plantuml)", format)
	}
	var out []Exported
	var warns []string
	for i, f := range Fences(src) {
		n := i + 1
		info := strings.TrimLeft(strings.TrimSpace(f.Info), "`~")
		_, attrs := codeshow.Info(info)
		d, probs := deck.ParseDiagram(f.Lang, attrs, f.Body)
		for _, p := range probs {
			warns = append(warns, fmt.Sprintf("diagram %d (%s): %s", n, f.Lang, p))
		}
		if d.Model == nil {
			warns = append(warns, fmt.Sprintf("diagram %d (%s): not written: %s", n, f.Lang, map[bool]string{true: "nothing to draw", false: "only the UML kinds (flowchart, activity, class, sequence, state, usecase, er) are written"}[umlKind(f.Lang)]))
			continue
		}
		w := &writer{kind: f.Lang, title: attrs["title"], attrs: attrs, plant: format == "plantuml"}
		w.write(d.Model)
		for _, x := range w.warns {
			warns = append(warns, fmt.Sprintf("diagram %d (%s): %s", n, f.Lang, x))
		}
		out = append(out, Exported{N: n, Kind: f.Lang, Text: strings.Join(w.lines, "\n") + "\n"})
	}
	return out, warns, nil
}

func umlKind(k string) bool {
	switch k {
	case "flowchart", "activity", "class", "sequence", "state", "usecase", "er":
		return true
	}
	return false
}

// ---------- shared by the importers ----------

// flowGraph is a flowchart, activity or state machine read from another
// format, by id, before it is written as si lines.
type flowGraph struct {
	order  []string          // ids, first seen first
	label  map[string]string // id → name
	shape  map[string]string // id → si shape (flowchart) or bar
	edges  []deck.ModelEdge  // From, To ids
	groups []deck.ModelGroup // member ids
	lane   map[string]string // id → lane name
	lanes  []string
}

func newFlowGraph() *flowGraph {
	return &flowGraph{label: map[string]string{}, shape: map[string]string{}, lane: map[string]string{}}
}

// node notes id (and its label and shape, when given).
func (g *flowGraph) node(id, label, shape string) string {
	if _, ok := g.label[id]; !ok {
		g.order = append(g.order, id)
		g.label[id] = id
	}
	if label != "" {
		g.label[id] = label
	}
	if shape != "" {
		g.shape[id] = shape
	}
	return id
}

func (g *flowGraph) name(id string) string {
	if n, ok := g.label[id]; ok {
		return n
	}
	return id
}

// inferredShape is the shape si gives a box from its name alone.
func inferredShape(name string) string {
	switch strings.ToLower(name) {
	case "start", "end", "done", "stop":
		return "terminal"
	}
	if strings.HasSuffix(name, "?") {
		return "decision"
	}
	return "box"
}

// barLines turns the edges through fork/join bars into si fork and join
// lines (one way in: fork; one way out: join); the other edges are kept.
// name maps an id to what si calls it.
func barLines(edges []deck.ModelEdge, isBar func(string) bool, name func(string) string, warn func(string, ...any)) (lines []string, rest []deck.ModelEdge, at []int) {
	ins, outs := map[string][]string{}, map[string][]string{}
	var bars []string
	first := map[string]int{}
	for i, e := range edges {
		for _, b := range []string{e.From, e.To} {
			if isBar(b) {
				if _, ok := first[b]; !ok {
					first[b] = i
					bars = append(bars, b)
				}
			}
		}
		switch {
		case isBar(e.To):
			ins[e.To] = append(ins[e.To], name(e.From))
		case isBar(e.From):
			outs[e.From] = append(outs[e.From], name(e.To))
		default:
			rest = append(rest, e)
		}
	}
	for _, b := range bars {
		in, out := ins[b], outs[b]
		switch {
		case len(in) == 1 && len(out) > 0:
			lines = append(lines, "fork "+in[0]+" → "+strings.Join(out, ", "))
		case len(out) == 1 && len(in) > 0:
			lines = append(lines, "join "+strings.Join(in, ", ")+" → "+out[0])
		default:
			warn("a fork/join bar with %d ways in and %d out: drawn as plain arrows", len(in), len(out))
			for _, a := range in {
				for _, c := range out {
					lines = append(lines, a+" → "+c)
				}
			}
		}
		at = append(at, first[b])
	}
	return lines, rest, at
}

// flowLines writes g as si flowchart / activity lines: shapes si cannot
// tell from the name, lone boxes, the arrows (fork and join through bars),
// lanes, groups.
func (g *flowGraph) flowLines(im *Imported) []string {
	var out []string
	used := map[string]bool{}
	for _, e := range g.edges {
		used[e.From], used[e.To] = true, true
	}
	inGroup := map[string]bool{}
	for _, gr := range g.groups {
		for _, n := range gr.Nodes {
			inGroup[n] = true
		}
	}
	decl := func(id string, always bool) {
		name, sh := g.name(id), g.shape[id]
		if sh == "" {
			sh = inferredShape(name)
		}
		switch {
		case sh != inferredShape(name):
			out = append(out, name+" · "+sh)
		case always || (!used[id] && !inGroup[id]):
			out = append(out, name)
		}
	}
	// si puts a box in the lane it is first named under: name every box
	// under its lane first, then the arrows
	for _, lane := range append([]string{""}, g.lanes...) {
		if lane != "" {
			out = append(out, "## "+lane)
		}
		for _, id := range g.order {
			if g.shape[id] != "bar" && g.lane[id] == lane {
				decl(id, lane != "")
			}
		}
	}
	bars, rest, _ := barLines(g.edges, func(id string) bool { return g.shape[id] == "bar" }, g.name, im.warn)
	for _, e := range rest {
		arrow := map[string]string{"dash": "-->", "thick": "==>", "both": "↔"}[e.Style]
		if arrow == "" {
			arrow = "→"
		}
		l := g.name(e.From) + " " + arrow + " " + g.name(e.To)
		if e.Label != "" {
			l += ": " + e.Label
		}
		out = append(out, l)
	}
	out = append(out, bars...)
	for _, gr := range g.groups {
		var names []string
		for _, id := range gr.Nodes {
			names = append(names, g.name(id))
		}
		if len(names) > 0 {
			out = append(out, "group "+gr.Name+": "+strings.Join(names, ", "))
		}
	}
	return out
}

// stateLines writes g as si state lines: composites (Groups; a composite
// whose inner states are not one straight chain is drawn without its box),
// the transitions ("[*]" the start and end; a label "event [guard]"), fork
// and join, then actions (acts: id → actions).
func (g *flowGraph) stateLines(im *Imported, inner map[string][]deck.ModelEdge, acts map[string][]string, choice map[string]bool) []string {
	name := func(id string) string {
		if id == "[*]" {
			return id
		}
		n := g.name(id)
		if choice[id] && !strings.HasSuffix(n, "?") {
			n += "?"
		}
		return n
	}
	var out []string
	edges := append([]deck.ModelEdge(nil), g.edges...)
	for _, gr := range g.groups {
		in := inner[gr.Name]
		start := ""
		next := map[string]string{}
		chain := true
		for _, e := range in {
			switch {
			case e.From == "[*]":
				start = e.To
			case e.To == "[*]":
			case next[e.From] != "" || e.Label != "":
				chain = false
			default:
				next[e.From] = e.To
			}
		}
		var path []string
		seen := map[string]bool{}
		for at := start; at != "" && !seen[at]; at = next[at] {
			seen[at] = true
			path = append(path, name(at))
		}
		if chain && start != "" && len(path) == len(next)+1 && len(path) > 0 {
			out = append(out, "state "+g.name(gr.Name)+": "+strings.Join(path, " → "))
			continue
		}
		im.warn("composite state %s is not one straight chain: its states are drawn without the box around them", g.name(gr.Name))
		for _, e := range in {
			if e.From != "[*]" && e.To != "[*]" {
				edges = append(edges, e)
			}
		}
	}
	bars, rest, _ := barLines(edges, func(id string) bool { return g.shape[id] == "bar" }, name, im.warn)
	for _, e := range rest {
		l := name(e.From) + " → " + name(e.To)
		ev, guard := splitGuard(e.Label)
		if choice[e.From] && guard == "" && ev != "" {
			ev, guard = "", ev
		}
		if ev != "" {
			l += " on " + ev
		}
		if guard != "" {
			l += ": " + guard
		}
		out = append(out, l)
	}
	out = append(out, bars...)
	for _, id := range g.order {
		for _, a := range acts[id] {
			out = append(out, name(id)+": "+a)
		}
	}
	return out
}

var guardRE = regexp.MustCompile(`^(.*?)\s*\[([^\]]*)\]\s*$`)

// splitGuard reads "event [guard]".
func splitGuard(label string) (ev, guard string) {
	label = strings.TrimSpace(label)
	if m := guardRE.FindStringSubmatch(label); m != nil {
		return strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
	}
	return label, ""
}

// actionRE is a state's action (entry / exit / do).
var actionRE = regexp.MustCompile(`(?i)^(entry|exit|do)\s*/\s*(.+)$`)

// ---------- ids ----------

var nonWord = regexp.MustCompile(`\W+`)

// ids gives every name a word id for formats that need one.
type ids struct {
	of   map[string]string
	used map[string]bool
}

func (x *ids) id(name string) string {
	if x.of == nil {
		x.of, x.used = map[string]string{}, map[string]bool{}
	}
	if id, ok := x.of[name]; ok {
		return id
	}
	base := strings.Trim(nonWord.ReplaceAllString(name, "_"), "_")
	if base == "" || (base[0] >= '0' && base[0] <= '9') {
		base = "n" + base
	}
	id := base
	for k := 2; x.used[strings.ToLower(id)]; k++ {
		id = fmt.Sprintf("%s_%d", base, k)
	}
	x.of[name], x.used[strings.ToLower(id)] = id, true
	return id
}

// unquote strips one pair of double quotes.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}
	return s
}

// crow's feet, shared by Mermaid erDiagram and PlantUML's IE notation
var (
	crowRE    = regexp.MustCompile(`^("[^"]+"|[\w-]+)\s+(\|o|\|\||\}o|\}\||o\||o\{|\|\{)(--|\.\.|-[a-z]*-)(\|o|\|\||\}o|\}\||o\||o\{|\|\{)\s+("[^"]+"|[\w-]+)\s*(?::\s*(.*))?$`)
	crowMult  = map[string]string{"||": "1", "|o": "0..1", "o|": "0..1", "}o": "*", "o{": "*", "}|": "1..*", "|{": "1..*"}
	leftCrow  = map[string]string{"1": "||", "0..1": "|o", "*": "}o", "0..*": "}o", "1..*": "}|"}
	rightCrow = map[string]string{"1": "||", "0..1": "o|", "*": "o{", "0..*": "o{", "1..*": "|{"}
)

// erRel reads `A ||--o{ B : label` into an si relation line.
func erRel(l string, ent func(string) string, im *Imported) (string, bool) {
	m := crowRE.FindStringSubmatch(l)
	if m == nil {
		return "", false
	}
	if m[3] == ".." {
		im.warn("non-identifying relations (..) are drawn as solid lines")
	}
	out := ent(unquote(m[1])) + " " + crowMult[m[2]] + " -- " + crowMult[m[4]] + " " + ent(unquote(m[5]))
	if t := unquote(m[6]); t != "" {
		out += ": " + t
	}
	return out, true
}

// erName makes a name si's er lines accept (letters, digits, _ and spaces).
func erName(s string, im *Imported) string {
	n := regexp.MustCompile(`[^\w ]+`).ReplaceAllString(strings.TrimSpace(s), "_")
	if n == "" || (n[0] >= '0' && n[0] <= '9') {
		n = "_" + n
	}
	if n != s {
		im.warn("entity %q is written %s", s, n)
	}
	return n
}
