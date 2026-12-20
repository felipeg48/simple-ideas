package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/felipeg48/simple-ideas/internal/config"
	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/studio"
)

// NativePreviewProtocol is independent of the MCP transport version. Clients
// must require an exact match before displaying a preview.
const NativePreviewProtocol = 1

// NativeBundleProtocol is si_native_preview with an asset bundle: the build's
// whole output folder (the page and every file it links: videos, audio,
// captions, linked files) kept for the client to copy (docs/native-preview.md).
const NativeBundleProtocol = 2

// nativeBundleKeep is how many published bundles live at once; publishing
// another removes the oldest.
const nativeBundleKeep = 4

// nativeBundles are the published preview bundles of this si mcp process, in
// publishing order, under one private folder removed when the process ends.
var nativeBundles struct {
	sync.Mutex
	root string
	ids  []string
}

// publishNativeBundle moves a build output folder into the bundle folder.
func publishNativeBundle(output, id string) (string, error) {
	nativeBundles.Lock()
	defer nativeBundles.Unlock()
	if nativeBundles.root == "" {
		root, err := os.MkdirTemp("", "si-native-bundles-")
		if err != nil {
			return "", err
		}
		nativeBundles.root = root
	}
	dir := filepath.Join(nativeBundles.root, id)
	if err := os.Rename(output, dir); err != nil {
		return "", err
	}
	nativeBundles.ids = append(nativeBundles.ids, id)
	for len(nativeBundles.ids) > nativeBundleKeep {
		os.RemoveAll(filepath.Join(nativeBundles.root, nativeBundles.ids[0]))
		nativeBundles.ids = nativeBundles.ids[1:]
	}
	return dir, nil
}

// releaseNativeBundles removes the bundles a client is done with.
func releaseNativeBundles(ids []string) {
	nativeBundles.Lock()
	defer nativeBundles.Unlock()
	for _, id := range ids {
		if i := slices.Index(nativeBundles.ids, id); i >= 0 {
			os.RemoveAll(filepath.Join(nativeBundles.root, id))
			nativeBundles.ids = slices.Delete(nativeBundles.ids, i, i+1)
		}
	}
}

// removeNativeBundles removes every bundle: si mcp is ending.
func removeNativeBundles() {
	nativeBundles.Lock()
	defer nativeBundles.Unlock()
	if nativeBundles.root != "" {
		os.RemoveAll(nativeBundles.root)
	}
	nativeBundles.root, nativeBundles.ids = "", nil
}

// nativeManifest lists a bundle's regular files: slash paths, sizes, SHA-256.
func nativeManifest(dir string) ([]map[string]any, error) {
	files := []map[string]any{}
	err := filepath.WalkDir(dir, func(path string, e os.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		h := sha256.New()
		n, err := io.Copy(h, f)
		if err != nil {
			return err
		}
		files = append(files, map[string]any{"path": filepath.ToSlash(rel), "size": n, "sha256": hex.EncodeToString(h.Sum(nil))})
		return nil
	})
	return files, err
}

// nativePreviewTool takes a private snapshot before calling the ordinary build
// path. This keeps generated files out of the project and gives each request a
// consistent set of source files even while the editor saves a newer version.
func nativePreviewTool(root string) mcp.Tool {
	var latest atomic.Uint64
	tool := mcp.Tool{
		Name: "si_native_preview", Title: "Preview a document for a native client", ReadOnly: true,
		Description: "Versioned, listener-free HTML preview and structured diagnostics for one document. The workspace is the si mcp directory. No generated files are written there. A newer request supersedes older requests. Protocol 2 also answers a bundle: a private folder holding the page and every copied file it links (videos, audio, captions, linked files) with a manifest; it lives until released, until 4 newer bundles exist, or until si mcp ends.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version", "path", "request_id"}, "properties": map[string]any{
			"protocol_version": map[string]any{"type": "integer", "description": "1 (the HTML) or 2 (the HTML and an asset bundle)"},
			"release":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "protocol 2: IDs of earlier bundles the client has copied and no longer needs"},
			"path":             map[string]any{"type": "string", "description": "workspace-relative .md, .adoc or .asciidoc file"},
			"source":           map[string]any{"type": "string", "description": "optional current editor text, including unsaved changes (at most 8 MiB)"},
			"request_id":       map[string]any{"type": "string", "description": "opaque ID echoed in the result; use a new ID for every edit"},
		}},
		CallContext: func(ctx context.Context, raw json.RawMessage) (mcp.Result, error) {
			var a struct {
				ProtocolVersion int      `json:"protocol_version"`
				Path            string   `json:"path"`
				Source          *string  `json:"source"`
				RequestID       string   `json:"request_id"`
				Release         []string `json:"release"`
			}
			seq := latest.Add(1)
			var bundle map[string]any
			answer := func(ok bool, html string, ds []map[string]any, code, message string) (mcp.Result, error) {
				if ds == nil {
					ds = []map[string]any{}
				}
				proto := NativePreviewProtocol
				if a.ProtocolVersion == NativeBundleProtocol {
					proto = NativeBundleProtocol
				}
				data := map[string]any{"ok": ok, "protocol_version": proto, "engine_version": version,
					"supported_protocols": []int{NativePreviewProtocol, NativeBundleProtocol},
					"request_id":          a.RequestID, "diagnostics": ds}
				if ok {
					data["html"] = html
					if a.Source != nil {
						data["revision"] = sourceRevision(*a.Source)
					}
					if bundle != nil {
						data["bundle"] = bundle
					}
				} else {
					data["error"] = map[string]any{"code": code, "message": message}
				}
				return mcp.Result{Text: message, Structured: data}, nil
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return answer(false, "", nil, "invalid_request", err.Error())
			}
			if a.ProtocolVersion != NativePreviewProtocol && a.ProtocolVersion != NativeBundleProtocol {
				return answer(false, "", nil, "incompatible_protocol", "native preview protocol version 1 or 2 required")
			}
			releaseNativeBundles(a.Release)
			if a.RequestID == "" {
				return answer(false, "", nil, "invalid_request", "request_id is required")
			}
			if a.Source != nil && len(*a.Source) > nativeMaxSource {
				return answer(false, "", nil, "source_too_large", fmt.Sprintf("source is larger than %d bytes", nativeMaxSource))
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
			if a.Source != nil {
				if err := os.WriteFile(copyPath, []byte(*a.Source), 0o600); err != nil {
					return answer(false, "", nil, "snapshot_error", err.Error())
				}
			}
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
			if g := deck.FindGuide(copyPath, snapshot); g != nil && !g.IsCourse() {
				if r, ok := nativeGuidePage(g, copyPath, snapshot, rel, a.ProtocolVersion == NativeBundleProtocol, seq); ok {
					if r.code == "" && latest.Load() != seq {
						return answer(false, "", nil, "superseded", "a newer preview request superseded this one")
					}
					bundle = r.bundle
					if r.code != "" {
						return answer(false, "", r.diagnostics, r.code, r.message)
					}
					return answer(true, r.html, r.diagnostics, "", "preview ready")
				}
			}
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
			if a.ProtocolVersion == NativeBundleProtocol {
				out := filepath.Join(tmp, "output")
				os.Remove(filepath.Join(out, ".si-build.json"))
				if d.Name != "index" {
					os.Remove(filepath.Join(out, "index.html"))
				}
				id := fmt.Sprintf("b%d-%d", os.Getpid(), seq)
				dir, err := publishNativeBundle(out, id)
				if err != nil {
					return answer(false, "", diagnostics, "internal", err.Error())
				}
				files, err := nativeManifest(dir)
				if err != nil {
					releaseNativeBundles([]string{id})
					return answer(false, "", diagnostics, "internal", err.Error())
				}
				bundle = map[string]any{"id": id, "dir": dir, "page": d.Name + ".html", "files": files}
			}
			return answer(true, string(html), diagnostics, "", "preview ready")
		},
	}
	tool.Call = func(raw json.RawMessage) (mcp.Result, error) {
		return tool.CallContext(context.Background(), raw)
	}
	return tool
}

// nativeGuideResult is the preview of a page of a book, guide or site.
type nativeGuideResult struct {
	html, code, message string
	diagnostics         []map[string]any
	bundle              map[string]any
}

// nativeGuidePage previews file as si build <guide folder> writes it: the
// guide's chrome, contents, numbering and cross-references (issue #47). The
// guide's own file (_nav.md, _site.md) previews as the cover or first page.
// ok is false when file is not a page of g (an orphan): the caller renders it
// alone. The whole guide is rendered (numbers and links need every page) but
// only the one page is written.
func nativeGuidePage(g *deck.Guide, file, snapshot, rel string, wantBundle bool, seq uint64) (nativeGuideResult, bool) {
	target, want := file, ""
	if b := filepath.Base(file); b == deck.NavFile || b == deck.SiteFile {
		if g.IsBook() {
			want = "index.html" // the cover
		} else {
			target = g.Home()
		}
	}
	for _, f := range append([]string{filepath.Join(g.Dir, deck.NavFile), filepath.Join(g.Dir, deck.SiteFile)}, append(g.Pages, g.Unlisted()...)...) {
		if f == file {
			continue // checked by the caller
		}
		if finding, err := nativeUnsafeReference(snapshot, f); err != nil || finding != nil { // every page is rendered: none may reach outside
			r := nativeGuideResult{code: "outside_workspace", message: "a page of the guide references a file outside the selected workspace", diagnostics: []map[string]any{}}
			if finding != nil {
				r.diagnostics = append(r.diagnostics, finding)
			} else {
				r.code, r.message = "snapshot_error", err.Error()
			}
			return r, true
		}
	}
	pages, probs, warns := render.RenderGuide(g, render.Options{Media: render.MediaInline, Config: config.Load(filepath.Join(g.Dir, "si.conf"))})
	var page *render.GuidePage
	for i := range pages {
		if (want != "" && pages[i].Rel == want) || (want == "" && pages[i].File == target) {
			page = &pages[i]
		}
	}
	if page == nil {
		return nativeGuideResult{}, false
	}
	r := nativeGuideResult{diagnostics: []map[string]any{}}
	add := func(ps []deck.Problem, severity string) {
		for _, p := range ps {
			f := p.File
			if !filepath.IsAbs(f) {
				f, _ = filepath.Abs(f)
			}
			rp, e := filepath.Rel(snapshot, f)
			if e != nil || rp == ".." || strings.HasPrefix(rp, ".."+string(filepath.Separator)) {
				rp = rel
			}
			r.diagnostics = append(r.diagnostics, map[string]any{"file": filepath.ToSlash(rp), "line": p.Line, "severity": severity, "message": p.Msg})
		}
	}
	add(probs, "error")
	add(warns, "warning")
	if len(probs) > 0 {
		r.code, r.message = "invalid_document", "document has errors"
		return r, true
	}
	r.html = string(page.Result.HTML)
	if !wantBundle {
		return r, true
	}
	out, err := os.MkdirTemp("", "si-native-guide-")
	if err == nil {
		dest := filepath.Join(out, filepath.FromSlash(page.Rel))
		err = os.MkdirAll(filepath.Dir(dest), 0o755)
		for _, m := range page.Result.Media {
			if err == nil {
				err = copyFile(m.Src, filepath.Join(filepath.Dir(dest), filepath.FromSlash(m.Rel)))
			}
		}
		if err == nil && render.UsesShared(page.Result.HTML) {
			err = render.WriteShared(out)
		}
		if err == nil {
			err = os.WriteFile(dest, page.Result.HTML, 0o644)
		}
	}
	id := fmt.Sprintf("b%d-%d", os.Getpid(), seq)
	var dir string
	var files []map[string]any
	if err == nil {
		dir, err = publishNativeBundle(out, id)
	}
	if err == nil {
		if files, err = nativeManifest(dir); err != nil {
			releaseNativeBundles([]string{id})
		}
	}
	if err != nil {
		os.RemoveAll(out)
		r.code, r.message = "internal", err.Error()
		return r, true
	}
	r.bundle = map[string]any{"id": id, "dir": dir, "page": page.Rel, "files": files}
	return r, true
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
