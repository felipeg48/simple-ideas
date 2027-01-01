// Package anki writes flash cards as Anki's "Notes in Plain Text" file and
// reads one back (RULES §41): tab-separated fields with HTML, the header
// lines Anki writes and reads (#separator:tab, #html:true, #notetype
// column:, #tags column:), Basic notes front and back, Cloze notes with
// {{c1::gaps}}. Standard library and goldmark only.
package anki

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"github.com/felipeg48/simple-ideas/internal/mdx"
	"html"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/yuin/goldmark"
)

var (
	markRE  = regexp.MustCompile(`==([^=\n]+)==`)
	preRE   = regexp.MustCompile(`(?s)<pre.*?</pre>`)
	headRE  = regexp.MustCompile(`^#{1,6}\s+`)
	clozeRE = regexp.MustCompile(`\{\{c\d+::(.*?)(?:::[^}]*)?\}\}`)
)

// toHTML is one field: the Markdown as HTML on one line (a code block keeps
// its lines as <br>), in si's dialect (alerts, footnotes, math as MathML).
func toHTML(md goldmark.Markdown, src string) string {
	var b bytes.Buffer
	md.Convert([]byte(markRE.ReplaceAllString(src, "<mark>$1</mark>")), &b)
	out := preRE.ReplaceAllStringFunc(strings.TrimSpace(b.String()), func(p string) string {
		return strings.ReplaceAll(strings.ReplaceAll(p, "\n</code>", "</code>"), "\n", "<br>")
	})
	return strings.ReplaceAll(strings.ReplaceAll(out, ">\n<", "><"), "\n", "<br>")
}

// Export writes the cards as an Anki import file: Basic notes (front, back)
// and Cloze notes (each gap its own cN, so Anki asks them one at a time), a
// card's tag as its Anki tag. o is the page's Markdown dialect
// (deck.MarkdownOptions).
func Export(w io.Writer, cards []deck.Card, o mdx.Options) error {
	md := mdx.New(o)
	if _, err := io.WriteString(w, "#separator:tab\n#html:true\n#notetype column:4\n#tags column:3\n"); err != nil {
		return err
	}
	cw := csv.NewWriter(w)
	cw.Comma = '\t'
	for _, c := range cards {
		front := headRE.ReplaceAllString(c.Front, "")
		kind, back := "Basic", toHTML(md, c.Back)
		if c.Cloze {
			n := 0
			front = deck.GapRE.ReplaceAllStringFunc(front, func(m string) string {
				n++
				return "{{c" + strconv.Itoa(n) + "::" + deck.GapRE.FindStringSubmatch(m)[1] + "}}"
			})
			kind, back = "Cloze", ""
		}
		tag := strings.Join(strings.Fields(c.Tag), "_")
		if err := cw.Write([]string{toHTML(md, front), back, tag, kind}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// Import reads an Anki "Notes in Plain Text" file (or any tab-separated
// front/back file) into cards: HTML turned back into Markdown, {{c1::gaps}}
// into {{gaps}}, the tags column into a card's tag.
func Import(r io.Reader) ([]deck.Card, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	sep, tagCol, typeCol := '\t', -1, -1
	var body []string
	for _, l := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if k, v, ok := strings.Cut(l, ":"); ok && strings.HasPrefix(l, "#") && !strings.Contains(k, " ") || strings.HasPrefix(l, "#tags column:") || strings.HasPrefix(l, "#notetype column:") {
			v = strings.TrimSpace(v)
			n, _ := strconv.Atoi(v)
			switch k {
			case "#separator":
				switch strings.ToLower(v) {
				case "comma", ",":
					sep = ','
				case "semicolon", ";":
					sep = ';'
				case "pipe", "|":
					sep = '|'
				case "space", " ":
					sep = ' '
				}
			case "#tags column":
				tagCol = n - 1
			case "#notetype column":
				typeCol = n - 1
			}
			continue
		}
		body = append(body, l)
	}
	cr := csv.NewReader(strings.NewReader(strings.Join(body, "\n")))
	cr.Comma, cr.LazyQuotes, cr.FieldsPerRecord = sep, true, -1
	recs, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("anki: %w", err)
	}
	var cards []deck.Card
	for _, rec := range recs {
		var fields []string
		tag := ""
		for i, f := range rec {
			switch i {
			case tagCol:
				tag = strings.ReplaceAll(strings.TrimSpace(f), "_", " ")
			case typeCol:
			default:
				fields = append(fields, f)
			}
		}
		if len(fields) == 0 || strings.TrimSpace(fields[0]) == "" {
			continue
		}
		front := toMarkdown(fields[0])
		c := deck.Card{Tag: tag}
		if clozeRE.MatchString(front) {
			c.Front, c.Cloze = clozeRE.ReplaceAllString(front, "{{$1}}"), true
		} else {
			c.Front = front
			if len(fields) > 1 {
				c.Back = toMarkdown(fields[1])
			}
		}
		cards = append(cards, c)
	}
	return cards, nil
}

var (
	tagRE   = regexp.MustCompile(`(?is)<(/?)([a-z0-9]+)([^>]*)>`)
	srcRE   = regexp.MustCompile(`(?i)\bsrc\s*=\s*"([^"]*)"`)
	blankRE = regexp.MustCompile(`\n{3,}`)
)

// toMarkdown is a field's HTML as Markdown: breaks, paragraphs, bold,
// italic, code, highlights and pictures kept; other tags dropped.
func toMarkdown(h string) string {
	inPre := false
	out := tagRE.ReplaceAllStringFunc(h, func(t string) string {
		m := tagRE.FindStringSubmatch(t)
		closing, name := m[1] == "/", strings.ToLower(m[2])
		switch name {
		case "br":
			return "\n"
		case "p", "div", "li", "ul", "ol", "h1", "h2", "h3", "h4", "h5", "h6":
			if name == "li" {
				if closing {
					return ""
				}
				return "\n- "
			}
			return "\n"
		case "b", "strong":
			return "**"
		case "i", "em":
			return "*"
		case "mark":
			return "=="
		case "code":
			if inPre {
				return ""
			}
			return "`"
		case "pre":
			inPre = !closing
			return "\n```\n"
		case "img":
			if s := srcRE.FindStringSubmatch(m[3]); s != nil {
				return "![](" + s[1] + ")"
			}
		}
		return ""
	})
	out = strings.ReplaceAll(html.UnescapeString(out), " ", " ")
	lines := strings.Split(out, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.TrimSpace(blankRE.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

// Markdown is a flash card page of cards: front matter, the title, one ##
// card each (a front's first line its heading, the rest under it).
func Markdown(title string, cards []deck.Card) string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\ntype: flashcard\ntitle: %s\n---\n\n# %s\n", title, title)
	for _, c := range cards {
		head, rest, _ := strings.Cut(headRE.ReplaceAllString(strings.TrimSpace(c.Front), ""), "\n")
		head = strings.TrimSpace(head)
		if strings.HasPrefix(head, "```") || head == "" { // a front that starts with code: a plain heading, the code under it
			head, rest = "Card", strings.TrimSpace(c.Front)
		}
		b.WriteString("\n## " + head)
		if c.Tag != "" {
			b.WriteString(" · tag=" + c.Tag)
		}
		b.WriteString("\n")
		if rest = strings.TrimSpace(rest); rest != "" {
			b.WriteString(rest + "\n")
		}
		if !c.Cloze {
			b.WriteString("?\n" + strings.TrimSpace(c.Back) + "\n")
		}
	}
	return b.String()
}
