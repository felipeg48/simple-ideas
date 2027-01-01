//go:build !windows

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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
	os.WriteFile(talk, []byte("# Talk\n\nWords on the slide.\n\n![A picture](pic.png)\n"), 0o644)
	pic := bytes.Repeat([]byte{0x89, 'P', 'N', 'G', 7}, 20000) // 100 KB, inlined by si build
	os.WriteFile(filepath.Join(dir, "pic.png"), pic, 0o644)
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
		if rest, ok := strings.CutPrefix(so.String(), "si-ready "); ok { // the first line on stdout (issue #84)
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
	// the picture the build inlined is linked, not in the page (issue #84)
	if len(got) > len(b)-len(pic) || bytes.Contains(got, []byte("data:image/png")) {
		t.Errorf("the play page is %d bytes, the bundle's %d: the picture is still inlined", len(got), len(b))
	}
	if i := bytes.Index(got, []byte("/_si/bundle-media/")); i < 0 {
		t.Error("no linked medium")
	} else {
		u := string(got[i:])
		u = u[:strings.IndexAny(u, `"') `)]
		if sum := sha256.Sum256(pic); u != "/_si/bundle-media/"+hex.EncodeToString(sum[:])+".png" { // <sha256><ext>, as documented (issue #88)
			t.Errorf("the medium's name is %s, not its SHA-256", u)
		}
		res, err := http.Get(strings.TrimSuffix(ready.URL, "/talk.html") + u)
		if err != nil {
			t.Fatal(err)
		}
		m, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if !bytes.Equal(m, pic) || res.Header.Get("Content-Type") != "image/png" {
			t.Errorf("the linked medium: %d bytes, %s", len(m), res.Header.Get("Content-Type"))
		}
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
