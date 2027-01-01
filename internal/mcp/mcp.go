// Package mcp is a small Model Context Protocol server over stdio, standard
// library only: newline-delimited JSON-RPC 2.0. It speaks the stateless
// 2026-07-28 protocol (server/discover; the version in each request's _meta)
// and the earlier ones with their initialize handshake, which clients in use
// still send. It only offers tools; si's are in cmd/si/mcp.go.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sync"
	"sync/atomic"
)

// Versions are the protocol versions served, newest first.
var Versions = []string{"2026-07-28", "2025-11-25", "2025-06-18", "2025-03-26"}

// Tool is one tool: its definition and what it does. Call returns the result
// (Text, optional Structured data and Images) or an error the agent sees as a
// tool error (isError), not a protocol error.
type Tool struct {
	Name, Title, Description string
	Input                    map[string]any // JSON Schema of the arguments
	ReadOnly                 bool
	Call                     func(args json.RawMessage) (Result, error)
	CallContext              func(context.Context, json.RawMessage) (Result, error)
}

// Result is a tool's answer.
type Result struct {
	Text       string
	Structured any
	Images     []Image
}

// Image is a picture in a result (base64 data).
type Image struct{ MIME, Data string }

// MaxRequest is the default limit of one request line (MaxLine unset): a
// larger line is answered with a JSON-RPC error (data.code request_too_large,
// data.limit) and skipped; the session goes on. It leaves room for several
// unsaved buffers at the native tools' 8 MiB source limit each.
const MaxRequest = 64 << 20

// Server answers MCP requests with its tools.
type Server struct {
	Name, Version, Instructions string
	Tools                       []Tool
	MaxLine                     int // the request line limit; 0: MaxRequest
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// idRE finds a request's id in the start of a line too large to parse, when
// it comes before the params (so it is not one inside them).
var idRE = regexp.MustCompile(`"id"\s*:\s*("(?:[^"\\]|\\.)*"|-?[0-9]+)`)

// oversizedID is the id of a too-large request, from its first bytes (null
// when it cannot be told).
func oversizedID(head []byte) json.RawMessage {
	if i := bytes.Index(head, []byte(`"params"`)); i >= 0 {
		head = head[:i]
	}
	if m := idRE.FindSubmatch(head); m != nil {
		return json.RawMessage(m[1])
	}
	return json.RawMessage("null")
}

type arrivalKey struct{}

var arrivals atomic.Uint64

// Arrival is the order in which Serve read ctx's request from the wire: a
// larger number was read later. Serve gives it in its read loop, before the
// request's goroutine starts, so a tool that lets the newest request win
// goes by what the client wrote last, not by which goroutine ran first. A
// context from elsewhere (a direct call) counts as read now.
func Arrival(ctx context.Context) uint64 {
	if n, ok := ctx.Value(arrivalKey{}).(uint64); ok {
		return n
	}
	return arrivals.Add(1)
}

// readLine reads one line of at most max bytes (without its newline). A
// longer line is read to its end and dropped: head keeps its first bytes and
// tooLarge is set. err is io.EOF once r ends with no line left.
func readLine(br *bufio.Reader, max int) (line, head []byte, tooLarge bool, err error) {
	for {
		chunk, e := br.ReadSlice('\n')
		if !tooLarge {
			if len(line)+len(chunk) > max+1 { // +1: the newline itself
				tooLarge = true
				head = append(line, chunk[:min(len(chunk), 4096)]...)
				if len(head) > 4096 {
					head = head[:4096]
				}
				line = nil
			} else {
				line = append(line, chunk...)
			}
		}
		if e == bufio.ErrBufferFull {
			continue
		}
		if e == io.EOF && (len(line) > 0 || tooLarge) {
			e = nil
		}
		line = bytes.TrimRight(line, "\r\n")
		return line, head, tooLarge, e
	}
}

// Serve reads requests from r and writes responses to w until r ends. Each
// request is answered in its own goroutine (a build must not hold up a
// check); writes are serialised, one message per line. An id already in
// flight is refused (-32600, data.code duplicate_id): the first request
// keeps it and its cancellation.
func (s *Server) Serve(r io.Reader, w io.Writer) error {
	var mu sync.Mutex
	var wg sync.WaitGroup
	var pendingMu sync.Mutex
	pending := map[string]context.CancelFunc{}
	send := func(v any) {
		b, _ := json.Marshal(v) // json.Marshal never writes a raw newline
		mu.Lock()
		w.Write(append(b, '\n'))
		mu.Unlock()
	}
	max := s.MaxLine
	if max <= 0 {
		max = MaxRequest
	}
	br := bufio.NewReaderSize(r, 64*1024)
	for {
		line, head, tooLarge, err := readLine(br, max)
		if err == io.EOF {
			break
		}
		if err != nil {
			wg.Wait()
			return err
		}
		if tooLarge {
			send(map[string]any{"jsonrpc": "2.0", "id": oversizedID(head), "error": rpcError{Code: -32600, Message: fmt.Sprintf("request too large: a request line is at most %d bytes", max),
				Data: map[string]any{"code": "request_too_large", "limit": max}}})
			continue
		}
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			send(map[string]any{"jsonrpc": "2.0", "id": nil, "error": rpcError{Code: -32700, Message: "parse error"}})
			continue
		}
		if len(req.ID) == 0 {
			if req.Method == "notifications/cancelled" {
				var p struct {
					RequestID json.RawMessage `json:"requestId"`
				}
				if json.Unmarshal(req.Params, &p) == nil {
					pendingMu.Lock()
					if cancel := pending[string(p.RequestID)]; cancel != nil {
						cancel()
					}
					pendingMu.Unlock()
				}
			}
			continue
		}
		ctx, cancel := context.WithCancel(context.WithValue(context.Background(), arrivalKey{}, arrivals.Add(1)))
		pendingMu.Lock()
		if _, busy := pending[string(req.ID)]; busy {
			pendingMu.Unlock()
			cancel()
			send(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": rpcError{Code: -32600, Message: "duplicate request id: a request with this id is still in flight",
				Data: map[string]any{"code": "duplicate_id"}}})
			continue
		}
		pending[string(req.ID)] = cancel
		pendingMu.Unlock()
		wg.Add(1)
		go func(req request, ctx context.Context, cancel context.CancelFunc) {
			defer wg.Done()
			defer cancel()
			res, rerr := s.handleContext(ctx, req)
			pendingMu.Lock() // before the answer: once the client has it, the id may be used again
			delete(pending, string(req.ID))
			pendingMu.Unlock()
			msg := map[string]any{"jsonrpc": "2.0", "id": req.ID}
			if rerr != nil {
				msg["error"] = rerr
			} else {
				msg["result"] = res
			}
			send(msg)
		}(req, ctx, cancel)
	}
	wg.Wait()
	return nil
}

func (s *Server) serverInfo() map[string]any {
	return map[string]any{"name": s.Name, "version": s.Version}
}

func (s *Server) handle(req request) (any, *rpcError) {
	return s.handleContext(context.Background(), req)
}

func (s *Server) handleContext(ctx context.Context, req request) (any, *rpcError) {
	var p struct {
		Meta            map[string]any  `json:"_meta"`
		ProtocolVersion string          `json:"protocolVersion"` // initialize, before 2026-07-28
		Name            string          `json:"name"`
		Arguments       json.RawMessage `json:"arguments"`
	}
	if len(req.Params) > 0 {
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, &rpcError{Code: -32602, Message: "invalid params: " + err.Error()}
		}
	}
	if v, ok := p.Meta["io.modelcontextprotocol/protocolVersion"].(string); ok && !slices.Contains(Versions, v) {
		return nil, &rpcError{Code: -32022, Message: "Unsupported protocol version", Data: map[string]any{"supported": Versions, "requested": v}}
	}
	caps := map[string]any{"tools": map[string]any{}}
	meta := map[string]any{"io.modelcontextprotocol/serverInfo": s.serverInfo()}
	switch req.Method {
	case "initialize":
		v := p.ProtocolVersion
		if !slices.Contains(Versions, v) {
			v = Versions[1] // the newest version that still has a handshake
		}
		return map[string]any{"protocolVersion": v, "capabilities": caps, "serverInfo": s.serverInfo(), "instructions": s.Instructions}, nil
	case "server/discover":
		return map[string]any{"resultType": "complete", "supportedVersions": Versions, "capabilities": caps, "instructions": s.Instructions,
			"ttlMs": 3600000, "cacheScope": "public", "_meta": meta}, nil
	case "ping":
		return map[string]any{"resultType": "complete"}, nil
	case "tools/list":
		var list []map[string]any
		for _, t := range s.Tools {
			list = append(list, map[string]any{"name": t.Name, "title": t.Title, "description": t.Description, "inputSchema": t.Input,
				"annotations": map[string]any{"readOnlyHint": t.ReadOnly}})
		}
		return map[string]any{"resultType": "complete", "tools": list, "ttlMs": 3600000, "cacheScope": "public", "_meta": meta}, nil
	case "tools/call":
		for _, t := range s.Tools {
			if t.Name != p.Name {
				continue
			}
			var res Result
			var err error
			if t.CallContext != nil {
				res, err = t.CallContext(ctx, p.Arguments)
			} else {
				res, err = t.Call(p.Arguments)
			}
			if err != nil {
				return map[string]any{"resultType": "complete", "isError": true, "content": []any{map[string]any{"type": "text", "text": err.Error()}}, "_meta": meta}, nil
			}
			content := []any{map[string]any{"type": "text", "text": res.Text}}
			for _, im := range res.Images {
				content = append(content, map[string]any{"type": "image", "mimeType": im.MIME, "data": im.Data})
			}
			out := map[string]any{"resultType": "complete", "content": content, "_meta": meta}
			if res.Structured != nil {
				out["structuredContent"] = res.Structured
			}
			return out, nil
		}
		return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", p.Name)}
	}
	return nil, &rpcError{Code: -32601, Message: "method not found: " + req.Method}
}
