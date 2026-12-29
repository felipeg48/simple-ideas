package serve

import (
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
)

// A book renders once for a state of its files: other chapters come from
// that render, and an edit renders it again.
func TestBookRenderCached(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("_nav.md", "---\ntype: book\ntitle: Garden\n---\n\n- [Soil](soil.md)\n- [Seeds](seeds.md)\n")
	write("soil.md", "# Soil\n\nLoam holds water.\n")
	write("seeds.md", "# Seeds\n\nSow in spring.\n")
	s, err := New(dir, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	get := func(p string) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://127.0.0.1/"+p, nil))
		b, _ := io.ReadAll(w.Result().Body)
		return string(b)
	}
	if !strings.Contains(get("soil.html"), "Loam holds water") {
		t.Fatal("soil chapter missing")
	}
	if len(s.guides) != 1 {
		t.Fatalf("guide renders kept = %d, want 1", len(s.guides))
	}
	var first []render.GuidePage
	for _, c := range s.guides {
		first = c.pages
	}
	if !strings.Contains(get("seeds.html"), "Sow in spring") {
		t.Fatal("seeds chapter missing")
	}
	for _, c := range s.guides {
		if &c.pages[0] != &first[0] {
			t.Fatal("second chapter rendered the book again")
		}
	}
	time.Sleep(10 * time.Millisecond) // a new mtime
	write("seeds.md", "# Seeds\n\nSow after the frost.\n")
	if !strings.Contains(get("seeds.html"), "Sow after the frost") {
		t.Fatal("an edit did not render the book again")
	}
}

// The audience's pages (no speaker text) never share the presenter's render.
func TestGuideKeyByOptions(t *testing.T) {
	g := &deck.Guide{Dir: "/book"}
	if guideKey(g, render.Options{}) == guideKey(g, render.Options{NoSpeakerText: true}) {
		t.Fatal("audience and presenter share a key")
	}
}
