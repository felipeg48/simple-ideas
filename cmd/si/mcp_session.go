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

// nativeRefScan is one file's reference check: its finding (nil: none), the
// documents it includes and the files it names.
type nativeRefScan struct {
	stamp    nativeStamp
	finding  map[string]any
	includes []string
	refs     []string // every local file it names
}

type nativeHash struct {
	stamp nativeStamp
	sum   string
}

// nativeDoc is what the session last published for one document.
type nativeDoc struct {
	latest uint64             // the newest request for it (older ones are superseded)
	cancel context.CancelFunc // stops the newest request's render when a newer one comes
	pages  []nativePage       // the last pages answered, newest last, for patches
}

type nativeSession struct {
	root, dir string // the workspace; the private folder (snap/, media/, req-*)
	// snapMu guards snap/: renders read it side by side (RLock), a sync
	// that copies, removes or overlays files writes it (Lock)
	snapMu sync.RWMutex
	// syncMu: one sync at a time; it guards walked, files, dirs, lazy, overlaid
	syncMu   sync.Mutex
	walked   bool                   // snap/ was filled by one whole walk
	files    map[string]nativeStamp // what snap/ holds, by relative path (size -1: to read again)
	dirs     map[string]int64       // the folders copied, with their modification time (0: to list again)
	lazy     map[string]nativeStamp // large media left out until a document names it
	overlaid map[string]string      // documents whose editor text is in snap/, by the text's revision
	// mu guards the rest
	mu       sync.Mutex
	used     map[string][]string      // per document, the snapshot files its last render copied
	refs     map[string]nativeRefScan // by snapshot path
	hashes   map[string]nativeHash    // media SHA-256 by snapshot path
	docs     map[string]*nativeDoc    // by workspace-relative path
	noPoster map[string]nativeStamp   // videos ffmpeg could not make a still of
	guides   map[string]*render.GuideCache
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

// nativeSessionFor is the session of root, made on first use. The first
// session of the process also removes the private folders of si mcp
// processes that are gone.
func nativeSessionFor(root string) (*nativeSession, error) {
	nativeSessions.Lock()
	defer nativeSessions.Unlock()
	if s := nativeSessions.m[root]; s != nil {
		return s, nil
	}
	if nativeClosing.Load() {
		return nil, errNativeClosing
	}
	sweepNativeTemp()
	dir, err := os.MkdirTemp("", nativeTempPrefix("si-native-session-"))
	if err != nil {
		return nil, err
	}
	for _, sub := range []string{"snap", "media"} {
		if err := os.Mkdir(filepath.Join(dir, sub), 0o700); err != nil {
			return nil, err
		}
	}
	if nativeSessions.m == nil {
		nativeSessions.m = map[string]*nativeSession{}
	}
	s := &nativeSession{root: root, dir: dir, files: map[string]nativeStamp{}, dirs: map[string]int64{}, lazy: map[string]nativeStamp{},
		overlaid: map[string]string{}, used: map[string][]string{}, refs: map[string]nativeRefScan{}, hashes: map[string]nativeHash{},
		docs: map[string]*nativeDoc{}, noPoster: map[string]nativeStamp{}, guides: map[string]*render.GuideCache{}}
	nativeSessions.m[root] = s
	return s, nil
}

// endNativeSessions removes every session's folder: si mcp is ending.
func endNativeSessions() {
	nativeSessions.Lock()
	defer nativeSessions.Unlock()
	for _, s := range nativeSessions.m {
		os.RemoveAll(s.dir)
	}
	render.ForgetThemeFiles()
	removeNativeHome()
	if nativeClosing.Load() { // a request caught mid-write may have put a file back: once more
		for _, s := range nativeSessions.m {
			os.RemoveAll(s.dir)
		}
	}
	nativeSessions.m = nil
}

func (s *nativeSession) snap() string { return filepath.Join(s.dir, "snap") }

// guideCache is what the session remembers of the guide in dir (a snapshot
// folder) between page previews.
func (s *nativeSession) guideCache(dir string) *render.GuideCache {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.guides[dir]
	if c == nil {
		c = &render.GuideCache{}
		s.guides[dir] = c
	}
	return c
}

// begin starts the request read seq-th from the wire (mcp.Arrival) for doc:
// an older request for it still running is stopped (superseded). When a
// request read later began first, this one is the superseded one and stops
// nothing (issue #88: the last request the client wrote wins, whichever
// goroutine ran first). current reports whether seq is still the newest for
// that document.
func (s *nativeSession) begin(doc string, seq uint64, cancel context.CancelFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.doc(doc)
	if seq < d.latest {
		return
	}
	if d.cancel != nil {
		d.cancel()
	}
	d.latest, d.cancel = seq, cancel
}

// end is a request done: its context needs no stopping any more.
func (s *nativeSession) end(doc string, seq uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if d := s.doc(doc); d.latest == seq {
		d.cancel = nil
	}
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

// Keeping snap/ current (issue #81). The first preview walks the workspace
// once and copies it, leaving out .git, node_modules, si build output folders
// (they hold .si-build.json) and large media (nativeLazySize or more) until a
// document names it. After that a preview does not walk: it lists again the
// folders whose modification time changed (a file added, removed or renamed
// there), reads again the source files (nativeHotExts), the files the
// document and its includes name, and the media its last render copied. A
// file of another kind changed in place is read again after
// si_native_invalidate.

// nativeLazySize is the size from which a media file waits to be named.
const nativeLazySize = 8 << 20

var nativeHotExts = map[string]bool{".md": true, ".markdown": true, ".adoc": true, ".asciidoc": true, ".conf": true,
	".css": true, ".svg": true, ".csv": true, ".tsv": true, ".json": true, ".yml": true, ".yaml": true}

var nativeMediaExts = map[string]bool{".mp4": true, ".mov": true, ".m4v": true, ".webm": true, ".mkv": true, ".avi": true,
	".mp3": true, ".wav": true, ".m4a": true, ".aac": true, ".ogg": true, ".flac": true,
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".tif": true, ".tiff": true, ".heic": true, ".psd": true}

// nativeSyncOp is one change to snap/: kind c copies rel (fi), o writes the
// editor's text, r removes a file, R a folder, d makes or notes a folder
// (mod), l notes a large file left out, x forgets one.
type nativeSyncOp struct {
	rel  string
	kind byte
	fi   os.FileInfo
	text string
	mod  int64
}

// nativeSkipDir reports the folders the snapshot leaves out.
func nativeSkipDir(path, name string) bool {
	if name == ".git" || name == "node_modules" {
		return true
	}
	_, err := os.Stat(filepath.Join(path, buildRecordName))
	return err == nil
}

// sync brings snap/ up to date for a preview of doc (workspace-relative):
// src is the editor's text (nil: the saved file). It answers the snapshot
// paths it changed and, without an error, returns with snapMu read-locked
// (the caller unlocks it when its render is done): no other request's sync
// changes snap/ between this one and the render that reads it.
//
// An editor text lives for the request that carries it (issue #86): every
// other text still in snap/ is read again from the workspace here, so
// another document (a deck that includes it, a book's other chapter) sees
// the saved file, and a save always wins.
func (s *nativeSession) sync(ctx context.Context, doc string, src *string) ([]string, error) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	for rel := range s.overlaid {
		if rel != doc || src == nil {
			delete(s.overlaid, rel)
			s.files[rel] = nativeStamp{size: -1} // to read again; removed when the workspace has no such file
		}
	}
	var ops []nativeSyncOp
	var err error
	if !s.walked {
		ops, err = s.walkPlan(ctx, ".", true)
	} else {
		ops, err = s.changePlan(ctx)
	}
	if err != nil {
		return nil, err
	}
	if rev, over := s.overlaid[doc]; src != nil && (!over || rev != sourceRevision(*src)) {
		ops = append(ops, nativeSyncOp{rel: doc, kind: 'o', text: *src})
	}
	changed, err := s.apply(ops)
	if err != nil {
		return nil, err
	}
	s.walked = true
	more, err := s.apply(s.refPlan(doc))
	if err != nil {
		return nil, err
	}
	s.snapMu.RLock() // syncMu is held: no writer waits, none comes before the caller's render
	return append(changed, more...), nil
}

// walkPlan lists what to copy under start (a workspace-relative folder);
// whole: start is the workspace, and what is not there any more goes too.
func (s *nativeSession) walkPlan(ctx context.Context, start string, whole bool) ([]nativeSyncOp, error) {
	var ops []nativeSyncOp
	seen := map[string]bool{}
	err := filepath.WalkDir(filepath.Join(s.root, start), func(path string, e os.DirEntry, err error) error {
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(s.root, path)
		if err != nil {
			return err
		}
		if e.IsDir() {
			if rel != "." && nativeSkipDir(path, e.Name()) {
				return filepath.SkipDir
			}
			fi, err := e.Info()
			if err != nil {
				return err
			}
			seen[rel] = true
			ops = append(ops, nativeSyncOp{rel: rel, kind: 'd', mod: fi.ModTime().UnixNano()})
			return nil
		}
		if !e.Type().IsRegular() { // symlinks are left out, as in the one-shot snapshot
			return nil
		}
		fi, err := e.Info()
		if err != nil {
			return err
		}
		seen[rel] = true
		ops = append(ops, s.filePlan(rel, fi)...)
		return nil
	})
	if err != nil || !whole {
		return ops, err
	}
	for rel := range s.files {
		if _, over := s.overlaid[rel]; !seen[rel] && !over {
			ops = append(ops, nativeSyncOp{rel: rel, kind: 'r'})
		}
	}
	for rel := range s.dirs {
		if !seen[rel] {
			ops = append(ops, nativeSyncOp{rel: rel, kind: 'R'})
		}
	}
	for rel := range s.lazy {
		if !seen[rel] {
			ops = append(ops, nativeSyncOp{rel: rel, kind: 'x'})
		}
	}
	return ops, nil
}

// filePlan is what one workspace file needs: nothing when the copy is
// current, a copy, or (large media no document named yet) a note.
func (s *nativeSession) filePlan(rel string, fi os.FileInfo) []nativeSyncOp {
	if _, over := s.overlaid[rel]; over {
		return nil
	}
	st := stampOf(fi)
	if _, copied := s.files[rel]; !copied && fi.Size() >= nativeLazySize && nativeMediaExts[strings.ToLower(filepath.Ext(rel))] {
		if old, ok := s.lazy[rel]; ok && old == st {
			return nil
		}
		return []nativeSyncOp{{rel: rel, kind: 'l', fi: fi}}
	}
	if old, ok := s.files[rel]; ok && old == st {
		return nil
	}
	return []nativeSyncOp{{rel: rel, kind: 'c', fi: fi}}
}

// changePlan finds what changed since the last sync without a walk: folders
// by their time, source files and files to read again by size and time.
func (s *nativeSession) changePlan(ctx context.Context) ([]nativeSyncOp, error) {
	var ops []nativeSyncOp
	for rel, mod := range s.dirs {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fi, err := os.Stat(filepath.Join(s.root, rel))
		if err != nil || !fi.IsDir() {
			if rel != "." {
				ops = append(ops, nativeSyncOp{rel: rel, kind: 'R'})
			}
			continue
		}
		if fi.ModTime().UnixNano() == mod {
			continue
		}
		ops = append(ops, nativeSyncOp{rel: rel, kind: 'd', mod: fi.ModTime().UnixNano()})
		entries, err := os.ReadDir(filepath.Join(s.root, rel))
		if err != nil {
			return nil, err
		}
		names := map[string]bool{}
		for _, e := range entries {
			r := filepath.Join(rel, e.Name())
			names[r] = true
			_, isFile := s.files[r]
			_, isLazy := s.lazy[r]
			_, isDir := s.dirs[r]
			switch {
			case e.IsDir():
				if !isDir && !nativeSkipDir(filepath.Join(s.root, r), e.Name()) {
					sub, err := s.walkPlan(ctx, r, false)
					if err != nil {
						return nil, err
					}
					ops = append(ops, sub...)
				}
			case e.Type().IsRegular() && !isFile && !isLazy:
				if fi, err := e.Info(); err == nil {
					ops = append(ops, s.filePlan(r, fi)...)
				}
			}
		}
		for r := range s.files {
			if _, over := s.overlaid[r]; filepath.Dir(r) == rel && !names[r] && !over {
				ops = append(ops, nativeSyncOp{rel: r, kind: 'r'})
			}
		}
		for r := range s.lazy {
			if filepath.Dir(r) == rel && !names[r] {
				ops = append(ops, nativeSyncOp{rel: r, kind: 'x'})
			}
		}
		for r := range s.dirs {
			if r != rel && filepath.Dir(r) == rel && !names[r] {
				ops = append(ops, nativeSyncOp{rel: r, kind: 'R'})
			}
		}
	}
	for rel, st := range s.files {
		if _, over := s.overlaid[rel]; over || (st.size >= 0 && !nativeHotExts[strings.ToLower(filepath.Ext(rel))]) {
			continue
		}
		ops = append(ops, s.recheck(rel, st)...)
	}
	return ops, nil
}

// recheck reads rel's size and time again: a copy when they changed, a
// removal when it is gone.
func (s *nativeSession) recheck(rel string, st nativeStamp) []nativeSyncOp {
	fi, err := os.Stat(filepath.Join(s.root, rel))
	if err != nil || !fi.Mode().IsRegular() {
		if _, copied := s.files[rel]; copied {
			return []nativeSyncOp{{rel: rel, kind: 'r'}}
		}
		return nil
	}
	if stampOf(fi) == st {
		return nil
	}
	return []nativeSyncOp{{rel: rel, kind: 'c', fi: fi}}
}

// refPlan reads again what doc names: the files its text and includes
// reference (a large media file left out is copied now, also when only its
// name appears) and the media its last render copied.
func (s *nativeSession) refPlan(doc string) []nativeSyncOp {
	snap := s.snap()
	var refs []string
	nativeRefWalk(snap, filepath.Join(snap, doc), func(root, path string) (map[string]any, []string, error) {
		_, includes, rs, err := s.scanAll(root, path)
		refs = append(append(refs, rs...), includes...)
		return nil, includes, err
	})
	s.mu.Lock()
	refs = append(refs, s.used[doc]...)
	s.mu.Unlock()
	if len(s.lazy) > 0 {
		if text, err := os.ReadFile(filepath.Join(snap, doc)); err == nil {
			for rel := range s.lazy {
				if strings.Contains(string(text), filepath.Base(rel)) {
					refs = append(refs, filepath.Join(snap, rel))
				}
			}
		}
	}
	var ops []nativeSyncOp
	seen := map[string]bool{}
	for _, p := range refs {
		rel, err := filepath.Rel(snap, p)
		if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || seen[rel] {
			continue
		}
		seen[rel] = true
		if _, over := s.overlaid[rel]; over {
			continue
		}
		st, copied := s.files[rel]
		if !copied {
			st = nativeStamp{size: -2} // not there yet: copied when the workspace has it
		}
		if fi, err := os.Stat(filepath.Join(s.root, rel)); err == nil && fi.Mode().IsRegular() && stampOf(fi) != st {
			ops = append(ops, nativeSyncOp{rel: rel, kind: 'c', fi: fi})
		}
	}
	return ops
}

// apply makes the changes in snap/ (writing it only when a file changes),
// tells the guide caches, and answers the snapshot paths changed.
func (s *nativeSession) apply(ops []nativeSyncOp) ([]string, error) {
	write := false
	for _, op := range ops {
		if op.kind != 'l' && op.kind != 'x' && (op.kind != 'd' || s.dirs[op.rel] == 0) {
			write = true
		}
	}
	snap := s.snap()
	var changed []string
	if write {
		s.snapMu.Lock()
		defer s.snapMu.Unlock()
		defer func() { // the guides learn of it before a render reads snap/ again
			s.mu.Lock()
			for _, g := range s.guides {
				g.Changed(changed)
			}
			s.mu.Unlock()
		}()
	}
	under := func(k, rel string) bool { return k == rel || strings.HasPrefix(k, rel+string(filepath.Separator)) }
	for _, op := range ops {
		if nativeClosing.Load() { // the folder is being removed: write nothing more into it
			return changed, errNativeClosing
		}
		dest := filepath.Join(snap, op.rel)
		switch op.kind {
		case 'd':
			if _, known := s.dirs[op.rel]; !known && op.rel != "." {
				if _, was := s.files[op.rel]; was {
					os.Remove(dest)
					delete(s.files, op.rel)
				}
				if err := os.MkdirAll(dest, 0o700); err != nil {
					return changed, err
				}
			}
			s.dirs[op.rel] = op.mod
		case 'c', 'o':
			if _, isDir := s.dirs[op.rel]; isDir {
				os.RemoveAll(dest)
				delete(s.dirs, op.rel)
			}
			if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
				return changed, err
			}
			if op.kind == 'o' {
				if err := os.WriteFile(dest, []byte(op.text), 0o600); err != nil {
					return changed, err
				}
				s.files[op.rel], s.overlaid[op.rel] = nativeStamp{size: -1}, sourceRevision(op.text)
			} else if err := copyStamped(filepath.Join(s.root, op.rel), dest, op.fi); err != nil {
				if !os.IsNotExist(err) {
					return changed, err
				}
				os.Remove(dest) // gone meanwhile
				delete(s.files, op.rel)
			} else {
				s.files[op.rel] = stampOf(op.fi)
				delete(s.overlaid, op.rel)
			}
			delete(s.lazy, op.rel)
			changed = append(changed, dest)
		case 'r':
			os.Remove(dest)
			delete(s.files, op.rel)
			changed = append(changed, dest)
		case 'R':
			os.RemoveAll(dest)
			for k := range s.files {
				if under(k, op.rel) {
					delete(s.files, k)
				}
			}
			for k := range s.dirs {
				if under(k, op.rel) {
					delete(s.dirs, k)
				}
			}
			for k := range s.lazy {
				if under(k, op.rel) {
					delete(s.lazy, k)
				}
			}
			changed = append(changed, dest)
		case 'l':
			s.lazy[op.rel] = stampOf(op.fi)
		case 'x':
			delete(s.lazy, op.rel)
		}
	}
	return changed, nil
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

// invalidate forgets what the session knows of paths (workspace-relative;
// none: everything), so the next preview reads them again.
func (s *nativeSession) invalidate(paths []string) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	s.snapMu.Lock() // after the renders reading snap/: none keeps what is forgotten
	defer s.snapMu.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	render.ForgetThemeFiles()
	for _, g := range s.guides {
		g.Reset()
	}
	if len(paths) == 0 {
		s.walked = false
		s.files, s.lazy, s.overlaid = map[string]nativeStamp{}, map[string]nativeStamp{}, map[string]string{}
		s.refs, s.hashes, s.noPoster = map[string]nativeRefScan{}, map[string]nativeHash{}, map[string]nativeStamp{}
		return
	}
	for _, p := range paths {
		rel := filepath.Clean(filepath.FromSlash(p))
		abs := filepath.Join(s.snap(), rel)
		under := func(k string) bool {
			return rel == "." || k == rel || strings.HasPrefix(k, rel+string(filepath.Separator))
		}
		for k := range s.files {
			if under(k) {
				s.files[k] = nativeStamp{size: -1}
			}
		}
		for k := range s.lazy {
			if under(k) {
				delete(s.lazy, k)
			}
		}
		for k := range s.dirs {
			if under(k) || k == filepath.Dir(rel) {
				s.dirs[k] = 0 // listed again: a new or large file there is found
			}
		}
		for k := range s.overlaid {
			if under(k) {
				delete(s.overlaid, k)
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

// scanAll is nativeScanAll remembered by file size and time.
func (s *nativeSession) scanAll(root, path string) (map[string]any, []string, []string, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nativeScanAll(root, path)
	}
	st := stampOf(fi)
	s.mu.Lock()
	r, ok := s.refs[path]
	s.mu.Unlock()
	if ok && r.stamp == st {
		return r.finding, r.includes, r.refs, nil
	}
	finding, includes, refs, err := nativeScanAll(root, path)
	if err == nil {
		s.mu.Lock()
		s.refs[path] = nativeRefScan{st, finding, includes, refs}
		s.mu.Unlock()
	}
	return finding, includes, refs, err
}

// scanRefs is scanAll for nativeRefWalk.
func (s *nativeSession) scanRefs(root, path string) (map[string]any, []string, error) {
	finding, includes, _, err := s.scanAll(root, path)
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
	type in struct {
		ProtocolVersion int      `json:"protocol_version"`
		RequestID       string   `json:"request_id"`
		Bundles         []string `json:"bundles"`
		Paths           []string `json:"paths"`
		enc             string
	}
	answer := func(a in, ok bool, code, message string, extra map[string]any) (mcp.Result, error) {
		out := map[string]any{"ok": ok, "protocol_version": NativeSessionProtocol, "engine_version": version, "request_id": a.RequestID, "position_encoding": a.enc}
		for k, v := range extra {
			out[k] = v
		}
		if !ok {
			out["error"] = map[string]any{"code": code, "message": message}
		}
		return mcp.Result{Text: message, Structured: out}, nil
	}
	parse := func(raw json.RawMessage) (in, string) {
		var a in
		err := json.Unmarshal(raw, &a)
		a.RequestID, a.enc = nativeEcho(raw)
		if err != nil {
			return a, err.Error()
		}
		if a.ProtocolVersion != NativeSessionProtocol {
			return a, "incompatible_protocol"
		}
		return a, ""
	}
	fail := func(a in, why string) (mcp.Result, error) {
		if why == "incompatible_protocol" {
			return answer(a, false, why, "native session protocol version 3 required", nil)
		}
		return answer(a, false, "invalid_request", why, nil)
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
			return answer(a, true, "", "released", map[string]any{"released": releaseNativeBundles(a.Bundles)})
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
				return answer(a, false, "workspace_error", err.Error(), nil)
			}
			for _, p := range a.Paths {
				if _, err := ws.Resolve(p); err != nil {
					return answer(a, false, "outside_workspace", "path is outside the selected workspace", nil)
				}
			}
			s, err := nativeSessionFor(ws.Root)
			if err != nil {
				return answer(a, false, "internal", err.Error(), nil)
			}
			s.invalidate(a.Paths)
			return answer(a, true, "", "invalidated", nil)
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
