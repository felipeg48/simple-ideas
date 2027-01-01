package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func sessionDirOf(t *testing.T, root string) string {
	t.Helper()
	abs, _ := filepath.EvalSymlinks(root)
	nativeSessions.Lock()
	defer nativeSessions.Unlock()
	for r, s := range nativeSessions.m {
		if er, _ := filepath.EvalSymlinks(r); er == abs {
			return s.dir
		}
	}
	t.Fatal("no session")
	return ""
}

// Protocol 3 (issue #69): slides carry keys and hashes; an edit to one slide
// answers a patch of that slide only; a moved line only moves data-src; a new
// slide or theme asks for a full load.
func TestNativeSessionDeckPatch(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	src := "---\ntitle: Patch\n---\n\n# Patch\n\nNotes: Hello.\n\n---\n\n## Two\n\nThe second slide.\n\n---\n\n## Three\n\n- a\n- b\n\n---\n\n## Four\n\nThe last slide.\n"
	writeFiles(t, root, map[string]string{"talk.md": src})
	tool := nativePreviewTool(root)
	first := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "1"})
	if first["ok"] != true {
		t.Fatalf("%v", first["error"])
	}
	secs := first["sections"].([]map[string]any)
	if len(secs) != 4 || secs[1]["id"] != "s2" {
		t.Fatalf("sections: %v", secs)
	}
	html := first["html"].(string)
	for _, s := range secs {
		if !strings.Contains(html, fmt.Sprintf(`data-si-hash="%s"`, s["hash"])) {
			t.Errorf("no data-si-hash for %s", s["id"])
		}
	}
	if v1 := nativeCall(t, tool, map[string]any{"protocol_version": 1, "path": "talk.md", "request_id": "v1"}); strings.Contains(v1["html"].(string), "data-si-hash") {
		t.Error("protocol 1 carries the session marks")
	}
	rev := first["page_revision"].(string)
	edit := strings.Replace(src, "The second slide.", "The second slide, edited.", 1)
	got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "2", "source": edit, "base_revision": rev})
	patch, _ := got["patch"].(map[string]any)
	if patch == nil {
		t.Fatalf("no patch: %v", got["full_load"])
	}
	slides := patch["slides"].([]map[string]any)
	if len(slides) != 1 || slides[0]["id"] != "s2" || !strings.Contains(slides[0]["html"].(string), "edited") || !strings.HasPrefix(slides[0]["html"].(string), "<section") {
		t.Fatalf("patch: %v", slides)
	}
	if !strings.Contains(got["html"].(string), slides[0]["html"].(string)) {
		t.Error("the patched slide is not the page's slide")
	}
	if got["sections"].([]map[string]any)[0]["key"] != secs[0]["key"] || got["sections"].([]map[string]any)[1]["key"] != secs[1]["key"] {
		t.Error("keys are not stable across an edit")
	}
	// a line added to slide two moves the later slides' source lines only
	moved := strings.Replace(edit, "The second slide, edited.", "The second slide, edited.\n\nAnd a line.", 1)
	got2 := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "3", "source": moved, "base_revision": got["page_revision"]})
	p2 := got2["patch"].(map[string]any)
	if n := len(p2["slides"].([]map[string]any)); n != 1 || len(p2["src"].(map[string]string)) != 2 {
		t.Errorf("moved lines: %d slides, src %v", n, p2["src"])
	}
	if _, ok := p2["data"]; ok {
		t.Error("data in a patch that does not change it")
	}
	notes := strings.Replace(moved, "Notes: Hello.", "Notes: Hello there.", 1)
	if p := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "4", "source": notes, "base_revision": got2["page_revision"]})["patch"].(map[string]any); p["data"] == nil {
		t.Error("changed notes did not patch si-data")
	}
	for why, s := range map[string]string{
		"count": src + "\n---\n\n## Five\n",
		"order": strings.Replace(src, "## Three\n\n- a\n- b\n\n---\n\n## Four\n\nThe last slide.\n", "## Four\n\nThe last slide.\n\n---\n\n## Three\n\n- a\n- b\n", 1),
		"theme": strings.Replace(src, "title: Patch", "title: Patch\ntheme: paper", 1),
	} {
		base := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "base-" + why, "source": src})["page_revision"]
		got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": why, "source": s, "base_revision": base})
		if got["full_load"] != why || got["patch"] != nil {
			t.Errorf("%s: full_load %v", why, got["full_load"])
		}
	}
	if got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "x", "base_revision": "sha256:unknown"}); got["full_load"] != "base" {
		t.Errorf("unknown base: %v", got["full_load"])
	}
}

// A book chapter's sections (one per h2) patch the same way.
func TestNativeSessionBookPatch(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"book/_nav.md": "---\ntype: book\ntitle: Book\n---\n\n- [One](one.md)\n- [Two](two.md)\n",
		"book/one.md":  "# One\n\nIntro.\n\n## First\n\nAlpha <span>inline</span>.\n\n<div><img src=\"data:image/gif;base64,R0lGODlhAQABAAAAACw=\" alt=\"\"><br></div>\n\n## Second\n\nBeta.\n\n```go\nfunc main() {}\n```\n",
		"book/two.md":  "# Two\n\nMore.\n",
	})
	tool := nativePreviewTool(root)
	first := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "book/one.md", "request_id": "1"})
	secs := first["sections"].([]map[string]any)
	if first["ok"] != true || len(secs) != 3 {
		t.Fatalf("sections %v %v", secs, first["error"])
	}
	if !strings.Contains(first["html"].(string), `data-si-sec="d1"`) {
		t.Error("no data-si-sec marks")
	}
	raw, _ := os.ReadFile(filepath.Join(root, "book/one.md"))
	edit := strings.Replace(string(raw), "Beta.", "Beta, edited.", 1)
	got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "book/one.md", "request_id": "2", "source": edit, "base_revision": first["page_revision"]})
	p, _ := got["patch"].(map[string]any)
	if p == nil {
		t.Fatalf("no patch: %v", got["full_load"])
	}
	if s := p["slides"].([]map[string]any); len(s) != 1 || s[0]["id"] != "d2" || !strings.Contains(s[0]["html"].(string), "edited") {
		t.Errorf("patch: %v", s)
	}
	heading := strings.Replace(string(raw), "## Second", "## Second part", 1)
	if got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "book/one.md", "request_id": "3", "source": heading, "base_revision": first["page_revision"]}); got["full_load"] != "head" {
		t.Errorf("a new heading changes the contents: %v", got["full_load"])
	}
}

// The session's disk use stays bounded over 1,000 previews (issue #68):
// one bundle per document, media stored once by hash, no request folders
// left behind; a cancelled request publishes nothing.
func TestNativeSessionThousandPreviews(t *testing.T) {
	if testing.Short() {
		t.Skip("1,000 previews")
	}
	defer removeNativeBundles()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"a.md": "---\ntype: article\n---\n\n# A\n\n![Clip](clip.mp4)\n", "clip.mp4": strings.Repeat("\x00video", 1024)})
	tool := nativePreviewTool(root)
	var firstMedia string
	var dirs []string
	for i := 0; i < 1000; i++ {
		got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "a.md", "request_id": fmt.Sprint(i),
			"source": fmt.Sprintf("---\ntype: article\n---\n\n# A\n\nEdit %d.\n\n![Clip](clip.mp4)\n", i)})
		if got["ok"] != true {
			t.Fatalf("%d: %v", i, got["error"])
		}
		b := got["bundle"].(map[string]any)
		dirs = append(dirs, b["dir"].(string))
		for _, f := range b["files"].([]map[string]any) {
			if f["path"] == "clip.mp4" {
				name := f["media"].(string)
				if firstMedia == "" {
					firstMedia = name
				} else if name != firstMedia {
					t.Fatal("unchanged media got a new name")
				}
				a, _ := os.Stat(filepath.Join(b["dir"].(string), "clip.mp4"))
				m, _ := os.Stat(filepath.Join(b["media_dir"].(string), name))
				if !os.SameFile(a, m) && i == 0 {
					t.Log("media copied, not linked (file system without hard links)")
				}
			}
		}
	}
	if firstMedia == "" {
		t.Fatal("no content-addressed media")
	}
	entries, _ := os.ReadDir(nativeBundles.root)
	if len(entries) != 1 {
		t.Errorf("%d bundles after 1,000 previews of one document", len(entries))
	}
	for _, d := range dirs[:len(dirs)-1] {
		if _, err := os.Stat(d); !os.IsNotExist(err) {
			t.Fatalf("an older bundle of the document is still there: %s", d)
		}
	}
	sess := sessionDirOf(t, root)
	media, _ := os.ReadDir(filepath.Join(sess, "media"))
	top, _ := os.ReadDir(sess)
	if len(media) != 1 || len(top) != 2 { // snap, media: no req-* left
		t.Errorf("session folder: %d media files, %d entries", len(media), len(top))
	}
	// cancelled: no answer bundle, nothing new on disk
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, _ := tool.CallContext(ctx, json.RawMessage(`{"protocol_version":3,"path":"a.md","request_id":"c"}`))
	if nativeCode(res.Structured.(map[string]any)) != "cancelled" {
		t.Errorf("cancel: %v", res.Structured)
	}
	if after, _ := os.ReadDir(nativeBundles.root); len(after) != 1 || after[0].Name() != entries[0].Name() {
		t.Error("a cancelled request touched the bundles")
	}
}

// The workspace copy is kept between previews and refreshed by size and
// time; si_native_invalidate makes the next preview read a file again even
// when both are unchanged. si_native_release removes a bundle.
func TestNativeSessionInvalidateRelease(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"a.md": "---\ntype: article\n---\n\n# A\n\n<!-- include: part.md -->\n", "part.md": "Old text.\n"})
	tools := map[string]func(map[string]any) map[string]any{}
	for _, tool := range nativeTools(root) {
		tool := tool
		tools[tool.Name] = func(a map[string]any) map[string]any { return nativeCall(t, tool, a) }
	}
	preview := func(id string) string {
		got := tools["si_native_preview"](map[string]any{"protocol_version": 3, "path": "a.md", "request_id": id})
		if got["ok"] != true {
			t.Fatalf("%v", got["error"])
		}
		return got["html"].(string)
	}
	if !strings.Contains(preview("1"), "Old text.") {
		t.Fatal("first preview")
	}
	part := filepath.Join(root, "part.md")
	fi, _ := os.Stat(part)
	os.WriteFile(part, []byte("New text.\n"), 0o600) // same size, same time: invisible to the stamp
	os.Chtimes(part, fi.ModTime(), fi.ModTime())
	if !strings.Contains(preview("2"), "Old text.") {
		t.Fatal("the session did not keep its copy")
	}
	if got := tools["si_native_invalidate"](map[string]any{"protocol_version": 3, "paths": []string{"part.md"}}); got["ok"] != true {
		t.Fatalf("invalidate: %v", got["error"])
	}
	if !strings.Contains(preview("3"), "New text.") {
		t.Error("invalidate did not refresh the file")
	}
	os.WriteFile(part, []byte("Newer, longer text.\n"), 0o600)
	os.Chtimes(part, time.Now().Add(time.Second), time.Now().Add(time.Second))
	if !strings.Contains(preview("4"), "Newer, longer text.") {
		t.Error("a changed file was not copied again")
	}
	if got := tools["si_native_invalidate"](map[string]any{"protocol_version": 3, "paths": []string{"../x"}}); nativeCode(got) != "outside_workspace" {
		t.Errorf("outside: %v", got["error"])
	}
	b := tools["si_native_preview"](map[string]any{"protocol_version": 3, "path": "a.md", "request_id": "5"})["bundle"].(map[string]any)
	if got := tools["si_native_release"](map[string]any{"protocol_version": 3, "request_id": "rel", "bundles": []string{b["id"].(string), "b0-unknown", "b0-other"}}); got["ok"] != true || got["released"] != 1 || got["request_id"] != "rel" {
		t.Fatalf("release (one known id, two unknown): %v", got)
	}
	if _, err := os.Stat(b["dir"].(string)); !os.IsNotExist(err) {
		t.Error("a released bundle is still there")
	}
	if got := tools["si_native_release"](map[string]any{"protocol_version": 1, "bundles": []string{}}); nativeCode(got) != "incompatible_protocol" {
		t.Errorf("release protocol: %v", got["error"])
	}
}

// Issue #86: an unsaved source is the text of the request that carries it
// and of no other: a deck that includes the file and a book's other chapter
// see the saved file, in protocol 1 and 3, and a save wins.
func TestNativeSourceLivesForItsRequest(t *testing.T) {
	for _, proto := range []int{1, 3} {
		t.Run(fmt.Sprint("protocol ", proto), func(t *testing.T) {
			defer removeNativeBundles()
			root := t.TempDir()
			writeFiles(t, root, map[string]string{
				"deck.md":      "---\ntitle: Deck\n---\n\n# Deck\n\n---\n\n<!-- include: inc.md -->\n",
				"inc.md":       "# Inc SAVED\n\nText.\n",
				"book/_nav.md": "---\ntype: book\ntitle: Book\n---\n\n- [A](a.md)\n- [B](b.md)\n",
				"book/a.md":    "# A\n\n## Part\n\nAlpha.\n",
				"book/b.md":    "# B\n\nSee [the part](a.md#part).\n",
			})
			tool := nativePreviewTool(root)
			n := 0
			preview := func(path string, source any) map[string]any {
				n++
				args := map[string]any{"protocol_version": proto, "path": path, "request_id": fmt.Sprint(n)}
				if source != nil {
					args["source"] = source
				}
				return nativeCall(t, tool, args)
			}
			html := func(m map[string]any) string {
				t.Helper()
				if m["ok"] != true {
					t.Fatalf("%v %v", m["error"], m["diagnostics"])
				}
				return m["html"].(string)
			}
			if h := html(preview("inc.md", "# Inc BUFFER\n\nText.\n")); !strings.Contains(h, "Inc BUFFER") {
				t.Fatal("the request's own source is not shown")
			}
			if h := html(preview("deck.md", nil)); strings.Contains(h, "BUFFER") || !strings.Contains(h, "Inc SAVED") {
				t.Error("the deck shows another request's unsaved text")
			}
			if h := html(preview("inc.md", nil)); strings.Contains(h, "BUFFER") {
				t.Error("inc.md without source shows the unsaved text")
			}
			// the same buffer again, then a save: the saved text wins
			html(preview("inc.md", "# Inc BUFFER\n\nText.\n"))
			writeFiles(t, root, map[string]string{"inc.md": "# Inc SAVED AGAIN\n\nText.\n"})
			if h := html(preview("deck.md", nil)); strings.Contains(h, "BUFFER") || !strings.Contains(h, "Inc SAVED AGAIN") {
				t.Error("a save did not replace the unsaved text")
			}
			// a book: chapter a's unsaved text drops the anchor chapter b links
			html(preview("book/b.md", nil))
			if m := preview("book/a.md", "# A\n\n## Other\n\nAlpha BUFFER.\n"); !strings.Contains(fmt.Sprint(m["diagnostics"]), "a.md#part: no such anchor") {
				t.Errorf("chapter a's own source is not what was checked: %v", m["diagnostics"])
			}
			if h := html(preview("book/b.md", nil)); strings.Contains(h, "BUFFER") {
				t.Error("chapter b shows chapter a's unsaved text")
			}
			if h := html(preview("book/a.md", nil)); strings.Contains(h, "BUFFER") {
				t.Error("chapter a without source shows the unsaved text")
			}
		})
	}
}

// Issue #88: pictures that repeat are embedded once and named by their
// content, so changing which picture one slide shows patches that slide
// alone.
func TestNativeSessionPictureChangePatchesOneSlide(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	files := map[string]string{}
	for i, name := range []string{"p1", "p2", "q"} {
		files["img/"+name+".png"] = "\x89PNG\r\n\x1a\n" + strings.Repeat(string(rune('a'+i)), 3000)
	}
	var src strings.Builder
	src.WriteString("---\ntitle: Pictures\n---\n\n# Pictures\n")
	for i, name := range []string{"q", "p1", "q", "p1", "p2", "q", "p1", "p2"} {
		fmt.Fprintf(&src, "\n---\n\n## Slide %d\n\n![A picture](img/%s.png)\n", i+2, name)
	}
	files["talk.md"] = src.String()
	writeFiles(t, root, files)
	tool := nativePreviewTool(root)
	first := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "1"})
	if first["ok"] != true || !strings.Contains(first["html"].(string), "data-si-m-src=") {
		t.Fatalf("no shared pictures: %v", first["error"])
	}
	edit := strings.Replace(src.String(), "## Slide 3\n\n![A picture](img/p1.png)", "## Slide 3\n\n![A picture](img/p2.png)", 1)
	if edit == src.String() {
		t.Fatal("no edit")
	}
	got := nativeCall(t, tool, map[string]any{"protocol_version": 3, "path": "talk.md", "request_id": "2", "source": edit, "base_revision": first["page_revision"]})
	patch, _ := got["patch"].(map[string]any)
	if patch == nil {
		t.Fatalf("no patch: full_load %v", got["full_load"])
	}
	if slides := patch["slides"].([]map[string]any); len(slides) != 1 || slides[0]["id"] != "s3" {
		var ids []any
		for _, s := range slides {
			ids = append(ids, s["id"])
		}
		t.Errorf("patched %v, want s3 alone", ids)
	}
}
