package deck

import (
	"strings"
	"testing"
)

func TestScriptBlocksAndCueCheck(t *testing.T) {
	for _, tc := range []struct {
		typ, heading, headingKind string
	}{
		{"screenplay", "## INT. ROOM - DAY", "scene"},
		{"play", "## Act One\n\n### Scene One", "act"},
	} {
		src := "---\ntype: " + tc.typ + "\ntitle: The Room\nscript-format: traditional\n---\n\n# The Room\n\n" + tc.heading + "\n\n@MARA\n(softly)\nWe can begin.\n\n[A door opens.]\n"
		d, err := ParseSource("room.md", src, Meta{})
		if err != nil || len(d.Problems) != 0 {
			t.Fatalf("%s: parse %v, problems %v", tc.typ, err, d.Problems)
		}
		if !d.IsDoc() || len(d.Script) < 6 || d.Script[1].Kind != tc.headingKind {
			t.Fatalf("%s: blocks %+v", tc.typ, d.Script)
		}
		found := false
		for _, b := range d.Script {
			found = found || b.Kind == "dialogue" && b.Text == "We can begin."
		}
		if !found {
			t.Fatalf("%s: dialogue lost: %+v", tc.typ, d.Script)
		}
	}
	invalid, err := ParseSource("bad-format.md", "---\ntype: playscript\nscript-format: random\n---\n# Bad\n", Meta{})
	if err != nil || len(invalid.Problems) != 1 || !strings.Contains(invalid.Problems[0].Msg, "script-format") {
		t.Fatalf("bad format: %v, %+v", err, invalid.Problems)
	}
	bad, err := ParseSource("bad.md", "---\ntype: screenplay\n---\n# Bad\n\n@MARA\n\n## INT. ROOM - DAY\n", Meta{})
	if err != nil || len(bad.Problems) != 1 || !strings.Contains(bad.Problems[0].Msg, "no dialogue") {
		t.Fatalf("missing dialogue: %v, %+v", err, bad.Problems)
	}
}
