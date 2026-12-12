package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/studio"
)

// NativePreviewProtocol is independent of the MCP transport version. Clients
// must require an exact match before displaying a preview.
const NativePreviewProtocol = 1

// nativePreviewTool takes a private snapshot before calling the ordinary build
// path. This keeps generated files out of the project and gives each request a
// consistent set of source files even while the editor saves a newer version.
func nativePreviewTool(root string) mcp.Tool {
	var latest atomic.Uint64
	tool := mcp.Tool{
		Name: "si_native_preview", Title: "Preview a document for a native client", ReadOnly: true,
		Description: "Versioned, listener-free HTML preview and structured diagnostics for one document. The workspace is the si mcp directory. No generated files are written there. A newer request supersedes older requests.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version", "path", "request_id"}, "properties": map[string]any{
			"protocol_version": map[string]any{"type": "integer", "description": "must be 1"},
			"path":             map[string]any{"type": "string", "description": "workspace-relative .md, .adoc or .asciidoc file"},
			"request_id":       map[string]any{"type": "string", "description": "opaque ID echoed in the result; use a new ID for every edit"},
		}},
		CallContext: func(ctx context.Context, raw json.RawMessage) (mcp.Result, error) {
			var a struct {
				ProtocolVersion int    `json:"protocol_version"`
				Path            string `json:"path"`
				RequestID       string `json:"request_id"`
			}
			seq := latest.Add(1)
			answer := func(ok bool, html string, ds []map[string]any, code, message string) (mcp.Result, error) {
				if ds == nil {
					ds = []map[string]any{}
				}
				data := map[string]any{"ok": ok, "protocol_version": NativePreviewProtocol, "engine_version": version,
					"request_id": a.RequestID, "diagnostics": ds}
				if ok {
					data["html"] = html
				} else {
					data["error"] = map[string]any{"code": code, "message": message}
				}
				return mcp.Result{Text: message, Structured: data}, nil
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return answer(false, "", nil, "invalid_request", err.Error())
			}
			if a.ProtocolVersion != NativePreviewProtocol {
				return answer(false, "", nil, "incompatible_protocol", "native preview protocol version 1 required")
			}
			if a.RequestID == "" {
				return answer(false, "", nil, "invalid_request", "request_id is required")
			}
			ws, err := studio.OpenWorkspace(root)
			if err != nil {
				return answer(false, "", nil, "workspace_error", err.Error())
			}
			path, err := ws.Resolve(a.Path)
			if err != nil {
				return answer(false, "", nil, "outside_workspace", "path is outside the selected workspace")
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".md", ".adoc", ".asciidoc":
			default:
				return answer(false, "", nil, "invalid_path", "path must name a Markdown or AsciiDoc document")
			}
			if st, err := os.Stat(path); err != nil || st.IsDir() {
				return answer(false, "", nil, "invalid_path", "document does not exist")
			}
			if err := ctx.Err(); err != nil {
				return answer(false, "", nil, "cancelled", "request cancelled")
			}
			tmp, err := os.MkdirTemp("", "si-native-preview-")
			if err != nil {
				return answer(false, "", nil, "internal", err.Error())
			}
			defer os.RemoveAll(tmp)
			snapshot := filepath.Join(tmp, "workspace")
			if err := copyNativeWorkspace(ctx, ws.Root, snapshot); err != nil {
				if ctx.Err() != nil {
					return answer(false, "", nil, "cancelled", "request cancelled")
				}
				return answer(false, "", nil, "snapshot_error", err.Error())
			}
			rel, _ := filepath.Rel(ws.Root, path)
			copyPath := filepath.Join(snapshot, rel)
			if finding, err := nativeUnsafeReference(snapshot, copyPath); err != nil {
				return answer(false, "", nil, "snapshot_error", err.Error())
			} else if finding != nil {
				return answer(false, "", []map[string]any{finding}, "outside_workspace", "document references a file outside the selected workspace")
			}
			// Render first for source-position diagnostics. Build below supplies the
			// canonical HTML with precisely the normal build options and page list.
			mcpMu.Lock()
			priorDir, err := os.Getwd()
			if err != nil {
				mcpMu.Unlock()
				return answer(false, "", nil, "internal", err.Error())
			}
			priorHome, hadHome := os.LookupEnv("SI_HOME")
			if err := os.Chdir(snapshot); err != nil {
				mcpMu.Unlock()
				return answer(false, "", nil, "internal", err.Error())
			}
			if err := os.Setenv("SI_HOME", filepath.Join(tmp, "home")); err != nil {
				os.Chdir(priorDir)
				mcpMu.Unlock()
				return answer(false, "", nil, "internal", err.Error())
			}
			wasOffline := deck.Offline
			defer func() {
				deck.Offline = wasOffline
				if hadHome {
					os.Setenv("SI_HOME", priorHome)
				} else {
					os.Unsetenv("SI_HOME")
				}
				os.Chdir(priorDir)
				mcpMu.Unlock()
			}()
			deck.Offline = true
			d, err := deck.Parse(copyPath)
			if err != nil {
				return answer(false, "", []map[string]any{{"file": filepath.ToSlash(rel), "line": 0, "severity": "error", "message": err.Error()}}, "invalid_document", err.Error())
			}
			res := render.Deck(d, render.Options{})
			diagnostics := make([]map[string]any, 0, len(res.Problems)+len(res.Warnings))
			add := func(ps []deck.Problem, severity string) {
				for _, p := range ps {
					file := p.File
					if !filepath.IsAbs(file) {
						file, _ = filepath.Abs(file)
					}
					r, e := filepath.Rel(snapshot, file)
					if e != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
						r = rel
					}
					diagnostics = append(diagnostics, map[string]any{"file": filepath.ToSlash(r), "line": p.Line, "severity": severity, "message": p.Msg})
				}
			}
			add(res.Problems, "error")
			add(res.Warnings, "warning")
			if len(res.Problems) > 0 {
				return answer(false, "", diagnostics, "invalid_document", "document has errors")
			}
			if ctx.Err() != nil {
				return answer(false, "", nil, "cancelled", "request cancelled")
			}
			var output bytes.Buffer
			code := run([]string{"build", copyPath, "-o", filepath.Join(tmp, "output"), "--force", "--offline"}, &output, &output)
			if code != exitOK {
				return answer(false, "", diagnostics, "build_failed", strings.TrimSpace(output.String()))
			}
			html, err := os.ReadFile(filepath.Join(tmp, "output", d.Name+".html"))
			if err != nil {
				return answer(false, "", diagnostics, "build_failed", err.Error())
			}
			if ctx.Err() != nil {
				return answer(false, "", nil, "cancelled", "request cancelled")
			}
			if latest.Load() != seq {
				return answer(false, "", nil, "superseded", "a newer preview request superseded this one")
			}
			return answer(true, string(html), diagnostics, "", "preview ready")
		},
	}
	tool.Call = func(raw json.RawMessage) (mcp.Result, error) {
		return tool.CallContext(context.Background(), raw)
	}
	return tool
}

var nativeRefPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)<!--\s*(?:include|svg|image|video|audio):\s*([^\s>]+)`),
	regexp.MustCompile(`!?\[[^]]*\]\(([^)\s]+)`),
	regexp.MustCompile(`(?i)\b(?:include|image|video|audio)::([^\s\[]+)\[`),
	regexp.MustCompile(`(?i)^\s*(?:theme|background|poster|runbook|demos|repo):\s*(\S+)`),
	regexp.MustCompile(`(?i)\brepo=([^\s]+)`),
	regexp.MustCompile(`(?i)\bfile:(/[^\s,;]+)`),
}

// Reject local references that would leave the snapshot before invoking the
// general parser/renderer. A workspace snapshot never follows source symlinks.
func nativeUnsafeReference(root, selected string) (map[string]any, error) {
	queue, seen := []string{selected}, map[string]bool{}
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		if seen[path] {
			continue
		}
		seen[path] = true
		raw, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		} // the parser reports a missing include
		if err != nil {
			return nil, err
		}
		for i, line := range strings.Split(string(raw), "\n") {
			for patternIndex, pattern := range nativeRefPatterns {
				for _, match := range pattern.FindAllStringSubmatch(line, -1) {
					ref := strings.Trim(match[1], `"'`)
					if ref == "" || strings.HasPrefix(ref, "#") || strings.HasPrefix(ref, "data:") || strings.Contains(ref, "://") || strings.HasPrefix(ref, "mailto:") {
						continue
					}
					ref, _, _ = strings.Cut(ref, "?")
					ref, _, _ = strings.Cut(ref, "#")
					abs := ref
					if !filepath.IsAbs(abs) {
						abs = filepath.Join(filepath.Dir(path), filepath.FromSlash(ref))
					}
					rel, e := filepath.Rel(root, abs)
					if e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
						if patternIndex == 0 && strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "<!-- include:") {
							switch strings.ToLower(filepath.Ext(abs)) {
							case ".md", ".adoc", ".asciidoc":
								queue = append(queue, abs)
							}
						}
						continue
					}
					file, _ := filepath.Rel(root, path)
					return map[string]any{"file": filepath.ToSlash(file), "line": i + 1, "severity": "error", "message": "local reference leaves the workspace: " + ref}, nil
				}
			}
		}
	}
	return nil, nil
}

func copyNativeWorkspace(ctx context.Context, root, dest string) error {
	return filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dest, rel), 0o700)
		}
		if !entry.Type().IsRegular() {
			return nil
		} // symlinks are never followed
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(filepath.Join(dest, rel), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		closeErr := out.Close()
		if err != nil {
			return err
		}
		return closeErr
	})
}
