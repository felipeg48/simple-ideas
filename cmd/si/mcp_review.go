package main

// si_native_review: the --review listener for a sandboxed native host. The
// host owns the project folder; it sends the files, this helper keeps them in
// a private snapshot, serves the ordinary review page behind a key and hands
// every new comment, reply, resolve or reopen back as an event the host
// persists into the real .si/review/. See docs/native-review.md.

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/felipeg48/simple-ideas/internal/mcp"
	"github.com/felipeg48/simple-ideas/internal/serve"
)

// NativeReviewProtocol is independent of the MCP transport and of the native
// preview protocol. Clients must require an exact match.
const NativeReviewProtocol = 1

type reviewSession struct {
	id, key, tmp, dir string
	srv               *serve.Server
	hs                *http.Server

	mu       sync.Mutex // updates
	revision int64

	evMu   sync.Mutex
	events []map[string]any
}

var nativeReviews = struct {
	sync.Mutex
	m map[string]*reviewSession
}{m: map[string]*reviewSession{}}

// stopNativeReviews closes every review listener and removes its snapshot:
// si mcp calls it when the host closes stdin.
func stopNativeReviews() {
	nativeReviews.Lock()
	ss := nativeReviews.m
	nativeReviews.m = map[string]*reviewSession{}
	nativeReviews.Unlock()
	for _, s := range ss {
		s.stop()
	}
}

func (s *reviewSession) stop() {
	s.hs.Close() // the listener and every open connection: the key stops working
	os.RemoveAll(s.tmp)
}

// record turns one saved change of a page's comments into events. It runs
// under the comments lock, in the order the changes were saved.
func (s *reviewSession) record(page string, before, after []serve.Comment) {
	old := map[string]serve.Comment{}
	for _, c := range before {
		old[c.ID] = c
	}
	s.evMu.Lock()
	defer s.evMu.Unlock()
	for _, c := range after {
		raw, _ := json.Marshal(c)
		kind := "comment"
		if o, ok := old[c.ID]; ok {
			was, _ := json.Marshal(o)
			switch {
			case string(was) == string(raw):
				continue
			case len(c.Replies) > len(o.Replies):
				kind = "reply"
			case c.Resolved && !o.Resolved:
				kind = "resolve"
			case !c.Resolved && o.Resolved:
				kind = "reopen"
			default:
				kind = "update"
			}
		}
		// ponytail: every event stays in memory for the session; a cap and a
		// "cursor expired" error when a review runs for weeks.
		s.events = append(s.events, map[string]any{"cursor": len(s.events) + 1, "kind": kind, "page": page,
			"comment_id": c.ID, "rev": c.Rev, "comment": json.RawMessage(raw)})
	}
}

type reviewFile struct {
	Text   *string `json:"text"`
	Base64 *string `json:"base64"`
}

func nativeReviewTool() mcp.Tool {
	tool := mcp.Tool{
		Name: "si_native_review", Title: "Run a review link for a native client",
		Description: "Versioned review host for a sandboxed native client: start a keyed review listener over a private snapshot built only from the files sent, update those files by revision, read comment events, stop. The helper never reads the client's project folder.",
		Input: map[string]any{"type": "object", "required": []string{"protocol_version", "request_id", "action"}, "properties": map[string]any{
			"protocol_version": map[string]any{"type": "integer", "description": "must be 1"},
			"request_id":       map[string]any{"type": "string", "description": "opaque ID echoed in the result"},
			"action":           map[string]any{"type": "string", "enum": []string{"start", "update", "events", "stop"}},
			"session_id":       map[string]any{"type": "string", "description": "update, events, stop: the ID start returned"},
			"bind":             map[string]any{"type": "string", "description": "start: 127.0.0.1 (default), lan (every interface) or host[:port]"},
			"https":            map[string]any{"type": "boolean", "description": "start: serve HTTPS with si's local CA"},
			"files":            map[string]any{"type": "object", "description": "start, update: workspace-relative path → {\"text\": ...} or {\"base64\": ...}; .si/review/<page>.json files merge comments by rev"},
			"deleted":          map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "update: workspace-relative paths to remove"},
			"revision":         map[string]any{"type": "integer", "description": "start: the snapshot's revision (default 0); update: must be greater than the last"},
			"since":            map[string]any{"type": "integer", "description": "events: the last cursor seen (0 for all)"},
		}},
	}
	tool.CallContext = func(ctx context.Context, raw json.RawMessage) (mcp.Result, error) {
		var a struct {
			ProtocolVersion int                   `json:"protocol_version"`
			RequestID       string                `json:"request_id"`
			Action          string                `json:"action"`
			SessionID       string                `json:"session_id"`
			Bind            string                `json:"bind"`
			HTTPS           bool                  `json:"https"`
			Files           map[string]reviewFile `json:"files"`
			Deleted         []string              `json:"deleted"`
			Revision        *int64                `json:"revision"`
			Since           int                   `json:"since"`
		}
		answer := func(data map[string]any, diags []map[string]any, code, message string) (mcp.Result, error) {
			if data == nil {
				data = map[string]any{}
			}
			if diags == nil {
				diags = []map[string]any{}
			}
			data["ok"], data["protocol_version"], data["engine_version"] = code == "", NativeReviewProtocol, version
			data["request_id"], data["position_encoding"] = nativeEcho(raw)
			data["action"], data["diagnostics"] = a.Action, diags
			if code != "" {
				data["error"] = map[string]any{"code": code, "message": message}
			}
			return mcp.Result{Text: message, Structured: data}, nil
		}
		fail := func(code, message string) (mcp.Result, error) { return answer(nil, nil, code, message) }
		if err := json.Unmarshal(raw, &a); err != nil {
			return fail("invalid_request", err.Error())
		}
		if a.ProtocolVersion != NativeReviewProtocol {
			return fail("incompatible_protocol", "native review protocol version 1 required")
		}
		if a.RequestID == "" {
			return fail("invalid_request", "request_id is required")
		}
		if a.Action == "start" {
			return startNativeReview(a.Bind, a.HTTPS, a.Files, a.Revision, answer)
		}
		nativeReviews.Lock()
		s := nativeReviews.m[a.SessionID]
		nativeReviews.Unlock()
		switch {
		case a.Action != "update" && a.Action != "events" && a.Action != "stop":
			return fail("invalid_request", "action must be start, update, events or stop")
		case s == nil:
			return fail("unknown_session", "no review session with that session_id")
		}
		switch a.Action {
		case "update":
			s.mu.Lock()
			defer s.mu.Unlock()
			if a.Revision == nil || *a.Revision <= s.revision {
				return answer(map[string]any{"session_id": s.id, "revision": s.revision}, nil, "stale_revision",
					fmt.Sprintf("revision must be greater than %d", s.revision))
			}
			conflicts, diags, code, msg := applyReviewFiles(s.dir, s.srv, a.Files, a.Deleted)
			if code != "" {
				return answer(map[string]any{"session_id": s.id, "revision": s.revision}, diags, code, msg)
			}
			s.revision = *a.Revision
			s.srv.Broadcast() // open review pages reload
			return answer(map[string]any{"session_id": s.id, "revision": s.revision, "conflicts": conflicts}, diags, "", "updated")
		case "events":
			s.evMu.Lock()
			out := []map[string]any{}
			if a.Since >= 0 && a.Since < len(s.events) {
				out = append(out, s.events[a.Since:]...)
			}
			cursor := len(s.events)
			s.evMu.Unlock()
			return answer(map[string]any{"session_id": s.id, "events": out, "cursor": cursor}, nil, "", fmt.Sprintf("%d events", len(out)))
		default: // stop
			nativeReviews.Lock()
			delete(nativeReviews.m, s.id)
			nativeReviews.Unlock()
			s.stop()
			return answer(map[string]any{"session_id": s.id}, nil, "", "stopped")
		}
	}
	tool.Call = func(raw json.RawMessage) (mcp.Result, error) { return tool.CallContext(context.Background(), raw) }
	return tool
}

type reviewAnswer func(data map[string]any, diags []map[string]any, code, message string) (mcp.Result, error)

func startNativeReview(bind string, https bool, files map[string]reviewFile, rev *int64, answer reviewAnswer) (mcp.Result, error) {
	switch bind {
	case "", "localhost":
		bind = "127.0.0.1"
	case "lan":
		bind = "0.0.0.0"
	}
	if _, _, err := net.SplitHostPort(bind); err != nil {
		bind = net.JoinHostPort(bind, "0")
	}
	tmp, err := os.MkdirTemp("", "si-native-review-")
	if err != nil {
		return answer(nil, nil, "internal", err.Error())
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(tmp)
		}
	}()
	dir := filepath.Join(tmp, "workspace")
	if err := os.Mkdir(dir, 0o700); err != nil {
		return answer(nil, nil, "internal", err.Error())
	}
	srv, err := serve.New(dir, nil, "", "")
	if err != nil {
		return answer(nil, nil, "internal", err.Error())
	}
	_, diags, code, msg := applyReviewFiles(dir, srv, files, nil)
	if code != "" {
		return answer(nil, diags, code, msg)
	}
	ln, err := net.Listen("tcp", bind)
	if err != nil {
		return answer(nil, diags, "listen_failed", err.Error())
	}
	var raw [16]byte
	rand.Read(raw[:])
	key := hex.EncodeToString(raw[:])
	ta := ln.Addr().(*net.TCPAddr)
	host := ta.IP.String()
	if ta.IP.IsUnspecified() {
		if host = lanIP(); host == "" {
			host = "127.0.0.1"
		}
	}
	o := &options{}
	if https {
		o.https = "local"
	}
	hosts, tlsCfg, ca, err := httpsFor(o, []string{host})
	if err != nil {
		ln.Close()
		return answer(nil, diags, "https_failed", err.Error())
	}
	scheme := "http"
	if tlsCfg != nil {
		scheme = "https"
	}
	s := &reviewSession{key: key, tmp: tmp, dir: dir, srv: srv}
	rand.Read(raw[:8])
	s.id = hex.EncodeToString(raw[:8])
	if rev != nil {
		s.revision = *rev
	}
	srv.OnReviewChange(s.record)
	s.hs = &http.Server{Handler: srv.ReviewHandler(key), ReadHeaderTimeout: 10 * time.Second}
	serveSplit(s.hs, ln, tlsCfg, ca, "native review", io.Discard) // never a document's content in a log
	nativeReviews.Lock()
	nativeReviews.m[s.id] = s
	nativeReviews.Unlock()
	ok = true
	hostPort := net.JoinHostPort(hosts[0], strconv.Itoa(ta.Port))
	data := map[string]any{"session_id": s.id, "url": fmt.Sprintf("%s://%s/?k=%s", scheme, hostPort, key), "key": key,
		"bind": ln.Addr().String(), "scheme": scheme, "revision": s.revision, "cursor": 0}
	if ca != nil {
		data["ca_url"] = "http://" + hostPort + "/ca"
	}
	return answer(data, diags, "", "review started")
}

// applyReviewFiles writes the host's files into the snapshot. Paths must stay
// inside it; a document whose local references leave it is refused and the
// whole request is rolled back. .si/review/<page>.json files are merged into
// the live comments by rev instead of written.
func applyReviewFiles(dir string, srv *serve.Server, files map[string]reviewFile, deleted []string) (conflicts []string, diags []map[string]any, code, msg string) {
	clean := func(p string) (string, bool) {
		if p == "" || strings.Contains(p, "\\") || !filepath.IsLocal(filepath.FromSlash(p)) {
			return "", false
		}
		p = path.Clean(p)
		return p, p != ".git" && !strings.HasPrefix(p, ".git/")
	}
	type write struct {
		rel  string
		data []byte
	}
	var writes []write
	comments := map[string][]serve.Comment{} // page → comments
	for p, f := range files {
		rel, ok := clean(p)
		if !ok {
			return nil, nil, "outside_workspace", "path leaves the workspace: " + p
		}
		var data []byte
		switch {
		case f.Text != nil:
			data = []byte(*f.Text)
		case f.Base64 != nil:
			b, err := base64.StdEncoding.DecodeString(*f.Base64)
			if err != nil {
				return nil, nil, "invalid_request", "bad base64 for " + rel
			}
			data = b
		default:
			return nil, nil, "invalid_request", "a file needs text or base64: " + rel
		}
		if strings.HasPrefix(rel, ".si/") {
			name, ok := strings.CutPrefix(rel, ".si/review/")
			if !ok || strings.Contains(name, "/") || !strings.HasSuffix(name, ".json") {
				return nil, nil, "invalid_path", "only .si/review/<page>.json is accepted under .si/: " + rel
			}
			var cs []serve.Comment
			if err := json.Unmarshal(data, &cs); err != nil {
				return nil, nil, "invalid_request", rel + ": " + err.Error()
			}
			comments[strings.ReplaceAll(strings.TrimSuffix(name, ".json"), "__", "/")] = cs
			continue
		}
		writes = append(writes, write{rel, data})
	}
	var gone []string
	for _, p := range deleted {
		rel, ok := clean(p)
		if !ok || strings.HasPrefix(rel, ".si/") {
			return nil, nil, "outside_workspace", "cannot delete " + p
		}
		gone = append(gone, rel)
	}
	// keep what each touched path held, to roll back
	type prior struct {
		data []byte
		had  bool
	}
	before := map[string]prior{}
	touched := append([]string{}, gone...)
	for _, w := range writes {
		touched = append(touched, w.rel)
	}
	for _, rel := range touched {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
		before[rel] = prior{b, err == nil}
	}
	rollback := func() {
		for rel, p := range before {
			f := filepath.Join(dir, filepath.FromSlash(rel))
			if p.had {
				os.WriteFile(f, p.data, 0o600)
			} else {
				os.Remove(f)
			}
		}
	}
	// ponytail: written, then checked and rolled back; a page read in that
	// instant could follow a bad reference. Stage in a second tree if it matters.
	for _, w := range writes {
		f := filepath.Join(dir, filepath.FromSlash(w.rel))
		err := os.MkdirAll(filepath.Dir(f), 0o700)
		if err == nil {
			err = os.WriteFile(f, w.data, 0o600)
		}
		if err != nil {
			rollback()
			return nil, nil, "snapshot_error", "cannot write " + w.rel
		}
	}
	for _, rel := range gone {
		os.Remove(filepath.Join(dir, filepath.FromSlash(rel)))
	}
	for _, w := range writes {
		switch strings.ToLower(filepath.Ext(w.rel)) {
		case ".md", ".adoc", ".asciidoc", ".conf":
		default:
			continue
		}
		finding, err := nativeUnsafeReference(dir, filepath.Join(dir, filepath.FromSlash(w.rel)))
		if err != nil || finding != nil {
			rollback()
			if finding == nil {
				return nil, nil, "snapshot_error", "cannot read " + w.rel
			}
			return nil, []map[string]any{finding}, "outside_workspace", "document references a file outside the workspace"
		}
	}
	pages := make([]string, 0, len(comments))
	for p := range comments {
		pages = append(pages, p)
	}
	sort.Strings(pages)
	for _, p := range pages {
		c, err := srv.MergeReviews(p, comments[p])
		if err != nil {
			diags = append(diags, map[string]any{"file": ".si/review/" + strings.ReplaceAll(p, "/", "__") + ".json", "line": 0, "severity": "warning", "message": err.Error()})
		}
		conflicts = append(conflicts, c...)
	}
	if conflicts == nil {
		conflicts = []string{}
	}
	return conflicts, diags, "", ""
}
