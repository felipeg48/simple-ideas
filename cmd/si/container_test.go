package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestContainerBits(t *testing.T) {
	if got := imageName("/x/My Tutorial"); got != "si/my-tutorial" {
		t.Errorf("imageName = %q", got)
	}
	if got := imageName("talk.md"); got != "si/talk" {
		t.Errorf("imageName(file) = %q", got)
	}
	if p, err := platforms("linux/amd64,linux/arm64"); err != nil || strings.Join(p, ",") != "amd64,arm64" {
		t.Errorf("platforms: %v %v", p, err)
	}
	if _, err := platforms("windows/amd64"); err == nil {
		t.Error("only linux platforms")
	}
	cf := containerfile("si/talk:1", "site", 7070, []string{"arm64"})
	for _, want := range []string{"FROM scratch", "ARG TARGETARCH=arm64", "COPY --chmod=755 bin/si-linux-${TARGETARCH} /si", "COPY --chown=65532:65532 site/ /site/", "USER 65532:65532", "EXPOSE 7070 7071",
		`HEALTHCHECK --interval=30s --timeout=3s CMD ["/si", "health", "http://127.0.0.1:7070/_si/health"]`, `ENTRYPOINT ["/si", "serve", "/site", "--addr", "0.0.0.0:7070", "--ops-addr", "0.0.0.0:7071"]`} {
		if !strings.Contains(cf, want) {
			t.Errorf("Containerfile lacks %s:\n%s", want, cf)
		}
	}
	if !strings.Contains(containerfile("x", "live", 7070, []string{"amd64"}), `COPY --chown=65532:65532 src/ /src/`) {
		t.Error("--serve live copies the sources")
	}
	if _, _, err := findEngine("kubelet"); err == nil || !strings.Contains(err.Error(), "use container, docker") {
		t.Errorf("unknown --engine: %v", err)
	}
	if path0("ghcr.io/me/x:1") != "me/x:1" || path0("si/x") != "si/x" {
		t.Error("path0 drops a registry host only")
	}
}

func TestCopyTreeSkip(t *testing.T) {
	src, dst := t.TempDir(), filepath.Join(t.TempDir(), "out")
	os.MkdirAll(filepath.Join(src, "dist"), 0o755)
	os.MkdirAll(filepath.Join(src, ".git"), 0o755)
	os.WriteFile(filepath.Join(src, "a.md"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(src, "dist", "x.html"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(src, ".git", "HEAD"), []byte("h"), 0o644)
	if err := copyTreeSkip(src, dst, []string{filepath.Join(src, "dist")}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, "a.md")); err != nil {
		t.Error(err)
	}
	for _, no := range []string{"dist/x.html", ".git/HEAD"} {
		if _, err := os.Stat(filepath.Join(dst, no)); err == nil {
			t.Errorf("%s was copied", no)
		}
	}
}

func TestHealth(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	defer ok.Close()
	bad := httptest.NewServer(http.NotFoundHandler())
	defer bad.Close()
	var out, errb bytes.Buffer
	if code := run([]string{"health", ok.URL}, &out, &errb); code != exitOK {
		t.Errorf("health ok: %d %s", code, errb.String())
	}
	if code := run([]string{"health", bad.URL}, &out, &errb); code == exitOK {
		t.Error("health on a 404 fails")
	}
}

// TestDistContainerFilesOnly: si dist --container --files-only writes the
// folder (with --si-binary, no download) and builds nothing.
func TestDistContainerFilesOnly(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "talk")
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "talk.md"), []byte("---\ntitle: Talk\n---\n\n# Hello\n"), 0o644)
	bin := filepath.Join(root, "si-linux")
	os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o644)
	t.Setenv("PATH", "")
	var out, errb bytes.Buffer
	if code := run([]string{"dist", "-o", filepath.Join(root, "dist"), "--container", "--files-only", "--platform", "linux/amd64", "--si-binary", bin, src}, &out, &errb); code != exitOK {
		t.Fatalf("dist --container: %d\n%s%s", code, out.String(), errb.String())
	}
	dir := filepath.Join(root, "dist-container")
	for _, f := range []string{"Containerfile", "README.md", "site/talk.html", "bin/si-linux-amd64"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(filepath.Join(dir, "bin", "si-linux-amd64")); err != nil || fi.Mode()&0o111 == 0 {
			t.Error("the Linux si is executable")
		}
	}
	if !strings.Contains(out.String(), "docker build -t si/talk:") {
		t.Errorf("says how to build it:\n%s", out.String())
	}
}

func TestLabImage(t *testing.T) {
	sp := labSettings(filepath.Join("..", "..", "examples", "lab-image", "unix-lab.md"))
	if sp.base != "ubuntu:24.04" || !strings.Contains(sp.setup, "apt-get install") || !strings.HasSuffix(sp.files, "files") {
		t.Fatalf("labSettings = %+v", sp)
	}
	cf := labContainerfile("si/unix:1", sp, 7070, []string{"arm64"})
	for _, want := range []string{"FROM ubuntu:24.04", "RUN apt-get update", "COPY lab/ /lab/", "USER learner", "WORKDIR /lab",
		`ENTRYPOINT ["si", "lab", "/src", "--addr", "0.0.0.0:7070", "--lab-dir", "/lab", "--ops-addr", "0.0.0.0:7071"]`, `org.opencontainers.image.title="unix"`} {
		if !strings.Contains(cf, want) {
			t.Errorf("lab Containerfile lacks %s:\n%s", want, cf)
		}
	}
	if sp := labSettings(t.TempDir()); sp.base != "ubuntu:24.04" || sp.setup != "" {
		t.Errorf("a folder with no lab: %+v", sp)
	}
}
