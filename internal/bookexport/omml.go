package bookexport

import (
	"encoding/xml"
	"strconv"
	"strings"
	"unicode"

	"github.com/felipeg48/simple-ideas/internal/mathml"
)

// Word's own equations (OMML, Office Math Markup) for the .docx. The LaTeX is
// read by internal/mathml, the reader every other output uses, and the MathML
// it writes is turned into OMML element by element: fractions, scripts,
// roots, Greek and operator symbols, sums and integrals with their limits,
// functions, \left…\right, accents, text, fonts, matrices and cases. A
// formula with a command internal/mathml does not know has no OMML (ok is
// false): the .docx shows its LaTeX, as before.

// mnode is one MathML element.
type mnode struct {
	name string
	attr map[string]string
	kids []*mnode
	text string
}

func parseMathML(s string) (*mnode, error) {
	dec := xml.NewDecoder(strings.NewReader(s))
	root := &mnode{}
	stack := []*mnode{root}
	for {
		tok, err := dec.Token()
		if tok == nil {
			if len(stack) != 1 || len(root.kids) != 1 {
				return nil, xml.UnmarshalError("not one MathML element")
			}
			return root.kids[0], nil
		}
		if err != nil {
			return nil, err
		}
		top := stack[len(stack)-1]
		switch t := tok.(type) {
		case xml.StartElement:
			n := &mnode{name: t.Name.Local, attr: map[string]string{}}
			for _, a := range t.Attr {
				n.attr[a.Name.Local] = a.Value
			}
			top.kids = append(top.kids, n)
			stack = append(stack, n)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			top.text += string(t)
		}
	}
}

// OMML is a LaTeX formula as an <m:oMath> element (inside <m:oMathPara> for
// display math); ok is false when the formula is outside what it converts.
func OMML(tex string, display bool) (string, bool) {
	ml, err := mathml.TeX(tex, display)
	if err != nil {
		return "", false
	}
	root, err := parseMathML(ml)
	if err != nil || root.name != "math" || len(root.kids) != 1 || len(root.kids[0].kids) == 0 {
		return "", false
	}
	o := &omml{ok: true}
	body := o.one(root.kids[0].kids[0]) // <math><semantics><mrow>…</mrow><annotation>
	if !o.ok || body == "" {
		return "", false
	}
	out := `<m:oMath>` + body + `</m:oMath>`
	if display {
		out = `<m:oMathPara>` + out + `</m:oMathPara>`
	}
	return out, true
}

type omml struct{ ok bool }

const funcApply = "\u2061" // the invisible "function application" after sin, log, …

func isApply(n *mnode) bool { return n.name == "mo" && n.text == funcApply }

// largeOp reports a big operator drawn as a symbol (∑, ∫), not a word (lim).
func largeOp(n *mnode) bool {
	if n.name != "mo" || n.attr["largeop"] != "true" {
		return false
	}
	for _, r := range n.text {
		if unicode.IsLetter(r) {
			return false
		}
	}
	return n.text != ""
}

// scripted is n's children without the function-application mark, which
// internal/mathml leaves beside a function's name (\sin^2).
func scripted(n *mnode) []*mnode {
	var out []*mnode
	for _, k := range n.kids {
		if !isApply(k) {
			out = append(out, k)
		}
	}
	return out
}

// seq writes a row of elements.
func (o *omml) seq(kids []*mnode) string {
	var b strings.Builder
	for i := 0; i < len(kids); i++ {
		k := kids[i]
		if isApply(k) {
			continue
		}
		// sin x: the function and what it applies to
		if k.name == "mi" && i+1 < len(kids) && isApply(kids[i+1]) {
			arg := ""
			if i+2 < len(kids) {
				arg = o.one(kids[i+2])
			}
			b.WriteString(`<m:func><m:fName>` + o.one(k) + `</m:fName><m:e>` + arg + `</m:e></m:func>`)
			i += 2
			continue
		}
		// a sum or an integral: its limits, and the rest of the row under it
		switch k.name {
		case "munderover", "munder", "mover", "msubsup", "msub", "msup":
			if s := scripted(k); len(s) >= 2 && largeOp(s[0]) {
				loc, sub, sup := "subSup", "", ""
				if k.name[1] == 'u' || k.name[1] == 'o' {
					loc = "undOvr"
				}
				switch k.name {
				case "munderover", "msubsup":
					if len(s) != 3 {
						o.ok = false
						return ""
					}
					sub, sup = o.one(s[1]), o.one(s[2])
				case "munder", "msub":
					sub = o.one(s[1])
				default:
					sup = o.one(s[1])
				}
				pr := `<m:chr m:val="` + xattr(s[0].text) + `"/><m:limLoc m:val="` + loc + `"/>`
				if sub == "" {
					pr += `<m:subHide m:val="1"/>`
				}
				if sup == "" {
					pr += `<m:supHide m:val="1"/>`
				}
				b.WriteString(`<m:nary><m:naryPr>` + pr + `</m:naryPr><m:sub>` + sub + `</m:sub><m:sup>` + sup + `</m:sup><m:e>` + o.seq(kids[i+1:]) + `</m:e></m:nary>`)
				return b.String()
			}
		}
		b.WriteString(o.one(k))
	}
	return b.String()
}

func mrun(pr, t string) string {
	if t == "" {
		return ""
	}
	if pr != "" {
		pr = `<m:rPr>` + pr + `</m:rPr>`
	}
	return `<m:r>` + pr + `<m:t xml:space="preserve">` + x(t) + `</m:t></m:r>`
}

// ommlFonts are \mathbf, \mathbb, … as run properties.
var ommlFonts = map[string]string{
	"normal": `<m:sty m:val="p"/>`, "bold": `<m:sty m:val="b"/>`, "italic": `<m:sty m:val="i"/>`, "bold-italic": `<m:sty m:val="bi"/>`,
	"double-struck": `<m:scr m:val="double-struck"/>`, "script": `<m:scr m:val="script"/>`, "fraktur": `<m:scr m:val="fraktur"/>`,
	"sans-serif": `<m:scr m:val="sans-serif"/>`, "monospace": `<m:scr m:val="monospace"/>`,
}

// ommlAccents are the marks internal/mathml writes over a letter, as the
// combining characters Word's accents take.
var ommlAccents = map[string]string{"^": "\u0302", "→": "\u20d7", "←": "\u20d6", "˙": "\u0307", "¨": "\u0308", "~": "\u0303",
	"´": "\u0301", "`": "\u0300", "˘": "\u0306", "ˇ": "\u030c"}

// args checks an element has n children and writes each.
func (o *omml) args(kids []*mnode, n int) []string {
	out := make([]string, n)
	if len(kids) != n {
		o.ok = false
		return out
	}
	for i, k := range kids {
		out[i] = o.one(k)
	}
	return out
}

// one writes one element.
func (o *omml) one(n *mnode) string {
	switch n.name {
	case "mrow":
		kids, beg, end, fenced := n.kids, "", "", false
		if len(kids) > 0 && kids[0].attr["fence"] == "true" {
			beg, kids, fenced = kids[0].text, kids[1:], true
		}
		if len(kids) > 0 && kids[len(kids)-1].attr["fence"] == "true" {
			end, kids, fenced = kids[len(kids)-1].text, kids[:len(kids)-1], true
		}
		if len(kids) == 3 && kids[0].text == "(" && kids[2].text == ")" && kids[1].name == "mfrac" { // \binom
			beg, end, kids, fenced = "(", ")", kids[1:2], true
		}
		in := o.seq(kids)
		switch {
		case fenced:
			return `<m:d><m:dPr><m:begChr m:val="` + xattr(beg) + `"/><m:endChr m:val="` + xattr(end) + `"/></m:dPr><m:e>` + in + `</m:e></m:d>`
		case strings.Contains(n.attr["style"], "border"): // \boxed
			return `<m:borderBox><m:e>` + in + `</m:e></m:borderBox>`
		}
		return in
	case "mi":
		pr := ommlFonts[n.attr["mathvariant"]]
		if pr == "" && len([]rune(n.text)) > 1 {
			pr = ommlFonts["normal"]
		}
		return mrun(pr, n.text)
	case "mn":
		return mrun("", n.text)
	case "mo":
		if isApply(n) {
			return ""
		}
		if n.attr["largeop"] == "true" && !largeOp(n) { // lim, max: a word
			return mrun(ommlFonts["normal"], n.text)
		}
		return mrun("", n.text)
	case "mtext":
		return mrun(`<m:nor/>`, n.text)
	case "mspace":
		em, _ := strconv.ParseFloat(strings.TrimSuffix(n.attr["width"], "em"), 64)
		switch {
		case em < 0.1:
			return ""
		case em < 0.3:
			return mrun("", "\u2009")
		case em < 1:
			return mrun("", "\u2002")
		}
		return mrun("", strings.Repeat("\u2003", int(em)))
	case "mfrac":
		a := o.args(n.kids, 2)
		pr := ""
		if n.attr["linethickness"] == "0" {
			pr = `<m:fPr><m:type m:val="noBar"/></m:fPr>`
		}
		return `<m:f>` + pr + `<m:num>` + a[0] + `</m:num><m:den>` + a[1] + `</m:den></m:f>`
	case "msup":
		a := o.args(scripted(n), 2)
		return `<m:sSup><m:e>` + a[0] + `</m:e><m:sup>` + a[1] + `</m:sup></m:sSup>`
	case "msub":
		a := o.args(scripted(n), 2)
		return `<m:sSub><m:e>` + a[0] + `</m:e><m:sub>` + a[1] + `</m:sub></m:sSub>`
	case "msubsup":
		a := o.args(scripted(n), 3)
		return `<m:sSubSup><m:e>` + a[0] + `</m:e><m:sub>` + a[1] + `</m:sub><m:sup>` + a[2] + `</m:sup></m:sSubSup>`
	case "msqrt":
		return `<m:rad><m:radPr><m:degHide m:val="1"/></m:radPr><m:deg/><m:e>` + o.seq(n.kids) + `</m:e></m:rad>`
	case "mroot":
		a := o.args(n.kids, 2)
		return `<m:rad><m:deg>` + a[1] + `</m:deg><m:e>` + a[0] + `</m:e></m:rad>`
	case "mover", "munder":
		a := o.args(scripted(n), 2)
		if !o.ok {
			return ""
		}
		over, mark := n.name == "mover", scripted(n)[1].text
		switch {
		case n.attr["accent"] == "true" && mark == "¯":
			return `<m:bar><m:barPr><m:pos m:val="top"/></m:barPr><m:e>` + a[0] + `</m:e></m:bar>`
		case n.attr["accentunder"] == "true":
			return `<m:bar><m:barPr><m:pos m:val="bot"/></m:barPr><m:e>` + a[0] + `</m:e></m:bar>`
		case n.attr["accent"] == "true" && ommlAccents[mark] != "":
			return `<m:acc><m:accPr><m:chr m:val="` + ommlAccents[mark] + `"/></m:accPr><m:e>` + a[0] + `</m:e></m:acc>`
		case mark == "⏞":
			return `<m:groupChr><m:groupChrPr><m:chr m:val="⏞"/><m:pos m:val="top"/><m:vertJc m:val="bot"/></m:groupChrPr><m:e>` + a[0] + `</m:e></m:groupChr>`
		case mark == "⏟":
			return `<m:groupChr><m:groupChrPr><m:chr m:val="⏟"/><m:pos m:val="bot"/><m:vertJc m:val="top"/></m:groupChrPr><m:e>` + a[0] + `</m:e></m:groupChr>`
		case over:
			return `<m:limUpp><m:e>` + a[0] + `</m:e><m:lim>` + a[1] + `</m:lim></m:limUpp>`
		}
		return `<m:limLow><m:e>` + a[0] + `</m:e><m:lim>` + a[1] + `</m:lim></m:limLow>`
	case "munderover":
		a := o.args(scripted(n), 3)
		return `<m:limUpp><m:e><m:limLow><m:e>` + a[0] + `</m:e><m:lim>` + a[1] + `</m:lim></m:limLow></m:e><m:lim>` + a[2] + `</m:lim></m:limUpp>`
	case "mtable":
		cols := 0
		for _, r := range n.kids {
			cols = max(cols, len(r.kids))
		}
		if cols == 0 {
			return ""
		}
		jc := "center"
		if strings.HasPrefix(n.attr["columnalign"], "left") { // cases
			jc = "left"
		}
		var b strings.Builder
		b.WriteString(`<m:m><m:mPr><m:mcs><m:mc><m:mcPr><m:count m:val="` + strconv.Itoa(cols) + `"/><m:mcJc m:val="` + jc + `"/></m:mcPr></m:mc></m:mcs></m:mPr>`)
		for _, r := range n.kids {
			b.WriteString(`<m:mr>`)
			for c := 0; c < cols; c++ {
				cell := ""
				if c < len(r.kids) {
					cell = o.seq(r.kids[c].kids)
				}
				b.WriteString(`<m:e>` + cell + `</m:e>`)
			}
			b.WriteString(`</m:mr>`)
		}
		b.WriteString(`</m:m>`)
		return b.String()
	}
	o.ok = false // <merror>, or an element this does not know
	return ""
}
