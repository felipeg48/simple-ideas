package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/felipeg48/simple-ideas/internal/serve"
)

// si lab <dir|file.md> [--addr 127.0.0.1:7070] [--key K] [--dir D]: one
// learner's lab (the entry point of an image from si dist --container
// --lab). The pages render live with the terminal drawer; the shells, Run
// buttons and checks run on this machine in --dir (default the lab's
// folder; /lab in the image). Anyone with the key gets a shell: the key
// is printed once, and a fresh one is made each start unless --key or
// $SI_LAB_KEY gives it.
func runLab(args []string, o *options, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		return usageErr(stderr, "lab needs one <dir|file.md>")
	}
	src := args[0]
	srv, err := serve.New(src, nil, o.theme, o.conf)
	if err != nil {
		fmt.Fprintf(stderr, "si lab: %v\n", err)
		return exitProblems
	}
	dir := o.labDir
	if dir == "" {
		dir = src
		if st, err := os.Stat(src); err == nil && !st.IsDir() {
			dir = filepath.Dir(src)
		}
	}
	dir = absOr(dir)
	key := strings.ToUpper(firstNonBlank(o.key, os.Getenv("SI_LAB_KEY")))
	if key == "" {
		key = serve.NewLabKey()
	}
	for _, c := range strings.Split(o.labStart, ";;") { // sandbox-start: before the learner arrives
		if c = strings.TrimSpace(c); c != "" {
			cmd := exec.Command("sh", "-c", c)
			cmd.Dir, cmd.Stdout, cmd.Stderr = dir, stderr, stderr
			if err := cmd.Run(); err != nil {
				fmt.Fprintf(stderr, "si lab: start %q: %v\n", c, err)
			}
		}
	}
	lab := &serve.Lab{Key: key, Dir: dir}
	if st, err := os.Stat(dir + ".orig"); err == nil && st.IsDir() { // the image's pristine copy: Reset copies it back
		lab.Orig = dir + ".orig"
	}
	defer lab.Close()
	addr := o.addr
	if addr == "" {
		addr = "127.0.0.1:7070"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(stderr, "si lab: %v\n", err)
		return exitProblems
	}
	stop := make(chan struct{})
	go srv.Watch(stop)
	hs := &http.Server{Handler: srv.LabHandler(lab), ReadHeaderTimeout: 10 * time.Second}
	go hs.Serve(ln)
	open := "http://localhost:" + portOf(ln.Addr().String())
	fmt.Fprintf(stdout, "si lab %s · %s\n  files        %s\n  open         %s/go/%s\n  key          %s\n", version, filepath.Base(absOr(src)), dir, open, key, key)
	fmt.Fprintln(stdout, "  This page gives a shell to whoever has the key.\n  Ctrl-C stops the lab.")
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	close(stop)
	hs.Close()
	return exitOK
}

func portOf(addr string) string {
	_, p, _ := net.SplitHostPort(addr)
	return p
}
