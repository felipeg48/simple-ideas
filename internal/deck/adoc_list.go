package deck

import (
	"fmt"
	"html"
	"strconv"
	"strings"
)

// AsciiDoc lists: unordered (* ** … and -), ordered (. .. … and 1.),
// description lists (:: ::: :::: ;;), callout lists (<1> <.>) and
// checklists ([x]); nesting by a different marker, + attaching the next
// block to the item, and the [loweralpha] … [upperroman], start=,
// %reversed, [horizontal] and [qanda] styles. A plain list is written as a
// Markdown list (si's build steps work on it); a styled one, a description
// list and their nested blocks as HTML with Markdown inside.

type alist struct {
	kind   string // ul, ol, dl, col
	marker string // the marker that makes an item of this list
	ba     battrs
	items  []*aitem
	line   int
}

type aitem struct {
	terms []aline // a description list's terms
	text  []aline // the item's own text
	check string  // a checklist item: " " or "x"
	num   int     // an ordered item's explicit number (1. 2. …), 0: none
	parts []apart // attached blocks and nested lists, in order
	line  int
}

type apart struct {
	lines []aline
	list  *alist
}

// itemMarker reads a list item line: its kind, marker and text.
func (c *adocConv) itemMarker(t string, inList bool) (kind, marker, text, term string, num int, ok bool) {
	trim := strings.TrimSpace(t)
	if m := adocCOLRE.FindStringSubmatch(trim); m != nil {
		return "col", "<>", m[2], "", 0, true
	}
	if m := adocULRE.FindStringSubmatch(t); m != nil && (m[2] != "" || m[1] != "-") {
		return "ul", m[1], m[2], "", 0, true
	}
	if m := adocOLRE.FindStringSubmatch(t); m != nil {
		mk := m[1]
		switch {
		case strings.HasPrefix(mk, "."):
			return "ol", mk, m[2], "", 0, true
		case mk[0] >= '0' && mk[0] <= '9':
			n, _ := strconv.Atoi(strings.TrimSuffix(mk, "."))
			return "ol", "1.", m[2], "", n, true
		case inList && len(mk) == 2 && mk[1] == '.':
			if mk[0] >= 'A' && mk[0] <= 'Z' {
				return "ol", "A.", m[2], "", 0, true
			}
			return "ol", "a.", m[2], "", 0, true
		case inList && strings.HasSuffix(mk, ")"):
			if mk[0] >= 'A' && mk[0] <= 'Z' {
				return "ol", "I)", m[2], "", 0, true
			}
			return "ol", "i)", m[2], "", 0, true
		}
	}
	if m := adocDLRE.FindStringSubmatch(t); m != nil && c.isListStart(t) {
		return "dl", m[2], m[3], m[1], 0, true
	}
	return "", "", "", "", 0, false
}

// blockExtent is the line after the block that starts at j (its
// attribute and title lines included): a delimited block to its closing
// line, else a paragraph to a blank line, a list item or a +.
func (c *adocConv) blockExtent(lines []aline, j int) int {
	for j < len(lines) {
		t := strings.TrimSpace(lines[j].t)
		if adocBlockAnch().MatchString(t) || adocBlockAttr.MatchString(t) || adocTitleRE.MatchString(t) && !strings.HasPrefix(t, "..") {
			j++
			continue
		}
		break
	}
	if j >= len(lines) {
		return j
	}
	t := strings.TrimSpace(lines[j].t)
	if kind, ok := c.delimiter(t); ok {
		d := t
		if kind == "fence" {
			d = "```"
		}
		if e := closing(lines, j, d); e >= 0 {
			return e + 1
		}
		return len(lines)
	}
	for j++; j < len(lines); j++ {
		t := strings.TrimSpace(lines[j].t)
		if t == "" || t == "+" || c.isListStart(lines[j].t) {
			break
		}
		if _, ok := c.delimiter(t); ok {
			break
		}
	}
	return j
}

func sameMarker(a *alist, kind, marker string) bool {
	return a.kind == kind && a.marker == marker
}

// list reads the list starting at i and writes it; it returns the line
// after it.
func (c *adocConv) list(lines []aline, i int, prefix string, ba *battrs) int {
	kind, marker, _, _, _, _ := c.itemMarker(lines[i].t, false)
	root := &alist{kind: kind, marker: marker, ba: *ba, line: lines[i].n}
	stack := []*alist{root}
	var cur *aitem
	afterBlank := false
	j := i
	for j < len(lines) {
		l := lines[j]
		t := strings.TrimRight(l.t, " \t")
		trim := strings.TrimSpace(t)
		if trim == "" {
			k := j + 1
			for k < len(lines) && strings.TrimSpace(lines[k].t) == "" {
				k++
			}
			if k >= len(lines) {
				j = k
				break
			}
			if strings.TrimSpace(lines[k].t) == "+" && cur != nil { // a + after blank lines: its block goes to an ancestor item, one level up a blank line
				stack = stack[:max(len(stack)-(k-j), 1)]
				top := stack[len(stack)-1]
				cur, j = top.items[len(top.items)-1], k
				continue
			}
			if _, _, _, _, _, ok := c.itemMarker(lines[k].t, true); ok {
				j, afterBlank = k, true
				continue
			}
			nt := lines[k].t
			if cur != nil && root.kind != "col" && (nt[0] == ' ' || nt[0] == '\t') { // an indented literal after a blank line belongs to the item
				e := k
				for e < len(lines) && strings.TrimSpace(lines[e].t) != "" {
					e++
				}
				cur.parts = append(cur.parts, apart{lines: append([]aline{{"....", lines[k].n}}, append(dedent(lines[k:e]), aline{"....", lines[e-1].n})...)})
				j = e
				continue
			}
			if cur != nil && len(stack) > 0 && stack[len(stack)-1].kind == "dl" && len(cur.text) == 0 && len(cur.parts) == 0 {
				e := c.blockExtent(lines, k) // Term:: then a blank line, then its definition
				cur.parts = append(cur.parts, apart{lines: lines[k:e]})
				j = e
				continue
			}
			j = k
			afterBlank = true
			break
		}
		if trim == "+" && cur != nil {
			e := c.blockExtent(lines, j+1)
			cur.parts = append(cur.parts, apart{lines: lines[j+1 : e]})
			j = e
			afterBlank = false
			continue
		}
		if k, mk, text, term, num, ok := c.itemMarker(t, true); ok {
			d := -1
			for x := len(stack) - 1; x >= 0; x-- {
				if sameMarker(stack[x], k, mk) {
					d = x
					break
				}
			}
			item := &aitem{line: l.n, num: num}
			if k == "ul" {
				if m := adocCheckRE.FindStringSubmatch(text); m != nil {
					item.check = map[string]string{" ": " ", "x": "x", "X": "x", "*": "x"}[m[1]]
					text = m[2]
				}
			}
			if k == "dl" {
				item.terms = []aline{{term, l.n}}
			}
			if text != "" {
				item.text = []aline{{text, l.n}}
			}
			switch {
			case d >= 0:
				stack = stack[:d+1]
				lst := stack[d]
				if k == "dl" && len(lst.items) > 0 {
					last := lst.items[len(lst.items)-1]
					if len(last.text) == 0 && len(last.parts) == 0 && !afterBlank { // two terms, one definition
						last.terms = append(last.terms, item.terms...)
						last.text = item.text
						cur = last
						j++
						continue
					}
				}
				lst.items = append(lst.items, item)
			case cur != nil:
				nl := &alist{kind: k, marker: mk, items: []*aitem{item}, line: l.n}
				cur.parts = append(cur.parts, apart{list: nl})
				stack = append(stack, nl)
			default:
				root.items = append(root.items, item)
			}
			cur = item
			afterBlank = false
			j++
			continue
		}
		if afterBlank || cur == nil {
			break
		}
		// a block attribute line or a delimiter right after the text: a new block, not this item's
		if _, ok := c.delimiter(trim); ok || adocBlockAttr.MatchString(trim) || adocBlockAnch().MatchString(trim) || adocHeadingRE.MatchString(t) || adocSiDirective.MatchString(trim) {
			break
		}
		cur.text = append(cur.text, aline{trim, l.n}) // the item's text goes on
		j++
	}
	c.emitList(root, prefix, 0)
	return j
}

// markdownList reports whether a list can be written as a Markdown list.
func markdownList(l *alist) bool {
	if l.kind != "ul" && l.kind != "ol" {
		return false
	}
	if l.kind == "ol" && l.marker != "." && l.marker != "1." { // .. a. i) …: numbered in their own style
		return false
	}
	b := l.ba
	if b.id != "" || len(b.roles) > 0 || b.title != "" || b.opts["reversed"] || b.style != "" && b.style != "arabic" {
		return false
	}
	return true
}

func (c *adocConv) itemText(it *aitem) string {
	var t []string
	for _, l := range it.text {
		t = append(t, l.t)
	}
	n := 0
	if len(it.text) > 0 {
		n = it.text[0].n
	}
	return c.inline(strings.Join(t, "\n"), n)
}

func (c *adocConv) emitParts(it *aitem, prefix string, depth int, md ...bool) {
	for _, p := range it.parts {
		if p.list != nil {
			c.emitList(p.list, prefix, depth+1)
			continue
		}
		if len(md) > 0 && listingPart(p.lines) { // a fence may follow the item's text directly, as in Markdown
			c.tight = true
			c.blocks(p.lines, prefix, depth+1)
			c.tight = false
			continue
		}
		c.blank(prefix, it.line)
		c.blocks(p.lines, prefix, depth+1)
	}
}

// listingPart: the part is one ---- or .... block (after its attribute and
// title lines) and nothing else.
func listingPart(lines []aline) bool {
	k := 0
	for k < len(lines) && (strings.HasPrefix(lines[k].t, "[") || strings.HasPrefix(lines[k].t, ".") && !strings.HasPrefix(lines[k].t, "....")) {
		k++
	}
	if k >= len(lines) {
		return false
	}
	d := strings.TrimSpace(lines[k].t)
	if d != "----" && d != "...." {
		return false
	}
	for j := k + 1; j < len(lines); j++ {
		if strings.TrimSpace(lines[j].t) == d {
			return j == len(lines)-1 || strings.TrimSpace(lines[len(lines)-1].t) == "" && j == len(lines)-2
		}
	}
	return false
}

// olStyle is an ordered list's numbering: its style, else the one
// Asciidoctor gives its marker (. arabic, .. loweralpha, ... lowerroman,
// .... upperalpha, ..... upperroman, deeper arabic again).
func olStyle(l *alist) string {
	if l.ba.style != "" {
		return l.ba.style
	}
	switch l.marker {
	case "a.":
		return "loweralpha"
	case "A.":
		return "upperalpha"
	case "i)":
		return "lowerroman"
	case "I)":
		return "upperroman"
	}
	if n := len(l.marker); n >= 2 && n <= 5 && strings.Trim(l.marker, ".") == "" {
		return []string{"loweralpha", "lowerroman", "upperalpha", "upperroman"}[n-2]
	}
	return "arabic"
}

var olTypes = map[string]string{"arabic": "1", "decimal": "1", "loweralpha": "a", "upperalpha": "A", "lowerroman": "i", "upperroman": "I", "lowergreek": "1"}

func (c *adocConv) emitList(l *alist, prefix string, depth int) {
	line := l.line
	if st := strings.ToLower(l.ba.style); st != "" && !adocListStyles[st] && !c.script {
		c.warnf(l.ba.line, "AsciiDoc: list style [%s] is not converted (written as a plain list)", l.ba.style)
	}
	if l.ba.id != "" {
		c.defineID(l.ba.id, c.blockRef(&l.ba), line)
	}
	switch {
	case l.kind == "col" && c.coHTML: // after a listing written as HTML: Asciidoctor's callout list
		c.coHTML = false
		h := `<div class="colist arabic"><ol>`
		for _, it := range l.items {
			var t []string
			for _, x := range it.text {
				t = append(t, x.t)
			}
			h += `<li><p>` + c.inlinePlain(strings.Join(t, " ")) + `</p></li>` // ponytail: text only; blocks attached with + are not written here
		}
		c.blank(prefix, line)
		c.emit(prefix, h+`</ol></div>`, line)
		c.blank(prefix, line)
	case l.kind == "col":
		c.blank(prefix, line)
		n := 0
		for _, it := range l.items {
			n++
			c.emit(prefix, "<"+strconv.Itoa(n)+"> "+c.itemText(it), it.line)
			for _, p := range it.parts {
				if p.list == nil {
					c.blocks(p.lines, prefix+"    ", 1)
				}
			}
		}
		c.blank(prefix, line)
	case markdownList(l):
		start := 1
		if v := l.ba.named["start"]; v != "" {
			start, _ = strconv.Atoi(v)
		} else if len(l.items) > 0 && l.items[0].num > 0 {
			start = l.items[0].num
		}
		if depth == 0 {
			c.blank(prefix, line)
		}
		// a list right after a list (a //- or [] line between them): the other
		// Markdown marker, or the two would be one list
		alt := depth == 0 && c.listEnd > 0 && len(c.out) == c.listEnd && !c.listAlt
		for k, it := range l.items {
			mk := "- "
			if alt {
				mk = "* "
			}
			if l.kind == "ol" {
				mk = strconv.Itoa(start+k) + ". "
				if alt {
					mk = strconv.Itoa(start+k) + ") "
				}
			}
			if it.check != "" {
				mk += "[" + it.check + "] "
			}
			ind := strings.Repeat(" ", len(mk))
			if it.check != "" {
				ind = strings.Repeat(" ", len(mk)-4)
			}
			text := c.itemText(it)
			if text == "" {
				text = "&#8203;"
			}
			tl := strings.Split(text, "\n")
			c.emit(prefix+mk, tl[0], it.line)
			for _, r := range tl[1:] {
				c.emit(prefix+ind, r, it.line)
			}
			c.emitParts(it, prefix+ind, depth, true)
		}
		if depth == 0 {
			c.blank(prefix, line)
			c.listEnd, c.listAlt = len(c.out), alt
		}
	case l.kind == "ul" || l.kind == "ol":
		tag := "ul"
		style := l.ba.style
		attrs := ""
		if l.kind == "ol" {
			tag = "ol"
			style = olStyle(l)
			if t, ok := olTypes[style]; ok && t != "1" {
				attrs += ` type="` + t + `"`
			}
			if v := l.ba.named["start"]; v != "" {
				attrs += ` start="` + html.EscapeString(v) + `"`
			} else if len(l.items) > 0 && l.items[0].num > 1 {
				attrs += fmt.Sprintf(` start="%d"`, l.items[0].num)
			}
			if l.ba.opts["reversed"] {
				attrs += " reversed"
			}
		}
		cls := "ulist"
		if l.kind == "ol" {
			cls = "olist " + style
		}
		c.blank(prefix, line)
		c.emit(prefix, `<div class="`+html.EscapeString(l.ba.classes(cls))+`"`+l.ba.idAttr()+`>`, line)
		if l.ba.title != "" {
			c.emit(prefix, `<div class="title">`+c.inlinePlain(l.ba.title)+`</div>`, line)
		}
		c.emit(prefix, `<`+tag+` class="`+html.EscapeString(style)+`"`+attrs+`>`, line)
		for _, it := range l.items {
			c.emit(prefix, "<li>", it.line)
			c.blank(prefix, it.line)
			c.emit(prefix, c.itemText(it), it.line)
			c.emitParts(it, prefix, depth)
			c.blank(prefix, it.line)
			c.emit(prefix, "</li>", it.line)
		}
		c.emit(prefix, `</`+tag+`>`, line)
		c.emit(prefix, `</div>`, line)
		c.blank(prefix, line)
	case l.kind == "dl":
		c.dlist(l, prefix, depth)
	}
	c.wrote = true
}

// plainDL: one term an item, text and no attached blocks, no id, title or role.
func plainDL(l *alist) bool {
	if l.ba.id != "" || l.ba.title != "" || len(l.ba.roles) > 0 {
		return false
	}
	for _, it := range l.items {
		if len(it.terms) != 1 || len(it.parts) > 0 || len(it.text) == 0 {
			return false
		}
	}
	return true
}

func (c *adocConv) dlist(l *alist, prefix string, depth int) {
	line := l.line
	style := l.ba.style
	c.blank(prefix, line)
	if style == "" && plainDL(l) { // as a Markdown definition list, like si's own
		for _, it := range l.items {
			c.emit(prefix, c.inline(it.terms[0].t, it.line), it.line)
			for k, r := range strings.Split(c.itemText(it), "\n") {
				mk := ": "
				if k > 0 {
					mk = "  "
				}
				c.emit(prefix, mk+r, it.line)
			}
			c.blank(prefix, it.line)
		}
		c.wrote = true
		return
	}
	switch style {
	case "horizontal":
		c.emit(prefix, `<div class="`+html.EscapeString(l.ba.classes("hdlist"))+`"`+l.ba.idAttr()+`>`, line)
		if l.ba.title != "" {
			c.emit(prefix, `<div class="title">`+c.inlinePlain(l.ba.title)+`</div>`, line)
		}
		c.emit(prefix, `<table>`, line)
		for _, it := range l.items {
			var terms []string
			for _, t := range it.terms {
				terms = append(terms, c.inlinePlain(t.t))
			}
			c.emit(prefix, `<tr><td class="hdlist1">`+strings.Join(terms, "<br>")+`</td><td class="hdlist2">`, it.line)
			c.blank(prefix, it.line)
			c.emit(prefix, c.itemText(it), it.line)
			c.emitParts(it, prefix, depth)
			c.blank(prefix, it.line)
			c.emit(prefix, `</td></tr>`, it.line)
		}
		c.emit(prefix, `</table>`, line)
		c.emit(prefix, `</div>`, line)
	case "qanda":
		c.emit(prefix, `<div class="`+html.EscapeString(l.ba.classes("qlist qanda"))+`"`+l.ba.idAttr()+`>`, line)
		c.emit(prefix, `<ol>`, line)
		for _, it := range l.items {
			var terms []string
			for _, t := range it.terms {
				terms = append(terms, `<p><em>`+c.inlinePlain(t.t)+`</em></p>`)
			}
			c.emit(prefix, `<li>`+strings.Join(terms, ""), it.line)
			c.blank(prefix, it.line)
			c.emit(prefix, c.itemText(it), it.line)
			c.emitParts(it, prefix, depth)
			c.blank(prefix, it.line)
			c.emit(prefix, `</li>`, it.line)
		}
		c.emit(prefix, `</ol>`, line)
		c.emit(prefix, `</div>`, line)
	default:
		c.emit(prefix, `<div class="`+html.EscapeString(l.ba.classes("dlist"))+`"`+l.ba.idAttr()+`>`, line)
		if l.ba.title != "" {
			c.emit(prefix, `<div class="title">`+c.inlinePlain(l.ba.title)+`</div>`, line)
		}
		c.emit(prefix, `<dl>`, line)
		for _, it := range l.items {
			for _, t := range it.terms {
				c.emit(prefix, `<dt class="hdlist1">`+c.inlinePlain(t.t)+`</dt>`, t.n)
			}
			c.emit(prefix, `<dd>`, it.line)
			c.blank(prefix, it.line)
			c.emit(prefix, c.itemText(it), it.line)
			c.emitParts(it, prefix, depth)
			c.blank(prefix, it.line)
			c.emit(prefix, `</dd>`, it.line)
		}
		c.emit(prefix, `</dl>`, line)
		c.emit(prefix, `</div>`, line)
	}
	c.blank(prefix, line)
}
