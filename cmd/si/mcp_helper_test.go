package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"

	"github.com/felipeg48/simple-ideas/internal/mcp"
)

// mcpHelper is si mcp <root> as its own process with the working folder
// cwd, the way a native app runs it. ask sends one tools/call and reads its
// answer (one request at a time).
type mcpHelper struct {
	t   *testing.T
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
	n   int
}

func startMCPHelper(t *testing.T, root, cwd string) *mcpHelper {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "SI_TEST_EXEC=mcp\x1f"+root)
	cmd.Dir = cwd
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	h := &mcpHelper{t: t, cmd: cmd, in: in, out: bufio.NewReaderSize(out, 1<<20)}
	t.Cleanup(h.stop)
	return h
}

func (h *mcpHelper) stop() {
	h.in.Close()
	h.cmd.Wait()
}

func (h *mcpHelper) ask(tool string, args map[string]any) map[string]any {
	h.t.Helper()
	h.n++
	req, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": h.n, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": args}})
	h.in.Write(append(req, '\n'))
	line, err := h.out.ReadBytes('\n')
	if err != nil {
		h.t.Fatalf("%s: %v", tool, err)
	}
	var resp struct {
		Result struct {
			Structured map[string]any `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(line, &resp); err != nil || resp.Result.Structured == nil {
		h.t.Fatalf("%s: %v %.300s", tool, err, line)
	}
	return resp.Result.Structured
}

// Issue #85: outline, slide and preview name the same workspace-relative
// file, line and range for one problem, whatever folder the helper runs in
// (a Finder-launched app's is /).
func TestNativeDiagnosticsAnyWorkingFolder(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	root = filepath.Join(root, "fx", "adoc")
	main := "= Main\n\n== Intro\n\nText.\n\ninclude::parts/one.adoc[]\n"
	writeFiles(t, root, map[string]string{"main.adoc": main, "parts/one.adoc": "== Part one\n\nFirst.\n\nMore.\n\nSee <<nowhere>>.\n"})
	const want = `[{"column":5,"end_column":16,"end_line":7,"file":"parts/one.adoc","line":7,`
	for _, cwd := range []string{string(filepath.Separator), root, filepath.Dir(root), filepath.Join(root, "parts"), t.TempDir()} {
		h := startMCPHelper(t, root, cwd)
		for _, tool := range []string{"si_native_outline", "si_native_slide", "si_native_preview"} {
			for _, src := range []any{nil, main} {
				args := map[string]any{"protocol_version": 1, "request_id": "d", "path": "main.adoc"}
				if src != nil {
					args["source"] = src
				} else if tool == "si_native_slide" {
					continue // it needs source
				}
				b, _ := json.Marshal(h.ask(tool, args)["diagnostics"])
				if got := string(b); len(got) < len(want) || got[:len(want)] != want {
					t.Errorf("cwd %s, %s (source %v): %s", cwd, tool, src != nil, got)
				}
			}
		}
		h.stop()
	}
}

// Issue #88: of two previews of one document written back to back, the one
// the client wrote last is never the superseded one, in 1,000 pairs per
// protocol.
func TestNativeSupersedeFollowsWireOrder(t *testing.T) {
	defer removeNativeBundles()
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"talk.md": "---\ntitle: T\n---\n\n# T\n\n---\n\n## Two\n\nText.\n"})
	pairs := 1000
	if testing.Short() {
		pairs = 100
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	srv := &mcp.Server{Name: "si", Version: version, Tools: []mcp.Tool{nativePreviewTool(root)}}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(inR, outW) }()
	out := bufio.NewReaderSize(outR, 1<<20)
	req := func(id int, proto int, rid string) string {
		return fmt.Sprintf(`{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"si_native_preview","arguments":{"protocol_version":%d,"path":"talk.md","request_id":%q}}}`+"\n", id, proto, rid)
	}
	for _, proto := range []int{1, 3} {
		olderOK, olderSuperseded := 0, 0
		for i := 0; i < pairs; i++ {
			go io.WriteString(inW, req(2*i, proto, "older")+req(2*i+1, proto, "newer"))
			for n := 0; n < 2; n++ {
				line, err := out.ReadBytes('\n')
				if err != nil {
					t.Fatal(err)
				}
				var resp struct {
					Result struct {
						S struct {
							OK        bool   `json:"ok"`
							RequestID string `json:"request_id"`
							Error     struct {
								Code string `json:"code"`
							} `json:"error"`
						} `json:"structuredContent"`
					} `json:"result"`
				}
				if err := json.Unmarshal(line, &resp); err != nil {
					t.Fatal(err)
				}
				switch s := resp.Result.S; {
				case s.RequestID == "newer" && !s.OK:
					t.Fatalf("protocol %d, pair %d: the later request answered %s", proto, i, s.Error.Code)
				case s.RequestID == "older" && s.OK:
					olderOK++
				case s.RequestID == "older" && s.Error.Code == "superseded":
					olderSuperseded++
				case s.RequestID == "older":
					t.Fatalf("protocol %d, pair %d: the earlier request answered %s", proto, i, s.Error.Code)
				}
			}
		}
		t.Logf("protocol %d: %d pairs, the later request always ok; the earlier ok %d, superseded %d", proto, pairs, olderOK, olderSuperseded)
	}
	inW.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// Issue #88: a helper stopped by a signal in the middle of a render leaves
// none of its private folders behind.
func TestNativeSignalLeavesNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no SIGTERM to send")
	}
	root := nativePerfWorkspace(t, 8000, 0)
	for _, sig := range []os.Signal{syscall.SIGTERM, os.Interrupt} {
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		h := startMCPHelper(t, root, root)
		t0 := time.Now()
		if got := h.ask("si_native_preview", map[string]any{"protocol_version": 3, "path": "big.md", "request_id": "warm"}); got["ok"] != true {
			t.Fatalf("%v", got["error"])
		}
		whole := time.Since(t0)
		if entries, _ := os.ReadDir(tmp); len(entries) < 3 {
			t.Fatalf("the helper's folders are not in %s: %v", tmp, entries)
		}
		// the same 8,000 slides again: the render is running when the signal comes
		io.WriteString(h.in, `{"jsonrpc":"2.0","id":99,"method":"tools/call","params":{"name":"si_native_preview","arguments":{"protocol_version":3,"path":"big.md","request_id":"big"}}}`+"\n")
		time.Sleep(whole / 5)
		h.cmd.Process.Signal(sig)
		h.cmd.Wait()
		entries, _ := os.ReadDir(tmp)
		for _, e := range entries {
			t.Errorf("%v left %s behind", sig, e.Name())
		}
	}
}
