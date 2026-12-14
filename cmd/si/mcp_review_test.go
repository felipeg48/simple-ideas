package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/mcp"
)

// A sandbox-like host: it reads the original folder and sends the files; the
// helper's own workspace is an empty folder elsewhere.
func TestNativeReview(t *testing.T) {
	original := t.TempDir()
	helperRoot := t.TempDir()
	seed := `[{"id":"seed1","page":"talk.md","anchor":"page","name":"Ana","text":"Old note","time":"2026-01-01T00:00:00Z","rev":3,"x_native":{"read":true}}]`
	for name, data := range map[string]string{
		"talk.md":                 "---\ntype: article\ntitle: Review\n---\n\n# Review\n\nThe first version.\n",
		".si/review/talk.md.json": seed,
	} {
		f := filepath.Join(original, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(f), 0o700)
		if err := os.WriteFile(f, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]any{}
	for _, name := range []string{"talk.md", ".si/review/talk.md.json"} {
		b, _ := os.ReadFile(filepath.Join(original, filepath.FromSlash(name)))
		files[name] = map[string]string{"text": string(b)}
	}
	var tool mcp.Tool
	for _, x := range mcpTools(helperRoot) {
		if x.Name == "si_native_review" {
			tool = x
		}
	}
	if tool.CallContext == nil {
		t.Fatal("si_native_review is not registered")
	}
	call := func(args map[string]any) map[string]any {
		t.Helper()
		args["protocol_version"], args["request_id"] = 1, "r"
		raw, _ := json.Marshal(args)
		res, err := tool.CallContext(context.Background(), raw)
		if err != nil {
			t.Fatal(err)
		}
		return res.Structured.(map[string]any)
	}
	code := func(m map[string]any) any {
		if e, ok := m["error"].(map[string]any); ok {
			return e["code"]
		}
		return nil
	}
	raw, _ := tool.CallContext(context.Background(), json.RawMessage(`{"protocol_version":2,"request_id":"x","action":"start"}`))
	if code(raw.Structured.(map[string]any)) != "incompatible_protocol" {
		t.Fatalf("bad version: %+v", raw.Structured)
	}
	if got := call(map[string]any{"action": "start", "files": map[string]any{"../x.md": map[string]string{"text": "x"}}}); code(got) != "outside_workspace" {
		t.Fatalf("escape: %+v", got)
	}
	st := call(map[string]any{"action": "start", "files": files, "revision": 1})
	if st["ok"] != true || st["scheme"] != "http" || !strings.HasPrefix(st["bind"].(string), "127.0.0.1:") {
		t.Fatalf("start: %+v", st)
	}
	sid := st["session_id"].(string)
	t.Cleanup(stopNativeReviews)
	u, _ := url.Parse(st["url"].(string))
	base := u.Scheme + "://" + u.Host
	key := st["key"].(string)
	get := func(p string) (int, string) {
		t.Helper()
		r, err := http.Get(base + p)
		if err != nil {
			return 0, err.Error()
		}
		defer r.Body.Close()
		b, _ := io.ReadAll(r.Body)
		return r.StatusCode, string(b)
	}
	if c, body := get("/talk.html?k=" + key); c != 200 || !strings.Contains(body, "The first version") || !strings.Contains(body, "SI_REVIEW") {
		t.Fatalf("page: %d", c)
	}
	if c, _ := get("/talk.html"); c != http.StatusForbidden {
		t.Fatalf("no key: %d", c)
	}
	post := func(p, body string) int {
		t.Helper()
		req, _ := http.NewRequest("POST", base+p+"?k="+key, strings.NewReader(body))
		req.Header.Set("Origin", base)
		req.Header.Set("Content-Type", "application/json")
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	if c := post("/_si/review", `{"page":"talk.md","anchor":"page","name":"Bo","text":"Looks good"}`); c != 200 {
		t.Fatalf("comment: %d", c)
	}
	if c := post("/_si/review/reply", `{"page":"talk.md","id":"seed1","name":"Bo","text":"Agreed"}`); c != 200 {
		t.Fatalf("reply: %d", c)
	}
	ev := call(map[string]any{"action": "events", "session_id": sid, "since": 0})
	es := ev["events"].([]map[string]any)
	if len(es) != 2 || es[0]["kind"] != "comment" || es[0]["rev"] != 1 || es[1]["kind"] != "reply" || es[1]["comment_id"] != "seed1" || es[1]["rev"] != 4 {
		t.Fatalf("events: %+v", es)
	}
	if !strings.Contains(string(es[1]["comment"].(json.RawMessage)), `"x_native":{"read":true}`) {
		t.Errorf("unknown field lost: %s", es[1]["comment"])
	}
	if more := call(map[string]any{"action": "events", "session_id": sid, "since": ev["cursor"]}); len(more["events"].([]map[string]any)) != 0 {
		t.Errorf("since cursor: %+v", more)
	}
	// the host's older copy of seed1 (rev 3, here 4) is a conflict: this side is kept
	up := call(map[string]any{"action": "update", "session_id": sid, "revision": 2, "files": map[string]any{
		"talk.md": map[string]string{"text": "# Review\n\nThe second version.\n"}, ".si/review/talk.md.json": map[string]string{"text": seed}}})
	if cs, _ := up["conflicts"].([]string); up["ok"] != true || len(cs) != 1 || cs[0] != "seed1" {
		t.Fatalf("conflict: %+v", up)
	}
	if c, body := get("/talk.html?k=" + key); c != 200 || !strings.Contains(body, "The second version") {
		t.Fatalf("update not served: %d", c)
	}
	if got := call(map[string]any{"action": "update", "session_id": sid, "revision": 2}); code(got) != "stale_revision" || got["revision"] != int64(2) {
		t.Fatalf("stale: %+v", got)
	}
	if got := call(map[string]any{"action": "update", "session_id": sid, "revision": 3, "files": map[string]any{"bad.md": map[string]string{"text": "<!-- include: ../../etc/passwd -->"}}}); code(got) != "outside_workspace" {
		t.Fatalf("escape on update: %+v", got)
	}
	// the host resolves seed1 at rev 5: taken, and not echoed back as an event
	newer := strings.Replace(seed, `"rev":3`, `"rev":5,"resolved":true`, 1)
	if got := call(map[string]any{"action": "update", "session_id": sid, "revision": 3, "files": map[string]any{".si/review/talk.md.json": map[string]string{"text": newer}}}); got["ok"] != true || len(got["conflicts"].([]string)) != 0 {
		t.Fatalf("newer rev: %+v", got)
	}
	if more := call(map[string]any{"action": "events", "session_id": sid, "since": ev["cursor"]}); len(more["events"].([]map[string]any)) != 0 {
		t.Errorf("host change echoed: %+v", more)
	}
	if es, _ := os.ReadDir(helperRoot); len(es) != 0 {
		t.Errorf("helper wrote into its workspace: %v", es)
	}
	if b, _ := os.ReadFile(filepath.Join(original, ".si/review/talk.md.json")); string(b) != seed {
		t.Error("helper touched the original folder")
	}
	if got := call(map[string]any{"action": "stop", "session_id": sid}); got["ok"] != true {
		t.Fatalf("stop: %+v", got)
	}
	if c, _ := get("/talk.html?k=" + key); c != 0 {
		t.Fatalf("still serving after stop: %d", c)
	}
	if got := call(map[string]any{"action": "events", "session_id": sid}); code(got) != "unknown_session" {
		t.Fatalf("after stop: %+v", got)
	}
}
