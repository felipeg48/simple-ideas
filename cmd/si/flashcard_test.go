package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFlashcardCommand(t *testing.T) {
	dir := t.TempDir()
	talk := filepath.Join(dir, "talk.md")
	os.WriteFile(talk, []byte("---\ntitle: Retries\n---\n\n# Retries\n\nPoints:\n- why\n\n---\n\n## The ==rule==\n\nx\n\nPoints:\n- once\n\n---\n\n## The ==rule==\n\n<!-- step -->\ny\n\nPoints:\n- same key\n\n---\n\n## No points\n"), 0o644)
	run := func(args ...string) (string, int) {
		var out, errb bytes.Buffer
		code := run(args, &out, &errb)
		return out.String() + errb.String(), code
	}
	if out, code := run("flashcard", "from", talk); code != 0 || !strings.Contains(out, "2 cards drafted") {
		t.Fatalf("from: %d %s", code, out)
	}
	cards, _ := os.ReadFile(filepath.Join(dir, "talk.cards.md"))
	if s := string(cards); !strings.Contains(s, "type: flashcard") || !strings.Contains(s, "## The rule\n?\n- once\n- same key\n") {
		t.Errorf("drafted:\n%s", s)
	}
	if out, code := run("flashcard", "from", talk); code == 0 || !strings.Contains(out, "exists") {
		t.Errorf("from over a file: %d %s", code, out)
	}
	src := filepath.Join(dir, "talk.cards.md")
	if out, code := run("flashcard", "export", src); code != 0 || !strings.Contains(out, "2 cards for Anki") {
		t.Fatalf("export: %d %s", code, out)
	}
	if out, code := run("flashcard", "import", filepath.Join(dir, "talk.cards.anki.txt"), "-o", filepath.Join(dir, "back.md"), "--title", "Back"); code != 0 {
		t.Fatalf("import: %d %s", code, out)
	}
	back, _ := os.ReadFile(filepath.Join(dir, "back.md"))
	if !strings.Contains(string(back), "title: Back") || !strings.Contains(string(back), "## The rule\n?\n- once\n- same key") {
		t.Errorf("imported:\n%s", back)
	}
	if out, code := run("flashcard", "export", talk); code == 0 || !strings.Contains(out, "not a flash card page") {
		t.Errorf("export of a deck: %d %s", code, out)
	}
}
