package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/srcindex"
	"github.com/felipeg48/simple-ideas/internal/studio"
)

// NativeIndexProtocol is the version of si_native_index and si_native_rename
// (issue #66).
const NativeIndexProtocol = 1

// nativeIndexes keeps one project index per workspace for the life of si mcp,
// so a call after a typing pause reads only what changed.
var nativeIndexes = struct {
	sync.Mutex
	m map[string]*srcindex.Index
}{m: map[string]*srcindex.Index{}}

func nativeIndexFor(root string) *srcindex.Index {
	nativeIndexes.Lock()
	defer nativeIndexes.Unlock()
	ix := nativeIndexes.m[root]
	if ix == nil {
		ix = srcindex.New()
		nativeIndexes.m[root] = ix
	}
	return ix
}

type nativeIndexIn struct {
	ProtocolVersion int               `json:"protocol_version"`
	RequestID       string            `json:"request_id"`
	Buffers         map[string]string `json:"buffers"`
	Changed         []string          `json:"changed"`
	File            string            `json:"file"`
	Line            int               `json:"line"`
	Column          int               `json:"column"`
	NewName         string            `json:"new_name"`
	PosEncoding     string            `json:"position_encoding"` // utf-32 (default) or utf-16 (mcp_positions.go)
}

func nativeIndexTools(root string) []mcp.Tool {
	answer := func(a nativeIndexIn, ok bool, code, message string, extra map[string]any) (mcp.Result, error) {
		enc := posUTF32
		if a.PosEncoding == posUTF16 {
			enc = posUTF16
		}
		out := map[string]any{"ok": ok, "protocol_version": NativeIndexProtocol, "engine_version": version, "request_id": a.RequestID, "position_encoding": enc}
		for k, v := range extra {
			out[k] = v
		}
		if !ok {
			out["error"] = map[string]any{"code": code, "message": message}
		}
		return mcp.Result{Text: message, Structured: out}, nil
	}
	// load reads the arguments and brings the workspace's index up to date;
	// a refusal is its code and message. pos converts columns (a.Column is
	// already in runes).
	load := func(raw json.RawMessage) (a nativeIndexIn, res srcindex.Result, pos *nativePos, code, msg string) {
		if err := json.Unmarshal(raw, &a); err != nil {
			a.RequestID, a.PosEncoding = nativeEcho(raw)
			return a, res, pos, "invalid_request", err.Error()
		}
		if a.ProtocolVersion != NativeIndexProtocol {
			return a, res, pos, "incompatible_protocol", "native index protocol version 1 required"
		}
		if a.RequestID == "" {
			return a, res, pos, "invalid_request", "request_id is required"
		}
		for _, t := range a.Buffers {
			if len(t) > nativeMaxSource {
				return a, res, pos, "source_too_large", "a buffer is larger than the native source limit"
			}
		}
		ws, err := studio.OpenWorkspace(root)
		if err != nil {
			return a, res, pos, "workspace_error", err.Error()
		}
		clean := func(p string) (string, bool) {
			p = filepath.ToSlash(filepath.Clean(filepath.FromSlash(p)))
			for _, seg := range strings.Split(p, "/") {
				if seg == ".." || strings.HasPrefix(seg, ".") {
					return "", false
				}
			}
			_, err := ws.Resolve(p)
			return p, err == nil
		}
		const outside = "path is outside the selected workspace"
		bufs := map[string]string{}
		for p, t := range a.Buffers {
			c, ok := clean(p)
			if !ok {
				return a, res, pos, "outside_workspace", outside
			}
			bufs[c] = t
		}
		var only []string
		for _, p := range a.Changed {
			c, ok := clean(p)
			if !ok {
				return a, res, pos, "outside_workspace", outside
			}
			only = append(only, c)
		}
		if a.File != "" {
			c, ok := clean(a.File)
			if !ok {
				return a, res, pos, "outside_workspace", outside
			}
			a.File = c
		}
		pos, known := newNativePos(a.PosEncoding, nativeText(ws.Root, "", nil, bufs))
		if !known {
			return a, res, pos, "invalid_request", "position_encoding must be utf-32 or utf-16"
		}
		if res, err = nativeIndexFor(ws.Root).Update(ws.Root, bufs, only); err != nil {
			return a, res, pos, "internal", err.Error()
		}
		if a.File != "" {
			a.Column = pos.in(a.File, a.Line, a.Column)
		}
		return a, res, pos, "", ""
	}
	common := map[string]any{
		"protocol_version":  map[string]any{"type": "integer", "description": "must be 1"},
		"request_id":        map[string]any{"type": "string", "description": "opaque ID echoed in the result (required)"},
		"buffers":           map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "unsaved text by workspace-relative path; read in place of the saved files"},
		"changed":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "re-read only these paths (a changed buffer); absent: check every file's size and time"},
		"position_encoding": nativePosProp,
	}
	props := func(extra map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range common {
			out[k] = v
		}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	index := mcp.Tool{Name: "si_native_index", Title: "Project index: definitions and references", ReadOnly: true,
		Description: "Protocol 1: every Markdown and AsciiDoc file of the workspace (unsaved buffers in their place) as definitions (headings with their ids, anchors and ids, attributes, footnotes, link reference definitions) and references (xrefs and links to anchors, attribute uses, footnote uses, link references, includes, images, includes inside listings too), each with file, line, column, end_line, end_column (1-based, end exclusive; columns in Unicode scalar values, or UTF-16 code units with position_encoding utf-16). A reference that names a definition carries it as `definition`. With file, line and column: only what is at that place, with its definition and every reference to it (go to definition, find references). The index stays in memory between calls: pass `changed` to re-read one buffer.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version", "request_id"}, "properties": props(map[string]any{
			"file":   map[string]any{"type": "string", "description": "a workspace-relative file, for the symbol at line and column"},
			"line":   map[string]any{"type": "integer"},
			"column": map[string]any{"type": "integer"},
		})},
		CallContext: func(_ context.Context, raw json.RawMessage) (mcp.Result, error) {
			start := time.Now()
			a, res, pos, code, msg := load(raw)
			if code != "" {
				return answer(a, false, code, msg, nil)
			}
			reply := func(ok bool, code, msg string, extra map[string]any) (mcp.Result, error) {
				return answer(a, ok, code, msg, extra)
			}
			def := func(d *srcindex.Def) srcindex.Def { // d in the client's columns
				c := *d
				c.Range = pos.rng(d.File, d.Range)
				if d.IDRange != nil {
					r := pos.rng(d.File, *d.IDRange)
					c.IDRange = &r
				}
				return c
			}
			refs := make([]map[string]any, 0, len(res.Refs))
			withDef := func(r srcindex.Ref) map[string]any {
				r.Range = pos.rng(r.File, r.Range)
				m := map[string]any{"kind": r.Kind, "file": r.File, "line": r.Line, "column": r.Col, "end_line": r.EndLine, "end_column": r.EndCol}
				if r.Name != "" {
					m["name"] = r.Name
				}
				if r.Target != "" {
					m["target"] = r.Target
				}
				if d := res.Resolve(r); d != nil {
					dr := pos.rng(d.File, d.Range)
					m["definition"] = map[string]any{"kind": d.Kind, "file": d.File, "line": dr.Line, "column": dr.Col, "end_line": dr.EndLine, "end_column": dr.EndCol}
				}
				return m
			}
			extra := map[string]any{"files": res.Files, "read": res.Read}
			if a.File != "" {
				d, r := res.At(a.File, a.Line, a.Column)
				if r != nil {
					d = res.Resolve(*r)
					extra["reference"] = withDef(*r)
				}
				if d != nil {
					extra["definition"] = def(d)
					c := res.Canonical(d) // a heading named by the anchor above it: that anchor's references
					for _, o := range res.Refs {
						if t := res.Resolve(o); t != nil && t.File == c.File && t.Line == c.Line && t.Col == c.Col {
							refs = append(refs, withDef(o))
						}
					}
				}
				extra["references"] = refs
				extra["took_ms"] = time.Since(start).Milliseconds()
				return reply(true, "", "symbol", extra)
			}
			for _, r := range res.Refs {
				refs = append(refs, withDef(r))
			}
			defs := res.Defs
			if pos.enc != posUTF32 {
				defs = make([]srcindex.Def, len(res.Defs))
				for i := range res.Defs {
					defs[i] = def(&res.Defs[i])
				}
			}
			extra["definitions"], extra["references"] = defs, refs
			extra["took_ms"] = time.Since(start).Milliseconds()
			return reply(true, "", "project index", extra)
		}}
	rename := mcp.Tool{Name: "si_native_rename", Title: "Rename an id, attribute or footnote", ReadOnly: true,
		Description: "Protocol 1: the text edits that rename the anchor, id, attribute, footnote or link reference at file, line, column (a definition or a use of it) to new_name in every file of the workspace (unsaved buffers in their place). Nothing is written: apply the edits (file, line, column, end_line, end_column, new_text) in the editor. A heading id made from its title is refused (not_renamable): give the heading an explicit id first. Other codes: invalid_name, name_taken, nothing_here.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version", "request_id", "file", "line", "column", "new_name"}, "properties": props(map[string]any{
			"file":     map[string]any{"type": "string", "description": "workspace-relative file"},
			"line":     map[string]any{"type": "integer"},
			"column":   map[string]any{"type": "integer"},
			"new_name": map[string]any{"type": "string"},
		})},
		CallContext: func(_ context.Context, raw json.RawMessage) (mcp.Result, error) {
			a, res, pos, code, msg := load(raw)
			if code != "" {
				return answer(a, false, code, msg, nil)
			}
			reply := func(ok bool, code, msg string, extra map[string]any) (mcp.Result, error) {
				return answer(a, ok, code, msg, extra)
			}
			d, r := res.At(a.File, a.Line, a.Column)
			if r != nil {
				d = res.Resolve(*r)
			}
			if d == nil {
				return reply(false, "nothing_here", "no id, attribute or footnote with a definition at that place", nil)
			}
			edits, err := res.Rename(d, a.NewName)
			if err != nil {
				code := "invalid_request"
				if re, ok := err.(*srcindex.RenameError); ok {
					code = re.Code
				}
				return reply(false, code, err.Error(), nil)
			}
			for i := range edits {
				edits[i].Range = pos.rng(edits[i].File, edits[i].Range)
			}
			d = res.Canonical(d)
			return reply(true, "", "rename edits", map[string]any{"kind": d.Kind, "old_name": d.Name, "new_name": a.NewName, "edits": edits})
		}}
	return []mcp.Tool{index, rename}
}
