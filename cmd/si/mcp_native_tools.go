package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/mindmap"
	"github.com/felipeg48/simple-ideas/internal/motion"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/studio"
)

// The native editing tools share si_native_preview's contract
// (docs/native-preview.md): protocol_version 1, an echoed request_id, the
// engine version, and {code, message} errors. They work on the source text
// the client sends and never write to the workspace or open a listener.

// nativeMaxSource bounds the source text a native request may carry.
const nativeMaxSource = 8 << 20

type nativeIn struct {
	ProtocolVersion int     `json:"protocol_version"`
	RequestID       string  `json:"request_id"`
	Path            string  `json:"path"`
	Source          *string `json:"source"`
	PosEncoding     string  `json:"position_encoding"` // utf-32 (default) or utf-16 (mcp_positions.go)
}

type nativeFail struct {
	Code, Message string
	Diagnostics   []map[string]any
}

func nativeErr(code, format string, a ...any) *nativeFail {
	return &nativeFail{Code: code, Message: fmt.Sprintf(format, a...)}
}

// nativeHandler does one request: ws and abs are the checked workspace and
// path, src the source text (empty when the request sent none).
type nativeHandler func(ctx context.Context, ws *studio.Workspace, abs, src string, raw json.RawMessage) (map[string]any, *nativeFail)

type nativeSpec struct {
	name, title, about string
	exts               []string       // accepted path extensions
	needSource         bool           // the request must carry source
	readOnly           bool           // the tool changes nothing (every native tool writes nothing; edits answer new text)
	supersede          bool           // a newer request makes an older, slower answer superseded
	props              map[string]any // tool-specific input properties
}

// nativeTool wraps h in the shared request checks and answer envelope.
func nativeTool(root string, spec nativeSpec, h nativeHandler) mcp.Tool {
	var latest atomic.Uint64
	props := map[string]any{
		"protocol_version":  map[string]any{"type": "integer", "description": "must be 1"},
		"request_id":        map[string]any{"type": "string", "description": "opaque ID echoed in the result"},
		"path":              map[string]any{"type": "string", "description": "workspace-relative " + strings.Join(spec.exts, ", ") + " file"},
		"source":            map[string]any{"type": "string", "description": "the file's current text (unsaved edits included)"},
		"position_encoding": nativePosProp,
	}
	for k, v := range spec.props {
		props[k] = v
	}
	required := []string{"protocol_version", "request_id", "path"}
	if spec.needSource {
		required = append(required, "source")
	}
	tool := mcp.Tool{Name: spec.name, Title: spec.title, Description: spec.about, ReadOnly: true,
		Input: map[string]any{"type": "object", "required": required, "properties": props}}
	tool.CallContext = func(ctx context.Context, raw json.RawMessage) (mcp.Result, error) {
		seq := mcp.Arrival(ctx) // the newest read from the wire wins, not the goroutine that ran last
		for cur := latest.Load(); seq > cur && !latest.CompareAndSwap(cur, seq); cur = latest.Load() {
		}
		var in nativeIn
		var pos *nativePos // set once the file is known
		posRel := ""
		echoID, echoEnc := nativeEcho(raw)
		answer := func(data map[string]any, f *nativeFail) (mcp.Result, error) {
			out := map[string]any{"ok": f == nil, "protocol_version": NativePreviewProtocol, "engine_version": version, "request_id": echoID, "position_encoding": echoEnc}
			for k, v := range data {
				out[k] = v
			}
			msg := "ok"
			if f != nil {
				msg = f.Message
				out["error"] = map[string]any{"code": f.Code, "message": f.Message}
				ds := f.Diagnostics
				if ds == nil {
					ds = []map[string]any{}
				}
				out["diagnostics"] = ds
			} else if _, ok := out["diagnostics"]; !ok {
				out["diagnostics"] = []map[string]any{}
			}
			if pos != nil {
				if text, ok := out["source"].(string); ok && f == nil { // an edit's diagnostics are of the new text
					pos.source(posRel, text)
				}
				if ds, ok := out["diagnostics"].([]map[string]any); ok {
					pos.diags(ds)
				}
				out["position_encoding"] = pos.enc
			}
			return mcp.Result{Text: msg, Structured: out}, nil
		}
		if err := json.Unmarshal(raw, &in); err != nil {
			return answer(nil, nativeErr("invalid_request", "%v", err))
		}
		if in.ProtocolVersion != NativePreviewProtocol {
			return answer(nil, nativeErr("incompatible_protocol", "native protocol version %d required", NativePreviewProtocol))
		}
		if in.RequestID == "" {
			return answer(nil, nativeErr("invalid_request", "request_id is required"))
		}
		src := ""
		if in.Source != nil {
			src = *in.Source
		} else if spec.needSource {
			return answer(nil, nativeErr("invalid_request", "source is required"))
		}
		if len(src) > nativeMaxSource {
			return answer(nil, nativeErr("source_too_large", "source is larger than %d bytes", nativeMaxSource))
		}
		ws, err := studio.OpenWorkspace(root)
		if err != nil {
			return answer(nil, nativeErr("workspace_error", "%v", err))
		}
		abs, f := nativePath(ws, in.Path, spec.exts)
		if f != nil {
			return answer(nil, f)
		}
		var known bool
		posRel = ws.Rel(abs)
		if pos, known = newNativePos(in.PosEncoding, nativeText(ws.Root, posRel, in.Source, nil)); !known {
			return answer(nil, nativeErr("invalid_request", "position_encoding must be utf-32 or utf-16"))
		}
		if ctx.Err() != nil {
			return answer(nil, nativeErr("cancelled", "request cancelled"))
		}
		data, f := h(ctx, ws, abs, src, raw)
		if f == nil && ctx.Err() != nil {
			f = nativeErr("cancelled", "request cancelled")
		}
		if f == nil && spec.supersede && latest.Load() != seq {
			f = nativeErr("superseded", "a newer request superseded this one")
		}
		if f != nil {
			data = nil
		}
		return answer(data, f)
	}
	tool.Call = func(raw json.RawMessage) (mcp.Result, error) { return tool.CallContext(context.Background(), raw) }
	return tool
}

// nativePath resolves a workspace-relative path the way the Studio does:
// inside the workspace (symlinks included), no hidden segments, one of exts.
func nativePath(ws *studio.Workspace, rel string, exts []string) (string, *nativeFail) {
	if rel == "" {
		return "", nativeErr("invalid_request", "path is required")
	}
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.HasPrefix(seg, ".") {
			return "", nativeErr("outside_workspace", "path is outside the selected workspace")
		}
	}
	abs, err := ws.Resolve(rel)
	if err != nil {
		return "", nativeErr("outside_workspace", "path is outside the selected workspace")
	}
	if !slices.Contains(exts, strings.ToLower(filepath.Ext(abs))) {
		return "", nativeErr("invalid_path", "path must be a %s file", strings.Join(exts, ", "))
	}
	if st, err := os.Stat(abs); err == nil && st.IsDir() {
		return "", nativeErr("invalid_path", "path is a folder")
	}
	return abs, nil
}

var nativeDocExts = []string{".md", ".adoc", ".asciidoc"}

// nativeRelDiag turns deck problems into workspace-relative diagnostics
// (nativeDiag), the document at abs with the text src when the request sent
// source.
func nativeRelDiag(ws *studio.Workspace, abs string, src *string, ps []deck.Problem, severity string) []map[string]any {
	out := []map[string]any{}
	for _, p := range ps {
		out = append(out, nativeDiag(p, ws.Root, abs, src, severity))
	}
	return out
}

// nativeDiag is the one way a problem becomes a diagnostic, for every native
// tool (issue #85): its file relative to base (the workspace, or a session's
// snapshot of it), its line and the line's range. The parser and renderer
// name a file below the working folder relative to it (deck.Rel), so a
// relative problem file is read against the working folder, never against
// base: the answer is the same whatever folder the helper runs in. doc is
// the document asked for: a problem with no file, or one outside base, is
// doc's. The line is read from src when it is in doc and the request sent
// source, else from the file (issue #82: an include's problem is the
// include's, with its line's range).
func nativeDiag(p deck.Problem, base, doc string, src *string, severity string) map[string]any {
	file := p.File
	if file == "" {
		file = doc
	} else if !filepath.IsAbs(file) {
		file, _ = filepath.Abs(file)
	}
	r, err := filepath.Rel(base, file)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		file = doc
		r, _ = filepath.Rel(base, doc)
	}
	d := map[string]any{"file": filepath.ToSlash(r), "line": p.Line, "severity": severity, "message": p.Msg}
	if file == doc && src != nil {
		return nativeRangeIn(d, p, *src)
	}
	return nativeRange(d, p, file)
}

// nativeRange gives a diagnostic its range (issue #66): the problem's own
// columns when it has them (lint findings), else its line's text from the
// first to the last character that is not a space; file is where the line
// is read (an included file's problem is that file's). No line: no range.
func nativeRange(d map[string]any, p deck.Problem, file string) map[string]any {
	b, err := os.ReadFile(file)
	if err != nil {
		b = nil
	}
	return nativeRangeIn(d, p, string(b))
}

// nativeRangeIn is nativeRange with the file's text at hand. Columns are
// 1-based Unicode scalar values (runes), end exclusive.
func nativeRangeIn(d map[string]any, p deck.Problem, text string) map[string]any {
	if p.Line <= 0 {
		return d
	}
	d["end_line"] = p.Line
	if p.Col > 0 { // 1-based columns, end exclusive
		d["column"], d["end_column"] = p.Col, p.EndCol
		return d
	}
	d["column"], d["end_column"] = 1, 1
	lines := strings.Split(text, "\n")
	if p.Line <= len(lines) {
		l := strings.TrimRight(lines[p.Line-1], " \t\r")
		lead := len(l) - len(strings.TrimLeft(l, " \t"))
		d["column"] = lead + 1
		d["end_column"] = utf8.RuneCountInString(l) + 1
	}
	return d
}

// nativeParse parses the document at abs (src when the request sent source,
// else the saved file), offline and one at a time (the CLI's package settings).
func nativeParse(ws *studio.Workspace, abs string, src *string) (*deck.Deck, *nativeFail) {
	if finding, err := nativeUnsafeReference(ws.Root, abs); err != nil && !os.IsNotExist(err) {
		return nil, nativeErr("internal", "%v", err)
	} else if finding != nil {
		return nil, &nativeFail{Code: "outside_workspace", Message: "document references a file outside the selected workspace", Diagnostics: []map[string]any{finding}}
	}
	if src != nil {
		if f := nativeSourceRefs(ws, abs, *src); f != nil {
			return nil, f
		}
	}
	var d *deck.Deck
	var err error
	if src != nil {
		d, err = deck.ParseSource(abs, *src, deck.Meta{Type: "deck"})
	} else {
		d, err = deck.Parse(abs)
	}
	if err != nil {
		return nil, nativeErr("invalid_document", "%v", err)
	}
	return d, nil
}

// nativeSourceRefs runs nativeUnsafeReference over unsaved text.
func nativeSourceRefs(ws *studio.Workspace, abs, src string) *nativeFail {
	tmp, err := os.MkdirTemp("", "si-native-src-")
	if err != nil {
		return nativeErr("internal", "%v", err)
	}
	defer os.RemoveAll(tmp)
	// the text, at its own place relative to a stand-in root, so ../ counts the same
	rel, _ := filepath.Rel(ws.Root, abs)
	at := filepath.Join(tmp, rel)
	if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
		return nativeErr("internal", "%v", err)
	}
	if err := os.WriteFile(at, []byte(src), 0o600); err != nil {
		return nativeErr("internal", "%v", err)
	}
	finding, err := nativeUnsafeReference(tmp, at)
	if err != nil {
		return nativeErr("internal", "%v", err)
	}
	if finding != nil {
		return &nativeFail{Code: "outside_workspace", Message: "document references a file outside the selected workspace", Diagnostics: []map[string]any{finding}}
	}
	return nil
}

// nativeLocked runs f as a native render (nativeShared): offline, a private
// SI_HOME, beside other native renders. Paths are absolute: no working folder.
func nativeLocked(ws *studio.Workspace, f func()) error {
	return nativeShared(f)
}

func sourceRevision(s string) string {
	sum := sha256.Sum256([]byte(s))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ---- si_native_motion (issue #35) ----

func nativeMotionTool(root string) mcp.Tool {
	return nativeTool(root, nativeSpec{
		name: "si_native_motion", title: "Read or edit a Motion canvas for a native client",
		about: "Versioned, in-memory Motion view: the SVG canvas's frames and parts, and one optional internal/motion op applied to the source. Answers the new source, the model and the slide snippet; nothing is saved.",
		exts:  []string{".svg"}, needSource: true,
		props: map[string]any{"op": map[string]any{"type": "object", "description": "a Motion op: kind blank|add-frame|del-frame|look|timing|name|add-shape|del-shape, frame, part, index, look, dur, ease, name, shape"}},
	}, func(ctx context.Context, ws *studio.Workspace, abs, src string, raw json.RawMessage) (map[string]any, *nativeFail) {
		var a struct {
			Op *motion.Op `json:"op"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, nativeErr("invalid_request", "%v", err)
		}
		out, err := studio.NativeMotion(ws, abs, src, a.Op)
		if err != nil {
			return nil, nativeErr("invalid_operation", "%v", err)
		}
		return map[string]any{"source": out["text"], "revision": sourceRevision(out["text"].(string)), "model": out["model"], "snippet": out["snippet"]}, nil
	})
}

// ---- si_native_mindmap (issue #38) ----

var mindmapFenceRE = regexp.MustCompile("^\\s*(```+|~~~+)\\s*mindmap\\b")

func nativeMindmapTool(root string) mcp.Tool {
	return nativeTool(root, nativeSpec{
		name: "si_native_mindmap", title: "Read or edit a mind map for a native client",
		about: "Versioned, lossless mind map model of a type: mindmap page or a ```mindmap fence, and one optional internal/mindmap op applied in memory, as the web Studio's map editor does. Answers the new source and the refreshed maps; nothing is saved.",
		exts:  nativeDocExts, needSource: true,
		props: map[string]any{
			"line": map[string]any{"type": "integer", "description": "a line inside the ```mindmap fence to read or edit; 0 or absent: the page itself"},
			"op":   map[string]any{"type": "object", "description": "a map op: kind add-child|add-sibling|delete|delete-many|rename|set|move|up|down|pos|tidy|meta|add-map|copy, map, path, text, field, value, to, index, x, y, branch, paths"},
		},
	}, func(ctx context.Context, ws *studio.Workspace, abs, src string, raw json.RawMessage) (map[string]any, *nativeFail) {
		var a struct {
			Line int         `json:"line"`
			Op   *mindmap.Op `json:"op"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, nativeErr("invalid_request", "%v", err)
		}
		if a.Line < 0 {
			return nil, nativeErr("invalid_selector", "line must be 0 or a line of a ```mindmap fence")
		}
		if a.Line > 0 {
			if _, ok := mindmap.FenceAt(src, a.Line); !ok {
				return nil, nativeErr("invalid_selector", "no mind map fence at line %d", a.Line)
			}
		}
		if f := nativeSourceRefs(ws, abs, src); f != nil {
			return nil, f
		}
		var out map[string]any
		var err error
		if lerr := nativeLocked(ws, func() { out, err = studio.NativeMindmap(ws, abs, src, a.Line, a.Op) }); lerr != nil {
			return nil, nativeErr("internal", "%v", lerr)
		}
		if err != nil {
			return nil, nativeErr("invalid_operation", "%v", err)
		}
		if c, ok := out["copy"]; ok {
			return map[string]any{"copy": c, "source": src, "revision": sourceRevision(src)}, nil
		}
		text := out["text"].(string)
		var fences []int
		for i, l := range strings.Split(text, "\n") {
			if mindmapFenceRE.MatchString(l) {
				if _, ok := mindmap.FenceAt(text, i+2); ok {
					fences = append(fences, i+1)
				}
			}
		}
		if fences == nil {
			fences = []int{}
		}
		res := map[string]any{"source": text, "revision": sourceRevision(text), "maps": out["maps"], "front": out["front"],
			"fence": out["fence"], "fences": fences, "select": out["select"], "data": out["data"], "opts": out["opts"], "problems": out["problems"]}
		if l, ok := out["fenceLine"]; ok {
			res["fence_line"] = l
		}
		return res, nil
	})
}

// ---- si_native_theme_preview (issue #40) ----

var cssURLRE = regexp.MustCompile(`url\(\s*['"]?([^'")]+)`)

func nativeThemeTool(root string) mcp.Tool {
	return nativeTool(root, nativeSpec{
		name: "si_native_theme_preview", title: "Preview an unsaved theme for a native client",
		about: "Versioned, in-memory Theme view: the specimen deck drawn with the CSS source, its declared and effective light and dark tokens (the extended built-in underneath) and the checks, as the web Studio's Theme view answers. An optional op edits a token, name or extends first. A newer request supersedes older ones; nothing is saved.",
		exts:  []string{".css"}, needSource: true, supersede: true,
		props: map[string]any{"op": map[string]any{"type": "object", "description": "optional: {token, mode: light|dark, value} or {field: name|extends, value}"}},
	}, func(ctx context.Context, ws *studio.Workspace, abs, src string, raw json.RawMessage) (map[string]any, *nativeFail) {
		var a struct {
			Op *studio.ThemeOp `json:"op"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, nativeErr("invalid_request", "%v", err)
		}
		for _, m := range cssURLRE.FindAllStringSubmatch(src, -1) {
			ref := strings.TrimSpace(m[1])
			if ref == "" || strings.HasPrefix(ref, "data:") || strings.HasPrefix(ref, "#") || strings.Contains(ref, "://") {
				continue
			}
			ref, _, _ = strings.Cut(ref, "?")
			ref, _, _ = strings.Cut(ref, "#")
			p := filepath.Join(filepath.Dir(abs), filepath.FromSlash(ref))
			rel, err := filepath.Rel(ws.Root, p)
			if filepath.IsAbs(ref) || err != nil {
				return nil, nativeErr("outside_workspace", "theme references a file outside the selected workspace: %s", ref)
			}
			if _, err := ws.Resolve(filepath.ToSlash(rel)); err != nil {
				return nil, nativeErr("outside_workspace", "theme references a file outside the selected workspace: %s", ref)
			}
		}
		var out map[string]any
		var err error
		if lerr := nativeLocked(ws, func() { out, err = studio.NativeTheme(ws, abs, src, a.Op) }); lerr != nil {
			return nil, nativeErr("internal", "%v", lerr)
		}
		if err != nil {
			return nil, nativeErr("invalid_operation", "%v", err)
		}
		if out["html"] == "" {
			return nil, nativeErr("invalid_theme", "the theme CSS could not be read as a theme layer")
		}
		return map[string]any{"source": out["text"], "revision": sourceRevision(out["text"].(string)), "html": out["html"],
			"name": out["name"], "extends": out["extends"], "light": out["light"], "dark": out["dark"],
			"effective_light": out["effLight"], "effective_dark": out["effDark"], "issues": out["issues"], "extra_css": out["extra"]}, nil
	})
}

// ---- si_native_outline (issue #36) ----

func nativeOutlineTool(root string) mcp.Tool {
	return nativeTool(root, nativeSpec{
		name: "si_native_outline", title: "Presenter outline of a deck for a native client",
		about: "Versioned presenter outline of one slide deck: every slide with its build step count and every (slide, step) position in deck order, the Notes: script and Points:, and the [CLICK] cue text said at each position, from the same parser and renderer as the HTML. Position hashes (#N or #N.K) are the deck runtime's own navigation. source is optional (the saved file when absent).",
		exts:  nativeDocExts,
	}, func(ctx context.Context, ws *studio.Workspace, abs, src string, raw json.RawMessage) (map[string]any, *nativeFail) {
		var a nativeIn
		json.Unmarshal(raw, &a)
		if a.Source == nil {
			if st, err := os.Stat(abs); err != nil || st.IsDir() {
				return nil, nativeErr("invalid_path", "document does not exist")
			}
		}
		rel := ws.Rel(abs)
		var d *deck.Deck
		var f *nativeFail
		var res render.Result
		var facts []studio.SlideFacts
		if err := nativeLocked(ws, func() {
			if d, f = nativeParse(ws, abs, a.Source); f != nil {
				return
			}
			if d.IsDoc() {
				f = nativeErr("unsupported_document", "%s is a %s, not a slide deck", rel, d.Meta.Type)
				return
			}
			res = render.Deck(d, render.Options{Ctx: ctx})
			facts = studio.NativeSlides(ws, d)
		}); err != nil {
			return nil, nativeErr("internal", "%v", err)
		}
		if f != nil {
			return nil, f
		}
		ds := append(nativeRelDiag(ws, abs, a.Source, res.Problems, "error"), nativeRelDiag(ws, abs, a.Source, res.Warnings, "warning")...)
		seen := map[string]int{}
		slides := make([]map[string]any, 0, len(d.Slides))
		positions := []map[string]any{}
		for i, s := range d.Slides {
			fact := facts[i]
			n := i + 1
			steps := 0
			if i < len(res.SlideSteps) {
				steps = res.SlideSteps[i]
			}
			k := fact.File + "\x00" + fact.Title
			seen[k]++
			sum := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d", k, seen[k])))
			cues := make([][]string, steps+2) // [step] the words said there; [steps+1] the click to the next slide
			click := 0
			for _, p := range s.Parts() {
				if p.Click {
					click++
				}
				if c := min(click, steps+1); p.Text != "" {
					cues[c] = append(cues[c], p.Text)
				}
			}
			slidePos := []map[string]any{}
			for step := 0; step <= steps; step++ {
				hash := fmt.Sprintf("#%d", n)
				if step > 0 {
					hash += fmt.Sprintf(".%d", step)
				}
				pos := map[string]any{"index": len(positions), "slide": n, "step": step, "hash": hash, "say": strings.Join(cues[step], " ")}
				positions = append(positions, pos)
				slidePos = append(slidePos, pos)
			}
			voices := []map[string]any{}
			for _, v := range s.Voices {
				voices = append(voices, map[string]any{"speaker": v.Speaker, "notes": v.Notes, "points": v.Points, "minutes": v.Minutes})
			}
			slides = append(slides, map[string]any{"id": fmt.Sprintf("s%d", n), "key": hex.EncodeToString(sum[:6]), "index": n,
				"title": fact.Title, "file": fact.File, "line": fact.Line, "steps": steps, "minutes": fact.Minutes,
				"notes": s.Notes, "points": s.Points, "voices": voices, "cues": strings.Count(s.Notes, "[CLICK]"),
				"positions": slidePos, "exit_say": strings.Join(cues[steps+1], " ")})
		}
		return map[string]any{"path": rel, "title": d.Meta.Title, "slides": slides, "positions": positions, "diagnostics": ds}, nil
	})
}

// ---- si_native_slide (issue #37) ----

func nativeSlideTool(root string) mcp.Tool {
	return nativeTool(root, nativeSpec{
		name: "si_native_slide", title: "Slide inspector facts and edits for a native client",
		about: "Versioned slide inspector of the web Studio: without edit, every slide's facts (index, file, line, title, layout, transition, background, class, eyebrow, minutes, words, clicks, steps) and the source revision; with edit {field, value} and slide {line, revision}, the source with that one slide directive set (layout, transition, background, class, eyebrow; an empty value removes it). The slide must be in path itself: a slide from an included file is edited by sending that file. Nothing is saved.",
		exts:  nativeDocExts, needSource: true,
		props: map[string]any{
			"slide": map[string]any{"type": "object", "description": "{line, revision}: the slide's first line in path, and the revision of the source the line was read from"},
			"edit":  map[string]any{"type": "object", "description": "{field: layout|transition|background|class|eyebrow, value}"},
		},
	}, func(ctx context.Context, ws *studio.Workspace, abs, src string, raw json.RawMessage) (map[string]any, *nativeFail) {
		var a struct {
			Slide *struct {
				File     string `json:"file"`
				Line     int    `json:"line"`
				Revision string `json:"revision"`
			} `json:"slide"`
			Edit *struct {
				Field string `json:"field"`
				Value string `json:"value"`
			} `json:"edit"`
		}
		if err := json.Unmarshal(raw, &a); err != nil {
			return nil, nativeErr("invalid_request", "%v", err)
		}
		rel := ws.Rel(abs)
		rev := sourceRevision(src)
		inspect := func(text string) (*deck.Deck, []studio.SlideFacts, []map[string]any, *nativeFail) {
			var d *deck.Deck
			var f *nativeFail
			var res render.Result
			var facts []studio.SlideFacts
			if err := nativeLocked(ws, func() {
				if d, f = nativeParse(ws, abs, &text); f != nil {
					return
				}
				if d.IsDoc() {
					f = nativeErr("unsupported_document", "%s is a %s, not a slide deck", rel, d.Meta.Type)
					return
				}
				res = render.Deck(d, render.Options{Ctx: ctx})
				facts = studio.NativeSlides(ws, d)
			}); err != nil {
				return nil, nil, nil, nativeErr("internal", "%v", err)
			}
			if f != nil {
				return nil, nil, nil, f
			}
			return d, facts, append(nativeRelDiag(ws, abs, &text, res.Problems, "error"), nativeRelDiag(ws, abs, &text, res.Warnings, "warning")...), nil
		}
		d, facts, ds, f := inspect(src)
		if f != nil {
			return nil, f
		}
		if a.Edit == nil {
			return map[string]any{"source": src, "revision": rev, "slides": facts, "diagnostics": ds}, nil
		}
		if a.Slide == nil {
			return nil, nativeErr("invalid_locator", "slide {line, revision} is required with edit")
		}
		if a.Slide.Revision != rev {
			return nil, nativeErr("stale_revision", "the slide was located in another revision of the source")
		}
		if a.Slide.File != "" && a.Slide.File != rel {
			return nil, nativeErr("included_slide", "the slide is in %s: send that file as path and source to edit it", a.Slide.File)
		}
		field, value := a.Edit.Field, strings.TrimSpace(a.Edit.Value)
		if !slices.Contains(studio.InspectorFields, field) {
			return nil, nativeErr("invalid_field", "field must be one of %s", strings.Join(studio.InspectorFields, ", "))
		}
		switch first, _, _ := strings.Cut(value, " "); {
		case value == "":
		case field == "layout" && !slices.Contains(deck.Layouts, value):
			return nil, nativeErr("invalid_value", "layout %q is not one of %s", value, strings.Join(deck.Layouts, ", "))
		case field == "transition" && !slices.Contains(deck.Transitions, first):
			return nil, nativeErr("invalid_value", "transition %q is not one of %s", value, strings.Join(deck.Transitions, ", "))
		}
		index := -1
		for i, s := range d.Slides {
			if s.File == abs && s.Line == a.Slide.Line {
				if index >= 0 {
					return nil, nativeErr("ambiguous_locator", "two slides start at line %d", a.Slide.Line)
				}
				index = i
			}
		}
		if index < 0 {
			return nil, nativeErr("invalid_locator", "no slide of %s starts at line %d", rel, a.Slide.Line)
		}
		end := strings.Count(src, "\n") + 1
		for _, s := range d.Slides[index+1:] {
			if s.File == abs && s.Line > a.Slide.Line {
				end = s.Line - 1
				break
			}
		}
		next, err := studio.SetDirective(src, a.Slide.Line, end, field, value)
		if err != nil {
			return nil, nativeErr("invalid_value", "%v", err)
		}
		d2, facts2, ds2, f := inspect(next)
		if f != nil {
			return nil, f
		}
		// the edit must land on that slide and nowhere else: same slides, the
		// field set, no new problem
		got := map[string]string{}
		if len(d2.Slides) == len(d.Slides) {
			s := facts2[index]
			got = map[string]string{"layout": s.Layout, "transition": s.Transition, "background": s.Background, "class": s.Class, "eyebrow": s.Eyebrow}
		}
		if len(d2.Slides) != len(d.Slides) || strings.Join(strings.Fields(got[field]), " ") != strings.Join(strings.Fields(value), " ") {
			return nil, nativeErr("unsupported", "the %s directive cannot be set on this slide in this format", field)
		}
		errs := func(ds []map[string]any) int {
			n := 0
			for _, d := range ds {
				if d["severity"] == "error" {
					n++
				}
			}
			return n
		}
		if errs(ds2) > errs(ds) {
			return nil, &nativeFail{Code: "invalid_value", Message: fmt.Sprintf("%s %q makes the slide invalid", field, value), Diagnostics: ds2}
		}
		return map[string]any{"source": next, "revision": sourceRevision(next), "slides": facts2, "slide": facts2[index], "diagnostics": ds2}, nil
	})
}

// nativeTools are the versioned tools for native clients.
func nativeTools(root string) []mcp.Tool {
	return append([]mcp.Tool{nativePreviewTool(root), nativeMotionTool(root), nativeMindmapTool(root),
		nativeThemeTool(root), nativeOutlineTool(root), nativeSlideTool(root), nativeCatalogTool(root)},
		append(nativeSessionTools(root), nativeIndexTools(root)...)...)
}

func nativeCatalogTool(root string) mcp.Tool {
	t := mcp.Tool{Name: "si_native_catalog", Title: "Native authoring catalog", ReadOnly: true,
		Description: "Versioned, read-only properties, directives, insertable blocks, document types, the AsciiDoc catalog (blocks, styles, admonitions, macros, attributes, table and list options, each with where it applies and an Asciidoctor docs link), lint rules and extensions (si's and the workspace si.conf's) from si's rules. Needs no workspace file or network.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version"}, "properties": map[string]any{
			"protocol_version": map[string]any{"type": "integer", "description": "must be 1"},
			"request_id":       map[string]any{"type": "string", "description": "optional opaque ID echoed in the result"},
		}},
		Call: func(raw json.RawMessage) (mcp.Result, error) {
			var a struct {
				ProtocolVersion int `json:"protocol_version"`
			}
			requestID, enc := nativeEcho(raw)
			fail := func(code, msg string) (mcp.Result, error) {
				return mcp.Result{Text: msg, Structured: map[string]any{"ok": false, "protocol_version": 1, "engine_version": version, "request_id": requestID, "position_encoding": enc, "error": map[string]any{"code": code, "message": msg}}}, nil
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return fail("invalid_request", err.Error())
			}
			if a.ProtocolVersion != 1 {
				return fail("incompatible_protocol", "native catalog protocol version 1 required")
			}
			catalog := studio.CatalogFor(root) // the project's si.conf lint rules and extensions too
			return mcp.Result{Text: "authoring catalog", Structured: map[string]any{"ok": true, "protocol_version": 1, "engine_version": version, "request_id": requestID, "position_encoding": enc, "revision": catalog.Revision, "properties": catalog.Properties, "directives": catalog.Directives, "blocks": catalog.Blocks, "types": catalog.Types,
				"asciidoc": catalog.AsciiDoc, "lint": catalog.Lint, "extensions": catalog.Extensions}}, nil
		}}
	return t
}
