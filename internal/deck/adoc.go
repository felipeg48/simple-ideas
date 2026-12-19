package deck

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// adocToMarkdown converts the si-relevant subset of AsciiDoc into the Markdown
// that Parse understands, so `.adoc`/`.asciidoc` decks feed the same pipeline.
// It is a focused preprocessor, not a full AsciiDoc implementation (stdlib only,
// no dependency): document header + attributes, section headings (as slides),
// lists, description lists, source/listing blocks, tables, quote blocks,
// admonitions, includes, links, images, inline bold and comments. Anything else
// is passed through unchanged; see docs/asciidoc.md.
//
// A deck that already begins with an si `---` front-matter block is left alone
// (that block passes through); otherwise an AsciiDoc `= Title` header and its
// `:attr: value` lines become front matter + an `# Title` slide.
func adocToMarkdown(src string) string {
	md, _ := adocToMarkdownLines(src)
	return md
}

// adocToMarkdownLines is adocToMarkdown with the AsciiDoc line (1-based) each
// Markdown line came from, so slides and problems name the source's lines.
func adocToMarkdownLines(src string) (string, []int) {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var out []string
	var from []int // the source line of each out entry
	cur := 0       // the source line being converted (1-based)
	mark := func() {
		for len(from) < len(out) {
			from = append(from, max(cur, 1))
		}
	}
	i := adocHeader(lines, &out)
	cur = i
	mark()

	inFence := false // inside a converted code fence (pass body verbatim)
	inComment := false
	inQuote := false   // inside a ____ quote block
	inTable := false   // inside a |=== table
	pendingLang := ""  // from a preceding [source,lang]
	pendingAttrs := "" // fence attributes from [source,lang,highlight=..] and a .Title line
	pendingCols := 0   // from a preceding [cols=...]
	var tableCells []string
	tableCols := 0
	wrote := len(out) > 0
	doc := false    // a document (type: article, lab, …) has no slides to break
	script := false // [stage directions] are content, not AsciiDoc block attributes
	for _, l := range out {
		if t, ok := strings.CutPrefix(l, "type:"); ok && strings.TrimSpace(t) != "deck" {
			doc = true
			v := strings.TrimSpace(t)
			script = v == "screenplay" || v == "playscript" || v == "play"
		}
	}

	for ; i < len(lines); i++ {
		mark()
		cur = i + 1
		line := lines[i]
		trim := strings.TrimSpace(line)

		// block comment ////
		if trim == "////" {
			inComment = !inComment
			continue
		}
		if inComment {
			continue
		}

		// listing / literal block delimiters -> ``` fences
		if !inFence && (line == "----" || line == "....") {
			out = append(out, "```"+pendingLang+pendingAttrs)
			pendingLang, pendingAttrs, inFence, wrote = "", "", true, true
			continue
		}
		if inFence {
			if line == "----" || line == "...." {
				out = append(out, "```")
				inFence = false
			} else {
				out = append(out, line) // code body verbatim
			}
			continue
		}

		// table |=== ... |===
		if !inTable && trim == "|===" {
			inTable, tableCols, tableCells = true, pendingCols, nil
			pendingCols = 0
			continue
		}
		if inTable {
			if trim == "|===" {
				emitTable(tableCells, tableCols, &out)
				inTable, wrote = false, true
				continue
			}
			if strings.HasPrefix(trim, "|") {
				cells := tableCellsFromLine(trim)
				if tableCols == 0 && len(cells) > 0 {
					tableCols = len(cells) // header row sets the column count
				}
				tableCells = append(tableCells, cells...)
			}
			continue // blank / continuation lines inside a table are ignored
		}

		// quote block ____ ... ____
		if !inQuote && trim == "____" {
			out = append(out, "")
			inQuote = true
			continue
		}
		if inQuote {
			if trim == "____" {
				out = append(out, "")
				inQuote = false
			} else {
				out = append(out, "> "+adocInline(line))
			}
			continue
		}

		// [NOTE] + ==== … ==== : an admonition block -> a GitHub-style alert
		if m := adocAdmonBlockRE.FindStringSubmatch(line); m != nil && i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "====" {
			out = append(out, "> [!"+m[1]+"]")
			for i += 2; i < len(lines) && strings.TrimSpace(lines[i]) != "===="; i++ {
				out = append(out, strings.TrimRight("> "+adocInline(lines[i]), " "))
			}
			wrote = true
			continue
		}
		// [source,go] / [source] / [,go] attribute line before a block
		if m := adocSourceRE.FindStringSubmatch(line); m != nil {
			pendingLang = m[1]
			for _, a := range splitQuoted(strings.TrimPrefix(m[2], ",")) {
				a = strings.TrimSpace(a)
				switch k, v, _ := strings.Cut(a, "="); {
				case a == "":
				case k == "linenums" || k == "%linenums":
					pendingAttrs += " linenos"
				case k == "highlight":
					pendingAttrs += ` hl="` + adocRanges(v) + `"`
				default: // si's own fence options (window=mac, numbers, step="…") pass through
					pendingAttrs += " " + a
				}
			}
			continue
		}
		// .Title before a listing block: the code block's title
		if m := adocBlockTitleRE.FindStringSubmatch(line); m != nil {
			pendingAttrs += fmt.Sprintf(" title=%q", m[1])
			continue
		}
		if trim != "" && !adocAttrRE.MatchString(line) {
			pendingAttrs = "" // a block title or source attributes apply only to the block right after them
		}
		// [cols=...] before a table sets its column count
		if m := adocColsRE.FindStringSubmatch(line); m != nil {
			pendingCols = colsCount(m[1])
			continue
		}
		// a stray block attribute like [quote] or [.role] we don't handle: drop it
		if adocAttrRE.MatchString(line) {
			if script {
				out = append(out, line)
				wrote = true
			}
			continue
		}
		// line comment //
		if strings.HasPrefix(line, "//") && !strings.HasPrefix(line, "///") {
			continue
		}

		// include::path[] -> si include directive (expandIncludes converts .adoc too)
		if m := adocIncludeRE.FindStringSubmatch(line); m != nil {
			opts := ""
			for _, a := range strings.Split(m[2], ",") { // lines=5..10;20..24, tag=x, tags=a;b
				k, v, _ := strings.Cut(strings.TrimSpace(a), "=")
				switch k {
				case "lines":
					opts += " lines=" + adocRanges(v)
				case "tag", "tags":
					opts += " tag=" + strings.ReplaceAll(v, ";", ",")
				}
			}
			out = append(out, "<!-- include: "+m[1]+opts+" -->")
			wrote = true
			continue
		}

		// section headings -> slides
		if m := adocHeadingRE.FindStringSubmatch(line); m != nil {
			level := len(m[1]) // number of '='
			text := adocInline(m[2])
			if level >= 2 { // == and deeper
				if level == 2 && wrote && !doc && !freshSlide(out) {
					out = append(out, "", "---", "") // new slide
				}
				out = append(out, strings.Repeat("#", level)+" "+text)
			} else { // level-0 '=' in the body (rare): a top title
				out = append(out, "# "+text)
			}
			wrote = true
			continue
		}

		// thematic break (not an si slide break, which is ---)
		if trim == "'''" {
			out = append(out, "***")
			wrote = true
			continue
		}

		// admonitions
		if m := adocAdmonRE.FindStringSubmatch(line); m != nil {
			out = append(out, "> [!"+m[1]+"]", "> "+adocInline(m[2]))
			wrote = true
			continue
		}

		// code callout list: "<1> text" below a listing block is si's own
		// callout syntax too: kept, so the markers in the code light up
		if m := adocCalloutRE.FindStringSubmatch(line); m != nil {
			out = append(out, "<"+m[1]+"> "+adocInline(m[2]))
			wrote = true
			continue
		}

		// description list: Term:: definition -> **Term** — definition
		if m := adocDescRE.FindStringSubmatch(line); m != nil {
			out = append(out, "**"+adocInline(m[1])+"** — "+adocInline(m[2]))
			wrote = true
			continue
		}

		// lists
		if m := adocULRE.FindStringSubmatch(line); m != nil {
			out = append(out, strings.Repeat("  ", len(m[1])-1)+"- "+adocInline(m[2]))
			wrote = true
			continue
		}
		if m := adocOLRE.FindStringSubmatch(line); m != nil {
			out = append(out, strings.Repeat("  ", len(m[1])-1)+"1. "+adocInline(m[2]))
			wrote = true
			continue
		}

		// inline: images, links, bold
		line = adocInline(line)
		if strings.TrimSpace(line) != "" {
			wrote = true
		}
		out = append(out, line)
	}
	if inTable { // unterminated table: emit what we have
		emitTable(tableCells, tableCols, &out)
	}
	mark()
	// an entry may hold several lines
	var lineFrom []int
	for j, o := range out {
		for range strings.Count(o, "\n") + 1 {
			lineFrom = append(lineFrom, from[j])
		}
	}
	return strings.Join(out, "\n"), lineFrom
}

var (
	adocHeadingRE    = regexp.MustCompile(`^(=+)\s+(.*)$`)
	adocSourceRE     = regexp.MustCompile(`^\[source(?:%[^,\]]*)?\s*,?\s*([a-zA-Z0-9]*)((?:,[^\]]*)?)\]\s*$`)
	adocHighlightRE  = regexp.MustCompile(`highlight=([0-9.;,-]+)`)
	adocBlockTitleRE = regexp.MustCompile(`^\.([^.\s].*)$`)
	adocColsRE       = regexp.MustCompile(`^\[cols=([^\]]+)\]\s*$`)
	adocAttrRE       = regexp.MustCompile(`^\[[^\]]*\]\s*$`)
	adocAdmonBlockRE = regexp.MustCompile(`^\[(NOTE|TIP|IMPORTANT|WARNING|CAUTION)\]\s*$`)
	adocAdmonRE      = regexp.MustCompile(`^(NOTE|TIP|IMPORTANT|WARNING|CAUTION):\s+(.*)$`)
	adocDescRE       = regexp.MustCompile(`^(\S[^:]*?)::[ \t]+(.+)$`)
	adocCalloutRE    = regexp.MustCompile(`^<(\d+)>\s+(.+)$`)
	adocIncludeRE    = regexp.MustCompile(`^include::(\S+?)\[([^\]]*)\]\s*$`)
	adocULRE         = regexp.MustCompile(`^(\*+)\s+(.*)$`)
	adocOLRE         = regexp.MustCompile(`^(\.+)\s+(.*)$`)
	adocBlockImg     = regexp.MustCompile(`^image::(\S+)\[([^\]]*)\]\s*$`)
	adocInlineImg    = regexp.MustCompile(`image:(\S+)\[([^\]]*)\]`)
	adocLinkRE       = regexp.MustCompile(`(?:link:(\S+?)|(https?://[^\[\s]+))\[([^\]]*)\]`)
	adocBoldRE       = regexp.MustCompile(`(^|[\s(])\*(\S[^*]*?\S|\S)\*([\s).,;:!?]|$)`)
)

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

// adocInline converts block/inline images, links and bold on one line.
func adocInline(line string) string {
	if m := adocBlockImg.FindStringSubmatch(line); m != nil {
		return "![" + m[2] + "](" + m[1] + ")"
	}
	line = adocInlineImg.ReplaceAllString(line, "![$2]($1)")
	line = adocLinkRE.ReplaceAllString(line, "[$3]($1$2)")
	line = adocBoldRE.ReplaceAllString(line, "$1**$2**$3")
	return line
}

// tableCellsFromLine splits an AsciiDoc table row ("|a |b") into trimmed cells.
// Cells start with "|"; text before the first pipe is dropped.
func tableCellsFromLine(line string) []string {
	parts := strings.Split(strings.TrimSpace(line), "|")
	var cells []string
	for i, p := range parts {
		if i == 0 {
			continue // before the first pipe (empty on a well-formed row)
		}
		cells = append(cells, strings.TrimSpace(p))
	}
	return cells
}

// colsCount reads a column count from a [cols=...] spec: "1,1,2" -> 3,
// "3*" -> 3, "4" -> 4. Returns 0 when it can't tell (caller infers from the
// header row instead).
func colsCount(spec string) int {
	spec = strings.TrimSpace(strings.Trim(strings.TrimSpace(spec), `"'`))
	if strings.Contains(spec, ",") {
		return len(strings.Split(spec, ","))
	}
	if i := strings.IndexByte(spec, '*'); i > 0 { // "3*" repeat spec
		if n, err := strconv.Atoi(strings.TrimSpace(spec[:i])); err == nil {
			return n
		}
	}
	if n, err := strconv.Atoi(spec); err == nil {
		return n
	}
	return 0
}

// emitTable writes a GFM table from cells laid out row-major in `cols` columns.
// The first row is the header. A short final row is padded with empty cells.
func emitTable(cells []string, cols int, out *[]string) {
	if len(cells) == 0 {
		return
	}
	if cols < 1 {
		cols = len(cells)
	}
	for len(cells)%cols != 0 {
		cells = append(cells, "")
	}
	row := func(r int) string {
		var b strings.Builder
		b.WriteByte('|')
		for c := 0; c < cols; c++ {
			b.WriteString(" " + adocInline(cells[r*cols+c]) + " |")
		}
		return b.String()
	}
	*out = append(*out, "", row(0))
	var sep strings.Builder
	sep.WriteByte('|')
	for c := 0; c < cols; c++ {
		sep.WriteString(" --- |")
	}
	*out = append(*out, sep.String())
	for r := 1; r < len(cells)/cols; r++ {
		*out = append(*out, row(r))
	}
	*out = append(*out, "")
}

// adocHeader consumes an AsciiDoc document header (= Title plus :attr: value
// lines) at the top of lines, appending an si front-matter block and the title
// slide to out, and returns the index to continue from. If the deck already
// starts with an si `---` front-matter block it is copied verbatim; if there is
// no header at all, nothing is consumed and 0 is returned.
func adocHeader(lines []string, out *[]string) int {
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) {
		return i
	}
	// existing si front matter: copy through the closing ---
	if strings.TrimSpace(lines[i]) == "---" {
		*out = append(*out, lines[i])
		for i++; i < len(lines); i++ {
			*out = append(*out, lines[i])
			if strings.TrimSpace(lines[i]) == "---" {
				return i + 1
			}
		}
		return i
	}
	// AsciiDoc document title
	m := adocHeadingRE.FindStringSubmatch(lines[i])
	if m == nil || len(m[1]) != 1 {
		return 0 // no recognizable header; let the main loop handle everything
	}
	title := m[2]
	i++
	fm := map[string]string{}
	attr := regexp.MustCompile(`^:([a-zA-Z0-9_-]+):\s*(.*)$`)
	for i < len(lines) && strings.TrimSpace(lines[i]) != "" {
		if a := attr.FindStringSubmatch(lines[i]); a != nil {
			switch strings.ToLower(a[1]) {
			case "author":
				fm["author"] = a[2]
			case "revdate", "date":
				fm["date"] = a[2]
			case "theme", "mode", "accent", "transition", "aspect", "mermaid", "lang", "background", "type", "app", "viewport", "timeout", "setup", "prepare", "cleanup", "voice", "voice-style", "pronounce", "start", "stop", "shell", "with", "status", "tags", "description", "subtitle", "occasion", "to", "from", "print", "video", "subtitles", "publish", "captions", "music", "thumbnail", "youtube", "instagram", "youtube-thumbnail":
				fm[strings.ToLower(a[1])] = a[2]
			}
		}
		i++
	}
	*out = append(*out, "---", "title: "+title)
	for _, k := range []string{"author", "date", "type", "theme", "mode", "accent", "transition", "aspect", "mermaid", "lang", "background", "app", "viewport", "timeout", "setup", "prepare", "cleanup", "voice", "voice-style", "pronounce", "start", "stop", "shell", "with", "status", "tags", "description", "subtitle", "occasion", "to", "from", "print", "video", "subtitles", "publish", "captions", "music", "thumbnail", "youtube", "instagram", "youtube-thumbnail"} {
		if v, ok := fm[k]; ok && v != "" {
			*out = append(*out, k+": "+v)
		}
	}
	*out = append(*out, "---", "", "# "+title, "")
	return i
}

// adocRanges turns AsciiDoc line ranges (5..10;20..24, 5..-1) into si's
// (5-10,20-24, 5-).
func adocRanges(v string) string {
	var out []string
	for _, r := range strings.Split(v, ";") {
		r = strings.TrimSpace(r)
		if r == "" {
			continue
		}
		r = strings.ReplaceAll(r, "..-1", "-")
		out = append(out, strings.ReplaceAll(r, "..", "-"))
	}
	return strings.Join(out, ",")
}

// AdocToMarkdown converts AsciiDoc to the Markdown si reads (see
// adocToMarkdown); web demo scripts written in AsciiDoc go through it too.
func AdocToMarkdown(src string) string { return adocToMarkdown(src) }

// splitQuoted splits attributes on commas outside double quotes
// (button="Show it",guess="Once, later|Never" is two).
func splitQuoted(s string) []string {
	var out []string
	q, start := false, 0
	for i, r := range s {
		switch {
		case r == '"':
			q = !q
		case r == ',' && !q:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}
