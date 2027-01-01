// Package lint checks a page's own text against a project's house style: the
// lint.* lines of si.conf (heading depth, banned and preferred words,
// required front matter, link style, sentence length) and, with lint.vale:
// on, the existence and substitution rules of a Vale style. Stdlib only; it
// reads Markdown and AsciiDoc source line by line and reports each finding
// with its line and columns, so an editor can underline it.
package lint

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kinds are the rules si.conf can set (lint.<kind>), in the order si
// documents them.
var Kinds = []string{"heading-depth", "banned", "prefer", "require", "link-style", "sentence-length", "vale"}

// LinkStyles are the values of lint.link-style.
var LinkStyles = []string{"inline", "reference", "labelled"}

// Rule is one house-style rule.
type Rule struct {
	Kind     string // a Kind, or "vale:<Style.Rule>"
	Severity string // error or warn
	Value    string // as written in si.conf, for the catalog
	N        int    // heading-depth, sentence-length
	Keys     []string
	Style    string
	pats     []pattern
}

type pattern struct {
	re  *regexp.Regexp
	msg func(match string) string
}

// Finding is one place the text breaks a rule (1-based line, 1-based
// columns in characters, EndCol exclusive).
type Finding struct {
	Line, Col, EndCol int
	Rule, Severity    string
	Msg               string
}

// ParseRule reads the value of lint.<kind>: "VALUE · SEVERITY" (severity
// error, warn or off; warn when left out). Off returns ok false and no error.
func ParseRule(kind, value string) (r Rule, ok bool, err error) {
	r = Rule{Kind: kind, Severity: "warn", Value: value}
	v := value
	if i := strings.LastIndex(v, "·"); i >= 0 {
		sev := strings.ToLower(strings.TrimSpace(v[i+len("·"):]))
		v = strings.TrimSpace(v[:i])
		switch sev {
		case "error", "warn", "warning":
			r.Severity = strings.TrimSuffix(sev, "ing")
		case "off":
			return r, false, nil
		default:
			return r, false, fmt.Errorf("lint.%s: severity %q is not error, warn or off", kind, sev)
		}
	}
	v = strings.TrimSpace(v)
	if v == "off" {
		return r, false, nil
	}
	if v == "" {
		return r, false, fmt.Errorf("lint.%s needs a value (or off)", kind)
	}
	switch kind {
	case "heading-depth", "sentence-length":
		n, e := strconv.Atoi(v)
		if e != nil || n < 1 {
			return r, false, fmt.Errorf("lint.%s wants a whole number above 0, got %q", kind, v)
		}
		r.N = n
	case "banned":
		for _, w := range list(v) {
			w := w
			r.pats = append(r.pats, pattern{wordRE(w), func(m string) string { return fmt.Sprintf("%q is a banned word", m) }})
		}
	case "prefer":
		for _, pair := range list(v) {
			from, to, ok := strings.Cut(pair, "=>")
			if !ok {
				from, to, ok = strings.Cut(pair, "→")
			}
			from, to = strings.TrimSpace(from), strings.TrimSpace(to)
			if !ok || from == "" || to == "" {
				return r, false, fmt.Errorf("lint.prefer wants word => better word pairs, got %q", pair)
			}
			r.pats = append(r.pats, pattern{wordRE(from), func(m string) string { return fmt.Sprintf("use %q, not %q", to, m) }})
		}
	case "require":
		r.Keys = list(v)
	case "link-style":
		if !contains(LinkStyles, v) {
			return r, false, fmt.Errorf("lint.link-style wants %s, got %q", strings.Join(LinkStyles, ", "), v)
		}
		r.Style = v
	default:
		return r, false, fmt.Errorf("unknown lint rule lint.%s (%s)", kind, strings.Join(Kinds, ", "))
	}
	return r, true, nil
}

func list(v string) []string {
	var out []string
	for _, w := range strings.Split(v, ",") {
		if w = strings.TrimSpace(w); w != "" {
			out = append(out, w)
		}
	}
	return out
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// wordRE matches w as a whole word (or phrase), case ignored.
func wordRE(w string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)(?:^|\b)` + regexp.QuoteMeta(w) + `(?:\b|$)`)
}

// Note is a problem with a rule itself: a si.conf line or a Vale rule
// file that si cannot use. File is absolute ("" for the si.conf), Line
// 1-based (0: the whole file).
type Note struct {
	File string
	Line int
	Msg  string
}

// prose is a line of the page that holds text: code, front matter,
// comments and verbatim blocks left out. masked keeps its columns with
// code spans, URLs, tags and attribute references blanked; links keeps
// URLs (for link-style) with only code blanked.
type prose struct {
	n             int
	raw, links    string
	masked        string
	heading, list bool
	row           bool // a table row: its own paragraph
	depth         int
}

var (
	mdHeadRE    = regexp.MustCompile(`^(#{1,6})[ \t]+\S`)
	adocHeadRE  = regexp.MustCompile(`^(={1,6})[ \t]+\S`)
	listRE      = regexp.MustCompile(`^[ \t]*(?:[-*+]|\*{1,5}|\.{1,5}|\d+[.)])[ \t]+`)
	codeSpanRE  = regexp.MustCompile("`+[^`]*`+")
	urlRE       = regexp.MustCompile(`(?:https?|ftp|mailto):[^\s\[\]()<>"]+`)
	tagRE       = regexp.MustCompile(`<[^>]*>`)
	attrRefRE   = regexp.MustCompile(`\{[\w-]+(?::[^}]*)?\}`)
	mdTargetRE  = regexp.MustCompile(`\]\(\s*(?:<[^>]*>|[^)\s]*)`) // a link's or image's target; its "title" is text
	adocMacroRE = regexp.MustCompile(`\b[a-z]+:{1,2}[^\s\[]*\[`)
	adocAttrRE  = regexp.MustCompile(`^:!?[\w-]+!?:`)
	// math ($x$, $$x$$: pandoc's rule, a dollar opens before a non-space and
	// closes after one) and footnote labels ([^1]) in Markdown
	mdMathRE = regexp.MustCompile(`\$\$.+?\$\$|\$[^\s$](?:[^$]*[^\s$\\])?\$`)
	mdNoteRE = regexp.MustCompile(`\[\^[^\]]*\]:?`)
	// math and passthroughs in AsciiDoc: stem:[…], pass:[…], +++…+++, +…+
	adocPassRE = regexp.MustCompile(`\b(?:stem|latexmath|asciimath|pass):[a-z,]*\[(?:\\\]|[^\]])*\]|\+\+\+.*?\+\+\+|\+[^\s+](?:[^+]*[^\s+])?\+`)
	// a cell's specifier in an AsciiDoc table: 2+| .3+^| a| h|
	adocCellRE = regexp.MustCompile(`(?:^|\s)(?:\d*\*|\d*(?:\.\d+)?\+)?[<^>]?(?:\.[<^>])?[adehlmsv]?\|`)
)

func blank(s string, re *regexp.Regexp) string {
	return re.ReplaceAllStringFunc(s, func(m string) string { return strings.Repeat(" ", len(m)) })
}

// lines splits src into its prose lines.
func lines(src string, adoc bool) []prose {
	var out []prose
	ls := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	fence, inFront, comment, table := "", false, false, false
	start := 0
	if len(ls) > 0 && strings.TrimSpace(strings.TrimPrefix(ls[0], "\uFEFF")) == "---" {
		inFront = true
		start = 1
	}
	header, seen := adoc, false // an AsciiDoc header (= Title first) runs to the first blank line
	for i := start; i < len(ls); i++ {
		t := strings.TrimRight(ls[i], " \t")
		trim := strings.TrimSpace(t)
		if !seen && trim != "" {
			seen = true
			header = header && strings.HasPrefix(trim, "= ")
		}
		if inFront {
			if trim == "---" {
				inFront = false
			}
			continue
		}
		if fence != "" {
			if trim == fence || fence == "$$" && strings.HasSuffix(trim, "$$") || !adoc && len(fence) == 3 && strings.HasPrefix(trim, fence[:3]) && strings.Trim(trim, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if comment {
			if strings.Contains(t, "-->") {
				comment = false
			}
			continue
		}
		if trim == "" {
			header = false
			continue
		}
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			fence = trim[:3]
			continue
		}
		if !adoc && strings.HasPrefix(trim, "$$") && (trim == "$$" || !strings.HasSuffix(trim[2:], "$$")) { // display math
			fence = "$$"
			continue
		}
		if adoc {
			switch trim {
			case "----", "....", "++++", "////":
				fence = trim
				continue
			case "|===", ",===", ":===", "!===": // a table: its cells are text
				table = !table
				continue
			}
			if strings.HasPrefix(trim, "//") || adocAttrRE.MatchString(trim) || header && !adocHeadRE.MatchString(trim) ||
				strings.HasPrefix(trim, "[") && strings.HasSuffix(trim, "]") || strings.HasSuffix(trim, "[]") && strings.Contains(trim, "::") {
				continue
			}
		}
		if strings.HasPrefix(trim, "<!--") {
			if !strings.Contains(trim, "-->") {
				comment = true
			}
			continue
		}
		if strings.HasPrefix(trim, "<") {
			continue
		}
		p := prose{n: i + 1, raw: t, row: table || !adoc && strings.HasPrefix(trim, "|")}
		p.links = blank(t, codeSpanRE)
		m := p.links
		if adoc {
			m = blank(m, adocPassRE)
		} else {
			m = blank(blank(m, mdMathRE), mdNoteRE)
		}
		m = blank(m, mdTargetRE)
		m = blank(m, urlRE)
		m = blank(m, tagRE)
		if adoc {
			m = blank(m, attrRefRE)
			m = blank(m, adocMacroRE)
			if table {
				m = blank(m, adocCellRE)
			}
		}
		p.masked = m
		re := mdHeadRE
		if adoc {
			re = adocHeadRE
		}
		if h := re.FindStringSubmatch(t); h != nil {
			p.heading, p.depth = true, len(h[1])
		}
		p.list = listRE.MatchString(t)
		out = append(out, p)
	}
	return out
}

// Check reports where src breaks rules. keys: the page's front matter keys
// (for require); adoc: src is AsciiDoc.
func Check(src string, adoc bool, keys []string, rules []Rule) []Finding {
	if len(rules) == 0 {
		return nil
	}
	ps := lines(src, adoc)
	var out []Finding
	add := func(r Rule, line int, s string, from, to int, msg string) {
		out = append(out, Finding{Line: line, Col: col(s, from), EndCol: col(s, to), Rule: r.Kind, Severity: r.Severity, Msg: msg + source(r.Kind)})
	}
	for _, r := range rules {
		switch {
		case r.Kind == "heading-depth":
			for _, p := range ps {
				if p.heading && p.depth > r.N {
					add(r, p.n, p.raw, 0, len(p.raw), fmt.Sprintf("heading level %d is deeper than %d", p.depth, r.N))
				}
			}
		case r.Kind == "require":
			have := map[string]bool{}
			for _, k := range keys {
				have[strings.ToLower(k)] = true
			}
			for _, k := range r.Keys {
				if !have[strings.ToLower(k)] {
					where := "front matter has no " + k + ":"
					if adoc {
						where = "the header has no :" + k + ": attribute"
					}
					out = append(out, Finding{Line: 1, Rule: r.Kind, Severity: r.Severity, Msg: where + " (lint.require)"})
				}
			}
		case r.Kind == "link-style":
			for _, p := range ps {
				for _, f := range linkFindings(p.links, adoc, r.Style) {
					add(r, p.n, p.raw, f[0], f[1], linkMsg[r.Style])
				}
			}
		case r.Kind == "sentence-length":
			out = append(out, sentences(ps, r)...)
		default:
			for _, p := range ps {
				for _, pt := range r.pats {
					for _, loc := range pt.re.FindAllStringIndex(p.masked, -1) {
						m := strings.TrimSpace(p.masked[loc[0]:loc[1]])
						add(r, p.n, p.raw, loc[0], loc[1], pt.msg(m))
					}
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		return out[i].Col < out[j].Col
	})
	return out
}

// source names the rule behind a finding: (lint.banned), (Vale Acme.Words).
func source(kind string) string {
	if name, ok := strings.CutPrefix(kind, "vale:"); ok {
		return " (Vale " + name + ")"
	}
	return " (lint." + kind + ")"
}

// col is the 1-based character column of byte offset b in s.
func col(s string, b int) int {
	if b > len(s) {
		b = len(s)
	}
	return utf8.RuneCountInString(s[:b]) + 1
}

var linkMsg = map[string]string{
	"inline":    "a reference link: write the link inline, [text](url)",
	"reference": "an inline URL: use a reference link (Markdown [text][ref], AsciiDoc {url-name}[text])",
	"labelled":  "a bare URL: give the link a label",
}

var (
	mdRefLinkRE    = regexp.MustCompile(`\[[^\]]+\]\[[^\]]*\]`)
	mdInlineLinkRE = regexp.MustCompile(`\]\((?:https?|ftp|mailto):[^)]*\)`)
	mdAutoRE       = regexp.MustCompile(`<(?:https?|ftp):[^>]+>`)
)

// linkFindings are the byte ranges of links in s that break style.
func linkFindings(s string, adoc bool, style string) [][2]int {
	var out [][2]int
	addAll := func(locs [][]int) {
		for _, l := range locs {
			out = append(out, [2]int{l[0], l[1]})
		}
	}
	switch style {
	case "inline":
		if !adoc {
			addAll(mdRefLinkRE.FindAllStringIndex(s, -1))
		}
	case "reference":
		if adoc {
			for _, l := range urlRE.FindAllStringIndex(s, -1) {
				if l[1] < len(s) && s[l[1]] == '[' {
					out = append(out, [2]int{l[0], l[1]})
				}
			}
		} else {
			addAll(mdInlineLinkRE.FindAllStringIndex(s, -1))
		}
	case "labelled":
		addAll(mdAutoRE.FindAllStringIndex(s, -1))
		for _, l := range urlRE.FindAllStringIndex(s, -1) {
			before := byte(' ')
			if l[0] > 0 {
				before = s[l[0]-1]
			}
			after := byte(' ')
			if l[1] < len(s) {
				after = s[l[1]]
			}
			if before == '<' || before == '(' && l[0] > 1 && s[l[0]-2] == ']' || adoc && after == '[' {
				continue
			}
			if !adoc && strings.HasSuffix(strings.TrimSpace(s[:l[0]]), "]:") { // a reference definition
				continue
			}
			out = append(out, [2]int{l[0], l[1]})
		}
	}
	return out
}

// sentences finds sentences longer than r.N words, paragraph by paragraph
// (a heading, a list item or a blank line ends one).
func sentences(ps []prose, r Rule) []Finding {
	var out []Finding
	type pos struct{ line, at int } // a byte of the joined paragraph -> its line and byte
	var text []byte
	var where []pos
	var raws = map[int]string{}
	flush := func() {
		start, words, inWord := -1, 0, false
		for i := 0; i <= len(text); i++ {
			end := i == len(text)
			var ch byte = ' '
			if !end {
				ch = text[i]
			}
			if !end && !unicode.IsSpace(rune(ch)) && start < 0 {
				start = i
			}
			isWord := !end && ch != ' ' && ch != '\t'
			if isWord && !inWord {
				words++
			}
			inWord = isWord
			stop := end || (ch == '.' || ch == '!' || ch == '?') && (i+1 == len(text) || text[i+1] == ' ')
			if stop {
				if words > r.N && start >= 0 {
					s, e := where[start], where[min(i, len(where)-1)]
					to := len(raws[s.line])
					if e.line == s.line {
						to = e.at + 1
					}
					out = append(out, Finding{Line: s.line, Col: col(raws[s.line], s.at), EndCol: col(raws[s.line], to), Rule: r.Kind, Severity: r.Severity,
						Msg: fmt.Sprintf("a sentence of %d words (the most is %d) (lint.sentence-length)", words, r.N)})
				}
				start, words = -1, 0
			}
		}
		text, where = text[:0], where[:0]
	}
	last := -1
	for _, p := range ps {
		if p.heading || p.list || p.row || p.n != last+1 {
			flush()
		}
		last = p.n
		if p.heading {
			flush()
			continue
		}
		raws[p.n] = p.raw
		m := p.masked
		if p.list {
			if loc := listRE.FindStringIndex(m); loc != nil {
				m = strings.Repeat(" ", loc[1]) + m[loc[1]:]
			}
		}
		for i := 0; i < len(m); i++ {
			text = append(text, m[i])
			where = append(where, pos{p.n, i})
		}
		text = append(text, ' ')
		where = append(where, pos{p.n, len(m)})
	}
	flush()
	return out
}
