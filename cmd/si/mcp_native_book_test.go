package main

// Issue #87: a chapter preview renders the whole book again only when a file
// the book reads changed.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/felipeg48/simple-ideas/internal/studio"
)

// nativeBookChange is one change to the workspace between two previews of
// book/ch002.md; whole: the book reads it, so every page is rendered again.
type nativeBookChange struct {
	name  string
	whole bool
	do    func(tb testing.TB, root string, tool func(path string, source *string))
}

var nativeBookChanges = []nativeBookChange{
	{"nothing", false, func(testing.TB, string, func(string, *string)) {}},
	{"unrelated article saved", false, func(tb testing.TB, root string, _ func(string, *string)) {
		writeLater(tb, filepath.Join(root, "small.md"), "# Small\n\nSaved.\n\nNotes: One slide.\n")
	}},
	{"deck preview with an edited buffer", false, func(_ testing.TB, _ string, tool func(string, *string)) {
		s := "# Small\n\nEdited in the editor.\n\nNotes: One slide.\n"
		tool("small.md", &s)
	}},
	{"new .txt at the root", false, func(tb testing.TB, root string, _ func(string, *string)) {
		writeLater(tb, filepath.Join(root, "todo.txt"), "later\n")
	}},
	{"new .md in the book folder", false, func(tb testing.TB, root string, _ func(string, *string)) {
		writeLater(tb, filepath.Join(root, "book", "scratch.md"), "# Scratch\n\nNot in the book.\n")
	}},
	{"first .DS_Store", false, func(tb testing.TB, root string, _ func(string, *string)) {
		writeLater(tb, filepath.Join(root, ".DS_Store"), "x")
		writeLater(tb, filepath.Join(root, "book", ".DS_Store"), "x")
	}},
	{"another chapter saved", false, func(tb testing.TB, root string, _ func(string, *string)) {
		writeLater(tb, filepath.Join(root, "book", "ch001.md"), "# Chapter 1\n\nSaved again.\n")
	}},
	{"si.conf", true, func(tb testing.TB, root string, _ func(string, *string)) {
		writeLater(tb, filepath.Join(root, "si.conf"), "theme: paper\n")
	}},
	{"a picture a chapter names, outside the book folder", true, func(tb testing.TB, root string, _ func(string, *string)) {
		writeLater(tb, filepath.Join(root, "shared-dot.svg"), `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="4"/></svg>`)
	}},
	{"the nav", true, func(tb testing.TB, root string, _ func(string, *string)) {
		nav, _ := os.ReadFile(filepath.Join(root, "book", "_nav.md"))
		writeLater(tb, filepath.Join(root, "book", "_nav.md"), string(nav)+"\n")
	}},
}

// writeLater writes a file with a time of its own, so the session sees the
// change whatever the file system's clock step.
func writeLater(tb testing.TB, path, body string) {
	tb.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		tb.Fatal(err)
	}
	writeLaterN++
	at := time.Now().Add(time.Duration(writeLaterN) * time.Second)
	os.Chtimes(path, at, at)
}

var writeLaterN int

// nativeBookSetup answers a workspace with a book of chapters chapters whose
// second chapter names a picture outside the book folder, a preview call,
// and the count of book pages rendered so far.
func nativeBookSetup(tb testing.TB, chapters int) (root string, call func(path string, source *string), renders func() int) {
	root = nativePerfWorkspace(tb, 1, chapters)
	ch := filepath.Join(root, "book", "ch002.md")
	src, _ := os.ReadFile(ch)
	os.WriteFile(ch, append(src, "\n![A dot](../shared-dot.svg)\n"...), 0o600)
	os.WriteFile(filepath.Join(root, "shared-dot.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="2"/></svg>`), 0o600)
	tool := nativePreviewTool(root)
	n := 0
	call = func(path string, source *string) {
		n++
		a := map[string]any{"protocol_version": 3, "path": path, "request_id": fmt.Sprint(n)}
		if source != nil {
			a["source"] = *source
		}
		raw, _ := json.Marshal(a)
		if res, _ := tool.CallContext(context.Background(), raw); res.Structured.(map[string]any)["ok"] != true {
			tb.Fatalf("%s: %v", path, res.Structured.(map[string]any)["error"])
		}
	}
	ws, err := studio.OpenWorkspace(root)
	if err != nil {
		tb.Fatal(err)
	}
	renders = func() int {
		s, err := nativeSessionFor(ws.Root)
		if err != nil {
			tb.Fatal(err)
		}
		return s.guideCache(filepath.Join(s.snap(), "book")).Renders()
	}
	return root, call, renders
}

func TestNativeBookPageCacheUnrelatedChanges(t *testing.T) {
	defer removeNativeBundles()
	const chapters = 12
	root, call, renders := nativeBookSetup(t, chapters)
	call("book/ch002.md", nil)
	if got := renders(); got != chapters {
		t.Fatalf("first preview rendered %d pages, want %d", got, chapters)
	}
	for _, c := range nativeBookChanges {
		c.do(t, root, call)
		before := renders()
		call("book/ch002.md", nil)
		got := renders() - before
		switch {
		case c.whole && got != chapters:
			t.Errorf("after %s: %d pages rendered, want the whole book (%d)", c.name, got, chapters)
		case !c.whole && c.name == "another chapter saved" && got != 2:
			t.Errorf("after %s: %d pages rendered, want 2", c.name, got)
		case !c.whole && c.name != "another chapter saved" && got != 1:
			t.Errorf("after %s: %d pages rendered, want 1 (the chapter asked for)", c.name, got)
		}
	}
}

// BenchmarkNativeBookPageAfterChange: a chapter of a 200-chapter book
// previewed after each kind of change elsewhere (issue #87: < 50 ms unless
// the book reads the file).
func BenchmarkNativeBookPageAfterChange(b *testing.B) {
	defer removeNativeBundles()
	root, call, _ := nativeBookSetup(b, 200)
	call("book/ch002.md", nil)
	for _, c := range nativeBookChanges {
		b.Run(c.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				c.do(b, root, call)
				b.StartTimer()
				call("book/ch002.md", nil)
			}
		})
	}
}

// BenchmarkNativeCancelEarly: a cancel 1 to 20 ms into a 3,000-slide
// preview, while its references are read and it is parsed (issue #87: the
// answer in < 20 ms at any moment). max-ms is the slowest answer.
func BenchmarkNativeCancelEarly(b *testing.B) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(b, 3000, 0)
	tool := nativePreviewTool(root)
	src, _ := os.ReadFile(filepath.Join(root, "big.md"))
	req := func(id, text string) json.RawMessage {
		r, _ := json.Marshal(map[string]any{"protocol_version": 1, "path": "big.md", "request_id": id, "source": text})
		return r
	}
	tool.CallContext(context.Background(), req("warm", string(src)))
	var worst time.Duration
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, at := range []int{1, 2, 3, 5, 8, 10, 15, 20} {
			raw := req(fmt.Sprint("c", i, "-", at), fmt.Sprintf("%s\nEdit %d %d.\n", src, i, at))
			ctx, cancel := context.WithCancel(context.Background())
			returned := make(chan time.Time, 1)
			go func() {
				tool.CallContext(ctx, raw)
				returned <- time.Now()
			}()
			time.Sleep(time.Duration(at) * time.Millisecond)
			t0 := time.Now()
			cancel()
			worst = max(worst, (<-returned).Sub(t0))
		}
	}
	b.StopTimer()
	b.ReportMetric(float64(worst.Microseconds())/1000, "max-ms")
}
