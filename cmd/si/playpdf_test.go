package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPDFNeeds(t *testing.T) {
	dir := t.TempDir()
	deckMD := "---\ntitle: T\n---\n\n# One\n\n---\n\n# Two\n"
	for _, n := range []string{"a", "b", "c"} {
		os.WriteFile(filepath.Join(dir, n+".md"), []byte(deckMD), 0o644)
	}
	os.MkdirAll(filepath.Join(dir, "pdfs"), 0o755)
	old := time.Now().Add(-time.Hour)
	os.WriteFile(filepath.Join(dir, "pdfs", "a.pdf"), []byte("%PDF"), 0o644) // newer than a.md: fresh
	os.Chtimes(filepath.Join(dir, "a.md"), old, old)
	os.WriteFile(filepath.Join(dir, "pdfs", "b.pdf"), []byte("%PDF"), 0o644) // older than b.md: stale
	os.Chtimes(filepath.Join(dir, "pdfs", "b.pdf"), old, old)
	_, stale, fresh := pdfNeeds(dir)
	if fresh != 1 || len(stale) != 2 || stale[0].Name != "b" || stale[1].Name != "c" {
		names := []string{}
		for _, d := range stale {
			names = append(names, d.Name)
		}
		t.Fatalf("fresh %d, stale %v; want 1, [b c]", fresh, names)
	}
}

// An article and a guide's pages get an A4 PDF (issue #48).
func TestDocPDF(t *testing.T) {
	if findChrome() == "" || testing.Short() {
		t.Skip("needs Chrome")
	}
	dir, out := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(dir, "note.md"), []byte("---\ntype: article\ntitle: A note\n---\n\n# A note\n\nOne paragraph.\n"), 0o644)
	g := filepath.Join(dir, "guide")
	os.Mkdir(g, 0o755)
	os.WriteFile(filepath.Join(g, "_nav.md"), []byte("---\ntitle: G\n---\n\n- [Start](index.md)\n"), 0o644)
	os.WriteFile(filepath.Join(g, "index.md"), []byte("# Start\n\nText.\n"), 0o644)
	var log bytes.Buffer
	if code := run([]string{"build", filepath.Join(dir, "note.md"), "-o", out, "--pdf"}, &log, &log); code != exitOK {
		t.Fatal(log.String())
	}
	if code := run([]string{"build", g, "-o", filepath.Join(out, "g"), "--pdf"}, &log, &log); code != exitOK {
		t.Fatal(log.String())
	}
	for _, f := range []string{"pdfs/note.pdf", "g/pdfs/index.pdf"} {
		b, err := os.ReadFile(filepath.Join(out, f))
		if err != nil || !bytes.Contains(b, []byte("595.")) { // A4 is 595 × 842 points
			t.Errorf("%s: %v (A4: %v)", f, err, bytes.Contains(b, []byte("595.")))
		}
	}
}
