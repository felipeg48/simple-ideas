package deck

import (
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/felipeg48/simple-ideas/internal/mathml"
)

// AsciiDoc inline substitutions, in Asciidoctor's order: passthroughs,
// special characters, quotes (bold, italic, monospace, highlight, super-
// and subscript, roles, curved quotes), replacements ((C), --, ..., ->,
// curly apostrophes), macros (links, xrefs, anchors, images, footnotes,
// kbd/btn/menu, stem, index terms) and hard breaks. The result is Markdown
// for what Markdown says the same way (bold, italic, code, links, images,
// footnotes) and inline HTML for the rest; any other Markdown-significant
// character in the text is escaped, so the Markdown reader never adds
// formatting the author did not write.

// placeholder delimiters: private-use runes that never occur in a source
const (
	phOpen  = '\uE000'
	phClose = '\uE001'
)

type adocInl struct {
	c     *adocConv
	ph    []string // finished pieces, referenced from the text by index
	line  int
	plain bool // a context without Markdown (alt text, titles in attributes): HTML pieces only
}

func (in *adocInl) hold(s string) string {
	in.ph = append(in.ph, s)
	return string(phOpen) + fmt.Sprint(len(in.ph)-1) + string(phClose)
}

// restore puts the held pieces back (they may hold pieces themselves).
func (in *adocInl) restore(s string) string {
	for k := 0; k < 8 && strings.ContainsRune(s, phOpen); k++ {
		var b strings.Builder
		for {
			i := strings.IndexRune(s, phOpen)
			if i < 0 {
				b.WriteString(s)
				break
			}
			j := strings.IndexRune(s[i:], phClose)
			if j < 0 {
				b.WriteString(s)
				break
			}
			b.WriteString(s[:i])
			var n int
			fmt.Sscan(s[i+len(string(phOpen)):i+j], &n)
			if n >= 0 && n < len(in.ph) {
				b.WriteString(in.ph[n])
			}
			s = s[i+j+len(string(phClose)):]
		}
		s = b.String()
	}
	return s
}

var (
	adocTriplePassRE = regexp.MustCompile(`\+\+\+([\s\S]+?)\+\+\+`)
	adocPassMacroRE  = regexp.MustCompile(`pass:([a-z,]*)\[((?:\\\]|[^\]])*)\]`)
	adocDoublePassRE = regexp.MustCompile(`\+\+([\s\S]+?)\+\+`)
	adocDollarPassRE = regexp.MustCompile(`\$\$([\s\S]+?)\$\$`) // the legacy $$text$$, as ++text++
	adocSinglePassRE = regexp.MustCompile(`(^|[^\w+\\])\+([^\s+](?:[^+]*?[^\s+])?)\+($|[^\w+])`)
	adocStemRE       = regexp.MustCompile(`(\\)?(stem|latexmath|asciimath):\[((?:\\\]|[^\]])*)\]`)
	adocBacktickURE  = regexp.MustCompile("``([\\s\\S]+?)``")
	adocBacktickRE   = regexp.MustCompile("(^|[^\\w`\\\\])(?:\\[([^\\]]*)\\])?`([^`\\s](?:[^`]*?[^`\\s])?)`($|[^\\w`])")
	adocLinkMacroRE  = regexp.MustCompile(`(\\)?(?:link:|mailto:)?((?:https?|ftp|irc|file)://[^\s\[\]<>"]+|mailto:[^\s\[]+|link:[^\s\[]+|[^\s\[]+@[^\s\[]+\.\w+)\[((?:\\\]|[^\]])*)\]`)
	adocLinkPrefixRE = regexp.MustCompile(`(\\)?(link|mailto):([^\s\[]+)\[((?:\\\]|[^\]])*)\]`)
	adocBareURLRE    = regexp.MustCompile(`(^|[\s(>])(\\)?((?:https?|ftp|irc)://[^\s\[\]<>"]*[^\s\[\]<>".,;:!?)])`)
	adocAngleURLRE   = regexp.MustCompile(`&lt;((?:https?|ftp)://[^\s&]+)&gt;`)
	adocEmailRE      = regexp.MustCompile(`(^|[\s(>])(\\)?([\w.%+-]+@[\w-]+(?:\.[\w-]+)*\.[a-zA-Z]{2,})\b`)
	adocXrefRE       = regexp.MustCompile(`(\\)?&lt;&lt;([^\s,&>][^,&]*?)(?:,\s*([^&]*?))?&gt;&gt;`)
	adocXrefMacroRE  = regexp.MustCompile(`(\\)?xref:([^\s\[]+)\[((?:\\\]|[^\]])*)\]`)
	adocAnchorRE     = adocLazy(`(\\)?(?:\[\[([\p{L}_:][\p{L}\p{M}\p{N}_:.-]*)(?:,\s*([^\]]+))?\]\]|anchor:([\p{L}_:][\p{L}\p{M}\p{N}_:.-]*)\[([^\]]*)\])`)
	adocBiblioRE     = adocLazy(`\[\[\[([\p{L}_:][\p{L}\p{M}\p{N}_:.-]*)(?:,\s*([^\]]+))?\]\]\]`)
	adocImgMacroRE   = regexp.MustCompile(`(\\)?image:([^:\s\[][^\s\[]*)\[((?:\\\]|[^\]])*)\]`)
	adocFootnoteRE   = regexp.MustCompile(`(\\)?footnote(?:ref)?:([\w-]*)\[((?:\\\]|\[[^\[\]]*\]|[^\]])*)\]`) // to the matching ]: the text may hold a macro, https://x.org[link]
	adocKbdRE        = regexp.MustCompile(`(\\)?kbd:\[((?:\\\]|[^\]])+?)\]`)
	adocBtnRE        = regexp.MustCompile(`(\\)?btn:\[((?:\\\]|[^\]])+?)\]`)
	adocMenuRE       = regexp.MustCompile(`(\\)?menu:([^\s\[]+)\[((?:\\\]|[^\]])*)\]`)
	adocMenuInlRE    = regexp.MustCompile(`(\\)?"([^"\s][^"]*?\s+&gt;\s+[^"]+)"`)
	adocIconRE       = regexp.MustCompile(`(\\)?icon:([\w-]+)\[([^\]]*)\]`)
	adocHardBreakRE  = regexp.MustCompile(` \+$`)
)

// quote patterns, unconstrained (doubled marks) before constrained.
type adocQuote struct {
	re  *regexp.Regexp
	tag string // strong, em, code, mark, sup, sub
}

func quoteRE(mark string, constrained bool) *regexp.Regexp {
	m := regexp.QuoteMeta(mark)
	role := `(?:\[([^\]]+)\])?`
	if !constrained {
		return regexp.MustCompile(`(\\\\?)?` + role + m + m + `([\s\S]+?)` + m + m)
	}
	// constrained: a word boundary outside, no space just inside
	return regexp.MustCompile(`(^|[^\p{L}\p{N}_;:}` + m + `\\])` + role + m + `(\S|\S[\s\S]*?\S)` + m + `($|[^\p{L}\p{N}_` + m + `])`)
}

var (
	adocStrongU    = sync.OnceValue(func() *regexp.Regexp { return quoteRE("*", false) })
	adocStrongC    = sync.OnceValue(func() *regexp.Regexp { return quoteRE("*", true) })
	adocEmU        = sync.OnceValue(func() *regexp.Regexp { return quoteRE("_", false) })
	adocEmC        = sync.OnceValue(func() *regexp.Regexp { return quoteRE("_", true) })
	adocMarkU      = sync.OnceValue(func() *regexp.Regexp { return quoteRE("#", false) })
	adocMarkC      = sync.OnceValue(func() *regexp.Regexp { return quoteRE("#", true) })
	adocRoleSpanRE = sync.OnceValue(func() []*regexp.Regexp {
		var out []*regexp.Regexp
		for _, m := range []string{"#", `\*`, "_"} {
			out = append(out, regexp.MustCompile(`(^|[^\p{L}\p{N}_\]])\[(\.[^\]]+)\](`+m+`)(\S|\S.*?\S)`+m))
		}
		return out
	})
	adocSupRE   = regexp.MustCompile(`(\\)?(?:\[([^\]]+)\])?\^(\S+?)\^`)
	adocSubRE   = regexp.MustCompile(`(\\)?(?:\[([^\]]+)\])?~(\S+?)~`)
	adocCurlyDq = regexp.MustCompile("(^|[^\\w])\"`(\\S|\\S.*?\\S)`\"")
	adocCurlySq = regexp.MustCompile("(^|[^\\w])'`(\\S|\\S.*?\\S)`'")
)

// inline converts one block's text (lines joined by \n) to Markdown.
func (c *adocConv) inline(text string, line int) string {
	in := &adocInl{c: c, line: line}
	return in.run(text)
}

// inlineHTML converts text where Markdown is not read (an attribute value,
// alt text): the same substitutions, as plain HTML.
func (c *adocConv) inlinePlain(text string) string {
	in := &adocInl{c: c, plain: true}
	s := in.run(text)
	return s
}

// literal is text shown exactly as written: HTML-escaped, and in Markdown
// every mark Markdown would read escaped too (+*this*+ stays *this*).
func (in *adocInl) literal(t string) string {
	t = html.EscapeString(t)
	if in.plain {
		return t
	}
	return adocMDPunctRE.ReplaceAllString(t, `\$0`)
}

// adocUnknownMacroRE finds a name:target[...] left after the macros si reads
// were converted (and held); adocKnownMacros are the names never warned on.
var adocUnknownMacroRE = regexp.MustCompile(`(^|[^\w\\:/.])([a-z][\w-]+):(?:[^\s\[\]:]*)\[`)

var adocKnownMacros = map[string]bool{"link": true, "mailto": true, "image": true, "footnote": true, "footnoteref": true,
	"kbd": true, "btn": true, "menu": true, "xref": true, "anchor": true, "pass": true, "stem": true, "latexmath": true,
	"asciimath": true, "indexterm": true, "indexterm2": true, "icon": true, "http": true, "https": true, "ftp": true,
	"irc": true, "file": true, "include": true}

var adocMDPunctRE = regexp.MustCompile("[\\\\`*_\\[\\]#!=~$|{}]")

func (in *adocInl) run(s string) string {
	c := in.c
	// 1. passthroughs: +++raw+++, pass:[raw], ++text++, +text+
	s = adocRepl(adocTriplePassRE, s, func(m string) string { return in.hold(m[3 : len(m)-3]) })
	s = adocDollarPassRE.ReplaceAllStringFunc(s, func(m string) string { return in.hold(in.literal(m[2 : len(m)-2])) })
	s = adocRepl(adocPassMacroRE, s, func(m string) string {
		g := adocPassMacroRE.FindStringSubmatch(m)
		body := strings.ReplaceAll(g[2], `\]`, "]")
		if strings.Contains(g[1], "q") || strings.Contains(g[1], "quotes") {
			return in.hold((&adocInl{c: c, line: in.line, plain: true}).run(body))
		}
		if strings.Contains(g[1], "c") {
			body = html.EscapeString(body)
		}
		return in.hold(body)
	})
	s = adocRepl(adocStemRE, s, func(m string) string {
		g := adocStemRE.FindStringSubmatch(m)
		if g[1] != "" {
			return in.hold(html.EscapeString(m[1:]))
		}
		return in.hold(c.math(g[2], strings.ReplaceAll(g[3], `\]`, "]"), false, in.line))
	})
	// "`curly`" and '`single`' quotes: before monospace, as in Asciidoctor
	s = replaceGroups(adocCurlyRE, s, func(g []string) string {
		o, cl := "&#8220;", "&#8221;"
		if g[2] == "'" {
			o, cl = "&#8216;", "&#8217;"
		}
		return g[1] + in.hold(o) + g[3] + in.hold(cl) + g[4]
	})
	s = adocRepl(adocBacktickURE, s, func(m string) string { return in.hold(in.code(m[2 : len(m)-2])) })
	s = replaceGroups(adocBacktickRE, s, func(g []string) string {
		body := g[3]
		if strings.HasPrefix(body, "+") && strings.HasSuffix(body, "+") && len(body) > 1 { // `+literal+`
			body = body[1 : len(body)-1]
		}
		code := in.code(body)
		if g[2] != "" {
			code = `<code class="` + html.EscapeString(adocRoles(g[2])) + `">` + html.EscapeString(body) + `</code>`
		}
		return g[1] + in.hold(code) + g[4]
	})
	s = adocRepl(adocDoublePassRE, s, func(m string) string { return in.hold(in.literal(m[2 : len(m)-2])) })
	s = replaceGroups(adocSinglePassRE, s, func(g []string) string { return g[1] + in.hold(in.literal(g[2])) + g[3] })

	// 2. special characters
	if in.plain {
		s = adocEscAll.Replace(s)
	} else { // Markdown reads & itself, and text read raw (map topics, timeline eras) keeps it plain
		s = adocEscAngle.Replace(s)
	}

	// macros that must not see quote marks in their targets (URLs with _ and *)
	s = in.userInline(s) // the project's (si.conf inline-macro.NAME) and si's own (term:)
	s = in.macros(s)
	if !in.plain && in.line > 0 {
		for _, g := range adocUnknownMacroRE.FindAllStringSubmatch(s, -1) {
			if !adocKnownMacros[strings.ToLower(g[2])] {
				c.warnf(in.line, "AsciiDoc: inline macro %s:[] is not converted (shown as written)", g[2])
			}
		}
	}

	// 3. quotes
	s = in.quotes(s)

	// 4. replacements
	s = in.replacements(s)

	// 5. hard breaks: " +" at the end of a line, or every line in a [%hardbreaks] paragraph
	lines := strings.Split(s, "\n")
	for i := range lines {
		if adocHardBreakRE.MatchString(lines[i]) || c.hardbreaks && i < len(lines)-1 {
			lines[i] = adocHardBreakRE.ReplaceAllString(lines[i], "") + in.hold("<br>")
		}
	}
	s = strings.Join(lines, "\n")

	// what is left is text: escape what Markdown would read
	if !in.plain {
		s = adocEscapeMD(s)
		s = strings.ReplaceAll(s, tokBackslash, in.hold(`\\`)) // {backslash}: the character, in Markdown
	} else {
		s = strings.ReplaceAll(s, `\`, "")
	}
	return in.restore(s)
}

// code is a code span.
func (in *adocInl) code(body string) string {
	if in.plain {
		return "<code>" + html.EscapeString(body) + "</code>"
	}
	ticks := "`"
	for strings.Contains(body, ticks) {
		ticks += "`"
	}
	pad := ""
	if strings.HasPrefix(body, "`") || strings.HasSuffix(body, "`") || strings.HasPrefix(body, " ") && strings.HasSuffix(body, " ") {
		pad = " "
	}
	return ticks + pad + body + pad + ticks
}

// replaceAt is ReplaceAllStringFunc with the byte offset of each match.
func replaceAt(re *regexp.Regexp, s string, f func(m string, at int) string) string {
	if adocSkip(re, s) {
		return s
	}
	var b strings.Builder
	last := 0
	for _, ix := range re.FindAllStringIndex(s, -1) {
		b.WriteString(s[last:ix[0]])
		b.WriteString(f(s[ix[0]:ix[1]], ix[0]))
		last = ix[1]
	}
	b.WriteString(s[last:])
	return b.String()
}

func replaceGroups(re *regexp.Regexp, s string, f func(g []string) string) string {
	if adocSkip(re, s) {
		return s
	}
	// run until stable: constrained patterns share their boundary characters
	for k := 0; k < 4; k++ {
		n := re.ReplaceAllStringFunc(s, func(m string) string { return f(re.FindStringSubmatch(m)) })
		if n == s {
			break
		}
		s = n
	}
	return s
}

func (in *adocInl) quotes(s string) string {
	tag := func(name, role, body string) string {
		cls := ""
		if i := strings.IndexByte(role, '#'); i >= 0 { // [#id.role]#text#: the span keeps its id
			id := role[i+1:]
			if j := strings.IndexAny(id, ".% "); j >= 0 {
				id = id[:j]
			}
			if id != "" {
				in.c.defineID(id, "", in.line)
				cls = ` id="` + html.EscapeString(id) + `"`
			}
		}
		if r := adocRoles(role); r != "" {
			cls += ` class="` + html.EscapeString(r) + `"`
		}
		body = in.quotes(body)
		if !in.plain && role == "" && (name == "strong" || name == "em") && mdFlankSafe(body) {
			mark := "**"
			if name == "em" {
				mark = "*"
			}
			return in.hold(mark) + body + in.hold(mark)
		}
		if !in.plain && role == "" && name == "mark" && body != "" && strings.TrimSpace(body) == body && !strings.ContainsAny(body, "=") && !strings.ContainsRune(body, phOpen) { // si's ==highlight==
			return in.hold("==") + body + in.hold("==")
		}
		if name == "span" && cls == "" {
			return body
		}
		return in.hold("<"+name+cls+">") + body + in.hold("</"+name+">")
	}
	unc := func(re *regexp.Regexp, name string) {
		s = adocRepl(re, s, func(m string) string {
			g := re.FindStringSubmatch(m)
			if g[1] != "" { // \**escaped**
				return strings.TrimPrefix(m, `\`)
			}
			return tag(name, g[2], g[3])
		})
	}
	con := func(re *regexp.Regexp, name string) {
		s = replaceGroups(re, s, func(g []string) string { return g[1] + tag(name, g[2], g[3]) + g[4] })
	}
	// [.role]#text# first: its ] must not serve as another quote's boundary
	for _, re := range adocRoleSpanRE() {
		s = adocRepl(re, s, func(m string) string {
			g := re.FindStringSubmatch(m)
			name := map[string]string{"#": "span", "*": "strong", "_": "em"}[g[3]]
			return g[1] + tag(name, g[2], g[4])
		})
	}
	unc(adocStrongU(), "strong")
	unc(adocEmU(), "em")
	s = adocRepl(adocMarkU(), s, func(m string) string {
		g := adocMarkU().FindStringSubmatch(m)
		if g[1] != "" {
			return strings.TrimPrefix(m, `\`)
		}
		if g[2] != "" {
			return tag("span", g[2], g[3])
		}
		return tag("mark", "", g[3])
	})
	con(adocStrongC(), "strong")
	con(adocEmC(), "em")
	s = replaceGroups(adocMarkC(), s, func(g []string) string {
		if g[2] != "" {
			return g[1] + tag("span", g[2], g[3]) + g[4]
		}
		return g[1] + tag("mark", "", g[3]) + g[4]
	})
	for _, q := range []struct {
		re   *regexp.Regexp
		name string
	}{{adocSupRE, "sup"}, {adocSubRE, "sub"}} {
		s = adocRepl(q.re, s, func(m string) string {
			g := q.re.FindStringSubmatch(m)
			if g[1] != "" {
				return m[1:]
			}
			return tag(q.name, g[2], g[3])
		})
	}
	s = replaceGroups(adocCurlyDq, s, func(g []string) string { return g[1] + "“" + g[2] + "”" })
	s = replaceGroups(adocCurlySq, s, func(g []string) string { return g[1] + "‘" + g[2] + "’" })
	return s
}

// mdFlankSafe reports whether **body** reads as bold in Markdown wherever
// it stands: no space or punctuation just inside the marks.
func mdFlankSafe(body string) bool {
	if body == "" || strings.ContainsRune(body, phOpen) && (strings.HasPrefix(body, string(phOpen)) || strings.HasSuffix(body, string(phClose))) {
		return false
	}
	f, _ := utf8.DecodeRuneInString(body)
	l, _ := utf8.DecodeLastRuneInString(body)
	ok := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	return ok(f) && ok(l)
}

func adocRoles(role string) string {
	var out []string
	for _, r := range strings.FieldsFunc(role, func(r rune) bool { return r == '.' || r == ' ' }) {
		if !strings.HasPrefix(r, "#") && !strings.HasPrefix(r, "%") {
			out = append(out, r)
		}
	}
	return strings.Join(out, " ")
}

// adocReplacer: Asciidoctor's replacements; an escaped form (\(C), \->)
// stays as written.
var adocCurlyRE = regexp.MustCompile("(^|[^\\w;:\"'`}])([\"'])`(\\S|\\S.*?\\S)`[\"']([^\\w\"'`]|$)")

var adocReplacer = []struct{ re, to string }{
	{`\(C\)`, "©"}, {`\(R\)`, "®"}, {`\(TM\)`, "™"},
	{` --(?: |\n|$)`, "&#8201;&#8212;&#8201;"}, {`(^|\n)--( |\n|$)`, "${1}&#8212;${2}"},
	{`(\w)--(\w)`, "${1}&#8212;&#8203;${2}"},
	{`\.\.\.`, "&#8230;&#8203;"},
	{`-&gt;`, "&#8594;"}, {`=&gt;`, "&#8658;"}, {`&lt;-`, "&#8592;"}, {`&lt;=`, "&#8656;"},
	{"\\\\?`'", "&#8217;"}, // `'90s
	{`([\p{L}\p{N}])'([\p{L}])`, "${1}&#8217;${2}"},
}

var (
	adocReplacerRE = func() []*regexp.Regexp {
		out := make([]*regexp.Regexp, len(adocReplacer))
		for i, r := range adocReplacer {
			out[i] = regexp.MustCompile(r.re)
		}
		return out
	}()
	adocReplEscRE = regexp.MustCompile(`\\(\((?:C|R|TM)\)|-&gt;|=&gt;|&lt;-|&lt;=|\.\.\.|--|')`)
)

func (in *adocInl) replacements(s string) string {
	s = adocRepl(adocReplEscRE, s, func(m string) string { return in.hold(m[1:]) })
	for i, re := range adocReplacerRE {
		if adocSkip(re, s) {
			continue
		}
		if n := re.ReplaceAllString(s, adocReplacer[i].to); n != s {
			s = re.ReplaceAllString(n, adocReplacer[i].to) // again: a match takes the letter the next one starts at (rock'n'roll)
		}
	}
	return s
}

// adocEscapeMD escapes what Markdown reads in plain text. Held pieces are
// not touched (they are placeholders).
func adocEscapeMD(s string) string {
	var b strings.Builder
	lines := strings.Split(s, "\n")
	for li, line := range lines {
		if li > 0 {
			b.WriteByte('\n')
		}
		lead := strings.TrimLeft(line, " ")
		if adocMDHeadRE.MatchString(lead) || strings.HasPrefix(lead, "+ ") || strings.HasPrefix(lead, "- ") || lead == "-" || lead == "+" ||
			strings.HasPrefix(lead, "|") || adocMDOrderedRE.MatchString(lead) {
			if k := len(line) - len(lead); k >= 0 {
				b.WriteString(line[:k])
				line = lead
				if m := adocMDOrderedRE.FindStringSubmatch(line); m != nil {
					b.WriteString(m[1] + `\` + m[2])
					line = line[len(m[1])+len(m[2]):]
				} else {
					b.WriteByte('\\')
				}
			}
		}
		prev := rune(0)
		rs := []rune(line)
		for i, r := range rs {
			if r == '\\' && i+1 < len(rs) && strings.ContainsRune("*_#^~`+[{(<'", rs[i+1]) {
				prev = r
				continue // \*not bold*: the backslash only escaped the mark
			}
			switch r {
			case '*', '_', '`', '~', '$', '\\':
				b.WriteByte('\\')
			case '=':
				if prev == '=' {
					b.WriteByte('\\')
				}
			case '[':
				if prev == '!' {
					b.WriteByte('\\')
				}
			}
			b.WriteRune(r)
			prev = r
		}
	}
	return b.String()
}

var (
	adocMDOrderedRE = regexp.MustCompile(`^(\d+)([.)])(?:\s|$)`)
	adocMDHeadRE    = regexp.MustCompile(`^#{1,6}(?:\s|$)`) // what Markdown reads as a heading (#tag is text)
)

// attrList reads an attribute list ("Alt, 300, title=x") into positional
// and named values.
func attrList(s string) ([]string, map[string]string) {
	var pos []string
	named := map[string]string{}
	if strings.TrimSpace(s) == "" {
		return nil, named
	}
	for _, a := range splitQuoted(s) {
		a = strings.TrimSpace(a)
		if k, v, ok := strings.Cut(a, "="); ok && adocNameRE.MatchString(strings.TrimSpace(k)) {
			named[strings.ToLower(strings.TrimSpace(k))] = strings.Trim(strings.TrimSpace(v), `"'`)
			continue
		}
		pos = append(pos, strings.Trim(a, `"`))
	}
	return pos, named
}

var adocNameRE = regexp.MustCompile(`^[A-Za-z_][\w-]*$`)

// macros converts links, xrefs, anchors, images, footnotes, kbd/btn/menu,
// icons and index terms.
func (in *adocInl) macros(s string) string {
	c := in.c
	unesc := func(t string) string { return strings.ReplaceAll(t, `\]`, "]") }
	// bibliography anchors and anchors
	s = adocRepl(adocBiblioRE(), s, func(m string) string {
		g := adocBiblioRE().FindStringSubmatch(m)
		label := g[1]
		if g[2] != "" {
			label = g[2]
		}
		c.defineID(g[1], "["+label+"]", in.line)
		return in.hold(`<a id="` + html.EscapeString(g[1]) + `"></a>[` + html.EscapeString(label) + `]`)
	})
	s = adocRepl(adocAnchorRE(), s, func(m string) string {
		g := adocAnchorRE().FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		id, ref := g[2], g[3]
		if g[4] != "" {
			id, ref = g[4], g[5]
		}
		c.defineID(id, ref, in.line)
		return in.hold(`<a id="` + html.EscapeString(id) + `"></a>`)
	})
	// xrefs
	xref := func(target, text string, line int) string {
		label := ""
		if text != "" {
			label = (&adocInl{c: c, line: line, plain: in.plain}).run(text)
		}
		return in.hold(c.xrefLink(target, label, in.plain, line))
	}
	lineAt := func(s string, at int) int { return in.line + strings.Count(s[:at], "\n") } // the xref's own line in a paragraph
	s = replaceAt(adocXrefRE, s, func(m string, at int) string {
		g := adocXrefRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		return xref(strings.TrimSpace(html.UnescapeString(g[2])), html.UnescapeString(g[3]), lineAt(s, at))
	})
	s = replaceAt(adocXrefMacroRE, s, func(m string, at int) string {
		g := adocXrefMacroRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		return xref(html.UnescapeString(g[2]), html.UnescapeString(unesc(g[3])), lineAt(s, at))
	})
	// images
	s = adocRepl(adocImgMacroRE, s, func(m string) string {
		g := adocImgMacroRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		return in.hold(c.inlineImage(html.UnescapeString(g[2]), html.UnescapeString(unesc(g[3])), in.plain))
	})
	// footnotes
	s = adocRepl(adocFootnoteRE, s, func(m string) string {
		g := adocFootnoteRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		return in.hold(c.footnote(g[2], unesc(g[3]), in.line, in.plain))
	})
	// links: link:target[text], mailto:, scheme URLs with text, then bare URLs and emails
	link := func(target, text string) string {
		target = html.UnescapeString(target)
		label, named := html.UnescapeString(text), map[string]string{}
		if strings.Contains(label, "=") { // Asciidoctor reads attributes only when the text has an =
			var pos []string
			pos, named = attrList(label)
			label = ""
			if len(pos) > 0 {
				label = pos[0]
			}
		}
		blank := named["window"] == "_blank"
		if strings.HasSuffix(label, "^") {
			label, blank = strings.TrimSuffix(label, "^"), true
		}
		bare := label == "" // the address is the text: shown as it is, never read again for links
		if bare {
			label = strings.TrimPrefix(target, "mailto:")
		}
		lbl, mdl := in.hold(html.EscapeString(label)), in.hold(adocEscapeMD(label))
		if !bare {
			lbl = (&adocInl{c: c, line: in.line, plain: true}).run(label)
			mdl = (&adocInl{c: c, line: in.line}).run(label)
		}
		if in.plain || blank || named["role"] != "" {
			attr := ""
			if blank {
				attr += ` target="_blank" rel="noopener"`
			}
			if named["role"] != "" {
				attr += ` class="` + html.EscapeString(named["role"]) + `"`
			}
			return in.hold(`<a href="` + html.EscapeString(target) + `"` + attr + `>` + lbl + `</a>`)
		}
		return in.hold("[" + mdl + "](" + mdURL(target) + ")")
	}
	s = adocRepl(adocLinkPrefixRE, s, func(m string) string {
		g := adocLinkPrefixRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		t := g[3]
		if g[2] == "mailto" {
			t = "mailto:" + t
		}
		return link(t, unesc(g[4]))
	})
	s = adocRepl(adocLinkMacroRE, s, func(m string) string {
		g := adocLinkMacroRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		t := g[2]
		if strings.Contains(t, "@") && !strings.Contains(t, "://") && !strings.HasPrefix(t, "mailto:") {
			t = "mailto:" + t
		}
		return link(t, unesc(g[3]))
	})
	s = adocRepl(adocAngleURLRE, s, func(m string) string {
		g := adocAngleURLRE.FindStringSubmatch(m)
		return link(g[1], "")
	})
	s = adocRepl(adocBareURLRE, s, func(m string) string {
		g := adocBareURLRE.FindStringSubmatch(m)
		if g[2] != "" { // \https://…: text; the colon as an entity, or Markdown would link the address itself
			return g[1] + in.hold(strings.Replace(html.EscapeString(g[3]), "://", "&#58;//", 1))
		}
		return g[1] + link(g[3], "")
	})
	s = adocRepl(adocEmailRE, s, func(m string) string {
		g := adocEmailRE.FindStringSubmatch(m)
		if g[2] != "" || strings.ContainsRune(g[3], phOpen) {
			return g[1] + g[3]
		}
		return g[1] + link("mailto:"+g[3], "") // its text is the address
	})
	// UI macros: experimental in Asciidoctor, so only with :experimental:
	_, exp := c.pre.attrs["experimental"]
	ui := func(re *regexp.Regexp, name string, f func(g []string) string) {
		s = adocRepl(re, s, func(m string) string {
			g := re.FindStringSubmatch(m)
			if g[1] != "" {
				return m[1:]
			}
			if !exp {
				c.warnf(in.line, "AsciiDoc: %s: needs :experimental: in the header (kept as written)", name)
				return in.hold(m)
			}
			return in.hold(f(g))
		})
	}
	ui(adocKbdRE, "kbd:[]", func(g []string) string {
		keys := unesc(g[2])
		sep := "+"
		if !strings.Contains(keys, "+") && strings.Contains(keys, ",") {
			sep = ","
		}
		var parts []string
		for _, k := range strings.Split(keys, sep) {
			if k = strings.TrimSpace(k); k != "" || keys == sep {
				if k == "" {
					k = sep
				}
				parts = append(parts, "<kbd>"+html.EscapeString(html.UnescapeString(k))+"</kbd>")
			}
		}
		if len(parts) == 1 {
			return parts[0]
		}
		return `<span class="keyseq">` + strings.Join(parts, "+") + `</span>`
	})
	ui(adocBtnRE, "btn:[]", func(g []string) string {
		return `<b class="button">` + html.EscapeString(html.UnescapeString(unesc(g[2]))) + `</b>`
	})
	ui(adocMenuRE, "menu:[]", func(g []string) string {
		items := []string{html.UnescapeString(g[2])}
		for _, it := range strings.Split(html.UnescapeString(unesc(g[3])), ">") { // > is &gt; by now
			if it = strings.TrimSpace(it); it != "" {
				items = append(items, it)
			}
		}
		return menuHTML(items)
	})
	if exp {
		s = adocRepl(adocMenuInlRE, s, func(m string) string {
			g := adocMenuInlRE.FindStringSubmatch(m)
			if g[1] != "" {
				return m[1:]
			}
			var items []string
			for _, it := range strings.Split(g[2], "&gt;") {
				items = append(items, strings.TrimSpace(html.UnescapeString(it)))
			}
			return in.hold(menuHTML(items))
		})
	}
	s = adocRepl(adocIconRE, s, func(m string) string {
		g := adocIconRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		pos, _ := attrList(g[3])
		alt := g[2]
		if len(pos) > 0 && pos[0] != "" {
			alt = pos[0]
		}
		return in.hold(`<span class="icon">[` + html.EscapeString(alt) + `]</span>`)
	})
	// index terms: written in the book form, ((term)) shown and (((term))) not
	// (a book indexes both; another page shows the first, drops the second)
	s = adocRepl(adocIndexTermRE, s, func(m string) string {
		g := adocIndexTermRE.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		if g[2] == "2" {
			return "((" + unesc(g[3]) + "))"
		}
		return in.hold("(((" + unesc(g[3]) + ")))")
	})
	return s
}

var adocIndexTermRE = regexp.MustCompile(`(\\)?indexterm(2?):\[((?:\\\]|[^\]])*)\]`)

func menuHTML(items []string) string {
	if len(items) == 1 {
		return `<b class="menuref">` + html.EscapeString(items[0]) + `</b>`
	}
	var b strings.Builder
	b.WriteString(`<span class="menuseq">`)
	for i, it := range items {
		if i > 0 {
			b.WriteString(`&#160;<b class="caret">&#8250;</b> `)
		}
		cls := "submenu"
		switch {
		case i == 0:
			cls = "menu"
		case i == len(items)-1:
			cls = "menuitem"
		}
		b.WriteString(`<b class="` + cls + `">` + html.EscapeString(it) + `</b>`)
	}
	b.WriteString(`</span>`)
	return b.String()
}

// mdURL writes a link destination Markdown reads back whole.
func mdURL(u string) string {
	if strings.ContainsAny(u, " ()<>") {
		return "<" + strings.NewReplacer("<", "%3C", ">", "%3E").Replace(u) + ">"
	}
	return u
}

// math converts a stem macro's formula to MathML (asciimath by default, as
// :stem: says).
func (c *adocConv) math(kind, src string, display bool, line int) string {
	if kind == "stem" {
		kind = "asciimath"
		if v := strings.TrimSpace(c.pre.attrs["stem"]); v == "latexmath" || v == "tex" {
			kind = "latexmath"
		}
	}
	var out string
	var err error
	if kind == "latexmath" {
		out, err = mathml.TeX(src, display)
	} else {
		out, err = mathml.ASCII(src, display)
	}
	if err != nil {
		c.warnf(line, "AsciiDoc: %s:[%s]: %v", kind, src, err)
	}
	return out
}

// inlineImage is image:target[alt,width,height,…].
func (c *adocConv) inlineImage(target, attrs string, plain bool) string {
	pos, named := attrList(attrs)
	alt := named["alt"]
	if alt == "" && len(pos) > 0 {
		alt = pos[0]
	}
	if alt == "" && !emptyAlt(attrs) {
		alt = adocAutoAlt(target)
	}
	w, h := named["width"], named["height"]
	if w == "" && len(pos) > 1 {
		w = pos[1]
	}
	if h == "" && len(pos) > 2 {
		h = pos[2]
	}
	target = c.imagePath(target)
	if !plain && w == "" && h == "" && named["role"] == "" && named["link"] == "" && named["title"] == "" {
		return "![" + adocEscapeMD(alt) + "](" + mdURL(target) + ")"
	}
	img := `<img src="` + html.EscapeString(target) + `" alt="` + html.EscapeString(alt) + `"` + sizeAttrs(w, h)
	if t := named["title"]; t != "" {
		img += ` title="` + html.EscapeString(t) + `"`
	}
	img += `>`
	if l := named["link"]; l != "" {
		img = `<a class="image" href="` + html.EscapeString(l) + `">` + img + `</a>`
	}
	cls := "image"
	if r := named["role"]; r != "" {
		cls += " " + r
	}
	return `<span class="` + html.EscapeString(cls) + `">` + img + `</span>`
}

// imagePath puts :imagesdir: in front of a relative image target.
func (c *adocConv) imagePath(target string) string {
	dir := strings.TrimSuffix(c.pre.attrs["imagesdir"], "/")
	if dir == "" || strings.Contains(target, "://") || strings.HasPrefix(target, "/") || strings.HasPrefix(target, "data:") {
		return target
	}
	return dir + "/" + target
}

// sizeAttrs keeps an image's width and height as HTML attributes: the
// page's CSS still caps the picture at its column, so it stays fluid.
func sizeAttrs(w, h string) string {
	out := ""
	num := func(v string) string { return strings.TrimSuffix(strings.TrimSpace(v), "px") }
	if w != "" && w != "auto" {
		out += ` width="` + html.EscapeString(num(w)) + `"`
	}
	if h != "" && h != "auto" {
		out += ` height="` + html.EscapeString(num(h)) + `"`
	}
	return out
}

// emptyAlt: the attributes start with "", an alt text left empty on purpose
// (a picture that only decorates), not one to make from the file name.
func emptyAlt(attrs string) bool { return strings.HasPrefix(strings.TrimSpace(attrs), `""`) }

// adocAutoAlt is Asciidoctor's alt text for an image without one: its file
// name, dashes and underscores as spaces.
func adocAutoAlt(target string) string {
	base := target
	if i := strings.LastIndexAny(base, "/\\"); i >= 0 {
		base = base[i+1:]
	}
	if u, err := url.PathUnescape(base); err == nil {
		base = u
	}
	if i := strings.LastIndexByte(base, '.'); i > 0 {
		base = base[:i]
	}
	return strings.NewReplacer("-", " ", "_", " ").Replace(base)
}

// footnote is footnote:[text], footnote:id[text] (named, may be reused) and
// footnote:id[] (the named one again): a Markdown footnote whose text goes
// after the block.
func (c *adocConv) footnote(id, text string, line int, plain bool) string {
	if id == "" {
		c.fnN++
		id = fmt.Sprintf("adoc-%d", c.fnN)
	} else if text == "" {
		if _, ok := c.footIDs[id]; !ok {
			c.warnf(line, "AsciiDoc: footnote:%s[] reuses a footnote that is not defined before it", id)
		}
		return "[^" + id + "]"
	}
	if c.footIDs == nil {
		c.footIDs = map[string]bool{}
	}
	if !c.footIDs[id] {
		c.footIDs[id] = true
		c.pendingFoot = append(c.pendingFoot, "[^"+id+"]: "+(&adocInl{c: c, line: line}).run(text))
	}
	if plain {
		return `<sup class="footnote">[^` + id + `]</sup>`
	}
	return "[^" + id + "]"
}
