package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestCancellationNotification(t *testing.T) {
	started := make(chan struct{})
	s := &Server{Name: "si", Version: "1", Tools: []Tool{{Name: "wait", CallContext: func(ctx context.Context, _ json.RawMessage) (Result, error) {
		close(started)
		<-ctx.Done()
		return Result{Text: "cancelled", Structured: map[string]any{"ok": false, "error": "cancelled"}}, nil
	}}}}
	r, w := io.Pipe()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- s.Serve(r, &out) }()
	fmt.Fprintln(w, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"wait","arguments":{}}}`)
	<-started
	fmt.Fprintln(w, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7,"reason":"superseded"}}`)
	w.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"cancelled"`) {
		t.Fatalf("cancellation was not delivered: %s", out.String())
	}
}

func exchange(t *testing.T, s *Server, lines ...string) map[string]map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := s.Serve(strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	got := map[string]map[string]any{}
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not one JSON message per line: %q", l)
		}
		got[string(must(json.Marshal(m["id"])))] = m
	}
	return got
}

func must(b []byte, _ error) []byte { return b }

// Both kinds of client: the 2026-07-28 stateless one (server/discover, the
// version in _meta) and an earlier one (initialize, then initialized).
func TestProtocol(t *testing.T) {
	s := &Server{Name: "si", Version: "9.9.9", Instructions: "use the tools", Tools: []Tool{
		{Name: "echo", Input: map[string]any{"type": "object"}, ReadOnly: true, Call: func(a json.RawMessage) (Result, error) {
			return Result{Text: string(a), Structured: map[string]any{"ok": true}, Images: []Image{{MIME: "image/png", Data: "AAAA"}}}, nil
		}},
		{Name: "fail", Call: func(json.RawMessage) (Result, error) { return Result{}, errors.New("bad input") }},
	}}
	r := exchange(t, s,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"c","version":"1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"echo","arguments":{"x":1}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"fail","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/list","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"1900-01-01"}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"resources/list"}`,
		`{"jsonrpc":"2.0","id":8,"method":"ping"}`,
	)
	if len(r) != 8 {
		t.Fatalf("want 8 answers (the notification gets none), got %d", len(r))
	}
	res := func(id string) map[string]any { m, _ := r[id]["result"].(map[string]any); return m }
	if res("1")["protocolVersion"] != "2025-06-18" || res("1")["serverInfo"].(map[string]any)["version"] != "9.9.9" {
		t.Errorf("initialize: %v", r["1"])
	}
	if v := res("2")["supportedVersions"].([]any); v[0] != "2026-07-28" || res("2")["resultType"] != "complete" {
		t.Errorf("discover: %v", r["2"])
	}
	if tools := res("3")["tools"].([]any); len(tools) != 2 || tools[0].(map[string]any)["annotations"].(map[string]any)["readOnlyHint"] != true {
		t.Errorf("tools/list: %v", r["3"])
	}
	c := res("4")["content"].([]any)
	if len(c) != 2 || c[0].(map[string]any)["text"] != `{"x":1}` || c[1].(map[string]any)["type"] != "image" || res("4")["structuredContent"] == nil {
		t.Errorf("tools/call: %v", r["4"])
	}
	if res("5")["isError"] != true {
		t.Errorf("a tool's error is a result with isError: %v", r["5"])
	}
	if e := r["6"]["error"].(map[string]any); e["code"].(float64) != -32022 {
		t.Errorf("unsupported version: %v", r["6"])
	}
	if e := r["7"]["error"].(map[string]any); e["code"].(float64) != -32601 {
		t.Errorf("unknown method: %v", r["7"])
	}
	if res("8") == nil {
		t.Errorf("ping: %v", r["8"])
	}
}

// One process, many requests (issue #68): a slow request does not hold up a
// quick one, the answers come back matched by id and out of order, and
// cancelling one request leaves the others running.
func TestConcurrentRequestsCancelOne(t *testing.T) {
	release := make(chan struct{})
	started := make(chan string, 2)
	s := &Server{Name: "si", Version: "1", Tools: []Tool{
		{Name: "slow", CallContext: func(ctx context.Context, raw json.RawMessage) (Result, error) {
			var a struct{ N string }
			json.Unmarshal(raw, &a)
			started <- a.N
			select {
			case <-ctx.Done():
				return Result{Text: "cancelled " + a.N}, nil
			case <-release:
				return Result{Text: "done " + a.N}, nil
			}
		}},
		{Name: "quick", Call: func(json.RawMessage) (Result, error) { return Result{Text: "quick"}, nil }},
	}}
	r, w := io.Pipe()
	out := &lineWriter{lines: make(chan string, 8)}
	done := make(chan error, 1)
	go func() { done <- s.Serve(r, out) }()
	fmt.Fprintln(w, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"slow","arguments":{"N":"a"}}}`)
	fmt.Fprintln(w, `{"jsonrpc":"2.0","id":"two","method":"tools/call","params":{"name":"slow","arguments":{"N":"b"}}}`)
	<-started
	<-started
	fmt.Fprintln(w, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"quick","arguments":{}}}`)
	if first := <-out.lines; !strings.Contains(first, `"id":3`) {
		t.Fatalf("the quick request waited for the slow ones: %s", first)
	}
	fmt.Fprintln(w, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`)
	if second := <-out.lines; !strings.Contains(second, `"id":1`) || !strings.Contains(second, "cancelled a") {
		t.Fatalf("cancel: %s", second)
	}
	close(release)
	if third := <-out.lines; !strings.Contains(third, `"id":"two"`) || !strings.Contains(third, "done b") {
		t.Fatalf("the other request was cancelled too: %s", third)
	}
	w.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// lineWriter hands each written line to a channel.
type lineWriter struct{ lines chan string }

func (b *lineWriter) Write(p []byte) (int, error) {
	b.lines <- string(p)
	return len(p), nil
}

// A line over the limit is answered with request_too_large (its id when it
// comes before the params) and the session goes on (issue #79).
func TestOversizedLine(t *testing.T) {
	s := &Server{Name: "si", Version: "1", MaxLine: 1000}
	big := `{"jsonrpc":"2.0","id":"big-1","method":"tools/call","params":{"x":"` + strings.Repeat("a", 5000) + `"}}`
	r := exchange(t, s, big, `{"jsonrpc":"2.0","id":2,"method":"ping"}`, `{"params":{"id":9,"x":"`+strings.Repeat("b", 5000)+`"}}`)
	e, _ := r[`"big-1"`]["error"].(map[string]any)
	data, _ := e["data"].(map[string]any)
	if e == nil || data["code"] != "request_too_large" || data["limit"] != float64(1000) || e["code"] != float64(-32600) {
		t.Fatalf("oversized line: %v", r)
	}
	if r["2"]["result"] == nil {
		t.Fatal("the session stopped after the oversized line")
	}
	if e, _ := r["null"]["error"].(map[string]any); e == nil { // an id inside the params is not the request's
		t.Fatalf("oversized line with its id in the params: %v", r)
	}
}

// A second request with an id still in flight is refused; the first keeps
// its answer and its cancellation (issue #79).
func TestDuplicateInFlightID(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	s := &Server{Name: "si", Version: "1", Tools: []Tool{{Name: "wait", CallContext: func(ctx context.Context, _ json.RawMessage) (Result, error) {
		close(started)
		select {
		case <-release:
			return Result{Text: "done", Structured: map[string]any{"ok": true}}, nil
		case <-ctx.Done():
			return Result{Text: "cancelled", Structured: map[string]any{"ok": false}}, nil
		}
	}}}}
	r, w := io.Pipe()
	var out safeBuf
	done := make(chan error, 1)
	go func() { done <- s.Serve(r, &out) }()
	fmt.Fprintln(w, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"wait","arguments":{}}}`)
	<-started
	fmt.Fprintln(w, `{"jsonrpc":"2.0","id":7,"method":"ping"}`)
	fmt.Fprintln(w, `{"jsonrpc":"2.0","id":8,"method":"ping"}`) // read after the duplicate: its answer is written
	for !strings.Contains(out.String(), `"id":8`) {
		runtime.Gosched()
	}
	fmt.Fprintln(w, `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":7}}`)
	w.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 || !strings.Contains(lines[0], `"duplicate_id"`) || !strings.Contains(out.String(), `"cancelled"`) {
		t.Fatalf("duplicate id: %s", out.String())
	}
	close(release)
}

type safeBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *safeBuf) String() string              { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// Arrival is the order the requests were read in, whatever order their
// goroutines run in.
func TestArrivalIsWireOrder(t *testing.T) {
	var mu sync.Mutex
	got := map[string]uint64{}
	s := &Server{Tools: []Tool{{Name: "t", CallContext: func(ctx context.Context, raw json.RawMessage) (Result, error) {
		mu.Lock()
		got[string(raw)] = Arrival(ctx)
		mu.Unlock()
		return Result{}, nil
	}}}}
	var in strings.Builder
	const n = 500
	for i := 0; i < n; i++ {
		fmt.Fprintf(&in, `{"jsonrpc":"2.0","id":%d,"method":"tools/call","params":{"name":"t","arguments":%d}}`+"\n", i, i)
	}
	if err := s.Serve(strings.NewReader(in.String()), io.Discard); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < n; i++ {
		if got[fmt.Sprint(i)] <= got[fmt.Sprint(i-1)] {
			t.Fatalf("request %d arrived as %d, the one before as %d", i, got[fmt.Sprint(i)], got[fmt.Sprint(i-1)])
		}
	}
	if a, b := Arrival(context.Background()), Arrival(context.Background()); b <= a || a <= got[fmt.Sprint(n-1)] {
		t.Errorf("a direct call counts as read now: %d, %d", a, b)
	}
}
