package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// nativeBenchWorkspace writes a 40-slide deck and a 30-chapter book.
func nativeBenchWorkspace(tb testing.TB) string {
	root := tb.TempDir()
	var d strings.Builder
	d.WriteString("---\ntitle: Forty slides\n---\n\n# Forty slides\n\nNotes: The title.\n")
	for i := 1; i < 40; i++ {
		fmt.Fprintf(&d, "\n---\n\n## Slide %d\n\n- First point of slide %d\n- Second point\n- Third point\n\n```go\nfunc f%d() int { return %d }\n```\n\n![Picture](img/p%d.svg)\n\nNotes: What slide %d says.\n", i, i, i, i, i%5, i)
	}
	os.MkdirAll(filepath.Join(root, "img"), 0o700)
	for i := 0; i < 5; i++ {
		os.WriteFile(filepath.Join(root, "img", fmt.Sprintf("p%d.svg", i)), []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="%d"/></svg>`, i+1)), 0o600)
	}
	os.WriteFile(filepath.Join(root, "talk.md"), []byte(d.String()), 0o600)
	book := filepath.Join(root, "book")
	os.Mkdir(book, 0o700)
	nav := "---\ntype: book\ntitle: The Long Book\n---\n\n"
	for i := 1; i <= 30; i++ {
		name := fmt.Sprintf("ch%02d.md", i)
		nav += fmt.Sprintf("- [Chapter %d](%s)\n", i, name)
		var c strings.Builder
		fmt.Fprintf(&c, "# Chapter %d\n\n", i)
		for s := 1; s <= 6; s++ {
			fmt.Fprintf(&c, "## Section %d.%d\n\nA paragraph of chapter %d, section %d, with *some* words and `code`.\n\n```python\ndef f():\n    return %d\n```\n\n", i, s, i, s, s)
		}
		os.WriteFile(filepath.Join(book, name), []byte(c.String()), 0o600)
	}
	os.WriteFile(filepath.Join(book, "_nav.md"), []byte(nav), 0o600)
	return root
}

func benchPreview(b *testing.B, path string, warm bool) {
	root := nativeBenchWorkspace(b)
	tool := nativePreviewTool(root)
	req := func(i int) json.RawMessage {
		return json.RawMessage(fmt.Sprintf(`{"protocol_version":1,"path":%q,"request_id":"r%d"}`, path, i))
	}
	if warm {
		tool.CallContext(context.Background(), req(0))
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if !warm {
			b.StopTimer()
			removeNativeBundles()
			tool = nativePreviewTool(root)
			b.StartTimer()
		}
		res, _ := tool.CallContext(context.Background(), req(i+1))
		if res.Structured.(map[string]any)["ok"] != true {
			b.Fatalf("%v", res.Structured.(map[string]any)["error"])
		}
	}
}

func BenchmarkNativePreviewDeckCold(b *testing.B) { benchPreview(b, "talk.md", false) }
func BenchmarkNativePreviewDeckWarm(b *testing.B) { benchPreview(b, "talk.md", true) }
func BenchmarkNativePreviewBookCold(b *testing.B) { benchPreview(b, "book/ch05.md", false) }
func BenchmarkNativePreviewBookWarm(b *testing.B) { benchPreview(b, "book/ch05.md", true) }

// The app's real cost before the session: a new si mcp process per preview
// (one line in, stdin closed), against one long-lived process answering
// request after request over the same pipe.
func benchProcess(b *testing.B, path string, warm bool) {
	root := nativeBenchWorkspace(b)
	req := func(i int) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"si_native_preview","arguments":{"protocol_version":1,"path":%q,"request_id":"r%d"}}}`+"\n", i, path, i)
	}
	start := func() (*exec.Cmd, io.WriteCloser, *bufio.Reader) {
		cmd := exec.Command(os.Args[0], "-test.run=^$")
		cmd.Env = append(os.Environ(), "SI_TEST_EXEC=mcp\x1f"+root)
		in, _ := cmd.StdinPipe()
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			b.Fatal(err)
		}
		return cmd, in, bufio.NewReaderSize(out, 1<<20)
	}
	ask := func(in io.Writer, out *bufio.Reader, i int) {
		io.WriteString(in, req(i))
		line, err := out.ReadBytes('\n')
		if err != nil || !strings.Contains(string(line), `"ok":true`) {
			b.Fatalf("%v %.300s", err, line)
		}
	}
	if warm {
		cmd, in, out := start()
		ask(in, out, 0)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ask(in, out, i+1)
		}
		b.StopTimer()
		in.Close()
		cmd.Wait()
		return
	}
	for i := 0; i < b.N; i++ {
		cmd, in, out := start()
		ask(in, out, i)
		in.Close()
		cmd.Wait()
	}
}

func BenchmarkNativeProcessDeckCold(b *testing.B) { benchProcess(b, "talk.md", false) }
func BenchmarkNativeProcessDeckWarm(b *testing.B) { benchProcess(b, "talk.md", true) }
func BenchmarkNativeProcessBookCold(b *testing.B) { benchProcess(b, "book/ch05.md", false) }
func BenchmarkNativeProcessBookWarm(b *testing.B) { benchProcess(b, "book/ch05.md", true) }
