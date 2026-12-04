package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// An incremental build: out/.si-build.json remembers, for each top-level
// page, the fingerprint of what its slow outputs (voice, PDF, video,
// pictures) were made from, and for each guide, course or book the
// fingerprint of its whole folder. A build skips what has not changed: a
// page is still rendered (fast, and its search list and links stay right),
// but its slow outputs are kept; an unchanged guide is not built at all.
// --force rebuilds everything.

const buildRecordName = ".si-build.json"

type buildRecord struct {
	Version string                `json:"version"`
	Units   map[string]unitRecord `json:"units"`
}

type unitRecord struct {
	Key     string             `json:"key"`
	Outputs []string           `json:"outputs,omitempty"` // relative to out; all must still be there
	Entry   *render.IndexEntry `json:"entry,omitempty"`
	Home    string             `json:"home,omitempty"` // a guide's first page
}

func loadBuildRecord(out string) *buildRecord {
	r := &buildRecord{Units: map[string]unitRecord{}}
	if raw, err := os.ReadFile(filepath.Join(out, buildRecordName)); err == nil {
		json.Unmarshal(raw, r)
	}
	if r.Version != version || r.Units == nil { // another si: start over
		r.Version, r.Units = version, map[string]unitRecord{}
	}
	return r
}

func (r *buildRecord) save(out string) {
	raw, _ := json.MarshalIndent(r, "", "  ")
	os.WriteFile(filepath.Join(out, buildRecordName), raw, 0o644)
}

// fresh is the unit's record when its key matches and its outputs exist.
func (r *buildRecord) fresh(out, unit, key string) (unitRecord, bool) {
	u, ok := r.Units[unit]
	if !ok || u.Key != key {
		return u, false
	}
	for _, o := range u.Outputs {
		if _, err := os.Stat(filepath.Join(out, filepath.FromSlash(o))); err != nil {
			return u, false
		}
	}
	return u, true
}

// buildFlags are the arguments that change what a build makes: all but
// the source, -o and the ones that only add a step after it (--zip, --force).
func buildFlags(argv []string) string {
	var keep []string
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "--zip" || a == "--force":
		case a == "-o" || a == "--output":
			i++
		case strings.HasPrefix(a, "-o=") || strings.HasPrefix(a, "--output="):
		case strings.HasPrefix(a, "-"):
			keep = append(keep, a)
		}
	}
	sort.Strings(keep)
	return strings.Join(keep, " ")
}

type hasher struct{ h io.Writer }

func newKey(parts ...string) (*hasher, func() string) {
	h := sha256.New()
	k := &hasher{h}
	for _, p := range parts {
		k.str(p)
	}
	return k, func() string { return hex.EncodeToString(h.Sum(nil))[:24] }
}

func (k *hasher) str(s string) { fmt.Fprintf(k.h, "%d:%s;", len(s), s) }

// file adds a file's content (or that it is missing).
func (k *hasher) file(p string) {
	b, err := os.ReadFile(p)
	if err != nil {
		k.str("missing " + p)
		return
	}
	k.str(p)
	k.h.Write(b)
}

// tree adds every file under dir by path, size and time (not content:
// quick on big media), skipping skip (the output folder), dot folders and
// node_modules; stop reports a folder to leave out (another guide).
func (k *hasher) tree(dir, skip string, stop func(string) bool) {
	skipAbs, _ := filepath.Abs(skip)
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if e.IsDir() {
			abs, _ := filepath.Abs(p)
			if p != dir && (strings.HasPrefix(e.Name(), ".") || e.Name() == "node_modules" || abs == skipAbs || (stop != nil && stop(p))) {
				return filepath.SkipDir
			}
			return nil
		}
		if fi, err := e.Info(); err == nil {
			fmt.Fprintf(k.h, "%s|%d|%d;", p, fi.Size(), fi.ModTime().UnixNano())
		}
		return nil
	})
}

var mdRefRE = regexp.MustCompile(`[\w./-]+\.(?:md|adoc|asciidoc)\b`)

// pageExportKey is what a page's slow outputs are made from: the global
// part, its source and includes, the Markdown it names (embeds, cards), and
// the files beside it (pictures, canvases; not other guides' folders).
func pageExportKey(global string, d *deck.Deck, out string) string {
	k, sum := newKey(global)
	files := append([]string{d.Path}, d.Includes...)
	for _, f := range files {
		k.file(f)
		if b, err := os.ReadFile(f); err == nil {
			for _, ref := range mdRefRE.FindAllString(string(b), -1) {
				if p := filepath.Join(filepath.Dir(f), ref); p != f {
					k.file(p)
				}
			}
		}
	}
	dir := filepath.Dir(d.Path)
	k.tree(dir, out, func(p string) bool { return isGuideDir(p) })
	return sum()
}

// guideKey is everything a guide, course or book folder holds.
func guideKey(global, dir, out string) string {
	k, sum := newKey(global)
	k.tree(dir, out, nil)
	return sum()
}

func isGuideDir(p string) bool {
	for _, n := range []string{"_nav.md", "_course.md", "_site.md"} {
		if _, err := os.Stat(filepath.Join(p, n)); err == nil {
			return true
		}
	}
	return false
}

// globalKey is what every unit depends on: si, the flags, the settings
// and the CSS given with --css.
func globalKey(o *options, confFiles []string, css []render.Stylesheet) string {
	k, sum := newKey(version, buildFlags(o.argv), o.theme)
	for _, f := range confFiles {
		k.file(f)
	}
	for _, s := range css {
		k.str(fmt.Sprintf("%v", s))
	}
	return sum()
}

// writeIfChanged writes b to dest unless dest already holds exactly b (an
// unchanged page keeps its time, so tools that watch the folder stay calm).
func writeIfChanged(dest string, b []byte) error {
	if old, err := os.ReadFile(dest); err == nil && string(old) == string(b) {
		return nil
	}
	return os.WriteFile(dest, b, 0o644)
}

// buildBar is the progress line of a build on a terminal:
// "  [██████░░░░░░] 3/12  talk". Any other line printed through wrap first
// wipes it; the next unit draws it again.
type buildBar struct {
	f  *os.File
	on bool
}

func (b *buildBar) show(i, n int, name string) {
	if b == nil || n < 2 {
		return
	}
	const width = 20
	k := i * width / n
	fmt.Fprintf(b.f, "\r\x1b[K  [%s%s] %d/%d  %s", strings.Repeat("█", k), strings.Repeat("░", width-k), i, n, name)
	b.on = true
}

func (b *buildBar) clear() {
	if b != nil && b.on {
		fmt.Fprint(b.f, "\r\x1b[K")
		b.on = false
	}
}

func (b *buildBar) wrap(w io.Writer) io.Writer {
	f, ok := w.(*os.File)
	if !ok {
		return w
	}
	return &barWriter{f: f, bar: b}
}

type barWriter struct {
	f   *os.File
	bar *buildBar
}

func (w *barWriter) Write(p []byte) (int, error) {
	w.bar.clear()
	return w.f.Write(p)
}

func (w *barWriter) File() *os.File { return w.f }
