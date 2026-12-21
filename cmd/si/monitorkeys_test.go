//go:build !windows

package main

import (
	"bytes"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/creack/pty"
)

// TestMonitorKeysOnATerminal: si play on a real pseudo-terminal (the keys
// only run when both streams are a terminal). m shows the monitor, p the
// phone codes, Esc goes back to the monitor, w opens the web monitor (here a
// stand-in "open" that writes down the address, so no window opens), q quits.
func TestMonitorKeysOnATerminal(t *testing.T) {
	if testing.Short() {
		t.Skip("starts si play")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n\n---\n\n## One\n\nWords.\n"), 0o644)
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	opened := filepath.Join(dir, "opened.txt")
	for _, name := range []string{"open", "xdg-open"} {
		os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho \"$@\" >> "+opened+"\n"), 0o755)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	cmd := exec.Command(os.Args[0])
	env := []string{"SI_TEST_EXEC=" + strings.Join([]string{"play", filepath.Join(dir, "talk.md"), "--addr", addr, "--no-open"}, "\x1f"),
		"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH"), "TERM=xterm-256color"}
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "NO_COLOR=") && !strings.HasPrefix(e, "PATH=") && !strings.HasPrefix(e, "TERM=") && !strings.HasPrefix(e, "SI_VIEW=") {
			env = append(env, e)
		}
	}
	cmd.Env = env
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 50, Cols: 120})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { cmd.Process.Kill(); cmd.Wait(); tty.Close() }()
	var mu sync.Mutex
	var out bytes.Buffer
	go func() {
		b := make([]byte, 4096)
		for {
			n, err := tty.Read(b)
			mu.Lock()
			out.Write(b[:n])
			mu.Unlock()
			if err != nil {
				return
			}
		}
	}()
	since := 0
	wait := func(what string) {
		t.Helper()
		for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
			mu.Lock()
			s := out.String()
			mu.Unlock()
			if i := strings.Index(s[since:], what); i >= 0 {
				since += i + len(what)
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("no %q on the terminal; it shows:\n%q", what, out.String()[since:])
	}
	wait(addr)
	tty.Write([]byte("m"))
	wait("\x1b[?1049h") // the alternate screen
	wait("p codes")
	tty.Write([]byte("p"))
	wait("the links as QR codes")
	tty.Write([]byte{0x1b})
	wait("p codes") // back on the monitor
	tty.Write([]byte("w"))
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if b, _ := os.ReadFile(opened); strings.Contains(string(b), "/_si/monitor?k=") {
			break
		}
	}
	if b, _ := os.ReadFile(opened); !strings.Contains(string(b), "http://"+addr+"/_si/monitor?k=") && !strings.Contains(string(b), "/_si/monitor?k=") {
		t.Errorf("w did not open the web monitor: %q", b)
	}
	tty.Write([]byte("q"))
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("q did not quit si play")
	}
	mu.Lock()
	defer mu.Unlock()
	if !strings.Contains(out.String(), "\x1b[?1049l") {
		t.Error("the main screen is not restored on quit")
	}
}
