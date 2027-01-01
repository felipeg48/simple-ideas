// Package srcindex indexes a project's Markdown and AsciiDoc files for an
// editor: definitions (headings, anchors and ids, attributes, footnotes,
// link reference definitions) and references (xrefs, links to anchors,
// attribute uses, footnote uses, includes, images), each with its file and
// range, and the text edits that rename an id, attribute or footnote in
// every file (issue #66).
//
// It reads lines, not the converted page: it is fast enough to run on every
// typing pause, and one changed buffer is read again alone (Index caches each
// file by size and time, a buffer by its text).
//
// Positions are 1-based; columns count characters (runes) and the end column
// is exclusive, like si's lint findings.
package srcindex

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Range is a span of one file: Line/Col to EndLine/EndCol (exclusive).
type Range struct {
	Line    int `json:"line"`
	Col     int `json:"column"`
	EndLine int `json:"end_line"`
	EndCol  int `json:"end_column"`
}

// Kinds of definitions and references.
const (
	KindHeading   = "heading"   // a section title; Name is its id
	KindAnchor    = "anchor"    // [[id]], [#id], anchor:id[], {#id}, id="…"
	KindAttribute = "attribute" // :name: value (def), {name}, ifdef::name[] (ref)
	KindFootnote  = "footnote"  // [^x]: text / footnote:x[text] (def), [^x] / footnote:x[] (ref)
	KindLinkRef   = "linkref"   // [x]: url (def), [text][x] (ref)
	KindXref      = "xref"      // <<id>>, xref:f#id[], [t](#id), [t](f.md#id)
	KindInclude   = "include"   // include::f[], <!-- include: f -->
	KindImage     = "image"     // image::f[], image:f[], ![a](f)
)

// Def is a definition: Name in File at Range (the name's own span when it
// is written, else the title's). Auto: a heading id si makes from the title.
// IDRange: where a heading's id is written when not on its line (an anchor
// line above it, [[id]] or [#id]); that anchor is a definition too.
type Def struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Title   string `json:"title,omitempty"`
	File    string `json:"file"`
	Auto    bool   `json:"auto,omitempty"`
	IDRange *Range `json:"id_range,omitempty"`
	Range
}

// Ref is a reference to Name (Kind xref, attribute, footnote, linkref) or to
// Target, a project-relative file (include, image, and an xref to another
// file). Range is the name's span (the target's for include and image).
type Ref struct {
	Kind   string `json:"kind"`
	Name   string `json:"name,omitempty"`
	Target string `json:"target,omitempty"`
	File   string `json:"file"`
	Range
}

// File is one file's index.
type File struct {
	Defs []Def
	Refs []Ref
}

// Scan indexes one file's text; rel is its project-relative path (slashes).
func Scan(rel, text string) File {
	if isAdoc(rel) {
		return scanAdoc(rel, text)
	}
	return scanMarkdown(rel, text)
}

func isAdoc(rel string) bool {
	e := strings.ToLower(filepath.Ext(rel))
	return e == ".adoc" || e == ".asciidoc"
}

// IsSource reports whether a path is a file the index reads.
func IsSource(rel string) bool {
	e := strings.ToLower(filepath.Ext(rel))
	return e == ".md" || e == ".adoc" || e == ".asciidoc"
}

// ---------- the scanners ----------

type scanner struct {
	rel  string
	dir  string // rel's folder, for targets
	out  File
	line int
	text string // the current line
}

// at gives the range of text[b:e] on the current line (byte offsets).
func (s *scanner) at(b, e int) Range {
	c := utf8.RuneCountInString(s.text[:b]) + 1
	return Range{Line: s.line, Col: c, EndLine: s.line, EndCol: c + utf8.RuneCountInString(s.text[b:e])}
}

func (s *scanner) def(kind, name, title string, auto bool, r Range) {
	s.out.Defs = append(s.out.Defs, Def{Kind: kind, Name: name, Title: title, File: s.rel, Auto: auto, Range: r})
}

func (s *scanner) ref(kind, name, target string, r Range) {
	s.out.Refs = append(s.out.Refs, Ref{Kind: kind, Name: name, Target: target, File: s.rel, Range: r})
}

// target resolves a file reference written in rel to a project path ("" for
// a URL, an absolute path or one that leaves the project).
func (s *scanner) target(t string) string {
	t = strings.TrimSpace(t)
	if t == "" || strings.Contains(t, "://") || strings.HasPrefix(t, "data:") || strings.HasPrefix(t, "/") || strings.Contains(t, "{") {
		return ""
	}
	if i := strings.IndexAny(t, "?#"); i >= 0 {
		t = t[:i]
	}
	p := filepath.ToSlash(filepath.Clean(filepath.Join(s.dir, t)))
	if p == ".." || strings.HasPrefix(p, "../") {
		return ""
	}
	return p
}

// lazyRE compiles a pattern when it is first used: the patterns with Unicode
// classes are about 70 µs each to compile, paid by every si command at start
// otherwise (issue #87).
func lazyRE(pattern string) func() *regexp.Regexp {
	return sync.OnceValue(func() *regexp.Regexp { return regexp.MustCompile(pattern) })
}

var (
	mdHeadRE    = regexp.MustCompile(`^(#{1,6})[ \t]+(.*?)[ \t]*#*[ \t]*$`)
	mdHeadIDRE  = lazyRE(`\{[^}]*#(\p{L}[\p{L}\p{M}\p{N}_:.-]*)[^}]*\}\s*$`)
	mdFenceRE   = regexp.MustCompile("^\\s*(`{3,}|~{3,})")
	mdFootDefRE = regexp.MustCompile(`^\[\^([^\]\s]+)\]:`)
	mdFootRefRE = regexp.MustCompile(`\[\^([^\]\s]+)\]`)
	mdLinkDefRE = regexp.MustCompile(`^ {0,3}\[([^\]^][^\]]*)\]:\s*\S`)
	mdRefLinkRE = regexp.MustCompile(`\]\[([^\]]*)\]`)
	mdLinkRE    = regexp.MustCompile(`(!?)\[[^\]]*\]\(\s*<?([^)\s>]*)>?(?:\s+"[^"]*")?\s*\)`)
	htmlIDRE    = regexp.MustCompile(`<[a-zA-Z][^>]*\sid="([^"]+)"`)
	mdIncludeRE = regexp.MustCompile(`<!--\s*include:\s*(\S+)`)
	mdSvgRE     = regexp.MustCompile(`<!--\s*svg:\s*(\S+)`)
	mdInlineRE  = regexp.MustCompile("[*_`~]|\\[([^\\]]*)\\]\\([^)]*\\)")
)

func scanMarkdown(rel, text string) File {
	s := &scanner{rel: rel, dir: filepath.Dir(rel)}
	fence := ""
	lines := strings.Split(text, "\n")
	front := len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"
	inComment := false
	for i, t := range lines {
		s.line, s.text = i+1, strings.TrimRight(t, "\r")
		t = s.text
		if front { // front matter: no ids
			if i > 0 && (strings.TrimSpace(t) == "---" || strings.TrimSpace(t) == "...") {
				front = false
			}
			continue
		}
		if fence != "" {
			if strings.HasPrefix(strings.TrimSpace(t), fence) {
				fence = ""
			}
			continue
		}
		if m := mdFenceRE.FindStringSubmatch(t); m != nil {
			fence = m[1]
			continue
		}
		for _, m := range mdIncludeRE.FindAllStringSubmatchIndex(t, -1) {
			s.ref(KindInclude, "", s.target(t[m[2]:m[3]]), s.at(m[2], m[3]))
		}
		for _, m := range mdSvgRE.FindAllStringSubmatchIndex(t, -1) {
			s.ref(KindImage, "", s.target(t[m[2]:m[3]]), s.at(m[2], m[3]))
		}
		if inComment || strings.HasPrefix(strings.TrimSpace(t), "<!--") {
			inComment = !strings.Contains(t, "-->")
			continue
		}
		if m := mdHeadRE.FindStringSubmatchIndex(t); m != nil {
			title := t[m[4]:m[5]]
			if im := mdHeadIDRE().FindStringSubmatchIndex(t); im != nil && im[0] >= m[4] {
				s.def(KindHeading, t[im[2]:im[3]], strings.TrimSpace(t[m[4]:im[0]]), false, s.at(im[2], im[3]))
			} else {
				s.def(KindHeading, mdSlug(title), plainTitle(title), true, s.at(m[4], m[5]))
			}
		}
		t = maskCode(t) // what an inline code span shows is text, not a link, a footnote or an id (issue #88)
		if m := mdFootDefRE.FindStringSubmatchIndex(t); m != nil {
			s.def(KindFootnote, t[m[2]:m[3]], "", false, s.at(m[2], m[3]))
		} else if m := mdLinkDefRE.FindStringSubmatchIndex(t); m != nil {
			s.def(KindLinkRef, strings.ToLower(t[m[2]:m[3]]), "", false, s.at(m[2], m[3]))
		}
		for _, m := range mdFootRefRE.FindAllStringSubmatchIndex(t, -1) {
			if m[0] == 0 && strings.HasPrefix(t[m[1]:], ":") {
				continue // the definition itself
			}
			s.ref(KindFootnote, t[m[2]:m[3]], "", s.at(m[2], m[3]))
		}
		for _, m := range mdRefLinkRE.FindAllStringSubmatchIndex(t, -1) {
			if m[3] > m[2] {
				s.ref(KindLinkRef, strings.ToLower(t[m[2]:m[3]]), "", s.at(m[2], m[3]))
			}
		}
		for _, m := range mdLinkRE.FindAllStringSubmatchIndex(t, -1) {
			u := t[m[4]:m[5]]
			if m[3] > m[2] { // an image
				s.ref(KindImage, "", s.target(u), s.at(m[4], m[5]))
				continue
			}
			if h := strings.IndexByte(u, '#'); h >= 0 && !strings.Contains(u, "://") {
				tg := ""
				if h > 0 {
					tg = s.target(u[:h])
				}
				s.ref(KindXref, u[h+1:], tg, s.at(m[4]+h+1, m[5]))
			}
		}
		for _, m := range htmlIDRE.FindAllStringSubmatchIndex(t, -1) {
			s.def(KindAnchor, t[m[2]:m[3]], "", false, s.at(m[2], m[3]))
		}
	}
	return s.out
}

// maskCode blanks the inline code spans of a Markdown line (a run of
// backticks to the next run of the same length), byte for byte, so offsets
// stay. ponytail: spans on one line only; a span that wraps lines is rare and
// its second line is read as text.
func maskCode(t string) string {
	if !strings.Contains(t, "`") {
		return t
	}
	b := []byte(t)
	for i := 0; i < len(b); {
		if b[i] == '\\' && i+1 < len(b) && b[i+1] == '`' { // an escaped backtick opens nothing
			i += 2
			continue
		}
		if b[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(b) && b[i+n] == '`' {
			n++
		}
		end := -1
		for j := i + n; j < len(b); {
			if b[j] != '`' {
				j++
				continue
			}
			m := 0
			for j+m < len(b) && b[j+m] == '`' {
				m++
			}
			if m == n {
				end = j
				break
			}
			j += m
		}
		if end < 0 {
			i += n
			continue
		}
		for k := i; k < end+n; k++ {
			b[k] = ' '
		}
		i = end + n
	}
	return string(b)
}

// mdSlug is si's heading id (render's slugger, without the repeat numbers).
func mdSlug(title string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(plainTitle(title)) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ':
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "section"
	}
	return b.String()
}

// plainTitle drops inline marks from a title (link text kept).
func plainTitle(t string) string {
	return strings.TrimSpace(mdInlineRE.ReplaceAllStringFunc(t, func(m string) string {
		if strings.HasPrefix(m, "[") {
			return m[1:strings.IndexByte(m, ']')]
		}
		return ""
	}))
}

var (
	adHeadRE     = regexp.MustCompile(`^(={1,6}|#{1,6})[ \t]+(\S.*?)[ \t]*$`)
	adAttrDefRE  = regexp.MustCompile(`^:!?([A-Za-z0-9_][A-Za-z0-9_-]*)!?:`)
	adAttrRefRE  = regexp.MustCompile(`\\?\{([A-Za-z0-9_][A-Za-z0-9_-]*)\}`)
	adIfdefRE    = regexp.MustCompile(`^(?:ifdef|ifndef)::([^\[]+)\[`)
	adAnchorRE   = lazyRE(`\[\[([\p{L}_:][\p{L}\p{M}\p{N}_:.-]*)(?:,[^\]]*)?\]\]`)
	adBlockIDRE  = lazyRE(`^\[(?:[\w-]*)#([\p{L}_:][\p{L}\p{M}\p{N}_:-]*)`)
	adIDAttrRE   = lazyRE(`^\[[^\]]*\bid=["']?([\p{L}_:][\p{L}\p{M}\p{N}_:.-]*)`)
	adAnchorMRE  = lazyRE(`\banchor:([\p{L}_:][\p{L}\p{M}\p{N}_:.-]*)\[`)
	adXrefRE     = regexp.MustCompile(`<<([^,>\s]+)(?:,[^>]*)?>>`)
	adXrefMRE    = regexp.MustCompile(`\bxref:([^\[\s]+)\[`)
	adFootRE     = regexp.MustCompile(`\bfootnote:([A-Za-z_][\w-]*)\[([^\]]*)\]`)
	adIncludeRE  = regexp.MustCompile(`^include::([^\[]+)\[`)
	adImageRE    = regexp.MustCompile(`\bimage::?([^\[\s]+)\[`)
	adDelimRE    = regexp.MustCompile(`^(-{4,}|\.{4,}|\+{4,}|/{4,}|` + "`{3,}" + `)\s*$`)
	adInlineMark = regexp.MustCompile("[*_`#]")
)

func scanAdoc(rel, text string) File {
	s := &scanner{rel: rel, dir: filepath.Dir(rel)}
	prefix, sep := "_", "_" // ponytail: this file's own :idprefix:/:idseparator: only; carry an including file's attributes if a book needs it
	verbatim := ""
	seenIDs := map[string]bool{}
	pendingID := false // a [[id]] or [#id] line names the next title
	var pending Def    // that id's definition
	for i, t := range strings.Split(text, "\n") {
		s.line, s.text = i+1, strings.TrimRight(t, "\r")
		t = s.text
		if m := adIncludeRE.FindStringSubmatchIndex(t); m != nil { // in a listing too: Asciidoctor expands it there
			s.ref(KindInclude, "", s.target(t[m[2]:m[3]]), s.at(m[2], m[3]))
			continue
		}
		if verbatim != "" {
			if strings.TrimSpace(t) == verbatim {
				verbatim = ""
			}
			if verbatim != "" && !strings.HasPrefix(verbatim, "/") && strings.Contains(t, "{") {
				s.attrRefs(t) // [subs=attributes+] listings use them; harmless otherwise
			}
			continue
		}
		if m := adDelimRE.FindStringSubmatch(t); m != nil {
			verbatim = m[1]
			continue
		}
		if strings.HasPrefix(t, "//") {
			continue
		}
		if m := adAttrDefRE.FindStringSubmatchIndex(t); m != nil {
			name := t[m[2]:m[3]]
			s.def(KindAttribute, name, "", false, s.at(m[2], m[3]))
			v := strings.TrimSpace(t[m[1]:])
			switch name {
			case "idprefix":
				prefix = v
			case "idseparator":
				sep = v
			}
			s.attrRefs(t[m[1]:], m[1])
			continue
		}
		if m := adIfdefRE.FindStringSubmatchIndex(t); m != nil {
			off := m[2]
			for _, n := range strings.FieldsFunc(t[m[2]:m[3]], func(r rune) bool { return r == ',' || r == '+' }) {
				j := strings.Index(t[off:], n) + off
				s.ref(KindAttribute, n, "", s.at(j, j+len(n)))
				off = j + len(n)
			}
			continue
		}
		explicit := false
		if m := adBlockIDRE().FindStringSubmatchIndex(t); m != nil && strings.HasSuffix(t, "]") {
			s.def(KindAnchor, t[m[2]:m[3]], "", false, s.at(m[2], m[3]))
			explicit = true
		} else if m := adIDAttrRE().FindStringSubmatchIndex(t); m != nil && strings.HasSuffix(t, "]") {
			s.def(KindAnchor, t[m[2]:m[3]], "", false, s.at(m[2], m[3]))
			explicit = true
		}
		anchors := adAnchorRE().FindAllStringSubmatchIndex(t, -1)
		for _, m := range anchors {
			s.def(KindAnchor, t[m[2]:m[3]], "", false, s.at(m[2], m[3]))
		}
		if len(anchors) == 1 && anchors[0][0] == 0 && anchors[0][1] == len(strings.TrimSpace(t)) {
			explicit = true
		}
		if explicit {
			pendingID, pending = true, s.out.Defs[len(s.out.Defs)-1]
			continue
		}
		if m := adHeadRE.FindStringSubmatchIndex(t); m != nil && m[3]-m[2] > 1 { // the document title (=) gets no id
			title := t[m[4]:m[5]]
			if pendingID { // the anchor above names it: the heading is a definition of that id too
				r := pending.Range
				s.def(KindHeading, pending.Name, adInlineMark.ReplaceAllString(title, ""), false, s.at(m[4], m[5]))
				s.out.Defs[len(s.out.Defs)-1].IDRange = &r
			} else {
				s.def(KindHeading, adocID(title, prefix, sep, seenIDs), adInlineMark.ReplaceAllString(title, ""), true, s.at(m[4], m[5]))
			}
		}
		pendingID = false
		for _, m := range adAnchorMRE().FindAllStringSubmatchIndex(t, -1) {
			s.def(KindAnchor, t[m[2]:m[3]], "", false, s.at(m[2], m[3]))
		}
		for _, m := range adXrefRE.FindAllStringSubmatchIndex(t, -1) {
			s.xref(t, m[2], m[3])
		}
		for _, m := range adXrefMRE.FindAllStringSubmatchIndex(t, -1) {
			s.xref(t, m[2], m[3])
		}
		for _, m := range adFootRE.FindAllStringSubmatchIndex(t, -1) {
			if m[5] > m[4] { // with text: the definition
				s.def(KindFootnote, t[m[2]:m[3]], "", false, s.at(m[2], m[3]))
			} else {
				s.ref(KindFootnote, t[m[2]:m[3]], "", s.at(m[2], m[3]))
			}
		}
		for _, m := range adImageRE.FindAllStringSubmatchIndex(t, -1) {
			s.ref(KindImage, "", s.target(t[m[2]:m[3]]), s.at(m[2], m[3]))
		}
		s.attrRefs(t)
	}
	return s.out
}

// xref records <<id>>, <<file.adoc#id>>, xref:id[] or xref:file#id[] whose
// target is text[b:e].
func (s *scanner) xref(text string, b, e int) {
	t := text[b:e]
	if h := strings.IndexByte(t, '#'); h >= 0 {
		tg := ""
		if h > 0 {
			tg = s.target(t[:h])
		}
		s.ref(KindXref, t[h+1:], tg, s.at(b+h+1, e))
		return
	}
	if IsSource(t) { // a whole file
		s.ref(KindXref, "", s.target(t), s.at(b, e))
		return
	}
	s.ref(KindXref, t, "", s.at(b, e))
}

// attrRefs records {name} uses in t (offset: where t starts in the line).
func (s *scanner) attrRefs(t string, offset ...int) {
	off := 0
	if len(offset) > 0 {
		off = offset[0]
	}
	for _, m := range adAttrRefRE.FindAllStringSubmatchIndex(t, -1) {
		if t[m[0]] == '\\' {
			continue
		}
		s.ref(KindAttribute, t[m[2]:m[3]], "", s.at(off+m[2], off+m[3]))
	}
}

// adocID is Asciidoctor's section id (the converter's rule, deck.adocSectionID).
func adocID(title, prefix, sep string, seen map[string]bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(adInlineMark.ReplaceAllString(title, "")) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
			b.WriteRune(r)
		case r == ' ' || r == '.' || r == '-' || r == '\t':
			b.WriteRune(' ')
		}
	}
	id := strings.Join(strings.Fields(b.String()), sep)
	if sep == "" {
		id = strings.ReplaceAll(b.String(), " ", "")
	}
	id = prefix + id
	base := id
	for n := 2; seen[id]; n++ {
		s := sep
		if s == "" {
			s = "_"
		}
		id = base + s + itoa(n)
	}
	seen[id] = true
	return id
}

func itoa(n int) string { return strconv.Itoa(n) }

// ---------- the project index ----------

// Index is a project's index, kept between calls: a file is read again only
// when its size or time changed (a buffer: its text).
type Index struct {
	mu    sync.Mutex
	files map[string]*entry
}

type entry struct {
	key string
	f   File
}

// New makes an empty index.
func New() *Index { return &Index{files: map[string]*entry{}} }

// Result is the whole project's definitions and references, in file order.
type Result struct {
	Defs  []Def
	Refs  []Ref
	Files []string
	Read  int // files read (again) by this call
}

// Update brings the index to root's files, buffers (project-relative path to
// unsaved text) in their place. only, when not empty, re-reads just those
// paths and trusts the rest (an editor's one changed buffer).
func (ix *Index) Update(root string, buffers map[string]string, only []string) (Result, error) {
	ix.mu.Lock()
	defer ix.mu.Unlock()
	var res Result
	read := func(rel, key string, text func() (string, error)) error {
		if e := ix.files[rel]; e != nil && e.key == key {
			return nil
		}
		t, err := text()
		if err != nil {
			return err
		}
		ix.files[rel] = &entry{key: key, f: Scan(rel, t)}
		res.Read++
		return nil
	}
	bufKey := func(t string) string { h := sha256.Sum256([]byte(t)); return "b" + string(h[:]) }
	if len(only) > 0 && len(ix.files) > 0 {
		for _, rel := range only {
			rel = filepath.ToSlash(rel)
			if t, ok := buffers[rel]; ok {
				read(rel, bufKey(t), func() (string, error) { return t, nil })
				continue
			}
			st, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				delete(ix.files, rel)
				continue
			}
			key := statKey(st)
			if err := read(rel, key, func() (string, error) {
				b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
				return string(b), err
			}); err != nil {
				return res, err
			}
		}
	} else {
		seen := map[string]bool{}
		err := filepath.WalkDir(root, func(p string, de os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			name := de.Name()
			if de.IsDir() {
				if p != root && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "dist" || name == "_site") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasPrefix(name, ".") || !IsSource(name) {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			seen[rel] = true
			if _, ok := buffers[rel]; ok {
				return nil
			}
			info, err := de.Info()
			if err != nil {
				return nil
			}
			return read(rel, statKey(info), func() (string, error) { b, err := os.ReadFile(p); return string(b), err })
		})
		if err != nil {
			return res, err
		}
		for rel, t := range buffers {
			if IsSource(rel) {
				seen[rel] = true
				read(rel, bufKey(t), func() (string, error) { return t, nil })
			}
		}
		for rel := range ix.files {
			if !seen[rel] {
				delete(ix.files, rel)
			}
		}
	}
	for rel := range ix.files {
		res.Files = append(res.Files, rel)
	}
	sort.Strings(res.Files)
	for _, rel := range res.Files {
		f := ix.files[rel].f
		res.Defs = append(res.Defs, f.Defs...)
		res.Refs = append(res.Refs, f.Refs...)
	}
	return res, nil
}

func statKey(st os.FileInfo) string {
	return "s" + strconv.FormatInt(st.Size(), 10) + "." + strconv.FormatInt(st.ModTime().UnixNano(), 10)
}

// idKinds are the definitions an xref can name.
func idKind(k string) bool { return k == KindHeading || k == KindAnchor }

// Resolve finds the definition r names (nil when none).
func (res Result) Resolve(r Ref) *Def {
	var kinds func(string) bool
	switch r.Kind {
	case KindXref:
		kinds = idKind
	case KindAttribute, KindFootnote, KindLinkRef:
		kinds = func(k string) bool { return k == r.Kind }
	default:
		return nil
	}
	if r.Name == "" {
		return nil
	}
	var others []*Def
	for i := range res.Defs {
		d := &res.Defs[i]
		if d.Name != r.Name || !kinds(d.Kind) {
			continue
		}
		if r.Target != "" {
			if d.File == r.Target {
				return d
			}
			continue
		}
		if d.File == r.File {
			return d
		}
		if r.Kind != KindFootnote && r.Kind != KindLinkRef { // ids and attributes reach across included files
			others = append(others, d)
		}
	}
	if len(others) == 0 {
		return nil
	}
	if len(others) == 1 {
		return others[0]
	}
	// several documents define the name: the one that includes r's file
	// (or a file that one includes, as a shared attributes file) comes before
	// an unrelated document elsewhere in the workspace (issue #88)
	near := res.near(r.File)
	best := others[0]
	for _, d := range others[1:] {
		if a, b := near[d.File], near[best.File]; a != 0 && (b == 0 || a < b) {
			best = d
		}
	}
	return best
}

// near ranks the files around file by its includes: 1 for a document that
// includes it (directly or through others), 2 for a file such a document
// includes. Other files have no rank.
func (res Result) near(file string) map[string]int {
	up, down := map[string][]string{}, map[string][]string{}
	for _, r := range res.Refs {
		if r.Kind == KindInclude && r.Target != "" {
			up[r.Target] = append(up[r.Target], r.File)
			down[r.File] = append(down[r.File], r.Target)
		}
	}
	rank := map[string]int{}
	for queue := []string{file}; len(queue) > 0; queue = queue[1:] {
		for _, f := range up[queue[0]] {
			if rank[f] == 0 && f != file {
				rank[f] = 1
				queue = append(queue, f)
			}
		}
	}
	for f, n := range rank {
		if n != 1 {
			continue
		}
		for _, t := range down[f] {
			if rank[t] == 0 && t != file {
				rank[t] = 2
			}
		}
	}
	return rank
}

// Canonical is the definition that holds d's written id: the anchor above a
// heading that takes its id from it (IDRange), else d itself. Renames and
// references go through it.
func (res Result) Canonical(d *Def) *Def {
	if d == nil || d.IDRange == nil {
		return d
	}
	for i := range res.Defs {
		if o := &res.Defs[i]; o.Kind == KindAnchor && o.File == d.File && o.Range == *d.IDRange {
			return o
		}
	}
	return d
}

// At finds the definition or reference at file, line, col (nil, nil when none).
func (res Result) At(file string, line, col int) (*Def, *Ref) {
	in := func(r Range) bool { return r.Line == line && col >= r.Col && col <= r.EndCol }
	for i := range res.Defs {
		if res.Defs[i].File == file && in(res.Defs[i].Range) {
			return &res.Defs[i], nil
		}
	}
	for i := range res.Refs {
		if res.Refs[i].File == file && in(res.Refs[i].Range) {
			return nil, &res.Refs[i]
		}
	}
	return nil, nil
}

// Edit is one text edit: Range in File becomes NewText.
type Edit struct {
	File    string `json:"file"`
	NewText string `json:"new_text"`
	Range
}

var (
	idNameRE   = lazyRE(`^[\p{L}_:][\p{L}\p{M}\p{N}_:.-]*$`) // Asciidoctors ids: Unicode letters too
	attrNameRE = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_-]*$`)
	noteNameRE = regexp.MustCompile(`^[^\]\s\[]+$`)
)

// RenameError says why a rename cannot be made.
type RenameError struct{ Code, Message string }

func (e *RenameError) Error() string { return e.Message }

// Rename gives the edits that rename d to name in every file: d itself and
// every reference that resolves to it. Nothing is written.
func (res Result) Rename(d *Def, name string) ([]Edit, error) {
	d = res.Canonical(d)
	if d.Auto {
		return nil, &RenameError{"not_renamable", "this heading's id comes from its title: give it an explicit id first ({#id} in Markdown, [[id]] or [#id] in AsciiDoc)"}
	}
	ok := idNameRE()
	switch d.Kind {
	case KindAttribute:
		ok = attrNameRE
	case KindFootnote, KindLinkRef:
		ok = noteNameRE
	}
	if !ok.MatchString(name) {
		return nil, &RenameError{"invalid_name", "not a valid " + d.Kind + " name: " + name}
	}
	if d.Kind == KindLinkRef {
		name = strings.ToLower(name)
	}
	for _, o := range res.Defs {
		if o.Name == name && (o.Kind == d.Kind || idKind(o.Kind) && idKind(d.Kind)) && (o.File == d.File || d.Kind == KindAttribute || idKind(d.Kind)) {
			return nil, &RenameError{"name_taken", "the name " + name + " is already defined in " + o.File + ":" + itoa(o.Line)}
		}
	}
	edits := []Edit{}
	for _, o := range res.Defs { // an attribute set in several files is one attribute
		if o.Name == d.Name && o.Kind == d.Kind && (o.File == d.File && o.Line == d.Line && o.Col == d.Col || d.Kind == KindAttribute) {
			edits = append(edits, Edit{File: o.File, NewText: name, Range: o.Range})
		}
	}
	for _, r := range res.Refs {
		t := res.Resolve(r)
		if t == nil || t.Name != d.Name || t.Kind != d.Kind {
			continue
		}
		if d.Kind != KindAttribute && (t.File != d.File || t.Line != d.Line || t.Col != d.Col) {
			continue
		}
		edits = append(edits, Edit{File: r.File, NewText: name, Range: r.Range})
	}
	sort.Slice(edits, func(i, j int) bool {
		a, b := edits[i], edits[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})
	return edits, nil
}

// Apply applies edits to one file's text (an editor or a test; ranges on one
// line each, as Rename makes them).
func Apply(text string, edits []Edit) string {
	lines := strings.Split(text, "\n")
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].Line != edits[j].Line {
			return edits[i].Line > edits[j].Line
		}
		return edits[i].Col > edits[j].Col
	})
	for _, e := range edits {
		l := []rune(lines[e.Line-1])
		lines[e.Line-1] = string(l[:e.Col-1]) + e.NewText + string(l[e.EndCol-1:])
	}
	return strings.Join(lines, "\n")
}

// ---------- columns in UTF-16 (issue #83) ----------

// UTF16Col is the 1-based UTF-16 column of the 1-based rune column col in
// line: a character outside the Basic Multilingual Plane (most emoji) counts
// two. A column past the line's end stays one per character past it.
func UTF16Col(line string, col int) int {
	n, i := 1, 1
	for _, r := range line {
		if i >= col {
			return n
		}
		n += utf16Len(r)
		i++
	}
	return n + max(0, col-i)
}

// RuneCol is UTF16Col's inverse: the rune column of the UTF-16 column col (a
// column inside a surrogate pair is its character's).
func RuneCol(line string, col int) int {
	n, i := 1, 1
	for _, r := range line {
		if n+utf16Len(r) > col {
			return i
		}
		n += utf16Len(r)
		i++
	}
	return i + max(0, col-n)
}

func utf16Len(r rune) int {
	if r >= 0x10000 {
		return 2
	}
	return 1
}
