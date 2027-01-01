package deck

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A parse whose context is done stops with the context's error; one whose
// context lives answers what Parse answers (issue #87).
func TestParseContext(t *testing.T) {
	p := filepath.Join(t.TempDir(), "talk.md")
	os.WriteFile(p, []byte("# Talk\n"+strings.Repeat("\n---\n\n## Slide\n\n- a point\n\nNotes: Said.\n", 50)), 0o600)
	ctx, cancel := context.WithCancel(context.Background())
	d, err := ParseContext(ctx, p)
	if err != nil || len(d.Slides) != 51 {
		t.Fatalf("live context: %v, %d slides", err, len(d.Slides))
	}
	if plain, _ := Parse(p); len(plain.Slides) != len(d.Slides) || plain.Slides[50].Notes != d.Slides[50].Notes {
		t.Error("ParseContext and Parse differ")
	}
	cancel()
	if d, err := ParseContext(ctx, p); err != context.Canceled || d != nil {
		t.Errorf("done context: %v, %v", d, err)
	}
}
