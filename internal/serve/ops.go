package serve

import (
	"archive/tar"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The operator API (spec docs/superpowers/specs/2026-12-04-operator-api.md):
// /_si/ops/v1/ on its own listener (port 7071, never the learner's), behind
// a Bearer token only the operator has. Without the token every address
// answers 404, as if it did not exist. It reads and fixes the content in
// place (with an undo), tells what runs, reads the log, and looks after a
// lab (its files, reset, key, progress).

// Ops is one server's operator API.
type Ops struct {
	Token string // Authorization: Bearer <Token>
	Root  string // the sources it may change (si serve's folder; /src in an image)
	Mode  string // site (built pages: files are read-only), live or lab
	Lab   *Lab   // a lab's calls; nil outside si lab
	Start time.Time

	mu sync.Mutex
}

// NewOpsToken is a fresh operator token: sio_ and 32 hex.
func NewOpsToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return "sio_" + hex.EncodeToString(b)
}

// OpsLog keeps the last lines si wrote to its log, for GET logs.
var OpsLog = &ringLog{max: 2000}

type ringLog struct {
	mu    sync.Mutex
	max   int
	lines []string
	part  string
}

func (r *ringLog) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.part + string(p)
	parts := strings.Split(s, "\n")
	r.part = parts[len(parts)-1]
	r.lines = append(r.lines, parts[:len(parts)-1]...)
	if over := len(r.lines) - r.max; over > 0 {
		r.lines = append([]string(nil), r.lines[over:]...)
	}
	return len(p), nil
}

func (r *ringLog) last(n int) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n <= 0 || n > len(r.lines) {
		n = len(r.lines)
	}
	return append([]string(nil), r.lines[len(r.lines)-n:]...)
}

const opsPrefix = "/_si/ops/v1/"

// Handler is the operator API.
func (o *Ops) Handler() http.Handler {
	if o.Start.IsZero() {
		o.Start = time.Now()
	}
	mux := http.NewServeMux()
	auth := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if o.Token == "" || subtle.ConstantTimeCompare([]byte(got), []byte(o.Token)) != 1 {
				http.NotFound(w, r) // no token, no API: it does not exist
				return
			}
			w.Header().Set("Cache-Control", "no-store")
			h(w, r)
		}
	}
	mux.HandleFunc("GET "+opsPrefix+"status", auth(o.status))
	mux.HandleFunc("GET "+opsPrefix+"files/{path...}", auth(o.fileGet(o.Root)))
	mux.HandleFunc("PUT "+opsPrefix+"files/{path...}", auth(o.filePut(o.Root, true)))
	mux.HandleFunc("POST "+opsPrefix+"content", auth(o.content))
	mux.HandleFunc("POST "+opsPrefix+"content/undo", auth(o.undo))
	mux.HandleFunc("GET "+opsPrefix+"logs", auth(func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("lines"))
		if n == 0 {
			n = 200
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		for _, l := range OpsLog.last(n) {
			fmt.Fprintln(w, l)
		}
	}))
	if o.Lab != nil {
		l := o.Lab
		mux.HandleFunc("GET "+opsPrefix+"lab/files/{path...}", auth(o.fileGet(l.Dir)))
		mux.HandleFunc("PUT "+opsPrefix+"lab/files/{path...}", auth(o.filePut(l.Dir, false)))
		mux.HandleFunc("GET "+opsPrefix+"lab/progress", auth(l.progressGet))
		mux.HandleFunc("POST "+opsPrefix+"lab/reset", auth(func(w http.ResponseWriter, r *http.Request) {
			if err := l.Reset(); err != nil {
				http.Error(w, err.Error(), http.StatusConflict)
				return
			}
			writeJSONOps(w, map[string]any{"reset": true})
		}))
		mux.HandleFunc("POST "+opsPrefix+"lab/key", auth(func(w http.ResponseWriter, r *http.Request) {
			l.mu.Lock()
			l.Key = NewLabKey() // the old key and every cookie made from it stop working
			k := l.Key
			l.mu.Unlock()
			writeJSONOps(w, map[string]any{"key": k})
		}))
	}
	return mux
}

func writeJSONOps(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

// inside resolves rel under root, refusing anything that leaves it or
// touches si's own files.
func inside(root, rel string) (string, error) {
	rel = filepath.FromSlash(strings.TrimPrefix(rel, "/"))
	if rel == "" || strings.HasPrefix(filepath.Clean(rel), "..") || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%q is not a path inside the content", rel)
	}
	p := filepath.Join(root, rel)
	if r, err := filepath.Rel(root, p); err != nil || strings.HasPrefix(r, "..") || strings.HasPrefix(r, ".si-ops") {
		return "", fmt.Errorf("%q is not a path inside the content", rel)
	}
	return p, nil
}

func (o *Ops) status(w http.ResponseWriter, r *http.Request) {
	st := map[string]any{"version": Version, "mode": o.Mode, "up_seconds": int(time.Since(o.Start).Seconds()), "content": fingerprint(o.Root)}
	if o.Lab != nil {
		p := o.Lab.progress()
		passed := 0
		for _, page := range p.Pages {
			for _, ok := range page {
				if ok {
					passed++
				}
			}
		}
		st["lab"] = map[string]any{"dir": o.Lab.Dir, "shells": o.Lab.hub.count(), "checks_passed": passed, "reset": o.Lab.Orig != ""}
	}
	writeJSONOps(w, st)
}

// Version is si's version, for status (set by the command).
var Version = "dev"

// fingerprint is a short hash of the content's files (names, sizes, times).
func fingerprint(root string) string {
	h := sha256.New()
	filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() && strings.HasPrefix(e.Name(), ".") && p != root {
			return filepath.SkipDir
		}
		if fi, err := e.Info(); err == nil && !e.IsDir() {
			rel, _ := filepath.Rel(root, p)
			fmt.Fprintf(h, "%s|%d|%d;", rel, fi.Size(), fi.ModTime().UnixNano())
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))[:12]
}

func (o *Ops) fileGet(root string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, err := inside(root, r.PathValue("path"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		b, err := os.ReadFile(p)
		if err != nil {
			http.Error(w, "no such file", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(b)
	}
}

// filePut writes a file; undo keeps the file as it was (the content's
// files; a lab's files belong to the learner and have no undo).
func (o *Ops) filePut(root string, undo bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if root == o.Root && o.Mode == "site" {
			http.Error(w, "this server shows built pages: there are no sources to change (replace them with POST content)", http.StatusConflict)
			return
		}
		rel := r.PathValue("path")
		p, err := inside(root, rel)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		b, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		o.mu.Lock()
		defer o.mu.Unlock()
		if undo {
			if err := o.keep(root, []string{rel}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fmt.Fprintf(OpsLog, "si ops: %s written (%d bytes)\n", rel, len(b))
		writeJSONOps(w, map[string]any{"path": filepath.ToSlash(rel), "bytes": len(b)})
	}
}

// undo records live in <root>/.si-ops/undo/<n>/: each holds the files as
// they were before one change (and a list of the ones that did not exist).
func (o *Ops) undoDir() string { return filepath.Join(o.Root, ".si-ops", "undo") }

func (o *Ops) keep(root string, rels []string) error {
	n := 1
	if es, err := os.ReadDir(o.undoDir()); err == nil {
		for _, e := range es {
			if k, err := strconv.Atoi(e.Name()); err == nil && k >= n {
				n = k + 1
			}
		}
	}
	dir := filepath.Join(o.undoDir(), strconv.Itoa(n))
	var missing []string
	for _, rel := range rels {
		src := filepath.Join(root, filepath.FromSlash(rel))
		b, err := os.ReadFile(src)
		if err != nil {
			missing = append(missing, rel)
			continue
		}
		dst := filepath.Join(dir, "files", filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	m, _ := json.Marshal(map[string]any{"missing": missing, "when": time.Now().Format(time.RFC3339)})
	return os.WriteFile(filepath.Join(dir, "change.json"), m, 0o644)
}

// undo puts back the files of the last change.
func (o *Ops) undo(w http.ResponseWriter, r *http.Request) {
	o.mu.Lock()
	defer o.mu.Unlock()
	es, _ := os.ReadDir(o.undoDir())
	var ns []int
	for _, e := range es {
		if k, err := strconv.Atoi(e.Name()); err == nil {
			ns = append(ns, k)
		}
	}
	if len(ns) == 0 {
		http.Error(w, "nothing to undo", http.StatusConflict)
		return
	}
	sort.Ints(ns)
	dir := filepath.Join(o.undoDir(), strconv.Itoa(ns[len(ns)-1]))
	var restored []string
	filepath.WalkDir(filepath.Join(dir, "files"), func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(filepath.Join(dir, "files"), p)
		b, _ := os.ReadFile(p)
		dst := filepath.Join(o.Root, rel)
		os.MkdirAll(filepath.Dir(dst), 0o755)
		if os.WriteFile(dst, b, 0o644) == nil {
			restored = append(restored, filepath.ToSlash(rel))
		}
		return nil
	})
	var ch struct{ Missing []string }
	if b, err := os.ReadFile(filepath.Join(dir, "change.json")); err == nil {
		json.Unmarshal(b, &ch)
	}
	for _, rel := range ch.Missing { // files the change added: gone again
		os.Remove(filepath.Join(o.Root, filepath.FromSlash(rel)))
	}
	os.RemoveAll(dir)
	fmt.Fprintf(OpsLog, "si ops: undo: %d restored, %d removed\n", len(restored), len(ch.Missing))
	writeJSONOps(w, map[string]any{"restored": restored, "removed": ch.Missing})
}

// content replaces the whole content with a .tar.gz: checked first (no
// path leaves the folder), the old files kept for undo, then written.
func (o *Ops) content(w http.ResponseWriter, r *http.Request) {
	zr, err := gzip.NewReader(io.LimitReader(r.Body, 512<<20))
	if err != nil {
		http.Error(w, "want a .tar.gz", http.StatusBadRequest)
		return
	}
	files := map[string][]byte{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, "the archive: "+err.Error(), http.StatusBadRequest)
			return
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		if _, err := inside(o.Root, h.Name); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		b, err := io.ReadAll(io.LimitReader(tr, 64<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		files[filepath.ToSlash(filepath.Clean(h.Name))] = b
	}
	if len(files) == 0 {
		http.Error(w, "the archive has no files", http.StatusBadRequest)
		return
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	var old []string // every file there now, kept for undo
	filepath.WalkDir(o.Root, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() && e.Name() == ".si-ops" {
			return filepath.SkipDir
		}
		if !e.IsDir() {
			rel, _ := filepath.Rel(o.Root, p)
			old = append(old, filepath.ToSlash(rel))
		}
		return nil
	})
	var rels []string
	for rel := range files {
		rels = append(rels, rel)
	}
	if err := o.keep(o.Root, append(old, rels...)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, rel := range old { // the old content goes; the archive is the content now
		if _, ok := files[rel]; !ok {
			os.Remove(filepath.Join(o.Root, filepath.FromSlash(rel)))
		}
	}
	for rel, b := range files {
		p := filepath.Join(o.Root, filepath.FromSlash(rel))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	fmt.Fprintf(OpsLog, "si ops: content replaced (%d files)\n", len(files))
	writeJSONOps(w, map[string]any{"files": len(files)})
}
