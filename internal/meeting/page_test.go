package meeting

import (
	"strings"
	"testing"
	"time"
)

func TestTranscriptPage(t *testing.T) {
	s := Session{Title: "Sync: Q1", Started: time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC), Seconds: 754, Parts: 2,
		Marks: []Mark{{At: 12, Note: ""}, {At: 70.5, Note: "pricing"}}}
	tr := &Transcript{Segments: []Segment{{ID: "S1", Start: "00:00:05.000", Speaker: "Ana", Text: "Hello  there"}}}
	d := &Draft{Summary: []Claim{{Text: "Said hello", Evidence: []string{"S1"}}}, Actions: []Action{{Text: "Send notes", Owner: "Ben", Due: "2026-12-22", Evidence: []string{"S1"}}}}
	p := TranscriptPage(s, tr, d, "recording-all.ogg")
	for _, want := range []string{`title: "Sync: Q1"`, "type: transcript", "audio: recording-all.ogg", "subtitle: 12:34 · 2 part(s)",
		"- Said hello [0:05]", "- [ ] Send notes · Ben · due 2026-12-22 [0:05]", "- 2026-12-22 Send notes", "[0:12] ★", "[1:10] pricing", "[0:05] **Ana:** Hello there", "## Key points"} {
		if !strings.Contains(p, want) {
			t.Errorf("lacks %q in\n%s", want, p)
		}
	}
	n := NotesPage(s)
	if !strings.Contains(n, "type: notes") || !strings.Contains(n, "- pricing · 1:10") || strings.Contains(n, "★") {
		t.Errorf("notes page:\n%s", n)
	}
}

// TestSecondsLeadingZero: "08" and "09" once read as 0 (fmt.Sscan octal).
func TestSecondsLeadingZero(t *testing.T) {
	for in, want := range map[string]float64{"00:00:08.740": 8.74, "00:09.500": 9.5, "08:09": 489, "01:09:08": 4148} {
		if got, ok := seconds(in); !ok || got < want-0.001 || got > want+0.001 {
			t.Errorf("seconds(%q) = %v, %v; want %v", in, got, ok, want)
		}
	}
}
