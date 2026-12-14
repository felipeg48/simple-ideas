package meeting

import (
	"strings"
	"testing"
)

func TestParseFormatsAndEvidence(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"sample.txt", "[01:02] Ana: Hello\n[01:03] Ben: Agreed", 2},
		{"sample.srt", "1\n00:00:01,000 --> 00:00:02,000\nAna: Hello\n", 1},
		{"sample.vtt", "WEBVTT\n\n00:01.000 --> 00:02.000\n<v Ana>Hello", 1},
	} {
		got, err := Parse(tc.name, []byte(tc.body))
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if len(got.Segments) != tc.want || got.Segments[0].ID != "S001" || got.Segments[0].Speaker != "Ana" {
			t.Fatalf("%s: %+v", tc.name, got)
		}
	}
	if _, err := Parse("bad.srt", []byte("1\n00:00:05,000 --> 00:00:01,000\nHi")); err == nil {
		t.Fatal("accepted reversed times")
	}
	if _, err := Parse("bad.txt", []byte("[99:bogus] Hi")); err == nil {
		t.Fatal("accepted malformed time")
	}
}

func TestDraftValidationAndOutputs(t *testing.T) {
	tr, _ := Parse("meeting.txt", []byte("[00:01] Ana: We decided to test.\n[00:02] Ben: I will write the copy."))
	d := Draft{Title: "Pilot", Summary: []Claim{{Text: "A pilot was discussed", Evidence: []string{"S001"}}}, Decisions: []Claim{{Text: "Test the pilot", Evidence: []string{"S001"}}}, Actions: []Action{{Text: "Write the copy", Owner: "Ben", Evidence: []string{"S002"}}}, Topics: []Claim{{Text: "Pilot", Evidence: []string{"S001"}}}, NextAgenda: []Claim{{Text: "Review results", Evidence: []string{"S001"}}}}
	if err := d.Validate(tr); err != nil {
		t.Fatal(err)
	}
	out := Outputs(tr, d)
	for _, name := range []string{"notes.md", "tasks.md", "mindmap.md", "next-agenda.md"} {
		if out[name] == "" || !strings.Contains(out[name], "transcript.md#s001") && name != "tasks.md" {
			t.Fatalf("bad %s: %q", name, out[name])
		}
	}
	if !strings.Contains(out["tasks.md"], "- [ ] #1 Write the copy · @Ben") {
		t.Fatal(out["tasks.md"])
	}
	d.Actions[0].Evidence = []string{"S999"}
	if err := d.Validate(tr); err == nil {
		t.Fatal("accepted invented segment")
	}
}

func TestMarkdownKeepsQuotes(t *testing.T) {
	md := Transcript{Segments: []Segment{{ID: "S001", Text: `we've said "a <b> & c"`}}}.Markdown()
	if !strings.Contains(md, `> we've said "a &lt;b&gt; &amp; c"`) {
		t.Fatalf("markdown escaping:\n%s", md)
	}
}

func TestNormalize(t *testing.T) {
	tr := Transcript{Segments: []Segment{{ID: "S081", Text: "x"}}}
	d := Draft{Title: "t", Summary: []Claim{{Text: "a", Evidence: []string{"S81", "s081"}}}, Actions: []Action{{Text: "b", Due: "Friday 10 AM", Evidence: []string{"S0081"}}}}
	d.Normalize(tr)
	if err := d.Validate(tr); err != nil {
		t.Fatal(err)
	}
	if a := d.Actions[0]; a.Due != "" || a.Text != "b (due: Friday 10 AM)" {
		t.Fatalf("due not moved into text: %+v", a)
	}
	d.Summary[0].Evidence = []string{"S82"}
	d.Normalize(tr)
	if d.Validate(tr) == nil {
		t.Fatal("unknown segment accepted")
	}
}
