package serve

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func opsDo(t *testing.T, ts *httptest.Server, token, method, path string, body []byte) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(method, ts.URL+"/_si/ops/v1/"+path, bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	b := new(bytes.Buffer)
	b.ReadFrom(r.Body)
	return r.StatusCode, b.String()
}

func TestOpsAPI(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "talk.md"), []byte("# One\n"), 0o644)
	ops := &Ops{Token: "sio_x", Root: root, Mode: "live"}
	ts := httptest.NewServer(ops.Handler())
	defer ts.Close()
	if code, _ := opsDo(t, ts, "", "GET", "status", nil); code != 404 {
		t.Errorf("no token: %d, want 404", code)
	}
	if code, _ := opsDo(t, ts, "wrong", "GET", "status", nil); code != 404 {
		t.Errorf("wrong token: %d", code)
	}
	if code, body := opsDo(t, ts, "sio_x", "GET", "status", nil); code != 200 || !strings.Contains(body, `"mode":"live"`) {
		t.Errorf("status: %d %s", code, body)
	}
	if code, _ := opsDo(t, ts, "sio_x", "PUT", "files/talk.md", []byte("# Two\n")); code != 200 {
		t.Fatalf("put: %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "talk.md")); string(b) != "# Two\n" {
		t.Errorf("put wrote %q", b)
	}
	for _, bad := range []string{"files/..%2Fescape.md", "files/.si-ops/undo/1/x"} {
		if code, _ := opsDo(t, ts, "sio_x", "PUT", bad, []byte("x")); code == 200 {
			t.Errorf("%s was written", bad)
		}
	}
	if code, _ := opsDo(t, ts, "sio_x", "POST", "content/undo", nil); code != 200 {
		t.Fatalf("undo: %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "talk.md")); string(b) != "# One\n" {
		t.Errorf("undo put back %q", b)
	}
	// a whole new content, then undo: the old file back, the new one gone
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	tw.WriteHeader(&tar.Header{Name: "new.md", Mode: 0o644, Size: 6, Typeflag: tar.TypeReg})
	tw.Write([]byte("# New\n"))
	tw.Close()
	zw.Close()
	if code, body := opsDo(t, ts, "sio_x", "POST", "content", buf.Bytes()); code != 200 {
		t.Fatalf("content: %d %s", code, body)
	}
	if _, err := os.Stat(filepath.Join(root, "talk.md")); err == nil {
		t.Error("content replaces: the old file is gone")
	}
	opsDo(t, ts, "sio_x", "POST", "content/undo", nil)
	if _, err := os.Stat(filepath.Join(root, "talk.md")); err != nil {
		t.Error("undo brings the old file back")
	}
	if _, err := os.Stat(filepath.Join(root, "new.md")); err == nil {
		t.Error("undo removes the file the change added")
	}
	site := &Ops{Token: "sio_x", Root: root, Mode: "site"}
	ts2 := httptest.NewServer(site.Handler())
	defer ts2.Close()
	if code, _ := opsDo(t, ts2, "sio_x", "PUT", "files/talk.md", []byte("x")); code != 409 {
		t.Errorf("site mode: %d, want 409", code)
	}
}

func TestOpsLabKey(t *testing.T) {
	work := t.TempDir()
	lab := &Lab{Key: "AAAA-BBBB", Dir: work}
	lab.hub = newTermHub(work)
	ops := &Ops{Token: "sio_x", Root: t.TempDir(), Mode: "lab", Lab: lab}
	ts := httptest.NewServer(ops.Handler())
	defer ts.Close()
	code, body := opsDo(t, ts, "sio_x", "POST", "lab/key", nil)
	if code != 200 || lab.key() == "AAAA-BBBB" || !strings.Contains(body, lab.key()) {
		t.Errorf("lab/key: %d %s (key %s)", code, body, lab.key())
	}
	if code, _ := opsDo(t, ts, "sio_x", "PUT", "lab/files/notes/a.txt", []byte("hi")); code != 200 {
		t.Errorf("lab/files: %d", code)
	}
	if b, _ := os.ReadFile(filepath.Join(work, "notes", "a.txt")); string(b) != "hi" {
		t.Errorf("lab file: %q", b)
	}
}
