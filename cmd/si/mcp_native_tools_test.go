package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/mindmap"
	"github.com/felipeg48/simple-ideas/internal/motion"
	"github.com/felipeg48/simple-ideas/internal/serve"
	"github.com/felipeg48/simple-ideas/internal/studio"
)

func nativeCall(t *testing.T, tool mcp.Tool, args map[string]any) map[string]any {
	t.Helper()
	raw, _ := json.Marshal(args)
	res, err := tool.CallContext(context.Background(), raw)
	if err != nil {
		t.Fatal(err)
	}
	return res.Structured.(map[string]any)
}

func nativeCode(m map[string]any) string {
	if e, ok := m["error"].(map[string]any); ok {
		return e["code"].(string)
	}
	return ""
}

// snapshotDir is every file's content under dir, to prove a tool wrote nothing.
func snapshotDir(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			b, _ := os.ReadFile(p)
			out[p] = string(b)
		}
		return nil
	})
	return out
}

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		p := filepath.Join(root, name)
		os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNativeShared(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"a.svg": motion.Blank})
	for _, tool := range nativeTools(root)[1:] {
		if tool.Name == "si_native_catalog" || tool.Name == "si_native_release" || tool.Name == "si_native_invalidate" ||
			tool.Name == "si_native_index" || tool.Name == "si_native_rename" {
			continue
		} // workspace-free, session and index tools have no path or source (mcp_index_test.go checks the index's)
		bad := map[string]map[string]any{
			"incompatible_protocol": {"protocol_version": 9, "request_id": "x", "path": "a.svg", "source": ""},
			"invalid_request":       {"protocol_version": 1, "path": "a.svg", "source": ""},
			"outside_workspace":     {"protocol_version": 1, "request_id": "x", "path": "../a.svg", "source": ""},
			"source_too_large":      {"protocol_version": 1, "request_id": "x", "path": "a.svg", "source": strings.Repeat("x", nativeMaxSource+1)},
		}
		for code, args := range bad {
			got := nativeCall(t, tool, args)
			if got["ok"] != false || nativeCode(got) != code || got["engine_version"] != version {
				t.Errorf("%s %s: %+v", tool.Name, code, got["error"])
			}
			if code != "invalid_request" && got["request_id"] != "x" {
				t.Errorf("%s: request_id not echoed", tool.Name)
			}
		}
		if got := nativeCall(t, tool, map[string]any{"protocol_version": 1, "request_id": "x", "path": ".git/a.svg", "source": ""}); nativeCode(got) != "outside_workspace" {
			t.Errorf("%s hidden path: %+v", tool.Name, got["error"])
		}
	}
}

func TestNativeMotion(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"anim/board.svg": ""})
	before := snapshotDir(t, root)
	tool := nativeMotionTool(root)
	call := func(src string, op *motion.Op) map[string]any {
		args := map[string]any{"protocol_version": 1, "request_id": "m", "path": "anim/board.svg", "source": src}
		if op != nil {
			args["op"] = op
		}
		return nativeCall(t, tool, args)
	}
	src := ""
	for _, op := range []motion.Op{{Kind: "blank"}, {Kind: "add-shape", Shape: "rect"}, {Kind: "add-frame"}, {Kind: "timing", Frame: 1, Dur: 1.5, Ease: "ease-in-out"}} {
		got := call(src, &op)
		want, err := motion.Apply(src, op)
		if err != nil || got["ok"] != true || got["source"] != want {
			t.Fatalf("%s: %v %+v", op.Kind, err, got["error"])
		}
		src = want
	}
	read := call(src, nil)
	model, _ := json.Marshal(read["model"])
	want, _ := json.Marshal(motion.Read(src))
	if string(model) != string(want) || !strings.Contains(read["snippet"].(string), "anim/board.svg") {
		t.Errorf("model or snippet differs: %s / %v", model, read["snippet"])
	}
	if got := call(src, &motion.Op{Kind: "del-frame", Frame: 99}); nativeCode(got) != "invalid_operation" {
		t.Errorf("bad op: %+v", got["error"])
	}
	if got := nativeCall(t, tool, map[string]any{"protocol_version": 1, "request_id": "m", "path": "talk.md", "source": ""}); nativeCode(got) != "invalid_path" {
		t.Errorf("non-SVG: %+v", got["error"])
	}
	if after := snapshotDir(t, root); len(after) != len(before) || after[filepath.Join(root, "anim/board.svg")] != "" {
		t.Error("the motion tool wrote into the workspace")
	}
}

func TestNativeMindmap(t *testing.T) {
	root := t.TempDir()
	page := "---\ntype: mindmap\ntitle: Plan\n---\n\n<!-- an unknown comment -->\n\n- Plan\n  - Build\n  - Ship\n"
	slides := "# Talk\n\nText before.\n\n```mindmap\n- Root\n  - A\n```\n\n---\n\n# Two\n\n```mindmap layout=right\n- Other\n  - B\n```\n"
	writeFiles(t, root, map[string]string{"plan.md": page, "talk.md": slides})
	before := snapshotDir(t, root)
	tool := nativeMindmapTool(root)
	call := func(path, src string, line int, op *mindmap.Op) map[string]any {
		args := map[string]any{"protocol_version": 1, "request_id": "mm", "path": path, "source": src, "line": line}
		if op != nil {
			args["op"] = op
		}
		return nativeCall(t, tool, args)
	}
	read := call("plan.md", page, 0, nil)
	if read["ok"] != true || read["fence"] != false {
		t.Fatalf("read page: %+v", read["error"])
	}
	edited := call("plan.md", page, 0, &mindmap.Op{Kind: "add-child", Map: 0, Path: []int{}, Text: "Test"})
	doc := mindmap.Parse(page)
	if _, err := doc.Apply(mindmap.Op{Kind: "add-child", Map: 0, Path: []int{}, Text: "Test"}); err != nil {
		t.Fatal(err)
	}
	if edited["ok"] != true || edited["source"] != doc.String() || !strings.Contains(edited["source"].(string), "an unknown comment") {
		t.Fatalf("page edit: %+v\n%v", edited["error"], edited["source"])
	}
	again := call("plan.md", edited["source"].(string), 0, &mindmap.Op{Kind: "set", Map: 0, Path: []int{0}, Field: "badge", Value: "v1"})
	if again["ok"] != true || !strings.Contains(again["source"].(string), "v1") {
		t.Errorf("repeated edit: %+v", again["error"])
	}
	fences := call("talk.md", slides, 0, nil)["fences"].([]int)
	if len(fences) != 2 || fences[0] != 5 || fences[1] != 14 {
		t.Fatalf("fences: %v", fences)
	}
	fenced := call("talk.md", slides, 15, &mindmap.Op{Kind: "rename", Map: 0, Path: []int{0}, Text: "Bee"})
	got := fenced["source"].(string)
	if fenced["ok"] != true || !strings.Contains(got, "- Bee\n  - B\n") || !strings.Contains(got, "  - A\n") || !strings.Contains(got, "Text before.") || fenced["fence_line"] != 14 {
		t.Errorf("fence edit: %+v %v\n%s", fenced["error"], fenced["fence_line"], got)
	}
	if got := call("talk.md", slides, 3, nil); nativeCode(got) != "invalid_selector" {
		t.Errorf("selector: %+v", got["error"])
	}
	if got := call("plan.md", page, 0, &mindmap.Op{Kind: "delete", Map: 4, Path: []int{9}}); nativeCode(got) != "invalid_operation" {
		t.Errorf("bad op: %+v", got["error"])
	}
	if after := snapshotDir(t, root); len(after) != len(before) || after[filepath.Join(root, "plan.md")] != page {
		t.Error("the mind map tool wrote into the workspace")
	}
}

func TestNativeThemePreview(t *testing.T) {
	root := t.TempDir()
	css := "/* si theme: Harbor · extends studio */\n:root { --si-accent: #0b6e4f; }\n"
	writeFiles(t, root, map[string]string{"themes/harbor.css": css})
	before := snapshotDir(t, root)
	tool := nativeThemeTool(root)
	call := func(src string, op map[string]any) map[string]any {
		args := map[string]any{"protocol_version": 1, "request_id": "t", "path": "themes/harbor.css", "source": src}
		if op != nil {
			args["op"] = op
		}
		return nativeCall(t, tool, args)
	}
	got := call(css, nil)
	if got["ok"] != true || got["name"] != "Harbor" || got["extends"] != "studio" || !strings.Contains(got["html"].(string), "#0b6e4f") {
		t.Fatalf("preview: %+v", got["error"])
	}
	if eff := got["effective_light"].(map[string]string); eff["--si-accent"] != "#0b6e4f" || eff["--si-bg"] == "" {
		t.Errorf("effective light: %v", eff)
	}
	changed := call(css, map[string]any{"token": "--si-accent", "mode": "dark", "value": "#7fd1b9"})
	if changed["ok"] != true || !strings.Contains(changed["source"].(string), "#7fd1b9") || changed["effective_dark"].(map[string]string)["--si-accent"] != "#7fd1b9" {
		t.Errorf("token op: %+v", changed["error"])
	}
	if got := call(css, map[string]any{"field": "extends", "value": "nope"}); nativeCode(got) != "invalid_operation" {
		t.Errorf("bad extends: %+v", got["error"])
	}
	if got := call(css+"body { background: url(../../secret.png); }\n", nil); nativeCode(got) != "outside_workspace" {
		t.Errorf("url escape: %+v", got["error"])
	}
	if after := snapshotDir(t, root); len(after) != len(before) {
		t.Error("the theme tool wrote into the workspace")
	}
}

func TestNativeOutline(t *testing.T) {
	root := t.TempDir()
	deckSrc := "---\ntitle: Talk\n---\n\n# Talk\n\nNotes: Hello and welcome.\n\n---\n\n# Builds\n\n<!-- steps -->\n- one\n- two\n- three\n\nNotes: First words. [CLICK] Second words. [CLICK] Third words. [CLICK] Last words.\n\nPoints:\n- keep it short\n\n---\n\n<!-- include: parts/more.md -->\n"
	writeFiles(t, root, map[string]string{"talk.md": deckSrc, "parts/more.md": "# Builds\n\nAgain the same title.\n",
		"note.adoc": "= Native\n\n== First\n\nOne.\n\n== Second\n\nTwo.\n", "article.md": "---\ntype: article\n---\n# Article\n"})
	tool := nativeOutlineTool(root)
	got := nativeCall(t, tool, map[string]any{"protocol_version": 1, "request_id": "o", "path": "talk.md"})
	if got["ok"] != true {
		t.Fatalf("outline: %+v %v", got["error"], got["diagnostics"])
	}
	slides := got["slides"].([]map[string]any)
	positions := got["positions"].([]map[string]any)
	// the canonical page: one position per slide plus one per build step
	var log bytes.Buffer
	out := t.TempDir()
	if code := run([]string{"build", filepath.Join(root, "talk.md"), "-o", out, "--offline"}, &log, &log); code != exitOK {
		t.Fatal(log.String())
	}
	html, _ := os.ReadFile(filepath.Join(out, "talk.html"))
	sections := regexp.MustCompile(`<section class="[^"]*" id="s\d+"`).Split(string(html), -1)[1:]
	if len(sections) != len(slides) {
		t.Fatalf("%d slides, page has %d", len(slides), len(sections))
	}
	total := 0
	for i, sec := range sections {
		max := 0
		for _, m := range regexp.MustCompile(`data-step="(\d+)"`).FindAllStringSubmatch(sec, -1) {
			if n := atoi(m[1]); n > max {
				max = n
			}
		}
		if slides[i]["steps"] != max {
			t.Errorf("slide %d: %v steps, page has %d", i+1, slides[i]["steps"], max)
		}
		total += max + 1
	}
	if len(positions) != total {
		t.Errorf("%d positions, page has %d", len(positions), total)
	}
	b := slides[1]
	pos := b["positions"].([]map[string]any)
	if b["steps"] != 3 || pos[0]["say"] != "First words." || pos[3]["say"] != "Last words." || pos[2]["hash"] != "#2.2" || pos[0]["hash"] != "#2" || !strings.Contains(b["points"].(string), "keep it short") {
		t.Errorf("build slide: %+v", b)
	}
	if slides[2]["file"] != "parts/more.md" || slides[2]["line"] != 1 || slides[2]["key"] == b["key"] {
		t.Errorf("included slide: %+v", slides[2])
	}
	adoc := nativeCall(t, tool, map[string]any{"protocol_version": 1, "request_id": "o", "path": "note.adoc"})
	if adoc["ok"] != true || len(adoc["slides"].([]map[string]any)) < 2 {
		t.Errorf("AsciiDoc: %+v", adoc["error"])
	}
	if got := nativeCall(t, tool, map[string]any{"protocol_version": 1, "request_id": "o", "path": "article.md"}); nativeCode(got) != "unsupported_document" {
		t.Errorf("article: %+v", got["error"])
	}
	writeFiles(t, root, map[string]string{"escape.md": "# Escape\n\n<!-- include: ../../x.md -->\n"})
	if got := nativeCall(t, tool, map[string]any{"protocol_version": 1, "request_id": "o", "path": "escape.md"}); nativeCode(got) != "outside_workspace" {
		t.Errorf("escape: %+v", got["error"])
	}
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

func TestNativeSlide(t *testing.T) {
	root := t.TempDir()
	md := "---\ntitle: Talk\n---\n\n# Same\n\n<!-- some-unknown-comment -->\nBody one.\n\nNotes: Said once.\n\n---\n\n# Same\n\n<!-- layout: two-col -->\nBody two.\n\n---\n\n<!-- include: parts/inc.md -->\n"
	writeFiles(t, root, map[string]string{"talk.md": md, "parts/inc.md": "# Included\n\nIncluded body.\n",
		"crlf.md":   strings.ReplaceAll("# One\n\nA.\n\n---\n\n# Two\n\nB.\n", "\n", "\r\n"),
		"note.adoc": "= Native\n\n== First\n\nOne.\n\n== Second\n\nTwo.\n"})
	before := snapshotDir(t, root)
	tool := nativeSlideTool(root)
	call := func(path, src string, line int, rev, field, value string) map[string]any {
		args := map[string]any{"protocol_version": 1, "request_id": "s", "path": path, "source": src}
		if field != "" {
			args["slide"] = map[string]any{"line": line, "revision": rev}
			args["edit"] = map[string]any{"field": field, "value": value}
		}
		return nativeCall(t, tool, args)
	}
	read := call("talk.md", md, 0, "", "", "")
	if read["ok"] != true {
		t.Fatalf("read: %+v", read["error"])
	}
	rev := read["revision"].(string)
	// the second "Same" slide starts at line 14
	got := call("talk.md", md, 14, rev, "layout", "center")
	want := strings.Replace(md, "<!-- layout: two-col -->", "<!-- layout: center -->", 1)
	if got["ok"] != true || got["source"] != want {
		t.Fatalf("layout edit: %+v\n%v", got["error"], got["source"])
	}
	got = call("talk.md", md, 5, rev, "transition", "fade")
	want = strings.Replace(md, "# Same\n\n<!-- some", "# Same\n\n<!-- transition: fade -->\n\n<!-- some", 1)
	if got["ok"] != true || got["source"] != want || got["slide"].(studio.SlideFacts).Transition != "fade" {
		t.Errorf("add transition: %+v\n%q", got["error"], got["source"])
	}
	got = call("talk.md", md, 14, rev, "layout", "")
	if got["ok"] != true || strings.Contains(got["source"].(string), "layout:") || !strings.Contains(got["source"].(string), "some-unknown-comment") {
		t.Errorf("remove layout: %+v", got["error"])
	}
	for _, c := range []struct {
		line                    int
		rev, field, value, code string
	}{
		{14, "sha256:old", "layout", "center", "stale_revision"},
		{13, rev, "layout", "center", "invalid_locator"},
		{14, rev, "colour", "red", "invalid_field"},
		{14, rev, "layout", "sideways", "invalid_value"},
		{14, rev, "eyebrow", "a --> b", "invalid_value"},
	} {
		if got := call("talk.md", md, c.line, c.rev, c.field, c.value); nativeCode(got) != c.code || got["source"] != nil {
			t.Errorf("%s: %+v", c.code, got["error"])
		}
	}
	slides := read["slides"].([]studio.SlideFacts)
	if inc := slides[2]; inc.File != "parts/inc.md" {
		t.Fatalf("include: %+v", inc)
	} else {
		args := map[string]any{"protocol_version": 1, "request_id": "s", "path": "talk.md", "source": md,
			"slide": map[string]any{"file": inc.File, "line": inc.Line, "revision": rev}, "edit": map[string]any{"field": "class", "value": "dark"}}
		if got := nativeCall(t, tool, args); nativeCode(got) != "included_slide" {
			t.Errorf("included slide: %+v", got["error"])
		}
		incSrc := "# Included\n\nIncluded body.\n"
		r := call("parts/inc.md", incSrc, 0, "", "", "")
		if got := call("parts/inc.md", incSrc, 1, r["revision"].(string), "class", "dark"); got["ok"] != true || got["source"] != "# Included\n\n<!-- class: dark -->\n\nIncluded body.\n" {
			t.Errorf("edit in the included file: %+v %q", got["error"], got["source"])
		}
	}
	crlf := before[filepath.Join(root, "crlf.md")]
	r := call("crlf.md", crlf, 0, "", "", "")
	if got := call("crlf.md", crlf, 7, r["revision"].(string), "eyebrow", "Part two"); got["ok"] != true ||
		got["source"] != strings.Replace(crlf, "# Two\r\n", "# Two\r\n\r\n<!-- eyebrow: Part two -->\r\n", 1) {
		t.Errorf("CRLF: %+v %q", got["error"], got["source"])
	}
	adoc := before[filepath.Join(root, "note.adoc")]
	r = call("note.adoc", adoc, 0, "", "", "")
	as := r["slides"].([]studio.SlideFacts)
	last := as[len(as)-1]
	got = call("note.adoc", adoc, last.Line, r["revision"].(string), "layout", "center")
	if last.Line != 7 || got["ok"] != true || !strings.Contains(got["source"].(string), "== Second\n\n<!-- layout: center -->") {
		t.Errorf("AsciiDoc: line %d %+v %q", last.Line, got["error"], got["source"])
	}
	if after := snapshotDir(t, root); len(after) != len(before) {
		t.Error("the slide tool wrote into the workspace")
	}
	for p, s := range before {
		if snapshotDir(t, root)[p] != s {
			t.Errorf("%s changed", p)
		}
	}
}

func TestNativePreviewBundle(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"talk.md":     "---\ntype: article\ntitle: Media\n---\n\n# Media\n\n<!-- image: poster=m/still.svg -->\n![The clip](m/clip.mp4)\n\n<audio controls src=\"m/sound.mp3\"></audio>\n\n[Captions](m/clip.vtt)\n",
		"m/clip.mp4":  strings.Repeat("\x00video", 4096),
		"m/sound.mp3": "ID3 sound",
		"m/clip.vtt":  "WEBVTT\n\n00:00.000 --> 00:01.000\nHi\n",
		"m/still.svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 4 3"><rect width="4" height="3"/></svg>`,
	})
	before := snapshotDir(t, root)
	tool := nativePreviewTool(root)
	defer removeNativeBundles()
	got := nativeCall(t, tool, map[string]any{"protocol_version": 2, "path": "talk.md", "request_id": "b1"})
	if got["ok"] != true || got["protocol_version"] != 2 {
		t.Fatalf("bundle: %+v %v", got["error"], got["diagnostics"])
	}
	bundle := got["bundle"].(map[string]any)
	dir := bundle["dir"].(string)
	page, _ := os.ReadFile(filepath.Join(dir, bundle["page"].(string)))
	if string(page) != got["html"] {
		t.Error("the bundle's page differs from the answered HTML")
	}
	listed := map[string]bool{}
	for _, f := range bundle["files"].([]map[string]any) {
		listed[f["path"].(string)] = true
	}
	if !listed[serve.BundleInfo] || !serve.BundleSettings(dir) { // si play --bundle renders with the same settings (issue #84)
		t.Errorf("the bundle does not say how it was drawn: %v", listed)
	}
	for _, m := range regexp.MustCompile(`(?:src|href|poster)="([^"#:]+)"`).FindAllStringSubmatch(got["html"].(string), -1) {
		if !listed[m[1]] {
			t.Errorf("%s is linked but not in the bundle", m[1])
		}
		if b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(m[1]))); err != nil || string(b) != before[filepath.Join(root, "m", filepath.Base(m[1]))] {
			t.Errorf("%s: wrong bytes", m[1])
		}
	}
	for _, need := range []string{"m/clip.mp4", "m/sound.mp3", "m/clip.vtt"} {
		if !listed[need] {
			t.Errorf("bundle lacks %s: %v", need, listed)
		}
	}
	// protocol 1 is unchanged: the same HTML, no bundle
	v1 := nativeCall(t, tool, map[string]any{"protocol_version": 1, "path": "talk.md", "request_id": "b2"})
	if v1["html"] != got["html"] || v1["bundle"] != nil {
		t.Error("protocol 1 changed")
	}
	nativeCall(t, tool, map[string]any{"protocol_version": 2, "path": "talk.md", "request_id": "b3", "release": []string{bundle["id"].(string)}})
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("a released bundle is still there")
	}
	for i := 0; i < nativeBundleKeep+2; i++ {
		nativeCall(t, tool, map[string]any{"protocol_version": 2, "path": "talk.md", "request_id": "many"})
	}
	entries, _ := os.ReadDir(nativeBundles.root)
	if len(entries) != nativeBundleKeep {
		t.Errorf("%d bundles kept, want %d", len(entries), nativeBundleKeep)
	}
	if after := snapshotDir(t, root); len(after) != len(before) {
		t.Error("the preview wrote into the workspace")
	}
}

// TestNativeBundleClientProcess runs si mcp as its own process, the way the
// native app does: a bundle is there to copy while it runs, and gone after.
func TestNativeBundleClientProcess(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"talk.md": "---\ntype: article\n---\n\n# Clip\n\n![The clip](clip.mp4)\n", "clip.mp4": "\x00\x01video"})
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "SI_TEST_EXEC=mcp\x1f"+root)
	in, _ := cmd.StdinPipe()
	outPipe, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	req := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"si_native_preview","arguments":{"protocol_version":2,"path":"talk.md","request_id":"p"}}}` + "\n"
	io.WriteString(in, req)
	line, err := bufio.NewReader(outPipe).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var resp struct {
		Result struct {
			Structured map[string]any `json:"structuredContent"`
		} `json:"result"`
	}
	json.Unmarshal(line, &resp)
	b, _ := resp.Result.Structured["bundle"].(map[string]any)
	if b == nil {
		t.Fatalf("no bundle: %s", line)
	}
	dir := b["dir"].(string)
	copied := t.TempDir()
	data, err := os.ReadFile(filepath.Join(dir, "clip.mp4"))
	if err != nil || string(data) != "\x00\x01video" {
		t.Fatalf("copy before release: %v", err)
	}
	os.WriteFile(filepath.Join(copied, "clip.mp4"), data, 0o600)
	in.Close()
	cmd.Wait()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("the bundle outlived si mcp")
	}
}
