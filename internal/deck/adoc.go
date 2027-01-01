package deck

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/felipeg48/simple-ideas/internal/config"
)

// AsciiDoc decks and documents: si reads `.adoc` / `.asciidoc` files by
// converting them to the Markdown the rest of si reads, so every si feature
// (layouts, steps, canvases, fences, themes, notes) works in them.
//
// The converter follows Asciidoctor: a preprocessor (adoc_pre.go:
// conditionals, attributes, comments), a block parser (sections, delimited
// blocks of any length and nesting, lists with continuations, description
// lists, tables, macros) and inline substitutions (adoc_inline.go). It writes
// Markdown where Markdown says the same thing, and HTML with Asciidoctor's
// class names (exampleblock, sidebarblock, verseblock, tableblock, …) where
// it does not, with blank lines around nested content so the Markdown inside
// is still read. Section ids follow Asciidoctor (_section_title). Anything it
// does not convert is a warning with its line, never silently dropped.
//
// A file that starts with an si `---` front-matter block keeps it; otherwise
// the AsciiDoc header (= Title, author and revision lines, :attr: entries)
// becomes front matter and, in a deck, the title slide. si's own syntax
// passes through: `---` slide breaks, <!-- directives -->, Notes:/Points:,
// ``` fences with si's options, and raw HTML lines.

// adocResult is a converted AsciiDoc file.
type adocResult struct {
	md    string
	from  []int     // the source line of every Markdown line
	warns []Problem // Line set, File empty (the caller's)
	attrs map[string]string
}

type adocConv struct {
	ext     config.Extensions // the project's macros and block styles (si.conf)
	inlRE   *regexp.Regexp    // its inline macros and si's
	inlNone bool
	pre     *adocPre
	warns   []Problem
	out     []string
	from    []int
	// rawHeads: a page whose headings name things (timeline eras, posts,
	// quiz questions …), read as plain text: no {#id} after them
	rawHeads    bool
	infographic bool // type: infographic
	flowText    bool // in an infographic's "· flow" section
	tight       bool // a listing attached to a Markdown list item: no blank lines, the list stays tight
	doc         bool // a document (type: article, lab, …): == is a heading, not a slide
	script      bool // a screenplay: [stage directions] are content
	wrote       bool
	src         []string       // the file's lines, for the columns of a problem
	spanAt      map[string]int // where the last span of a needle on a line ended

	sh         *adocShared       // what the files of one document share
	path       string            // the file (for problems and cross-file xrefs)
	ids        map[string]string // id -> its reftext or title (for xrefs with no text); sh's
	idLine     map[string]int    // sh's
	secIDs     map[string]bool   // sh's
	secNum     []int
	appendix   int
	inAppendix bool  // under an [appendix] section
	appNum     []int // its sections' numbers
	toc        []adocTOC
	tocPlaced  bool
	inPreamble bool

	fnN         int
	footIDs     map[string]bool
	pendingFoot []string

	hardbreaks           bool
	tableN, figN, exN    int
	colistN              int // markers <.> numbered in the last listing
	topPrefixFootFlushed bool
	coHTML               bool // the last listing is HTML (subs=): its callout list is too
	listEnd              int  // len(out) after the last Markdown list
	listAlt              bool // that list has the other marker (* or 1))
}

type adocXref struct {
	id    string // the target as written: an id or a title
	title string // the target as a title reads once its replacements are made (A -- B)
	text  string // the link text, converted (Markdown, or HTML when plain); "" = the target's
	plain bool
	file  string
	line  int
	col   int // the xref's columns in its line (1-based, end exclusive); 0: not found
	end   int
}

// adocShared is what the AsciiDoc files of one document share, in document
// order: the ids (a repeated section title gets _2, _3 across includes, as in
// Asciidoctor), the anchors with their reftext, and the xrefs, which are
// resolved once every include is read (an xref in an included part may name
// an anchor in the including file, and the other way round).
type adocShared struct {
	ids     map[string]string
	idLine  map[string]int
	idFile  map[string]string
	secIDs  map[string]bool
	xrefs   []adocXref
	files   map[string]map[string]string // another file's ids and reftexts (cross-file xrefs with no text)
	noCross bool                         // reading a file for its ids: its own cross-file xrefs are not followed
	noNums  bool                         // a book's chapter: the book numbers its sections, :sectnums: does not
}

func newAdocShared() *adocShared {
	return &adocShared{ids: map[string]string{}, idLine: map[string]int{}, idFile: map[string]string{}, secIDs: map[string]bool{}, files: map[string]map[string]string{}}
}

type adocTOC struct {
	level int
	id    string
	text  string
}

// tokens resolved once the whole file is read
const (
	tokXrefOpen  = '\uE002'
	tokXrefClose = '\uE003'
	tokTOC       = "\uE004toc\uE004"
)

// span finds a construct in its source line: the text from the first of
// the needles there to close ("" = the needle alone), as 1-based character
// columns, end exclusive; 0, 0 when the line does not have it as written.
// The same needle again on the line is the next occurrence.
func (c *adocConv) span(line int, close string, needles ...string) (col, end int) {
	if line < 1 || line > len(c.src) {
		return 0, 0
	}
	l := c.src[line-1]
	for _, nd := range needles {
		key := strconv.Itoa(line) + ":" + nd
		from := c.spanAt[key]
		at := strings.Index(l[min(from, len(l)):], nd)
		if at < 0 {
			from = 0 // text read twice (a title, then its id): the first again
			at = strings.Index(l, nd)
		}
		if at < 0 {
			continue
		}
		at += min(from, len(l))
		stop := at + len(nd)
		if k := strings.Index(l[stop:], close); close != "" && k >= 0 {
			stop += k + len(close)
		}
		if c.spanAt == nil {
			c.spanAt = map[string]int{}
		}
		c.spanAt[key] = stop
		return Cols(l, at, stop)
	}
	return 0, 0
}

// Cols is the range of text[a:b] in 1-based character columns, end exclusive.
func Cols(text string, a, b int) (col, end int) {
	return utf8.RuneCountInString(text[:a]) + 1, utf8.RuneCountInString(text[:b]) + 1
}

// warnAt is warnf with the columns of what the problem is about (needle).
func (c *adocConv) warnAt(line int, needle, format string, a ...any) {
	n := len(c.warns)
	c.warnf(line, format, a...)
	if len(c.warns) > n {
		c.warns[n].Col, c.warns[n].EndCol = c.span(line, "", needle)
	}
}

func (c *adocConv) warnf(line int, format string, a ...any) {
	p := Problem{Line: line, Msg: fmt.Sprintf(format, a...)}
	for _, w := range c.warns { // text read twice (a title, then its id) warns once
		if w.Line == p.Line && w.Msg == p.Msg {
			return
		}
	}
	c.warns = append(c.warns, p)
}

func (c *adocConv) emit(prefix, text string, line int) {
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimSpace(l) == "" {
			c.out = append(c.out, strings.TrimRight(prefix, " "))
		} else {
			c.out = append(c.out, prefix+l)
		}
		if n := len(c.from); n > 0 {
			line = max(line, c.from[n-1]) // never backwards: a document part runs while the lines climb (buildLab)
		}
		c.from = append(c.from, max(line, 1))
	}
}

func (c *adocConv) blank(prefix string, line int) {
	if c.tight {
		return
	}
	if n := len(c.out); n > 0 && strings.TrimSpace(strings.TrimLeft(c.out[n-1], "> ")) == "" && strings.TrimRight(c.out[n-1], " ") == strings.TrimRight(prefix, " ") {
		return
	}
	c.emit(prefix, "", line)
}

// adocToMarkdown converts AsciiDoc to the Markdown si reads.
func adocToMarkdown(src string) string { return adocConvert(src, "", nil, false).md }

// adocToMarkdownLines is adocToMarkdown with the AsciiDoc line (1-based)
// each Markdown line came from.
func adocToMarkdownLines(src string) (string, []int) {
	r := adocConvert(src, "", nil, false)
	return r.md, r.from
}

// AdocToMarkdown converts AsciiDoc to the Markdown si reads; web demo
// scripts written in AsciiDoc go through it too.
func AdocToMarkdown(src string) string { return adocToMarkdown(src) }

// adocConvert converts one AsciiDoc file (path: its file, for includes in
// listings and {docdir}; inherit: an including file's attributes).
// doc: the page is a document whatever its own type says (a guide page,
// typed by its _nav.md): == is a heading, never a slide break.
func adocConvert(src, path string, inherit map[string]string, doc bool) adocResult {
	return adocConvertIn(src, path, inherit, doc, nil, 0)
}

// adocConvertIn is adocConvert for one file of a document: sh is the
// document's shared state (nil: the file is the whole document, its xrefs
// are resolved here; else the caller resolves them with sh.resolve once
// every include is read), off the leveloffset the file is included with (a
// part read with an offset has no document header: its = Title is a section).
func adocConvertIn(src, path string, inherit map[string]string, doc bool, sh *adocShared, off int) adocResult {
	own := sh == nil
	if own {
		sh = newAdocShared()
	}
	c := &adocConv{sh: sh, path: path, ids: sh.ids, idLine: sh.idLine, secIDs: sh.secIDs}
	dir, file := "", ""
	if path != "" {
		dir, file = filepath.Dir(path), filepath.Base(path)
	}
	c.pre = newAdocPre(dir, file, c.warnf)
	c.pre.warnAt = c.warnAt
	c.ext = ProjectExtensions(path)
	for k, v := range inherit {
		c.pre.attrs[k] = v
	}
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	c.src = lines
	i := 0
	if off == 0 {
		i = c.header(lines)
	}
	if inherit != nil || off != 0 {
		c.pre.attrs["leveloffset"] = strconv.Itoa(off) // the includer's, as the include line set it
	}
	c.doc = doc
	for _, l := range c.out {
		if t, ok := strings.CutPrefix(l, "type:"); ok && strings.TrimSpace(t) != "deck" {
			c.doc = true
			v := strings.TrimSpace(t)
			c.script = v == "screenplay" || v == "playscript" || v == "play"
			c.rawHeads = adocRawHeads[v]
			c.infographic = v == "infographic"
		}
	}
	live := map[string]*string{} // attributes that act from their line on: as they were after the header
	for k := range adocLiveAttrs {
		if v, ok := c.pre.attrs[k]; ok {
			live[k] = &v
		} else {
			live[k] = nil
		}
	}
	body := c.pre.lines(lines[i:], i+1)
	for k, v := range live {
		if v == nil {
			delete(c.pre.attrs, k)
		} else {
			c.pre.attrs[k] = *v
		}
	}
	c.inPreamble = true
	c.blocks(body, "", 0)
	c.flushFoot("", 0)
	c.finish()
	if c.pre.backslash {
		for k, l := range c.out {
			c.out[k] = strings.ReplaceAll(l, tokBackslash, `\`) // in code and HTML: as it is
		}
	}
	if own {
		for k, l := range c.out {
			c.out[k] = sh.resolve(l, func(x adocXref) {
				n := len(c.warns)
				if c.warnf(x.line, "AsciiDoc: xref to %q: no anchor or section has that id", x.id); len(c.warns) > n {
					c.warns[n].Col, c.warns[n].EndCol = x.col, x.end
				}
			})
		}
	}
	return adocResult{md: strings.Join(c.out, "\n"), from: c.from, warns: c.warns, attrs: c.pre.attrs}
}

var (
	adocHeadingRE  = regexp.MustCompile(`^(={1,6}|#{1,6})[ \t]+(\S.*?)(?:[ \t]+(?:={1,6}|#{1,6}))?[ \t]*$`)
	adocAuthorRE   = regexp.MustCompile(`^([^\s:<>{][^<>:]*?)(?:\s+<([^>]+)>)?\s*$`)
	adocRevRE      = regexp.MustCompile(`^(?:v?(\d[\w.\-]*))?(?:,\s*([^:]+?))?(?::\s*(.*))?\s*$`)
	adocBlockAttr  = regexp.MustCompile(`^\[([^\[\]]*|[^\[\]]*\[[^\]]*\][^\[\]]*)\]\s*$`)
	adocBlockAnch  = regexp.MustCompile(`^\[\[([\p{L}_:][\p{L}\p{M}\p{N}_:.-]*)(?:,\s*(.+))?\]\]\s*$`)
	adocTitleRE    = regexp.MustCompile(`^\.([^.\s].*)$`)
	adocULRE       = regexp.MustCompile(`^[ \t]*(\*+|-)[ \t]+(.*)$`)
	adocOLRE       = regexp.MustCompile(`^[ \t]*(\.+|\d+\.|[a-zA-Z]\.|[ivxIVX]+\))[ \t]+(.*)$`)
	adocDLRE       = regexp.MustCompile(`^[ \t]*(\S.*?)(:{2,4}|;;)(?:[ \t]+(.*))?$`)
	adocCOLRE      = regexp.MustCompile(`^<(\d+|\.)>[ \t]+(.*)$`)
	adocAdmonRE    = regexp.MustCompile(`^(NOTE|TIP|IMPORTANT|WARNING|CAUTION):[ \t]+(.*)$`)
	adocBlkMacroRE = regexp.MustCompile(`^([a-z][\w-]*)::(\S*?)\[(.*)\]\s*$`)
	adocCheckRE    = regexp.MustCompile(`^\[([ xX*])\][ \t]+(.*)$`)
)

// header reads the document header into front matter (and, in a deck, the
// title slide) and returns the first body line.
func (c *adocConv) header(lines []string) int {
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) {
		return i
	}
	if strings.TrimSpace(lines[i]) == "---" { // si's own front matter
		start := i
		for i++; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == "---" {
				for k := start; k <= i; k++ {
					c.out = append(c.out, lines[k])
					c.from = append(c.from, k+1)
				}
				return i + 1
			}
		}
		return start
	}
	title, titleLine := "", 0
	k := i
	for k < len(lines) && strings.HasPrefix(lines[k], "//") && !strings.HasPrefix(lines[k], "////") {
		k++
	}
	j := k // attribute entries may come before the title, as in Asciidoctor
	for j < len(lines) && (adocAttrEntryRE.MatchString(strings.TrimRight(lines[j], " \t")) || strings.HasPrefix(lines[j], "//") && !strings.HasPrefix(lines[j], "////")) {
		j++
	}
	if j > k && j < len(lines) {
		if m := adocHeadingRE.FindStringSubmatch(lines[j]); m != nil && len(m[1]) == 1 {
			for ; k < j; k++ {
				if m := adocAttrEntryRE.FindStringSubmatch(strings.TrimRight(lines[k], " \t")); m != nil {
					c.pre.entry(m, k+1)
				}
			}
		}
	}
	if m := adocHeadingRE.FindStringSubmatch(lines[k]); m != nil && len(m[1]) == 1 {
		title, titleLine = m[2], k+1
		k++
		// the author line and the revision line
		if k < len(lines) && strings.TrimSpace(lines[k]) != "" && !strings.HasPrefix(lines[k], ":") && !strings.HasPrefix(lines[k], "//") {
			c.authorLine(lines[k])
			k++
			if k < len(lines) && strings.TrimSpace(lines[k]) != "" && !strings.HasPrefix(lines[k], ":") && !strings.HasPrefix(lines[k], "//") {
				c.revLine(lines[k])
				k++
			}
		}
	} else if !adocAttrEntryRE.MatchString(strings.TrimRight(lines[k], " \t")) {
		return 0 // no header: everything is body
	}
	// attribute entries (and comments) up to the first blank line
	for ; k < len(lines) && strings.TrimSpace(lines[k]) != ""; k++ {
		t := strings.TrimRight(lines[k], " \t")
		if strings.HasPrefix(t, "//") {
			continue
		}
		m := adocAttrEntryRE.FindStringSubmatch(t)
		if m == nil {
			break
		}
		for strings.HasSuffix(m[4], " \\") && k+1 < len(lines) {
			k++
			m[4] = adocContinue(m[4], lines[k])
		}
		c.pre.entry(m, k+1)
	}
	if title == "" && !c.anyMeta() {
		return k
	}
	a := c.pre.attrs
	if title != "" {
		a["doctitle"] = title
	}
	c.emit("", "---", titleLine)
	if title != "" {
		c.emit("", "title: "+c.pre.subst(title, titleLine), titleLine)
	}
	if v := a["author"]; v != "" {
		c.emit("", "author: "+v, titleLine)
	}
	if v := a["revdate"]; v != "" {
		c.emit("", "date: "+v, titleLine)
	} else if v := a["date"]; v != "" {
		c.emit("", "date: "+v, titleLine)
	}
	if v, ok := a["revnumber"]; ok && a["version"] == "" && v != "" {
		a["version"] = v
	}
	for _, key := range MetaKeys {
		if key == "title" || key == "author" || key == "date" || ListKeys[key] {
			continue
		}
		v, ok := a[key]
		if !ok || v == "" || adocBuiltins[key] == v && key != "lang" {
			continue
		}
		if key == "version" && a["revnumber"] == v && c.pre.attrs["si-version"] == "" {
			continue // an AsciiDoc revision is not si's version badge
		}
		if key == "description" || key == "subtitle" {
			v = strings.ReplaceAll(v, "\n", " ")
		}
		c.emit("", key+": "+v, titleLine)
	}
	c.emit("", "---", titleLine)
	if title != "" {
		c.emit("", "", titleLine)
		c.emit("", "# "+c.inline(c.pre.subst(title, titleLine), titleLine), titleLine)
		c.emit("", "", titleLine)
		c.wrote = true // the title slide: the first == starts a slide of its own
	}
	return k
}

// anyMeta reports whether the header set an si front matter key.
func (c *adocConv) anyMeta() bool {
	for _, key := range MetaKeys {
		if v, ok := c.pre.attrs[key]; ok && v != adocBuiltins[key] {
			return true
		}
	}
	return false
}

func (c *adocConv) authorLine(l string) {
	authors := strings.Split(l, ";")
	for n, au := range authors {
		m := adocAuthorRE.FindStringSubmatch(strings.TrimSpace(au))
		if m == nil {
			continue
		}
		suffix := ""
		if n > 0 {
			suffix = "_" + strconv.Itoa(n+1)
		}
		name := strings.Join(strings.Fields(strings.ReplaceAll(m[1], "_", " ")), " ")
		c.pre.attrs["author"+suffix] = name
		if m[2] != "" {
			c.pre.attrs["email"+suffix] = m[2]
		}
		parts := strings.Fields(name)
		if len(parts) > 0 {
			c.pre.attrs["firstname"+suffix] = parts[0]
			c.pre.attrs["lastname"+suffix] = parts[len(parts)-1]
			if len(parts) > 2 {
				c.pre.attrs["middlename"+suffix] = strings.Join(parts[1:len(parts)-1], " ")
			}
			ini := ""
			for _, p := range parts {
				r := []rune(p)
				ini += string(r[0])
			}
			c.pre.attrs["authorinitials"+suffix] = ini
		}
	}
	if len(authors) > 1 {
		var names []string
		for n := range authors {
			s := ""
			if n > 0 {
				s = "_" + strconv.Itoa(n+1)
			}
			if v := c.pre.attrs["author"+s]; v != "" {
				names = append(names, v)
			}
		}
		c.pre.attrs["authors"] = strings.Join(names, ", ")
		c.pre.attrs["author"] = strings.Join(names, ", ")
	}
}

func (c *adocConv) revLine(l string) {
	m := adocRevRE.FindStringSubmatch(strings.TrimSpace(l))
	if m == nil {
		return
	}
	if m[1] != "" {
		c.pre.attrs["revnumber"] = m[1]
	}
	if m[2] != "" {
		c.pre.attrs["revdate"] = strings.TrimSpace(m[2])
	} else if m[1] == "" && m[3] == "" {
		c.pre.attrs["revdate"] = strings.TrimSpace(l)
	}
	if m[3] != "" {
		c.pre.attrs["revremark"] = m[3]
	}
}

// battrs are the attributes of the next block: [style#id.role%opt,pos,k=v],
// [[id]], .Title.
type battrs struct {
	style   string
	id      string
	reftext string
	roles   []string
	opts    map[string]bool
	pos     []string // positional values after the style
	named   map[string]string
	title   string
	line    int
	any     bool
}

func (b *battrs) set(spec string, line int) {
	b.any, b.line = true, line
	if b.named == nil {
		b.named = map[string]string{}
	}
	if b.opts == nil {
		b.opts = map[string]bool{}
	}
	pos, named := attrList(spec)
	for k, v := range named {
		b.named[k] = v
		switch k {
		case "id":
			b.id = v
		case "role":
			b.roles = append(b.roles, strings.Fields(v)...)
		case "options", "opts":
			for _, o := range strings.Split(v, ",") {
				b.opts[strings.TrimSpace(o)] = true
			}
		case "reftext":
			b.reftext = v
		}
	}
	if len(pos) == 0 {
		return
	}
	first := pos[0]
	// the first value's shorthands: style#id.role%option
	style := first
	if i := strings.IndexAny(first, "#.%"); i >= 0 {
		style = first[:i]
		rest := first[i:]
		for rest != "" {
			mark := rest[0]
			rest = rest[1:]
			j := strings.IndexAny(rest, "#.%")
			val := rest
			if j >= 0 {
				val, rest = rest[:j], rest[j:]
			} else {
				rest = ""
			}
			switch mark {
			case '#':
				b.id = val
			case '.':
				b.roles = append(b.roles, val)
			case '%':
				b.opts[val] = true
			}
		}
	}
	if style != "" {
		b.style = style
	}
	b.pos = append(b.pos, pos[1:]...)
}

func (b *battrs) classes(base string) string {
	cl := append([]string{base}, b.roles...)
	return strings.TrimSpace(strings.Join(cl, " "))
}

func (b *battrs) idAttr() string {
	if b.id == "" {
		return ""
	}
	return ` id="` + html.EscapeString(b.id) + `"`
}

// lineKind tells what a line starts.
func (c *adocConv) delimiter(t string) (kind string, ok bool) {
	if strings.HasPrefix(t, "```") {
		return "fence", true
	}
	if t == "--" {
		return "open", true
	}
	if len(t) >= 4 {
		ch := t[0]
		if strings.Count(t, string(ch)) == len(t) {
			switch ch {
			case '-':
				return "listing", true
			case '.':
				return "literal", true
			case '=':
				return "example", true
			case '*':
				return "sidebar", true
			case '_':
				return "quote", true
			case '+':
				return "pass", true
			case '/':
				return "comment", true
			}
		}
	}
	if len(t) >= 4 && (t[0] == '|' || t[0] == ',' || t[0] == ':' || t[0] == '!') && strings.Count(t[1:], "=") == len(t)-1 {
		return "table", true
	}
	return "", false
}

// closing finds the line that closes the delimited block opened at i.
func closing(lines []aline, i int, delim string) int {
	for j := i + 1; j < len(lines); j++ {
		t := strings.TrimRight(lines[j].t, " \t")
		if t == delim || delim == "```" && strings.HasPrefix(t, "```") && strings.Trim(t, "`") == "" {
			return j
		}
	}
	return -1
}

var adocSiDirective = regexp.MustCompile(`^<!--`)

// blocks converts a run of lines at a nesting prefix ("" top level, "> " in
// a quote, spaces in a list item). depth: nesting of delimited blocks.
func (c *adocConv) blocks(lines []aline, prefix string, depth int) {
	var ba battrs
	reset := func() { ba = battrs{} }
	for i := 0; i < len(lines); {
		l := lines[i]
		t := strings.TrimRight(l.t, " \t")
		trim := strings.TrimSpace(t)
		if trim == "" {
			i++
			continue
		}
		if e, ok := strings.CutPrefix(t, tokAttr); ok { // an attribute that acts from here on
			if m := adocAttrEntryRE.FindStringSubmatch(e); m != nil {
				c.pre.set(m)
			}
			i++
			continue
		}
		if prefix == "" && !ba.any {
			c.flushFoot("", l.n) // the notes of the block before, on its slide
		}
		// si's own syntax first
		if adocSiDirective.MatchString(trim) {
			j := i
			for j < len(lines) && !strings.Contains(lines[j].t, "-->") {
				j++
			}
			if j >= len(lines) {
				j = len(lines) - 1
			}
			for k := i; k <= j; k++ {
				c.emit(prefix, lines[k].t, lines[k].n)
			}
			c.wrote = true
			i = j + 1
			continue
		}
		if prefix == "" && (trim == "---" || trim == "***" || trim == "* * *" || trim == "- - -") {
			c.flushFoot(prefix, l.n)
			c.blank(prefix, l.n)
			if trim == "---" {
				c.emit(prefix, "---", l.n)
			} else {
				c.emit(prefix, "***", l.n)
			}
			c.blank(prefix, l.n)
			i++
			reset()
			continue
		}
		if prefix == "" && adocNotesRE.MatchString(trim) {
			i = c.notes(lines, i)
			reset()
			continue
		}
		// block metadata
		if m := adocBlockAnch.FindStringSubmatch(trim); m != nil {
			ba.id, ba.reftext, ba.any, ba.line = m[1], m[2], true, l.n
			i++
			continue
		}
		if adocBlockAttr.MatchString(trim) && !c.script && !adocCheckRE.MatchString(trim) {
			ba.set(trim[1:len(trim)-1], l.n)
			i++
			continue
		}
		if m := adocTitleRE.FindStringSubmatch(trim); m != nil && !strings.HasPrefix(trim, "..") {
			ba.title, ba.any = m[1], true
			if ba.line == 0 {
				ba.line = l.n
			}
			i++
			continue
		}
		// sections
		if m := adocHeadingRE.FindStringSubmatch(t); m != nil && depth == 0 && prefix == "" {
			c.section(len(m[1])-1, m[2], &ba, l.n)
			reset()
			i++
			continue
		}
		// delimited blocks
		if kind, ok := c.delimiter(trim); ok {
			end := closing(lines, i, trim)
			if kind == "fence" {
				end = closing(lines, i, "```")
			}
			if end < 0 {
				c.warnf(l.n, "AsciiDoc: the %s block opened here (%s) is never closed: it runs to the end of the file", kind, trim)
				end = len(lines)
			}
			inner := lines[i+1 : min(end, len(lines))]
			c.delimited(kind, trim, inner, &ba, prefix, depth, l.n)
			reset()
			i = end + 1
			continue
		}
		// lists
		if c.isListStart(t) && !c.script {
			j := c.list(lines, i, prefix, &ba)
			reset()
			i = j
			continue
		}
		// block macros and breaks
		if trim == "<<<" {
			c.blank(prefix, l.n)
			if c.doc {
				c.emit(prefix, `<div class="page-break" style="break-after:page"></div>`, l.n)
			}
			c.blank(prefix, l.n)
			i++
			reset()
			continue
		}
		if trim == "'''" {
			c.blank(prefix, l.n)
			c.emit(prefix, "***", l.n)
			c.blank(prefix, l.n)
			i++
			reset()
			continue
		}
		if m := adocIncludeRE.FindStringSubmatch(trim); m != nil && m[1] == "" {
			c.includeDirective(m[2], m[3], prefix, l.n)
			i++
			reset()
			continue
		}
		if m := adocBlkMacroRE.FindStringSubmatch(trim); m != nil {
			if c.blockMacro(m[1], m[2], m[3], &ba, prefix, l.n) {
				i++
				reset()
				continue
			}
		}
		// Markdown-style quotes and raw HTML pass through
		if strings.HasPrefix(trim, "> ") || trim == ">" {
			j := i
			for j < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[j].t), ">") {
				q := strings.TrimSpace(lines[j].t)
				body := strings.TrimPrefix(strings.TrimPrefix(q, ">"), " ")
				if mdAlertRE.MatchString(q) {
					c.emit(prefix, q, lines[j].n)
				} else {
					c.emit(prefix, "> "+c.inline(body, lines[j].n), lines[j].n)
				}
				j++
			}
			c.blank(prefix, l.n)
			i = j
			reset()
			continue
		}
		if adocRawHTMLRE.MatchString(trim) {
			j := i
			for j < len(lines) && strings.TrimSpace(lines[j].t) != "" {
				c.emit(prefix, lines[j].t, lines[j].n)
				j++
			}
			c.blank(prefix, l.n)
			c.wrote = true
			i = j
			reset()
			continue
		}
		// a literal paragraph: indented lines
		if (t[0] == ' ' || t[0] == '\t') && ba.style == "" {
			j := i
			for j < len(lines) && strings.TrimSpace(lines[j].t) != "" {
				j++
			}
			c.literal(dedent(lines[i:j]), &ba, prefix, l.n)
			i = j
			reset()
			continue
		}
		// admonition paragraph
		if m := adocAdmonRE.FindStringSubmatch(trim); m != nil {
			j := c.paraEnd(lines, i)
			text := []string{m[2]}
			for _, x := range lines[i+1 : j] {
				text = append(text, strings.TrimSpace(x.t))
			}
			c.admonition(m[1], []aline{{strings.Join(text, "\n"), l.n}}, true, &ba, prefix, depth, l.n)
			i = j
			reset()
			continue
		}
		// a paragraph (perhaps styled: [quote], [verse], [source], [NOTE], …)
		j := c.paraEnd(lines, i)
		c.paragraph(lines[i:j], &ba, prefix, depth)
		reset()
		i = j
	}
	if ba.any && (ba.title != "" || ba.style != "") && ba.line > 0 {
		c.warnf(ba.line, "AsciiDoc: block attributes or a title with no block after them (dropped)")
	}
}

var (
	adocNotesRE   = regexp.MustCompile(`^(Notes|Points)(\[[^\]]*\])?:`)
	adocRawHTMLRE = regexp.MustCompile(`^</?[a-zA-Z][\w-]*(\s[^>]*)?/?>`)
	mdAlertBodyRE = regexp.MustCompile(`^>\s*\[!(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]`)
)

// paraEnd is the line after the paragraph that starts at i.
func (c *adocConv) paraEnd(lines []aline, i int) int {
	j := i + 1
	for ; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j].t)
		if t == "" || adocSiDirective.MatchString(t) || adocNotesRE.MatchString(t) && strings.HasPrefix(lines[j].t, t) {
			break
		}
		if _, ok := c.delimiter(t); ok {
			break
		}
		if adocBlockAttr.MatchString(t) && !c.script || adocBlockAnch.MatchString(t) {
			break
		}
		if t == "+" {
			break
		}
	}
	return j
}

// notes copies a Notes:/Points: block (si's teleprompter and speaker notes)
// to the next section, slide break or directive.
func (c *adocConv) notes(lines []aline, i int) int {
	c.flushFoot("", lines[i].n)
	c.blank("", lines[i].n)
	j := i
	for ; j < len(lines); j++ {
		t := strings.TrimRight(lines[j].t, " \t")
		trim := strings.TrimSpace(t)
		if j > i && (adocHeadingRE.MatchString(t) || trim == "---" || adocSiDirective.MatchString(trim) && !strings.HasPrefix(trim, "<!-- callout")) {
			break
		}
		if j > i && adocNotesRE.MatchString(trim) {
			c.emit("", trim, lines[j].n)
			continue
		}
		if j == i {
			c.emit("", trim, lines[j].n) // Notes: (2 min) as written
			continue
		}
		if m := adocULRE.FindStringSubmatch(t); m != nil {
			c.emit("", strings.Repeat("  ", len(m[1])-1)+"- "+c.notesInline(m[2], lines[j].n), lines[j].n)
			continue
		}
		c.emit("", c.notesInline(t, lines[j].n), lines[j].n)
	}
	c.wrote = true
	return j
}

// notesInline converts a teleprompter line: AsciiDoc markup, si's [CLICK]
// cues and the spoken text kept.
func (c *adocConv) notesInline(t string, line int) string {
	// [TERM …] and [BROWSER …] cues are commands for the presenter's tools: kept as written
	var cues []string
	t = ActCueRE.ReplaceAllStringFunc(t, func(m string) string {
		cues = append(cues, m)
		return fmt.Sprintf("\uE004%d\uE005", len(cues)-1)
	})
	t = c.inline(t, line)
	for k, m := range cues {
		t = strings.Replace(t, fmt.Sprintf("\uE004%d\uE005", k), m, 1)
	}
	return t
}

// isListStart reports a list item marker at the start of a line.
func (c *adocConv) isListStart(t string) bool {
	trim := strings.TrimSpace(t)
	if trim == "" {
		return false
	}
	if m := adocULRE.FindStringSubmatch(t); m != nil {
		return m[2] != "" || m[1] != "-"
	}
	if adocOLRE.MatchString(t) {
		m := adocOLRE.FindStringSubmatch(t)
		// "a. " and "i) " only count as markers inside a list: a sentence may start so
		if len(m[1]) == 2 && unicode.IsLetter(rune(m[1][0])) && m[1][1] == '.' {
			return false
		}
		if strings.HasSuffix(m[1], ")") {
			return false
		}
		return true
	}
	if adocCOLRE.MatchString(trim) {
		return true
	}
	if m := adocDLRE.FindStringSubmatch(t); m != nil && !strings.Contains(m[1], "://") && !strings.HasPrefix(trim, "//") {
		if _, ok := c.delimiter(trim); ok {
			return false
		}
		if adocBlkMacroRE.MatchString(trim) || strings.HasPrefix(trim, "include::") || strings.HasPrefix(trim, "image::") {
			return false
		}
		return true
	}
	return false
}

// dedent drops the common indentation of literal lines.
func dedent(lines []aline) []aline {
	ind := -1
	for _, l := range lines {
		if strings.TrimSpace(l.t) == "" {
			continue
		}
		n := len(l.t) - len(strings.TrimLeft(l.t, " \t"))
		if ind < 0 || n < ind {
			ind = n
		}
	}
	out := make([]aline, len(lines))
	for k, l := range lines {
		if len(l.t) >= ind && ind > 0 {
			l.t = l.t[ind:]
		}
		out[k] = l
	}
	return out
}

// ---------- sections ----------

// adocSectionID is Asciidoctor's id for a section title: lower case, what is
// not a letter, digit, space, hyphen or period dropped, spaces, periods and
// hyphens as idseparator, idprefix in front, a number for a repeat.
func (c *adocConv) adocSectionID(title string) string {
	prefix, ok := c.pre.attrs["idprefix"]
	if !ok {
		prefix = "_" // :idprefix!: is the default again, as in Asciidoctor
	}
	sep, ok := c.pre.attrs["idseparator"]
	if !ok {
		sep = "_"
	}
	// a link in the title gives the id its text only
	for _, re := range []*regexp.Regexp{adocLinkPrefixRE, adocLinkMacroRE} {
		title = re.ReplaceAllStringFunc(title, func(m string) string {
			if g := re.FindStringSubmatch(m); g[1] == "" && g[len(g)-1] != "" {
				return g[len(g)-1]
			}
			return m
		})
	}
	// the title as Asciidoctor has it then: replacements made (A -- B is
	// A&#8201;&#8212;&#8201;B), character references and tags dropped
	in := &adocInl{c: c, plain: true}
	s := in.restore(in.replacements(html.EscapeString(stripTags(title))))
	s = adocCharRefRE.ReplaceAllString(strings.ToLower(s), "")
	var b strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
		case r == ' ' || r == '.' || r == '-' || r == '\t':
			b.WriteRune(' ')
		}
	}
	id := b.String()
	if sep != "" {
		f := strings.Fields(id)
		id = strings.Join(f, sep)
	} else {
		id = strings.ReplaceAll(id, " ", "")
	}
	id = prefix + id
	if id == "" {
		id = "_section"
	}
	base := id
	for n := 2; c.secIDs[id] || c.ids[id] != "" && c.idLine[id] > 0; n++ {
		id = base + sep + strconv.Itoa(n)
		if sep == "" {
			id = base + "_" + strconv.Itoa(n)
		}
	}
	c.secIDs[id] = true
	return id
}

var (
	stripTagsRE   = regexp.MustCompile(`<[^>]*>`)
	adocCharRefRE = regexp.MustCompile(`&(?:[a-z][a-z]+\d{0,2}|#\d\d\d{0,4}|#x[\da-f][\da-f][\da-f]{0,3});`)
)

func stripTags(s string) string {
	s = adocQuoteMarksRE.ReplaceAllString(s, "$1")
	return stripTagsRE.ReplaceAllString(s, "")
}

var adocQuoteMarksRE = regexp.MustCompile("[*_`#]{1,2}([^*_`#]+)[*_`#]{1,2}")

func (c *adocConv) defineID(id, reftext string, line int) {
	if l, ok := c.idLine[id]; ok && l > 0 {
		f := c.sh.idFile[id]
		if l == line && f == c.path { // the same text read twice (a title, then its id)
			return
		}
		at := fmt.Sprintf("line %d", l)
		if f != c.path && f != "" {
			at = fmt.Sprintf("%s:%d", filepath.Base(f), l)
		}
		c.warnf(line, "AsciiDoc: duplicate id %q (first at %s)", id, at)
		return
	}
	c.idLine[id] = line
	c.sh.idFile[id] = c.path
	c.ids[id] = reftext
}

// blockRef is what an xref with no text calls a block: its reftext, else
// its .Title, as in Asciidoctor.
func (c *adocConv) blockRef(ba *battrs) string {
	if ba.reftext != "" || ba.title == "" {
		return ba.reftext
	}
	return c.plainTitle(ba.title)
}

func romanLetter(n int) string { return string(rune('A' + (n-1)%26)) }

func (c *adocConv) section(level int, title string, ba *battrs, line int) {
	if off, _ := strconv.Atoi(c.pre.attrs["leveloffset"]); off != 0 {
		level = min(max(level+off, 0), 5)
	}
	c.flushFoot("", line)
	c.flowText = c.infographic && adocFlowRE.MatchString(title)
	style := ba.style
	if style == "discrete" || style == "float" {
		c.blank("", line)
		id := ba.id
		if id == "" && c.sectids() {
			id = c.adocSectionID(title)
		}
		h := min(max(level+1, 2), 6)
		idA := ""
		if id != "" {
			idA = ` id="` + html.EscapeString(id) + `"`
			c.defineID(id, c.plainTitle(title), line)
		}
		c.emit("", fmt.Sprintf(`<h%d%s class="%s">%s</h%d>`, h, idA, ba.classes("discrete"), c.inlinePlain(title), h), line)
		c.blank("", line)
		c.wrote = true
		return
	}
	shown := title
	numbered := false
	if level >= 1 {
		if style == "appendix" && level == 1 {
			c.appendix++
			cap := c.pre.attrs["appendix-caption"]
			if cap != "" {
				cap += " "
			}
			shown = cap + romanLetter(c.appendix) + ": " + title
			c.inAppendix, c.appNum = true, nil
		} else if _, on := c.pre.attrs["sectnums"]; on && !adocSpecial[style] && !c.sh.noNums {
			lv, _ := strconv.Atoi(c.pre.attrs["sectnumlevels"])
			if lv == 0 {
				lv = 3
			}
			if level == 1 {
				c.inAppendix = false
			}
			nums := &c.secNum
			if c.inAppendix { // an appendix's sections: A.1., A.1.1.
				nums = &c.appNum
			}
			for len(*nums) < level {
				*nums = append(*nums, 0)
			}
			*nums = (*nums)[:level]
			(*nums)[level-1]++
			if level <= lv {
				var parts []string
				for _, n := range *nums {
					parts = append(parts, strconv.Itoa(n))
				}
				if c.inAppendix {
					parts[0] = romanLetter(c.appendix)
				}
				shown = strings.Join(parts, ".") + ". " + title
				numbered = true
			}
		}
	}
	_ = numbered
	id := ba.id
	if id == "" && c.sectids() {
		id = c.adocSectionID(title)
	} else if id != "" {
		c.secIDs[id] = true
	}
	ref := ba.reftext
	if ref == "" {
		ref = c.plainTitle(title) // an xref names the section by its title, not its number
		if style == "appendix" {
			ref = c.plainTitle(shown)
		}
	}
	if id != "" {
		c.defineID(id, ref, line)
	}
	if level >= 1 {
		c.toc = append(c.toc, adocTOC{level, id, c.plainTitle(shown)})
		if c.inPreamble && !c.tocPlaced && c.pre.attrs["toc"] == "preamble" {
			c.placeTOC("", line)
		}
		c.inPreamble = false
	}
	md := c.inline(shown, line)
	attr := ""
	if id != "" && (ba.id != "" || !c.rawHeads) {
		attr = " {#" + id
		for _, r := range ba.roles {
			attr += " ." + r
		}
		if adocSpecial[style] {
			attr += " ." + style
		}
		attr += "}"
	}
	if level == 0 {
		if ba.id == "" {
			attr = "" // the page's title: no id of its own, as in Asciidoctor
		}
		c.blank("", line)
		c.emit("", "# "+md+attr, line)
		c.blank("", line)
		c.wrote = true
		return
	}
	if level == 1 && c.wrote && !c.doc && !freshSlide(c.out) {
		c.blank("", line)
		c.emit("", "---", line)
	}
	c.blank("", line)
	c.emit("", strings.Repeat("#", level+1)+" "+md+attr, line)
	c.blank("", line)
	c.wrote = true
}

// stemBlock is display math: TeX as si's own $$ block, unless the block has
// an id, a title or a role to carry; AsciiMath as MathML.
func (c *adocConv) stemBlock(kind, src string, ba *battrs, line int) string {
	m := c.math(kind, src, true, line)
	plain := ba.id == "" && ba.title == "" && len(ba.roles) == 0
	if plain && strings.Contains(m, `encoding="application/x-tex"`) && !strings.Contains(src, "$$") {
		return "<div class=\"stemblock\">\n\n$$\n" + src + "\n$$\n\n</div>" // the wrapper a theme styles, as Asciidoctor's
	}
	t := ""
	if ba.title != "" {
		t = `<div class="title">` + c.inlinePlain(ba.title) + `</div>`
	}
	return `<div class="` + html.EscapeString(ba.classes("stemblock")) + `"` + ba.idAttr() + `>` + t + m + `</div>`
}

// adocBlockStyles: the styles si reads on each kind of delimited block
// (admonition styles are read on every kind that can hold blocks).
var adocBlockStyles = map[string]map[string]bool{
	"listing": {"listing": true, "source": true, "literal": true},
	"literal": {"literal": true, "listing": true, "source": true, "verse": true},
	"example": {"example": true},
	"sidebar": {"sidebar": true},
	"quote":   {"quote": true, "verse": true},
	"open":    {"open": true, "abstract": true, "partintro": true, "comment": true, "pass": true, "source": true, "listing": true, "quote": true, "verse": true, "example": true, "sidebar": true, "literal": true},
	"pass":    {"pass": true, "stem": true, "latexmath": true, "asciimath": true},
}

// adocListStyles: the styles si reads on a list.
var adocListStyles = map[string]bool{"arabic": true, "decimal": true, "loweralpha": true, "upperalpha": true, "lowerroman": true,
	"upperroman": true, "lowergreek": true, "horizontal": true, "qanda": true, "glossary": true, "bibliography": true, "checklist": true}

// adocUnread: attributes whose effect si does not apply (a warning, not silence).
var adocUnread = map[string]string{"doctype": "si reads the page type from type:",
	"hide-uri-scheme": "links show their scheme", "showtitle": "the title shows as si shows it"}

var adocFlowRE = regexp.MustCompile(`·\s*flow\b`)

var adocRawHeads = map[string]bool{"timeline": true, "infographic": true, "status": true, "post": true, "quiz": true,
	"task": true, "flashcard": true, "mindmap": true, "diagram": true, "design": true, "greeting": true, "screenplay": true,
	"playscript": true, "poster": true, "demo": true}

var adocSpecial = map[string]bool{"appendix": true, "glossary": true, "bibliography": true, "preface": true, "abstract": true,
	"colophon": true, "dedication": true, "index": true, "acknowledgments": true, "partintro": true}

func (c *adocConv) sectids() bool {
	_, on := c.pre.attrs["sectids"]
	return on
}

func (c *adocConv) plainTitle(t string) string {
	s := c.sh.plain(c.inlinePlain(t))
	return strings.TrimSpace(html.UnescapeString(stripTagsRE.ReplaceAllString(s, "")))
}

// freshSlide reports whether out ends a --- slide break followed only by
// blank lines and directives: a == heading there starts that slide, not one
// more.
func freshSlide(out []string) bool {
	for k := len(out) - 1; k >= 0; k-- {
		t := strings.TrimSpace(out[k])
		switch {
		case t == "---":
			return true
		case t == "" || strings.HasPrefix(t, "<!--") && strings.HasSuffix(t, "-->"):
		default:
			return false
		}
	}
	return true // only directives so far: the first slide
}

// ---------- paragraphs and simple blocks ----------

func (c *adocConv) paragraph(lines []aline, ba *battrs, prefix string, depth int) {
	n := lines[0].n
	var text []string
	for _, l := range lines {
		text = append(text, strings.TrimSpace(l.t))
	}
	body := strings.Join(text, "\n")
	if c.flowText && ba.style == "" { // an infographic's flow block: si's own A -[label]-> B lines, as written
		c.blank(prefix, n)
		for _, l := range lines {
			c.emit(prefix, l.t, l.n)
		}
		c.blank(prefix, n)
		c.wrote = true
		return
	}
	switch strings.ToLower(ba.style) {
	case "source", "listing":
		c.listing(lines, ba, prefix, n)
		return
	case "literal":
		c.literal(lines, ba, prefix, n)
		return
	case "quote":
		c.quote([]aline{{body, n}}, ba, prefix, depth, n, false)
		return
	case "verse":
		c.verse(lines, ba, prefix, n)
		return
	case "note", "tip", "important", "warning", "caution":
		c.admonition(strings.ToUpper(ba.style), []aline{{body, n}}, true, ba, prefix, depth, n)
		return
	case "stem", "latexmath", "asciimath":
		c.blank(prefix, n)
		c.emit(prefix, c.stemBlock(strings.ToLower(ba.style), body, ba, n), n)
		c.blank(prefix, n)
		return
	case "pass":
		c.blank(prefix, n)
		c.emit(prefix, body, n)
		c.blank(prefix, n)
		return
	case "comment": // [comment]: not published, as in Asciidoctor
		if !c.script {
			return
		}
	case "example":
		if ba.opts["collapsible"] {
			c.collapsible(ba, lines, prefix, depth, n)
			return
		}
	case "":
		// a quoted paragraph: "text" then -- Author, Source
		if k := len(text) - 1; k > 0 && strings.HasPrefix(text[0], `"`) && strings.HasSuffix(text[k-1], `"`) && strings.HasPrefix(text[k], "-- ") && !c.script {
			q := strings.Join(text[:k], "\n")
			qb := *ba
			qb.pos = strings.SplitN(text[k][3:], ", ", 2)
			c.quote([]aline{{q[1 : len(q)-1], n}}, &qb, prefix, depth, n, false)
			return
		}
	case "normal", "abstract", "partintro", "sidebar", "open":
	default:
		if tpl, ok := c.blockStyle(strings.ToLower(ba.style)); ok {
			c.styledBlock(tpl, lines, ba, prefix, n)
			return
		}
		if !c.script {
			c.warnf(ba.line, "AsciiDoc: block style [%s] is not converted (written as a paragraph)", ba.style)
		}
	}
	c.hardbreaks = ba.opts["hardbreaks"] || c.pre.attrs["hardbreaks-option"] != "" || hasAttr(c.pre.attrs, "hardbreaks")
	md := c.inline(body, n)
	c.hardbreaks = false
	wrap := ba.id != "" || len(ba.roles) > 0 || ba.title != "" || ba.style == "abstract" || ba.style == "sidebar" || ba.style == "example"
	if c.script && ba.style != "" { // [stage directions] in a screenplay: content
		md = "[" + strings.Join(append([]string{ba.style}, ba.pos...), ",") + "]\n" + md
	}
	c.blank(prefix, n)
	if wrap {
		cls := "paragraph"
		switch ba.style {
		case "abstract":
			cls = "quoteblock abstract"
		case "sidebar":
			cls = "sidebarblock"
		case "example":
			cls = "exampleblock"
		}
		c.emit(prefix, `<div class="`+html.EscapeString(ba.classes(cls))+`"`+ba.idAttr()+`>`, n)
		if ba.id != "" {
			c.defineID(ba.id, c.blockRef(ba), n)
		}
		if ba.title != "" {
			c.emit(prefix, `<div class="title">`+c.inlinePlain(ba.title)+`</div>`, n)
		}
		c.blank(prefix, n)
		c.emitPara(prefix, md, lines)
		c.blank(prefix, n)
		c.emit(prefix, `</div>`, n)
	} else {
		c.emitPara(prefix, md, lines)
	}
	c.blank(prefix, n)
	c.wrote = true
	if prefix == "" {
		c.flushFoot(prefix, n)
	}
}

// emitPara writes a paragraph's Markdown, each line at its own source line
// when the text kept its lines (a problem in its second line is there, not
// at its first).
func (c *adocConv) emitPara(prefix, md string, lines []aline) {
	out := strings.Split(md, "\n")
	for k, l := range out {
		n := lines[0].n
		if len(out) == len(lines) {
			n = lines[k].n
		}
		c.emit(prefix, l, n)
	}
}

func hasAttr(a map[string]string, k string) bool { _, ok := a[k]; return ok }

// flushFoot writes the footnote texts the last blocks collected.
func (c *adocConv) flushFoot(prefix string, line int) {
	if len(c.pendingFoot) == 0 || prefix != "" {
		return
	}
	c.blank("", line)
	for _, f := range c.pendingFoot {
		c.emit("", f, line)
	}
	c.blank("", line)
	c.pendingFoot = nil
}

// fence writes a code fence of body, its info string as given.
func (c *adocConv) fence(prefix, info string, body []aline, line int) {
	c.coHTML = false
	ticks := "```"
	for _, l := range body {
		for strings.Contains(l.t, ticks) {
			ticks += "`"
		}
	}
	c.blank(prefix, line)
	c.emit(prefix, ticks+info, line)
	for _, l := range body {
		c.emit(prefix, l.t, l.n)
	}
	c.emit(prefix, ticks, line)
	c.blank(prefix, line)
	c.wrote = true
}

var adocCalloutAutoRE = regexp.MustCompile(`<\.>`)

// listing is a [source] / ---- block: a fence si highlights, with its
// language, highlighted lines, numbers, title and si's fence options.
var adocConumRE = regexp.MustCompile(`(?:\s*<\d+>)+\s*$`)

// listingHTML writes a listing whose subs= adds inline markup to the code
// (+quotes, +macros, +replacements, normal) as Asciidoctor's listing block:
// a Markdown code block shows its text as written. It reports whether it
// wrote the block; its <1> markers are Asciidoctor's, and so is the
// callout list after it (emitList).
func (c *adocConv) listingHTML(body []aline, lang string, ba *battrs, prefix string, line int) bool {
	var quotes, macros, repl bool
	for _, v := range strings.Split(ba.named["subs"], ",") {
		switch strings.Trim(strings.TrimSpace(v), "+") {
		case "quotes", "q":
			quotes = true
		case "macros", "m":
			macros = true
		case "replacements", "r":
			repl = true
		case "normal", "n":
			quotes, macros, repl = true, true, true
		}
	}
	if !quotes && !macros && !repl {
		return false
	}
	var pre []string
	for _, l := range body {
		in := &adocInl{c: c, line: l.n, plain: true}
		marks := adocConumRE.FindString(l.t)
		t := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(strings.TrimSuffix(l.t, marks))
		if macros {
			t = in.macros(t)
		}
		if quotes {
			t = in.quotes(t)
		}
		if repl {
			t = in.replacements(t)
		}
		for _, n := range strings.Fields(marks) {
			t += ` <b class="conum">(` + strings.Trim(n, "<>") + `)</b>`
		}
		pre = append(pre, in.restore(t))
	}
	t, open, end := "", "<pre>", "</pre>"
	if ba.title != "" {
		t = `<div class="title">` + c.inlinePlain(ba.title) + `</div>`
	}
	if lang != "" {
		open, end = `<pre class="highlight"><code class="language-`+html.EscapeString(lang)+`" data-lang="`+html.EscapeString(lang)+`">`, "</code></pre>"
	}
	if ba.id != "" {
		c.defineID(ba.id, ba.reftext, line)
	}
	c.blank(prefix, line)
	// one line, so a blank line inside cannot end the HTML block
	c.emit(prefix, `<div class="`+html.EscapeString(ba.classes("listingblock"))+`"`+ba.idAttr()+`>`+t+`<div class="content">`+open+strings.Join(pre, "&#10;")+end+`</div></div>`, line)
	c.blank(prefix, line)
	c.wrote = true
	return true
}

func (c *adocConv) listing(body []aline, ba *battrs, prefix string, line int) {
	lang := ""
	if len(ba.pos) > 0 && ba.style == "source" || ba.style == "" && len(ba.pos) > 0 {
		lang = ba.pos[0]
	} else if ba.style != "" && ba.style != "source" && ba.style != "listing" {
		lang = ""
	}
	if v := ba.named["language"]; v != "" {
		lang = v
	}
	if lang == "" && ba.style == "source" {
		lang = c.pre.attrs["source-language"]
	}
	info := lang
	extra := ba.pos
	if len(extra) > 0 && lang == extra[0] {
		extra = extra[1:]
	}
	for _, a := range extra {
		if a = strings.TrimSpace(a); a != "" && a != "linenums" {
			info += " " + a // si's own fence options (window=mac, numbers, step="…")
		}
	}
	if ba.title != "" {
		info += fmt.Sprintf(" title=%q", ba.title)
	}
	keys := make([]string, 0, len(ba.named))
	for k := range ba.named {
		keys = append(keys, k)
	}
	sortStrings(keys)
	for _, k := range keys {
		v := ba.named[k]
		switch k {
		case "highlight":
			info += ` hl="` + adocRanges(v) + `"`
		case "linenums", "language", "id", "role", "options", "opts", "subs", "indent", "reftext":
		default:
			if strings.ContainsAny(v, " \t,") {
				info += " " + k + `="` + v + `"`
			} else {
				info += " " + k + "=" + v
			}
		}
	}
	if ba.opts["linenums"] || hasAttr(ba.named, "linenums") || len(ba.pos) > 1 && ba.pos[1] == "linenums" {
		info += " linenos"
	}
	// <.> markers numbered in order
	n := 0
	out := make([]aline, len(body))
	for k, l := range body {
		l.t = adocCalloutAutoRE.ReplaceAllStringFunc(l.t, func(string) string { n++; return "<" + strconv.Itoa(n) + ">" })
		out[k] = l
	}
	c.colistN = 0
	if c.coHTML = c.listingHTML(out, lang, ba, prefix, line); c.coHTML {
		return
	}
	if v := ba.named["id"]; v != "" { // id=NAME: si's code-window show (or chart) id, as in the Markdown fence
		info += " id=" + v
	} else if ba.id != "" { // [#name]: an anchor before the block
		c.defineID(ba.id, c.blockRef(ba), line)
		c.blank(prefix, line)
		c.emit(prefix, `<a id="`+html.EscapeString(ba.id)+`"></a>`, line)
	}
	c.fence(prefix, strings.TrimSpace(info), out, line)
}

// literal is a .... block or an indented paragraph: shown as written.
func (c *adocConv) literal(body []aline, ba *battrs, prefix string, line int) {
	if ba.title == "" && prefix == "" && !c.afterList() { // as Markdown's own indented code: plain, no highlighting
		c.blank(prefix, line)
		for _, l := range body {
			c.emit("", "    "+l.t, l.n)
		}
		c.blank(prefix, line)
		c.wrote = true
		return
	}
	// elsewhere Asciidoctor's literal block: preformatted, no language label
	// (one line, so a blank line inside cannot end the HTML block)
	t := ""
	if ba.title != "" {
		t = `<div class="title">` + c.inlinePlain(ba.title) + `</div>`
	}
	if ba.id != "" {
		c.defineID(ba.id, c.blockRef(ba), line)
	}
	var pre []string
	for _, l := range body {
		pre = append(pre, html.EscapeString(l.t))
	}
	c.blank(prefix, line)
	c.emit(prefix, `<div class="`+html.EscapeString(ba.classes("literalblock"))+`"`+ba.idAttr()+`>`+t+`<div class="content"><pre>`+strings.Join(pre, "&#10;")+`</pre></div></div>`, line)
	c.blank(prefix, line)
	c.wrote = true
}

// afterList: the last text written is a Markdown list, which would take an
// indented block in as its own.
func (c *adocConv) afterList() bool {
	for k := len(c.out) - 1; k >= 0; k-- {
		if t := c.out[k]; strings.TrimSpace(t) != "" {
			return strings.HasPrefix(t, " ") || adocMDListRE.MatchString(t)
		}
	}
	return false
}

var adocMDListRE = regexp.MustCompile(`^(?:[-*+]|\d+[.)])(?:\s|$)`)

func (c *adocConv) captioned(kind string, ba *battrs) string {
	if ba.title == "" {
		return ""
	}
	cap := ""
	if v, ok := ba.named["caption"]; ok {
		cap = v
	} else {
		var n *int
		attr := ""
		switch kind {
		case "example":
			n, attr = &c.exN, "example-caption"
		case "table":
			n, attr = &c.tableN, "table-caption"
		case "figure":
			n, attr = &c.figN, "figure-caption"
		}
		if n != nil {
			if label, ok := c.pre.attrs[attr]; ok && label != "" {
				*n++
				cap = fmt.Sprintf("%s %d. ", label, *n)
			}
		}
	}
	return cap + c.inlinePlain(ba.title)
}

// wrapped writes <div class=…>, its title, the inner blocks and </div>.
func (c *adocConv) wrapped(cls string, ba *battrs, kind string, inner []aline, prefix string, depth int, line int) {
	c.blank(prefix, line)
	c.emit(prefix, `<div class="`+html.EscapeString(ba.classes(cls))+`"`+ba.idAttr()+`>`, line)
	if ba.id != "" {
		c.defineID(ba.id, c.blockRef(ba), line)
	}
	if t := c.captioned(kind, ba); t != "" {
		c.emit(prefix, `<div class="title">`+t+`</div>`, line)
	}
	c.emit(prefix, `<div class="content">`, line)
	c.blank(prefix, line)
	c.blocks(inner, prefix, depth+1)
	c.blank(prefix, line)
	c.emit(prefix, `</div>`, line)
	c.emit(prefix, `</div>`, line)
	c.blank(prefix, line)
	c.wrote = true
}

func (c *adocConv) delimited(kind, delim string, inner []aline, ba *battrs, prefix string, depth int, line int) {
	style := strings.ToLower(ba.style)
	if style == "tabs" && kind == "example" {
		c.tabs(inner, prefix, depth, line)
		return
	}
	if style == "comment" && kind == "open" && !c.script { // [comment] on an open block: not published
		return
	}
	if tpl, ok := c.blockStyle(style); ok && style != "" && kind != "table" && kind != "comment" && kind != "fence" {
		c.styledBlock(tpl, inner, ba, prefix, line)
		return
	}
	if ok := adocBlockStyles[kind]; ok != nil && style != "" && !ok[style] && !adocAdmonStyles[style] && !c.script {
		c.warnf(ba.line, "AsciiDoc: block style [%s] is not converted (written as a plain %s block)", ba.style, kind)
	}
	if adocAdmonStyles[style] && (kind == "example" || kind == "open" || kind == "quote" || kind == "sidebar") {
		c.admonition(strings.ToUpper(style), inner, false, ba, prefix, depth, line)
		return
	}
	switch kind {
	case "fence":
		info := strings.TrimSpace(strings.TrimLeft(delim, "`"))
		c.fence(prefix, info, inner, line)
	case "listing":
		if style == "" {
			style = "listing"
		}
		c.listing(inner, ba, prefix, line)
	case "literal":
		if style == "source" || style == "listing" {
			c.listing(inner, ba, prefix, line)
		} else {
			c.literal(inner, ba, prefix, line)
		}
	case "pass":
		if style == "stem" || style == "latexmath" || style == "asciimath" {
			var b []string
			for _, l := range inner {
				b = append(b, l.t)
			}
			c.blank(prefix, line)
			c.emit(prefix, c.stemBlock(style, strings.Join(b, "\n"), ba, line), line)
			c.blank(prefix, line)
			return
		}
		c.blank(prefix, line)
		first := ""
		for _, l := range inner {
			if strings.TrimSpace(l.t) != "" {
				first = strings.TrimSpace(l.t)
				break
			}
		}
		wrap := !adocRawHTMLRE.MatchString(first)
		if wrap {
			c.emit(prefix, `<div class="passthrough">`, line)
		}
		for _, l := range inner {
			if strings.TrimSpace(l.t) == "" {
				c.emit(prefix, "<!---->", l.n) // keeps the raw HTML one block
			} else {
				c.emit(prefix, l.t, l.n)
			}
		}
		if wrap {
			c.emit(prefix, `</div>`, line)
		}
		c.blank(prefix, line)
		c.wrote = true
	case "comment":
	case "example":
		if ba.opts["collapsible"] {
			c.collapsible(ba, inner, prefix, depth, line)
			return
		}
		c.wrapped("exampleblock", ba, "example", inner, prefix, depth, line)
	case "sidebar":
		c.wrapped("sidebarblock", ba, "", inner, prefix, depth, line)
	case "open":
		switch style {
		case "abstract":
			c.wrapped("quoteblock abstract", ba, "", inner, prefix, depth, line)
		case "partintro":
			c.wrapped("openblock partintro", ba, "", inner, prefix, depth, line)
		case "source", "listing":
			c.listing(inner, ba, prefix, line)
		case "verse":
			c.verse(inner, ba, prefix, line)
		case "quote":
			c.quote(inner, ba, prefix, depth, line, true)
		case "sidebar":
			c.wrapped("sidebarblock", ba, "", inner, prefix, depth, line)
		case "example":
			c.wrapped("exampleblock", ba, "example", inner, prefix, depth, line)
		case "pass":
			c.delimited("pass", "++++", inner, &battrs{}, prefix, depth, line)
		default:
			if ba.any && (ba.id != "" || len(ba.roles) > 0 || ba.title != "") {
				c.wrapped("openblock", ba, "", inner, prefix, depth, line)
			} else {
				c.blocks(inner, prefix, depth+1) // an open block with nothing on it is only a group
			}
		}
	case "quote":
		if style == "verse" {
			c.verse(inner, ba, prefix, line)
		} else {
			c.quote(inner, ba, prefix, depth, line, true)
		}
	case "table":
		c.table(delim, inner, ba, prefix, depth, line)
	}
}

// collapsible is [%collapsible] on an example block: <details>, open with
// %open, its title the summary (Details without one), as in Asciidoctor.
func (c *adocConv) collapsible(ba *battrs, inner []aline, prefix string, depth int, line int) {
	if ba.id != "" {
		c.defineID(ba.id, c.blockRef(ba), line)
	}
	cls := ""
	if len(ba.roles) > 0 {
		cls = ` class="` + html.EscapeString(strings.Join(ba.roles, " ")) + `"`
	}
	open := ""
	if ba.opts["open"] {
		open = " open"
	}
	title := "Details"
	if ba.title != "" {
		title = c.inlinePlain(ba.title)
	}
	c.blank(prefix, line)
	c.emit(prefix, `<details`+ba.idAttr()+cls+open+`>`, line)
	c.emit(prefix, `<summary class="title">`+title+`</summary>`, line)
	c.emit(prefix, `<div class="content">`, line)
	c.blank(prefix, line)
	c.blocks(inner, prefix, depth+1)
	c.blank(prefix, line)
	c.emit(prefix, `</div>`, line)
	c.emit(prefix, `</details>`, line)
	c.blank(prefix, line)
	c.wrote = true
}

var adocAdmonStyles = map[string]bool{"note": true, "tip": true, "important": true, "warning": true, "caution": true}

// admonition is a GitHub-style alert: si's callout in every page and book.
func (c *adocConv) admonition(kind string, inner []aline, para bool, ba *battrs, prefix string, depth int, line int) {
	c.blank(prefix, line)
	if ba.id != "" {
		c.defineID(ba.id, c.blockRef(ba), line)
		c.emit(prefix, `<a id="`+html.EscapeString(ba.id)+`"></a>`, line)
		c.blank(prefix, line)
	}
	if len(ba.roles) > 0 { // [NOTE.role]: the callout inside a block that carries the role
		c.emit(prefix, `<div class="`+html.EscapeString(strings.Join(ba.roles, " "))+`">`, line)
		c.blank(prefix, line)
		defer func() {
			c.emit(prefix, `</div>`, line)
			c.blank(prefix, line)
		}()
	}
	c.emit(prefix, "> [!"+kind+"]", line)
	q := prefix + "> "
	if ba.title != "" {
		c.emit(q, "**"+c.inline(ba.title, line)+"**", line)
		c.emit(q, "", line)
	}
	if para {
		c.emit(q, c.inline(inner[0].t, line), line)
	} else {
		c.blocks(inner, q, depth+1)
		// a trailing blank > line would end the quote early: drop it
		for len(c.out) > 0 && strings.TrimSpace(c.out[len(c.out)-1]) == strings.TrimSpace(q) {
			c.out, c.from = c.out[:len(c.out)-1], c.from[:len(c.from)-1]
		}
	}
	c.blank(prefix, line)
	c.wrote = true
}

func (c *adocConv) attribution(ba *battrs) string {
	who, cite := ba.named["attribution"], ba.named["citetitle"]
	if who == "" && len(ba.pos) > 0 {
		who = ba.pos[0]
	}
	if cite == "" && len(ba.pos) > 1 {
		cite = ba.pos[1]
	}
	if who == "" && cite == "" {
		return ""
	}
	s := `<div class="attribution">`
	if who != "" {
		s += "&#8212; " + c.inlinePlain(who)
	}
	if cite != "" {
		if who != "" {
			s += "<br>"
		}
		s += "<cite>" + c.inlinePlain(cite) + "</cite>"
	}
	return s + "</div>"
}

// quote is a quote block or a [quote] paragraph: a > blockquote, wrapped
// with its attribution when it has one.
func (c *adocConv) quote(inner []aline, ba *battrs, prefix string, depth int, line int, blocks bool) {
	attr := c.attribution(ba)
	if attr == "" && ba.id == "" && len(ba.roles) == 0 && ba.title == "" {
		c.blank(prefix, line)
		if blocks {
			start := len(c.out)
			c.blocks(inner, prefix+"> ", depth+1)
			for start < len(c.out) && strings.TrimSpace(c.out[start]) == ">" { // no empty line opening the quote
				c.out, c.from = append(c.out[:start], c.out[start+1:]...), append(c.from[:start], c.from[start+1:]...)
			}
			for len(c.out) > 0 && strings.TrimSpace(c.out[len(c.out)-1]) == ">" {
				c.out, c.from = c.out[:len(c.out)-1], c.from[:len(c.from)-1]
			}
		} else {
			c.emit(prefix+"> ", c.inline(inner[0].t, line), line)
		}
		c.blank(prefix, line)
		c.wrote = true
		return
	}
	c.blank(prefix, line)
	c.emit(prefix, `<div class="`+html.EscapeString(ba.classes("quoteblock"))+`"`+ba.idAttr()+`>`, line)
	if ba.id != "" {
		c.defineID(ba.id, c.blockRef(ba), line)
	}
	if ba.title != "" {
		c.emit(prefix, `<div class="title">`+c.inlinePlain(ba.title)+`</div>`, line)
	}
	c.emit(prefix, `<blockquote>`, line)
	c.blank(prefix, line)
	if blocks {
		c.blocks(inner, prefix, depth+1)
	} else {
		c.emit(prefix, c.inline(inner[0].t, line), line)
	}
	c.blank(prefix, line)
	c.emit(prefix, `</blockquote>`, line)
	if attr != "" {
		c.emit(prefix, attr, line)
	}
	c.emit(prefix, `</div>`, line)
	c.blank(prefix, line)
	c.wrote = true
}

// verse keeps its line breaks and spacing.
func (c *adocConv) verse(inner []aline, ba *battrs, prefix string, line int) {
	var b []string
	for _, l := range inner {
		b = append(b, c.inlinePlain(l.t))
	}
	c.blank(prefix, line)
	c.emit(prefix, `<div class="`+html.EscapeString(ba.classes("verseblock"))+`"`+ba.idAttr()+`>`, line)
	if ba.title != "" {
		c.emit(prefix, `<div class="title">`+c.inlinePlain(ba.title)+`</div>`, line)
	}
	text := strings.Join(b, "\n")
	text = strings.ReplaceAll(text, "\n\n", "\n<!---->\n") // a blank line inside would end the HTML block
	c.emit(prefix, `<pre class="content">`+text+`</pre>`, line)
	if a := c.attribution(ba); a != "" {
		c.emit(prefix, a, line)
	}
	c.emit(prefix, `</div>`, line)
	c.blank(prefix, line)
	c.wrote = true
}

// ---------- block macros ----------

func (c *adocConv) includeDirective(target, attrs, prefix string, line int) {
	opts := ""
	off := c.pre.attrs["leveloffset"]
	for _, a := range splitQuoted(attrs) {
		k, v, _ := strings.Cut(strings.TrimSpace(a), "=")
		v = strings.Trim(v, `"`)
		switch k {
		case "lines":
			opts += " lines=" + adocRanges(v)
		case "tag", "tags":
			opts += " tag=" + strings.ReplaceAll(v, ";", ",")
		case "leveloffset":
			off = adocLevelOffset(off, v)
		case "", "opts", "options", "encoding":
		case "indent":
			c.warnf(line, "AsciiDoc: include:: option %s is not read (the part's indents stay as written)", k)
		default:
			c.warnf(line, "AsciiDoc: include:: option %s is not read", k)
		}
	}
	if adocOptional(attrs) && c.pre.dir != "" { // opts=optional: a missing file is skipped, as in Asciidoctor
		p := c.pre.subst(target, line)
		if !filepath.IsAbs(p) {
			p = filepath.Join(c.pre.dir, filepath.FromSlash(p))
		}
		if _, err := os.Stat(p); err != nil {
			return
		}
	}
	if n, _ := strconv.Atoi(off); n != 0 {
		opts += " leveloffset=" + strconv.Itoa(n)
	}
	c.blank(prefix, line)
	c.emit(prefix, "<!-- include: "+target+opts+" -->", line)
	c.blank(prefix, line)
	c.wrote = true
}

var adocYouTubeIDRE = regexp.MustCompile(`^[\w-]{6,}$`)

// blockMacro handles image::, video::, audio:: and toc::; false: not a
// macro si knows (the line is then a paragraph, with a warning).
func (c *adocConv) blockMacro(name, target, attrs string, ba *battrs, prefix string, line int) bool {
	if c.userBlockMacro(name, target, attrs, prefix, line) {
		return true
	}
	pos, named := attrList(attrs)
	for k, v := range named {
		if ba.named == nil {
			ba.named = map[string]string{}
		}
		ba.named[k] = v
		switch k {
		case "id":
			ba.id = v
		case "role":
			ba.roles = append(ba.roles, strings.Fields(v)...)
		case "title":
			ba.title = v
		}
	}
	opts := map[string]bool{}
	for _, o := range strings.Split(named["options"]+","+named["opts"], ",") {
		if o = strings.TrimSpace(o); o != "" {
			opts[o] = true
		}
	}
	for o := range ba.opts {
		opts[o] = true
	}
	switch name {
	case "image":
		c.blockImage(target, pos, emptyAlt(attrs), ba, prefix, line)
	case "video":
		c.video(target, pos, ba, opts, prefix, line)
	case "audio":
		src := c.imagePathFor(target, "")
		c.blank(prefix, line)
		ctl := " controls"
		if opts["nocontrols"] {
			ctl = ""
		}
		extra := ""
		for _, o := range []string{"autoplay", "loop"} {
			if opts[o] {
				extra += " " + o
			}
		}
		c.emit(prefix, `<div class="`+html.EscapeString(ba.classes("audioblock"))+`"`+ba.idAttr()+`>`, line)
		if ba.title != "" {
			c.emit(prefix, `<div class="title">`+c.inlinePlain(ba.title)+`</div>`, line)
		}
		c.emit(prefix, `<div class="content"><audio src="`+html.EscapeString(src)+`"`+ctl+extra+`>Your browser does not support the audio tag.</audio></div>`, line)
		c.emit(prefix, `</div>`, line)
		c.blank(prefix, line)
	case "toc":
		if c.pre.attrs["toc"] == "macro" {
			c.placeTOC(prefix, line)
		} else {
			c.warnf(line, "AsciiDoc: toc::[] needs :toc: macro in the header (ignored)")
		}
	default:
		c.warnf(line, "AsciiDoc: block macro %s:: is not converted (written as text)", name)
		return false
	}
	c.wrote = true
	return true
}

func (c *adocConv) imagePathFor(target, dirAttr string) string {
	if dirAttr == "" {
		return target
	}
	return c.imagePath(target)
}

func (c *adocConv) blockImage(target string, pos []string, noAlt bool, ba *battrs, prefix string, line int) {
	alt := ba.named["alt"]
	if alt == "" && len(pos) > 0 {
		alt = pos[0]
	}
	if alt == "" && !noAlt {
		alt = adocAutoAlt(target)
	}
	w, h := ba.named["width"], ba.named["height"]
	if w == "" && len(pos) > 1 {
		w = pos[1]
	}
	if h == "" && len(pos) > 2 {
		h = pos[2]
	}
	src := c.imagePath(target)
	link, align := ba.named["link"], ba.named["align"]
	if align == "" {
		align = ba.named["float"]
	}
	c.blank(prefix, line)
	if w == "" && h == "" && link == "" && align == "" && ba.id == "" && len(ba.roles) == 0 && ba.named["caption"] == "" {
		title := ""
		if ba.title != "" { // si numbers it as a figure in documents and books
			title = ` "` + strings.ReplaceAll(c.pre.subst(ba.title, line), `"`, `\"`) + `"`
		}
		c.emit(prefix, "!["+adocEscapeMD(alt)+"]("+mdURL(src)+title+")", line)
		c.blank(prefix, line)
		return
	}
	cls := ba.classes("imageblock")
	if align != "" {
		cls += " text-" + align
	}
	c.emit(prefix, `<div class="`+html.EscapeString(cls)+`"`+ba.idAttr()+`>`, line)
	if ba.id != "" {
		c.defineID(ba.id, c.blockRef(ba), line)
	}
	img := `<img src="` + html.EscapeString(src) + `" alt="` + html.EscapeString(alt) + `"` + sizeAttrs(w, h) + `>`
	if link != "" {
		img = `<a class="image" href="` + html.EscapeString(link) + `">` + img + `</a>`
	}
	c.emit(prefix, `<div class="content">`+img+`</div>`, line)
	if t := c.captioned("figure", ba); t != "" {
		c.emit(prefix, `<div class="title">`+t+`</div>`, line)
	}
	c.emit(prefix, `</div>`, line)
	c.blank(prefix, line)
}

// video is a local video (played in the page) or a YouTube or Vimeo one: a
// link that opens it (a built page loads nothing from the network).
func (c *adocConv) video(target string, pos []string, ba *battrs, opts map[string]bool, prefix string, line int) {
	kind := ""
	if len(pos) > 0 {
		kind = strings.ToLower(pos[0])
	}
	if p := ba.named["poster"]; p == "youtube" || p == "vimeo" {
		kind = p
	}
	c.blank(prefix, line)
	c.emit(prefix, `<div class="`+html.EscapeString(ba.classes("videoblock"))+`"`+ba.idAttr()+`>`, line)
	if ba.title != "" {
		c.emit(prefix, `<div class="title">`+c.inlinePlain(ba.title)+`</div>`, line)
	}
	switch kind {
	case "youtube", "vimeo":
		u := "https://www.youtube.com/watch?v=" + target
		name := "YouTube"
		if kind == "vimeo" {
			u, name = "https://vimeo.com/"+target, "Vimeo"
		}
		if kind == "youtube" && !adocYouTubeIDRE.MatchString(target) {
			c.warnf(line, "AsciiDoc: video::%s[youtube] does not look like a YouTube id", target)
		}
		label := ba.title
		if label == "" {
			label = "Watch on " + name
		}
		c.emit(prefix, `<div class="content"><a class="video-link" href="`+html.EscapeString(u)+`" target="_blank" rel="noopener">&#9654; `+html.EscapeString(label)+`</a></div>`, line)
	default:
		src := c.imagePath(target)
		if v := strings.TrimSuffix(c.pre.attrs["imagesdir"], "/"); v == "" {
			src = target
		}
		attrs := ""
		if !opts["nocontrols"] {
			attrs += " controls"
		}
		for _, o := range []string{"autoplay", "loop", "muted"} {
			if opts[o] {
				attrs += " " + o
			}
		}
		if p := ba.named["poster"]; p != "" {
			attrs += ` poster="` + html.EscapeString(p) + `"`
		}
		w, h := ba.named["width"], ba.named["height"]
		frag := ""
		if s, e := ba.named["start"], ba.named["end"]; s != "" || e != "" {
			frag = "#t=" + s
			if e != "" {
				frag += "," + e
			}
		}
		c.emit(prefix, `<div class="content"><video src="`+html.EscapeString(src+frag)+`"`+sizeAttrs(w, h)+attrs+` preload="metadata" playsinline>Your browser does not support the video tag.</video></div>`, line)
	}
	c.emit(prefix, `</div>`, line)
	c.blank(prefix, line)
}

func (c *adocConv) placeTOC(prefix string, line int) {
	c.tocPlaced = true
	c.blank(prefix, line)
	c.emit(prefix, tokTOC, line)
	c.blank(prefix, line)
}

// ---------- the end: xrefs, the table of contents ----------

// xrefLink is the link an xref writes (label: its text, converted; "" =
// the target's). An xref inside the document is a token resolved once every
// include is read (adocShared.resolve); one to another file links to it now,
// named by its text, else that file's reftext or title for the id, else (as
// Asciidoctor) the page's name.
func (c *adocConv) xrefLink(target, label string, plain bool, line int) string {
	file, frag, hasHash := strings.Cut(target, "#")
	if !hasHash {
		// <<other.adoc>> or <<id>>
		if !strings.HasSuffix(file, ".adoc") && !strings.HasSuffix(file, ".asciidoc") {
			frag, file = file, ""
		}
	}
	if file == "" {
		x := adocXref{id: frag, text: label, plain: plain, file: c.path, line: line}
		if x.col, x.end = c.span(line, "", "<<"+target+">>"); x.col == 0 { // <<id>> before <<id2>>
			if x.col, x.end = c.span(line, ">>", "<<"+target+",", "<<"+target); x.col == 0 {
				x.col, x.end = c.span(line, "]", "xref:"+target+"[")
			}
		}
		if strings.ContainsAny(frag, " .'-") {
			in := &adocInl{c: c, plain: true}
			x.title = strings.TrimSpace(html.UnescapeString(in.restore(in.replacements(strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(frag)))))
		}
		c.sh.xrefs = append(c.sh.xrefs, x)
		return string(tokXrefOpen) + strconv.Itoa(len(c.sh.xrefs)-1) + string(tokXrefClose)
	}
	if ext := filepath.Ext(file); ext == "" {
		file += ".adoc" // xref:other#id[] names a document by its name
	}
	href := file
	if hasHash {
		href += "#" + frag
	}
	if label == "" {
		t := ""
		if ids := c.sh.fileIDs(c.path, file); ids != nil {
			t = ids[frag] // "" names the document: its title
		}
		if t == "" {
			t = strings.TrimSuffix(file, filepath.Ext(file)) + ".html"
		}
		label = adocLinkText(t, plain)
	}
	return adocLink(href, label, plain)
}

func adocLinkText(t string, plain bool) string {
	if plain {
		return html.EscapeString(t)
	}
	return adocEscapeMD(t)
}

func adocLink(href, label string, plain bool) string {
	if plain {
		return `<a href="` + html.EscapeString(href) + `">` + label + `</a>`
	}
	return "[" + label + "](" + mdURL(href) + ")"
}

// fileIDs reads another AsciiDoc file (target, relative to from) for its ids
// and their reftexts or titles; "" is its title. nil when it cannot be read.
func (sh *adocShared) fileIDs(from, target string) map[string]string {
	if sh.noCross || from == "" || strings.Contains(target, "://") {
		return nil
	}
	path := target
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(from), filepath.FromSlash(target))
	}
	if m, ok := sh.files[path]; ok {
		return m
	}
	sh.files[path] = nil
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	sub := newAdocShared()
	sub.noCross = true
	r := adocConvertIn(string(raw), path, nil, true, sub, 0)
	m := sub.ids
	m[""] = r.attrs["doctitle"]
	sh.files[path] = m
	return m
}

// lookup finds the id an xref names: an id, else a section or block whose
// title (or reftext) is the target, as Asciidoctor resolves <<Some Title>>.
func (sh *adocShared) lookup(target string) (string, bool) {
	if _, ok := sh.idLine[target]; ok {
		return target, true
	}
	best := ""
	for id, t := range sh.ids {
		if t == target && sh.idLine[id] > 0 && (best == "" || sh.idLine[id] < sh.idLine[best]) {
			best = id
		}
	}
	return best, best != ""
}

// resolve writes the links of the xref tokens in l; warn hears of each one
// that names nothing (it reads [target], as in Asciidoctor).
func (sh *adocShared) resolve(l string, warn func(adocXref)) string {
	if !strings.ContainsRune(l, tokXrefOpen) {
		return l
	}
	var b strings.Builder
	for {
		i := strings.IndexRune(l, tokXrefOpen)
		j := strings.IndexRune(l, tokXrefClose)
		if i < 0 || j < i {
			b.WriteString(l)
			break
		}
		n, err := strconv.Atoi(l[i+len(string(tokXrefOpen)) : j])
		b.WriteString(l[:i])
		l = l[j+len(string(tokXrefClose)):]
		if err != nil || n < 0 || n >= len(sh.xrefs) {
			continue
		}
		x := sh.xrefs[n]
		id, ok := sh.lookup(x.id)
		if !ok && x.title != "" {
			id, ok = sh.lookup(x.title)
		}
		if !ok {
			id = x.id
			warn(x)
		}
		label := x.text
		if label == "" {
			t := sh.ids[id]
			if !ok || t == "" {
				t = "[" + x.id + "]"
			}
			label = adocLinkText(t, x.plain)
		}
		b.WriteString(adocLink("#"+id, label, x.plain))
	}
	return b.String()
}

// plain is an xref token's text where no link can go (a title read as text).
func (sh *adocShared) plain(s string) string {
	for strings.ContainsRune(s, tokXrefOpen) {
		i := strings.IndexRune(s, tokXrefOpen)
		j := strings.IndexRune(s, tokXrefClose)
		if j < i {
			break
		}
		t := ""
		if n, err := strconv.Atoi(s[i+len(string(tokXrefOpen)) : j]); err == nil && n >= 0 && n < len(sh.xrefs) {
			if t = sh.xrefs[n].text; t == "" {
				t = "[" + sh.xrefs[n].id + "]"
			}
		}
		s = s[:i] + t + s[j+len(string(tokXrefClose)):]
	}
	return s
}

func (c *adocConv) finish() {
	// the table of contents
	toc, on := c.pre.attrs["toc"]
	if on && !c.tocPlaced && toc != "macro" && toc != "preamble" {
		// auto, left, right, top: after the header
		at := 0
		if len(c.out) > 0 && c.out[0] == "---" { // after the front matter
			for k := 1; k < len(c.out); k++ {
				if c.out[k] == "---" {
					at = k + 1
					break
				}
			}
		}
		for k := at; k < len(c.out); k++ { // and after the title, if the page starts with one
			if strings.HasPrefix(c.out[k], "# ") {
				at = k + 1
				break
			}
			if strings.HasPrefix(c.out[k], "#") || c.out[k] == "---" {
				break
			}
		}
		c.out = append(c.out[:at], append([]string{"", tokTOC, ""}, c.out[at:]...)...)
		f := 0
		if at < len(c.from) {
			f = c.from[at]
		}
		c.from = append(c.from[:at], append([]int{f, f, f}, c.from[at:]...)...)
	}
	for k, l := range c.out {
		if strings.TrimSpace(l) == tokTOC {
			c.out[k] = c.tocHTML()
		}
	}
	// lines holding several (the TOC) keep their source line for each
	var from []int
	for k, l := range c.out {
		for range strings.Count(l, "\n") + 1 {
			from = append(from, c.from[k])
		}
	}
	c.from = from
}

func (c *adocConv) tocHTML() string {
	levels, _ := strconv.Atoi(c.pre.attrs["toclevels"])
	if levels == 0 {
		levels = 2
	}
	var b strings.Builder
	b.WriteString(`<div id="toc" class="toc">` + "\n")
	b.WriteString(`<div id="toctitle">` + html.EscapeString(c.pre.attrs["toc-title"]) + `</div>` + "\n")
	cur, open := 0, false // the depth, and whether an item at that depth is open: a sublist goes inside it
	for _, t := range c.toc {
		if t.level > levels {
			continue
		}
		for cur > t.level {
			if open {
				b.WriteString("</li>\n")
			}
			b.WriteString("</ul>\n")
			cur, open = cur-1, true
		}
		if cur == t.level && open {
			b.WriteString("</li>\n")
		}
		for cur < t.level {
			if cur > 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, `<ul class="sectlevel%d">`+"\n", cur+1)
			cur++
		}
		fmt.Fprintf(&b, `<li><a href="#%s">%s</a>`, html.EscapeString(t.id), html.EscapeString(t.text))
		open = true
	}
	for cur > 0 {
		if open {
			b.WriteString("</li>\n")
		}
		b.WriteString("</ul>\n")
		cur, open = cur-1, true
	}
	b.WriteString(`</div>`)
	return b.String()
}
