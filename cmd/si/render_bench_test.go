package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Deck render cost per slide (issue #71): si check and si build of plain
// decks with no math, footnotes or alerts. Compare runs with benchstat.
//
//	go test ./cmd/si -run '^$' -bench 'PlainDeck' -count 6

func plainDeck(tb testing.TB, slides int) string {
	var d strings.Builder
	d.WriteString("---\ntitle: Bench\n---\n\n# Bench\n\nNotes: The title.\n")
	for i := 1; i < slides; i++ {
		fmt.Fprintf(&d, "\n---\n\n## Slide %d\n\n- point one with *emphasis* and `code`\n- point two with a [link](https://example.com)\n- point three\n\nSome paragraph text for slide %d.\n\nNotes: We talk about slide %d.\n", i, i, i)
	}
	path := filepath.Join(tb.TempDir(), "talk.md")
	if err := os.WriteFile(path, []byte(d.String()), 0o600); err != nil {
		tb.Fatal(err)
	}
	return path
}

func benchDeck(b *testing.B, cmd string, slides int) {
	path := plainDeck(b, slides)
	out := b.TempDir()
	args := []string{cmd, path}
	if cmd == "build" {
		args = []string{cmd, "-o", out, path}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if code := run(args, io.Discard, io.Discard); code != 0 {
			b.Fatalf("si %s: exit %d", cmd, code)
		}
	}
}

func BenchmarkCheckPlainDeck300(b *testing.B)  { benchDeck(b, "check", 300) }
func BenchmarkCheckPlainDeck1200(b *testing.B) { benchDeck(b, "check", 1200) }
func BenchmarkBuildPlainDeck300(b *testing.B)  { benchDeck(b, "build", 300) }
func BenchmarkBuildPlainDeck1200(b *testing.B) { benchDeck(b, "build", 1200) }
