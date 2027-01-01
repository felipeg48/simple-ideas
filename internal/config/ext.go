package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/felipeg48/simple-ideas/internal/lint"
)

// Extensions are a project's own AsciiDoc macros and HTML postprocessors:
// declarative text, never code. A template is si Markdown (HTML allowed)
// with {placeholders}; a postprocessor is a Go regular expression (RE2:
// linear time, no backtracking) and its replacement. Nothing runs, nothing
// reaches the network, and a template file must sit inside the project.
type Extensions struct {
	BlockMacros  map[string]string // block-macro.NAME: NAME::target[attrs] on its own line
	InlineMacros map[string]string // inline-macro.NAME: NAME:target[attrs] in text
	BlockStyles  map[string]string // block-style.NAME: [NAME] on a delimited block or a paragraph
	Postprocess  []Postprocess     // postprocess.NAME: REGEX => REPLACEMENT on each rendered block of HTML
}

// Postprocess is one find-and-replace on rendered HTML.
type Postprocess struct {
	Name    string
	Find    *regexp.Regexp
	Replace string
}

// Empty reports whether the project defines no extension.
func (e Extensions) Empty() bool {
	return len(e.BlockMacros)+len(e.InlineMacros)+len(e.BlockStyles)+len(e.Postprocess) == 0
}

var extNameRE = regexp.MustCompile(`^[a-z][\w-]*$`)

// maxTemplate is the largest template file si reads (64 KB).
const maxTemplate = 64 << 10

// note records a problem with a lint or extension line (its file is set
// by readFile).
func (c *Config) note(ln int, f string, a ...any) {
	c.Notes = append(c.Notes, lint.Note{Line: ln, Msg: fmt.Sprintf(f, a...)})
}

func (c *Config) setExt(k, v string, ln int) {
	kind, name, _ := strings.Cut(k, ".")
	if !extNameRE.MatchString(name) {
		c.note(ln, "%s: the name must be lower case letters, digits, - or _ (got %q)", kind, name)
		return
	}
	if v == "" {
		c.note(ln, "%s needs a template", k)
		return
	}
	if c.extLines == nil {
		c.extLines = map[string]int{}
	}
	c.extLines[k] = ln
	set := func(m *map[string]string) {
		if *m == nil {
			*m = map[string]string{}
		}
		(*m)[name] = strings.ReplaceAll(v, `\n`, "\n")
	}
	switch kind {
	case "block-macro":
		set(&c.Ext.BlockMacros)
	case "inline-macro":
		set(&c.Ext.InlineMacros)
	case "block-style":
		set(&c.Ext.BlockStyles)
	case "postprocess":
		find, repl, ok := strings.Cut(v, " => ")
		if !ok {
			c.note(ln, "%s wants REGEX => REPLACEMENT", k)
			return
		}
		re, err := regexp.Compile(strings.TrimSpace(find))
		if err != nil {
			c.note(ln, "%s: %v", k, err)
			return
		}
		c.Ext.Postprocess = append(c.Ext.Postprocess, Postprocess{Name: name, Find: re, Replace: strings.TrimSpace(repl)})
	}
}

func (c *Config) setLint(kind, v string, ln int) {
	if kind == "vale" {
		on, ok := parseBool(v)
		if !ok {
			c.note(ln, "lint.vale wants on or off, got %q", v)
		}
		c.LintVale = on
		if c.extLines == nil {
			c.extLines = map[string]int{}
		}
		c.extLines["lint.vale"] = ln
		return
	}
	r, ok, err := lint.ParseRule(kind, v)
	if err != nil {
		c.note(ln, "%v", err)
		return
	}
	for i, old := range c.Lint { // a later line (the project's) replaces the rule
		if old.Kind == kind {
			c.Lint = append(c.Lint[:i], c.Lint[i+1:]...)
			break
		}
	}
	if ok {
		c.Lint = append(c.Lint, r)
	}
}

// resolveTemplates reads the @file templates of a si.conf in dir: a path
// inside dir (no .., no absolute path, no link out of it).
func (c *Config) resolveTemplates(dir string) {
	for kind, m := range map[string]map[string]string{"block-macro": c.Ext.BlockMacros, "inline-macro": c.Ext.InlineMacros, "block-style": c.Ext.BlockStyles} {
		for name, v := range m {
			p, ok := strings.CutPrefix(v, "@")
			if !ok {
				continue
			}
			p = strings.TrimSpace(p)
			body, err := projectFile(dir, p)
			c.templateFiles = append(c.templateFiles, filepath.Join(dir, p))
			if err != nil {
				ln := c.extLines[kind+"."+name]
				if errors.Is(err, fs.ErrNotExist) {
					c.note(ln, "%s.%s: template not found: %s (si.conf:%d)", kind, name, p, ln)
				} else {
					c.note(ln, "%s.%s: template %s %v (si.conf:%d)", kind, name, p, err, ln)
				}
				delete(m, name)
				continue
			}
			m[name] = body
		}
	}
}

func projectFile(dir, p string) (string, error) {
	if filepath.IsAbs(p) || strings.Contains(filepath.ToSlash(p), "..") {
		return "", fmt.Errorf("must be a path inside the project")
	}
	full := filepath.Join(dir, p)
	real, err := filepath.EvalSymlinks(full)
	if err != nil {
		return "", err
	}
	root, _ := filepath.EvalSymlinks(dir)
	if rel, err := filepath.Rel(root, real); err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("leads outside the project")
	}
	b, err := os.ReadFile(real)
	if err != nil {
		return "", err
	}
	if len(b) > maxTemplate {
		return "", fmt.Errorf("is larger than 64 KB")
	}
	return strings.TrimRight(string(b), "\n"), nil
}

type projectEntry struct {
	files []string // the si.conf, its .vale.ini and template files
	key   string   // their sizes and times
	c     *Config
}

var (
	projectMu    sync.Mutex
	projectCache = map[string]projectEntry{}
)

// Project is the project si.conf nearest to dir (dir, then each folder
// above it, stopping at a folder with .git), alone: no user si.conf, since
// lint rules and extensions belong to the project. nil when there is none.
// Cached until the file changes. Its lint rules include the Vale rules when
// lint.vale: on.
func Project(dir string) *Config {
	p := nearest(dir)
	if p == "" {
		return nil
	}
	projectMu.Lock()
	defer projectMu.Unlock()
	if e, ok := projectCache[p]; ok && e.key == stamps(e.files) {
		return e.c
	}
	c := empty()
	c.readFile(p)
	files := append([]string{p, filepath.Join(filepath.Dir(p), ".vale.ini")}, c.templateFiles...)
	if c.LintVale {
		rs, notes := lint.Vale(filepath.Dir(p))
		c.Lint = append(c.Lint, rs...)
		for _, n := range notes {
			if n.File == "" { // about lint.vale itself: its si.conf line
				n.File, n.Line = p, c.extLines["lint.vale"]
			}
			c.Notes = append(c.Notes, n)
		}
	}
	projectCache[p] = projectEntry{files, stamps(files), c}
	return c
}

// nearestSeen memoises nearest for a moment: one check or build asks for
// the same folder's si.conf several times (lint rules, extensions,
// postprocess), and each walk up stats two files per folder. ponytail: a
// si.conf created or removed shows within nearestTTL, not at once.
var (
	nearestMu   sync.Mutex
	nearestSeen = map[string]nearestHit{}
)

type nearestHit struct {
	path string
	at   time.Time
}

const nearestTTL = 2 * time.Second

func nearest(dir string) string {
	if dir == "" {
		return ""
	}
	dir, _ = filepath.Abs(dir)
	nearestMu.Lock()
	h, ok := nearestSeen[dir]
	nearestMu.Unlock()
	if ok && time.Since(h.at) < nearestTTL {
		return h.path
	}
	p := nearestWalk(dir)
	nearestMu.Lock()
	nearestSeen[dir] = nearestHit{p, time.Now()}
	nearestMu.Unlock()
	return p
}

func nearestWalk(dir string) string {
	for {
		if p := filepath.Join(dir, "si.conf"); fileExists(p) {
			return p
		}
		if fileExists(filepath.Join(dir, ".git")) {
			return ""
		}
		up := filepath.Dir(dir)
		if up == dir {
			return ""
		}
		dir = up
	}
}

// stamps are the sizes and times of files. ponytail: a Vale style's own
// .yml files are not stamped; touch .vale.ini (or si.conf) after editing one.
func stamps(files []string) string {
	var b strings.Builder
	for _, p := range files {
		if st, err := os.Stat(p); err == nil {
			fmt.Fprintf(&b, "%d.%d;", st.Size(), st.ModTime().UnixNano())
		} else {
			b.WriteString("-;")
		}
	}
	return b.String()
}
