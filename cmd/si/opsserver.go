package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/felipeg48/simple-ideas/internal/deck"
	"github.com/felipeg48/simple-ideas/internal/serve"
)

// startOps starts the operator API (/_si/ops/v1) for si serve and si lab
// on its own address: --ops-addr, else the server's host and port 7071. The
// token comes from $SI_OPERATOR_TOKEN or is made now and printed once.
// --operator off starts nothing. It returns what to print and a stop func.
func startOps(root string, lab *serve.Lab, o *options, mainAddr string, stderr io.Writer) (addr, token string, stop func()) {
	stop = func() {}
	if o.operator == "off" {
		return "", "", stop
	}
	mode := "live"
	if lab != nil {
		mode = "lab"
	} else if files, _ := deck.List(root); len(files) == 0 {
		mode = "site" // built pages: no sources to change
	}
	token = os.Getenv("SI_OPERATOR_TOKEN")
	if token == "" {
		token = serve.NewOpsToken()
	}
	addr = o.opsAddr
	if addr == "" {
		host, _, err := net.SplitHostPort(mainAddr)
		if err != nil || host == "" {
			host = "127.0.0.1"
		}
		addr = net.JoinHostPort(host, "7071")
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil && o.opsAddr == "" { // 7071 taken (another si serve): any free port, printed below
		host, _, _ := net.SplitHostPort(addr)
		ln, err = net.Listen("tcp", net.JoinHostPort(host, "0"))
	}
	if err != nil {
		fmt.Fprintf(stderr, "si: the operator API is off: %v (--ops-addr to choose another address)\n", err)
		return "", "", stop
	}
	serve.Version = version
	log.SetOutput(io.MultiWriter(os.Stderr, serve.OpsLog))
	ops := &serve.Ops{Token: token, Root: root, Mode: mode, Lab: lab, Start: time.Now()}
	hs := &http.Server{Handler: ops.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go hs.Serve(ln)
	return ln.Addr().String(), token, func() { hs.Close() }
}

// opsTokenNote is how the start lines name the operator token: a token si made
// is printed once; one from $SI_OPERATOR_TOKEN is the user's own and stays
// off the screen (a filmed or shared terminal shows no secret).
func opsTokenNote(token string) string {
	if os.Getenv("SI_OPERATOR_TOKEN") != "" {
		return "token from $SI_OPERATOR_TOKEN"
	}
	return "token " + token + ", shown once"
}
