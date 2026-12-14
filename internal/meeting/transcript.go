// Package meeting turns a local transcript into reviewed, source-linked
// meeting documents. It never sends data to a network service itself.
package meeting

import (
	"fmt"
	"html"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Segment struct {
	ID      string `json:"id"`
	Start   string `json:"start,omitempty"`
	End     string `json:"end,omitempty"`
	Speaker string `json:"speaker,omitempty"`
	Text    string `json:"text"`
}

type Transcript struct {
	Source   string    `json:"source"`
	Segments []Segment `json:"segments"`
}

var (
	cueTime = regexp.MustCompile(`^\s*([^\s]+)\s+-->\s+([^\s]+)`)
	txtTime = regexp.MustCompile(`^\[([^\]]+)\]\s*(.*)$`)
	voice   = regexp.MustCompile(`^<v(?:\.[^ >]+)?\s+([^>]+)>`)
	tags    = regexp.MustCompile(`<[^>]*>`)
)

// Parse accepts SRT, VTT and plain TXT. TXT lines may begin with [MM:SS] or
// [HH:MM:SS]; untimed lines retain line IDs so citations never invent times.
func Parse(name string, data []byte) (Transcript, error) {
	if len(data) > 10<<20 {
		return Transcript{}, fmt.Errorf("transcript exceeds 10 MB")
	}
	src := strings.ReplaceAll(string(data), "\r\n", "\n")
	src = strings.TrimPrefix(src, "\ufeff")
	t := Transcript{Source: filepath.Base(name)}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".srt", ".vtt":
		for _, block := range strings.Split(strings.TrimSpace(src), "\n\n") {
			lines := strings.Split(strings.TrimSpace(block), "\n")
			if len(lines) == 0 || strings.HasPrefix(lines[0], "WEBVTT") || strings.HasPrefix(lines[0], "NOTE") {
				continue
			}
			i := 0
			if !strings.Contains(lines[i], "-->") && len(lines) > 1 {
				i++ // an SRT number or VTT cue identifier
			}
			if i >= len(lines) || !strings.Contains(lines[i], "-->") {
				return Transcript{}, fmt.Errorf("invalid cue near %q", lines[0])
			}
			m := cueTime.FindStringSubmatch(lines[i])
			if m == nil {
				return Transcript{}, fmt.Errorf("invalid cue time %q", lines[i])
			}
			start, err := normalizeTime(m[1])
			if err != nil {
				return Transcript{}, err
			}
			end, err := normalizeTime(m[2])
			if err != nil {
				return Transcript{}, err
			}
			if end < start {
				return Transcript{}, fmt.Errorf("cue ends before it starts: %s --> %s", start, end)
			}
			text := strings.TrimSpace(strings.Join(lines[i+1:], " "))
			if text == "" {
				continue
			}
			sp, body := splitSpeaker(text)
			t.Segments = append(t.Segments, Segment{Start: start, End: end, Speaker: sp, Text: body})
		}
	case ".txt":
		for _, line := range strings.Split(src, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			seg := Segment{}
			if m := txtTime.FindStringSubmatch(line); m != nil {
				v, err := normalizeTime(m[1])
				if err != nil {
					return Transcript{}, err
				}
				seg.Start, line = v, m[2]
			}
			seg.Speaker, seg.Text = splitSpeaker(line)
			if seg.Text != "" {
				t.Segments = append(t.Segments, seg)
			}
		}
	default:
		return Transcript{}, fmt.Errorf("meeting import accepts .txt, .srt or .vtt")
	}
	if len(t.Segments) == 0 {
		return Transcript{}, fmt.Errorf("transcript has no spoken text")
	}
	for i := range t.Segments {
		t.Segments[i].ID = fmt.Sprintf("S%03d", i+1)
	}
	return t, nil
}

func normalizeTime(v string) (string, error) {
	v = strings.ReplaceAll(strings.TrimSpace(v), ",", ".")
	parts := strings.Split(v, ":")
	if len(parts) < 2 || len(parts) > 3 {
		return "", fmt.Errorf("invalid transcript time %q", v)
	}
	h, m, sec := 0, 0, ""
	if len(parts) == 3 {
		var err error
		h, err = strconv.Atoi(parts[0])
		if err != nil {
			return "", fmt.Errorf("invalid transcript time %q", v)
		}
		m, err = strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("invalid transcript time %q", v)
		}
		sec = parts[2]
	} else {
		var err error
		m, err = strconv.Atoi(parts[0])
		if err != nil {
			return "", fmt.Errorf("invalid transcript time %q", v)
		}
		sec = parts[1]
	}
	s := strings.Split(sec, ".")
	n, err := strconv.Atoi(s[0])
	if err != nil || len(s) > 2 || h < 0 || m < 0 || (len(parts) == 3 && m > 59) || n < 0 || n > 59 {
		return "", fmt.Errorf("invalid transcript time %q", v)
	}
	ms := 0
	if len(s) == 2 {
		if len(s[1]) == 0 || len(s[1]) > 3 {
			return "", fmt.Errorf("invalid transcript time %q", v)
		}
		ms, err = strconv.Atoi(s[1] + strings.Repeat("0", 3-len(s[1])))
		if err != nil {
			return "", fmt.Errorf("invalid transcript time %q", v)
		}
	}
	if len(parts) == 2 {
		h, m = m/60, m%60
	}
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, n, ms), nil
}

func splitSpeaker(s string) (string, string) {
	if m := voice.FindStringSubmatch(s); m != nil {
		return strings.TrimSpace(m[1]), strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(s, "")))
	}
	s = strings.TrimSpace(html.UnescapeString(tags.ReplaceAllString(s, "")))
	if at := strings.Index(s, ": "); at > 0 && at <= 60 {
		candidate := s[:at]
		if !strings.ContainsAny(candidate, ".?!/\\") {
			return candidate, strings.TrimSpace(s[at+2:])
		}
	}
	return "", s
}

// Markdown makes the normalized transcript readable and anchorable. The JSON
// file remains authoritative for IDs and validation.
func (t Transcript) Markdown() string {
	var b strings.Builder
	b.WriteString("# Transcript\n\n")
	for _, seg := range t.Segments {
		fmt.Fprintf(&b, "<a id=\"%s\"></a>\n\n", strings.ToLower(seg.ID))
		label := seg.ID
		if seg.Start != "" {
			label += " · " + seg.Start
		}
		if seg.Speaker != "" {
			label += " · " + seg.Speaker
		} else {
			label += " · speaker unknown"
		}
		fmt.Fprintf(&b, "**%s**\n\n> %s\n\n", mdEscape.Replace(label), mdEscape.Replace(seg.Text))
	}
	return b.String()
}

// mdEscape keeps transcript text from becoming HTML in Markdown without
// turning quotes into entities (html.EscapeString wrote we&#39;ve).
var mdEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
