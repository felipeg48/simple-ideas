package serve

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/render"
)

func TestBundleServedUntilTheFirstChange(t *testing.T) {
	dir, bundle := t.TempDir(), t.TempDir()
	md := filepath.Join(dir, "talk.md")
	write := func(p, s string) {
		t.Helper()
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(md, "# Talk\n\nsaved version\n")
	write(filepath.Join(dir, "w.txt"), "from the workspace")
	write(filepath.Join(bundle, "m", "clip.txt"), "from the bundle")
	// the bundle drew the editor's text, not the saved file
	src := filepath.Join(t.TempDir(), "talk.md")
	write(src, "# Talk\n\nbundle version\n")
	d, err := deck.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(bundle, "talk.html"), string(render.Deck(d, render.Options{Media: render.MediaInline}).HTML))
	later := time.Now().Add(time.Second)
	os.Chtimes(filepath.Join(bundle, "talk.html"), later, later)

	s, err := New(md, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	s.Bundle, s.Interval, s.Terminal = bundle, 20*time.Millisecond, true
	s.Mon.Open = "http://127.0.0.1:1/talk.html"
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	stop := make(chan struct{})
	defer close(stop)
	go s.Watch(stop)
	get := func(path string) string {
		t.Helper()
		res, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	page := get("/talk.html")
	if !strings.Contains(page, "bundle version") {
		t.Fatal("the bundle's page was not served")
	}
	for _, want := range []string{"/_si/events", `"live":true`, `"terminal":true`, "window.SI_BROWSER"} {
		if !strings.Contains(page, want) {
			t.Errorf("the bundle's page lacks %s", want)
		}
	}
	if got := get("/m/clip.txt"); got != "from the bundle" {
		t.Errorf("bundle media: %q", got)
	}
	if got := get("/w.txt"); got != "from the workspace" {
		t.Errorf("workspace media: %q", got)
	}
	if got := get("/_si/ready"); !strings.Contains(got, `"ready":true`) || !strings.Contains(got, `"bundle":true`) || !strings.Contains(got, "talk.html") {
		t.Errorf("/_si/ready: %s", got)
	}

	time.Sleep(50 * time.Millisecond)
	write(md, "# Talk\n\nsecond version\n")
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(get("/talk.html"), "second version") {
		if time.Now().After(deadline) {
			t.Fatal("a change did not re-render the deck")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// A deck saved after the bundle was made is rendered, not the old bundle.
func TestBundleOlderThanTheDeck(t *testing.T) {
	dir, bundle := t.TempDir(), t.TempDir()
	md := filepath.Join(dir, "talk.md")
	os.WriteFile(filepath.Join(bundle, "talk.html"), []byte("<html>old bundle</html>"), 0o644)
	earlier := time.Now().Add(-time.Hour)
	os.Chtimes(filepath.Join(bundle, "talk.html"), earlier, earlier)
	os.WriteFile(md, []byte("# Talk\n\nnewer\n"), 0o644)
	s, err := New(md, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	s.Bundle = bundle
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	res, err := http.Get(ts.URL + "/talk.html")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !strings.Contains(string(b), "newer") {
		t.Fatal("an older bundle was served over a newer deck")
	}
}
