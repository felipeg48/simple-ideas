// Package diagram edits the diagram fences (```flowchart, ```class,
// ```sequence, ```state, ```usecase, ```er and the delivery diagrams) as
// text, for the Studio's Diagram view: every op rewrites lines of the fence
// body, so the text stays the source and Undo works as for any edit.
package diagram

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Fence is one diagram fence in a Markdown text: lines Start (the opening
// line) to End (the closing line), 0-based.
type Fence struct {
	Start, End int
	Info, Lang string
	Body       string
}

var fenceRE = regexp.MustCompile("^\\s*(```+|~~~+)\\s*([\\w-]*)(.*)$")

// FenceAt finds the diagram fence holding a 1-based line; on a type: diagram
// page with the cursor outside every fence, its first diagram fence.
func FenceAt(src string, line int) (Fence, bool) {
	fs := Fences(src)
	for _, f := range fs {
		if line-1 >= f.Start && line-1 <= f.End {
			return f, true
		}
	}
	if len(fs) > 0 && line <= 0 {
		return fs[0], true
	}
	return Fence{}, false
}

// Fences are the diagram fences of a Markdown text, in order.
func Fences(src string) []Fence {
	lines := strings.Split(src, "\n")
	var out []Fence
	for i := 0; i < len(lines); i++ {
		m := fenceRE.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		end := len(lines)
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimSpace(lines[j]) == m[1] {
				end = j
				break
			}
		}
		lang := strings.ToLower(m[2])
		if deck.IsDiagramKind(lang) {
			out = append(out, Fence{Start: i, End: end, Info: lines[i], Lang: lang, Body: strings.Join(lines[i+1:min(end, len(lines))], "\n")})
		}
		i = end
	}
	return out
}

// Replace puts a new opening line and body in place of f's in src.
func (f Fence) Replace(src, info, body string) string {
	lines := strings.Split(src, "\n")
	out := append([]string{}, lines[:f.Start]...)
	out = append(out, info)
	if body != "" {
		out = append(out, strings.Split(body, "\n")...)
	}
	if f.End < len(lines) {
		out = append(out, lines[f.End:]...)
	}
	return strings.Join(out, "\n")
}

// Op is one edit from the Diagram view.
type Op struct {
	Kind  string  `json:"kind"`            // add, connect, rename, delete, shape, line, option, place, tidy
	Name  string  `json:"name,omitempty"`  // the element (a box, class, party, case, entity)
	To    string  `json:"to,omitempty"`    // connect: the other end; rename: the new name
	Shape string  `json:"shape,omitempty"` // add, shape: a shape or kind word (db, decision, actor, interface …)
	Text  string  `json:"text,omitempty"`  // line: the new text ("" deletes it); add: a label
	Line  int     `json:"line,omitempty"`  // line: 0-based line of the body
	Field string  `json:"field,omitempty"` // option: the fence option (title, direction, numbers, steps)
	Value string  `json:"value,omitempty"` // option: its value ("" removes it); place: "col,row" ("" removes the box's at)
	X     float64 `json:"x,omitempty"`     // place without a value: where the box's centre was dropped (the Studio turns it into a cell)
	Y     float64 `json:"y,omitempty"`
}

// word matches name as a whole name (not inside a longer one).
func word(name string) *regexp.Regexp {
	return regexp.MustCompile(`(^|[^\w?])` + regexp.QuoteMeta(name) + `($|[^\w?])`)
}

// Lines are the body lines (0-based) that name an element.
func Lines(body, name string) []int {
	if strings.TrimSpace(name) == "" {
		return nil
	}
	re := word(name)
	var out []int
	for i, l := range strings.Split(body, "\n") {
		if re.MatchString(l) {
			out = append(out, i)
		}
	}
	return out
}

// Names are the names already in the body, to make a new one unique.
func unique(body, base string) string {
	name := base
	for n := 2; len(Lines(body, name)) > 0; n++ {
		name = fmt.Sprintf("%s %d", base, n)
	}
	return name
}

// Apply runs op on the body of a fence of the given kind; it returns the new
// body and the element to select afterwards.
func Apply(kind, body string, op Op) (string, string, error) {
	lines := strings.Split(body, "\n")
	if body == "" {
		lines = nil
	}
	add := func(l string) { lines = append(lines, l) }
	switch op.Kind {
	case "add":
		name, line := addLine(kind, body, op.Shape, op.Text)
		add(line)
		return strings.Join(lines, "\n"), name, nil
	case "connect":
		if op.Name == "" || op.To == "" {
			return body, "", fmt.Errorf("connect needs two names")
		}
		add(connectLine(kind, op.Name, op.To, op.Text))
		return strings.Join(lines, "\n"), op.To, nil
	case "rename":
		to := strings.TrimSpace(op.To)
		if op.Name == "" || to == "" {
			return body, "", fmt.Errorf("rename needs the name and the new name")
		}
		re := word(op.Name)
		for i, l := range lines {
			lines[i] = re.ReplaceAllString(l, "${1}"+strings.ReplaceAll(to, "$", "$$")+"${2}")
		}
		return strings.Join(lines, "\n"), to, nil
	case "delete":
		if op.Name == "" {
			return body, "", fmt.Errorf("delete needs a name")
		}
		re := word(op.Name)
		var out []string
		for _, l := range lines {
			if !re.MatchString(l) {
				out = append(out, l)
				continue
			}
			if kept, ok := dropFromList(l, op.Name); ok {
				out = append(out, kept)
			}
		}
		return strings.Join(out, "\n"), "", nil
	case "shape":
		return setShape(kind, lines, op.Name, op.Shape), op.Name, nil
	case "place":
		if kind != "flowchart" && kind != "activity" {
			return body, "", fmt.Errorf("only flowchart and activity boxes take a place")
		}
		if op.Name == "" || (op.Value != "" && !cellRE.MatchString(op.Value)) {
			return body, "", fmt.Errorf("place needs a name and col,row")
		}
		return place(lines, op.Name, op.Value), op.Name, nil
	case "tidy":
		for i, l := range lines {
			lines[i] = atTailRE.ReplaceAllString(l, "")
		}
		return strings.Join(lines, "\n"), op.Name, nil
	case "line":
		if op.Line < 0 || op.Line >= len(lines) {
			return body, "", fmt.Errorf("no line %d", op.Line+1)
		}
		if strings.TrimSpace(op.Text) == "" {
			lines = append(lines[:op.Line], lines[op.Line+1:]...)
		} else {
			lines[op.Line] = op.Text
		}
		return strings.Join(lines, "\n"), op.Name, nil
	}
	return body, "", fmt.Errorf("unknown op %q", op.Kind)
}

// dropFromList takes name out of a "head: a, b, c" or "A → b, c" list line;
// false when the line is about name itself (it goes).
func dropFromList(l, name string) (string, bool) {
	for _, sep := range []string{":", "→", "->"} {
		head, list, ok := strings.Cut(l, sep)
		if !ok || !strings.Contains(list, ",") || word(name).MatchString(head) {
			continue
		}
		var keep []string
		for _, it := range strings.Split(list, ",") {
			if n, _, _ := strings.Cut(strings.TrimSpace(it), " · "); !strings.EqualFold(strings.TrimSpace(n), name) {
				keep = append(keep, strings.TrimSpace(it))
			}
		}
		if len(keep) == 0 {
			return "", false
		}
		return strings.TrimRight(head, " ") + sep + " " + strings.Join(keep, ", "), true
	}
	return "", false
}

var shapeWord = map[string]string{"box": "Step", "decision": "Ready?", "terminal": "End", "io": "Input", "db": "Database", "doc": "Document",
	"sub": "Subprocess", "prep": "Prepare", "note": "Note", "manual": "By hand", "delay": "Wait"}

// addLine is the line that adds a new element of a shape to a kind.
func addLine(kind, body, shape, text string) (string, string) {
	base := strings.TrimSpace(text)
	switch kind {
	case "flowchart", "activity":
		if base == "" {
			base = firstNonEmpty(shapeWord[shape], "Step")
		}
		name := unique(body, base)
		switch shape {
		case "", "box", "terminal":
			return name, name
		case "decision":
			if !strings.HasSuffix(name, "?") {
				name += "?"
			}
			return name, name
		}
		return name, name + " · " + shape
	case "class":
		name := unique(body, firstNonEmpty(base, map[string]string{"interface": "Service", "enum": "Status", "abstract": "Base"}[shape], "NewClass"))
		name = strings.ReplaceAll(name, " ", "")
		switch shape {
		case "interface", "abstract":
			return name, shape + " " + name + ": +run()"
		case "enum":
			return name, "enum " + name + ": A, B"
		}
		return name, name + ": +id: UUID"
	case "sequence":
		name := unique(body, firstNonEmpty(base, map[string]string{"actor": "User", "database": "Database", "queue": "Queue"}[shape], "Service"))
		if shape == "" || shape == "participant" {
			return name, "participant " + name
		}
		return name, shape + " " + name
	case "state":
		name := unique(body, firstNonEmpty(base, "State"))
		if shape == "choice" && !strings.HasSuffix(name, "?") {
			name += "?"
		}
		return name, name + ": entry / "
	case "usecase":
		if shape == "actor" {
			name := unique(body, firstNonEmpty(base, "User"))
			return name, "actor " + name
		}
		name := unique(body, firstNonEmpty(base, "Use case"))
		return name, "system System: " + name
	case "er":
		name := strings.ReplaceAll(unique(body, firstNonEmpty(base, "Table")), " ", "")
		return name, name + ": id PK, name"
	}
	name := unique(body, firstNonEmpty(base, "New"))
	return name, name
}

// connectLine is the line that joins a to b in a kind.
func connectLine(kind, a, b, label string) string {
	tail := ""
	if label != "" {
		tail = ": " + label
	}
	switch kind {
	case "class":
		return a + " has " + b
	case "sequence":
		return a + " → " + b + ": " + firstNonEmpty(label, "call")
	case "state":
		if label != "" {
			return a + " → " + b + " on " + label
		}
		return a + " → " + b
	case "usecase":
		return a + " → " + b
	case "er":
		return a + " 1 ── * " + b + tail
	}
	return a + " → " + b + tail
}

var shapeTailRE = regexp.MustCompile(`\s*·\s*(box|decision|terminal|io|db|doc|sub|prep|note|manual|delay)\b`)

// setShape writes (or removes) "· shape" after the first mention of name in
// a flowchart, or the kind word before a class or party.
func setShape(kind string, lines []string, name, shape string) string {
	if kind == "class" || kind == "sequence" {
		re := regexp.MustCompile(`^(?:(?:interface|abstract|enum|participant|actor|database|queue|boundary|control|entity|«[^»]+»)\s+)?` + regexp.QuoteMeta(name) + `\b`)
		for i, l := range lines {
			if re.MatchString(strings.TrimSpace(l)) {
				rest := strings.TrimPrefix(strings.TrimSpace(l), re.FindString(strings.TrimSpace(l)))
				pre := ""
				if shape != "" && shape != "class" && shape != "participant" {
					pre = shape + " "
				} else if kind == "sequence" {
					pre = "participant "
				}
				lines[i] = pre + name + rest
				return strings.Join(lines, "\n")
			}
		}
		pre := shape + " "
		if shape == "" || shape == "class" {
			pre = ""
		}
		return strings.Join(append(lines, pre+name), "\n")
	}
	re := word(name)
	for i, l := range lines {
		m := re.FindStringSubmatchIndex(l)
		if m == nil {
			continue
		}
		end := m[3] + len(name) // the name starts where the boundary group ends
		after := shapeTailRE.ReplaceAllString(l[end:], "")
		mark := ""
		if shape != "" && shape != "box" && shape != "decision" && shape != "terminal" {
			mark = " · " + shape
		}
		lines[i] = l[:end] + mark + after
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines, "\n")
}

var (
	cellRE   = regexp.MustCompile(`^[1-9]\d*,[1-9]\d*$`)
	atTailRE = regexp.MustCompile(`\s*·\s*at\s+\d+\s*,\s*\d+`)
)

// place writes "· at col,row" after name (and its shape) where the box is
// first named, taking any other at of that box away; "" only takes it away.
func place(lines []string, name, cell string) string {
	re := regexp.MustCompile(`(^|[^\w?])` + regexp.QuoteMeta(name) + `((?:\s*·\s*(?:box|decision|terminal|io|db|doc|sub|prep|note|manual|delay)\b)?)(\s*·\s*at\s+\d+\s*,\s*\d+)?($|[^\w?])`)
	done := cell == ""
	for i, l := range lines {
		if !re.MatchString(l) {
			continue
		}
		lines[i] = re.ReplaceAllStringFunc(l, func(m string) string {
			sm := re.FindStringSubmatch(m)
			out := sm[1] + name + sm[2]
			if !done {
				out += " · at " + cell
				done = true
			}
			return out + sm[4]
		})
	}
	return strings.Join(lines, "\n")
}

// SetOption sets (or with "" removes) a fence option on the opening line:
// a word (numbers) or key=value (title="…", direction=down).
func SetOption(info, field, value string) string {
	re := regexp.MustCompile(`\s+` + regexp.QuoteMeta(field) + `(=("[^"]*"|\S+))?(\s|$)`)
	info = strings.TrimRight(re.ReplaceAllString(info, "$3"), " ")
	switch {
	case value == "":
		return info
	case value == "on" && field == "numbers":
		return info + " numbers"
	case strings.ContainsAny(value, " \"") || field == "title":
		return info + " " + field + `="` + strings.ReplaceAll(value, `"`, "'") + `"`
	}
	return info + " " + field + "=" + value
}

func firstNonEmpty(s ...string) string {
	for _, v := range s {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
