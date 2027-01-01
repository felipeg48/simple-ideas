package deck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The AsciiDoc preprocessor: what Asciidoctor does to the lines before it
// parses blocks. Conditionals (ifdef, ifndef, ifeval and endif), attribute
// entries and unsets in document order, {attribute} references, counters,
// comments, and include:: inside listing blocks (spliced, as Asciidoctor
// does; elsewhere include:: becomes si's include directive, so its lines keep
// their own file). The output keeps, for every line, the source line it came
// from.

type aline struct {
	t string // the text
	n int    // its source line (1-based)
}

var (
	adocAttrEntryRE = regexp.MustCompile(`^:(!?)([A-Za-z0-9_][A-Za-z0-9_-]*)(!?):(?:[ \t]+(.*?))?[ \t]*$`)
	adocCondRE      = regexp.MustCompile(`^(\\?)(ifdef|ifndef|ifeval|endif)::([^\[]*)\[(.*)\]\s*$`)
	adocAttrRefRE   = regexp.MustCompile(`(\\)?\{([A-Za-z0-9_][A-Za-z0-9_-]*)(?::([A-Za-z0-9_-]*)(?::([^}]*))?)?\}`)
	adocIncludeRE   = regexp.MustCompile(`^(\\?)include::([^\[\s]+?)\[([^\]]*)\]\s*$`)
)

// adocBuiltins are the attributes every document has.
var adocBuiltins = map[string]string{
	"nbsp": "&#160;", "empty": "", "sp": " ", "zwsp": "&#8203;", "wj": "&#8288;", "amp": "&", "lt": "<", "gt": ">",
	"startsb": "[", "endsb": "]", "vbar": "|", "caret": "^", "asterisk": "*", "tilde": "~", "plus": "+", "backslash": `\`,
	"backtick": "`", "apos": "'", "quot": `"`, "two-colons": "::", "two-semicolons": ";;", "cpp": "C++", "pp": "++",
	"deg": "°", "brvbar": "¦", "ldquo": "“", "rdquo": "”", "lsquo": "‘", "rsquo": "’", "blank": "",
	"idprefix": "_", "idseparator": "_", "sectids": "", "table-caption": "Table", "figure-caption": "Figure",
	"example-caption": "Example", "appendix-caption": "Appendix", "toc-title": "Table of Contents", "toclevels": "2",
	"sectnumlevels": "3", "note-caption": "Note", "tip-caption": "Tip", "important-caption": "Important",
	"warning-caption": "Warning", "caution-caption": "Caution", "last-update-label": "Last updated",
	"untitled-label": "Untitled", "version-label": "Version", "asciidoctor": "", "asciidoctor-version": "2.0.23",
	"backend": "html5", "basebackend": "html", "doctype": "article", "embedded": "", "safe-mode-name": "safe",
}

// adocPre holds the document's attributes while the lines are read.
type adocPre struct {
	attrs     map[string]string
	counters  map[string]string
	dir       string // the file's folder: include:: in a listing reads from here ("" = not read)
	file      string // the file's name, for {docname}
	backslash bool   // a line of text had {backslash}: tokBackslash is in the output
	warn      func(line int, format string, a ...any)
	warnAt    func(line int, needle, format string, a ...any) // warn, with the columns of needle in the line
}

func newAdocPre(dir, file string, warn func(int, string, ...any)) *adocPre {
	p := &adocPre{attrs: map[string]string{}, counters: map[string]string{}, dir: dir, file: file, warn: warn}
	for k, v := range adocBuiltins {
		p.attrs[k] = v
	}
	now := time.Now()
	p.attrs["localdate"] = now.Format("2006-01-02")
	p.attrs["localtime"] = now.Format("15:04:05 -0700")
	p.attrs["localyear"] = now.Format("2006")
	p.attrs["docdate"], p.attrs["docyear"] = p.attrs["localdate"], p.attrs["localyear"]
	if dir != "" {
		p.attrs["docdir"] = dir
	}
	if file != "" {
		p.attrs["docname"] = strings.TrimSuffix(file, filepath.Ext(file))
		p.attrs["docfile"] = filepath.Join(dir, file)
		p.attrs["docfilesuffix"] = filepath.Ext(file)
	}
	return p
}

// set applies an attribute entry (:name: value / :name!: / :!name:).
// entry sets an attribute entry read at line, warning on one si does not apply.
func (p *adocPre) entry(m []string, line int) {
	if why, ok := adocUnread[strings.ToLower(m[2])]; ok && p.warn != nil && m[1] != "!" && m[3] != "!" {
		p.warn(line, "AsciiDoc: :%s: is not applied (%s)", m[2], why)
	}
	p.set(m)
}

func (p *adocPre) set(m []string) {
	name := strings.ToLower(m[2])
	if m[1] == "!" || m[3] == "!" {
		delete(p.attrs, name)
		return
	}
	v := m[4]
	v = strings.TrimSuffix(v, " +") // a value continued on the next line keeps going (joined by the caller)
	v = p.subst(v, 0)
	if name == "leveloffset" { // +1 and -1 are relative to the current offset
		v = adocLevelOffset(p.attrs["leveloffset"], v)
	}
	p.attrs[name] = v
}

// adocLevelOffset is the leveloffset after v (2, +1 or -1) is applied to cur.
func adocLevelOffset(cur, v string) string {
	v = strings.TrimSpace(v)
	n, err := strconv.Atoi(strings.TrimPrefix(v, "+"))
	if err != nil {
		return cur
	}
	if strings.HasPrefix(v, "+") || strings.HasPrefix(v, "-") {
		c, _ := strconv.Atoi(cur)
		n += c
	}
	return strconv.Itoa(n)
}

// adocLiveAttrs act from the line where they are set (section ids, levels
// and numbers, the images' folder), not on the whole document: the preprocessor leaves a marker line
// (tokAttr + the entry) where one is set, and the block parser applies it
// when it gets there.
var adocLiveAttrs = map[string]bool{"idprefix": true, "idseparator": true, "sectids": true, "leveloffset": true,
	"imagesdir": true, "sectnums": true, "sectnumlevels": true}

const tokAttr = "\uE005"

// tokBackslash stands for a {backslash} in a line of text until the text is
// written: the character itself, never an escape of the mark after it.
const tokBackslash = "\uE006"

// adocContinue joins an attribute value that ends with " \" to its next
// line: with a space, or as a hard break when it ends with " + \".
func adocContinue(v, next string) string {
	v = strings.TrimSuffix(v, " \\")
	if strings.HasSuffix(v, " +") {
		return v + "\n" + strings.TrimSpace(next)
	}
	return v + " " + strings.TrimSpace(next)
}

// subst replaces {name} references (built-ins, counters) in s; an
// undefined one stays as written and is reported.
func (p *adocPre) subst(s string, line int) string {
	if !strings.Contains(s, "{") {
		return s
	}
	return adocAttrRefRE.ReplaceAllStringFunc(s, func(ref string) string {
		m := adocAttrRefRE.FindStringSubmatch(ref)
		if m[1] == `\` { // \{name}: the reference itself
			return ref[1:]
		}
		name := strings.ToLower(m[2])
		if (name == "counter" || name == "counter2") && m[3] != "" {
			v := p.counter(m[3], m[4])
			if name == "counter2" {
				return ""
			}
			return v
		}
		if m[3] != "" { // {set:name:value} and other forms si does not read
			switch name {
			case "set":
				if m[4] == "" {
					p.attrs[strings.ToLower(m[3])] = ""
				} else {
					p.attrs[strings.ToLower(m[3])] = m[4]
				}
				return ""
			}
			return ref
		}
		if v, ok := p.attrs[name]; ok {
			return v
		}
		if line > 0 && p.warnAt != nil {
			p.warnAt(line, ref, "AsciiDoc: attribute {%s} is not set (kept as written)", m[2])
		} else if line > 0 && p.warn != nil {
			p.warn(line, "AsciiDoc: attribute {%s} is not set (kept as written)", m[2])
		}
		return ref
	})
}

// adocStemMacroRE: stem, latexmath and asciimath macros, whose content
// Asciidoctor gives no attribute substitution.
var adocStemMacroRE = regexp.MustCompile(`(?:stem|latexmath|asciimath):\[(?:\\\]|[^\]])*\]`)

// substText is subst for a line of text: the inline passthroughs in it
// (+x+, ++x++, +++x+++, pass:[x]) and stem, latexmath and asciimath
// macros keep their {name} references as written, with no warning, as
// Asciidoctor takes them out before it replaces attributes.
func (p *adocPre) substText(s string, line int) string {
	if !strings.Contains(s, "{") {
		return s
	}
	if strings.Contains(s, "{backslash}") {
		p.backslash = true
	}
	if !strings.Contains(s, "+") && !strings.Contains(s, ":[") && !strings.Contains(s, "$$") {
		return p.substLine(s, line)
	}
	var spans [][2]int
	add := func(a, b int) {
		for _, sp := range spans {
			if a < sp[1] && sp[0] < b {
				return
			}
		}
		spans = append(spans, [2]int{a, b})
	}
	for _, m := range adocTriplePassRE.FindAllStringIndex(s, -1) {
		add(m[0], m[1])
	}
	for _, m := range adocDollarPassRE.FindAllStringIndex(s, -1) {
		add(m[0], m[1])
	}
	for _, m := range adocStemMacroRE.FindAllStringIndex(s, -1) {
		add(m[0], m[1])
	}
	for _, m := range adocPassMacroRE.FindAllStringSubmatchIndex(s, -1) {
		if subs := strings.Split(s[m[2]:m[3]], ","); !slices.Contains(subs, "a") && !slices.Contains(subs, "attributes") { // pass:a[…] replaces them
			add(m[0], m[1])
		}
	}
	for _, m := range adocDoublePassRE.FindAllStringIndex(s, -1) {
		add(m[0], m[1])
	}
	for _, m := range adocSinglePassRE.FindAllStringSubmatchIndex(s, -1) {
		add(m[4]-1, m[5]+1)
	}
	if len(spans) == 0 {
		return p.substLine(s, line)
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i][0] < spans[j][0] })
	var b strings.Builder
	at := 0
	for _, sp := range spans {
		b.WriteString(p.substLine(s[at:sp[0]], line))
		b.WriteString(s[sp[0]:sp[1]])
		at = sp[1]
	}
	b.WriteString(p.substLine(s[at:], line))
	return b.String()
}

// substLine is subst for text: a {backslash} is held as tokBackslash.
func (p *adocPre) substLine(s string, line int) string {
	if p.backslash {
		s = strings.ReplaceAll(s, "{backslash}", tokBackslash)
	}
	return p.subst(s, line)
}

// counter steps a {counter:name[:start]}: numbers, or letters from a letter.
func (p *adocPre) counter(name, start string) string {
	cur, ok := p.counters[name]
	if !ok {
		if v, set := p.attrs[name]; set && v != "" {
			cur = v
		} else {
			switch {
			case start == "":
				cur = "0"
			case len(start) == 1 && (start[0] >= 'a' && start[0] <= 'z' || start[0] >= 'A' && start[0] <= 'Z'):
				cur = string(start[0] - 1)
			default:
				if n, err := strconv.Atoi(start); err == nil {
					cur = strconv.Itoa(n - 1)
				} else {
					cur = "0"
				}
			}
		}
	}
	var next string
	if n, err := strconv.Atoi(cur); err == nil {
		next = strconv.Itoa(n + 1)
	} else if len(cur) == 1 {
		next = string(cur[0] + 1)
	} else {
		next = "1"
	}
	p.counters[name] = next
	p.attrs[name] = next
	return next
}

// defined reports an ifdef/ifndef target: a,b is any of, a+b is all of.
func (p *adocPre) defined(target string) bool {
	if strings.Contains(target, ",") {
		for _, a := range strings.Split(target, ",") {
			if _, ok := p.attrs[strings.ToLower(strings.TrimSpace(a))]; ok {
				return true
			}
		}
		return false
	}
	for _, a := range strings.Split(target, "+") {
		if _, ok := p.attrs[strings.ToLower(strings.TrimSpace(a))]; !ok {
			return false
		}
	}
	return true
}

var adocEvalRE = regexp.MustCompile(`^\s*(.*?)\s*(==|!=|<=|>=|<|>)\s*(.*?)\s*$`)

// eval reads an ifeval expression: two values (numbers or quoted strings,
// after {attribute} references) and a comparison.
func (p *adocPre) eval(expr string, line int) bool {
	// an attribute that is not set is empty here, as in Asciidoctor: {nosuch} > 1 is false
	expr = adocAttrRefRE.ReplaceAllStringFunc(expr, func(ref string) string {
		g := adocAttrRefRE.FindStringSubmatch(ref)
		if _, ok := p.attrs[strings.ToLower(g[2])]; g[1] == "" && g[3] == "" && !ok {
			p.warn(line, "AsciiDoc: attribute {%s} is not set (empty in ifeval)", g[2])
			return ""
		}
		return ref
	})
	m := adocEvalRE.FindStringSubmatch(p.subst(expr, line))
	if m == nil {
		p.warn(line, "AsciiDoc: ifeval::[%s] is not a comparison (a == b, a < b, …); its lines are dropped", expr)
		return false
	}
	a, b := strings.TrimSpace(m[1]), strings.TrimSpace(m[3])
	unq := func(s string) (string, bool) {
		if len(s) >= 2 && (s[0] == '"' && s[len(s)-1] == '"' || s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1], true
		}
		return s, false
	}
	as, aq := unq(a)
	bs, bq := unq(b)
	if a == "" || b == "" { // nothing: equal only to nothing, never less or more
		switch m[2] {
		case "==":
			return a == b
		case "!=":
			return a != b
		}
		return false
	}
	af, aerr := strconv.ParseFloat(as, 64)
	bf, berr := strconv.ParseFloat(bs, 64)
	if !aq && !bq && aerr == nil && berr == nil {
		switch m[2] {
		case "==":
			return af == bf
		case "!=":
			return af != bf
		case "<":
			return af < bf
		case ">":
			return af > bf
		case "<=":
			return af <= bf
		case ">=":
			return af >= bf
		}
	}
	c := strings.Compare(as, bs)
	switch m[2] {
	case "==":
		return c == 0
	case "!=":
		return c != 0
	case "<":
		return c < 0
	case ">":
		return c > 0
	case "<=":
		return c <= 0
	}
	return c >= 0
}

// adocVerbatimDelim reports a delimiter line whose block keeps its lines
// as written: listing ----, literal ...., passthrough ++++ and comment ////
// (4 or more of the same character), and ``` fences.
func adocVerbatimDelim(t string) bool {
	if strings.HasPrefix(t, "```") {
		return true
	}
	if len(t) < 4 {
		return false
	}
	c := t[0]
	if c != '-' && c != '.' && c != '+' && c != '/' {
		return false
	}
	return strings.Count(t, string(c)) == len(t)
}

// lines runs the preprocessor over the body lines (n0: the source line of
// lines[0]); header attributes are already in p.attrs.
func (p *adocPre) lines(src []string, n0 int) []aline {
	var out []aline
	type cond struct{ keep bool }
	var stack []cond
	skipping := func() bool {
		for _, c := range stack {
			if !c.keep {
				return true
			}
		}
		return false
	}
	verbatim := ""       // the delimiter of the verbatim block we are in
	substIn := false     // a listing with subs=attributes+: references are replaced inside
	pendingSubs := false // the block attribute line above asked for attribute subs
	prevBlank := true
	for i := 0; i < len(src); i++ {
		n := n0 + i
		line := src[i]
		t := strings.TrimRight(line, " \t")
		// \ifdef::x[] and \include::f[]: the line as written, without the backslash
		esc := strings.HasPrefix(t, `\`) && (adocCondRE.MatchString(t) || adocIncludeRE.MatchString(t))
		if esc {
			line = line[1:]
			t = t[1:]
		}
		if m := adocCondRE.FindStringSubmatch(t); m != nil && m[1] == "" && !esc {
			kind, target, body := m[2], m[3], m[4]
			switch kind {
			case "endif":
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				} else {
					p.warn(n, "AsciiDoc: endif::[] with no ifdef, ifndef or ifeval above it")
				}
			case "ifeval":
				if skipping() {
					stack = append(stack, cond{false})
				} else {
					stack = append(stack, cond{p.eval(body, n)})
				}
			default:
				keep := p.defined(target)
				if kind == "ifndef" {
					keep = !keep
				}
				if body != "" { // single line: ifdef::x[text]
					if keep && !skipping() {
						out = append(out, aline{p.substText(body, n), n})
					}
					continue
				}
				stack = append(stack, cond{keep && !skipping()})
			}
			continue
		}
		if skipping() {
			continue
		}
		if verbatim != "" {
			if t == verbatim {
				if verbatim[0] != '/' { // a comment block's end goes too, or it would open another
					out = append(out, aline{line, n})
				}
				verbatim, substIn = "", false
				continue
			}
			if verbatim[0] == '/' { // a comment block: dropped
				continue
			}
			if m := adocIncludeRE.FindStringSubmatch(t); m != nil && m[1] == "" && !esc && verbatim[0] != '+' && p.dir != "" {
				out = append(out, p.include(m[2], m[3], n)...)
				continue
			}
			if substIn {
				line = p.subst(line, n)
			}
			out = append(out, aline{line, n})
			continue
		}
		if adocVerbatimDelim(t) {
			verbatim = t
			if strings.HasPrefix(t, "```") {
				verbatim = "```"
			}
			substIn, pendingSubs = pendingSubs, false
			if t[0] == '/' { // //// comment block
				continue
			}
			out = append(out, aline{line, n})
			prevBlank = false
			continue
		}
		if strings.HasPrefix(t, "//") && !strings.HasPrefix(t, "///") { // a comment line
			if k := i + 1; prevBlank {
				for k < len(src) && strings.TrimSpace(src[k]) == "" {
					k++
				}
				if k > i+1 && k < len(src) && (adocULRE.MatchString(src[k]) || adocOLRE.MatchString(src[k])) {
					out = append(out, aline{"[]", n}) // //- after a blank line ends a list: the next item starts another
				}
			}
			continue
		}
		if m := adocAttrEntryRE.FindStringSubmatch(t); m != nil && prevBlank {
			v := m[4]
			for strings.HasSuffix(v, " \\") || strings.HasSuffix(v, " +") { // a value over several lines
				if i+1 >= len(src) {
					break
				}
				i++
				if strings.HasSuffix(v, " \\") {
					v = adocContinue(v, src[i])
				} else {
					v = strings.TrimSuffix(v, " +") + " " + strings.TrimSpace(src[i])
				}
			}
			m[4] = v
			p.entry(m, n)
			if adocLiveAttrs[strings.ToLower(m[2])] {
				out = append(out, aline{tokAttr + ":" + m[1] + m[2] + m[3] + ": " + v, n})
			}
			continue // an attribute entry is not content (prevBlank stays: entries may follow each other)
		}
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") && strings.Contains(t, "subs=") && strings.Contains(t, "attributes") {
			pendingSubs = true
		}
		if esc { // text, not a directive: a passthrough keeps the block parser off it
			line = "pass:c[" + strings.ReplaceAll(t, "]", `\]`) + "]"
		}
		out = append(out, aline{p.substText(line, n), n})
		prevBlank = strings.TrimSpace(t) == ""
	}
	if len(stack) > 0 {
		p.warn(n0+len(src)-1, "AsciiDoc: %d ifdef/ifndef/ifeval without endif::[]", len(stack))
	}
	return out
}

// include reads an include:: inside a listing block: the file's lines (its
// lines= ranges or tag= regions), each marked with the include line.
func (p *adocPre) include(target, attrs string, n int) []aline {
	path := p.subst(target, n)
	if !filepath.IsAbs(path) {
		path = filepath.Join(p.dir, filepath.FromSlash(path))
	}
	raw, err := os.ReadFile(path)
	if err != nil && adocOptional(attrs) {
		return nil
	}
	if err != nil {
		p.warn(n, "AsciiDoc: include::%s[] in a listing: %v", target, err)
		return []aline{{fmt.Sprintf("include::%s[%s]", target, attrs), n}}
	}
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n"), "\n")
	var ranges [][2]int
	var tags []string
	for _, a := range splitQuoted(attrs) {
		k, v, _ := strings.Cut(strings.TrimSpace(a), "=")
		v = strings.Trim(v, `"`)
		switch k {
		case "lines":
			for _, r := range strings.FieldsFunc(v, func(r rune) bool { return r == ';' || r == ',' }) {
				a, b, rng := strings.Cut(r, "..")
				lo, _ := strconv.Atoi(strings.TrimSpace(a))
				hi := lo
				if rng {
					hi, _ = strconv.Atoi(strings.TrimSpace(b))
					if hi == -1 {
						hi = len(lines)
					}
				}
				ranges = append(ranges, [2]int{lo, hi})
			}
		case "tag", "tags":
			tags = strings.FieldsFunc(v, func(r rune) bool { return r == ';' || r == ',' })
		}
	}
	var out []aline
	if len(ranges) > 0 {
		for _, r := range ranges {
			for k := max(r[0], 1); k <= min(r[1], len(lines)); k++ {
				out = append(out, aline{lines[k-1], n})
			}
		}
		return out
	}
	if len(tags) > 0 {
		in := map[string]bool{}
		for _, l := range lines {
			if m := adocTagRE.FindStringSubmatch(l); m != nil {
				in[m[2]] = m[1] == "tag"
				continue
			}
			for _, t := range tags {
				if in[t] {
					out = append(out, aline{l, n})
					break
				}
			}
		}
		return out
	}
	for _, l := range lines {
		if adocTagRE.MatchString(l) {
			continue
		}
		out = append(out, aline{l, n})
	}
	return out
}

// adocOptional reports an include's opts=optional.
func adocOptional(attrs string) bool {
	for _, a := range splitQuoted(attrs) {
		k, v, _ := strings.Cut(strings.TrimSpace(a), "=")
		if k == "opts" || k == "options" {
			for _, o := range strings.Split(strings.Trim(v, `"`), ",") {
				if strings.TrimSpace(o) == "optional" {
					return true
				}
			}
		}
	}
	return false
}

var adocTagRE = regexp.MustCompile(`\b(tag|end)::([\w-]+)\[\]`)

// splitQuoted splits attributes on commas outside double quotes
// (button="Show it",guess="Once, later|Never" is two).
func splitQuoted(s string) []string {
	var out []string
	q, start := false, 0
	for i, r := range s {
		switch {
		case r == '"':
			q = !q
		case r == ',' && !q:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// adocRanges turns AsciiDoc line ranges (5..10;20..24, 5..-1) into si's
// (5-10,20-24, 5-).
func adocRanges(v string) string {
	var out []string
	for _, r := range strings.Split(v, ";") {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		r = strings.ReplaceAll(r, "..-1", "-")
		out = append(out, strings.ReplaceAll(r, "..", "-"))
	}
	return strings.Join(out, ",")
}
