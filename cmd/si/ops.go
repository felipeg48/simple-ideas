package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/felipeg48/simple-ideas/internal/home"
)

// si ops [url] <command>: the operator's client for a running si serve or
// si lab (the operator API, /_si/ops/v1 on port 7071). The address comes
// from the first argument, $SI_OPS_URL or si ops login; the token from
// --token, $SI_OPERATOR_TOKEN or si ops login.
//
//	si ops http://host:7071 status
//	si ops push unix-lab.md [more files]      replace files in the running content
//	si ops pull unix-lab.md [-o file]         read a file as it runs now
//	si ops content site/                      replace the whole content (a folder)
//	si ops undo                               the last change, back
//	si ops logs [--lines 200]
//	si ops lab put files/todo.txt [todo.txt]  a file into the learner's /lab
//	si ops lab reset | lab key | lab progress
//	si ops login http://host:7071 --token sio_…   remember both (~/.si/ops.json, 0600)
func runOps(args []string, o *options, stdout, stderr io.Writer) int {
	saved := loadOpsLogin()
	url := firstNonBlank(os.Getenv("SI_OPS_URL"), saved.URL)
	if len(args) > 0 && (strings.HasPrefix(args[0], "http://") || strings.HasPrefix(args[0], "https://")) {
		url, args = args[0], args[1:]
	}
	token := firstNonBlank(o.token, os.Getenv("SI_OPERATOR_TOKEN"), saved.Token)
	if len(args) == 0 {
		return usageErr(stderr, "ops needs a command: status, push, pull, content, undo, logs, lab put|reset|key|progress, login")
	}
	if args[0] == "login" {
		if len(args) > 1 {
			url = args[1]
		}
		if url == "" || o.token == "" {
			return usageErr(stderr, "ops login needs the address and --token (si ops login http://host:7071 --token sio_…)")
		}
		if err := saveOpsLogin(opsLogin{URL: url, Token: o.token}); err != nil {
			fmt.Fprintf(stderr, "si ops: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "si ops: %s remembered (~/.si/ops.json, only you can read it)\n", url)
		return exitOK
	}
	if url == "" || token == "" {
		return usageErr(stderr, "ops needs the address and the token: si ops http://host:7071 status --token sio_… (or SI_OPS_URL, SI_OPERATOR_TOKEN, or si ops login)")
	}
	c := &opsClient{base: strings.TrimRight(url, "/") + "/_si/ops/v1/", token: token, http: &http.Client{Timeout: 2 * time.Minute}}
	lasting := func() {
		fmt.Fprintln(stdout, "  A lasting fix: change your sources and build the image again (si dist --container).")
	}
	switch args[0] {
	case "status":
		var st struct {
			Version, Mode, Content string
			Up                     int            `json:"up_seconds"`
			Lab                    map[string]any `json:"lab"`
		}
		if err := c.json("GET", "status", nil, &st); err != nil {
			return c.fail(stderr, err)
		}
		fmt.Fprintf(stdout, "  si %s · %s · up %s\n  content      %s\n", st.Version, st.Mode, (time.Duration(st.Up) * time.Second).String(), st.Content)
		if st.Lab != nil {
			fmt.Fprintf(stdout, "  learner      %v open shell(s), %v check(s) passed\n", st.Lab["shells"], st.Lab["checks_passed"])
		}
	case "push":
		if len(args) < 2 {
			return usageErr(stderr, "ops push needs the files to send (their paths as in your sources)")
		}
		for _, f := range args[1:] {
			b, err := os.ReadFile(f)
			if err != nil {
				fmt.Fprintf(stderr, "si ops: %v\n", err)
				return exitProblems
			}
			rel := filepath.ToSlash(filepath.Clean(f))
			if err := c.json("PUT", "files/"+rel, b, nil); err != nil {
				return c.fail(stderr, err)
			}
			fmt.Fprintf(stdout, "  %-30s replaced (%d bytes); open pages reload\n", rel, len(b))
		}
		lasting()
	case "pull":
		if len(args) < 2 {
			return usageErr(stderr, "ops pull needs the file to read")
		}
		b, err := c.raw("GET", "files/"+strings.TrimPrefix(args[1], "/"), nil)
		if err != nil {
			return c.fail(stderr, err)
		}
		dest := firstNonBlank(o.output, args[1])
		if dest == "-" {
			stdout.Write(b)
			return exitOK
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err == nil {
			err = os.WriteFile(dest, b, 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "si ops: %v\n", err)
			return exitProblems
		}
		fmt.Fprintf(stdout, "  %-30s pulled (%d bytes) into %s\n", args[1], len(b), dest)
	case "content":
		if len(args) < 2 {
			return usageErr(stderr, "ops content needs the folder to send")
		}
		tgz, n, err := tarFolder(args[1])
		if err != nil {
			fmt.Fprintf(stderr, "si ops: %v\n", err)
			return exitProblems
		}
		if err := c.json("POST", "content", tgz, nil); err != nil {
			return c.fail(stderr, err)
		}
		fmt.Fprintf(stdout, "  content      replaced with %s (%d files); si ops undo puts it back\n", args[1], n)
		lasting()
	case "undo":
		var u struct{ Restored, Removed []string }
		if err := c.json("POST", "content/undo", nil, &u); err != nil {
			return c.fail(stderr, err)
		}
		fmt.Fprintf(stdout, "  undo         %d file(s) put back, %d removed\n", len(u.Restored), len(u.Removed))
	case "logs":
		n := "200"
		if o.lines > 0 {
			n = fmt.Sprint(o.lines)
		}
		b, err := c.raw("GET", "logs?lines="+n, nil)
		if err != nil {
			return c.fail(stderr, err)
		}
		stdout.Write(b)
	case "lab":
		if len(args) < 2 {
			return usageErr(stderr, "ops lab needs put, reset, key or progress")
		}
		switch args[1] {
		case "put":
			if len(args) < 3 {
				return usageErr(stderr, "ops lab put needs the file (and where in /lab: si ops lab put fix.txt notes/todo.txt)")
			}
			b, err := os.ReadFile(args[2])
			if err != nil {
				fmt.Fprintf(stderr, "si ops: %v\n", err)
				return exitProblems
			}
			to := filepath.Base(args[2])
			if len(args) > 3 {
				to = args[3]
			}
			if err := c.json("PUT", "lab/files/"+filepath.ToSlash(to), b, nil); err != nil {
				return c.fail(stderr, err)
			}
			fmt.Fprintf(stdout, "  %-30s written to the learner's /lab (%d bytes)\n", to, len(b))
		case "reset":
			if err := c.json("POST", "lab/reset", nil, nil); err != nil {
				return c.fail(stderr, err)
			}
			fmt.Fprintln(stdout, "  /lab reset: the files as the lab started, progress cleared, shells restarted")
		case "key":
			var k struct{ Key string }
			if err := c.json("POST", "lab/key", nil, &k); err != nil {
				return c.fail(stderr, err)
			}
			fmt.Fprintf(stdout, "  new key      %s  (the old one stops working; open /go/%s)\n", k.Key, k.Key)
		case "progress":
			var p struct {
				Pages map[string]map[string]bool
			}
			if err := c.json("GET", "lab/progress", nil, &p); err != nil {
				return c.fail(stderr, err)
			}
			if len(p.Pages) == 0 {
				fmt.Fprintln(stdout, "  no check passed yet")
			}
			for page, cks := range p.Pages {
				fmt.Fprintf(stdout, "  %s\n", page)
				for cmd := range cks {
					fmt.Fprintf(stdout, "    ✓ %s\n", cmd)
				}
			}
		default:
			return usageErr(stderr, fmt.Sprintf("ops lab %q: use put, reset, key or progress", args[1]))
		}
	default:
		return usageErr(stderr, fmt.Sprintf("ops %q: use status, push, pull, content, undo, logs, lab or login", args[0]))
	}
	return exitOK
}

type opsClient struct {
	base, token string
	http        *http.Client
}

func (c *opsClient) raw(method, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequest(method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	r, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	switch {
	case r.StatusCode == http.StatusNotFound && strings.Contains(string(b), "404 page not found"):
		return nil, fmt.Errorf("no operator API answered there (wrong address, wrong token, or --operator off)")
	case r.StatusCode/100 != 2:
		return nil, fmt.Errorf("%s: %s", r.Status, strings.TrimSpace(string(b)))
	}
	return b, nil
}

func (c *opsClient) json(method, path string, body []byte, out any) error {
	b, err := c.raw(method, path, body)
	if err != nil || out == nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func (c *opsClient) fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "si ops: %v\n", err)
	return exitProblems
}

// tarFolder packs a folder (not its dot folders) as a .tar.gz.
func tarFolder(dir string) ([]byte, int, error) {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	n := 0
	err := filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			if p != dir && strings.HasPrefix(e.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if err := tw.WriteHeader(&tar.Header{Name: filepath.ToSlash(rel), Mode: 0o644, Size: int64(len(b)), Typeflag: tar.TypeReg}); err != nil {
			return err
		}
		n++
		_, err = tw.Write(b)
		return err
	})
	if err == nil {
		err = tw.Close()
	}
	if err == nil {
		err = zw.Close()
	}
	return buf.Bytes(), n, err
}

type opsLogin struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

func opsLoginPath() string { return home.Path("ops.json", home.Config) }

func loadOpsLogin() opsLogin {
	var l opsLogin
	if b, err := os.ReadFile(opsLoginPath()); err == nil {
		json.Unmarshal(b, &l)
	}
	return l
}

func saveOpsLogin(l opsLogin) error {
	p := opsLoginPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(l, "", "  ")
	return os.WriteFile(p, b, 0o600)
}
