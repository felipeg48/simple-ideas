package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNativePreview(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "parts"), 0o700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"talk.md":           "---\ntype: article\ntitle: Preview\n---\n\n# Preview\n\n<!-- include: parts/text.md -->\n\n![Picture](parts/picture.svg)\n",
		"note.adoc":         "= A native note\n\nA paragraph from AsciiDoc.\n",
		"parts/text.md":     "The included sentence.\n",
		"parts/picture.svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><circle cx="5" cy="5" r="4"/></svg>`,
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tool := nativePreviewTool(root)
	call := func(s string) map[string]any {
		t.Helper()
		res, err := tool.CallContext(context.Background(), json.RawMessage(s))
		if err != nil {
			t.Fatal(err)
		}
		return res.Structured.(map[string]any)
	}
	good := call(`{"protocol_version":1,"path":"talk.md","request_id":"1"}`)
	if good["ok"] != true || good["engine_version"] != version || !strings.Contains(good["html"].(string), "The included sentence") || !strings.Contains(good["html"].(string), "data:image/svg+xml") {
		t.Fatalf("preview: %+v", good)
	}
	if _, err := os.Stat(filepath.Join(root, "html")); !os.IsNotExist(err) {
		t.Fatalf("preview wrote into project: %v", err)
	}
	var buildLog bytes.Buffer
	buildOut := t.TempDir()
	if code := run([]string{"build", filepath.Join(root, "talk.md"), "-o", buildOut, "--force", "--offline"}, &buildLog, &buildLog); code != exitOK {
		t.Fatalf("normal build: %s", buildLog.String())
	}
	built, err := os.ReadFile(filepath.Join(buildOut, "talk.html"))
	if err != nil {
		t.Fatal(err)
	}
	if good["html"] != string(built) {
		t.Error("native HTML differs from si build")
	}
	original, err := os.Stat(filepath.Join(root, "talk.md"))
	if err != nil {
		t.Fatal(err)
	}
	unsavedSource := "---\ntype: article\ntitle: Unsaved\n---\n\n# Unsaved\n\n<!-- include: parts/text.md -->\n\n![Picture](parts/picture.svg)\n"
	for _, protocol := range []int{1, 2} {
		request, _ := json.Marshal(map[string]any{"protocol_version": protocol, "path": "talk.md", "request_id": "unsaved", "source": unsavedSource})
		res, err := tool.CallContext(context.Background(), request)
		if err != nil {
			t.Fatal(err)
		}
		got := res.Structured.(map[string]any)
		if got["ok"] != true || got["revision"] != sourceRevision(unsavedSource) || !strings.Contains(got["html"].(string), "Unsaved") {
			t.Errorf("unsaved preview: %+v", got)
		}
		if protocol == 2 {
			bundle := got["bundle"].(map[string]any)
			bundleHTML, err := os.ReadFile(filepath.Join(bundle["dir"].(string), bundle["page"].(string)))
			if err != nil || string(bundleHTML) != got["html"] {
				t.Error("bundle page differs from returned HTML")
			}
			releaseNativeBundles([]string{got["bundle"].(map[string]any)["id"].(string)})
		}
	}
	savedRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(savedRoot, "parts"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"parts/text.md", "parts/picture.svg"} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(savedRoot, name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(savedRoot, "talk.md"), []byte(unsavedSource), 0o600); err != nil {
		t.Fatal(err)
	}
	var savedLog bytes.Buffer
	if code := run([]string{"build", filepath.Join(savedRoot, "talk.md"), "-o", filepath.Join(savedRoot, "html"), "--force", "--offline"}, &savedLog, &savedLog); code != exitOK {
		t.Fatalf("saved build: %s", savedLog.String())
	}
	savedHTML, err := os.ReadFile(filepath.Join(savedRoot, "html", "talk.html"))
	if err != nil {
		t.Fatal(err)
	}
	request, _ := json.Marshal(map[string]any{"protocol_version": 1, "path": "talk.md", "request_id": "unsaved-parity", "source": unsavedSource})
	parity, err := tool.CallContext(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if parity.Structured.(map[string]any)["html"] != string(savedHTML) {
		t.Error("unsaved preview differs from build after save")
	}
	current, err := os.Stat(filepath.Join(root, "talk.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !current.ModTime().Equal(original.ModTime()) {
		t.Error("unsaved preview changed the source file")
	}
	if raw, _ := os.ReadFile(filepath.Join(root, "talk.md")); strings.Contains(string(raw), "Unsaved") {
		t.Error("unsaved preview wrote editor text to the source file")
	}
	badSource := "---\ntype: deck\n---\n\n# Bad\n\n<!-- layout: nope -->\n"
	badRequest, _ := json.Marshal(map[string]any{"protocol_version": 1, "path": "talk.md", "request_id": "bad-source", "source": badSource})
	badResult, err := tool.CallContext(context.Background(), badRequest)
	if err != nil {
		t.Fatal(err)
	}
	badData := badResult.Structured.(map[string]any)
	if badData["ok"] != false || badData["diagnostics"].([]map[string]any)[0]["line"] != 7 {
		t.Errorf("unsaved diagnostics: %+v", badData)
	}
	escapeSource := "# Escape\n\n<!-- include: ../../secret.md -->\n"
	escapeRequest, _ := json.Marshal(map[string]any{"protocol_version": 1, "path": "talk.md", "request_id": "escape-source", "source": escapeSource})
	escapeResult, err := tool.CallContext(context.Background(), escapeRequest)
	if err != nil {
		t.Fatal(err)
	}
	if escapeResult.Structured.(map[string]any)["error"].(map[string]any)["code"] != "outside_workspace" {
		t.Error("unsaved source escaped workspace")
	}
	if err := os.WriteFile(filepath.Join(root, "parts", "text.md"), []byte("The revised sentence.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	revised := call(`{"protocol_version":1,"path":"talk.md","request_id":"revised"}`)
	if revised["ok"] != true || !strings.Contains(revised["html"].(string), "The revised sentence") || strings.Contains(revised["html"].(string), "The included sentence") {
		t.Error("a repeated preview did not reflect the saved edit")
	}
	userHome := t.TempDir()
	if err := os.WriteFile(filepath.Join(userHome, "si.conf"), []byte("theme: paper\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SI_HOME", userHome)
	isolated := call(`{"protocol_version":1,"path":"talk.md","request_id":"isolated"}`)
	if isolated["ok"] != true || isolated["html"] != revised["html"] {
		t.Error("native preview inherited the user's si.conf")
	}
	adoc := call(`{"protocol_version":1,"path":"note.adoc","request_id":"adoc"}`)
	if adoc["ok"] != true || !strings.Contains(adoc["html"].(string), "A paragraph from AsciiDoc") {
		t.Errorf("AsciiDoc preview failed: %+v", adoc["error"])
	}
	for request, code := range map[string]string{
		`{"protocol_version":3,"path":"talk.md","request_id":"2"}`:     "incompatible_protocol",
		`{"protocol_version":1,"path":"../other.md","request_id":"3"}`: "outside_workspace",
	} {
		got := call(request)
		if got["ok"] != false || got["error"].(map[string]any)["code"] != code {
			t.Errorf("%s: %+v", code, got)
		}
	}
	outside := filepath.Join(t.TempDir(), "secret.md")
	if err := os.WriteFile(outside, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link.md")); err != nil {
		t.Fatal(err)
	}
	if got := call(`{"protocol_version":1,"path":"link.md","request_id":"link"}`); got["error"].(map[string]any)["code"] != "outside_workspace" {
		t.Errorf("symlink escaped workspace: %+v", got["error"])
	}
	if err := os.WriteFile(filepath.Join(root, "escape.md"), []byte("# Escape\n\n<!-- include: ../../secret.md -->\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := call(`{"protocol_version":1,"path":"escape.md","request_id":"escape"}`); got["error"].(map[string]any)["code"] != "outside_workspace" {
		t.Errorf("include escaped workspace: %+v", got)
	}
	if err := os.WriteFile(filepath.Join(root, "font.md"), []byte("---\nfonts: body=file:/etc/passwd\n---\n# Font\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := call(`{"protocol_version":1,"path":"font.md","request_id":"font"}`); got["error"].(map[string]any)["code"] != "outside_workspace" {
		t.Errorf("font escaped workspace: %+v", got)
	}
	if err := os.WriteFile(filepath.Join(root, "bad.md"), []byte("---\ntype: deck\n---\n\n# Bad\n\n<!-- layout: nope -->\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	bad := call(`{"protocol_version":1,"path":"bad.md","request_id":"4"}`)
	ds := bad["diagnostics"].([]map[string]any)
	if bad["ok"] != false || len(ds) == 0 || ds[0]["file"] != "bad.md" || ds[0]["line"] != 7 || ds[0]["severity"] != "error" {
		t.Errorf("diagnostics: %+v", ds)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := tool.CallContext(ctx, json.RawMessage(`{"protocol_version":1,"path":"talk.md","request_id":"5"}`))
	if err != nil || res.Structured.(map[string]any)["error"].(map[string]any)["code"] != "cancelled" {
		t.Errorf("cancelled: %v %+v", err, res.Structured)
	}
}

// A page of a book previews as si build <book> writes it (issue #47): the
// book chrome and chapter number; _nav.md previews as the cover; unsaved
// text still counts; a 30-chapter book stays well under a second.
func TestNativePreviewBook(t *testing.T) {
	root := t.TempDir()
	book := filepath.Join(root, "book")
	os.Mkdir(book, 0o700)
	nav := "---\ntype: book\ntitle: The Long Book\n---\n\n"
	for i := 1; i <= 30; i++ {
		name := fmt.Sprintf("ch%02d.md", i)
		nav += fmt.Sprintf("- [Chapter %d](%s)\n", i, name)
		os.WriteFile(filepath.Join(book, name), []byte(fmt.Sprintf("# Chapter %d\n\nText of chapter %d.\n", i, i)), 0o600)
	}
	os.WriteFile(filepath.Join(book, "_nav.md"), []byte(nav), 0o600)
	tool := nativePreviewTool(root)
	call := func(s string) map[string]any {
		t.Helper()
		res, err := tool.CallContext(context.Background(), json.RawMessage(s))
		if err != nil {
			t.Fatal(err)
		}
		return res.Structured.(map[string]any)
	}
	start := time.Now()
	ch := call(`{"protocol_version":1,"path":"book/ch02.md","request_id":"1"}`)
	if took := time.Since(start); took > time.Second {
		t.Errorf("a 30-chapter book page took %v", took)
	}
	html, _ := ch["html"].(string)
	if ch["ok"] != true || !strings.Contains(html, "data-si-doc") || !strings.Contains(html, "The Long Book") || !strings.Contains(html, "Text of chapter 2.") {
		t.Fatalf("chapter preview: %v", ch["error"])
	}
	out := t.TempDir()
	var log bytes.Buffer
	if code := run([]string{"build", book, "-o", out, "--force", "--offline"}, &log, &log); code != exitOK {
		t.Fatal(log.String())
	}
	if built, _ := os.ReadFile(filepath.Join(out, "ch02.html")); string(built) != html {
		t.Error("the chapter differs from si build <book>")
	}
	if code := run([]string{"check", filepath.Join(book, "_nav.md")}, &log, &log); code != exitOK {
		t.Errorf("si check book/_nav.md checks a deck, not the book: %s", log.String())
	}
	cover := call(`{"protocol_version":1,"path":"book/_nav.md","request_id":"2"}`)
	if built, _ := os.ReadFile(filepath.Join(out, "index.html")); cover["ok"] != true || cover["html"] != string(built) {
		t.Errorf("_nav.md is not the cover: %v", cover["error"])
	}
	unsaved := call(`{"protocol_version":2,"path":"book/ch03.md","source":"# Chapter 3\n\nNot saved yet.\n","request_id":"3"}`)
	if h, _ := unsaved["html"].(string); unsaved["ok"] != true || !strings.Contains(h, "Not saved yet.") {
		t.Errorf("unsaved chapter: %v", unsaved["error"])
	}
	if b, _ := unsaved["bundle"].(map[string]any); b == nil || b["page"] != "ch03.html" {
		t.Errorf("bundle: %v", unsaved["bundle"])
	}
}
