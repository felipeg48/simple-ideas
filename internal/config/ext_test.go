package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A lint or extension line si cannot use is a note at its si.conf line,
// and so is a Vale rule si skips, at the rule's own file and line.
func TestProjectNotes(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".git"), nil, 0o644)
	os.MkdirAll(filepath.Join(dir, "styles", "Acme"), 0o755)
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte("lint.banned:\nlint.sentence-length: -5\nlint.vale: on\ninline-macro.m: @m/nope.md\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ".vale.ini"), []byte("StylesPath = styles\nBasedOnStyles = Acme\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "styles", "Acme", "Cap.yml"), []byte("extends: capitalization\n"), 0o644)
	c := Project(dir)
	conf := filepath.Join(dir, "si.conf")
	want := []struct {
		file string
		line int
		msg  string
	}{
		{conf, 1, "lint.banned needs a value"},
		{conf, 2, "lint.sentence-length wants a whole number above 0"},
		{conf, 4, "inline-macro.m: template not found: m/nope.md"},
		{filepath.Join(dir, "styles", "Acme", "Cap.yml"), 1, "extends: capitalization is skipped"},
	}
	if len(c.Notes) != len(want) {
		t.Fatalf("notes: %+v", c.Notes)
	}
	for i, w := range want {
		n := c.Notes[i]
		if n.File != w.file || n.Line != w.line || !strings.Contains(n.Msg, w.msg) || strings.Contains(n.Msg, "(si.conf:") { // the note has its place: the text does not say it again
			t.Errorf("note %d: %+v, want %+v", i, n, w)
		}
	}
	if len(c.Warnings) != 0 {
		t.Errorf("warnings: %v", c.Warnings)
	}
}

// A si.conf warning names its place as every other message does,
// file:line: (issue #91.9).
func TestWarningLocation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "si.conf")
	os.WriteFile(p, []byte("theme: paper\nno colon here\n"), 0o644)
	c := Load("", p)
	if len(c.Warnings) != 1 || c.Warnings[0] != p+":2: expected `key: value`" {
		t.Errorf("warnings: %q", c.Warnings)
	}
}
