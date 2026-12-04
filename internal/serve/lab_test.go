package serve

import (
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLabHandler: the key opens the lab (a cookie); without it, a gate page
// and no API; the sources stay hidden; a check runs in the lab folder.
func TestLabHandler(t *testing.T) {
	src, work := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(src, "unix.md"), []byte("---\ntype: lab\ntitle: Unix\n---\n\n# Unix\n\n## Make a folder\n\n```bash\nmkdir notes\n```\n\n<!-- check: test -d notes -->\n"), 0o644)
	s, err := New(src, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	lab := &Lab{Key: "7Q2M-4KXD", Dir: work}
	defer lab.Close()
	ts := httptest.NewServer(s.LabHandler(lab))
	defer ts.Close()

	r, _ := http.Get(ts.URL + "/unix.html")
	if r.StatusCode != http.StatusUnauthorized {
		t.Errorf("no key: %d, want the gate", r.StatusCode)
	}
	r, _ = http.Post(ts.URL+"/_si/check", "application/json", strings.NewReader(`{}`))
	if r.StatusCode != http.StatusForbidden {
		t.Errorf("no key, the API: %d", r.StatusCode)
	}
	r, _ = http.Get(ts.URL + "/go/WRONG-KEY1")
	if r.StatusCode != http.StatusUnauthorized {
		t.Errorf("a wrong key: %d", r.StatusCode)
	}
	if r, _ = http.Get(ts.URL + "/_si/health"); r.StatusCode != 200 {
		t.Errorf("health needs no key: %d", r.StatusCode)
	}

	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	r, err = c.Get(ts.URL + "/go/7q2m-4kxd") // any case
	if err != nil || r.StatusCode != 200 {
		t.Fatalf("the key opens the lab: %v %v", r.StatusCode, err)
	}
	r, _ = c.Get(ts.URL + "/unix.html")
	if r.StatusCode != 200 {
		t.Errorf("the page with the key: %d", r.StatusCode)
	}
	if r, _ = c.Get(ts.URL + "/unix.md"); r.StatusCode != 404 {
		t.Errorf("the source is hidden: %d", r.StatusCode)
	}
	check := func() string {
		req, _ := http.NewRequest("POST", ts.URL+"/_si/check", strings.NewReader(`{"page":"/unix.html","cmd":"test -d notes"}`))
		req.Header.Set("Origin", ts.URL)
		req.Header.Set("Content-Type", "application/json")
		r, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b := make([]byte, 512)
		n, _ := r.Body.Read(b)
		return string(b[:n])
	}
	if got := check(); !strings.Contains(got, `"pass":false`) {
		t.Errorf("before mkdir: %s", got)
	}
	os.Mkdir(filepath.Join(work, "notes"), 0o755)
	if got := check(); !strings.Contains(got, `"pass":true`) {
		t.Errorf("the check runs in the lab folder: %s", got)
	}
	if k := NewLabKey(); len(k) != 9 || k[4] != '-' || strings.ContainsAny(k, "01OIL") {
		t.Errorf("NewLabKey = %q", k)
	}
}

// TestLabProgressAndReset: progress kept in the lab folder; Reset puts the
// files back from the pristine copy and clears it; files need the key.
func TestLabProgressAndReset(t *testing.T) {
	src, work := t.TempDir(), t.TempDir()
	orig := work + ".orig"
	os.MkdirAll(orig, 0o755)
	defer os.RemoveAll(orig)
	os.WriteFile(filepath.Join(orig, "todo.txt"), []byte("one\n"), 0o644)
	os.WriteFile(filepath.Join(work, "todo.txt"), []byte("changed\n"), 0o644)
	os.WriteFile(filepath.Join(work, "extra.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(src, "lab.md"), []byte("---\ntype: lab\ntitle: L\n---\n\n# L\n"), 0o644)
	s, _ := New(src, nil, "", "")
	lab := &Lab{Key: "AAAA-BBBB", Dir: work, Orig: orig}
	defer lab.Close()
	ts := httptest.NewServer(s.LabHandler(lab))
	defer ts.Close()
	if r, _ := http.Get(ts.URL + "/_si/term/api/ls?dir=" + work); r.StatusCode != http.StatusForbidden {
		t.Errorf("files need the key: %d", r.StatusCode)
	}
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	c.Get(ts.URL + "/go/AAAA-BBBB")
	post := func(path, body string) int {
		req, _ := http.NewRequest("POST", ts.URL+path, strings.NewReader(body))
		req.Header.Set("Origin", ts.URL)
		req.Header.Set("Content-Type", "application/json")
		r, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return r.StatusCode
	}
	if code := post("/_si/lab/progress", `{"page":"/lab.html","cmd":"test -d notes","pass":true}`); code != http.StatusNoContent {
		t.Fatalf("progress: %d", code)
	}
	b, _ := os.ReadFile(filepath.Join(work, ".si-progress.json"))
	if !strings.Contains(string(b), `"test -d notes": true`) {
		t.Errorf("progress file: %s", b)
	}
	if code := post("/_si/lab/reset", ``); code != 200 {
		t.Fatalf("reset: %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(work, "todo.txt")); string(b) != "one\n" {
		t.Errorf("reset restores the files: %q", b)
	}
	for _, gone := range []string{"extra.txt", ".si-progress.json"} {
		if _, err := os.Stat(filepath.Join(work, gone)); err == nil {
			t.Errorf("reset removes %s", gone)
		}
	}
	lab.Orig = ""
	if code := post("/_si/lab/reset", ``); code != http.StatusConflict {
		t.Errorf("no pristine copy: %d", code)
	}
}
