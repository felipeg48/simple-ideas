package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mcp"
)

func indexTool(t *testing.T, root, name string) mcp.Tool {
	t.Helper()
	for _, tl := range nativeTools(root) {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("no tool %s", name)
	return mcp.Tool{}
}

// si_native_index and si_native_rename (issue #66): definitions and
// references with ranges, a buffer in place of its file, rename edits with
// nothing written.
func TestNativeIndexAndRename(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "book.adoc"), []byte("= B\n:product: Harbor\n\ninclude::one.adoc[]\n\n[[setup]]\n== Set up\n\nUse {product}.\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "one.adoc"), []byte("== One\n\nSee <<setup>>.\n"), 0o644)
	before := snapshotDir(t, dir)

	ix := indexTool(t, dir, "si_native_index")
	got := nativeCall(t, ix, map[string]any{"protocol_version": 1, "request_id": "r1"})
	if got["ok"] != true || got["request_id"] != "r1" {
		t.Fatalf("index: %v", got)
	}
	b, _ := json.Marshal(got["references"])
	if !strings.Contains(string(b), `"name":"setup"`) || !strings.Contains(string(b), `"definition":{"column":3,"end_column":8,"end_line":6,"file":"book.adoc"`) {
		t.Errorf("references: %s", b)
	}

	// the symbol under the cursor, from an unsaved buffer
	got = nativeCall(t, ix, map[string]any{"protocol_version": 1, "request_id": "r2", "buffers": map[string]string{"one.adoc": "== One\n\nNow <<setup>> and <<setup,again>>.\n"},
		"changed": []string{"one.adoc"}, "file": "one.adoc", "line": 3, "column": 8})
	if refs, _ := got["references"].([]map[string]any); len(refs) != 2 || got["read"] != 1 {
		t.Errorf("symbol: %v", got)
	}

	rn := indexTool(t, dir, "si_native_rename")
	got = nativeCall(t, rn, map[string]any{"protocol_version": 1, "request_id": "r3", "file": "book.adoc", "line": 9, "column": 7, "new_name": "brand"})
	if got["ok"] != true || got["old_name"] != "product" {
		t.Fatalf("rename: %v", got)
	}
	if edits, _ := json.Marshal(got["edits"]); strings.Count(string(edits), `"new_text":"brand"`) != 2 {
		t.Errorf("edits: %s", edits)
	}
	for args, code := range map[string]string{
		`{"protocol_version":1,"request_id":"x","file":"one.adoc","line":1,"column":4,"new_name":"x"}`:    "not_renamable",
		`{"protocol_version":1,"request_id":"x","file":"book.adoc","line":2,"column":1,"new_name":"x"}`:   "nothing_here",
		`{"protocol_version":1,"request_id":"x","file":"../x.adoc","line":1,"column":1,"new_name":"x"}`:   "outside_workspace",
		`{"protocol_version":2,"file":"book.adoc","line":6,"column":4,"new_name":"x"}`:                    "incompatible_protocol",
		`{"protocol_version":1,"request_id":"x","file":"book.adoc","line":6,"column":4,"new_name":"a b"}`: "invalid_name",
		`{"protocol_version":1,"file":"book.adoc","line":6,"column":4,"new_name":"x"}`:                    "invalid_request",
		`{"protocol_version":1,"request_id":"x","file":".git/x.adoc","line":1,"column":1,"new_name":"x"}`: "outside_workspace",
	} {
		var m map[string]any
		json.Unmarshal([]byte(args), &m)
		if c := nativeCode(nativeCall(t, rn, m)); c != code {
			t.Errorf("%s: code %q, want %q", args, c, code)
		}
	}
	big := nativeCall(t, ix, map[string]any{"protocol_version": 1, "request_id": "x", "buffers": map[string]string{"a.md": strings.Repeat("x", nativeMaxSource+1)}})
	if nativeCode(big) != "source_too_large" || big["request_id"] != "x" {
		t.Errorf("big buffer: %v", big)
	}
	if after := snapshotDir(t, dir); len(after) != len(before) || after["book.adoc"] != before["book.adoc"] {
		t.Error("a tool wrote to the workspace")
	}
}

// Every diagnostic has a range: its own columns, else its line's text.
func TestNativeRange(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.md")
	os.WriteFile(f, []byte("# T\n\n  some text  \n"), 0o644)
	d := nativeRange(map[string]any{}, deck.Problem{Line: 3}, f)
	if d["column"] != 3 || d["end_column"] != 12 || d["end_line"] != 3 {
		t.Errorf("line range: %v", d)
	}
	d = nativeRange(map[string]any{}, deck.Problem{Line: 3, Col: 5, EndCol: 9}, f)
	if d["column"] != 5 || d["end_column"] != 9 {
		t.Errorf("own range: %v", d)
	}
}
