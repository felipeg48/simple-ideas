package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Books and long AsciiDoc documents (issue #87): si check and si build of
// generated inputs. ms/chapter is the cost per chapter or included part.
//
//	go test ./cmd/si -run '^$' -bench 'Book|AdocIncludes' -count 6
//
// SI_BENCH_OUT=<folder> go test ./cmd/si -run TestWriteBenchInputs writes the
// same inputs to a folder, to time another si binary on them.

// adocChapter is an AsciiDoc chapter of about 350 lines: eight sections with
// an anchor, prose, lists, a source block, a table, an admonition and a
// cross-reference to the chapter before.
func adocChapter(n int) string {
	var c strings.Builder
	fmt.Fprintf(&c, "[[ch%d]]\n= Chapter %d\n:author: A Writer\n\nThe chapter opens with a paragraph about topic %d.\n\n", n, n, n)
	for s := 1; s <= 8; s++ {
		fmt.Fprintf(&c, "[[ch%d-s%d]]\n== Section %d.%d\n\n", n, s, n, s)
		fmt.Fprintf(&c, "A paragraph with *strong* words, _emphasis_, `code` and a https://example.com/%d[link].\nIt goes on for a second line, and names ((term %d)) for the index.\n\n", s, s)
		fmt.Fprintf(&c, "Another paragraph: see <<ch%d-s%d>> and xref:ch%03d.adoc#ch%d-s1[the chapter before].\n\n", n, max(1, s-1), max(1, n-1), max(1, n-1))
		c.WriteString("* first point\n* second point with `code`\n** a nested point\n* third point\n\n")
		c.WriteString(". step one\n. step two\n. step three\n\n")
		fmt.Fprintf(&c, ".Listing %d\n[source,go]\n----\nfunc f%d() int {\n\treturn %d\n}\n----\n\n", s, s, s)
		fmt.Fprintf(&c, ".Table %d\n|===\n|Name |Value\n\n|alpha\n|%d\n\n|beta\n|%d\n|===\n\n", s, s, s*2)
		c.WriteString("NOTE: An admonition in one line.\n\n")
		c.WriteString("[quote, A Reader]\n____\nA quoted line.\n____\n\n")
	}
	return c.String()
}

// mdChapter is the same chapter in Markdown.
func mdChapter(n int) string {
	var c strings.Builder
	fmt.Fprintf(&c, "# Chapter %d\n\nThe chapter opens with a paragraph about topic %d.\n\n", n, n)
	for s := 1; s <= 8; s++ {
		fmt.Fprintf(&c, "## Section %d.%d\n\n", n, s)
		fmt.Fprintf(&c, "A paragraph with **strong** words, *emphasis*, `code` and a [link](https://example.com/%d).\nIt goes on for a second line, and names ((term %d)) for the index.\n\n", s, s)
		fmt.Fprintf(&c, "Another paragraph: see [the chapter before](ch%03d.md).\n\n", max(1, n-1))
		c.WriteString("- first point\n- second point with `code`\n  - a nested point\n- third point\n\n")
		c.WriteString("1. step one\n2. step two\n3. step three\n\n")
		fmt.Fprintf(&c, "```go\nfunc f%d() int {\n\treturn %d\n}\n```\n\n", s, s)
		fmt.Fprintf(&c, "| Name | Value |\n|---|---|\n| alpha | %d |\n| beta | %d |\n\n", s, s*2)
		c.WriteString("> [!NOTE]\n> An admonition in one line.\n\n")
		c.WriteString("> A quoted line.\n\n")
	}
	return c.String()
}

// richChapter is a Markdown chapter with math, footnotes and alerts.
func richChapter(n int) string {
	var c strings.Builder
	fmt.Fprintf(&c, "# Chapter %d\n\n", n)
	for s := 1; s <= 8; s++ {
		fmt.Fprintf(&c, "## Section %d.%d\n\nEnergy is $E = mc^%d$ and the sum follows.[^n%d]\n\n$$\n\\sum_{i=1}^{%d} i = \\frac{n(n+1)}{2}\n$$\n\n", n, s, s, s, s)
		fmt.Fprintf(&c, "> [!TIP]\n> A tip for section %d.\n\n> [!WARNING]\n> A warning for section %d.\n\n", s, s)
		fmt.Fprintf(&c, "A paragraph with *some* words and `code`.\n\n[^n%d]: The note of section %d.\n\n", s, s)
	}
	return c.String()
}

// writeBook writes a book of n chapters to dir.
func writeBook(tb testing.TB, dir, ext string, n int, chapter func(int) string) {
	os.MkdirAll(dir, 0o700)
	nav := "---\ntype: book\ntitle: The Long Book\n---\n\n"
	for i := 1; i <= n; i++ {
		name := fmt.Sprintf("ch%03d.%s", i, ext)
		nav += fmt.Sprintf("- [Chapter %d](%s)\n", i, name)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(chapter(i)), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
	os.WriteFile(filepath.Join(dir, "_nav.md"), []byte(nav), 0o600)
}

// writeAdocIncludes writes an article of n parts included with leveloffset.
func writeAdocIncludes(tb testing.TB, dir string, n int) string {
	os.MkdirAll(filepath.Join(dir, "parts"), 0o700)
	main := "= The Long Article\n:type: article\n\nAn opening paragraph.\n\n"
	for i := 1; i <= n; i++ {
		main += fmt.Sprintf("include::parts/ch%03d.adoc[leveloffset=+1]\n\n", i)
		body := strings.ReplaceAll(adocChapter(i), fmt.Sprintf("xref:ch%03d.adoc#", max(1, i-1)), "xref:")
		if err := os.WriteFile(filepath.Join(dir, "parts", fmt.Sprintf("ch%03d.adoc", i)), []byte(body), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
	path := filepath.Join(dir, "article.adoc")
	os.WriteFile(path, []byte(main), 0o600)
	return path
}

func benchRun(b *testing.B, cmd, target string, chapters int) {
	out := b.TempDir()
	args := []string{cmd, target}
	if cmd == "build" {
		args = []string{cmd, "-o", out, "--force", target}
	}
	if code := run(args, io.Discard, os.Stderr); code != 0 {
		b.Fatalf("si %s: exit %d", cmd, code)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		run(args, io.Discard, io.Discard)
	}
	b.ReportMetric(float64(b.Elapsed().Microseconds())/1000/float64(b.N)/float64(chapters), "ms/chapter")
}

func benchBook(b *testing.B, cmd, ext string, n int, chapter func(int) string) {
	dir := filepath.Join(b.TempDir(), "book")
	writeBook(b, dir, ext, n, chapter)
	benchRun(b, cmd, dir, n)
}

func BenchmarkCheckAdocBook200(b *testing.B) { benchBook(b, "check", "adoc", 200, adocChapter) }
func BenchmarkBuildAdocBook200(b *testing.B) { benchBook(b, "build", "adoc", 200, adocChapter) }
func BenchmarkCheckMdBook200(b *testing.B)   { benchBook(b, "check", "md", 200, mdChapter) }
func BenchmarkCheckRichBook40(b *testing.B)  { benchBook(b, "check", "md", 40, richChapter) }
func BenchmarkBuildRichBook40(b *testing.B)  { benchBook(b, "build", "md", 40, richChapter) }

func BenchmarkCheckAdocIncludes200(b *testing.B) {
	benchRun(b, "check", writeAdocIncludes(b, b.TempDir(), 200), 200)
}

// TestWriteBenchInputs writes the benchmarks' inputs to $SI_BENCH_OUT.
func TestWriteBenchInputs(t *testing.T) {
	out := os.Getenv("SI_BENCH_OUT")
	if out == "" {
		t.Skip("SI_BENCH_OUT is not set")
	}
	writeBook(t, filepath.Join(out, "adocbook"), "adoc", 200, adocChapter)
	writeBook(t, filepath.Join(out, "mdbook"), "md", 200, mdChapter)
	writeBook(t, filepath.Join(out, "richbook"), "md", 40, richChapter)
	writeAdocIncludes(t, filepath.Join(out, "adocinc"), 200)
	for _, n := range []int{300, 1200} {
		src, _ := os.ReadFile(plainDeck(t, n))
		os.MkdirAll(filepath.Join(out, fmt.Sprint("deck", n)), 0o700)
		os.WriteFile(filepath.Join(out, fmt.Sprint("deck", n), "talk.md"), src, 0o600)
	}
}
