package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/felipeg48/simple-ideas/internal/cdp"
	"github.com/felipeg48/simple-ideas/internal/deck"
)

// TestAssistFill fills two local editors headless: one with its own title
// box (LinkedIn's kind), one where the title is the first line (Medium's).
func TestAssistFill(t *testing.T) {
	chrome := findChrome()
	if chrome == "" || testing.Short() {
		t.Skip("needs Chrome")
	}
	pages := map[string]string{
		"/article/new/": `<textarea placeholder="Title" style="width:600px;height:40px"></textarea><div contenteditable="true" aria-label="Article body" style="width:600px;height:400px"></div>`,
		"/new-story":    `<div contenteditable="true" style="width:600px;height:400px"><h3 data-placeholder="Title"><br></h3></div>`,
	}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<!doctype html><body>" + pages[r.URL.Path] + "</body>"))
	}))
	defer ts.Close()
	a := assistContent{Title: "Retries that pay", HTML: "<h2>Why</h2><p>One <strong>retry</strong> fixed nine declines.</p><ul><li>idempotency keys</li></ul>", Text: "Why One retry fixed nine declines. idempotency keys"}
	for path, wantTitle := range map[string]bool{"/article/new/": true, "/new-story": false} {
		c, err := cdp.Launch(chrome, 1000, 800)
		if err != nil {
			t.Fatal(err)
		}
		if err := assistOpen(c, ts.URL+path); err != nil {
			t.Fatal(err)
		}
		var st assistState
		for i := 0; i < 50 && !st.Body; i++ { // a slow runner can still be on about:blank
			if st, _ = assistFind(c); !st.Body {
				time.Sleep(100 * time.Millisecond)
			}
		}
		if !st.Body || st.Title != wantTitle {
			t.Fatalf("%s: found %+v", path, st)
		}
		how, _ := assistFill(c, st, a)
		raw, _ := c.Eval(`JSON.stringify([(document.querySelector('textarea') || {value: ''}).value, document.querySelector('[data-si-assist=body]').innerHTML])`)
		var s string
		json.Unmarshal(raw, &s)
		var got []string
		json.Unmarshal([]byte(s), &got)
		c.Close()
		if how == "" || len(got) != 2 {
			t.Fatalf("%s: not filled (%q) %q", path, how, s)
		}
		title, body := got[0], got[1]
		if !wantTitle {
			title = body
		}
		if !strings.Contains(title, "Retries that pay") || !strings.Contains(body, "<strong>retry</strong>") || !strings.Contains(body, "idempotency keys") {
			t.Errorf("%s (%s): title %q body %q", path, how, got[0], body)
		}
		t.Logf("%s: %s", path, how)
	}
}

func TestAssistArticlePictures(t *testing.T) {
	dir := t.TempDir()
	src := dir + "/a.md"
	os.WriteFile(src, []byte("---\ntitle: Pics\ntype: article\n---\n\n# Pics\n\nText.\n\n![local](img/a.png)\n\n![web](https://example.com/b.png)\n"), 0o644)
	d, err := deck.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	c, err := assistArticle(d, "")
	if err != nil {
		t.Fatal(err)
	}
	if c.Title != "Pics" || len(c.Left) != 1 || c.Left[0] != "img/a.png" || !strings.Contains(c.HTML, "https://example.com/b.png") || strings.Contains(c.HTML, "img/a.png") {
		t.Fatalf("%+v", c)
	}
	if c, _ = assistArticle(d, "https://site.example/post"); len(c.Left) != 0 || !strings.Contains(c.HTML, "https://site.example/post/img/a.png") {
		t.Fatalf("with base: %+v", c)
	}
}
