package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBuildZip(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "decks")
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "talk.md"), []byte("---\ntitle: Talk\n---\n\n# Hello\n\nNotes: Hi.\n"), 0o644)
	out := filepath.Join(root, "dist")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"build", "-o", out, "--zip", src}, &stdout, &stderr); code != 0 {
		t.Fatalf("build --zip: %d\n%s", code, stderr.String())
	}
	zr, err := zip.OpenReader(filepath.Join(root, "decks.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	have := map[string]bool{}
	for _, f := range zr.File {
		have[f.Name] = true
	}
	if !have["index.html"] || !have["talk.html"] {
		t.Errorf("decks.zip holds %v", have)
	}
}

func TestDistZip(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "decks")
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "talk.md"), []byte("---\ntitle: Talk\n---\n\n# Hello\n\nNotes: Hi.\n"), 0o644)
	out := filepath.Join(root, "dist")
	var stdout, stderr bytes.Buffer
	t.Setenv("PATH", "") // no ffmpeg: the voice is skipped with a warning, the build still succeeds
	if code := run([]string{"dist", "-o", out, "--zip", src}, &stdout, &stderr); code != 0 {
		t.Fatalf("dist --zip: %d\n%s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(out, "talk.html")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(root, "dist-zip", "decks.zip")); err != nil {
		t.Error(err)
	}
}
