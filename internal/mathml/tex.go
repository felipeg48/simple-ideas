// Package mathml turns LaTeX math and AsciiMath into MathML Core, the math
// markup every current browser draws on its own: no script, no font, no
// network, and it prints to PDF as text. Markdown `$…$` / `$$…$$` and
// AsciiDoc stem:[] / latexmath:[] / asciimath:[] all come through here, so a
// formula looks the same in a deck, a document, a book and its PDF.
//
// It covers the LaTeX people write in prose and slides (scripts, fractions,
// roots, Greek, operators, relations, arrows, accents, fonts, \left…\right,
// matrices, cases, aligned) rather than all of TeX; anything it does not know
// is drawn in red as an <merror> and named in the error, so `si check` can say
// which formula and which command.
package mathml

import (
	"fmt"
	"html"
	"strings"
	"unicode"
)

// TeX converts a LaTeX formula into a <math> element; display draws it as
// its own centred block. The error names the commands it did not know (the
// MathML still draws, with those parts marked).
func TeX(src string, display bool) (string, error) {
	p := &texParser{toks: texTokens(src)}
	body := p.expr(nil)
	for p.i < len(p.toks) { // a stray } or \right: keep going
		p.unknown(p.toks[p.i].v)
		p.i++
		body += p.expr(nil)
	}
	return wrap(body, display, src, "application/x-tex"), p.err()
}

func wrap(body string, display bool, src, enc string) string {
	d := "inline"
	if display {
		d = "block"
	}
	return fmt.Sprintf(`<math display="%s"><semantics><mrow>%s</mrow><annotation encoding="%s">%s</annotation></semantics></math>`,
		d, body, enc, html.EscapeString(src))
}

type texTok struct {
	k byte   // 'c' command, 'l' letter, 'n' number, 's' symbol, 't' text (inside \text), '{' '}' '^' '_' '&' '\\'
	v string // the command name (no backslash), the letter, digits or symbol
}

func texTokens(s string) []texTok {
	var out []texTok
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		c := r[i]
		switch {
		case unicode.IsSpace(c):
		case c == '\\':
			if i+1 >= len(r) {
				out = append(out, texTok{'s', "\\"})
				continue
			}
			if r[i+1] == '\\' {
				out = append(out, texTok{'\\', `\\`})
				i++
				continue
			}
			j := i + 1
			for j < len(r) && unicode.IsLetter(r[j]) {
				j++
			}
			if j == i+1 { // \, \; \{ \| …
				j++
			}
			name := string(r[i+1 : j])
			out = append(out, texTok{'c', name})
			i = j - 1
			if texTextCmds[name] { // \text{a b}: the group's text as it is, spaces kept
				k := j
				for k < len(r) && r[k] == ' ' {
					k++
				}
				if k < len(r) && r[k] == '{' {
					depth, e := 0, k
					for ; e < len(r); e++ {
						if r[e] == '{' {
							depth++
						} else if r[e] == '}' {
							depth--
							if depth == 0 {
								break
							}
						}
					}
					out = append(out, texTok{'t', string(r[k+1 : min(e, len(r))])})
					i = e
				}
			}
		case c == '{' || c == '}' || c == '^' || c == '_' || c == '&':
			out = append(out, texTok{byte(c), string(c)})
		case unicode.IsDigit(c) || c == '.' && i+1 < len(r) && unicode.IsDigit(r[i+1]):
			j := i
			for j < len(r) && (unicode.IsDigit(r[j]) || r[j] == '.' && j+1 < len(r) && unicode.IsDigit(r[j+1])) {
				j++
			}
			out = append(out, texTok{'n', string(r[i:j])})
			i = j - 1
		case unicode.IsLetter(c):
			out = append(out, texTok{'l', string(c)})
		case c == '%': // a comment to the end of the line
			for i < len(r) && r[i] != '\n' {
				i++
			}
		default:
			out = append(out, texTok{'s', string(c)})
		}
	}
	return out
}

type texParser struct {
	toks []texTok
	i    int
	bad  []string
	font string // mathvariant for letters (\mathbf{…} etc.), "" = default
}

func (p *texParser) err() error {
	if len(p.bad) == 0 {
		return nil
	}
	return fmt.Errorf("unknown %s", strings.Join(p.bad, ", "))
}

func (p *texParser) unknown(name string) string {
	for _, b := range p.bad {
		if b == name {
			goto out
		}
	}
	p.bad = append(p.bad, name)
out:
	return `<merror><mtext>` + html.EscapeString(name) + `</mtext></merror>`
}

func (p *texParser) peek() *texTok {
	if p.i < len(p.toks) {
		return &p.toks[p.i]
	}
	return nil
}

// expr reads atoms until the end, a } or a token stop accepts.
func (p *texParser) expr(stop func(texTok) bool) string {
	var b strings.Builder
	for t := p.peek(); t != nil; t = p.peek() {
		if t.k == '}' || stop != nil && stop(*t) {
			break
		}
		if t.k == 'c' && (t.v == "right" || t.v == "end") && stop == nil {
			break
		}
		b.WriteString(p.atom())
	}
	return b.String()
}

// group reads a {…} group or a single atom (an argument).
func (p *texParser) arg() string {
	t := p.peek()
	if t == nil {
		return "<mrow></mrow>"
	}
	if t.k == '{' {
		p.i++
		in := p.expr(nil)
		if q := p.peek(); q != nil && q.k == '}' {
			p.i++
		}
		return "<mrow>" + in + "</mrow>"
	}
	return p.base()
}

// rawArg is a {…} group's text, untouched (\begin{name}, \color{red}).
func (p *texParser) rawArg() string {
	t := p.peek()
	if t == nil {
		return ""
	}
	p.i++
	if t.k == 't' {
		return t.v
	}
	if t.k != '{' {
		return t.v
	}
	var b strings.Builder
	depth := 0
	for ; p.i < len(p.toks); p.i++ {
		t := p.toks[p.i]
		if t.k == '{' {
			depth++
		}
		if t.k == '}' {
			if depth == 0 {
				p.i++
				break
			}
			depth--
		}
		if t.k == 'c' {
			b.WriteString(`\` + t.v)
		} else {
			b.WriteString(t.v)
		}
	}
	return b.String()
}

// atom is a base with its ^ and _ scripts.
func (p *texParser) atom() string {
	big := ""
	if t := p.peek(); t != nil && t.k == 'c' {
		if _, ok := texBigOps[t.v]; ok {
			big = t.v
		}
	}
	base := p.base()
	var sub, sup string
	hasSub, hasSup := false, false
	for {
		t := p.peek()
		if t == nil {
			break
		}
		if t.k == '_' && !hasSub {
			p.i++
			sub, hasSub = p.arg(), true
			continue
		}
		if t.k == '^' && !hasSup {
			p.i++
			sup, hasSup = p.arg(), true
			continue
		}
		if t.k == 's' && t.v == "'" { // x' x'' : primes
			n := 0
			for q := p.peek(); q != nil && q.k == 's' && q.v == "'"; q = p.peek() {
				n++
				p.i++
			}
			pr := `<mo>` + strings.Repeat("′", n) + `</mo>`
			if hasSup {
				sup = "<mrow>" + pr + sup + "</mrow>"
			} else {
				sup, hasSup = pr, true
			}
			continue
		}
		break
	}
	under := big != "" && texBigOps[big]
	switch {
	case hasSub && hasSup && under:
		return "<munderover>" + base + sub + sup + "</munderover>"
	case hasSub && under:
		return "<munder>" + base + sub + "</munder>"
	case hasSup && under:
		return "<mover>" + base + sup + "</mover>"
	case hasSub && hasSup:
		return "<msubsup>" + base + sub + sup + "</msubsup>"
	case hasSub:
		return "<msub>" + base + sub + "</msub>"
	case hasSup:
		return "<msup>" + base + sup + "</msup>"
	}
	return base
}

func (p *texParser) mi(s string) string {
	if p.font != "" {
		return `<mi mathvariant="` + p.font + `">` + html.EscapeString(s) + `</mi>`
	}
	return "<mi>" + html.EscapeString(s) + "</mi>"
}

func mo(s string) string { return "<mo>" + html.EscapeString(s) + "</mo>" }

// base is one thing without scripts.
func (p *texParser) base() string {
	t := p.peek()
	if t == nil {
		return ""
	}
	p.i++
	switch t.k {
	case 'l':
		return p.mi(t.v)
	case 'n':
		return "<mn>" + t.v + "</mn>"
	case '{':
		in := p.expr(nil)
		if q := p.peek(); q != nil && q.k == '}' {
			p.i++
		}
		return "<mrow>" + in + "</mrow>"
	case '&', '\\':
		return ""
	case '^', '_': // a script with no base: on an empty base
		p.i--
		return "<mrow></mrow>"
	case 's':
		switch t.v {
		case "~":
			return `<mspace width="0.333em"></mspace>`
		case "-":
			return mo("−")
		case "*":
			return mo("∗")
		case "'":
			return mo("′")
		}
		return mo(t.v)
	}
	return p.command(t.v)
}

func (p *texParser) command(name string) string {
	if s, ok := texIdent[name]; ok {
		return p.mi(s)
	}
	if s, ok := texOps[name]; ok {
		return mo(s)
	}
	if s, ok := texBigOpSym[name]; ok {
		return `<mo largeop="true">` + s + `</mo>`
	}
	if _, ok := texFuncs[name]; ok {
		return `<mi mathvariant="normal">` + name + `</mi><mo>&#x2061;</mo>`
	}
	if w, ok := texSpaces[name]; ok {
		return `<mspace width="` + w + `"></mspace>`
	}
	if a, ok := texAccents[name]; ok {
		x := p.arg()
		if a.under {
			return `<munder accentunder="true">` + x + `<mo>` + a.mark + `</mo></munder>`
		}
		return `<mover accent="true">` + x + `<mo>` + a.mark + `</mo></mover>`
	}
	if v, ok := texFonts[name]; ok {
		prev := p.font
		p.font = v
		x := p.arg()
		p.font = prev
		return x
	}
	switch name {
	case "frac", "dfrac", "tfrac", "cfrac":
		a := p.arg()
		b := p.arg()
		return "<mfrac>" + a + b + "</mfrac>"
	case "binom", "dbinom", "tbinom":
		a := p.arg()
		b := p.arg()
		return `<mrow><mo>(</mo><mfrac linethickness="0">` + a + b + `</mfrac><mo>)</mo></mrow>`
	case "sqrt":
		if t := p.peek(); t != nil && t.k == 's' && t.v == "[" {
			p.i++
			idx := p.expr(func(t texTok) bool { return t.k == 's' && t.v == "]" })
			if q := p.peek(); q != nil {
				p.i++
			}
			x := p.arg()
			return "<mroot>" + x + "<mrow>" + idx + "</mrow></mroot>"
		}
		return "<msqrt>" + p.arg() + "</msqrt>"
	case "text", "textrm", "textnormal", "mbox", "textit", "textbf", "textsf", "texttt":
		return "<mtext>" + html.EscapeString(p.textArg()) + "</mtext>"
	case "operatorname":
		return `<mi mathvariant="normal">` + html.EscapeString(p.textArg()) + `</mi><mo>&#x2061;</mo>`
	case "left":
		open := p.delim()
		in := p.expr(func(t texTok) bool { return t.k == 'c' && t.v == "right" })
		close := ""
		if q := p.peek(); q != nil && q.k == 'c' && q.v == "right" {
			p.i++
			close = p.delim()
		}
		return `<mrow>` + fence(open) + in + fence(close) + `</mrow>`
	case "big", "Big", "bigg", "Bigg", "bigl", "bigr", "Bigl", "Bigr", "biggl", "biggr":
		return fence(p.delim())
	case "begin":
		return p.env(p.rawArg())
	case "overset", "stackrel":
		a := p.arg()
		b := p.arg()
		return "<mover>" + b + a + "</mover>"
	case "underset":
		a := p.arg()
		b := p.arg()
		return "<munder>" + b + a + "</munder>"
	case "overbrace":
		return `<mover>` + p.arg() + `<mo>⏞</mo></mover>`
	case "underbrace":
		return `<munder>` + p.arg() + `<mo>⏟</mo></munder>`
	case "boxed":
		return `<mrow style="border:1px solid;padding:0.1em 0.2em">` + p.arg() + `</mrow>`
	case "color", "textcolor":
		c := p.rawArg()
		return `<mrow style="color:` + html.EscapeString(c) + `">` + p.arg() + `</mrow>`
	case "displaystyle":
		return `<mrow displaystyle="true">` + p.expr(nil) + `</mrow>`
	case "limits", "nolimits", "nonumber", "notag":
		return ""
	case "not":
		x := p.base()
		return `<mrow>` + x + `<mo>&#x338;</mo></mrow>`
	case "{", "}", "|", "#", "$", "%", "&", "_":
		if name == "|" {
			return mo("‖")
		}
		return mo(name)
	}
	return p.unknown(`\` + name)
}

// textArg is the text of a {…} group, with its words' spaces kept.
func (p *texParser) textArg() string { return p.rawArg() }

var texTextCmds = map[string]bool{"text": true, "textrm": true, "textnormal": true, "mbox": true, "textit": true,
	"textbf": true, "textsf": true, "texttt": true, "operatorname": true}

// delim reads the delimiter after \left, \right or \big.
func (p *texParser) delim() string {
	t := p.peek()
	if t == nil {
		return ""
	}
	p.i++
	if t.k == 'c' {
		switch t.v {
		case "{":
			return "{"
		case "}":
			return "}"
		case "|":
			return "‖"
		case "langle":
			return "⟨"
		case "rangle":
			return "⟩"
		case "lfloor":
			return "⌊"
		case "rfloor":
			return "⌋"
		case "lceil":
			return "⌈"
		case "rceil":
			return "⌉"
		case "vert":
			return "|"
		case "Vert":
			return "‖"
		}
		return ""
	}
	if t.v == "." {
		return ""
	}
	return t.v
}

func fence(s string) string {
	if s == "" {
		return ""
	}
	return `<mo fence="true" stretchy="true">` + html.EscapeString(s) + `</mo>`
}

// env reads \begin{name} … \end{name} into a table.
func (p *texParser) env(name string) string {
	if name == "array" || name == "alignedat" { // the column spec
		p.rawArg()
	}
	var rows [][]string
	var row []string
	for {
		cell := p.expr(func(t texTok) bool { return t.k == '&' || t.k == '\\' || t.k == 'c' && t.v == "end" })
		row = append(row, cell)
		t := p.peek()
		if t == nil {
			break
		}
		p.i++
		if t.k == '&' {
			continue
		}
		if t.k == '\\' {
			rows = append(rows, row)
			row = nil
			continue
		}
		if t.k == '}' { // a stray }
			continue
		}
		p.rawArg() // \end{name}
		break
	}
	if len(row) > 1 || len(row) == 1 && row[0] != "" {
		rows = append(rows, row)
	}
	var b strings.Builder
	align := ""
	switch name {
	case "aligned", "align", "align*", "alignat", "alignat*", "alignedat", "split", "eqnarray", "eqnarray*":
		align = ` columnalign="right left right left right left" columnspacing="0em 1em"`
	case "cases", "dcases", "rcases":
		align = ` columnalign="left left"`
	case "gathered", "gather", "gather*":
		align = ` columnalign="center"`
	}
	b.WriteString(`<mtable` + align + `>`)
	for _, r := range rows {
		b.WriteString("<mtr>")
		for _, c := range r {
			b.WriteString("<mtd>" + c + "</mtd>")
		}
		b.WriteString("</mtr>")
	}
	b.WriteString("</mtable>")
	open, close := "", ""
	switch name {
	case "matrix", "smallmatrix", "aligned", "align", "align*", "gathered", "gather", "gather*", "array", "split", "alignat", "alignat*", "alignedat", "eqnarray", "eqnarray*":
	case "pmatrix":
		open, close = "(", ")"
	case "bmatrix":
		open, close = "[", "]"
	case "Bmatrix":
		open, close = "{", "}"
	case "vmatrix":
		open, close = "|", "|"
	case "Vmatrix":
		open, close = "‖", "‖"
	case "cases", "dcases":
		open = "{"
	case "rcases":
		close = "}"
	default:
		p.unknown(`\begin{` + name + `}`)
	}
	return "<mrow>" + fence(open) + b.String() + fence(close) + "</mrow>"
}

type accent struct {
	mark  string
	under bool
}

var texAccents = map[string]accent{
	"hat": {"^", false}, "widehat": {"^", false}, "bar": {"¯", false}, "overline": {"¯", false},
	"vec": {"→", false}, "overrightarrow": {"→", false}, "overleftarrow": {"←", false},
	"dot": {"˙", false}, "ddot": {"¨", false}, "tilde": {"~", false}, "widetilde": {"~", false},
	"acute": {"´", false}, "grave": {"`", false}, "breve": {"˘", false}, "check": {"ˇ", false},
	"underline": {"_", true},
}

var texFonts = map[string]string{
	"mathbf": "bold", "boldsymbol": "bold-italic", "bm": "bold-italic", "mathrm": "normal", "mathit": "italic",
	"mathbb": "double-struck", "mathcal": "script", "mathscr": "script", "mathfrak": "fraktur",
	"mathsf": "sans-serif", "mathtt": "monospace",
}

var texSpaces = map[string]string{
	",": "0.167em", ":": "0.222em", ">": "0.222em", ";": "0.278em", "!": "0em", " ": "0.333em",
	"quad": "1em", "qquad": "2em", "enspace": "0.5em", "thinspace": "0.167em",
}

var texFuncs = map[string]bool{
	"sin": true, "cos": true, "tan": true, "cot": true, "sec": true, "csc": true, "arcsin": true, "arccos": true, "arctan": true,
	"sinh": true, "cosh": true, "tanh": true, "coth": true, "log": true, "ln": true, "lg": true, "exp": true, "det": true,
	"dim": true, "ker": true, "deg": true, "gcd": true, "hom": true, "arg": true, "Pr": true, "mod": true, "bmod": true,
}

// texBigOps: true when limits go under/over (sum), false when beside (integral).
var texBigOps = map[string]bool{
	"sum": true, "prod": true, "coprod": true, "bigcup": true, "bigcap": true, "bigoplus": true, "bigotimes": true,
	"bigvee": true, "bigwedge": true, "bigsqcup": true, "lim": true, "limsup": true, "liminf": true, "max": true, "min": true,
	"sup": true, "inf": true, "int": false, "iint": false, "iiint": false, "oint": false, "argmax": true, "argmin": true,
}

var texBigOpSym = map[string]string{
	"sum": "∑", "prod": "∏", "coprod": "∐", "bigcup": "⋃", "bigcap": "⋂", "bigoplus": "⨁", "bigotimes": "⨂",
	"bigvee": "⋁", "bigwedge": "⋀", "bigsqcup": "⨆", "int": "∫", "iint": "∬", "iiint": "∭", "oint": "∮",
}

func init() {
	for _, f := range []string{"lim", "limsup", "liminf", "max", "min", "sup", "inf", "argmax", "argmin"} {
		name := f
		if f == "limsup" {
			name = "lim sup"
		} else if f == "liminf" {
			name = "lim inf"
		} else if f == "argmax" {
			name = "arg max"
		} else if f == "argmin" {
			name = "arg min"
		}
		texBigOpSym[f] = name
	}
}

var texIdent = map[string]string{
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ϵ", "varepsilon": "ε", "zeta": "ζ", "eta": "η",
	"theta": "θ", "vartheta": "ϑ", "iota": "ι", "kappa": "κ", "lambda": "λ", "mu": "μ", "nu": "ν", "xi": "ξ", "omicron": "ο",
	"pi": "π", "varpi": "ϖ", "rho": "ρ", "varrho": "ϱ", "sigma": "σ", "varsigma": "ς", "tau": "τ", "upsilon": "υ",
	"phi": "ϕ", "varphi": "φ", "chi": "χ", "psi": "ψ", "omega": "ω",
	"Gamma": "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ", "Pi": "Π", "Sigma": "Σ", "Upsilon": "Υ",
	"Phi": "Φ", "Psi": "Ψ", "Omega": "Ω",
	"infty": "∞", "partial": "∂", "nabla": "∇", "hbar": "ℏ", "ell": "ℓ", "Re": "ℜ", "Im": "ℑ", "aleph": "ℵ",
	"emptyset": "∅", "varnothing": "∅", "wp": "℘", "imath": "ı", "jmath": "ȷ",
}

var texOps = map[string]string{
	"pm": "±", "mp": "∓", "times": "×", "div": "÷", "cdot": "⋅", "ast": "∗", "star": "⋆", "circ": "∘", "bullet": "∙",
	"oplus": "⊕", "ominus": "⊖", "otimes": "⊗", "oslash": "⊘", "odot": "⊙", "cup": "∪", "cap": "∩", "setminus": "∖",
	"wedge": "∧", "land": "∧", "vee": "∨", "lor": "∨", "neg": "¬", "lnot": "¬", "sqcup": "⊔", "sqcap": "⊓",
	"le": "≤", "leq": "≤", "ge": "≥", "geq": "≥", "ne": "≠", "neq": "≠", "approx": "≈", "equiv": "≡", "sim": "∼",
	"simeq": "≃", "cong": "≅", "propto": "∝", "ll": "≪", "gg": "≫", "prec": "≺", "succ": "≻", "preceq": "⪯", "succeq": "⪰",
	"in": "∈", "notin": "∉", "ni": "∋", "subset": "⊂", "supset": "⊃", "subseteq": "⊆", "supseteq": "⊇", "nsubseteq": "⊈",
	"mid": "∣", "nmid": "∤", "parallel": "∥", "perp": "⊥", "models": "⊨", "vdash": "⊢", "dashv": "⊣",
	"to": "→", "rightarrow": "→", "leftarrow": "←", "gets": "←", "leftrightarrow": "↔", "Rightarrow": "⇒", "implies": "⟹",
	"Leftarrow": "⇐", "Leftrightarrow": "⇔", "iff": "⟺", "mapsto": "↦", "longrightarrow": "⟶", "longleftarrow": "⟵",
	"Longrightarrow": "⟹", "Longleftarrow": "⟸", "uparrow": "↑", "downarrow": "↓", "Uparrow": "⇑", "Downarrow": "⇓",
	"nearrow": "↗", "searrow": "↘", "hookrightarrow": "↪", "rightleftharpoons": "⇌",
	"forall": "∀", "exists": "∃", "nexists": "∄", "therefore": "∴", "because": "∵",
	"ldots": "…", "dots": "…", "cdots": "⋯", "vdots": "⋮", "ddots": "⋱",
	"langle": "⟨", "rangle": "⟩", "lfloor": "⌊", "rfloor": "⌋", "lceil": "⌈", "rceil": "⌉", "vert": "|", "Vert": "‖",
	"lbrace": "{", "rbrace": "}", "lbrack": "[", "rbrack": "]",
	"angle": "∠", "triangle": "△", "square": "□", "prime": "′", "degree": "°", "top": "⊤", "bot": "⊥",
	"colon": ":", "coloneqq": "≔", "dagger": "†", "ddagger": "‡",
}
