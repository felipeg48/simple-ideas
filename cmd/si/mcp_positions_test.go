package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/srcindex"
)

// Every native tool echoes request_id, the catalog too (issue #79).
func TestNativeCatalogRequestID(t *testing.T) {
	tool := indexTool(t, t.TempDir(), "si_native_catalog")
	tool.CallContext = func(_ context.Context, raw json.RawMessage) (mcp.Result, error) { return tool.Call(raw) }
	if got := nativeCall(t, tool, map[string]any{"protocol_version": 1, "request_id": "cat"}); got["ok"] != true || got["request_id"] != "cat" {
		t.Errorf("catalog: %v", got["error"])
	}
	if got := nativeCall(t, tool, map[string]any{"protocol_version": 2, "request_id": "cat2"}); nativeCode(got) != "incompatible_protocol" || got["request_id"] != "cat2" {
		t.Errorf("catalog refusal: %v", got)
	}
}

// Outline diagnostics name the included file, its line and a non-empty
// range, as the preview's do (issue #82).
func TestNativeOutlineIncludeDiagnostics(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"main.adoc":      "= Main\n\n== Intro\n\nText.\n\ninclude::parts/one.adoc[]\n",
		"parts/one.adoc": "== Part one\n\nFirst.\n\nMore.\n\nSee <<nowhere>>.\n",
	})
	diag := func(tool string) string {
		got := nativeCall(t, indexTool(t, root, tool), map[string]any{"protocol_version": 1, "request_id": "o", "path": "main.adoc"})
		b, _ := json.Marshal(got["diagnostics"])
		return string(b)
	}
	outline, preview := diag("si_native_outline"), diag("si_native_preview")
	if outline != preview || !strings.Contains(outline, `"column":1,"end_column":17,"end_line":7,"file":"parts/one.adoc","line":7`) {
		t.Errorf("outline %s\npreview %s", outline, preview)
	}
}

// Columns in runes (utf-32, the default) and in UTF-16 code units, with
// emoji (two units), combining marks and CJK (one unit each) before the
// ranges (issue #83): diagnostics, the index, rename edits and the column a
// request sends.
func TestNativePositionEncoding(t *testing.T) {
	root := t.TempDir()
	// line 3: Été (E + combining acute), a CJK word, an emoji, then the anchor
	doc := "= Doc\n\nE\u0301te\u0301 日本 🎉 [[intro-anchor]]\n== Intro\n\nSee 🧪 <<intro-anchor>> and 🎉🎉 <<nowhere>>.\n"
	writeFiles(t, root, map[string]string{"a.adoc": doc})
	line3, line6 := strings.Split(doc, "\n")[2], strings.Split(doc, "\n")[5]
	runeCol := func(l, sub string) int { return len([]rune(l[:strings.Index(l, sub)])) + 1 }
	u16Col := func(l, sub string) int {
		return len(utf16.Encode([]rune(l[:strings.Index(l, sub)]))) + 1
	}
	ix, rn := indexTool(t, root, "si_native_index"), indexTool(t, root, "si_native_rename")
	for _, enc := range []string{"", "utf-32", "utf-16"} {
		col := runeCol
		if enc == "utf-16" {
			col = u16Col
		}
		args := map[string]any{"protocol_version": 1, "request_id": "p", "position_encoding": enc}
		got := nativeCall(t, ix, args)
		if got["ok"] != true || (enc != "" && got["position_encoding"] != enc) {
			t.Fatalf("%q index: %v", enc, got["error"])
		}
		var anchor srcindex.Def
		for _, d := range got["definitions"].([]srcindex.Def) {
			if d.Kind == srcindex.KindAnchor {
				anchor = d
			}
		}
		if anchor.Col != col(line3, "intro-anchor") || anchor.EndCol != anchor.Col+len("intro-anchor") {
			t.Errorf("%q anchor at %d-%d", enc, anchor.Col, anchor.EndCol)
		}
		// the cursor on the xref, in the request's unit
		at := map[string]any{"file": "a.adoc", "line": 6, "column": col(line6, "intro-anchor") + 2}
		for k, v := range args {
			at[k] = v
		}
		got = nativeCall(t, ix, at)
		if r, _ := got["reference"].(map[string]any); r == nil || r["column"] != col(line6, "intro-anchor") {
			t.Errorf("%q symbol at the xref: %v", enc, got["reference"])
		}
		at["new_name"] = "début"
		got = nativeCall(t, rn, at)
		edits, _ := got["edits"].([]srcindex.Edit)
		if got["ok"] != true || len(edits) != 2 || edits[0].Col != col(line3, "intro-anchor") || edits[1].Col != col(line6, "intro-anchor") {
			t.Errorf("%q rename: %v %v", enc, got["error"], edits)
		}
		// the xref warning: the line's text, from the first to the last character
		args["path"] = "a.adoc"
		for _, tool := range []string{"si_native_preview", "si_native_outline"} {
			got = nativeCall(t, indexTool(t, root, tool), args)
			ds, _ := got["diagnostics"].([]map[string]any)
			end := len([]rune(line6)) + 1
			if enc == "utf-16" {
				end = u16Col(line6+"$", "$")
			}
			if len(ds) != 1 || ds[0]["column"] != 1 || ds[0]["end_column"] != end {
				t.Errorf("%q %s diagnostics: %v", enc, tool, ds)
			}
		}
	}
	if got := nativeCall(t, ix, map[string]any{"protocol_version": 1, "request_id": "p", "position_encoding": "utf-8"}); nativeCode(got) != "invalid_request" {
		t.Errorf("an unknown encoding: %v", got)
	}
}

func TestUTF16Columns(t *testing.T) {
	l := "a🎉b"
	for rc, uc := range map[int]int{1: 1, 2: 2, 3: 4, 4: 5, 6: 7} {
		if got := srcindex.UTF16Col(l, rc); got != uc {
			t.Errorf("UTF16Col(%d) = %d, want %d", rc, got, uc)
		}
		if got := srcindex.RuneCol(l, uc); got != rc {
			t.Errorf("RuneCol(%d) = %d, want %d", uc, got, rc)
		}
	}
	if srcindex.RuneCol(l, 3) != 2 { // inside the pair: the emoji
		t.Error("a column inside a surrogate pair")
	}
}

// An anchor above a heading: the heading is a definition of that id too, a
// rename from either is the anchor's, and ids take Unicode letters (#82).
func TestNativeAnchorAboveHeading(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"a.adoc": "= Doc\n\n[[one-anchor]]\n== Part one 🧪\n\nSee <<one-anchor>>.\n"})
	got := nativeCall(t, indexTool(t, root, "si_native_index"), map[string]any{"protocol_version": 1, "request_id": "i"})
	kinds := []string{}
	for _, d := range got["definitions"].([]srcindex.Def) {
		if d.Name == "one-anchor" {
			kinds = append(kinds, d.Kind)
		}
	}
	if strings.Join(kinds, ",") != "anchor,heading" {
		t.Errorf("definitions of one-anchor: %v", kinds)
	}
	for _, at := range []map[string]any{{"line": 3, "column": 4}, {"line": 4, "column": 5}} { // the anchor, the heading's title
		args := map[string]any{"protocol_version": 1, "request_id": "r", "file": "a.adoc", "new_name": "début"}
		for k, v := range at {
			args[k] = v
		}
		got := nativeCall(t, indexTool(t, root, "si_native_rename"), args)
		edits, _ := got["edits"].([]srcindex.Edit)
		if got["ok"] != true || len(edits) != 2 || edits[0].Line != 3 || edits[1].Line != 6 {
			t.Errorf("rename from %v: %v %v", at, got["error"], edits)
		}
		// si draws the Unicode id and resolves the xref to it
		src := srcindex.Apply("= Doc\n\n[[one-anchor]]\n== Part one 🧪\n\nSee <<one-anchor>>.\n", edits)
		got = nativeCall(t, indexTool(t, root, "si_native_preview"), map[string]any{"protocol_version": 1, "request_id": "p", "path": "a.adoc", "source": src})
		if ds, _ := got["diagnostics"].([]map[string]any); got["ok"] != true || len(ds) != 0 || !strings.Contains(got["html"].(string), `id="début"`) {
			t.Errorf("the renamed document: %v %v", got["error"], ds)
		}
	}
}

// Issue #88: every native tool echoes request_id and names its
// position_encoding, also when an argument has the wrong JSON type.
func TestNativeEnvelopeOnEveryAnswer(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"talk.md": "# T\n"})
	for _, tool := range mcpTools(root) {
		if !strings.HasPrefix(tool.Name, "si_native_") {
			continue
		}
		for _, args := range []string{
			`{"protocol_version":"3","request_id":"rid","path":"talk.md"}`,
			`{"request_id":"rid","protocol_version":1,"path":7,"paths":"x","bundles":3,"buffers":[],"position_encoding":"utf-16"}`,
			`{"protocol_version":1,"request_id":"rid"}`,
			`{"protocol_version":3,"request_id":"rid"}`,
			`{"protocol_version":1,"request_id":"rid","path":"talk.md","source":"# T\n","position_encoding":"utf-16"}`,
		} {
			call := tool.CallContext
			if call == nil {
				call = func(_ context.Context, raw json.RawMessage) (mcp.Result, error) { return tool.Call(raw) }
			}
			res, err := call(context.Background(), json.RawMessage(args))
			if err != nil {
				t.Fatalf("%s %s: %v", tool.Name, args, err)
			}
			m := res.Structured.(map[string]any)
			if m["request_id"] != "rid" {
				t.Errorf("%s %s: request_id %v", tool.Name, args, m["request_id"])
			}
			want := posUTF32
			if strings.Contains(args, posUTF16) {
				want = posUTF16
			}
			if m["position_encoding"] != want {
				t.Errorf("%s %s: position_encoding %v, want %s (ok %v)", tool.Name, args, m["position_encoding"], want, m["ok"])
			}
		}
	}
}
