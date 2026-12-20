package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSkilljarPreview: si play --skilljar builds the example course into a
// temp folder (sections, HTML, SCORM packages unpacked with their launch
// page), serves it, and leaves the course folder exactly as it was.
func TestSkilljarPreview(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../examples/course")); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(filepath.Join(dir, ".si"))
	sum := func() string {
		h := sha256.New()
		filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				b, _ := os.ReadFile(p)
				fmt.Fprintf(h, "%s %x\n", p, sha256.Sum256(b))
			}
			return nil
		})
		return fmt.Sprintf("%x", h.Sum(nil))
	}
	before := sum()
	p := &sjPreview{dir: dir, tmp: t.TempDir()}
	p.build()
	if p.view.Error != "" {
		t.Fatal(p.view.Error)
	}
	kinds := map[string]int{}
	for _, l := range p.view.Lessons {
		kinds[l.Type]++
		if l.Type == "WEB_PACKAGE" {
			rel := strings.TrimPrefix(l.Src, "/_sj/")
			if _, err := os.Stat(filepath.Join(p.tmp, filepath.FromSlash(rel))); err != nil {
				t.Errorf("%s: launch page %s not unpacked", l.Key, l.Src)
			}
		}
	}
	if kinds["SECTION"] == 0 || kinds["HTML"] == 0 || kinds["WEB_PACKAGE"] == 0 {
		t.Fatalf("lesson kinds: %v", kinds)
	}
	srv := httptest.NewServer(p.handler())
	defer srv.Close()
	res, err := srv.Client().Get(srv.URL + "/_sj/course.json")
	if err != nil {
		t.Fatal(err)
	}
	var v sjView
	json.NewDecoder(res.Body).Decode(&v)
	res.Body.Close()
	if v.Title == "" || len(v.Lessons) != len(p.view.Lessons) {
		t.Fatalf("course.json: %+v", v)
	}
	if sum() != before {
		t.Fatal("the course folder changed")
	}
}
