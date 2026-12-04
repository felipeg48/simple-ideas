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
