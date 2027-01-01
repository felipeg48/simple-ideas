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
	"github.com/felipeg48/simple-ideas/internal/serve"
	"github.com/felipeg48/simple-ideas/internal/studio"
	"github.com/felipeg48/simple-ideas/internal/videdit"
)

// NativePreviewProtocol is independent of the MCP transport version. Clients
// must require an exact match before displaying a preview.
const NativePreviewProtocol = 1

// NativeBundleProtocol is si_native_preview with an asset bundle: the build's
// whole output folder (the page and every file it links: videos, audio,
// captions, linked files) kept for the client to copy (docs/native-preview.md).
const NativeBundleProtocol = 2

// nativeBundleKeep is how many protocol-2 bundles live at once; publishing
// another removes the oldest. A protocol-3 bundle is replaced by the next
// bundle of the same document instead.
const nativeBundleKeep = 4

// nativeBundles are the published preview bundles of this si mcp process, in
// publishing order, under one private folder removed when the process ends.
// docs[i] is the document of a protocol-3 bundle ("" for protocol 2).
var nativeBundles struct {
	sync.Mutex
	root      string
	ids, docs []string
}

var nativeBundleSeq atomic.Uint64

// publishNativeBundle moves a build output folder into the bundle folder.
// With doc set, the document's older bundle goes; without, the oldest
// protocol-2 bundle past nativeBundleKeep.
func publishNativeBundle(output, doc string) (id, dir string, err error) {
	nativeBundles.Lock()
	defer nativeBundles.Unlock()
	if nativeBundles.root == "" {
		root, err := os.MkdirTemp("", "si-native-bundles-")
		if err != nil {
			return "", "", err
		}
		nativeBundles.root = root
	}
	id = fmt.Sprintf("b%d-%d", os.Getpid(), nativeBundleSeq.Add(1))
	dir = filepath.Join(nativeBundles.root, id)
	if err := os.Rename(output, dir); err != nil {
		return "", "", err
	}
	drop := func(i int) {
		os.RemoveAll(filepath.Join(nativeBundles.root, nativeBundles.ids[i]))
		nativeBundles.ids = slices.Delete(nativeBundles.ids, i, i+1)
		nativeBundles.docs = slices.Delete(nativeBundles.docs, i, i+1)
	}
	if doc != "" {
		if i := slices.Index(nativeBundles.docs, doc); i >= 0 {
			drop(i)
		}
	}
	nativeBundles.ids = append(nativeBundles.ids, id)
	nativeBundles.docs = append(nativeBundles.docs, doc)
	for n := 0; ; n = 0 {
		first := -1
		for i, d := range nativeBundles.docs {
			if d == "" {
				n++
				if first < 0 {
					first = i
				}
			}
		}
		if n <= nativeBundleKeep {
			break
		}
		drop(first)
	}
	return id, dir, nil
}

// releaseNativeBundles removes the bundles a client is done with and
// reports how many it removed (unknown ids are skipped).
func releaseNativeBundles(ids []string) (n int) {
	nativeBundles.Lock()
	defer nativeBundles.Unlock()
	for _, id := range ids {
		if i := slices.Index(nativeBundles.ids, id); i >= 0 {
			n++
			os.RemoveAll(filepath.Join(nativeBundles.root, id))
			nativeBundles.ids = slices.Delete(nativeBundles.ids, i, i+1)
			nativeBundles.docs = slices.Delete(nativeBundles.docs, i, i+1)
		}
	}
	return n
}

// removeNativeBundles removes every bundle and session folder: si mcp is
// ending.
func removeNativeBundles() {
	nativeBundles.Lock()
	if nativeBundles.root != "" {
		os.RemoveAll(nativeBundles.root)
	}
	nativeBundles.root, nativeBundles.ids, nativeBundles.docs = "", nil, nil
	nativeBundles.Unlock()
	endNativeSessions()
}

// nativeManifest lists a bundle's regular files: slash paths, sizes, SHA-256.
// media maps a path to its content-addressed name (SHA-256 and extension):
// such a file is not read again, and its entry names it.
func nativeManifest(dir string, media map[string]string) ([]map[string]any, error) {
	files := []map[string]any{}
	err := filepath.WalkDir(dir, func(path string, e os.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		if name, ok := media[rel]; ok {
			fi, err := e.Info()
			if err != nil {
				return err
			}
			files = append(files, map[string]any{"path": rel, "size": fi.Size(), "sha256": strings.TrimSuffix(name, filepath.Ext(name)), "media": name})
			return nil
		}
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
		files = append(files, map[string]any{"path": rel, "size": n, "sha256": hex.EncodeToString(h.Sum(nil))})
		return nil
	})
	return files, err
}

// nativeOut is a rendered preview page before it is answered: its HTML, the
// files it links (copied beside it) and where it sits in a bundle.
type nativeOut struct {
	html        string
	media       []render.MediaFile
	shared      bool   // the page uses the shared assets folder
	page        string // the page's path in a bundle
	dir         string // a whole build output folder (the run build path), instead of media
	diagnostics []map[string]any
	code, msg   string
}

// nativePreviewTool renders in the session's private snapshot of the
// workspace (mcp_session.go): generated files stay out of the project and
// each request sees one consistent set of source files even while the editor
// saves a newer version.
func nativePreviewTool(root string) mcp.Tool {
	absRoot, _ := filepath.Abs(root) // the renderer changes the working folder
	tool := mcp.Tool{
		Name: "si_native_preview", Title: "Preview a document for a native client", ReadOnly: true,
		Description: "Versioned, listener-free HTML preview and structured diagnostics for one document. The workspace is the si mcp directory. No generated files are written there. A newer request for the same document supersedes older ones. Protocol 2 also answers a bundle: a private folder holding the page and every copied file it links (videos, audio, captions, linked files) with a manifest; it lives until released, until 4 newer bundles exist, or until si mcp ends. Protocol 3 (a long-lived session): media is content-addressed, a newer bundle of the same document replaces the older one, the page's slides or sections carry ids and hashes, and with base_revision the answer has a patch for SI.patch or the reason a full load is needed.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version", "path", "request_id"}, "properties": map[string]any{
			"protocol_version":  map[string]any{"type": "integer", "description": "1 (the HTML), 2 (the HTML and an asset bundle) or 3 (protocol 2 in a session, with sections and patches)"},
			"release":           map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "protocol 2 and 3: IDs of earlier bundles the client has copied and no longer needs"},
			"path":              map[string]any{"type": "string", "description": "workspace-relative .md, .adoc or .asciidoc file"},
			"source":            map[string]any{"type": "string", "description": "optional current editor text, including unsaved changes (at most 8 MiB)"},
			"request_id":        map[string]any{"type": "string", "description": "opaque ID echoed in the result; use a new ID for every edit"},
			"base_revision":     map[string]any{"type": "string", "description": "protocol 3: page_revision of the page the client shows, to answer a patch"},
			"position_encoding": nativePosProp,
		}},
		CallContext: func(ctx context.Context, raw json.RawMessage) (mcp.Result, error) {
			var a struct {
				ProtocolVersion int      `json:"protocol_version"`
				Path            string   `json:"path"`
				Source          *string  `json:"source"`
				RequestID       string   `json:"request_id"`
				Release         []string `json:"release"`
				BaseRevision    string   `json:"base_revision"`
				PosEncoding     string   `json:"position_encoding"`
			}
			extra := map[string]any{}
			answer := func(ok bool, html string, ds []map[string]any, code, message string) (mcp.Result, error) {
				if ds == nil {
					ds = []map[string]any{}
				}
				pos, _ := newNativePos(a.PosEncoding, nativeText(absRoot, a.Path, a.Source, nil))
				pos.diags(ds)
				proto := NativePreviewProtocol
				if a.ProtocolVersion == NativeBundleProtocol || a.ProtocolVersion == NativeSessionProtocol {
					proto = a.ProtocolVersion
				}
				data := map[string]any{"ok": ok, "protocol_version": proto, "engine_version": version,
					"supported_protocols": []int{NativePreviewProtocol, NativeBundleProtocol, NativeSessionProtocol},
					"request_id":          a.RequestID, "diagnostics": ds, "position_encoding": pos.enc}
				if ok {
					data["html"] = html
					if a.Source != nil {
						data["revision"] = sourceRevision(*a.Source)
					}
					for k, v := range extra {
						data[k] = v
					}
				} else {
					data["error"] = map[string]any{"code": code, "message": message}
				}
				return mcp.Result{Text: message, Structured: data}, nil
			}
			if err := json.Unmarshal(raw, &a); err != nil {
				return answer(false, "", nil, "invalid_request", err.Error())
			}
			switch a.ProtocolVersion {
			case NativePreviewProtocol, NativeBundleProtocol, NativeSessionProtocol:
			default:
				return answer(false, "", nil, "incompatible_protocol", "native preview protocol version 1, 2 or 3 required")
			}
			releaseNativeBundles(a.Release)
			if a.RequestID == "" {
				return answer(false, "", nil, "invalid_request", "request_id is required")
			}
			if _, ok := newNativePos(a.PosEncoding, nil); !ok {
				return answer(false, "", nil, "invalid_request", "position_encoding must be utf-32 or utf-16")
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
			s, err := nativeSessionFor(ws.Root)
			if err != nil {
				return answer(false, "", nil, "internal", err.Error())
			}
			rel, _ := filepath.Rel(ws.Root, path)
			seq := s.begin(rel)
			if err := ctx.Err(); err != nil {
				return answer(false, "", nil, "cancelled", "request cancelled")
			}
			superseded := func() (mcp.Result, error) {
				return answer(false, "", nil, "superseded", "a newer preview request for this document superseded this one")
			}
			// one render at a time: the renderer reads the working folder and SI_HOME
			mcpMu.Lock()
			priorDir, err := os.Getwd()
			if err != nil {
				mcpMu.Unlock()
				return answer(false, "", nil, "internal", err.Error())
			}
			priorHome, hadHome := os.LookupEnv("SI_HOME")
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
			if ctx.Err() != nil { // cancelled while waiting for the renderer
				return answer(false, "", nil, "cancelled", "request cancelled")
			}
			if !s.current(rel, seq) { // a newer request for this document is waiting: skip the work
				return superseded()
			}
			if err := s.sync(ctx); err != nil {
				if ctx.Err() != nil {
					return answer(false, "", nil, "cancelled", "request cancelled")
				}
				return answer(false, "", nil, "snapshot_error", err.Error())
			}
			snapshot := s.snap()
			copyPath := filepath.Join(snapshot, rel)
			if a.Source != nil {
				if err := s.overlay(rel, *a.Source); err != nil {
					return answer(false, "", nil, "snapshot_error", err.Error())
				}
			}
			if finding, err := s.unsafeRef(copyPath); err != nil {
				return answer(false, "", nil, "snapshot_error", err.Error())
			} else if finding != nil {
				return answer(false, "", []map[string]any{finding}, "outside_workspace", "document references a file outside the selected workspace")
			}
			if err := os.Chdir(snapshot); err != nil {
				return answer(false, "", nil, "internal", err.Error())
			}
			if err := os.Setenv("SI_HOME", filepath.Join(s.dir, "home")); err != nil {
				return answer(false, "", nil, "internal", err.Error())
			}
			deck.Offline = true
			render.MakePoster = s.poster // as si build: a video without a still gets its first frame
			// the request's own folder (a bundle, si build's output), made when needed;
			// a cancelled or superseded request leaves nothing behind
			tmpDir := ""
			tmp := func() (string, error) {
				if tmpDir == "" {
					d, err := os.MkdirTemp(s.dir, "req-")
					if err != nil {
						return "", err
					}
					tmpDir = d
				}
				return tmpDir, nil
			}
			defer func() {
				if tmpDir != "" {
					os.RemoveAll(tmpDir)
				}
			}()
			var out nativeOut
			guided := false
			if g := deck.FindGuide(copyPath, snapshot); g != nil && !g.IsCourse() {
				out, guided = nativeGuidePage(g, copyPath, snapshot, rel, s.unsafeRef)
			}
			if !guided {
				out = nativeDeckPage(ctx, copyPath, snapshot, rel, tmp)
			}
			if out.code != "" {
				return answer(false, "", out.diagnostics, out.code, out.msg)
			}
			if ctx.Err() != nil {
				return answer(false, "", nil, "cancelled", "request cancelled")
			}
			if !s.current(rel, seq) {
				return superseded()
			}
			html := out.html
			var page nativePage
			cut := false
			if a.ProtocolVersion == NativeSessionProtocol {
				var annotated string
				if annotated, page, cut = nativeCut(html); cut {
					html = annotated
				}
				page.revision = sourceRevision(html)
				extra["page_revision"] = page.revision
				extra["sections"] = page.sectionsJSON()
				switch old, found := s.page(rel, a.BaseRevision); {
				case a.BaseRevision == "":
				case !cut:
					extra["full_load"] = "unsupported"
				case !found:
					extra["full_load"] = "base"
				default:
					if p, why := nativePatch(old, page); why != "" {
						extra["full_load"] = why
					} else {
						extra["patch"] = p
					}
				}
			}
			if a.ProtocolVersion >= NativeBundleProtocol {
				dir, err := tmp()
				var b map[string]any
				if err == nil {
					b, err = nativeBundle(s, out, html, dir, rel, a.ProtocolVersion == NativeSessionProtocol)
				}
				if err != nil {
					return answer(false, "", out.diagnostics, "internal", err.Error())
				}
				extra["bundle"] = b
			}
			if cut {
				s.remember(rel, page)
			}
			return answer(true, html, out.diagnostics, "", "preview ready")
		},
	}
	tool.Call = func(raw json.RawMessage) (mcp.Result, error) {
		return tool.CallContext(context.Background(), raw)
	}
	return tool
}

// nativeBundle publishes the page and the files it links as a bundle. In a
// session (protocol 3) media comes from the content-addressed folder by hard
// link, and the bundle replaces the document's older one.
func nativeBundle(s *nativeSession, out nativeOut, html, tmp, rel string, session bool) (map[string]any, error) {
	dir := out.dir
	media := map[string]string{}
	if dir == "" {
		dir = filepath.Join(tmp, "bundle")
		for _, m := range out.media {
			dest := filepath.Join(dir, filepath.Dir(filepath.FromSlash(out.page)), filepath.FromSlash(m.Rel))
			if !session {
				if err := copyFile(m.Src, dest); err != nil {
					return nil, err
				}
				continue
			}
			name, err := s.media(m.Src)
			if err == nil {
				err = s.linkMedia(name, dest)
			}
			if err != nil {
				return nil, err
			}
			r, _ := filepath.Rel(dir, dest)
			media[filepath.ToSlash(r)] = name
		}
		if out.shared {
			if err := render.WriteShared(dir); err != nil {
				return nil, err
			}
		}
	}
	dest := filepath.Join(dir, filepath.FromSlash(out.page))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(dest, []byte(html), 0o644); err != nil {
		return nil, err
	}
	// the settings it was drawn with, for si play --bundle (issue #84): the
	// session's private home has no user si.conf
	if err := os.WriteFile(filepath.Join(dir, serve.BundleInfo), []byte(`{"user_conf":false}`+"\n"), 0o644); err != nil {
		return nil, err
	}
	doc := ""
	if session {
		doc = s.root + "\x00" + rel
	}
	id, bdir, err := publishNativeBundle(dir, doc)
	if err != nil {
		return nil, err
	}
	files, err := nativeManifest(bdir, media)
	if err != nil {
		releaseNativeBundles([]string{id})
		return nil, err
	}
	b := map[string]any{"id": id, "dir": bdir, "page": out.page, "files": files}
	if session {
		b["media_dir"] = filepath.Join(s.dir, "media")
	}
	return b, nil
}

// nativeDeckPage renders a deck or a single document as si build <file>
// --offline writes it (TestNativePreview compares the bytes), in one render
// that also gives the diagnostics. Where si build takes another path (a
// project structure, a video edit) it runs si build itself.
func nativeDeckPage(ctx context.Context, copyPath, snapshot, rel string, tmp func() (string, error)) nativeOut {
	var out nativeOut
	d, err := deck.Parse(copyPath)
	if err != nil {
		out.diagnostics = []map[string]any{{"file": filepath.ToSlash(rel), "line": 0, "severity": "error", "message": err.Error()}}
		out.code, out.msg = "invalid_document", err.Error()
		return out
	}
	direct := !videdit.Is(copyPath) && enclosingProject(copyPath, &options{}) == ""
	cfg := config.Load("", filepath.Join(filepath.Dir(copyPath), "si.conf"))
	ro := render.Options{}
	if direct {
		ro = render.Options{Media: render.MediaInline, Config: cfg, Pages: render.Pages([]*deck.Deck{d}, true, false, "", cfg)}
	}
	res := render.Deck(d, ro)
	out.diagnostics = make([]map[string]any, 0, len(res.Problems)+len(res.Warnings))
	add := func(ps []deck.Problem, severity string) {
		for _, p := range ps {
			out.diagnostics = append(out.diagnostics, nativeDiagnostic(p, snapshot, rel, severity))
		}
	}
	add(res.Problems, "error")
	add(res.Warnings, "warning")
	if len(res.Problems) > 0 {
		out.code, out.msg = "invalid_document", "document has errors"
		return out
	}
	out.page = d.Name + ".html"
	if direct {
		out.html, out.media, out.shared = string(res.HTML), res.Media, render.UsesShared(res.HTML)
		return out
	}
	if ctx.Err() != nil {
		out.code, out.msg = "cancelled", "request cancelled"
		return out
	}
	var log bytes.Buffer
	t, err := tmp()
	if err != nil {
		out.code, out.msg = "internal", err.Error()
		return out
	}
	dir := filepath.Join(t, "output")
	if code := run([]string{"build", copyPath, "-o", dir, "--force", "--offline"}, &log, &log); code != exitOK {
		out.code, out.msg = "build_failed", strings.TrimSpace(log.String())
		return out
	}
	html, err := os.ReadFile(filepath.Join(dir, out.page))
	if err != nil {
		out.code, out.msg = "build_failed", err.Error()
		return out
	}
	os.Remove(filepath.Join(dir, ".si-build.json"))
	if d.Name != "index" {
		os.Remove(filepath.Join(dir, "index.html"))
	}
	out.html, out.dir = string(html), dir
	return out
}

// nativeDiagnostic is p as an answer's diagnostic: a workspace-relative file
// (rel when p's file is outside the snapshot).
func nativeDiagnostic(p deck.Problem, snapshot, rel, severity string) map[string]any {
	f := p.File
	if !filepath.IsAbs(f) {
		f, _ = filepath.Abs(f)
	}
	r, e := filepath.Rel(snapshot, f)
	if e != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		r = rel
	}
	return nativeRange(map[string]any{"file": filepath.ToSlash(r), "line": p.Line, "severity": severity, "message": p.Msg}, p, f)
}

// nativeGuidePage previews file as si build <guide folder> writes it: the
// guide's chrome, contents, numbering and cross-references (issue #47). The
// guide's own file (_nav.md, _site.md) previews as the cover or first page.
// ok is false when file is not a page of g (an orphan): the caller renders it
// alone. The whole guide is rendered (numbers and links need every page) but
// only the one page is answered.
func nativeGuidePage(g *deck.Guide, file, snapshot, rel string, unsafe func(string) (map[string]any, error)) (nativeOut, bool) {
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
		if finding, err := unsafe(f); err != nil || finding != nil { // every page is rendered: none may reach outside
			r := nativeOut{code: "outside_workspace", msg: "a page of the guide references a file outside the selected workspace", diagnostics: []map[string]any{}}
			if finding != nil {
				r.diagnostics = append(r.diagnostics, finding)
			} else {
				r.code, r.msg = "snapshot_error", err.Error()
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
		return nativeOut{}, false
	}
	r := nativeOut{diagnostics: []map[string]any{}}
	for _, p := range probs {
		r.diagnostics = append(r.diagnostics, nativeDiagnostic(p, snapshot, rel, "error"))
	}
	for _, p := range warns {
		r.diagnostics = append(r.diagnostics, nativeDiagnostic(p, snapshot, rel, "warning"))
	}
	if len(probs) > 0 {
		r.code, r.msg = "invalid_document", "document has errors"
		return r, true
	}
	r.html, r.media, r.shared, r.page = string(page.Result.HTML), page.Result.Media, render.UsesShared(page.Result.HTML), page.Rel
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
	return nativeRefWalk(root, selected, nativeScanRefs)
}

// nativeRefWalk checks selected and the documents it includes, in order, with
// scan; the first finding wins.
func nativeRefWalk(root, selected string, scan func(root, path string) (map[string]any, []string, error)) (map[string]any, error) {
	queue, seen := []string{selected}, map[string]bool{}
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		if seen[path] {
			continue
		}
		seen[path] = true
		finding, includes, err := scan(root, path)
		if err != nil || finding != nil {
			return finding, err
		}
		queue = append(queue, includes...)
	}
	return nil, nil
}

// nativeScanRefs checks one file: its first reference that leaves root, and
// the documents it includes. A missing file has neither (the parser reports a
// missing include).
func nativeScanRefs(root, path string) (map[string]any, []string, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var includes []string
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
							includes = append(includes, abs)
						}
					}
					continue
				}
				file, _ := filepath.Rel(root, path)
				return map[string]any{"file": filepath.ToSlash(file), "line": i + 1, "severity": "error", "message": "local reference leaves the workspace: " + ref}, nil, nil
			}
		}
	}
	return nil, includes, nil
}
