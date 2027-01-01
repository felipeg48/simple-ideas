package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/srcindex"
)

// Column units of the native tools (issue #83, docs/native-preview.md):
// "utf-32", the default, counts Unicode scalar values (Go runes); "utf-16"
// counts UTF-16 code units, as NSString and LSP clients do. A request names
// its unit in position_encoding; every column in and out uses it. Columns
// are 1-based, end exclusive, either way.
const (
	posUTF32 = "utf-32"
	posUTF16 = "utf-16"
)

// nativeEcho reads what every native answer gives back, request_id and the
// column unit (position_encoding), from the arguments on their own: they are
// in the answer also when another argument has the wrong JSON type and the
// request as a whole could not be read (issue #88). An unknown or absent
// unit is utf-32.
func nativeEcho(raw json.RawMessage) (requestID, enc string) {
	var m map[string]json.RawMessage
	json.Unmarshal(raw, &m)
	json.Unmarshal(m["request_id"], &requestID)
	json.Unmarshal(m["position_encoding"], &enc)
	if enc != posUTF16 {
		enc = posUTF32
	}
	return requestID, enc
}

// nativePos converts columns of one request between runes (what si computes)
// and the client's unit. text gives a workspace-relative file's text as the
// request sees it (its unsaved source or buffer, else the saved file).
type nativePos struct {
	enc   string
	text  func(file string) string
	lines map[string][]string
}

// newNativePos checks a request's position_encoding ("" is utf-32); ok is
// false for an unknown one.
func newNativePos(enc string, text func(string) string) (*nativePos, bool) {
	switch enc {
	case "", posUTF32:
		return &nativePos{enc: posUTF32}, true
	case posUTF16:
		return &nativePos{enc: posUTF16, text: text, lines: map[string][]string{}}, true
	}
	return &nativePos{enc: posUTF32}, false
}

// nativeText is a text function for p: source for the file at rel (when the
// request sent one), buffers, else the file under root.
func nativeText(root, rel string, source *string, buffers map[string]string) func(string) string {
	rel = filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel)))
	return func(file string) string {
		if source != nil && file == rel {
			return *source
		}
		if t, ok := buffers[file]; ok {
			return t
		}
		b, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(file)))
		return string(b)
	}
}

func (p *nativePos) line(file string, n int) string {
	ls, ok := p.lines[file]
	if !ok {
		ls = strings.Split(p.text(file), "\n")
		p.lines[file] = ls
	}
	if n < 1 || n > len(ls) {
		return ""
	}
	return strings.TrimSuffix(ls[n-1], "\r")
}

// out is the client's column for rune column col of file's line.
func (p *nativePos) out(file string, line, col int) int {
	if p.enc == posUTF32 || col <= 0 {
		return col
	}
	return srcindex.UTF16Col(p.line(file, line), col)
}

// in is the rune column of the client's column col.
func (p *nativePos) in(file string, line, col int) int {
	if p.enc == posUTF32 || col <= 0 {
		return col
	}
	return srcindex.RuneCol(p.line(file, line), col)
}

// rng is r in the client's unit.
func (p *nativePos) rng(file string, r srcindex.Range) srcindex.Range {
	if p.enc == posUTF32 {
		return r
	}
	r.Col, r.EndCol = p.out(file, r.Line, r.Col), p.out(file, r.EndLine, r.EndCol)
	return r
}

// diags converts the column and end_column of diagnostics in place.
func (p *nativePos) diags(ds []map[string]any) {
	if p.enc == posUTF32 {
		return
	}
	for _, d := range ds {
		file, _ := d["file"].(string)
		line, _ := d["line"].(int)
		end, ok := d["end_line"].(int)
		if !ok {
			end = line
		}
		if c, ok := d["column"].(int); ok {
			d["column"] = p.out(file, line, c)
		}
		if c, ok := d["end_column"].(int); ok {
			d["end_column"] = p.out(file, end, c)
		}
	}
}

// nativePosProp is position_encoding in a tool's input schema.
var nativePosProp = map[string]any{"type": "string", "enum": []string{posUTF32, posUTF16},
	"description": "the column unit of every range in and out: utf-32 (default: Unicode scalar values) or utf-16 (UTF-16 code units, as NSString and LSP); 1-based, end exclusive"}

// source makes text the text of file (an edit's answered source).
func (p *nativePos) source(file, text string) {
	if p.enc != posUTF32 {
		p.lines[file] = strings.Split(text, "\n")
	}
}
