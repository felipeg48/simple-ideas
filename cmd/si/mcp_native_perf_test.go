package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// nativePerfWorkspace writes a deck of n slides (big.md), a one-slide deck
// (small.md) and a book of chapters chapters (book/).
func nativePerfWorkspace(tb testing.TB, n, chapters int) string {
	root := tb.TempDir()
	var d strings.Builder
	d.WriteString("---\ntitle: Big\n---\n\n# Big\n")
	for i := 1; i < n; i++ {
		fmt.Fprintf(&d, "\n---\n\n## Slide %d\n\n- First point %d\n- Second\n\n```go\nfunc f%d() int { return %d }\n```\n\nNotes: Slide %d.\n", i, i, i, i, i)
	}
	files := map[string]string{"big.md": d.String(), "small.md": "# Small\n\nNotes: One slide.\n"}
	nav := "---\ntype: book\ntitle: The Long Book\n---\n\n- Part I\n"
	for i := 1; i <= chapters; i++ {
		name := fmt.Sprintf("ch%03d.md", i)
		nav += fmt.Sprintf("  - [Chapter %d](%s)\n", i, name)
		var c strings.Builder
		fmt.Fprintf(&c, "# Chapter %d\n\n", i)
		for s := 1; s <= 6; s++ {
			fmt.Fprintf(&c, "## Section %d.%d\n\nA paragraph of chapter %d, section %d, with *some* words, ((term %d)) and `code`; see [](ch%03d.md).\n\n```python\ndef f():\n    return %d\n```\n\n", i, s, i, s, s, max(1, i-1), s)
		}
		files["book/"+name] = c.String()
	}
	if chapters > 0 {
		files["book/_nav.md"] = nav
	}
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
	return root
}

// Renders share no lock and no working folder (issue #80): an outline of one
// deck answers while a preview of a 3,000-slide deck is still rendering.
func TestNativeOutlineDuringPreview(t *testing.T) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(t, 3000, 0)
	preview, outline := nativePreviewTool(root), nativeOutlineTool(root)
	var done atomic.Bool
	finished := make(chan map[string]any, 1)
	go func() {
		res, _ := preview.CallContext(context.Background(), json.RawMessage(`{"protocol_version":1,"path":"big.md","request_id":"big"}`))
		done.Store(true)
		finished <- res.Structured.(map[string]any)
	}()
	var during []time.Duration
	for !done.Load() {
		t0 := time.Now()
		res, _ := outline.CallContext(context.Background(), json.RawMessage(fmt.Sprintf(`{"protocol_version":1,"path":"small.md","request_id":"o%d"}`, len(during))))
		if !done.Load() {
			during = append(during, time.Since(t0))
		}
		if res.Structured.(map[string]any)["ok"] != true {
			t.Fatalf("outline: %v", res.Structured.(map[string]any)["error"])
		}
	}
	if got := <-finished; got["ok"] != true {
		t.Fatalf("preview: %v", got["error"])
	}
	if len(during) == 0 {
		t.Fatal("no outline answered while the preview rendered: they share a lock")
	}
	slices.Sort(during)
	t.Logf("%d outlines during the preview, p95 %v", len(during), during[len(during)*95/100])
}

// A cancelled preview stops rendering (issue #80): the call returns soon
// after the cancel, and the next preview of the document starts at once.
func TestNativePreviewCancelStopsRender(t *testing.T) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(t, 3000, 0)
	tool := nativePreviewTool(root)
	req := func(id, text string) json.RawMessage {
		b, _ := json.Marshal(map[string]any{"protocol_version": 1, "path": "big.md", "request_id": id, "source": text})
		return b
	}
	src, _ := os.ReadFile(filepath.Join(root, "big.md"))
	tool.CallContext(context.Background(), req("warm", string(src))) // the snapshot walk is behind us
	full := time.Now()
	tool.CallContext(context.Background(), req("full", string(src)+"\nMore.\n"))
	whole := time.Since(full)
	ctx, cancel := context.WithCancel(context.Background())
	returned := make(chan time.Time, 1)
	var code string
	go func() {
		res, _ := tool.CallContext(ctx, req("c", string(src)+"\nMore, again.\n"))
		code = nativeCode(res.Structured.(map[string]any))
		returned <- time.Now()
	}()
	time.Sleep(whole / 3)
	t0 := time.Now()
	cancel()
	stop := (<-returned).Sub(t0)
	if code != "cancelled" {
		t.Fatalf("cancelled preview answered %q", code)
	}
	t.Logf("a full preview %v; a cancel stopped the render in %v", whole, stop)
	if stop > whole/2 {
		t.Errorf("a cancel %v into a %v render returned after %v: the render ran on", whole/3, whole, stop)
	}
}

// BenchmarkNativeOutlineDuringPreview: outline latencies of a one-slide deck
// while 3,000-slide previews run back to back (issue #80: p95 < 20 ms).
func BenchmarkNativeOutlineDuringPreview(b *testing.B) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(b, 3000, 0)
	preview, outline := nativePreviewTool(root), nativeOutlineTool(root)
	preview.CallContext(context.Background(), json.RawMessage(`{"protocol_version":1,"path":"big.md","request_id":"warm"}`))
	stop := make(chan struct{})
	go func() {
		for i := 0; ; i++ {
			select {
			case <-stop:
				return
			default:
			}
			preview.CallContext(context.Background(), json.RawMessage(fmt.Sprintf(`{"protocol_version":1,"path":"big.md","request_id":"p%d"}`, i)))
		}
	}()
	time.Sleep(20 * time.Millisecond)
	var lat []time.Duration
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		t0 := time.Now()
		outline.CallContext(context.Background(), json.RawMessage(fmt.Sprintf(`{"protocol_version":1,"path":"small.md","request_id":"o%d"}`, i)))
		lat = append(lat, time.Since(t0))
	}
	b.StopTimer()
	close(stop)
	time.Sleep(200 * time.Millisecond) // the last preview ends before the clean-up
	slices.Sort(lat)
	b.ReportMetric(float64(lat[len(lat)*95/100].Microseconds())/1000, "p95-ms")
}

// BenchmarkNativeCancel: from a cancel 50 ms into a 3,000-slide preview to
// the moment that request has stopped and let go of the snapshot, when the
// next preview of the document starts (issue #80: < 20 ms).
func BenchmarkNativeCancel(b *testing.B) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(b, 3000, 0)
	tool := nativePreviewTool(root)
	src, _ := os.ReadFile(filepath.Join(root, "big.md"))
	req := func(id, text string) json.RawMessage {
		r, _ := json.Marshal(map[string]any{"protocol_version": 1, "path": "big.md", "request_id": id, "source": text})
		return r
	}
	tool.CallContext(context.Background(), req("warm", string(src)))
	var stops []time.Duration
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		returned := make(chan time.Time, 1)
		go func() {
			tool.CallContext(ctx, req(fmt.Sprint("c", i), fmt.Sprintf("%s\nEdit %d.\n", src, i)))
			returned <- time.Now()
		}()
		time.Sleep(50 * time.Millisecond)
		t0 := time.Now()
		cancel()
		stops = append(stops, (<-returned).Sub(t0))
	}
	b.StopTimer()
	slices.Sort(stops)
	b.ReportMetric(float64(stops[len(stops)*95/100].Microseconds())/1000, "p95-ms")
	b.ReportMetric(float64(stops[len(stops)-1].Microseconds())/1000, "max-ms")
}

// BenchmarkNativeBookPageEdit: a chapter of a 200-chapter book previewed
// after each edit (issue #81: < 50 ms warm).
func BenchmarkNativeBookPageEdit(b *testing.B) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(b, 1, 200)
	tool := nativePreviewTool(root)
	src, _ := os.ReadFile(filepath.Join(root, "book", "ch100.md"))
	req := func(i int) json.RawMessage {
		r, _ := json.Marshal(map[string]any{"protocol_version": 3, "path": "book/ch100.md", "request_id": fmt.Sprint(i),
			"source": strings.Replace(string(src), "A paragraph", fmt.Sprintf("Edit %d, a paragraph", i), 1)})
		return r
	}
	if res, _ := tool.CallContext(context.Background(), req(-1)); res.Structured.(map[string]any)["ok"] != true {
		b.Fatal(res.Structured.(map[string]any)["error"])
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if res, _ := tool.CallContext(context.Background(), req(i)); res.Structured.(map[string]any)["ok"] != true {
			b.Fatal(res.Structured.(map[string]any)["error"])
		}
	}
	b.StopTimer() // not the clean-up
}

// BenchmarkNativePreviewManyFiles: a one-slide deck beside 20,000 small
// files and a node_modules folder, warm (issue #81: no walk per preview).
func BenchmarkNativePreviewManyFiles(b *testing.B) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(b, 1, 0)
	for d := 0; d < 100; d++ {
		dir := filepath.Join(root, "data", fmt.Sprint(d))
		os.MkdirAll(dir, 0o700)
		for f := 0; f < 200; f++ {
			os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%d.txt", f)), []byte("x"), 0o600)
		}
	}
	os.MkdirAll(filepath.Join(root, "node_modules", "pkg"), 0o700)
	os.WriteFile(filepath.Join(root, "node_modules", "pkg", "index.js"), []byte("x"), 0o600)
	tool := nativePreviewTool(root)
	t0 := time.Now()
	tool.CallContext(context.Background(), json.RawMessage(`{"protocol_version":1,"path":"small.md","request_id":"first"}`))
	b.ReportMetric(float64(time.Since(t0).Milliseconds()), "first-ms")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tool.CallContext(context.Background(), json.RawMessage(fmt.Sprintf(`{"protocol_version":1,"path":"small.md","request_id":"r%d"}`, i)))
	}
	b.StopTimer() // not the clean-up
}

// A media version no kept bundle links is removed from media_dir (issue
// #81); one another document's bundle still links stays.
func TestNativeSessionMediaVersions(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"a.md": "---\ntype: article\n---\n\n# A\n\n![Clip](clip.mp4)\n", "b.md": "---\ntype: article\n---\n\n# B\n\n![Clip](clip.mp4)\n", "clip.mp4": "\x00first"})
	tool := nativePreviewTool(root)
	media := func(got map[string]any) (string, string) {
		if got["ok"] != true {
			t.Fatalf("%v", got["error"])
		}
		b := got["bundle"].(map[string]any)
		for _, f := range b["files"].([]map[string]any) {
			if f["path"] == "clip.mp4" {
				return f["media"].(string), b["media_dir"].(string)
			}
		}
		t.Fatal("no media")
		return "", ""
	}
	first, dir := media(nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "a.md", "request_id": "1"}))
	bShared, _ := media(nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "b.md", "request_id": "2"}))
	clip := filepath.Join(root, "clip.mp4")
	os.WriteFile(clip, []byte("\x00second version"), 0o600)
	os.Chtimes(clip, time.Now().Add(time.Second), time.Now().Add(time.Second))
	second, _ := media(nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "a.md", "request_id": "3"}))
	if first == second || first != bShared {
		t.Fatalf("media names: %s %s %s", first, second, bShared)
	}
	if _, err := os.Stat(filepath.Join(dir, first)); err != nil {
		t.Error("the first version went while b.md's bundle still links it")
	}
	got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "b.md", "request_id": "4"})
	if m, _ := media(got); m != second {
		t.Fatalf("b.md: %s", m)
	}
	if _, err := os.Stat(filepath.Join(dir, first)); !os.IsNotExist(err) {
		t.Error("a version no kept bundle links is still in media_dir")
	}
	releaseNativeBundles([]string{got["bundle"].(map[string]any)["id"].(string)})
	if _, err := os.Stat(filepath.Join(dir, second)); err != nil {
		t.Error("a version a.md's bundle links went")
	}
}

// The snapshot leaves out .git, node_modules, build output and unnamed large
// media, finds changes without a walk, and copies a large file once a
// document names it (issue #81).
func TestNativeSnapshotSkipsAndChanges(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	big := strings.Repeat("\x00", nativeLazySize)
	writeFiles(t, root, map[string]string{
		"talk.md":               "---\ntype: article\n---\n\n# Talk\n\n![Pic](img/p.svg)\n\n<!-- include: part.md -->\n",
		"part.md":               "Old part.\n",
		"img/p.svg":             `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 3"><rect width="4" height="3"/></svg>`,
		".git/HEAD":             "ref: main\n",
		"node_modules/x/a.js":   "x",
		"out/.si-build.json":    "{}",
		"out/talk.html":         "<html></html>",
		"rec/take.mp4":          big,
		"notes/keep.txt":        "small",
		"notes/deep/keep2.txt":  "small",
		"elsewhere/unnamed.mov": big,
	})
	tool := nativePreviewTool(root)
	preview := func(id string, src *string) map[string]any {
		args := map[string]any{"protocol_version": 1, "path": "talk.md", "request_id": id}
		if src != nil {
			args["source"] = *src
		}
		got := nativeCall(t, tool, args)
		if got["ok"] != true {
			t.Fatalf("%s: %v", id, got["error"])
		}
		return got
	}
	preview("1", nil)
	snap := filepath.Join(sessionDirOf(t, root), "snap")
	has := func(rel string) bool {
		_, err := os.Stat(filepath.Join(snap, filepath.FromSlash(rel)))
		return err == nil
	}
	for _, rel := range []string{".git", "node_modules", "out", "rec/take.mp4", "elsewhere/unnamed.mov"} {
		if has(rel) {
			t.Errorf("the snapshot copied %s", rel)
		}
	}
	for _, rel := range []string{"talk.md", "part.md", "img/p.svg", "notes/keep.txt", "notes/deep/keep2.txt"} {
		if !has(rel) {
			t.Errorf("the snapshot lacks %s", rel)
		}
	}
	// a saved include, a new file, a removed one: found without a walk
	later := time.Now().Add(2 * time.Second)
	os.WriteFile(filepath.Join(root, "part.md"), []byte("New part.\n"), 0o600)
	os.Chtimes(filepath.Join(root, "part.md"), later, later)
	os.WriteFile(filepath.Join(root, "notes", "added.txt"), []byte("new"), 0o600)
	os.Remove(filepath.Join(root, "notes", "deep", "keep2.txt"))
	os.Chtimes(filepath.Join(root, "notes"), later, later)
	os.Chtimes(filepath.Join(root, "notes", "deep"), later, later)
	if !strings.Contains(preview("2", nil)["html"].(string), "New part.") {
		t.Error("a changed include was not copied again")
	}
	if !has("notes/added.txt") || has("notes/deep/keep2.txt") {
		t.Error("a folder's new or removed file was missed")
	}
	// named now: the large recording is copied
	src := "---\ntype: article\n---\n\n# Talk\n\n![Take](rec/take.mp4)\n"
	preview("3", &src)
	if !has("rec/take.mp4") {
		t.Error("a large media file the document names was not copied")
	}
}

// A new session removes the private folders of helpers that are gone.
func TestNativeSweepStaleFolders(t *testing.T) {
	dir := t.TempDir()
	gone := exec.Command(os.Args[0], "-test.run=^$")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	dead := gone.Process.Pid
	names := map[string]bool{ // name: kept
		fmt.Sprintf("si-native-session-p%d-1", dead):        false,
		fmt.Sprintf("si-native-bundles-p%d-2", dead):        false,
		fmt.Sprintf("si-native-home-p%d-3", dead):           false,
		fmt.Sprintf("si-native-session-p%d-4", os.Getpid()): true,
		"si-native-bundles-123456":                          true, // before 7.2.1, recent
		"si-native-session-987654":                          true, // before 7.2.1, days old: its helper may still run (issue #88)
		"other-folder":                                      true,
	}
	for n := range names {
		os.Mkdir(filepath.Join(dir, n), 0o700)
	}
	old := time.Now().Add(-72 * time.Hour)
	os.Chtimes(filepath.Join(dir, "si-native-session-987654"), old, old)
	sweepNativeDir(dir)
	for n, kept := range names {
		if _, err := os.Stat(filepath.Join(dir, n)); (err == nil) != kept {
			t.Errorf("%s: kept %v, want %v", n, err == nil, kept)
		}
	}
	if !processAlive(os.Getpid()) || processAlive(dead) {
		t.Error("processAlive")
	}
}

// Previews of several documents, outlines, invalidations and releases at
// once: every answer is whole (run with -race).
func TestNativeConcurrentCalls(t *testing.T) {
	defer removeNativeBundles()
	root := nativePerfWorkspace(t, 40, 12)
	tools := map[string]func(map[string]any) map[string]any{}
	for _, tool := range nativeTools(root) {
		tool := tool
		tools[tool.Name] = func(a map[string]any) map[string]any { return nativeCall(t, tool, a) }
	}
	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 8; i++ {
				id := fmt.Sprintf("%d-%d", g, i)
				var got map[string]any
				switch g % 3 {
				case 0:
					got = tools["si_native_preview"](map[string]any{"protocol_version": 3, "path": "book/ch003.md", "request_id": id,
						"source": fmt.Sprintf("# Chapter 3\n\n## Edit %s\n\nText ((term %d)), see [](ch002.md).\n", id, i)})
				case 1:
					got = tools["si_native_preview"](map[string]any{"protocol_version": 2, "path": "big.md", "request_id": id})
				case 2:
					got = tools["si_native_outline"](map[string]any{"protocol_version": 1, "path": "small.md", "request_id": id})
					if i%3 == 0 {
						tools["si_native_invalidate"](map[string]any{"protocol_version": 3, "paths": []string{"book"}})
					}
				}
				if got["ok"] != true && nativeCode(got) != "superseded" {
					t.Errorf("%s: %v", id, got["error"])
				}
				if b, ok := got["bundle"].(map[string]any); ok && i%2 == 0 {
					releaseNativeBundles([]string{b["id"].(string)})
				}
			}
		}(g)
	}
	wg.Wait()
}
