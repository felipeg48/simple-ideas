package deck

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestMalformedMinuteCueWarns(t *testing.T) {
	dir := write(t, map[string]string{"talk.md": `---
speakers: Ana, Ben
---
# Timing

Notes[Ana]: (~1 min) The cue has a tilde.
Notes[Ben]: (1.5 min) This cue counts.

---

## Range

Notes[Ana]: (1-2 min) This cue is a range.

---

## Aside

Notes[Ana]: (smiling) This is an aside, not a time cue.
`})
	d, err := Parse(filepath.Join(dir, "talk.md"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Minutes() != 1.5 || len(d.Warnings) != 2 {
		t.Fatalf("minutes=%v warnings=%v", d.Minutes(), d.Warnings)
	}
	for _, w := range d.Warnings {
		if !strings.Contains(w.Msg, "cannot be summed") || !strings.Contains(w.Msg, "Notes[Ana]") {
			t.Errorf("warning: %s", w.Msg)
		}
	}
}
