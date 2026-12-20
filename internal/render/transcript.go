package render

import (
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

// Transcript pages and sticky notes (RULES §45). A transcript page is an
// article whose paragraphs may start with a time, [1:23] or [1:02:03]: the
// time becomes a button that plays the page's audio: from there, and the line
// being heard is marked while it plays. Sticky notes are list items drawn as
// a board of notes; "· yellow" (pink, blue, green, orange, purple, grey) at
// the end picks a colour and a "## heading" starts a group.

var (
	trTimeRE  = regexp.MustCompile(`^\[((?:\d+:)?\d{1,2}:\d{2})\]\s+`)
	noteRE    = regexp.MustCompile(`^\s*[-*+]\s+(.+?)\s*$`)
	noteColRE = regexp.MustCompile(`\s+·\s+(yellow|pink|blue|green|orange|purple|grey|gray)\s*$`)
	noteTagRE = regexp.MustCompile(`\s+·\s+([^·]{1,24})$`)
)

func trSeconds(v string) int {
	var h int
	p := strings.Split(v, ":")
	if len(p) == 3 {
		h, _ = strconv.Atoi(p[0]) // not fmt.Sscan: it reads "08" as a bad octal number
		p = p[1:]
	}
	m, _ := strconv.Atoi(p[0])
	s, _ := strconv.Atoi(p[1])
	return h*3600 + m*60 + s
}

// transcriptMarkdown turns leading times into play buttons, outside fences.
func transcriptMarkdown(md string) string {
	lines := strings.Split(md, "\n")
	fence := ""
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if fence != "" {
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:3]
			continue
		}
		prefix := ""
		body := l
		if m := regexp.MustCompile(`^(\s*[-*+]\s+(?:\[[ xX]\]\s+)?)`).FindString(l); m != "" {
			prefix, body = m, l[len(m):]
		}
		if m := trTimeRE.FindStringSubmatch(body); m != nil {
			lines[i] = prefix + fmt.Sprintf(`<button type="button" class="si-tr-time" data-t="%d">%s</button> `, trSeconds(m[1]), m[1]) + body[len(m[0]):]
		}
		// a time at the end of a list item (a cited moment): "· [12:04]" or " [12:04]"
		if m := regexp.MustCompile(`\s\[((?:\d+:)?\d{1,2}:\d{2})\]\s*$`).FindStringSubmatchIndex(lines[i]); m != nil && prefix != "" {
			v := lines[i][m[2]:m[3]]
			lines[i] = lines[i][:m[0]] + fmt.Sprintf(` <button type="button" class="si-tr-time" data-t="%d">%s</button>`, trSeconds(v), v)
		}
	}
	return strings.Join(lines, "\n")
}

// transcriptPlayer is the audio bar at the top of a transcript page.
func (dr *deckRenderer) transcriptPlayer(m deck.Meta, sc *slideCtx) string {
	a := strings.TrimSpace(m.Audio)
	if a == "" {
		return ""
	}
	src, ok := dr.fileLink(filepath.Dir(dr.d.Path), a, sc)
	if !ok {
		dr.problem(sc, "audio: %s not found", a)
		return ""
	}
	return `<div class="si-tr-player"><audio controls preload="metadata" src="` + html.EscapeString(src) + `"></audio></div>` + "\n"
}

// notesMarkdown draws each list of the page as a board of sticky notes.
func (dr *deckRenderer) notesMarkdown(md string) string {
	lines := strings.Split(md, "\n")
	var out []string
	var board []string
	flush := func() {
		if board != nil {
			out = append(out, `<div class="si-notes">`+strings.Join(board, "")+`</div>`, "")
			board = nil
		}
	}
	fence := ""
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if fence != "" || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			if fence == "" {
				fence = t[:3]
			} else if strings.HasPrefix(t, fence) {
				fence = ""
			}
			flush()
			out = append(out, l)
			continue
		}
		m := noteRE.FindStringSubmatch(l)
		if m == nil || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") {
			if t != "" || board == nil {
				flush()
				out = append(out, l)
			}
			continue
		}
		text, color, tag := m[1], "yellow", ""
		if c := noteColRE.FindStringSubmatch(text); c != nil {
			color = strings.Replace(c[1], "gray", "grey", 1)
			text = text[:len(text)-len(c[0])]
		}
		if c := noteTagRE.FindStringSubmatch(text); c != nil {
			tag = strings.TrimSpace(c[1])
			text = text[:len(text)-len(c[0])]
		}
		n := len(board)
		h := `<figure class="si-note" data-color="` + color + `" style="--_tilt:` + []string{"-1.2deg", ".8deg", "-.4deg", "1.3deg", "-.9deg", ".3deg"}[n%6] + `"><p>` + dr.inline(text) + `</p>`
		if tag != "" {
			h += `<figcaption>` + html.EscapeString(tag) + `</figcaption>`
		}
		board = append(board, h+`</figure>`)
	}
	flush()
	return strings.Join(out, "\n")
}
