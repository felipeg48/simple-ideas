package deck

import (
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/lint"
)

// Extensions (RULES §49): a project's si.conf can add AsciiDoc block
// macros, inline macros and block styles as templates, and HTML
// postprocessors. si's own built-ins below use the same templates.

// BuiltinBlockStyles are the block styles si maps onto its own fences:
// Asciidoctor Diagram's [mermaid] and si's diagram, chart and map fences, so
// [sequence] + a .... block is the ```sequence fence.
var BuiltinBlockStyles = func() map[string]string {
	m := map[string]string{}
	for _, k := range append([]string{"mermaid", "chart", "stage", "flow", "mindmap", "scene", "3d", "timeline"}, DiagramKinds...) {
		m[k] = "```{name}{attrs}\n{body}\n```"
	}
	return m
}()

// BuiltinInlineMacros: term:API[Application Programming Interface] is a
// glossary term, its meaning shown on hover.
var BuiltinInlineMacros = map[string]string{
	"term": `<abbr title="{text}">{target}</abbr>`,
}

// ProjectExtensions is the si.conf extensions for a file at path (nil-safe).
func ProjectExtensions(path string) config.Extensions {
	if path == "" {
		return config.Extensions{}
	}
	if c := config.Project(filepath.Dir(path)); c != nil {
		return c.Ext
	}
	return config.Extensions{}
}

var placeholderRE = regexp.MustCompile(`\{([A-Za-z0-9_-]+)\}`)

// expandTemplate fills a template: {name} the macro or style, {target},
// {text} the attribute list as written, {1}…{9} its positional values,
// {attrs} its named values as " key=value" fence options, any other {key}
// a named value, {body} the block's lines as written. Every value but
// {body} and {attrs} is escaped for where it stands: HTML-escaped inside an
// HTML tag or on a block template's line that starts with one (an HTML
// block, not read as Markdown), and also Markdown-escaped in Markdown text
// (so a ) or ] in a value cannot end a link), and percent-encoded where a
// URL is being written (a link's destination, href=, src=: a space is %20);
// a value that is a javascript: (or vbscript:) URL is refused: left empty,
// with refused(value) called. A placeholder with no value is empty. A
// javascript:, vbscript: or data: URL the expansion would link to, whoever
// wrote it (the template itself, a value), is taken out too (safeURLs).
func expandTemplate(tpl string, inline bool, name, target, text string, pos []string, named map[string]string, body string, refused func(string)) string {
	const bodyMark = "\x00body\x00" // the block's own lines are not the template's: checked by no one here
	fill := func(k string, raw, url bool) string {
		esc := func(v string) string {
			if scriptURL(v) {
				if refused != nil {
					refused(v)
				}
				return ""
			}
			if url {
				v = urlValue(v)
			}
			v = html.EscapeString(v)
			if !raw {
				v = mdEscaper.Replace(v)
			}
			return v
		}
		switch k {
		case "body":
			return bodyMark
		case "name":
			return html.EscapeString(name) // lower case letters, digits, - and _: also a fence's language
		case "target":
			return esc(target)
		case "text":
			return esc(text)
		case "attrs":
			keys := make([]string, 0, len(named))
			for k := range named {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			var b strings.Builder
			for _, k := range keys {
				v := named[k] // as written: fence options, not HTML
				if strings.ContainsAny(v, " \t\"") {
					v = `"` + strings.ReplaceAll(v, `"`, `'`) + `"`
				}
				b.WriteString(" " + k + "=" + v)
			}
			return b.String()
		}
		if len(k) == 1 && k[0] >= '1' && k[0] <= '9' {
			if i := int(k[0] - '1'); i < len(pos) {
				return esc(strings.TrimSpace(pos[i]))
			}
			return ""
		}
		return esc(named[strings.ToLower(k)])
	}
	var out strings.Builder
	last := 0
	for _, loc := range placeholderRE.FindAllStringIndex(tpl, -1) {
		before := tpl[:loc[0]]
		line := before[strings.LastIndexByte(before, '\n')+1:]
		raw := strings.LastIndexByte(before, '<') > strings.LastIndexByte(before, '>') || !inline && strings.HasPrefix(strings.TrimSpace(line), "<")
		out.WriteString(tpl[last:loc[0]])
		out.WriteString(fill(tpl[loc[0]+1:loc[1]-1], raw, urlTailRE.MatchString(before)))
		last = loc[1]
	}
	out.WriteString(tpl[last:])
	return strings.ReplaceAll(SafeURLs(out.String(), true, refused), bodyMark, body)
}

// urlStartRE is where a URL starts: an HTML attribute that holds one, or
// (group 1) a Markdown link's or image's destination. urlTailRE is text
// that ends inside one.
var (
	urlStartRE = regexp.MustCompile(`(?i)\b(?:href|src|action|formaction|poster|xlink:href)\s*=\s*["']?|(\]\(\s*<?)`)
	urlTailRE  = regexp.MustCompile(`(?i)(?:\b(?:href|src|action|formaction|poster|xlink:href)\s*=\s*["']?|\]\(\s*<?)[^\s"'<>()]*$`)
)

// urlValue percent-encodes what cannot stand in a URL as written (a space,
// a quote, a bracket), and leaves the URL's own characters (: / ? # & = %).
func urlValue(v string) string {
	var b strings.Builder
	for i := 0; i < len(v); i++ {
		if c := v[i]; c <= ' ' || c == 0x7f || strings.IndexByte("\"'<>`()[]{}|\\^", c) >= 0 {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// SafeURLs takes every javascript:, vbscript: and data: URL (a data:image/
// picture is kept) out of the URL attributes of HTML s, and with markdown
// also out of its Markdown link destinations, calling refused with each: an
// extension is text, and text it writes never runs.
func SafeURLs(s string, markdown bool, refused func(string)) string {
	locs := urlStartRE.FindAllStringSubmatchIndex(s, -1)
	if locs == nil {
		return s
	}
	var out strings.Builder
	last := 0
	for _, loc := range locs {
		start := loc[1]
		if start < last || loc[2] >= 0 && !markdown {
			continue
		}
		stop := " \t\n>" // an unquoted attribute value
		switch c := s[start-1]; {
		case loc[2] >= 0:
			stop = " \n)>"
		case c == '"' || c == '\'':
			stop = string(c)
		}
		end := len(s)
		if i := strings.IndexAny(s[start:], stop); i >= 0 {
			end = start + i
		}
		if u := s[start:end]; unsafeURL(u) {
			out.WriteString(s[last:start])
			last = end
			if refused != nil {
				refused(u)
			}
		}
	}
	out.WriteString(s[last:])
	return out.String()
}

// mdEscaper backslash-escapes what Markdown would read as syntax in a
// template value (after HTML escaping, so < > & are entities already).
var mdEscaper = strings.NewReplacer(`\`, `\\`, "`", "\\`", `*`, `\*`, `_`, `\_`, `[`, `\[`, `]`, `\]`, `(`, `\(`, `)`, `\)`, `|`, `\|`, `$`, `\$`, `~`, `\~`)

// scriptURL reports whether v is a javascript: or vbscript: URL (spaces,
// control characters and case ignored, as browsers do).
func scriptURL(v string) bool {
	v = strings.Map(func(r rune) rune {
		if r <= ' ' {
			return -1
		}
		return r
	}, strings.ToLower(html.UnescapeString(v)))
	return strings.HasPrefix(v, "javascript:") || strings.HasPrefix(v, "vbscript:")
}

// unsafeURL is a URL a page must not link to or load: a script URL, or a
// data: URL that is not a picture (data:text/html runs what it holds).
func unsafeURL(v string) bool {
	if scriptURL(v) {
		return true
	}
	v = strings.ToLower(strings.TrimLeft(html.UnescapeString(v), " \t\r\n"))
	return strings.HasPrefix(v, "data:") && !strings.HasPrefix(v, "data:image/")
}

// URLScheme is a refused URL's scheme as a warning names it: "javascript:".
func URLScheme(v string) string {
	v = strings.Map(func(r rune) rune {
		if r <= ' ' {
			return -1
		}
		return r
	}, strings.ToLower(html.UnescapeString(v)))
	if i := strings.IndexByte(v, ':'); i >= 0 {
		return v[:i+1]
	}
	return "script"
}

// refused warns of a script URL left out of a template's expansion.
func (c *adocConv) refused(line int, name string) func(string) {
	return func(v string) {
		c.warnf(line, "AsciiDoc: %s: a %s URL is refused (%q)", name, URLScheme(v), v)
	}
}

// blockStyle is the template for [style]: the project's, then si's.
func (c *adocConv) blockStyle(style string) (string, bool) {
	if t, ok := c.ext.BlockStyles[style]; ok {
		return t, true
	}
	t, ok := BuiltinBlockStyles[style]
	return t, ok
}

// styledBlock writes a block whose style has a template.
func (c *adocConv) styledBlock(tpl string, lines []aline, ba *battrs, prefix string, line int) {
	var body []string
	for _, l := range lines {
		body = append(body, l.t)
	}
	named := map[string]string{}
	for k, v := range ba.named {
		if k != "options" && k != "opts" && k != "role" && k != "id" {
			named[k] = v
		}
	}
	if ba.title != "" {
		named["title"] = ba.title
	}
	out := expandTemplate(tpl, false, ba.style, "", strings.Join(ba.pos, ","), ba.pos, named, strings.Join(body, "\n"), c.refused(line, ba.style))
	c.blank(prefix, line)
	for _, l := range strings.Split(out, "\n") {
		c.emit(prefix, l, line)
	}
	c.blank(prefix, line)
	c.wrote = true
}

// inlineMacroRE matches the inline macros of the project and si's own.
func (c *adocConv) inlineMacroRE() *regexp.Regexp {
	if c.inlRE != nil || c.inlNone {
		return c.inlRE
	}
	names := []string{}
	for n := range BuiltinInlineMacros {
		names = append(names, regexp.QuoteMeta(n))
	}
	for n := range c.ext.InlineMacros {
		if _, ok := BuiltinInlineMacros[n]; !ok {
			names = append(names, regexp.QuoteMeta(n))
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		c.inlNone = true
		return nil
	}
	c.inlRE = regexp.MustCompile(`(\\?)\b(` + strings.Join(names, "|") + `):([^\s\[\]]*)\[((?:\\\]|[^\]])*)\]`)
	return c.inlRE
}

// userInline expands the project's and si's inline macros in s.
func (in *adocInl) userInline(s string) string {
	re := in.c.inlineMacroRE()
	if re == nil {
		return s
	}
	return re.ReplaceAllStringFunc(s, func(m string) string {
		g := re.FindStringSubmatch(m)
		if g[1] != "" {
			return m[1:]
		}
		tpl, ok := in.c.ext.InlineMacros[g[2]]
		if !ok {
			tpl = BuiltinInlineMacros[g[2]]
		}
		text := html.UnescapeString(strings.ReplaceAll(g[4], `\]`, "]"))
		pos, named := attrList(text)
		return in.hold(expandTemplate(tpl, true, g[2], html.UnescapeString(g[3]), text, pos, named, "", in.c.refused(in.line, g[2])))
	})
}

// userBlockMacro expands a project block macro; false: not one.
func (c *adocConv) userBlockMacro(name, target, attrs, prefix string, line int) bool {
	tpl, ok := c.ext.BlockMacros[name]
	if !ok {
		return false
	}
	pos, named := attrList(attrs)
	out := expandTemplate(tpl, false, name, target, attrs, pos, named, "", c.refused(line, name))
	c.blank(prefix, line)
	for _, l := range strings.Split(out, "\n") {
		c.emit(prefix, l, line)
	}
	c.blank(prefix, line)
	c.wrote = true
	return true
}

var adocTabLabelRE = regexp.MustCompile(`^(\S.*?)::\s*$`)

// tabs is Asciidoctor Tabs' [tabs] block (a ==== block holding a
// description list, one tab per term) as si's <!-- tabs -->: each tab's
// code block gets the term as its title=. si's tabs group code blocks, so a
// tab with no code block is written after the group, with a warning.
func (c *adocConv) tabs(inner []aline, prefix string, depth, line int) {
	type tab struct {
		label string
		lines []aline
	}
	var tabs []tab
	delim := ""
	for _, l := range inner {
		t := strings.TrimSpace(l.t)
		if delim == "" {
			if m := adocTabLabelRE.FindStringSubmatch(t); m != nil {
				tabs = append(tabs, tab{label: m[1]})
				continue
			}
			if t == "+" && len(tabs) > 0 {
				continue
			}
		}
		if _, ok := c.delimiter(t); ok {
			if delim == "" {
				delim = t
			} else if t == delim || strings.HasPrefix(delim, "```") && strings.HasPrefix(t, "```") {
				delim = ""
			}
		}
		if len(tabs) == 0 {
			continue
		}
		tabs[len(tabs)-1].lines = append(tabs[len(tabs)-1].lines, l)
	}
	c.blank(prefix, line)
	c.emit(prefix, "<!-- tabs -->", line)
	var rest []aline
	for _, tb := range tabs {
		code := false
		for _, l := range tb.lines {
			if t := strings.TrimSpace(l.t); t == "----" || strings.HasPrefix(t, "```") || strings.HasPrefix(strings.ToLower(t), "[source") {
				code = true
				break
			}
		}
		if !code {
			c.warnf(line, "AsciiDoc: [tabs]: tab %q holds no code block; si's tabs group code blocks, so it is written after them", tb.label)
			rest = append(rest, aline{"." + tb.label, line})
			rest = append(rest, tb.lines...)
			continue
		}
		body := append([]aline{{"." + tb.label, line}}, tb.lines...)
		c.blocks(body, prefix, depth+1)
	}
	if len(rest) > 0 {
		c.blocks(rest, prefix, depth+1)
	}
	c.blank(prefix, line)
	c.wrote = true
}

// lintPage runs the project's lint rules on a page's own text. The
// lint and extension lines of si.conf (and Vale rules) si cannot use are
// warnings at their own file and line; si check shows each once.
func (d *Deck) lintPage(abs, text string, keys []string) {
	c := config.Project(filepath.Dir(abs))
	if c == nil {
		return
	}
	for _, n := range c.Notes {
		d.Warnings = append(d.Warnings, Problem{File: rel(n.File), Line: n.Line, Msg: n.Msg})
	}
	if len(c.Lint) == 0 {
		return
	}
	ext := strings.ToLower(filepath.Ext(abs))
	for _, f := range lint.Check(text, ext == ".adoc" || ext == ".asciidoc", keys, c.Lint) {
		p := Problem{File: rel(abs), Line: f.Line, Col: f.Col, EndCol: f.EndCol, Msg: f.Msg}
		if f.Severity == "error" {
			d.Problems = append(d.Problems, p)
		} else {
			d.Warnings = append(d.Warnings, p)
		}
	}
}

var frontKeyRE = regexp.MustCompile(`^([A-Za-z][\w.-]*):`)

// frontKeys are the keys of a page's front matter lines (and, for
// AsciiDoc, its header attributes).
func frontKeys(lines []string, start int, attrs map[string]string) []string {
	var keys []string
	for _, l := range lines[:min(start, len(lines))] {
		if m := frontKeyRE.FindStringSubmatch(l); m != nil {
			keys = append(keys, m[1])
		}
	}
	for k := range attrs {
		keys = append(keys, k)
	}
	return keys
}
