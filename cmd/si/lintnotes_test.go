package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A Vale rule si skips is one si check warning at the rule's file and
// line, however many pages the project has (issue #73).
func TestCheckSkippedValeRuleOnce(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, ".git"), nil, 0o644)
	os.MkdirAll(filepath.Join(dir, "styles", "Acme"), 0o755)
	os.WriteFile(filepath.Join(dir, "si.conf"), []byte("lint.vale: on\nlint.banned:\n"), 0o644)
	os.WriteFile(filepath.Join(dir, ".vale.ini"), []byte("StylesPath = styles\nBasedOnStyles = Acme\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "styles", "Acme", "Cap.yml"), []byte("message: x\nextends: capitalization\n"), 0o644)
	for _, n := range []string{"a.md", "b.md"} {
		os.WriteFile(filepath.Join(dir, n), []byte("---\ntitle: T\ntype: article\n---\n\n# T\n\nText.\n"), 0o644)
	}
	var stdout, stderr bytes.Buffer
	run([]string{"check", dir}, &stdout, &stderr)
	out := stderr.String()
	for _, w := range []string{filepath.Join("styles", "Acme", "Cap.yml") + ":2: lint.vale: Acme.Cap: extends: capitalization is skipped", "si.conf:2: lint.banned needs a value"} {
		if strings.Count(out, w) != 1 {
			t.Errorf("want %q once in\n%s", w, out)
		}
	}
}
