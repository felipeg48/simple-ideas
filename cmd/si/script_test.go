package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
)

func TestScriptStarterBuildPath(t *testing.T) {
	for _, typ := range []string{"screenplay", "playscript", "play"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "story.md")
		var out, errout bytes.Buffer
		if code := run([]string{"new", path, "--type", typ}, &out, &errout); code != 0 {
			t.Fatalf("new %s: %d %s", typ, code, errout.String())
		}
		d, err := deck.Parse(path)
		if err != nil || len(d.Problems) != 0 || !printsAsSlides(d) {
			t.Fatalf("parse %s: %v, %+v", typ, err, d)
		}
		out.Reset()
		errout.Reset()
		build := filepath.Join(dir, "out")
		if code := run([]string{"build", path, "-o", build}, &out, &errout); code != 0 {
			t.Fatalf("build %s: %d %s", typ, code, errout.String())
		}
		h, err := os.ReadFile(filepath.Join(build, "story.html"))
		if err != nil || !strings.Contains(string(h), `class="si-script-turn"`) {
			t.Fatalf("html %s: %v", typ, err)
		}
	}
}
