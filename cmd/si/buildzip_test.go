package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

// TestIncrementalBuild: a second build skips an unchanged guide, a changed
// file builds it again, --force builds everything.
func TestIncrementalBuild(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	g := filepath.Join(src, "handbook")
	os.MkdirAll(g, 0o755)
	os.WriteFile(filepath.Join(src, "talk.md"), []byte("---\ntitle: Talk\n---\n\n# Hello\n"), 0o644)
	os.WriteFile(filepath.Join(g, "_nav.md"), []byte("---\ntitle: Handbook\n---\n\n- [Start](start.md)\n"), 0o644)
	os.WriteFile(filepath.Join(g, "start.md"), []byte("---\ntitle: Start\n---\n\n# Start\n\nOne.\n"), 0o644)
	out := filepath.Join(root, "out")
	build := func(args ...string) string {
		var stdout, stderr bytes.Buffer
		if code := run(append([]string{"build", "-o", out, src}, args...), &stdout, &stderr); code != 0 {
			t.Fatalf("build %v: %d\n%s%s", args, code, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
	if first := build(); strings.Contains(first, "unchanged") {
		t.Fatalf("a first build skips nothing:\n%s", first)
	}
	if second := build(); !strings.Contains(second, "handbook/") || !strings.Contains(second, "unchanged") {
		t.Errorf("a second build skips the unchanged guide:\n%s", second)
	}
	time.Sleep(10 * time.Millisecond)
	os.WriteFile(filepath.Join(g, "start.md"), []byte("---\ntitle: Start\n---\n\n# Start\n\nTwo.\n"), 0o644)
	if third := build(); strings.Contains(third, "unchanged") {
		t.Errorf("a changed page builds its guide again:\n%s", third)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "handbook", "start.html")); !strings.Contains(string(b), "Two.") {
		t.Error("the rebuilt page has the change")
	}
	if forced := build("--force"); strings.Contains(forced, "unchanged") {
		t.Errorf("--force builds everything:\n%s", forced)
	}
	if !strings.Contains(buildFlags([]string{"build", "-o", "x", "--zip", "--pdf", "src"}), "--pdf") || strings.Contains(buildFlags([]string{"--zip", "--force"}), "zip") {
		t.Error("buildFlags keeps what changes the output, drops -o, --zip and --force")
	}
}
