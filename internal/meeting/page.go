package meeting

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// TranscriptPage writes a `type: transcript` page (RULES §45) for a
// recording: the AI draft's sections when there is one (empty headings to
// fill in otherwise), the marks and typed notes as highlights, and the
// transcript with a time on each line that plays the audio from there.
func TranscriptPage(s Session, t *Transcript, d *Draft, audio string) string {
	var b strings.Builder
	title := s.Title
	if d != nil && d.Title != "" && title == "" {
		title = d.Title
	}
	if title == "" {
		title = "Recording " + s.Started.Format("2 Jan 2006, 15:04")
	}
	fmt.Fprintf(&b, "---\ntitle: %s\ntype: transcript\ndate: %s\n", yamlLine(title), s.Started.Format("2006-01-02"))
	if audio != "" {
		fmt.Fprintf(&b, "audio: %s\n", audio)
	}
	fmt.Fprintf(&b, "subtitle: %s · %d part(s)\n---\n\n", Clock(s.Seconds), max(1, s.Parts))
	claims := func(h string, cs []Claim) {
		fmt.Fprintf(&b, "## %s\n\n", h)
		for _, c := range cs {
			fmt.Fprintf(&b, "- %s%s\n", oneLine(c.Text), cite(t, c.Evidence))
		}
		if len(cs) > 0 {
			b.WriteString("\n")
		}
	}
	var dr Draft
	if d != nil {
		dr = *d
	}
	claims("Summary", dr.Summary)
	claims("Key points", dr.Topics)
	claims("Decisions", dr.Decisions)
	b.WriteString("## Actions\n\n")
	var dates []string
	for _, a := range dr.Actions {
		who := ""
		if a.Owner != "" {
			who = " · " + oneLine(a.Owner)
		}
		if a.Due != "" {
			who += " · due " + a.Due
			dates = append(dates, fmt.Sprintf("- %s %s", a.Due, oneLine(a.Text)))
		}
		fmt.Fprintf(&b, "- [ ] %s%s%s\n", oneLine(a.Text), who, cite(t, a.Evidence))
	}
	if len(dr.Actions) > 0 {
		b.WriteString("\n")
	}
	b.WriteString("## Dates\n\n")
	if len(dates) > 0 {
		b.WriteString(strings.Join(dates, "\n") + "\n\n")
	}
	if len(dr.OpenQuestions) > 0 {
		claims("Open questions", dr.OpenQuestions)
	}
	if len(s.Marks) > 0 {
		b.WriteString("## Highlights\n\n")
		for _, m := range s.Marks {
			note := oneLine(m.Note)
			if note == "" {
				note = "★"
			}
			fmt.Fprintf(&b, "[%s] %s\n\n", Clock(m.At), note)
		}
	}
	if t != nil && len(t.Segments) > 0 {
		b.WriteString("## Transcript\n\n")
		for _, sg := range t.Segments {
			at := ""
			if sec, ok := seconds(sg.Start); ok {
				at = "[" + Clock(sec) + "] "
			}
			who := ""
			if sg.Speaker != "" {
				who = "**" + oneLine(sg.Speaker) + ":** "
			}
			fmt.Fprintf(&b, "%s%s%s\n\n", at, who, oneLine(sg.Text))
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

// NotesPage writes the typed notes of a recording as a `type: notes` board
// (RULES §45), one sticky note each with its time.
func NotesPage(s Session) string {
	var b strings.Builder
	title := s.Title
	if title == "" {
		title = "Notes " + s.Started.Format("2 Jan 2006")
	}
	fmt.Fprintf(&b, "---\ntitle: %s\ntype: notes\ndate: %s\n---\n\n", yamlLine(title), s.Started.Format("2006-01-02"))
	for _, m := range s.Marks {
		if m.Note != "" {
			fmt.Fprintf(&b, "- %s · %s\n", oneLine(m.Note), Clock(m.At))
		}
	}
	return b.String()
}

func cite(t *Transcript, ids []string) string {
	if t == nil {
		return ""
	}
	for _, id := range ids {
		for _, s := range t.Segments {
			if s.ID == id {
				if sec, ok := seconds(s.Start); ok {
					return " [" + Clock(sec) + "]"
				}
			}
		}
	}
	return ""
}

var hmsRE = regexp.MustCompile(`^(?:(\d+):)?(\d+):(\d+)(?:[.,](\d+))?$`)

// seconds reads 00:01:02.500 or 01:02 as seconds.
func seconds(v string) (float64, bool) {
	m := hmsRE.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return 0, false
	}
	// strconv, not fmt.Sscan: Sscan reads "08" as a bad octal number (0)
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	s, _ := strconv.Atoi(m[3])
	f, _ := strconv.ParseFloat("0."+m[4], 64)
	return float64(h*3600+mi*60+s) + f, true
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func yamlLine(s string) string {
	s = oneLine(s)
	if strings.ContainsAny(s, ":#\"'") || strings.HasPrefix(s, "-") {
		return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
	}
	return s
}
