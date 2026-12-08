package serve

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServeRenderAndReload(t *testing.T) {
	dir := t.TempDir()
	deck := filepath.Join(dir, "talk.md")
	if err := os.WriteFile(deck, []byte("# Talk\n\nfirst version\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := New(dir, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	s.Interval = 20 * time.Millisecond
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	stop := make(chan struct{})
	defer close(stop)
	go s.Watch(stop)

	get := func(path string) string {
		res, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	if idx := get("/"); !strings.Contains(idx, `href="talk.html"`) || !strings.Contains(idx, "/_si/events") {
		t.Fatalf("index lacks the deck or the reload client")
	}
	if page := get("/talk.html"); !strings.Contains(page, "first version") {
		t.Fatal("deck not rendered")
	}

	res, err := http.Get(ts.URL + "/_si/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}
	events := make(chan string, 4)
	go func() {
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			events <- sc.Text()
		}
	}()
	time.Sleep(100 * time.Millisecond) // let the watcher take its first signature
	if err := os.WriteFile(deck, []byte("# Talk\n\nsecond version\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(3 * time.Second)
	for {
		select {
		case line := <-events:
			if line == "event: reload" {
				if page := get("/talk.html"); !strings.Contains(page, "second version") {
					t.Fatal("deck not re-rendered from markdown")
				}
				return
			}
		case <-deadline:
			t.Fatal("no reload event after a file change")
		}
	}
}

func TestSingleFileRedirects(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "one.md")
	os.WriteFile(p, []byte("# One\n"), 0o644)
	s, err := New(p, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := c.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusFound || res.Header.Get("Location") != "/one.html" {
		t.Errorf("got %d %q", res.StatusCode, res.Header.Get("Location"))
	}
}

func TestIndexTitle(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := New(dir, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	title := func() string {
		res, err := http.Get(ts.URL + "/")
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return string(b)
	}
	if got := title(); !strings.Contains(got, "<title>"+filepath.Base(dir)+"</title>") {
		t.Errorf("default index title missing the directory name")
	}
	s.Title = "Northwind Training" // si play --site
	if got := title(); !strings.Contains(got, "<title>Northwind Training</title>") || !strings.Contains(got, "Northwind Training</h1>") {
		t.Errorf("--site title not used on the play index")
	}
}

func TestIndexMdIsTheHomePage(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.md"), []byte("---\ntype: article\n---\n# Our home\n\nHello.\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n"), 0o644)
	s, err := New(dir, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(b), "Our home") || resp.Request.URL.Path != "/index.html" {
		t.Errorf("/ should open index.md, got %s %.200s", resp.Request.URL.Path, b)
	}
}

// A file a deck includes from outside the served folder is watched too, and
// taking it in is no change of its own.
func TestWatchOutsideInclude(t *testing.T) {
	root := t.TempDir()
	talk, code := filepath.Join(root, "talk"), filepath.Join(root, "code")
	os.MkdirAll(talk, 0o755)
	os.MkdirAll(code, 0o755)
	yaml := filepath.Join(code, "compose.yaml")
	os.WriteFile(yaml, []byte("services: {}\n"), 0o644)
	os.WriteFile(filepath.Join(talk, "talk.md"), []byte("# Talk\n\n<!-- include: ../code/compose.yaml window=mac -->\n"), 0o644)
	s, err := New(talk, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	res, err := http.Get(ts.URL + "/talk.html")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	s.watchMu.Lock()
	before, now := s.watchSig, s.signature()
	s.watchMu.Unlock()
	if before != now || len(s.outside) != 1 {
		t.Fatalf("rendering the deck should take in the outside file quietly (%d files)", len(s.outside))
	}
	os.WriteFile(yaml, []byte("services:\n  web: {}\n"), 0o644)
	s.watchMu.Lock()
	after := s.signature()
	s.watchMu.Unlock()
	if after == now {
		t.Fatal("an edit of the included file outside the folder is not seen")
	}
}

func TestIndexLinksPDFsBesideTheDecks(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a", "b"} {
		os.WriteFile(filepath.Join(dir, n+".md"), []byte("# "+n+"\n"), 0o644)
	}
	os.MkdirAll(filepath.Join(dir, "pdfs"), 0o755)
	os.WriteFile(filepath.Join(dir, "pdfs", "a.pdf"), []byte("%PDF"), 0o644)
	s, err := New(dir, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	res, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(b), `href="pdfs/a.pdf"`) || strings.Contains(string(b), "pdfs/b.pdf") {
		t.Errorf("index should link pdfs/a.pdf only")
	}
}
