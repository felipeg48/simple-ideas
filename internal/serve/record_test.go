package serve

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/felipeg48/simple-ideas/internal/tools"
)

// A recording: start, audio chunks appended, marks (a repeat dropped), stop
// writes the timeline and meta beside the deck.
func TestRecord(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n\n---\n\n## Two\n"), 0o644)
	s, err := New(dir, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(s.Handler())
	defer ts.Close()
	post := func(p, body string) (int, map[string]any) {
		res, err := http.Post(ts.URL+p, "application/json", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var m map[string]any
		json.NewDecoder(res.Body).Decode(&m)
		return res.StatusCode, m
	}
	if code, _ := post("/_si/record/chunk", "x"); code != http.StatusConflict {
		t.Errorf("a chunk before start: %d", code)
	}
	if code, _ := post("/_si/record/start", `{"path":"/nope.html","ext":"webm"}`); code != http.StatusNotFound {
		t.Errorf("no such deck: %d", code)
	}
	if code, _ := post("/_si/record/start", `{"path":"/talk.html","ext":"exe"}`); code != http.StatusBadRequest {
		t.Errorf("a bad extension: %d", code)
	}
	code, m := post("/_si/record/start", `{"path":"/talk.html","ext":"webm"}`)
	if code != 200 || !strings.HasPrefix(m["dir"].(string), "recordings/talk-") {
		t.Fatalf("start: %d %v", code, m)
	}
	if code, _ := post("/_si/record/start", `{"path":"/talk.html","ext":"webm"}`); code != http.StatusConflict {
		t.Errorf("a second recording: %d", code)
	}
	post("/_si/record/chunk", "AAA")
	post("/_si/record/chunk", "BBB")
	post("/_si/record/mark", `{"t":0,"slide":0,"step":0}`)
	post("/_si/record/mark", `{"t":4.5,"slide":1,"step":0}`)
	post("/_si/record/mark", `{"t":4.6,"slide":1,"step":0}`) // the same view: dropped
	if code, _ := post("/_si/record/stop", `{"t":9}`); code != 200 {
		t.Fatalf("stop: %d", code)
	}
	rec := filepath.Join(dir, m["dir"].(string))
	if b, _ := os.ReadFile(filepath.Join(rec, "audio.webm")); string(b) != "AAABBB" {
		t.Errorf("audio: %q", b)
	}
	var marks []Mark
	b, _ := os.ReadFile(filepath.Join(rec, "timeline.json"))
	json.Unmarshal(b, &marks)
	if len(marks) != 2 || marks[1].T != 4.5 || marks[1].Slide != 1 {
		t.Errorf("timeline: %s", b)
	}
	if b, _ := os.ReadFile(filepath.Join(rec, "meta.json")); !strings.Contains(string(b), `"deck": "talk.md"`) || !strings.Contains(string(b), `"seconds": 9`) {
		t.Errorf("meta: %s", b)
	}
	// from another origin: refused
	req, _ := http.NewRequest("POST", ts.URL+"/_si/record/start", strings.NewReader(`{"path":"/talk.html","ext":"webm"}`))
	req.Header.Set("Origin", "https://evil.example")
	if res, _ := http.DefaultClient.Do(req); res.StatusCode != http.StatusForbidden {
		t.Errorf("cross-origin start: %d", res.StatusCode)
	}
}

// voice.m4a: a recording made into AAC, never left half-written.
func TestToM4A(t *testing.T) {
	ff := tools.Find("ffmpeg")
	if ff == "" {
		t.Skip("no ffmpeg")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "audio.webm")
	if out, err := exec.Command(ff, "-loglevel", "error", "-f", "lavfi", "-i", "sine=d=1", "-c:a", "libopus", src).CombinedOutput(); err != nil {
		t.Skipf("no opus encoder: %v %s", err, out)
	}
	dst := filepath.Join(dir, "voice.m4a")
	if err := toM4A(ff, src, dst); err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(dst); err != nil || st.Size() < 1000 {
		t.Fatalf("voice.m4a: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "voice.part.m4a")); err == nil {
		t.Error("the temporary file is left")
	}
	if toM4A(ff, filepath.Join(dir, "missing.webm"), filepath.Join(dir, "x.m4a")) == nil {
		t.Error("a missing source: no error")
	}
}

// Audio growing in a recording folder never reloads the slides; other files
// beside the deck still do.
func TestRecordingNotWatched(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "talk.md"), []byte("# Talk\n"), 0o644)
	s, err := New(dir, nil, "", "")
	if err != nil {
		t.Fatal(err)
	}
	rec := filepath.Join(dir, "recordings", "talk-2026-12-01-183227")
	os.MkdirAll(rec, 0o755)
	before := s.signature()
	os.WriteFile(filepath.Join(rec, "audio.webm"), []byte("AAA"), 0o644)
	if s.signature() != before {
		t.Error("a recording's audio changed the watch signature")
	}
	if !isRecording(rec) || isRecording(filepath.Join(dir, "recordings", "intro")) || isRecording(filepath.Join(dir, "clips", "talk-2026-12-01-183227")) {
		t.Error("isRecording")
	}
	os.WriteFile(filepath.Join(dir, "recordings", "intro.png"), []byte("x"), 0o644)
	if s.signature() == before {
		t.Error("another file did not change the signature")
	}
}
