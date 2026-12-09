package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestFirstClickAfterVisibleStepZero(t *testing.T) {
	for _, tc := range []struct {
		name, body, notes string
		warn              bool
	}{
		{"code window early", "```go window=mac id=sample\nfirst()\n```\n```go window=mac id=sample\nsecond()\n```", "[CLICK] The first block is visible.", true},
		{"code window narrated", "```go window=mac id=sample\nfirst()\n```\n```go window=mac id=sample\nsecond()\n```", "The first block is visible. [CLICK] The second arrives.", false},
		{"stage early", "```stage\nA --> B\nstep A\n```", "[CLICK] Start at A.", true},
		{"hidden list", "<!-- steps -->\n- First\n- Second", "[CLICK] First appears. [CLICK] Second appears.", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "talk.md")
			src := "# Talk\n\n---\n\n## State\n\n" + tc.body + "\n\nNotes: " + tc.notes + "\n"
			if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			d, err := deck.Parse(p)
			if err != nil {
				t.Fatal(err)
			}
			r := Deck(d, Options{})
			found := false
			for _, w := range r.Warnings {
				found = found || strings.Contains(w.Msg, "before narration of the visible step 0")
			}
			if found != tc.warn || len(r.Problems) > 0 {
				t.Fatalf("problems=%v warnings=%v", r.Problems, r.Warnings)
			}
		})
	}
}
