//go:build !windows

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

// si play --bundle --ready: the si-ready line names the page, and the page is
// the built one (not drawn again), with the play scripts in it.
func TestPlayBundleReady(t *testing.T) {
	if runtime.GOOS == "windows" || testing.Short() {
		t.Skip("a signal")
	}
	t.Setenv("SI_HOME", t.TempDir())
	dir, bundle := t.TempDir(), t.TempDir()
	talk := filepath.Join(dir, "talk.md")
	os.WriteFile(talk, []byte("# Talk\n\nWords on the slide.\n"), 0o644)
	var bo, be bytes.Buffer
	if code := run([]string{"build", talk, "-o", bundle}, &bo, &be); code != exitOK {
		t.Fatalf("build: %s", be.String())
	}
	page := filepath.Join(bundle, "talk.html")
	b, _ := os.ReadFile(page)
	os.WriteFile(page, bytes.Replace(b, []byte("Words on the slide."), []byte("Drawn by the preview."), 1), 0o644)
	later := time.Now().Add(time.Second)
	os.Chtimes(page, later, later)

	if code := run([]string{"serve", talk, "--bundle", bundle}, io.Discard, io.Discard); code != exitUsage {
		t.Errorf("serve --bundle: exit %d", code)
	}
	if code := run([]string{"play", talk, "--bundle", talk}, io.Discard, io.Discard); code != exitUsage {
		t.Errorf("--bundle <file>: exit %d", code)
	}

	var so syncBuf
	var se bytes.Buffer
	done := make(chan int)
	go func() {
		done <- run([]string{"play", talk, "--bundle", bundle, "--ready", "--addr", "127.0.0.1:0"}, &so, &se)
	}()
	var ready struct {
		URL    string
		Bundle bool
	}
	for i := 0; i < 200 && ready.URL == ""; i++ {
		time.Sleep(20 * time.Millisecond)
		if _, rest, ok := strings.Cut(so.String(), "si-ready "); ok {
			line, _, _ := strings.Cut(rest, "\n")
			json.Unmarshal([]byte(line), &ready)
		}
	}
	if !strings.HasSuffix(ready.URL, "/talk.html") || !ready.Bundle {
		t.Fatalf("ready line: %+v\n%s%s", ready, so.String(), se.String())
	}
	res, err := http.Get(ready.URL)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(res.Body)
	res.Body.Close()
	if !bytes.Contains(got, []byte("Drawn by the preview.")) || !bytes.Contains(got, []byte("/_si/events")) {
		t.Errorf("the page is not the bundle's play page")
	}
	syscall.Kill(os.Getpid(), syscall.SIGINT)
	select {
	case code := <-done:
		if code != exitOK {
			t.Errorf("exit %d: %s", code, se.String())
		}
	case <-time.After(20 * time.Second):
		t.Fatal("si play did not stop")
	}
}
