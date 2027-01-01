package main

// si mcp <root> as a long-lived session for a native client (issues #68 and
// #69, docs/native-preview.md). One process answers many previews: the
// workspace snapshot is kept and brought up to date by size and modification
// time (only changed files are copied), reference checks and media hashes are
// remembered per file, theme files are cached in render, and media goes to a
// content-addressed folder (file name = SHA-256) that a bundle links to. All
// of it lives in one private folder per workspace, removed when si mcp ends.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/render"
	"github.com/felipeg48/simple-ideas/internal/studio"
)

// NativeSessionProtocol is si_native_preview in a long-lived session: the
// bundle of protocol 2 with content-addressed media, a newer bundle of the
// same document replacing the older one, sections with ids and hashes, and a
// patch against the page the client shows (docs/native-preview.md).
const NativeSessionProtocol = 3

type nativeStamp struct{ size, mod int64 }

func stampOf(fi os.FileInfo) nativeStamp {
	return nativeStamp{fi.Size(), fi.ModTime().UnixNano()}
}

// nativeRefScan is one file's reference check: its finding (nil: none) and
// the documents it includes.
type nativeRefScan struct {
	stamp    nativeStamp
	finding  map[string]any
	includes []string
}

type nativeHash struct {
	stamp nativeStamp
	sum   string
}

// nativeDoc is what the session last published for one document.
type nativeDoc struct {
	latest uint64       // the newest request for it (older ones are superseded)
	pages  []nativePage // the last pages answered, newest last, for patches
}

type nativeSession struct {
	root, dir string // the workspace; the private folder (snap/, home/, media/, req-*)
	mu        sync.Mutex
	seq       uint64
	files     map[string]nativeStamp // what snap/ holds, by relative path (size -1: overwritten by a source)
	dirs      map[string]bool
	refs      map[string]nativeRefScan // by snapshot path
	hashes    map[string]nativeHash    // media SHA-256 by snapshot path
	docs      map[string]*nativeDoc    // by workspace-relative path
	noPoster  map[string]nativeStamp   // videos ffmpeg could not make a still of
}

// poster is ffmpegPoster (render.MakePoster) that does not try a video again
// while it is unchanged: the still it makes stays in the snapshot.
func (s *nativeSession) poster(video, still string) bool {
	fi, err := os.Stat(video)
	if err != nil {
		return false
	}
	s.mu.Lock()
	st, failed := s.noPoster[video]
	s.mu.Unlock()
	if failed && st == stampOf(fi) {
		return false
	}
	if ffmpegPoster(video, still) {
		return true
	}
	s.mu.Lock()
	s.noPoster[video] = stampOf(fi)
	s.mu.Unlock()
	return false
}

var nativeSessions struct {
	sync.Mutex
	m map[string]*nativeSession
}

// nativeSessionFor is the session of root, made on first use.
func nativeSessionFor(root string) (*nativeSession, error) {
	nativeSessions.Lock()
	defer nativeSessions.Unlock()
	if s := nativeSessions.m[root]; s != nil {
		return s, nil
	}
	dir, err := os.MkdirTemp("", "si-native-session-")
	if err != nil {
		return nil, err
	}
	for _, sub := range []string{"snap", "home", "media"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o700); err != nil {
			return nil, err
		}
	}
	if nativeSessions.m == nil {
		nativeSessions.m = map[string]*nativeSession{}
	}
	s := &nativeSession{root: root, dir: dir, files: map[string]nativeStamp{}, dirs: map[string]bool{},
		refs: map[string]nativeRefScan{}, hashes: map[string]nativeHash{}, docs: map[string]*nativeDoc{}, noPoster: map[string]nativeStamp{}}
	nativeSessions.m[root] = s
	render.CacheThemeFiles = true
	return s, nil
}

// endNativeSessions removes every session's folder: si mcp is ending.
func endNativeSessions() {
	nativeSessions.Lock()
	defer nativeSessions.Unlock()
	for _, s := range nativeSessions.m {
		os.RemoveAll(s.dir)
	}
	nativeSessions.m = nil
	render.CacheThemeFiles = false
	render.ForgetThemeFiles()
}

func (s *nativeSession) snap() string { return filepath.Join(s.dir, "snap") }

// begin numbers a new request for doc; current reports whether it is still
// the newest for that document.
func (s *nativeSession) begin(doc string) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	d := s.doc(doc)
	d.latest = s.seq
	return s.seq
}

func (s *nativeSession) current(doc string, seq uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.doc(doc).latest == seq
}

func (s *nativeSession) doc(rel string) *nativeDoc {
	d := s.docs[rel]
	if d == nil {
		d = &nativeDoc{}
		s.docs[rel] = d
	}
	return d
}

// sync brings snap/ up to date with the workspace: new and changed regular
// files are copied (keeping their modification time), removed ones removed.
// .git and symlinks are left out, as in the one-shot snapshot.
func (s *nativeSession) sync(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := s.snap()
	seen := map[string]bool{}
	err := filepath.WalkDir(s.root, func(path string, e os.DirEntry, err error) error {
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(s.root, path)
		if err != nil || rel == "." {
			return err
		}
		dest := filepath.Join(snap, rel)
		if e.IsDir() {
			if e.Name() == ".git" {
				return filepath.SkipDir
			}
			seen[rel] = true
			if !s.dirs[rel] {
				if _, was := s.files[rel]; was {
					os.Remove(dest)
					delete(s.files, rel)
				}
				if err := os.MkdirAll(dest, 0o700); err != nil {
					return err
				}
				s.dirs[rel] = true
			}
			return nil
		}
		if !e.Type().IsRegular() {
			return nil
		}
		fi, err := e.Info()
		if err != nil {
			return err
		}
		seen[rel] = true
		st := stampOf(fi)
		if old, ok := s.files[rel]; ok && old == st {
			return nil
		}
		if s.dirs[rel] {
			os.RemoveAll(dest)
			delete(s.dirs, rel)
		}
		delete(s.files, rel)
		if err := copyStamped(path, dest, fi); err != nil {
			return err
		}
		s.files[rel] = st
		return nil
	})
	if err != nil {
		return err
	}
	for rel := range s.files {
		if !seen[rel] {
			os.Remove(filepath.Join(snap, rel))
			delete(s.files, rel)
		}
	}
	for rel := range s.dirs {
		if !seen[rel] {
			os.RemoveAll(filepath.Join(snap, rel))
			delete(s.dirs, rel)
		}
	}
	return nil
}

func copyStamped(src, dest string, fi os.FileInfo) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chtimes(dest, fi.ModTime(), fi.ModTime())
	}
	return err
}

// overlay puts the editor's text in place of rel in the snapshot; the next
// sync copies the saved file back.
func (s *nativeSession) overlay(rel, src string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[rel] = nativeStamp{size: -1}
	return os.WriteFile(filepath.Join(s.snap(), rel), []byte(src), 0o600)
}

// invalidate forgets what the session knows of paths (workspace-relative;
// none: everything), so the next preview reads them again.
func (s *nativeSession) invalidate(paths []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	render.ForgetThemeFiles()
	if len(paths) == 0 {
		s.files, s.refs, s.hashes, s.noPoster = map[string]nativeStamp{}, map[string]nativeRefScan{}, map[string]nativeHash{}, map[string]nativeStamp{}
		return
	}
	for _, p := range paths {
		rel := filepath.Clean(filepath.FromSlash(p))
		abs := filepath.Join(s.snap(), rel)
		for k := range s.files {
			if k == rel || strings.HasPrefix(k, rel+string(filepath.Separator)) {
				s.files[k] = nativeStamp{size: -1}
			}
		}
		for k := range s.refs {
			if k == abs || strings.HasPrefix(k, abs+string(filepath.Separator)) {
				delete(s.refs, k)
			}
		}
		for k := range s.hashes {
			if k == abs || strings.HasPrefix(k, abs+string(filepath.Separator)) {
				delete(s.hashes, k)
			}
		}
		for k := range s.noPoster {
			if k == abs || strings.HasPrefix(k, abs+string(filepath.Separator)) {
				delete(s.noPoster, k)
			}
		}
	}
}

// scanRefs is nativeScanRefs remembered by file size and time.
func (s *nativeSession) scanRefs(root, path string) (map[string]any, []string, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nativeScanRefs(root, path)
	}
	st := stampOf(fi)
	s.mu.Lock()
	r, ok := s.refs[path]
	s.mu.Unlock()
	if ok && r.stamp == st {
		return r.finding, r.includes, nil
	}
	finding, includes, err := nativeScanRefs(root, path)
	if err == nil {
		s.mu.Lock()
		s.refs[path] = nativeRefScan{st, finding, includes}
		s.mu.Unlock()
	}
	return finding, includes, err
}

// unsafeRef is nativeUnsafeReference with the session's remembered scans.
func (s *nativeSession) unsafeRef(selected string) (map[string]any, error) {
	return nativeRefWalk(s.snap(), selected, s.scanRefs)
}

// media stores src in the content-addressed media folder (once) and answers
// its file name there: the SHA-256 and the extension.
func (s *nativeSession) media(src string) (string, error) {
	fi, err := os.Stat(src)
	if err != nil {
		return "", err
	}
	st := stampOf(fi)
	s.mu.Lock()
	h, ok := s.hashes[src]
	s.mu.Unlock()
	if !ok || h.stamp != st {
		f, err := os.Open(src)
		if err != nil {
			return "", err
		}
		sum := sha256.New()
		_, err = io.Copy(sum, f)
		f.Close()
		if err != nil {
			return "", err
		}
		h = nativeHash{st, hex.EncodeToString(sum.Sum(nil))}
		s.mu.Lock()
		s.hashes[src] = h
		s.mu.Unlock()
	}
	name := h.sum + strings.ToLower(filepath.Ext(src))
	store := filepath.Join(s.dir, "media", name)
	if _, err := os.Stat(store); err != nil {
		tmp := store + ".part"
		if err := copyStamped(src, tmp, fi); err != nil {
			os.Remove(tmp)
			return "", err
		}
		if err := os.Rename(tmp, store); err != nil {
			return "", err
		}
	}
	return name, nil
}

// linkMedia puts the stored file name at dest: a hard link (no copy), else a
// copy.
func (s *nativeSession) linkMedia(name, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	store := filepath.Join(s.dir, "media", name)
	if os.Link(store, dest) == nil {
		return nil
	}
	return copyFile(store, dest)
}

// ---- si_native_release and si_native_invalidate ----

// nativeSessionTools are the session's own calls.
func nativeSessionTools(root string) []mcp.Tool {
	answer := func(requestID string, ok bool, code, message string, extra map[string]any) (mcp.Result, error) {
		out := map[string]any{"ok": ok, "protocol_version": NativeSessionProtocol, "engine_version": version, "request_id": requestID}
		for k, v := range extra {
			out[k] = v
		}
		if !ok {
			out["error"] = map[string]any{"code": code, "message": message}
		}
		return mcp.Result{Text: message, Structured: out}, nil
	}
	type in struct {
		ProtocolVersion int      `json:"protocol_version"`
		RequestID       string   `json:"request_id"`
		Bundles         []string `json:"bundles"`
		Paths           []string `json:"paths"`
	}
	parse := func(raw json.RawMessage) (in, string) {
		var a in
		if err := json.Unmarshal(raw, &a); err != nil {
			return a, err.Error()
		}
		if a.ProtocolVersion != NativeSessionProtocol {
			return a, "incompatible_protocol"
		}
		return a, ""
	}
	fail := func(a in, why string) (mcp.Result, error) {
		if why == "incompatible_protocol" {
			return answer(a.RequestID, false, why, "native session protocol version 3 required", nil)
		}
		return answer(a.RequestID, false, "invalid_request", why, nil)
	}
	release := mcp.Tool{Name: "si_native_release", Title: "Release preview bundles", ReadOnly: true,
		Description: "Protocol 3: removes preview bundles the client has copied (their ids); released is how many were removed (an unknown or already removed id counts none). Media in the session's content-addressed folder stays.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version", "bundles"}, "properties": map[string]any{
			"protocol_version": map[string]any{"type": "integer", "description": "must be 3"},
			"request_id":       map[string]any{"type": "string", "description": "opaque ID echoed in the result"},
			"bundles":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "bundle ids to remove"},
		}},
		CallContext: func(_ context.Context, raw json.RawMessage) (mcp.Result, error) {
			a, why := parse(raw)
			if why != "" {
				return fail(a, why)
			}
			return answer(a.RequestID, true, "", "released", map[string]any{"released": releaseNativeBundles(a.Bundles)})
		}}
	invalidate := mcp.Tool{Name: "si_native_invalidate", Title: "Forget cached workspace files", ReadOnly: true,
		Description: "Protocol 3: the next preview reads these workspace-relative paths (files or folders; none: everything) again, whatever their size and modification time say.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version"}, "properties": map[string]any{
			"protocol_version": map[string]any{"type": "integer", "description": "must be 3"},
			"request_id":       map[string]any{"type": "string", "description": "opaque ID echoed in the result"},
			"paths":            map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "workspace-relative paths; empty or absent: everything"},
		}},
		CallContext: func(_ context.Context, raw json.RawMessage) (mcp.Result, error) {
			a, why := parse(raw)
			if why != "" {
				return fail(a, why)
			}
			ws, err := studio.OpenWorkspace(root)
			if err != nil {
				return answer(a.RequestID, false, "workspace_error", err.Error(), nil)
			}
			for _, p := range a.Paths {
				if _, err := ws.Resolve(p); err != nil {
					return answer(a.RequestID, false, "outside_workspace", "path is outside the selected workspace", nil)
				}
			}
			s, err := nativeSessionFor(ws.Root)
			if err != nil {
				return answer(a.RequestID, false, "internal", err.Error(), nil)
			}
			s.invalidate(a.Paths)
			return answer(a.RequestID, true, "", "invalidated", nil)
		}}
	return []mcp.Tool{release, invalidate}
}

// page is the page the session answered for doc with revision rev.
func (s *nativeSession) page(doc, rev string) (nativePage, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.doc(doc).pages {
		if p.revision == rev {
			return p, true
		}
	}
	return nativePage{}, false
}

// nativeKeepPages is how many answered pages per document a patch can start
// from: the client may still show one a little older than the last.
const nativeKeepPages = 4

func (s *nativeSession) remember(doc string, p nativePage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.doc(doc)
	d.pages = append(d.pages, p)
	if len(d.pages) > nativeKeepPages {
		d.pages = d.pages[len(d.pages)-nativeKeepPages:]
	}
}
