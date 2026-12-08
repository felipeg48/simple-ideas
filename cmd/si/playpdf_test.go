package main

import (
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
