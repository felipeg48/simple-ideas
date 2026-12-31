package mathml

import (
	"html"
	"sort"
	"strings"
	"unicode"
)

// ASCII converts an AsciiMath formula (asciimath.org: sum_(i=1)^n i^2,
// sqrt(x), a/b, [[1,2],[3,4]]) into a <math> element.
func ASCII(src string, display bool) (string, error) {
	p := &amParser{toks: amTokens(src)}
	body := p.expr(false)
	for p.i < len(p.toks) { // a stray closing bracket
		body += mo(p.toks[p.i].v)
		p.i++
		body += p.expr(false)
	}
	return wrap(body, display, src, "text/x-asciimath"), nil
}

type amSym struct {
	k   byte // 'i' identifier, 'o' operator, 'u' unary, 'b' binary, 'l' left bracket, 'r' right bracket, 'U' big operator (limits under), 'f' function, 'a' accent, 'F' font, 'n' text
	out string
}

var amSyms = map[string]amSym{
	// Greek
	"alpha": {'i', "α"}, "beta": {'i', "β"}, "gamma": {'i', "γ"}, "Gamma": {'o', "Γ"}, "delta": {'i', "δ"}, "Delta": {'o', "Δ"},
	"epsilon": {'i', "ε"}, "varepsilon": {'i', "ɛ"}, "zeta": {'i', "ζ"}, "eta": {'i', "η"}, "theta": {'i', "θ"}, "Theta": {'o', "Θ"},
	"vartheta": {'i', "ϑ"}, "iota": {'i', "ι"}, "kappa": {'i', "κ"}, "lambda": {'i', "λ"}, "Lambda": {'o', "Λ"}, "mu": {'i', "μ"},
	"nu": {'i', "ν"}, "xi": {'i', "ξ"}, "Xi": {'o', "Ξ"}, "pi": {'i', "π"}, "Pi": {'o', "Π"}, "rho": {'i', "ρ"}, "sigma": {'i', "σ"},
	"Sigma": {'o', "Σ"}, "tau": {'i', "τ"}, "upsilon": {'i', "υ"}, "phi": {'i', "ϕ"}, "Phi": {'o', "Φ"}, "varphi": {'i', "φ"},
	"chi": {'i', "χ"}, "psi": {'i', "ψ"}, "Psi": {'i', "Ψ"}, "omega": {'i', "ω"}, "Omega": {'o', "Ω"},
	// operators
	"+": {'o', "+"}, "-": {'o', "−"}, "*": {'o', "⋅"}, "**": {'o', "∗"}, "***": {'o', "⋆"}, "//": {'o', "/"}, "\\\\": {'o', "\\"},
	"xx": {'o', "×"}, "-:": {'o', "÷"}, "|><": {'o', "⋉"}, "><|": {'o', "⋊"}, "|><|": {'o', "⋈"}, "@": {'o', "∘"},
	"o+": {'o', "⊕"}, "ox": {'o', "⊗"}, "o.": {'o', "⊙"}, "^^": {'o', "∧"}, "vv": {'o', "∨"}, "nn": {'o', "∩"}, "uu": {'o', "∪"},
	"sum": {'U', "∑"}, "prod": {'U', "∏"}, "^^^": {'U', "⋀"}, "vvv": {'U', "⋁"}, "nnn": {'U', "⋂"}, "uuu": {'U', "⋃"},
	"int": {'o', "∫"}, "iint": {'o', "∬"}, "iiint": {'o', "∭"}, "oint": {'o', "∮"},
	// relations
	"=": {'o', "="}, "!=": {'o', "≠"}, "<": {'o', "<"}, ">": {'o', ">"}, "<=": {'o', "≤"}, ">=": {'o', "≥"}, "mlt": {'o', "≪"},
	"mgt": {'o', "≫"}, "-<": {'o', "≺"}, ">-": {'o', "≻"}, "-<=": {'o', "⪯"}, ">-=": {'o', "⪰"}, "in": {'o', "∈"}, "!in": {'o', "∉"},
	"sub": {'o', "⊂"}, "sup": {'o', "⊃"}, "sube": {'o', "⊆"}, "supe": {'o', "⊇"}, "-=": {'o', "≡"}, "~=": {'o', "≅"},
	"~~": {'o', "≈"}, "~": {'o', "∼"}, "prop": {'o', "∝"}, "|--": {'o', "⊢"}, "|==": {'o', "⊨"},
	// logic
	"and": {'n', "and"}, "or": {'n', "or"}, "not": {'o', "¬"}, "=>": {'o', "⇒"}, "if": {'n', "if"}, "<=>": {'o', "⇔"},
	"AA": {'o', "∀"}, "EE": {'o', "∃"}, "_|_": {'o', "⊥"}, "TT": {'o', "⊤"},
	// misc
	"oo": {'i', "∞"}, "del": {'o', "∂"}, "grad": {'o', "∇"}, "+-": {'o', "±"}, "-+": {'o', "∓"}, "O/": {'o', "∅"},
	"aleph": {'i', "ℵ"}, ":.": {'o', "∴"}, ":'": {'o', "∵"}, "/_": {'o', "∠"}, "/_\\": {'o', "△"}, "'": {'o', "′"},
	"quad": {'o', "\u2003"}, "qquad": {'o', "\u2003\u2003"}, "cdots": {'o', "⋯"}, "vdots": {'o', "⋮"}, "ddots": {'o', "⋱"},
	"...": {'o', "…"}, "diamond": {'o', "⋄"}, "square": {'o', "□"}, "|__": {'o', "⌊"}, "__|": {'o', "⌋"}, "|~": {'o', "⌈"}, "~|": {'o', "⌉"},
	"CC": {'i', "ℂ"}, "NN": {'i', "ℕ"}, "QQ": {'i', "ℚ"}, "RR": {'i', "ℝ"}, "ZZ": {'i', "ℤ"}, "dx": {'n', "dx"}, "dy": {'n', "dy"}, "dt": {'n', "dt"},
	// arrows
	"uarr": {'o', "↑"}, "darr": {'o', "↓"}, "rarr": {'o', "→"}, "->": {'o', "→"}, ">->": {'o', "↣"}, "->>": {'o', "↠"},
	">->>": {'o', "⤖"}, "|->": {'o', "↦"}, "larr": {'o', "←"}, "harr": {'o', "↔"}, "rArr": {'o', "⇒"}, "lArr": {'o', "⇐"}, "hArr": {'o', "⇔"},
	// functions
	"sin": {'f', "sin"}, "cos": {'f', "cos"}, "tan": {'f', "tan"}, "sec": {'f', "sec"}, "csc": {'f', "csc"}, "cot": {'f', "cot"},
	"arcsin": {'f', "arcsin"}, "arccos": {'f', "arccos"}, "arctan": {'f', "arctan"}, "sinh": {'f', "sinh"}, "cosh": {'f', "cosh"},
	"tanh": {'f', "tanh"}, "exp": {'f', "exp"}, "log": {'f', "log"}, "ln": {'f', "ln"}, "det": {'f', "det"}, "dim": {'f', "dim"},
	"mod": {'f', "mod"}, "gcd": {'f', "gcd"}, "lcm": {'f', "lcm"}, "lub": {'f', "lub"}, "glb": {'f', "glb"},
	"lim": {'U', "lim"}, "Lim": {'U', "Lim"}, "min": {'U', "min"}, "max": {'U', "max"},
	// brackets
	"(": {'l', "("}, ")": {'r', ")"}, "[": {'l', "["}, "]": {'r', "]"}, "{": {'l', "{"}, "}": {'r', "}"},
	"(:": {'l', "⟨"}, ":)": {'r', "⟩"}, "<<": {'l', "⟨"}, ">>": {'r', "⟩"}, "{:": {'l', ""}, ":}": {'r', ""},
	// unary and binary
	"sqrt": {'u', "sqrt"}, "abs": {'u', "abs"}, "floor": {'u', "floor"}, "ceil": {'u', "ceil"}, "norm": {'u', "norm"},
	"text": {'u', "text"}, "root": {'b', "root"}, "frac": {'b', "frac"}, "stackrel": {'b', "stackrel"}, "overset": {'b', "overset"},
	"underset": {'b', "underset"}, "color": {'b', "color"},
	"hat": {'a', "^"}, "bar": {'a', "¯"}, "vec": {'a', "→"}, "tilde": {'a', "~"}, "dot": {'a', "."}, "ddot": {'a', ".."},
	"overline": {'a', "¯"}, "ul": {'a', "_"}, "underline": {'a', "_"}, "obrace": {'a', "⏞"}, "ubrace": {'a', "⏟"},
	"bb": {'F', "bold"}, "bbb": {'F', "double-struck"}, "cc": {'F', "script"}, "tt": {'F', "monospace"}, "fr": {'F', "fraktur"},
	"sf": {'F', "sans-serif"}, "rm": {'F', "normal"},
}

var amKeys = func() []string {
	k := make([]string, 0, len(amSyms))
	for s := range amSyms {
		k = append(k, s)
	}
	sort.Slice(k, func(i, j int) bool { return len(k[i]) > len(k[j]) })
	return k
}()

type amTok struct {
	k byte // as amSym, plus 'v' a letter, 'N' a number, 'q' a quoted text, '/' '^' '_' ','
	v string
}

func amTokens(s string) []amTok {
	var out []amTok
	for i := 0; i < len(s); {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\n' {
			i++
			continue
		}
		if c == '"' {
			j := strings.IndexByte(s[i+1:], '"')
			if j < 0 {
				j = len(s) - i - 1
			}
			out = append(out, amTok{'q', s[i+1 : i+1+j]})
			i += j + 2
			continue
		}
		if strings.HasPrefix(s[i:], "text(") { // text(a b): its words as they are
			j := strings.IndexByte(s[i+5:], ')')
			if j < 0 {
				j = len(s) - i - 5
			}
			out = append(out, amTok{'q', s[i+5 : i+5+j]})
			i += 5 + j + 1
			continue
		}
		if c >= '0' && c <= '9' || c == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' {
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.' && j+1 < len(s) && s[j+1] >= '0' && s[j+1] <= '9') {
				j++
			}
			out = append(out, amTok{'N', s[i:j]})
			i = j
			continue
		}
		matched := false
		for _, k := range amKeys {
			if strings.HasPrefix(s[i:], k) {
				// a word symbol (sin, in) only as a whole word or before a non-letter
				if isASCIILetter(k[0]) && i+len(k) < len(s) && isASCIILetter(s[i+len(k)]) && amSyms[k].k != 'f' && amSyms[k].k != 'u' && amSyms[k].k != 'b' && amSyms[k].k != 'a' && amSyms[k].k != 'F' && amSyms[k].k != 'U' {
					continue
				}
				sy := amSyms[k]
				out = append(out, amTok{sy.k, k})
				i += len(k)
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		switch c {
		case '/', '^', '_', ',', '|':
			out = append(out, amTok{c, string(c)})
			i++
			continue
		}
		r := []rune(s[i:])[0]
		n := len(string(r))
		if unicode.IsLetter(r) {
			out = append(out, amTok{'v', string(r)})
		} else {
			out = append(out, amTok{'o', string(r)})
		}
		i += n
	}
	return out
}

func isASCIILetter(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

type amParser struct {
	toks  []amTok
	i     int
	inAbs bool // inside |…|: the next | closes it
}

func (p *amParser) peek() *amTok {
	if p.i < len(p.toks) {
		return &p.toks[p.i]
	}
	return nil
}

// expr reads intermediate expressions up to a right bracket (inBrackets) or the end.
func (p *amParser) expr(inBrackets bool) string {
	var b strings.Builder
	for t := p.peek(); t != nil; t = p.peek() {
		if t.k == 'r' {
			if inBrackets {
				break
			}
			p.i++
			b.WriteString(mo(amSyms[t.v].out))
			continue
		}
		if t.k == '|' && inBrackets && p.inAbs {
			break
		}
		x := p.inter()
		if t := p.peek(); t != nil && t.k == '/' { // a/b
			p.i++
			y := p.inter()
			x = "<mfrac>" + unwrap(x) + unwrap(y) + "</mfrac>"
		}
		b.WriteString(x)
	}
	return b.String()
}

// inter is a simple expression with its _ and ^ scripts.
func (p *amParser) inter() string {
	startTok := p.peek()
	under := startTok != nil && startTok.k == 'U'
	x := p.simple()
	var sub, sup string
	hasSub, hasSup := false, false
	if t := p.peek(); t != nil && t.k == '_' {
		p.i++
		sub, hasSub = unwrap(p.simple()), true
	}
	if t := p.peek(); t != nil && t.k == '^' {
		p.i++
		sup, hasSup = unwrap(p.simple()), true
	}
	switch {
	case hasSub && hasSup && under:
		return "<munderover>" + x + sub + sup + "</munderover>"
	case hasSub && under:
		return "<munder>" + x + sub + "</munder>"
	case hasSup && under:
		return "<mover>" + x + sup + "</mover>"
	case hasSub && hasSup:
		return "<msubsup>" + x + sub + sup + "</msubsup>"
	case hasSub:
		return "<msub>" + x + sub + "</msub>"
	case hasSup:
		return "<msup>" + x + sup + "</msup>"
	}
	return x
}

// unwrap drops the brackets of a bracketed group that is a fraction's part
// or a script: (a+b)/2 draws a+b over 2.
func unwrap(x string) string {
	const pre = `<mrow data-am-group="1">`
	if strings.HasPrefix(x, pre) {
		inner := strings.TrimSuffix(strings.TrimPrefix(x, pre), "</mrow>")
		// drop the first and last <mo fence> of the group
		if strings.HasPrefix(inner, `<mo fence="true">`) {
			if e := strings.Index(inner, "</mo>"); e >= 0 {
				inner = inner[e+5:]
			}
			if k := strings.LastIndex(inner, `<mo fence="true">`); k >= 0 && strings.HasSuffix(inner, "</mo>") {
				inner = inner[:k]
			}
		}
		return "<mrow>" + inner + "</mrow>"
	}
	return x
}

func (p *amParser) simple() string {
	t := p.peek()
	if t == nil {
		return "<mrow></mrow>"
	}
	p.i++
	switch t.k {
	case 'v':
		return "<mi>" + html.EscapeString(t.v) + "</mi>"
	case 'N':
		return "<mn>" + t.v + "</mn>"
	case 'q':
		return "<mtext>" + html.EscapeString(t.v) + "</mtext>"
	case 'i':
		return "<mi>" + amSyms[t.v].out + "</mi>"
	case 'o', 'U':
		if s, ok := amSyms[t.v]; ok {
			if t.k == 'U' {
				return `<mo movablelimits="true">` + html.EscapeString(s.out) + `</mo>`
			}
			return mo(s.out)
		}
		return mo(t.v)
	case 'n':
		return "<mtext>" + amSyms[t.v].out + "</mtext>"
	case ',', '/', '^', '_':
		return mo(t.v)
	case 'f':
		return `<mi mathvariant="normal">` + amSyms[t.v].out + `</mi><mo>&#x2061;</mo>`
	case '|':
		if p.inAbs {
			return mo("|")
		}
		save := p.inAbs
		p.inAbs = true
		in := p.expr(true)
		p.inAbs = save
		if q := p.peek(); q != nil && q.k == '|' {
			p.i++
			return `<mrow data-am-group="1"><mo fence="true">|</mo>` + in + `<mo fence="true">|</mo></mrow>`
		}
		return mo("|") + in
	case 'l':
		save := p.inAbs
		p.inAbs = false
		if m := p.matrix(amSyms[t.v].out); m != "" {
			p.inAbs = save
			return m
		}
		in := p.expr(true)
		p.inAbs = save
		close := ""
		if q := p.peek(); q != nil && q.k == 'r' {
			p.i++
			close = amSyms[q.v].out
		}
		return `<mrow data-am-group="1">` + fenceAM(amSyms[t.v].out) + in + fenceAM(close) + `</mrow>`
	case 'u':
		x := p.simple()
		switch t.v {
		case "sqrt":
			return "<msqrt>" + unwrap(x) + "</msqrt>"
		case "text":
			return "<mtext>" + html.EscapeString(plainText(x)) + "</mtext>"
		case "abs":
			return `<mrow><mo>|</mo>` + unwrap(x) + `<mo>|</mo></mrow>`
		case "floor":
			return `<mrow><mo>⌊</mo>` + unwrap(x) + `<mo>⌋</mo></mrow>`
		case "ceil":
			return `<mrow><mo>⌈</mo>` + unwrap(x) + `<mo>⌉</mo></mrow>`
		case "norm":
			return `<mrow><mo>‖</mo>` + unwrap(x) + `<mo>‖</mo></mrow>`
		}
	case 'a':
		x := unwrap(p.simple())
		s := amSyms[t.v]
		if t.v == "ul" || t.v == "underline" || t.v == "ubrace" {
			return `<munder accentunder="true">` + x + mo(s.out) + `</munder>`
		}
		return `<mover accent="true">` + x + mo(s.out) + `</mover>`
	case 'F':
		x := unwrap(p.simple())
		return `<mstyle mathvariant="` + amSyms[t.v].out + `">` + x + `</mstyle>`
	case 'b':
		a := unwrap(p.simple())
		b := unwrap(p.simple())
		switch t.v {
		case "frac":
			return "<mfrac>" + a + b + "</mfrac>"
		case "root":
			return "<mroot>" + b + a + "</mroot>"
		case "stackrel", "overset":
			return "<mover>" + b + a + "</mover>"
		case "underset":
			return "<munder>" + b + a + "</munder>"
		case "color":
			return `<mstyle mathcolor="` + html.EscapeString(plainText(a)) + `">` + b + `</mstyle>`
		}
	}
	return mo(t.v)
}

func fenceAM(s string) string {
	if s == "" {
		return ""
	}
	return `<mo fence="true">` + html.EscapeString(s) + `</mo>`
}

// matrix reads [[a,b],[c,d]] (or ((a,b),(c,d))) after its opening bracket;
// "" (and nothing read) when what follows is not one.
func (p *amParser) matrix(open string) string {
	start := p.i
	var rows [][]string
	for {
		t := p.peek()
		if t == nil || t.k != 'l' {
			break
		}
		p.i++
		var row []string
		for {
			var cell strings.Builder
			depth := 0
			for q := p.peek(); q != nil; q = p.peek() {
				if depth == 0 && (q.k == ',' || q.k == 'r') {
					break
				}
				if q.k == 'l' {
					depth++
				}
				if q.k == 'r' {
					depth--
				}
				cell.WriteString(p.inter())
			}
			row = append(row, cell.String())
			q := p.peek()
			if q == nil {
				p.i = start
				return ""
			}
			p.i++
			if q.k == 'r' {
				break
			}
		}
		rows = append(rows, row)
		if q := p.peek(); q != nil && q.k == ',' {
			p.i++
			continue
		}
		break
	}
	q := p.peek()
	if len(rows) < 1 || q == nil || q.k != 'r' || len(rows) == 1 && len(rows[0]) == 1 {
		p.i = start
		return ""
	}
	for _, r := range rows[1:] {
		if len(r) != len(rows[0]) {
			p.i = start
			return ""
		}
	}
	p.i++
	var b strings.Builder
	b.WriteString(`<mrow>` + fenceAM(open) + `<mtable>`)
	for _, r := range rows {
		b.WriteString("<mtr>")
		for _, c := range r {
			b.WriteString("<mtd>" + c + "</mtd>")
		}
		b.WriteString("</mtr>")
	}
	b.WriteString(`</mtable>` + fenceAM(amSyms[q.v].out) + `</mrow>`)
	return b.String()
}

// plainText is the text inside a converted bit of MathML.
func plainText(x string) string {
	var b strings.Builder
	in := false
	for _, r := range x {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return html.UnescapeString(b.String())
}
