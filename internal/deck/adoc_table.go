package deck

import (
	"encoding/csv"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"
)

// AsciiDoc tables: |=== (and !=== nested in an a| cell), ,=== CSV, :===
// DSV, format= and separator=; cols= widths, alignments, styles and
// multipliers; cell specs (2+| colspan, .2+| rowspan, 2.3+|, 3*| repeat,
// <^> .<.^.> alignment, a d e h l m s v styles); header and footer rows
// (options, %header, the implicit header: one line of cells then a blank
// line); multi-line and blank-line-separated cells; \| escapes; .Title as
// a numbered caption. Written as HTML with Asciidoctor's classes; an a| cell
// is AsciiDoc converted inside it.

type acolspec struct {
	width  int
	halign string
	valign string
	style  string
}

type acell struct {
	text           string
	line           int
	colspan        int
	rowspan        int
	halign, valign string
	style          string
	explicitStyle  bool
}

var (
	adocColRE  = regexp.MustCompile(`^(?:(\d+)\*)?([<^>])?(?:\.([<^>]))?(\d+%?|~)?([adehlmsv])?$`)
	adocCellRE = regexp.MustCompile(`(?:^|[ \t\n])((?:(\d+)\*)?(?:(\d+)?(?:\.(\d+))?\+)?([<^>])?(?:\.([<^>]))?([adehlmsv])?)$`)
)

var alignWord = map[string]string{"<": "left", "^": "center", ">": "right"}
var valignWord = map[string]string{"<": "top", "^": "middle", ">": "bottom"}

func parseCols(spec string) []acolspec {
	spec = strings.Trim(strings.TrimSpace(spec), `"'`)
	if spec == "" {
		return nil
	}
	var out []acolspec
	parts := strings.FieldsFunc(spec, func(r rune) bool { return r == ',' || r == ';' })
	if len(parts) == 1 {
		if n, err := strconv.Atoi(strings.TrimSpace(parts[0])); err == nil { // cols=3
			for k := 0; k < n; k++ {
				out = append(out, acolspec{width: 1})
			}
			return out
		}
	}
	for _, p := range parts {
		m := adocColRE.FindStringSubmatch(strings.TrimSpace(p))
		if m == nil {
			out = append(out, acolspec{width: 1})
			continue
		}
		n := 1
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1])
		}
		w := 1
		if m[4] != "" && m[4] != "~" {
			w, _ = strconv.Atoi(strings.TrimSuffix(m[4], "%"))
		}
		for k := 0; k < n; k++ {
			out = append(out, acolspec{width: w, halign: alignWord[m[2]], valign: valignWord[m[3]], style: m[5]})
		}
	}
	return out
}

// psvCells splits |-separated table text into cells with their specs.
func psvCells(lines []aline, sep string) (cells []acell, firstLineCells int, implicitHeader bool) {
	// the table text with each byte's line, \| escapes kept for now
	var text strings.Builder
	var lineAt []int
	for k, l := range lines {
		if k > 0 {
			text.WriteByte('\n')
			lineAt = append(lineAt, l.n)
		}
		text.WriteString(l.t)
		for range l.t {
			lineAt = append(lineAt, l.n)
		}
	}
	s := text.String()
	var seps []int
	for i := 0; i+len(sep) <= len(s); i++ {
		if s[i:i+len(sep)] == sep && (i == 0 || s[i-1] != '\\') {
			seps = append(seps, i)
		}
	}
	if len(seps) == 0 {
		return nil, 0, false
	}
	firstRow := true
	prevEnd := 0
	var pending *acell
	for k, at := range seps {
		before := s[prevEnd:at]
		spec := ""
		if m := adocCellRE.FindStringSubmatchIndex(before); m != nil && m[2] < m[3] {
			spec = before[m[2]:m[3]]
			before = before[:m[2]]
		}
		if pending != nil {
			pending.text = before
			cells = append(cells, *pending)
		}
		cell := acell{colspan: 1, rowspan: 1, line: lineFor(lineAt, at)}
		if m := adocCellRE.FindStringSubmatch(spec); m != nil && spec != "" {
			dup := 1
			if m[2] != "" {
				dup, _ = strconv.Atoi(m[2])
			}
			if m[3] != "" {
				cell.colspan, _ = strconv.Atoi(m[3])
			}
			if m[4] != "" {
				cell.rowspan, _ = strconv.Atoi(m[4])
			}
			cell.halign, cell.valign = alignWord[m[5]], valignWord[m[6]]
			if m[7] != "" {
				cell.style, cell.explicitStyle = m[7], true
			}
			for d := 1; d < dup; d++ { // 3*| : the same cell three times
				cells = append(cells, acell{colspan: -1}) // filled below with the text
			}
		}
		// the first row (the column count when cols= is not set) runs to the
		// first cell that starts a later line: a cell may wrap over lines
		if k > 0 && s[strings.LastIndexByte(s[:at], '\n')+1:at] == spec {
			firstRow = false
		}
		if firstRow {
			firstLineCells++
		}
		c := cell
		pending = &c
		prevEnd = at + len(sep)
		if k == len(seps)-1 {
			pending.text = s[prevEnd:]
			cells = append(cells, *pending)
		}
	}
	// a duplicated cell copies the cell after it
	for k := len(cells) - 1; k >= 0; k-- {
		if cells[k].colspan == -1 && k+1 < len(cells) {
			cells[k] = cells[k+1]
		}
	}
	// the implicit header: the first line holds the whole first row and a blank line follows
	if len(lines) > 1 && strings.TrimSpace(lines[1].t) == "" && strings.HasPrefix(strings.TrimSpace(lines[0].t), sep) {
		implicitHeader = true
	}
	for k := range cells {
		cells[k].text = strings.ReplaceAll(cells[k].text, `\`+sep, sep)
	}
	return cells, firstLineCells, implicitHeader
}

func lineFor(lineAt []int, at int) int {
	if at < len(lineAt) {
		return lineAt[at]
	}
	if len(lineAt) > 0 {
		return lineAt[len(lineAt)-1]
	}
	return 0
}

func (c *adocConv) table(delim string, inner []aline, ba *battrs, prefix string, depth, line int) {
	format := "psv"
	sep := "|"
	switch delim[0] {
	case ',':
		format, sep = "csv", ","
	case ':':
		format, sep = "dsv", ":"
	case '!':
		sep = "!"
	}
	if f := strings.ToLower(ba.named["format"]); f != "" {
		format = f
		switch f {
		case "csv":
			sep = ","
		case "tsv":
			sep = "\t"
		case "dsv":
			sep = ":"
		}
	}
	if s := ba.named["separator"]; s != "" {
		sep = s
		if s == `\t` {
			sep = "\t"
		}
	}
	cols := parseCols(ba.named["cols"])
	opts := map[string]bool{}
	for o := range ba.opts {
		opts[o] = true
	}
	for _, o := range strings.Split(ba.named["options"]+","+ba.named["opts"], ",") {
		if o = strings.TrimSpace(o); o != "" {
			opts[o] = true
		}
	}
	var cells []acell
	firstLine, implicit := 0, false
	if format == "psv" {
		cells, firstLine, implicit = psvCells(inner, sep)
	} else {
		cells, firstLine, implicit = c.csvCells(inner, format, sep, line)
	}
	ncols := len(cols)
	if ncols == 0 {
		ncols = firstLine
		if ncols == 0 {
			ncols = len(cells)
		}
		if ncols == 0 {
			ncols = 1
		}
		for k := 0; k < ncols; k++ {
			cols = append(cols, acolspec{width: 1})
		}
	}
	// lay the cells out in rows, spans counted
	var rows [][]acell
	var row []acell
	used := 0
	carry := make([]int, ncols) // rows still covered by a rowspan from above, per column
	startRow := func() {
		used = 0
		for k := range carry {
			if carry[k] > 0 {
				used++
			}
		}
	}
	startRow()
	for _, cl := range cells {
		row = append(row, cl)
		used += max(cl.colspan, 1)
		if cl.rowspan > 1 {
			// mark the columns this cell covers in the next rows
			col := 0
			for k := range row[:len(row)-1] {
				col += max(row[k].colspan, 1)
			}
			for x := col; x < col+max(cl.colspan, 1) && x < ncols; x++ {
				carry[x] = max(carry[x], cl.rowspan)
			}
		}
		if used >= ncols {
			rows = append(rows, row)
			row = nil
			for k := range carry {
				if carry[k] > 0 {
					carry[k]--
				}
			}
			startRow()
		}
	}
	if len(row) > 0 {
		at := line
		if row[0].line > 0 { // the row's own line, not the table's
			at = row[0].line
		}
		c.warnf(at, "AsciiDoc: the last row of this table has %d of %d cells", len(row), ncols)
		rows = append(rows, row)
	}
	header := (implicit || opts["header"]) && !opts["noheader"]
	if v, ok := ba.named["header-option"]; ok || v != "" {
		header = true
	}
	footer := opts["footer"]
	total := 0
	for _, cs := range cols {
		total += max(cs.width, 1)
	}
	if c.gfmTable(rows, cols, header && !footer, ba, opts, prefix, line) {
		return
	}
	// write it
	cls := "tableblock frame-" + firstNonEmpty(ba.named["frame"], c.pre.attrs["table-frame"], "all") +
		" grid-" + firstNonEmpty(ba.named["grid"], c.pre.attrs["table-grid"], "all")
	if s := firstNonEmpty(ba.named["stripes"], c.pre.attrs["table-stripes"]); s != "" {
		cls += " stripes-" + s
	}
	style := ""
	if opts["autowidth"] {
		cls += " fit-content"
	} else if w := ba.named["width"]; w != "" {
		style = ` style="width: ` + html.EscapeString(strings.TrimSuffix(w, "%")) + `%;"`
	} else {
		cls += " stretch"
	}
	c.blank(prefix, line)
	if ba.id != "" {
		c.defineID(ba.id, c.blockRef(ba), line)
	}
	c.emit(prefix, `<table class="`+html.EscapeString(ba.classes(cls))+`"`+ba.idAttr()+style+`>`, line)
	if t := c.captioned("table", ba); t != "" {
		c.emit(prefix, `<caption class="title">`+t+`</caption>`, line)
	}
	c.emit(prefix, "<colgroup>", line)
	for _, cs := range cols {
		c.emit(prefix, fmt.Sprintf(`<col style="width: %.4f%%;">`, float64(max(cs.width, 1))*100/float64(total)), line)
	}
	c.emit(prefix, "</colgroup>", line)
	section := func(tag string, rs [][]acell, head bool) {
		if len(rs) == 0 {
			return
		}
		c.emit(prefix, "<"+tag+">", line)
		for _, r := range rs {
			c.emit(prefix, "<tr>", line)
			col := 0
			for _, cl := range r {
				cs := acolspec{}
				if col < len(cols) {
					cs = cols[col]
				}
				col += max(cl.colspan, 1)
				c.cell(cl, cs, head, prefix, depth)
			}
			c.emit(prefix, "</tr>", line)
		}
		c.emit(prefix, "</"+tag+">", line)
	}
	body := rows
	var head, foot [][]acell
	if header && len(body) > 0 {
		head, body = body[:1], body[1:]
	}
	if footer && len(body) > 0 {
		foot, body = body[len(body)-1:], body[:len(body)-1]
	}
	section("thead", head, true)
	section("tbody", body, false)
	section("tfoot", foot, false)
	c.emit(prefix, "</table>", line)
	c.blank(prefix, line)
	c.wrote = true
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

func (c *adocConv) cell(cl acell, cs acolspec, head bool, prefix string, depth int) {
	h, v := firstNonEmpty(cl.halign, cs.halign, "left"), firstNonEmpty(cl.valign, cs.valign, "top")
	style := cs.style
	if cl.explicitStyle {
		style = cl.style
	}
	tag := "td"
	if head || style == "h" {
		tag = "th"
	}
	attrs := fmt.Sprintf(` class="tableblock halign-%s valign-%s"`, h, v)
	if cl.colspan > 1 {
		attrs += fmt.Sprintf(` colspan="%d"`, cl.colspan)
	}
	if cl.rowspan > 1 {
		attrs += fmt.Sprintf(` rowspan="%d"`, cl.rowspan)
	}
	text := strings.Trim(cl.text, " \t\n")
	if head {
		c.emit(prefix, "<"+tag+attrs+">"+c.inlinePlain(strings.Join(strings.Fields(text), " "))+"</"+tag+">", cl.line)
		return
	}
	switch style {
	case "a": // AsciiDoc inside the cell
		c.emit(prefix, "<"+tag+attrs+`><div class="content">`, cl.line)
		c.blank(prefix, cl.line)
		var inner []aline
		for k, t := range strings.Split(cl.text, "\n") {
			inner = append(inner, aline{t, cl.line + k})
		}
		inner = dedentCell(inner)
		saveFoot := c.pendingFoot
		c.blocks(inner, prefix, depth+1)
		c.pendingFoot = append(saveFoot, c.pendingFoot[len(saveFoot):]...)
		c.blank(prefix, cl.line)
		c.emit(prefix, "</div></"+tag+">", cl.line)
		return
	case "l":
		c.emit(prefix, "<"+tag+attrs+`><div class="literal"><pre>`+strings.ReplaceAll(html.EscapeString(cl.text), "\n\n", "\n&#10;")+`</pre></div></`+tag+">", cl.line)
		return
	}
	var paras []string
	for _, p := range splitParas(text) {
		in := c.inlinePlain(p)
		switch style {
		case "m":
			in = "<code>" + in + "</code>"
		case "s":
			in = "<strong>" + in + "</strong>"
		case "e":
			in = "<em>" + in + "</em>"
		}
		paras = append(paras, `<p class="tableblock">`+strings.ReplaceAll(in, "\n", " ")+`</p>`)
	}
	c.emit(prefix, "<"+tag+attrs+">"+strings.Join(paras, "")+"</"+tag+">", cl.line)
}

func splitParas(t string) []string {
	var out []string
	for _, p := range regexp.MustCompile(`\n[ \t]*\n`).Split(t, -1) {
		if strings.TrimSpace(p) != "" {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return out
}

func dedentCell(lines []aline) []aline {
	for len(lines) > 0 && strings.TrimSpace(lines[0].t) == "" {
		lines = lines[1:]
	}
	return lines
}

// csvCells reads a CSV, TSV or DSV table.
func (c *adocConv) csvCells(lines []aline, format, sep string, line int) ([]acell, int, bool) {
	var cells []acell
	first := 0
	implicit := len(lines) > 1 && strings.TrimSpace(lines[1].t) == ""
	if format == "dsv" {
		for k, l := range lines {
			if strings.TrimSpace(l.t) == "" {
				continue
			}
			var row []string
			cur := ""
			for i := 0; i < len(l.t); i++ {
				if l.t[i] == '\\' && i+1 < len(l.t) && string(l.t[i+1]) == sep {
					cur += sep
					i++
					continue
				}
				if strings.HasPrefix(l.t[i:], sep) {
					row = append(row, cur)
					cur = ""
					i += len(sep) - 1
					continue
				}
				cur += string(l.t[i])
			}
			row = append(row, cur)
			if first == 0 {
				first = len(row)
			}
			for _, x := range row {
				cells = append(cells, acell{text: strings.TrimSpace(x), colspan: 1, rowspan: 1, line: l.n})
			}
			_ = k
		}
		return cells, first, implicit
	}
	var b strings.Builder
	var at []int
	for _, l := range lines {
		if strings.TrimSpace(l.t) == "" {
			continue
		}
		b.WriteString(l.t + "\n")
		at = append(at, l.n)
	}
	r := csv.NewReader(strings.NewReader(b.String()))
	r.Comma = []rune(sep)[0]
	r.LazyQuotes, r.TrimLeadingSpace, r.FieldsPerRecord = true, true, -1
	recs, err := r.ReadAll()
	if err != nil {
		c.warnf(line, "AsciiDoc: %s table: %v", format, err)
	}
	for k, rec := range recs {
		if first == 0 {
			first = len(rec)
		}
		n := line
		if k < len(at) {
			n = at[k]
		}
		for _, x := range rec {
			cells = append(cells, acell{text: strings.TrimSpace(x), colspan: 1, rowspan: 1, line: n})
		}
	}
	return cells, first, implicit
}

// gfmTable writes a plain table (a header row, one paragraph a cell, no
// spans, styles, widths or captions) as a Markdown table, so it looks and
// scrolls like every other si table. It reports whether it did.
func (c *adocConv) gfmTable(rows [][]acell, cols []acolspec, header bool, ba *battrs, opts map[string]bool, prefix string, line int) bool {
	if !header || len(rows) < 1 || ba.title != "" || ba.id != "" || len(ba.roles) > 0 || opts["autowidth"] || len(opts) > 1 ||
		len(opts) == 1 && !opts["header"] {
		return false
	}
	for _, k := range []string{"frame", "grid", "stripes", "width", "float", "caption"} {
		if ba.named[k] != "" {
			return false
		}
	}
	for _, cs := range cols {
		if cs.width != cols[0].width && cs.width != 0 || cs.valign != "" || cs.style != "" && cs.style != "d" {
			return false
		}
	}
	for _, r := range rows {
		if len(r) != len(cols) {
			return false
		}
		for _, cl := range r {
			if cl.colspan > 1 || cl.rowspan > 1 || cl.halign != "" || cl.valign != "" || cl.style != "" && cl.style != "d" ||
				strings.Contains(strings.TrimSpace(cl.text), "\n\n") {
				return false
			}
		}
	}
	row := func(r []acell) string {
		var b strings.Builder
		b.WriteString("|")
		for _, cl := range r {
			t := strings.Join(strings.Fields(cl.text), " ")
			b.WriteString(" " + strings.ReplaceAll(c.inline(t, cl.line), "|", `\|`) + " |")
		}
		return b.String()
	}
	c.blank(prefix, line)
	c.emit(prefix, row(rows[0]), line)
	sep := "|"
	for _, cs := range cols {
		switch cs.halign {
		case "center":
			sep += " :---: |"
		case "right":
			sep += " ---: |"
		default:
			sep += " --- |"
		}
	}
	c.emit(prefix, sep, line)
	for _, r := range rows[1:] {
		c.emit(prefix, row(r), r[0].line)
	}
	c.blank(prefix, line)
	c.wrote = true
	return true
}
