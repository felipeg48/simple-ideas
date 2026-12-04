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
	"github.com/felipeg48/simple-ideas/internal/ui"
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
	opsAddr, opsToken, stopOps := startOps(absOr(srcRoot(src)), lab, o, addr, stderr)
	defer stopOps()
	stop := make(chan struct{})
	go srv.Watch(stop)
	hs := &http.Server{Handler: srv.LabHandler(lab), ReadHeaderTimeout: 10 * time.Second}
	go hs.Serve(ln)
	open := "http://localhost:" + portOf(ln.Addr().String())
	link := open + "/go/" + key
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	pr := printer(stdout, stderr)
	if pr == nil || !ui.Terminal(os.Stdin) { // a container, a pipe: plain lines, Ctrl-C (the operator reads the key from the log)
		fmt.Fprintf(stdout, "si lab %s · %s\n  files        %s\n  open         %s\n  key          %s\n", version, filepath.Base(absOr(src)), dir, link, key)
		if opsAddr != "" {
			fmt.Fprintf(stdout, "  operator     http://%s  (si ops; token %s, shown once)\n", opsAddr, opsToken)
		}
		fmt.Fprintln(stdout, "  This page gives a shell to whoever has the key.\n  Ctrl-C stops the lab.")
		<-sig
		close(stop)
		hs.Close()
		return exitOK
	}
	pr.Header("🧪", "si lab "+version, "serving "+shown(src))
	pr.Item(ui.OK, "files", dir, "shells, Run and checks run here")
	if lab.Orig != "" {
		pr.Item(ui.OK, "reset", lab.Orig, "the pristine copy")
	}
	pr.Item(ui.Info, "open", link, "the link carries the key")
	pr.Item(ui.Info, "key", key, "anyone with it gets a shell here")
	if opsAddr != "" {
		pr.Item(ui.Info, "operator", "http://"+opsAddr, "si ops; token "+opsToken+" (shown once)")
	}
	pr.Hint("o open · r reset the lab (twice) · q quit")
	restore := ui.Keys(os.Stdin)
	defer restore()
	keys := make(chan byte, 4)
	go func() {
		b := make([]byte, 1)
		for {
			if n, err := os.Stdin.Read(b); err != nil || n == 0 {
				return
			}
			keys <- b[0]
		}
	}()
	armed := time.Time{}
	for {
		select {
		case <-sig:
			close(stop)
			hs.Close()
			return exitOK
		case k := <-keys:
			switch k {
			case 'q', 'Q', 3: // q, Ctrl-C in cbreak
				close(stop)
				hs.Close()
				return exitOK
			case 'o', 'O':
				openBrowser(link)
			case 'r', 'R':
				if time.Since(armed) > 3*time.Second {
					armed = time.Now()
					pr.Item(ui.Warn, "reset", "press r again to reset the lab", "files back, progress cleared, shells restarted")
					continue
				}
				armed = time.Time{}
				if err := lab.Reset(); err != nil {
					pr.Item(ui.Fail, "reset", err.Error(), "")
				} else {
					pr.Item(ui.OK, "reset", "the lab is as it started", "reload the page")
				}
			}
		}
	}
}

func portOf(addr string) string {
	_, p, _ := net.SplitHostPort(addr)
	return p
}

// srcRoot is the folder of a lab's sources.
func srcRoot(src string) string {
	if st, err := os.Stat(src); err == nil && !st.IsDir() {
		return filepath.Dir(src)
	}
	return src
}
